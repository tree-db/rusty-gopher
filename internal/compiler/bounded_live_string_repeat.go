package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type checkedBoundedStringRepeat struct {
	call *ast.CallExpr
	callee *types.Func
	bytes int64
	builder *types.Var
	guard *ast.CallExpr // exact float-bound IsNaN; nil for proved Builder padding
	count *types.Var
}

// These are source proofs for reuse of the existing raw-byte Repeat
// emitter. They don't authorize the rest of a file's strings import.
func checkedRepeatCall(p *Package, n *ast.CallExpr, binding *types.PkgName) *types.Func {
	if p == nil || n == nil || n.Ellipsis.IsValid() || len(n.Args)!=2 ||
		binding==nil || binding.Imported().Path()!="strings" {
		return nil
	}
	s,_:=ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if s==nil || p.Info.Selections[s]!=nil {
		return nil
	}
	b,_:=ast.Unparen(s.X).(*ast.Ident)
	f,_:=p.Info.Uses[s.Sel].(*types.Func)
	if b==nil || p.Info.Uses[b]!=binding || f==nil || f.Name()!="Repeat" ||
		f.Pkg()!=binding.Imported() || f.Pkg().Scope().Lookup("Repeat")!=f {
		return nil
	}
	sig:=f.Type().(*types.Signature)
	if sig.Recv()!=nil || !readOnlyReflectSignature(sig,[]types.Type{types.Typ[types.String],types.Typ[types.Int]},[]types.Type{types.Typ[types.String]}) {
		return nil
	}
	return f
}

func repeatPositiveConstant(p *Package, x ast.Expr) (int64,bool) {
	if v:=p.Info.Types[x].Value; v!=nil && v.Kind()==constant.Int {
		i,ok:=constant.Int64Val(v)
		return i,ok && i>=0
	}
	return 0,false
}

func repeatNumericZero(p *Package, x ast.Expr) bool {
	v := p.Info.Types[x].Value
	return v != nil && (v.Kind()==constant.Int || v.Kind()==constant.Float) && constant.Sign(v)==0
}

func repeatExactVar(p *Package,x ast.Expr,v *types.Var) bool {
	_,u:=readOnlyReflectIdent(p,x,false)
	return v!=nil && u==v
}

func repeatLen(p *Package,x ast.Expr,v *types.Var) bool {
	c,_:=ast.Unparen(x).(*ast.CallExpr)
	if c==nil || c.Ellipsis.IsValid() || len(c.Args)!=1 {
		return false
	}
	id,_:=ast.Unparen(c.Fun).(*ast.Ident)
	return id!=nil && p.Info.Uses[id]==types.Universe.Lookup("len") && repeatExactVar(p,c.Args[0],v)
}

func repeatConversion(p *Package,x ast.Expr,want types.Type) ast.Expr {
	c,_:=ast.Unparen(x).(*ast.CallExpr)
	if c==nil || c.Ellipsis.IsValid() || len(c.Args)!=1 ||
		!p.Info.Types[c.Fun].IsType() || !types.Identical(p.Info.TypeOf(c),want) {
		return nil
	}
	return c.Args[0]
}

func repeatReturn(block *ast.BlockStmt) ast.Expr {
	if block==nil || len(block.List)!=1 {
		return nil
	}
	s,_:=block.List[0].(*ast.ReturnStmt)
	if s==nil || len(s.Results)!=1 {
		return nil
	}
	return ast.Unparen(s.Results[0])
}

func repeatConstantString(p *Package,x ast.Expr) (string,bool) {
	if v:=p.Info.Types[x].Value; v!=nil && v.Kind()==constant.String {
		return constant.StringVal(v),true
	}
	return "",false
}

