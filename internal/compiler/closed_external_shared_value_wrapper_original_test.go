//go:build rg_original_shared_scalar_external_byte

package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/doc"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"strings"
	"testing"
)

type sharedExternalExampleTestImporter struct {
	provider *types.Package
	stock types.Importer
}

func (q sharedExternalExampleTestImporter) Import(path string) (*types.Package, error) {
	if q.provider != nil && q.provider.Path() == path {
		return q.provider, nil
	}
	if path == "fmt" || path == "strings" {
		return q.stock.Import(path)
	}
	return nil, fmt.Errorf("unplanned test import: %s", path)
}

func TestPinnedExternalArray2DByteExampleKeepsItsValueWrapper(t *testing.T) {
	read := func(env string, size int, sha string) string {
		t.Helper()
		raw, err := os.ReadFile(os.Getenv(env))
		if err != nil || len(raw) != size || fmt.Sprintf("%x", sha256.Sum256(raw)) != sha {
			t.Fatal("expected exact original source", env, err)
		}
		return string(raw)
	}
	prod := read("GO2RUST_PINNED_ZYEDIDIA_ARRAY2D_GO", 5078,
		"4687cac7b04f213d34543027e0f0f7594aece1618569611bab9979f75236a1af")
	sudoku := read("GO2RUST_PINNED_ZYEDIDIA_ARRAY2D_EXTERNAL_GO", 1443,
		"fca172512a406f7f935e9f4a7e1953b1722c7e8afa6eeda66eea013c81a13c22")
	fs := token.NewFileSet()
	parse := func(path, file, raw string, imp types.Importer) *Package {
		t.Helper()
		f, err := parser.ParseFile(fs, file, raw, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
			Types: map[ast.Expr]types.TypeAndValue{}, Instances: map[*ast.Ident]types.Instance{},
			Selections: map[*ast.SelectorExpr]*types.Selection{}, Implicits: map[ast.Node]types.Object{}}
		p, err := (&types.Config{Importer: imp, GoVersion: "go1.18"}).Check(path, fs, []*ast.File{f}, info)
		if err != nil {
			t.Fatal(err)
		}
		return &Package{GoPackage: GoPackage{ImportPath: p.Path(), Name: p.Name()},
			Type: p, Info: info, Files: []*ast.File{f}}
	}
	path := "github.com/zyedidia/generic/array2d"
	stock := importer.Default()
	provider := parse(path, "array2d.go", prod, stock)
	imp := sharedExternalExampleTestImporter{provider.Type, stock}
	externalPath:=path+"_test ["+path+".test]"
	ext := parse(externalPath, "array2d_example_test.go", sudoku, imp)
	ext.externalOwner,ext.ForTest=provider,provider.ImportPath
	examples := doc.Examples(ext.Files[0])
	if len(examples) != 1 || examples[0].Name != "Array2D" || examples[0].Output == "" || examples[0].Unordered {
		t.Fatal("expected the one true ordered external original Example")
	}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: provider, ext.ImportPath: ext},
		standardFmtErrors: true}
	e := Emitter{c: c, p: provider}
	n, err := types.Instantiate(nil, provider.Type.Scope().Lookup("Array2D").Type(), []types.Type{types.Typ[types.Uint8]}, true)
	if err != nil {
		t.Fatal(err)
	}
	layout := checkedConcreteSharedScalarSliceValue(n)
	methods := e.prepareSharedValueSliceBodies(layout, "ProbePlane")
	factories := e.prepareSharedValueSliceConstructors(layout, "ProbePlane")
	var jagged *preparedSharedValueJagged
	var setter, width, height, get *types.Func
	for _, raw := range provider.Files[0].Decls {
		if d, ok := raw.(*ast.FuncDecl); ok {
			fn := provider.Info.Defs[d.Name].(*types.Func)
			switch d.Name.Name {
			case "OfJagged":
				jagged = e.prepareSharedValueJagged(layout, d, "ProbePlane", factories, methods)
			case "Set":
				setter = fn
			case "Width":
				width=fn
			case "Height":
				height=fn
			case "Get":
				get=fn
			}
		}
	}
	plan := func(p *Package) *preparedExternalSharedValueExample {
		var root *ast.FuncDecl
		var print *types.Func
		for _, raw := range p.Files[0].Decls {
			if d, ok := raw.(*ast.FuncDecl); ok {
				switch d.Name.Name {
				case "ExampleArray2D":
					root = d
				case "PrintBoard":
					print = p.Info.Defs[d.Name].(*types.Func)
				}
			}
		}
		return prepareExternalSharedValueExample(p, provider, root, jagged, methods, setter, print)
	}
	q := plan(ext)
	if q == nil || q.constructor == nil || q.update == nil || q.print == nil || q.layout.field.Name() != "arr" {
		t.Fatal("the real external constructor, live shared-field store, and direct wrapper method must bind")
	}
	decl := q.layout.rustDecl("crate::actual_provider::ProbePlane")
	if !strings.Contains(decl, "#[derive(Clone, Debug, Default)]") ||
		!strings.Contains(decl, "g_arr: crate::actual_provider::ProbePlane") {
		t.Fatal("the original wrapper copies its value metadata and shares the existing provider slice header")
	}
	var printer *ast.FuncDecl
	for _, raw := range ext.Files[0].Decls {
		if d, ok := raw.(*ast.FuncDecl); ok && d.Name.Name == "PrintBoard" {
			printer=d
		}
	}
	prepared := prepareExternalBoardPrinter(c,q,provider,printer,width,height,get,methods,"ProbePlane")
	if prepared==nil {
		t.Fatal("the actual external wrapper printer requires both maintained loop dimensions and a closed original builder")
	}
	for _, fragment := range []string{
		"while g_y <", "::ProbePlane::g_Height(", "while g_x <", "::ProbePlane::g_Width(",
		"::ProbePlane::g_Get(", "% 3i64", "crate::go_io::StringBuilder::new()",
		".write_byte(32u8)", ".write_string(crate::go_string::display(_g_item))",
		"crate::go_example::append(_g_board.bytes())",
	} {
		if !strings.Contains(prepared.source,fragment) {t.Fatalf("the actual printer omitted source operation %q",fragment)}
	}
	body := renderPreparedExternalBoardExample(prepared,q,jagged,setter)
	if strings.Count(body,"crate::go_slice::Slice::<u8>::literal")!=9||
		!strings.Contains(body,"::"+jagged.symbol+"(9i64, 9i64, ")||
		!strings.Contains(body,"::ProbePlane::g_Set(g_s.g_arr.clone(), 2i64, 5i64, 3u8)")||
		strings.Index(body,"::ProbePlane::g_Set(")>=strings.Index(body,"::g_PrintBoard(g_s.clone())")||
		!strings.Contains(body,"::g_PrintBoard(g_s.clone())") {
		t.Fatal("the real external record must retain its independently allocated input rows and live updated backing")
	}
	// Independently construct the signed producer specialization and
	// exercise the exact active dual-instantiation kernel against this
	// same fully parsed, typed external file (not a fabricated board).
	intType,err:=types.Instantiate(nil,provider.Type.Scope().Lookup("Array2D").Type(),[]types.Type{types.Typ[types.Int]},true)
	if err!=nil {t.Fatal(err)}
	intLayout:=checkedConcreteSharedScalarSliceValue(intType)
	if intLayout==nil {t.Fatal("the original signed producer specialization must stay available")}
	var record *ast.TypeSpec
	for _,raw:=range provider.Files[0].Decls {
		if g,ok:=raw.(*ast.GenDecl);ok&&g.Tok==token.TYPE {
			for _,raw:=range g.Specs {
				if d,ok:=raw.(*ast.TypeSpec);ok&&provider.Info.Defs[d.Name]==intLayout.named.Origin().Obj() {record=d}
			}
		}
	}
	signed:=c.prepareSharedValueUnitSpecialization(provider,provider.Files[0],intLayout,"ProbeSigned")
	before:=map[*ast.FuncDecl]sharedSliceEmission{}
	for d,leaf:=range signed.leaves {before[d]=leaf}
	dual:=&closedSharedValueUnitKernel{owner:provider,layout:intLayout,decl:record,symbol:"ProbeSigned",leaves:signed.leaves}
	if record==nil||!dual.prepareExternalSharedByteUnit(c,ext)||dual.byteSymbol!="ProbeSigned_uint8"||
		dual.byteLayout==nil||types.Identical(dual.byteLayout.named,intLayout.named)||
		dual.externalRoot!=q.root||dual.externalRecordSpec==nil||
		dual.leaves[q.root].code==""||dual.leaves[printer].code=="" {
		t.Fatal("the selected original external Example must install both complete independent concrete producers in the same file graph")
	}
	for d,first:=range before {
		both:=dual.leaves[d]
		if first.code==""||!strings.HasPrefix(both.code,first.code)||
			!strings.Contains(strings.TrimPrefix(both.code,first.code),"ProbeSigned_uint8") {
			t.Fatal("every original production method or factory must retain both concrete source renderings",d.Name.Name)
		}
		if first.privateSymbol!=""&&(both.privateSymbol!=first.privateSymbol||both.extraPrivateSymbol=="") {
			t.Fatal("both original specialized constructor names must remain available through the same package facade")
		}
	}
	// Separate non-runnable typed control: an extra ordinary wrapper
	// field must not inherit this exact one-field record proof.
	added := strings.Replace(sudoku, "arr array2d.Array2D[byte]", "arr array2d.Array2D[byte]\n padding int", 1)
	if added == sudoku {
		t.Fatal("authored type control did not differ")
	}
	variant := parse(externalPath, "array2d_example_test.go", added, imp)
	variant.externalOwner,variant.ForTest=provider,provider.ImportPath
	if plan(variant) != nil {
		t.Fatal("another value record cannot inherit the exact external wrapper ticket")
	}
	// These source-only checks are separate from actual linked Rust execution.
	// The original external Example still needs its checked provider and
	// normal test-capture wrapper activated in the selected full graph.
}
