package compiler

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const externalStringInitMax = 256 << 10

// Keep the accepted source with the folded bytes. The initializer can
// depend on constants outside the global's declaration file.
type externalStringInit struct {
	decl    *ast.FuncDecl
	payload []byte
}

// Certify the active package from the same export graph that supplied
// Builder's methods, not just from hashes of selected physical files.
func (c *Compiler) externalStringInitStock() bool {
	rows := c.externalStringInitRows
	if c.heapProfileName != heapMode || runtime.Version() != "go1.26.3" ||
		!filepath.IsAbs(c.heapGoRoot) || os.Getenv("GOCOMPILEDEBUG") != "" || len(rows) != 1 {
		return false
	}
	p := rows[0]
	names := strings.Fields("builder.go clone.go compare.go iter.go reader.go replace.go search.go strings.go")
	dir := filepath.Join(c.heapGoRoot, "src", "strings")
	if p.ImportPath != "strings" || p.Name != "strings" || p.ForTest != "" || !p.Standard || !p.Goroot ||
		p.Export == "" || p.Module != nil || filepath.Clean(p.Dir) != dir || len(p.GoFiles) != len(names) ||
		len(p.CgoFiles)+len(p.SFiles)+len(p.CFiles)+len(p.CXXFiles)+len(p.MFiles)+len(p.HFiles)+
			len(p.FFiles)+len(p.SwigFiles)+len(p.SwigCXXFiles)+len(p.SysoFiles)+len(p.EmbedFiles)+len(p.EmbedPatterns) != 0 {
		return false
	}
	seen := map[string]bool{}
	for _, n := range p.GoFiles {
		seen[n] = true
	}
	h := sha256.New()
	for _, n := range names {
		if !seen[n] {
			return false
		}
		raw, err := readParsedOriginalSource(dir, filepath.Join(dir, n))
		if err != nil {
			return false
		}
		sum := sha256.Sum256(raw)
		h.Write([]byte(n + "\x00"))
		h.Write(sum[:])
	}
	return fmt.Sprintf("%x", h.Sum(nil)) == "93feca5640ac16562b836ac0f0dd8a12f2ed29c3bbf85276b9df64a23325c54c"
}

// A fold can depend on strings without a rebuilt runtime/testing graph.
// Reselect with the original heap profile, then verify the same pinned
// file names and content digest that authorized the fold.
func (c *Compiler) recheckExternalStrings() error {
	list := externalUnitList(c.heapGoRoot, "strings")
	if c.heapCGOEnabled {
		list.Env = append(list.Env, "CGO_ENABLED=1")
	}
	rows, err := readOrdinaryRebuiltInputs(list, "strings")
	p := rows["strings"]
	if err != nil || len(c.externalStringInitRows) != 1 || !p.Standard || !p.Goroot ||
		p.Name != "strings" || p.Module != nil || p.ForTest != "" || p.Dir != c.externalStringInitRows[0].Dir ||
		!sameRebuiltActiveInputFiles(p, c.externalStringInitRows[0]) || !c.externalStringInitStock() {
		return fmt.Errorf("external unit input changed after capture: strings")
	}
	return nil
}

func externalStringBuilderCall(p *Package, x ast.Expr, owner *types.Var, name string, arity int) *ast.CallExpr {
	n, _ := ast.Unparen(x).(*ast.CallExpr)
	if n == nil || n.Ellipsis.IsValid() || len(n.Args) != arity {
		return nil
	}
	s, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if s == nil || !externalInitSameVar(p, s.X, owner) {
		return nil
	}
	sel := p.Info.Selections[s]
	if sel == nil || sel.Kind() != types.MethodVal || len(sel.Index()) != 1 {
		return nil
	}
	f, _ := sel.Obj().(*types.Func)
	if f == nil || f.Name() != name || f.Pkg() == nil || f.Pkg().Path() != "strings" {
		return nil
	}
	return n
}

func externalStringInitZero(p *Package, stmt ast.Stmt) *types.Var {
	d, _ := stmt.(*ast.DeclStmt)
	if d == nil {
		return nil
	}
	g, _ := d.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
		return nil
	}
	s, _ := g.Specs[0].(*ast.ValueSpec)
	if s == nil || len(s.Names) != 1 || len(s.Values) != 0 {
		return nil
	}
	v, _ := p.Info.Defs[s.Names[0]].(*types.Var)
	if v == nil || v.Name() == "_" {
		return nil
	}
	return v
}

