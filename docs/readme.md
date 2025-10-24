# README — Text Processing Tool: Pipeline Logic vs FSM Logic

## Overview

This repository implements a Go program that reads a text file, applies a set of transformations (hex/bin → decimal, case transforms, punctuation normalization, quotes, articles `a`→`an`, etc.) and writes the normalized result to an output file. This README explains **two distinct architectures** you can use to implement the transformations: **Pipeline Logic** and **Finite State Machine (FSM) Logic** — and gives **step-by-step** processes for each.

---

# Pipeline Logic

## What is it?
Pipeline logic splits processing into a sequence of independent stages (functions). Each stage receives text (or tokens), applies one transformation, and passes the result to the next stage.

### High-level step-by-step process (pipeline)
1. **Read input file** into a single `string`.
2. **Tokenize** text into words, punctuation, and special annotations (e.g., `(up)`, `(hex)`, `(cap, 3)`).
3. **Run pipeline stages in order**. Each stage receives tokens and returns modified tokens.
   - Stage 1 — Hex/Bin conversion
   - Stage 2 — Case transformations (`up`, `low`, `cap` and variants with counts)
   - Stage 3 — Punctuation normalization
   - Stage 4 — Quote (`'`) handling
   - Stage 5 — Article correction (`a` → `an`)
   - Stage 6 — Final whitespace/join normalization
4. **Join tokens** into a single string (taking care of punctuation adjacent rules) and write to the output file.

(…pipeline details unchanged…)

---

# FSM (Finite State Machine) Logic

## What is it?
An FSM processes tokens in a single pass while maintaining a `state` representing the current parsing/transform context. States represent modes like "normal", "awaiting hex conversion", or "uppercase mode for N tokens".

(…FSM details unchanged…)

---

# Pipeline vs FSM — Quick Comparison
| Property | Pipeline | FSM |
|---|---:|---:|
| Passes over text | Multiple (one per stage) | Single pass |
| Simplicity | High (modular stages) | Lower (state logic) |
| Contextual transforms | Harder | Natural |
| Testability | Easy (per stage) | Harder (simulate states) |

---

# Performance on Large Files

When processing **large input files**, the architectural choice has significant impact:

- **Pipeline Logic**
  - Each stage often makes a full pass over the data.
  - For large files, this can multiply processing time (O(n × stages)).
  - Memory usage may be higher because intermediate results are stored between stages.
  - Advantage: debugging remains simple, and stages are easy to parallelize if needed.

- **FSM Logic**
  - The FSM walks the file once, handling transformations on the fly.
  - More efficient for very large files (O(n)).
  - Lower memory overhead since no intermediate buffers are required.
  - Trade‑off: code is more complex and harder to extend.

In short: **Pipeline is easier to reason about but slower on huge files**; **FSM is harder to implement but scales better**.

---

# Edge Cases Not Explicitly Covered

Below are examples of situations not clearly defined in the original project rules. These are useful for testing and auditing:

1. **Numbers with prefixes in hex/bin**  
   - Input: `We added 0x1E (hex) files yesterday.`  
   - Expected? The rule doesn’t say whether prefixed numbers (`0x`, `0b`) are allowed. Should the program convert `0x1E` → `30` or leave it untouched?  

2. **Capitalization after punctuation**  
   - Input: `This is a test. (cap) it should be fixed.`  
   - Expected: The original spec only defines `(cap)` for the previous word(s). In this case, the implementation should **capitalize the next word after punctuation**, making the sentence grammatically correct.  

3. **Nested annotations**  
   - Input: `This is very loud (up, 3) and very important (cap, 4).`  
   - Expected: If transformations overlap, the implementation should follow a **first-come, first-serve** rule: apply the first modifier fully, then process the next one on the updated text?  

4. **Quotes with no closing `'`**  
   - Input: `They said: 'hello there and then stopped.`  
   - Expected? The spec assumes quotes come in pairs. What happens if one is missing? The safest approach is to leave the unmatched quote untouched, since automatic closing is not defined.  

---

# Implementation & Testing notes
- **Language:** Go (use `bufio` + `io` packages for robust file handling). Use `testing` package for unit tests.
- **Suggested layout**
```
cmd/
  main.go         # argument parsing, orchestration
pkg/
  tokenizer.go    # tokenization utilities
  pipeline.go     # pipeline implementation (stages)
  fsm.go          # alternate FSM implementation
  utils.go        # small helpers (isVowel, parseAnnotation, joinTokens)
tests/
  pipeline_test.go
  fsm_test.go
```
- **Tests to create:**
  - Unit tests for tokenizer on tricky inputs
  - Unit tests for each pipeline stage
  - End-to-end tests for sample inputs provided in the assignment
  - FSM state transition tests (simulate token sequences and assert emitted tokens)

---

# Example: Before and After Processing

Here is a single paragraph example showing multiple rules applied together:

**Before (input file):**

```
It was 1E (hex) files , a amazing moment (cap, 4) , when she shouted ' hello ' (up) and punctuation tests are ... kinda boring ,what do you think ?
```

**After (output file):**

```
It was 30 files, An Amazing Moment, when she shouted 'HELLO' and punctuation tests are... kinda boring, what do you think?
```

---

