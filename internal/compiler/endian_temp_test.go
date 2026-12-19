package compiler

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"sort"
	"strings"
	"testing"
)

func TestExactEndianTempShape(t *testing.T) {
	const prolog = `package example
import bin "encoding/binary"
var Sink []byte
func bump(x uint64) uint64 { return x+1 }
type localOrderType int
func(localOrderType) PutUint64([]byte,uint64){}
var localOrder = localOrderType(0)
`
	type fixture struct {
		name, body string
		accepted   bool
	}
	tests := []fixture{
		{"mixedCandidates", "var yes [8]byte; bin.BigEndian.PutUint64(yes[:],word);dst=append(dst,yes[:]...); var no [8]byte; bin.BigEndian.PutUint64(no[:],word);dst=append(dst,no[:]...); Sink=no[:]", true},
		{"be64", "var x [8]byte; bin.BigEndian.PutUint64(x[:],^word); dst=append(dst,x[:]...)", true},
		{"le32", "var x [4]byte; bin.LittleEndian.PutUint32(x[:],word32); dst=append(dst,x[:]...)", true},
		{"be16", "var x [2]byte; bin.BigEndian.PutUint16(x[:],word16); dst=append(dst,x[:]...)", true},
		{"twoUsesEscape", "var x [8]byte; bin.BigEndian.PutUint64(x[:],word); Sink=x[:]", false},
		{"threeUsesAlias", "var x [8]byte; bin.BigEndian.PutUint64(x[:],word); dst=append(dst,x[:]...); Sink=x[:]", false},
		{"readAgain", "var x [8]byte; bin.BigEndian.PutUint64(x[:],word); dst=append(dst,x[:]...); _=x[0]", false},
		{"capture", "var x [8]byte; bin.BigEndian.PutUint64(x[:],word); dst=append(dst,x[:]...); defer func(){Sink=x[:]}()", false},
		{"partialStore", "var x [8]byte; bin.BigEndian.PutUint64(x[1:],word); dst=append(dst,x[:]...)", false},
		{"partialSpread", "var x [8]byte; bin.BigEndian.PutUint64(x[:],word); dst=append(dst,x[1:]...)", false},
		{"differentExtent", "var x [16]byte; bin.BigEndian.PutUint64(x[:],word); dst=append(dst,x[:]...)", false},
		{"narrow", "var x [2]byte; bin.BigEndian.PutUint64(x[:],word); dst=append(dst,x[:]...)", false},
		{"intervening", "var x [8]byte; bin.BigEndian.PutUint64(x[:],word); _=len(dst); dst=append(dst,x[:]...)", false},
		{"otherDst", "var x [8]byte; bin.BigEndian.PutUint64(x[:],word); dst=append(other,x[:]...)", false},
		{"rhsCall", "var x [8]byte; bin.BigEndian.PutUint64(x[:],bump(word)); dst=append(dst,x[:]...)", false},
		{"overwritten", "var x [8]byte; bin.BigEndian.PutUint64(x[:],word); x[3]=22; dst=append(dst,x[:]...)", false},
		{"shadowPkg", "var x [8]byte; localOrder.PutUint64(x[:],word); dst=append(dst,x[:]...)", false},
		{"partialBranches", "var x [8]byte;if word>0 {bin.BigEndian.PutUint64(x[:],word)};dst=append(dst,x[:]...)", false},
		{"initializer", "var x = [8]byte{1};bin.BigEndian.PutUint64(x[:],word);dst=append(dst,x[:]...)", false},
		{"shadowAppend", "append:=func(a []byte,b ...byte)[]byte{return a};var x [8]byte;bin.BigEndian.PutUint64(x[:],word);dst=append(dst,x[:]...)", false},
	}
	var all strings.Builder
	all.WriteString(prolog)
	for _, tc := range tests {
		fmt.Fprintf(&all, "func %s(dst, other []byte, word uint64, word32 uint32, word16 uint16) []byte {%s;return dst}\n", tc.name, tc.body)
	}
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "fixture.go", all.String(), 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	cfg := types.Config{Importer: importer.Default()}
	if _, err := cfg.Check("example.invalid/proof", fs, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, v := range tests {
		want[v.name] = v.accepted
	}
	var names []string
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			if accepted, found := want[fn.Name.Name]; found {
				p := planEndianTemps(fn, info)
				yes := p != nil && len(p.array) == 1 && len(p.store) == 1 && len(p.spread) == 1
				if yes != accepted {
					t.Errorf("%s eligible=%v want %v", fn.Name, yes, accepted)
				}
				names = append(names, fn.Name.Name)
			}
		}
	}
	sort.Strings(names)
	if len(names) != len(tests) {
		t.Fatal(names)
	}
}
