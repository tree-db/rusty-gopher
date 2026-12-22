package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const stockTestShuffleRandSHA = "a57f58bcc4baa4ac71fb09a6f2a8ce525f6f097d7b9c7ea61f206bcfd910aa39"

type stockTestShuffleSite struct {
	owner, qualifier *ast.Ident
}

type stockTestShufflePlan struct {
	imports map[*ast.ImportSpec]bool
	sites   map[*ast.ExprStmt]stockTestShuffleSite
}

// Admit an ordinary, synchronous exchange on one typed slice binding. The
// callback's only observations are the two indexed reads before either write.
func stockTestShuffleExchange(p *Package, f *ast.FuncDecl, stmt *ast.ExprStmt) stockTestShuffleSite {
	no := stockTestShuffleSite{}
	call, ok := ast.Unparen(stmt.X).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return no
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return no
	}
	qualifier, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return no
	}
	info := p.Info
	imp, _ := info.Uses[qualifier].(*types.PkgName)
	shuffle, _ := info.Uses[sel.Sel].(*types.Func)
	if imp == nil || shuffle == nil || imp.Imported().Path() != goLegacyRandPath ||
		shuffle.Pkg() != imp.Imported() || shuffle.Name() != "Shuffle" ||
		imp.Imported().Scope().Lookup("Shuffle") != shuffle {
		return no
	}
	sig := shuffle.Type().(*types.Signature)
	if sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() ||
		sig.Params().Len() != 2 || sig.Results().Len() != 0 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int]) {
		return no
	}
	length, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if !ok || len(length.Args) != 1 || length.Ellipsis.IsValid() {
		return no
	}
	lenName, ok := ast.Unparen(length.Fun).(*ast.Ident)
	if !ok || info.Uses[lenName] != types.Universe.Lookup("len") {
		return no
	}
	owner, ok := ast.Unparen(length.Args[0]).(*ast.Ident)
	if !ok {
		return no
	}
	target, _ := info.Uses[owner].(*types.Var)
	if target == nil || target.Pkg() != p.Type || target.Parent() == nil ||
		target.Parent() == p.Type.Scope() || target.Pos() < f.Body.Pos() ||
		target.Pos() >= stmt.Pos() {
		return no
	}
	slice, ok := types.Unalias(target.Type()).(*types.Slice)
	if !ok || (!types.Identical(slice.Elem(), types.Typ[types.String]) &&
		!types.Identical(slice.Elem(), types.Typ[types.Int])) {
		return no
	}
	callback, ok := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	if !ok || len(callback.Body.List) != 1 {
		return no
	}
	shape, _ := info.TypeOf(callback).(*types.Signature)
	if shape == nil || !types.Identical(shape, sig.Params().At(1).Type()) ||
		shape.Variadic() || shape.Params().Len() != 2 || shape.Results().Len() != 0 {
		return no
	}
	i, j := shape.Params().At(0), shape.Params().At(1)
	if i.Name() == "_" || j.Name() == "_" || !types.Identical(i.Type(), types.Typ[types.Int]) ||
		!types.Identical(j.Type(), types.Typ[types.Int]) {
		return no
	}
	swap, ok := callback.Body.List[0].(*ast.AssignStmt)
	if !ok || swap.Tok != token.ASSIGN || len(swap.Lhs) != 2 || len(swap.Rhs) != 2 {
		return no
	}
	access := func(x ast.Expr, index *types.Var) bool {
		element, ok := ast.Unparen(x).(*ast.IndexExpr)
		if !ok {
			return false
		}
		recv, _ := ast.Unparen(element.X).(*ast.Ident)
		at, _ := ast.Unparen(element.Index).(*ast.Ident)
		return info.Uses[recv] == target && info.Uses[at] == index
	}
	if !access(swap.Lhs[0], i) || !access(swap.Lhs[1], j) ||
		!access(swap.Rhs[0], j) || !access(swap.Rhs[1], i) {
		return no
	}
	return stockTestShuffleSite{owner: owner, qualifier: qualifier}
}

// The explicit heap test profile has authenticated target and source metadata.
// Reject every other use of the same process-global package in the retained
// graph rather than turning an all-purpose math/rand import on.
func (c *Compiler) planStockTestShuffle(p *Package, tests string, listed map[string]GoPackage) {
	if p == nil || !c.workspaceOff || len(c.pkgs) != 1 || tests != unitExamplesMode ||
		c.heapProfileName != heapMode || c.stdlibCallAudit != nil ||
		!c.standardLegacyRand || c.pkgs[goLegacyRandPath] != nil || os.Getenv("GODEBUG") != "" {
		return
	}
	testMain, ok := listed[p.ImportPath+".test"]
	if !ok || !stockShuffleTestMain(p, testMain) {
		return
	}
	c.stockTestShuffle = c.checkedStockTestShuffle(p)
}

func stockShuffleTestMain(p *Package, testMain GoPackage) bool {
	// cmd/go/internal/list moves the synthetic source to the content-
	// addressed Go build cache before it emits the selected -test row.
	return testMain.ImportPath == p.ImportPath+".test" && testMain.ForTest == "" &&
		testMain.Name == "main" && !testMain.DepOnly && testMain.Dir == p.Dir &&
		len(testMain.GoFiles) == 1 && filepath.IsAbs(testMain.GoFiles[0]) &&
		autoSeededStockShuffle(testMain.DefaultGODEBUG)
}

func autoSeededStockShuffle(defaults string) bool {
	for _, option := range strings.Split(defaults, ",") {
		if option == "randautoseed=0" {
			return false
		}
	}
	return true
}

