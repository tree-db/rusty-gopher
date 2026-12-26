//go:build rg_original_recursive_scalar_queue

package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/constant"
	"go/doc"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type exactRecursiveQueueTestImport struct {
	list *types.Package
	stock types.Importer
}

func (i exactRecursiveQueueTestImport) Import(path string) (*types.Package, error) {
	if i.list != nil && path == i.list.Path() {
		return i.list, nil
	}
	if i.stock != nil && (path == "fmt" || path == "testing") {
		return i.stock.Import(path)
	}
	return nil, fmt.Errorf("unplanned original Queue dependency %s", path)
}

func TestPinnedZyedidiaQueueRetainsListOwnerAndCountOrder(t *testing.T) {
	const donor = "fa8e3265198be8ef21f42badd2a087cb042f82f9"
	read := func(env string, size int, expected string) string {
		t.Helper()
		file := os.Getenv(env)
		if file == "" {
			t.Fatalf("%s must point to the immutable producer at %s", env, donor)
		}
		raw, err := os.ReadFile(file)
		if err != nil { t.Fatal(err) }
		if len(raw) != size || fmt.Sprintf("%x", sha256.Sum256(raw)) != expected {
			t.Fatalf("%s does not identify the pinned original", env)
		}
		return string(raw)
	}
	listRaw := read("GO2RUST_PINNED_ZYEDIDIA_LIST_SOURCE", 2777, "8ac7acb0840c86d6d85158b170c3c3df5473a1a491d37270ca297b5715ae7aa4")
	queueRaw := read("GO2RUST_PINNED_ZYEDIDIA_QUEUE_SOURCE", 3126, "efd96c302e131f27e4261635ccb08551816ba93de6f6d56b46e452bab187dfd4")
	lp, family, listNew := recursiveBodyTestPackage(t, "github.com/zyedidia/generic/list", "Node", "List", "New", listRaw)
	var push, remove, each *types.Func
	for _, xs := range lp.Files {
		for _, d := range xs.Decls {
			if f, ok := d.(*ast.FuncDecl); ok && f.Recv != nil {
				switch f.Name.Name {
				case "PushBack":
					push, _ = lp.Info.Defs[f.Name].(*types.Func)
				case "Remove":
					remove, _ = lp.Info.Defs[f.Name].(*types.Func)
				case "Each":
					each, _ = lp.Info.Defs[f.Name].(*types.Func)
				}
			}
		}
	}
	supplier := preparedRecursiveScalarFactory(lp, family, listNew, "g_New_int", "crate::actual_list::g_New_int")
	forward := preparedRecursiveOuterDirectMethod(lp, family, listNew, "g_New_int", push, "crate::actual_list::ProbeOwner")
	take := preparedRecursiveOuterNodeMethod(lp, family, listNew, "g_New_int", remove, "crate::actual_list::ProbeOwner")

	walk := preparedRecursiveScalarCallableMethod(lp, family, listNew, "g_New_int", each, "crate::actual_list::ProbeNode")
	if supplier == nil || forward == nil || take == nil || walk == nil {
		t.Fatal("original List provider must be checked before Queue can retain it")
	}
	probeFileSets := map[*Package]*token.FileSet{}
	loadQueue := func(src string, test ...string) (*Package, *recursiveScalarOuterLayout, map[string]*ast.FuncDecl) {
		fs := token.NewFileSet()
		astFile, err := parser.ParseFile(fs, "queue.go", src, parser.SkipObjectResolution)
		if err != nil { t.Fatal(err) }
		files := []*ast.File{astFile}
		for _, text := range test {
			tf, err := parser.ParseFile(fs, "queue_test.go", text, parser.ParseComments|parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, tf)
		}
		info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
			Types: map[ast.Expr]types.TypeAndValue{}, Instances: map[*ast.Ident]types.Instance{},
			Selections: map[*ast.SelectorExpr]*types.Selection{}, Implicits: map[ast.Node]types.Object{}}
		cfg := types.Config{Importer: exactRecursiveQueueTestImport{list: lp.Type, stock: importer.Default()}, GoVersion: "go1.18"}
		p, err := cfg.Check("github.com/zyedidia/generic/queue", fs, files, info)
		if err != nil { t.Fatal(err) }
		n, err := types.Instantiate(nil, p.Scope().Lookup("Queue").Type(), []types.Type{types.Typ[types.Int]}, true)
		if err != nil { t.Fatal(err) }
		outer := checkedRecursiveScalarOuterLayout(n.(*types.Named), family.owner, "ProbeQueue")
		if outer == nil { t.Fatal("the original Queue privately retains one exact List pointer and an independent int") }
		decls := map[string]*ast.FuncDecl{}
		for _, d := range files[0].Decls {
			if f, ok := d.(*ast.FuncDecl); ok {
				decls[f.Name.Name] = f
			}
		}
		checked := &Package{GoPackage: GoPackage{ImportPath: p.Path(), Name: p.Name()}, Type: p, Info: info, Files: files}
		probeFileSets[checked] = fs
		return checked, outer, decls
	}
	queueTests := read("GO2RUST_PINNED_ZYEDIDIA_QUEUE_TEST_SOURCE", 7397,
		"a4000d207fe9688c7e4ed72b8ad716542e18f9ddccd9e7bf29b9b77be4582d98")
	qp, layout, methods := loadQueue(queueRaw, queueTests)
	assertRecursiveBodyOrder(t, layout.rustDecl("crate::actual_list::ProbeOwner"),
		"struct ProbeQueue", "g_list: crate::go_ptr::Ptr<crate::actual_list::ProbeOwner>", "g_length: i64")
	assertRecursiveBodyOrder(t, layout.rustConstructor(qp, methods["New"], "g_New_int", supplier),
		"fn g_New_int", "crate::go_ptr::Ptr<ProbeQueue>", "::new(ProbeQueue", "g_list: crate::actual_list::g_New_int()")
	assertRecursiveBodyOrder(t, layout.rustCounterGetter(qp, methods["Len"]), "fn g_Len", "_g_owner.with", "v.g_length")
	assertRecursiveBodyOrder(t, layout.rustForwardThenCount(qp, methods["Enqueue"], forward),
		"g_list.clone()", "crate::actual_list::ProbeOwner::g_PushBack", "_g_owner.with_mut", "g_length.wrapping_add(1)")
	assertRecursiveBodyOrder(t, layout.rustNodeNilGetter(qp, family, methods["Empty"]),
		"g_Empty", "g_list.clone()", "g_Front.clone()", ".is_nil()")
	assertRecursiveBodyOrder(t, layout.rustTryReadPair(qp, family, methods["TryPeek"], methods["Empty"]),
		"g_TryPeek", " -> (i64, bool)", "g_Empty", "return (0, false)", "g_list.clone()",
		"g_Front.clone()", "g_Value", ", true)")
	assertRecursiveBodyOrder(t, layout.rustTryTakePair(qp, family, methods["TryDequeue"], methods["Empty"], take),
		"g_TryDequeue", "g_Empty", "return (0, false)", "let _g_contents", "g_Value", "let _g_inner", "g_list.clone()",
		"let _g_arg", "g_list.clone()", "g_Front.clone()", "ProbeOwner::g_Remove(_g_inner, _g_arg)", "g_length.wrapping_sub(1)", "(_g_contents, true)")

	assertRecursiveBodyOrder(t, layout.rustResetCounterThenFactory(qp, methods["Clear"], supplier),
		"fn g_Clear", "_g_owner.with_mut", "v.g_length = 0i64", "crate::actual_list::g_New_int()",
		"_g_owner.with_mut", "v.g_list = _g_replacement")
	assertRecursiveBodyOrder(t, layout.rustDirectCallableForward(qp, family, methods["Each"], walk),
		"fn g_Each", "Option<&mut dyn FnMut(i64)>", "let _g_receiver",
		"g_list.clone()", "g_Front.clone()", "crate::actual_list::ProbeNode::g_Each(_g_receiver, _g_fn)")
	assertPinnedQueueExampleCalls(t, qp, layout.named, methods)

	{
		// Separately translate an authored comment-only variants of the
		// module file and original test file in a fresh private clone. This is not another
		// upstream test result: it proves production license retention.
		donorRoot := filepath.Dir(filepath.Dir(os.Getenv("GO2RUST_PINNED_ZYEDIDIA_QUEUE_SOURCE")))
		copyRoot, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{
			"go.mod", "go.sum", "LICENSE", "queue/queue.go", "queue/queue_test.go", "queue/README.md",
			"list/list.go", "list/list_test.go", "list/README.md",
		} {
			rel := filepath.FromSlash(name)
			raw, err := os.ReadFile(filepath.Join(donorRoot, rel))
			if err != nil {
				t.Fatal(err)
			}
			if name == "go.mod" {
				raw = append(raw, []byte("\n// Separate module metadata control.\n")...)
			}
			if name == "queue/queue_test.go" {
				raw = append(raw, []byte("\n// Separate notice-retention control.\n")...)
			}
			dst := filepath.Join(copyRoot, rel)
			if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(dst, raw, 0600); err != nil {
				t.Fatal(err)
			}
		}
		clone := load(copyRoot, "", "./queue", "", "examples", false, nil, false, false,
			[]string{"Example", "ExampleQueue_Peek", "ExampleQueue_Dequeue", "ExampleQueue_Empty_empty", "ExampleQueue_Empty_nonempty"},
			nil, nil, nil)
		clone.emit()
		out := filepath.Join(t.TempDir(), "generated")
		if err := clone.publish(out, "none"); err != nil {
			t.Fatal(err)
		}
		carried, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(pinnedZyedidiaNoticePath)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(carried)) != "86fd50a69f26f949b9bf0a840c0c60f167a0aa8c8b8d27fa37724d47f0413d70" {
			t.Fatal("the exact MIT notice must survive unrelated module and test comments", err)
		}
		actualTest, captured := clone.capturedOriginalSource(filepath.Join(clone.root, "queue", "queue_test.go"))
		if !captured || !strings.HasSuffix(string(actualTest), "// Separate notice-retention control.\n") ||
			fmt.Sprintf("%x", sha256.Sum256(actualTest)) == "a4000d207fe9688c7e4ed72b8ad716542e18f9ddccd9e7bf29b9b77be4582d98" {
			t.Fatal("the control must have translated the separate authored test input")
		}
	}


	prepare := func(p *Package, x *recursiveScalarOuterLayout, ds map[string]*ast.FuncDecl) *recursiveOuterProducer {
		return x.prepareRecursiveOuterProducer(p, p.Files[0], family, recursiveOuterProducerRoles{
			ctor: ds["New"], of: ds["Of"], len: ds["Len"], enqueue: ds["Enqueue"], empty: ds["Empty"],
			clear: ds["Clear"], each: ds["Each"], tryPeek: ds["TryPeek"], tryDequeue: ds["TryDequeue"],
			peek: ds["Peek"], dequeue: ds["Dequeue"], peekAll: ds["PeekAll"], dequeueAll: ds["DequeueAll"],
			copy: ds["Copy"],
		}, "crate::actual_list::ProbeOwner", supplier, forward, take, walk)
	}
	full := prepare(qp, layout, methods)
	if full == nil || len(full.bodies) != 14 || len(full.stringPanics) != 2 {
		t.Fatal("all fourteen actual producer functions/receiver methods and both typed panic sites must remain")
	}
	findExample := func(p *Package) *ast.FuncDecl {
		for _, d := range p.Files[1].Decls {
			if f, ok := d.(*ast.FuncDecl); ok && f.Recv == nil && f.Name.Name == "Example" {
				return f
			}
		}
		return nil
	}
	discover := func(p *Package, outer *recursiveScalarOuterLayout, ds map[string]*ast.FuncDecl) (*recursiveOuterProducer, recursiveOuterProducerRoles) {
		return outer.discoverRecursiveOuterProducer(p, p.Files[0], ds["New"], lp, family, listNew,
			supplier, "crate::actual_list::ProbeOwner")
	}
	discovered, chosen := discover(qp, layout, methods)
	if discovered == nil || len(discovered.bodies) != len(full.bodies) ||
		chosen.enqueue != methods["Enqueue"] || chosen.each != methods["Each"] ||
		chosen.copy != methods["Copy"] {
		t.Fatal("the independent caller binding must discover the same complete source without naming production methods")
	}
	selected := findExample(qp)
	holder, _, _ := samePackageRecursiveExampleCtor(qp, selected)
	c := &Compiler{pkgs: map[string]*Package{qp.ImportPath: qp, lp.ImportPath: lp}}
	root := c.checkOuterExampleRoot(qp, selected, holder, discovered, chosen)
	if root == nil || len(root.appends) != 2 || root.printer == nil || root.holder != holder {
		t.Fatal("original selected same-package Example must bind both exact insertions and its sole live reader")
	}
	model := map[string]struct{ method string; inserts int }{
		"ExampleQueue_Peek": {"Peek", 1}, "ExampleQueue_Dequeue": {"Dequeue", 1},
		"ExampleQueue_Empty_empty": {"Empty", 0}, "ExampleQueue_Empty_nonempty": {"Empty", 1},
	}
	for _, decl := range qp.Files[1].Decls {
		f, _ := decl.(*ast.FuncDecl)
		if f == nil {
			continue
		}
		want, ok := model[f.Name.Name]
		if !ok {
			continue
		}
		owner, _, _ := samePackageRecursiveExampleCtor(qp, f)
		entry := c.checkOuterExampleRoot(qp, f, owner, discovered, chosen)
		if entry == nil || entry.observe == nil || entry.printer != nil || len(entry.appends) != want.inserts ||
			entry.observe.Origin() != qp.Info.Defs[methods[want.method].Name].(*types.Func).Origin() {
			t.Fatalf("ordinary original scalar observation %s lost its exact live receiver", f.Name.Name)
		}
		delete(model, f.Name.Name)
	}
	if len(model) != 0 {
		t.Fatal("missing untouched scalar stdout Examples")
	}
	// The real loader already checks the whole test file before selecting
	// roots. Here separately inspect the resulting typed-use census for
	// the new unit, without running or modifying the untouched donor.
	selectedUnit := func(p *Package) *ast.FuncDecl {
		t.Helper()
		var target *ast.FuncDecl
		for _, d := range p.Files[1].Decls {
			f, _ := d.(*ast.FuncDecl)
			if f == nil || !looksLikeGoTest(f.Name.Name, "Test") {
				continue
			}
			if f.Name.Name == "TestQueueTryPeek" {
				target = f
				continue
			}
			dropTestRootFacts(p.Info, f)
		}
		return target
	}
	qpUnit, unitLayout, unitMethods := loadQueue(queueRaw, queueTests)
	unitProducer, unitRoles := discover(qpUnit, unitLayout, unitMethods)
	unitRoot := selectedUnit(qpUnit)
	if unitRoot == nil {
		t.Fatal("missing actual selected unit")
	}
	diagnostics := 0
	ast.Inspect(unitRoot.Body, func(node ast.Node) bool {
		s, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pick := qpUnit.Info.Selections[s]
		if pick == nil || pick.Obj().Name() != "Errorf" {
			return true
		}
		if len(pick.Index()) != 2 || !recursiveOuterReadPairTestDiagnostic(pick) {
			t.Fatalf("the original child diagnostics must use the canonical promoted testing.T method: %v", pick)
		}
		diagnostics++
		return true
	})
	if diagnostics != 3 {
		t.Fatalf("expected the three actual TryPeek child diagnostic calls; found %d", diagnostics)
	}
	unit := prepareRecursiveOuterReadPairUnit(qpUnit, qpUnit.Files[1], unitRoot, unitProducer, unitRoles, family,
		"crate::actual_queue::g_New_int", "crate::actual_queue::ProbeQueue", "crate::actual_list::ProbeNode")
	if unit == nil || unit.seed == nil || len(unit.calls) != 2 || unit.empty.Name.Name != "emptyQueue" ||
		unit.seeded.Name.Name != "nonEmptyQueue" {
		t.Fatal("real TryPeek children should use the original empty and directly linked Queue factories")
	}
	assertRecursiveBodyOrder(t, unit.seed.code,
		"g_New_int()", "g_list.clone()", "g_Value: 1i64", "v.g_Front = _g_first",
		"g_Value: 2i64", "g_Prev: _g_front.to_edge()", "update_edge(|v| &mut v.g_Next",
		"load_edge(|v| &v.g_Next)", "v.g_Back = _g_back", "v.g_length = 2i64")
	outer := &recursiveOuterIntExample{producer: unitProducer, roles: unitRoles}
	ticket := &recursiveIntExample{p: qpUnit, outer: outer, unit: unit}
	unitEmitter := Emitter{c: &Compiler{recursiveIntExample: ticket}, p: qpUnit, test: true}
	ns := "crate::" + packageName(qpUnit.ImportPath) + "::"
	for _, stmt := range unit.root.Body.List {
		run := recursiveOuterExprCall(stmt)
		child := ast.Unparen(run.Args[1]).(*ast.FuncLit)
		tuple := child.Body.List[0].(*ast.AssignStmt)
		read := ast.Unparen(tuple.Rhs[0]).(*ast.CallExpr)
		got := unitEmitter.liveRecursiveOuterReadPair(read)
		which := unit.calls[read]
		if which == nil || !strings.Contains(got, " = "+name(which.Name())+"()") ||
			strings.Contains(got, ns+name(which.Name())+"()") ||
			!strings.Contains(got, ns+unitProducer.layout.symbol+"::g_TryPeek(_g_held_queue)") {
			t.Fatal("the live method must use the exact retained original factory and checked tuple provider")
		}
		copied := *read
		productionOnly := unitEmitter
		productionOnly.test = false
		otherSource := unitEmitter
		otherSource.p = qp
		if unitEmitter.liveRecursiveOuterReadPair(&copied) != "" ||
			productionOnly.liveRecursiveOuterReadPair(read) != "" ||
			otherSource.liveRecursiveOuterReadPair(read) != "" {
			t.Fatal("the original unit ticket escaped its bound call, test role, or typed owner")
		}
	}
	// A private source factory may validly have the same spelling as
	// a specialized producer's Rust name. This separate authored typed
	// fixture keeps identical allocation/receiver bodies, but exercises
	// the distinct physical test-leaf namespace.
	collisionProducer := strings.NewReplacer("func New[", "func newQueue[", ":= New[", ":= newQueue[").Replace(queueRaw)
	collisionTests := strings.NewReplacer("New[int]", "newQueue[int]", "emptyQueue", "newQueue_int").Replace(queueTests)
	if collisionProducer == queueRaw || collisionTests == queueTests {
		t.Fatal("the authored collision control must choose distinct matching Go identifiers")
	}
	qpCollision, collisionLayout, collisionMethods := loadQueue(collisionProducer, collisionTests)
	collision, collisionRoles := collisionLayout.discoverRecursiveOuterProducer(qpCollision, qpCollision.Files[0],
		collisionMethods["newQueue"], lp, family, listNew, supplier, "crate::actual_list::ProbeOwner")
	collisionUnit := prepareRecursiveOuterReadPairUnit(qpCollision, qpCollision.Files[1], selectedUnit(qpCollision),
		collision, collisionRoles, family, "crate::actual_queue::g_newQueue_int", "crate::actual_queue::ProbeQueue", "crate::actual_list::ProbeNode")
	if collisionUnit == nil || collisionUnit.empty.Name.Name != "newQueue_int" {
		t.Fatal("the exact renamed typed producer and test should be admitted")
	}
	collisionPlan := &recursiveIntExample{p: qpCollision, unit: collisionUnit,
		outer: &recursiveOuterIntExample{producer: collision, roles: collisionRoles}}
	collisionNS := "crate::" + packageName(qpCollision.ImportPath) + "::"
	private := collisionPlan.unitFactory(qpCollision, qpCollision.Files[1], collisionUnit.empty)
	if !strings.HasPrefix(private, "fn g_newQueue_int()") ||
		!strings.Contains(private, collisionNS+"g_newQueue_int()") ||
		strings.Contains(private, "pub(crate)") ||
		collisionPlan.unitFactory(qpCollision, qpCollision.Files[0], collisionUnit.empty) != "" {
		t.Fatalf("test leaf must call its qualified producer, not re-export a duplicate or lend it to another file: %q", private)
	}
	if !strings.HasPrefix(collisionPlan.unitFactory(qpCollision, qpCollision.Files[1], collisionUnit.seeded), "fn ") {
		t.Fatal("both exact factories remain private to their physical test file")
	}
	ce := Emitter{c: &Compiler{recursiveIntExample: collisionPlan}, p: qpCollision, test: true}
	collisionCalls := 0
	for read, factory := range collisionUnit.calls {
		if factory.Name() != "newQueue_int" {
			continue
		}
		got := ce.liveRecursiveOuterReadPair(read)
		if !strings.Contains(got, " = g_newQueue_int()") ||
			strings.Contains(got, collisionNS+"g_newQueue_int()") {
			t.Fatalf("the unit call must resolve its private test leaf factory: %q", got)
		}
		collisionCalls++
	}
	if collisionCalls != 1 {
		t.Fatal("the actual empty child uses the exact renamed factory once")
	}
	// Separate genuine two-root typed scope. The complete retained
	// factory census must now include the second exact seed use without
	// allowing an unprepared third caller.
	both, bothLayout, bothMethods := loadQueue(queueRaw, queueTests)
	bothProducer, bothRoles := discover(both, bothLayout, bothMethods)
	var readRoot, eachRoot *ast.FuncDecl
	for _, decl := range both.Files[1].Decls {
		f, _ := decl.(*ast.FuncDecl)
		if f == nil || !looksLikeGoTest(f.Name.Name, "Test") {
			continue
		}
		switch f.Name.Name {
		case "TestQueueTryPeek":
			readRoot = f
		case "TestQueueEach":
			eachRoot = f
		default:
			dropTestRootFacts(both.Info, f)
		}
	}
	readPair := prepareRecursiveOuterReadPairBody(both, both.Files[1], readRoot, bothProducer, bothRoles, family,
		"crate::actual_queue::g_New_int", "crate::actual_queue::ProbeQueue", "crate::actual_list::ProbeNode")
	if readPair == nil || closesRecursiveOuterUnitFactoryUses(both, readPair, nil) {
		t.Fatal("the isolated read pair cannot lend its seed factory to an unchecked second root")
	}
	eachPlan := prepareRecursiveOuterEachUnit(both, both.Files[1], eachRoot, bothProducer, bothRoles, readPair.seed)
	if eachPlan == nil || !closesRecursiveOuterUnitFactoryUses(both, readPair, eachPlan) ||
		eachPlan.counter.Name() != "i" || eachPlan.item.Name() != "item" || eachPlan.each.Name() != "Each" {
		t.Fatal("the actual original synchronous callback must justify the second exact seed use and live scalar counter")
	}
	installed := &recursiveIntExample{p: both, unit: readPair, eachUnit: eachPlan,
		outer: &recursiveOuterIntExample{producer: bothProducer, roles: bothRoles}}
	checkedEmitter := Emitter{c: &Compiler{fs: probeFileSets[both], pkgs: map[string]*Package{
		both.ImportPath: both, lp.ImportPath: lp}, recursiveIntExample: installed}, p: both,
		test: true, useTestCell: true, testHandles: map[*types.Var]bool{eachPlan.handle: true}}
	visit := eachPlan.render(checkedEmitter)
	assertRecursiveBodyOrder(t, visit, "g_nonEmptyQueue()", "let mut g_i", "|g_item: i64|",
		"g_item", "g_i", "_g_failed.set(true)", "g_i.wrapping_add(", "::g_Each(", "Some(&mut _g_each_cb)")
	detached := checkedEmitter
	detached.c = &Compiler{}
	if eachPlan.render(detached) != "" {
		t.Fatal("a detached callback cannot borrow the original factory or testing handle")
	}
	// Separate genuine future four-root pointer-table proof. Existing
	// two-root admission must not silently lend its private factories.
	{
		pTable,pLayout,pMethods:=loadQueue(queueRaw,queueTests)
		pProducer,pRoles:=discover(pTable,pLayout,pMethods)
		var pRead,pEach,pEmpty,pClear *ast.FuncDecl
		for _,raw:=range pTable.Files[1].Decls {
			f,_:=raw.(*ast.FuncDecl)
			if f==nil||!looksLikeGoTest(f.Name.Name,"Test"){continue}
			switch f.Name.Name {
			case "TestQueueTryPeek":pRead=f
			case "TestQueueEach":pEach=f
			case "TestQueueEmpty":pEmpty=f
			case "TestQueueClear":pClear=f
			default:dropTestRootFacts(pTable.Info,f)
			}
		}
		pPair:=prepareRecursiveOuterReadPairBody(pTable,pTable.Files[1],pRead,pProducer,pRoles,family,
			"crate::actual_queue::g_New_int","crate::actual_queue::ProbeQueue","crate::actual_list::ProbeNode")
		if pPair==nil {t.Fatal("the existing actual private factories must be prepared first")}
		pVisit:=prepareRecursiveOuterEachUnit(pTable,pTable.Files[1],pEach,pProducer,pRoles,pPair.seed)
		pEmptyPlan:=prepareRecursiveOuterPointerTableUnit(pTable,pTable.Files[1],pEmpty,pProducer,pRoles,pPair)
		pClearPlan:=prepareRecursiveOuterPointerTableUnit(pTable,pTable.Files[1],pClear,pProducer,pRoles,pPair)
		if pVisit==nil||pEmptyPlan==nil||pClearPlan==nil||closesRecursiveOuterUnitFactoryUses(pTable,pPair,pVisit) {
			t.Fatal("the new typed original tables cannot inherit the earlier two-root factory census")
		}
		if !closesRecursiveOuterUnitFactoryUses(pTable,pPair,pVisit,pEmptyPlan,pClearPlan) {
			t.Fatal("the complete four-root caller census must bind every real private factory use")
		}
		if pEmptyPlan.wantField==nil||pClearPlan.wantField!=nil||len(pEmptyPlan.methods)!=1||
			len(pClearPlan.methods)!=3||len(pEmptyPlan.diagnostics)!=1||len(pClearPlan.diagnostics)!=2 {
			t.Fatal("the genuine Empty and Clear operations and observations must remain distinct")
		}
		allUses:=map[*ast.Ident]*types.Func{}
		for id:=range pPair.uses {
			f,_:=pTable.Info.Uses[id].(*types.Func)
			allUses[id]=f
		}
		if allUses[pVisit.seedUse]!=nil{t.Fatal("duplicate physical callback factory use")}
		allUses[pVisit.seedUse]=pVisit.seed.function
		for _,plan:=range []*preparedRecursiveOuterPointerTableUnit{pEmptyPlan,pClearPlan} {
			if len(plan.rows)!=2||len(plan.factoryUses)!=2||plan.rows[0].label!="empty queue"||
				plan.rows[1].label!="non-empty queue" {
				t.Fatal("expected the original eager finite table in evaluation order")
			}
			for id,f:=range plan.factoryUses {
				if allUses[id]!=nil||pTable.Info.Uses[id]!=f{t.Fatal("duplicate or untyped factory use")}
				allUses[id]=f
			}
		}
		pEmptyFn,pSeedFn:=pTable.Info.Defs[pPair.empty.Name],pTable.Info.Defs[pPair.seeded.Name]
		if len(allUses)!=7{t.Fatal("expected all seven actual private factory caller sites")}
		for id,obj:=range pTable.Info.Uses {
			if (obj==pEmptyFn||obj==pSeedFn)&&allUses[id]!=obj {
				t.Fatal("an unprepared physical factory use cannot be lent to the table plan")
			}
		}
		tables:=map[*ast.FuncDecl]*preparedRecursiveOuterPointerTableUnit{pEmpty:pEmptyPlan,pClear:pClearPlan}
		active:=&recursiveIntExample{p:pTable,unit:pPair,eachUnit:pVisit,tableUnits:tables,
			outer:&recursiveOuterIntExample{producer:pProducer,roles:pRoles}}
		encoder:=Emitter{c:&Compiler{fs:probeFileSets[pTable],recursiveIntExample:active},p:pTable,
			test:true,useTestCell:true,testHandles:map[*types.Var]bool{pEmptyPlan.rootHandle:true}}
		assertRecursiveBodyOrder(t,pEmptyPlan.render(encoder),"let _g_cases = [",
			"g_emptyQueue()","g_nonEmptyQueue()","for (_g_row_label,_g_row_owner,_g_row_want) in _g_cases",
			"crate::go_subtest::run(","::g_Empty(_g_row_owner.clone())","g_got != _g_row_want",
			"_g_child.set(true)","_g_failed.set(true)")
		encoder.testHandles=map[*types.Var]bool{pClearPlan.rootHandle:true}
		assertRecursiveBodyOrder(t,pClearPlan.render(encoder),"g_emptyQueue()","g_nonEmptyQueue()",
			"for (_g_row_label,_g_row_owner) in _g_cases","crate::go_subtest::run(",
			"::g_Clear(_g_row_owner.clone())","::g_Len(_g_row_owner.clone())","::g_Empty(_g_row_owner.clone())",
			"g_length != 0i64","g_empty != true","_g_child.set(true)","_g_failed.set(true)")
		encoder.c=&Compiler{}
		if pClearPlan.render(encoder)!=""||pEmptyPlan.render(encoder)!="" {
			t.Fatal("a detached table cannot borrow the earlier private factories or root handle")
		}
	}
	// Complete future six-unit caller census, retaining the two actual
	// slice-result roots and their original private generic assertion.
	{
		pSlice,pLayout,pMethods:=loadQueue(queueRaw,queueTests)
		producer,roles:=discover(pSlice,pLayout,pMethods)
		file:=pSlice.Files[1]
		var helper *preparedRecursiveOuterSliceAssertion
		roots:=map[string]*ast.FuncDecl{}
		for _,raw:=range file.Decls {
			d,_:=raw.(*ast.FuncDecl)
			if d==nil{continue}
			if plan:=prepareRecursiveOuterSliceAssertion(pSlice,file,d);plan!=nil {
				if helper!=nil{t.Fatal("unexpected second private generic slice assertion")}
				helper=plan
			}
			if !looksLikeGoTest(d.Name.Name,"Test"){continue}
			switch d.Name.Name {
			case "TestQueueTryPeek","TestQueueEach","TestQueueEmpty","TestQueueClear","TestQueueDequeueAll","TestQueuePeekAll":
				roots[d.Name.Name]=d
			default:dropTestRootFacts(pSlice.Info,d)
			}
		}
		if len(roots)!=6||helper==nil||helper.decl.Name.Name!="assertSlices" {
			t.Fatal("expected the exact six actual original selected units and private generic helper")
		}
		read:=prepareRecursiveOuterReadPairBody(pSlice,file,roots["TestQueueTryPeek"],producer,roles,family,
			"crate::actual_queue::g_New_int","crate::actual_queue::ProbeQueue","crate::actual_list::ProbeNode")
		if read==nil {t.Fatal("the current linked private factories must retain actual seed authority")}
		each:=prepareRecursiveOuterEachUnit(pSlice,file,roots["TestQueueEach"],producer,roles,read.seed)
		if each==nil {t.Fatal("the actual synchronous scalar callback must retain its original source")}
		var tables []*preparedRecursiveOuterPointerTableUnit
		activeTables:=map[*ast.FuncDecl]*preparedRecursiveOuterPointerTableUnit{}
		for _,name:=range []string{"TestQueueEmpty","TestQueueClear","TestQueueDequeueAll","TestQueuePeekAll"} {
			plan:=prepareRecursiveOuterPointerTableUnit(pSlice,file,roots[name],producer,roles,read,helper)
			if plan==nil {t.Fatal("the real selected table and exact original live methods must prepare",name)}
			tables=append(tables,plan)
			activeTables[roots[name]]=plan
		}
		if !closesRecursiveOuterUnitFactoryUses(pSlice,read,each,tables...)||
			!closesRecursiveOuterSliceHelperUses(pSlice,helper,tables...) {
			t.Fatal("all eleven physical private factory uses and two helper calls must be closed by exact selected owners")
		}
		uses:=len(read.uses)+1
		for _,plan:=range tables {uses+=len(plan.factoryUses)}
		if uses!=11||!tables[2].wantIsSlice||!tables[3].wantIsSlice||
			tables[0].wantIsSlice||tables[1].wantIsSlice||
			tables[2].helperUse==nil||tables[3].helperUse==nil {
			t.Fatal("unexpected actual row or helper cardinality")
		}
		if closesRecursiveOuterSliceHelperUses(pSlice,helper,tables[:3]...) {
			t.Fatal("the first actual helper site cannot authorize the second genuine unbound use")
		}
		if !strings.HasPrefix(helper.intSymbol(),"__rg_")||helper.intSymbol()==name(helper.fn.Name()+"_int"){
			t.Fatal("the private actual generic helper must have a reserved non-Go symbol")
		}
		assertRecursiveBodyOrder(t,helper.intBody(),"fn __rg_recursive_outer_slice_assert_g_assertSlices_int(",
			"_g_got.len() != _g_want.len()","append_print_ints(&mut _g_text, &_g_got)",
			"append_print_ints(&mut _g_text, &_g_want)","_g_child.set(true)","return;",
			"let _g_range_end = _g_got.len()","_g_got.get(_g_index)",
			"_g_value != _g_want.get(_g_index)","append_print_ints(&mut _g_text, &_g_got)",
			"append_print_ints(&mut _g_text, &_g_want)","_g_child.set(true)","return;")
		owner:=&recursiveIntExample{p:pSlice,unit:read,eachUnit:each,tableUnits:activeTables,sliceAssert:helper,
			outer:&recursiveOuterIntExample{producer:producer,roles:roles}}
		encoder:=Emitter{c:&Compiler{fs:probeFileSets[pSlice],recursiveIntExample:owner},p:pSlice,test:true,useTestCell:true,
			testHandles:map[*types.Var]bool{tables[2].rootHandle:true}}
		assertRecursiveBodyOrder(t,tables[2].render(encoder),"let _g_cases = [","g_emptyQueue()",
			"Slice::<i64>::literal(vec![])","g_nonEmptyQueue()","Slice::<i64>::literal(vec![1i64,2i64])",
			"crate::go_subtest::run(","::g_DequeueAll(_g_row_owner.clone())","::g_Len(_g_row_owner.clone())",
			"self::__rg_recursive_outer_slice_assert_g_assertSlices_int(_g_child, g_got.clone(), _g_row_want.clone())","g_lenAfter != 0i64","_g_failed.set(true)")
		encoder.testHandles=map[*types.Var]bool{tables[3].rootHandle:true}
		assertRecursiveBodyOrder(t,tables[3].render(encoder),"let _g_cases = [","g_emptyQueue()","g_nonEmptyQueue()",
			"crate::go_subtest::run(","::g_Len(_g_row_owner.clone())","::g_PeekAll(_g_row_owner.clone())",
			"::g_Len(_g_row_owner.clone())","self::__rg_recursive_outer_slice_assert_g_assertSlices_int(_g_child, g_got.clone(), _g_row_want.clone())",
			"g_lenBefore != g_lenAfter","_g_failed.set(true)")
	}
	// Next two ordinary live-owner roots. This source-only probe keeps
	// their factories and actual node identity/tuple operations, but
	// does not install or run a new selected original root.
	{
		pLive,pLayout,pMethods:=loadQueue(queueRaw,queueTests)
		producer,roles:=discover(pLive,pLayout,pMethods)
		file:=pLive.Files[1]
		roots:=map[string]*ast.FuncDecl{}
		var helper *preparedRecursiveOuterSliceAssertion
		for _,raw:=range file.Decls{
			d,_:=raw.(*ast.FuncDecl)
			if d==nil{continue}
			if plan:=prepareRecursiveOuterSliceAssertion(pLive,file,d);plan!=nil{helper=plan}
			if !looksLikeGoTest(d.Name.Name,"Test"){continue}
			switch d.Name.Name {
			case "TestQueueTryPeek","TestQueueEach","TestQueueEmpty","TestQueueClear","TestQueueDequeueAll","TestQueuePeekAll","TestQueueEnqueue","TestQueueTryDequeue":
				roots[d.Name.Name]=d
			default:dropTestRootFacts(pLive.Info,d)
			}
		}
		if len(roots)!=8||helper==nil{t.Fatal("actual finite root and prior helper census changed")}
		read:=prepareRecursiveOuterReadPairBody(pLive,file,roots["TestQueueTryPeek"],producer,roles,family,
			"crate::actual_queue::g_New_int","crate::actual_queue::ProbeQueue","crate::actual_list::ProbeNode")
		if read==nil{t.Fatal("the actual existing seed and private factories are required")}
		each:=prepareRecursiveOuterEachUnit(pLive,file,roots["TestQueueEach"],producer,roles,read.seed)
		if each==nil{t.Fatal("prior actual live callback missing")}
		uses:=map[*ast.Ident]bool{}
		for id:=range read.uses{uses[id]=true}
		uses[each.seedUse]=true
		var tables []*preparedRecursiveOuterPointerTableUnit
		for _,name:=range []string{"TestQueueEmpty","TestQueueClear","TestQueueDequeueAll","TestQueuePeekAll"}{
			table:=prepareRecursiveOuterPointerTableUnit(pLive,file,roots[name],producer,roles,read,helper)
			if table==nil{t.Fatal("prior genuine selected table no longer prepares",name)}
			tables=append(tables,table)
			for id:=range table.factoryUses{if uses[id]{t.Fatal("duplicate actual factory site")};uses[id]=true}
		}
		if !closesRecursiveOuterSliceHelperUses(pLive,helper,tables...){t.Fatal("prior true slice helper census must remain exact")}
		// Positive static continuation/failure bridge proof, not an
		// intentionally failing fixture or claim of adverse parity.
		for _,table:=range tables[:2]{
			body:=table.renderBody()
			bridge:="}); if !_g_ok { _g_failed.set(true); }\n}\n"
			if !strings.HasSuffix(body,bridge)||strings.Contains(body,"break;")||strings.Contains(body,"return;")||
				strings.Count(body,"crate::go_subtest::run(")!=1{t.Fatal("the prior actual table must check the child Cell and continue its source loop")}
		}
		enq:=prepareRecursiveOuterLiveUnit(pLive,file,roots["TestQueueEnqueue"],producer,roles,family,read)
		deq:=prepareRecursiveOuterLiveUnit(pLive,file,roots["TestQueueTryDequeue"],producer,roles,family,read)
		if enq==nil||deq==nil{t.Fatal("both actual ordinary direct owner/tuple units must prepare")}
		for _,plan:=range []*preparedRecursiveOuterLiveUnit{enq,deq}{
			if len(plan.children)!=2||len(plan.factoryUses)!=2{t.Fatal("actual two source child frames required")}
			for id:=range plan.factoryUses{if uses[id]{t.Fatal("duplicate actual live factory site")};uses[id]=true}
			body:=plan.body()
			if strings.Count(body,"crate::go_subtest::run(")!=2||strings.Count(body,"if !_g_ok { _g_failed.set(true); }")!=2||
				strings.Contains(body,"return;")||strings.Contains(body,"break;"){
				t.Fatal("the actual root must retain both child calls and the ordinary parent failure latch")
			}
		}
		empty,seed:=pLive.Info.Defs[read.empty.Name],pLive.Info.Defs[read.seeded.Name]
		if !closesRecursiveOuterUnitFactoryUsesWithLive(pLive,read,each,tables,[]*preparedRecursiveOuterLiveUnit{enq,deq}){t.Fatal("the complete live selected caller census must close")}
		if len(uses)!=15{t.Fatal("all fifteen actual private factory references must be retained")}
		for id,obj:=range pLive.Info.Uses{if (obj==empty||obj==seed)&&!uses[id]{t.Fatal("unprepared original private factory reference")}}
		if enq.children[0].label!="empty queue"||enq.children[1].label!="non-empty queue"||
			deq.children[0].label!="false on empty queue"||deq.children[1].label!="non-empty queue"{
			t.Fatal("the exact original child names and order must remain")
		}
		assertRecursiveBodyOrder(t,enq.children[0].body,"g_emptyQueue()","::g_Enqueue(","::g_Len(",
			"g_Front.clone()",".is_nil()","g_Front.clone()","g_Value","g_Back.clone()",".is_nil()",
			"g_Front.clone()"," != ","g_Back.clone()")
		assertRecursiveBodyOrder(t,enq.children[1].body,"g_nonEmptyQueue()","::g_Enqueue(","::g_Len(",
			"g_Front.clone()","g_Value","g_Back.clone()",".is_nil()","g_Back.clone()","g_Value")
		assertRecursiveBodyOrder(t,deq.children[0].body,"g_emptyQueue()","::g_TryDequeue(",
			"let mut g_value =","let mut g_got =","let mut g_want =","g_got != g_want","_g_child.set(true)")
		assertRecursiveBodyOrder(t,deq.children[1].body,"g_nonEmptyQueue()","::g_TryDequeue(",
			"let mut g_gotValue =","let mut g_gotOk =","g_Front.clone()","g_Value","::g_Len(","::g_Empty(",
			"::g_TryDequeue(","g_gotValue =","g_gotOk =","::g_Empty(","::g_Len(")
	}
	brokenSeed := strings.Replace(queueTests, "q.list.Back = q.list.Front.Next", "q.list.Back = q.list.Front", 1)
	if brokenSeed == queueTests {
		t.Fatal("the authored topology-only negative control must change the final Go alias")
	}
	qpBroken, brokenLayout, brokenMethods := loadQueue(queueRaw, brokenSeed)
	brokenProducer, brokenRoles := discover(qpBroken, brokenLayout, brokenMethods)
	if prepareRecursiveOuterReadPairUnit(qpBroken, qpBroken.Files[1], selectedUnit(qpBroken), brokenProducer, brokenRoles, family,
		"crate::actual_queue::g_New_int", "crate::actual_queue::ProbeQueue", "crate::actual_list::ProbeNode") != nil {
		t.Fatal("same nominal types cannot certify Back from the wrong existing node")
	}
	changedTest := strings.Replace(queueTests, "fmt.Println(i)", "fmt.Println(q.Len())", 1)
	if changedTest == queueTests {
		t.Fatal("changed typed callback did not alter the selected source variant")
	}
	pCaptured, layCaptured, methodsCaptured := loadQueue(queueRaw, changedTest)
	pProducer, pRoles := discover(pCaptured, layCaptured, methodsCaptured)
	rootCaptured := findExample(pCaptured)
	slotCaptured, _, _ := samePackageRecursiveExampleCtor(pCaptured, rootCaptured)
	if pProducer == nil || rootCaptured == nil || slotCaptured == nil ||
		c.checkOuterExampleRoot(pCaptured, rootCaptured, slotCaptured, pProducer, pRoles) != nil {
		t.Fatal("even the same return type and stdout API cannot bypass the exact free-variable bound")
	}
	method := func(label string) *types.Func {
		t.Helper()
		return qp.Info.Defs[methods[label].Name].(*types.Func).Origin()
	}
	if full.budget[method("Of")] != recursiveOuterBySliceLength ||
		full.budget[method("Each")] != recursiveOuterForwardedCallback ||
		full.budget[method("Copy")] != recursiveOuterByNodeTraversal ||
		!full.stringPanics[method("Peek")] || !full.stringPanics[method("Dequeue")] {
		t.Fatal("the original provider's bound and string panic effects must be kept distinct")
	}
	assertRecursiveBodyOrder(t, full.bodies[methods["Of"]],
		"fn g_Of_int(_g_source: crate::go_slice::Slice<i64>)", "let _g_owner = g_New_int()",
		"let _g_range_end = _g_source.len()", "_g_source.get(", "ProbeQueue::g_Enqueue(_g_owner.clone(), _g_value)")
	if strings.Contains(full.bodies[methods["Of"]], ".to_vec()") {
		t.Fatal("range must sample its original slice header and backing")
	}
	assertRecursiveBodyOrder(t, full.bodies[methods["Peek"]],
		"ProbeQueue::g_Empty(_g_owner.clone())", "panic_builtin_str",
		rustByteLiteral("queue: tried to peek an empty queue"), "g_Front.clone()", "v.g_Value")
	assertRecursiveBodyOrder(t, full.bodies[methods["Dequeue"]],
		"let (_g_value, _g_ok) = ProbeQueue::g_TryDequeue(_g_owner)", "if !_g_ok", "panic_builtin_str",
		rustByteLiteral("queue: tried to dequeue from an empty queue"), "} _g_value")
	assertRecursiveBodyOrder(t, full.bodies[methods["DequeueAll"]],
		"crate::go_slice::Slice::<i64>::make", "v.g_length", "None)", "0.._g_slice.len()",
		"ProbeQueue::g_Dequeue(_g_owner.clone())", "_g_slice.set(", "_g_value", "} _g_slice")
	assertRecursiveBodyOrder(t, full.bodies[methods["PeekAll"]],
		"crate::go_slice::Slice::<i64>::make", "v.g_length", "None)", "let mut _g_index = 0i64",
		"g_Front.clone()", "crate::actual_list::ProbeNode::g_Each", "_g_slice.set(", "_g_index.wrapping_add(1)", "_g_slice }")
	assertRecursiveBodyOrder(t, full.bodies[methods["Copy"]],
		"let _g_new = g_New_int()", "ProbeQueue::g_Each(_g_owner", "Some(&mut |_g_value|",
		"ProbeQueue::g_Enqueue(_g_new.clone(), _g_value)", "_g_new }")

	// Each benign variant is fully type-checked and only exercises
	// the planner. None changes or replaces the retained upstream files.
	refuse := func(before, after, why string) {
		t.Helper()
		changed := strings.Replace(queueRaw, before, after, 1)
		if changed == queueRaw {
			t.Fatal("refusal variant did not modify the intended ordinary Go expression")
		}
		p, x, ds := loadQueue(changed)
		if prepare(p, x, ds) != nil {
			t.Fatalf("a caller/producer must not inherit the old contract: %s", why)
		}
	}
	refuse("queue.Enqueue(value)\n\t}", "queue.Enqueue(value)\n\t\tqueue.Enqueue(value)\n\t}", "second range allocation")
	refuse("i < len(slice); i++", "i <= len(slice); i++", "counted destination bound")
	refuse("slice[index] = val\n\t\tindex++", "index++\n\t\tslice[index] = val", "store then increment")
	refuse("return newQ", "return q", "fresh vs original owner identity")
	refuse("if !ok {", "if ok {", "true- vs false-tuple branch")
	appended := queueRaw + "\nfunc (q *Queue[T]) AdditionalLen() int { return q.length }\n"
	pExtra, xExtra, dsExtra := loadQueue(appended)
	if prepare(pExtra, xExtra, dsExtra) != nil {
		t.Fatal("the all-producer plan silently ignored a genuine additional method")
	}

	// This independently authored typed variant is not the original. Even
	// with the same result type, an additional supplier must not silently
	// inherit the exact direct factory permission.
	other := strings.Replace(queueRaw, "list: list.New[T](),", "list: intermediate[T](),", 1) +
		"\nfunc intermediate[T any]() *list.List[T] { return list.New[T]() }\n"
	p, x, ds := loadQueue(other)
	if x.rustConstructor(p, ds["New"], "g_New_int", supplier) != "" {
		t.Fatal("a genuine but unplanned distinct constructor was accepted")
	}
	other = strings.Replace(queueRaw, "q.list.PushBack(value)\n\tq.length++", "q.length++\n\tq.list.PushBack(value)", 1)
	p, x, ds = loadQueue(other)
	if x.rustForwardThenCount(p, ds["Enqueue"], forward) != "" {
		t.Fatal("an earlier increment must not silently receive the later-increment sequence")
	}
	start := strings.Index(queueRaw, "func (q *Queue[T]) TryPeek")
	other = queueRaw[:start] + strings.Replace(queueRaw[start:], "return zero, false", "return zero, true", 1)
	p, x, ds = loadQueue(other)
	if x.rustTryReadPair(p, family, ds["TryPeek"], ds["Empty"]) != "" {
		t.Fatal("the changed branch outcome cannot retain the original tuple contract")
	}
	other = strings.Replace(queueRaw, "q.list.Remove(q.list.Front)", "q.list.PushBackNode(q.list.Front)", 1)
	p, x, ds = loadQueue(other)
	if x.rustTryTakePair(p, family, ds["TryDequeue"], ds["Empty"], take) != "" {
		t.Fatal("a different same-signature pointer method cannot inherit exact removal authority")
	}
	other = strings.Replace(queueRaw, "q.length = 0\n\tq.list = list.New[T]()", "q.list = list.New[T]()\n\tq.length = 0", 1)
	p, x, ds = loadQueue(other)
	if x.rustResetCounterThenFactory(p, ds["Clear"], supplier) != "" {
		t.Fatal("earlier replacement must not silently receive later-replacement semantics")
	}
	other = strings.Replace(queueRaw, "q.list.Front.Each(fn)", "q.list.Back.EachReverse(fn)", 1)
	p, x, ds = loadQueue(other)
	if x.rustDirectCallableForward(p, family, ds["Each"], walk) != "" {
		t.Fatal("a different same-signature traversal cannot inherit forward-call authority")
	}

}

