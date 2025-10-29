# go-reloaded

## Overview

This project implements a **text transformation tool in Go**, using a **Pipeline Architecture**. Each pipeline stage performs a single transformation and passes the result to the next stage. The process converts annotated text (e.g., `(hex)`, `(cap, 3)`) into correctly formatted English output.

All development follows **Test Driven Development (TDD)** — every stage begins with writing tests before implementation.

## Example

**Input:**
```
It was 1E (hex) files , a amazing moment (cap, 4) , when she shouted ' hello ' (up) and punctuation tests are ... kinda boring ,what do you think ?
```

**Output:**
```
It was 30 files, An Amazing Moment, when she shouted 'HELLO' and punctuation tests are... kinda boring, what do you think?
```

## Pipeline Architecture

```
Input File → Tokenizer → [Hex/Bin Conversion] → [Article Correction] → [Case Transform] → [Punctuation Normalizer] → [Quotes Normalizer] → Output File
```

## Project Structure

```
go-reloaded/
├── README.md
├── go.mod
├── docs/
│   ├── AGENTS.md                  # AI tools usage instructions
│   └── ARCHITECTURE.md            # Pipeline vs FSM architecture
├── tasks/
│   ├── TASK-001-project-setup.md
│   ├── TASK-002-tokenizer-implementation.md
│   ├── TASK-003-number-conversion.md
│   ├── TASK-004-article-correction.md
│   ├── TASK-005-case-transformation.md
│   ├── TASK-006-punctuation-normalization.md
│   ├── TASK-007-quote-normalization.md
│   └── TASK-008-pipeline-integration.md
├── cmd/
│   └── main.go                    # CLI entry point
├── pkg/
│   ├── pipeline/
│   │   ├── pipeline.go
│   │   ├── tokenizer.go
│   │   ├── number_stage.go
│   │   ├── article_stage.go
│   │   ├── case_stage.go
│   │   ├── punctuation_stage.go
│   │   └── quote_stage.go
│   └── utils/
│       └── helpers.go
└── tests/
    ├── README.md
    ├── tokenizer_test.go
    ├── number_conversion_test.go
    ├── article_correction_test.go
    ├── case_transformation_test.go
    ├── punctuation_test.go
    ├── quote_normalization_test.go
    └── pipeline_integration_test.go
```

## Usage

```bash
go run ./cmd/main.go input.txt output.txt
```

## Testing

```bash
# Run all tests
go test ./tests/...

# Run with verbose output
go test -v ./tests/...
```