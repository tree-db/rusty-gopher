package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type projectedTestBytes struct {
	init    *ast.CallExpr
	value   string
	literal bool
}

func (e Emitter) packageVarInit(v *types.Var) *ast.ValueSpec {
	for _, file := range e.p.Files {
		for _, decl := range file.Decls {
			d, ok := decl.(*ast.GenDecl)
			if !ok || d.Tok != token.VAR {
				continue
			}
			for _, spec := range d.Specs {
				s := spec.(*ast.ValueSpec)
				if len(s.Names) == 1 && len(s.Values) == 1 && e.p.Info.Defs[s.Names[0]] == v {
					return s
				}
			}
		}
	}
	return nil
}

// A test fixture may project a builtin string field from a statically
// initialized private record slice. Only a constant index or len(same
// table)-constant is admitted; neither names nor file order are special.
func (e Emitter) projectTestBytes(v *types.Var, s *ast.ValueSpec) *projectedTestBytes {
	if ast.IsExported(v.Name()) || !goBytes(v.Type()) || len(s.Values) != 1 {
		return nil
	}
	info := e.p.Info
	conv, ok := ast.Unparen(s.Values[0]).(*ast.CallExpr)
	if !ok || len(conv.Args) != 1 || !info.Types[conv.Fun].IsType() || !goBytes(info.TypeOf(conv)) {
		return nil
	}
	field, ok := ast.Unparen(conv.Args[0]).(*ast.SelectorExpr)
	if !ok || !types.Identical(info.TypeOf(field), types.Typ[types.String]) {
		return nil
	}
	sel := info.Selections[field]
	if sel == nil || sel.Kind() != types.FieldVal || sel.Indirect() || len(sel.Index()) != 1 {
		return nil
	}
	idx, ok := ast.Unparen(field.X).(*ast.IndexExpr)
	if !ok {
		return nil
	}
	table := e.globalVar(idx.X)
	if table == nil || table == v || table.Pkg() != e.p.Type || ast.IsExported(table.Name()) {
		return nil
	}
	t, ok := table.Type().(*types.Slice)
	if !ok || !e.c.checkPlainRecord(t.Elem(), false) {
		return nil
	}
	decl := e.packageVarInit(table)
	if decl == nil {
		return nil
	}
	lit, ok := ast.Unparen(decl.Values[0]).(*ast.CompositeLit)
	if !ok || !types.Identical(info.TypeOf(lit), t) {
		return nil
	}
	for _, r := range lit.Elts {
		if !e.literalRecordRow(r) {
			return nil
		}
	}
	value := info.Types[idx.Index].Value
	if value == nil {
		x, ok := ast.Unparen(idx.Index).(*ast.BinaryExpr)
		if !ok || x.Op != token.SUB {
			return nil
		}
		length, ok := ast.Unparen(x.X).(*ast.CallExpr)
		if !ok || len(length.Args) != 1 || e.globalVar(length.Args[0]) != table {
			return nil
		}
		id, ok := ast.Unparen(length.Fun).(*ast.Ident)
		if !ok || info.ObjectOf(id) != types.Universe.Lookup("len") {
			return nil
		}
		k := info.Types[x.Y].Value
		if k == nil || k.Kind() != constant.Int {
			return nil
		}
		value = constant.BinaryOp(constant.MakeInt64(int64(len(lit.Elts))), token.SUB, k)
	}
	i, ok := constant.Int64Val(value)
	if !ok || i < 0 || i >= int64(len(lit.Elts)) {
		return nil
	}
	row := ast.Unparen(lit.Elts[i]).(*ast.CompositeLit)
	var chosen ast.Expr
	var fieldIndex = sel.Index()[0]
	for j, elt := range row.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			id, ok := ast.Unparen(kv.Key).(*ast.Ident)
			if ok && info.ObjectOf(id) == sel.Obj() {
				chosen = kv.Value
			}
		} else if j == fieldIndex {
			chosen = elt
		}
	}
	text := ""
	if chosen != nil {
		c := info.Types[chosen].Value
		if c == nil || c.Kind() != constant.String {
			return nil
		}
		text = constant.StringVal(c)
	}
	return &projectedTestBytes{init: conv, value: text}
}

