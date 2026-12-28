package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// memStore is an in-memory userStore. It enforces unique emails like the real index.
type memStore struct{ users map[string]*UserProfile }

func newMemStore() *memStore { return &memStore{users: map[string]*UserProfile{}} }

func clone(u *UserProfile) *UserProfile { c := *u; return &c }

func (m *memStore) FindByID(_ context.Context, id string) (*UserProfile, error) {
	if u, ok := m.users[id]; ok {
		return clone(u), nil
	}
	return nil, nil
}
func (m *memStore) FindByGoogleSub(_ context.Context, sub string) (*UserProfile, error) {
	for _, u := range m.users {
		if u.GoogleSub == sub || u.Id == sub {
			return clone(u), nil
		}
	}
	return nil, nil
}
func (m *memStore) FindByEmail(_ context.Context, email string) (*UserProfile, error) {
	for _, u := range m.users {
		if u.Email == email {
			return clone(u), nil
		}
	}
	return nil, nil
}
func (m *memStore) Insert(_ context.Context, u *UserProfile) error {
	for _, o := range m.users {
		if o.Id == u.Id || (u.Email != "" && o.Email == u.Email) {
			return errDuplicate
		}
	}
	m.users[u.Id] = clone(u)
	return nil
}
func (m *memStore) Update(_ context.Context, u *UserProfile) error {
	m.users[u.Id] = clone(u)
	return nil
}

var ctx = context.Background()

func google(sub, email string, verified bool) googleIdentity {
	return googleIdentity{Sub: sub, Email: email, Name: "G User", Picture: "http://pic", EmailVerified: verified}
}

func TestRegisterAndLogin(t *testing.T) {
	svc := &accountService{store: newMemStore()}
	u, err := svc.Register(ctx, "  Alex@Example.COM ", "correct horse", "Alex")
	if err != nil {
		t.Fatal(err)
	}
	if u.Email != "alex@example.com" || u.PasswordHash == "" || u.EmailVerified {
		t.Fatalf("unexpected user: %+v", u)
	}
	if _, err := svc.Register(ctx, "alex@example.com", "another password", "x"); err != errEmailTaken {
		t.Fatalf("duplicate email: got %v", err)
	}
	if _, err := svc.Register(ctx, "nope", "correct horse", ""); err != errInvalidEmail {
		t.Fatalf("bad email: got %v", err)
	}
	if _, err := svc.Register(ctx, "b@example.com", "short", ""); err != errWeakPassword {
		t.Fatalf("weak password: got %v", err)
	}
	if got, err := svc.Login(ctx, "ALEX@example.com", "correct horse"); err != nil || got.Id != u.Id {
		t.Fatalf("login: %v %+v", err, got)
	}
	if _, err := svc.Login(ctx, "alex@example.com", "wrong password"); err != errInvalidCredentials {
		t.Fatalf("wrong password: got %v", err)
	}
	if _, err := svc.Login(ctx, "ghost@example.com", "correct horse"); err != errInvalidCredentials {
		t.Fatalf("unknown email: got %v", err)
	}
}

func TestGoogleCreatesAccountWithStableID(t *testing.T) {
	svc := &accountService{store: newMemStore()}
	u, removed, err := svc.ResolveGoogle(ctx, google("1234567890", "Gee@Gmail.com", true))
	if err != nil || removed {
		t.Fatal(err, removed)
	}
	if u.Id != "1234567890" || u.Email != "gee@gmail.com" || !u.EmailVerified {
		t.Fatalf("unexpected: %+v", u)
	}
	again, _, _ := svc.ResolveGoogle(ctx, google("1234567890", "gee@gmail.com", true))
	if again.Id != u.Id {
		t.Fatal("second sign-in should return the same account")
	}
}

func TestLegacyGoogleProfileIsFoundBySubject(t *testing.T) {
	store := newMemStore()
	store.users["999"] = &UserProfile{Id: "999", Email: "old@gmail.com", Name: "Old"} // pre-linking shape
	svc := &accountService{store: store}
	u, _, err := svc.ResolveGoogle(ctx, google("999", "old@gmail.com", true))
	if err != nil || u.Id != "999" || len(store.users) != 1 {
		t.Fatalf("legacy profile not reused: %v %+v (%d users)", err, u, len(store.users))
	}
}

