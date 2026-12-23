package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func checkEagerLiteralTest(t *testing.T, source string) (*Compiler, *Package, *ast.FuncDecl) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "registry.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
		Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	const path = "example.invalid/closed-literal-registry"
	pkg, err := (&types.Config{}).Check(path, fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: "registry", GoFiles: []string{"registry.go"}},
		Type: pkg, Info: info, Files: []*ast.File{file}}
	for _, d := range file.Decls {
		if f, ok := d.(*ast.FuncDecl); ok && f.Name.Name == "init" {
			return &Compiler{fs: fset, pkgs: map[string]*Package{path: p}}, p, f
		}
	}
	t.Fatal("missing authored init declaration")
	return nil, nil, nil
}

func TestEagerLiteralRegistryKeepsFreshNodesAndAllocatedEmpty(t *testing.T) {
	c, p, d := checkEagerLiteralTest(t, `package registry

type Code int
const token Code = 31
type Set struct { Code Code; Edge *Edge; Children []*Set }
type Edge struct { Next *Set }
var registry map[string][]*Set
func init() {
	registry = map[string][]*Set{
		"nil": nil,
		"empty": {},
		"live": {{Code: token, Edge: &Edge{Next: &Set{}}, Children: []*Set{nil, {}, {}}}},
	}
}
`)
	got := planEagerLiteralAssignment(p, d)
	if got == nil || got.destination.Name() != "registry" || len(got.records) != 2 ||
		got.records[0].Obj().Name() != "Set" || got.records[1].Obj().Name() != "Edge" ||
		len(got.root.entries) != 3 {
		t.Fatalf("missing complete typed record graph: %#v", got)
	}
	rows := got.root.entries
	if rows[0].value.kind != eagerLiteralNil || rows[1].value.kind != eagerLiteralSlice ||
		len(rows[1].value.elems) != 0 || rows[2].value.kind != eagerLiteralSlice {
		t.Fatalf("lost distinct nil/empty/inhabited slice states: %#v", rows)
	}
	top := rows[2].value.elems[0]
	if top.kind != eagerLiteralPointer || top.pointee.kind != eagerLiteralRecord {
		t.Fatal("the elided outer pointer literal is not a fresh allocation")
	}
	fields := top.pointee.fields
	if len(fields) != 3 || fields[0].field.Name() != "Code" || fields[1].field.Name() != "Edge" ||
		fields[1].value.pointee.fields[0].value.kind != eagerLiteralPointer {
		t.Fatalf("lost exact nominal field ownership or nested allocation: %#v", fields)
	}
	children := fields[2].value.elems
	if len(children) != 3 || children[0].kind != eagerLiteralNil ||
		children[1].kind != eagerLiteralPointer || children[2].kind != eagerLiteralPointer ||
		children[1] == children[2] || children[1].source == children[2].source {
		t.Fatal("the two equal nested literal values must allocate separate handles")
	}
	e := Emitter{c: c, p: p}
	rust := e.emitEagerLiteralValue(got.root)
	if !c.usesMap || !c.usesPtr || !c.usesSlice || !strings.Contains(rust, ">::literal(vec![])") ||
		strings.Count(rust, ">::new(") != 5 || !strings.Contains(rust, "..Default::default()") ||
		!strings.Contains(rust, ">::default()") {
		t.Fatalf("wrong shape for live Go runtime construction: %s", rust)
	}
}

func TestEagerLiteralRegistryDoesNotClaimExistingAliasesOrCalls(t *testing.T) {
	for _, body := range []string{
		`map[string][]*Set{"existing": {&seed}}`,
		`map[string][]*Set{"returned": fresh()}`,
		`map[string][]*Set{"created": make([]*Set, 0)}`,
	} {
		_, p, d := checkEagerLiteralTest(t, `package registry
type Set struct { Num int }
var seed Set
var values map[string][]*Set
func fresh() []*Set { return nil }
func init() { values = `+body+" }\n")
		if got := planEagerLiteralAssignment(p, d); got != nil {
			t.Fatalf("claimed a non-literal allocation/evaluation: %s", body)
		}
	}
}

