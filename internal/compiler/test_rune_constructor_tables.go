package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// The lazy table may contain fresh rune backing only when every initializer
// is total and every reachable use of that backing is a contents observation.
func testRuneConstructorRow(t types.Type) *types.Named {
	seq, ok := types.Unalias(t).(*types.Slice)
	if !ok {
		return nil
	}
	n, ok := types.Unalias(seq.Elem()).(*types.Named)
	if !ok || n.TypeParams().Len() != 0 || n.Obj().Exported() || n.NumMethods() != 0 {
		return nil
	}
	row, ok := n.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	hasRunes := false
	for i := 0; i < row.NumFields(); i++ {
		f := row.Field(i)
		if f.Embedded() || f.Exported() || f.Name() == "_" || row.Tag(i) != "" {
			return nil
		}
		if testRuneSlice(f.Type()) {
			hasRunes = true
		} else if !genericScalar(f.Type()) {
			return nil
		}
	}
	if !hasRunes {
		return nil
	}
	return n
}

func runeFixtureTestFile(c *Compiler, n ast.Node) bool {
	return strings.HasSuffix(c.fs.File(n.Pos()).Name(), "_test.go")
}

func runeFixturePrivateFunc(p *Package, x ast.Expr) (*types.Func, *ast.Ident) {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	fn, _ := p.Info.Uses[id].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() {
		return nil, nil
	}
	return fn, id
}

func (e Emitter) runeFixtureStableArg(x ast.Expr, budget *int) bool {
	(*budget)--
	if *budget < 0 {
		return false
	}
	info := e.p.Info
	if info.Types[x].Value != nil {
		return true
	}
	switch a := ast.Unparen(x).(type) {
	case *ast.BinaryExpr:
		return a.Op == token.ADD && types.Identical(info.TypeOf(a), types.Typ[types.String]) &&
			e.runeFixtureStableArg(a.X, budget) && e.runeFixtureStableArg(a.Y, budget)
	case *ast.Ident:
		v, _ := info.Uses[a].(*types.Var)
		if v == nil || v.Pkg() != e.p.Type || v.Parent() != e.p.Type.Scope() ||
			v.Exported() || !types.Identical(v.Type(), types.Typ[types.String]) {
			return false
		}
		// Existing scalar global lowering is readonly. Prove that declaration
		// independently: its own initializer must be a compile-time string,
		// and no typed use may change its value or take the slot's address.
		found := false
		for _, file := range e.p.Files {
			for _, decl := range file.Decls {
				d, ok := decl.(*ast.GenDecl)
				if !ok || d.Tok != token.VAR {
					continue
				}
				for _, raw := range d.Specs {
					spec := raw.(*ast.ValueSpec)
					if len(spec.Names) == 1 && len(spec.Values) == 1 && info.Defs[spec.Names[0]] == v {
						c := info.Types[spec.Values[0]].Value
						found = c != nil && c.Kind() == constant.String
					}
				}
			}
			up := parentNodes(file)
			for id, obj := range info.Uses {
				if obj == v {
					if _, inFile := up[id]; !inFile {
						continue
					}
					if !runeFixtureValueRead(fixtureOuter(id, up), up) {
						return false
					}
				}
			}
		}
		return found
	}
	return false
}

func runeFixtureValueRead(x ast.Expr, up map[ast.Node]ast.Node) bool {
	switch n := up[x].(type) {
	case *ast.AssignStmt:
		for _, dst := range n.Lhs {
			if dst == x {
				return false
			}
		}
	case *ast.IncDecStmt:
		return n.X != x
	case *ast.UnaryExpr:
		return n.X != x || n.Op != token.AND
	case *ast.RangeStmt:
		return n.Key != x && n.Value != x
	}
	return true
}