func TestGoogleLinksToExistingEmailAccountAndRemovesUnverifiedPassword(t *testing.T) {
	store := newMemStore()
	svc := &accountService{store: store}
	pw, _ := svc.Register(ctx, "me@example.com", "my password 1", "Me")

	u, removed, err := svc.ResolveGoogle(ctx, google("555", "me@example.com", true))
	if err != nil {
		t.Fatal(err)
	}
	if u.Id != pw.Id {
		t.Fatalf("expected the existing account (%s), got %s", pw.Id, u.Id)
	}
	if u.GoogleSub != "555" || !u.EmailVerified || u.PasswordHash != "" || !removed {
		t.Fatalf("link result wrong: %+v removed=%v", u, removed)
	}
	if len(store.users) != 1 {
		t.Fatalf("expected one account, have %d", len(store.users))
	}
	// the old (unverified) password no longer works...
	if _, err := svc.Login(ctx, "me@example.com", "my password 1"); err != errInvalidCredentials {
		t.Fatalf("unverified password should be gone: %v", err)
	}
	// ...and the Google identity now resolves straight to that account
	again, _, _ := svc.ResolveGoogle(ctx, google("555", "me@example.com", true))
	if again.Id != pw.Id {
		t.Fatal("linked Google identity should resolve to the original account")
	}
}

func TestGoogleLinkKeepsVerifiedPassword(t *testing.T) {
	store := newMemStore()
	svc := &accountService{store: store}
	g, _, _ := svc.ResolveGoogle(ctx, google("777", "v@example.com", true))
	if err := svc.SetPassword(ctx, g, "", "brand new pw"); err != nil {
		t.Fatal(err)
	}
	// signing in with the same Google account again must not touch the password
	again, removed, _ := svc.ResolveGoogle(ctx, google("777", "v@example.com", true))
	if removed || again.PasswordHash == "" {
		t.Fatal("verified account's password must survive Google sign-in")
	}
	if _, err := svc.Login(ctx, "v@example.com", "brand new pw"); err != nil {
		t.Fatalf("login with added password: %v", err)
	}
}

func TestGoogleUnverifiedEmailIsRejected(t *testing.T) {
	store := newMemStore()
	svc := &accountService{store: store}
	svc.Register(ctx, "victim@example.com", "attackers pw", "x")
	if _, _, err := svc.ResolveGoogle(ctx, google("1", "victim@example.com", false)); err != errGoogleUnverified {
		t.Fatalf("got %v", err)
	}
}

func TestRegisterCannotTakeOverGoogleAccount(t *testing.T) {
	svc := &accountService{store: newMemStore()}
	svc.ResolveGoogle(ctx, google("42", "owner@gmail.com", true))
	if _, err := svc.Register(ctx, "owner@gmail.com", "attacker pw 1", ""); err != errEmailTaken {
		t.Fatalf("got %v", err)
	}
}

