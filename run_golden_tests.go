package main

import (
	"fmt"
	"go-reloaded/pkg/pipeline"
	"strings"
)

type TestCase struct {
	name     string
	input    string
	expected string
}

func main() {
	tests := []TestCase{
		{"Test 1: Hex Number Conversion", "I have 10E (hex) files in my folder", "I have 270 files in my folder"},
		{"Test 2: Binary Number Conversion", "It has been 1010 (bin) years", "It has been 10 years"},
		{"Test 3: Article Correction", "A elephant walked by a university", "An elephant walked by a university"},
		{"Test 4: Single Word Uppercase", "This is so exciting (up)", "This is so EXCITING"},
		{"Test 5: Single Word Lowercase", "If I make you ANGRY (low) you might leave", "If I make you angry you might leave"},
		{"Test 6: Single Word Capitalize", "I thought I was foolish (cap) but I was not", "I thought I was Foolish but I was not"},
		{"Test 7: Multiple Words Capitalize", "this is a example (cap, 2) of transformation", "this is An Example of transformation"},
		{"Test 8: Quote Normalization with Transformation", "She said: ' That is so exciting (up) ! '", "She said: 'That is so EXCITING'!"},
		{"Test 9: Punctuation Normalization", "I was thinking ... You were right .", "I was thinking... You were right."},
		{"Test 10: Complex Multi-Rule Transformation", "It was 1E (hex) files , a amazing moment (cap, 4) , when she shouted ' hello ' (up) and punctuation tests are ... kinda boring ,what do you think ?", "It was 30 Files, An Amazing Moment, when she shouted 'HELLO' and punctuation tests are... kinda boring, what do you think?"},
		{"Test 11: Quote Spacing Normalization", "' awesome '.", "'awesome' ."},
	}

	passed := 0
	failed := 0

	fmt.Println("Running Golden Test Suite...")
	fmt.Println(strings.Repeat("=", 50))

	for _, test := range tests {
		actual := pipeline.Process(test.input)
		status := "PASS"
		if actual != test.expected {
			status = "FAIL"
			failed++
		} else {
			passed++
		}

		fmt.Printf("\n## %s\n", test.name)
		fmt.Printf("**Input**: `%s`\n", test.input)
		fmt.Printf("**Expected**: `%s`\n", test.expected)
		fmt.Printf("**Actual**: `%s`\n", actual)
		fmt.Printf("**Status**: %s\n", status)

		if status == "FAIL" {
			fmt.Printf("**MISMATCH DETECTED**\n")
		}
	}

	fmt.Printf("\n" + strings.Repeat("=", 50))
	fmt.Printf("\nTest Results: %d PASSED, %d FAILED\n", passed, failed)
	if failed == 0 {
		fmt.Println("🎉 ALL TESTS PASSED!")
	} else {
		fmt.Printf("❌ %d TESTS FAILED\n", failed)
	}
}