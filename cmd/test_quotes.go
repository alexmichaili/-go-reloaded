package main

import (
	"fmt"
	"go-reloaded/internal/pipeline"
	"go-reloaded/internal/transformers"
)

func main() {
	// Test examples from the task
	examples := []struct {
		input    string
		expected string
	}{
		{"I am ' awesome '", "I am 'awesome'"},
		{"He said ' Hello world '", "He said 'Hello world'"},
		{"The ' quick brown fox '", "The 'quick brown fox'"},
		{"' Help me !' he shouted", "'Help me!' he shouted"},
		{"As he said ' I am the most well-known person in the world '", "As he said 'I am the most well-known person in the world'"},
		{"He said ' Hello ' and then ' Goodbye '", "He said 'Hello' and then 'Goodbye'"},
	}
	
	fmt.Println("Quote formatting examples:")
	
	for _, example := range examples {
		tokens := pipeline.Tokenize(example.input)
		formatted := transformers.ProcessQuoteFormatting(tokens)
		result := pipeline.RejoinTokens(formatted)
		
		status := "✅"
		if result != example.expected {
			status = "❌"
		}
		fmt.Printf("%s %q -> %q\n", status, example.input, result)
		if result != example.expected {
			fmt.Printf("   Expected: %q\n", example.expected)
		}
	}
}