package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"testing"
)

func scanReceiverEndianProofs(t *testing.T, file string, src []byte) map[string]int64 {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, file, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
		Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	cfg := types.Config{Importer: importer.Default()}
	pkg, err := cfg.Check("example.invalid/receiver-endian", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, GoPackage: GoPackage{ImportPath: pkg.Path()}}
	e := Emitter{p: p, c: &Compiler{pkgs: map[string]*Package{pkg.Path(): p}, hasStandardAuditBinary: true}}
	out := map[string]int64{}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			sig := info.Defs[fn.Name].Type().(*types.Signature)
			checked := e.planReceiverEndianReads(fn, sig)
			for _, w := range checked {
				if _, exists := out[fn.Name.Name]; exists {
					t.Fatalf("unexpected multiple matched calls in %s", fn.Name.Name)
				}
				out[fn.Name.Name] = w.width
			}
		}
	}
	return out
}

func TestReceiverEndianWindowExact(t *testing.T) {
	const src = `package probe
import wire "encoding/binary"
type NamedBytes []byte
type Inner struct { Data []byte; Pos int }
type Cursor struct { Data []byte; Pos int; Wide int64; Named NamedBytes }
type Promoted struct { Inner }
func (c *Cursor) B16() uint16 { return wire.BigEndian.Uint16(c.Data[c.Pos:]) }
func (c *Cursor) B32() uint32 { return wire.BigEndian.Uint32((c.Data)[(c.Pos):]) }
func (c *Cursor) B64() uint64 { return wire.BigEndian.Uint64(c.Data[c.Pos:]) }
func (c *Cursor) L16() uint16 { return wire.LittleEndian.Uint16(c.Data[c.Pos:]) }
func (c *Cursor) L32() uint32 { return wire.LittleEndian.Uint32(c.Data[c.Pos:]) }
func (c *Cursor) L64() uint64 { return wire.LittleEndian.Uint64(c.Data[c.Pos:]) }
func (c *Cursor) Bound() uint16 { return wire.BigEndian.Uint16(c.Data[c.Pos:len(c.Data)]) }
func (c *Cursor) Full() uint16 { return wire.BigEndian.Uint16(c.Data[c.Pos:len(c.Data):cap(c.Data)]) }
func (c *Cursor) Other(d *Cursor) uint32 { return wire.BigEndian.Uint32(c.Data[d.Pos:]) }
func (c *Cursor) Offset() int { return c.Pos }
func (c *Cursor) Call() uint32 { return wire.BigEndian.Uint32(c.Data[c.Offset():]) }
func (c *Cursor) WideOffset() uint16 { return wire.BigEndian.Uint16(c.Data[c.Wide:]) }
func (c *Cursor) AliasField() uint16 { return wire.LittleEndian.Uint16(c.Named[c.Pos:]) }
func (c *Promoted) Embedded() uint16 { return wire.BigEndian.Uint16(c.Data[c.Pos:]) }
func (c *Cursor) Closure() uint16 { f:=func() uint16 { return wire.BigEndian.Uint16(c.Data[c.Pos:]) };return f() }
func (c *Cursor) Addr() uint32 { _ = &c; return wire.BigEndian.Uint32(c.Data[c.Pos:]) }
func (c Cursor) ByValue() uint64 { return wire.BigEndian.Uint64(c.Data[c.Pos:]) }
func Outside(c *Cursor) uint16 { return wire.BigEndian.Uint16(c.Data[c.Pos:]) }
type LocalEnd struct{}
func (LocalEnd) Uint16(data []byte) uint16 { return 4 }
var local LocalEnd
func (c *Cursor) Shadowed() uint16 { return local.Uint16(c.Data[c.Pos:]) }
`
	got := scanReceiverEndianProofs(t, "shape.go", []byte(src))
	want := map[string]int64{"B16": 2, "B32": 4, "B64": 8, "L16": 2, "L32": 4, "L64": 8}
	if len(got) != len(want) {
		t.Fatalf("eligible = %v; want %v", got, want)
	}
	for k, width := range want {
		if got[k] != width {
			t.Errorf("%s width = %d; want %d", k, got[k], width)
		}
	}
}

func TestReceiverEndianWindowPinnedPGIO(t *testing.T) {
	const file = "upstream/jackc-pgx-pgio-e2af963/internal/pgio/read.go"
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	got := scanReceiverEndianProofs(t, file, src)
	if len(got) != 3 || got["Uint16"] != 2 || got["Uint32"] != 4 || got["Uint64"] != 8 {
		t.Fatalf("expected exactly three original cursor methods; got %v", got)
	}
}
