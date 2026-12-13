package utils

import "unicode"

func IsSafe(pwd string) bool {
	if len(pwd) < 8 {
		return false
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, c := range pwd {
		switch {
		case unicode.IsUpper(c):
			hasUpper = true
		case unicode.IsLower(c):
			hasLower = true
		case unicode.IsDigit(c):
			hasDigit = true
		case unicode.IsPunct(c) || unicode.IsSymbol(c):
			hasSpecial = true
		}
	}
	return hasUpper && hasLower && hasDigit && hasSpecial
}

func CheckAsciiLimit(pwd string, ll int32, ul int32) bool {
	for _, c := range pwd {
		if c >= ll && c <= ul {
			return true
		}
	}
	return false
}
