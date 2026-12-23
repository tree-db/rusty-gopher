package compiler

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func checkedLiteralTablePackage(t *testing.T, source ...string) (*token.FileSet, *Package) {
	t.Helper()
	fs := token.NewFileSet()
	const path = "example.test/immutabletable"
	return fs, checkedLiteralTablePackageIn(t, fs, path, nil, source...)
}

func checkedLiteralTablePackageIn(t *testing.T, fs *token.FileSet, path string, importer types.Importer, source ...string) *Package {
	t.Helper()
	var files []*ast.File
	for _, text := range source {
		f, err := parser.ParseFile(fs, "", text, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}
	cfg := types.Config{Importer: importer}
	p, err := cfg.Check(path, fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	return &Package{GoPackage: GoPackage{ImportPath: path, Name: p.Name()}, Type: p, Info: info, Files: files}
}

type literalTableTestImporter map[string]*types.Package

func (i literalTableTestImporter) Import(path string) (*types.Package, error) {
	if p := i[path]; p != nil {
		return p, nil
	}
	return nil, fmt.Errorf("unexpected test import %q", path)
}

func literalTableTestSpec(t *testing.T, p *Package, v *types.Var) *ast.ValueSpec {
	t.Helper()
	for _, f := range p.Files {
		for _, decl := range f.Decls {
			group, ok := decl.(*ast.GenDecl)
			if !ok || group.Tok != token.VAR {
				continue
			}
			for _, spec := range group.Specs {
				s := spec.(*ast.ValueSpec)
				for _, id := range s.Names {
					if p.Info.Defs[id] == v {
						return s
					}
				}
			}
		}
	}
	t.Fatalf("no original variable declaration for %v", v)
	return nil
}

func TestClosedLiteralStringTableCompleteTypedUses(t *testing.T) {
	// The readonly formal visits its actual argument's header. Both
	// package tables are declared in the dependency file, not recreated
	// at either call site.
	fs, p := checkedLiteralTablePackage(t, `package example
var names = []string{"", "Feb", "Mar"}
var formats = map[byte]string{'+': "", 'T': "H:M:S"}
`, `package example
func scan(choices []string, size int) int {
	n := len(choices) + cap(choices)
	for i, s := range choices {
		if s == choices[i] && len(s) == size {
			return n + i
		}
	}
	return n
}
func Lookup(which byte, i int) (string, int, string, bool) {
	form, ok := formats[which]
	return names[i], scan((names), 3), form, ok
}
func Plain(which byte) string { return formats[which] }
func shadow(names []string) { names[0] = "local" }
`)
	c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}}
	c.collectClosedLiteralStringTables()
	plan := c.closedLiteralStringTables[p]
	if plan == nil || len(plan.decls) != 2 || len(plan.reads) != 3 || len(plan.arguments) != 1 {
		t.Fatalf("whole typed readonly table footprint: %+v", plan)
	}
	names := p.Type.Scope().Lookup("names").(*types.Var)
	formats := p.Type.Scope().Lookup("formats").(*types.Var)
	e := Emitter{c: c, p: p}
	for _, test := range []struct {
		v       *types.Var
		rustABI string
	}{
		{names, "crate::go_slice::Slice<crate::go_string::Str>"},
		{formats, "crate::go_map::Map<u8, crate::go_string::Str>"},
	} {
		decl, symbol, private := e.globalDecl(literalTableTestSpec(t, p, test.v), false)
		if !private || !strings.Contains(symbol, " as "+name(test.v.Name())) ||
			!strings.Contains(decl, test.rustABI) || !strings.Contains(decl, "::literal(") ||
			strings.Contains(decl, "Vec<") {
			t.Fatalf("actual globalDecl for %s did not emit sealed %s: %q", test.v.Name(), test.rustABI, decl)
		}
	}
	lookup := 0
	for index, owner := range plan.reads {
		switch owner {
		case names:
			if code := e.closedLiteralStringIndex(index); !strings.Contains(code, "rows.get(_rg_table_index)") {
				t.Fatalf("expected bounded row read, got %q", code)
			}
		case formats:
			typ, ok := p.Info.TypeOf(index).(*types.Tuple)
			if ok && typ.Len() == 2 && p.Info.Types[index].HasOk() {
				lookup++
				code := e.closedLiteralStringIndex(index)
				if !strings.Contains(code, "rows.get_ok(&_rg_table_key)") || strings.Count(code, name("which")) != 1 {
					t.Fatalf("expected exact comma-ok lookup with one key observation, got %q", code)
				}
			}
		}
	}
	if lookup != 1 {
		t.Fatal("missed the original-shaped two-result lookup")
	}
	for x, owner := range plan.arguments {
		if owner != names || !strings.Contains(e.closedLiteralStringArgument(x), ".with(|rows| rows.clone())") {
			t.Fatal("argument did not read the exact package slice header")
		}
	}
}

