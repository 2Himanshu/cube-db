package parser

import "strings"

func ParseText(text string) []string {

	var parts []string
	var currentPart strings.Builder
	inQuotes := false

	for _, char := range text {

		if char == '"' {
			inQuotes = !inQuotes
			continue
		}

		if char == ' ' && !inQuotes {
			if currentPart.Len() > 0 {
				parts = append(parts, currentPart.String())
				currentPart.Reset()
			}
			continue
		}
		currentPart.WriteRune(char)

	}

	if currentPart.Len() > 0 {
		parts = append(parts, currentPart.String())
	}

	return parts

}
