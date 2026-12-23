package compiler

import (
	"encoding/json"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"io"
	"strings"
)

type jsonV1NumberedSource struct {
	decoder      *types.Var
	constructor  *ast.CallExpr
	reader       ast.Expr
	mode         *ast.CallExpr
	decode       map[*ast.CallExpr]*types.Var
	pullClosures map[*ast.FuncLit]*types.Var
	stdin        bool
}

func jsonV1NumberedPackageCall(info *types.Info, call *ast.CallExpr, path, name string) *types.Func {
	if call == nil || call.Ellipsis.IsValid() {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || info.Selections[sel] != nil {
		return nil
	}
	id, _ := ast.Unparen(sel.X).(*ast.Ident)
	if id == nil {
		return nil
	}
	imp, _ := info.Uses[id].(*types.PkgName)
	obj, _ := info.Uses[sel.Sel].(*types.Func)
	if imp == nil || obj == nil || imp.Imported().Path() != path ||
		obj.Pkg() != imp.Imported() || obj.Pkg().Scope().Lookup(name) != obj {
		return nil
	}
	return obj
}

func jsonV1NumberedType(t types.Type) *types.Named {
	ptr, _ := types.Unalias(t).(*types.Pointer)
	if ptr == nil {
		return nil
	}
	n, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if n == nil || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != "encoding/json" ||
		n.Obj().Name() != "Decoder" || n.Obj().Pkg().Scope().Lookup("Decoder") != n.Obj() {
		return nil
	}
	return n
}

func jsonV1NumberedMethod(info *types.Info, call *ast.CallExpr, obj *types.Var) (*ast.Ident, *types.Func) {
	if call == nil || call.Ellipsis.IsValid() {
		return nil, nil
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil {
		return nil, nil
	}
	r, _ := ast.Unparen(s.X).(*ast.Ident)
	if r == nil || info.Uses[r] != obj {
		return nil, nil
	}
	sel := info.Selections[s]
	if sel == nil || sel.Kind() != types.MethodVal || len(sel.Index()) != 1 ||
		!types.Identical(sel.Recv(), obj.Type()) {
		return nil, nil
	}
	f, _ := sel.Obj().(*types.Func)
	d := jsonV1NumberedType(obj.Type())
	if d == nil || f == nil || f.Pkg() != d.Obj().Pkg() {
		return nil, nil
	}
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), obj.Type()) || sig.Variadic() {
		return nil, nil
	}
	switch f.Name() {
	case "UseNumber":
		if sig.Params().Len() == 0 && sig.Results().Len() == 0 && len(call.Args) == 0 {
			return r, f
		}
	case "Decode":
		if sig.Params().Len() == 1 && exactRecursiveEmptyInterface(sig.Params().At(0).Type()) &&
			sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Universe.Lookup("error").Type()) &&
			len(call.Args) == 1 {
			return r, f
		}
	}
	return nil, nil
}

func jsonV1NumberedDirectCall(stmt ast.Stmt) *ast.CallExpr {
	switch s := stmt.(type) {
	case *ast.ExprStmt:
		call, _ := ast.Unparen(s.X).(*ast.CallExpr)
		return call
	case *ast.AssignStmt:
		if (s.Tok == token.DEFINE || s.Tok == token.ASSIGN) && len(s.Lhs) == 1 && len(s.Rhs) == 1 {
			// An indexed/indirect LHS introduces order and alias obligations.
			if _, ok := ast.Unparen(s.Lhs[0]).(*ast.Ident); ok {
				call, _ := ast.Unparen(s.Rhs[0]).(*ast.CallExpr)
				return call
			}
		}
	}
	return nil
}

func jsonV1NumberedKnownDestination(info *types.Info, call *ast.CallExpr, locals map[*types.Var]bool) *types.Var {
	ptr, _ := ast.Unparen(call.Args[0]).(*ast.UnaryExpr)
	if ptr == nil || ptr.Op != token.AND {
		return nil
	}
	id, _ := ast.Unparen(ptr.X).(*ast.Ident)
	if id == nil {
		return nil
	}
	obj, _ := info.Uses[id].(*types.Var)
	if obj == nil || !locals[obj] || !exactRecursiveEmptyInterface(obj.Type()) {
		return nil
	}
	return obj
}

