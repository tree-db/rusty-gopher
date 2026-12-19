package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const linkedIntListFeature = "checked generic linked List[int]"
const linkedIntListRustType = "crate::go_linked_int_list::List"

type linkedIntListPlan struct {
	pkg        *Package
	list, node *types.Named
	decls      map[*ast.TypeSpec]bool
	methods    map[*ast.FuncDecl]bool
	push, all  *types.Func
	calls      map[*ast.CallExpr]bool // true means Push, false means AllElements
	prints     map[*ast.CallExpr]bool
}

func listNamed(t types.Type) *types.Named {
	if t == nil {
		return nil
	}
	n, _ := types.Unalias(t).(*types.Named)
	return n
}

func listPointer(t types.Type) *types.Named {
	if t == nil {
		return nil
	}
	ptr, _ := types.Unalias(t).(*types.Pointer)
	if ptr == nil {
		return nil
	}
	return listNamed(ptr.Elem())
}

func listTypeArg(n *types.Named, orig *types.Named, arg types.Type) bool {
	return n != nil && n.Origin() == orig && n.TypeArgs().Len() == 1 && types.Identical(n.TypeArgs().At(0), arg)
}

func listParam(n *types.Named) *types.TypeParam {
	if n == nil || n.TypeParams().Len() != 1 ||
		!types.Identical(n.TypeParams().At(0).Constraint(), types.Universe.Lookup("any").Type()) {
		return nil
	}
	return n.TypeParams().At(0)
}

func listRecord(t *types.Named, count int) *types.Struct {
	s, ok := t.Underlying().(*types.Struct)
	if !ok || s.NumFields() != count {
		return nil
	}
	for i := 0; i < count; i++ {
		if s.Field(i).Embedded() || s.Field(i).Name() == "_" || s.Tag(i) != "" {
			return nil
		}
	}
	return s
}

func listIdent(info *types.Info, x ast.Expr) types.Object {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	return info.ObjectOf(id)
}

// Match a real direct field by its position in the previously checked
// two-field records, rather than by spelling. No promoted paths.
func listField(info *types.Info, x ast.Expr, index int) ast.Expr {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s != nil {
		sel := info.Selections[s]
		if sel != nil && sel.Kind() == types.FieldVal && len(sel.Index()) == 1 && sel.Index()[0] == index {
			return s.X
		}
	}
	return nil
}

func listAssign(s ast.Stmt, tok token.Token) (ast.Expr, ast.Expr) {
	a, ok := s.(*ast.AssignStmt)
	if !ok || a.Tok != tok || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	return a.Lhs[0], a.Rhs[0]
}

func (q *linkedIntListPlan) matchPush(d *ast.FuncDecl) bool {
	s := q.push.Type().(*types.Signature)
	if d == nil || d.Body == nil || len(d.Body.List) != 1 || s.Params().Len() != 1 || s.Results().Len() != 0 || s.Variadic() {
		return false
	}
	r := listPointer(s.Recv().Type())
	value := s.Params().At(0)
	if !listTypeArg(r, q.list, value.Type()) {
		return false
	}
	inf := q.pkg.Info
	head := func(x ast.Expr) bool { return listIdent(inf, listField(inf, x, 0)) == s.Recv() }
	tail := func(x ast.Expr) bool { return listIdent(inf, listField(inf, x, 1)) == s.Recv() }
	tailNext := func(x ast.Expr) bool { return tail(listField(inf, x, 0)) }
	newNode := func(x ast.Expr) bool {
		u, _ := ast.Unparen(x).(*ast.UnaryExpr)
		if u == nil || u.Op != token.AND {
			return false
		}
		lit, _ := ast.Unparen(u.X).(*ast.CompositeLit)
		if lit == nil || len(lit.Elts) != 1 || !listTypeArg(listNamed(inf.TypeOf(lit)), q.node, value.Type()) {
			return false
		}
		entry, _ := lit.Elts[0].(*ast.KeyValueExpr)
		return entry != nil && listIdent(inf, entry.Key) == inf.TypeOf(lit).Underlying().(*types.Struct).Field(1) &&
			listIdent(inf, entry.Value) == value
	}
	g, _ := d.Body.List[0].(*ast.IfStmt)
	if g == nil || g.Init != nil || len(g.Body.List) != 2 {
		return false
	}
	otherwise, _ := g.Else.(*ast.BlockStmt)
	b, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	if otherwise == nil || len(otherwise.List) != 2 || b == nil || b.Op != token.EQL ||
		!tail(b.X) || listIdent(inf, b.Y) != types.Universe.Lookup("nil") {
		return false
	}
	x, y := listAssign(g.Body.List[0], token.ASSIGN)
	u, v := listAssign(g.Body.List[1], token.ASSIGN)
	a, z := listAssign(otherwise.List[0], token.ASSIGN)
	w, k := listAssign(otherwise.List[1], token.ASSIGN)
	return head(x) && newNode(y) && tail(u) && head(v) && tailNext(a) && newNode(z) && tail(w) && tailNext(k)
}

