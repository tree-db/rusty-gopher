package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

type nativeCLIOutputModes struct {
	flags       *preparedNativeCLIFlagSelection
	print       *nativeCLIPrintSource
	pkg         *Package
	owner       *types.Named
	recv, opts  *types.Var
	run, create *ast.FuncDecl
	copyModes   *ast.AssignStmt
	ctor        *ast.CompositeLit
	dest, from  [7]*ast.SelectorExpr
	types       [7]types.Type
	live        map[*ast.SelectorExpr]bool // true for the known real writes, false for reads
}

func nativeCLIOutputOptionField(p *Package, x ast.Expr, opts *types.Var, field *types.Var) *ast.SelectorExpr {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil || opts == nil || field == nil || nativeInputUse(p, s.X) != opts {
		return nil
	}
	sel := p.Info.Selections[s]
	if sel == nil || sel.Kind() != types.FieldVal || sel.Indirect() || len(sel.Index()) != 1 || 
		sel.Obj() != field || p.Info.Uses[s.Sel] != field || !types.Identical(sel.Recv(), opts.Type()) {
		return nil
	}
	return s
}

func nativeCLIOutputFieldByName(r *types.Struct, name string) *types.Var {
	if r != nil {
		for i := 0; i < r.NumFields(); i++ {
			if f := r.Field(i); f.Name() == name && !f.Embedded() {
				return f
			}
		}
	}
	return nil
}

func prepareNativeCLIOutputModes(flags *preparedNativeCLIFlagSelection, print *nativeCLIPrintSource) *nativeCLIOutputModes {
	if flags == nil || flags.compiler == nil || flags.position == nil || flags.position.source == nil || 
		print == nil || print.pkg == nil || print.plan == nil || print.recv == nil || print.create == nil {
		return nil
	}
	src, p := flags.position.source, print.pkg
	if src.pkg != p || src.options == nil || src.run == nil || src.call == nil || src.address == nil || 
		p.Info == nil || p.Type == nil || p.ForTest != "" || flags.compiler.pkgs[p.ImportPath] != p {
		return nil
	}
	run := logicalDecl(p, src.run)
	create := print.plan.factories[print.ops.create]
	if run == nil || run.Body == nil || len(run.Body.List) < 6 || run.Recv == nil || len(run.Recv.List) != 1 || 
		len(run.Recv.List[0].Names) != 1 || create == nil || create.Body == nil {
		return nil
	}
	recv := nativeInputDef(p, run.Recv.List[0].Names[0])
	if recv == nil || !types.Identical(recv.Type(), print.recv.Type()) {
		return nil
	}
	owner := privateMarshalDirectPtr(recv.Type(), p.Type)
	options, _ := types.Unalias(src.options.Type()).(*types.Named)
	if owner == nil || options == nil || options.Obj().Pkg() != p.Type {
		return nil
	}
	opts, _ := options.Underlying().(*types.Struct)
	fields, _ := owner.Underlying().(*types.Struct)
	if opts == nil || fields == nil {
		return nil
	}
	b := run.Body.List
	parse, _ := b[1].(*ast.AssignStmt)
	guard, _ := b[2].(*ast.IfStmt)
	help, _ := b[3].(*ast.IfStmt)
	version, _ := b[4].(*ast.IfStmt)
	copyModes, _ := b[5].(*ast.AssignStmt)
	if parse == nil || parse.Tok != token.ASSIGN || len(parse.Lhs) != 2 || len(parse.Rhs) != 1 || 
		ast.Unparen(parse.Rhs[0]) != src.call || guard == nil || guard.Init != nil || guard.Else != nil || 
		!nativeCLIOutputPropagateParseFailure(p, guard, nativeInputUse(p, parse.Lhs[1])) || 
		!nativeCLIOutputEarlyReturn(p, help, src.options, nativeCLIOutputFieldByName(opts, "Help")) || 
		!nativeCLIOutputEarlyReturn(p, version, src.options, nativeCLIOutputFieldByName(opts, "Version")) || 
		copyModes == nil || copyModes.Tok != token.ASSIGN || len(copyModes.Lhs) != 7 || len(copyModes.Rhs) != 7 {
		return nil
	}
	q := &nativeCLIOutputModes{flags:flags, print:print, pkg:p, owner:owner, recv:recv, opts:src.options,
		run:run, create:create, copyModes:copyModes, live:map[*ast.SelectorExpr]bool{}}
	old := [...]string{"outputRaw", "outputRaw0", "outputJoin", "outputCompact", "outputIndent", "outputTab", "outputYAML"}
	option := [...]string{"OutputRaw", "OutputRaw0", "OutputJoin", "OutputCompact", "OutputIndent", "OutputTab", "OutputYAML"}
	role := map[*types.Var]int{}
	uses := map[*ast.Ident]bool{}
	for i, name := range old {
		field := nativeCLIOutputFieldByName(fields, name)
		value := nativeCLIOutputFieldByName(opts, option[i])
		want := types.Type(types.Typ[types.Bool])
		if i == 4 {
			want = types.NewPointer(types.Typ[types.Int])
		}
		if field == nil || value == nil || field.Pkg() != p.Type || value.Pkg() != p.Type || 
			!types.Identical(field.Type(), want) || !types.Identical(value.Type(), want) {
			return nil
		}
		q.dest[i] = nativeCLIPrintField(p, copyModes.Lhs[i], recv, field)
		q.from[i] = nativeCLIOutputOptionField(p, copyModes.Rhs[i], q.opts, value)
		q.types[i] = want
		if q.dest[i] == nil || q.from[i] == nil || p.Info.Uses[q.dest[i].Sel] != field {
			return nil
		}
		role[field] = i+1
		q.live[q.dest[i]], uses[q.dest[i].Sel] = true, true
	}
	sep := nativeCLIOutputFieldByName(fields, "outputYAMLSeparator")
	if sep == nil || sep != print.ops.separator || !types.Identical(sep.Type(), types.Typ[types.Bool]) || 
		p.Info.Uses[q.dest[1].Sel] != print.ops.raw0 || p.Info.Uses[q.dest[2].Sel] != print.ops.join || 
		p.Info.Uses[q.dest[6].Sel] != print.ops.yaml {
		return nil
	}
	role[sep] = 8
	for i, node := range print.flags {
		if node == nil || uses[node.Sel] {
			return nil
		}
		f, _ := p.Info.Uses[node.Sel].(*types.Var)
		if role[f] == 0 || nativeCLIPrintField(p, node, print.recv, f) != node {
			return nil
		}
		q.live[node], uses[node.Sel] = i == 1, true
	}
	if !q.modeReads(run, recv, role, uses, true, 1) || create.Recv == nil || len(create.Recv.List) != 1 || 
		len(create.Recv.List[0].Names) != 1 || 
		!q.modeReads(create, nativeInputDef(p, create.Recv.List[0].Names[0]), role, uses, false, 10) {
		return nil
	}
	for id, obj := range p.Info.Uses {
		f, _ := obj.(*types.Var)
		if role[f] != 0 && !uses[id] {
			return nil
		}
	}
	// The launcher has one real receiver literal. It leaves these modes and
	// separator at the Go zeros. No positional literal can set a hidden field.
	for _, file := range p.Files {
		for node := range ast.Preorder(file) {
			lit, _ := node.(*ast.CompositeLit)
			if lit == nil || !types.Identical(p.Info.TypeOf(lit), owner) {
				continue
			}
			if q.ctor != nil {
				return nil
			}
			for _, v := range lit.Elts {
				pair, _ := v.(*ast.KeyValueExpr)
				if pair == nil {
					return nil
				}
				id := nativeInputIdent(pair.Key)
				f, _ := p.Info.Uses[id].(*types.Var)
				if f == nil || role[f] != 0 {
					return nil
				}
			}
			q.ctor = lit
		}
	}
	if q.ctor == nil {
		return nil
	}
	return q
}

