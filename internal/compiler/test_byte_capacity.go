package compiler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type testByteCapMode string

const (
	testByteCopiesLength testByteCapMode = "zero-copy-classified-length"
	testByteStackTemp    testByteCapMode = "nonescaping-temp32-or-heap"
	testByteHeapCopy     testByteCapMode = "escaping-rounded-heap-copy"
)

var testByteCapSources = map[string]string{
	"runtime/string.go":                     "ba5aca9b7febcacdbe0e49c308768d79e09da1b2ddd4184e973d9f0c33b95c75",
	"cmd/compile/internal/walk/convert.go":  "dff79da5df66cd29cb7352291d09a457b4a81e4575028fc4537a227f565156b5",
	"cmd/compile/internal/escape/escape.go": "024f78d137d468634fee98e8029e378f2567d2e1622d697ef06bf5e9daaccf20",
}

type testByteCapSite struct {
	call              *ast.CallExpr
	file              string
	line, first, last int
}

type testByteCapPosition struct {
	file string
	line int
}

type testByteCapFact struct {
	local, zero, conflicting, heap int
}

func (f testByteCapFact) capMode() testByteCapMode {
	if f.local != 1 || f.zero > 1 || f.conflicting != 0 || f.heap != 0 {
		return ""
	}
	if f.zero == 1 {
		return testByteCopiesLength
	}
	return testByteStackTemp
}

type testByteCapReport struct {
	File    string          `json:"file"`
	Line    int             `json:"line"`
	Column  int             `json:"column"`
	GoSHA   string          `json:"go_sha256"`
	CapRule testByteCapMode `json:"cap_rule"`
}

// The compiler's diagnostic at the operand identifies its checked
// conversion, not merely a string in its neighborhood. Keep the test body
// directly executed with no competing source positions or inline clones.
func (c *Compiler) testByteCapacitySites(primary *Package) []testByteCapSite {
	return c.testRangeByteCapacitySites(primary, false)
}

// Ordinary mode observes only direct arguments to a local function where
// reslicing inside the callee can reveal spare capacity without cap.
func (c *Compiler) testRangeByteCapacitySites(primary *Package, directArgument bool) []testByteCapSite {
	var sites []testByteCapSite
	all := map[testByteCapPosition]int{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.Dir != primary.Dir || p != primary && (directArgument || p.ForTest != primary.ImportPath) {
			continue
		}
		for _, f := range p.Files {
			file := c.fs.PositionFor(f.Pos(), false).Filename
			if !directArgument {
				c.countTestByteCapacityPositions(p, f, all)
			} else if c.parsedByteCapInputs[file] == nil {
				continue
			}
			if !strings.HasSuffix(file, "_test.go") {
				continue
			}
			for _, raw := range f.Decls {
				fn, ok := raw.(*ast.FuncDecl)
				if !ok || fn.Recv != nil || fn.Body == nil || !looksLikeGoTest(fn.Name.Name, "Test") ||
					!goTestSyntax(fn, "T") || !testingParam(p, fn, "T") {
					continue
				}
				obj := p.Info.Defs[fn.Name]
				referenced := false
				for _, use := range p.Info.Uses {
					if use == obj {
						referenced = true
					}
				}
				if referenced {
					continue
				}
				ranges := testByteCapacityRangeValues(p, fn.Body)
				parents := []ast.Node{f, fn}
				var decoderViews byteDecoderViewPass
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if n == nil {
						parents = parents[:len(parents)-1]
						return true
					}
					if _, nested := n.(*ast.FuncLit); nested {
						return false
					}
					ancestors := parents
					parents = append(parents, n)
					switch x := n.(type) {
					case *ast.CallExpr:
						if !dynamicStringBytes(p.Info, x) || !goBytes(p.Info.TypeOf(x)) || !testByteCapacityOperand(p, x.Args[0], ranges) {
							return true
						}
						// The native oracle is unnecessary if checked uses
						// already hide capacity, even for an escaping slice.
						if directArgument {
							fn, _ := directLocalTestByteArgument(p, x, ancestors)
							if fn == nil || fn.Signature().Params().Len() != 1 || c.byteCapacityHidden(p, x, ancestors, &decoderViews) {
								return true
							}
						}
						at := c.fs.PositionFor(x.Pos(), false)
						end := c.fs.PositionFor(x.End(), false)
						if at.Line != end.Line || at.Filename != file {
							c.bad(x.Pos(), "test-byte-capacity", "conversion requires one unambiguous physical source line")
						}
						sites = append(sites, testByteCapSite{x, file, at.Line, at.Column, end.Column})
					}
					return true
				})
			}
		}
	}
	// Ordinary mode checks positions alongside the separate helper sites.
	if !directArgument {
		c.checkTestByteCapacityPositions(sites, all)
	}
	return sites
}

