package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type closedMutexPlan struct {
	main, inc *ast.FuncDecl
	body      string
	imports   map[*ast.ImportSpec]bool
}
type mutexCounterSchema struct {
	record        *types.Named
	lock, mapping *types.Var
}

func mutexTypeSpec(p *Package, s *ast.TypeSpec) *types.Named {
	if s.Assign.IsValid() || s.TypeParams != nil {
		return nil
	}
	decl, ok := p.Info.Defs[s.Name].(*types.TypeName)
	if !ok {
		return nil
	}
	t, _ := types.Unalias(decl.Type()).(*types.Named)
	return t
}

func mutexSchema(t *types.Named) *mutexCounterSchema {
	if t == nil || t.TypeParams().Len() != 0 {
		return nil
	}
	s, ok := t.Underlying().(*types.Struct)
	if !ok || s.NumFields() != 2 {
		return nil
	}
	var lock, mapping *types.Var
	wantingMap := types.NewMap(types.Typ[types.String], types.Typ[types.Int])
	for i := 0; i < 2; i++ {
		f := s.Field(i)
		if f.Embedded() {
			return nil
		}
		if types.Identical(f.Type(), wantingMap) && mapping == nil {
			mapping = f
			continue
		}
		n, ok := types.Unalias(f.Type()).(*types.Named)
		if !ok || lock != nil || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != "sync" ||
			n.Obj().Pkg().Scope().Lookup("Mutex") != n.Obj() {
			return nil
		}
		lock = f
	}
	if lock == nil || mapping == nil {
		return nil
	}
	return &mutexCounterSchema{record: t, lock: lock, mapping: mapping}
}
func mutexDirectField(p *Package, expr ast.Expr, owner, field *types.Var) bool {
	s, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	if !ok || workerUse(p, s.X) != owner {
		return false
	}
	sel := p.Info.Selections[s]
	return sel != nil && sel.Kind() == types.FieldVal && len(sel.Index()) == 1 && sel.Obj() == field
}
func mutexDirectLock(p *Package, call *ast.CallExpr, owner, field *types.Var, name string) bool {
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 0 {
		return false
	}
	s, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || !mutexDirectField(p, s.X, owner, field) {
		return false
	}
	m := p.Info.Selections[s]
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 {
		return false
	}
	f, ok := m.Obj().(*types.Func)
	if !ok || f.Name() != name || f.Pkg() == nil || f.Pkg().Path() != "sync" {
		return false
	}
	sig := f.Type().(*types.Signature)
	return sig.Recv() != nil && types.Identical(sig.Recv().Type(), types.NewPointer(field.Type())) &&
		sig.Params().Len() == 0 && sig.Results().Len() == 0
}
func validateMutexIncrement(p *Package, s *mutexCounterSchema, method *ast.FuncDecl) *types.Func {
	if method == nil || method.Recv == nil || len(method.Recv.List) != 1 || len(method.Recv.List[0].Names) != 1 ||
		method.Body == nil || len(method.Body.List) != 3 || method.Type.Params == nil ||
		len(method.Type.Params.List) != 1 || len(method.Type.Params.List[0].Names) != 1 || method.Type.Results.NumFields() != 0 {
		return nil
	}
	recv := workerDef(p, method.Recv.List[0].Names[0])
	key := workerDef(p, method.Type.Params.List[0].Names[0])
	if recv == nil || key == nil || !types.Identical(recv.Type(), types.NewPointer(s.record)) ||
		!types.Identical(key.Type(), types.Typ[types.String]) {
		return nil
	}
	f, _ := p.Info.Defs[method.Name].(*types.Func)
	if f == nil {
		return nil
	}
	stmts := method.Body.List
	if !mutexDirectLock(p, workerStmtCall(stmts[0]), recv, s.lock, "Lock") {
		return nil
	}
	unlock, ok := stmts[1].(*ast.DeferStmt)
	if !ok || !mutexDirectLock(p, unlock.Call, recv, s.lock, "Unlock") {
		return nil
	}
	increment, ok := stmts[2].(*ast.IncDecStmt)
	if !ok || increment.Tok != token.INC {
		return nil
	}
	at, ok := ast.Unparen(increment.X).(*ast.IndexExpr)
	if !ok || !mutexDirectField(p, at.X, recv, s.mapping) || workerUse(p, at.Index) != key {
		return nil
	}
	return f
}

