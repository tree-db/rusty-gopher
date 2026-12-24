package compiler

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// The existing legacy provider owns the authenticated seeded compatibility
// arithmetic and seed word fragments. The generic provider consumes those
// exact fragments, changing only the native language owner/dispatch carrier.
// Do not use an unrelated Rust RNG algorithm for a Go NewSource sequence.
//
//go:embed runtime/go_seeded_rand_owner.rs
var typedIRSeededRandOwnerRuntime string

const typedIRSeededRandGoVersion = "go1.26.3"

var typedIRSeededRandStockPins = []struct{ Path, Digest string }{
	{"math/rand/rng.go", "e301d938fe5dbe4ef5ff52f31de68d2547c3ab50da5c95bb21c49ea983a817ab"},
	{"math/rand/rand.go", "a57f58bcc4baa4ac71fb09a6f2a8ce525f6f097d7b9c7ea61f206bcfd910aa39"},
}

// Extract the actual pinned table as signed Go integers before serializing
// their word bits, the same data interpretation as the legacy emitter.
// This routine does not read/evaluate an original user's source body.
func typedIRSeededRandCooked(rng []byte) ([]string, error) {
	tree, err := parser.ParseFile(token.NewFileSet(), "rng.go", rng, 0)
	if err != nil {
		return nil, fmt.Errorf("parse pinned math/rand/rng.go: %w", err)
	}
	var cooked []string
	count := 0
	for _, decl := range tree.Decls {
		g, ok := decl.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR { continue }
		for _, raw := range g.Specs {
			spec, ok := raw.(*ast.ValueSpec)
			if !ok || len(spec.Names) != 1 || spec.Names[0].Name != "rngCooked" { continue }
			count++
			if len(spec.Values) != 1 {
				return nil, fmt.Errorf("invalid pinned math/rand seed declaration")
			}
			lit, ok := spec.Values[0].(*ast.CompositeLit)
			if !ok {
				return nil, fmt.Errorf("invalid pinned math/rand seed vector")
			}
			for _, element := range lit.Elts {
				sign := ""
				if neg, ok := element.(*ast.UnaryExpr); ok && neg.Op == token.SUB {
					sign, element = "-", neg.X
				}
				num, ok := element.(*ast.BasicLit)
				if !ok || num.Kind != token.INT {
					return nil, fmt.Errorf("invalid pinned math/rand seed element")
				}
				v, err := strconv.ParseInt(sign+num.Value, 10, 64)
				if err != nil { return nil, err }
				cooked = append(cooked, strconv.FormatUint(uint64(v), 10))
			}
		}
	}
	if count != 1 || len(cooked) != 607 {
		return nil, fmt.Errorf("unexpected pinned math/rand seed vector identity/length")
	}
	return cooked, nil
}

// The common loader supplies the actual selected Go environment; only
// the qualified 64-bit stock profile is admitted. The caller rechecks
// the same profile before publishing and emits existing Go BSD/PATENTS
// notices (the generated runtime includes the pinned copied seed table).
func typedIRSeededRandAssets(goVersion, goRoot, goOS, goArch string) (runtime, receipt []byte, err error) {
	if goVersion != typedIRSeededRandGoVersion || !filepath.IsAbs(goRoot) ||
		goOS != "linux" || goArch != "amd64" {
		return nil, nil, fmt.Errorf("typed seeded math/rand requires the actual Go1.26.3 linux/amd64 profile")
	}
	var rng []byte
	for _, pin := range typedIRSeededRandStockPins {
		raw, err := os.ReadFile(filepath.Join(goRoot, "src", filepath.FromSlash(pin.Path)))
		if err != nil { return nil, nil, err }
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != pin.Digest {
			return nil, nil, fmt.Errorf("stock seeded math/rand source differs: %s", pin.Path)
		}
		if pin.Path == "math/rand/rng.go" { rng = raw }
	}
	cooked, err := typedIRSeededRandCooked(rng)
	if err != nil { return nil, nil, err }
	// Reuse the exact existing provider kernel. No source-body-specific
	// local-shape gate, and no reimplementation of the stock word generator.
	runtime = []byte("const COOKED: [u64; 607] = [" + strings.Join(cooked, ",") + "];\n" +
		nativeLegacyRandRuntimePrefix + legacyRandStateWordBody + nativeLegacyRandIntn +
		nativeLegacyRandUint64 + nativeLegacyRandRuntimeSuffix + typedIRSeededRandOwnerRuntime)
	profile := struct {
		Schema string `json:"schema"`
		GoVersion string `json:"go_version"`
		GOOS string `json:"go_os"`
		GOARCH string `json:"go_arch"`
		StockSources []struct{ Path, Digest string } `json:"stock_sources"`
		Scope string `json:"scope"`
	}{
		"go2rust-seeded-rand/v1", goVersion, goOS, goArch,
		typedIRSeededRandStockPins,
		"explicit pinned stock NewSource/Source64 and New/*Rand owners; Seed, Intn, Int63n, Uint64; no global or custom RNG",
	}
	receipt, err = json.MarshalIndent(profile, "", "  ")
	if err != nil { return nil, nil, err }
	return runtime, append(receipt, '\n'), nil
}
