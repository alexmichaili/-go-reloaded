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
├── AGENTS.md                      # Document AI tools usage
├── CONTRIBUTING.md                # Explains coding & testing guidelines
├── LICENSE
├── README.md
├── docs/
│   ├── ARCHITECTURE.md            # Explain pipeline structure
│   ├── PIPELINE_DESIGN.md
│   ├── TEST_STRATEGY.md
│   └── SECURITY.md
├── tasks/
│   ├── TASK-001-tokenizer.md
│   ├── TASK-002-number-conversion.md
│   ├── TASK-003-article-correction.md
│   ├── TASK-004-case-transform.md
│   ├── TASK-005-punctuation.md
│   ├── TASK-006-quotes.md
│   └── TASK-007-integration.md
│
├── cmd/
│   └── main.go                    # CLI entry point
│
├── pkg/
│   ├── pipeline/
│   │   ├── pipeline.go
│   │   ├── tokenizer.go
│   │   ├── number_stage.go
│   │   ├── article_stage.go
│   │   ├── case_stage.go
│   │   ├── punctuation_stage.go
│   │   ├── quote_stage.go
│   │   └── ...
│   └── utils/
│       └── helpers.go
│
├── tests/
│   ├── tokenizer_test.go
│   ├── number_stage_test.go
│   ├── article_stage_test.go
│   ├── case_stage_test.go
│   ├── punctuation_stage_test.go
│   ├── quote_stage_test.go
│   └── pipeline_integration_test.go
│
└── go.mod

```

## Usage

```bash
go run ./cmd/main.go input.txt output.txt
```

## Testing

```bash
go test ./tests/...
```