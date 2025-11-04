package transformers

import (
	"go-reloaded/internal/pipeline"
	"reflect"
	"testing"
)

func TestHexConversion(t *testing.T) {
	tests := []struct {
		name     string
		input    []pipeline.Token
		expected []pipeline.Token
	}{
		{
			name: "A (hex) -> 10",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "A"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.MODIFIER, Value: "(hex)"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "10"},
			},
		},
		{
			name: "FF (hex) -> 255",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "FF"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.MODIFIER, Value: "(hex)"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "255"},
			},
		},
		{
			name: "1E (hex) files -> 30 files",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "1E"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.MODIFIER, Value: "(hex)"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "files"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "30"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "files"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProcessNumberConversions(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ProcessNumberConversions() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestBinaryConversion(t *testing.T) {
	tests := []struct {
		name     string
		input    []pipeline.Token
		expected []pipeline.Token
	}{
		{
			name: "1010 (bin) -> 10",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "1010"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.MODIFIER, Value: "(bin)"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "10"},
			},
		},
		{
			name: "11111111 (bin) -> 255",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "11111111"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.MODIFIER, Value: "(bin)"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "255"},
			},
		},
		{
			name: "10 (bin) years -> 2 years",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "10"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.MODIFIER, Value: "(bin)"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "years"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "2"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.WORD, Value: "years"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProcessNumberConversions(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ProcessNumberConversions() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestInvalidHex(t *testing.T) {
	tests := []struct {
		name     string
		input    []pipeline.Token
		expected []pipeline.Token
	}{
		{
			name: "invalid hex should remain unchanged",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "XYZ"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.MODIFIER, Value: "(hex)"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "XYZ"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.MODIFIER, Value: "(hex)"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProcessNumberConversions(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ProcessNumberConversions() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestInvalidBinary(t *testing.T) {
	tests := []struct {
		name     string
		input    []pipeline.Token
		expected []pipeline.Token
	}{
		{
			name: "invalid binary should remain unchanged",
			input: []pipeline.Token{
				{Type: pipeline.WORD, Value: "123"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.MODIFIER, Value: "(bin)"},
			},
			expected: []pipeline.Token{
				{Type: pipeline.WORD, Value: "123"},
				{Type: pipeline.SPACE, Value: " "},
				{Type: pipeline.MODIFIER, Value: "(bin)"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProcessNumberConversions(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ProcessNumberConversions() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestMixedConversions(t *testing.T) {
	// Test from exercise: "Simply add 42 (hex) and 10 (bin) and you will see the result is 68"
	input := []pipeline.Token{
		{Type: pipeline.WORD, Value: "Simply"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "add"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "42"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.MODIFIER, Value: "(hex)"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "and"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "10"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.MODIFIER, Value: "(bin)"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "and"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "you"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "will"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "see"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "the"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "result"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "is"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "68"},
	}

	result := ProcessNumberConversions(input)
	rejoined := pipeline.RejoinTokens(result)
	expected := "Simply add 66 and 2 and you will see the result is 68"

	if rejoined != expected {
		t.Errorf("ProcessNumberConversions() = %q, want %q", rejoined, expected)
	}
}

func TestNoConversionNeeded(t *testing.T) {
	input := []pipeline.Token{
		{Type: pipeline.WORD, Value: "No"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "conversions"},
		{Type: pipeline.SPACE, Value: " "},
		{Type: pipeline.WORD, Value: "here"},
	}

	result := ProcessNumberConversions(input)
	if !reflect.DeepEqual(result, input) {
		t.Errorf("ProcessNumberConversions() should not change tokens without modifiers")
	}
}

func TestNumberHelperFunctions(t *testing.T) {
	// Test ConvertHexToDecimal
	hexTests := []struct {
		input    string
		expected string
		hasError bool
	}{
		{"A", "10", false},
		{"FF", "255", false},
		{"1E", "30", false},
		{"42", "66", false},
		{"XYZ", "", true},
		{"", "", true},
	}

	for _, tt := range hexTests {
		t.Run("ConvertHexToDecimal_"+tt.input, func(t *testing.T) {
			result, err := ConvertHexToDecimal(tt.input)
			if tt.hasError {
				if err == nil {
					t.Errorf("ConvertHexToDecimal(%q) expected error, got nil", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("ConvertHexToDecimal(%q) unexpected error: %v", tt.input, err)
				}
				if result != tt.expected {
					t.Errorf("ConvertHexToDecimal(%q) = %q, want %q", tt.input, result, tt.expected)
				}
			}
		})
	}

	// Test ConvertBinaryToDecimal
	binTests := []struct {
		input    string
		expected string
		hasError bool
	}{
		{"1010", "10", false},
		{"11111111", "255", false},
		{"10", "2", false},
		{"123", "", true},
		{"", "", true},
	}

	for _, tt := range binTests {
		t.Run("ConvertBinaryToDecimal_"+tt.input, func(t *testing.T) {
			result, err := ConvertBinaryToDecimal(tt.input)
			if tt.hasError {
				if err == nil {
					t.Errorf("ConvertBinaryToDecimal(%q) expected error, got nil", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("ConvertBinaryToDecimal(%q) unexpected error: %v", tt.input, err)
				}
				if result != tt.expected {
					t.Errorf("ConvertBinaryToDecimal(%q) = %q, want %q", tt.input, result, tt.expected)
				}
			}
		})
	}
}