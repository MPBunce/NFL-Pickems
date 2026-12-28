package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

const (
	tokenIssuer = "nfl-pickems"
	tokenTTL    = 7 * 24 * time.Hour
)

// appClaims are the claims in a session token issued by this API (HS256 JWT).
// name/email/picture are included so the frontend can display the user without another call.
type appClaims struct {
	Sub     string `json:"sub"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Picture string `json:"picture"`
	Iss     string `json:"iss"`
	Iat     int64  `json:"iat"`
	Exp     int64  `json:"exp"`
}

var b64 = base64.RawURLEncoding

func sign(secret []byte, signingInput string) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(signingInput))
	return b64.EncodeToString(mac.Sum(nil))
}

func signAppToken(secret []byte, u *UserProfile, now time.Time) (string, error) {
	if len(secret) == 0 {
		return "", errors.New("JWT secret not configured")
	}
	header, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	claims, err := json.Marshal(appClaims{
		Sub:     u.Id,
		Name:    u.Name,
		Email:   u.Email,
		Picture: u.ProfilePic,
		Iss:     tokenIssuer,
		Iat:     now.Unix(),
		Exp:     now.Add(tokenTTL).Unix(),
	})
	if err != nil {
		return "", err
	}
	input := b64.EncodeToString(header) + "." + b64.EncodeToString(claims)
	return input + "." + sign(secret, input), nil
}

// parseAppToken verifies the signature, issuer and expiry of a token issued by signAppToken.
// Anything else (including Google ID tokens) returns an error.
func parseAppToken(secret []byte, token string, now time.Time) (*appClaims, error) {
	if len(secret) == 0 {
		return nil, errors.New("JWT secret not configured")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed token")
	}
	rawHeader, err := b64.DecodeString(parts[0])
	if err != nil {
		return nil, errors.New("malformed token")
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(rawHeader, &header); err != nil || header.Alg != "HS256" {
		return nil, errors.New("unsupported token")
	}
	got, err := b64.DecodeString(parts[2])
	if err != nil {
		return nil, errors.New("malformed token")
	}
	want, _ := b64.DecodeString(sign(secret, parts[0]+"."+parts[1]))
	if !hmac.Equal(got, want) {
		return nil, errors.New("bad signature")
	}
	rawClaims, err := b64.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("malformed token")
	}
	var c appClaims
	if err := json.Unmarshal(rawClaims, &c); err != nil {
		return nil, errors.New("malformed token")
	}
	if c.Iss != tokenIssuer || c.Sub == "" {
		return nil, errors.New("invalid claims")
	}
	if now.Unix() >= c.Exp {
		return nil, errors.New("token expired")
	}
	return &c, nil
}
