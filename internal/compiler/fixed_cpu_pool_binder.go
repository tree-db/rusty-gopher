package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

// fixedCPUPool is the protocol proof result, independent of the renderer.
// All sites retained here have been recognized on one
// closed, already type-checked Go source file.
type fixedCPUPool struct {
	run, worker         *types.Func
	work                cpuJobProof
	workers, batches    int
	jobs, capIn, capOut int
	output              *types.Var
	runDecl, workerDecl *ast.FuncDecl
	importSpec          *ast.ImportSpec
	recordSpec          *ast.TypeSpec
}

func cpuPoolChannel(t types.Type, dir types.ChanDir, elem types.Type) bool {
	ch, ok := types.Unalias(t).(*types.Chan)
	return ok && ch.Dir() == dir && types.Identical(ch.Elem(), elem)
}

func cpuPoolDefine(p *Package, s ast.Stmt) (*types.Var, ast.Expr) {
	a, ok := s.(*ast.AssignStmt)
	if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	return workerDef(p, a.Lhs[0]), ast.Unparen(a.Rhs[0])
}

func cpuPoolQueue(p *Package, s ast.Stmt, elem types.Type) (*types.Var, int) {
	v, rhs := cpuPoolDefine(p, s)
	call, ok := rhs.(*ast.CallExpr)
	if v == nil || !cpuPoolChannel(v.Type(), types.SendRecv, elem) || !ok ||
		call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		workerUse(p, call.Fun) != types.Universe.Lookup("make") ||
		!p.Info.Types[call.Args[0]].IsType() || !types.Identical(p.Info.TypeOf(call.Args[0]), v.Type()) {
		return nil, 0
	}
	n, ok := workerConstInt(p, call.Args[1])
	if !ok || n < 0 || n > 128 {
		return nil, 0
	}
	return v, int(n)
}

func cpuPoolRange(p *Package, s ast.Stmt, max int64, indexed bool) (*ast.BlockStmt, *types.Var, int) {
	r, ok := s.(*ast.RangeStmt)
	if !ok || r.Value != nil || p.Info.TypeOf(r.X) != types.Typ[types.Int] {
		return nil, nil, 0
	}
	n, ok := workerConstInt(p, r.X)
	if !ok || n < 0 || n > max {
		return nil, nil, 0
	}
	if !indexed {
		if r.Tok == token.ILLEGAL && r.Key == nil {
			return r.Body, nil, int(n)
		}
		return nil, nil, 0
	}
	if r.Tok != token.DEFINE {
		return nil, nil, 0
	}
	v := workerDef(p, r.Key)
	if v == nil || v.Type() != types.Typ[types.Int] {
		return nil, nil, 0
	}
	return r.Body, v, int(n)
}

func cpuPoolOutput(p *Package, s ast.Stmt, want types.Type) *types.Var {
	d, ok := s.(*ast.DeclStmt)
	if !ok {
		return nil
	}
	g, ok := d.Decl.(*ast.GenDecl)
	if !ok || g.Tok != token.VAR || len(g.Specs) != 1 {
		return nil
	}
	v, ok := g.Specs[0].(*ast.ValueSpec)
	if !ok || len(v.Names) != 1 || len(v.Values) != 0 {
		return nil
	}
	x := workerDef(p, v.Names[0])
	if x == nil || !types.Identical(x.Type(), want) {
		return nil
	}
	return x
}

func cpuPoolAffine(p *Package, expr ast.Expr, b, j *types.Var, k int) bool {
	sum, ok := ast.Unparen(expr).(*ast.BinaryExpr)
	if !ok || sum.Op != token.ADD || p.Info.TypeOf(sum) != types.Typ[types.Int] {
		return false
	}
	x, y := sum.X, sum.Y
	if workerUse(p, x) == j {
		x, y = y, x
	}
	prod, ok := ast.Unparen(x).(*ast.BinaryExpr)
	if workerUse(p, y) != j || !ok || prod.Op != token.MUL {
		return false
	}
	x, y = prod.X, prod.Y
	if workerUse(p, y) == b {
		x, y = y, x
	}
	scale, ok := workerConstInt(p, y)
	return workerUse(p, x) == b && ok && scale == int64(k)
}

func cpuPoolField(p *Package, expr ast.Expr, owner, field *types.Var) bool {
	sel, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	if !ok || workerUse(p, sel.X) != owner {
		return false
	}
	t := p.Info.Selections[sel]
	return t != nil && t.Kind() == types.FieldVal && !t.Indirect() &&
		len(t.Index()) == 1 && t.Obj() == field
}

