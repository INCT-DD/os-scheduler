package utils

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// RemoveAccents removes all diacritical marks (accents) from a string
func RemoveAccents(input string) string {
	// Normalize to decomposed form (NFD)
	t := norm.NFD.String(input)

	// Remove non-spacing marks (accents)
	result := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, t)
	return result
}
