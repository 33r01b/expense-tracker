package domain

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func strPtr(v string) *string {
	return &v
}

func TestNewExpense_Success(t *testing.T) {
	accountUUID := uuid.New()
	categoryUUID := uuid.New()
	spentAt := time.Now().UTC()

	e, err := NewExpense(1500, " Lunch ", strPtr("Business lunch"), accountUUID, &categoryUUID, spentAt)
	if err != nil {
		t.Fatalf("NewExpense() error = %v", err)
	}
	if e == nil {
		t.Fatal("NewExpense() returned nil expense")
	}
	if e.Name != "Lunch" {
		t.Errorf("Name = %q, want %q", e.Name, "Lunch")
	}
	if e.Amount != 1500 {
		t.Errorf("Amount = %d, want %d", e.Amount, 1500)
	}
	if e.AccountUuid != accountUUID {
		t.Errorf("AccountUuid = %v, want %v", e.AccountUuid, accountUUID)
	}
	if e.Description == nil || *e.Description != "Business lunch" {
		t.Errorf("Description = %v, want %q", e.Description, "Business lunch")
	}
}

func TestNewExpense_DescriptionNormalizationAndCopy(t *testing.T) {
	accountUUID := uuid.New()
	spentAt := time.Now().UTC()

	desc := "  note  "
	e, err := NewExpense(1000, "Lunch", &desc, accountUUID, nil, spentAt)
	if err != nil {
		t.Fatalf("NewExpense() error = %v", err)
	}
	if e.Description == nil || *e.Description != "note" {
		t.Fatalf("Description = %v, want %q", e.Description, "note")
	}

	desc = "changed outside"
	if e.Description == nil || *e.Description != "note" {
		t.Fatalf("Description should not change after source mutation, got %v", e.Description)
	}

	blank := "   "
	e2, err := NewExpense(1000, "Lunch", &blank, accountUUID, nil, spentAt)
	if err != nil {
		t.Fatalf("NewExpense() error = %v", err)
	}
	if e2.Description != nil {
		t.Fatalf("Description = %v, want nil for blank string", e2.Description)
	}
}

func TestNewExpense_Invariants(t *testing.T) {
	tests := []struct {
		name        string
		expenseName string
		accountUUID uuid.UUID
		wantErr     error
	}{
		{
			name:        "name required",
			expenseName: " ",
			accountUUID: uuid.New(),
			wantErr:     ErrExpenseNameRequired,
		},
		{
			name:        "account uuid required",
			expenseName: "Taxi",
			accountUUID: uuid.Nil,
			wantErr:     ErrExpenseAccountUUIDRequired,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			e, err := NewExpense(100, tt.expenseName, strPtr("desc"), tt.accountUUID, nil, time.Now().UTC())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewExpense() error = %v, want %v", err, tt.wantErr)
			}
			if e != nil {
				t.Fatalf("NewExpense() expense = %+v, want nil", e)
			}
		})
	}
}

func TestNewExpenseNotFoundErrorByUuid(t *testing.T) {
	id := uuid.New()
	err := NewExpenseNotFoundErrorByUuid(id)

	if err.Message == "" {
		t.Fatal("Message is empty")
	}
	if !strings.Contains(err.Message, id.String()) {
		t.Fatalf("Message = %q, expected to contain uuid %q", err.Message, id.String())
	}
}
