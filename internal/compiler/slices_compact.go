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

const slicesCompactFeature = "slices.Compact"
const slicesCompactSource = "src/slices/slices.go"
const slicesCompactSHA256 = "8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf"
const slicesCompactProfile = "go2rust-slices-compact-profile.json"

// Keep the existing shared Slice<i64> representation, including the
// identity of a nil slice and the backing storage of an offset window.
func (c *Compiler) stockSlicesCompactSeq(p *Package, call *ast.CallExpr) *types.Slice {
	return c.stockIntSliceEndomorphism(p, call, "Compact")
}

// Require the same unnamed []int carrier as argument and result. The typed
// call must be to the stock package-scope object, not a function value.
func (c *Compiler) stockIntSliceEndomorphism(p *Package, call *ast.CallExpr, name string) *types.Slice {
	if !c.standardOrderedSlices || c.pkgs["slices"] != nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return nil
	}
	id := standardExactSlices(p, call)
	if id == nil || id.Name != name {
		return nil
	}
	f := p.Info.Uses[id].(*types.Func)
	if f.Pkg().Scope().Lookup(name) != f {
		return nil
	}
	inst, ok := p.Info.Instances[id]
	if !ok || inst.TypeArgs.Len() != 2 {
		return nil
	}
	seq, _ := types.Unalias(inst.TypeArgs.At(0)).(*types.Slice)
	intType := types.Typ[types.Int]
	if seq == nil || !types.Identical(seq.Elem(), intType) || !types.Identical(inst.TypeArgs.At(1), intType) {
		return nil
	}
	arg := p.Info.TypeOf(call.Args[0])
	if arg == nil || !types.Identical(arg, seq) && !types.Identical(arg, types.Typ[types.UntypedNil]) {
		return nil
	}
	sig, _ := inst.Type.(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), seq) || !types.Identical(sig.Results().At(0).Type(), seq) {
		return nil
	}
	return seq
}

func (e Emitter) emitSlicesCompact(call *ast.CallExpr) string {
	seq := e.c.stockSlicesCompactSeq(e.p, call)
	if seq == nil || e.genericName != "" || !e.c.orderedSliceReadOrder || e.sliceType(seq, call) == nil {
		e.reject(call, slicesCompactFeature+" requires an ordinary exact []int direct call")
	}
	e.c.recordSlicesCompactProfile()
	// The function receives one evaluated owning header. It mutates
	// the live backing, never a detached copy of the slice elements.
	return "crate::go_slices::compact_adjacent_ints(" + e.eval(call.Args[0], seq) + ")"
}

func (c *Compiler) recordSlicesCompactProfile() {
	c.recordPinnedIntSlicesProfile(slicesCompactProfile, "slices-compact-profile")
}

// Both operations use this same pinned stock Go source and existing slice ABI.
func (c *Compiler) recordPinnedIntSlicesProfile(profile, diagnostic string) {
	if c.files[profile] != nil {
		return
	}
	cmd := exec.Command("go", "env", "-json", "GOVERSION", "GOROOT", "GOOS", "GOARCH", "GOAMD64", "GOEXPERIMENT", "GOFLAGS")
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	raw, err := cmd.Output()
	env := map[string]string{}
	if err != nil || json.Unmarshal(raw, &env) != nil || env["GOVERSION"] != "go1.26.3" ||
		env["GOOS"] != "linux" || env["GOARCH"] != "amd64" || env["GOAMD64"] != "v1" ||
		env["GOEXPERIMENT"] != "" || env["GOFLAGS"] != "" {
		fail(diagnostic, "requires pinned stock Go 1.26.3 linux/amd64 v1")
	}
	data, err := os.ReadFile(filepath.Join(env["GOROOT"], slicesCompactSource))
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != slicesCompactSHA256 {
		fail(diagnostic, "toolchain source differs: "+slicesCompactSource)
	}
	c.emitGo1263Licenses()
	c.files[profile] = []byte(
		"{\"source\":\"" + slicesCompactSource + "\",\"sha256\":\"" + slicesCompactSHA256 +
			"\",\"go_profile\":\"go1.26.3-linux-amd64-v1\"}\n")
}

const slicesCompactRuntime = `
// Adapted from Go 1.26.3 slices.Compact (src/slices/slices.go).
// Copyright 2021 The Go Authors. All rights reserved. See LICENSE-Go.
pub(crate) fn compact_adjacent_ints(slice: Slice<i64>) -> Slice<i64> {
    let n = slice.len() as usize;
    if n < 2 {
        return slice;
    }
    let mut kept = 1;
    for read in 1..n {
        let value = slice.get(read);
        if value != slice.get(kept - 1) {
            if kept != read {
                slice.set(kept, value);
            }
            kept += 1;
        }
    }
    if kept == n {
        return slice;
    }
    // Clear only the previously live tail and keep the backing store,
    // offset, capacity and nilness of the caller's slice header.
    for index in kept..n {
        slice.set(index, 0);
    }
    slice.view(None, Some(kept), None)
}
`
