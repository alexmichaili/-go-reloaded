package tests

import (
	"reflect"
	"testing"
)

// TestQuoteNormalization tests quote spacing and pairing
func TestQuoteNormalization(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "Simple quote",
			input:    []string{"I", "said", "'", "hello", "'"},
			expected: []string{"I", "said", "'hello'"},
		},
		{
			name:     "Quote at start",
			input:    []string{"'", "amazing", "'", "work"},
			expected: []string{"'amazing'", "work"},
		},
		{
			name:     "Multiple words in quotes",
			input:    []string{"She", "said", "'", "hi", "there", "'"},
			expected: []string{"She", "said", "'hi there'"},
		},
		{
			name:     "No quotes",
			input:    []string{"hello", "world"},
			expected: []string{"hello", "world"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: Replace with actual quote normalization function
			// result := quoteStage.Process(tt.input)
			var result []string // Placeholder

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("QuoteNormalization(%v) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}
