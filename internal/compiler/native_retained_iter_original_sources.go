package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

func nativeBuiltinIterInt(p *Package,x ast.Expr,want int64)bool {
	v:=p.Info.Types[x].Value
	if v==nil || v.Kind()!=constant.Int {return false}
	actual,ok:=constant.Int64Val(v)
	return ok && actual==want
}
func nativeBuiltinIterVariable(p *Package,x ast.Expr,v *types.Var)bool {
	id,_:=ast.Unparen(x).(*ast.Ident)
	return id!=nil && v!=nil && p.Info.ObjectOf(id)==v
}
func nativeBuiltinIterLen(p *Package,x ast.Expr)*ast.CallExpr {
	n,_:=ast.Unparen(x).(*ast.CallExpr)
	if n==nil || n.Ellipsis.IsValid() || len(n.Args)!=1 || !nativeBuiltinIterUniversal(p,n.Fun,"len") {return nil}
	return n
}
func nativeBuiltinIterStar(p *Package,x ast.Expr,v *types.Var)bool {
	n,_:=ast.Unparen(x).(*ast.StarExpr)
	return n!=nil && nativeBuiltinIterVariable(p,n.X,v)
}
func nativeBuiltinIterField(p *Package,x ast.Expr,recv,field *types.Var)bool {
	s,_:=ast.Unparen(x).(*ast.SelectorExpr)
	if s==nil || !nativeBuiltinIterVariable(p,s.X,recv) {return false}
	m:=p.Info.Selections[s]
	return m!=nil && m.Kind()==types.FieldVal && m.Obj()==field && len(m.Index())==1 && m.Indirect()
}

// A retained iterator-returning callback is not an ordinary Any-returning
// callback. Only this actual direct fourth argument, immutable capture,
// physical inner call and subsequent return upcast are admitted.
type nativeRetainedIterFunction struct {
	pkg *Package
	owner *types.Func
	iterator,op *types.Named
	operand *types.Var
	factory *ast.FuncDecl
	inner *ast.FuncLit
	capture *ordinaryRetainedLiteral
	delegate,returned *ast.CallExpr
}

