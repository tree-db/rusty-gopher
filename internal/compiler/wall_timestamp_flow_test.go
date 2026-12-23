package compiler

import (
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

type wallTimestampTestImporter struct{ clock *types.Package }

func (i wallTimestampTestImporter) Import(path string) (*types.Package, error) {
	if path != "time" {
		panic("unexpected fixture import")
	}
	return i.clock, nil
}

func TestClosedWallTimestampTypedRangeAndFixedLayouts(t *testing.T) {
	const signatures = `package time
type Time struct{}
type Location struct{}
type Month int
type Weekday int
const RFC3339 = "2006-01-02T15:04:05Z07:00"
const RFC3339Nano = "2006-01-02T15:04:05.999999999Z07:00"
func Parse(string, string) (Time, error)
func (Time) Format(string) string
`
	const source = `package calendar
import "time"
var formats = []string{
	"2006-1-2T15:4:5.999999999Z07:00",
	"2006-1-2t15:4:5.999999999Z07:00",
	"2006-1-2 15:4:5.999999999",
	"2006-1-2",
}
func parse(s string) (time.Time, bool) {
	for _, layout := range formats {
		if value, err := time.Parse(layout, s); err == nil {
			return value, true
		}
	}
	return time.Time{}, false
}
func date(s string) (time.Time, bool) {
	if value, err := time.Parse("2006-1-2", s); nil == err {
		return value, true
	}
	return time.Time{}, false
}
func display(value time.Time) (string, string) {
	return value.Format(time.RFC3339), value.Format((time.RFC3339Nano))
}
`
	fs := token.NewFileSet()
	shapes, err := parser.ParseFile(fs, "time-shapes.go", signatures, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	// This package only supplies nominal typed shapes to the plan; nothing
	// in it is executed or used as the native timestamp oracle.
	clock, err := new(types.Config).Check("time", fs, []*ast.File{shapes}, nil)
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(fs, "calendar.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
		Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		Implicits: map[ast.Node]types.Object{},
	}
	const path = "example.invalid/wall-timestamp"
	owner, err := (&types.Config{Importer: wallTimestampTestImporter{clock}}).Check(path, fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: owner.Name()}, Type: owner, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}, stockWorkerTime: true, wallCalendarUTCProfile: true}
	plan := c.planWallStockFlow()
	if plan == nil || !plan.timestampParsing || !plan.timestampFormatting || len(plan.calls) != 4 {
		t.Fatal("all checked short Parse and fixed RFC3339 format sites must be retained")
	}
	var dynamic *ast.CallExpr
	count := 0
	for call, site := range plan.calls {
		if site.op == "parse_short_timestamp" {
			if !site.sealedTimestamp {
				t.Fatal("a stock parse result escaped the checked error check")
			}
			count++
			if _, ok := ast.Unparen(call.Args[0]).(*ast.Ident); ok {
				dynamic = call
			}
		}
	}
	if count != 2 || dynamic == nil {
		t.Fatal("both stock parse owners must be retained")
	}
	a := &wallFlowAnalysis{c: c, plan: plan, parents: map[ast.Node]ast.Node{}, owners: map[ast.Node]*types.Func{},
		values: map[*types.Var]bool{}, functions: map[*types.Func]bool{}}
	a.census(p, file)
	formats := file.Decls[4].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt)
	formatCall := formats.Results[0].(*ast.CallExpr)
	constantID := formatCall.Args[0].(*ast.SelectorExpr)
	if !a.approvedStockSelector(p, constantID) {
		t.Fatal("the canonical RFC3339 selector must be available at the checked Format site")
	}
	delete(a.plan.calls, formatCall)
	if a.approvedStockSelector(p, constantID) {
		t.Fatal("an unrelated stock string selector must not become a general constant")
	}
	defn := file.Decls[1].(*ast.GenDecl).Specs[0].(*ast.ValueSpec)
	elem := defn.Values[0].(*ast.CompositeLit).Elts[0]
	old := info.Types[elem]
	alternate := old
	alternate.Value = constant.MakeString("2006/1/2")
	info.Types[elem] = alternate
	if a.closedWallTimestampLayout(p, dynamic) {
		t.Fatal("an unqualified layout in the original range table cannot use the fixed parser")
	}
	info.Types[elem] = old
	if !a.closedWallTimestampLayout(p, dynamic) {
		t.Fatal("the same checked source table must retain all four qualified layouts")
	}

	// The error use check is deliberately separate from the range proof.
	// Add only a typed observation to the census; do not emit or run it.
	init := a.parents[dynamic].(*ast.AssignStmt)
	id := init.Lhs[1].(*ast.Ident)
	info.Uses[ast.NewIdent("separateObservation")] = info.Defs[id]
	if a.closedWallTimestampErrorUse(p, dynamic) {
		t.Fatal("the distinct concrete Go ParseError is not a projected value")
	}
}
