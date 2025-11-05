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
├── docs/
│   ├── analysis.md
│   ├── rules.md
│   └── test-cases.md
├── main.go
├── internal/
│   ├── pipeline/
│   ├── transformers/
│   └── utils/
└── tests/
```