// A checked n in [0, floor(K/len(s))] is finite binary64 and converts to
// Go int without overflow. Preserve the original no-result and empty-string
// returns. The staged repeat is the original admitted fallthrough only.
func (e Emitter) proveBoundedFloatStringRepeat(d *ast.FuncDecl, call *ast.CallExpr, binding *types.PkgName) *checkedBoundedStringRepeat {
	p:=e.p
	f:=checkedRepeatCall(p,call,binding)
	if f==nil || d==nil || d.Body==nil || d.Recv!=nil || d.Type.TypeParams!=nil || len(d.Body.List)!=3 {
		return nil
	}
	if obj,ok:=p.Info.Defs[d.Name].(*types.Func); !ok || obj.Pkg()!=p.Type ||
		obj.Type().(*types.Signature).Params().Len()!=2 {
		return nil
	}
	r,_:=d.Body.List[2].(*ast.ReturnStmt)
	if r==nil || len(r.Results)!=1 || ast.Unparen(r.Results[0])!=call {
		return nil
	}
	sig:=p.Info.Defs[d.Name].Type().(*types.Signature)
	s,n:=sig.Params().At(0),sig.Params().At(1)
	if !types.Identical(s.Type(),types.Typ[types.String]) || !types.Identical(n.Type(),types.Typ[types.Float64]) ||
		!repeatExactVar(p,call.Args[0],s) ||
		!repeatExactVar(p,repeatConversion(p,call.Args[1],types.Typ[types.Int]),n) {
		return nil
	}
	first,_:=d.Body.List[0].(*ast.IfStmt)
	second,_:=d.Body.List[1].(*ast.IfStmt)
	if first==nil || second==nil || first.Init!=nil || first.Else!=nil || second.Init!=nil || second.Else!=nil {
		return nil
	}
	bad,_:=repeatReturn(first.Body).(*ast.Ident)
	empty,ok:=repeatConstantString(p,repeatReturn(second.Body))
	testEmpty,_:=ast.Unparen(second.Cond).(*ast.BinaryExpr)
	if bad==nil || p.Info.Uses[bad]!=types.Universe.Lookup("nil") || !ok || empty!="" ||
		testEmpty==nil || testEmpty.Op!=token.EQL || !repeatExactVar(p,testEmpty.X,s) {
		return nil
	}
	if zero,ok:=repeatConstantString(p,testEmpty.Y); !ok || zero!="" {
		return nil
	}
	var tests []ast.Expr
	var gather func(ast.Expr,int)
	gather=func(x ast.Expr,depth int) {
		if b,_:=ast.Unparen(x).(*ast.BinaryExpr); b!=nil && b.Op==token.LOR && depth>0 && len(tests)<3 {
			gather(b.X,depth-1)
			gather(b.Y,depth-1)
		} else {
			tests=append(tests,x)
		}
	}
	gather(first.Cond,8)
	if len(tests)!=3 {
		return nil
	}
	neg,_:=ast.Unparen(tests[0]).(*ast.BinaryExpr)
	limit,_:=ast.Unparen(tests[1]).(*ast.BinaryExpr)
	nan,_:=ast.Unparen(tests[2]).(*ast.CallExpr)
	if neg==nil || neg.Op!=token.LSS || !repeatExactVar(p,neg.X,n) || !repeatNumericZero(p,neg.Y) ||
		limit==nil || limit.Op!=token.LAND || nan==nil || e.floatPredicate(nan)!="IsNaN" || !repeatExactVar(p,nan.Args[0],n) {
		return nil
	}
	nonempty,_:=ast.Unparen(limit.X).(*ast.BinaryExpr)
	tooLarge,_:=ast.Unparen(limit.Y).(*ast.BinaryExpr)
	if nonempty==nil || nonempty.Op!=token.GTR || !repeatLen(p,nonempty.X,s) || !repeatNumericZero(p,nonempty.Y) ||
		tooLarge==nil || tooLarge.Op!=token.GTR || !repeatExactVar(p,tooLarge.X,n) {
		return nil
	}
	div,_:=ast.Unparen(repeatConversion(p,tooLarge.Y,types.Typ[types.Float64])).(*ast.BinaryExpr)
	if div==nil || div.Op!=token.QUO || !repeatLen(p,div.Y,s) || !types.Identical(p.Info.TypeOf(div),types.Typ[types.Int]) {
		return nil
	}
	ceiling,ok:=repeatPositiveConstant(p,div.X)
	if !ok || ceiling<=0 || ceiling>1<<28 {
		return nil
	}
	return &checkedBoundedStringRepeat{call:call,callee:f,bytes:ceiling,guard:nan,count:n}
}

type repeatPadWalk struct {
	p *Package
	b *types.Var
	binding *types.PkgName
	meta *readOnlyReflectFunction
	tag *types.Var
}

