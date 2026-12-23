package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strings"
)

type nativeParserSymbolVariant struct {
	t   types.Type
	tag string
}

type nativeParserSymbolWrite struct {
	host *types.Var
	rhs  ast.Expr
	copy *ast.SelectorExpr
	kind string
}

type nativeParserSymbolRead struct {
	slot  *ast.SelectorExpr
	kind  string
}

type nativeParserSymbols struct {
	parser *nativeParserInterfaces
	record *types.Named
	field  *types.Var
	kinds  []nativeParserSymbolVariant
	write  map[*ast.AssignStmt]nativeParserSymbolWrite
	read   map[*ast.TypeAssertExpr]nativeParserSymbolRead
}

// A grammar semantic slot is not a public jq value. The original table
// and switch actions use only copies and exact assertions of this one
// field. Keep its own closed sum, including typed nil pointers/headers,
// instead of adding grammar AST nodes to the application's Any ABI.
func prepareNativeParserSymbols(parser *nativeParserInterfaces, record *types.Named, field *types.Var) *nativeParserSymbols {
	if parser == nil || parser.p == nil || parser.dispatch == nil || record == nil || field == nil {
		return nil
	}
	p := parser.p
	layout, _ := record.Underlying().(*types.Struct)
	if layout == nil || record.Obj().Pkg() != p.Type || record.Obj().Exported() ||
		!exactRecursiveEmptyInterface(field.Type()) || !field.IsField() || field.Exported() || field.Embedded() {
		return nil
	}
	held := false
	for i := 0; i < layout.NumFields(); i++ {
		held = held || layout.Field(i) == field
	}
	if !held || len(parser.symbolAddresses) != 2 {
		return nil
	}
	for _, a := range parser.symbolAddresses {
		if a == nil || a.Op != token.AND || !types.Identical(p.Info.TypeOf(a), types.NewPointer(record)) {
			return nil
		}
	}
	q := &nativeParserSymbols{parser: parser, record: record, field: field,
		write: map[*ast.AssignStmt]nativeParserSymbolWrite{}, read: map[*ast.TypeAssertExpr]nativeParserSymbolRead{}}
	kinds := map[string]types.Type{}
	uses := 0
	for _, f := range p.Files {
		parents := parentNodes(f)
		for node := range ast.Preorder(f) {
			id, _ := node.(*ast.Ident)
			if id == nil || p.Info.Uses[id] != field {
				continue
			}
			s, _ := closedCallableParent(parents, id).(*ast.SelectorExpr)
			if !q.isField(s) || s.Sel != id {
				return nil // no named initializer or whole-field alias
			}
			d := ordinaryIteratorEnclosingDecl(parents, s)
			if d == nil || p.Info.Defs[d.Name] != parser.dispatch {
				return nil // Lexer does not write the grammar payload
			}
			switch use := closedCallableParent(parents, s).(type) {
			case *ast.TypeAssertExpr:
				if use.Type == nil || ast.Unparen(use.X) != s || !p.Info.Types[use.Type].IsType() ||
					!types.Identical(p.Info.TypeOf(use), p.Info.TypeOf(use.Type)) ||
					q.read[use].slot != nil {
					return nil
				}
				// Any comma-ok form needs its own exact handling.
				local, _ := closedCallableParent(parents, use).(*ast.AssignStmt)
				if local != nil && len(local.Lhs) != len(local.Rhs) {
					return nil
				}
				t := p.Info.TypeOf(use.Type)
				tag := nativeParserSymbolTag(p, t)
				if tag == "" || kinds[tag] != nil && !types.Identical(kinds[tag], t) {
					return nil
				}
				kinds[tag] = t
				q.read[use] = nativeParserSymbolRead{s, tag}
			case *ast.AssignStmt:
				if use.Tok != token.ASSIGN || len(use.Lhs) != 1 || len(use.Rhs) != 1 {
					return nil
				}
				left, _ := ast.Unparen(use.Lhs[0]).(*ast.SelectorExpr)
				if !q.isField(left) {
					return nil
				}
				write := q.write[use]
				if write.host == nil {
					write = q.writeSite(use, left, kinds)
					if write.host == nil {
						return nil
					}
					q.write[use] = write
				}
				if s != left && s != write.copy {
					return nil
				}
			default:
				return nil
			}
			uses++
		}
	}
	if uses == 0 || len(q.read) == 0 || len(q.write) == 0 || len(kinds) == 0 {
		return nil
	}
	var local *types.Var
	for _, w := range q.write {
		if local != nil && local != w.host {
			return nil
		}
		local = w.host
	}
	if local == nil {
		return nil
	}

	// This local is addressed only through other Go records in the
	// parser stack; its own binding never escapes.
	d := logicalDecl(p, parser.dispatch)
	if d == nil || d.Body == nil {
		return nil
	}
	for n := range ast.Preorder(d.Body) {
		if x, _ := n.(*ast.UnaryExpr); x != nil && x.Op == token.AND &&
			nativeVMWireStackRef(p, x.X, local) {
			return nil
		}
	}
	for tag, typ := range kinds {
		q.kinds = append(q.kinds, nativeParserSymbolVariant{typ, tag})
	}
	sort.Slice(q.kinds, func(i, j int) bool { return q.kinds[i].tag < q.kinds[j].tag })
	return q
}

