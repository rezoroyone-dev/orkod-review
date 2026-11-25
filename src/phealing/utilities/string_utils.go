package utilities

import (
	"strings"
	"unicode"
)

// IsNumericStr checks if s is non-empty and consists only of ASCII digits.
func IsNumericStr(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// TrimSpace is a re-export of strings.TrimSpace for convenience.
func TrimSpace(s string) string {
	return strings.TrimSpace(s)
}

// HasPrefix is a re-export of strings.HasPrefix for convenience.
func HasPrefix(s, prefix string) bool {
	return strings.HasPrefix(s, prefix)
}

// Contains is a re-export of strings.Contains for convenience.
func Contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

// ToLower is a re-export of strings.ToLower for convenience.
func ToLower(s string) string {
	return strings.ToLower(s)
}