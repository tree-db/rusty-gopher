package compiler

import (
	"strings"
	"testing"
)

func TestExplicitStartupBase64OnlyUsesExistingRawAndPaddedCapabilities(t *testing.T) {
	const original = `package sample
import enc "encoding/base64"
func encode(x string) string {
	return enc.StdEncoding.EncodeToString([]byte(x))
}
func decode(s string) ([]byte, error) {
	if s == string(enc.StdPadding) { return nil, nil }
	return enc.RawStdEncoding.DecodeString(s)
}
`
	for _, tc := range []struct {
		name, src string
		want bool
	}{
		{"direct physical binding", original, true},
		{"retained encoder", original+"\nvar retained = enc.StdEncoding\n", false},
		{"uncovered padded decoder", strings.Replace(original, "enc.RawStdEncoding.DecodeString", "enc.StdEncoding.DecodeString", 1), false},
		{"outside normal body", original+"\nfunc init() { _ = enc.StdEncoding.EncodeToString([]byte{}) }\n", false},
		{"unproved callback", original+"\nvar callback = func() string { return enc.StdEncoding.EncodeToString([]byte{}) }\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs, p := typedRawBase64Sample(t, tc.src)
			c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}, stockBase64: true}
			f := p.Files[0]
			e := Emitter{c: c, p: p}
			if got := e.checkedStartupBase64Uses(f, f.Imports[0]); got != tc.want {
				t.Fatalf("physical Base64 startup use = %t, want %t", got, tc.want)
			}
		})
	}
}
