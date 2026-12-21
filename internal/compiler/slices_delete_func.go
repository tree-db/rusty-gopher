package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
)

const slicesDeleteFuncFeature = "slices.DeleteFunc"
const slicesDeleteFuncSource = "src/slices/slices.go"
const slicesDeleteFuncSHA256 = "8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf"

// The first ordinary surface is stock DeleteFunc on an unnamed []int
// with a direct inline func(int) bool. Do not admit named slice layouts,
// function variables, deferred/asynchronous dispatch, or callback escapes.
func typedSlicesDeleteFunc(p *Package, call *ast.CallExpr) *types.Slice {
	id := standardExactSlices(p, call)
	if id == nil || id.Name != "DeleteFunc" || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil
	}
	f, _ := p.Info.ObjectOf(id).(*types.Func)
	if f == nil || f.Pkg().Scope().Lookup(id.Name) != f {
		return nil
	}
	inst, ok := p.Info.Instances[id]
	if !ok || inst.TypeArgs.Len() != 2 {
		return nil
	}
	seq, _ := types.Unalias(inst.TypeArgs.At(0)).(*types.Slice)
	integer := types.Typ[types.Int]
	if seq == nil || !types.Identical(seq.Elem(), integer) || !types.Identical(inst.TypeArgs.At(1), integer) ||
		!types.Identical(p.Info.TypeOf(call.Args[0]), seq) {
		return nil
	}
	sig, _ := inst.Type.(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), seq) || !types.Identical(sig.Results().At(0).Type(), seq) {
		return nil
	}
	lit, _ := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	if lit == nil {
		return nil
	}
	pred, _ := p.Info.TypeOf(lit).(*types.Signature)
	if pred == nil || !types.Identical(pred, sig.Params().At(1).Type()) || pred.Recv() != nil ||
		pred.Variadic() || pred.Params().Len() != 1 || pred.Results().Len() != 1 ||
		!types.Identical(pred.Params().At(0).Type(), integer) ||
		!types.Identical(pred.Results().At(0).Type(), types.Typ[types.Bool]) ||
		pred.Params().At(0).Name() == "" || pred.Params().At(0).Name() == "_" || pred.Results().At(0).Name() != "" {
		return nil
	}
	if !ordinaryInlineSliceCallback(lit) {
		return nil
	}
	return seq
}

func (c *Compiler) collectSlicesDeleteFunc() {
	if c.pkgs["slices"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok {
					if seq := typedSlicesDeleteFunc(p, call); seq != nil {
						if c.slicesDeleteFuncCalls == nil {
							c.slicesDeleteFuncCalls = make(map[*ast.CallExpr]*types.Slice)
						}
						c.slicesDeleteFuncCalls[call] = seq
					}
				}
				return true
			})
		}
	}
}

func (e Emitter) emitSlicesDeleteFunc(call *ast.CallExpr) string {
	seq := e.c.slicesDeleteFuncCalls[call]
	if seq == nil || e.genericName != "" {
		e.reject(call, slicesDeleteFuncFeature+" requires an ordinary exact []int and inline nonescaping func(int) bool")
	}
	// The predicate reuses the live-slice inline capture admission already
	// used by IndexFunc. Staging the header first preserves the eager call.
	pred := e.slicesPredicateValue(call.Args[1], seq.Elem(), call)
	e.c.usesSlicesDeleteFunc = true
	return "{ let _g_delete_slice = " + e.eval(call.Args[0], seq) +
		"; crate::go_slices::delete_func(_g_delete_slice, " + pred + ") }"
}

func (c *Compiler) recordSlicesDeleteFuncProfile() {
	cmd := exec.Command("go", "env", "-json", "GOROOT", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "GOEXPERIMENT", "GOFLAGS")
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	env := map[string]string{}
	raw, err := cmd.Output()
	if err != nil || json.Unmarshal(raw, &env) != nil || env["GOVERSION"] != "go1.26.3" ||
		env["GOOS"] != "linux" || env["GOARCH"] != "amd64" || env["GOAMD64"] != "v1" ||
		env["GOFLAGS"] != "" || env["GOEXPERIMENT"] != "" {
		fail("slices-delete-func-profile", "requires pinned stock Go 1.26.3 linux/amd64 v1")
	}
	data, err := os.ReadFile(filepath.Join(env["GOROOT"], slicesDeleteFuncSource))
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != slicesDeleteFuncSHA256 {
		fail("slices-delete-func-profile", "toolchain source differs: "+slicesDeleteFuncSource)
	}
	c.emitGo1263Licenses()
	c.files["go2rust-slices-delete-func-profile.json"] = []byte(
		"{\"source\":\"" + slicesDeleteFuncSource + "\",\"sha256\":\"" + slicesDeleteFuncSHA256 +
			"\",\"go_profile\":\"go1.26.3-linux-amd64-v1\"}\n")
}

const slicesDeleteFuncRuntime = `
// Adapted from Go 1.26.3 slices.DeleteFunc.
// Copyright 2023 The Go Authors. All rights reserved. See LICENSE-Go.
// A slice header is passed by value. Never keep a RefCell borrow across the
// callback. The initial search performs no writes, including on aliased data.
pub(crate) fn delete_func<T: Clone + Default>(
    s: Slice<T>, mut del: Option<impl FnMut(T) -> bool>,
) -> Slice<T> {
    let len = s.len() as usize;
    let Some(mut out) = (0..len).find(|&i| {
        let value = s.get(i);
        del.as_mut().expect("call of nil predicate")(value)
    }) else {
        return s;
    };
    for read in out + 1..len {
        // Observe the live backing, but write the value from before this call,
        // even if the callback edits that same position.
        let value = s.get(read);
        if !del.as_mut().expect("call of nil predicate")(value.clone()) {
            s.set(out, value);
            out += 1;
        }
    }
    for index in out..len {
        s.set(index, T::default());
    }
    s.view(None, Some(out), None)
}
`
