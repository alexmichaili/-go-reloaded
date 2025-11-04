package transformers

import (
	"fmt"
	"go-reloaded/internal/pipeline"
	"strconv"
)

// ProcessNumberConversions converts hex and binary numbers to decimal
func ProcessNumberConversions(tokens []pipeline.Token) []pipeline.Token {
	result := []pipeline.Token{}

	for i := 0; i < len(tokens); i++ {
		// Look for pattern: number + space + (hex)/(bin)
		if i >= 2 && 
		   tokens[i].Type == pipeline.MODIFIER && 
		   tokens[i-1].Type == pipeline.SPACE && 
		   tokens[i-2].Type == pipeline.WORD {

			modifier := tokens[i].Value
			number := tokens[i-2].Value

			var converted string
			var err error

			if modifier == "(hex)" {
				converted, err = ConvertHexToDecimal(number)
			} else if modifier == "(bin)" {
				converted, err = ConvertBinaryToDecimal(number)
			} else if modifier == "(oct)" {
				converted, err = ConvertOctalToDecimal(number)
			}

			if err == nil && converted != "" {
				// Replace the number, remove the space and modifier
				result[len(result)-2].Value = converted
				// Remove the space token (pop it)
				result = result[:len(result)-1]
				// Skip the modifier token
				continue
			}
		}

		// Add token as-is if no conversion applied
		result = append(result, tokens[i])
	}

	return result
}

// ConvertHexToDecimal converts hexadecimal string to decimal string
func ConvertHexToDecimal(hex string) (string, error) {
	if hex == "" {
		return "", fmt.Errorf("empty hex string")
	}

	// Parse hex to int64
	decimal, err := strconv.ParseInt(hex, 16, 64)
	if err != nil {
		return "", fmt.Errorf("invalid hex number: %s", hex)
	}

	return strconv.FormatInt(decimal, 10), nil
}

// ConvertBinaryToDecimal converts binary string to decimal string
func ConvertBinaryToDecimal(bin string) (string, error) {
	if bin == "" {
		return "", fmt.Errorf("empty binary string")
	}

	// Check if string contains only 0s and 1s
	for _, char := range bin {
		if char != '0' && char != '1' {
			return "", fmt.Errorf("invalid binary number: %s", bin)
		}
	}

	// Parse binary to int64
	decimal, err := strconv.ParseInt(bin, 2, 64)
	if err != nil {
		return "", fmt.Errorf("invalid binary number: %s", bin)
	}

	return strconv.FormatInt(decimal, 10), nil
}

// ConvertOctalToDecimal converts octal string to decimal string
func ConvertOctalToDecimal(oct string) (string, error) {
	if oct == "" {
		return "", fmt.Errorf("empty octal string")
	}

	// Parse octal to int64
	decimal, err := strconv.ParseInt(oct, 8, 64)
	if err != nil {
		return "", fmt.Errorf("invalid octal number: %s", oct)
	}

	return strconv.FormatInt(decimal, 10), nil
}