func (w *repeatPadWalk) builderCall(x ast.Expr, method string, args, results []types.Type) *ast.CallExpr {
	c,_:=ast.Unparen(x).(*ast.CallExpr)
	if c==nil || c.Ellipsis.IsValid() || len(c.Args)!=len(args) {
		return nil
	}
	s,_:=ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if s==nil || !repeatExactVar(w.p,s.X,w.b) {
		return nil
	}
	t,_:=types.Unalias(w.b.Type()).(*types.Named)
	if t==nil || t.Obj().Pkg()!=w.binding.Imported() || t.Obj().Name()!="Builder" ||
		t.Obj()!=w.binding.Imported().Scope().Lookup("Builder") {
		return nil
	}
	actual:=w.p.Info.Selections[s]
	want,path,_:=types.LookupFieldOrMethod(t,true,t.Obj().Pkg(),method)
	if actual==nil || actual.Kind()!=types.MethodVal || actual.Obj()!=want || len(path)!=1 {
		return nil
	}
	f,_:=actual.Obj().(*types.Func)
	if f==nil || !readOnlyReflectSignature(f.Type().(*types.Signature),args,results) {
		return nil
	}
	return c
}

func (w *repeatPadWalk) beforeRepeat(stmts []ast.Stmt, tags map[string]string, scope map[*types.Var]string, budget int) (int64,bool) {
	if budget<=0 || len(stmts)>16 {
		return 0,false
	}
	p:=w.p
	var total int64
	for _, raw:=range stmts {
		switch s:=raw.(type) {
		case *ast.ExprStmt:
			write:=w.builderCall(s.X,"WriteString",[]types.Type{types.Typ[types.String]},[]types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()})
			if write==nil {
				return 0,false
			}
			if str,known:=repeatConstantString(p,write.Args[0]); known {
				total+=int64(len(str))
			} else {
				_,v:=readOnlyReflectIdent(p,write.Args[0],false)
				arg,known:=scope[v]
				if !known {
					return 0,false
				}
				total+=int64(len(arg))
			}
		case *ast.IfStmt:
			if s.Init!=nil {
				a,_:=s.Init.(*ast.AssignStmt)
				if a==nil || a.Tok!=token.DEFINE || len(a.Lhs)!=2 || len(a.Rhs)!=1 || s.Else!=nil {
					return 0,false
				}
				call,_:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
				if call==nil || w.meta.calls[call]!=readOnlyReflectLookup {
					return 0,false
				}
				sel:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
				_,tag:=readOnlyReflectIdent(p,sel.X,false)
				_,value:=readOnlyReflectIdent(p,a.Lhs[0],true)
				_,found:=readOnlyReflectIdent(p,a.Lhs[1],true)
				key,constantKey:=repeatConstantString(p,call.Args[0])
				if tag==nil || value==nil || !constantKey || !repeatExactVar(p,s.Cond,found) || w.tag!=nil && w.tag!=tag {
					return 0,false
				}
				w.tag=tag
				text,present:=tags[key]
				// Both sides still need the safe original operation
				// contour, even if this particular row omits the tag.
				vals:=map[*types.Var]string{}
				for id,v:=range scope { vals[id]=v }
				vals[value]=text
				b,ok:=w.beforeRepeat(s.Body.List,tags,vals,budget-1)
				if !ok {
					return 0,false
				}
				if present {
					total+=b
				}
				continue
			}
			// In the genuine Builder span the short-flag condition only
			// chooses between two literal writes. A call here might mutate
			// the same builder or change the original evaluation order.
			id,_:=ast.Unparen(s.Cond).(*ast.Ident)
			if id==nil || !types.Identical(p.Info.TypeOf(id),types.Typ[types.Bool]) {
				return 0,false
			}
			t,ok:=w.beforeRepeat(s.Body.List,tags,scope,budget-1)
			if !ok {
				return 0,false
			}
			var f int64
			if s.Else!=nil {
				b,_:=s.Else.(*ast.BlockStmt)
				if b==nil {
					return 0,false
				}
				f,ok=w.beforeRepeat(b.List,tags,scope,budget-1)
				if !ok {
					return 0,false
				}
			}
			total+=max(t,f)
		default:
			return 0,false
		}
	}
	return total,true
}