func cpuPoolWorker(p *Package, decl *ast.FuncDecl, worker *types.Func, record types.Type, id, val *types.Var) *types.Func {
	sig := worker.Type().(*types.Signature)
	if sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 0 ||
		len(decl.Body.List) != 1 || !cpuPoolChannel(sig.Params().At(0).Type(), types.RecvOnly, types.Typ[types.Int]) ||
		!cpuPoolChannel(sig.Params().At(1).Type(), types.SendOnly, record) {
		return nil
	}
	loop, ok := decl.Body.List[0].(*ast.RangeStmt)
	if !ok || loop.Tok != token.DEFINE || loop.Value != nil ||
		workerUse(p, loop.X) != sig.Params().At(0) || len(loop.Body.List) != 1 {
		return nil
	}
	n := workerDef(p, loop.Key)
	send, ok := loop.Body.List[0].(*ast.SendStmt)
	if n == nil || n.Type() != types.Typ[types.Int] || !ok || workerUse(p, send.Chan) != sig.Params().At(1) {
		return nil
	}
	lit, ok := ast.Unparen(send.Value).(*ast.CompositeLit)
	if !ok || !types.Identical(p.Info.TypeOf(lit), record) || len(lit.Elts) != 2 {
		return nil
	}
	var key, value ast.Expr
	for _, el := range lit.Elts {
		field, ok := el.(*ast.KeyValueExpr)
		if !ok {
			return nil
		}
		switch workerUse(p, field.Key) {
		case id:
			key = field.Value
		case val:
			value = field.Value
		default:
			return nil
		}
	}
	job, ok := ast.Unparen(value).(*ast.CallExpr)
	if workerUse(p, key) != n || !ok || len(job.Args) != 1 || job.Ellipsis.IsValid() {
		return nil
	}
	cast, ok := ast.Unparen(job.Args[0]).(*ast.CallExpr)
	if !ok || len(cast.Args) != 1 || cast.Ellipsis.IsValid() ||
		workerUse(p, cast.Fun) != types.Universe.Lookup("uint64") || workerUse(p, cast.Args[0]) != n {
		return nil
	}
	fn, _ := workerUse(p, job.Fun).(*types.Func)
	return fn
}

func cpuPoolWorkerStart(p *Package, s ast.Stmt, group, in, out *types.Var) (*types.Func, int) {
	body, _, w := cpuPoolRange(p, s, 8, false)
	if body == nil || len(body.List) != 1 {
		return nil, 0
	}
	call := atomCall(body.List[0])
	if !atomMethod(p, call, group, "Go", 1) {
		return nil, 0
	}
	f, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit)
	if !ok || f.Type.Params.NumFields() != 0 || f.Type.Results.NumFields() != 0 || len(f.Body.List) != 1 {
		return nil, 0
	}
	send := atomCall(f.Body.List[0])
	if send == nil || send.Ellipsis.IsValid() || len(send.Args) != 2 ||
		workerUse(p, send.Args[0]) != in || workerUse(p, send.Args[1]) != out {
		return nil, 0
	}
	obj, _ := workerUse(p, send.Fun).(*types.Func)
	return obj, w
}

func cpuPoolDrains(p *Package, s ast.Stmt, outQ, output, id, val *types.Var, jobs int) bool {
	r, _, count := cpuPoolRange(p, s, 128, false)
	if r == nil || count != jobs || len(r.List) != 2 {
		return false
	}
	v, rhs := cpuPoolDefine(p, r.List[0])
	recv, ok := rhs.(*ast.UnaryExpr)
	if v == nil || !ok || recv.Op != token.ARROW || workerUse(p, recv.X) != outQ {
		return false
	}
	set, ok := r.List[1].(*ast.AssignStmt)
	if !ok || set.Tok != token.ASSIGN || len(set.Lhs) != 1 || len(set.Rhs) != 1 {
		return false
	}
	idx, ok := ast.Unparen(set.Lhs[0]).(*ast.IndexExpr)
	return ok && workerUse(p, idx.X) == output && cpuPoolField(p, idx.Index, v, id) &&
		cpuPoolField(p, set.Rhs[0], v, val)
}

