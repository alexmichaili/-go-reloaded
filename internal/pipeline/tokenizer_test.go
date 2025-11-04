package pipeline

import (
	"reflect"
	"testing"
)

func TestBasicTokenization(t *testing.T) {
	input := "Hello world"
	expected := []Token{
		{Type: WORD, Value: "Hello"},
		{Type: SPACE, Value: " "},
		{Type: WORD, Value: "world"},
	}

	result := Tokenize(input)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Tokenize(%q) = %v, want %v", input, result, expected)
	}
}

func TestPreserveSpaces(t *testing.T) {
	input := "Hello  world"
	expected := []Token{
		{Type: WORD, Value: "Hello"},
		{Type: SPACE, Value: "  "},
		{Type: WORD, Value: "world"},
	}

	result := Tokenize(input)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Tokenize(%q) = %v, want %v", input, result, expected)
	}
}

func TestPunctuationTokens(t *testing.T) {
	input := "Hello, world!"
	expected := []Token{
		{Type: WORD, Value: "Hello"},
		{Type: PUNCTUATION, Value: ","},
		{Type: SPACE, Value: " "},
		{Type: WORD, Value: "world"},
		{Type: PUNCTUATION, Value: "!"},
	}

	result := Tokenize(input)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Tokenize(%q) = %v, want %v", input, result, expected)
	}
}

func TestMultipleSpaces(t *testing.T) {
	input := "Hello   world    test"
	expected := []Token{
		{Type: WORD, Value: "Hello"},
		{Type: SPACE, Value: "   "},
		{Type: WORD, Value: "world"},
		{Type: SPACE, Value: "    "},
		{Type: WORD, Value: "test"},
	}

	result := Tokenize(input)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Tokenize(%q) = %v, want %v", input, result, expected)
	}
}

func TestEmptyString(t *testing.T) {
	input := ""
	expected := []Token{}

	result := Tokenize(input)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Tokenize(%q) = %v, want %v", input, result, expected)
	}
}

func TestRejoinTokens(t *testing.T) {
	tests := []string{
		"Hello world",
		"Hello, world!",
		"Hello   world",
		"Test (up) case",
		"Number 42 (hex) conversion",
	}

	for _, input := range tests {
		tokens := Tokenize(input)
		result := RejoinTokens(tokens)
		if result != input {
			t.Errorf("RejoinTokens(Tokenize(%q)) = %q, want %q", input, result, input)
		}
	}
}

func TestTransformationMarkers(t *testing.T) {
	input := "hello (up) world"
	expected := []Token{
		{Type: WORD, Value: "hello"},
		{Type: SPACE, Value: " "},
		{Type: MODIFIER, Value: "(up)"},
		{Type: SPACE, Value: " "},
		{Type: WORD, Value: "world"},
	}

	result := Tokenize(input)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Tokenize(%q) = %v, want %v", input, result, expected)
	}
}

func TestComplexTokenization(t *testing.T) {
	input := "A (hex) number, and (up, 2) words!"
	expected := []Token{
		{Type: WORD, Value: "A"},
		{Type: SPACE, Value: " "},
		{Type: MODIFIER, Value: "(hex)"},
		{Type: SPACE, Value: " "},
		{Type: WORD, Value: "number"},
		{Type: PUNCTUATION, Value: ","},
		{Type: SPACE, Value: " "},
		{Type: WORD, Value: "and"},
		{Type: SPACE, Value: " "},
		{Type: MODIFIER, Value: "(up, 2)"},
		{Type: SPACE, Value: " "},
		{Type: WORD, Value: "words"},
		{Type: PUNCTUATION, Value: "!"},
	}

	result := Tokenize(input)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Tokenize(%q) = %v, want %v", input, result, expected)
	}
}