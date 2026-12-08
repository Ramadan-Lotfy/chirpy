package main

import "testing"

func TestCleanProfanity(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "replaces lowercase profane word",
			input: "This is a kerfuffle opinion",
			want:  "This is a **** opinion",
		},
		{
			name:  "replaces uppercase and mixed-case words",
			input: "SHARBERT and Fornax",
			want:  "**** and ****",
		},
		{
			name:  "replaces multiple profane words",
			input: "kerfuffle sharbert fornax",
			want:  "**** **** ****",
		},
		{
			name:  "does not replace word with punctuation",
			input: "Sharbert! stays",
			want:  "Sharbert! stays",
		},
		{
			name:  "leaves clean text unchanged",
			input: "nothing bad here",
			want:  "nothing bad here",
		},
		{
			name:  "empty string",
			input: "",
			want:  "",
		},
		{
			name:  "keeps original casing of clean words",
			input: "Hello World kerfuffle",
			want:  "Hello World ****",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := cleanProfanity(tc.input)
			if got != tc.want {
				t.Errorf("cleanProfanity(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}