func (q *nativeParserSymbols) isField(s *ast.SelectorExpr) bool {
	if s == nil {
		return false
	}
	p := q.parser.p
	match := p.Info.Selections[s]
	if match == nil || match.Kind() != types.FieldVal || len(match.Index()) != 1 ||
		match.Obj() != q.field || !types.Identical(match.Recv(), q.record) {
		return false
	}
	return types.Identical(p.Info.TypeOf(s.X), q.record)
}

func (q *nativeParserSymbols) writeSite(a *ast.AssignStmt, dest *ast.SelectorExpr,
	kinds map[string]types.Type) nativeParserSymbolWrite {
	p := q.parser.p
	host := ordinaryIteratorVariable(p.Info, dest.X)
	if host == nil || host.IsField() || host.Pkg() != p.Type || host.Parent() == p.Type.Scope() {
		return nativeParserSymbolWrite{}
	}
	rhs := a.Rhs[0]
	if s, _ := ast.Unparen(rhs).(*ast.SelectorExpr); q.isField(s) {
		return nativeParserSymbolWrite{host: host, rhs: rhs, copy: s}
	}
	if p.Info.Types[rhs].IsNil() && p.Info.TypeOf(rhs) == types.Typ[types.UntypedNil] {
		return nativeParserSymbolWrite{host: host, rhs: rhs, kind: "Nil"}
	}
	val := p.Info.TypeOf(rhs)
	tag := nativeParserSymbolTag(p, val)
	if tag == "" || kinds[tag] != nil && !types.Identical(kinds[tag], val) {
		return nativeParserSymbolWrite{}
	}
	kinds[tag] = val
	return nativeParserSymbolWrite{host: host, rhs: rhs, kind: tag}
}

func nativeParserSymbolTag(p *Package, t types.Type) string {
	if t == nil {
		return ""
	}
	x := types.Unalias(t)
	prefix := "Ref"
	if s, _ := x.(*types.Slice); s != nil {
		x = types.Unalias(s.Elem())
		if x == types.Typ[types.String] {
			return "Strings"
		}
		prefix = "Refs"
	}
	ptr, _ := x.(*types.Pointer)
	if ptr == nil {
		return ""
	}
	n, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if n == nil || n.Obj().Pkg() != p.Type || n.TypeArgs().Len() != 0 || n.Obj().Parent() != p.Type.Scope() {
		return ""
	}
	if _, ok := n.Underlying().(*types.Struct); !ok {
		return ""
	}
	return prefix + "_" + name(n.Obj().Name())
}

