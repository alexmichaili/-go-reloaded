package pipeline

import (
	"strconv"
	"strings"
)

// ProcessNumbers converts hex/bin annotations to decimal
func ProcessNumbers(tokens []string) []string {
	result := make([]string, 0, len(tokens))
	
	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		
		if token == "(hex)" && i > 0 {
			if val, err := strconv.ParseInt(result[len(result)-1], 16, 64); err == nil {
				result[len(result)-1] = strconv.FormatInt(val, 10)
			}
		} else if token == "(bin)" && i > 0 {
			if val, err := strconv.ParseInt(result[len(result)-1], 2, 64); err == nil {
				result[len(result)-1] = strconv.FormatInt(val, 10)
			}
		} else if !strings.HasPrefix(token, "(hex)") && !strings.HasPrefix(token, "(bin)") {
			result = append(result, token)
		}
	}
	
	return result
}