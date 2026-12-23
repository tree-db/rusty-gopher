package compiler

import (
	"go/ast"
	"go/types"
)

type nativeCoreTypeTextCall struct {
	call *ast.CallExpr
	method *types.Func
	field *types.Var
	record *ordinaryLocalErrorRecord
	index *nativeVMIndexErrorKind
}

// Actual TypeOf and typeErrorPreview are separate from the encoder's
// recover frame. A successful TypeOf on the same unchanged parameter
// gives the later Preview a real positive data family; its failure
// remains the actual original ordinary panic, not a Preview return.
type nativeCoreTypeErrorTextSource struct {
	domain *nativeCoreErrorDomainSource
	typeOf *types.Func
	typeDecl,previewDecl *ast.FuncDecl
	typeSwitch,previewSwitch *ast.TypeSwitchStmt
	typeVar,previewVar *types.Var
	typeRead,previewRead ast.Expr
	iterCase *ast.CaseClause
	typeCall,previewCall *ast.CallExpr
	panicCall,formatCall *ast.CallExpr
	format *encoderFallbackFormat
	valid []types.Type
	bigPtr types.Type
	typeSites []*ast.CallExpr
	observerSites []nativeCoreTypeTextCall
}

func nativeCoreTypeTextSwitch(p *Package,d *ast.FuncDecl,v *types.Var) (*ast.TypeSwitchStmt,ast.Expr) {
	if d==nil || d.Body==nil || len(d.Body.List)!=1 || v==nil {
		return nil,nil
	}
	s,_:=d.Body.List[0].(*ast.TypeSwitchStmt)
	if s==nil || s.Init!=nil || s.Body==nil {
		return nil,nil
	}
	stmt,_:=s.Assign.(*ast.ExprStmt)
	if stmt==nil {
		return nil,nil
	}
	a,_:=ast.Unparen(stmt.X).(*ast.TypeAssertExpr)
	if a==nil || a.Type!=nil || ordinaryIteratorVariable(p.Info,a.X)!=v {
		return nil,nil
	}
	return s,a.X
}

func nativeCoreTypeTextConstant(p *Package, arm *ast.CaseClause,want string) bool {
	if arm==nil || len(arm.Body)!=1 {
		return false
	}
	ret,_:=arm.Body[0].(*ast.ReturnStmt)
	if ret==nil || len(ret.Results)!=1 {
		return false
	}
	value,yes:=nativeVMTryConstString(p,ret.Results[0])
	return yes && value==want
}

func nativeCoreTypeTextDirectCall(p *Package,x ast.Expr,f *types.Func,v *types.Var) *ast.CallExpr {
	call,_:=ast.Unparen(x).(*ast.CallExpr)
	if call==nil || call.Ellipsis.IsValid() || len(call.Args)!=1 ||
		ordinaryIteratorVariable(p.Info,call.Args[0])!=v {
		return nil
	}
	id,_:=ast.Unparen(call.Fun).(*ast.Ident)
	if id==nil || p.Info.Uses[id]!=f {
		return nil
	}
	return call
}

