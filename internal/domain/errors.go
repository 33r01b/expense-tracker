package domain

import (
	"fmt"

	"github.com/google/uuid"
)

type AccountNotFoundError struct {
	Message string
}

func (e AccountNotFoundError) Error() string {
	return e.Message
}

func NewAccountNotFoundErrorByUuid(uid uuid.UUID) AccountNotFoundError {
	return AccountNotFoundError{Message: fmt.Sprintf("account with uuid: %s not found", uid.String())}
}

func NewAccountNotFoundErrorByEmail(email string) AccountNotFoundError {
	return AccountNotFoundError{Message: fmt.Sprintf("account with email: %s not found", email)}
}