func TestClosedLiteralStringTableAdmissionPreservesHoldouts(t *testing.T) {
	const decl = `package example
var words = []string{"Jan", "Feb"}
var codes = map[byte]string{'x': "", 'y': "Y"}
`
	// These are typed AST controls; no unadmitted program is executed.
	cases := []struct {
		name, body string
		blocked    string
	}{
		{"cell-write", `func f() string { words[0] = "Mar"; return words[0] }`, "words"},
		{"address", `func f() *string { return &words[0] }`, "words"},
		{"header-escape", `func f() []string { _ = words[0]; return words }`, "words"},
		{"formal-write", `func edit(a []string) { a[0] = "Mar" }; func f() { edit(words) }`, "words"},
		{"formal-alias", `func expose(a []string) []string { return a }; func f() { _ = expose(words) }`, "words"},
		{"exported-formal", `func Read(a []string) string { return a[0] }; func f() { _ = Read(words) }`, "words"},
		{"queued-read", `func read(a []string) { _ = a[0] }; func f() { defer read(words) }`, "words"},
		{"map-key-update", `func f(k byte) string { codes[k] = "Z"; return codes[k] }`, "codes"},
		{"map-delete", `func f() string { delete(codes, 'x'); return codes['x'] }`, "codes"},
		{"map-range-destination", `func f() string { for _, codes['x'] = range []string{"Z"} {}; return codes['x'] }`, "codes"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs, p := checkedLiteralTablePackage(t, decl, "package example\n"+tc.body)
			c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}}
			c.collectClosedLiteralStringTables()
			plan := c.closedLiteralStringTables[p]
			if plan != nil {
				for v := range plan.decls {
					if v.Name() == tc.blocked {
						t.Fatalf("unsealed %s was admitted", tc.blocked)
					}
				}
			}
			if tc.blocked == "codes" {
				v := p.Type.Scope().Lookup("codes").(*types.Var)
				e := Emitter{c: c, p: p}
				text, _, _ := e.globalDecl(literalTableTestSpec(t, p, v), false)
				if !strings.Contains(text, "Vec<(u8, crate::go_string::Str)>") ||
					strings.Contains(text, "go_map::Map") {
					t.Fatalf("unsealed declaration must keep the legacy ABI, got %q", text)
				}
			}
		})
	}
}

func TestClosedLiteralStringTableRecoveryPreflightKeepsFence(t *testing.T) {
	fs, p := checkedLiteralTablePackage(t, `package example
var codes = map[byte]string{'x': "", 'y': "Y"}
func single(key byte) string { return codes[key] }
func pair(key byte) (string, bool) { value, ok := codes[key]; return value, ok }
`)
	c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}}
	c.collectClosedLiteralStringTables()
	e := Emitter{c: c, p: p}
	forms := map[string]bool{"single": false, "pair": true}
	for _, decl := range p.Files[0].Decls {
		f, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		wantPair, ok := forms[f.Name.Name]
		if !ok || e.closedLiteralStringRecoveryRead(f) != nil {
			t.Fatalf("ordinary typed %s must not trip the recovery fence", f.Name.Name)
		}
		delete(forms, f.Name.Name)
		// Model only the established recovery metadata. No panic/recover
		// source or workload is needed to check admission of these reads.
		e.typedRecover = &typedRecoverPlan{}
		index := e.closedLiteralStringRecoveryRead(f)
		if index == nil {
			t.Fatalf("recovery preflight missed %s", f.Name.Name)
		}
		typ, tuple := p.Info.TypeOf(index).(*types.Tuple)
		if (tuple && typ.Len() == 2) != wantPair {
			t.Fatalf("wrong typed lookup form for %s", f.Name.Name)
		}
		e.typedRecover = nil
		code := e.closedLiteralStringIndex(index)
		method := "rows.get(&_rg_table_key)"
		if wantPair {
			method = "rows.get_ok(&_rg_table_key)"
		}
		if !strings.Contains(code, method) {
			t.Fatalf("ordinary %s changed emission: %q", f.Name.Name, code)
		}
	}
	if len(forms) != 0 {
		t.Fatalf("missing ordinary lookup shapes: %v", forms)
	}
}