func prepareNativeCoreTypeErrorTextSource(domain *nativeCoreErrorDomainSource,bigPtr types.Type,
	order []*Package) *nativeCoreTypeErrorTextSource {
	if domain==nil || domain.p==nil || domain.mixed==nil || domain.records==nil ||
		domain.index==nil || domain.iter==nil || domain.preview==nil || domain.typePreview==nil || bigPtr==nil ||
		!domain.mixed.matchesOrder(order) {
		return nil
	}
	p,info:=domain.p,domain.p.Info
	if info==nil || exactOrdinaryAnyBigIntPointer(p,bigPtr)==nil {
		return nil
	}
	a:=types.Universe.Lookup("any").Type()
	str:=types.Typ[types.String]
	f:=nativeCoreErrorScopeFunc(p,"TypeOf")
	td:=nativeVMTryFunc(p,f,[]types.Type{a},[]types.Type{str})
	pd:=nativeVMTryFunc(p,domain.typePreview,[]types.Type{a},[]types.Type{str})
	if td==nil || pd==nil {
		return nil
	}
	tv,pv:=f.Type().(*types.Signature).Params().At(0),domain.typePreview.Type().(*types.Signature).Params().At(0)
	ts,tr:=nativeCoreTypeTextSwitch(p,td,tv)
	ps,pr:=nativeCoreTypeTextSwitch(p,pd,pv)
	if ts==nil || ps==nil || len(ts.Body.List)!=7 || len(ps.Body.List)!=3 {
		return nil
	}
	q:=&nativeCoreTypeErrorTextSource{domain:domain,typeOf:f,typeDecl:td,previewDecl:pd,
		typeSwitch:ts,previewSwitch:ps,typeVar:tv,previewVar:pv,typeRead:tr,previewRead:pr,bigPtr:bigPtr}
	// Use the exact checked concrete type partition and literal
	// display labels from the original TypeOf. This is not a package
	// or method-name permission.
	wantRows:=[]struct{types []types.Type;text string}{
		{nil,"null"},
		{[]types.Type{types.Typ[types.Bool]},"boolean"},
		{[]types.Type{types.Typ[types.Int],types.Typ[types.Float64],bigPtr},"number"},
		{[]types.Type{str},"string"},
		{[]types.Type{types.NewSlice(a)},"array"},
		{[]types.Type{types.NewMap(str,a)},"object"},
	}
	for i,row:=range wantRows {
		arm,_:=ts.Body.List[i].(*ast.CaseClause)
		if arm==nil || !nativeCoreTypeTextConstant(p,arm,row.text) {
			return nil
		}
		if i==0 {
			if len(arm.List)!=1 || !info.Types[ast.Unparen(arm.List[0])].IsNil() {
				return nil
			}
			continue
		}
		if len(arm.List)!=len(row.types) {
			return nil
		}
		for j,t:=range row.types {
			if !info.Types[ast.Unparen(arm.List[j])].IsType() || !types.Identical(info.TypeOf(arm.List[j]),t) {
				return nil
			}
			q.valid=append(q.valid,t)
		}
	}
	other,_:=ts.Body.List[6].(*ast.CaseClause)
	if other==nil || len(other.List)!=0 || len(other.Body)!=1 {
		return nil
	}
	stmt,_:=other.Body[0].(*ast.ExprStmt)
	if stmt==nil {
		return nil
	}
	panicCall:=nativeCLIArgBuiltin(p,stmt.X,"panic",1)
	if panicCall==nil {
		return nil
	}
	format,_:=ast.Unparen(panicCall.Args[0]).(*ast.CallExpr)
	if format==nil || format.Ellipsis.IsValid() || len(format.Args)!=2 ||
		ordinaryIteratorVariable(info,format.Args[1])!=tv || !types.Identical(info.TypeOf(format),str) {
		return nil
	}
	fmtSel,_:=ast.Unparen(format.Fun).(*ast.SelectorExpr)
	if fmtSel==nil || info.Selections[fmtSel]!=nil {
		return nil
	}
	qualifier,_:=ast.Unparen(fmtSel.X).(*ast.Ident)
	bind,_:=info.Uses[qualifier].(*types.PkgName)
	sprintf,_:=info.Uses[fmtSel.Sel].(*types.Func)
	if bind==nil || bind.Imported().Path()!="fmt" || sprintf==nil || sprintf.Pkg()!=bind.Imported() ||
		bind.Imported().Scope().Lookup("Sprintf")!=sprintf {
		return nil
	}
	sig:=sprintf.Type().(*types.Signature)
	if sig.Recv()!=nil || !sig.Variadic() || sig.Params().Len()!=2 ||
		!types.Identical(sig.Params().At(0).Type(),str) ||
		!types.Identical(sig.Params().At(1).Type(),types.NewSlice(a)) ||
		sig.Results().Len()!=1 || !types.Identical(sig.Results().At(0).Type(),str) {
		return nil
	}
	text,yes:=nativeVMTryConstString(p,format.Args[0])
	if !yes || text!="invalid type: %[1]T (%[1]v)" {
		return nil
	}
	q.panicCall,q.formatCall,q.format=panicCall,format,planEncoderFallbackFormat(text)
	if q.format==nil {
		return nil
	}
	// Original typeErrorPreview first handles nil and the actual Iter
	// interface, without invoking either parser or writer.
	nilArm,_:=ps.Body.List[0].(*ast.CaseClause)
	iterArm,_:=ps.Body.List[1].(*ast.CaseClause)
	defaultArm,_:=ps.Body.List[2].(*ast.CaseClause)
	if nilArm==nil || len(nilArm.List)!=1 || !info.Types[ast.Unparen(nilArm.List[0])].IsNil() ||
		!nativeCoreTypeTextConstant(p,nilArm,"null") ||
		iterArm==nil || len(iterArm.List)!=1 || !types.Identical(info.TypeOf(iterArm.List[0]),domain.iter) ||
		!nativeCoreTypeTextConstant(p,iterArm,"gojq.Iter") ||
		defaultArm==nil || len(defaultArm.List)!=0 || len(defaultArm.Body)!=1 {
		return nil
	}
	q.iterCase=iterArm
	ret,_:=defaultArm.Body[0].(*ast.ReturnStmt)
	if ret==nil || len(ret.Results)!=1 {
		return nil
	}
	var terms []ast.Expr
	if !nativeCoreErrorTerms(p,ret.Results[0],&terms) || len(terms)!=4 {
		return nil
	}
	pre,ok1:=nativeVMTryConstString(p,terms[1])
	post,ok2:=nativeVMTryConstString(p,terms[3])
	q.typeCall=nativeCoreTypeTextDirectCall(p,terms[0],f,pv)
	q.previewCall=nativeCoreTypeTextDirectCall(p,terms[2],domain.preview,pv)
	if !ok1 || !ok2 || pre!=" (" || post!=")" || q.typeCall==nil || q.previewCall==nil ||
		q.previewCall!=domain.index.call {
		return nil
	}
	// All known direct record observers retain actual physical field
	// reads. Unknown external callers or method-value aliases cannot
	// be substituted for an exact original source receipt.
	refs:=nativeCoreCompileErrorRefs(order)
	if refs==nil {
		return nil
	}
	builtin:=nativeCoreErrorScopeFunc(p,"funcType")
	bd:=nativeVMTryFunc(p,builtin,[]types.Type{a},[]types.Type{a})
	if bd==nil || bd.Body==nil || len(bd.Body.List)!=1 {
		return nil
	}
	bret,_:=bd.Body.List[0].(*ast.ReturnStmt)
	if bret==nil || len(bret.Results)!=1 {
		return nil
	}
	bcall:=nativeCoreTypeTextDirectCall(p,bret.Results[0],f,builtin.Type().(*types.Signature).Params().At(0))
	if bcall==nil {
		return nil
	}
	known:=map[*ast.CallExpr]bool{bcall:true,q.typeCall:true}
	for _,ref:=range refs[f] {
		call,_:=ref.direct(f)
		if ref.p!=p || !known[call] {
			return nil
		}
		delete(known,call)
		q.typeSites=append(q.typeSites,call)
	}
	if len(known)!=0 {
		return nil
	}
	obs:=map[*ast.CallExpr]nativeCoreTypeTextCall{}
	for _,r:=range domain.records.records {
		for _,watch:=range r.observers {
			if watch.kind!=ordinaryErrorObserverPreview {
				continue
			}
			c:=watch.call
			if c==nil || len(c.Args)!=1 || watch.fn!=domain.preview && watch.fn!=domain.typePreview {
				return nil
			}
			read,_:=ast.Unparen(c.Args[0]).(*ast.SelectorExpr)
			if read==nil || r.reads[read.Sel]==nil || obs[c].call!=nil {
				return nil
			}
			obs[c]=nativeCoreTypeTextCall{call:c,method:r.method,field:r.reads[read.Sel],record:r}
		}
	}
	for _,k:=range domain.index.kinds {
		d:=nativeCallAddressDecl(p,k.method)
		if d==nil || d.Body==nil || len(d.Body.List)!=1 {
			return nil
		}
		ret,_:=d.Body.List[0].(*ast.ReturnStmt)
		if ret==nil || len(ret.Results)!=1 {
			return nil
		}
		sum,_:=ast.Unparen(ret.Results[0]).(*ast.BinaryExpr)
		if sum==nil {
			return nil
		}
		call,_:=ast.Unparen(sum.Y).(*ast.CallExpr)
		if call==nil || obs[call].call!=nil {
			return nil
		}
		obs[call]=nativeCoreTypeTextCall{call:call,method:k.method,field:k.field,index:k}
	}
	seenBridge:=false
	for _,fn:=range []*types.Func{domain.preview,domain.typePreview} {
		for _,ref:=range refs[fn] {
			call,_:=ref.direct(fn)
			if ref.p!=p || call==nil {
				return nil
			}
			if fn==domain.preview && call==q.previewCall && !seenBridge {
				seenBridge=true
				continue
			}
			row:=obs[call]
			if row.call!=call {
				return nil
			}
			delete(obs,call)
			q.observerSites=append(q.observerSites,row)
		}
	}
	if !seenBridge || len(obs)!=0 {
		return nil
	}
	return q
}

// A concrete scalar Error field already has its exact static dynamic
// type. More importantly, the actual default typeErrorPreview calls
// TypeOf(v) first: only successful TypeOf permits the *same unchanged*
// v to enter Preview, so the outer dynamic type is now within the
// admitted data labels. Recursively reachable children remain the
// D/E collection producer owner's separate obligation.
func (q *nativeCoreTypeErrorTextSource) previewRoot(p *Package,call *ast.CallExpr) ([]types.Type,bool) {
	if q==nil || q.domain==nil || p!=q.domain.p || call==nil {
		return nil,false
	}
	if call==q.previewCall {
		return append([]types.Type(nil),q.valid...),true
	}
	for _,row:=range q.observerSites {
		if row.call!=call || row.field==nil || len(call.Args)!=1 {
			continue
		}
		id,_:=ast.Unparen(call.Fun).(*ast.Ident)
		if id==nil || p.Info.Uses[id]!=q.domain.preview {
			return nil,false
		}
		for _,t:=range q.valid {
			if types.Identical(row.field.Type(),t) && recursiveAnyScalarTag(t)!="" {
				return []types.Type{t},true
			}
		}
	}
	return nil,false
}
