package main

import (
	"fmt"
	"go-reloaded/internal/pipeline"
	"go-reloaded/internal/transformers"
)

func main() {
	// Test the exact example from exercise
	text := "Punctuation tests are ... kinda boring ,what do you think ?"
	fmt.Printf("Original: %q\n", text)
	
	tokens := pipeline.Tokenize(text)
	formatted := transformers.ProcessPunctuationFormatting(tokens)
	result := pipeline.RejoinTokens(formatted)
	
	fmt.Printf("Formatted: %q\n", result)
	
	expected := "Punctuation tests are... kinda boring, what do you think?"
	if result == expected {
		fmt.Println("✅ Exercise example PASSED!")
	} else {
		fmt.Println("❌ Test FAILED")
		fmt.Printf("Expected: %q\n", expected)
	}
	
	// Test other examples
	fmt.Println("\nOther examples:")
	
	examples := []struct {
		input    string
		expected string
	}{
		{"Hello , world", "Hello, world"},
		{"What ?Really", "What? Really"},
		{"I was thinking ... maybe", "I was thinking... maybe"},
		{"Really !?That's crazy", "Really!? That's crazy"},
		{"there ,and then BAMM !!", "there, and then BAMM!!"},
	}
	
	for _, example := range examples {
		tokens := pipeline.Tokenize(example.input)
		formatted := transformers.ProcessPunctuationFormatting(tokens)
		result := pipeline.RejoinTokens(formatted)
		
		status := "✅"
		if result != example.expected {
			status = "❌"
		}
		fmt.Printf("%s %q -> %q\n", status, example.input, result)
	}
}