func (e Emitter) runeFixtureConstructor(fn *types.Func, row *types.Named) map[*ast.CallExpr]ast.Expr {
	if fn.Exported() {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), row) || sig.Results().At(0).Name() != "" {
		return nil
	}
	for i := 0; i < sig.Params().Len(); i++ {
		if !genericScalar(sig.Params().At(i).Type()) {
			return nil
		}
	}
	d := e.localBody(fn)
	if d == nil || !runeFixtureTestFile(e.c, d) || len(d.Body.List) != 1 {
		return nil
	}
	ret, ok := d.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	lit, ok := ast.Unparen(ret.Results[0]).(*ast.CompositeLit)
	if !ok || !types.Identical(e.p.Info.TypeOf(lit), row) {
		return nil
	}
	info := e.p.Info
	st := row.Underlying().(*types.Struct)
	if len(lit.Elts) != st.NumFields() {
		return nil
	}
	paramOrConst := func(x ast.Expr) bool {
		if info.Types[x].Value != nil {
			return true
		}
		id, ok := ast.Unparen(x).(*ast.Ident)
		if ok {
			for i := 0; i < sig.Params().Len(); i++ {
				if info.Uses[id] == sig.Params().At(i) {
					return true
				}
			}
		}
		return false
	}
	out := map[*ast.CallExpr]ast.Expr{}
	for i, v := range lit.Elts {
		field := st.Field(i)
		if kv, ok := v.(*ast.KeyValueExpr); ok {
			id, _ := kv.Key.(*ast.Ident)
			field, _ = info.Uses[id].(*types.Var)
			if field == nil {
				return nil
			}
			v = kv.Value
		}
		if !testRuneSlice(field.Type()) {
			if !paramOrConst(v) {
				return nil
			}
			continue
		}
		conv, ok := ast.Unparen(v).(*ast.CallExpr)
		if !ok {
			return nil
		}
		input := localRuneSliceInput(e.p, conv)
		if input == nil || !paramOrConst(input) {
			return nil
		}
		out[conv] = input
	}
	return out
}

func (c *Compiler) collectRuneConstructorTables() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p, test: true}
		constructors := map[*types.Func]map[*ast.CallExpr]ast.Expr{}
		allowedUse := map[*ast.Ident]bool{}
		for _, file := range p.Files {
			if !runeFixtureTestFile(c, file) {
				continue
			}
			for _, decl := range file.Decls {
				d, ok := decl.(*ast.GenDecl)
				if !ok || d.Tok != token.VAR {
					continue
				}
				for _, item := range d.Specs {
					s := item.(*ast.ValueSpec)
					if len(s.Names) != 1 || len(s.Values) != 1 {
						continue
					}
					v, _ := p.Info.Defs[s.Names[0]].(*types.Var)
					if v == nil || v.Name() == "_" {
						continue
					}
					row := testRuneConstructorRow(v.Type())
					table, ok := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
					if row == nil || row.Obj().Pkg() != p.Type || !ok || len(table.Elts) == 0 {
						continue
					}
					if _, ok := ast.Unparen(table.Elts[0]).(*ast.CallExpr); !ok {
						continue
					}
					if v.Exported() || !types.Identical(p.Info.TypeOf(table), v.Type()) || len(table.Elts) > 8192 {
						c.bad(s.Pos(), "unsupported", "rune constructor table must be a private exact test literal")
					}
					for _, x := range table.Elts {
						call, ok := ast.Unparen(x).(*ast.CallExpr)
						if !ok {
							c.bad(x.Pos(), "unsupported", "rune constructor table requires direct pure row constructors")
						}
						fn, use := runeFixturePrivateFunc(p, call.Fun)
						if fn == nil || call.Ellipsis.IsValid() || !types.Identical(p.Info.TypeOf(call), row) {
							c.bad(x.Pos(), "unsupported", "rune constructor table requires direct pure row constructors")
						}
						convs, seen := constructors[fn]
						if !seen {
							convs = e.runeFixtureConstructor(fn, row)
							constructors[fn] = convs
						}
						if len(convs) == 0 {
							c.bad(x.Pos(), "unsupported", "rune constructor table requires a total scalar-to-row constructor")
						}
						sig := fn.Type().(*types.Signature)
						if sig.Params().Len() != len(call.Args) {
							c.bad(x.Pos(), "unsupported", "rune constructor table requires exact scalar arguments")
						}
						budget := 64
						for _, a := range call.Args {
							if !e.runeFixtureStableArg(a, &budget) {
								c.bad(a.Pos(), "unsupported", "rune constructor table arguments must be stable scalar values")
							}
						}
						allowedUse[use] = true
					}
					if c.runeCtorTables == nil {
						c.runeCtorTables = map[*types.Var]bool{}
					}
					if c.testRuneTables == nil {
						c.testRuneTables = map[*types.Var]bool{}
					}
					c.runeCtorTables[v], c.testRuneTables[v] = true, true
				}
			}
		}
		if len(constructors) == 0 {
			continue
		}
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					if fn, ok := p.Info.Uses[id].(*types.Func); ok && constructors[fn] != nil && !allowedUse[id] {
						c.bad(id.Pos(), "unsupported", "rune table constructor may only initialize proved tables")
					}
				}
				return true
			})
		}
		if c.localRuneSlices == nil {
			c.localRuneSlices = map[*ast.CallExpr]ast.Expr{}
		}
		for _, convs := range constructors {
			for conv, input := range convs {
				c.localRuneSlices[conv] = input
			}
		}
		e.verifyRuneConstructorUses()
	}
}

