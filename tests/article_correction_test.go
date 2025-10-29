package tests

import (
	"reflect"
	"testing"
)

// TestArticleCorrection tests a/an correction
func TestArticleCorrection(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "A before vowel",
			input:    []string{"a", "apple"},
			expected: []string{"an", "apple"},
		},
		{
			name:     "A before h",
			input:    []string{"A", "honest"},
			expected: []string{"An", "honest"},
		},
		{
			name:     "A before consonant",
			input:    []string{"a", "cat"},
			expected: []string{"a", "cat"},
		},
		{
			name:     "A before u sound",
			input:    []string{"a", "university"},
			expected: []string{"a", "university"},
		},
		{
			name:     "Multiple words",
			input:    []string{"There", "was", "a", "elephant"},
			expected: []string{"There", "was", "an", "elephant"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: Replace with actual article correction function
			// result := articleStage.Process(tt.input)
			var result []string // Placeholder

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ArticleCorrection(%v) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}