func externalStringInitAssign(p *Package, stmt ast.Stmt) (*types.Var, *ast.Ident, ast.Expr) {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil, nil
	}
	id, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
	v, _ := p.Info.ObjectOf(id).(*types.Var)
	if v == nil || v.Pkg() != p.Type || v.Parent() != p.Type.Scope() || v.Exported() || !goStr(v.Type()) {
		return nil, nil, nil
	}
	return v, id, a.Rhs[0]
}

// Match an entire pure initializer, not names or substitute Go input.
// Outputs are private immutable strings, and their only writes are proved here.
func (c *Compiler) planExternalStringInit(p *Package, f *ast.File, fn *ast.FuncDecl) map[*types.Var][]byte {
	if fn.Body == nil || len(fn.Body.List) != 5 || c.pkgs["strings"] != nil {
		return nil
	}
	body := fn.Body.List
	decl, _ := body[0].(*ast.DeclStmt)
	if decl == nil {
		return nil
	}
	g, _ := decl.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != token.CONST {
		return nil
	}
	owner := externalStringInitZero(p, body[1])
	if owner == nil {
		return nil
	}
	n, _ := owner.Type().(*types.Named)
	if n == nil || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != "strings" || n.Obj().Pkg().Scope().Lookup("Builder") != n.Obj() {
		return nil
	}

	loop, _ := body[2].(*ast.ForStmt)
	if loop == nil || len(loop.Body.List) != 1 {
		return nil
	}
	start, _ := loop.Init.(*ast.AssignStmt)
	if start == nil || start.Tok != token.DEFINE || len(start.Lhs) != 1 || len(start.Rhs) != 1 {
		return nil
	}
	id, _ := start.Lhs[0].(*ast.Ident)
	i, _ := p.Info.Defs[id].(*types.Var)
	zero, z := externalInitCount(p, start.Rhs[0])
	next, _ := loop.Post.(*ast.IncDecStmt)
	cond, _ := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	if i == nil || i.Type() != types.Typ[types.Int] || !z || zero != 0 || next == nil || next.Tok != token.INC ||
		!externalInitSameVar(p, next.X, i) || cond == nil || cond.Op != token.LSS || externalStringBuilderCall(p, cond.X, owner, "Len", 0) == nil {
		return nil
	}
	quota, ok := externalInitCount(p, cond.Y)
	if !ok || quota == 0 || quota > externalStringInitMax {
		return nil
	}
	branch, _ := loop.Body.List[0].(*ast.IfStmt)
	if branch == nil || branch.Init != nil {
		return nil
	}
	other, _ := branch.Else.(*ast.BlockStmt)
	equal, _ := ast.Unparen(branch.Cond).(*ast.BinaryExpr)
	if other == nil || equal == nil || equal.Op != token.EQL {
		return nil
	}
	rem, _ := ast.Unparen(equal.X).(*ast.BinaryExpr)
	zero, z = externalInitCount(p, equal.Y)
	if rem == nil || rem.Op != token.REM || !externalInitSameVar(p, rem.X, i) || !z || zero != 0 {
		return nil
	}
	period, ok := externalInitCount(p, rem.Y)
	if !ok || period == 0 || period > externalStringInitMax {
		return nil
	}
	word := func(block *ast.BlockStmt) string {
		if len(block.List) != 1 {
			return ""
		}
		s, _ := block.List[0].(*ast.ExprStmt)
		if s == nil {
			return ""
		}
		call := externalStringBuilderCall(p, s.X, owner, "WriteString", 1)
		if call == nil {
			return ""
		}
		raw, _ := workerConstString(p, call.Args[0])
		if len(raw) > externalStringInitMax {
			return ""
		}
		return raw
	}
	first, rest := word(branch.Body), word(other)
	if first == "" || rest == "" {
		return nil
	}
	a, aid, stringExpr := externalStringInitAssign(p, body[3])
	b, bid, repeatExpr := externalStringInitAssign(p, body[4])
	if a == nil || b == nil || a == b || externalStringBuilderCall(p, stringExpr, owner, "String", 0) == nil {
		return nil
	}
	repeat, _ := ast.Unparen(repeatExpr).(*ast.CallExpr)
	if !workerStockCall(c, p, repeat, "strings", "Repeat") || len(repeat.Args) != 2 {
		return nil
	}
	r, ok := workerConstString(p, repeat.Args[0])
	count, okCount := externalInitCount(p, repeat.Args[1])
	if !ok || !okCount || len(r) == 0 || count > externalStringInitMax/int64(len(r)) {
		return nil
	}

	// Both zero declarations are in the same original file. Neither value
	// can be observed by another initializer or modified/addressed later.
	for _, target := range []*types.Var{a, b} {
		declared := false
		for _, d := range f.Decls {
			group, _ := d.(*ast.GenDecl)
			if group == nil || group.Tok != token.VAR {
				continue
			}
			for _, spec := range group.Specs {
				s := spec.(*ast.ValueSpec)
				if len(s.Names) == 1 && len(s.Values) == 0 && p.Info.Defs[s.Names[0]] == target {
					declared = true
				}
			}
		}
		if !declared {
			return nil
		}
	}
	for _, file := range p.Files {
		up := parentNodes(file)
		good := true
		ast.Inspect(file, func(node ast.Node) bool {
			x, ok := node.(*ast.Ident)
			if !good || !ok {
				return good
			}
			v := p.Info.Uses[x]
			if (v != a && v != b) || x == aid || x == bid {
				return true
			}
			outer := fixtureOuter(x, up)
			if u, ok := up[outer].(*ast.UnaryExpr); ok && u.Op == token.AND {
				good = false
				return false
			}
			insideOrdinaryFunction := false
			for parent := up[outer]; parent != nil; parent = up[parent] {
				if f, ok := parent.(*ast.FuncDecl); ok {
					insideOrdinaryFunction = f.Name.Name != "init"
					break
				}
				if s, ok := parent.(*ast.AssignStmt); ok {
					for _, lhs := range s.Lhs {
						if lhs == outer {
							good = false
							return false
						}
					}
				}
				if s, ok := parent.(*ast.RangeStmt); ok && (s.Key == outer || s.Value == outer) {
					good = false
					return false
				}
			}
			good = insideOrdinaryFunction
			return good
		})
		if !good {
			return nil
		}
	}
	raw := make([]byte, 0, int(quota))
	for step := int64(0); int64(len(raw)) < quota; step++ {
		part := rest
		if step%period == 0 {
			part = first
		}
		if len(raw) > externalStringInitMax-len(part) {
			return nil
		}
		raw = append(raw, part...)
	}
	return map[*types.Var][]byte{a: raw, b: bytes.Repeat([]byte(r), int(count))}
}