func mutexLiteralStringInt(p *Package, s ast.Stmt, shape *mutexCounterSchema, b *strings.Builder) *types.Var {
	d := urlLexDefine(s, 1)
	if d == nil {
		return nil
	}
	owner := workerDef(p, d.Lhs[0])
	if owner == nil || !types.Identical(owner.Type(), shape.record) {
		return nil
	}
	lit, ok := ast.Unparen(d.Rhs[0]).(*ast.CompositeLit)
	if !ok || len(lit.Elts) != 1 || !types.Identical(p.Info.TypeOf(lit), shape.record) {
		return nil
	}
	kv, ok := lit.Elts[0].(*ast.KeyValueExpr)
	if !ok || workerUse(p, kv.Key) != shape.mapping {
		return nil
	}
	vals, ok := ast.Unparen(kv.Value).(*ast.CompositeLit)
	if !ok || !types.Identical(p.Info.TypeOf(vals), shape.mapping.Type()) || len(vals.Elts) > 32 {
		return nil
	}
	b.WriteString("let mut data: std::collections::BTreeMap<&'static [u8], i64> = std::collections::BTreeMap::new();\n")
	for _, el := range vals.Elts {
		item, ok := el.(*ast.KeyValueExpr)
		if !ok {
			return nil
		}
		key, k := workerConstString(p, item.Key)
		val, v := workerConstInt(p, item.Value)
		if !k || !v || len(key) > 128 {
			return nil
		}
		fmt.Fprintf(b, "data.insert(%s, %di64);\n", rustByteLiteral(key), val)
	}
	return owner
}

