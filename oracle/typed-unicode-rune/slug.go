package slug

import (
    "strings"
    "unicode"
)

func Word(r rune) (bool, rune) {
    return unicode.IsLetter(r) || unicode.IsNumber(r), unicode.ToLower(r)
}
func Lower(s string) string { return strings.ToLower(s) }
