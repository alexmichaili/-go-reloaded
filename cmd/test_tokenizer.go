package main

import (
	"fmt"
	"go-reloaded/internal/pipeline"
	"go-reloaded/internal/utils"
)

func main() {
	// Test with our test file
	content, err := utils.ReadFile("testdata/tokenizer_test.txt")
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}

	fmt.Printf("Original text: %q\n", content)
	
	tokens := pipeline.Tokenize(content)
	
	fmt.Println("\nTokens:")
	for i, token := range tokens {
		fmt.Printf("%d: Type=%d, Value=%q\n", i, token.Type, token.Value)
	}
	
	rejoined := pipeline.RejoinTokens(tokens)
	fmt.Printf("\nRejoined: %q\n", rejoined)
	fmt.Printf("Match original: %t\n", rejoined == content)
}