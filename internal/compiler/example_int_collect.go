package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const exampleIntCollectFeature = "slices.Collect of a closed finite integer yield loop in a selected Example"
const exampleIntCollectTrips = 4096

type exampleIntCollectPlan struct {
	producer, result  *ast.AssignStmt
	call              *ast.CallExpr
	selector          *ast.Ident
	start, stop, step int64
}

func checkedExampleIntCollectDefine(p *Package, stmt ast.Stmt) (*ast.AssignStmt, *types.Var, ast.Expr) {
	n, ok := stmt.(*ast.AssignStmt)
	if !ok || n.Tok != token.DEFINE || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return nil, nil, nil
	}
	id, ok := n.Lhs[0].(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil, nil, nil
	}
	v, ok := p.Info.Defs[id].(*types.Var)
	if !ok || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() {
		return nil, nil, nil
	}
	return n, v, ast.Unparen(n.Rhs[0])
}

func exampleIntCollectStep(p *Package, post ast.Stmt, i *types.Var) (int64, bool) {
	switch n := post.(type) {
	case *ast.IncDecStmt:
		return 1, n.Tok == token.INC && listIdent(p.Info, n.X) == i
	case *ast.AssignStmt:
		if n.Tok == token.ADD_ASSIGN && len(n.Lhs) == 1 && len(n.Rhs) == 1 && listIdent(p.Info, n.Lhs[0]) == i {
			return intYieldConstant(p, n.Rhs[0])
		}
	}
	return 0, false
}

// No callback materialization, captured values or evaluation during
// translation. The checked upper bound is exclusive and every step,
// including the final one on an exhausting run, must fit Go's int.
func exampleIntCollectLoop(p *Package, lit *ast.FuncLit) (start, stop, step int64, ok bool) {
	sig, has := p.Info.TypeOf(lit).(*types.Signature)
	if !has || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 0 ||
		!exactIntYieldCallback(sig.Params().At(0).Type(), types.Typ[types.Int]) || len(lit.Body.List) != 1 {
		return
	}
	loop, has := lit.Body.List[0].(*ast.ForStmt)
	if !has || len(loop.Body.List) != 1 {
		return
	}
	_, i, initial := checkedExampleIntCollectDefine(p, loop.Init)
	if i == nil || !types.Identical(i.Type(), types.Typ[types.Int]) ||
		listIdent(p.Info, singleCheckedYield(p, loop.Body.List[0], sig.Params().At(0))) != i {
		return
	}
	cond, has := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	if !has || cond.Op != token.LSS || listIdent(p.Info, cond.X) != i {
		return
	}
	start, startOK := intYieldConstant(p, initial)
	stop, stopOK := intYieldConstant(p, cond.Y)
	step, stepOK := exampleIntCollectStep(p, loop.Post, i)
	if !startOK || !stopOK || !stepOK || step <= 0 {
		return start, stop, step, false
	}
	if start < stop {
		distance := uint64(stop) - uint64(start)
		stride := uint64(step)
		trips := (distance-1)/stride + 1
		overshoot := stride - 1 - (distance-1)%stride
		if trips > exampleIntCollectTrips || overshoot > uint64(math.MaxInt64)-uint64(stop) {
			return start, stop, step, false
		}
	}
	return start, stop, step, true
}

// Require the entire local lifetime: define a finite producer, give it to
// the exact standard Collect once, and only observe the result through
// captured ordinary Example printing. Spare capacity and aliases are
// deliberately not exposed by this stock-default (not heap-profile) path.
func (c *Compiler) checkedExampleIntCollect(p *Package, d *ast.FuncDecl) *exampleIntCollectPlan {
	if !c.standardOrderedSlices || c.pkgs["slices"] != nil || c.pkgs["iter"] != nil || d == nil || d.Body == nil || len(d.Body.List) != 3 {
		return nil
	}
	producer, seq, expr := checkedExampleIntCollectDefine(p, d.Body.List[0])
	lit, ok := expr.(*ast.FuncLit)
	if seq == nil || !ok || !types.Identical(seq.Type(), p.Info.TypeOf(lit)) {
		return nil
	}
	start, stop, step, ok := exampleIntCollectLoop(p, lit)
	if !ok {
		return nil
	}
	result, dst, expr := checkedExampleIntCollectDefine(p, d.Body.List[1])
	call, ok := expr.(*ast.CallExpr)
	i := types.Typ[types.Int]
	desired := types.NewSlice(i)
	if dst == nil || !ok || !types.Identical(dst.Type(), desired) || !types.Identical(p.Info.TypeOf(call), desired) {
		return nil
	}
	selector := c.exactImportedGeneric(p, call, "slices", "Collect")
	if selector == nil || len(call.Args) != 1 || listIdent(p.Info, call.Args[0]) != seq {
		return nil
	}
	inst := p.Info.Instances[selector]
	sig, ok := inst.Type.(*types.Signature)
	if !ok || inst.TypeArgs.Len() != 1 || !types.Identical(inst.TypeArgs.At(0), i) || sig.Recv() != nil ||
		sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.AssignableTo(seq.Type(), sig.Params().At(0).Type()) || !types.Identical(sig.Results().At(0).Type(), desired) {
		return nil
	}
	iter, ok := types.Unalias(sig.Params().At(0).Type()).(*types.Named)
	if !ok || iter.Obj().Pkg() == nil || iter.Obj().Pkg().Path() != "iter" ||
		iter.Obj().Pkg().Scope().Lookup("Seq") != iter.Obj() || iter.TypeArgs().Len() != 1 ||
		!types.Identical(iter.TypeArgs().At(0), i) {
		return nil
	}
	printStmt, ok := d.Body.List[2].(*ast.ExprStmt)
	if !ok {
		return nil
	}
	print, ok := ast.Unparen(printStmt.X).(*ast.CallExpr)
	if !ok || len(print.Args) != 1 || print.Ellipsis.IsValid() || listIdent(p.Info, print.Args[0]) != dst ||
		!plainPrintlnIdentity(c.standardImportedFunc(p, print)) {
		return nil
	}
	return &exampleIntCollectPlan{
		producer: producer, result: result, call: call, selector: selector, start: start, stop: stop, step: step,
	}
}

