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
	"strings"
)

const sortFindFeature = "sort.Find"
const sortFindSource = "src/sort/search.go"
const sortFindSourceSHA256 = "78418580ae0329bd5e5b33e91223f62c42010a3d16c17f37ff953ac094611686"

func (c *Compiler) stockSortFindComparator(p *Package, call *ast.CallExpr) *ast.FuncLit {
	if !c.standardSortFind || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil
	}
	f := c.standardImportedFunc(p, call)
	if f == nil || f.Pkg().Path() != "sort" || f.Name() != "Find" || f.Pkg().Scope().Lookup("Find") != f {
		return nil
	}
	integer := types.Typ[types.Int]
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() ||
		sig.Params().Len() != 2 || sig.Results().Len() != 2 ||
		!types.Identical(sig.Params().At(0).Type(), integer) ||
		!types.Identical(p.Info.TypeOf(call.Args[0]), integer) ||
		!types.Identical(sig.Results().At(0).Type(), integer) ||
		!types.Identical(sig.Results().At(1).Type(), types.Typ[types.Bool]) {
		return nil
	}
	lit, _ := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	if lit == nil {
		return nil
	}
	fn, _ := p.Info.TypeOf(lit).(*types.Signature)
	if fn == nil || !types.Identical(fn, sig.Params().At(1).Type()) || fn.Recv() != nil ||
		fn.Variadic() || fn.Params().Len() != 1 || fn.Results().Len() != 1 ||
		!types.Identical(fn.Params().At(0).Type(), integer) ||
		!types.Identical(fn.Results().At(0).Type(), integer) ||
		fn.Params().At(0).Name() == "" || fn.Params().At(0).Name() == "_" ||
		fn.Results().At(0).Name() != "" || !ordinaryInlineSliceCallback(lit) {
		return nil
	}
	return lit
}

func (c *Compiler) collectSortFindCalls() {
	if !c.standardSortFind || c.pkgs["sort"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok {
					if lit := c.stockSortFindComparator(p, call); lit != nil {
						if c.sortFindCalls == nil {
							c.sortFindCalls = make(map[*ast.CallExpr]*ast.FuncLit)
						}
						c.sortFindCalls[call] = lit
					}
				}
				return true
			})
		}
	}
	if len(c.sortFindCalls) != 0 && !c.orderedSliceReadOrder {
		// The same graph protects the stock ordered slice callbacks.
		// An enclosing expression can reach a callback via a local helper.
		c.orderedSliceReadOrder = true
		c.collectOrderedSliceCallees()
	}
}

func (e Emitter) emitSortFindCall(call *ast.CallExpr, lit *ast.FuncLit) string {
	if e.genericName != "" || !e.c.orderedSliceReadOrder {
		e.reject(call, sortFindFeature+" requires an ordinary prechecked direct comparator call")
	}
	e.checkSiblingTrapOrder(call.Args, sortFindFeature+" arguments mix calls with potentially trapping operands")
	fn := e.p.Info.TypeOf(lit).(*types.Signature)
	index := fn.Params().At(0)
	if e.slots[index] {
		e.reject(lit, sortFindFeature+" requires a non-addressed inline comparator parameter")
	}
	e.checkSearchCaptures(lit)
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels = nil
	e.c.usesSortFind = true
	integer := types.Typ[types.Int]
	return "{ let _g_find_len: i64 = " + e.eval(call.Args[0], integer) +
		"; crate::go_sort_find::find(_g_find_len, |mut " + name(index.Name()) + ": i64| -> i64 {\n" +
		child.seq(lit.Body.List, integer) + terminalSwitchTail(lit.Body, true) + "}) }"
}

func (c *Compiler) stockSortSearchSourceStatus() (profileOK, sourceOK bool) {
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
		return false, false
	}
	input, err := os.ReadFile(filepath.Join(env["GOROOT"], sortFindSource))
	return true, err == nil && fmt.Sprintf("%x", sha256.Sum256(input)) == sortFindSourceSHA256
}

func (c *Compiler) requireStockSortSearchSource(feature, profile string) {
	profileOK, sourceOK := c.stockSortSearchSourceStatus()
	if !profileOK {
		fail(profile, feature+" requires pinned stock Go 1.26.3 linux/amd64 v1")
	}
	if !sourceOK {
		fail(profile, "toolchain source differs: "+sortFindSource)
	}
	c.emitGo1263Licenses()
}

func (c *Compiler) emitSortFind(top *strings.Builder) {
	if !c.usesSortFind {
		return
	}
	c.requireStockSortSearchSource(sortFindFeature, "sort-find-profile")
	c.files["go2rust-sort-find-profile.json"] = []byte(
		"{\"source\":\"" + sortFindSource + "\",\"sha256\":\"" + sortFindSourceSHA256 +
			"\",\"go_profile\":\"go1.26.3-linux-amd64-v1\"}\n")
	top.WriteString("mod go_sort_find;\n")
	c.files["src/go_sort_find.rs"] = []byte(sortFindRuntime)
}

const sortFindRuntime = `
// Adapted from Go 1.26.3 sort.Find (src/sort/search.go).
// Copyright 2009 The Go Authors. All rights reserved. See LICENSE-Go.
pub(crate) fn find(n: i64, mut compare: impl FnMut(i64) -> i64) -> (i64, bool) {
    let (mut left, mut right) = (0, n);
    while left < right {
        let mid = left + (right - left) / 2;
        if compare(mid) > 0 {
            left = mid + 1;
        } else {
            right = mid;
        }
    }
    // Go calls again at the insertion index, even after comparing that
    // index on the way down, and calls nothing at the past-end sentinel.
    (left, left < n && compare(left) == 0)
}
`
