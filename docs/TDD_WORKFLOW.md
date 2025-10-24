# Test-Driven Development Workflow

## TDD Process

For each task, follow this strict TDD workflow:

### 1. Red Phase
- Write failing tests first
- Tests should define expected behavior
- Run tests to confirm they fail

### 2. Green Phase  
- Write minimal code to make tests pass
- Focus on functionality, not optimization
- Run tests to confirm they pass

### 3. Refactor Phase
- Improve code quality and structure
- Ensure tests still pass after changes
- Add documentation and comments

## Test Structure

Each stage should have comprehensive tests:

```go
func TestStageName(t *testing.T) {
    tests := []struct {
        name     string
        input    []string
        expected []string
    }{
        // Test cases here
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test implementation
        })
    }
}
```

## Testing Guidelines

- Use table-driven tests for multiple scenarios
- Test edge cases and error conditions
- Mock external dependencies
- Keep tests independent and isolated
- Use descriptive test names