// The GoJQ qualification lane supplies its independently pinned original
// checkout and dependency cache. This parses the complete actual cmd graph;
// it does not transplant or edit the builtin source, build a GoJQ substitute,
// or count typed/constructor readiness as a Go-free program execution.
func TestEagerRegistryReadersTrackTheCompleteTypedHeader(t *testing.T) {
	const src = `package registry
type Slot struct { Num int }
var registry map[string][]*Slot
func init() { registry = map[string][]*Slot{"x": {{Num: 27}}} }
func lookup(k string) ([]*Slot, bool) {
	values, ok := registry[k]
	return values, ok
}
func scan() { for _, values := range registry { _ = values } }
`
	c, p, d := checkEagerLiteralTest(t, src)
	plan := planEagerLiteralAssignment(p, d)
	uses := checkedEagerRegistryReaders(p, d, plan)
	if uses == nil || len(uses.lookup) != 1 || len(uses.ranges) != 1 {
		t.Fatalf("typed header plan is incomplete: %#v", uses)
	}
	c.closedPackageInit = &closedPackageInitPlan{globals: map[*types.Var]bool{plan.destination: true}}
	e := Emitter{c: c, p: p}
	for x := range uses.lookup {
		body := e.emitEagerRegistryLookup(uses, x)
		if !strings.Contains(body, ".get_ok(&(") || !strings.Contains(body, "borrow().clone()") {
			t.Fatalf("typed comma-ok lost a Go header read: %s", body)
		}
	}
	for loop := range uses.ranges {
		body := e.emitEagerRegistryRangeHead(uses, loop, "'registered")
		if !strings.Contains(body, "'registered: for") || !strings.Contains(body, "keys_at_range_start()") ||
			!strings.Contains(body, ".get_ok(&_gri)") || !c.usesMapRange {
			t.Fatalf("actual typed range did not keep the Go map snapshot: %s", body)
		}
	}
	for _, tail := range []string{
		"func replace() { registry[\"x\"] = nil }\n",
		"func erase() { delete(registry, \"x\") }\n",
		"func expose() map[string][]*Slot { return registry }\n",
	} {
		_, q, d := checkEagerLiteralTest(t, src+tail)
		if checkedEagerRegistryReaders(q, d, planEagerLiteralAssignment(q, d)) != nil {
			t.Fatal("a rebind or escaped map header was accepted as one of the direct reads")
		}
	}
}

const eagerAggregateProductionInput = `package main

type Node struct {
	Value int
	Link *Edge
	Values []int
}

type Edge struct {
	Next *Node
}

type Holder struct { N Node }
type Frame struct { E Edge }
type Scalar struct { Value int }

var registry map[string][]*Node
var records map[string]*Scalar

func init() {
	registry = map[string][]*Node{
		"one": {{Value: 1, Link: &Edge{Next: &Node{Value: 19}}}},
		"empty": {},
		"nil": nil,
	}
}

func init() {
	records = map[string]*Scalar{"first": {Value: 4}, "second": {Value: 4}}
}

func main() {
	one, found := registry["one"]
	empty, foundEmpty := registry["empty"]
	nilValue, foundNil := registry["nil"]
	missing, foundMissing := registry["missing"]
	println(found, foundEmpty, foundNil, foundMissing, empty == nil, nilValue == nil, missing == nil)
	println(one[0].Link.Next.Value)
	total := 0
	for _, xs := range registry {
		for _, x := range xs {
			total += x.Value
		}
	}
	println(total)
	selected := one[0]
	alias := registry["one"][0]
	distinct := selected.Link.Next
	println(selected == alias, selected != distinct, distinct != nil)
	first := records["first"]
	second := records["second"]
	println(*first == *second, first != second)
	leftFrame := Frame{E: Edge{Next: selected}}
	aliasFrame := Frame{E: Edge{Next: alias}}
	distinctFrame := Frame{E: Edge{Next: distinct}}
	var zeroFrame Frame
	var anotherZero Frame
	println(leftFrame == aliasFrame, leftFrame != distinctFrame, zeroFrame == anotherZero, leftFrame != zeroFrame)
	var holder Holder
	_ = holder
}
`

