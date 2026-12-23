package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strconv"
)

// Original CLI YAML normalization operates on Go dynamic values after
// Decode, not a parser's chosen JSON-like value tree. This source receipt
// keeps mixed-map keys, Time values, copies and in-place slice mutations
// distinct. It supplies no YAML parser, map/hash/tag, or fmt authorization.
type nativeYAMLNormalizationSource struct {
	pkg *Package
	file *ast.File
	fn *types.Func
	switchSite *ast.TypeSwitchStmt
	argument *types.Var
	mixed,object,array,wall,other *ast.CaseClause
	mixedKey *ast.CallExpr
	timestamp *ast.CallExpr
	children [3]*ast.CallExpr
	freshMaps [2]*ast.CallExpr
	arrayStore *ast.IndexExpr
	wallType *types.Named
}

func nativeYAMLMap(t types.Type,mixed bool) *types.Map {
	if t==nil { return nil }
	m,_:=types.Unalias(t).(*types.Map)
	if m==nil || !exactRecursiveEmptyInterface(m.Elem()) { return nil }
	if mixed {
		if !exactRecursiveEmptyInterface(m.Key()) { return nil }
	} else if !types.Identical(m.Key(),types.Typ[types.String]) { return nil }
	return m
}
func nativeYAMLDirectRecursion(p *Package,fn *types.Func,x ast.Expr,arg *types.Var) *ast.CallExpr {
	call:=logicalCall(x)
	if call==nil || call.Ellipsis.IsValid() || len(call.Args)!=1 ||
		logicalID(p.Info,call.Fun,false)!=fn || logicalID(p.Info,call.Args[0],false)!=arg { return nil }
	return call
}
func nativeYAMLReturnVar(info *types.Info,st ast.Stmt,v *types.Var) bool {
	r,_:=st.(*ast.ReturnStmt)
	return v!=nil && r!=nil && len(r.Results)==1 && logicalID(info,r.Results[0],false)==v
}

func (q *nativeYAMLNormalizationSource) matchMap(arm *ast.CaseClause,src *types.Var,mixed bool) bool {
	if q==nil || arm==nil || src==nil || len(arm.Body)!=3 || nativeYAMLMap(src.Type(),mixed)==nil { return false }
	p,info:=q.pkg,q.pkg.Info
	dst,makeCall:=logicalInitCall(info,arm.Body[0])
	if dst==nil || nativeYAMLMap(dst.Type(),false)==nil || makeCall==nil || makeCall.Ellipsis.IsValid() ||
		len(makeCall.Args)!=2 || logicalID(info,makeCall.Fun,false)!=types.Universe.Lookup("make") ||
		!info.Types[makeCall.Args[0]].IsType() || !types.Identical(info.TypeOf(makeCall.Args[0]),dst.Type()) ||
		!types.Identical(info.TypeOf(makeCall),dst.Type()) || !nativeYAMLReturnVar(info,arm.Body[2],dst) { return false }
	length:=logicalCall(makeCall.Args[1])
	if length==nil || len(length.Args)!=1 || length.Ellipsis.IsValid() ||
		logicalID(info,length.Fun,false)!=types.Universe.Lookup("len") ||
		logicalID(info,length.Args[0],false)!=src { return false }
	r,_:=arm.Body[1].(*ast.RangeStmt)
	if r==nil || r.Tok!=token.DEFINE || r.Body==nil || len(r.Body.List)!=1 ||
		logicalID(info,r.X,false)!=src { return false }
	k,_:=logicalID(info,r.Key,true).(*types.Var)
	v,_:=logicalID(info,r.Value,true).(*types.Var)
	store,_:=r.Body.List[0].(*ast.AssignStmt)
	if k==nil || v==nil || !exactRecursiveEmptyInterface(v.Type()) || store==nil ||
		store.Tok!=token.ASSIGN || len(store.Lhs)!=1 || len(store.Rhs)!=1 { return false }
	index,_:=ast.Unparen(store.Lhs[0]).(*ast.IndexExpr)
	child:=nativeYAMLDirectRecursion(p,q.fn,store.Rhs[0],v)
	if index==nil || child==nil || logicalID(info,index.X,false)!=dst { return false }
	if mixed {
		if !exactRecursiveEmptyInterface(k.Type()) { return false }
		print:=logicalCall(index.Index)
		f:=exactEncoderForeignFunc(info,print,"fmt","Sprint")
		if f==nil || print==nil || print.Ellipsis.IsValid() || len(print.Args)!=1 ||
			logicalID(info,print.Args[0],false)!=k { return false }
		sig:=f.Type().(*types.Signature)
		if sig.Recv()!=nil || !sig.Variadic() || sig.Params().Len()!=1 || sig.Results().Len()!=1 ||
			!types.Identical(sig.Results().At(0).Type(),types.Typ[types.String]) { return false }
		s,_:=sig.Params().At(0).Type().(*types.Slice)
		if s==nil || !exactRecursiveEmptyInterface(s.Elem()) { return false }
		q.mixed=arm
		q.mixedKey=print
		q.children[0],q.freshMaps[0]=child,makeCall
	} else {
		if !types.Identical(k.Type(),types.Typ[types.String]) || logicalID(info,index.Index,false)!=k { return false }
		q.object=arm
		q.children[1],q.freshMaps[1]=child,makeCall
	}
	return true
}

