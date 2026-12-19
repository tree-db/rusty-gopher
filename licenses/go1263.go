// Package licenses embeds the canonical third-party notices included by the compiler.
package licenses

import _ "embed"

//go:embed go-1.26.3/LICENSE
var go1263License string

//go:embed go-1.26.3/PATENTS
var go1263Patents string

// Go1263 returns the Go 1.26.3 license and patent grant as independent byte slices.
func Go1263() (license, patents []byte) {
	return []byte(go1263License), []byte(go1263Patents)
}
