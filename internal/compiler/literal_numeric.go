package compiler

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

const literalNumericFeature = "pinned constant numeric calls"
const literalNumericMaxInput = 16 << 10

type literalNumericPlan struct {
	value           string
	binary64, tuple bool
	errorText       string
}

// Match the loader's workspace policy for both metadata queries. A
// parent go.work must not switch the interpreter or its stock profile.
func (c *Compiler) literalNumericDriver(args ...string) *exec.Cmd {
	cmd := exec.Command("go", args...)
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	return cmd
}

// Query the exact already running executable, not a path that could be
// a different binary by the time the child opens it. Go's metadata reader
// does not execute the file. Pass the open Linux /proc/self/exe handle as
// descriptor 3 and use a fixed proc path that resolves inside the child.
func literalNumericBuildProfile(driver func(...string) *exec.Cmd) bool {
	self, err := os.Open("/proc/self/exe")
	if err != nil {
		return false
	}
	defer self.Close()
	const path = "/proc/self/fd/3"
	cmd := driver("version", "-m", path)
	cmd.ExtraFiles = []*os.File{self}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil || stderr.Len() != 0 {
		return false
	}
	lines := strings.Split(string(out), "\n")
	if lines[0] != path+": go1.26.3" {
		return false
	}
	build := map[string]string{}
	for _, l := range lines[1:] {
		setting, ok := strings.CutPrefix(l, "\tbuild\t")
		if !ok {
			continue
		}
		key, value, ok := strings.Cut(setting, "=")
		if _, duplicate := build[key]; !ok || key == "" || duplicate {
			return false
		}
		build[key] = value
	}
	return build["-compiler"] == "gc" && build["GOOS"] == "linux" && build["GOARCH"] == "amd64" &&
		build["GOAMD64"] == "v1" && build["GOEXPERIMENT"] == ""
}

// Target profile and compiler profile both matter: do not substitute
// host libm, another Go toolchain, or a different amd64 instruction profile.
// No metadata driver invocation compiles or executes the source package.
func (c *Compiler) literalNumericProfile() bool {
	return literalNumericProfileWithDriver(c.literalNumericDriver)
}

// A pinned loader may supply its own environment to both probes without
// changing the parent process or the ordinary module driver's policy.
func literalNumericProfileWithDriver(driver func(...string) *exec.Cmd) bool {
	if runtime.Version() != "go1.26.3" || runtime.GOOS != "linux" || runtime.GOARCH != "amd64" || strconv.IntSize != 64 {
		return false
	}
	cmd := driver("env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "GOEXPERIMENT", "GOFLAGS")
	out, err := cmd.Output()
	var target map[string]string
	if err != nil || json.Unmarshal(out, &target) != nil {
		return false
	}
	for k, expect := range map[string]string{
		"GOVERSION": "go1.26.3", "GOOS": "linux", "GOARCH": "amd64",
		"GOAMD64": "v1", "GOEXPERIMENT": "", "GOFLAGS": "",
	} {
		if got, present := target[k]; !present || got != expect {
			return false
		}
	}
	return literalNumericBuildProfile(driver)
}

func exactLiteralNumericalSignature(f *types.Func, path, name string, params []types.BasicKind, result types.BasicKind, tuple bool) bool {
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != path || f.Name() != name || f.Pkg().Scope().Lookup(name) != f {
		return false
	}
	s, ok := f.Type().(*types.Signature)
	if !ok || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() || s.Params().Len() != len(params) {
		return false
	}
	for i, k := range params {
		if !types.Identical(s.Params().At(i).Type(), types.Typ[k]) {
			return false
		}
	}
	n := 1
	if tuple {
		n++
	}
	return s.Results().Len() == n && types.Identical(s.Results().At(0).Type(), types.Typ[result]) &&
		(!tuple || goError(s.Results().At(1).Type()))
}

// No user code is executed by these folds. Arguments are typed Go
// compile-time constants; only authenticated standard-library functions
// from the exact compiler profile can provide the result.
func (e Emitter) inspectLiteralNumeric(call *ast.CallExpr, mathOnly bool) (literalNumericPlan, bool) {
	var out literalNumericPlan
	f := e.c.standardImportedFunc(e.p, call)
	if f == nil || f.Pkg() == nil || call.Ellipsis.IsValid() {
		return out, false
	}
	args := call.Args
	if mathOnly {
		if !e.c.standardLiteralMath || e.c.allowHostTrig || len(args) != 1 ||
			!exactLiteralNumericalSignature(f, "math", "Sin", []types.BasicKind{types.Float64}, types.Float64, false) {
			return out, false
		}
		v := e.p.Info.Types[args[0]].Value
		if v == nil || v.Kind() != constant.Int && v.Kind() != constant.Float {
			return out, false
		}
		x, _ := constant.Float64Val(v)
		if math.IsInf(x, 0) || math.IsNaN(x) {
			return out, false
		}
		out.value = fmt.Sprintf("f64::from_bits(0x%016xu64)", math.Float64bits(math.Sin(x)))
		out.binary64 = true
		return out, true
	}
	if !e.c.standardLiteralStrconv || f.Pkg().Path() != "strconv" || len(args) == 0 {
		return out, false
	}
	src := e.p.Info.Types[args[0]].Value
	if src == nil || src.Kind() != constant.String {
		return out, false
	}
	s := constant.StringVal(src)
	if len(s) > literalNumericMaxInput {
		return out, false
	}
	integer := func(i int) (int64, bool) {
		v := e.p.Info.Types[args[i]].Value
		if v == nil || v.Kind() != constant.Int {
			return 0, false
		}
		return constant.Int64Val(v)
	}
	var err error
	out.tuple = true
	switch f.Name() {
	case "ParseFloat":
		if len(args) != 2 || !exactLiteralNumericalSignature(f, "strconv", "ParseFloat", []types.BasicKind{types.String, types.Int}, types.Float64, true) {
			return literalNumericPlan{}, false
		}
		bits, ok := integer(1)
		if !ok || bits != 64 {
			return literalNumericPlan{}, false
		}
		var x float64
		x, err = strconv.ParseFloat(s, 64)
		out.value = fmt.Sprintf("f64::from_bits(0x%016xu64)", math.Float64bits(x))
		out.binary64 = true
	case "ParseInt", "ParseUint":
		result := types.Int64
		if f.Name() == "ParseUint" {
			result = types.Uint64
		}
		if len(args) != 3 || !exactLiteralNumericalSignature(f, "strconv", f.Name(), []types.BasicKind{types.String, types.Int, types.Int}, result, true) {
			return literalNumericPlan{}, false
		}
		base, a := integer(1)
		bits, b := integer(2)
		if !a || !b || base != 0 && (base < 2 || base > 36) || bits != 0 && bits != 8 && bits != 16 && bits != 32 && bits != 64 {
			return literalNumericPlan{}, false
		}
		if result == types.Uint64 {
			// The legacy exact runtime adapters and their inputs are
			// existing public behavior: do not capture their sites.
			if base == 10 && bits == 64 || base == 16 && bits == 16 {
				return literalNumericPlan{}, false
			}
			var x uint64
			x, err = strconv.ParseUint(s, int(base), int(bits))
			out.value = fmt.Sprintf("%du64", x)
		} else {
			var x int64
			x, err = strconv.ParseInt(s, int(base), int(bits))
			out.value = fmt.Sprintf("(%di64)", x)
		}
	case "Atoi":
		if len(args) != 1 || !exactLiteralNumericalSignature(f, "strconv", "Atoi", []types.BasicKind{types.String}, types.Int, true) {
			return literalNumericPlan{}, false
		}
		var x int
		x, err = strconv.Atoi(s)
		out.value = fmt.Sprintf("(%di64)", x)
	default:
		return literalNumericPlan{}, false
	}
	if err != nil {
		out.errorText = err.Error()
	}
	return out, true
}

// A materialized parser error is text-only, not a Go *strconv.NumError.
// Therefore exact declarations may discard the error or read its text
// only as a direct operand in already-validated native Println. A typed
// identity/method/unwrap/assertion, an escape, or even a rebinding is
// outside this pattern. Check real Uses rather than source spelling.
func (e Emitter) literalNumericErrorUse(body *ast.BlockStmt, id *ast.Ident) bool {
	if id.Name == "_" {
		return true
	}
	v, ok := e.p.Info.Defs[id].(*types.Var)
	if !ok || !goError(v.Type()) {
		return false
	}
	allowed := map[*ast.Ident]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		if _, no := n.(*ast.FuncLit); no {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok || e.c.errorPrints[call] == nil {
			return true
		}
		for _, a := range call.Args {
			if i, ok := ast.Unparen(a).(*ast.Ident); ok && e.p.Info.Uses[i] == v {
				allowed[i] = true
			}
		}
		return true
	})
	found := false
	for i, o := range e.p.Info.Uses {
		if o == v {
			if !allowed[i] {
				return false
			}
			found = true
		}
	}
	return found
}

