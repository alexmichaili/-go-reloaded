package main

import (
	"fmt"
	"go-reloaded/internal/pipeline"
	"go-reloaded/internal/transformers"
)

func main() {
	// Test the exact example from exercise
	text := "Simply add 42 (hex) and 10 (bin) and you will see the result is 68"
	fmt.Printf("Original: %q\n", text)
	
	tokens := pipeline.Tokenize(text)
	converted := transformers.ProcessNumberConversions(tokens)
	result := pipeline.RejoinTokens(converted)
	
	fmt.Printf("Converted: %q\n", result)
	
	expected := "Simply add 66 and 2 and you will see the result is 68"
	if result == expected {
		fmt.Println("✅ Test PASSED - Number conversions work correctly!")
	} else {
		fmt.Println("❌ Test FAILED")
		fmt.Printf("Expected: %q\n", expected)
	}
	
	// Test individual conversions
	fmt.Println("\nIndividual tests:")
	
	// Hex test
	hexTest := "A (hex)"
	hexTokens := pipeline.Tokenize(hexTest)
	hexConverted := transformers.ProcessNumberConversions(hexTokens)
	hexResult := pipeline.RejoinTokens(hexConverted)
	fmt.Printf("Hex: %q -> %q\n", hexTest, hexResult)
	
	// Binary test
	binTest := "1010 (bin)"
	binTokens := pipeline.Tokenize(binTest)
	binConverted := transformers.ProcessNumberConversions(binTokens)
	binResult := pipeline.RejoinTokens(binConverted)
	fmt.Printf("Binary: %q -> %q\n", binTest, binResult)
}