func (c *Compiler) collectProjectedTestBytes() {
	if c.benchmarkN == 0 {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if !c.testOnly[k] || len(p.XTestGoFiles) != 0 {
			continue
		}
		e := Emitter{c: c, p: p, test: true}
		for _, file := range p.Files {
			if !strings.HasSuffix(c.fs.File(file.Pos()).Name(), "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				d, ok := decl.(*ast.GenDecl)
				if !ok || d.Tok != token.VAR {
					continue
				}
				for _, spec := range d.Specs {
					s := spec.(*ast.ValueSpec)
					if len(s.Names) != 1 {
						continue
					}
					v, ok := p.Info.Defs[s.Names[0]].(*types.Var)
					if !ok {
						continue
					}
					a := e.projectTestBytes(v, s)
					if a == nil {
						continue
					}
					if c.heapClasses == "" {
						c.bad(s.Pos(), "projected-test-bytes", "projected byte fixture requires the pinned Go heap profile")
					}
					if c.projectedTestBytes == nil {
						c.projectedTestBytes = map[*types.Var]*projectedTestBytes{}
					}
					c.projectedTestBytes[v] = a
				}
			}
		}
	}
	if len(c.projectedTestBytes) == 0 {
		return
	}
	// The dynamic package initializer escapes directly into a global. Pin
	// both the lowering and runtime for its cap (not the independent
	// stack/non-escaping string-to-slice conversion).
	pins := map[string]string{
		"runtime/string.go":                    "ba5aca9b7febcacdbe0e49c308768d79e09da1b2ddd4184e973d9f0c33b95c75",
		"cmd/compile/internal/walk/convert.go": "dff79da5df66cd29cb7352291d09a457b4a81e4575028fc4537a227f565156b5",
	}
	cmd := exec.Command("go", "env", "GOROOT")
	cmd.Dir = c.root
	root, err := cmd.Output()
	if err != nil {
		fail("projected-test-bytes", "unable to identify the pinned Go toolchain")
	}
	for _, rel := range []string{"runtime/string.go", "cmd/compile/internal/walk/convert.go"} {
		b, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(root)), "src", rel))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != pins[rel] {
			fail("projected-test-bytes", "toolchain source differs: "+rel)
		}
	}
	data, err := json.MarshalIndent(pins, "", "  ")
	if err != nil {
		fail("projected-test-bytes", "cannot record source pins")
	}
	c.files["go2rust-projected-test-bytes.json"] = append(data, '\n')
}

// Constant string conversions in private test globals are initialized
// with distinct backing and exactly len bytes; validate all uses with
// the same typed read-only proof as other immutable test fixtures.
func (c *Compiler) collectLiteralTestBytes() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		for _, file := range p.Files {
			if !strings.HasSuffix(c.fs.File(file.Pos()).Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
				x, ok := d.(*ast.GenDecl)
				if !ok || x.Tok != token.VAR {
					continue
				}
				for _, raw := range x.Specs {
					s := raw.(*ast.ValueSpec)
					if len(s.Names) != 1 || len(s.Values) != 1 {
						continue
					}
					v, _ := p.Info.Defs[s.Names[0]].(*types.Var)
					if v == nil || ast.IsExported(v.Name()) || !goBytes(v.Type()) {
						continue
					}
					conv, _ := ast.Unparen(s.Values[0]).(*ast.CallExpr)
					if conv == nil || !p.Info.Types[conv.Fun].IsType() || len(conv.Args) != 1 || !goBytes(p.Info.TypeOf(conv)) {
						continue
					}
					val := p.Info.Types[conv.Args[0]].Value
					if val == nil || val.Kind() != constant.String {
						continue
					}
					if c.projectedTestBytes == nil {
						c.projectedTestBytes = map[*types.Var]*projectedTestBytes{}
					}
					c.projectedTestBytes[v] = &projectedTestBytes{init: conv, value: constant.StringVal(val), literal: true}
					c.literalTestByteOrder = true
				}
			}
		}
	}
}

