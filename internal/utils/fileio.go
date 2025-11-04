package utils

import (
	"fmt"
	"os"
)

// ReadFile reads the content of a file and returns it as a string
func ReadFile(filename string) (string, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return "", fmt.Errorf("failed to read file %s: %w", filename, err)
	}
	return string(content), nil
}

// WriteFile writes content to a file
func WriteFile(filename, content string) error {
	err := os.WriteFile(filename, []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("failed to write file %s: %w", filename, err)
	}
	return nil
}

// ValidateArgs validates command line arguments
func ValidateArgs(args []string) error {
	if len(args) != 3 {
		return fmt.Errorf("usage: %s <input_file> <output_file>", args[0])
	}
	return nil
}