func (c *Compiler) collectLiteralNumericCalls() {
	if !c.standardLiteralMath && !c.standardLiteralStrconv {
		return
	}
	plans := map[*ast.CallExpr]literalNumericPlan{}
	provedProfile := false
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p.ForTest != "" || c.testOnly[k] {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
				f, ok := d.(*ast.FuncDecl)
				if !ok || f.Recv != nil || f.Type.TypeParams != nil || f.Body == nil || f.Name.Name == "init" || p.externalInitDecls[f] {
					continue
				}
				ast.Inspect(f.Body, func(n ast.Node) bool {
					switch x := n.(type) {
					case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
						return false
					case *ast.AssignStmt:
						if x.Tok == token.DEFINE && len(x.Lhs) == 2 && len(x.Rhs) == 1 {
							call, ok := ast.Unparen(x.Rhs[0]).(*ast.CallExpr)
							id, err := x.Lhs[1].(*ast.Ident)
							if ok && err {
								if plan, yes := e.inspectLiteralNumeric(call, false); yes && e.literalNumericErrorUse(f.Body, id) {
									if id.Name == "_" {
										plan.errorText = ""
									}
									plans[call] = plan
								}
							}
						}
					case *ast.CallExpr:
						if plan, yes := e.inspectLiteralNumeric(x, true); yes {
							plans[x] = plan
						}
					}
					return true
				})
				if len(plans) != 0 && !provedProfile {
					provedProfile = c.literalNumericProfile()
					if !provedProfile {
						return // keep all legacy paths on other profiles
					}
				}
			}
		}
	}
	if provedProfile {
		c.literalNumericCalls = plans
	}
}

func (e Emitter) literalNumericCall(n *ast.CallExpr) string {
	p, ok := e.c.literalNumericCalls[n]
	if !ok || !e.production() || e.example || e.genericName != "" {
		return ""
	}
	if p.binary64 {
		e.markFloat()
	}
	if !p.tuple {
		return p.value
	}
	err := "<" + e.errorType() + ">::default()"
	if p.errorText != "" {
		err = e.newTextError("crate::go_string::Str::new(" + rustByteLiteral(p.errorText) + ")")
	}
	return "(" + p.value + ", " + err + ")"
}
