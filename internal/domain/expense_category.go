package domain

import (
	"time"

	"github.com/google/uuid"
)

type ExpenseCategory struct {
	Uuid        uuid.UUID
	Name        string
	Description string
	AccountUuid uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
