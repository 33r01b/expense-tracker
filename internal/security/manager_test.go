package security

import (
	"errors"
	"github.com/33r01b/expense-tracker/internal/config"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func newTestManager() *Manager {
	return NewManager(&config.SecurityConfig{
		JWTSecretKey: "test-secret",
		JWTLifetime:  15 * time.Minute,
	})
}

func TestNewManager(t *testing.T) {
	m := newTestManager()
	if m == nil {
		t.Fatal("NewManager() returned nil")
	}
	if m.jwt == nil {
		t.Fatal("NewManager() returned manager with nil jwt")
	}
}

func TestManager_HashAndComparePassword(t *testing.T) {
	m := newTestManager()
	plain := "securePassword123!"

	hash, err := m.HashPassword(plain)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if hash == "" {
		t.Fatal("HashPassword() returned empty hash")
	}

	ok, err := m.ComparePassword(hash, plain)
	if err != nil {
		t.Fatalf("ComparePassword() error = %v", err)
	}
	if !ok {
		t.Fatal("ComparePassword() = false, want true")
	}

	ok, err = m.ComparePassword(hash, "wrong-password")
	if err != nil {
		t.Fatalf("ComparePassword() with wrong password error = %v", err)
	}
	if ok {
		t.Fatal("ComparePassword() = true for wrong password, want false")
	}
}

func TestManager_GenerateTokenAndParseToken(t *testing.T) {
	m := newTestManager()
	accountUUID := uuid.New()

	token, err := m.GenerateToken(accountUUID)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	if token == nil {
		t.Fatal("GenerateToken() returned nil token")
	}
	if token.AccessToken == "" {
		t.Fatal("GenerateToken() returned empty access token")
	}

	ctx, err := m.ParseToken(token.AccessToken)
	if err != nil {
		t.Fatalf("ParseToken() error = %v", err)
	}
	if ctx == nil {
		t.Fatal("ParseToken() returned nil context")
	}
	if ctx.AccountUuid != accountUUID {
		t.Fatalf("AccountUuid = %v, want %v", ctx.AccountUuid, accountUUID)
	}
}

func TestManager_ParseToken_ErrTokenParse(t *testing.T) {
	m := newTestManager()

	_, err := m.ParseToken("invalid.token.value")
	if err == nil {
		t.Fatal("ParseToken() error = nil, want not nil")
	}
	if !errors.Is(err, ErrTokenParse) {
		t.Fatalf("errors.Is(err, ErrTokenParse) = false, err = %v", err)
	}
}

func TestManager_ParseToken_ErrAccountUUIDParse(t *testing.T) {
	m := newTestManager()

	claims := jwt.MapClaims{
		"account_uuid": "not-a-uuid",
		"exp":          time.Now().Add(5 * time.Minute).Unix(),
	}
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := jwtToken.SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatalf("SignedString() error = %v", err)
	}

	_, err = m.ParseToken(signed)
	if err == nil {
		t.Fatal("ParseToken() error = nil, want not nil")
	}
	if !errors.Is(err, ErrAccountUUIDParse) {
		t.Fatalf("errors.Is(err, ErrAccountUUIDParse) = false, err = %v", err)
	}
}
