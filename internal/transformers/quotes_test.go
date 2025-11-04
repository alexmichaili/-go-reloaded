package transformers

import (
	"go-reloaded/internal/pipeline"
	"testing"
)

func TestSingleWordQuotes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "I am ' awesome ' -> I am 'awesome'",
			input:    "I am ' awesome '",
			expected: "I am 'awesome'",
		},
		{
			name:     "' great ' job -> 'great' job",
			input:    "' great ' job",
			expected: "'great' job",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := pipeline.Tokenize(tt.input)
			result := ProcessQuoteFormatting(tokens)
			output := pipeline.RejoinTokens(result)
			if output != tt.expected {
				t.Errorf("ProcessQuoteFormatting() = %q, want %q", output, tt.expected)
			}
		})
	}
}

func TestMultiWordQuotes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "He said ' Hello world ' -> He said 'Hello world'",
			input:    "He said ' Hello world '",
			expected: "He said 'Hello world'",
		},
		{
			name:     "The ' quick brown fox ' -> The 'quick brown fox'",
			input:    "The ' quick brown fox '",
			expected: "The 'quick brown fox'",
		},
		{
			name:     "As he said ' I am the most well-known person in the world ' -> As he said 'I am the most well-known person in the world'",
			input:    "As he said ' I am the most well-known person in the world '",
			expected: "As he said 'I am the most well-known person in the world'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := pipeline.Tokenize(tt.input)
			result := ProcessQuoteFormatting(tokens)
			output := pipeline.RejoinTokens(result)
			if output != tt.expected {
				t.Errorf("ProcessQuoteFormatting() = %q, want %q", output, tt.expected)
			}
		})
	}
}

func TestMultipleQuotePairs(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "He said ' Hello ' and then ' Goodbye ' -> He said 'Hello' and then 'Goodbye'",
			input:    "He said ' Hello ' and then ' Goodbye '",
			expected: "He said 'Hello' and then 'Goodbye'",
		},
		{
			name:     "' First quote ' and ' second quote ' here -> 'First quote' and 'second quote' here",
			input:    "' First quote ' and ' second quote ' here",
			expected: "'First quote' and 'second quote' here",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := pipeline.Tokenize(tt.input)
			result := ProcessQuoteFormatting(tokens)
			output := pipeline.RejoinTokens(result)
			if output != tt.expected {
				t.Errorf("ProcessQuoteFormatting() = %q, want %q", output, tt.expected)
			}
		})
	}
}

func TestUnmatchedQuotes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "unmatched quote should remain unchanged",
			input:    "He said ' Hello world",
			expected: "He said ' Hello world",
		},
		{
			name:     "single quote should remain unchanged",
			input:    "Just one ' quote here",
			expected: "Just one ' quote here",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := pipeline.Tokenize(tt.input)
			result := ProcessQuoteFormatting(tokens)
			output := pipeline.RejoinTokens(result)
			if output != tt.expected {
				t.Errorf("ProcessQuoteFormatting() = %q, want %q", output, tt.expected)
			}
		})
	}
}

func TestQuotesWithPunctuation(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "' Help me !' he shouted -> 'Help me!' he shouted",
			input:    "' Help me !' he shouted",
			expected: "'Help me!' he shouted",
		},
		{
			name:     "He shouted ' Help me ! ' and ran -> He shouted 'Help me!' and ran",
			input:    "He shouted ' Help me ! ' and ran",
			expected: "He shouted 'Help me!' and ran",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := pipeline.Tokenize(tt.input)
			result := ProcessQuoteFormatting(tokens)
			output := pipeline.RejoinTokens(result)
			if output != tt.expected {
				t.Errorf("ProcessQuoteFormatting() = %q, want %q", output, tt.expected)
			}
		})
	}
}

func TestNoQuotes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "no quotes should remain unchanged",
			input:    "Hello world without quotes",
			expected: "Hello world without quotes",
		},
		{
			name:     "apostrophes should remain unchanged",
			input:    "That's a good idea",
			expected: "That's a good idea",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := pipeline.Tokenize(tt.input)
			result := ProcessQuoteFormatting(tokens)
			output := pipeline.RejoinTokens(result)
			if output != tt.expected {
				t.Errorf("ProcessQuoteFormatting() = %q, want %q", output, tt.expected)
			}
		})
	}
}

func TestQuoteHelperFunctions(t *testing.T) {
	// Test FindQuotePairs
	text := "He said ' Hello world ' and then ' Goodbye '"
	tokens := pipeline.Tokenize(text)
	pairs := FindQuotePairs(tokens)
	
	if len(pairs) != 2 {
		t.Errorf("FindQuotePairs() found %d pairs, want 2", len(pairs))
	}
	
	// Test with unmatched quotes
	text2 := "He said ' Hello world"
	tokens2 := pipeline.Tokenize(text2)
	pairs2 := FindQuotePairs(tokens2)
	
	if len(pairs2) != 0 {
		t.Errorf("FindQuotePairs() found %d pairs for unmatched quotes, want 0", len(pairs2))
	}
}