// Recognize the normal captured pull closure found in decoder factories.
// Here each call gets fresh named result slots, but the proven Decoder
// object is invariant and advances in the same state across calls.
func jsonV1NumberedPull(info *types.Info, stmt ast.Stmt, decoder *types.Var) (*ast.FuncLit, *ast.Ident, *ast.CallExpr, *types.Var) {
	as, _ := stmt.(*ast.AssignStmt)
	if as == nil || as.Tok != token.DEFINE || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return nil, nil, nil, nil
	}
	name, _ := ast.Unparen(as.Lhs[0]).(*ast.Ident)
	closure, _ := ast.Unparen(as.Rhs[0]).(*ast.FuncLit)
	if name == nil || name.Name == "_" || closure == nil || closure.Body == nil || len(closure.Body.List) != 2 {
		return nil, nil, nil, nil
	}
	sig, _ := info.TypeOf(closure).(*types.Signature)
	if sig == nil || sig.Params().Len() != 0 || sig.Variadic() || sig.Results().Len() != 2 {
		return nil, nil, nil, nil
	}
	out, diagnostic := sig.Results().At(0), sig.Results().At(1)
	if out.Name() == "" || out.Name() == "_" || diagnostic.Name() == "" || diagnostic.Name() == "_" ||
		!exactRecursiveEmptyInterface(out.Type()) ||
		!types.Identical(diagnostic.Type(), types.Universe.Lookup("error").Type()) {
		return nil, nil, nil, nil
	}
	body, _ := closure.Body.List[0].(*ast.AssignStmt)
	last, _ := closure.Body.List[1].(*ast.ReturnStmt)
	if body == nil || body.Tok != token.ASSIGN || len(body.Lhs) != 1 || len(body.Rhs) != 1 ||
		last == nil || len(last.Results) != 0 {
		return nil, nil, nil, nil
	}
	errID, _ := ast.Unparen(body.Lhs[0]).(*ast.Ident)
	call, _ := ast.Unparen(body.Rhs[0]).(*ast.CallExpr)
	recv, method := jsonV1NumberedMethod(info, call, decoder)
	if errID == nil || info.Uses[errID] != diagnostic || recv == nil || method.Name() != "Decode" ||
		jsonV1NumberedKnownDestination(info, call, map[*types.Var]bool{out: true}) != out {
		return nil, nil, nil, nil
	}
	return closure, recv, call, out
}

// This intentionally recognizes source shape separately from Reader
// provenance. File/stdio and a closed literal-string Reader need different
// runtime error, ownership and data certificates. Never emit on shape alone.
// The first planner is intentionally local: an exact stock Decoder built
// over a verified in-memory source, one dominating UseNumber, and direct
// Decode into a closed local any slot. Escapes and ordinary methods not
// represented by these calls are not admitted. It never chooses by sample
// function name or retains the compiled Go decoded output.
func planJSONV1NumberedSource(info *types.Info, body *ast.BlockStmt, at int) *jsonV1NumberedSource {
	if body == nil || at < 0 || at >= len(body.List) {
		return nil
	}
	id, ctor := jsonV1Define(body.List[at])
	if id == nil || jsonV1NumberedPackageCall(info, ctor, "encoding/json", "NewDecoder") == nil ||
		len(ctor.Args) != 1 {
		return nil
	}
	d, _ := info.Defs[id].(*types.Var)
	if d == nil || jsonV1NumberedType(d.Type()) == nil {
		return nil
	}
	plan := &jsonV1NumberedSource{
		decoder: d, constructor: ctor, reader: ctor.Args[0],
		decode: make(map[*ast.CallExpr]*types.Var), pullClosures: make(map[*ast.FuncLit]*types.Var),
	}
	seenReceivers := make(map[*ast.Ident]bool)
	destinations := make(map[*types.Var]bool)
	destAddress := make(map[*ast.UnaryExpr]bool)
	for _, top := range body.List[at+1:] {
		if v, ok := jsonV1Decl(top, token.VAR).(*ast.ValueSpec); ok && len(v.Names) == 1 && len(v.Values) == 0 {
			obj, _ := info.Defs[v.Names[0]].(*types.Var)
			if obj != nil && exactRecursiveEmptyInterface(obj.Type()) {
				destinations[obj] = true
			}
		}
		if mode := plan.mode; mode != nil {
			if x, receiver, call, dst := jsonV1NumberedPull(info, top, d); x != nil {
				plan.pullClosures[x] = dst
				plan.decode[call] = dst
				destinations[dst] = true
				seenReceivers[receiver] = true
				destAddress[ast.Unparen(call.Args[0]).(*ast.UnaryExpr)] = true
				continue
			}
		}
		stmt := top
		if cond, ok := top.(*ast.IfStmt); ok {
			stmt = cond.Init
		}
		call := jsonV1NumberedDirectCall(stmt)
		r, member := jsonV1NumberedMethod(info, call, d)
		if r == nil {
			continue
		}
		switch member.Name() {
		case "UseNumber":
			_, direct := stmt.(*ast.ExprStmt)
			if plan.mode != nil || !direct || stmt != top {
				return nil
			}
			plan.mode = call
		case "Decode":
			v := jsonV1NumberedKnownDestination(info, call, destinations)
			if v == nil || plan.mode == nil {
				return nil
			}
			plan.decode[call] = v
			destAddress[ast.Unparen(call.Args[0]).(*ast.UnaryExpr)] = true
		}
		seenReceivers[r] = true
	}
	if plan.mode == nil || len(plan.decode) == 0 {
		return nil
	}
	sound := true
	ast.Inspect(body, func(n ast.Node) bool {
		if x, ok := n.(*ast.Ident); ok && info.Uses[x] == d && !seenReceivers[x] {
			sound = false
		}
		if as, ok := n.(*ast.AssignStmt); ok {
			for _, lhs := range as.Lhs {
				if id, ok := ast.Unparen(lhs).(*ast.Ident); ok {
					v, _ := info.Uses[id].(*types.Var)
					if destinations[v] {
						sound = false
					}
				}
			}
		}
		if x, ok := n.(*ast.RangeStmt); ok && x.Tok == token.ASSIGN {
			for _, lhs := range []ast.Expr{x.Key,x.Value} {
				if id, ok := ast.Unparen(lhs).(*ast.Ident); ok {
					v, _ := info.Uses[id].(*types.Var)
					if destinations[v] { sound = false }
				}
			}
		}
		if x, ok := n.(*ast.UnaryExpr); ok && x.Op == token.AND && !destAddress[x] {
			if id, ok := ast.Unparen(x.X).(*ast.Ident); ok {
				v, _ := info.Uses[id].(*types.Var)
				if destinations[v] {
					sound = false
				}
			}
		}
		return sound
	})
	if !sound {
		return nil
	}
	return plan
}