func (c *Compiler) collectExampleIntCollect() {
	if !c.stdoutExampleSelection || !c.standardOrderedSlices {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest == "" {
			continue
		}
		for _, f := range p.Files {
			for _, raw := range f.Decls {
				d, ok := raw.(*ast.FuncDecl)
				if !ok {
					continue
				}
				fn, _ := p.Info.Defs[d.Name].(*types.Func)
				if _, selected := c.testExamples[fn]; !selected {
					continue
				}
				plan := c.checkedExampleIntCollect(p, d)
				if plan == nil {
					continue
				}
				if c.stdlibCallAudit != nil {
					c.bad(plan.call.Pos(), "unsupported", exampleIntCollectFeature+" has no complete stdlib-call catalog entry")
				}
				if c.exampleIntCollectBindings == nil {
					c.exampleIntCollectBindings = map[*ast.AssignStmt]*exampleIntCollectPlan{}
					c.exampleIntCollectCalls = map[*ast.CallExpr]*ast.Ident{}
				}
				c.exampleIntCollectBindings[plan.producer], c.exampleIntCollectBindings[plan.result] = plan, plan
				c.exampleIntCollectCalls[plan.call] = plan.selector
			}
		}
	}
	if len(c.exampleIntCollectCalls) != 0 {
		c.recordExampleIntCollectSources()
	}
}

func (e Emitter) emitExampleIntCollect(n *ast.AssignStmt) string {
	plan := e.c.exampleIntCollectBindings[n]
	if plan == nil || !e.example {
		return ""
	}
	if plan.producer == n {
		return "// Closed local Go yield callback is consumed by its checked slices.Collect.\n"
	}
	e.c.usesSlice = true
	// This private result has only a read-only captured print. Preserve
	// the nil result of zero yields; it cannot observe a capacity choice.
	return fmt.Sprintf("let mut %s = { let mut values = Vec::<i64>::new(); let mut i = %di64; "+
		"while i < %di64 { values.push(i); i += %di64; } "+
		"if values.is_empty() { crate::go_slice::Slice::<i64>::default() } "+
		"else { crate::go_slice::Slice::literal(values) } };\n", e.lhs(n.Lhs[0]), plan.start, plan.stop, plan.step)
}

// Check only option names using cmd/go's effective GOFLAGS token boundaries:
// ASCII whitespace or a single/double whole-field quote. Values are never
// opened or interpreted here. Malformed quoting cannot support stock proof.
func exampleIntCollectAllowsGOFLAGS(flags string) bool {
	for {
		flags = strings.TrimLeft(flags, " \t\n\r")
		if flags == "" {
			return true
		}
		var field string
		if quote := flags[0]; quote == '\'' || quote == '"' {
			end := strings.IndexByte(flags[1:], quote)
			if end < 0 {
				return false
			}
			field, flags = flags[1:end+1], flags[end+2:]
		} else {
			end := strings.IndexAny(flags, " \t\n\r")
			if end < 0 {
				end = len(flags)
			}
			field, flags = flags[:end], flags[end:]
		}
		name, _, _ := strings.Cut(field, "=")
		if name == "-overlay" || name == "--overlay" {
			return false
		}
	}
}

func (c *Compiler) recordExampleIntCollectSources() {
	c.recordExampleIntYieldSources("slices-example-collect-source", exampleIntCollectFeature,
		"go2rust-slices-example-collect.json", "")
}

func (c *Compiler) recordExampleIntYieldSources(profile, feature, receiptPath, heapRoot string) {
	// Use the selected Example's go-list directory and effective driver
	// environment, including inherited GOENV and the same workspace rule.
	cmd := exec.Command("go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOROOT", "GOFLAGS")
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	raw, err := cmd.Output()
	env := map[string]string{}
	if err != nil || json.Unmarshal(raw, &env) != nil || env["GOVERSION"] != "go1.26.3" ||
		env["GOOS"] != "linux" || env["GOARCH"] != "amd64" || env["GOROOT"] == "" {
		fail(profile, feature+" requires Go 1.26.3 linux/amd64")
	}
	if heapRoot != "" && env["GOROOT"] != heapRoot {
		fail(profile, feature+" requires the same pinned Go root as its append profile")
	}
	if flags, present := env["GOFLAGS"]; !present || !exampleIntCollectAllowsGOFLAGS(flags) {
		fail(profile, feature+" requires effective GOFLAGS without -overlay")
	}
	sources := map[string]string{}
	for _, pin := range sliceDirectRangeSources {
		raw, err := os.ReadFile(filepath.Join(env["GOROOT"], pin[0]))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != pin[1] {
			fail(profile, "toolchain source differs: "+pin[0])
		}
		sources[pin[0]] = pin[1]
	}
	receipt, err := json.MarshalIndent(struct {
		Version string            `json:"go_version"`
		Sources map[string]string `json:"go_source_sha256"`
	}{"go1.26.3", sources}, "", "  ")
	if err != nil {
		fail(profile, err.Error())
	}
	c.files[receiptPath] = append(receipt, '\n')
	c.emitGo1263Licenses()
}