// Prove the count expression on the actual Builder state, not by freezing
// its output. All possible original records/field rows are checked for the
// bytes written between the two samples; each runtime Len still evaluates.
func proveBoundedReflectBuilderRepeat(p *Package, read *readOnlyReflectPackage, d *ast.FuncDecl, n *ast.CallExpr,
	binding *types.PkgName) *checkedBoundedStringRepeat {
	f:=checkedRepeatCall(p,n,binding)
	if f==nil || read==nil || d==nil || read.bodies[d]==nil {
		return nil
	}
	text,known:=repeatConstantString(p,n.Args[0])
	diff,_:=ast.Unparen(n.Args[1]).(*ast.BinaryExpr)
	if !known || len(text)==0 || len(text)>64 || diff==nil || diff.Op!=token.SUB {
		return nil
	}
	limit,known:=repeatPositiveConstant(p,diff.X)
	delta,_:=ast.Unparen(diff.Y).(*ast.BinaryExpr)
	if !known || limit>4096 || delta==nil || delta.Op!=token.SUB {
		return nil
	}
	sample,_:=ast.Unparen(delta.X).(*ast.CallExpr)
	if sample==nil {
		return nil
	}
	sel,_:=ast.Unparen(sample.Fun).(*ast.SelectorExpr)
	if sel==nil {
		return nil
	}
	_,builder:=readOnlyReflectIdent(p,sel.X,false)
	_,start:=readOnlyReflectIdent(p,delta.Y,false)
	if builder==nil || start==nil {
		return nil
	}
	w:=repeatPadWalk{p:p,b:builder,binding:binding,meta:read.bodies[d]}
	if w.builderCall(sample,"Len",nil,[]types.Type{types.Typ[types.Int]})==nil {
		return nil
	}
	parents:=parentNodes(d.Body)
	outer,_:=parents[reflectRecordOuter(n,parents)].(*ast.CallExpr)
	if outer==nil || w.builderCall(outer,"WriteString",[]types.Type{types.Typ[types.String]},[]types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()})==nil ||
		ast.Unparen(outer.Args[0])!=n {
		return nil
	}
	stmt,_:=parents[reflectRecordOuter(outer,parents)].(*ast.ExprStmt)
	block,_:=parents[stmt].(*ast.BlockStmt)
	if stmt==nil || block==nil {
		return nil
	}
	lo,hi:=-1,-1
	for i, x:=range block.List {
		dst,expr:=readOnlyReflectOneDefine(p,x)
		if dst==start && w.builderCall(expr,"Len",nil,[]types.Type{types.Typ[types.Int]})!=nil {
			lo=i
		}
		if x==stmt {
			hi=i
			break
		}
	}
	if lo<0 || hi<=lo {
		return nil
	}
	// Only method uses on the original freshly declared local builder
	// can coexist with this span proof. No retained alias, pointer passed
	// to a helper, foreign method or writes to the counter.
	fresh:=false
	for a:=range ast.Preorder(d.Body) {
		if spec,ok:=a.(*ast.ValueSpec); ok && len(spec.Names)==1 && len(spec.Values)==0 &&
			p.Info.Defs[spec.Names[0]]==builder {
			fresh=true
		}
		if id,ok:=a.(*ast.Ident); ok {
			if p.Info.Uses[id]==start && ast.Unparen(delta.Y)!=id {
				return nil
			}
			if p.Info.Uses[id]!=builder {
				continue
			}
			sel,_:=parents[reflectRecordOuter(id,parents)].(*ast.SelectorExpr)
			if sel==nil {
				return nil
			}
			c,_:=parents[reflectRecordOuter(sel,parents)].(*ast.CallExpr)
			checks:=[][]types.Type{{types.Typ[types.Int]},{types.Typ[types.String]}}
			if w.builderCall(c,"Len",nil,checks[0])==nil && w.builderCall(c,"String",nil,checks[1])==nil &&
				w.builderCall(c,"WriteString",checks[1],[]types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()})==nil {
				return nil
			}
		}
	}
	if !fresh {
		return nil
	}
	rows:=0
	for _, actual:=range read.calls {
		if actual.function!=w.meta {
			continue
		}
		for _, row:=range actual.fields {
			tags:=map[string]string{}
			for _, pair:=range row { tags[pair.key]=pair.value }
			used,ok:=w.beforeRepeat(block.List[lo+1:hi],tags,nil,8)
			if !ok || used>limit {
				return nil
			}
			rows++
		}
	}
	if rows==0 {
		return nil
	}
	return &checkedBoundedStringRepeat{call:n,callee:f,bytes:limit*int64(len(text)),builder:builder}
}
