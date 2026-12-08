package auth

import "testing"

func TestHashAndCheckPassword(t *testing.T) {
	tests := []struct {
		name          string
		password      string
		checkPassword string
		wantMatch     bool
	}{
		{"correct password", "04234", "04234", true},
		{"wrong password", "04234", "wrong", false},
		{"empty password does not match", "04234", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			hash, err := HashPassword(tc.password)
			if err != nil {
				t.Fatalf("HashPassword error: %v", err)
			}

			match, err := CheckPasswordHash(tc.checkPassword, hash)
			if err != nil {
				t.Fatalf("CheckPasswordHash error: %v", err)
			}
			if match != tc.wantMatch {
				t.Errorf("match = %v, want %v", match, tc.wantMatch)
			}
		})
	}
}

func TestCheckPasswordHashInvalidHash(t *testing.T) {
	match, err := CheckPasswordHash("04234", "unset")
	if err == nil {
		t.Error("expected an error for an invalid hash, got nil")
	}
	if match {
		t.Error("expected no match for an invalid hash")
	}
}