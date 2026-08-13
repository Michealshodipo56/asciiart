package main

import (
	"fmt"
	"os"
	"strings"
)

func ascii(input, banner string) (string, error) {
	// Validate input
	if input == "" {
		return "", nil
	}

	// Read banner file
	filename := "banners/" + banner + ".txt"
	content, err := os.ReadFile(filename)
	if err != nil {
		return "", fmt.Errorf("could not read banner file: %v", err)
	}

	// Split content into lines
	lines := strings.Split(string(content), "\n")

	// Split input by newlines (handle both \n and \\n)
	inputLines := strings.Split(strings.ReplaceAll(input, "\\n", "\n"), "\n")

	var result strings.Builder

	for lineIndex, line := range inputLines {
		if line == "" {
			// Add empty line for actual newlines
			if lineIndex < len(inputLines)-1 {
				result.WriteString("\n")
			}
			continue
		}

		// Generate 8 rows for each line of text (ASCII art height)
		for row := 0; row < 8; row++ {
			for _, char := range line {
				asciiValue := int(char)
				// Check if character is printable ASCII (32-126)
				if asciiValue < 32 || asciiValue > 126 {
					continue
				}

				// Calculate the starting index for this character
				// Each character takes 8 lines, starting from line 1 (after the first empty line)
				charStartIndex := (asciiValue-32)*9 + 1

				// Get the specific row for this character
				if charStartIndex+row < len(lines) {
					result.WriteString(lines[charStartIndex+row])
				}
			}
			result.WriteString("\n")
		}
	}

	return result.String(), nil
}
