package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"sort"
)

type nativeInputDataReturnKind uint8

const (
	nativeInputExhausted nativeInputDataReturnKind=iota+1
	nativeInputConcrete
	nativeInputTrueNil
	nativeInputError
	nativeInputForward
	nativeInputUnknown
)

type nativeInputDataReturn struct {
	ret *ast.ReturnStmt
	value ast.Expr
	kind nativeInputDataReturnKind
	t types.Type
	forward *ast.CallExpr
}

type nativeInputDataFactory struct {
	factory *closedInputNameFactory
	port nativeCLIInputPorts
	returns []nativeInputDataReturn
	// Only exact successful producer origins are added here. A shared
	// Next method (plain JSON and stream) does not share its provider
	// domain merely because its concrete holder type is the same.
	numbered *liveJSONNumberedIngress
	text *nativeCLITextInput
	files *nativeCLIFilesInput
	slurp *nativeCLISlurpInput
	children []*types.Func
	childNil bool
	seed []types.Type
	seedNil bool
}

type nativeCLIInputDataSource struct {
	source *nativeCLIInputIterSource
	option *nativeCLIInputOptionReady
	live *liveLogicalInputRuntime
	normal *ordinaryNumericNormalizer
	factories map[*types.Func]*nativeInputDataFactory
	order []*types.Func
}

// Original process and input(s) use distinct interface reads: the
// compiler option retains the old evaluated receiver even when the
// CLI replaces its own local for -n. This source family is for that
// exact same owner roster, not an alias proof between those two reads.
func prepareNativeCLIInputDataSource(src *nativeCLIInputIterSource,
	option *nativeCLIInputOptionReady,live *liveLogicalInputRuntime,
	normal *ordinaryNumericNormalizer)*nativeCLIInputDataSource {
	if src==nil || src.cli==nil || src.offer==nil || src.roster==nil ||
		option==nil || option.source==nil || option.source.core==nil ||
		option.source.core!=src.offer.core || option.source.carrier!=src.carrier ||
		option.source.option==nil || len(option.source.option.Args)!=1 ||
		option.pull==nil || option.pull.iface!=option.source.core.bind.protocol ||
		!src.originalCoreUpcast(src.cli,option.source.option.Args[0],option.pull) ||
		live==nil || live.pkg!=src.cli || live.init!=option.init ||
		normal==nil || normal.p!=option.source.core.pkg || normal.fn!=option.source.core.bind.normalize ||
		!normal.keepsHeader {
		return nil
	}
	// The exact normalizer arms have concrete dynamic types. None can
	// match a nonnil dynamic Go error: its checked same-value default
	// therefore preserves every actual nominal cause and typed-nil
	// error pointer. Error renderer/identity ownership stays separate.
	err:=types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	for _,arm:=range normal.flow {
		if arm.from==nil || nativeDataInterface(arm.from) || types.Implements(arm.from,err) {
			return nil
		}
	}
	q:=&nativeCLIInputDataSource{source:src,option:option,live:live,normal:normal,
		factories:map[*types.Func]*nativeInputDataFactory{}}
	for fn,f:=range src.roster.factories {
		if f==nil || f.fn!=fn || src.box[f.address]!=f ||
			src.ports[f.owner].owner!=f.owner {
			return nil
		}
		port:=src.ports[f.owner]
		if port.nextBody==nil || port.next==nil {
			return nil
		}
		row:=&nativeInputDataFactory{factory:f,port:port}
		if !q.collectReturns(row) {
			return nil
		}
		q.factories[fn]=row
		q.order=append(q.order,fn)
	}
	if len(q.order)==0 {
		return nil
	}
	sort.Slice(q.order,func(i,j int)bool { return q.order[i].Pos()<q.order[j].Pos() })
	return q
}