func jsonV1NumberedClosedMemory(info *types.Info, plan *jsonV1NumberedSource) bool {
	if plan == nil {
		return false
	}
	read, _ := ast.Unparen(plan.reader).(*ast.CallExpr)
	if jsonV1NumberedPackageCall(info, read, "strings", "NewReader") == nil || len(read.Args) != 1 {
		return false
	}
	arg := info.Types[read.Args[0]].Value
	return arg != nil && arg.Kind() == constant.String && jsonV1NumberedProveInput(constant.StringVal(arg))
}

func jsonV1NumberedProveInput(input string) bool {
	const maxInputBytes = 32 * 1024
	const maxFrames = 64
	const maxDepth = 48
	if len(input) == 0 || len(input) > maxInputBytes || !jsonV1NumberedBoundedDepth(input, maxDepth) {
		return false
	}
	scan := json.NewDecoder(strings.NewReader(input))
	scan.UseNumber()
	for i := 0; i <= maxFrames; i++ {
		var value any
		switch err := scan.Decode(&value); err {
		case io.EOF:
			return i != 0
		case nil:
			if i == maxFrames {
				return false
			}
		default:
			return false
		}
	}
	return false
}

// Depth belongs to the source stream, not its final map: a later duplicate
// key can erase a deep value from Go's decoded tree before validation.
func jsonV1NumberedBoundedDepth(input string, maxDepth int) bool {
	tokens := json.NewDecoder(strings.NewReader(input))
	tokens.UseNumber()
	depth := 0
	for {
		v, err := tokens.Token()
		if err != nil {
			return err == io.EOF && depth == 0
		}
		delim, ok := v.(json.Delim)
		if !ok {
			continue
		}
		switch delim {
		case '[', '{':
			depth++
			if depth > maxDepth {
				return false
			}
		case ']', '}':
			depth--
			if depth < 0 {
				return false
			}
		}
	}
}

// Source admission and emission for the first native Decode(&any) slice.
// Do not accept a Reader from a parameter or field until its typed
// descriptor/error bridge has independently qualified.
type jsonV1NumberedSite struct {
	source *jsonV1NumberedSource
	kind   uint8
}

const (
	jsonV1NumberConstructor uint8 = iota + 1
	jsonV1NumberMode
	jsonV1NumberDecode
)

