package main

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

var (
	errInvalidCredentials = errors.New("Invalid email or password.")
	errEmailTaken         = errors.New("An account with this email already exists. Try signing in, or use Google if you signed up with it.")
	errInvalidEmail       = errors.New("Please enter a valid email address.")
	errWeakPassword       = errors.New("Password must be 8 to 72 characters.")
	errGoogleUnverified   = errors.New("Your Google account's email isn't verified.")
	errWrongPassword      = errors.New("Current password is incorrect.")
)

// googleIdentity is the verified content of a Google ID token.
type googleIdentity struct {
	Sub           string
	Email         string
	Name          string
	Picture       string
	EmailVerified bool
}

// dummyHash is compared against when the email is unknown so response time doesn't reveal which emails exist.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcrypt.DefaultCost)

func normalizeEmail(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s || len(s) > 254 {
		return "", errInvalidEmail
	}
	return s, nil
}

// bcrypt only uses the first 72 bytes, so longer passwords are rejected rather than silently truncated.
func validatePassword(p string) error {
	if len(p) < 8 || len(p) > 72 {
		return errWeakPassword
	}
	return nil
}

func displayName(name, email string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = email
		if i := strings.Index(email, "@"); i > 0 {
			name = email[:i]
		}
	}
	if utf8.RuneCountInString(name) > 80 {
		name = string([]rune(name)[:80])
	}
	return name
}

func looksLikeObjectID(id string) bool {
	_, err := primitive.ObjectIDFromHex(id)
	return err == nil && len(id) == 24
}

// googleSubject returns the linked Google account id. Profiles from before linking
// use the Google subject as their _id; password accounts use an ObjectID.
func (u *UserProfile) googleSubject() string {
	if u.GoogleSub != "" {
		return u.GoogleSub
	}
	if !looksLikeObjectID(u.Id) {
		return u.Id
	}
	return ""
}

func (u *UserProfile) public() publicUser {
	return publicUser{
		ID:           u.Id,
		Email:        u.Email,
		Name:         u.Name,
		Picture:      u.ProfilePic,
		HasPassword:  u.PasswordHash != "",
		GoogleLinked: u.googleSubject() != "",
	}
}

type accountService struct {
	store userStore
}

// Register creates an email+password account. It never attaches a password to an existing
// account: that would let anyone claim a Google-only account just by knowing its email.
func (a *accountService) Register(ctx context.Context, email, password, name string) (*UserProfile, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return nil, err
	}
	if err := validatePassword(password); err != nil {
		return nil, err
	}
	existing, err := a.store.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errEmailTaken
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &UserProfile{
		Id:           primitive.NewObjectID().Hex(),
		Email:        email,
		Name:         displayName(name, email),
		PasswordHash: string(hash),
		// The address is not verified: nothing proves the registrant owns it.
		EmailVerified: false,
	}
	if err := a.store.Insert(ctx, u); err != nil {
		if errors.Is(err, errDuplicate) {
			return nil, errEmailTaken
		}
		return nil, err
	}
	return u, nil
}

func (a *accountService) Login(ctx context.Context, email, password string) (*UserProfile, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return nil, errInvalidCredentials
	}
	u, err := a.store.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if u == nil || u.PasswordHash == "" {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return nil, errInvalidCredentials
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return nil, errInvalidCredentials
	}
	return u, nil
}

// ResolveGoogle finds, links or creates the account for a verified Google identity:
//  1. already linked (or a pre-linking Google profile)  -> that account
//  2. an account with the same email                    -> link Google to it
//  3. otherwise                                         -> create a new account
//
// Linking relies on Google vouching for the email. Because password sign-ups are never
// email-verified, linking also deletes any password on the account: otherwise someone could
// register a victim's email with a password of their own and keep access once the victim
// signs in with Google. The owner can set a new password afterwards while signed in.
func (a *accountService) ResolveGoogle(ctx context.Context, g googleIdentity) (user *UserProfile, passwordRemoved bool, err error) {
	if g.Sub == "" {
		return nil, false, errors.New("missing Google subject")
	}
	if u, err := a.store.FindByGoogleSub(ctx, g.Sub); err != nil || u != nil {
		return u, false, err
	}
	if !g.EmailVerified {
		return nil, false, errGoogleUnverified
	}
	email, err := normalizeEmail(g.Email)
	if err != nil {
		return nil, false, err
	}

	for attempt := 0; attempt < 2; attempt++ {
		existing, err := a.store.FindByEmail(ctx, email)
		if err != nil {
			return nil, false, err
		}
		if existing != nil {
			existing.GoogleSub = g.Sub
			if existing.PasswordHash != "" && !existing.EmailVerified {
				existing.PasswordHash = ""
				passwordRemoved = true
			}
			existing.EmailVerified = true
			if existing.Name == "" {
				existing.Name = displayName(g.Name, email)
			}
			if existing.ProfilePic == "" {
				existing.ProfilePic = g.Picture
			}
			if err := a.store.Update(ctx, existing); err != nil {
				return nil, false, err
			}
			return existing, passwordRemoved, nil
		}

		u := &UserProfile{
			Id:            g.Sub, // keeps ids stable with profiles created before linking existed
			GoogleSub:     g.Sub,
			Email:         email,
			Name:          displayName(g.Name, email),
			ProfilePic:    g.Picture,
			EmailVerified: true,
		}
		err = a.store.Insert(ctx, u)
		if err == nil {
			return u, false, nil
		}
		if !errors.Is(err, errDuplicate) {
			return nil, false, err
		}
		// Lost a race with a concurrent sign-in; loop to pick up the account that now exists.
		if u, err := a.store.FindByGoogleSub(ctx, g.Sub); err != nil || u != nil {
			return u, false, err
		}
	}
	return nil, false, errors.New("could not create account")
}

// SetPassword adds or changes a password for a signed-in user. Changing an existing password
// requires the current one.
func (a *accountService) SetPassword(ctx context.Context, u *UserProfile, current, next string) error {
	if err := validatePassword(next); err != nil {
		return err
	}
	if u.PasswordHash != "" {
		if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(current)) != nil {
			return errWrongPassword
		}
	} else if !u.EmailVerified || u.Email == "" {
		// Only accounts whose email Google has verified may add a password.
		return errors.New("Verify your email by signing in with Google before adding a password.")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hash)
	return a.store.Update(ctx, u)
}