func prepareNativeRetainedIterFunction(p *Package,owner,delegate *types.Func,
	iter,option *types.Named)*nativeRetainedIterFunction {
	if p==nil || p.Info==nil || p.Type==nil || owner==nil || delegate==nil || owner==delegate ||
		iter==nil || option==nil || ordinaryOwnedPullMethod(iter)==nil ||
		owner.Pkg()!=p.Type || delegate.Pkg()!=p.Type ||
		p.Type.Scope().Lookup(owner.Name())!=owner || p.Type.Scope().Lookup(delegate.Name())!=delegate {
		return nil
	}
	d:=logicalDecl(p,owner)
	sig,_:=owner.Type().(*types.Signature)
	target,_:=delegate.Type().(*types.Signature)
	if d==nil || d.Body==nil || len(d.Body.List)!=1 || sig==nil || target==nil ||
		sig.Recv()!=nil || target.Recv()!=nil || sig.Variadic() || target.Variadic() ||
		sig.Params().Len()!=4 || target.Params().Len()!=5 ||
		sig.Results().Len()!=1 || target.Results().Len()!=1 ||
		!types.Identical(sig.Results().At(0).Type(),option) ||
		!types.Identical(target.Results().At(0).Type(),option) {
		return nil
	}
	for i,k:=range []types.BasicKind{types.String,types.Int,types.Int} {
		if !types.Identical(sig.Params().At(i).Type(),types.Typ[k]) ||
			!types.Identical(target.Params().At(i).Type(),types.Typ[k]) {return nil}
	}
	if !types.Identical(target.Params().At(3).Type(),types.Typ[types.Bool]) {return nil}
	operand:=sig.Params().At(3)
	callable,_:=types.Unalias(operand.Type()).(*types.Signature)
	wrapper,_:=types.Unalias(target.Params().At(4).Type()).(*types.Signature)
	if !nativeRetainedIterSignature(callable,iter) ||
		!nativeRetainedIterSignature(wrapper,types.Universe.Lookup("any").Type()) {return nil}
	ret:=nativeBuiltinIterReturn(d.Body.List[0],1)
	if ret==nil {return nil}
	call,_:=ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if call==nil || call.Ellipsis.IsValid() || len(call.Args)!=5 {return nil}
	id,_:=ast.Unparen(call.Fun).(*ast.Ident)
	if id==nil || p.Info.Uses[id]!=delegate || !nativeBuiltinIterUniversal(p,call.Args[3],"true") {return nil}
	for i:=0;i<3;i++ {
		if !nativeBuiltinIterVariable(p,call.Args[i],sig.Params().At(i)) {return nil}
	}
	inner,_:=ast.Unparen(call.Args[4]).(*ast.FuncLit)
	if inner==nil || !types.Identical(p.Info.TypeOf(inner),wrapper) ||
		inner.Body==nil || len(inner.Body.List)!=1 {return nil}
	actual,_:=p.Info.TypeOf(inner).(*types.Signature)
	r:=nativeBuiltinIterReturn(inner.Body.List[0],1)
	if actual==nil || r==nil {return nil}
	value,_:=ast.Unparen(r.Results[0]).(*ast.CallExpr)
	if value==nil || value.Ellipsis.IsValid() || len(value.Args)!=2 ||
		!nativeBuiltinIterVariable(p,value.Fun,operand) ||
		!nativeBuiltinIterVariable(p,value.Args[0],actual.Params().At(0)) ||
		!nativeBuiltinIterVariable(p,value.Args[1],actual.Params().At(1)) ||
		!types.Identical(p.Info.TypeOf(value),iter) {return nil}
	capture:=planOrdinaryRetainedLiteral(p,d,inner,map[*types.Var]ordinaryRetainedCaptureKind{operand:ordinaryRetainedCallable})
	if capture==nil || len(capture.captures)!=1 || capture.captures[0].object!=operand || capture.captures[0].kind!=ordinaryRetainedCallable {return nil}
	return &nativeRetainedIterFunction{p,owner,iter,option,operand,d,inner,capture,call,value}
}

func nativeRetainedIterSignature(s *types.Signature,result types.Type)bool {
	return s!=nil && s.Recv()==nil && !s.Variadic() && s.TypeParams().Len()==0 &&
		s.Params().Len()==2 && s.Results().Len()==1 &&
		exactRecursiveEmptyInterface(s.Params().At(0).Type()) &&
		types.Identical(s.Params().At(1).Type(),types.NewSlice(types.Universe.Lookup("any").Type())) &&
		types.Identical(s.Results().At(0).Type(),result)
}
func (q *nativeRetainedIterFunction) returnedPullOffer()(ordinaryOwnedPullSite,bool) {
	if q==nil || q.returned==nil || q.capture==nil {return ordinaryOwnedPullSite{},false}
	return ordinaryOwnedPullSite{pkg:q.pkg,expr:q.returned,want:types.Universe.Lookup("any").Type()},true
}

// Native owners of the actual variadic NewIter factory. Empty is a
// real value receiver; Unit and Slice are real pointer owners. The
// Slice constructor copies its header, preserving aliases and original
// one-by-one mutation, never a detached host iterator or Vec clone.
type nativeBuiltinIterBindings struct {
	protocol *types.Named
	factory *types.Func
	empty,unit,slice *types.Named
}
type nativeBuiltinIterReceiverSources struct {
	pkg *Package
	methods [3]*ast.FuncDecl
	fns [3]*types.Func
}
type nativeBuiltinIterSource struct {owner *nativeBuiltinIterReceiverSources}
type nativeBuiltinIterPlan struct {
	owner *nativeBuiltinIterSource
	bind nativeBuiltinIterBindings
	factory *ast.FuncDecl
	offers []ordinaryOwnedPullSite
}

