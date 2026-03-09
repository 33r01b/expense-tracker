package auth

import (
	"github.com/33r01b/expense-tracker/internal/config"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestNewJWT(t *testing.T) {
	cfg := &config.SecurityConfig{
		JWTSecretKey: "test-secret",
		JWTLifetime:  15 * time.Minute,
	}

	j := NewJWT(cfg)
	if j == nil {
		t.Fatal("NewJWT() returned nil")
	}
	if j.secretKey != cfg.JWTSecretKey {
		t.Fatalf("secretKey = %q, want %q", j.secretKey, cfg.JWTSecretKey)
	}
	if j.lifetime != cfg.JWTLifetime {
		t.Fatalf("lifetime = %v, want %v", j.lifetime, cfg.JWTLifetime)
	}
}

func TestJWT_GenerateTokenAndParseToken(t *testing.T) {
	j := &JWT{
		secretKey: "test-secret",
		lifetime:  5 * time.Minute,
	}
	accountUUID := uuid.New()

	generatedToken, err := j.GenerateToken(accountUUID)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	if generatedToken == nil {
		t.Fatal("GenerateToken() returned nil token")
	}
	if generatedToken.AccessToken == "" {
		t.Fatal("GenerateToken() returned empty access token")
	}
	if generatedToken.TokenType != "Bearer" {
		t.Fatalf("TokenType = %q, want %q", generatedToken.TokenType, "Bearer")
	}

	token, err := j.ParseToken(generatedToken.AccessToken)
	if err != nil {
		t.Fatalf("ParseToken() error = %v", err)
	}
	if token == nil {
		t.Fatal("ParseToken() returned nil token")
	}
	if !token.Valid {
		t.Fatal("token is invalid")
	}

	if generatedToken.Exp <= 0 {
		t.Fatal("GenerateToken() exp less than or equal 0")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatalf("claims type = %T, want jwt.MapClaims", token.Claims)
	}

	gotUUID, ok := claims["account_uuid"].(string)
	if !ok {
		t.Fatalf("account_uuid claim type = %T, want string", claims["account_uuid"])
	}
	if gotUUID != accountUUID.String() {
		t.Fatalf("account_uuid = %q, want %q", gotUUID, accountUUID.String())
	}

	expFloat, ok := claims["exp"].(float64)
	if !ok {
		t.Fatalf("exp claim type = %T, want float64", claims["exp"])
	}
	if int64(expFloat) <= time.Now().Unix() {
		t.Fatalf("exp = %v, want value in the future", int64(expFloat))
	}
}

func TestJWT_ParseToken_InvalidSecret(t *testing.T) {
	accountUUID := uuid.New()

	generator := &JWT{
		secretKey: "secret-1",
		lifetime:  5 * time.Minute,
	}
	generatedToken, err := generator.GenerateToken(accountUUID)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	parser := &JWT{
		secretKey: "secret-2",
		lifetime:  5 * time.Minute,
	}
	token, err := parser.ParseToken(generatedToken.AccessToken)
	if err == nil {
		t.Fatalf("ParseToken() error = nil, want not nil; token = %+v", token)
	}
}
