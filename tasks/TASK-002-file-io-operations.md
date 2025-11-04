# TASK-002: File I/O Operations & Error Handling

## Functionality
Implement file reading and writing operations with proper error handling for input and output text files.

## Test-Driven Development (TDD) Approach
1. **Write Tests First**: Create tests for file reading, writing, and error scenarios
2. **Implement**: Build file I/O functions with error handling
3. **Validate**: All file operations work correctly with edge cases

## Implementation Goal
- Read input file content safely
- Write processed content to output file
- Handle file not found, permission errors
- Validate file arguments

## Test Cases to Implement
```go
func TestReadInputFile(t *testing.T)
func TestWriteOutputFile(t *testing.T)
func TestFileNotFound(t *testing.T)
func TestInvalidPermissions(t *testing.T)
func TestEmptyFile(t *testing.T)
```

## Functions to Create
- `ReadFile(filename string) (string, error)`
- `WriteFile(filename, content string) error`
- `ValidateArgs(args []string) error`

## Acceptance Criteria
- [ ] Successfully reads text files
- [ ] Writes output files correctly
- [ ] Handles missing input files gracefully
- [ ] Returns appropriate error messages
- [ ] Validates command line arguments

## Validation Steps
1. Test with valid input/output files
2. Test with non-existent input file
3. Test with read-only output directory
4. Test with empty input file
5. Verify error messages are user-friendly