// The same exact stock JsonNumber/collection runtime discovered by E is
// required before this pass starts. Do not implicitly switch an ordinary
// scalar-any, recursive-record or sealed nominal package's representation.
func (c *Compiler) collectJSONV1NumberedClosedSources() {
	if c.heapClasses == "" || c.recursiveScalarAny || c.sealedNominal != nil || c.stdoutExampleSelection {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if c.testOnly[key] || !c.ordinaryAnyPackages[p.Type] || !c.ordinaryAnyCollectionPackages[p.Type] {
			continue
		}
		owned := make(map[*ast.FuncLit]*jsonV1OwnedPull)
		fields := make(map[*types.Var]bool)
		vars := make(map[*types.Var]bool)
		for _, file := range p.Files {
			if strings.HasSuffix(c.fs.PositionFor(file.Pos(), false).Filename, "_test.go") {
				continue
			}
			var livePlans []*jsonV1NumberedSource
			for _, decl := range file.Decls {
				f, _ := decl.(*ast.FuncDecl)
				if f == nil || f.Body == nil || f.Recv != nil || f.Type.TypeParams != nil || f.Name.Name == "init" {
					continue
				}
				for i := range f.Body.List {
					plan := planJSONV1NumberedSource(p.Info, f.Body, i)
					if plan == nil {
						continue
					}
					local := jsonV1NumberedClosedMemory(p.Info, plan) || jsonV1NumberedClosedTee(p.Info, f.Body, i, plan)
					if len(plan.pullClosures) != 0 {
						if !local {
							continue
						}
						ns, fs := planJSONV1OwnedPull(p.Info, f, plan)
						for n, site := range ns {
							owned[n], vars[site.name] = site, true
						}
						for field := range fs {
							fields[field] = true
						}
					} else if local {
						c.installJSONV1NumberedSource(plan)
					} else if jsonV1ExactStdin(p.Info, plan) != nil {
						livePlans = append(livePlans, plan)
					}
				}
			}
			c.registerJSONV1StdinFile(p, file, livePlans)
		}
		if len(owned) != 0 && validateJSONV1PullFields(p, fields, vars) {
			if c.jsonV1PullNodes == nil {
				c.jsonV1PullNodes = make(map[*ast.FuncLit]*jsonV1OwnedPull)
				c.jsonV1PullVars = make(map[*types.Var]bool)
				c.jsonV1PullFields = make(map[*types.Var]bool)
			}
			for fn, lift := range owned {
				c.jsonV1PullNodes[fn], c.jsonV1PullVars[lift.name] = lift, true
				c.installJSONV1NumberedSource(lift.plan)
			}
			for field := range fields {
				c.jsonV1PullFields[field] = true
			}
		}
	}
	if len(c.jsonV1NumberedSites) != 0 {
		c.usesPtr, c.usesSlice, c.usesMap, c.usesReaderIO = true, true, true, true
	}
}

func (c *Compiler) installJSONV1NumberedSource(plan *jsonV1NumberedSource) {
	if c.jsonV1NumberedSites == nil {
		c.jsonV1NumberedSites = make(map[*ast.CallExpr]jsonV1NumberedSite)
	}
	c.jsonV1NumberedSites[plan.constructor] = jsonV1NumberedSite{plan, jsonV1NumberConstructor}
	c.jsonV1NumberedSites[plan.mode] = jsonV1NumberedSite{plan, jsonV1NumberMode}
	for call := range plan.decode {
		c.jsonV1NumberedSites[call] = jsonV1NumberedSite{plan, jsonV1NumberDecode}
	}
}

func (e Emitter) emitJSONV1NumberedInit(a *ast.AssignStmt) string {
	if len(a.Rhs) != 1 {
		return ""
	}
	ctor, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	s := e.c.jsonV1NumberedSites[ctor]
	if s.kind != jsonV1NumberConstructor {
		return ""
	}
	if !e.production() || e.genericName != "" {
		e.reject(a, "planned v1 numbered decoder requires an ordinary local")
	}
	if s.source.stdin {
		return "let " + e.object(s.source.decoder, s.source.decoder.Name()) +
			" = crate::go_json_v1_stream::NumberedDecoder::new_stdio_numbered();\n"
	}
	arg := e.eval(s.source.reader, nil)
	if e.readerKind(e.p.Info.TypeOf(s.source.reader)) != streamReader { arg = "(" + arg + ").as_reader()" }
	return "let " + e.object(s.source.decoder, s.source.decoder.Name()) +
		" = crate::go_json_v1_stream::NumberedDecoder::new_numbered(" + arg + ");\n"
}

func (e Emitter) emitJSONV1NumberedCall(n *ast.CallExpr) string {
	s := e.c.jsonV1NumberedSites[n]
	if s.kind == 0 {
		return ""
	}
	if !e.production() || e.genericName != "" {
		e.reject(n, "planned v1 numbered decoder requires an ordinary local")
	}
	id := e.object(s.source.decoder, s.source.decoder.Name())
	switch s.kind {
	case jsonV1NumberMode:
		return id + ".set_use_number()"
	case jsonV1NumberDecode:
		v := s.source.decode[n]
		if v == nil || e.slots[v] || !e.ordinaryAnyType(v.Type()) {
			e.reject(n, "v1 Decode requires a proved unaliased local ordinary any destination")
		}
		// The only permitted use of this Go address is this checked
		// call; don't create a general *any lowering or clone a value.
		return id + ".decode_into(&mut " + e.object(v, v.Name()) + ")"
	default:
		e.reject(n, "planned v1 numbered constructor must initialize its checked local")
	}
	return ""
}
