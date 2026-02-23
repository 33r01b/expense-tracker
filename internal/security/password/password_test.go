package password

import (
	"testing"
)

func TestHash(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{
			name:     "Valid password",
			password: "securePassword123!",
			wantErr:  false,
		},
		{
			name:     "Empty password",
			password: "",
			wantErr:  false,
		},
		{
			name:     "Short password",
			password: "a",
			wantErr:  false,
		},
		{
			name:     "Long password",
			password: "averyveryverylongpasswordthatstretchesbeyondnormal",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Hash(tt.password)
			if (err != nil) != tt.wantErr {
				t.Errorf("Hash() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got == "" {
				t.Errorf("Hash() returned empty encoded hash")
			}
		})
	}
}

func TestCompare(t *testing.T) {
	correctPassword := "password123"
	correctHash, err := Hash(correctPassword)
	if err != nil {
		t.Errorf("failed to hash password: %v", err)
	}

	tests := []struct {
		name        string
		storedHash  string
		inputPass   string
		expectedRes bool
		wantErr     bool
	}{
		{
			name:        "Valid comparison",
			storedHash:  correctHash,
			inputPass:   correctPassword,
			expectedRes: true,
			wantErr:     false,
		},
		{
			name:        "Invalid hash format",
			storedHash:  "invalidFormattedHash",
			inputPass:   "password123",
			expectedRes: false,
			wantErr:     true,
		},
		{
			name:        "Incorrect password",
			storedHash:  "$argon2id$v=19$m=65536,t=3,p=2$c29tZXNhbHQ$49xsfmEsEfKbJQ6B49gxkQ",
			inputPass:   "wrongPassword",
			expectedRes: false,
			wantErr:     false,
		},
		{
			name:        "Empty strings",
			storedHash:  "",
			inputPass:   "",
			expectedRes: false,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := Compare(tt.storedHash, tt.inputPass)
			if (err != nil) != tt.wantErr {
				t.Errorf("Compare() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if res != tt.expectedRes {
				t.Errorf("Compare() = %v, expected %v", res, tt.expectedRes)
			}
		})
	}
}
