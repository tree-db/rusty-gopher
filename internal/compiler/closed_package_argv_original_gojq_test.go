//go:build gojq_original_argv_qualification

package compiler

import (
	"crypto/sha1"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// This checks the unchanged production argv and borrowed stream roles of
// one physical Go import. It does not select a Rust runtime, permit any
// import, check initialization or qualify the GoJQ command.
func TestClosedArgvOriginalGoJQRole(t *testing.T) {
	root := os.Getenv("RUSTY_GOPHER_EAGER_GOJQ_SOURCE")
	if root == "" {
		t.Fatal("requires the qualification lane's pinned original GoJQ checkout")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOENV", "off")
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOSUMDB", "off")
	t.Setenv("GOOS", "linux")
	t.Setenv("GOARCH", "amd64")
	t.Setenv("GOAMD64", "v1")
	t.Setenv("CGO_ENABLED", "0")
	t.Setenv("GOEXPERIMENT", "")
	verify := func() {
		t.Helper()
		for rev, want := range map[string]string{
			"HEAD":        "f4c2cfe4c7ef54436cc791250bc66cf33dc44c7b",
			"HEAD^{tree}": "3b476c5550aa956cbf63fcdca58a849c01fa45bb",
		} {
			raw, err := exec.Command("git", "--no-replace-objects", "-C", root, "rev-parse", rev).Output()
			if err != nil || strings.TrimSpace(string(raw)) != want {
				t.Fatalf("original GoJQ %s mismatch: %v", rev, err)
			}
		}
		raw, err := exec.Command("git", "--no-replace-objects", "-C", root, "status", "--porcelain=v1", "--untracked-files=normal").Output()
		if err != nil || len(raw) != 0 {
			t.Fatalf("GoJQ working source is not unchanged: %v", err)
		}
		for n, want := range map[string]string{
			"cli/cli.go":       "25d67b5651adf2ce83e062f2f75ba6c3751791f6",
			"cli/flags.go":     "1383c8b86cba833dde470a96c7fbe2cd8189f0f8",
			"cli/inputs.go":    "5cb9015069ab35de762228c480bade5ccddbd0de",
			"cli/run.go":       "242a4dea4047655877aebb06ff56f04ba03eef0d",
			"cmd/gojq/main.go": "0fded1d12da68b5bc87644013cd81ef731003a4e",
			"cli/encoder.go":   "e0556f9749c5f3813daead81a4eba1f0e1557808",
			"encoder.go":       "518904d71caf845816a6147957f3e2bb31040f1a",
			"preview.go":       "e082eb5619a493f42bf63bfb921a772c88c56178",
			"execute.go":       "344d8a3c574b6cad83261d62287a2b9a764df20c",
			"parser.go":        "5a0dfdc776f078f8eeeb7c48d4e565d70cca5b12",
		} {
			src, err := os.ReadFile(filepath.Join(root, n))
			if err != nil {
				t.Fatal(err)
			}
			blob := append([]byte(fmt.Sprintf("blob %d\x00", len(src))), src...)
			if fmt.Sprintf("%x", sha1.Sum(blob)) != want {
				t.Fatalf("GoJQ role source %s is not the pinned Git blob", n)
			}
		}
	}
	verify()
	version, err := exec.Command("go", "version").Output()
	if err != nil || strings.TrimSpace(string(version)) != "go version go1.26.3 linux/amd64" {
		t.Fatal("requires Go1.26.3 Linux/amd64")
	}
	c := load(root, "", "./cmd/gojq", "", "omit", false, nil, false, false, nil, nil, nil, nil)
	reportOriginalGoJQStockBigIntBindings(t, c, root)
	reportOriginalGoJQBigIntScratchConsumers(t, c, root)
	reportOriginalGoJQVMControl(t, c, root)
	reportOriginalGoJQFlagLabels(t, c, root)
	auditOriginalGoJQReadOnlyFlagMetadata(t, c, root)
	auditOriginalGoJQAddressableFlagsStorage(t, c, root)
	auditOriginalGoJQBoundedStringRepeats(t, c, root)
	auditOriginalGoJQCompareKeyAssertions(t, c, root)
	words := auditOriginalGoJQWordRecord(t, c, root)
	scratch := auditOriginalGoJQScratchWindow(t, c, root)
	auditOriginalGoJQCallPackets(t, c, words, scratch)
	auditOriginalGoJQOwnedBigIntFrontier(t, c, root)
	p := c.pkgs["github.com/itchyny/gojq/cli"]
	if p == nil || !c.stockProcessOS || c.pkgs["os"] != nil {
		t.Fatal("original command did not load with the exact selected cli dependency and stock os")
	}
	var bindingFile *ast.File
	var bindingSpec *ast.ImportSpec
	for _, file := range p.Files {
		physical := c.fs.File(file.Pos())
		if physical == nil || filepath.Clean(physical.Name()) != filepath.Join(root, "cli", "run.go") {
			continue
		}
		bindingFile = file
		for _, spec := range file.Imports {
			if binding := testImportObject(p, spec); binding != nil && binding.Imported().Path() == "os" {
				if bindingSpec != nil {
					t.Fatal("multiple physical os bindings in pinned cli.run.go")
				}
				bindingSpec = spec
			}
		}
	}
	if bindingSpec == nil {
		t.Fatal("the authenticated CLI launcher has no physical os import")
	}
	ready := c.collectBorrowedProcessArgv(p, bindingFile, bindingSpec)
	if ready == nil || len(ready.input.args) != 1 || len(ready.readyOther) != 1 ||
		ready.entry == nil || ready.entry.launcher != p || ready.entry.producer.Name() != "Run" ||
		!ready.entry.exclusiveInvocation(c) {
		t.Fatal("unchanged cli.Run did not prove exact entry-exclusive stock argv ownership")
	}
	var origin *ast.SelectorExpr
	for sel := range ready.input.args {
		origin = sel
	}
	want := map[string]bool{"run": true, "runInternal": true, "parseFlags": true}
	var first, second *types.Func
	for key := range ready.proof.approved {
		if key.index != 0 || key.fn.Pkg() != p.Type || !want[key.fn.Name()] {
			t.Fatalf("unexpected alias of the original argv backing: %s formal %d", key.fn.Name(), key.index)
		}
		switch key.fn.Name() {
		case "run":
			first = key.fn
		case "runInternal":
			second = key.fn
		}
		delete(want, key.fn.Name())
	}
	if len(want) != 0 {
		t.Fatalf("missing proved original argv formals: %v", want)
	}
	if c.planBorrowedProcessBinding(p, bindingFile, bindingSpec, nil) != nil {
		t.Fatal("borrowed stream roles alone sealed an unproven argv binding")
	}
	mixed := ready.binding
	if mixed == nil || len(mixed.binding.sites) != 4 || len(mixed.fields) != 3 ||
		mixed.binding.sites[origin] != processOSArgs {
		t.Fatal("the actual GoJQ run.go binding did not seal argv and all borrowed fields")
	}
	wantFields := map[borrowedProcessFileRole]string{
		borrowedProcessStdin: "inStream", borrowedProcessStdout: "outStream", borrowedProcessStderr: "errStream",
	}
	for _, field := range mixed.fields {
		if wantFields[field.role] != field.field.Name() {
			t.Fatalf("wrong original borrowed field: %s", field.field.Name())
		}
		delete(wantFields, field.role)
	}
	if len(wantFields) != 0 {
		t.Fatalf("unqualified original borrowed fields: %v", wantFields)
	}
	console := ready.checkedProcessConsole()
	if console == nil {
		t.Fatal("unchanged original graph has an unowned implicit console sink")
	}
	wantConsole := map[int]bool{576: true, 615: true, 685: true, 686: true, 705: true, 714: true, 727: true}
	for call, pkg := range console.printfs {
		at := c.fs.PositionFor(call.Pos(), false)
		if filepath.Clean(at.Filename) != filepath.Join(root, "parser.go") || !wantConsole[at.Line] ||
			pkg != c.pkgs["github.com/itchyny/gojq"] {
			t.Fatalf("unchanged original implicit stdout site has no native owner: %s", at)
		}
		delete(wantConsole, at.Line)
	}
	core := c.pkgs["github.com/itchyny/gojq"]
	var parserFormatImports int
	for _, file := range core.Files {
		if path := c.fs.PositionFor(file.Pos(), false).Filename; filepath.Clean(path) == filepath.Join(root, "parser.go") {
			for _, im := range file.Imports {
				if console.ownsFormatImport(core, file, im) {
					parserFormatImports++
				}
			}
		}
	}
	if parserFormatImports != 1 {
		t.Fatal("unaltered parser fmt binding must retain both scalar Sprintf helpers and all seven Printf calls")
	}
	if len(wantConsole) != 0 {
		t.Fatalf("unchanged original lacks an exact native stdout route for every parser Printf: %v", wantConsole)
	}
	var nstart int
	for _, pkg := range c.pkgs {
		for _, file := range pkg.Files {
			for _, spec := range file.Imports {
				if ready.entry.exactStartupSource(c, pkg, file, spec) {
					nstart++
					if pkg != ready.entry.root && (pkg != p || file != bindingFile || spec != bindingSpec) {
						t.Fatal("unrelated physical import admitted by the pending entry proof")
					}
				}
			}
		}
	}
	if nstart != 2 {
		t.Fatalf("source-only startup evidence must cover only the two exact entry and launcher imports, got %d", nstart)
	}
	native := c.planBorrowedProcessIO([]*borrowedProcessBindingPlan{mixed}, ready.readyOther)
	if native == nil || len(native.fields) != 3 || !native.hasOutput || !native.imports[bindingSpec] ||
		native.console == nil || len(native.console.printfs) != len(console.printfs) {
		t.Fatal("the native installer did not prepare the exact unchanged production stream roles")
	}
	for call, pkg := range console.printfs {
		if native.console.printfs[call] != pkg {
			t.Fatal("the native console installer lost an exact original output site")
		}
	}
	t.Log("ORIGINAL_GOJQ_BORROWED_CONSOLE=seven physical parser Printf calls through the native shared stdout owner; original arguments retained")
	// Inspect Rust expressions only at the actual original fields/calls.
	// The trial owns an in-memory source plan, not a runtime permission.
	trial := *c
	trial.processInput, trial.borrowedProcessIO = ready.input, native
	e := Emitter{c: &trial, p: p}
	nativeFiles := prepareNativeCommandFiles(p, ready)
	if nativeFiles == nil {
		t.Fatal("original CLI File owner failed its Open, shared Reader origin or close-guard preflight")
	}
	if nativeFiles.binding.spec == bindingSpec ||
		len(nativeFiles.binding.closes) != 2 || len(nativeFiles.origins.seed) != 2 ||
		len(nativeFiles.origins.alt) != 1 || len(nativeFiles.origins.reset) != 2 {
		t.Fatalf("original File owner changed: closes=%d seeds=%d lease-alternatives=%d resets=%d",
			len(nativeFiles.binding.closes), len(nativeFiles.origins.seed), len(nativeFiles.origins.alt), len(nativeFiles.origins.reset))
	}
	physicalInputs := filepath.Join(root, "cli", "inputs.go")
	var fileParents map[ast.Node]ast.Node
	for _, file := range p.Files {
		if filepath.Clean(c.fs.PositionFor(file.Pos(), false).Filename) == physicalInputs {
			fileParents = parentNodes(file)
		}
	}
	wantViews := map[int]string{18: "field", 23: "assertion"}
	stockFile := nativeFiles.binding.binding.Imported().Scope().Lookup("File")
	for view := range nativeFiles.binding.fileTypeViews {
		at := c.fs.PositionFor(view.Pos(), false)
		sel, _ := ast.Unparen(view.X).(*ast.SelectorExpr)
		kind := ""
		switch owner := fileParents[view].(type) {
		case *ast.Field:
			if owner.Type == view {
				kind = "field"
			}
		case *ast.TypeAssertExpr:
			if owner.Type == view {
				kind = "assertion"
			}
		}
		if filepath.Clean(at.Filename) != physicalInputs || kind == "" || wantViews[at.Line] != kind ||
			sel == nil || stockFile == nil || p.Info.Uses[sel.Sel] != stockFile {
			t.Fatalf("unexpected original typed File view at %s (%s)", at, kind)
		}
		delete(wantViews, at.Line)
	}
	if len(wantViews) != 0 {
		t.Fatalf("missing physical File field or assertion: %v", wantViews)
	}
	if at := c.fs.PositionFor(nativeFiles.binding.open.call.Pos(), false); filepath.Clean(at.Filename) != filepath.Join(root, "cli", "inputs.go") || at.Line != 189 {
		t.Fatal("file opener is not the exact authenticated source")
	}
	inherited, omitted := 0, 0
	for _, seed := range nativeFiles.origins.seed {
		switch seed {
		case inputInheritedLease:
			inherited++
		case 0:
			omitted++
		default:
			t.Fatalf("invalid seed role in unchanged original: %d", seed)
		}
	}
	if inherited != 1 || omitted != 1 ||
		nativeInputUse(p, nativeFiles.failedReturn.Results[0]) != nativeFiles.binding.open.err {
		t.Fatal("original native filename/stdio identity and tagged failure are not complete")
	}
	open := e.preparedNativeOpenDecl(nativeFiles, nativeFiles.opened)
	if strings.Count(open, "LiveInputFile::open_prepared_read_only(") != 1 ||
		strings.Count(open, "Reader::from_live_input(file)") != 1 ||
		strings.Count(open, "crate::go_error::new_os_path(err)") != 1 {
		t.Fatalf("native declaration must preserve one Open, one original handle, and one tagged error: %s", open)
	}
	if e.preparedNativeOpenedReader(nativeFiles, nativeFiles.binding.open.store.Rhs[0], nativeFiles.origins.file.Type()) == "" ||
		e.preparedNativeOpenDecl(nativeFiles, nativeFiles.binding.open.store) != "" {
		t.Fatal("native Open can publish only its single exact Reader use, not at another assignment")
	}
	reportOriginalGoJQDecoderRole(t, c, p, root, ready, nativeFiles)
	bridge := map[borrowedProcessFileRole]string{
		borrowedProcessStdin:  "crate::go_live_input_file::numbered_stdin()",
		borrowedProcessStdout: "crate::go_io::Writer::from_borrowed_output(crate::go_borrowed_process_output::stdout())",
		borrowedProcessStderr: "crate::go_io::Writer::from_borrowed_output(crate::go_borrowed_process_output::stderr())",
	}
	for sel, field := range native.fields {
		if got := e.eval(sel, field.field.Type()); got != bridge[field.role] {
			t.Fatalf("original %s requires %s, got %s", field.field.Name(), bridge[field.role], got)
		}
	}
	x, _ := ready.owner.argvContext(origin, true)
	suffix, ok := x.(*ast.SliceExpr)
	if !ok {
		t.Fatal("the input proof lost the actual argv suffix")
	}
	fragment := e.eval(suffix, p.Info.TypeOf(suffix))
	if strings.Count(fragment, "crate::go_process_input::args()") != 1 ||
		!strings.Contains(fragment, "_g_view_host.view(") || !strings.Contains(fragment, ", None, None)") {
		t.Fatalf("unexpected original argv emission: %s", fragment)
	}
	// The whole real launcher call must evaluate its receiver, including
	// the three field expressions, before taking the argv slice. This is
	// the ordinary method emitter on the pinned production AST.
	var launched []string
	ast.Inspect(ready.proof.functions[ready.entry.producer].decl.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			return true
		}
		method := p.Info.Selections[sel]
		if method != nil && method.Obj() == first {
			if !closedArgvPointerReceiver(method, first, first.Type().(*types.Signature)) {
				t.Fatal("the real launcher receiver is not the certified direct pointer method")
			}
			launched = append(launched, e.methodCall(call, sel, method))
		}
		return true
	})
	if len(launched) != 1 {
		t.Fatalf("the real GoJQ entry must emit exactly one pointer method invocation, got %d", len(launched))
	}
	at := -1
	for _, witness := range []string{
		"let _g_receiver = ",
		bridge[borrowedProcessStdin], bridge[borrowedProcessStdout], bridge[borrowedProcessStderr],
		"::" + name(first.Name()) + "(_g_receiver", fragment,
	} {
		where := strings.Index(launched[0], witness)
		if where <= at || strings.Count(launched[0], witness) != 1 {
			t.Fatalf("one receiver, its three fields in source order and then the argv argument required; %q in %s", witness, launched[0])
		}
		at = where
	}
	var delegated []string
	ast.Inspect(ready.proof.functions[first].decl.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			return true
		}
		m := p.Info.Selections[sel]
		if m != nil && m.Obj() == second {
			if !closedArgvPointerReceiver(m, second, second.Type().(*types.Signature)) {
				t.Fatal("original runInternal call is not the certified direct pointer method")
			}
			delegated = append(delegated, e.methodCall(call, sel, m))
		}
		return true
	})
	if len(delegated) != 1 || strings.Count(delegated[0], "let _g_receiver = ") != 1 ||
		strings.Count(delegated[0], "::"+name(second.Name())+"(_g_receiver") != 1 {
		t.Fatalf("original runInternal call did not emit one receiver and a direct invocation: %v", delegated)
	}
	if c.preparedProcessStartupImport(ready, p, bindingFile, bindingSpec) ||
		c.processInput != nil || c.terminalExit != nil || c.borrowedProcessIO != nil ||
		c.closedPackageInit != nil || c.usesReaderIO || c.usesWriterIO {
		t.Fatal("default source proof cannot install or grant a mixed process startup import")
	}
	verify()
	t.Log("unchanged cli.Run: four exact os sites in one physical binding. The argv suffix only uses len, ranges, indexed string values and spread into independently fresh rest through run, runInternal and parseFlags; the three process files initialize the original typed stream fields only at the single typed executable entry. Existing emitter used one argv read, a low-only slice a direct receiver invocation and the three native stream expressions at the certified original sites. Pending startup names only the original two physical imports, and the live phase is not enabled. This is not a generated Rust application or runtime proof.")
}