// This validates the unchanged same-package Go root and its concrete
// original declaration bindings. It deliberately does not claim that
// either this root or the package was emitted, linked, or run.
func assertPinnedQueueExampleCalls(t *testing.T, p *Package, q *types.Named, producer map[string]*ast.FuncDecl) {
	t.Helper()
	if len(p.Files) != 2 {
		t.Fatal("the full original test file must remain in the package")
	}
	testFile := p.Files[1]
	var selected *ast.FuncDecl
	nativeExamples := 0
	docOnly := false
	for _, ex := range doc.Examples(testFile) {
		if ex.Output != "" || ex.EmptyOutput {
			nativeExamples++
		}
		if ex.Name == "Queue_Enqueue" && ex.Output == "" && !ex.EmptyOutput {
			docOnly = true
		}
		if ex.Name == "" && (strings.TrimSpace(ex.Output) != "1\n2" || ex.Unordered) {
			t.Fatal("the original root requires ordered one-then-two stdout")
		}
	}
	for _, d := range testFile.Decls {
		if f, ok := d.(*ast.FuncDecl); ok && f.Recv == nil && f.Name.Name == "Example" {
			selected = f
		}
	}
	if nativeExamples != 5 || !docOnly || selected == nil || selected.Body == nil || len(selected.Body.List) != 4 {
		t.Fatal("unexpected original Queue examples or selected root shape")
	}
	first := selected.Body.List[0]
	local, rhs := listAssign(first, token.DEFINE)
	ident, ok := ast.Unparen(local).(*ast.Ident)
	factory, good := ast.Unparen(rhs).(*ast.CallExpr)
	if !ok || !good || len(factory.Args) != 0 || factory.Ellipsis.IsValid() {
		t.Fatal("original Example must bind one ordinary local from its real generic constructor")
	}
	holder, known := p.Info.Defs[ident].(*types.Var)
	index, indexed := ast.Unparen(factory.Fun).(*ast.IndexExpr)
	if !known || !indexed || !types.Identical(holder.Type(), types.NewPointer(q)) {
		t.Fatal("original Example lost its exact Queue[int] pointer")
	}
	newName, simple := ast.Unparen(index.X).(*ast.Ident)
	if !simple || p.Info.Uses[newName] != p.Info.Defs[producer["New"].Name] {
		t.Fatal("Example.New is not the original provider")
	}
	inst, found := p.Info.Instances[newName]
	if !found || inst.TypeArgs.Len() != 1 || inst.TypeArgs.At(0) != types.Typ[types.Int] {
		t.Fatal("Example.New uses a different specialization")
	}
	methods := []string{"Enqueue", "Enqueue", "Each"}
	for i, want := range methods {
		line, ok := selected.Body.List[i+1].(*ast.ExprStmt)
		if !ok {
			t.Fatal("unexpected original non-call statement")
		}
		call, ok := ast.Unparen(line.X).(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
			t.Fatal("unexpected original call arity")
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || listIdent(p.Info, sel.X) != holder {
			t.Fatal("original methods must share the same concrete Queue pointer")
		}
		choice := p.Info.Selections[sel]
		if choice == nil || choice.Kind() != types.MethodVal || len(choice.Index()) != 1 ||
			!types.Identical(choice.Recv(), holder.Type()) {
			t.Fatal("unexpected promoted, value, or detached method")
		}
		fn, ok := choice.Obj().(*types.Func)
		if !ok || fn.Origin() != p.Info.Defs[producer[want].Name] {
			t.Fatal("call is not the correct original Queue method")
		}
		if i < 2 {
			value := p.Info.Types[call.Args[0]].Value
			if value == nil || value.Kind() != constant.Int {
				t.Fatal("ordinary original enqueue payload was not an integer constant")
			}
			n, ok := constant.Int64Val(value)
			if !ok || n != int64(i+1) {
				t.Fatal("unexpected original enqueue order")
			}
			continue
		}
		lit, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit)
		if !ok || len(lit.Body.List) != 1 {
			t.Fatal("expected actual direct no-capture stdout callback")
		}
		sig, ok := p.Info.TypeOf(lit).(*types.Signature)
		if !ok || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 0 ||
			sig.Params().At(0).Type() != types.Typ[types.Int] {
			t.Fatal("unexpected actual callback signature")
		}
		stmt, ok := lit.Body.List[0].(*ast.ExprStmt)
		if !ok {
			t.Fatal("unexpected actual callback body")
		}
		print, ok := ast.Unparen(stmt.X).(*ast.CallExpr)
		if !ok || len(print.Args) != 1 || print.Ellipsis.IsValid() ||
			listIdent(p.Info, print.Args[0]) != sig.Params().At(0) {
			t.Fatal("callback does not send its actual parameter to stdout")
		}
		selPrint, ok := ast.Unparen(print.Fun).(*ast.SelectorExpr)
		if !ok {
			t.Fatal("missing canonical fmt selector")
		}
		std, _ := p.Info.Uses[selPrint.Sel].(*types.Func)
		if !plainPrintlnIdentity(std) {
			t.Fatal("callback is not canonical fmt.Println")
		}
	}
}
