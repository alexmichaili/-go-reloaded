package transformers

import (
	"go-reloaded/internal/pipeline"
	"reflect"
	"testing"
)

func TestSingleWordUppercase(t *testing.T) {
	tests := []struct {
		name     string
		input    []pipeline.Token
		expected []pipeline.Token
	}{
		{
			name: "go (up) -> GO",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "go"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.MODIFIER, Value: "(up)"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "GO"},
			},
		},
		{
			name: "times (up) -> TIMES",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "times"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.MODIFIER, Value: "(up)"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "TIMES"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProcessCaseTransformations(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ProcessCaseTransformations() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSingleWordLowercase(t *testing.T) {
	tests := []struct {
		name     string
		input    []pipeline.Token
		expected []pipeline.Token
	}{
		{
			name: "SHOUTING (low) -> shouting",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "SHOUTING"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.MODIFIER, Value: "(low)"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "shouting"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProcessCaseTransformations(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ProcessCaseTransformations() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSingleWordCapitalize(t *testing.T) {
	tests := []struct {
		name     string
		input    []pipeline.Token
		expected []pipeline.Token
	}{
		{
			name: "bridge (cap) -> Bridge",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "bridge"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.MODIFIER, Value: "(cap)"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "Bridge"},
			},
		},
		{
			name: "it (cap) -> It",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "it"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.MODIFIER, Value: "(cap)"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "It"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProcessCaseTransformations(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ProcessCaseTransformations() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestMultiWordTransformations(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "this is exciting (up, 2) -> this IS EXCITING",
			input:    "this is exciting (up, 2)",
			expected: "this IS EXCITING",
		},
		{
			name:     "welcome to the bridge (cap, 4) -> Welcome To The Bridge",
			input:    "welcome to the bridge (cap, 4)",
			expected: "Welcome To The Bridge",
		},
		{
			name:     "IT WAS THE (low, 3) winter -> it was the winter",
			input:    "IT WAS THE (low, 3) winter",
			expected: "it was the winter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := pipeline.Tokenize(tt.input)
			result := ProcessCaseTransformations(tokens)
			output := pipeline.RejoinTokens(result)
			if output != tt.expected {
				t.Errorf("ProcessCaseTransformations() = %q, want %q", output, tt.expected)
			}
		})
	}
}

func TestPunctuationBoundaries(t *testing.T) {
	// Test case: transformations should NOT stop at punctuation - they transform the specified number of words
	input := "it (cap) was the best of times, it was (up, 3) the worst of times"
	expected := "It was the best of TIMES, IT WAS the worst of times"
	
	tokens := pipeline.Tokenize(input)
	result := ProcessCaseTransformations(tokens)
	output := pipeline.RejoinTokens(result)
	
	if output != expected {
		t.Errorf("ProcessCaseTransformations() = %q, want %q", output, expected)
	}
}

func TestInvalidCount(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "invalid count should remain unchanged",
			input:    "hello (up, abc) world",
			expected: "hello (up, abc) world",
		},
		{
			name:     "zero count should remain unchanged",
			input:    "hello (up, 0) world",
			expected: "hello (up, 0) world",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := pipeline.Tokenize(tt.input)
			result := ProcessCaseTransformations(tokens)
			output := pipeline.RejoinTokens(result)
			if output != tt.expected {
				t.Errorf("ProcessCaseTransformations() = %q, want %q", output, tt.expected)
			}
		})
	}
}

func TestEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "no transformation needed",
			input:    "hello world",
			expected: "hello world",
		},
		{
			name:     "count exceeds available words",
			input:    "hello (up, 5) world",
			expected: "HELLO world",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := pipeline.Tokenize(tt.input)
			result := ProcessCaseTransformations(tokens)
			output := pipeline.RejoinTokens(result)
			if output != tt.expected {
				t.Errorf("ProcessCaseTransformations() = %q, want %q", output, tt.expected)
			}
		})
	}
}

func TestCaseHelperFunctions(t *testing.T) {
	// Test ApplyUppercase
	if result := ApplyUppercase("hello"); result != "HELLO" {
		t.Errorf("ApplyUppercase(\"hello\") = %q, want \"HELLO\"", result)
	}

	// Test ApplyLowercase
	if result := ApplyLowercase("HELLO"); result != "hello" {
		t.Errorf("ApplyLowercase(\"HELLO\") = %q, want \"hello\"", result)
	}

	// Test ApplyCapitalize
	if result := ApplyCapitalize("hello"); result != "Hello" {
		t.Errorf("ApplyCapitalize(\"hello\") = %q, want \"Hello\"", result)
	}

	// Test ParseTransformationCount
	tests := []struct {
		input       string
		expectedOp  string
		expectedNum int
		hasError    bool
	}{
		{"(up)", "up", 1, false},
		{"(low)", "low", 1, false},
		{"(cap)", "cap", 1, false},
		{"(up, 2)", "up", 2, false},
		{"(low, 3)", "low", 3, false},
		{"(cap, 4)", "cap", 4, false},
		{"(up, abc)", "", 0, true},
		{"(invalid)", "", 0, true},
	}

	for _, tt := range tests {
		t.Run("ParseTransformationCount_"+tt.input, func(t *testing.T) {
			op, num, err := ParseTransformationCount(tt.input)
			if tt.hasError {
				if err == nil {
					t.Errorf("ParseTransformationCount(%q) expected error, got nil", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("ParseTransformationCount(%q) unexpected error: %v", tt.input, err)
				}
				if op != tt.expectedOp || num != tt.expectedNum {
					t.Errorf("ParseTransformationCount(%q) = (%q, %d), want (%q, %d)", 
						tt.input, op, num, tt.expectedOp, tt.expectedNum)
				}
			}
		})
	}
}