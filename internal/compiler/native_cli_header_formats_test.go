package compiler

import (
	"fmt"
	"strings"
	"testing"
)

func TestNativeCLIHeaderUsesGoIndexedStringOperands(t *testing.T) {
	const fromCLI = `%[1]s - Go implementation of jq

Version: %s (rev: %s/%s)

Synopsis:
  %% echo '{"foo": 128}' | %[1]s '.foo'

Usage:
  %[1]s [OPTIONS]

`
	values := []string{"gojq", "0.12.17", "HEAD", "go1.26.3"}
	for _, raw := range []string{fromCLI, "%s %s (rev: %s/%s)\n", "%[4]s %[1]s %s %[3]s %%"} {
		p, ok := nativeCLIHeaderPieces(raw, len(values))
		if !ok {
			t.Fatalf("stock Go header shape refused: %q", raw)
		}
		var out strings.Builder
		for _, piece := range p {
			if piece.index < 0 {
				out.WriteString(piece.text)
			} else {
				out.WriteString(values[piece.index])
			}
		}
		want := fmt.Sprintf(raw, values[0], values[1], values[2], values[3])
		if out.String() != want {
			t.Fatalf("indexed rendering of %q == %q, stock Go wants %q", raw, out.String(), want)
		}
	}
	for _, raw := range []string{"%[0]s", "%[5]s", "%[1]d", "%s %", "%[1]s", "%[01]s", "%[1s", "%*s"} {
		if _, ok := nativeCLIHeaderPieces(raw, len(values)); ok {
			t.Fatalf("unowned format gained an emitter: %s", raw)
		}
	}
}
