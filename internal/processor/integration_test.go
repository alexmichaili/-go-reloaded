package processor

import (
	"strings"
	"testing"
	"time"
)

func TestFullPipelineIntegration(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Case transformations from exercise",
			input:    "it (cap) was the best of times, it was the worst of times (up)",
			expected: "It was the best of times, it was the worst of TIMES",
		},
		{
			name:     "Number conversions from exercise",
			input:    "Simply add 42 (hex) and 10 (bin) and you will see the result is 68",
			expected: "Simply add 66 and 2 and you will see the result is 68",
		},
		{
			name:     "Article correction from exercise",
			input:    "There is no greater agony than bearing a untold story inside you",
			expected: "There is no greater agony than bearing an untold story inside you",
		},
		{
			name:     "Punctuation formatting from exercise",
			input:    "Punctuation tests are ... kinda boring ,what do you think ?",
			expected: "Punctuation tests are... kinda boring, what do you think?",
		},
		{
			name:     "Quote handling",
			input:    "As he said: ' I am the most well-known person in the world '",
			expected: "As he said: 'I am the most well-known person in the world'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ProcessText(tt.input)
			if err != nil {
				t.Errorf("ProcessText() error = %v", err)
				return
			}
			if result != tt.expected {
				t.Errorf("ProcessText() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestPipelineOrder(t *testing.T) {
	// Test that transformations are applied in the correct order
	// This test ensures article correction happens before other transformations
	input := "a amazing 42 (hex) story (up)"
	expected := "an amazing 66 STORY"
	
	result, err := ProcessText(input)
	if err != nil {
		t.Errorf("ProcessText() error = %v", err)
		return
	}
	if result != expected {
		t.Errorf("ProcessText() = %q, want %q", result, expected)
	}
}

func TestComplexIntegration(t *testing.T) {
	// Test multiple transformations in one text
	input := "it (cap) was a amazing FF (hex) story , with ' great quotes ' and punctuation !"
	expected := "It was an amazing 255 story, with 'great quotes' and punctuation!"
	
	result, err := ProcessText(input)
	if err != nil {
		t.Errorf("ProcessText() error = %v", err)
		return
	}
	if result != expected {
		t.Errorf("ProcessText() = %q, want %q", result, expected)
	}
}

func TestPunctuationBoundaries(t *testing.T) {
	// Test that case transformations do NOT stop at punctuation - they transform the specified number of words
	input := "it (cap) was the best of times, it was (up, 3) the worst of times"
	expected := "It was the best of TIMES, IT WAS the worst of times"
	
	result, err := ProcessText(input)
	if err != nil {
		t.Errorf("ProcessText() error = %v", err)
		return
	}
	if result != expected {
		t.Errorf("ProcessText() = %q, want %q", result, expected)
	}
}



func TestGoldenTestCases(t *testing.T) {
	// Test cases from our golden test set
	goldenTests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Mixed transformations with punctuation",
			input:    "The number A (hex) is great (up) ! Don't you think ?",
			expected: "The number 10 is GREAT! Don't you think?",
		},
		{
			name:     "Complex case transformation chain",
			input:    "this SENTENCE has (low, 2) mixed CASE problems (cap, 2)",
			expected: "this sentence has mixed Case Problems",
		},
		{
			name:     "Article correction with various vowels",
			input:    "I need a apple, a elephant, a igloo, a orange, and a umbrella",
			expected: "I need an apple, an elephant, an igloo, an orange, and an umbrella",
		},
		{
			name:     "Nested punctuation and quotes",
			input:    "He shouted ' Help me !' and then ran ...",
			expected: "He shouted 'Help me!' and then ran...",
		},
	}

	for _, tt := range goldenTests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ProcessText(tt.input)
			if err != nil {
				t.Errorf("ProcessText() error = %v", err)
				return
			}
			if result != tt.expected {
				t.Errorf("ProcessText() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestPerformance(t *testing.T) {
	// Test performance with a reasonably large text
	largeText := strings.Repeat("This is a test sentence with some (up) transformations and 42 (hex) numbers. ", 100)
	
	start := time.Now()
	_, err := ProcessText(largeText)
	duration := time.Since(start)
	
	if err != nil {
		t.Errorf("ProcessText() error = %v", err)
		return
	}
	
	// Should complete within reasonable time (1 second for this size)
	if duration > time.Second {
		t.Errorf("ProcessText() took too long: %v", duration)
	}
}

func TestPipelineStruct(t *testing.T) {
	// Test the Pipeline struct functionality
	pipeline := NewPipeline()
	if pipeline == nil {
		t.Error("NewPipeline() returned nil")
		return
	}
	
	input := "test (up) input"
	result, err := pipeline.RunPipeline(input)
	if err != nil {
		t.Errorf("RunPipeline() error = %v", err)
		return
	}
	
	expected := "TEST input"
	if result != expected {
		t.Errorf("RunPipeline() = %q, want %q", result, expected)
	}
}