func TestClosedLiteralStringTableRequiresOperandOrderFence(t *testing.T) {
	fs, p := checkedLiteralTablePackage(t, `package example
var rows = []string{"Jan", "Feb", "Mar", "Apr"}
func successor() int { return 1 }
func Lookup(divisor int) string {
	return rows[6/divisor+successor()]
}
`)
	q := checkedLiteralTablePackageIn(t, fs, "example.test/client", literalTableTestImporter{p.ImportPath: p.Type}, `package client
import "example.test/immutabletable"
func combine(a, b int) int { return a + b }
func successor() int { return 1 }
func detached(divisor int) int { return combine(6/divisor, successor()) }
func through(divisor int) string { return example.Lookup(divisor) }
func copyText(s string) string { return s }
func related() string { return copyText(through(3)) }
`)
	c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p, q.ImportPath: q}}
	e := Emitter{c: c, p: p}
	client := Emitter{c: c, p: q}
	root := func(name string) *ast.CallExpr {
		t.Helper()
		for _, d := range q.Files[0].Decls {
			if f, ok := d.(*ast.FuncDecl); ok && f.Name.Name == name {
				return f.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
			}
		}
		t.Fatalf("missing typed client function %q", name)
		return nil
	}
	detached := root("detached")
	before := client.eval(detached, types.Typ[types.Int])
	if e.needsNativeOrderFence() || before == "" {
		t.Fatal("empty graph unexpectedly enabled the ordinary operand-order fence")
	}
	c.collectClosedLiteralStringTables()
	plan := c.closedLiteralStringTables[p]
	if plan == nil || len(plan.reads) != 1 || e.needsNativeOrderFence() {
		t.Fatal("a direct-only dependency lookup must not enable the crate-wide fence")
	}
	for read := range plan.reads {
		facts := e.goOperandOrder(read.Index)
		if !facts.call || facts.freeTrap == nil || !e.closedLiteralTableOrderOperands([]ast.Expr{read}) {
			t.Fatal("the checked lookup must retain both competing operand facts and its own fence")
		}
	}
	related := root("related")
	if !client.closedLiteralTableOrderOperands(related.Args) || client.closedLiteralTableOrderOperands(detached.Args) {
		t.Fatal("scope must follow the typed lookup through the imported function and its direct relay, not the detached call")
	}
	if code := client.eval(detached, types.Typ[types.Int]); code != before {
		t.Fatalf("an unrelated operand group changed under a closed-table dependency: %q -> %q", before, code)
	}
	checkClosedLiteralMapOperandOrders(t)
	checkClosedLiteralEscapedOrder(t)
	checkClosedLiteralFormalIndexOrder(t)
	checkClosedLiteralByteCapacity(t)
}

