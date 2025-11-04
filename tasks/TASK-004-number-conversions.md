# TASK-004: Number Base Conversions (Hex & Binary)

## Functionality
Implement hexadecimal and binary to decimal conversion transformations with (hex) and (bin) markers.

## Test-Driven Development (TDD) Approach
1. **Write Tests First**: Create conversion tests for hex/bin with edge cases
2. **Implement**: Build conversion functions and transformer
3. **Validate**: All conversions work correctly with various inputs

## Implementation Goal
- Convert hexadecimal numbers to decimal when followed by (hex)
- Convert binary numbers to decimal when followed by (bin)
- Handle invalid number formats gracefully
- Integrate with pipeline system

## Test Cases to Implement
```go
func TestHexConversion(t *testing.T)
func TestBinaryConversion(t *testing.T)
func TestInvalidHex(t *testing.T)
func TestInvalidBinary(t *testing.T)
func TestMixedConversions(t *testing.T)
func TestNoConversionNeeded(t *testing.T)
```

## Functions to Create
- `ConvertHexToDecimal(hex string) (string, error)`
- `ConvertBinaryToDecimal(bin string) (string, error)`
- `ProcessNumberConversions(tokens []Token) []Token`

## Test Examples
- `"A (hex)"` → `"10"`
- `"FF (hex)"` → `"255"`
- `"1010 (bin)"` → `"10"`
- `"11111111 (bin)"` → `"255"`
- `"1E (hex) files were added"` → `"30 files were added"`

## Acceptance Criteria
- [ ] Correctly converts valid hexadecimal numbers
- [ ] Correctly converts valid binary numbers
- [ ] Handles invalid number formats without crashing
- [ ] Preserves surrounding text structure
- [ ] Works with pipeline token system

## Validation Steps
1. Test all examples from exercise specification
2. Test with invalid hex/binary inputs
3. Test with mixed hex and binary in same text
4. Verify error handling for malformed numbers
5. Ensure integration with tokenization system