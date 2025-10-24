# 🧩 Text Processing Tool — Pipeline Logic (Go)

## 📖 Overview

This project implements a **text normalization tool** written in Go, following a **Pipeline Architecture** and **Test-Driven Development (TDD)** principles.

The program reads an input text file, processes transformations in defined stages, and outputs the corrected text to another file.

Transformations include:
- Hexadecimal and binary number conversion  
- Article correction (`a` → `an`)  
- Case transformations (`(up)`, `(low)`, `(cap)`)  
- Punctuation normalization  
- Quote handling  

---

## ⚙️ Processing Example

**Input:**
```
It was 1E (hex) files , a amazing moment (cap, 4) , when she shouted ' hello ' (up) and punctuation tests are ... kinda boring ,what do you think ?
```

**Output:**
```
It was 30 files, An Amazing Moment, when she shouted 'HELLO' and punctuation tests are... kinda boring, what do you think?
```

---

## 🧠 Pipeline Logic Explained

Each transformation is a **stage** in a pipeline.  
The text flows through each stage, where it is tokenized, processed, and reassembled.

### ✅ Stage Order (Final)

```
Tokenizer
→ Number Conversion Stage (hex/bin → decimal)
→ Article Correction Stage (a → an)
→ Case Transformation Stage (up/low/cap)
→ Punctuation Normalization Stage
→ Quote Handling Stage
```

### Why this order?

If we perform `(up)` in this example "'a anazing rock!' (up3)" before fixing articles, we will get:
> `An AMAZING ROCK!` ❌

By correcting the article first, then applying case:
> `AN AMAZING ROCK!` ✅

---

## 🧱 Project Tree Layout

```
go-reloaded/
│
├── cmd/
│   └── main.go                 # Entry point – reads input/output file arguments
│
├── pkg/
│   ├── pipeline/
│   │   ├── pipeline.go         # Orchestrates pipeline flow
│   │   ├── tokenizer.go        # Splits text into tokens
│   │   ├── number_stage.go     # Converts (hex)/(bin) → decimal
│   │   ├── article_stage.go    # Handles "a" → "an" correction
│   │   ├── case_stage.go       # Applies (up), (low), (cap) and numeric variants
│   │   ├── punctuation_stage.go# Normalizes punctuation spacing and grouping
│   │   └── quote_stage.go      # Adjusts single quotes placement
│   │
│   └── utils/
│       └── helpers.go          # Shared helpers (isVowel, parseAnnotation, etc.)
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

## 🧪 Test-Driven Development (TDD) Plan

Each stage starts with **unit tests** before writing implementation code.

---

### **1️⃣ Tokenizer**

**Goal:** Split input string into clean tokens (words, punctuation, and commands).  
**Test Cases:**
```go
Input: "Hello , world (up)"
Expected tokens: ["Hello", ",", "world", "(up)"]
```

---

### **2️⃣ Number Conversion Stage**

**Goal:** Convert hexadecimal `(hex)` and binary `(bin)` numbers to decimal.  
**Test Cases:**
```go
"1E (hex)" → "30"
"10 (bin)" → "2"
"Simply add 42 (hex) and 10 (bin)" → "Simply add 66 and 2"
```

---

### **3️⃣ Article Correction Stage**

**Goal:** Replace `"a"` with `"an"` before vowels or 'h'.  
**Test Cases:**
```go
"a apple" → "an apple"
"A honest man" → "An honest man"
```

---

### **4️⃣ Case Transformation Stage**

**Goal:** Handle `(up)`, `(low)`, `(cap)` and variants `(up, N)` etc.  
**Test Cases:**
```go
"hello (up)" → "HELLO"
"this is fun (up, 2)" → "this IS FUN"
"welcome (cap, 2)" → "Welcome "
```

---

### **5️⃣ Punctuation Normalization Stage**

**Goal:** Fix spacing around punctuation and handle multiple punctuation marks (`...`, `!?`).  
**Test Cases:**
```go
"I was sitting over there ,and then BAMM !!" → "I was sitting over there, and then BAMM!!"
"Punctuation tests are ... kinda boring ,what do you think ?" → "Punctuation tests are... kinda boring, what do you think?"
```

---

### **6️⃣ Quote Handling Stage**

**Goal:** Properly position single quotes `' '`.  
**Test Cases:**
```go
"I am ' awesome '" → "I am 'awesome'"
"As Elton John said: ' I am the most well-known homosexual in the world '"
→ "As Elton John said: 'I am the most well-known homosexual in the world'"
```

---

### **7️⃣ Pipeline Integration Tests**

**Goal:** Ensure all stages run correctly in sequence.  
**Test Case:**
```go
Input: "It was 1E (hex) files , a amazing moment (cap, 4)"
Expected: "It was 30 files, An Amazing Moment"
```

---

## 🧰 Implementation Notes

- Use **`bufio.Scanner`** for reading large files efficiently.  
- Keep stages pure and composable (each implements a `Process([]string) []string` method).  
- Unit tests use Go’s built-in **`testing`** package.  
- Use **table-driven tests** for clarity.

---

## 🤖 AI Tools Integration

This project was developed with the assistance of AI-powered coding tools such as **GPT Codex**, **GitHub Copilot**, and **Claude Code**.

These tools were used **within the repository environment**, directly inside the IDE (VS Code / GoLand).  
They provided contextual code suggestions, inline completions, and refactoring hints based on the project’s existing Go modules and test structure.

### Development Workflow
The development followed a **Test-Driven Development (TDD)** approach:
1. Each feature began with **writing tests first** (unit and integration).
2. AI tools suggested **scaffolds and helper functions** based on the test context.
3. The developer **validated, refined, and documented** each AI-generated suggestion.
4. Final implementations were reviewed for readability, performance, and alignment with Go best practices.

### Outcome
- Improved iteration speed and test coverage.
- Better adherence to modular design through automated completion hints.
- Increased awareness of AI’s role as a *coding assistant*, not a code generator.

This demonstrates a modern, collaborative development model where **AI “lives” inside the repository**, supporting developers while maintaining full human oversight.

---

## 🚀 Usage

```
$ go run ./cmd sample.txt result.txt
```

---

## 🧾 License

This project is part of a Go learning exercise focusing on **modular design**, **string manipulation**, and **test-driven development (TDD)** practices.

