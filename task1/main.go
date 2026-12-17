package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const Minlenght, StrongLength = 6, 12

func Check(password string) (score int, level, missing string) {
	length := utf8.RuneCountInString(password)
	if length < Minlenght {
		return 0, "too short", "-"
	}
	var hasLower, hasUpper, hasDigit, hasSymbol bool

	for _, r := range password {
		switch {
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsDigit(r):
			hasDigit = true
		case !unicode.IsSpace(r):
			hasSymbol = true
		}
	}

	var miss []string

	if hasLower {
		score++
	} else {
		miss = append(miss, "lowercase")
	}

	if hasUpper {
		score++
	} else {
		miss = append(miss, "uppercase")
	}

	if hasDigit {
		score++
	} else {
		miss = append(miss, "digit")
	}

	if hasSymbol {
		score++
	} else {
		miss = append(miss, "symbol")
	}

	if length >= StrongLength {
		score++
	} else {
		miss = append(miss, "12+ characters")
	}

	switch score {
	case 0, 1, 2:
		level = "weak"
	case 3:
		level = "medium"
	case 4:
		level = "strong"
	case 5:
		level = "very strong"
	}

	if len(miss) == 0 {
		missing = "-"
	} else {
		missing = strings.Join(miss, ", ")
	}

	return score, level, missing

}
func main() {
	passwords := []string{
		"abc",
		"password",
		"Passw0rd",
		"Passw0rd!",
		"correct horse battery",
		"Қазақстан-2026!",
	}

	for _, p := range passwords {
		score, level, missing := Check(p)
		fmt.Printf("%-24q score=%d %-11s missing: %s\n", p, score, level, missing)
	}
}
