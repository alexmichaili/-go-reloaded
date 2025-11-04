# Transformation Rules Documentation

## Rule Categories

### 1. Number Base Conversions

#### Hexadecimal Conversion Rule
- **Pattern**: `<hexadecimal_number> (hex)`
- **Action**: Replace the hexadecimal number with its decimal equivalent
- **Examples**:
  - `"A (hex)"` → `"10"`
  - `"FF (hex)"` → `"255"`
  - `"1E (hex) files"` → `"30 files"`

#### Binary Conversion Rule  
- **Pattern**: `<binary_number> (bin)`
- **Action**: Replace the binary number with its decimal equivalent
- **Examples**:
  - `"1010 (bin)"` → `"10"`
  - `"11111111 (bin)"` → `"255"`
  - `"10 (bin) years"` → `"2 years"`

### 2. Case Transformation Rules

#### Uppercase Rule
- **Pattern**: `<word> (up)`
- **Action**: Convert the preceding word to uppercase
- **Examples**:
  - `"hello (up)"` → `"HELLO"`
  - `"go (up)!"` → `"GO!"`

#### Lowercase Rule
- **Pattern**: `<word> (low)`  
- **Action**: Convert the preceding word to lowercase
- **Examples**:
  - `"HELLO (low)"` → `"hello"`
  - `"SHOUTING (low)"` → `"shouting"`

#### Capitalize Rule
- **Pattern**: `<word> (cap)`
- **Action**: Capitalize the first letter of the preceding word
- **Examples**:
  - `"hello (cap)"` → `"Hello"`
  - `"bridge (cap)"` → `"Bridge"`

#### Multi-word Case Rules
- **Pattern**: `<words> (up/low/cap, <number>)`
- **Action**: Apply transformation to the specified number of preceding words
- **Examples**:
  - `"this is exciting (up, 2)"` → `"this IS EXCITING"`
  - `"THE BEST MOVIE (low, 3)"` → `"the best movie"`
  - `"welcome to the bridge (cap, 4)"` → `"Welcome To The Bridge"`

### 3. Punctuation Formatting Rules

#### Basic Punctuation Rule
- **Characters**: `. , ! ? : ;`
- **Action**: Ensure punctuation is adjacent to previous word with space after
- **Examples**:
  - `"Hello , world"` → `"Hello, world"`
  - `"What ?Really"` → `"What? Really"`
  - `"Yes !That's right"` → `"Yes! That's right"`

#### Punctuation Groups Rule
- **Patterns**: `...` `!?` `??` `!!` etc.
- **Action**: Keep punctuation groups together without internal spaces
- **Examples**:
  - `"I was thinking ... maybe"` → `"I was thinking... maybe"`
  - `"Really !?That's crazy"` → `"Really!? That's crazy"`

### 4. Quote Handling Rules

#### Single Quote Rule
- **Pattern**: `' <content> '`
- **Action**: Remove spaces inside quotes, keep quotes adjacent to content
- **Examples**:
  - `"I am ' awesome '"` → `"I am 'awesome'"`
  - `"He said ' Hello world '"` → `"He said 'Hello world'"`
  - `"The ' quick brown fox '"` → `"The 'quick brown fox'"`

### 5. Article Correction Rules

#### A/An Rule
- **Pattern**: `a <word_starting_with_vowel_or_h>`
- **Action**: Change "a" to "an" before vowels (a, e, i, o, u) or "h"
- **Examples**:
  - `"a amazing"` → `"an amazing"`
  - `"a elephant"` → `"an elephant"`
  - `"a honest"` → `"an honest"`
  - `"a house"` → `"an house"`
  - `"a university"` → `"an university"`

## Rule Processing Order

1. **Number Conversions** (hex, bin)
2. **Case Transformations** (up, low, cap)
3. **Punctuation Formatting**
4. **Quote Handling**
5. **Article Correction**

## Edge Cases and Considerations

- Multiple consecutive transformations should be handled correctly
- Punctuation at end of sentences should be preserved
- Case transformations should not affect punctuation
- Quote handling should work with nested or multiple quote pairs
- Article correction should be case-insensitive for detection but preserve original case