func (e Emitter) noteTestFixtureReadArg(call *ast.CallExpr, position int) {
	if len(e.c.projectedTestBytes) == 0 {
		return
	}
	if e.c.testFixtureReadArgs == nil {
		e.c.testFixtureReadArgs = map[*ast.CallExpr]map[int]bool{}
	}
	if e.c.testFixtureReadArgs[call] == nil {
		e.c.testFixtureReadArgs[call] = map[int]bool{}
	}
	e.c.testFixtureReadArgs[call][position] = true
}
func parentNodes(root ast.Node) map[ast.Node]ast.Node {
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		if len(stack) > 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		return true
	})
	return parents
}

func fixtureOuter(x ast.Expr, up map[ast.Node]ast.Node) ast.Expr {
	for {
		p, ok := up[x].(*ast.ParenExpr)
		if !ok {
			return x
		}
		x = p
	}
}

type testByteArgument struct {
	fn    *types.Func
	index int
}
type fixtureReadProof struct {
	c                      *Compiler
	active, passed, failed map[testByteArgument]bool
	capacityHidden         bool
	exampleRangeWindows    bool
	namedUnitRangeWindows  bool
}

func (proof *fixtureReadProof) call(p *Package, call *ast.CallExpr, pos int) bool {
	c, info := proof.c, p.Info
	if call.Ellipsis.IsValid() {
		return false
	}
	if c.testFixtureReadArgs[call][pos] {
		return true
	}
	if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
		if fn, ok := info.ObjectOf(id).(*types.Builtin); ok {
			return (fn.Name() == "len" || fn.Name() == "cap" && !proof.capacityHidden) && pos == 0 || fn.Name() == "copy" && pos == 1
		}
	}
	if info.Types[call.Fun].IsType() {
		return pos == 0 && goStr(info.TypeOf(call))
	}
	var fn *types.Func
	switch callee := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		fn, _ = info.ObjectOf(callee).(*types.Func)
	case *ast.SelectorExpr:
		fn, _ = info.ObjectOf(callee.Sel).(*types.Func)
		if sel := info.Selections[callee]; sel != nil {
			if sel.Kind() != types.MethodVal {
				return false
			}
			if _, ex := sel.Recv().Underlying().(*types.Interface); ex {
				return false
			}
			if pos == 0 && fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == "encoding/binary" && c.pkgs["encoding/binary"] == nil {
				if r, ok := ast.Unparen(callee.X).(*ast.SelectorExpr); ok {
					if id, ok := ast.Unparen(r.X).(*ast.Ident); ok {
						pkg, pkgOK := info.ObjectOf(id).(*types.PkgName)
						o := info.ObjectOf(r.Sel)
						if pkgOK && pkg.Imported() == fn.Pkg() && o != nil && o.Pkg() == fn.Pkg() && (o.Name() == "LittleEndian" || o.Name() == "BigEndian") {
							return fn.Name() == "Uint32" || fn.Name() == "Uint64" || fn.Name() == "Uint16"
						}
					}
				}
			}
		} else if actual := c.standardImportedFunc(p, call); actual != nil && actual.Pkg().Path() == "hash/crc32" && actual.Name() == "ChecksumIEEE" {
			return pos == 0
		}
	}
	if fn == nil || fn.Pkg() == nil {
		return false
	}
	target := c.pkgs[fn.Pkg().Path()]
	if target == nil {
		return false
	}
	return proof.function(target, fn, pos)
}