func nativeCLIOutputPropagateParseFailure(p *Package, guard *ast.IfStmt, status *types.Var) bool {
	if status == nil || !goError(status.Type()) || len(guard.Body.List) != 1 || 
		!nativeCLIProcessNotNil(p, guard.Cond, status) {
		return false
	}
	ret := nativeCLIProcessPlainReturn(guard.Body.List[0])
	a, _ := ast.Unparen(ret).(*ast.UnaryExpr)
	if a == nil || a.Op != token.AND {
		return false
	}
	lit, _ := ast.Unparen(a.X).(*ast.CompositeLit)
	return lit != nil && len(lit.Elts) == 1 && nativeInputUse(p, lit.Elts[0]) == status && 
		types.AssignableTo(p.Info.TypeOf(a), types.Universe.Lookup("error").Type())
}

func nativeCLIOutputEarlyReturn(p *Package, body *ast.IfStmt, opts *types.Var, flag *types.Var) bool {
	return body != nil && body.Init == nil && body.Else == nil && len(body.Body.List)>0 && 
		nativeCLIOutputOptionField(p, body.Cond, opts, flag) != nil && 
		nativeCLIProcessBuiltin(p, nativeCLIProcessPlainReturn(body.Body.List[len(body.Body.List)-1]), "nil")
}