func runeFixtureScoped(n ast.Node, up map[ast.Node]ast.Node) bool {
	for ; n != nil; n = up[n] {
		switch n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			return false
		}
	}
	return true
}

func runeFixtureFreshRange(info *types.Info, r *ast.RangeStmt, x ast.Expr) bool {
	if r.X != x || r.Tok == token.ASSIGN {
		return false
	}
	if r.Value == nil {
		return true
	}
	id, ok := r.Value.(*ast.Ident)
	return ok && (id.Name == "_" || info.Defs[id] != nil)
}

type runeFixtureFormal struct {
	fn *types.Func
	i  int
}

type runeFixtureReadProof struct {
	e        Emitter
	seen     map[runeFixtureFormal]uint8 // 1 active or refused, 2 proved
	budget   int
	callback map[*types.Var][]*types.Func
}

func (p *runeFixtureReadProof) read(x ast.Expr, up map[ast.Node]ast.Node, depth int) bool {
	info := p.e.p.Info
	if v, ok := up[x].(*ast.IndexExpr); ok && v.X == x {
		return runeFixtureValueRead(fixtureOuter(v, up), up)
	}
	switch n := up[x].(type) {
	case *ast.RangeStmt:
		return runeFixtureFreshRange(info, n, x)
	case *ast.CallExpr:
		if n.Ellipsis.IsValid() {
			return false
		}
		i := runeFixtureArgIndex(n, x)
		if i < 0 || depth > 32 {
			return false
		}
		id, ok := ast.Unparen(n.Fun).(*ast.Ident)
		if !ok {
			return false
		}
		if info.Uses[id] == types.Universe.Lookup("len") {
			return n.Fun == id && len(n.Args) == 1
		}
		if fn, _ := runeFixturePrivateFunc(p.e.p, id); fn != nil {
			return p.formal(fn, i, len(n.Args), depth+1)
		}
		if v, ok := info.Uses[id].(*types.Var); ok && len(p.callback[v]) != 0 {
			for _, fn := range p.callback[v] {
				if !p.formal(fn, i, len(n.Args), depth+1) {
					return false
				}
			}
			return true
		}
	}
	return false
}

