package auth

import (
	"fmt"
	"github.com/33r01b/expense-tracker/internal/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type ContextKey string

var AccountUuidKey = "account_uuid"
var AccountUuidContextKey = ContextKey(AccountUuidKey)

type JWT struct {
	secretKey string
	lifetime  time.Duration
}

func NewJWT(cfg *config.SecurityConfig) *JWT {
	return &JWT{
		secretKey: cfg.JWTSecretKey,
		lifetime:  cfg.JWTLifetime,
	}
}

func (j *JWT) GenerateToken(accountUuid uuid.UUID) (*Token, error) {
	exp := time.Now().Add(j.lifetime).Unix()
	claims := jwt.MapClaims{
		AccountUuidKey: accountUuid.String(),
		"exp":          exp,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ts, err := token.SignedString([]byte(j.secretKey))
	if err != nil {
		return nil, err
	}

	return &Token{
		AccessToken: ts,
		TokenType:   "Bearer",
		Exp:         exp,
	}, nil
}

func (j *JWT) ParseToken(t string) (*jwt.Token, error) {
	return jwt.Parse(t, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(j.secretKey), nil
	})
}