// Check the production control planners over verified original GoJQ syntax,
// not a second load or a translation of the complete VM. In particular
// these plans do not install its context, any, or arithmetic runtime.
func reportOriginalGoJQVMControl(t *testing.T, c *Compiler, root string) {
	t.Helper()
	p := c.pkgs["github.com/itchyny/gojq"]
	if p == nil {
		t.Fatal("missing selected original GoJQ library")
	}
	path := filepath.Join(root, "execute.go")
	var method *ast.FuncDecl
	for _, f := range p.Files {
		physical := c.fs.File(f.Pos())
		if physical == nil || filepath.Clean(physical.Name()) != path {
			continue
		}
		for _, decl := range f.Decls {
			fn, _ := decl.(*ast.FuncDecl)
			if fn == nil || fn.Recv == nil || fn.Name.Name != "Next" {
				continue
			}
			if method != nil {
				t.Fatal("multiple Next methods in original execute.go")
			}
			method = fn
		}
	}
	if method == nil || method.Body == nil || c.fs.PositionFor(method.Pos(), false).Line != 21 {
		t.Fatal("missing pinned original execute.go method")
	}
	fn, _ := p.Info.Defs[method.Name].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type {
		t.Fatal("the original Next declaration has no local typed method")
	}
	sig, _ := fn.Type().(*types.Signature)
	host, _ := p.Type.Scope().Lookup("env").(*types.TypeName)
	if sig == nil || sig.Recv() == nil || host == nil ||
		!types.Identical(sig.Recv().Type(), types.NewPointer(host.Type())) ||
		sig.Params().Len() != 0 || sig.Results().Len() != 2 ||
		!types.Identical(sig.Results().At(0).Type(), types.Universe.Lookup("any").Type()) ||
		!types.Identical(sig.Results().At(1).Type(), types.Typ[types.Bool]) {
		t.Fatal("the proved GoJQ method is not the original (*env).Next() (any, bool)")
	}

	live := planLiveReceiverDefer(p, method)
	if live == nil || live.at != 3 || method.Body.List[live.at] != live.stmt ||
		live.receiver != sig.Recv() || live.fields[0].Name() != "pc" || live.fields[1].Name() != "backtrack" ||
		!types.Identical(live.values[0], types.Typ[types.Int]) ||
		!types.Identical(live.values[1], types.Typ[types.Bool]) ||
		c.fs.PositionFor(live.stmt.Pos(), false).Line != 25 {
		t.Fatal("original cleanup did not prove the registered live integer/bool receiver stores")
	}
	initial, _ := method.Body.List[1].(*ast.AssignStmt)
	if initial == nil || initial.Tok != token.DEFINE || len(initial.Lhs) == 0 ||
		c.fs.PositionFor(initial.Pos(), false).Line != 23 {
		t.Fatal("missing original successful receiver read before cleanup registration")
	}
	local, _ := initial.Lhs[0].(*ast.Ident)
	deferred, _ := live.stores.Rhs[0].(*ast.Ident)
	if local == nil || deferred == nil || p.Info.Defs[local] == nil ||
		p.Info.Defs[local] != p.Info.Uses[deferred] {
		t.Fatal("original deferred pc must observe that same real mutable local")
	}

	// Use the same view of the typed suffix as emitLiveReceiverDefer.
	body := method.Body
	suffix := &ast.BlockStmt{Lbrace: body.Lbrace, List: body.List[live.at+1:], Rbrace: body.Rbrace}
	restart := planLexicalLoopRestart(p.Info, suffix)
	if restart == nil || restart.at != 0 || restart.first != suffix.List[0] ||
		restart.label.Name() != "loop" || c.fs.PositionFor(restart.first.Pos(), false).Line != 26 {
		t.Fatal("original restart did not bind the first typed suffix label")
	}
	loop, _ := restart.first.Stmt.(*ast.ForStmt)
	if loop == nil || loop.Init != nil || loop.Cond == nil || loop.Post == nil {
		t.Fatal("original restart target lost its ordinary conditional for/post")
	}
	wantJumps := map[int]bool{83: true, 105: true, 122: true, 142: true, 146: true, 179: true, 224: true, 230: true, 354: true}
	for site, emitted := range restart.jumps {
		at := c.fs.PositionFor(site.Pos(), false)
		if emitted || site.Tok != token.GOTO || filepath.Clean(at.Filename) != path ||
			!wantJumps[at.Line] || p.Info.Uses[site.Label] != restart.label {
			t.Fatalf("unexpected real GoJQ restart %s", at)
		}
		delete(wantJumps, at.Line)
	}
	if len(wantJumps) != 0 {
		t.Fatalf("missing original GoJQ restart sites: %v", wantJumps)
	}
	t.Log("original GoJQ (*env).Next: live receiver cleanup line 25, loop label line 26, all nine typed restart sites; no execution or whole-VM admission")
}

