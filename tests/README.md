# Task-Specific Test Files

This directory contains test files for each individual task in the go-reloaded project.

## Test Files

- `tokenizer_test.go` - Tests for TASK-002 (Tokenizer Implementation)
- `number_conversion_test.go` - Tests for TASK-003 (Number Conversion)
- `article_correction_test.go` - Tests for TASK-004 (Article Correction)
- `case_transformation_test.go` - Tests for TASK-005 (Case Transformation)
- `punctuation_test.go` - Tests for TASK-006 (Punctuation Normalization)
- `quote_normalization_test.go` - Tests for TASK-007 (Quote Normalization)
- `pipeline_integration_test.go` - Tests for TASK-008 (Pipeline Integration)

## Running Tests

```bash
# Run all task tests
go test ./task-tests/...

# Run specific task test
go test ./task-tests/tokenizer_test.go

# Run with verbose output
go test -v ./task-tests/...
```

## Implementation Notes

- Each test file contains placeholder functions that need to be replaced with actual implementations
- Tests follow TDD approach - write tests first, then implement functionality
- All tests use table-driven test patterns for better coverage
- Integration tests include file I/O testing

## Test Structure

Each test file follows this pattern:
1. Import necessary packages
2. Define test cases with input/expected output
3. Use table-driven tests for multiple scenarios
4. Include edge cases and error conditions