func TestEagerRegistryProductionUsesCheckedSlotsAndBothReads(t *testing.T) {
	gov, err := exec.Command("go", "version").Output()
	if err != nil || strings.TrimSpace(string(gov)) != "go version go1.26.3 linux/amd64" {
		t.Skip("requires pinned Go1.26.3 Linux/amd64")
	}
	for k, v := range map[string]string{
		"GOENV": "off", "GOFLAGS": "", "GOEXPERIMENT": "", "GOWORK": "off",
		"GOTOOLCHAIN": "local", "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1",
		"CGO_ENABLED": "0", "GOPROXY": "off",
	} {
		t.Setenv(k, v)
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.invalid/eager-registry-witness\n\ngo 1.26\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte(eagerAggregateProductionInput), 0600); err != nil {
		t.Fatal(err)
	}
	c := load(root, "", ".", "", "omit", false, nil, false, false, nil, nil, nil, nil)
	c.planClosedPackageInitialization("omit")
	plan := c.checkedEagerRegistryStartup()
	if plan == nil || len(plan.registries) != 2 || len(plan.layouts) != 3 ||
		len(plan.lookups) != 7 || len(plan.ranges) != 1 {
		t.Fatalf("production startup did not activate all exact typed registry consumers: %#v", plan)
	}
	c.emit()
	port := string(c.files["src/ported/main.rs"])
	entry := string(c.files["src/main.rs"])
	for _, required := range []string{
		"pub(crate) fn __rg_scalar_init_0()", "g_registry.with(|_rg_pkg_slot| *_rg_pkg_slot.borrow_mut() = ",
		"crate::go_ptr::Ptr<", "crate::go_map::Map<", ">::literal(vec![])", ">::default()",
		".get_ok(&(", ".keys_at_range_start()", ".with(|", "g_Next",
		"#[derive(Clone, Debug, Default, PartialEq, Eq)]\npub struct g_Scalar {",
		"#[derive(Clone, Debug, Default)]\npub struct g_Node {",
		"#[derive(Clone, Debug, Default)]\npub struct g_Holder {",
		"#[derive(Clone, Debug, Default, PartialEq, Eq)]\npub struct g_Frame {",
		"impl PartialEq for g_Edge", "self.g_Next.same_scalar_slot(&other.g_Next)",
		".same_scalar_slot(", "pub(crate) fn __rg_scalar_init_1()",
	} {
		if !strings.Contains(port, required) {
			t.Fatalf("production path lost %q: %s", required, port)
		}
	}
	if !strings.Contains(entry, "::__rg_scalar_init_0();") ||
		!strings.Contains(entry, "fn main() { __rg_init_closed_package();") ||
		c.files["src/go_ptr.rs"] == nil || c.files["src/go_slice.rs"] == nil || c.files["src/go_map.rs"] == nil {
		t.Fatalf("production uses did not install the real startup/owned runtimes: %s", entry)
	}
}

