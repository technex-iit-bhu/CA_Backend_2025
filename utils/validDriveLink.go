package utils

import "strings"

func IsValidDriveLink(link string) bool {
	trimmed := strings.TrimSpace(link)
	if trimmed == "" {
		return false
	}
	lower := strings.ToLower(trimmed)
	validPrefixes := []string{
		"https://drive.google.com",
		"https://docs.google.com",
		"http://drive.google.com",
		"http://docs.google.com",
	}
	for _, prefix := range validPrefixes {
		if strings.HasPrefix(lower, prefix) {
			if len(lower) == len(prefix) {
				return true
			}
			next := lower[len(prefix)]
			if next == '/' || next == '?' || next == '#' {
				return true
			}
		}
	}
	return false
}
