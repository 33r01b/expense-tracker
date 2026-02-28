package domain

import (
	"time"

	"github.com/google/uuid"
)

type Expense struct {
	Uuid         uuid.UUID
	Amount       uint64 // in cents
	Name         string
	Description  string
	AccountUuid  uuid.UUID
	CategoryUuid *uuid.UUID
	SpentAt      time.Time // day
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