// Use the same capacity proof before native fact collection and after
// emission. The callee may edit this copy without exposing spare capacity.
func (c *Compiler) ordinaryIndexedByteArgument(p *Package, value *ast.CallExpr, parents []ast.Node) bool {
	fn, pos := directLocalTestByteArgument(p, value, parents)
	return fn != nil && c.indexedByteFormal(p, fn, pos, true)
}

func directLocalTestByteArgument(p *Package, value *ast.CallExpr, parents []ast.Node) (*types.Func, int) {
	for len(parents) > 0 {
		if _, ok := parents[len(parents)-1].(*ast.ParenExpr); !ok {
			break
		}
		parents = parents[:len(parents)-1]
	}
	if len(parents) == 0 {
		return nil, -1
	}
	call, ok := parents[len(parents)-1].(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() {
		return nil, -1
	}
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	fn, _ := p.Info.Uses[id].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type {
		return nil, -1
	}
	sig := fn.Signature()
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != len(call.Args) {
		return nil, -1
	}
	for pos, arg := range call.Args {
		if ast.Unparen(arg) == value && types.Identical(sig.Params().At(pos).Type(), p.Info.TypeOf(value)) {
			return fn, pos
		}
	}
	return nil, -1
}

func (c *Compiler) countTestByteCapacityPositions(p *Package, f *ast.File, counts map[testByteCapPosition]int) {
	for _, group := range f.Comments {
		for _, comment := range group.List {
			if strings.HasPrefix(comment.Text, "//line ") || strings.HasPrefix(comment.Text, "/*line ") {
				c.bad(comment.Pos(), "test-byte-capacity", "source position directives cannot certify compiler capacity facts")
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && dynamicStringBytes(p.Info, call) {
			at := c.fs.PositionFor(call.Pos(), false)
			end := c.fs.PositionFor(call.End(), false)
			for line := at.Line; line <= end.Line; line++ {
				counts[testByteCapPosition{at.Filename, line}]++
			}
		}
		return true
	})
}

func (c *Compiler) checkTestByteCapacityPositions(sites []testByteCapSite, counts map[testByteCapPosition]int) {
	for _, site := range sites {
		if counts[testByteCapPosition{site.file, site.line}] != 1 {
			c.bad(site.call.Pos(), "test-byte-capacity", "multiple conversions on one physical source line cannot share capacity facts")
		}
	}
}

// The nonescaping walk rule below is for the ordinary dynamic conversion,
// not constants, concatenations, inserted casts, or inlined producer calls.
func testByteCapacityRangeValues(p *Package, body *ast.BlockStmt) map[*types.Var]bool {
	out := map[*types.Var]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch a := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.RangeStmt:
			v, ok := a.Value.(*ast.Ident)
			if a.Tok != token.DEFINE || !ok {
				break
			}
			if _, ok := p.Info.TypeOf(a.X).Underlying().(*types.Slice); !ok {
				break
			}
			if obj, ok := p.Info.Defs[v].(*types.Var); ok {
				out[obj] = true
			}
		}
		return true
	})
	mark := func(x ast.Expr) {
		if x == nil {
			return
		}
		for {
			switch a := ast.Unparen(x).(type) {
			case *ast.SelectorExpr:
				x = a.X
			case *ast.IndexExpr:
				x = a.X
			default:
				if id, ok := ast.Unparen(x).(*ast.Ident); ok {
					if v, ok := p.Info.Uses[id].(*types.Var); ok {
						delete(out, v)
					}
				}
				return
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch a := n.(type) {
		case *ast.AssignStmt:
			for _, x := range a.Lhs {
				mark(x)
			}
		case *ast.RangeStmt:
			if a.Tok == token.ASSIGN {
				mark(a.Key)
				mark(a.Value)
			}
		case *ast.IncDecStmt:
			mark(a.X)
		case *ast.UnaryExpr:
			if a.Op == token.AND {
				mark(a.X)
			}
		case *ast.SelectorExpr:
			if sel := p.Info.Selections[a]; sel != nil && sel.Kind() == types.MethodVal {
				sig := sel.Obj().(*types.Func).Type().(*types.Signature)
				if _, ok := types.Unalias(sig.Recv().Type()).(*types.Pointer); ok {
					mark(a.X)
				}
			}
		}
		return true
	})
	return out
}

