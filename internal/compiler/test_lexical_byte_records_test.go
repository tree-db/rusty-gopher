package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"testing"
)

func lexicalTestRecordProbe(t *testing.T, inputs map[string][]byte) (*Compiler, *Package) {
	t.Helper()
	fs := token.NewFileSet()
	var files []*ast.File
	for path, data := range inputs {
		f, err := parser.ParseFile(fs, path, data, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	typed, err := cfg.Check("example.invalid/lexical-test-records", fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Info: info, Type: typed, Files: files}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{typed.Path(): p}, testRoots: map[*types.Func]bool{}}
	for _, file := range files {
		for _, d := range file.Decls {
			if f, ok := d.(*ast.FuncDecl); ok && goTestSyntax(f, "T") && testingParam(p, f, "T") {
				fn := p.Info.Defs[f.Name].(*types.Func)
				c.testRoots[fn] = true
			}
		}
	}
	return c, p
}

func TestLexicalByteRecordUses(t *testing.T) {
	const code = `package probe
import ("testing"; "bytes"; "sort")
func TestLive(t *testing.T) {
	type Row struct { key []byte; id uint64; saved []byte }
	x := Row{key: []byte{1,2,3}}
	y := x
	y.key = y.key[:1:1]
	a := append([]Row(nil), x,y)
	sort.Slice(a,func(i,j int)bool {
        if v:=bytes.Compare(a[i].key,a[j].key);v!=0 {return v<0}
        return a[i].id<a[j].id
    })
	for i := range a {if a[i].saved != nil { t.Fatal("zero value") }}
}
func TestEscape(t *testing.T) {
	type Escaped struct { key []byte }
	a := Escaped{}
	var box any = a
	_ = box
}
func TestAddress(t *testing.T) {
	type Addressed struct { key []byte }
	a := Addressed{[]byte{1}}
	_ = &a.key[0]
}
func TestClosure(t *testing.T) {
	type Captured struct { key []byte }
	a := Captured{}
	_ = func() []byte { return a.key }
}
func TestOpaqueSort(t *testing.T) {
	type Indirect struct { key []byte }
	a := []Indirect{{}}
	f := func()(int){return len(a)}
    _ = f
}
func TestBlank(t *testing.T) {
	type Blank struct { key []byte }
	var a Blank
	_ = a
}
func TestForeignField(t *testing.T) {
	type Foreign struct { key []int }
	x := Foreign{}
	_ = x
}
`
	c, _ := lexicalTestRecordProbe(t, map[string][]byte{"scope_test.go": []byte(code)})
	c.collectLexicalTestByteRecords()
	got := map[string]bool{}
	for n := range c.lexicalTestByteRecords {
		got[n.Obj().Name()] = true
		if testPrintRecord(n) != nil {
			t.Errorf("%s accidentally opened dynamic fmt support", n.Obj())
		}
	}
	if len(got) != 2 || !got["Row"] || !got["Blank"] {
		t.Fatalf("admitted %v; want only Row and Blank", got)
	}
}

func lexicalTestOriginalMVCCProbe(t *testing.T) (*Compiler, *Package) {
	t.Helper()
	src := filepath.Join("..", "..", "upstream", "treedb-mvcc", "internal", "mvcckey")
	hashes := map[string]string{
		"codec.go":      "b506d858b5821e7489c79e1a4d90fff84ee1807bc86e527563322ce22e142775",
		"read_batch.go": "d5c1a6f9e4d1ed2c8406d909a53b4fe00e3bae0864e489b2e7945e22104d632b",
		"codec_test.go": "48e8f814c9f3663ff026c7c5eabae73bfb6f714493bab4095177db93b1b420d5",
	}
	inputs := map[string][]byte{}
	for p, want := range hashes {
		data, err := os.ReadFile(filepath.Join(src, p))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != want {
			t.Fatalf("pinned %s differs: %v", p, err)
		}
		inputs[p] = data
	}
	return lexicalTestRecordProbe(t, inputs)
}

func TestLexicalByteRecordOriginalTreeDBShape(t *testing.T) {
	c, _ := lexicalTestOriginalMVCCProbe(t)
	c.collectLexicalTestByteRecords()
	for n, r := range c.lexicalTestByteRecords {
		if n.Obj().Name() == "item" && r.NumFields() == 3 && c.fs.Position(n.Obj().Pos()).Line == 62 {
			return
		}
	}
	t.Fatal("unchanged TestEncodedOrdering... item at codec_test.go:62 failed the lexical storage-use proof")
}

func TestLexicalPointerRecordUses(t *testing.T) {
	const code = `package probe
import "testing"
type Carrier struct { n int }
func (c *Carrier) Add(n int) int { return c.n + n }
func TestLive(t *testing.T) {
	p := &Carrier{n: 6}
	type Row struct { owner *Carrier; operand int }
	rows := []Row{{p, 2}}
	rows = append(rows, Row{p, 3})
	for _, r := range rows {
		if got := r.owner.Add(r.operand); got == 0 { t.Error(got) }
	}
}
func TestExtract(t *testing.T) {
	type Extracted struct { owner *Carrier }
	r := Extracted{&Carrier{}}
	p := r.owner
	_ = p
}
func TestMethodValue(t *testing.T) {
	type SavedMethod struct { owner *Carrier }
	r := SavedMethod{&Carrier{}}
	f := r.owner.Add
	_ = f
}
func TestFormat(t *testing.T) {
	type Formatted struct { owner *Carrier }
	r := Formatted{&Carrier{}}
	t.Log(r)
}
func TestAddressPointerField(t *testing.T) {
	type AddressedPointer struct { owner *Carrier }
	r := AddressedPointer{&Carrier{}}
	p := &r.owner
	_ = p
}
`
	c, _ := lexicalTestRecordProbe(t, map[string][]byte{"scope_test.go": []byte(code)})
	c.collectLexicalTestByteRecords()
	got := map[string]bool{}
	for n := range c.lexicalTestByteRecords {
		got[n.Obj().Name()] = true
		if testPrintRecord(n) != nil {
			t.Errorf("%s accidentally admitted pointer-row fmt", n.Obj())
		}
	}
	if len(got) != 1 || !got["Row"] {
		t.Fatalf("admitted %v; want only Row", got)
	}
}