func TestEagerRegistryDoesNotReemitTheTargetForAGoAlias(t *testing.T) {
	c, p, d := checkEagerLiteralTest(t, `package registry
type Node struct { Value int }
type Alias = Node
var registry map[string][]*Node
func init() { registry = map[string][]*Node{"one": {{Value: 4}}} }
`)
	plan := planEagerLiteralAssignment(p, d)
	if plan == nil || len(plan.records) != 1 {
		t.Fatalf("no actual typed eager layout: %#v", plan)
	}
	record := plan.records[0]
	c.closedPackageInit = &closedPackageInitPlan{scalarInitTasks: &checkedScalarInitTasks{
		layouts: map[*types.Named]bool{record: true},
	}}
	target, alias := p.Type.Scope().Lookup("Node"), p.Type.Scope().Lookup("Alias")
	if target == nil || alias == nil || c.eagerStartupRecordDecl(target) != record ||
		c.eagerStartupRecordDecl(alias) != nil || !types.Identical(target.Type(), alias.Type()) {
		t.Fatal("the eager record declaration did not keep exact nominal ownership")
	}
	for _, decl := range p.Files[0].Decls {
		g, _ := decl.(*ast.GenDecl)
		if g == nil || g.Tok != token.TYPE {
			continue
		}
		for _, spec := range g.Specs {
			a := spec.(*ast.TypeSpec)
			code := (Emitter{c: c, p: p}).structDecl(a)
			if a.Name.Name == "Alias" && (!strings.Contains(code, "pub type g_Alias = ") ||
				strings.Contains(code, "struct g_Node")) {
				t.Fatalf("the already supported Go alias was replaced by a second nominal declaration: %s", code)
			}
		}
	}
}

func TestEagerRegistryDepthTracksOwnedConstructors(t *testing.T) {
	planAt := func(count int) *eagerLiteralAssignment {
		t.Helper()
		node := "Node{Value: 19}"
		for i := 1; i < count; i++ {
			node = "Node{Next: &" + node + "}"
		}
		_, p, d := checkEagerLiteralTest(t, `package registry
type Node struct { Value int; Next *Node; Other []int }
var registry map[string][]*Node
func init() { registry = map[string][]*Node{"chain": {&`+node+`}} }
`)
		return planEagerLiteralAssignment(p, d)
	}
	// 38 actual record constructors are comfortably within the explicit
	// 64-level bound. Counting the representation's pointer and its
	// pointed-to record twice used to reject this ordinary Go source.
	const nodes = 38
	plan := planAt(nodes)
	if plan == nil || len(plan.records) != 1 || len(plan.root.entries) != 1 {
		t.Fatalf("shallow actual constructor graph was lost: %#v", plan)
	}
	current := plan.root.entries[0].value.elems[0]
	for i := 0; i < nodes; i++ {
		if current == nil || current.kind != eagerLiteralPointer || current.pointee == nil ||
			current.pointee.kind != eagerLiteralRecord || len(current.pointee.fields) != 1 {
			t.Fatalf("lost independently allocated constructor %d: %#v", i, current)
		}
		field := current.pointee.fields[0]
		if i+1 == nodes {
			if field.field.Name() != "Value" || field.value.kind != eagerLiteralConstant {
				t.Fatalf("lost the last scalar field after all fresh constructors: %#v", field)
			}
		} else if field.field.Name() != "Next" {
			t.Fatalf("wrong field in constructor %d: %s", i, field.field.Name())
		}
		current = field.value
	}
	// This is also valid and only type-checked, never executed. A genuinely
	// deeper literal remains outside this bounded lowering.
	if over := planAt(67); over != nil {
		t.Fatal("the actual constructor depth guard was widened")
	}
}

func TestEagerRegistryDoesNotCompeteWithExistingRecursiveRecordABI(t *testing.T) {
	c, p, d := checkEagerLiteralTest(t, `package registry
type Link struct { Value int; Next *Link }
var registry map[string][]*Link
func init() { registry = map[string][]*Link{"chain": {{Value: 9, Next: &Link{Value: 7}}}} }
func lookup() *Link { return registry["chain"][0] }
`)
	link, _ := p.Type.Scope().Lookup("Link").Type().(*types.Named)
	c.collectRecursiveRecords()
	if link == nil || c.recursiveRecords[link] == nil {
		t.Fatal("the existing typed recursive ABI was not actually selected")
	}
	if got := planEagerLiteralAssignment(p, d); got != nil {
		t.Fatal("startup admitted a competing representation for the existing recursive ABI")
	}
}
