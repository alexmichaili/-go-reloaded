package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadInputFile(t *testing.T) {
	// Create a temporary test file
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.txt")
	testContent := "Hello, World!"
	
	err := os.WriteFile(testFile, []byte(testContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Test reading the file
	content, err := ReadFile(testFile)
	if err != nil {
		t.Errorf("ReadFile() error = %v, want nil", err)
	}
	if content != testContent {
		t.Errorf("ReadFile() = %q, want %q", content, testContent)
	}
}

func TestWriteOutputFile(t *testing.T) {
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "output.txt")
	testContent := "Test output content"

	err := WriteFile(testFile, testContent)
	if err != nil {
		t.Errorf("WriteFile() error = %v, want nil", err)
	}

	// Verify the file was written correctly
	content, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read written file: %v", err)
	}
	if string(content) != testContent {
		t.Errorf("File content = %q, want %q", string(content), testContent)
	}
}

func TestFileNotFound(t *testing.T) {
	_, err := ReadFile("nonexistent_file.txt")
	if err == nil {
		t.Error("ReadFile() error = nil, want error for nonexistent file")
	}
}

func TestEmptyFile(t *testing.T) {
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "empty.txt")
	
	err := os.WriteFile(testFile, []byte(""), 0644)
	if err != nil {
		t.Fatalf("Failed to create empty test file: %v", err)
	}

	content, err := ReadFile(testFile)
	if err != nil {
		t.Errorf("ReadFile() error = %v, want nil", err)
	}
	if content != "" {
		t.Errorf("ReadFile() = %q, want empty string", content)
	}
}

func TestValidateArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{"valid args", []string{"prog", "input.txt", "output.txt"}, false},
		{"too few args", []string{"prog", "input.txt"}, true},
		{"too many args", []string{"prog", "input.txt", "output.txt", "extra"}, true},
		{"no args", []string{"prog"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateArgs(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateArgs() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}