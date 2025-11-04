package main

import (
	"fmt"
	"go-reloaded/internal/pipeline"
	"go-reloaded/internal/transformers"
	"go-reloaded/internal/utils"
)

func main() {
	// Test with our test file
	content, err := utils.ReadFile("testdata/article_test.txt")
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}

	fmt.Printf("Original text: %q\n", content)
	
	// Tokenize
	tokens := pipeline.Tokenize(content)
	fmt.Printf("Tokenized: %d tokens\n", len(tokens))
	
	// Apply article correction
	corrected := transformers.ProcessArticleCorrection(tokens)
	
	// Rejoin
	result := pipeline.RejoinTokens(corrected)
	fmt.Printf("Corrected text: %q\n", result)
	
	// Test with multiple articles
	multiTest := "I need a apple, a elephant, a igloo, a orange, and a umbrella"
	fmt.Printf("\nMultiple articles test:\n")
	fmt.Printf("Original: %q\n", multiTest)
	
	multiTokens := pipeline.Tokenize(multiTest)
	multiCorrected := transformers.ProcessArticleCorrection(multiTokens)
	multiResult := pipeline.RejoinTokens(multiCorrected)
	fmt.Printf("Corrected: %q\n", multiResult)
}