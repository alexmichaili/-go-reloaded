# README — Pipeline Text Processor (Go)

## Overview

This project implements a **text transformation tool in Go**, using a **Pipeline Architecture**. Each pipeline stage performs a single transformation and passes the result to the next stage. The process converts annotated text (e.g., `(hex)`, `(cap, 3)`) into correctly formatted English output.

All development follows **Test Driven Development (TDD)** — every stage begins with writing tests before implementation.

---

## Example

**Input:**
```
It was 1E (hex) files , a amazing moment (cap, 4) , when she shouted ' hello ' (up) and punctuation tests are ... kinda boring ,what do you think ?
```

**Output:**
```
It was 30 files, An Amazing Moment, when she shouted 'HELLO' and punctuation tests are... kinda boring, what do you think?
```

---

## Pipeline Architecture (Stage Order)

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

---

## Pipeline Flow Diagram (Conceptual)

```
Input File → Tokenizer → [Hex/Bin Conversion] → [Article Correction] → [Case Transform] → [Punctuation Normalizer] → [Quotes Normalizer] → Output File
```

---

## Stage Descriptions and TDD Workflow

### 1️⃣ Tokenizer Stage
- **Goal:** Split input text into tokens (words, punctuation, annotations).
- **Test:** Verify tokenization of sentences like `Hello, world (cap)!`.
- **Implementation:** Use regex to detect annotations `(up, N)` and separate punctuation.
- **Validation:** Assert correct token list.

### 2️⃣ Hex/Bin Conversion Stage
- **Goal:** Detect `(hex)` and `(bin)` markers, convert the previous token accordingly.
- **Test:** Ensure `1E (hex)` → `30`, `101 (bin)` → `5`.
- **Implementation:** Parse previous token; replace with decimal.
- **Validation:** Confirm transformed tokens and no leftover markers.

### 3️⃣ Article Correction Stage
- **Goal:** Replace `a` → `an` when followed by a vowel or 'h'.
- **Test:** Input: `a honest man`, Output: `an honest man`.
- **Implementation:** Look ahead to next token; check vowel.
- **Validation:** Run regex-based comparison.

### 4️⃣ Case Transformation Stage
- **Goal:** Apply annotations `(up)`, `(low)`, `(cap)` and numeric variants `(up, 3)`.
- **Test:** Input: `hello world (cap, 2)` → `Hello World`.
- **Implementation:** Maintain a counter for `(up, N)`; capitalize accordingly.
- **Validation:** Confirm text casing and remove markers.

### 5️⃣ Punctuation Normalization Stage
- **Goal:** Fix spaces before/after commas, periods, ellipses, and question marks.
- **Test:** Input: `Hello , world ... nice?` → `Hello, world... nice?`
- **Implementation:** Use regex replacements.
- **Validation:** Assert normalized punctuation layout.

### 6️⃣ Quotes Normalization Stage
- **Goal:** Ensure paired quotes `'word'` are consistent and properly spaced.
- **Test:** Input: ` ' hello ' ` → `'hello'`
- **Implementation:** Detect quote pairs; trim internal/external spaces.
- **Validation:** Assert balanced quotes and clean spacing.

---

## Agile + TDD Task Breakdown

| Task # | Description | TDD Steps | Deliverable |
|--------|--------------|------------|--------------|
| 1 | **Set up Go module** | Write test to ensure input/output files can be opened and read. | Working project structure (`go.mod`, `main.go`). |
| 2 | **Tokenizer** | Write tests for sentence → token list conversion. | Implement tokenizer logic. |
| 3 | **Hex/Bin Converter** | Test `(hex)` and `(bin)` annotations. | Implement conversion and cleanup. |
| 4 | **Article Correction** | Test `a → an` before vowels/h. | Implement lookahead logic. |
| 5 | **Case Transformation** | Test `(up)`, `(low)`, `(cap)` including numeric forms. | Implement transformation with counters. |
| 6 | **Punctuation Fixer** | Test for spacing and ellipses normalization. | Implement regex cleaner. |
| 7 | **Quotes Normalizer** | Test unbalanced/extra spaced quotes. | Implement safe quote matching. |
| 8 | **Integration Test** | Combine all stages; test complex input-output. | Validate final text equals expected result. |
| 9 | **Error Handling + Logging** | Test invalid annotation `(foo)`. | Implement graceful skip with log. |

---

## Running Tests

```
go test ./internal/tests/...
```

---

## Running the Program

```
go run ./cmd/main.go input.txt output.txt
```

---

## Notes
- Each pipeline stage must remain **independent and pure** — no global state.
- Tests should **mock input text**, not depend on real files.
- Use **table-driven tests** for scalability.

---

This README now fully documents the **Pipeline implementation path**, **stage order**, **TDD-first workflow**, and **Agile tasks** for development and validation.

