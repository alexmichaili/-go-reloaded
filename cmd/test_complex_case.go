package main

import (
	"fmt"
	"go-reloaded/internal/processor"
)

func main() {
	input := "this SENTENCE has (low, 2) mixed CASE problems (cap, 2)"
	result, err := processor.ProcessText(input)
	
	fmt.Printf("Input:    %q\n", input)
	fmt.Printf("Result:   %q\n", result)
	fmt.Printf("Expected: %q\n", "this sentence has mixed Case Problems")
	
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}