func TestSetPasswordRules(t *testing.T) {
	svc := &accountService{store: newMemStore()}
	u, _ := svc.Register(ctx, "p@example.com", "first password", "")
	if err := svc.SetPassword(ctx, u, "wrong", "second password"); err != errWrongPassword {
		t.Fatalf("got %v", err)
	}
	if err := svc.SetPassword(ctx, u, "first password", "second password"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetPassword(ctx, u, "second password", "short"); err != errWeakPassword {
		t.Fatalf("got %v", err)
	}
}

func TestAppToken(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	u := &UserProfile{Id: "u1", Email: "a@b.co", Name: "A"}
	now := time.Now()
	tok, err := signAppToken(secret, u, now)
	if err != nil {
		t.Fatal(err)
	}
	c, err := parseAppToken(secret, tok, now.Add(time.Hour))
	if err != nil || c.Sub != "u1" || c.Email != "a@b.co" {
		t.Fatalf("%v %+v", err, c)
	}
	if _, err := parseAppToken(secret, tok, now.Add(tokenTTL+time.Minute)); err == nil {
		t.Fatal("expired token accepted")
	}
	if _, err := parseAppToken([]byte("a different secret, also 32 chars!"), tok, now); err == nil {
		t.Fatal("wrong secret accepted")
	}
	if _, err := parseAppToken(secret, tok[:len(tok)-2]+"xx", now); err == nil {
		t.Fatal("tampered token accepted")
	}
	if _, err := parseAppToken(secret, "eyJhbGciOiJub25lIn0.e30.", now); err == nil {
		t.Fatal("alg=none accepted")
	}
}

// --- HTTP level ---

func testApp(store userStore) *application {
	return &application{
		logger:    log.New(io.Discard, "", 0),
		accounts:  &accountService{store: store},
		jwtSecret: []byte("0123456789abcdef0123456789abcdef"),
		limiter:   newAttemptLimiter(3, time.Minute),
		verifyGoogle: func(_ context.Context, cred string) (googleIdentity, error) {
			switch cred {
			case "good-google":
				return google("777", "me@example.com", true), nil
			}
			return googleIdentity{}, http.ErrNoCookie
		},
	}
}

func call(t *testing.T, h http.Handler, method, path, token string, body any) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

func TestHTTPFlow(t *testing.T) {
	app := testApp(newMemStore())
	h := app.routes()

	rec, out := call(t, h, "POST", "/v1/auth/register", "", map[string]string{"email": "me@example.com", "password": "my password 1", "name": "Me"})
	if rec.Code != 201 || out["token"] == "" {
		t.Fatalf("register: %d %v", rec.Code, out)
	}
	userID := out["user"].(map[string]any)["id"]
	if _, leaked := out["user"].(map[string]any)["passwordHash"]; leaked {
		t.Fatal("password hash leaked")
	}

	rec, out = call(t, h, "POST", "/v1/auth/login", "", map[string]string{"email": "me@example.com", "password": "my password 1"})
	if rec.Code != 200 {
		t.Fatalf("login: %d %v", rec.Code, out)
	}
	token := out["token"].(string)

	if rec, out = call(t, h, "GET", "/v1/user", token, nil); rec.Code != 200 || out["id"] != userID {
		t.Fatalf("GET /v1/user with session token: %d %v", rec.Code, out)
	}
	if rec, _ = call(t, h, "GET", "/v1/user", "", nil); rec.Code != 401 {
		t.Fatalf("anonymous /v1/user: %d", rec.Code)
	}

	// signing in with Google links to the same account
	rec, out = call(t, h, "POST", "/v1/auth/google", "", map[string]string{"credential": "good-google"})
	if rec.Code != 200 || out["user"].(map[string]any)["id"] != userID || out["passwordRemoved"] != true {
		t.Fatalf("google link: %d %v", rec.Code, out)
	}
	// legacy clients that send the raw Google token keep working and hit the same account
	if rec, out = call(t, h, "GET", "/v1/user", "good-google", nil); rec.Code != 200 || out["id"] != userID {
		t.Fatalf("raw google token: %d %v", rec.Code, out)
	}
	if rec, _ = call(t, h, "POST", "/v1/auth/google", "", map[string]string{"credential": "bogus"}); rec.Code != 401 {
		t.Fatalf("bad google credential: %d", rec.Code)
	}
}

func TestLoginRateLimit(t *testing.T) {
	app := testApp(newMemStore())
	h := app.routes()
	call(t, h, "POST", "/v1/auth/register", "", map[string]string{"email": "r@example.com", "password": "right password"})
	for i := 0; i < 3; i++ {
		if rec, _ := call(t, h, "POST", "/v1/auth/login", "", map[string]string{"email": "r@example.com", "password": "bad"}); rec.Code != 401 {
			t.Fatalf("attempt %d: %d", i, rec.Code)
		}
	}
	if rec, _ := call(t, h, "POST", "/v1/auth/login", "", map[string]string{"email": "r@example.com", "password": "right password"}); rec.Code != 429 {
		t.Fatalf("expected lockout, got %d", rec.Code)
	}
}

func TestPasswordAuthDisabledWithoutSecret(t *testing.T) {
	app := testApp(newMemStore())
	app.jwtSecret = nil
	h := app.routes()
	if rec, _ := call(t, h, "POST", "/v1/auth/login", "", map[string]string{"email": "a@b.co", "password": "x"}); rec.Code != 503 {
		t.Fatalf("got %d", rec.Code)
	}
	// Google still works and falls back to returning the Google credential as the token
	rec, out := call(t, h, "POST", "/v1/auth/google", "", map[string]string{"credential": "good-google"})
	if rec.Code != 200 || out["token"] != "good-google" {
		t.Fatalf("%d %v", rec.Code, out)
	}
}
