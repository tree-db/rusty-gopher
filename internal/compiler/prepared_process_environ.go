package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"slices"
)

// One checked ordinary OS source for a later zero-argument callback.
// This proposal does not consume the entire stock os ImportSpec. Other
// sites and the actual retained consumer still need independent proof.
type preparedProcessEnvironValue struct {
	pkg       *Package
	file      *ast.File
	spec      *ast.ImportSpec
	binding   *types.PkgName
	selector  *ast.SelectorExpr
	target    *types.Func
	call      *ast.CallExpr
}

// Exact consumer of the delayed snapshot. The stock syscall snapshot may
// retain malformed entries; the Rust provider is permitted to omit them
// only because this original range cannot see length, storage, indices,
// or any entry that lacks a nonempty key before its first '='.
type preparedProcessEnvironObserver struct {
	option *ordinaryRetainedEnvOption
	loop   *ast.RangeStmt
	put    *ast.AssignStmt
}

func nativeEnvironUse(p *Package, x ast.Expr, obj types.Object) bool {
	return x != nil && obj != nil && p.Info.Uses[nativeInputIdent(x)] == obj
}

func nativeEnvironStringConstant(p *Package, x ast.Expr, want string) bool {
	return x != nil && checkedEnvironString(p.Info.Types[x].Value, want)
}

func checkedEnvironString(v constant.Value, want string) bool {
	return v != nil && v.Kind() == constant.String && constant.StringVal(v) == want
}

func prepareProcessEnvironObserver(option *ordinaryRetainedEnvOption) *preparedProcessEnvironObserver {
	if option == nil || option.pkg == nil || option.pkg.Info == nil || option.field == nil ||
		option.constructor == nil || len(option.calls) != 1 || len(option.nilTests) != 1 {
		return nil
	}
	p := option.pkg
	parents := make(map[ast.Node]ast.Node)
	for _, f := range p.Files {
		for child, parent := range parentNodes(f) {
			parents[child] = parent
		}
	}
	for call := range option.calls {
		if call == nil || !option.calls[call] || len(call.Args) != 0 || call.Ellipsis.IsValid() ||
			!processStringSliceType(p.Info.TypeOf(call)) {
			return nil
		}
		host := fixtureOuter(call, parents)
		loop, _ := parents[host].(*ast.RangeStmt)
		if loop == nil || loop.X != host || loop.Tok != token.DEFINE || loop.Body == nil || len(loop.Body.List) != 1 {
			return nil
		}
		blank, item := nativeInputIdent(loop.Key), nativeInputDef(p, loop.Value)
		if blank == nil || blank.Name != "_" || item == nil || item.Name() == "_" || item.Type() != types.Typ[types.String] {
			return nil
		}

		// Retain the original nil check on the same exact callback field
		// and the same receiver, not merely any nearby if.
		body, _ := parents[loop].(*ast.BlockStmt)
		guard, _ := parents[body].(*ast.IfStmt)
		if body == nil || guard == nil || guard.Body != body || len(body.List) != 1 ||
			guard.Init != nil || guard.Else != nil {
			return nil
		}
		nilTest, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
		if nilTest == nil || nilTest.Op != token.NEQ {
			return nil
		}
		saved := option.nilTests[nilTest]
		invoked, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if saved == nil || invoked == nil || p.Info.Selections[invoked] == nil ||
			p.Info.Selections[invoked].Obj() != option.field ||
			!nativeEnvironUse(p, invoked.X, p.Info.Uses[nativeInputIdent(saved.X)]) {
			return nil
		}

		cutRow, _ := loop.Body.List[0].(*ast.IfStmt)
		if cutRow == nil || cutRow.Else != nil || cutRow.Body == nil || len(cutRow.Body.List) != 1 {
			return nil
		}
		def, _ := cutRow.Init.(*ast.AssignStmt)
		if def == nil || def.Tok != token.DEFINE || len(def.Lhs) != 3 || len(def.Rhs) != 1 {
			return nil
		}
		key, value, ok := nativeInputDef(p, def.Lhs[0]), nativeInputDef(p, def.Lhs[1]), nativeInputDef(p, def.Lhs[2])
		if key == nil || value == nil || ok == nil || key.Type() != types.Typ[types.String] ||
			value.Type() != types.Typ[types.String] || ok.Type() != types.Typ[types.Bool] {
			return nil
		}
		cut, _ := ast.Unparen(def.Rhs[0]).(*ast.CallExpr)
		if cut == nil || cut.Ellipsis.IsValid() || len(cut.Args) != 2 ||
			!nativeEnvironUse(p, cut.Args[0], item) || !nativeEnvironStringConstant(p, cut.Args[1], "=") {
			return nil
		}
		fn, _ := ast.Unparen(cut.Fun).(*ast.SelectorExpr)
		if fn == nil || p.Info.Selections[fn] != nil {
			return nil
		}
		stock := nativeEnvironImportedPackageExpr(p, fn.X)
		if stock == nil || stock.Path() != "strings" || p.Info.Uses[fn.Sel] == nil ||
			p.Info.Uses[fn.Sel] != stock.Scope().Lookup("Cut") {
			return nil
		}
		both, _ := ast.Unparen(cutRow.Cond).(*ast.BinaryExpr)
		if both == nil || both.Op != token.LAND || !nativeEnvironUse(p, both.X, ok) {
			return nil
		}
		nonempty, _ := ast.Unparen(both.Y).(*ast.BinaryExpr)
		if nonempty == nil || nonempty.Op != token.NEQ || !nativeEnvironUse(p, nonempty.X, key) ||
			!nativeEnvironStringConstant(p, nonempty.Y, "") {
			return nil
		}
		put, _ := cutRow.Body.List[0].(*ast.AssignStmt)
		if put == nil || put.Tok != token.ASSIGN || len(put.Lhs) != 1 || len(put.Rhs) != 1 ||
			!nativeEnvironUse(p, put.Rhs[0], value) {
			return nil
		}
		slot, _ := ast.Unparen(put.Lhs[0]).(*ast.IndexExpr)
		if slot == nil || !nativeEnvironUse(p, slot.Index, key) {
			return nil
		}
		dest, _ := p.Info.Uses[nativeInputIdent(slot.X)].(*types.Var)
		if dest == nil {
			return nil
		}
		m, _ := dest.Type().Underlying().(*types.Map)
		if m == nil || m.Key() != types.Typ[types.String] {
			return nil
		}
		return &preparedProcessEnvironObserver{option: option, loop: loop, put: put}
	}
	return nil
}

