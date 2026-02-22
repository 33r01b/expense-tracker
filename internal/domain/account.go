package domain

import (
	"time"

	"github.com/google/uuid"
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