func (q *linkedIntListPlan) matchAll(d *ast.FuncDecl) bool {
	s := q.all.Type().(*types.Signature)
	if d == nil || d.Body == nil || len(d.Body.List) != 3 || s.Params().Len() != 0 || s.Results().Len() != 1 {
		return false
	}
	ret, _ := s.Results().At(0).Type().(*types.Slice)
	if ret == nil || !listTypeArg(listPointer(s.Recv().Type()), q.list, ret.Elem()) {
		return false
	}
	inf := q.pkg.Info
	decl, _ := d.Body.List[0].(*ast.DeclStmt)
	if decl == nil {
		return false
	}
	g, _ := decl.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
		return false
	}
	v, _ := g.Specs[0].(*ast.ValueSpec)
	if v == nil || len(v.Names) != 1 || len(v.Values) != 0 || v.Names[0].Name == "_" {
		return false
	}
	out := inf.Defs[v.Names[0]]
	if out == nil || !types.Identical(out.Type(), ret) {
		return false
	}
	loop, _ := d.Body.List[1].(*ast.ForStmt)
	r, _ := d.Body.List[2].(*ast.ReturnStmt)
	if loop == nil || len(loop.Body.List) != 1 || r == nil || len(r.Results) != 1 || listIdent(inf, r.Results[0]) != out {
		return false
	}
	lhs, rhs := listAssign(loop.Init, token.DEFINE)
	cur, _ := listIdent(inf, lhs).(*types.Var)
	if cur == nil || cur.Name() == "_" || listIdent(inf, listField(inf, rhs, 0)) != s.Recv() ||
		!listTypeArg(listPointer(cur.Type()), q.node, ret.Elem()) {
		return false
	}
	cond, _ := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	x, y := listAssign(loop.Post, token.ASSIGN)
	if cond == nil || cond.Op != token.NEQ || listIdent(inf, cond.X) != cur ||
		listIdent(inf, cond.Y) != types.Universe.Lookup("nil") || listIdent(inf, x) != cur ||
		listIdent(inf, listField(inf, y, 0)) != cur {
		return false
	}
	x, y = listAssign(loop.Body.List[0], token.ASSIGN)
	call, _ := ast.Unparen(y).(*ast.CallExpr)
	return listIdent(inf, x) == out && call != nil && !call.Ellipsis.IsValid() && len(call.Args) == 2 &&
		listIdent(inf, call.Fun) == types.Universe.Lookup("append") && listIdent(inf, call.Args[0]) == out &&
		listIdent(inf, listField(inf, call.Args[1], 1)) == cur
}

