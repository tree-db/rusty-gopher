package compiler

// Shared exact native task identity helpers from the reviewed pinned
// archive/order source proof. The fixed artifact route consumes actual
// linked lists; the separate unused archive scheduler is not enabled.

import (
    "fmt"
    "strings"
)

func typedIRNativeInitExpectedSymbol(path, mainPath string) string {
	if path == mainPath {
		return "main..inittask"
	}
	const hex = "0123456789abcdef"
	lastSlash := strings.LastIndexByte(path, '/')
	var prefix strings.Builder
	for i := 0; i < len(path); i++ {
		c := path[i]
		if c <= ' ' || c == '%' || c == '"' || c >= 0x7f || (c == '.' && i > lastSlash) {
			prefix.WriteByte('%')
			prefix.WriteByte(hex[c>>4])
			prefix.WriteByte(hex[c&15])
		} else {
			prefix.WriteByte(c)
		}
	}
	return prefix.String() + "..inittask"
}

func typedIRNativeInitUniqueStrings(values []string) (map[string]bool, error) {
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		if value == "" || seen[value] {
			return nil, fmt.Errorf("invalid or duplicate native init fact identity")
		}
		seen[value] = true
	}
	return seen, nil
}
