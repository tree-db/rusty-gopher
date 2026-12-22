package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// Type-check only. None of these checks emits or executes a witness.
func TestBufferedSpareDecimalCapturePlan(t *testing.T) {
	const text = `package ordinary

import (
	"bufio"
	"os"
	"strconv"
)
func ordinary() {
	w := bufio.NewWriter(os.Stdout)
	for _, v := range []int64{9, -12, 54} {
		b := w.AvailableBuffer()
		b = strconv.AppendInt(b, v, 10)
		b = append(b, '|')
		w.Write(b)
	}
	w.Flush()
}
func otherBase() {
	w := bufio.NewWriter(os.Stdout)
	for _, v := range []int64{9, 54} {
		b := w.AvailableBuffer()
		b = strconv.AppendInt(b, v, 16)
		w.Write(b)
	}
	w.Flush()
}
func dynamicRows(values []int64) {
	w := bufio.NewWriter(os.Stdout)
	for _, v := range values {
		b := w.AvailableBuffer()
		b = strconv.AppendInt(b, v, 10)
		w.Write(b)
	}
	w.Flush()
}
func extraEscape() {
	w := bufio.NewWriter(os.Stdout)
	for _, v := range []int64{9, 54} {
		b := w.AvailableBuffer()
		b = strconv.AppendInt(b, v, 10)
		discard(w)
		w.Write(b)
	}
	w.Flush()
}
func discard(*bufio.Writer) {}
func typedPlain(d []byte, i int64) []byte { return strconv.AppendInt(d, i, 10) }
func typedEffectValue(d []byte, read func() int64) []byte { return strconv.AppendInt(d, read(), 10) }
func typedEffectWindow(read func() []byte, i int64) []byte { return strconv.AppendInt(read(), i, 10) }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "ordinary.go", text, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: importer.Default(), GoVersion: "go1.26"}
	pkg, err := cfg.Check("example.invalid/buffered-spare-decimal", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path()}, Type: pkg, Files: []*ast.File{file}, Info: info}
	c := &Compiler{root: ".", fs: fset, pkgs: map[string]*Package{p.ImportPath: p},
		stockRegularReadIO: true, stockProcessOS: true, stockScannerBufio: true,
		standardLiteralStrconv: true, nativeBufioGraph: true, heapProfileName: heapMode}
	e := Emitter{c: c, p: p}
	checked := 0
	for _, d := range file.Decls {
		f, _ := d.(*ast.FuncDecl)
		if f == nil || f.Name.Name == "discard" {
			continue
		}
		var which int
		switch f.Name.Name {
		case "typedPlain":
			which = -1
		case "typedEffectValue":
			which = 1
		case "typedEffectWindow":
			which = 0
		default:
			which = -2
		}
		if which != -2 {
			call := f.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
			if !e.exactDecimalAppendInt(call, c.standardImportedFunc(p, call)) {
				t.Fatalf("%s: lost exact typing", f.Name.Name)
			}
			var want ast.Expr
			if which >= 0 {
				want = call.Args[which]
			}
			if got := e.decimalAppendIntEffectfulOperand(call); got != want {
				t.Fatalf("%s: effectful operand = %v, want %v", f.Name.Name, got, want)
			}
			continue
		}
		got := e.planExampleBufferedByteWrites(f.Body)
		if (got != nil) != (f.Name.Name == "ordinary") {
			t.Fatalf("%s: selected capture = %t", f.Name.Name, got != nil)
		}
		if f.Name.Name == "ordinary" {
			// The old Fprint route is not used to authorize this new graph.
			if legacy, _ := e.planExampleBufferedStdout(f.Body); legacy != nil {
				t.Fatal("ordinary byte writes passed the unrelated Fprint planner")
			}
			c.heapProfileName = ""
			if e.planExampleBufferedByteWrites(f.Body) != nil {
				t.Fatal("a returned buffer with appends needs the pinned heap profile")
			}
			c.heapProfileName = heapMode
		}
		checked++
	}
	if checked != 4 {
		t.Fatalf("checked %d planned capture shapes", checked)
	}
}
