package splitproof

import "strings"

func Private(s string, i int) (int, string) {
	parts := strings.Split(s, "\x00\xff")
	return len(parts), parts[i]
}

func Alias(s string) string {
	parts := strings.Split(s, "\x00\xff")
	alias := parts
	alias[0] = "changed\xff"
	return parts[0]
}

func Capacity(s string) int {
	parts := strings.Split(s, "\x00\xff")
	return cap(parts) + len(parts[0])
}

func Rebind(s string) string {
	parts := strings.Split(s, "\x00\xff")
	parts = strings.Split(s, "-")
	return parts[0]
}

func Dynamic(s, sep string) string {
	parts := strings.Split(s, sep)
	return parts[0]
}

func Escape(s string) []string {
	parts := strings.Split(s, "\x00\xff")
	return parts
}

func Empty(s string) int {
	parts := strings.Split(s, "")
	return len(parts)
}

func Discard(s string) {
	_ = strings.Split(s, "\x00\xff")
}
