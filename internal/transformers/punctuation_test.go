package transformers

import (
	"go-reloaded/internal/pipeline"
	"testing"
)

func TestBasicPunctuationSpacing(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Hello , world -> Hello, world",
			input:    "Hello , world",
			expected: "Hello, world",
		},
		{
			name:     "What ?Really -> What? Really",
			input:    "What ?Really",
			expected: "What? Really",
		},
		{
			name:     "Yes !That's right -> Yes! That's right",
			input:    "Yes !That's right",
			expected: "Yes! That's right",
		},
		{
			name:     "Hello : world -> Hello: world",
			input:    "Hello : world",
			expected: "Hello: world",
		},
		{
			name:     "End of sentence . -> End of sentence.",
			input:    "End of sentence .",
			expected: "End of sentence.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := pipeline.Tokenize(tt.input)
			result := ProcessPunctuationFormatting(tokens)
			output := pipeline.RejoinTokens(result)
			if output != tt.expected {
				t.Errorf("ProcessPunctuationFormatting() = %q, want %q", output, tt.expected)
			}
		})
	}
}

func TestPunctuationGroups(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "I was thinking ... maybe -> I was thinking... maybe",
			input:    "I was thinking ... maybe",
			expected: "I was thinking... maybe",
		},
		{
			name:     "Really !?That's crazy -> Really!? That's crazy",
			input:    "Really !?That's crazy",
			expected: "Really!? That's crazy",
		},
		{
			name:     "BAMM !! -> BAMM!!",
			input:    "BAMM !!",
			expected: "BAMM!!",
		},
		{
			name:     "What ??? -> What???",
			input:    "What ???",
			expected: "What???",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := pipeline.Tokenize(tt.input)
			result := ProcessPunctuationFormatting(tokens)
			output := pipeline.RejoinTokens(result)
			if output != tt.expected {
				t.Errorf("ProcessPunctuationFormatting() = %q, want %q", output, tt.expected)
			}
		})
	}
}

func TestMultiplePunctuation(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "there ,and then BAMM !! -> there, and then BAMM!!",
			input:    "there ,and then BAMM !!",
			expected: "there, and then BAMM!!",
		},
		{
			name:     "Hello , world ! How are you ? -> Hello, world! How are you?",
			input:    "Hello , world ! How are you ?",
			expected: "Hello, world! How are you?",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := pipeline.Tokenize(tt.input)
			result := ProcessPunctuationFormatting(tokens)
			output := pipeline.RejoinTokens(result)
			if output != tt.expected {
				t.Errorf("ProcessPunctuationFormatting() = %q, want %q", output, tt.expected)
			}
		})
	}
}

func TestSentenceEnding(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "End of text .",
			input:    "End of text .",
			expected: "End of text.",
		},
		{
			name:     "Question ?",
			input:    "Question ?",
			expected: "Question?",
		},
		{
			name:     "Exclamation !",
			input:    "Exclamation !",
			expected: "Exclamation!",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := pipeline.Tokenize(tt.input)
			result := ProcessPunctuationFormatting(tokens)
			output := pipeline.RejoinTokens(result)
			if output != tt.expected {
				t.Errorf("ProcessPunctuationFormatting() = %q, want %q", output, tt.expected)
			}
		})
	}
}

func TestMixedPunctuation(t *testing.T) {
	// Test from exercise: "Punctuation tests are ... kinda boring ,what do you think ?"
	input := "Punctuation tests are ... kinda boring ,what do you think ?"
	expected := "Punctuation tests are... kinda boring, what do you think?"
	
	tokens := pipeline.Tokenize(input)
	result := ProcessPunctuationFormatting(tokens)
	output := pipeline.RejoinTokens(result)
	
	if output != expected {
		t.Errorf("ProcessPunctuationFormatting() = %q, want %q", output, expected)
	}
}

func TestNoChangesNeeded(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Already correct punctuation",
			input:    "Hello, world! How are you?",
			expected: "Hello, world! How are you?",
		},
		{
			name:     "No punctuation",
			input:    "Hello world",
			expected: "Hello world",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := pipeline.Tokenize(tt.input)
			result := ProcessPunctuationFormatting(tokens)
			output := pipeline.RejoinTokens(result)
			if output != tt.expected {
				t.Errorf("ProcessPunctuationFormatting() = %q, want %q", output, tt.expected)
			}
		})
	}
}

func TestPunctuationHelperFunctions(t *testing.T) {
	// Test IsPunctuation
	punctuationTests := []struct {
		char     rune
		expected bool
	}{
		{'.', true},
		{',', true},
		{'!', true},
		{'?', true},
		{':', true},
		{';', true},
		{'a', false},
		{' ', false},
		{'1', false},
	}

	for _, tt := range punctuationTests {
		t.Run("IsPunctuation_"+string(tt.char), func(t *testing.T) {
			result := IsPunctuation(tt.char)
			if result != tt.expected {
				t.Errorf("IsPunctuation(%c) = %v, want %v", tt.char, result, tt.expected)
			}
		})
	}
}