// Run the actual IndexExpr emitter with no broad fence trigger. The only
// source here divides by a nonzero constant and indexes an ordinary
// in-bounds row, and no emitted code is executed by this unit.
func checkClosedLiteralFormalIndexOrder(t *testing.T) {
	t.Helper()
	fs,p := checkedLiteralTablePackage(t, `package example
var rows=[]string{"Jan", "Feb", "Mar", "Apr"}
func successor() int { return 1 }
func scan(choices []string) string { return choices[(6/3)+successor()] }
func lookup() string { return scan(rows) }
`)
	c := &Compiler{fs:fs, pkgs:map[string]*Package{p.ImportPath:p}}
	c.collectClosedLiteralStringTables()
	e := Emitter{c:c,p:p}
	scan:=p.Files[0].Decls[2].(*ast.FuncDecl)
	read:=scan.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.IndexExpr)
	if e.needsNativeOrderFence() || e.closedLiteralStringRead(read)!=nil || !e.closedLiteralStringFormalIndex(read) {
		t.Fatal("expected only the checked read-only formal site, not a crate-wide fence or package read")
	}
	if code:=e.eval(read,types.Typ[types.String]); !strings.Contains(code,".get(") {
		t.Fatalf("ordinary checked formal did not retain its actual slice read: %q",code)
	}
	key:=read.Index.(*ast.BinaryExpr)
	div:=ast.Unparen(key.X).(*ast.BinaryExpr)
	// Vary only checked facts to exercise the conservative compiler
	// guard. The positive source bytes and its denominator never change.
	saved:=make(map[ast.Expr]types.TypeAndValue)
	for _,x:=range []ast.Expr{key.X,div,div.Y} {
		tv:=p.Info.Types[x]
		if _,seen:=saved[x]; !seen {
			saved[x]=tv
		}
		tv.Value=nil
		p.Info.Types[x]=tv
	}
	if facts:=e.goOperandOrder(key); !facts.call || facts.freeTrap!=div {
		t.Fatal("the formal key did not keep its checked call/trap facts")
	}
	var failure any
	func(){
		defer func(){ failure=recover() }()
		_ = e.eval(read,types.Typ[types.String])
	}()
	if rejected,ok:=failure.(Reject); !ok || !strings.Contains(fmt.Sprint(rejected),"indexed read mixes calls with potentially trapping operands") {
		t.Fatalf("actual formal read did not report its scoped sibling fence: %v",failure)
	}
	e.skipPanicOrder=true
	// Verify the hook itself honors the inherited skip with the same
	// synthetic facts; do not present stripped literals to Rust emission.
	if code:=e.closedLiteralStringIndex(read); code!="" {
		t.Fatalf("the inherited skip policy changed the formal hook: %q",code)
	}
	for x, tv:=range saved {
		p.Info.Types[x]=tv
	}
	e.skipPanicOrder=false
	if code:=e.eval(read,types.Typ[types.String]); !strings.Contains(code,".get(") {
		t.Fatalf("restored checked facts did not retain the ordinary read: %q",code)
	}
}

func checkClosedLiteralEscapedOrder(t *testing.T) {
	t.Helper()
	fs, p := checkedLiteralTablePackage(t, `package example
var words = []string{"Jan", "Feb"}
func lookup(i int) string { return words[i] }
func call(i int) string { reader := lookup; return reader(i) }
`)
	c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}}
	c.collectClosedLiteralStringTables()
	if e := (Emitter{c: c, p: p}); !e.needsNativeOrderFence() {
		t.Fatal("an escaped table-using function must not drop the previous unresolved call fence")
	}
}

func checkClosedLiteralMapOperandOrders(t *testing.T) {
	t.Helper()
	fs, p := checkedLiteralTablePackage(t, `package example
var codes = map[byte]string{'x': "found", 'y': ""}
var rows = []string{"first"}
var visits int

func key() byte { visits++; return 'x' }
func label() string { visits++; return "next" }
func combine(a, b string) string { return a + b }
func plain(k byte) string { return codes[k] }
func keyed() string { return codes[key()] }
func fact() string { return codes[byte(20/4)] }
func sliceRead() string { return rows[0] }
func unplanned(k byte) string {
	local := map[byte]string{'x': "local"}
	return local[k]
}
func siblings(k byte) string { return combine(codes[k], label()) }
`)
	c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}}
	c.collectClosedLiteralStringTables()
	e := Emitter{c: c, p: p}
	plan := c.closedLiteralStringTables[p]
	if plan == nil || len(plan.reads) != 5 || e.needsNativeOrderFence() {
		t.Fatal("expected scoped byte-map and slice access in the checked order graph")
	}
	reads := make(map[string]*ast.IndexExpr)
	var sibling *ast.CallExpr
	for _, decl := range p.Files[0].Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			ast.Inspect(fn.Body, func(node ast.Node) bool {
				if read, ok := node.(*ast.IndexExpr); ok {
					reads[fn.Name.Name] = read
				}
				return true
			})
			if fn.Name.Name == "siblings" {
				sibling = fn.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
			}
		}
	}
	if len(reads) != 6 || sibling == nil {
		t.Fatalf("unexpected typed index inventory: %d", len(reads))
	}
	if f := e.goOperandOrder(reads["plain"]); f.call || f.trap != nil {
		t.Fatal("the immutable byte lookup itself is not an effect or a bounds trap")
	}
	if f := e.goOperandOrder(reads["keyed"]); !f.call || f.trap != nil {
		t.Fatal("the call in the planned map key must survive the nontrapping read")
	}
	if !e.closedLiteralTableOrderOperands(sibling.Args) {
		t.Fatal("the enclosing call with a checked byte map must still run the sibling classifier")
	}
	e.checkNamedPanicCall(sibling)
	for _, name := range []string{"sliceRead", "unplanned"} {
		read := reads[name]
		if e.goOperandOrder(read).trap != read {
			t.Fatalf("must leave conservatively trapping classification unchanged: %s", name)
		}
	}
	// The source divides only by the constant 4. Clear its already
	// checked facts in the compiler only; never translate or execute it.
	fact := reads["fact"]
	div := fact.Index.(*ast.CallExpr).Args[0].(*ast.BinaryExpr)
	for _, x := range []ast.Expr{fact.Index, div, div.Y} {
		tv := p.Info.Types[x]
		if tv.Value == nil {
			t.Fatal("expected compile-time key operands")
		}
		tv.Value = nil
		p.Info.Types[x] = tv
	}
	if f := e.goOperandOrder(fact); f.trap != div || f.freeTrap != div {
		t.Fatal("the shared order proof must retain the key's conservative trap fact")
	}
	fallback := e
	fallback.typedRecover = &typedRecoverPlan{}
	read := reads["plain"]
	if fallback.goOperandOrder(read).trap != read {
		t.Fatal("an inactive closed ABI must not obtain the map exception")
	}
}