func (c *Compiler) collectLinkedIntList() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] {
			continue // no foreign or Rust-exported List ABI
		}
		decls := map[*types.Named]*ast.TypeSpec{}
		methods := map[*types.Func]*ast.FuncDecl{}
		var ordered []*types.Named
		for _, f := range p.Files {
			if strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go") {
				continue
			}
			for _, decl := range f.Decls {
				switch a := decl.(type) {
				case *ast.GenDecl:
					if a.Tok != token.TYPE {
						continue
					}
					for _, raw := range a.Specs {
						spec := raw.(*ast.TypeSpec)
						if spec.TypeParams == nil || spec.Assign.IsValid() || spec.Name.Name == "_" {
							continue
						}
						if n := listNamed(p.Info.Defs[spec.Name].Type()); n != nil {
							decls[n] = spec
							ordered = append(ordered, n)
						}
					}
				case *ast.FuncDecl:
					fn, _ := p.Info.Defs[a.Name].(*types.Func)
					if fn != nil && a.Recv != nil {
						methods[fn.Origin()] = a
					}
				}
			}
		}
		for _, n := range ordered {
			t := listParam(n)
			st := listRecord(n, 2)
			if t == nil || st == nil || n.NumMethods() != 2 {
				continue
			}
			ptr := listPointer(st.Field(0).Type())
			if ptr == nil || !listTypeArg(ptr, ptr.Origin(), t) || !types.Identical(st.Field(0).Type(), st.Field(1).Type()) {
				continue
			}
			node := ptr.Origin()
			nt := listParam(node)
			row := listRecord(node, 2)
			if node == n || decls[node] == nil || node.Obj().Exported() || node.NumMethods() != 0 ||
				nt == nil || row == nil || !listTypeArg(listPointer(row.Field(0).Type()), node, nt) ||
				!types.Identical(row.Field(1).Type(), nt) {
				continue
			}
			q := &linkedIntListPlan{pkg: p, list: n, node: node}
			for i := 0; i < n.NumMethods(); i++ {
				m := n.Method(i).Origin()
				switch m.Name() {
				case "Push":
					q.push = m
				case "AllElements":
					q.all = m
				}
			}
			if q.push == nil || q.all == nil {
				continue
			}
			push, all := methods[q.push], methods[q.all]
			if !q.matchPush(push) || !q.matchAll(all) {
				c.bad(decls[n].Pos(), "unsupported", linkedIntListFeature+" requires exact typed Push and AllElements bodies")
			}
			if c.heapClasses == "" {
				c.bad(decls[n].Pos(), "unsupported", linkedIntListFeature+" requires the pinned heap append profile")
			}
			if c.linkedIntList != nil {
				c.bad(decls[n].Pos(), "unsupported", linkedIntListFeature+" admits one closed representation per module")
			}
			q.decls = map[*ast.TypeSpec]bool{decls[n]: true, decls[node]: true}
			q.methods = map[*ast.FuncDecl]bool{push: true, all: true}
			q.calls, q.prints = map[*ast.CallExpr]bool{}, map[*ast.CallExpr]bool{}
			c.linkedIntList = q
			c.usesSlice = true
			c.auditLinkedIntList(q)
		}
	}
}

func (q *linkedIntListPlan) owns(n *types.Named) bool {
	return n != nil && (n.Origin() == q.list || n.Origin() == q.node)
}

func (q *linkedIntListPlan) isIntList(t types.Type) bool {
	return listTypeArg(listNamed(t), q.list, types.Typ[types.Int])
}