func (q *nativeYAMLNormalizationSource) matchArray(arm *ast.CaseClause,src *types.Var) bool {
	if q==nil || arm==nil || src==nil || len(arm.Body)!=2 || ordinaryAnyCollectionTag(src.Type())!="Array" { return false }
	info:=q.pkg.Info
	r,_:=arm.Body[0].(*ast.RangeStmt)
	if r==nil || r.Tok!=token.DEFINE || r.Body==nil || len(r.Body.List)!=1 ||
		logicalID(info,r.X,false)!=src || !nativeYAMLReturnVar(info,arm.Body[1],src) { return false }
	i,_:=logicalID(info,r.Key,true).(*types.Var)
	v,_:=logicalID(info,r.Value,true).(*types.Var)
	as,_:=r.Body.List[0].(*ast.AssignStmt)
	if i==nil || !types.Identical(i.Type(),types.Typ[types.Int]) || v==nil || !exactRecursiveEmptyInterface(v.Type()) ||
		as==nil || as.Tok!=token.ASSIGN || len(as.Lhs)!=1 || len(as.Rhs)!=1 { return false }
	index,_:=ast.Unparen(as.Lhs[0]).(*ast.IndexExpr)
	child:=nativeYAMLDirectRecursion(q.pkg,q.fn,as.Rhs[0],v)
	if index==nil || child==nil || logicalID(info,index.X,false)!=src || logicalID(info,index.Index,false)!=i { return false }
	q.array,q.arrayStore,q.children[2]=arm,index,child
	return true
}

