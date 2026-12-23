//go:build rg_original_shared_scalar_rectangular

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
	"strings"
	"testing"
)

func TestPinnedOriginalRectangularUsesCorrelatedLiveRows(t *testing.T) {
	read := func(variable string, size int, digest string) string {
		t.Helper()
		raw, err := os.ReadFile(os.Getenv(variable))
		if err != nil || len(raw) != size || fmt.Sprintf("%x", sha256.Sum256(raw)) != digest {
			t.Fatal("expected the exact original Array2D source", variable, err)
		}
		return string(raw)
	}
	prod := read("GO2RUST_PINNED_ZYEDIDIA_ARRAY2D_GO", 5078,
		"4687cac7b04f213d34543027e0f0f7594aece1618569611bab9979f75236a1af")
	rect := read("GO2RUST_PINNED_ZYEDIDIA_ARRAY2D_RECTANGULAR_GO", 1531,
		"b128afe70ee4a1527fa584c0a771b1be9ea88c35da83e4376a74cbed11cf38fc")
	parse := func(test string) (*Compiler, *Package, *ast.FuncDecl) {
		t.Helper()
		fs := token.NewFileSet()
		mode := parser.ParseComments | parser.SkipObjectResolution
		production, err := parser.ParseFile(fs, "array2d.go", prod, mode)
		if err != nil {
			t.Fatal(err)
		}
		tests, err := parser.ParseFile(fs, "rectangular_test.go", test, mode)
		if err != nil {
			t.Fatal(err)
		}
		files := []*ast.File{production, tests}
		info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
			Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
			Instances: map[*ast.Ident]types.Instance{}, Implicits: map[ast.Node]types.Object{}}
		pkg, err := (&types.Config{Importer: importer.Default(), GoVersion: "go1.18"}).Check(
			"github.com/zyedidia/generic/array2d", fs, files, info)
		if err != nil {
			t.Fatal(err)
		}
		p := &Package{GoPackage: GoPackage{Name: pkg.Name(), ImportPath: pkg.Path()},
			Type: pkg, Info: info, Files: files}
		c := &Compiler{fs: fs, standardFmtErrors: true, pkgs: map[string]*Package{pkg.Path(): p}}
		for _, decl := range tests.Decls {
			if f, ok := decl.(*ast.FuncDecl); ok && f.Name.Name == "TestRectangularArray" {
				return c, p, f
			}
		}
		t.Fatal("missing the unchanged original rectangular root")
		return nil, nil, nil
	}
	c, p, f := parse(rect)
	domain := c.prepareClosedSubtestIntPairDomain(p, f)
	if domain == nil || fmt.Sprint(domain.pairs) != "[[4 2] [2 4] [1 3] [3 1]]" {
		t.Fatal("the real four dimension pairs must stay correlated in their original order")
	}
	// Distinct typed objects may legally share a source spelling across this
	// nested short declaration. Both operands belong to the outer array.
	row := types.NewVar(token.NoPos,nil,"pair",types.NewArray(types.Typ[types.Int],2))
	width := types.NewVar(token.NoPos,nil,"pair",types.Typ[types.Int])
	height := types.NewVar(token.NoPos,nil,"h",types.Typ[types.Int])
	if got := rectangularDimensionBindings(row,width,height); got != "let (g_pair, g_h) = (g_pair[0], g_pair[1]);\n" {
		t.Fatal("both dimensions must read the outer row before the inner names bind",got)
	}
	seed := prepareBoundedIntMatrixSeed(p, domain)
	if seed == nil || seed.owner.Name() != "rows" {
		t.Fatal("expected the original fresh rank-two live slice initializer")
	}
	rust := seed.rust()
	if strings.Contains(rust, "Vec") {
		t.Fatal("no host matrix substitution is permitted")
	}
	for _, marker := range []string{
		"Slice::<crate::go_slice::Slice<i64>>::make(g_h as usize, None)",
		"let _g_row_end = g_rows.len()", "for g_y in 0.._g_row_end",
		"Slice::<i64>::make(g_w as usize, None)", "g_rows.set(g_y as usize, _g_fresh_row)",
		"g_rows.get(g_y as usize).len()", "for g_x in 0.._g_cell_end",
		"let _g_destination = g_rows.get(g_y as usize)",
		"wrapping_mul(g_w)", "wrapping_add(g_x)", "_g_destination.set(_g_index as usize, _g_item)",
	} {
		at := strings.Index(rust, marker)
		if at < 0 {
			t.Fatalf("missing original live row operation %q", marker)
		}
		rust = rust[at+len(marker):]
	}
	wanted := map[*types.Func]bool{}
	for _, n := range []string{"New", "NewFilled", "OfJagged"} {
		wanted[p.Type.Scope().Lookup(n).(*types.Func)] = true
	}
	ast.Inspect(domain.child.Body, func(n ast.Node) bool {
		call, _ := n.(*ast.CallExpr)
		if call != nil {
			id := genericCallee(call.Fun)
			obj, _ := p.Info.Uses[id].(*types.Func)
			if obj != nil && wanted[obj.Origin()] {
				if !domain.observes(p, call) {
					t.Fatal("the actual generic call site lost its two immutable correlated dimensions")
				}
				delete(wanted, obj.Origin())
			}
		}
		return true
	})
	if len(wanted) != 0 {
		t.Fatal("expected the real New, OfJagged, and NewFilled call sites")
	}


	prepareChecker := func(c *Compiler, p *Package, root *ast.FuncDecl) *preparedRectangularSharedChecker {
		t.Helper()
		d := c.prepareClosedSubtestIntPairDomain(p, root)
		if d == nil {
			t.Fatal("expected the same immutable dimensions")
		}
		s := prepareBoundedIntMatrixSeed(p, d)
		if s == nil {
			t.Fatal("expected the same typed nested seed")
		}
		nt, err := types.Instantiate(nil, p.Type.Scope().Lookup("Array2D").Type(), []types.Type{types.Typ[types.Int]}, true)
		if err != nil {
			t.Fatal(err)
		}
		layout := checkedConcreteSharedScalarSliceValue(nt)
		e := Emitter{c: c, p: p}
		methods := e.prepareSharedValueSliceBodies(layout, "ProbePlane")
		ctors := e.prepareSharedValueSliceConstructors(layout, "ProbePlane")
		plain := ctors[p.Type.Scope().Lookup("New").(*types.Func)]
		filled := ctors[p.Type.Scope().Lookup("NewFilled").(*types.Func)]
		var jagged *preparedSharedValueJagged
		for _, raw := range p.Files[0].Decls {
			if f, ok := raw.(*ast.FuncDecl); ok && p.Info.Defs[f.Name] == p.Type.Scope().Lookup("OfJagged") {
				jagged = e.prepareSharedValueJagged(layout, f, "ProbePlane", ctors, methods)
			}
		}
		// Keep the producer role grounded in the originating typed body
		// map. The checker itself gets exact method objects, not names.
		byName := map[string]*types.Func{}
		for f, b := range methods {
			if b.code != "" {
				byName[f.Name.Name] = p.Info.Defs[f.Name].(*types.Func)
			}
		}
		roles := rectangularSharedRoles{row: byName["Row"], span: byName["RowSpan"], get: byName["Get"],
			stringer: byName["String"], copy: byName["Copy"], set: byName["Set"], fill: byName["Fill"]}
		proof := c.prepareRectangularSharedChecker(s, plain, filled, jagged, roles, methods)
		if proof != nil {
			rust := renderPreparedRectangularRoot(proof, root, plain, filled, jagged, roles, methods, "ProbePlane")
			kernel := &closedSharedValueUnitKernel{owner:p,layout:layout,symbol:"ProbePlane"}
			_, discovered := selectedRectangularRoles(p, root, layout, methods)
			if !discovered {
				t.Fatal("the selected root could not rediscover the actual concrete producer roles")
			}
			if rust == "" {
				t.Fatal("the original complete checker could not render its source body")
			}
			order := Emitter{c:c,p:p,test:true,testHandles:map[*types.Var]bool{proof.handle:true},rectangularOrder:proof}
			body := d.child.Body.List
			suffix := append([]ast.Stmt{body[0]},body[3:]...)
			if !order.preparedSharedSliceOrder(root.Body) {
				t.Fatal("the original finite outer subtest has no sibling order proof")
			}
			if !order.preparedSharedSliceOrder(&ast.BlockStmt{List:suffix}) {
				t.Fatal("the original child statements have no sibling order proof")
			}
			if !order.preparedSharedSliceOrder(proof.check.Body) {
				t.Fatal("the original local checker has no sibling order proof")
			}
			// The active kernel must rediscover origin roles from the
			// selected source, with no source-name based selection.
			selected := kernel.prepareRectangularTestRoot(c,root,ctors,
				map[*types.Func]*preparedSharedValueJagged{jagged.fn:jagged},methods)
			if selected==""||selected!=rust {
				t.Fatal("the selected kernel must bind the same complete ordered source rendering")
			}
			for _, fragment := range []string{
				"#[test]", "fn g_TestRectangularArray()", "crate::go_subtest::run(_g_case_name",
				"[[4i64,2i64],[2i64,4i64],[1i64,3i64],[3i64,1i64]]",
				rectangularDimensionBindings(d.row,d.width,d.height),
				"let g_rows = crate::go_slice::Slice::<crate::go_slice::Slice<i64>>::make(",
				"::ProbePlane::g_Row(", "::ProbePlane::g_RowSpan(", "::ProbePlane::g_Get(",
				"::ProbePlane::g_Set(", "::ProbePlane::g_Copy(", "::ProbePlane::g_Fill(",
				"::ProbePlane::g_String(", "crate::go_slice::append_print_ragged_ints(",
				"crate::go_slice::append_print_ints(", "g_check(_g_checked_owner)",
				"for mut g_x in 0.._g_range_end", "let mut g_want = _g_range.get(g_x as usize)",
				"let mut g_v = _g_range.get(g_x as usize)",
				"_g_child.set(true)", "assert!(!_g_failed",
			} {
				if !strings.Contains(rust, fragment) {
					t.Fatalf("prepared unchanged rectangular root omitted %q", fragment)
				}
			}
			if strings.Count(rust, "g_check(_g_checked_owner)") != 3 ||
				strings.Count(rust, "_g_deq_a.is_nil() == _g_deq_b.is_nil()") != 2 ||
				!strings.Contains(rust, "::"+jagged.symbol+"(") ||
				!strings.Contains(rust, "::"+plain.symbol+"(") ||
				!strings.Contains(rust, "::"+filled.symbol+"(") {
				t.Fatal("the actual emitted root must call all three independent owners and compare both live rows")
			}
		}
		return proof
	}
	checker := prepareChecker(c, p, f)
	if checker == nil || len(checker.equalities) != 2 || len(checker.diagnostics) != 2 ||
		len(checker.safeRows) != 7 || len(checker.reads) != 6 || len(checker.invocations) != 3 ||
		len(checker.testSelectors) != 6 || checker.jagged == nil ||
		checker.pairPrint == nil || checker.matrixPrint == nil {
		t.Fatal("the true original synchronous checker and independent live row reads must all bind")
	}

	emit := Emitter{p: p, test: true, testHandles: map[*types.Var]bool{checker.handle: true}}
	for sel := range checker.testSelectors {
		same := *sel
		if !checker.safeTestSelector(emit,sel) || checker.safeTestSelector(emit,&same) ||
			checker.safeTestSelector(Emitter{p:p},sel) {
			t.Fatal("only the exact selector on the active original test handle has the receiver ticket")
		}
	}
	if !strings.Contains(checker.localCheckerBinding(emit, checker.checkBind, "ActualArray", "original_checked_body();"),
		"|g_a: ActualArray|") {
		t.Fatal("the local captured check must keep the real value parameter")
	}
	for read := range checker.safeRows {
		if !checker.safeRowRead(emit, read) || checker.safeRowRead(Emitter{p: p}, read) {
			t.Fatal("an exact bounded row read is usable only in its real test scope")
		}
	}
	for call := range checker.invocations {
		if !strings.Contains(checker.localCheckerInvoke(emit, call, "actual_owner.clone()"),
			"g_check(_g_checked_owner)") {
			t.Fatal("the prepared borrowed helper must take each actual evaluated owner")
		}
	}
	for call := range checker.equalities {
		code := checker.rowEquality(call, "original_owned_row()", "original_expected_row()")
		if !strings.Contains(code, "let _g_deq_a = original_owned_row()") ||
			!strings.Contains(code, "let _g_deq_b = original_expected_row()") ||
			!strings.Contains(code, "_g_deq_a.is_nil() == _g_deq_b.is_nil()") ||
			!strings.Contains(code, "_g_deq_a.with_values(|a| _g_deq_b.with_values(|b| a == b))") {
			t.Fatal("row comparison must keep live slice identity and nil-versus-empty semantics")
		}
		copyCall := *call
		if checker.rowEquality(&copyCall, "a", "b") != "" {
			t.Fatal("another call-shaped AST cannot inherit the original argument order proof")
		}
	}
	if !strings.Contains(checker.sprint(checker.matrixPrint, "rows.clone()"),
		"crate::go_slice::append_print_ragged_ints(&mut _g_text, &_g_matrix)") ||
		!strings.Contains(checker.sprint(checker.pairPrint, "size"), "format!(\"[{} {}]\", _g_pair[0], _g_pair[1])") {
		t.Fatal("both original Sprint sites must display real matrix or pair values")
	}
	// Type-check a separate ordinary source variant only. Merely using
	// the same slice type and receiver does not prove the original
	// lexical row-index relation for an equality call.
	wrongRow := strings.Replace(rect, "reflect.DeepEqual(a.Row(y), rows[y])",
		"reflect.DeepEqual(a.Row(y), rows[0])", 1)
	if wrongRow == rect {
		t.Fatal("the separate typed row-read control did not differ")
	}
	rc, rp, rf := parse(wrongRow)
	if prepareChecker(rc, rp, rf) != nil {
		t.Fatal("a different row selector cannot reuse the range-owned row comparison")
	}

	// A separate typed, non-runnable shape control changes only the
	// intended row extent. It must not inherit the original initializer
	// ticket. The immutable donor is never modified or executed here.
	alternate := strings.Replace(rect, "rows[y] = make([]int, w)", "rows[y] = make([]int, h)", 1)
	if alternate == rect {
		t.Fatal("the authored operand control must differ")
	}
	changed, owner, shape := parse(alternate)
	otherDomain := changed.prepareClosedSubtestIntPairDomain(owner, shape)
	if otherDomain == nil || prepareBoundedIntMatrixSeed(owner, otherDomain) != nil ||
		prepareBoundedIntMatrixSeed(owner, domain) != nil {
		t.Fatal("the receiver-specific matrix initializer cannot use a different width field or proof")
	}
}