func nativeEnvironSignature(t types.Type) bool {
	if t == nil {
		return false
	}
	s, _ := types.Unalias(t).(*types.Signature)
	return s != nil && s.Recv() == nil && !s.Variadic() &&
		s.TypeParams().Len() == 0 && s.Params().Len() == 0 && s.Results().Len() == 1 &&
		processStringSliceType(s.Results().At(0).Type())
}

func (c *Compiler) prepareProcessEnvironValue(p *Package, file *ast.File,
	spec *ast.ImportSpec, approvedOption *types.Func) *preparedProcessEnvironValue {
	if c == nil || p == nil || p.Type == nil || p.Info == nil || c.pkgs[p.ImportPath] != p ||
		file == nil || spec == nil || approvedOption == nil || approvedOption.Pkg() == nil ||
		!c.stockProcessOS || c.pkgs["os"] != nil || p.ForTest != "" || c.testOnly[p.ImportPath] ||
		c.heapProfileName != heapMode || !c.literalNumericProfile() ||
		!slices.Contains(p.Files, file) || !slices.Contains(file.Imports, spec) {
		return nil
	}
	target := c.pkgs[approvedOption.Pkg().Path()]
	if target == nil || target.Type != approvedOption.Pkg() {
		return nil
	}
	q, _ := approvedOption.Type().(*types.Signature)
	if q == nil || q.Recv() != nil || q.Variadic() || q.TypeParams().Len() != 0 ||
		q.Params().Len() != 1 || !nativeEnvironSignature(q.Params().At(0).Type()) ||
		approvedOption.Pkg().Scope().Lookup(approvedOption.Name()) != approvedOption {
		return nil
	}
	binding := testImportObject(p, spec)
	if binding == nil || binding.Pkg() != p.Type || binding.Name() == "_" || binding.Name() == "." ||
		binding.Imported() == nil || binding.Imported().Path() != "os" {
		return nil
	}
	provider, _ := binding.Imported().Scope().Lookup("Environ").(*types.Func)
	if provider == nil || provider.Pkg() != binding.Imported() || !nativeEnvironSignature(provider.Type()) {
		return nil
	}
	parents := parentNodes(file)
	var ready *preparedProcessEnvironValue
	for node := range ast.Preorder(file) {
		sel, _ := node.(*ast.SelectorExpr)
		if sel == nil || p.Info.Uses[nativeInputIdent(sel.X)] != binding || p.Info.Uses[sel.Sel] != provider {
			continue
		}
		host := fixtureOuter(sel, parents)
		call, _ := parents[host].(*ast.CallExpr)
		if ready != nil || p.Info.Selections[sel] != nil || call == nil || call.Ellipsis.IsValid() ||
			len(call.Args) != 1 || call.Args[0] != host || !types.Identical(p.Info.TypeOf(sel), q.Params().At(0).Type()) {
			return nil
		}
		option, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if option == nil || p.Info.Selections[option] != nil || p.Info.Uses[option.Sel] != approvedOption ||
			nativeEnvironImportedPackageExpr(p, option.X) != approvedOption.Pkg() {
			return nil
		}
		ready = &preparedProcessEnvironValue{pkg: p, file: file, spec: spec, binding: binding,
			selector: sel, target: approvedOption, call: call}
	}
	if ready == nil || !pinnedProcessEnvironSources(c.heapGoRoot) {
		return nil
	}
	return ready
}

