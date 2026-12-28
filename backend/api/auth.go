package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/julienschmidt/httprouter"
	"google.golang.org/api/idtoken"
)

func bearerToken(r *http.Request) string {
	h := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body.")
		return false
	}
	return true
}

// verifyGoogleCredential validates a Google ID token (signature, expiry, audience = GOOGLE_CLIENT_ID).
func verifyGoogleCredential(ctx context.Context, credential string) (googleIdentity, error) {
	audience := os.Getenv("GOOGLE_CLIENT_ID")
	if audience == "" {
		return googleIdentity{}, errors.New("GOOGLE_CLIENT_ID is not set")
	}
	p, err := idtoken.Validate(ctx, credential, audience)
	if err != nil {
		return googleIdentity{}, err
	}
	str := func(k string) string { s, _ := p.Claims[k].(string); return s }
	verified, _ := p.Claims["email_verified"].(bool)
	return googleIdentity{
		Sub:           p.Subject,
		Email:         str("email"),
		Name:          str("name"),
		Picture:       str("picture"),
		EmailVerified: verified,
	}, nil
}

// authenticate identifies the caller from the Authorization header. It accepts either a session
// token issued by this API or a Google ID token (what older frontends send); a Google token is
// resolved through the same find/link/create logic as the Google sign-in endpoint.
func (app *application) authenticate(r *http.Request) (*UserProfile, error) {
	token := bearerToken(r)
	if token == "" {
		return nil, errors.New("missing token")
	}
	ctx := r.Context()

	if claims, err := parseAppToken(app.jwtSecret, token, time.Now()); err == nil {
		u, err := app.accounts.store.FindByID(ctx, claims.Sub)
		if err != nil {
			return nil, err
		}
		if u == nil {
			return nil, errors.New("unknown user")
		}
		return u, nil
	}

	g, err := app.verifyGoogle(ctx, token)
	if err != nil {
		return nil, err
	}
	u, _, err := app.accounts.ResolveGoogle(ctx, g)
	return u, err
}

// requireUser writes the 401 itself and returns nil when the caller isn't signed in.
func (app *application) requireUser(w http.ResponseWriter, r *http.Request) *UserProfile {
	u, err := app.authenticate(r)
	if err != nil || u == nil {
		writeError(w, http.StatusUnauthorized, "Please sign in again.")
		return nil
	}
	return u
}

type authResponse struct {
	Token           string     `json:"token"`
	User            publicUser `json:"user"`
	PasswordRemoved bool       `json:"passwordRemoved,omitempty"`
}

func (app *application) respondWithSession(w http.ResponseWriter, status int, u *UserProfile, passwordRemoved bool) {
	token, err := signAppToken(app.jwtSecret, u, time.Now())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Could not start a session.")
		return
	}
	writeJSON(w, status, authResponse{Token: token, User: u.public(), PasswordRemoved: passwordRemoved})
}

func (app *application) passwordAuthEnabled(w http.ResponseWriter) bool {
	if len(app.jwtSecret) == 0 {
		writeError(w, http.StatusServiceUnavailable, "Email sign-in isn't configured on this server.")
		return false
	}
	return true
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

type credentialsBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

func (app *application) register(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if !app.passwordAuthEnabled(w) {
		return
	}
	var body credentialsBody
	if !decodeBody(w, r, &body) {
		return
	}
	key := "register:" + clientIP(r)
	if app.limiter.blocked(key) {
		writeError(w, http.StatusTooManyRequests, "Too many attempts. Please try again later.")
		return
	}
	app.limiter.fail(key) // every registration attempt counts

	u, err := app.accounts.Register(r.Context(), body.Email, body.Password, body.Name)
	switch {
	case errors.Is(err, errEmailTaken):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, errInvalidEmail), errors.Is(err, errWeakPassword):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		app.logger.Printf("register: %v", err)
		writeError(w, http.StatusInternalServerError, "Could not create your account.")
	default:
		app.respondWithSession(w, http.StatusCreated, u, false)
	}
}

func (app *application) login(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if !app.passwordAuthEnabled(w) {
		return
	}
	var body credentialsBody
	if !decodeBody(w, r, &body) {
		return
	}
	key := "login:" + clientIP(r) + ":" + strings.ToLower(strings.TrimSpace(body.Email))
	if app.limiter.blocked(key) {
		writeError(w, http.StatusTooManyRequests, "Too many failed attempts. Please try again later.")
		return
	}
	u, err := app.accounts.Login(r.Context(), body.Email, body.Password)
	if errors.Is(err, errInvalidCredentials) {
		app.limiter.fail(key)
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}
	if err != nil {
		app.logger.Printf("login: %v", err)
		writeError(w, http.StatusInternalServerError, "Could not sign you in.")
		return
	}
	app.limiter.reset(key)
	app.respondWithSession(w, http.StatusOK, u, false)
}

// googleAuth exchanges a Google credential for a session, linking it to an existing
// account with the same verified email or creating a new account.
func (app *application) googleAuth(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var body struct {
		Credential string `json:"credential"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	g, err := app.verifyGoogle(r.Context(), body.Credential)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Google sign-in failed. Please try again.")
		return
	}
	u, removed, err := app.accounts.ResolveGoogle(r.Context(), g)
	if errors.Is(err, errGoogleUnverified) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		app.logger.Printf("google auth: %v", err)
		writeError(w, http.StatusInternalServerError, "Could not sign you in.")
		return
	}
	if len(app.jwtSecret) == 0 {
		// No session secret configured: keep the original behaviour of using the Google token itself.
		writeJSON(w, http.StatusOK, authResponse{Token: body.Credential, User: u.public(), PasswordRemoved: removed})
		return
	}
	app.respondWithSession(w, http.StatusOK, u, removed)
}

// setPassword lets a signed-in user add an email+password login, or change their password.
func (app *application) setPassword(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	u := app.requireUser(w, r)
	if u == nil {
		return
	}
	var body struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	key := "password:" + u.Id
	if app.limiter.blocked(key) {
		writeError(w, http.StatusTooManyRequests, "Too many failed attempts. Please try again later.")
		return
	}
	err := app.accounts.SetPassword(r.Context(), u, body.CurrentPassword, body.NewPassword)
	switch {
	case errors.Is(err, errWrongPassword):
		app.limiter.fail(key)
		writeError(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, errWeakPassword):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		app.logger.Printf("set password: %v", err)
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeJSON(w, http.StatusOK, map[string]any{"user": u.public()})
	}
}

// attemptLimiter blocks a key after max failures within window. In-memory, so per instance.
type attemptLimiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string][]time.Time
}

func newAttemptLimiter(max int, window time.Duration) *attemptLimiter {
	return &attemptLimiter{max: max, window: window, hits: map[string][]time.Time{}}
}

func (l *attemptLimiter) recent(key string, now time.Time) []time.Time {
	kept := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if now.Sub(t) < l.window {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(l.hits, key)
	} else {
		l.hits[key] = kept
	}
	return kept
}

func (l *attemptLimiter) blocked(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recent(key, time.Now())) >= l.max
}

func (l *attemptLimiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.hits[key] = append(l.recent(key, now), now)
}

func (l *attemptLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.hits, key)
}