func (q *nativeYAMLNormalizationSource) matchTime(arm *ast.CaseClause,src *types.Var,n *types.Named) bool {
	if q==nil || arm==nil || src==nil || n==nil || !types.Identical(src.Type(),n) || len(arm.Body)!=1 { return false }
	info:=q.pkg.Info
	ret,_:=arm.Body[0].(*ast.ReturnStmt)
	if ret==nil || len(ret.Results)!=1 { return false }
	call:=logicalCall(ret.Results[0])
	if call==nil || call.Ellipsis.IsValid() || len(call.Args)!=1 { return false }
	sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel==nil || logicalID(info,sel.X,false)!=src { return false }
	got,want:=info.Selections[sel],types.NewMethodSet(n).Lookup(nil,"Format")
	if got==nil || want==nil || got.Kind()!=types.MethodVal || got.Obj()!=want.Obj() ||
		!types.Identical(got.Recv(),n) || !slices.Equal(got.Index(),want.Index()) { return false }
	f,_:=got.Obj().(*types.Func)
	if f==nil || f.Pkg()!=n.Obj().Pkg() { return false }
	sig:=f.Type().(*types.Signature)
	if sig.Recv()==nil || !types.Identical(sig.Recv().Type(),n) || sig.Variadic() || sig.Params().Len()!=1 ||
		sig.Results().Len()!=1 || !types.Identical(sig.Params().At(0).Type(),types.Typ[types.String]) ||
		!types.Identical(sig.Results().At(0).Type(),types.Typ[types.String]) { return false }
	layout,_:=ast.Unparen(call.Args[0]).(*ast.SelectorExpr)
	if layout==nil || info.Selections[layout]!=nil { return false }
	binding,_:=logicalID(info,layout.X,false).(*types.PkgName)
	k,_:=info.Uses[layout.Sel].(*types.Const)
	if binding==nil || binding.Imported()!=n.Obj().Pkg() || k==nil ||
		k!=binding.Imported().Scope().Lookup("RFC3339") || k.Val().Kind()!=constant.String ||
		constant.StringVal(k.Val())!="2006-01-02T15:04:05Z07:00" { return false }
	q.wall,q.wallType,q.timestamp=arm,n,call
	return true
}

func prepareNativeYAMLNormalizationSource(p *Package,fn *types.Func) *nativeYAMLNormalizationSource {
	if p==nil || p.Info==nil || p.Type==nil || fn==nil || fn.Pkg()!=p.Type || fn.Exported() || fn.Parent()!=p.Type.Scope() { return nil }
	sig:=fn.Type().(*types.Signature)
	decl:=logicalDecl(p,fn)
	if sig.Recv()!=nil || sig.Variadic() || sig.Params().Len()!=1 || sig.Results().Len()!=1 ||
		!exactRecursiveEmptyInterface(sig.Params().At(0).Type()) || !exactRecursiveEmptyInterface(sig.Results().At(0).Type()) ||
		decl==nil || decl.Body==nil || len(decl.Body.List)!=1 { return nil }
	sw,_:=decl.Body.List[0].(*ast.TypeSwitchStmt)
	if sw==nil || sw.Init!=nil || sw.Body==nil || len(sw.Body.List)!=5 { return nil }
	bind,_:=sw.Assign.(*ast.AssignStmt)
	if bind==nil || bind.Tok!=token.DEFINE || len(bind.Lhs)!=1 || len(bind.Rhs)!=1 { return nil }
	assertion,_:=ast.Unparen(bind.Rhs[0]).(*ast.TypeAssertExpr)
	if assertion==nil || assertion.Type!=nil || logicalID(p.Info,assertion.X,false)!=sig.Params().At(0) { return nil }
	q:=&nativeYAMLNormalizationSource{pkg:p,fn:fn,switchSite:sw,argument:sig.Params().At(0)}
	for _,raw:=range sw.Body.List {
		arm,_:=raw.(*ast.CaseClause)
		if arm==nil || len(arm.List)>1 { return nil }
		alias,_:=p.Info.Implicits[arm].(*types.Var)
		if alias==nil { return nil }
		if len(arm.List)==0 {
			if q.other!=nil || !exactRecursiveEmptyInterface(alias.Type()) || len(arm.Body)!=1 ||
				!nativeYAMLReturnVar(p.Info,arm.Body[0],alias) { return nil }
			q.other=arm
			continue
		}
		ty:=p.Info.TypeOf(arm.List[0])
		if ty==nil || !types.Identical(alias.Type(),ty) || !p.Info.Types[arm.List[0]].IsType() { return nil }
		switch {
		case nativeYAMLMap(ty,true)!=nil:
			if q.mixed!=nil || !q.matchMap(arm,alias,true) { return nil }
		case nativeYAMLMap(ty,false)!=nil:
			if q.object!=nil || !q.matchMap(arm,alias,false) { return nil }
		case ordinaryAnyCollectionTag(ty)=="Array":
			if q.array!=nil || !q.matchArray(arm,alias) { return nil }
		default:
			n:=canonicalEncoderForeignType(ty,"time","Time")
			if n==nil || q.wall!=nil || !q.matchTime(arm,alias,n) { return nil }
		}
	}
	if q.mixed==nil || q.object==nil || q.array==nil || q.wall==nil || q.other==nil { return nil }
	for _,f:=range p.Files {
		for _,d:=range f.Decls {
			if d==decl { if q.file!=nil { return nil };q.file=f }
		}
	}
	if q.file==nil { return nil }
	return q
}