func testByteCapacityOperand(p *Package, x ast.Expr, ranges map[*types.Var]bool) bool {
	switch a := ast.Unparen(x).(type) {
	case *ast.Ident:
		v, ok := p.Info.ObjectOf(a).(*types.Var)
		return ok && ranges[v]
	case *ast.SelectorExpr:
		sel := p.Info.Selections[a]
		if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 {
			return false
		}
		id, ok := ast.Unparen(a.X).(*ast.Ident)
		if !ok {
			return false
		}
		v, ok := p.Info.ObjectOf(id).(*types.Var)
		return ok && ranges[v]
	}
	return false
}

var nativeByteCapLine = regexp.MustCompile(`^(.+\.go):([0-9]+):([0-9]+): (.*)$`)

func parseTestByteCapacityFacts(root string, output []byte, sites []testByteCapSite) map[*ast.CallExpr]testByteCapFact {
	index := make(map[testByteCapPosition]testByteCapSite, len(sites))
	facts := make(map[*ast.CallExpr]testByteCapFact, len(sites))
	for _, site := range sites {
		index[testByteCapPosition{site.file, site.line}] = site
	}
	for _, line := range bytes.Split(output, []byte{'\n'}) {
		m := nativeByteCapLine.FindStringSubmatch(string(line))
		if m == nil {
			continue
		}
		raw := m[1]
		if !filepath.IsAbs(raw) {
			raw = filepath.Join(root, raw)
		}
		row, err1 := strconv.Atoi(m[2])
		col, err2 := strconv.Atoi(m[3])
		if err1 != nil || err2 != nil {
			continue
		}
		site, ok := index[testByteCapPosition{filepath.Clean(raw), row}]
		if !ok || col < site.first || col >= site.last {
			continue
		}
		msg := m[4]
		fact := facts[site.call]
		switch {
		case msg == "zero-copy string->[]byte conversion":
			fact.zero++
		case strings.HasPrefix(msg, "([]byte)(") || strings.HasPrefix(msg, "([]uint8)("):
			if strings.HasSuffix(msg, " does not escape") {
				fact.local++
			} else if strings.HasSuffix(msg, " escapes to heap") {
				fact.heap++
			}
		case strings.HasPrefix(msg, "inlining call to "):
			fact.conflicting++
		}
		facts[site.call] = fact
	}
	return facts
}

// Preserve absence of go.sum separately from an empty, present file.
func readTestByteCapInput(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err == nil {
		if data == nil {
			data = []byte{}
		}
		return data, nil
	}
	if filepath.Base(path) == "go.sum" && os.IsNotExist(err) {
		return nil, nil
	}
	return nil, err
}

func (c *Compiler) testByteCapInputPaths() []string {
	files := make([]string, 0, len(c.parsedByteCapInputs))
	for file := range c.parsedByteCapInputs {
		files = append(files, file)
	}
	sort.Strings(files)
	return files
}

func (c *Compiler) checkTestCapSourceSnapshot() {
	for _, file := range c.testByteCapInputPaths() {
		current, err := readTestByteCapInput(file)
		saved := c.parsedByteCapInputs[file]
		if err != nil || (current == nil) != (saved == nil) || !bytes.Equal(current, saved) {
			rel, _ := filepath.Rel(c.root, file)
			fail("test-byte-capacity", "Go source graph changed during native fact pass: "+filepath.ToSlash(rel))
		}
	}
}

// Give the native compiler only the module metadata and Go files captured
// for the parser. A fresh tree pins directory membership as well as bytes.
func (c *Compiler) prepareTestByteCapCommand(ctx context.Context, stage, selector, gcflag string) (*exec.Cmd, error) {
	dir := filepath.Join(stage, "module")
	for _, file := range c.testByteCapInputPaths() {
		rel, err := filepath.Rel(c.root, file)
		if err != nil || !filepath.IsLocal(rel) || rel == "." {
			return nil, fmt.Errorf("capacity input is outside the selected module")
		}
		raw := c.parsedByteCapInputs[file]
		if raw == nil {
			continue // Missing optional go.sum.
		}
		dst := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
			return nil, err
		}
		if err := os.WriteFile(dst, raw, 0600); err != nil {
			return nil, err
		}
	}
	cmd := exec.CommandContext(ctx, "go", "test", "-c", "-p=1", "-vet=off", "-buildvcs=false", "-mod=readonly", "-o", filepath.Join(stage, "unused.test"), heapBuildFlag, gcflag, selector)
	cmd.Dir = dir
	flags := ""
	if c.heapProfileName == heapPureGoMode {
		flags = "-tags=purego"
	}
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOFLAGS="+flags, "CGO_ENABLED=0", "GOPROXY=off", "GONOPROXY=none", "GOPRIVATE=")
	return cmd, nil
}