type nativeParserSymbolEmission struct {
	q       *nativeParserSymbols
	parser  *nativeParserInterfaceEmission
	onPanic func(Emitter, *ast.TypeAssertExpr, string) string
}

const nativeParserSymbolRust = "crate::go_parser_symbol::Value"

// The approved fallback for a mismatched dynamic assertion is the
// original Go runtime panic (or a per-site proof of impossibility).
// Merely matching the Rust source type never deletes that obligation.
func (q *nativeParserSymbols) finish(parser *nativeParserInterfaceEmission,
	ownsLayout func(*Package, *types.Named, *types.Var, []nativeParserSymbolVariant) bool,
	panics func(Emitter, *ast.TypeAssertExpr, string) string,
) *nativeParserSymbolEmission {
	if q == nil || parser == nil || parser.source != q.parser || ownsLayout == nil || panics == nil ||
		!ownsLayout(q.parser.p, q.record, q.field, append([]nativeParserSymbolVariant(nil), q.kinds...)) {
		return nil
	}
	return &nativeParserSymbolEmission{q, parser, panics}
}

func (q *nativeParserSymbolEmission) fieldType(e Emitter, decl *ast.Field) string {
	if q == nil || !q.parser.active(e) || decl == nil || len(decl.Names) != 1 || e.p.Info.Defs[decl.Names[0]] != q.q.field {
		return ""
	}
	return nativeParserSymbolRust
}

func (q *nativeParserSymbolEmission) readSlot(e Emitter, x *ast.SelectorExpr) string {
	return "(" + e.eval(x.X, q.q.record) + ")." + name(q.q.field.Name()) + ".clone()"
}

func (q *nativeParserSymbolEmission) assert(e Emitter, site *ast.TypeAssertExpr) string {
	if q == nil || !q.parser.active(e) {
		return ""
	}
	read := q.q.read[site]
	if read.slot == nil {
		return ""
	}
	input := q.readSlot(e, read.slot)
	fail := q.onPanic(e, site, "_g_mismatched_symbol")
	if fail == "" {
		return ""
	}
	return "match " + input + " { " + nativeParserSymbolRust + "::" + read.kind +
		"(_g_symbol) => _g_symbol, _g_mismatched_symbol => { " + fail + " } }"
}

func (q *nativeParserSymbolEmission) stmt(e Emitter, stmt *ast.AssignStmt) string {
	if q == nil || !q.parser.active(e) {
		return ""
	}
	write := q.q.write[stmt]
	if write.host == nil || e.slots[write.host] || e.arraySlots[write.host] {
		return ""
	}
	var value string
	switch {
	case write.copy != nil:
		value = q.readSlot(e, write.copy)
	case write.kind == "Nil":
		value = nativeParserSymbolRust + "::Nil"
	default:
		value = nativeParserSymbolRust + "::" + write.kind + "(" + e.eval(write.rhs, e.p.Info.TypeOf(write.rhs)) + ")"
	}
	return e.object(write.host, write.host.Name()) + "." + name(q.q.field.Name()) + " = " + value + ";\n"
}

func (q *nativeParserSymbolEmission) runtime(e Emitter) (path, decl string, contents []byte) {
	if q == nil || !q.parser.active(e) {
		return "", "", nil
	}
	var b strings.Builder
	b.WriteString("#[allow(non_camel_case_types)]\n#[derive(Clone, Debug, Default)]\npub enum Value {\n    #[default]\n    Nil,\n")
	for _, variant := range q.q.kinds {
		b.WriteString("    " + variant.tag + "(" + e.valueType(variant.t, q.q.parser.symbolAddresses[0]) + "),\n")
	}
	b.WriteString("}\n")
	return "src/go_parser_symbol.rs", "pub(crate) mod go_parser_symbol;\n", []byte(b.String())
}