// The selected YAML iterator must retain actual Decoder, inputReader,
// filename and error fields. Decode fills the one original local any;
// success normalizes it, EOF stops, and a non-EOF cause goes into the
// real fresh nominal parse-error wrapper before returning the same field.
type nativeYAMLNextSource struct {
	normalizer *nativeYAMLNormalizationSource
	pkg *Package
	file *ast.File
	method *types.Func
	owner *types.Named
	decoder,input,name,status *types.Var
	value *types.Var
	decode,normalize,contents *ast.CallExpr
	cause *types.Var
	errorBirth *ast.UnaryExpr
	errorStore *ast.AssignStmt
	errorReturn *ast.ReturnStmt
	eof *ast.SelectorExpr
}

func nativeYAMLField(info *types.Info,recv *types.Var,x ast.Expr) *types.Var {
	s,_:=ast.Unparen(x).(*ast.SelectorExpr)
	if s==nil || logicalID(info,s.X,false)!=recv { return nil }
	m:=info.Selections[s]
	if m==nil || m.Kind()!=types.FieldVal || len(m.Index())!=1 || !types.Identical(m.Recv(),recv.Type()) { return nil }
	v,_:=m.Obj().(*types.Var)
	return v
}
func nativeYAMLNil(info *types.Info,x ast.Expr) bool { return x!=nil && logicalID(info,x,false)==types.Universe.Lookup("nil") }
func nativeYAMLBool(info *types.Info,x ast.Expr,want bool) bool {
	v:=info.Types[x].Value
	return v!=nil && v.Kind()==constant.Bool && constant.BoolVal(v)==want
}
func nativeYAMLNilReturn(info *types.Info,stmt ast.Stmt) bool {
	ret,_:=stmt.(*ast.ReturnStmt)
	return ret!=nil && len(ret.Results)==2 && nativeYAMLNil(info,ret.Results[0]) && nativeYAMLBool(info,ret.Results[1],false)
}
func nativeYAMLEOF(info *types.Info,x ast.Expr) *ast.SelectorExpr {
	s,_:=ast.Unparen(x).(*ast.SelectorExpr)
	if s==nil || info.Selections[s]!=nil || !goError(info.TypeOf(x)) { return nil }
	b,_:=logicalID(info,s.X,false).(*types.PkgName)
	if b==nil || b.Imported()==nil || b.Imported().Path()!="io" ||
		info.Uses[s.Sel]!=b.Imported().Scope().Lookup("EOF") { return nil }
	return s
}

