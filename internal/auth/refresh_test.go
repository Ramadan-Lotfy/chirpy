package auth

import "testing"

func TestMakeRefreshToken(t *testing.T) {
	a := MakeRefreshToken()
	b := MakeRefreshToken()

	if len(a) != 64 {
		t.Errorf("token length = %d, want 64", len(a))
	}
	if a == b {
		t.Error("two refresh tokens should not be equal")
	}
}