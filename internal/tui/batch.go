package tui

import (
	"fmt"
	"unicode"
)

func parseBatchPaths(input string) ([]string, error) {
	var paths []string
	var token []rune
	var quote rune
	runes := []rune(input)
	for i := 0; i < len(runes); i++ {
		current := runes[i]
		if quote != 0 {
			if current == quote {
				quote = 0
				continue
			}
			if current == '\\' && i+1 < len(runes) && (runes[i+1] == quote || runes[i+1] == '\\') {
				i++
				current = runes[i]
			}
			token = append(token, current)
			continue
		}

		switch {
		case current == '\'' || current == '"':
			quote = current
		case unicode.IsSpace(current):
			if len(token) > 0 {
				paths = append(paths, string(token))
				token = token[:0]
			}
		default:
			token = append(token, current)
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("Unterminated quoted path")
	}
	if len(token) > 0 {
		paths = append(paths, string(token))
	}
	return paths, nil
}