// Follow ordinary local header aliases to prove that the supplied bytes
// are not mutated, retained, or exposed. Writes to unrelated receiver
// storage are allowed. Unknown/incomplete summaries fail closed.
func (proof *fixtureReadProof) function(p *Package, fn *types.Func, idx int) bool {
	key := testByteArgument{fn, idx}
	if proof.passed[key] {
		return true
	}
	if proof.active[key] || proof.failed[key] {
		return false
	}
	proof.active[key] = true
	defer delete(proof.active, key)
	ok := proof.functionImpl(p, fn, idx)
	if ok {
		proof.passed[key] = true
	} else {
		proof.failed[key] = true
	}
	return ok
}
func (proof *fixtureReadProof) functionImpl(p *Package, fn *types.Func, idx int) bool {
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.TypeParams().Len() != 0 || idx < 0 || idx >= sig.Params().Len() {
		return false
	}
	seed := sig.Params().At(idx)
	if !goBytes(seed.Type()) {
		return false
	}
	var f *ast.FuncDecl
	for _, file := range p.Files {
		for _, d := range file.Decls {
			if v, ok := d.(*ast.FuncDecl); ok && p.Info.Defs[v.Name] == fn {
				f = v
			}
		}
	}
	if f == nil || f.Body == nil {
		return false
	}
	info := p.Info
	up := parentNodes(f.Body)
	alias := map[*types.Var]bool{seed: true}
	// Bare returns expose named results even where no explicit result
	// expression appears in the AST. Only genuinely local aliases may
	// borrow the immutable global fixture.
	results := make(map[*types.Var]bool, sig.Results().Len())
	for i := 0; i < sig.Results().Len(); i++ {
		results[sig.Results().At(i)] = true
	}
	var source func(ast.Expr) bool
	source = func(x ast.Expr) bool {
		switch n := ast.Unparen(x).(type) {
		case *ast.Ident:
			v, _ := info.ObjectOf(n).(*types.Var)
			return alias[v]
		case *ast.SliceExpr:
			return source(n.X)
		}
		return false
	}
	good := true
	for {
		size := len(alias)
		ast.Inspect(f.Body, func(n ast.Node) bool {
			if !good {
				return false
			}
			var dest, rhs []ast.Expr
			switch x := n.(type) {
			case *ast.AssignStmt:
				dest, rhs = x.Lhs, x.Rhs
			case *ast.ValueSpec:
				for _, id := range x.Names {
					dest = append(dest, id)
				}
				rhs = x.Values
			}
			for j, y := range rhs {
				if !source(y) {
					continue
				}
				if len(dest) != len(rhs) {
					good = false
					return false
				}
				id, ok := ast.Unparen(dest[j]).(*ast.Ident)
				if !ok {
					good = false
					return false
				}
				if id.Name == "_" {
					continue
				}
				v, ok := info.ObjectOf(id).(*types.Var)
				if !ok || results[v] || !goBytes(v.Type()) || v.Pos() <= f.Pos() || v.Pos() >= f.End() {
					good = false
					return false
				}
				alias[v] = true
			}
			return true
		})
		if !good || len(alias) == size {
			break
		}
	}
	if !good {
		return false
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || !good {
			return good
		}
		v, ok := info.Uses[id].(*types.Var)
		if !ok || !alias[v] {
			return true
		}
		for a := up[n]; a != nil; a = up[a] {
			if _, ok := a.(*ast.FuncLit); ok {
				good = false
				return false
			}
		}
		good = proof.reference(p, id, up, alias)
		return good
	})
	return good
}
func (proof *fixtureReadProof) reference(p *Package, id *ast.Ident, up map[ast.Node]ast.Node, local map[*types.Var]bool) bool {
	x := fixtureOuter(id, up)
	for {
		if s, ok := up[x].(*ast.SliceExpr); ok && s.X == x {
			if proof.capacityHidden && !byteViewInsideLen(p, s, up) && !(proof.exampleRangeWindows && exampleRangeByteWindow(p, s, up)) &&
				!(proof.namedUnitRangeWindows && namedTestRangeByteWindow(p, s, up)) {
				return false
			}
			x = fixtureOuter(s, up)
			continue
		}
		break
	}
	if ix, ok := up[x].(*ast.IndexExpr); ok && ix.X == x {
		// Scalar element reads are not storing, incrementing, or exposing
		// the address of the slot. A scalar return is independent of it.
		slot := fixtureOuter(ix, up)
		switch a := up[slot].(type) {
		case *ast.AssignStmt:
			for _, lhs := range a.Lhs {
				if lhs == slot {
					return false
				}
			}
		case *ast.IncDecStmt:
			if a.X == slot {
				return false
			}
		case *ast.UnaryExpr:
			if a.Op == token.AND {
				return false
			}
		case *ast.RangeStmt:
			if a.Key == slot || a.Value == slot {
				return false
			}
		}
		return true
	}
	switch n := up[x].(type) {
	case *ast.CallExpr:
		for i, a := range n.Args {
			if a == x {
				return proof.call(p, n, i)
			}
		}
	case *ast.AssignStmt:
		if local == nil {
			return false
		}
		for i, a := range n.Lhs {
			if a == x {
				return x == fixtureOuter(id, up)
			}
			if i < len(n.Rhs) && n.Rhs[i] == x {
				y, ok := ast.Unparen(a).(*ast.Ident)
				if !ok {
					return false
				}
				v, _ := p.Info.ObjectOf(y).(*types.Var)
				return y.Name == "_" || local[v]
			}
		}
	case *ast.ValueSpec:
		if local == nil {
			return false
		}
		for i, y := range n.Values {
			if y == x && i < len(n.Names) {
				v, _ := p.Info.ObjectOf(n.Names[i]).(*types.Var)
				return n.Names[i].Name == "_" || local[v]
			}
		}
	case *ast.RangeStmt:
		return n.X == x
	case *ast.BinaryExpr:
		if n.Op != token.EQL && n.Op != token.NEQ {
			return false
		}
		a := n.X
		if a == x {
			a = n.Y
		}
		if id, ok := ast.Unparen(a).(*ast.Ident); ok {
			return p.Info.ObjectOf(id) == types.Universe.Lookup("nil")
		}
	}
	return false
}

