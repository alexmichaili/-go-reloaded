# Problem Analysis

## Problem Description

The go-reloaded project is a text processing tool that performs automatic corrections and transformations on input text files. The program reads a text file, applies a series of predefined transformation rules, and outputs the corrected text to a new file.

The tool acts as an intelligent text editor that can:
- Convert number representations between different bases
- Modify text case according to specified patterns
- Fix punctuation spacing and formatting
- Handle quote placement correctly
- Correct article usage (a/an)

## Transformation Rules

### 1. Number Base Conversions

**Hexadecimal to Decimal**: `(hex)`
- Converts the preceding word from hexadecimal to decimal
- Example: `"1E (hex) files"` → `"30 files"`

**Binary to Decimal**: `(bin)`
- Converts the preceding word from binary to decimal  
- Example: `"10 (bin) years"` → `"2 years"`

### 2. Case Transformations

**Uppercase**: `(up)`
- Converts the preceding word to uppercase
- Example: `"go (up)!"` → `"GO!"`

**Lowercase**: `(low)`
- Converts the preceding word to lowercase
- Example: `"SHOUTING (low)"` → `"shouting"`

**Capitalize**: `(cap)`
- Capitalizes the preceding word
- Example: `"bridge (cap)"` → `"Bridge"`

**Multiple Word Transformations**: `(up/low/cap, <number>)`
- Applies transformation to the specified number of preceding words
- Example: `"exciting (up, 2)"` → `"SO EXCITING"`

### 3. Punctuation Formatting

**Basic Punctuation**: `. , ! ? : ;`
- Must be adjacent to the previous word with space after
- Example: `"there ,and"` → `"there, and"`

**Punctuation Groups**: `... !?`
- Groups should be treated as single units without internal spaces
- Example: `"thinking ... You"` → `"thinking... You"`

### 4. Quote Handling

**Single Quotes**: `' '`
- Should wrap words without internal spaces
- Example: `"' awesome '"` → `"'awesome'"`
- Multiple words: `"' I am great '"` → `"'I am great'"`

### 5. Article Correction

**A to An**: `a` → `an`
- Change "a" to "an" before vowels (a, e, i, o, u) or "h"
- Example: `"A amazing"` → `"An amazing"`

## Architecture Choice: Pipeline vs FSM

### Pipeline Architecture (Chosen)
- **Rationale**: The transformations are largely independent and can be processed sequentially
- **Benefits**: Simple implementation, easy testing, clear data flow
- **Implementation**: Each rule becomes a pipeline stage that processes the entire text

### FSM Architecture (Alternative)
- **Rationale**: Could handle complex state-dependent parsing
- **Drawbacks**: Overkill for this problem, harder to implement and maintain
- **Use Case**: Better suited for complex parsing with nested states