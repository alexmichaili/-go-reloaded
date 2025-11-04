package main

import (
	"fmt"
	"go-reloaded/internal/pipeline"
	"go-reloaded/internal/transformers"
)

func main() {
	// Test the punctuation boundary case from our golden test set
	text := "it (cap) was the best of times, it was (up, 3) the worst of times"
	fmt.Printf("Original: %q\n", text)
	
	tokens := pipeline.Tokenize(text)
	transformed := transformers.ProcessCaseTransformations(tokens)
	result := pipeline.RejoinTokens(transformed)
	
	fmt.Printf("Transformed: %q\n", result)
	
	expected := "It was the best of times, IT WAS the worst of times"
	if result == expected {
		fmt.Println("✅ Punctuation boundary test PASSED!")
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
		{"go (up)!", "GO!"},
		{"SHOUTING (low)", "shouting"},
		{"bridge (cap)", "Bridge"},
		{"this is exciting (up, 2)", "this IS EXCITING"},
		{"welcome to the bridge (cap, 4)", "Welcome To The Bridge"},
	}
	
	for _, example := range examples {
		tokens := pipeline.Tokenize(example.input)
		transformed := transformers.ProcessCaseTransformations(tokens)
		result := pipeline.RejoinTokens(transformed)
		
		status := "✅"
		if result != example.expected {
			status = "❌"
		}
		fmt.Printf("%s %q -> %q\n", status, example.input, result)
	}
}