func prepareNativeBuiltinIterPlan(p *Package,protocol *types.Named,factory,push *types.Func)*nativeBuiltinIterPlan {
	if p==nil || p.Info==nil || p.Type==nil || protocol==nil || factory==nil ||
		factory.Pkg()!=p.Type || p.Type.Scope().Lookup(factory.Name())!=factory ||
		ordinaryOwnedPullMethod(protocol)==nil {return nil}
	d:=logicalDecl(p,factory)
	sig,_:=factory.Type().(*types.Signature)
	if d==nil || d.Body==nil || len(d.Body.List)!=1 || sig==nil || sig.Recv()!=nil || !sig.Variadic() ||
		sig.Params().Len()!=1 || sig.Results().Len()!=1 ||
		!types.Identical(sig.Params().At(0).Type(),types.NewSlice(types.Universe.Lookup("any").Type())) ||
		!types.Identical(sig.Results().At(0).Type(),protocol) {return nil}
	values:=sig.Params().At(0)
	sw,_:=d.Body.List[0].(*ast.SwitchStmt)
	if sw==nil || sw.Init!=nil || sw.Tag==nil || sw.Body==nil || len(sw.Body.List)!=3 {return nil}
	length:=nativeBuiltinIterLen(p,sw.Tag)
	if length==nil || !nativeBuiltinIterVariable(p,length.Args[0],values) {return nil}
	arms:=[3]*ast.CaseClause{}
	for i,raw:=range sw.Body.List {
		a,_:=raw.(*ast.CaseClause)
		if a==nil {return nil}
		if i<2 {
			if len(a.List)!=1 || !nativeBuiltinIterInt(p,a.List[0],int64(i)) || len(a.Body)!=1 {return nil}
		} else if len(a.List)!=0 || len(a.Body)!=2 {return nil}
		arms[i]=a
	}
	zero:=nativeBuiltinIterReturn(arms[0].Body[0],1)
	one:=nativeBuiltinIterReturn(arms[1].Body[0],1)
	many:=nativeBuiltinIterReturn(arms[2].Body[1],1)
	if zero==nil || one==nil || many==nil {return nil}
	emptyLit,_:=ast.Unparen(zero.Results[0]).(*ast.CompositeLit)
	unitAddr,_:=ast.Unparen(one.Results[0]).(*ast.UnaryExpr)
	if emptyLit==nil || len(emptyLit.Elts)!=0 || unitAddr==nil || unitAddr.Op!=token.AND {return nil}
	unitLit,_:=ast.Unparen(unitAddr.X).(*ast.CompositeLit)
	if unitLit==nil || len(unitLit.Elts)!=1 {return nil}
	empty,_:=types.Unalias(p.Info.TypeOf(emptyLit)).(*types.Named)
	unit,_:=types.Unalias(p.Info.TypeOf(unitLit)).(*types.Named)
	if empty==nil || unit==nil || empty.Obj().Pkg()!=p.Type || unit.Obj().Pkg()!=p.Type {return nil}
	es,_:=empty.Underlying().(*types.Struct)
	us,_:=unit.Underlying().(*types.Struct)
	if es==nil || es.NumFields()!=0 || us==nil || us.NumFields()!=2 {return nil}
	value,done:=us.Field(0),us.Field(1)
	if !exactRecursiveEmptyInterface(value.Type()) || !types.Identical(done.Type(),types.Typ[types.Bool]) {return nil}
	pair,_:=unitLit.Elts[0].(*ast.KeyValueExpr)
	if pair==nil {return nil}
	key,_:=pair.Key.(*ast.Ident)
	index,_:=ast.Unparen(pair.Value).(*ast.IndexExpr)
	if key==nil || p.Info.ObjectOf(key)!=value || index==nil ||
		!nativeBuiltinIterVariable(p,index.X,values) || !nativeBuiltinIterInt(p,index.Index,0) {return nil}
	assign,_:=arms[2].Body[0].(*ast.AssignStmt)
	if assign==nil || assign.Tok!=token.DEFINE || len(assign.Lhs)!=1 || len(assign.Rhs)!=1 {return nil}
	id,_:=ast.Unparen(assign.Lhs[0]).(*ast.Ident)
	conv,_:=ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
	if id==nil || conv==nil || len(conv.Args)!=1 || conv.Ellipsis.IsValid() || !p.Info.Types[conv.Fun].IsType() ||
		!nativeBuiltinIterVariable(p,conv.Args[0],values) {return nil}
	local,_:=p.Info.Defs[id].(*types.Var)
	slice,_:=types.Unalias(p.Info.TypeOf(conv)).(*types.Named)
	manyAddr,_:=ast.Unparen(many.Results[0]).(*ast.UnaryExpr)
	if local==nil || slice==nil || slice.Obj().Pkg()!=p.Type ||
		!types.Identical(local.Type(),slice) ||
		!types.Identical(slice.Underlying(),types.NewSlice(types.Universe.Lookup("any").Type())) ||
		manyAddr==nil || manyAddr.Op!=token.AND || !nativeBuiltinIterVariable(p,manyAddr.X,local) {return nil}
	q:=&nativeBuiltinIterPlan{owner:&nativeBuiltinIterSource{owner:&nativeBuiltinIterReceiverSources{pkg:p}},
		bind:nativeBuiltinIterBindings{protocol,factory,empty,unit,slice},factory:d}
	next:=ordinaryOwnedPullMethod(protocol)
	for i,t:=range []types.Type{empty,types.NewPointer(unit),types.NewPointer(slice)} {
		m:=types.NewMethodSet(t).Lookup(next.Pkg(),next.Name())
		if m==nil || len(m.Index())!=1 || !types.AssignableTo(t,protocol) {return nil}
		f,_:=m.Obj().(*types.Func)
		if f==nil || f.Pkg()!=p.Type {return nil}
		decl:=logicalDecl(p,f)
		if decl==nil || !ordinaryOwnedPullResult(f.Type().(*types.Signature)) ||
			!types.Identical(f.Type().(*types.Signature).Recv().Type(),t) ||
			!q.checkNext(decl,f,i,value,done) {return nil}
		q.owner.owner.methods[i],q.owner.owner.fns[i]=decl,f
	}
	for _,r:=range []*ast.ReturnStmt{zero,one,many} {
		q.offers=append(q.offers,ordinaryOwnedPullSite{pkg:p,expr:ast.Unparen(r.Results[0]),want:protocol})
	}
	// Any additional construction of a concrete builtin iterator must
	// be the exact original empty-iterator push into the actual VM.
	for _,file:=range p.Files {
		parents:=parentNodes(file)
		for node:=range ast.Preorder(file) {
			lit,_:=node.(*ast.CompositeLit)
			if lit==nil || lit==emptyLit || lit==unitLit {continue}
			t:=p.Info.TypeOf(lit)
			if types.Identical(t,unit) || types.Identical(t,slice) {return nil}
			if !types.Identical(t,empty) {continue}
			call,_:=parents[lit].(*ast.CallExpr)
			if push==nil || call==nil || len(call.Args)!=1 || call.Args[0]!=lit ||
				ordinaryVMCallDirectMethod(p.Info,call)!=push || len(lit.Elts)!=0 {return nil}
			q.offers=append(q.offers,ordinaryOwnedPullSite{pkg:p,expr:lit,want:types.Universe.Lookup("any").Type()})
		}
	}
	return q
}