func matchNativeYAMLNext(q *nativeYAMLNormalizationSource,f *ast.File,decl *ast.FuncDecl,normalize *ast.CallExpr) *nativeYAMLNextSource {
	if q==nil || f==nil || decl==nil || decl.Recv==nil || decl.Body==nil || len(decl.Body.List)!=4 ||
		normalize==nil || len(normalize.Args)!=1 { return nil }
	p,info:=q.pkg,q.pkg.Info
	method,_:=info.Defs[decl.Name].(*types.Func)
	if method==nil || method.Pkg()!=p.Type { return nil }
	sig:=method.Type().(*types.Signature)
	if sig.Recv()==nil || sig.Variadic() || sig.Params().Len()!=0 || sig.Results().Len()!=2 ||
		!exactRecursiveEmptyInterface(sig.Results().At(0).Type()) || !types.Identical(sig.Results().At(1).Type(),types.Typ[types.Bool]) { return nil }
	recv:=sig.Recv()
	owner:=privateMarshalDirectPtr(recv.Type(),p.Type)
	if owner==nil { return nil }
	b:=decl.Body.List
	prior,_:=b[0].(*ast.IfStmt)
	if prior==nil || prior.Init!=nil || prior.Else!=nil || prior.Body==nil || len(prior.Body.List)!=1 ||
		!nativeYAMLNilReturn(info,prior.Body.List[0]) { return nil }
	cond,_:=ast.Unparen(prior.Cond).(*ast.BinaryExpr)
	if cond==nil || cond.Op!=token.NEQ || !nativeYAMLNil(info,cond.Y) { return nil }
	status:=nativeYAMLField(info,recv,cond.X)
	if status==nil || !goError(status.Type()) { return nil }
	ds,_:=b[1].(*ast.DeclStmt)
	if ds==nil { return nil }
	gd,_:=ds.Decl.(*ast.GenDecl)
	if gd==nil || gd.Tok!=token.VAR || len(gd.Specs)!=1 { return nil }
	vs,_:=gd.Specs[0].(*ast.ValueSpec)
	if vs==nil || len(vs.Names)!=1 || len(vs.Values)!=0 || vs.Type==nil { return nil }
	value,_:=info.Defs[vs.Names[0]].(*types.Var)
	if value==nil || !exactRecursiveEmptyInterface(value.Type()) { return nil }
	guard,_:=b[2].(*ast.IfStmt)
	if guard==nil || guard.Else!=nil || guard.Body==nil || len(guard.Body.List)!=3 { return nil }
	cause,decode:=cliDrainInit(info,guard.Init)
	if cause==nil || !goError(cause.Type()) || decode==nil || decode.Ellipsis.IsValid() ||
		len(decode.Args)!=1 || !nativeYAMLNil(info,cliDrainNE(info,guard.Cond,cause)) { return nil }
	addr,_:=ast.Unparen(decode.Args[0]).(*ast.UnaryExpr)
	if addr==nil || addr.Op!=token.AND || logicalID(info,addr.X,false)!=value { return nil }
	sel,_:=ast.Unparen(decode.Fun).(*ast.SelectorExpr)
	if sel==nil { return nil }
	decoder:=nativeYAMLField(info,recv,sel.X)
	if decoder==nil { return nil }
	ptr,_:=types.Unalias(decoder.Type()).(*types.Pointer)
	if ptr==nil || canonicalEncoderForeignType(ptr.Elem(),"gopkg.in/yaml.v3","Decoder")==nil { return nil }
	got,want:=info.Selections[sel],types.NewMethodSet(ptr).Lookup(nil,"Decode")
	if got==nil || want==nil || got.Kind()!=types.MethodVal || got.Obj()!=want.Obj() ||
		!types.Identical(got.Recv(),ptr) || !slices.Equal(got.Index(),want.Index()) { return nil }
	ms:=got.Obj().(*types.Func).Type().(*types.Signature)
	if ms.Recv()==nil || ms.Variadic() || ms.Params().Len()!=1 ||
		!exactRecursiveEmptyInterface(ms.Params().At(0).Type()) || ms.Results().Len()!=1 || !goError(ms.Results().At(0).Type()) { return nil }
	eofGuard,_:=guard.Body.List[0].(*ast.IfStmt)
	if eofGuard==nil || eofGuard.Init!=nil || eofGuard.Else!=nil || eofGuard.Body==nil || len(eofGuard.Body.List)!=2 ||
		!nativeYAMLNilReturn(info,eofGuard.Body.List[1]) { return nil }
	eq,_:=ast.Unparen(eofGuard.Cond).(*ast.BinaryExpr)
	if eq==nil || eq.Op!=token.EQL || logicalID(info,eq.X,false)!=cause { return nil }
	eof:=nativeYAMLEOF(info,eq.Y)
	assign,_:=eofGuard.Body.List[0].(*ast.AssignStmt)
	if eof==nil || assign==nil || assign.Tok!=token.ASSIGN || len(assign.Lhs)!=1 || len(assign.Rhs)!=1 ||
		nativeYAMLField(info,recv,assign.Lhs[0])!=status || logicalID(info,assign.Rhs[0],false)!=cause { return nil }
	store,_:=guard.Body.List[1].(*ast.AssignStmt)
	if store==nil || store.Tok!=token.ASSIGN || len(store.Lhs)!=1 || len(store.Rhs)!=1 ||
		nativeYAMLField(info,recv,store.Lhs[0])!=status { return nil }
	birth,_:=ast.Unparen(store.Rhs[0]).(*ast.UnaryExpr)
	if birth==nil || birth.Op!=token.AND { return nil }
	lit,_:=ast.Unparen(birth.X).(*ast.CompositeLit)
	record:=privateMarshalDirectPtr(info.TypeOf(birth),p.Type)
	if record==nil || lit==nil || !types.Identical(info.TypeOf(lit),record) || len(lit.Elts)!=3 ||
		!types.Implements(types.NewPointer(record),types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) { return nil }
	fields,_:=record.Underlying().(*types.Struct)
	if fields==nil || fields.NumFields()!=3 || !types.Identical(fields.Field(0).Type(),types.Typ[types.String]) ||
		!types.Identical(fields.Field(1).Type(),types.Typ[types.String]) || !goError(fields.Field(2).Type()) { return nil }
	name:=nativeYAMLField(info,recv,lit.Elts[0])
	contents:=logicalCall(lit.Elts[1])
	if name==nil || !types.Identical(name.Type(),types.Typ[types.String]) ||
		contents==nil || contents.Ellipsis.IsValid() || len(contents.Args)!=2 ||
		!nativeYAMLNil(info,contents.Args[0]) || !nativeYAMLNil(info,contents.Args[1]) ||
		logicalID(info,lit.Elts[2],false)!=cause { return nil }
	cs,_:=ast.Unparen(contents.Fun).(*ast.SelectorExpr)
	if cs==nil { return nil }
	input:=nativeYAMLField(info,recv,cs.X)
	if input==nil || privateMarshalDirectPtr(input.Type(),p.Type)==nil { return nil }
	cm,expect:=info.Selections[cs],types.NewMethodSet(input.Type()).Lookup(p.Type,"getContents")
	if cm==nil || expect==nil || cm.Kind()!=types.MethodVal || cm.Obj()!=expect.Obj() ||
		!types.Identical(cm.Recv(),input.Type()) || !slices.Equal(cm.Index(),expect.Index()) { return nil }
	get:=cm.Obj().(*types.Func).Type().(*types.Signature)
	if get.Recv()==nil || get.Params().Len()!=2 || get.Results().Len()!=1 || get.Variadic() ||
		!types.Identical(get.Params().At(0).Type(),types.NewPointer(types.Typ[types.Int64])) ||
		!types.Identical(get.Params().At(1).Type(),types.NewPointer(types.Typ[types.Int])) ||
		!types.Identical(get.Results().At(0).Type(),types.Typ[types.String]) { return nil }
	errorReturn,_:=guard.Body.List[2].(*ast.ReturnStmt)
	success,_:=b[3].(*ast.ReturnStmt)
	if errorReturn==nil || len(errorReturn.Results)!=2 || nativeYAMLField(info,recv,errorReturn.Results[0])!=status ||
		!nativeYAMLBool(info,errorReturn.Results[1],true) || success==nil || len(success.Results)!=2 ||
		logicalCall(success.Results[0])!=normalize || logicalID(info,normalize.Args[0],false)!=value ||
		!nativeYAMLBool(info,success.Results[1],true) { return nil }
	uses:=0
	for id,obj:=range info.Uses {
		if obj==value {
			if id!=cliMarshalWriterIdent(addr.X) && id!=cliMarshalWriterIdent(normalize.Args[0]) { return nil }
			uses++
		}
	}
	if uses!=2 { return nil }
	return &nativeYAMLNextSource{q,p,f,method,owner,decoder,input,name,status,value,decode,normalize,contents,cause,birth,store,errorReturn,eof}
}

