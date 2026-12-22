package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestJSONV1NumberedSourceClosedCursor(t *testing.T) {
	const src = "package example\n" +
		"import (j \"encoding/json\"; \"io\"; \"strings\")\n" +
		"func local() (any,error) {\n" +
		" d := j.NewDecoder(strings.NewReader(\"{\\\"n\\\":9007199254740993,\\\"list\\\":[-0,1e+2,1.00]} null\"))\n" +
		" d.UseNumber()\n" +
		" var out any\n" +
		" err := d.Decode(&out)\n" +
		" return out, err\n" +
		"}\n" +
		"func assembled(r io.Reader) func() (any,error) {\n" +
		" d := j.NewDecoder(r)\n" +
		" d.UseNumber()\n" +
		" pull := func() (out any, err error) { err = d.Decode(&out); return }\n" +
		" return pull\n" +
		"}\n" +
		"func scalarMode() (any,error) {\n" +
		" d := j.NewDecoder(strings.NewReader(\"2\"))\n" +
		" var out any\n" +
		" err := d.Decode(&out)\n" +
		" return out, err\n" +
		"}\n" +
		"func aliasReader() (any,error) {\n" +
		" d := j.NewDecoder(strings.NewReader(\"2\"))\n" +
		" d.UseNumber()\n" +
		" alias := d\n" +
		" var out any\n" +
		" err := alias.Decode(&out)\n" +
		" return out, err\n" +
		"}\n" +
		"func beforeMode() (any,error) {\n" +
		" d := j.NewDecoder(strings.NewReader(\"1 2\"))\n" +
		" var out any\n" +
		" if err := d.Decode(&out); err != nil { return nil,err }\n" +
		" d.UseNumber()\n" +
		" err := d.Decode(&out)\n" +
		" return out, err\n" +
		"}\n"
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "numbered.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	i := &types.Info{
		Types: make(map[ast.Expr]types.TypeAndValue),
		Defs: make(map[*ast.Ident]types.Object),
		Uses: make(map[*ast.Ident]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}
	conf := types.Config{Importer: importer.Default()}
	if _, err := conf.Check("example", fs, []*ast.File{file}, i); err != nil {
		t.Fatal(err)
	}
	tests := map[string][3]bool{
		"local": {true,true,false},
		"assembled": {true,false,true},
		"scalarMode": {false,false,false},
		"aliasReader": {false,false,false},
		"beforeMode": {false,false,false},
	}
	for _, x := range file.Decls {
		f, _ := x.(*ast.FuncDecl)
		if f == nil {
			continue
		}
		want, ok := tests[f.Name.Name]
		if !ok {
			t.Fatal("unexpected Go test function")
		}
		p := planJSONV1NumberedSource(i,f.Body,0)
		got := [3]bool{p!=nil,jsonV1NumberedClosedMemory(i,p),p!=nil && len(p.pullClosures)==1}
		if got != want || p!=nil && len(p.decode)!=1 {
			t.Errorf("%s: typed plan/memory/captured = %v; want %v", f.Name.Name, got, want)
		}
	}
}
