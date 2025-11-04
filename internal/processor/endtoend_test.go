package processor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditExample1(t *testing.T) {
	input := "it (cap) was the best of times, it was the worst of times (up)"
	expected := "It was the best of times, it was the worst of TIMES"
	
	result, err := ProcessText(input)
	if err != nil {
		t.Fatalf("ProcessText failed: %v", err)
	}
	
	if result != expected {
		t.Errorf("Expected: %q, Got: %q", expected, result)
	}
}

func TestAuditExample2(t *testing.T) {
	input := "Simply add 42 (hex) and 10 (bin) and 15 (oct)"
	expected := "Simply add 66 and 2 and 13"
	
	result, err := ProcessText(input)
	if err != nil {
		t.Fatalf("ProcessText failed: %v", err)
	}
	
	if result != expected {
		t.Errorf("Expected: %q, Got: %q", expected, result)
	}
}

func TestAuditExample3(t *testing.T) {
	input := "There is a apple and a orange on a table. I saw a eagle and a unicorn."
	expected := "There is an apple and an orange on a table. I saw an eagle and a unicorn."
	
	result, err := ProcessText(input)
	if err != nil {
		t.Fatalf("ProcessText failed: %v", err)
	}
	
	if result != expected {
		t.Errorf("Expected: %q, Got: %q", expected, result)
	}
}

func TestAuditExample4(t *testing.T) {
	input := "Hello world ! How are you ? I am fine ... What about you ,friend ?"
	expected := "Hello world! How are you? I am fine... What about you, friend?"
	
	result, err := ProcessText(input)
	if err != nil {
		t.Fatalf("ProcessText failed: %v", err)
	}
	
	if result != expected {
		t.Errorf("Expected: %q, Got: %q", expected, result)
	}
}

func TestFileProcessing(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "case_transformations",
			input:    "it (cap) was the best of times, it was the worst of times (up)",
			expected: "It was the best of times, it was the worst of TIMES",
		},
		{
			name:     "number_conversions",
			input:    "Simply add 42 (hex) and 10 (bin) and 15 (oct)",
			expected: "Simply add 66 and 2 and 13",
		},
		{
			name:     "article_corrections",
			input:    "There is a apple and a orange on a table. I saw a eagle and a unicorn.",
			expected: "There is an apple and an orange on a table. I saw an eagle and a unicorn.",
		},
		{
			name:     "punctuation_formatting",
			input:    "Hello world ! How are you ? I am fine ... What about you ,friend ?",
			expected: "Hello world! How are you? I am fine... What about you, friend?",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create temp input file
			inputFile := filepath.Join(t.TempDir(), "input.txt")
			outputFile := filepath.Join(t.TempDir(), "output.txt")
			
			err := os.WriteFile(inputFile, []byte(tc.input), 0644)
			if err != nil {
				t.Fatalf("Failed to create input file: %v", err)
			}
			
			// Process file
			err = ProcessFile(inputFile, outputFile)
			if err != nil {
				t.Fatalf("ProcessFile failed: %v", err)
			}
			
			// Read result
			result, err := os.ReadFile(outputFile)
			if err != nil {
				t.Fatalf("Failed to read output file: %v", err)
			}
			
			resultStr := strings.TrimSpace(string(result))
			if resultStr != tc.expected {
				t.Errorf("Expected: %q, Got: %q", tc.expected, resultStr)
			}
		})
	}
}

func TestComprehensiveIntegration(t *testing.T) {
	input := "it (cap) was the best of times, it was the worst of times (up) . Simply add 42 (hex) and 10 (bin) to get the result ! There is a apple on a table ... What do you think ,friend ? I saw ' a eagle ' flying high ."
	expected := "It was the best of times, it was the worst of TIMES. Simply add 66 and 2 to get the result! There is an apple on a table... What do you think, friend? I saw 'an eagle' flying high."
	
	result, err := ProcessText(input)
	if err != nil {
		t.Fatalf("ProcessText failed: %v", err)
	}
	
	if result != expected {
		t.Errorf("Expected: %q, Got: %q", expected, result)
	}
}

func TestErrorHandling(t *testing.T) {
	testCases := []struct {
		name  string
		input string
	}{
		{"empty_input", ""},
		{"whitespace_only", "   \n\t  "},
		{"special_chars", "!@#$%^&*()"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ProcessText(tc.input)
			if err != nil {
				t.Errorf("ProcessText should handle %s gracefully, got error: %v", tc.name, err)
			}
		})
	}
}

func BenchmarkLargeText(b *testing.B) {
	// Create large text with various transformations
	var sb strings.Builder
	baseText := "it (cap) was the best of times, it was the worst of times (up) . Simply add 42 (hex) and 10 (bin) ! There is a apple ... "
	for i := 0; i < 100; i++ {
		sb.WriteString(baseText)
	}
	largeText := sb.String()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ProcessText(largeText)
		if err != nil {
			b.Fatalf("ProcessText failed: %v", err)
		}
	}
}