func (q *nativeBuiltinIterPlan) checkNext(d *ast.FuncDecl,f *types.Func,i int,value,done *types.Var)bool {
	p:=q.owner.owner.pkg
	if d.Body==nil {return false}
	b:=d.Body.List
	recv:=f.Type().(*types.Signature).Recv()
	depleted:=func(s ast.Stmt)bool{
		r:=nativeBuiltinIterReturn(s,2)
		return r!=nil && nativeBuiltinIterUniversal(p,r.Results[0],"nil") && nativeBuiltinIterUniversal(p,r.Results[1],"false")
	}
	if i==0 {return len(b)==1 && depleted(b[0])}
	if recv==nil || len(b)!=i+2 {return false}
	guard,_:=b[0].(*ast.IfStmt)
	if guard==nil || guard.Init!=nil || guard.Else!=nil || guard.Body==nil ||
		len(guard.Body.List)!=1 || !depleted(guard.Body.List[0]) {return false}
	if i==1 {
		put,_:=b[1].(*ast.AssignStmt)
		r:=nativeBuiltinIterReturn(b[2],2)
		return nativeBuiltinIterField(p,guard.Cond,recv,done) &&
			put!=nil && put.Tok==token.ASSIGN && len(put.Lhs)==1 && len(put.Rhs)==1 &&
			nativeBuiltinIterField(p,put.Lhs[0],recv,done) && nativeBuiltinIterUniversal(p,put.Rhs[0],"true") &&
			r!=nil && nativeBuiltinIterField(p,r.Results[0],recv,value) && nativeBuiltinIterUniversal(p,r.Results[1],"true")
	}
	cmp,_:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if cmp==nil || cmp.Op!=token.EQL || !nativeBuiltinIterInt(p,cmp.Y,0) {return false}
	length:=nativeBuiltinIterLen(p,cmp.X)
	if length==nil || !nativeBuiltinIterStar(p,length.Args[0],recv) {return false}
	get,_:=b[1].(*ast.AssignStmt)
	put,_:=b[2].(*ast.AssignStmt)
	if get==nil || get.Tok!=token.DEFINE || len(get.Lhs)!=1 || len(get.Rhs)!=1 ||
		put==nil || put.Tok!=token.ASSIGN || len(put.Lhs)!=1 || len(put.Rhs)!=1 ||
		!nativeBuiltinIterStar(p,put.Lhs[0],recv) {return false}
	id,_:=ast.Unparen(get.Lhs[0]).(*ast.Ident)
	index,_:=ast.Unparen(get.Rhs[0]).(*ast.IndexExpr)
	view,_:=ast.Unparen(put.Rhs[0]).(*ast.SliceExpr)
	if id==nil || index==nil || view==nil || !nativeBuiltinIterStar(p,index.X,recv) || !nativeBuiltinIterInt(p,index.Index,0) ||
		!nativeBuiltinIterStar(p,view.X,recv) || view.Low==nil || !nativeBuiltinIterInt(p,view.Low,1) ||
		view.High!=nil || view.Max!=nil || view.Slice3 {return false}
	v,_:=p.Info.Defs[id].(*types.Var)
	r:=nativeBuiltinIterReturn(b[3],2)
	return v!=nil && exactRecursiveEmptyInterface(v.Type()) && r!=nil &&
		nativeBuiltinIterVariable(p,r.Results[0],v) && nativeBuiltinIterUniversal(p,r.Results[1],"true")
}