func (c *Compiler) testByteCapNativeSites(dir string, sites []testByteCapSite) []testByteCapSite {
	native := append([]testByteCapSite(nil), sites...)
	for i := range native {
		rel, _ := filepath.Rel(c.root, native[i].file)
		native[i].file = filepath.Join(dir, rel)
	}
	return native
}

func checkNativeByteCapacitySources(goRoot string) {
	for _, path := range []string{"runtime/string.go", "cmd/compile/internal/walk/convert.go", "cmd/compile/internal/escape/escape.go"} {
		data, err := os.ReadFile(filepath.Join(goRoot, "src", path))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != testByteCapSources[path] {
			fail("test-byte-capacity", "toolchain capacity source differs: "+path)
		}
	}
}

func (c *Compiler) checkOrdinaryByteCapacityEnvironment() {
	cmd := exec.Command(filepath.Join(c.heapGoRoot, "bin", "go"), "env", "CGO_ENABLED")
	cmd.Dir = c.root
	raw, err := cmd.Output()
	if err != nil || strings.TrimSpace(string(raw)) != "0" || os.Getenv("GOCOMPILEDEBUG") != "" {
		fail("test-byte-capacity", "ordinary capacity facts require CGO_ENABLED=0 and an unmodified compiler environment")
	}
}

func (c *Compiler) collectTestByteCapacity(selector string) {
	if c.heapClasses == "" {
		fail("test-byte-capacity", "requires the pinned heap profile")
	}
	targetDir, err := filepath.EvalSymlinks(filepath.Join(c.root, selector))
	if err != nil {
		fail("test-byte-capacity", err.Error())
	}
	var primary *Package
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p.Dir == targetDir && p.ForTest == "" && !p.DepOnly {
			primary = p
		}
	}
	if primary == nil || primary.Module == nil || primary.Module.Dir != c.root || !primary.Module.Main {
		fail("test-byte-capacity", "requires an explicitly selected local module package")
	}
	// Do not silently change Go's dependency selection to get diagnostics.
	if _, err := os.Stat(filepath.Join(c.root, "vendor", "modules.txt")); !os.IsNotExist(err) {
		fail("test-byte-capacity", "native capacity facts do not cover vendored package selection")
	}
	siteList := c.testByteCapacitySites(primary)
	if len(siteList) == 0 {
		fail("test-byte-capacity", "no direct typed test conversion sites could be certified")
	}
	envCmd := exec.Command("go", "env", "-json", "GOROOT", "CGO_ENABLED")
	envCmd.Dir = c.root
	out, err := envCmd.Output()
	if err != nil {
		fail("test-byte-capacity", err.Error())
	}
	env := map[string]string{}
	if json.Unmarshal(out, &env) != nil || env["CGO_ENABLED"] != "0" {
		fail("test-byte-capacity", "requires CGO_ENABLED=0 for the selected Go graph")
	}
	checkNativeByteCapacitySources(env["GOROOT"])
	dir, err := os.MkdirTemp("", "go2rust-byte-capacity-")
	if err != nil {
		fail("test-byte-capacity", err.Error())
	}
	defer os.RemoveAll(dir)
	// Match the original heap profile, with diagnostics on this package
	// only. Compiling the test binary never runs tests or initializers.
	c.checkTestCapSourceSnapshot()
	gcflag := "-gcflags=" + primary.ImportPath + "=-d=variablemakethreshold=0 -m=1"
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd, err := c.prepareTestByteCapCommand(ctx, dir, selector, gcflag)
	if err != nil {
		fail("test-byte-capacity", "could not stage parsed Go sources: "+err.Error())
	}
	raw, err := cmd.CombinedOutput()
	if err != nil {
		fail("test-byte-capacity", "could not compile pinned native facts: "+err.Error())
	}
	c.checkTestCapSourceSnapshot()
	facts := parseTestByteCapacityFacts(cmd.Dir, raw, c.testByteCapNativeSites(cmd.Dir, siteList))
	var report []testByteCapReport
	c.testByteCapFacts = map[*ast.CallExpr]testByteCapMode{}
	for _, site := range siteList {
		mode := facts[site.call].capMode()
		if mode == "" {
			c.bad(site.call.Pos(), "test-byte-capacity", "requires one unambiguous native nonescaping conversion and at most one zero-copy fact")
		}
		c.testByteCapFacts[site.call] = mode
		rel, _ := filepath.Rel(c.root, site.file)
		report = append(report, testByteCapReport{filepath.ToSlash(rel), site.line, site.first, fmt.Sprintf("%x", sha256.Sum256(c.parsedByteCapInputs[site.file])), mode})
	}
	c.reportLocalTestByteCapacity(gcflag, report)
}