func (q *nativeCLIOutputModes) modeReads(d *ast.FuncDecl, recv *types.Var,
	role map[*types.Var]int, seen map[*ast.Ident]bool, indentationOnly bool, want int,
) bool {
	if recv == nil || !types.Identical(recv.Type(), q.recv.Type()) {
		return false
	}
	p := q.pkg
	parents := parentNodes(d)
	count := 0
	for n := range ast.Preorder(d.Body) {
		x, _ := n.(*ast.SelectorExpr)
		if x == nil || seen[x.Sel] {
			continue
		}
		f, _ := p.Info.Uses[x.Sel].(*types.Var)
		if role[f] == 0 {
			continue
		}
		if nativeCLIPrintField(p, x, recv, f) != x {
			return false
		}
		parent := parents[x]
		var allowed bool
		if indentationOnly {
			a, _ := parent.(*ast.AssignStmt)
			guard, _ := parents[a].(*ast.IfStmt)
			allowed = role[f] == 5 && a != nil && a.Tok == token.DEFINE && len(a.Rhs) == 1 && 
				a.Rhs[0] == x && guard != nil && guard.Init == a
		} else {
			// In createMarshaler these are conditions, the optional-indent
			// short binding, existing encoder/YAML call arguments, or the
			// existing raw carrier's immutable checkNul initializer.
			switch next := parent.(type) {
			case *ast.IfStmt:
				allowed = next.Cond == x
			case *ast.BinaryExpr:
				allowed = next.Op == token.LOR
			case *ast.AssignStmt:
				guard, _ := parents[next].(*ast.IfStmt)
				allowed = role[f] == 5 && next.Tok == token.DEFINE && len(next.Rhs) == 1 && next.Rhs[0] == x && 
					guard != nil && guard.Init == next
			case *ast.CallExpr:
				for _, arg := range next.Args {
					allowed = allowed || arg == x
				}
			case *ast.CompositeLit:
				addr, _ := parents[next].(*ast.UnaryExpr)
				box := q.print.plan.boxes[addr]
				allowed = role[f] == 2 && addr != nil && addr.Op == token.AND && box.fn != nil && 
					len(next.Elts) == 2 && next.Elts[1] == x
			}
		}
		if !allowed {
			return false
		}
		q.live[x], seen[x.Sel] = false, true
		count++
	}
	return count == want
}

type preparedNativeCLIOutputModes struct {
	source *nativeCLIOutputModes
	flags *nativeCLIFlagSelectionRender
	out *preparedNativeProcessOutputFields
	exit *nativeCLIExitStatus
}

func (q *nativeCLIOutputModes) afterStartup(e Emitter, flags *nativeCLIFlagSelectionRender,
	out *preparedNativeProcessOutputFields, exit *nativeCLIExitStatus, ownsRealStatus func(*nativeCLIExitStatus) bool,
) *preparedNativeCLIOutputModes {
	if q == nil || flags == nil || flags.source != q.flags || !flags.matches(e) || flags.io == nil || 
		out == nil || out.process != flags.io.process || !out.sameInstalled(e.c, flags.start) || 
		out.owner != q.owner || exit == nil || exit.input == nil || exit.input.pkg != q.pkg || exit.b.print != q.print.method || 
		exit.b.slot != q.print.ops.status || exit.checkLive == nil || ast.Unparen(exit.checkLive.X) != q.print.statusRead || 
		exit.falsy != q.print.exitAssign[0] || exit.ok != q.print.exitAssign[1] || !exit.exactStatusFieldUses() || 
		ownsRealStatus == nil || !ownsRealStatus(exit) {
		return nil
	}
	// The candidate zero aggregate must be the actual linked launcher, not
	// another value of an equal Go named type.
	start := out.process.argv.entry.startFile
	found := false
	for n := range ast.Preorder(start) {
		if n == q.ctor {
			found = true
			break
		}
	}
	if !found {
		return nil
	}
	return &preparedNativeCLIOutputModes{q, flags, out, exit}
}

func (r *preparedNativeCLIOutputModes) ownsMode(e Emitter, p *Package, s *ast.SelectorExpr, write bool) bool {
	if r == nil || p != r.source.pkg || !r.flags.matches(e) || !r.out.sameInstalled(e.c, r.flags.start) {
		return false
	}
	isWrite, yes := r.source.live[s]
	return yes && isWrite == write
}

func (r *preparedNativeCLIOutputModes) ownsStatus(e Emitter, p *Package, read *ast.SelectorExpr,
	stores [2]*ast.AssignStmt, values [2]*ast.UnaryExpr,
) bool {
	if r == nil || p != r.source.pkg || !r.flags.matches(e) || !r.out.sameInstalled(e.c, r.flags.start) {
		return false
	}
	q := r.source.print
	return read == q.statusRead && stores == q.exitAssign && values == q.exitValues && 
		stores[0] == r.exit.falsy && stores[1] == r.exit.ok
}

// Evaluate all seven original RHS values before the first field write.
// The indentation value is the live *int header. It is neither dereferenced
// here nor flattened into an option default. Real field stores are provided
// by the launcher/receiver emitter for these exact physical selectors.
func (r *preparedNativeCLIOutputModes) renderCopy(e Emitter, n *ast.AssignStmt,
	read func(Emitter, *ast.SelectorExpr, types.Type) string,
	store func(Emitter, *ast.SelectorExpr, string) string,
) string {
	if r == nil || n != r.source.copyModes || read == nil || store == nil || 
		!r.flags.matches(e) || !r.out.sameInstalled(e.c, r.flags.start) {
		return ""
	}
	q := r.source
	lines := make([]string, 0, 14)
	for i, from := range q.from {
		value := read(e, from, q.types[i])
		if value == "" {
			return ""
		}
		lines = append(lines, "let _g_output_opt_"+strconv.Itoa(i)+" = "+value+";")
	}
	for i, to := range q.dest {
		s := store(e, to, "_g_output_opt_"+strconv.Itoa(i))
		if s == "" {
			return ""
		}
		lines = append(lines, s+";")
	}
	return "{\n"+strings.Join(lines, "\n")+"\n}\n"
}
