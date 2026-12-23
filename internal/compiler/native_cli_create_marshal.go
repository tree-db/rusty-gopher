package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

type nativeCLICreateMarshalSource struct {
	modes *nativeCLIOutputModes
	plan *privateMarshalPlan
	decl *ast.FuncDecl
	body *types.Func
	recv, pointer, encoder *types.Var
	yamlCtor, encoderCtor *ast.CallExpr
	yamlBox, jsonBox ast.Expr
	rawBox *ast.UnaryExpr
	unpack *ast.StarExpr
	conditions [6]*ast.SelectorExpr
	indent [2]*ast.SelectorExpr
	tabArg, rawArg *ast.SelectorExpr
}

func nativeCLICreateMarshalLocalCall(p *Package, x ast.Expr, fn *types.Func, count int) *ast.CallExpr {
	if fn == nil || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() {
		return nil
	}
	c, _ := ast.Unparen(x).(*ast.CallExpr)
	if c == nil || c.Ellipsis.IsValid() || len(c.Args) != count {
		return nil
	}
	id := nativeInputIdent(c.Fun)
	if id == nil || p.Info.Uses[id] != fn {
		return nil
	}
	return c
}

func nativeCLICreateMarshalMode(m *nativeCLIOutputModes, x ast.Expr, field int, recv *types.Var) *ast.SelectorExpr {
	f, _ := m.pkg.Info.Uses[m.dest[field].Sel].(*types.Var)
	s := nativeCLIPrintField(m.pkg, x, recv, f)
	if writes, seen := m.live[s]; s == nil || !seen || writes {
		return nil
	}
	return s
}

func nativeCLICreateMarshalInt(p *Package, x ast.Expr, want int64) bool {
	c := p.Info.Types[x].Value
	if c == nil || c.Kind() != constant.Int {
		return false
	}
	got, ok := constant.Int64Val(c)
	return ok && got == want
}

func nativeCLICreateMarshalAssign(p *Package, stmt ast.Stmt, dst *types.Var) ast.Expr {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 || nativeInputUse(p, a.Lhs[0]) != dst {
		return nil
	}
	return a.Rhs[0]
}

