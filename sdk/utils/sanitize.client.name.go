package utils

import (
	"regexp"
	"strings"
)

// SanitizeClientName converts a string into a lowercase, directory-friendly name
func SanitizeClientName(input string) string {
	// Convert to lowercase
	input = strings.ToLower(input)

	// Remove accents
	input = RemoveAccents(input)

	// Replace any non-letter or non-number with a hyphen
	re := regexp.MustCompile(`[^a-z0-9]+`)
	input = re.ReplaceAllString(input, ".")

	// Trim hyphens from beginning and end
	input = strings.Trim(input, ".")

	return input
}
