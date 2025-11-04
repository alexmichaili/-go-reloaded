package transformers

import (
	"go-reloaded/internal/pipeline"
	"reflect"
	"testing"
)

func TestVowelCorrection(t *testing.T) {
	tests := []struct {
		name     string
		input    []pipeline.Token
		expected []pipeline.Token
	}{
		{
			name: "a amazing -> an amazing",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "a"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "amazing"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "an"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "amazing"},
			},
		},
		{
			name: "a elephant -> an elephant",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "a"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "elephant"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "an"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "elephant"},
			},
		},
		{
			name: "a igloo -> an igloo",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "a"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "igloo"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "an"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "igloo"},
			},
		},
		{
			name: "a orange -> an orange",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "a"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "orange"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "an"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "orange"},
			},
		},
		{
			name: "a umbrella -> an umbrella",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "a"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "umbrella"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "an"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "umbrella"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProcessArticleCorrection(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ProcessArticleCorrection() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestHCorrection(t *testing.T) {
	tests := []struct {
		name     string
		input    []pipeline.Token
		expected []pipeline.Token
	}{
		{
			name: "a honest -> an honest",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "a"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "honest"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "an"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "honest"},
			},
		},
		{
			name: "a house -> an house",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "a"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "house"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "an"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "house"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProcessArticleCorrection(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ProcessArticleCorrection() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCaseSensitivity(t *testing.T) {
	tests := []struct {
		name     string
		input    []pipeline.Token
		expected []pipeline.Token
	}{
		{
			name: "A amazing -> An amazing",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "A"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "amazing"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "An"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "amazing"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProcessArticleCorrection(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ProcessArticleCorrection() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestNoCorrection(t *testing.T) {
	tests := []struct {
		name     string
		input    []pipeline.Token
		expected []pipeline.Token
	}{
		{
			name: "a cat -> a cat (no change)",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "a"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "cat"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "a"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "cat"},
			},
		},
		{
			name: "a dog -> a dog (no change)",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "a"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "dog"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "a"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "dog"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProcessArticleCorrection(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ProcessArticleCorrection() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestMultipleArticles(t *testing.T) {
	input := []pipeline.Token{
		{Type: pipeline.WORD, Value: "I"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "need"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "a"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "apple"},
		{Type: pipeline.PUNCTUATION, Value: ","},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "a"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "elephant"},
	}

	expected := []pipeline.Token{
		{Type: pipeline.WORD, Value: "I"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "need"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "an"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "apple"},
		{Type: pipeline.PUNCTUATION, Value: ","},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "an"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "elephant"},
	}

	result := ProcessArticleCorrection(input)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("ProcessArticleCorrection() = %v, want %v", result, expected)
	}
}

func TestMultipleArticlesWithHWords(t *testing.T) {
	// Test multiple articles including h-words
	text := "I need a apple, a elephant, a honest person, a house, and a umbrella"
	tokens := pipeline.Tokenize(text)
	result := ProcessArticleCorrection(tokens)
	corrected := pipeline.RejoinTokens(result)
	
	expected := "I need an apple, an elephant, an honest person, an house, and an umbrella"
	if corrected != expected {
		t.Errorf("ProcessArticleCorrection() = %q, want %q", corrected, expected)
	}
}

func TestHelperFunctions(t *testing.T) {
	// Test StartsWithVowelOrH
	vowelTests := []struct {
		word     string
		expected bool
	}{
		{"amazing", true},
		{"elephant", true},
		{"igloo", true},
		{"orange", true},
		{"umbrella", true},
		{"honest", true},
		{"house", true},
		{"cat", false},
		{"dog", false},
		{"", false},
	}

	for _, tt := range vowelTests {
		t.Run("StartsWithVowelOrH_"+tt.word, func(t *testing.T) {
			result := StartsWithVowelOrH(tt.word)
			if result != tt.expected {
				t.Errorf("StartsWithVowelOrH(%q) = %v, want %v", tt.word, result, tt.expected)
			}
		})
	}

	// Test IsArticle
	articleTests := []struct {
		word     string
		expected bool
	}{
		{"a", true},
		{"A", true},
		{"an", false},
		{"the", false},
		{"cat", false},
	}

	for _, tt := range articleTests {
		t.Run("IsArticle_"+tt.word, func(t *testing.T) {
			result := IsArticle(tt.word)
			if result != tt.expected {
				t.Errorf("IsArticle(%q) = %v, want %v", tt.word, result, tt.expected)
			}
		})
	}
}