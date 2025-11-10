# Go-Reloaded: Text Processing Tool

## Quick Start

### How to Run
```bash
# Clone and navigate to project
cd go-reloaded

# Run the program
go run main.go input.txt output.txt

# Example with test files
go run main.go testdata/sample1.txt result.txt
```

### Requirements
- Go 1.19 or later
- Input text file with transformation markers

### Usage
See [USAGE.md](USAGE.md) for detailed instructions and examples.

### Important Notes
- **Number Handling**: Standalone numbers (like "10", "25") are treated as numbers, not words, and are skipped during case transformations. Only actual words are counted for transformations like `(up, 3)` or `(cap, 2)`.
- **Example**: In "There were 10 cats (up, 3)", the transformation affects "There", "were", "cats" (skipping "10")

---

## Architecture Analysis: Pipeline vs FSM

### Pipeline Architecture

**Concept**: Sequential processing where data flows through a series of transformation stages.

**Advantages**:
- Simple to understand and implement
- Easy to test individual stages
- Clear data flow direction
- Modular design allows easy addition of new transformations
- Good performance for linear processing

**Disadvantages**:
- Less flexible for complex state-dependent logic
- May require multiple passes for interdependent rules
- Can be inefficient for rules that need context from multiple positions

### Finite State Machine (FSM) Architecture

**Concept**: State-based processing where the system transitions between states based on input tokens.

**Advantages**:
- Excellent for context-aware processing
- Handles complex parsing scenarios naturally
- Single-pass processing possible
- Good for handling nested or overlapping rules

**Disadvantages**:
- More complex to design and debug
- State explosion can occur with many rules
- Harder to modify and extend
- More difficult to test individual components

## Chosen Architecture: Pipeline

For this project, I will implement a **Pipeline Architecture** because:

1. **Simplicity**: The text transformations are mostly independent and can be processed sequentially
2. **Testability**: Each transformation can be tested in isolation
3. **Maintainability**: Easy to add new transformation rules
4. **Clarity**: The flow matches the problem description naturally

The pipeline will consist of these stages:
1. Text tokenization
2. Number base conversions (hex, bin)
3. Case transformations (up, low, cap)
4. Article correction (a/an)
5. Punctuation formatting
6. Quote handling
7. Space normalization
8. Output generation

## Project Structure

```
go-reloaded/
├── README.md
├── USAGE.md
├── LICENSE
├── AGENTS.md
├── go.mod
├── main.go
├── docs/
│   ├── analysis.md
│   ├── rules.md
│   ├── test-cases.md
│   ├── project-status.md
│   └── project-history.md
├── internal/
│   ├── pipeline/
│   │   ├── tokenizer.go
│   │   └── tokenizer_test.go
│   ├── processor/
│   │   ├── processor.go
│   │   ├── endtoend_test.go
│   │   └── integration_test.go
│   ├── transformers/
│   │   ├── article.go
│   │   ├── article_test.go
│   │   ├── case.go
│   │   ├── case_test.go
│   │   ├── numbers.go
│   │   ├── numbers_test.go
│   │   ├── punctuation.go
│   │   ├── punctuation_test.go
│   │   ├── quotes.go
│   │   ├── quotes_test.go
│   │   └── spaces.go
│   └── utils/
│       ├── fileio.go
│       └── fileio_test.go
├── tasks/
│   ├── README.md
│   ├── TASK-001-project-setup.md
│   ├── TASK-002-file-io-operations.md
│   ├── TASK-003-text-tokenization.md
│   ├── TASK-004-article-correction.md
│   ├── TASK-005-number-conversions.md
│   ├── TASK-006-case-transformations.md
│   ├── TASK-007-punctuation-formatting.md
│   ├── TASK-008-quote-handling.md
│   ├── TASK-009-pipeline-integration.md
│   └── TASK-010-end-to-end-testing.md
├── testdata/
│   ├── sample1.txt
│   ├── sample2.txt
│   └── comprehensive_test.txt
└── tests/
    ├── complete_test.txt
    ├── final_demo.txt
    └── simple_test.txt
```