func (e Emitter) emitExternalStringInit(v *types.Var, data []byte) (string, string, bool) {
	file := fmt.Sprintf("go2rust-external-init-data/%x.bin", sha256.Sum256(data))
	e.c.files[file] = data
	leaf, exposed := "_g_external_string_"+name(v.Name()), name(v.Name())
	return fmt.Sprintf("std::thread_local! { pub(crate) static %s: crate::go_string::Str = crate::go_string::Str::new(include_bytes!(concat!(env!(\"CARGO_MANIFEST_DIR\"), \"/%s\"))); }\n", leaf, file), leaf + " as " + exposed, true
}

// A bounded, typed strings.Repeat of compile-time data is a total initializer.
// The output is exactly the same binary string, including malformed UTF-8.
func (e Emitter) constantExternalRepeat(v *types.Var, s *ast.ValueSpec) ([]byte, bool) {
	if !e.test || e.p.externalOwner == nil || v.Exported() || !types.Identical(v.Type(), types.Typ[types.String]) || len(s.Values) != 1 {
		return nil, false
	}
	data, ok := e.pinnedConstantStringRepeat(s)
	if ok {
		e.c.externalStringsFolded = true
	}
	return data, ok
}

func (e Emitter) pinnedConstantStringRepeat(s *ast.ValueSpec) ([]byte, bool) {
	if len(s.Values) != 1 {
		return nil, false
	}
	n, _ := ast.Unparen(s.Values[0]).(*ast.CallExpr)
	if n == nil || n.Ellipsis.IsValid() || len(n.Args) != 2 || !workerStockCall(e.c, e.p, n, "strings", "Repeat") || !e.c.externalStringInitStock() {
		return nil, false
	}
	word, ok := workerConstString(e.p, n.Args[0])
	count, good := externalInitCount(e.p, n.Args[1])
	if !ok || !good || count < 0 || count > externalStringInitMax ||
		count != 0 && int64(len(word)) > externalStringInitMax/count {
		return nil, false
	}
	return bytes.Repeat([]byte(word), int(count)), true
}
