package domain

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestNewExpenseCategory_Success(t *testing.T) {
	accountUUID := uuid.New()

	c, err := NewExpenseCategory(" Food ", strPtr("Everyday meals"), accountUUID)
	if err != nil {
		t.Fatalf("NewExpenseCategory() error = %v", err)
	}
	if c == nil {
		t.Fatal("NewExpenseCategory() returned nil category")
	}

	if c.Uuid == uuid.Nil {
		t.Fatal("Uuid must be non-zero")
	}
	if c.Name != "Food" {
		t.Errorf("Name = %q, want %q", c.Name, "Food")
	}
	if c.Description == nil || *c.Description != "Everyday meals" {
		t.Errorf("Description = %v, want %q", c.Description, "Everyday meals")
	}
	if c.AccountUuid != accountUUID {
		t.Errorf("AccountUuid = %v, want %v", c.AccountUuid, accountUUID)
	}
	if c.CreatedAt.IsZero() {
		t.Fatal("CreatedAt must be non-zero")
	}
	if c.UpdatedAt.IsZero() {
		t.Fatal("UpdatedAt must be non-zero")
	}
}

func TestNewExpenseCategory_Invariants(t *testing.T) {
	tests := []struct {
		name        string
		categoryName string
		accountUUID uuid.UUID
		wantErr     error
	}{
		{
			name:        "name required",
			categoryName: " ",
			accountUUID: uuid.New(),
			wantErr:     ErrExpenseCategoryNameRequired,
		},
		{
			name:        "account uuid required",
			categoryName: "Food",
			accountUUID: uuid.Nil,
			wantErr:     ErrExpenseCategoryAccountUUIDRequired,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			c, err := NewExpenseCategory(tt.categoryName, strPtr("desc"), tt.accountUUID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewExpenseCategory() error = %v, want %v", err, tt.wantErr)
			}
			if c != nil {
				t.Fatalf("NewExpenseCategory() category = %+v, want nil", c)
			}
		})
	}
}

func TestNewExpenseCategoryNotFoundErrorByUuid(t *testing.T) {
	id := uuid.New()
	err := NewExpenseCategoryNotFoundErrorByUuid(id)

	if err.Message == "" {
		t.Fatal("Message is empty")
	}
	if !strings.Contains(err.Message, id.String()) {
		t.Fatalf("Message = %q, expected to contain uuid %q", err.Message, id.String())
	}
}