func (c *Compiler) auditLinkedIntList(q *linkedIntListPlan) {
	p := q.pkg
	inf := p.Info
	allowed := map[ast.Node]bool{}
	var permit func(ast.Expr)
	permit = func(x ast.Expr) {
		allowed[x] = true
		if par, ok := x.(*ast.ParenExpr); ok {
			permit(par.X)
		}
	}
	permitType := func(x ast.Expr) {
		n, _ := ast.Unparen(x).(*ast.IndexExpr)
		if n != nil && q.isIntList(inf.TypeOf(n)) && listIdent(inf, n.X) == q.list.Obj() {
			permit(x)
			permit(n.X)
		}
	}
	local := func(x ast.Expr) bool {
		v, _ := listIdent(inf, x).(*types.Var)
		return v != nil && v.Name() != "_" && v.Pkg() == p.Type && v.Parent() != p.Type.Scope() && q.isIntList(v.Type())
	}
	permitValue := func(x ast.Expr) {
		if local(x) {
			permit(x)
		} else if lit, _ := ast.Unparen(x).(*ast.CompositeLit); lit != nil && len(lit.Elts) == 0 && q.isIntList(inf.TypeOf(lit)) {
			permit(x)
			permitType(lit.Type)
		}
	}
	validMethod := func(call *ast.CallExpr) (bool, bool) {
		sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel == nil || !local(sel.X) || call.Ellipsis.IsValid() {
			return false, false
		}
		s := inf.Selections[sel]
		if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 {
			return false, false
		}
		fn, _ := s.Obj().(*types.Func)
		if fn == nil {
			return false, false
		}
		switch fn.Origin() {
		case q.push:
			if len(call.Args) == 1 {
				t := inf.TypeOf(call.Args[0])
				return true, types.Identical(t, types.Typ[types.Int]) || types.Identical(t, types.Typ[types.UntypedInt])
			}
		case q.all:
			return false, len(call.Args) == 0
		}
		return false, false
	}
	// Local headers are ordinary Go values. Do not open an ABI via
	// callbacks, method values, pointers to headers, or node access.
	for _, file := range p.Files {
		if strings.HasSuffix(c.fs.File(file.Pos()).Name(), "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			f, _ := decl.(*ast.FuncDecl)
			if f == nil || q.methods[f] || f.Body == nil || f.Recv != nil || f.Type.TypeParams != nil {
				continue
			}
			ast.Inspect(f.Body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
					return false
				case *ast.AssignStmt:
					if (x.Tok == token.DEFINE || x.Tok == token.ASSIGN) && len(x.Lhs) == 1 && len(x.Rhs) == 1 && local(x.Lhs[0]) {
						permit(x.Lhs[0])
						permitValue(x.Rhs[0])
					}
				case *ast.ValueSpec:
					if len(x.Names) == 1 && local(x.Names[0]) && len(x.Values) <= 1 {
						permit(x.Names[0])
						if x.Type != nil {
							permitType(x.Type)
						}
						if len(x.Values) == 1 {
							permitValue(x.Values[0])
						}
					}
				case *ast.CallExpr:
					if push, valid := validMethod(x); valid {
						q.calls[x] = push
						permit(ast.Unparen(x.Fun).(*ast.SelectorExpr).X)
					}
				case *ast.ExprStmt:
					call, _ := ast.Unparen(x.X).(*ast.CallExpr)
					if call == nil || call.Ellipsis.IsValid() || len(call.Args) < 1 || len(call.Args) > 2 {
						break
					}
					f := c.standardImportedFunc(p, call)
					if !c.standardFmtErrors || f == nil || f.Pkg().Path() != "fmt" ||
						f != f.Pkg().Scope().Lookup("Println") {
						break
					}
					last := len(call.Args) - 1
					if last == 1 && (!goStr(inf.TypeOf(call.Args[0])) || inf.Types[call.Args[0]].Value == nil) {
						break
					}
					inner, _ := ast.Unparen(call.Args[last]).(*ast.CallExpr)
					if inner != nil {
						push, valid := validMethod(inner)
						if valid && !push {
							q.prints[call] = true
						}
					}
				}
				return true
			})
		}
	}
	for _, file := range p.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.TypeSpec:
				return !q.decls[x]
			case *ast.FuncDecl:
				return !q.methods[x]
			case ast.Expr:
				if allowed[x] {
					return true
				}
				obj, _ := listIdent(inf, x).(*types.TypeName)
				if obj != nil && q.owns(listNamed(obj.Type())) ||
					q.owns(listNamed(inf.TypeOf(x))) || q.owns(listPointer(inf.TypeOf(x))) {
					c.bad(x.Pos(), "unsupported", linkedIntListFeature+" admits only local int headers, shallow copies and direct methods")
				}
			}
			return true
		})
	}
}

