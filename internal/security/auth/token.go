package auth

import "github.com/google/uuid"

type Token struct {
	AccessToken string
	TokenType   string
	Exp         int64
}

type Context struct {
	AccountUuid uuid.UUID
}
