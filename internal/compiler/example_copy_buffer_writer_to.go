package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
)

const exampleCopyBufferWriterToFeature = "io.CopyBuffer (strings.Reader WriterTo with proved nonempty scratch to captured Example stdout)"

func exampleCopyBufferInt(info *types.Info, expr ast.Expr) (int64, bool) {
	v := info.Types[ast.Unparen(expr)].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(v)
}

// A normal scratch header is locally defined by a bounded make and never
// rebound or escaped. Exact full-slice length therefore remains nonzero when
// CopyBuffer performs Go's pre-dispatch check, including on repeated calls.
// Element observations do not expose or change that header.
func (e Emitter) planExampleCopyBufferScratch(body *ast.BlockStmt, parents map[ast.Node]ast.Node) map[*types.Var]int64 {
	info := e.p.Info
	eligible := map[*types.Var]int64{}
	for _, stmt := range body.List {
		a, ok := stmt.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		id, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
		init, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		if id == nil || id.Name == "_" || init == nil || init.Ellipsis.IsValid() || len(init.Args) != 2 {
			continue
		}
		v, _ := info.Defs[id].(*types.Var)
		builtin, _ := ast.Unparen(init.Fun).(*ast.Ident)
		if v == nil || builtin == nil || info.Uses[builtin] != types.Universe.Lookup("make") {
			continue
		}
		want := types.NewSlice(types.Typ[types.Byte])
		arg := info.Types[ast.Unparen(init.Args[0])]
		if !arg.IsType() || !types.Identical(want, arg.Type) || !types.Identical(want, v.Type()) {
			continue
		}
		if count, exact := exampleCopyBufferInt(info, init.Args[1]); exact && count > 0 && count <= 4096 {
			eligible[v] = count
		}
	}
	if len(eligible) == 0 {
		return nil
	}
	ast.Inspect(body, func(n ast.Node) bool {
		use, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v, _ := info.Uses[use].(*types.Var)
		count := eligible[v]
		if count == 0 {
			return true
		}
		host := fixtureOuter(use, parents)
		for anc := parents[host]; anc != nil; anc = parents[anc] {
			switch anc.(type) {
			case *ast.DeferStmt, *ast.GoStmt, *ast.FuncLit:
				delete(eligible, v)
				return true
			}
		}
		switch use := parents[host].(type) {
		case *ast.CallExpr:
			if len(use.Args) == 3 && use.Args[2] == host &&
				e.exactExampleCapturedCopy(use, use.Args[1], "CopyBuffer", 3) != nil &&
				exampleCopyStringResultSite(use, parents) {
				return true
			}
		case *ast.IndexExpr:
			if use.X == host {
				i, exact := exampleCopyBufferInt(info, use.Index)
				address, _ := parents[fixtureOuter(use, parents)].(*ast.UnaryExpr)
				if exact && i >= 0 && i < count && (address == nil || address.Op != token.AND) {
					return true
				}
			}
		}
		delete(eligible, v)
		return true
	})
	return eligible
}

func (c *Compiler) exampleCapturedCopyFeatures(provided []string) []string {
	var plain, buffered bool
	for call := range c.exampleCopyStringReaders {
		plain = plain || len(call.Args) == 2
		buffered = buffered || len(call.Args) == 3
	}
	if plain {
		provided = append(provided, exampleCopyStringReaderFeature)
	}
	if !buffered {
		return provided
	}
	root := filepath.Dir(filepath.Dir(c.pinnedIOPath("io.CopyBuffer")))
	for _, pin := range [...]struct{ path, sha string }{
		{"io/io.go", "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274"},
		{"strings/reader.go", "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d"},
		{"testing/run_example.go", "eb8b54a7ebab3c437dd5ac67b56fdb4ee11ac2aa6796f5a8ce362730f276ad38"},
	} {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(pin.path)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != pin.sha {
			fail("stdlib-profile", "io.CopyBuffer requires pinned Go 1.26.3 "+pin.path)
		}
	}
	return append(provided, exampleCopyBufferWriterToFeature)
}