// Check the genuine per-iteration source dispatcher. This does not evaluate
// the original reflect operations or claim the CLI's Rust body compiles.
func reportOriginalGoJQFlagLabels(t *testing.T, c *Compiler, root string) {
	t.Helper()
	p := c.pkgs["github.com/itchyny/gojq/cli"]
	if p == nil {
		t.Fatal("missing actual GoJQ CLI")
	}
	var loop *ast.ForStmt
	path := filepath.Join(root, "cli", "flags.go")
	for _, f := range p.Files {
		physical := c.fs.File(f.Pos())
		if physical == nil || filepath.Clean(physical.Name()) != path {
			continue
		}
		for _, x := range f.Decls {
			fn, _ := x.(*ast.FuncDecl)
			if fn == nil || fn.Recv != nil || fn.Name.Name != "parseFlags" || fn.Body == nil {
				continue
			}
			obj, _ := p.Info.Defs[fn.Name].(*types.Func)
			if obj == nil || obj.Pkg() != p.Type || p.Type.Scope().Lookup("parseFlags") != obj {
				t.Fatal("missing actual typed private GoJQ parseFlags")
			}
			for _, stmt := range fn.Body.List {
				f, _ := stmt.(*ast.ForStmt)
				if f != nil && c.fs.PositionFor(f.Pos(), false).Line == 30 {
					if loop != nil {
						t.Fatal("ambiguous real flags loop")
					}
					loop = f
				}
			}
		}
	}
	if loop == nil || loop.Cond == nil || loop.Post == nil {
		t.Fatal("missing the original flags loop, condition or post")
	}
	e := Emitter{c: c, p: p}
	owner, functionBody := e.lexicalGotoOwner(loop.Body.List)
	if owner != loop.Body || functionBody {
		t.Fatal("the original dispatch must own the complete current lexical loop body")
	}
	plan := planLexicalGoto(owner, p.Info)
	if plan == nil || len(plan.prefix) != 3 || len(plan.regions) != 3 ||
		plan.regions[1].label.Name() != "S" || plan.regions[2].label.Name() != "L" {
		t.Fatal("original flags must share the prefix and the exact S and L regions")
	}
	for i, want := range []int{89, 137} {
		if got := c.fs.PositionFor(plan.regions[i+1].label.Pos(), false).Line; got != want {
			t.Fatalf("wrong original flags label: got line %d, want %d", got, want)
		}
	}
	wanted := map[int]int{78: 2, 155: 1}
	for branch, state := range plan.jumps {
		pos := c.fs.PositionFor(branch.Pos(), false)
		if filepath.Clean(pos.Filename) != path || branch.Tok != token.GOTO ||
			wanted[pos.Line] != state || p.Info.Uses[branch.Label] != plan.regions[state].label {
			t.Fatalf("unexpected original flags branch at %s", pos)
		}
		delete(wanted, pos.Line)
	}
	if len(wanted) != 0 {
		t.Fatalf("missing genuine flag-dispatch targets: %v", wanted)
	}
	t.Log("original GoJQ parseFlags: complete per-iteration owned block, actual line 78 to L and line 155 to S; no reflection or CLI runtime claim")
}
