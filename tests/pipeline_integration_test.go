package tests

import (
	"go-reloaded/pkg/pipeline"
	"testing"
)

func TestPipelineIntegration(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Complete example",
			input:    "It was 1E (hex) files , a amazing moment (cap, 4) , when she shouted ' hello ' (up) and punctuation tests are ... kinda boring ,what do you think ?",
			expected: "It was 30 Files, An Amazing Moment, when she shouted 'HELLO' and punctuation tests are... kinda boring, what do you think?",
		},
		{
			name:     "Hex conversion",
			input:    "1E (hex) files",
			expected: "30 files",
		},
		{
			name:     "Binary conversion",
			input:    "1010 (bin) in decimal",
			expected: "10 in decimal",
		},
		{
			name:     "Article correction",
			input:    "a apple",
			expected: "an apple",
		},
		{
			name:     "Case transformations",
			input:    "hello (up) world (low) Test (cap)",
			expected: "HELLO world Test",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := pipeline.Process(tt.input)
			if result != tt.expected {
				t.Errorf("Process(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}