func checkClosedLiteralByteCapacity(t *testing.T) {
	t.Helper()
	// All operations in the input are ordinary and in bounds. The
	// returned view retains a header, while len consumes bytes only.
	fs,p:=checkedLiteralTablePackage(t, `package example
var rows=[]string{"Jan","Feb"}
func scan(choices []string) string { return choices[0] }
func lookup() string { return scan(rows) }
func count(s string) int { return len([]byte(s)) }
func window() []byte { return []byte("ordinary")[:2] }
`)
	c:=&Compiler{fs:fs,pkgs:map[string]*Package{p.ImportPath:p}}
	window:=p.Files[0].Decls[4].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.SliceExpr)
	call:=window.X.(*ast.CallExpr)
	arg:=call.Args[0]
	actual:=p.Info.Types[arg]
	if actual.Value==nil || c.unmodeledStringByteCapacity(p,call) {
		t.Fatal("literal-byte conversion must have exact capacity before varying metadata")
	}
	// Vary only the known-value fact, not source, slice bounds or
	// helper outputs. Do not render or run this synthetic control.
	dynamic:=actual
	dynamic.Value=nil
	p.Info.Types[arg]=dynamic
	if !c.unmodeledStringByteCapacity(p,call) || c.plannedFrontendFeatureFor(plannedByteCapacity,nil)!=nil ||
		c.plannedFrontendFeatureFor(plannedBuiltinFallback,p)!=nil {
		t.Fatal("expected an unmodeled conversion and no graph-wide capacity guard before table admission")
	}
	c.checkDynamicByteCapacity() // preexisting fallback: no explicit cap()
	c.collectClosedLiteralStringTables()
	plan:=c.closedLiteralStringTables[p]
	if plan==nil || len(plan.arguments)!=1 {
		t.Fatal("the new readonly table forwarding site was not actually admitted")
	}
	if b:=c.plannedFrontendFeatureFor(plannedBuiltinFallback,p); b==nil ||
		b!=c.plannedFrontendFeatureFor(plannedByteCapacity,nil) || b.capacityRank!=25 {
		t.Fatal("the exact table plan must select both existing fallback checks")
	}
	var failure any
	func(){
		defer func(){failure=recover()}()
		c.checkDynamicByteCapacity()
	}()
	if rejected,ok:=failure.(Reject); !ok || !strings.Contains(fmt.Sprint(rejected),"unmodeled slice capacity in a graph using closed package string tables") {
		t.Fatalf("admitted table graph failed to select the existing byte-capacity fence: %v",failure)
	}
	p.Info.Types[arg]=actual
	c.checkDynamicByteCapacity() // exact literal plus the contents-only length call
}