// Pure readiness for the real factory called once by printValues. Keep the
// live YAML branch, true indentation precedence, both independent tab
// reads, short-circuit raw/outputRaw0/outputJoin and the original boxed
// pointer in each alternative.
func prepareNativeCLICreateMarshal(m *nativeCLIOutputModes, yaml, encoder *types.Func,
	raw *types.Named,
) *nativeCLICreateMarshalSource {
	if m == nil || m.print == nil || m.print.plan == nil || m.create == nil || 
		m.create.Recv == nil || len(m.create.Recv.List) != 1 || len(m.create.Recv.List[0].Names) != 1 || 
		m.create.Body == nil || len(m.create.Body.List) != 6 || yaml == nil || encoder == nil || raw == nil {
		return nil
	}
	p, plan, d := m.pkg, m.print.plan, m.create
	method, _ := p.Info.Defs[d.Name].(*types.Func)
	recv := nativeInputDef(p, d.Recv.List[0].Names[0])
	if method == nil || method != m.print.ops.create || plan.factories[method] != d || 
		recv == nil || !types.Identical(recv.Type(), m.recv.Type()) || plan.receivers[raw] == nil {
		return nil
	}
	q := &nativeCLICreateMarshalSource{modes:m, plan:plan, decl:d, body:method, recv:recv}
	b := d.Body.List
	first, _ := b[0].(*ast.IfStmt)
	if first == nil || first.Init != nil || first.Else != nil || len(first.Body.List) != 1 {
		return nil
	}
	q.conditions[0] = nativeCLICreateMarshalMode(m, first.Cond, 6, recv)
	q.yamlBox = nativeCLIProcessPlainReturn(first.Body.List[0])
	q.yamlCtor = nativeCLICreateMarshalLocalCall(p, q.yamlBox, yaml, 1)
	if q.conditions[0] == nil || q.yamlCtor == nil || plan.boxes[ast.Unparen(q.yamlBox)].fn == nil {
		return nil
	}
	q.indent[0] = nativeCLICreateMarshalMode(m, q.yamlCtor.Args[0], 4, recv)
	def := nativeCLIProcessShort(b[1], 1)
	if q.indent[0] == nil || def == nil || !nativeCLICreateMarshalInt(p, def.Rhs[0], 2) {
		return nil
	}
	n := nativeInputDef(p, def.Lhs[0])
	compact, _ := b[2].(*ast.IfStmt)
	if n == nil || !types.Identical(n.Type(), types.Typ[types.Int]) || compact == nil || 
		compact.Init != nil || len(compact.Body.List) != 1 || 
		!nativeCLICreateMarshalInt(p, nativeCLICreateMarshalAssign(p, compact.Body.List[0], n), 0) {
		return nil
	}
	q.conditions[1] = nativeCLICreateMarshalMode(m, compact.Cond, 3, recv)
	tabs, _ := compact.Else.(*ast.IfStmt)
	if q.conditions[1] == nil || tabs == nil || tabs.Init != nil || len(tabs.Body.List) != 1 || 
		!nativeCLICreateMarshalInt(p, nativeCLICreateMarshalAssign(p, tabs.Body.List[0], n), 1) {
		return nil
	}
	q.conditions[2] = nativeCLICreateMarshalMode(m, tabs.Cond, 5, recv)
	indent, _ := tabs.Else.(*ast.IfStmt)
	if q.conditions[2] == nil || indent == nil || indent.Else != nil || len(indent.Body.List) != 1 {
		return nil
	}
	bind := nativeCLIProcessShort(indent.Init, 1)
	if bind == nil {
		return nil
	}
	q.indent[1] = nativeCLICreateMarshalMode(m, bind.Rhs[0], 4, recv)
	q.pointer = nativeInputDef(p, bind.Lhs[0])
	q.unpack, _ = ast.Unparen(nativeCLICreateMarshalAssign(p, indent.Body.List[0], n)).(*ast.StarExpr)
	if q.indent[1] == nil || q.pointer == nil || q.unpack == nil || 
		!types.Identical(q.pointer.Type(), types.NewPointer(types.Typ[types.Int])) || 
		!nativeCLIProcessNotNil(p, indent.Cond, q.pointer) || nativeInputUse(p, q.unpack.X) != q.pointer {
		return nil
	}
	make := nativeCLIProcessShort(b[3], 1)
	if make == nil {
		return nil
	}
	q.encoder = nativeInputDef(p, make.Lhs[0])
	q.encoderCtor = nativeCLICreateMarshalLocalCall(p, make.Rhs[0], encoder, 2)
	if q.encoder == nil || q.encoderCtor == nil || nativeInputUse(p, q.encoderCtor.Args[1]) != n {
		return nil
	}
	q.tabArg = nativeCLICreateMarshalMode(m, q.encoderCtor.Args[0], 5, recv)
	choose, _ := b[4].(*ast.IfStmt)
	if q.tabArg == nil || choose == nil || choose.Init != nil || choose.Else != nil || len(choose.Body.List) != 1 {
		return nil
	}
	second, _ := ast.Unparen(choose.Cond).(*ast.BinaryExpr)
	if second == nil || second.Op != token.LOR {
		return nil
	}
	one, _ := ast.Unparen(second.X).(*ast.BinaryExpr)
	if one == nil || one.Op != token.LOR {
		return nil
	}
	for i, x := range []ast.Expr{one.X, one.Y, second.Y} {
		q.conditions[i+3] = nativeCLICreateMarshalMode(m, x, i, recv)
		if q.conditions[i+3] == nil {
			return nil
		}
	}
	q.rawBox, _ = ast.Unparen(nativeCLIProcessPlainReturn(choose.Body.List[0])).(*ast.UnaryExpr)
	if q.rawBox == nil || q.rawBox.Op != token.AND || plan.boxes[q.rawBox].owner != raw {
		return nil
	}
	rawLit, _ := ast.Unparen(q.rawBox.X).(*ast.CompositeLit)
	if rawLit == nil || len(rawLit.Elts) != 2 || nativeInputUse(p, rawLit.Elts[0]) != q.encoder {
		return nil
	}
	q.rawArg = nativeCLICreateMarshalMode(m, rawLit.Elts[1], 1, recv)
	q.jsonBox = ast.Unparen(nativeCLIProcessPlainReturn(b[5]))
	encoderBox := plan.boxes[q.jsonBox]
	yamlBox := plan.boxes[ast.Unparen(q.yamlBox)]
	if q.rawArg == nil || nativeInputUse(p, q.jsonBox) != q.encoder || encoderBox.fn == nil || 
		!types.Identical(q.encoder.Type(), types.NewPointer(encoderBox.owner)) || 
		encoderBox.owner == raw || yamlBox.owner == raw || yamlBox.owner == encoderBox.owner {
		return nil
	}
	return q
}

type nativeCLICreateMarshalAuthorities struct {
	encoderCtor func(*Package, *ast.CallExpr, *types.Var) bool
	yamlCtor func(*Package, *ast.CallExpr, ast.Expr) bool
	rawBox func(*Package, *ast.UnaryExpr, *types.Var) bool
	indent func(*Package, *ast.StarExpr, *types.Var) bool
}