func prepareNativeYAMLNextSource(q *nativeYAMLNormalizationSource) *nativeYAMLNextSource {
	if q==nil || q.pkg==nil || q.fn==nil { return nil }
	p:=q.pkg
	var out *nativeYAMLNextSource
	seen:=map[*ast.CallExpr]bool{}
	for _,f:=range p.Files {
		parents:=parentNodes(f)
		for n:=range ast.Preorder(f) {
			id,_:=n.(*ast.Ident)
			if id==nil || p.Info.Uses[id]!=q.fn { continue }
			call:=nativeEncoderDirectRootCall(p,parents,id,q.fn)
			if call==nil || seen[call] { return nil }
			seen[call]=true
			if slices.Contains(q.children[:],call) { continue }
			if out!=nil { return nil }
			out=matchNativeYAMLNext(q,f,encoderRootEnclosingDecl(parents,id),call)
			if out==nil { return nil }
		}
	}
	if len(seen)!=4 { return nil }
	return out
}

type nativeYAMLFactorySource struct {
	next *nativeYAMLNextSource
	fn *types.Func
	decl *ast.FuncDecl
	file *ast.File
	spec *ast.ImportSpec
	binding *types.PkgName
	reader *types.Var
	inputCtor,decoderCtor *ast.CallExpr
	input,decoder *types.Var
	box *ast.UnaryExpr
}

