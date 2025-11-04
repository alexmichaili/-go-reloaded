package main

import (
	"fmt"
	"go-reloaded/internal/transformers"
)

func main() {
	// Test ApplyCapitalize on uppercase word
	result := transformers.ApplyCapitalize("CASE")
	fmt.Printf("ApplyCapitalize(\"CASE\") = %q\n", result)
	
	// Expected: "Case" (first letter upper, rest lower)
	expected := "Case"
	if result == expected {
		fmt.Println("✅ Capitalize works correctly")
	} else {
		fmt.Printf("❌ Expected %q, got %q\n", expected, result)
	}
}