// bindFixedCPUPool matches one reusable finite topology by types, object identities, and the ordering of its
// complete body. Names, comments and source bytes are not admission gates.
func bindFixedCPUPool(c *Compiler, p *Package) (fixedCPUPool, bool) {
	fail := fixedCPUPool{}
	if c == nil || p == nil || p.Type == nil || p.Info == nil || !c.stockSync ||
		c.pkgs["sync"] != nil || p.ForTest != "" || p.externalOwner != nil ||
		p.Name == "main" || len(p.Files) != 1 || len(p.Type.Imports()) != 1 || p.Type.Imports()[0].Path() != "sync" {
		return fail, false
	}
	f := p.Files[0]
	if len(f.Imports) != 1 {
		return fail, false
	}
	im := f.Imports[0]
	path, err := strconv.Unquote(im.Path.Value)
	if err != nil || path != "sync" || im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
		return fail, false
	}
	for _, g := range f.Comments {
		for _, line := range g.List {
			if strings.HasPrefix(line.Text, "//go:") {
				return fail, false
			}
		}
	}
	decls := map[*types.Func]*ast.FuncDecl{}
	var record *types.Named
	var recordSpec *ast.TypeSpec
	var run *types.Func
	for _, top := range f.Decls {
		switch d := top.(type) {
		case *ast.GenDecl:
			switch d.Tok {
			case token.IMPORT:
			case token.CONST:
				for _, raw := range d.Specs {
					for _, n := range raw.(*ast.ValueSpec).Names {
						if n.IsExported() {
							return fail, false
						}
					}
				}
			case token.TYPE:
				if record != nil || len(d.Specs) != 1 {
					return fail, false
				}
				spec := d.Specs[0].(*ast.TypeSpec)
				tv, ok := p.Info.Defs[spec.Name].(*types.TypeName)
				if !ok || tv.Exported() || tv.IsAlias() || spec.TypeParams != nil {
					return fail, false
				}
				recordSpec = spec
				record, ok = tv.Type().(*types.Named)
				if !ok {
					return fail, false
				}
			default:
				return fail, false // no global state
			}
		case *ast.FuncDecl:
			obj, ok := p.Info.Defs[d.Name].(*types.Func)
			if !ok || obj.Parent() != p.Type.Scope() || d.Recv != nil || d.Body == nil ||
				d.Type.TypeParams != nil || d.Name.Name == "init" {
				return fail, false
			}
			if obj.Exported() {
				if run != nil {
					return fail, false
				}
				run = obj
			}
			decls[obj] = d
		default:
			return fail, false
		}
	}
	if len(decls) != 3 || run == nil || record == nil {
		return fail, false
	}
	st, ok := record.Underlying().(*types.Struct)
	if !ok || st.NumFields() != 2 {
		return fail, false
	}
	id, val := st.Field(0), st.Field(1)
	if id.Type() != types.Typ[types.Int] {
		id, val = val, id
	}
	if id.Type() != types.Typ[types.Int] || !exactCPUWord(val.Type()) || id.Embedded() || val.Embedded() {
		return fail, false
	}

	sig := run.Type().(*types.Signature)
	list := decls[run].Body.List
	if sig.Params().Len() != 0 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" || len(list) != 9 {
		return fail, false
	}
	a, ok := sig.Results().At(0).Type().(*types.Array)
	if !ok || !exactCPUWord(a.Elem()) {
		return fail, false
	}
	output := cpuPoolOutput(p, list[0], a)
	jq, jc := cpuPoolQueue(p, list[1], types.Typ[types.Int])
	rq, rc := cpuPoolQueue(p, list[2], record)
	wg := atomVar(p, list[3], "sync", "WaitGroup")
	if output == nil || jq == nil || rq == nil || wg == nil {
		return fail, false
	}
	worker, w := cpuPoolWorkerStart(p, list[4], wg, jq, rq)
	if decls[worker] == nil || worker == run {
		return fail, false
	}
	fn := cpuPoolWorker(p, decls[worker], worker, record, id, val)
	if decls[fn] == nil || fn == run || fn == worker {
		return fail, false
	}
	job, ok := proveBoundedCPUJob(p.Info, decls[fn])
	if !ok {
		return fail, false
	}
	body, b, batches := cpuPoolRange(p, list[5], 8, true)
	if body == nil || len(body.List) != 2 {
		return fail, false
	}
	put, j, jobs := cpuPoolRange(p, body.List[0], 128, true)
	if put == nil || len(put.List) != 1 || a.Len() != int64(batches*jobs) {
		return fail, false
	}
	send, ok := put.List[0].(*ast.SendStmt)
	if !ok || workerUse(p, send.Chan) != jq || !cpuPoolAffine(p, send.Value, b, j, jobs) ||
		!cpuPoolDrains(p, body.List[1], rq, output, id, val, jobs) {
		return fail, false
	}
	close := atomCall(list[6])
	if close == nil || close.Ellipsis.IsValid() || len(close.Args) != 1 ||
		workerUse(p, close.Fun) != types.Universe.Lookup("close") || workerUse(p, close.Args[0]) != jq ||
		!atomMethod(p, atomCall(list[7]), wg, "Wait", 0) {
		return fail, false
	}
	ret, ok := list[8].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 || workerUse(p, ret.Results[0]) != output {
		return fail, false
	}
	events := []cpuEpochEvent{{epochStart, w}}
	for b := 0; b < batches; b++ {
		events = append(events, cpuEpochEvent{epochSend, jobs}, cpuEpochEvent{epochDrain, jobs})
	}
	events = append(events, cpuEpochEvent{epochClose, 1}, cpuEpochEvent{epochJoin, w})
	if !proveReusableCPUEpochs(w, batches, jobs, jc, rc, events) ||
		!cpuPoolWorkFits(job.maxSteps, batches, jobs) {
		return fail, false
	}
	return fixedCPUPool{
		run: run, worker: worker, work: job,
		workers: w, batches: batches, jobs: jobs, capIn: jc, capOut: rc, output: output,
		runDecl: decls[run], workerDecl: decls[worker], importSpec: im, recordSpec: recordSpec,
	}, true
}