func(q *nativeBuiltinIterPlan) pullOwners()[]ordinaryOwnedPullOwner {
	if q==nil || q.owner==nil || q.owner.owner==nil {return nil}
	p:=q.owner.owner.pkg
	out:=make([]ordinaryOwnedPullOwner,0,3)
	for _,d:=range q.owner.owner.methods {out=append(out,ordinaryOwnedPullOwner{pkg:p,method:d})}
	return out
}
func(q *nativeBuiltinIterPlan) pullOffers()[]ordinaryOwnedPullSite {
	if q==nil {return nil}
	return append([]ordinaryOwnedPullSite(nil),q.offers...)
}
func(q *nativeBuiltinIterPlan) matchesPull(pull *ordinaryOwnedPullProtocol)bool {
	if q==nil || q.owner==nil || q.owner.owner==nil || pull==nil || pull.iface!=q.bind.protocol {
		return false
	}
	if !pull.pkgs[q.owner.owner.pkg] {return false}
	for _,offer:=range q.offers {
		b,ok:=pull.sites[ast.Unparen(offer.expr)]
		if !ok || !types.Identical(b.want,offer.want) || !types.Identical(b.source,offer.pkg.Info.TypeOf(offer.expr)) || b.method==nil {
			return false
		}
	}
	return true
}