func nativeEnvironImportedPackageExpr(p *Package, raw ast.Expr) *types.Package {
	if id, _ := ast.Unparen(raw).(*ast.Ident); id != nil {
		if pn, _ := p.Info.Uses[id].(*types.PkgName); pn != nil && pn.Pkg() == p.Type {
			return pn.Imported()
		}
	}
	return nil
}

func pinnedProcessStockSource(root, rel string, size int64, sha string) bool {
	if !filepath.IsAbs(root) {
		return false
	}
	name := filepath.Join(root, rel)
	before, err := os.Lstat(name)
	if err != nil || !before.Mode().IsRegular() || before.Size() != size {
		return false
	}
	f, err := os.Open(name)
	if err != nil {
		return false
	}
	opened, err := f.Stat()
	if err != nil || !os.SameFile(before, opened) || opened.Size() != size {
		_ = f.Close()
		return false
	}
	raw, err := io.ReadAll(io.LimitReader(f, size+1))
	closed := f.Close()
	return err == nil && closed == nil && int64(len(raw)) == size && fmt.Sprintf("%x", sha256.Sum256(raw)) == sha
}

func pinnedProcessEnvironSources(root string) bool {
	return pinnedProcessStockSource(root, "src/os/env.go", 3946,
		"e7eb15de93fccf8c0706285c350f32eab6c4a1f752bb8594ce7da3a0215ee92b") &&
		pinnedProcessStockSource(root, "src/syscall/env_unix.go", 2618,
			"7a75aaf2e881a7d48cdb449c5854925dd81dabe45cee6c54e508727b85c7dab2")
}

func (e Emitter) preparedProcessEnvironExpr(n *ast.SelectorExpr) string {
	if e.c == nil || e.p == nil || e.c.processInput == nil || !e.production() || e.genericName != "" {
		return ""
	}
	value := e.c.processInput.environ[n]
	if value == nil || value.pkg != e.p || value.selector != n {
		return ""
	}
	e.c.usesSlice = true
	return "{ let _g_environ: crate::go_retained_callback::Strings = " +
		"Some(std::rc::Rc::new(crate::go_process_input::environ)); _g_environ }"
}

// The only supported consumer ranges over a fresh []string, cuts at the
// first '=' and ignores malformed entries or empty keys. It cannot inspect
// the header/array or use the callback outside that exact observation.
// This Rust snapshot is taken only at the later original invocation.
const processInputEnvironRuntime = `
pub(crate) fn environ() -> Slice<Str> {
    let mut seen = std::collections::BTreeSet::new();
    let mut rows = Vec::new();
    for (key, value) in std::env::vars_os() {
        let mut key = key.into_vec();
        if key.is_empty() || key[0] == b'=' || !seen.insert(key.clone()) {
            continue;
        }
        key.push(b'=');
        key.extend(value.into_vec());
        rows.push(Str::new(&key));
    }
    Slice::literal(rows)
}
`
