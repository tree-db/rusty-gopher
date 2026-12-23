package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

const nativeStartupBuilderCalls = `package p
import std "strings"
type printer struct {}
func text(again bool) string {
	var b std.Builder
	b.WriteString("start")
	var p printer
	p.forward(&b, again)
	b.WriteByte('!')
	return b.String()
}
func (p *printer) forward(b *std.Builder, again bool) {
	if again { p.forward(b, false) }
	if b.Len() > 0 { b.WriteString(b.String()) }
	emit(b, "suffix")
}
`

// This is a typed ownership unit, not a substitute for running the
// original encoder. The pure Writer census must recognize actual
// ordinary Writer families; the test installs no native ABI.
const nativeStartupBuilderEncoder = `package p
import ("bytes"; "io"; "strings")
type packer struct {
	w interface { io.Writer; io.ByteWriter; io.StringWriter }
	scratch [64]byte
}
type bounded struct { data []byte; n int }
func (*bounded) Write(b []byte) (int, error) { return len(b), nil }
func (*bounded) WriteByte(byte) error { return nil }
func (*bounded) WriteString(s string) (int, error) { return len(s), nil }
func (p *packer) put(s string) {
	p.w.Write(nil)
	p.w.WriteByte('x')
	p.w.WriteString(s)
}
func bytesText(s string) {
	var b bytes.Buffer
	(&packer{w: &b}).put(s)
}
func shortText(s string) {
	b := &bounded{}
	(&packer{w: b}).put(s)
}
func plainText(s string) string {
	var b strings.Builder
	(&packer{w: &b}).put(s)
	return b.String()
}
func emit(b *strings.Builder, s string) {
	(&packer{w: b}).put(s)
}
`

func nativeStartupBuilderTestPackage(t *testing.T, imp types.Importer, sources ...string) *Package {
	t.Helper()
	fset := token.NewFileSet()
	fnames := []string{"calls.go", "encoder.go", "extra.go"}
	var files []*ast.File
	for i, source := range sources {
		f, err := parser.ParseFile(fset, fnames[i], source, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Implicits: map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: imp, Sizes: types.SizesFor("gc", "amd64")}
	pkg, err := cfg.Check("example.invalid/closed-builder", fset, files, info)
	if err != nil {
		t.Fatal(err)
	}
	return &Package{GoPackage: GoPackage{ImportPath: pkg.Path()}, Type: pkg, Info: info, Files: files}
}

func TestNativeStartupBuilderBindings(t *testing.T) {
	imp := importer.Default()
	for _, tc := range []struct {
		label, from, to, extra string
		accept                 bool
	}{
		{"recursive-same-builder", "", "", "", true},
		{"disjoint-stock-binding", "", "", `import "strings"
func capacity() int { var b strings.Builder; return b.Cap() }`, true},
		{"nil-ingress-in-another-file", "", "", `func other() { var p printer; p.forward(nil, false) }`, false},
		{"method-value-ingress", "", "", `func other() { var p printer; _ = p.forward }`, false},
		{"interface-ingress", "", "", `import "strings"
type dynamic interface { forward(*strings.Builder, bool) }`, false},
		{"copied-builder", "p.forward(&b, again)", "duplicate := b; p.forward(&duplicate, again)", "", false},
		{"captured-pointer", `emit(b, "suffix")`, `func() { emit(b, "suffix") }()`, "", false},
		{"unadmitted-storage", `emit(b, "suffix")`, `var payload any = b; _ = payload`, "", false},
		{"same-import-other-operation", `b.WriteByte('!')`, `b.WriteByte('!'); _ = std.ToUpper("x")`, "", false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			src := nativeStartupBuilderCalls
			if tc.from != "" {
				src = strings.Replace(src, tc.from, tc.to, 1)
			}
			in := []string{src, nativeStartupBuilderEncoder}
			if tc.extra != "" {
				in = append(in, "package p\n"+tc.extra)
			}
			p := nativeStartupBuilderTestPackage(t, imp, in...)
			owner := p.Type.Scope().Lookup("packer").Type().(*types.Named)
			writer := planClosedEncoderWriter(p, owner)
			if writer == nil {
				t.Fatal("typed shared Writer shape was not available")
			}
			file := p.Files[0]
			q := proveNativeStartupBuilder(p, file, file.Imports[0], writer)
			if !tc.accept {
				if q != nil {
					t.Fatal("foreign use or missing pointer proof was admitted")
				}
				return
			}
			if q == nil || q.locals != 1 || q.formals != 2 || q.sinks != 1 ||
				q.writer != writer || q.matchesWriter(nil) ||
				proveNativeStartupBuilder(p, file, file.Imports[0], nil) != nil {
				t.Fatal("expected one zero local, two borrowed formals and a pending Encoder sink")
			}
			encoder := p.Files[1]
			r := proveNativeStartupBuilder(p, encoder, encoder.Imports[2], writer)
			if r == nil || r.locals != 2 || r.formals != 2 || r.sinks != 2 || r.writer != writer {
				t.Fatal("opposite import lost the two real Encoder boxes or the caller closure")
			}
			if len(p.Files) == 3 {
				other := p.Files[2]
				if proveNativeStartupBuilder(p, other, other.Imports[0], writer) != nil {
					t.Fatal("a separate unsupported Builder observer inherited readiness")
				}
			}
		})
	}
}
