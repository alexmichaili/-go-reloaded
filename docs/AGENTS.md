# AI Agent Instructions

## How to Run the Program
```bash
# Build and run
go run ./cmd/main.go input.txt output.txt

# Run tests
go test ./tests/...

# Run task-specific tests
go test ./task-tests/...

# Run specific test
go test ./tests/tokenizer_test.go
```

## Project Structure for AI
- **Entry Point**: `cmd/main.go` - CLI interface
- **Core Logic**: `pkg/pipeline/` - All transformation stages
- **Tests**: `tests/` - Unit and integration tests
- **Task Tests**: `task-tests/` - Individual task test files
- **Input/Output**: Text files processed by the pipeline

## Development Workflow
1. Always write tests first (TDD approach)
2. Implement minimal code to pass tests
3. Each pipeline stage is independent and testable
4. Follow the transformation order defined in the pipeline

## Key Transformations
- `(hex)` → Convert previous word from hex to decimal
- `(bin)` → Convert previous word from binary to decimal
- Article correction (a → an)
- `(up)`, `(low)`, `(cap)` → Case transformations
- `(up, N)` → Transform N previous words
- Punctuation spacing fixes
- Quote normalization


## Pipeline Stage Order
1. **Tokenizer** - Splits text into tokens
2. **Number Conversion** - Converts hex/bin → decimal
3. **Article Correction** - Fixes 'a' → 'an' when appropriate
4. **Case Transform** - Applies (up), (low), (cap), and numeric variants
5. **Punctuation Normalizer** - Fixes spaces and punctuation placement
6. **Quote Normalizer** - Normalizes single quotes

## Implementation Guidelines
- Use table-driven tests for comprehensive coverage
- Handle edge cases (invalid inputs, boundary conditions)
- Each stage should be pure functions when possible
- Maintain token order throughout pipeline
- Remove annotations after processing them