type preparedNativeCLICreateMarshal struct {
	source *nativeCLICreateMarshalSource
	modes *preparedNativeCLIOutputModes
	writers *preparedNativeCLIMarshalWriterBodies
}

func (q *nativeCLICreateMarshalSource) finish(e Emitter, m *preparedNativeCLIOutputModes,
	writers *preparedNativeCLIMarshalWriterBodies, a nativeCLICreateMarshalAuthorities,
) *preparedNativeCLICreateMarshal {
	if q == nil || m == nil || m.source != q.modes || !m.flags.matches(e) || !m.out.sameInstalled(e.c, m.flags.start) || 
		!writers.matches(e.c, m.flags.start, q.modes.pkg) || writers.origin.create != q ||
		writers.origin.source.process != m.out ||
		a.encoderCtor == nil || a.yamlCtor == nil || a.rawBox == nil || a.indent == nil || 
		!a.encoderCtor(q.modes.pkg, q.encoderCtor, q.encoder) || !a.yamlCtor(q.modes.pkg, q.yamlCtor, q.yamlBox) || 
		!a.rawBox(q.modes.pkg, q.rawBox, q.encoder) || !a.indent(q.modes.pkg, q.unpack, q.pointer) {
		return nil
	}
	return &preparedNativeCLICreateMarshal{q, m, writers}
}

// Emitter values use the same expression emitters and private Marshal
// constructors as their checked Go sites. The runtime keeps the original
// branch/side-effect schedule, without moving YAML behind JSON setup.
type nativeCLICreateMarshalRenderers struct {
	flag func(*ast.SelectorExpr, string) string
	pointer func(*ast.SelectorExpr, string) string
	nonnilDeref func(*ast.StarExpr, string) string
	yaml func(*ast.CallExpr, ast.Expr, string) string
	newEncoder func(*ast.CallExpr, string, string) string
	rawMarshaler func(*ast.UnaryExpr, string, string) string
	jsonMarshaler func(ast.Expr, string) string
}

func (m *preparedNativeCLICreateMarshal) renderBody(e Emitter, d *ast.FuncDecl, cli string,
	r nativeCLICreateMarshalRenderers,
) string {
	if m == nil || d != m.source.decl || cli == "" || !m.modes.flags.matches(e) || 
		!m.modes.out.sameInstalled(e.c, m.modes.flags.start) ||
		!m.writers.matches(e.c, m.modes.flags.start, e.p) || m.writers.origin.create != m.source || 
		r.flag == nil || r.pointer == nil || r.nonnilDeref == nil || r.yaml == nil || 
		r.newEncoder == nil || r.rawMarshaler == nil || r.jsonMarshaler == nil {
		return ""
	}
	q := m.source
	const o = "_g_selected_cli"
	out := []struct{n, params, body string}{
		{"yaml", o, r.flag(q.conditions[0], o)},
		{"yaml_indent", o, r.pointer(q.indent[0], o)},
		{"yaml_marshaler", "_g_indent_ptr", r.yaml(q.yamlCtor, q.yamlBox, "_g_indent_ptr")},
		{"compact", o, r.flag(q.conditions[1], o)},
		{"tab_at_choice", o, r.flag(q.conditions[2], o)},
		{"standard_indent", o, r.pointer(q.indent[1], o)},
		{"if_non_nil", "_g_indent_ptr", r.nonnilDeref(q.unpack, "_g_indent_ptr")},
		{"tab_at_encoder", o, r.flag(q.tabArg, o)},
		{"new_encoder", "_g_tabs, _g_indent", r.newEncoder(q.encoderCtor, "_g_tabs", "_g_indent")},
		{"raw", o, r.flag(q.conditions[3], o)},
		{"raw0_at_choice", o, r.flag(q.conditions[4], o)},
		{"join", o, r.flag(q.conditions[5], o)},
		{"raw0_at_box", o, r.flag(q.rawArg, o)},
		{"box_raw", "_g_encoder, _g_nul", r.rawMarshaler(q.rawBox, "_g_encoder", "_g_nul")},
		{"box_json", "_g_encoder", r.jsonMarshaler(q.jsonBox, "_g_encoder")},
	}
	var b strings.Builder
	b.WriteString("crate::go_cli_output::create_marshaler(&("+cli+"), crate::go_cli_output::CreateMarshalPorts { ")
	for _, port := range out {
		if port.body == "" {
			return ""
		}
		b.WriteString(port.n+": |"+port.params+"| { "+port.body+" }, ")
	}
	b.WriteString("})")
	return b.String()
}