func (c *Compiler) exactProjectedTestByteConversion(call *ast.CallExpr) bool {
	for _, p := range c.projectedTestBytes {
		if p.init == call {
			return true
		}
	}
	return false
}

func (c *Compiler) checkProjectedTestBytes() {
	if len(c.projectedTestBytes) == 0 {
		return
	}
	proof := fixtureReadProof{c: c, active: map[testByteArgument]bool{}, passed: map[testByteArgument]bool{}, failed: map[testByteArgument]bool{}}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		var ids []*ast.Ident
		for id, obj := range p.Info.Uses {
			if v, ok := obj.(*types.Var); ok && c.projectedTestBytes[v] != nil {
				ids = append(ids, id)
			}
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i].Pos() < ids[j].Pos() })
		for _, file := range p.Files {
			up := parentNodes(file)
			for _, id := range ids {
				if up[id] == nil {
					continue
				}
				if !proof.reference(p, id, up, nil) {
					c.bad(id.Pos(), "projected-test-bytes", "projected test fixture bytes must be read-only and cannot escape")
				}
			}
		}
	}
}

func (e Emitter) projectedTestBytesDecl(v *types.Var, a *projectedTestBytes) string {
	e.c.usesSlice = true
	n := name(v.Name())
	var b strings.Builder
	if a.literal {
		fmt.Fprintf(&b, "std::thread_local! { pub(crate) static %s: crate::go_slice::Slice<u8> = crate::go_slice::Slice::literal(vec![", n)
	} else {
		fmt.Fprintf(&b, "std::thread_local! { pub(crate) static %s: crate::go_slice::Slice<u8> = crate::go_slice::projected_test_bytes(&[", n)
	}
	for i := 0; i < len(a.value); i++ {
		fmt.Fprintf(&b, "%d,", a.value[i])
	}
	b.WriteString("]); }\n")
	return b.String()
}

const projectedTestBytesRuntime = `
#[cfg(test)]
pub(crate) fn projected_test_bytes(bytes: &[u8]) -> Slice<u8> {
    let len=bytes.len();
    let cap=go_heap_cap(len,0,1,false);
    let mut v=vec![0u8;cap];
    v[..len].copy_from_slice(bytes);
    Slice{store:Some(Rc::new(RefCell::new(v))),off:0,len,cap}
}
`
