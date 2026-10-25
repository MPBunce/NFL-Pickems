package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"

	"google.golang.org/api/idtoken"
)

// verifyToken validates the Google ID token in the Authorization header
// (signature, expiry and audience) and returns its payload.
// The audience is taken from the GOOGLE_CLIENT_ID env variable.
func verifyToken(r *http.Request) (*idtoken.Payload, error) {
	token := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if token == "" {
		return nil, errors.New("missing token")
	}
	audience := os.Getenv("GOOGLE_CLIENT_ID")
	if audience == "" {
		return nil, errors.New("GOOGLE_CLIENT_ID is not set")
	}
	return idtoken.Validate(context.Background(), token, audience)
}

func claim(p *idtoken.Payload, key string) string {
	s, _ := p.Claims[key].(string)
	return s
}
