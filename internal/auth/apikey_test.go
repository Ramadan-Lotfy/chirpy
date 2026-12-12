package auth

import (
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	tests := []struct {
		name      string
		header    string
		want      string
		wantError bool
	}{
		{"valid header", "ApiKey abc123", "abc123", false},
		{"extra whitespace is trimmed", "ApiKey   abc123  ", "abc123", false},
		{"missing header", "", "", true},
		{"wrong scheme", "Bearer abc123", "", true},
		{"no key after prefix", "ApiKey ", "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			headers := http.Header{}
			if tc.header != "" {
				headers.Set("Authorization", tc.header)
			}

			got, err := GetAPIKey(headers)
			if tc.wantError {
				if err == nil {
					t.Errorf("expected an error, got key %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}