func (p *runeFixtureReadProof) formal(fn *types.Func, i, arity, depth int) bool {
	if depth > 32 || p.budget <= 0 {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != arity || i >= arity || !testRuneSlice(sig.Params().At(i).Type()) {
		return false
	}
	k := runeFixtureFormal{fn, i}
	if v := p.seen[k]; v != 0 {
		return v == 2
	}
	p.budget--
	p.seen[k] = 1
	d := p.e.localBody(fn)
	if d == nil {
		return false
	}
	up := parentNodes(d.Body)
	info := p.e.p.Info
	good := true
	ast.Inspect(d.Body, func(n ast.Node) bool {
		if !good {
			return false
		}
		if id, ok := n.(*ast.Ident); ok && info.Uses[id] == sig.Params().At(i) {
			x := fixtureOuter(id, up)
			good = runeFixtureScoped(x, up) && p.read(x, up, depth)
		}
		return good
	})
	if good {
		p.seen[k] = 2
	}
	return good
}

func runeFixtureArgIndex(call *ast.CallExpr, x ast.Expr) int {
	for i, a := range call.Args {
		if a == x {
			return i
		}
	}
	return -1
}

func (e Emitter) verifyRuneConstructorUses() {
	info := e.p.Info
	parents := make(map[*ast.File]map[ast.Node]ast.Node)
	for _, file := range e.p.Files {
		parents[file] = parentNodes(file)
	}
	rows := map[*types.Var]bool{}
	note := func(r *ast.RangeStmt) {
		if id, ok := r.Value.(*ast.Ident); ok && id.Name != "_" {
			v, _ := info.Defs[id].(*types.Var)
			rows[v] = true
		}
	}
	helpers := map[runeFixtureFormal]bool{}
	var helperOrder []runeFixtureFormal
	for _, file := range e.p.Files {
		up := parents[file]
		ast.Inspect(file, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			v, _ := info.Uses[id].(*types.Var)
			if !e.c.runeCtorTables[v] {
				return true
			}
			x := fixtureOuter(id, up)
			if runeFixtureTestFile(e.c, file) && runeFixtureScoped(x, up) {
				switch host := up[x].(type) {
				case *ast.RangeStmt:
					if runeFixtureFreshRange(info, host, x) {
						note(host)
						return true
					}
				case *ast.CallExpr:
					fn, _ := runeFixturePrivateFunc(e.p, host.Fun)
					if h := e.c.testHelpers[fn]; h != nil && !host.Ellipsis.IsValid() {
						s := fn.Type().(*types.Signature)
						i := runeFixtureArgIndex(host, x)
						if i >= 0 && i < s.Params().Len() && types.Identical(v.Type(), s.Params().At(i).Type()) && h.rangeOnly[i] {
							k := runeFixtureFormal{fn, i}
							if !helpers[k] {
								helpers[k] = true
								helperOrder = append(helperOrder, k)
							}
							return true
						}
					}
				}
			}
			e.c.bad(id.Pos(), "unsupported", "rune constructor table permits only fresh ranges or a proved test-helper argument")
			return false
		})
	}
	proof := runeFixtureReadProof{e: e, seen: map[runeFixtureFormal]uint8{}, budget: 256, callback: map[*types.Var][]*types.Func{}}
	for _, k := range helperOrder {
		h := e.c.testHelpers[k.fn]
		sig := k.fn.Type().(*types.Signature)
		slot := sig.Params().At(k.i)
		bodyUp := parentNodes(h.decl.Body)
		ast.Inspect(h.decl.Body, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && info.Uses[id] == slot {
				x := fixtureOuter(id, bodyUp)
				r, _ := bodyUp[x].(*ast.RangeStmt)
				if r == nil || !runeFixtureScoped(x, bodyUp) || !runeFixtureFreshRange(info, r, x) {
					e.c.bad(id.Pos(), "unsupported", "rune constructor table helper must range a fresh row without capture")
				}
				note(r)
			}
			return true
		})
		for _, file := range e.p.Files {
			up := parents[file]
			ast.Inspect(file, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				if !ok || info.Uses[id] != k.fn {
					return true
				}
				x := fixtureOuter(id, up)
				call, _ := up[x].(*ast.CallExpr)
				if call == nil || call.Fun != x || call.Ellipsis.IsValid() || len(call.Args) != sig.Params().Len() ||
					!runeFixtureTestFile(e.c, file) || !runeFixtureScoped(x, up) ||
					!e.c.runeCtorTables[e.globalVar(call.Args[k.i])] {
					e.c.bad(id.Pos(), "unsupported", "rune constructor helper requires exact direct test-table call sites")
				}
				for i := 0; i < sig.Params().Len(); i++ {
					v := sig.Params().At(i)
					if _, callback := h.callbacks[v]; !callback {
						continue
					}
					fn, _ := runeFixturePrivateFunc(e.p, call.Args[i])
					if fn == nil || !types.Identical(fn.Type(), v.Type()) {
						e.c.bad(call.Args[i].Pos(), "unsupported", "rune test helper callbacks require exact same-package declarations")
					}
					abi := fn.Type().(*types.Signature)
					for j := 0; j < abi.Params().Len(); j++ {
						if testRuneSlice(abi.Params().At(j).Type()) && !proof.formal(fn, j, abi.Params().Len(), 0) {
							e.c.bad(call.Args[i].Pos(), "unsupported", "rune test helper callback must only observe rune contents")
						}
					}
					if e.c.runeCtorCallbackSigs == nil {
						e.c.runeCtorCallbackSigs = map[*types.Signature]bool{}
					}
					e.c.runeCtorCallbackSigs[abi], e.c.runeCtorCallbackSigs[v.Type().(*types.Signature)] = true, true
					proof.callback[v] = append(proof.callback[v], fn)
				}
				return true
			})
		}
	}
	for _, file := range e.p.Files {
		up := parents[file]
		ast.Inspect(file, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			v, ok := info.Uses[id].(*types.Var)
			if !ok || !rows[v] {
				return true
			}
			x := fixtureOuter(id, up)
			sel, _ := up[x].(*ast.SelectorExpr)
			if sel == nil || sel.X != x || info.Selections[sel] == nil ||
				info.Selections[sel].Kind() != types.FieldVal || !runeFixtureScoped(x, up) {
				e.c.bad(id.Pos(), "unsupported", "rune constructor rows may only be read by field without capture")
			}
			x = fixtureOuter(sel, up)
			if !testRuneSlice(info.TypeOf(x)) && runeFixtureValueRead(x, up) {
				return true
			}
			if testRuneSlice(info.TypeOf(x)) && proof.read(x, up, 0) {
				return true
			}
			if call, ok := up[x].(*ast.CallExpr); ok && testRuneSlice(info.TypeOf(x)) && e.runeFixtureDiagnostic(call, x) {
				if e.c.runeCtorDiagnostics == nil {
					e.c.runeCtorDiagnostics = map[ast.Expr]bool{}
				}
				e.c.runeCtorDiagnostics[x] = true
				return true
			}
			e.c.bad(x.Pos(), "unsupported", "rune constructor table fields must only observe rune contents")
			return false
		})
	}
}