func (c *Compiler) reportLocalTestByteCapacity(gcflag string, report []testByteCapReport) {
	ledger, err := json.MarshalIndent(struct {
		Profile      string              `json:"profile"`
		CompilerFlag string              `json:"diagnostic_flag"`
		Sources      map[string]string   `json:"go_capacity_source_sha256"`
		Sites        []testByteCapReport `json:"sites"`
	}{c.heapProfileName, gcflag, testByteCapSources, report}, "", "  ")
	if err != nil {
		fail("test-byte-capacity", err.Error())
	}
	c.files["go2rust-test-byte-capacity.json"] = append(ledger, '\n')
}

// Admit only separately compiled helpers taking a direct string parameter.
// Inline clones can acquire a different escape result at their call site.
// A nonescaping temporary is for a fresh local, and the supported escaping
// path is a direct returned copy. No inference from an unbound use of cap.
func (c *Compiler) ordinaryTestByteCapacitySites(p *Package) ([]testByteCapSite, map[*ast.CallExpr]testByteCapMode) {
	var sites []testByteCapSite
	modes := map[*ast.CallExpr]testByteCapMode{}
	for _, f := range p.Files {
		file := c.fs.PositionFor(f.Pos(), false).Filename
		if strings.HasSuffix(file, "_test.go") || c.parsedByteCapInputs[file] == nil {
			continue
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || fn.Doc == nil || fn.Recv != nil || fn.Type.TypeParams != nil {
				continue
			}
			separate := false
			for _, comment := range fn.Doc.List {
				separate = separate || comment.Text == "//go:noinline"
			}
			if !separate {
				continue
			}
			obj, ok := p.Info.Defs[fn.Name].(*types.Func)
			if !ok {
				continue
			}
			sig := obj.Type().(*types.Signature)
			for _, stmt := range fn.Body.List {
				var value ast.Expr
				var mode testByteCapMode
				switch s := stmt.(type) {
				case *ast.AssignStmt:
					if s.Tok == token.DEFINE && len(s.Lhs) == 1 && len(s.Rhs) == 1 {
						value, mode = s.Rhs[0], testByteStackTemp
					}
				case *ast.ReturnStmt:
					if len(fn.Body.List) == 1 && len(s.Results) == 1 {
						value, mode = s.Results[0], testByteHeapCopy
					}
				}
				call, ok := ast.Unparen(value).(*ast.CallExpr)
				if !ok || !dynamicStringBytes(p.Info, call) || !goBytes(p.Info.TypeOf(call)) {
					continue
				}
				input, ok := ast.Unparen(call.Args[0]).(*ast.Ident)
				if !ok || !types.Identical(p.Info.TypeOf(input), types.Typ[types.String]) {
					continue
				}
				param := p.Info.Uses[input]
				directParam := false
				for i := 0; i < sig.Params().Len(); i++ {
					directParam = directParam || sig.Params().At(i) == param
				}
				if !directParam {
					continue
				}
				uses := 0
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok && p.Info.Uses[id] == param {
						uses++
					}
					return true
				})
				at := c.fs.PositionFor(call.Pos(), false)
				end := c.fs.PositionFor(call.End(), false)
				if uses == 1 && at.Line == end.Line {
					sites = append(sites, testByteCapSite{call, file, at.Line, at.Column, end.Column})
					modes[call] = mode
				}
			}
		}
	}
	if len(sites) == 0 {
		return nil, nil
	}
	reachable, _ := c.explicitByteCapacityReachability()
	selected := sites[:0]
	for _, site := range sites {
		if reachable[site.call] {
			selected = append(selected, site)
		}
	}
	return selected, modes
}