func (e Emitter) linkedIntListType(t types.Type) bool {
	q := e.c.linkedIntList
	return q != nil && e.p == q.pkg && q.isIntList(t)
}

func (e Emitter) linkedIntListCall(n *ast.CallExpr) string {
	q := e.c.linkedIntList
	if q == nil {
		return ""
	}
	push, ok := q.calls[n]
	if !ok {
		return ""
	}
	id := ast.Unparen(ast.Unparen(n.Fun).(*ast.SelectorExpr).X).(*ast.Ident)
	receiver := e.object(e.p.Info.Uses[id], id.Name)
	if push {
		// The receiver is a direct, nonescaping local place. Evaluate the
		// argument before borrowing it mutably.
		return "{ let _g_linked_list_arg = " + e.eval(n.Args[0], types.Typ[types.Int]) + "; " +
			receiver + ".push(_g_linked_list_arg); }"
	}
	return receiver + ".all_elements()"
}

func (e Emitter) linkedIntListPrint(n *ast.ExprStmt) string {
	q := e.c.linkedIntList
	call, _ := ast.Unparen(n.X).(*ast.CallExpr)
	if q == nil || !q.prints[call] {
		return ""
	}
	e.c.usesIntSliceTestDisplay = true
	prefix, args := "", ""
	if len(call.Args) == 2 {
		prefix = "let _g_list_head = " + e.eval(call.Args[0], types.Typ[types.String]) + "; "
		args = "_g_list_head, "
	}
	return "{ " + prefix + "let _g_list_items = " + e.eval(call.Args[len(call.Args)-1], nil) +
		"; let mut _g_list_bytes = Vec::new(); crate::go_slice::append_test_int_slice(&mut _g_list_bytes, &_g_list_items); " +
		"crate::go_string::line(&[" + args + "crate::go_string::Str::new(&_g_list_bytes)]); }\n"
}

func (c *Compiler) emitLinkedIntList(top *strings.Builder) {
	if c.linkedIntList != nil {
		top.WriteString("mod go_linked_int_list;\n")
		c.files["src/go_linked_int_list.rs"] = []byte(linkedIntListRuntime)
	}
}

const linkedIntListRuntime = `
use std::cell::RefCell;
use std::rc::Rc;
use crate::go_slice::Slice;

type Link = Option<Rc<RefCell<Node>>>;

struct Node {
    next: Link,
    value: i64,
}

impl Drop for Node {
    fn drop(&mut self) {
        // Collapse the unique prefix without recursive Rc destruction. At
        // a shared node release only our edge; that node's actual last
        // owner will invoke this same teardown later. Nothing in this
        // closed, single-threaded representation can clone a link here.
        let mut rest = self.next.take();
        while let Some(rc) = rest {
            match Rc::try_unwrap(rc) {
                Ok(cell) => {
                    let mut node = cell.into_inner();
                    rest = node.next.take();
                    // node's destructor now sees None, so each loop
                    // iteration has constant destructor stack depth.
                }
                Err(_) => break,
            }
        }
    }
}

// Like a Go List struct, cloning the header copies the two pointers.
// It does not clone the pointed-to nodes or detach their mutable links.
#[derive(Clone, Default)]
pub(crate) struct List {
    head: Link,
    tail: Link,
}

impl List {
    pub(crate) fn push(&mut self, value: i64) {
        let node = Some(Rc::new(RefCell::new(Node { next: None, value })));
        if let Some(tail) = self.tail.as_ref() {
            tail.borrow_mut().next = node.clone();
        } else {
            self.head = node.clone();
        }
        self.tail = node;
    }

    pub(crate) fn all_elements(&self) -> Slice<i64> {
        let mut result = Slice::default();
        let mut current = self.head.clone();
        while let Some(rc) = current {
            let node = rc.borrow();
            result = result.append_values(vec![node.value], 8, false);
            current = node.next.clone();
        }
        result
    }
}
`
