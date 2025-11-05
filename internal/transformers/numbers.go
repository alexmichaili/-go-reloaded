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
		// Check if this is a number conversion modifier
		if tokens[i].Type == pipeline.MODIFIER {
			modifier := tokens[i].Value
			
			if modifier == "(hex)" || modifier == "(bin)" || modifier == "(oct)" {
				// Try to find preceding number to convert
				converted := false
				
				// Check pattern: number + space + modifier
				if i >= 2 && tokens[i-1].Type == pipeline.SPACE && tokens[i-2].Type == pipeline.WORD {
					number := tokens[i-2].Value
					var convertedValue string
					var err error

					if modifier == "(hex)" {
						convertedValue, err = ConvertHexToDecimal(number)
					} else if modifier == "(bin)" {
						convertedValue, err = ConvertBinaryToDecimal(number)
					} else if modifier == "(oct)" {
						convertedValue, err = ConvertOctalToDecimal(number)
					}

					if err == nil && convertedValue != "" {
						// Replace the number, remove the space and modifier
						result[len(result)-2].Value = convertedValue
						// Remove the space token
						result = result[:len(result)-1]
						converted = true
					}
				}
				
				// Check pattern: number + modifier (no space)
				if !converted && i >= 1 && tokens[i-1].Type == pipeline.WORD {
					number := tokens[i-1].Value
					var convertedValue string
					var err error

					if modifier == "(hex)" {
						convertedValue, err = ConvertHexToDecimal(number)
					} else if modifier == "(bin)" {
						convertedValue, err = ConvertBinaryToDecimal(number)
					} else if modifier == "(oct)" {
						convertedValue, err = ConvertOctalToDecimal(number)
					}

					if err == nil && convertedValue != "" {
						// Replace the number
						result[len(result)-1].Value = convertedValue
						converted = true
					}
				}
				
				if converted {
					// Skip the modifier token
					continue
				} else {
					// No conversion possible - remove modifier entirely
					// Also remove preceding space if it exists
					if len(result) > 0 && result[len(result)-1].Type == pipeline.SPACE {
						result = result[:len(result)-1]
					}
					continue
				}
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