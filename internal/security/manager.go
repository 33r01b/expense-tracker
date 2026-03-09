package security

import (
	"errors"
	"fmt"
	"github.com/33r01b/expense-tracker/internal/config"
	"github.com/33r01b/expense-tracker/internal/security/auth"
	"github.com/33r01b/expense-tracker/internal/security/password"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Manager struct {
	jwt *auth.JWT
}

var (
	ErrTokenParse         = errors.New("failed to parse token")
	ErrInvalidToken       = errors.New("token is invalid")
	ErrInvalidTokenClaims = errors.New("token claims are invalid")
	ErrAccountUUIDClaim   = errors.New("account uuid claim is invalid")
	ErrAccountUUIDParse   = errors.New("failed to parse account uuid")
)

func NewManager(cfg *config.SecurityConfig) *Manager {
	return &Manager{jwt: auth.NewJWT(cfg)}
}

func (s *Manager) HashPassword(plainPassword string) (string, error) {
	return password.Hash(plainPassword)
}

func (s *Manager) ComparePassword(encodedHash, plainPassword string) (bool, error) {
	return password.Compare(encodedHash, plainPassword)
}

func (s *Manager) GenerateToken(accountUuid uuid.UUID) (*auth.Token, error) {
	return s.jwt.GenerateToken(accountUuid)
}

func (s *Manager) ParseToken(t string) (*auth.Context, error) {
	token, err := s.jwt.ParseToken(t)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTokenParse, err)
	}

	if !token.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrInvalidTokenClaims
	}

	uid, ok := claims[auth.AccountUuidKey].(string)
	if !ok {
		return nil, ErrAccountUUIDClaim
	}

	accountUuid, err := uuid.Parse(uid)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrAccountUUIDParse, err)
	}

	return &auth.Context{AccountUuid: accountUuid}, nil
}
