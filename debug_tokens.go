package main

import (
	"fmt"
	"go-reloaded/pkg/pipeline"
)

func main() {
	input := "' awesome '."
	
	tokens := pipeline.Tokenize(input)
	fmt.Printf("Input: %s\n", input)
	fmt.Printf("Number of tokens: %d\n", len(tokens))
	fmt.Println("Tokens:")
	for i, token := range tokens {
		fmt.Printf("  [%d]: '%s'\n", i, token)
	}
}