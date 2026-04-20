package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPasswordHashAndCheck(t *testing.T) {
	hash, err := HashPassword("correct-horse-battery-staple")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if hash == "" {
		t.Fatal("empty hash")
	}
	if err := CheckPassword(hash, "correct-horse-battery-staple"); err != nil {
		t.Errorf("check valid: %v", err)
	}
	if err := CheckPassword(hash, "wrong"); err == nil {
		t.Error("check invalid: expected error")
	}
}

func TestJWTIssueAndParse(t *testing.T) {
	m := NewJWTManager("test-secret", 5*time.Minute, time.Hour, "test")
	u := &User{
		ID:    uuid.New(),
		Email: "user@example.com",
		Role:  RoleCustomer,
	}
	tok, exp, err := m.IssueAccess(u)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if tok == "" {
		t.Fatal("empty token")
	}
	if time.Until(exp) <= 0 {
		t.Error("expiry in the past")
	}
	claims, err := m.ParseAccess(tok)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.UserID != u.ID {
		t.Errorf("user id mismatch: got %s, want %s", claims.UserID, u.ID)
	}
	if claims.Email != u.Email {
		t.Errorf("email mismatch: got %s, want %s", claims.Email, u.Email)
	}
	if claims.Role != u.Role {
		t.Errorf("role mismatch: got %s, want %s", claims.Role, u.Role)
	}
}

func TestRefreshTokenGeneration(t *testing.T) {
	p1, h1, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if p1 == "" || h1 == "" {
		t.Fatal("empty refresh token")
	}
	if p1 == h1 {
		t.Error("plain equals hash")
	}
	if HashRefreshToken(p1) != h1 {
		t.Error("hash function non-deterministic")
	}
	p2, _, _ := GenerateRefreshToken()
	if p1 == p2 {
		t.Error("refresh tokens collide")
	}
}

func TestValidEmail(t *testing.T) {
	cases := map[string]bool{
		"a@b.co":           true,
		"user@example.com": true,
		"":                 false,
		"no-at":            false,
		"@no-local.com":    false,
		"no-domain@":       false,
		"no-dot@domain":    false,
	}
	for in, want := range cases {
		if got := validEmail(in); got != want {
			t.Errorf("validEmail(%q) = %v, want %v", in, got, want)
		}
	}
}
