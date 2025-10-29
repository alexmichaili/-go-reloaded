package tests

import (
	"reflect"
	"testing"
)

// TestTokenizer tests the tokenizer implementation
func TestTokenizer(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "Basic tokenization",
			input:    "Hello, world (up)!",
			expected: []string{"Hello", ",", "world", "(up)", "!"},
		},
		{
			name:     "Hex annotation",
			input:    "1E (hex) files",
			expected: []string{"1E", "(hex)", "files"},
		},
		{
			name:     "Multiple annotations",
			input:    "test (cap, 2) words",
			expected: []string{"test", "(cap,", "2)", "words"},
		},
		{
			name:     "Punctuation separation",
			input:    "Hello... world!",
			expected: []string{"Hello", ".", ".", ".", "world", "!"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: Replace with actual tokenizer function
			// result := tokenizer.Tokenize(tt.input)
			var result []string // Placeholder

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Tokenize(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}