func matchNativeYAMLFactory(q *nativeYAMLNextSource,f *ast.File,decl *ast.FuncDecl) *nativeYAMLFactorySource {
	if q==nil || f==nil || decl==nil || decl.Recv!=nil || decl.Body==nil || len(decl.Body.List)!=3 { return nil }
	p,info:=q.pkg,q.pkg.Info
	fn,_:=info.Defs[decl.Name].(*types.Func)
	if fn==nil || fn.Pkg()!=p.Type || fn.Parent()!=p.Type.Scope() || fn.Exported() { return nil }
	sig:=fn.Type().(*types.Signature)
	if sig.Recv()!=nil || sig.Variadic() || sig.Params().Len()!=2 || sig.Results().Len()!=1 ||
		!types.Identical(sig.Params().At(1).Type(),types.Typ[types.String]) ||
		canonicalEncoderForeignType(sig.Params().At(0).Type(),"io","Reader")==nil { return nil }
	result,_:=types.Unalias(sig.Results().At(0).Type()).(*types.Named)
	if result==nil || result.Obj().Pkg()!=p.Type || result.Obj().Parent()!=p.Type.Scope() { return nil }
	iface,_:=result.Underlying().(*types.Interface)
	if iface==nil || !types.Implements(types.NewPointer(q.owner),iface) { return nil }
	// Independently checked E factory/Name/Close roster will retain this
	// exact result interface and owner. This source only ties the physical
	// Reader formal to the actual inputReader and Decoder factory calls.
	reader,fname:=sig.Params().At(0),sig.Params().At(1)
	input,inputCtor:=logicalInitCall(info,decl.Body.List[0])
	if input==nil || !types.Identical(input.Type(),q.input.Type()) || inputCtor==nil ||
		inputCtor.Ellipsis.IsValid() || len(inputCtor.Args)!=1 || logicalID(info,inputCtor.Args[0],false)!=reader { return nil }
	inputFn,_:=logicalID(info,inputCtor.Fun,false).(*types.Func)
	if inputFn==nil || inputFn.Pkg()!=p.Type || logicalDecl(p,inputFn)==nil { return nil }
	is:=inputFn.Type().(*types.Signature)
	if is.Recv()!=nil || is.Variadic() || is.Params().Len()!=1 || is.Results().Len()!=1 ||
		!types.Identical(is.Params().At(0).Type(),reader.Type()) || !types.Identical(is.Results().At(0).Type(),input.Type()) { return nil }
	dec,ctor:=logicalInitCall(info,decl.Body.List[1])
	stock:=exactEncoderForeignFunc(info,ctor,"gopkg.in/yaml.v3","NewDecoder")
	if stock==nil || dec==nil || !types.Identical(dec.Type(),q.decoder.Type()) || ctor==nil ||
		ctor.Ellipsis.IsValid() || len(ctor.Args)!=1 || logicalID(info,ctor.Args[0],false)!=input { return nil }
	ss:=stock.Type().(*types.Signature)
	if ss.Recv()!=nil || ss.Variadic() || ss.Params().Len()!=1 || ss.Results().Len()!=1 ||
		!types.Identical(ss.Params().At(0).Type(),reader.Type()) || !types.Identical(ss.Results().At(0).Type(),dec.Type()) { return nil }
	ret,_:=decl.Body.List[2].(*ast.ReturnStmt)
	if ret==nil || len(ret.Results)!=1 { return nil }
	box,_:=ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
	if box==nil || box.Op!=token.AND || !encoderOwnedPtr(info.TypeOf(box),q.owner) { return nil }
	lit,_:=ast.Unparen(box.X).(*ast.CompositeLit)
	if lit==nil || info.TypeOf(lit)!=q.owner || len(lit.Elts)!=3 { return nil }
	want:=map[*types.Var]*types.Var{q.decoder:dec,q.input:input,q.name:fname}
	for _,e:=range lit.Elts {
		kv,_:=e.(*ast.KeyValueExpr)
		if kv==nil { return nil }
		field,_:=logicalID(info,kv.Key,false).(*types.Var)
		slot:=want[field]
		if slot==nil || logicalID(info,kv.Value,false)!=slot { return nil }
		delete(want,field)
	}
	if len(want)!=0 { return nil }
	sel,_:=ast.Unparen(ctor.Fun).(*ast.SelectorExpr)
	if sel==nil || info.Selections[sel]!=nil { return nil }
	binding,_:=logicalID(info,sel.X,false).(*types.PkgName)
	if binding==nil || binding.Imported()!=stock.Pkg() { return nil }
	var spec *ast.ImportSpec
	for _,im:=range f.Imports {
		imp,err:=strconv.Unquote(im.Path.Value)
		if err!=nil || imp!="gopkg.in/yaml.v3" || checkedInitImport(p,im)!=binding { continue }
		if spec!=nil || im.Name!=nil && (im.Name.Name=="." || im.Name.Name=="_") { return nil }
		spec=im
	}
	if spec==nil { return nil }
	// Exactly the two physical uses in the actual selected input source:
	// canonical Decoder type and canonical NewDecoder constructor.
	uses:=0
	parents:=parentNodes(f)
	for id,obj:=range info.Uses {
		if obj!=binding { continue }
		member,_:=parents[id].(*ast.SelectorExpr)
		if member==nil || member.X!=id || info.Selections[member]!=nil { return nil }
		if member!=sel && (!info.Types[member].IsType() ||
			info.Uses[member.Sel]!=binding.Imported().Scope().Lookup("Decoder")) { return nil }
		uses++
	}
	if uses!=2 { return nil }
	return &nativeYAMLFactorySource{q,fn,decl,f,spec,binding,reader,inputCtor,ctor,input,dec,box}
}

func prepareNativeYAMLFactorySource(q *nativeYAMLNextSource) *nativeYAMLFactorySource {
	if q==nil || q.pkg==nil { return nil }
	var out *nativeYAMLFactorySource
	for _,f:=range q.pkg.Files {
		for _,d:=range f.Decls {
			decl,_:=d.(*ast.FuncDecl)
			if candidate:=matchNativeYAMLFactory(q,f,decl);candidate!=nil {
				if out!=nil { return nil }
				out=candidate
			}
		}
	}
	return out
}