func (c *Compiler) collectOrdinaryTestByteCapacity(selector string) {
	p := c.selectedLibrary
	if p == nil {
		return
	}
	sites, modes := c.ordinaryTestByteCapacitySites(p)
	sites = append(sites, c.testRangeByteCapacitySites(p, true)...)
	if len(sites) == 0 {
		return
	}
	for _, file := range []string{filepath.Join(c.root, "vendor", "modules.txt"), filepath.Join(p.Dir, "default.pgo")} {
		if _, err := os.Stat(file); !os.IsNotExist(err) {
			fail("test-byte-capacity", "ordinary capacity facts require a module without vendor metadata or a default PGO profile")
		}
	}
	if len(p.EmbedFiles)+len(p.SysoFiles) != 0 {
		fail("test-byte-capacity", "ordinary capacity facts require pure Go inputs")
	}
	physical := map[testByteCapPosition]int{}
	// The diagnostic flag below is scoped to p.ImportPath. No external
	// test package can contribute a fact for this ordinary selection.
	for _, f := range p.Files {
		c.countTestByteCapacityPositions(p, f, physical)
	}
	c.checkTestByteCapacityPositions(sites, physical)
	c.checkOrdinaryByteCapacityEnvironment()
	checkNativeByteCapacitySources(c.heapGoRoot)
	c.checkTestCapSourceSnapshot()
	dir, err := os.MkdirTemp("", "go2rust-byte-capacity-")
	if err != nil {
		fail("test-byte-capacity", err.Error())
	}
	defer os.RemoveAll(dir)
	gcflag := "-gcflags=" + p.ImportPath + "=-d=variablemakethreshold=0 -m=1"
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd, err := c.prepareTestByteCapCommand(ctx, dir, selector, gcflag)
	if err != nil {
		fail("test-byte-capacity", "could not stage parsed Go sources: "+err.Error())
	}
	cmd.Path = filepath.Join(c.heapGoRoot, "bin", "go")
	cmd.Env = append(cmd.Env, "GOENV=off", "GOROOT="+c.heapGoRoot, "GOOS=linux", "GOARCH=amd64",
		"GOAMD64=v1", "GOEXPERIMENT=", "GOCOMPILEDEBUG=", "GOSUMDB=off", "GOCACHEPROG=")
	raw, err := cmd.CombinedOutput()
	if err != nil {
		fail("test-byte-capacity", "could not compile pinned ordinary native facts: "+err.Error())
	}
	c.checkTestCapSourceSnapshot()
	facts := parseTestByteCapacityFacts(cmd.Dir, raw, c.testByteCapNativeSites(cmd.Dir, sites))
	c.testByteCapFacts = map[*ast.CallExpr]testByteCapMode{}
	report := make([]testByteCapReport, 0, len(sites))
	for _, site := range sites {
		mode := modes[site.call]
		fact := facts[site.call]
		if mode == "" {
			// Only the Test-root arguments appended above have no helper
			// mode. Require an exact unambiguous nonescaping native fact.
			mode = fact.capMode()
			if mode == "" {
				c.bad(site.call.Pos(), "test-byte-capacity", "requires one unambiguous nonescaping test argument conversion")
			}
		} else if mode != fact.capMode() && mode != stockTestByteHeapMode(fact) {
			c.bad(site.call.Pos(), "test-byte-capacity", "requires one unambiguous native temporary or direct escaping copy, without a zero-copy fact")
		}
		c.testByteCapFacts[site.call] = mode
		rel, _ := filepath.Rel(c.root, site.file)
		report = append(report, testByteCapReport{filepath.ToSlash(rel), site.line, site.first, fmt.Sprintf("%x", sha256.Sum256(c.parsedByteCapInputs[site.file])), mode})
	}
	c.reportLocalTestByteCapacity(gcflag, report)
}

const testByteCapacityRuntime = "\n#[cfg(test)]" + byteCapacityTempRuntime

const byteCapacityTempRuntime = `
impl Slice<u8> {
    pub(crate) fn from_go_test_tmp32(s: &crate::go_string::Str) -> Self {
        let raw=s.bytes();
        let n=raw.len();
        let cap=if n <= 32 {32} else {go_heap_cap(n,0,1,false)};
        let mut data=vec![0;cap];
        data[..n].copy_from_slice(raw);
        Self{store:Some(Rc::new(RefCell::new(data))),off:0,len:n,cap}
    }
}
`