func mutexLoop(p *Package, s ast.Stmt, owner *types.Var, method *types.Func) *types.Var {
	a := urlLexDefine(s, 1)
	if a == nil {
		return nil
	}
	helper := workerDef(p, a.Lhs[0])
	f, ok := ast.Unparen(a.Rhs[0]).(*ast.FuncLit)
	if helper == nil || !ok || f.Type.Params == nil || len(f.Type.Params.List) != 2 || f.Type.Results.NumFields() != 0 || len(f.Body.List) != 1 {
		return nil
	}
	params := f.Type.Params.List
	if len(params[0].Names) != 1 || len(params[1].Names) != 1 {
		return nil
	}
	name := workerDef(p, params[0].Names[0])
	n := workerDef(p, params[1].Names[0])
	if name == nil || n == nil || !types.Identical(name.Type(), types.Typ[types.String]) || !types.Identical(n.Type(), types.Typ[types.Int]) {
		return nil
	}
	r, ok := f.Body.List[0].(*ast.RangeStmt)
	if !ok || r.Key != nil || r.Value != nil || r.Tok != token.ILLEGAL || workerUse(p, r.X) != n || len(r.Body.List) != 1 {
		return nil
	}
	call := workerStmtCall(r.Body.List[0])
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || workerUse(p, call.Args[0]) != name {
		return nil
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || workerUse(p, sel.X) != owner {
		return nil
	}
	got := p.Info.Selections[sel]
	if got == nil || got.Kind() != types.MethodVal || len(got.Index()) != 1 || got.Obj() != method {
		return nil
	}
	return helper
}

func (c *Compiler) lowerMutexCounters(p *Package, m *ast.FuncDecl, shape *mutexCounterSchema, method *types.Func) string {
	st := m.Body.List
	if len(st) < 6 || len(st) > 21 {
		return ""
	}
	var b strings.Builder
	b.WriteString("pub fn g_main() {\n")
	owner := mutexLiteralStringInt(p, st[0], shape, &b)
	wg := atomVar(p, st[1], "sync", "WaitGroup")
	if owner == nil || wg == nil {
		return ""
	}
	helper := mutexLoop(p, st[2], owner, method)
	if helper == nil || !atomMethod(p, atomCall(st[len(st)-2]), wg, "Wait", 0) {
		return ""
	}
	print := workerStmtCall(st[len(st)-1])
	if !workerStockCall(c, p, print, "fmt", "Println") || len(print.Args) != 1 || !mutexDirectField(p, print.Args[0], owner, shape.mapping) {
		return ""
	}
	b.WriteString("let shared = std::sync::Mutex::new(data);\nstd::thread::scope(|scope| {\n")
	var total int64
	for _, s := range st[3 : len(st)-2] {
		goCall := workerStmtCall(s)
		if !atomMethod(p, goCall, wg, "Go", 1) {
			return ""
		}
		closure, ok := ast.Unparen(goCall.Args[0]).(*ast.FuncLit)
		if !ok || closure.Type.Params.NumFields() != 0 || closure.Type.Results.NumFields() != 0 || len(closure.Body.List) != 1 {
			return ""
		}
		call := workerStmtCall(closure.Body.List[0])
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 || workerUse(p, call.Fun) != helper {
			return ""
		}
		key, k := workerConstString(p, call.Args[0])
		n, v := workerConstInt(p, call.Args[1])
		if !k || !v || len(key) > 128 || n < 0 || n > 500_000-total {
			return ""
		}
		total += n
		fmt.Fprintf(&b, "{ let shared = &shared; scope.spawn(move || { for _ in 0..%du64 { let mut guard = shared.lock().unwrap(); let v = guard.entry(%s).or_insert(0); *v = v.wrapping_add(1); } }); }\n", n, rustByteLiteral(key))
	}
	b.WriteString(`});
use std::io::Write as _;
let values=shared.into_inner().unwrap();
let mut result=b"map[".to_vec();
for (i,(key,value)) in values.into_iter().enumerate() {
    if i!=0 {result.push(b' ');}
    result.extend_from_slice(key);
    result.push(b':');
    write!(&mut result,"{}",value).unwrap();
}
result.extend_from_slice(b"]\n");
let mut out=std::io::stdout().lock();
let _=out.write_all(&result);
let _=out.flush();
}
`)
	return b.String()
}

func (c *Compiler) collectNativeMutexCounters() {
	if !c.stockSync || !c.standardFmtErrors || len(c.pkgs) != 1 {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 {
			return
		}
		f := p.Files[0]
		physical := c.fs.File(f.Pos())
		if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
			return
		}
		for _, g := range f.Comments {
			for _, comm := range g.List {
				if strings.HasPrefix(comm.Text, "//go:") {
					return
				}
			}
		}
		plan := &closedMutexPlan{imports: map[*ast.ImportSpec]bool{}}
		var shape *mutexCounterSchema
		for _, decl := range f.Decls {
			switch n := decl.(type) {
			case *ast.GenDecl:
				for _, item := range n.Specs {
					switch spec := item.(type) {
					case *ast.ImportSpec:
						binding := testImportObject(p, spec)
						if binding == nil || binding.Name() == "_" || binding.Name() == "." {
							return
						}
						path := binding.Imported().Path()
						if path != "fmt" && path != "sync" {
							return
						}
						plan.imports[spec] = true
					case *ast.TypeSpec:
						if shape != nil {
							return
						}
						shape = mutexSchema(mutexTypeSpec(p, spec))
						if shape == nil {
							return
						}
					default:
						return
					}
				}
			case *ast.FuncDecl:
				if n.Recv != nil {
					if plan.inc != nil {
						return
					}
					plan.inc = n
					continue
				}
				if n.Name.Name != "main" || n.Body == nil || plan.main != nil {
					return
				}
				plan.main = n
			default:
				return
			}
		}
		if shape == nil || plan.main == nil {
			return
		}
		method := validateMutexIncrement(p, shape, plan.inc)
		if method == nil {
			return
		}
		plan.body = c.lowerMutexCounters(p, plan.main, shape, method)
		if plan.body == "" {
			return
		}
		c.workerCaptureProfile(plan.main)
		if c.heapProfileName != "" || !c.literalNumericProfile() {
			c.bad(plan.main.Pos(), "unsupported", "closed mutex counter workers require pinned Go1.26.3 Linux amd64-v1 with default append profile")
		}
		c.nativeMutex = plan
	}
}
func (c *Compiler) isNativeMutexFile(f *ast.File) bool {
	if c.nativeMutex == nil {
		return false
	}
	for _, d := range f.Decls {
		if d == c.nativeMutex.main {
			return true
		}
	}
	return false
}
