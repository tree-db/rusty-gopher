package licenses

import _ "embed"

//go:embed gojq-runewidth/go-runewidth-MIT
var runewidthMIT string

//go:embed gojq-runewidth/uniseg-MIT
var unisegMIT string

//go:embed gojq-runewidth/Unicode-13-notice
var runewidthUnicode13 string

//go:embed gojq-runewidth/Unicode-15-notice
var runewidthUnicode15 string

// Runewidth preserves the exact notices for the pinned native cell-width provider.
func Runewidth() map[string][]byte {
	return map[string][]byte{
		"go-runewidth-MIT": []byte(runewidthMIT),
		"uniseg-MIT":        []byte(unisegMIT),
		"Unicode-13-notice": []byte(runewidthUnicode13),
		"Unicode-15-notice": []byte(runewidthUnicode15),
	}
}
