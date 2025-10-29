package tests

import (
	"reflect"
	"testing"
)

// TestNumberConversion tests hex and binary conversion
func TestNumberConversion(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "Hex conversion",
			input:    []string{"1E", "(hex)"},
			expected: []string{"30"},
		},
		{
			name:     "Binary conversion",
			input:    []string{"101", "(bin)"},
			expected: []string{"5"},
		},
		{
			name:     "Hex FF",
			input:    []string{"FF", "(hex)"},
			expected: []string{"255"},
		},
		{
			name:     "Invalid hex",
			input:    []string{"invalid", "(hex)"},
			expected: []string{"invalid"},
		},
		{
			name:     "No conversion needed",
			input:    []string{"hello", "world"},
			expected: []string{"hello", "world"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: Replace with actual number conversion function
			// result := numberStage.Process(tt.input)
			var result []string // Placeholder

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("NumberConversion(%v) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}