func (q *nativeCLIInputDataSource) collectReturns(row *nativeInputDataFactory)bool {
	p:=q.source.cli
	d:=row.port.nextBody
	if d==nil || d.Body==nil || p.Info.Defs[d.Name]!=row.port.next {
		return false
	}
	parents:=parentNodes(d)
	var good=true
	ast.Inspect(d.Body,func(n ast.Node)bool {
		if !good { return false }
		if _,capture:=n.(*ast.FuncLit);capture {
			return false
		}
		r,_:=n.(*ast.ReturnStmt)
		if r==nil { return true }
		if len(r.Results)!=2 {
			good=false
			return false
		}
		x,b:=r.Results[0],r.Results[1]
		t:=p.Info.TypeOf(x)
		if t==nil {
			good=false
			return false
		}
		k:=nativeInputDataReturn{ret:r,value:x,t:t,kind:nativeInputUnknown}
		if v,known:=logicalBool(p.Info,b);known {
			nilValue:=t==types.Typ[types.UntypedNil]
			if !v {
				if !nilValue {
					good=false
					return false
				}
				k.kind=nativeInputExhausted
			} else if nilValue {
				k.kind=nativeInputTrueNil
			} else if types.Implements(t,types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {
				k.kind=nativeInputError
			} else if !nativeDataInterface(t) {
				// For a typed string or []any success, retain the real
				// Go dynamic type. A nil []any is a typed array header,
				// not a nil interface. Provider runtime still separate.
				k.kind,k.t=nativeInputConcrete,types.Default(t)
			}
		} else {
			c:=q.forwardReturn(row,r,parents)
			if c!=nil { k.kind,k.forward=nativeInputForward,c }
		}
		row.returns=append(row.returns,k)
		return true
	})
	return good && len(row.returns)>0
}

// Actual files iterator handoff: the very same child Next pair is
// returned only inside its true bool branch. Keep that source edge,
// not an arbitrary inferred success value for a bool expression.
func (q *nativeCLIInputDataSource) forwardReturn(row *nativeInputDataFactory,
	ret *ast.ReturnStmt,parents map[ast.Node]ast.Node)*ast.CallExpr {
	p,info:=q.source.cli,q.source.cli.Info
	body,_:=parents[ret].(*ast.BlockStmt)
	guard,_:=parents[body].(*ast.IfStmt)
	if body==nil || guard==nil || guard.Body!=body || guard.Else!=nil || len(body.List)!=1 {
		return nil
	}
	assign:=nativeVMF64Assignment(guard.Init,token.DEFINE,2,1)
	if assign==nil {
		return nil
	}
	value,ok:=ordinaryKeysDefined(info,assign.Lhs[0]),ordinaryKeysDefined(info,assign.Lhs[1])
	call,_:=ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
	if value==nil || ok==nil || !nativeVMWireStackRef(p,guard.Cond,ok) ||
		!nativeVMWireStackRef(p,ret.Results[0],value) ||
		!nativeVMWireStackRef(p,ret.Results[1],ok) ||
		call==nil || call.Ellipsis.IsValid() || len(call.Args)!=0 {
		return nil
	}
	sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel==nil {
		return nil
	}
	pick:=info.Selections[sel]
	if pick==nil || pick.Kind()!=types.MethodVal || len(pick.Index())!=1 ||
		pick.Obj()!=q.source.next || !types.Identical(pick.Recv(),q.source.carrier) {
		return nil
	}
	field,_:=ast.Unparen(sel.X).(*ast.SelectorExpr)
	recv:=row.port.next.Type().(*types.Signature).Recv()
	if field==nil || recv==nil {
		return nil
	}
	v:=nativeVMEntryDirectField(p,field,recv)
	if v==nil || !types.Identical(v.Type(),q.source.carrier) {
		return nil
	}
	return call
}

// Same concrete D numbered factory and actual unchanged success return.
// Keep the shared stream holder separate until its *other* producer
// has a genuine provider result-family ticket.
func (q *nativeCLIInputDataSource) withNumbered(ingress *liveJSONNumberedIngress,
	bridge *liveLogicalDecoderBridge,factory *types.Func)*nativeCLIInputDataSource {
	if q==nil || ingress==nil || !ingress.matches(q.live) ||
		factory==nil || q.factories[factory]==nil {
		return nil
	}
	row:=q.factories[factory]
	if row.numbered!=nil || row.text!=nil || row.port.next!=ingress.next {
		return nil
	}
	seed,ok:=ingress.plainValueFamily(bridge,factory)
	if !ok || !q.hasSuccess(row,ingress.success) {
		return nil
	}
	copy:=q.copy()
	r:=copy.factories[factory]
	r.numbered,r.seed,r.seedNil=ingress,seed,true
	return copy
}

// Raw/ReadAll result typing is meaningful only with the actual same
// prepared reader, EOF, provider and packet authorities. Do not infer
// the text family merely from a method/constructor spelling.
func (q *nativeCLIInputDataSource) withText(text *nativeCLITextInput,
	a nativeCLITextInputAuthorities)*nativeCLIInputDataSource {
	if q==nil || text==nil || text.factory==nil ||
		!text.readyForRuntime(q.source,q.live,q.option.init,a) {
		return nil
	}
	row:=q.factories[text.factory.fn]
	if row==nil || row.factory!=text.factory || row.numbered!=nil || row.text!=nil ||
		text.port.nextBody!=row.port.nextBody || !q.hasSuccess(row,text.valueReturn) {
		return nil
	}
	copy:=q.copy()
	r:=copy.factories[text.factory.fn]
	r.text,r.seed=text,[]types.Type{types.Typ[types.String]}
	return copy
}

// Every actual core/CLI call of a private constructor must be direct
// in this selected typed package. Collect its original argument at
// the same position; function values captured by the Files constructor
// are traced separately.
func (q *nativeCLIInputDataSource) constructorArguments(factory *types.Func,position int)([]ast.Expr,bool) {
	if q==nil || factory==nil || factory.Pkg()!=q.source.cli.Type || factory.Exported() {
		return nil,false
	}
	p:=q.source.cli
	var out []ast.Expr
	for _,file:=range p.Files {
		parent:=parentNodes(file)
		for node:=range ast.Preorder(file) {
			id,_:=node.(*ast.Ident)
			if id==nil || p.Info.Uses[id]!=factory {
				continue
			}
			call,_:=parent[id].(*ast.CallExpr)
			if call==nil || ast.Unparen(call.Fun)!=id || call.Ellipsis.IsValid() || position>=len(call.Args) {
				return nil,false
			}
			out=append(out,call.Args[position])
		}
	}
	return out,len(out)>0
}

// Every explicit source for an original local value variable. A
// reassignment is not silently ignored; an addressed local or opaque
// tuple store remains a hold. This is the source union, not a claim
// that every possible source occurs on every branch.
func (q *nativeCLIInputDataSource) localSources(v *types.Var)([]ast.Expr,bool,bool) {
	if v==nil || v.Pkg()!=q.source.cli.Type || v.Parent()==q.source.cli.Type.Scope() {
		return nil,false,false
	}
	p:=q.source.cli
	var out []ast.Expr
	var zero bool
	for _,file:=range p.Files {
		for node:=range ast.Preorder(file) {
			switch n:=node.(type) {
			case *ast.ValueSpec:
				for i,id:=range n.Names {
					if p.Info.Defs[id]!=v { continue }
					if len(n.Values)==0 { zero=true } else if len(n.Values)==len(n.Names) {
						out=append(out,n.Values[i])
					} else { return nil,false,false }
				}
			case *ast.AssignStmt:
				for i,lhs:=range n.Lhs {
					id,_:=ast.Unparen(lhs).(*ast.Ident)
					if id==nil || p.Info.ObjectOf(id)!=v { continue }
					if len(n.Rhs)!=len(n.Lhs) { return nil,false,false }
					out=append(out,n.Rhs[i])
				}
			case *ast.RangeStmt:
				for _,x:=range []ast.Expr{n.Key,n.Value} {
					if x!=nil {
						id,_:=ast.Unparen(x).(*ast.Ident)
						if id!=nil && p.Info.ObjectOf(id)==v { return nil,false,false }
					}
				}
			case *ast.UnaryExpr:
				if n.Op==token.AND {
					id,_:=ast.Unparen(n.X).(*ast.Ident)
					if id!=nil && p.Info.ObjectOf(id)==v { return nil,false,false }
				}
			}
		}
	}
	return out,zero,len(out)>0
}

type nativeInputFactoryTargets struct {
	fns []*types.Func
	nilValue bool
}
func (a *nativeInputFactoryTargets) add(fn *types.Func) {
	for _,f:=range a.fns { if f==fn { return } }
	a.fns=append(a.fns,fn)
}
func (a *nativeInputFactoryTargets) merge(b nativeInputFactoryTargets) {
	for _,f:=range b.fns { a.add(f) }
	a.nilValue=a.nilValue || b.nilValue
}

// A genuine function value evaluated at newFilesInputIter, either
// one original constructor or a local chosen from exact typed
// constructor assignments. No arbitrary retained callable is allowed.
func (q *nativeCLIInputDataSource) factoryTargets(expr ast.Expr,want types.Type,seen map[*types.Var]bool)(nativeInputFactoryTargets,bool) {
	var out nativeInputFactoryTargets
	p:=q.source.cli
	id,_:=ast.Unparen(expr).(*ast.Ident)
	if id==nil {
		return out,false
	}
	obj:=p.Info.ObjectOf(id)
	if obj==types.Universe.Lookup("nil") {
		out.nilValue=true
		return out,true
	}
	if !types.Identical(p.Info.TypeOf(expr),want) {
		return out,false
	}
	if fn,yes:=obj.(*types.Func);yes {
		if q.factories[fn]==nil { return out,false }
		out.add(fn)
		return out,true
	}
	v,_:=obj.(*types.Var)
	if v==nil { return out,false }
	if seen[v] { return out,true }
	seen[v]=true
	sources,zero,ok:=q.localSources(v)
	if !ok { return out,false }
	out.nilValue=zero
	for _,source:=range sources {
		part,ok:=q.factoryTargets(source,want,seen)
		if !ok { return nativeInputFactoryTargets{},false }
		out.merge(part)
	}
	return out,true
}

// The same carrier returned by one of the original constructors,
// including a local receiver chosen by the actual CLI mode branches.
// A flow-insensitive union may include an earlier/later wrapper owner;
// that is conservative for recursive element types but not permission
// to bypass the actual mode, typed nil or retention proof.
func (q *nativeCLIInputDataSource) inputTargets(expr ast.Expr,seen map[*types.Var]bool)(nativeInputFactoryTargets,bool) {
	var out nativeInputFactoryTargets
	p:=q.source.cli
	switch x:=ast.Unparen(expr).(type) {
	case *ast.CallExpr:
		id,_:=ast.Unparen(x.Fun).(*ast.Ident)
		if id==nil || !types.Identical(p.Info.TypeOf(x),q.source.carrier) {
			return out,false
		}
		if fn,yes:=p.Info.ObjectOf(id).(*types.Func);yes {
			if q.factories[fn]==nil { return out,false }
			out.add(fn)
			return out,true
		}
		return q.factoryTargets(x.Fun,p.Info.TypeOf(x.Fun),map[*types.Var]bool{})
	case *ast.Ident:
		obj:=p.Info.ObjectOf(x)
		if obj==types.Universe.Lookup("nil") {
			out.nilValue=true
			return out,true
		}
		v,_:=obj.(*types.Var)
		if v==nil || !types.Identical(v.Type(),q.source.carrier) { return out,false }
		if seen[v] { return out,true }
		seen[v]=true
		sources,zero,ok:=q.localSources(v)
		if !ok { return out,false }
		out.nilValue=zero
		for _,source:=range sources {
			part,ok:=q.inputTargets(source,seen)
			if !ok { return nativeInputFactoryTargets{},false }
			out.merge(part)
		}
		return out,true
	}
	return out,false
}

func (q *nativeCLIInputDataSource) withFiles(files *nativeCLIFilesInput)*nativeCLIInputDataSource {
	if q==nil || files==nil || files.src!=q.source || files.factory==nil ||
		files.next==nil || files.create==nil || files.make==nil {
		return nil
	}
	row:=q.factories[files.factory.fn]
	if row==nil || row.factory!=files.factory || row.files!=nil ||
		row.port.nextBody!=files.port.nextBody {
		return nil
	}
	found:=false
	for _,r:=range row.returns { found=found || r.kind==nativeInputForward && r.forward==files.next }
	if !found { return nil }
	args,ok:=q.constructorArguments(files.factory.fn,0)
	if !ok { return nil }
	var targets nativeInputFactoryTargets
	for _,expr:=range args {
		part,ok:=q.factoryTargets(expr,files.make.Type(),map[*types.Var]bool{})
		if !ok { return nil }
		targets.merge(part)
	}
	if len(targets.fns)==0 { return nil }
	copy:=q.copy()
	r:=copy.factories[files.factory.fn]
	r.files,r.children,r.childNil=files,targets.fns,targets.nilValue
	return copy
}

// Actual slurp appends only after the original nonempty child Next
// and immediate Go dynamic error assertion/return. Preserve the
// children as a real recursive input equation, not a new []any type
// grant. The final existing slurp provider still needs the same child
// and actual array authority before emission.
func (q *nativeCLIInputDataSource) withSlurp(slurp *nativeCLISlurpInput)*nativeCLIInputDataSource {
	if q==nil || slurp==nil || slurp.source!=q.source || slurp.factory==nil ||
		slurp.append==nil || slurp.childNext==nil || slurp.assertion==nil ||
		slurp.finish==nil || slurp.failure==nil || slurp.slice==nil ||
		ordinaryAnyCollectionTag(types.Unalias(slurp.slice))!="Array" {
		return nil
	}
	row:=q.factories[slurp.factory.fn]
	if row==nil || row.factory!=slurp.factory || row.slurp!=nil ||
		row.port.nextBody!=slurp.port.nextBody || !q.hasSuccess(row,slurp.finish) {
		return nil
	}
	args,ok:=q.constructorArguments(slurp.factory.fn,0)
	if !ok { return nil }
	var targets nativeInputFactoryTargets
	for _,expr:=range args {
		part,ok:=q.inputTargets(expr,map[*types.Var]bool{})
		if !ok { return nil }
		targets.merge(part)
	}
	if len(targets.fns)==0 { return nil }
	copy:=q.copy()
	r:=copy.factories[slurp.factory.fn]
	r.slurp,r.children,r.childNil=slurp,targets.fns,targets.nilValue
	return copy
}

func (q *nativeCLIInputDataSource) hasSuccess(row *nativeInputDataFactory,r *ast.ReturnStmt)bool {
	if r==nil { return false }
	for _,site:=range row.returns {
		if site.ret==r && (site.kind==nativeInputConcrete || site.kind==nativeInputUnknown || site.kind==nativeInputTrueNil) {
			return true
		}
	}
	return false
}

func (q *nativeCLIInputDataSource) copy()*nativeCLIInputDataSource {
	out:=*q
	out.factories=make(map[*types.Func]*nativeInputDataFactory,len(q.factories))
	for fn,row:=range q.factories {
		r:=*row
		r.seed=append([]types.Type(nil),row.seed...)
		r.children=append([]*types.Func(nil),row.children...)
		out.factories[fn]=&r
	}
	return &out
}

type nativeCLIInputDataPending struct {
	factory *types.Func
	returnAt *ast.ReturnStmt
	// Source-matched forwarding constructors are not concrete seeds.
	forward *ast.CallExpr
}

type nativeCLIInputDataFamily struct {
	types []types.Type
	nilValue bool
	pending []nativeCLIInputDataPending
	errors []*ast.ReturnStmt
	unsupportedNormalizations []types.Type
}

// Available real source-family equations. A raw Error interface may be
// nil or a dynamic error; only the original VM error guard decides its
// successful projection. Include nil conservatively, never invent a
// non-error concrete value. Pending factories and actual forwarding
// remain explicit until their real all-mode supplier graph is joined.
func (q *nativeCLIInputDataSource) rawSuccessful()nativeCLIInputDataFamily {
	var out nativeCLIInputDataFamily
	if q==nil || q.normal==nil {
		return out
	}
	for _,fn:=range q.order {
		row:=q.factories[fn]
		for _,r:=range row.returns {
			switch r.kind {
			case nativeInputExhausted:
				// The funcInput false branch returns errors.New("break"),
				// separately matched by its actual retained core source.
			case nativeInputTrueNil:
				out.nilValue=true
			case nativeInputError:
				out.errors=append(out.errors,r.ret)
				if nativeDataInterface(r.t) {
					out.nilValue=true // overapproximation until actual nonnil source receipt
				}
			case nativeInputConcrete:
				out.types=nativeVMAppendFamilyType(out.types,r.t)
			case nativeInputForward:
				if row.files==nil || row.childNil || len(row.children)==0 {
					out.pending=append(out.pending,nativeCLIInputDataPending{fn,r.ret,r.forward})
				}
				// A finite actual child-source union adds no new type
				// beyond the concrete factories already considered.
				// Their unknown providers are still pending below.
			case nativeInputUnknown:
				if row.numbered!=nil && r.ret==row.numbered.success ||
					row.text!=nil && r.ret==row.text.valueReturn {
					for _,t:=range row.seed {
						out.types=nativeVMAppendFamilyType(out.types,t)
					}
					out.nilValue=out.nilValue || row.seedNil
				} else {
					out.pending=append(out.pending,nativeCLIInputDataPending{fn,r.ret,nil})
				}
			}
		}
	}
	return out
}

func (q *nativeCLIInputDataSource) normalizedSuccessful()nativeCLIInputDataFamily {
	if q==nil || q.normal==nil { return nativeCLIInputDataFamily{} }
	out:=q.rawSuccessful()
	raw:=out.types
	out.types=nil
	for _,t:=range raw {
		possibilities,ok:=q.normal.possibleAfter([]types.Type{t})
		if !ok {
			out.unsupportedNormalizations=nativeVMAppendFamilyType(out.unsupportedNormalizations,t)
			continue
		}
		for _,x:=range possibilities {
			out.types=nativeVMAppendFamilyType(out.types,x)
		}
	}
	return out
}

// This exact projection is usable only as the funcInput packet's
// successful family after the actual dynamic Error guard. It cannot
// be used for a different callback, the CLI's later local assignment,
// or an unproved all-mode family. Until pending factories/effects
// resolve, it is deliberately a partial source equation.
func (q *nativeCLIInputDataSource) successfulInputPacket(roster *nativeVMCallResultRoster,
	row nativeVMCallResultSourceRow)(nativeCLIInputDataFamily,bool) {
	if q==nil || q.option==nil || q.option.source==nil || q.option.source.core==nil ||
		roster==nil || roster.packet==nil || roster.pull!=q.option.pull ||
		roster.results==nil || roster.results.stack==nil ||
		roster.results.stack.calls!=roster.packet {
		return nativeCLIInputDataFamily{},false
	}
	core:=q.option.source.core
	if roster.packet.proof!=core.packets || row.literal!=core.packet ||
		row.provider.fn!=core.bind.pull || row.provider.receiver!=core.methodValue {
		return nativeCLIInputDataFamily{},false
	}
	return q.normalizedSuccessful(),true
}

// Only the original guarded slurp append receives the raw successful
// child family. The actual finite child source set is retained. A nil
// control origin or unresolved supplier still blocks final ownership.
func (q *nativeCLIInputDataSource) slurpChildFamily(p *Package,call *ast.CallExpr)(nativeCLIInputDataFamily,bool) {
	if q==nil || p!=q.source.cli || call==nil { return nativeCLIInputDataFamily{},false }
	for _,fn:=range q.order {
		r:=q.factories[fn]
		if r.slurp!=nil && r.slurp.append==call && len(r.children)>0 {
			out:=q.rawSuccessful()
			if r.childNil {
				out.pending=append(out.pending,nativeCLIInputDataPending{fn,nil,r.slurp.childNext})
			}
			return out,true
		}
	}
	return nativeCLIInputDataFamily{},false
}

// Same original Code.Run physical primary member and normalized $ARGS
// transfer already prove this exact initial fresh VM Data push. Do not
// substitute the old WithInputIter handle for the CLI's current local;
// the original option/call and process/member receipts remain distinct.
type nativeVMInitialDataFamily struct {
	input *nativeCLIInputDataSource
	args *nativeCLIArgumentIngress
	entry *nativeVMEntryPushReady
	primary,variables nativeCLIArgumentFamily
}

func prepareNativeVMInitialDataFamily(input *nativeCLIInputDataSource,
	args *nativeCLIArgumentIngress,entry *nativeVMEntryPushReady)*nativeVMInitialDataFamily {
	if input==nil || input.option==nil || input.option.source==nil ||
		input.normal==nil || args==nil || args.cli==nil || args.core==nil ||
		args.cli!=input.option.source.cli || args.core.q!=input.normal ||
		entry==nil || entry.owner==nil || entry.owner.source==nil ||
		entry.owner.ingress!=args.core || entry.c!=input.option.c ||
		entry.init!=input.option.init || entry.io==nil || entry.io.decoder!=input.live ||
		entry.io.retained==nil || entry.io.retained.input!=input.option ||
		entry.owner.source.p!=input.normal.p ||
		!args.ownsData(entry.owner.source.p,args.core.start,args.core.value,args.core.args) {
		return nil
	}
	// The existing exact real F/D ingress authority already supplies
	// normalized primary and all actual option-backed argv tags,
	// including recursively contained values. This is the same data
	// role, not a second, narrower assumed command.
	return &nativeVMInitialDataFamily{input,args,entry,
		nativeCLIArgumentFamily{append([]types.Type(nil),args.root.types...),args.root.nilOK},
		nativeCLIArgumentFamily{append([]types.Type(nil),args.arguments.types...),args.arguments.nilOK}}
}

func (q *nativeVMInitialDataFamily) atPush(p *Package,stmt ast.Stmt)(nativeCLIArgumentFamily,bool) {
	if q==nil || q.entry==nil || q.entry.owner==nil || q.entry.owner.source==nil ||
		p!=q.entry.owner.source.p {
		return nativeCLIArgumentFamily{},false
	}
	var family nativeCLIArgumentFamily
	switch stmt {
	case q.entry.owner.source.first:
		family=q.primary
	case q.entry.owner.source.arg:
		family=q.variables
	default:
		return nativeCLIArgumentFamily{},false
	}
	family.types=append([]types.Type(nil),family.types...)
	return family,true
}
