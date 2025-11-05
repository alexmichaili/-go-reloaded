package main

import (
	"fmt"
	"os"

	"go-reloaded/internal/processor"
	"go-reloaded/internal/utils"
)

func main() {
	// Validate command line arguments
	if err := utils.ValidateArgs(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	// Read input file
	content, err := utils.ReadFile(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Check if input file is empty and warn user
	if len(content) == 0 {
		fmt.Printf("Warning: Input file '%s' is empty. Creating empty output file.\n", inputFile)
	}

	// Process the text through the complete pipeline
	processedContent, err := processor.ProcessText(content)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error processing text: %v\n", err)
		os.Exit(1)
	}

	// Write processed content to output file
	if err := utils.WriteFile(outputFile, processedContent); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully processed %s -> %s\n", inputFile, outputFile)
}