func (e Emitter) runeFixtureDiagnostic(call *ast.CallExpr, x ast.Expr) bool {
	if e.c.pkgs["testing"] != nil || call.Ellipsis.IsValid() || runeFixtureArgIndex(call, x) < 1 {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	m := e.p.Info.Selections[sel]
	return m != nil && m.Kind() == types.MethodVal && standardTestT(m.Recv()) && m.Obj().Pkg() != nil &&
		m.Obj().Pkg().Path() == "testing" && (m.Obj().Name() == "Errorf" || m.Obj().Name() == "Fatalf")
}

// fmt's bare %q on []rune applies strconv.AppendQuoteRune to each integer,
// rather than first turning the slice into a single Go string.
const runeCtorQuoteRuntime = `
#[cfg(test)]
pub(crate) fn append_rune_fixture_quote(out: &mut Vec<u8>, runes: &crate::go_slice::Slice<i32>) {
    use std::io::Write;
    out.push(b'[');
    runes.with_values(|slice| {
        for (i, &word) in slice.iter().enumerate() {
            if i != 0 { out.push(b' '); }
` + runeQuoteWordRuntime + `        }
    });
    out.push(b']');
}
`

// Shared with the bare scalar diagnostic. Keep the older slice-emission
// bytes unchanged, including indentation.
const runeQuoteWordRuntime = `            out.push(b'\'');
            let ch = u32::try_from(word).ok().and_then(char::from_u32).unwrap_or(char::REPLACEMENT_CHARACTER);
            match ch {
                '\'' => out.extend_from_slice(b"\\'"),
                '\\' => out.extend_from_slice(b"\\\\"),
                '\x07' => out.extend_from_slice(b"\\a"), '\x08' => out.extend_from_slice(b"\\b"),
                '\x0c' => out.extend_from_slice(b"\\f"), '\n' => out.extend_from_slice(b"\\n"),
                '\r' => out.extend_from_slice(b"\\r"), '\t' => out.extend_from_slice(b"\\t"),
                '\x0b' => out.extend_from_slice(b"\\v"),
                ch if (ch as u32) < 32 || ch == '\x7f' => write!(out, "\\x{:02x}", ch as u32).unwrap(),
                ch if is_go_print(ch as u32) => out.extend_from_slice(ch.encode_utf8(&mut [0;4]).as_bytes()),
                ch if (ch as u32) <= 0xffff => write!(out, "\\u{:04x}", ch as u32).unwrap(),
                ch => write!(out, "\\U{:08x}", ch as u32).unwrap(),
            }
            out.push(b'\'');
`