func (c *Compiler) checkedStockTestShuffle(p *Package) *stockTestShufflePlan {
	plan := &stockTestShufflePlan{
		imports: map[*ast.ImportSpec]bool{},
		sites:   map[*ast.ExprStmt]stockTestShuffleSite{},
	}
	covered := map[*ast.Ident]bool{}
	bindings := map[*types.PkgName]bool{}
	for _, file := range p.Files {
		pos := c.fs.File(file.Pos())
		testFile := pos != nil && strings.HasSuffix(pos.Name(), "_test.go")
		for _, im := range file.Imports {
			path, _ := strconv.Unquote(im.Path.Value)
			if path != goLegacyRandPath {
				continue
			}
			obj := testImportObject(p, im)
			if !testFile || obj == nil || obj.Imported().Path() != path || obj.Name() == "_" || obj.Name() == "." {
				return nil
			}
			bindings[obj], plan.imports[im] = false, true
		}
		if !testFile {
			continue
		}
		for _, decl := range file.Decls {
			f, ok := decl.(*ast.FuncDecl)
			if !ok || f.Recv != nil || f.Body == nil || !looksLikeGoTest(f.Name.Name, "Test") ||
				!testingParam(p, f, "T") || !goTestSyntax(f, "T") {
				continue
			}
			for _, statement := range f.Body.List {
				stmt, ok := statement.(*ast.ExprStmt)
				if !ok {
					continue
				}
				if site := stockTestShuffleExchange(p, f, stmt); site.owner != nil {
					plan.sites[stmt], covered[site.qualifier] = site, true
					imp := p.Info.Uses[site.qualifier].(*types.PkgName)
					bindings[imp] = true
				}
			}
		}
	}
	if len(plan.sites) == 0 {
		return nil
	}
	for _, hasSite := range bindings {
		if !hasSite {
			return nil
		}
	}
	for _, file := range p.Files {
		clean := true
		ast.Inspect(file, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.GoStmt:
				clean = false
			case *ast.Ident:
				if use, ok := p.Info.Uses[x].(*types.PkgName); ok &&
					use.Imported().Path() == goLegacyRandPath && !covered[x] {
					clean = false
				}
			}
			return clean
		})
		if !clean {
			return nil
		}
	}
	return plan
}

func (e Emitter) emitStockTestShuffleStatement(stmt *ast.ExprStmt) string {
	p := e.c.stockTestShuffle
	if p == nil {
		return ""
	}
	site := p.sites[stmt]
	if site.owner == nil {
		return ""
	}
	if !e.test || e.example || len(e.testHandles) == 0 || e.slotVar(site.owner) != nil {
		e.reject(stmt, "stock Shuffle requires a selected test and an ordinary slice header")
	}
	e.c.usesSlice = true
	return "crate::go_test_shuffle::shuffle(&(" + e.eval(site.owner, e.p.Info.TypeOf(site.owner)) + "));\n"
}

func (c *Compiler) emitStockTestShuffle(top *strings.Builder) {
	if c.stockTestShuffle == nil {
		return
	}
	b, err := os.ReadFile(filepath.Join(c.heapGoRoot, "src", "math", "rand", "rand.go"))
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != stockTestShuffleRandSHA {
		fail("test-shuffle-profile", "requires pinned Go 1.26.3 math/rand/rand.go")
	}
	top.WriteString("#[cfg(test)] mod go_test_shuffle;\n")
	c.files["src/go_test_shuffle.rs"] = []byte(stockTestShuffleRuntime)
	receipt, err := json.MarshalIndent(struct {
		Profile    string `json:"append_profile"`
		Scope      string `json:"scope"`
		Randomness string `json:"randomness"`
		RandSHA    string `json:"go_math_rand_sha256"`
	}{c.heapProfileName, "stock global math/rand.Shuffle with an exact local int or string slice exchange in selected unit tests",
		"auto-seeded only; Linux OS entropy; legal permutations, not seeded or sequence parity", stockTestShuffleRandSHA}, "", "  ")
	if err != nil {
		fail("test-shuffle-profile", err.Error())
	}
	c.files["go2rust-stock-test-shuffle.json"] = append(receipt, '\n')
	c.emitGo1263Licenses()
}

const stockTestShuffleRuntime = nativeRandomGlobalPrefix + `    // Only the checked test shuffle may access this OS entropy sampler. Use
` + nativeRandomGlobalSuffix + `
#[cfg(not(all(target_os = "linux", target_arch = "x86_64")))]
compile_error!("stock test Shuffle requires Linux x86_64");

// Descending Fisher-Yates, as in Go 1.26.3 math/rand/rand.go. The bound is
// always positive, and both arguments to swap lie in the original length.
// The independent entropy source deliberately does not target a Go sequence.
fn swaps(n: i64, mut draw: impl FnMut(i64) -> i64, mut swap: impl FnMut(usize, usize)) {
    for i in (1..n).rev() {
        let j = draw(i + 1);
        debug_assert!((0..=i).contains(&j));
        swap(i as usize, j as usize);
    }
}

pub(crate) fn shuffle_with<T: Clone + Default>(
    s: &crate::go_slice::Slice<T>,
    draw: impl FnMut(i64) -> i64,
) {
    swaps(s.len(), draw, |i, j| {
        let lhs = s.get(i);
        let rhs = s.get(j);
        s.set(i, rhs);
        s.set(j, lhs);
    });
}

pub(crate) fn shuffle<T: Clone + Default>(s: &crate::go_slice::Slice<T>) {
    shuffle_with(s, global_intn);
}
`
