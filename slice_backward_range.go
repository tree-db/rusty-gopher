package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
)

type sliceBackwardRange struct {
	call  *ast.CallExpr
	ident *ast.Ident
	slice *types.Slice
}

// Only a direct standard producer in the RHS of range is represented. This
// is not permission to export, store or call the returned iterator value.
func (c *Compiler) sliceBackwardRangeAt(p *Package, r *ast.RangeStmt) *sliceBackwardRange {
	if !c.standardOrderedSlices || (r.Key != nil && r.Tok != token.DEFINE) {
		return nil
	}
	id := c.exactImportedGeneric(p, r.X, "slices", "Backward")
	if id == nil {
		return nil
	}
	call := ast.Unparen(r.X).(*ast.CallExpr)
	st, ok := types.Unalias(p.Info.TypeOf(call.Args[0])).(*types.Slice)
	if !ok {
		return nil
	}
	elem := st.Elem()
	if !types.Identical(elem, types.Typ[types.Int]) && !types.Identical(elem, types.Typ[types.String]) {
		return nil
	}
	instance := p.Info.Instances[id]
	if instance.TypeArgs.Len() != 2 || !types.Identical(instance.TypeArgs.At(0), st) || !types.Identical(instance.TypeArgs.At(1), elem) {
		return nil
	}
	sig, ok := instance.Type.(*types.Signature)
	if !ok || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), st) {
		return nil
	}
	res, ok := types.Unalias(sig.Results().At(0).Type()).(*types.Named)
	if !ok || !types.Identical(p.Info.TypeOf(call), res) ||
		res.Obj().Pkg() == nil || res.Obj().Pkg().Path() != "iter" ||
		res.Obj().Name() != "Seq2" || res.TypeArgs().Len() != 2 ||
		!types.Identical(res.TypeArgs().At(0), types.Typ[types.Int]) ||
		!types.Identical(res.TypeArgs().At(1), elem) {
		return nil
	}
	return &sliceBackwardRange{call: call, ident: id, slice: st}
}

func (c *Compiler) collectSliceBackwardRanges() {
	c.sliceBackwardRanges = map[*ast.RangeStmt]*sliceBackwardRange{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if r, ok := n.(*ast.RangeStmt); ok {
					if plan := c.sliceBackwardRangeAt(p, r); plan != nil {
						c.sliceBackwardRanges[r] = plan
					}
				}
				return true
			})
		}
	}
	if len(c.sliceBackwardRanges) != 0 {
		c.verifySliceBackwardProfile()
	}
}

var sliceBackwardSources = [][2]string{
	{"src/slices/iter.go", "986cce7d58c65e6f87987544908ec138ae664c4bf5c8868d2177a425f6fa2bbc"},
	{"src/iter/iter.go", "ae73fb7933353c001ce3f85095ce248848a724e24490444918b467f725082019"},
}

func (c *Compiler) verifySliceBackwardProfile() {
	cmd := exec.Command("go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOROOT")
	cmd.Dir = c.root
	receipt, err := cmd.Output()
	env := map[string]string{}
	if err != nil || json.Unmarshal(receipt, &env) != nil || env["GOVERSION"] != "go1.26.3" ||
		env["GOOS"] != "linux" || env["GOARCH"] != "amd64" || env["GOROOT"] == "" {
		fail("slices-backward-profile", "slices.Backward direct range requires Go 1.26.3 linux/amd64")
	}
	sources := map[string]string{}
	for _, pair := range sliceBackwardSources {
		data, err := os.ReadFile(filepath.Join(env["GOROOT"], pair[0]))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != pair[1] {
			fail("slices-backward-profile", "toolchain source differs: "+pair[0])
		}
		sources[pair[0]] = pair[1]
	}
	b, err := json.MarshalIndent(struct {
		Version string            `json:"go_version"`
		Sources map[string]string `json:"go_source_sha256"`
	}{"go1.26.3", sources}, "", "  ")
	if err != nil {
		fail("slices-backward-profile", err.Error())
	}
	c.files["go2rust-slices-backward-profile.json"] = append(b, '\n')
}
