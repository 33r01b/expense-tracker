package domain

import (
	"errors"
	"testing"
)

func TestNewAccount_Success(t *testing.T) {
	a, err := NewAccount(" John ", " Doe ", " john.doe@test.com ", " hash ")
	if err != nil {
		t.Fatalf("NewAccount() error = %v", err)
	}
	if a == nil {
		t.Fatal("NewAccount() returned nil account")
	}

	if a.Uuid.String() == "00000000-0000-0000-0000-000000000000" {
		t.Fatal("Uuid must be non-zero")
	}
	if a.FirstName != "John" {
		t.Errorf("FirstName = %q, want %q", a.FirstName, "John")
	}
	if a.LastName != "Doe" {
		t.Errorf("LastName = %q, want %q", a.LastName, "Doe")
	}
	if a.Email != "john.doe@test.com" {
		t.Errorf("Email = %q, want %q", a.Email, "john.doe@test.com")
	}
	if a.PasswordHash != "hash" {
		t.Errorf("PasswordHash = %q, want %q", a.PasswordHash, "hash")
	}
	if a.CreatedAt.IsZero() {
		t.Fatal("CreatedAt must be non-zero")
	}
	if a.UpdatedAt.IsZero() {
		t.Fatal("UpdatedAt must be non-zero")
	}
	if !a.CreatedAt.Equal(a.UpdatedAt) {
		t.Errorf("CreatedAt = %v, UpdatedAt = %v, want equal timestamps", a.CreatedAt, a.UpdatedAt)
	}
}

func TestNewAccount_Invariants(t *testing.T) {
	tests := []struct {
		name         string
		firstName    string
		lastName     string
		email        string
		passwordHash string
		wantErr      error
	}{
		{
			name:         "first name required",
			firstName:    " ",
			lastName:     "Doe",
			email:        "john@test.com",
			passwordHash: "hash",
			wantErr:      ErrAccountFirstNameRequired,
		},
		{
			name:         "last name required",
			firstName:    "John",
			lastName:     " ",
			email:        "john@test.com",
			passwordHash: "hash",
			wantErr:      ErrAccountLastNameRequired,
		},
		{
			name:         "email required",
			firstName:    "John",
			lastName:     "Doe",
			email:        " ",
			passwordHash: "hash",
			wantErr:      ErrAccountEmailRequired,
		},
		{
			name:         "password hash required",
			firstName:    "John",
			lastName:     "Doe",
			email:        "john@test.com",
			passwordHash: " ",
			wantErr:      ErrAccountPasswordHashRequired,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			a, err := NewAccount(tt.firstName, tt.lastName, tt.email, tt.passwordHash)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewAccount() error = %v, want %v", err, tt.wantErr)
			}
			if a != nil {
				t.Fatalf("NewAccount() account = %+v, want nil", a)
			}
		})
	}
}
