package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrAccountFirstNameRequired    = errors.New("account first name is required")
	ErrAccountLastNameRequired     = errors.New("account last name is required")
	ErrAccountEmailRequired        = errors.New("account email is required")
	ErrAccountPasswordHashRequired = errors.New("account password hash is required")
)

type Account struct {
	Uuid         uuid.UUID
	FirstName    string
	LastName     string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewAccount(firstName, lastName, email, passwordHash string) (*Account, error) {
	firstName = strings.TrimSpace(firstName)
	if firstName == "" {
		return nil, ErrAccountFirstNameRequired
	}

	lastName = strings.TrimSpace(lastName)
	if lastName == "" {
		return nil, ErrAccountLastNameRequired
	}

	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return nil, ErrAccountEmailRequired
	}

	passwordHash = strings.TrimSpace(passwordHash)
	if passwordHash == "" {
		return nil, ErrAccountPasswordHashRequired
	}

	now := time.Now().UTC().Truncate(time.Microsecond)

	return &Account{
		Uuid:         uuid.New(),
		FirstName:    firstName,
		LastName:     lastName,
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

type AccountNotFoundError struct {
	Message string
}

func (e AccountNotFoundError) Error() string {
	return e.Message
}

type AccountAlreadyExistsError struct {
	Message string
}

func (e AccountAlreadyExistsError) Error() string {
	return e.Message
}

func NewAccountNotFoundErrorByUuid(uid uuid.UUID) AccountNotFoundError {
	return AccountNotFoundError{Message: fmt.Sprintf("account with uuid: %s not found", uid.String())}
}

func NewAccountNotFoundErrorByEmail(email string) AccountNotFoundError {
	return AccountNotFoundError{Message: fmt.Sprintf("account with email: %s not found", email)}
}

func NewAccountAlreadyExistsErrorByEmail(email string) AccountAlreadyExistsError {
	return AccountAlreadyExistsError{Message: fmt.Sprintf("account with email: %s already exists", email)}
}
