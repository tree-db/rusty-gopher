package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"go/version"
	"iter"
)

// The callable descriptor is a typed lowering input, not a Rust
// spelling. The source callee/receiver expression must be evaluated
// before call arguments. A concrete bound method stores its selected
// receiver at value creation. A constraint MethodVal stores the actual T
// and projects its declaring receiver at invocation, as a curried
// dictionary method expression. A method expression takes an explicit receiver.
type typedIRCallableKind uint8
const (
	typedIRDirectFunction typedIRCallableKind=iota+1
	typedIRBoundMethod
	typedIRMethodExpression
	typedIRClosureValue
	typedIRIndirectFunction
)
type typedIRReceiverMode uint8
const (
	typedIRNoReceiver typedIRReceiverMode=iota
	typedIRCopyReceiver
	typedIRPointerReceiver
	typedIRInterfaceReceiver
	typedIRExplicitReceiver
	typedIRConstraintReceiver
	typedIRConstraintInterfaceReceiver
)
type typedIRCallableRef struct {
	Kind typedIRCallableKind
	Instance IRInstanceID // zero only for a dynamic call/interface method/literal
	Closure IRClosureID
	Origin *types.Func
	Signature *types.Signature // source CALL signature, no hidden receiver
	Selection *types.Selection
	ReceiverMode typedIRReceiverMode
	ReceiverBase ast.Expr
	ReceiverType types.Type // actual source receiver static type
	DeclaredReceiver types.Type // actual declaring method receiver
	ReceiverPath []int // embedded-field path; excludes final method index
	Indirect bool // checker-recorded pointer indirection
	DynamicInterface bool
}
type typedIRCaptureIteration uint8
const (
	typedIRCaptureOrdinary typedIRCaptureIteration=iota
	typedIRCaptureRangeIteration
	typedIRCaptureForIteration
)
type typedIRVariableOwner struct {
	owner ast.Node // nearest FuncDecl/FuncLit, nil = package global
	decl ast.Node
	iteration typedIRCaptureIteration
}
type typedIRCapture struct {
	Var *types.Var
	Type types.Type
	Owner ast.Node
	Declaration ast.Node
	Iteration typedIRCaptureIteration
	// Every captured mutable Go variable uses its actual shared cell.
	// Even a read-only capture may observe a store after creation.
	SharedCell bool
}
type typedIRClosure struct {
	ID IRClosureID
	Instance IRInstanceID
	Parent IRClosureID
	Package *Package
	Literal *ast.FuncLit
	Range *ast.RangeStmt // synthetic range callback; exactly one of Literal/Range
	LexicalOwner ast.Node // original function containing synthetic range body
	Signature *types.Signature
	Captures []typedIRCapture
}

func(q *typedIRInstanceGraph) Closure(id IRClosureID)*typedIRClosure {
	if q==nil || id==0 || uint64(id)>uint64(len(q.closures)) {return nil}
	return q.closures[int(id)-1]
}
func(q *typedIRInstanceGraph) Closures()[]*typedIRClosure {
	if q==nil {return nil}
	return append([]*typedIRClosure(nil),q.closures...)
}
func(q *typedIRInstanceGraph) CapturedCell(owner IRInstanceID,v *types.Var)bool {
	return q!=nil && q.captured[owner][v]
}
func(q *typedIRInstanceGraph) CaptureIteration(v *types.Var)typedIRCaptureIteration {
	if q==nil {return typedIRCaptureOrdinary}
	return q.owners[v].iteration
}

func typedIRNearestOwner(parent map[ast.Node]ast.Node,n ast.Node)ast.Node {
	for x:=parent[n];x!=nil;x=parent[x] {
		switch x.(type) {
		case *ast.FuncDecl,*ast.FuncLit:return x
		}
	}
	return nil
}
// The language version is the checker's effective version of the
// physical file, not the installed compiler version or module name.
// Go 1.22 changed := loop variable storage identity, independently of
// whether the variable is captured by a function or addressed.
func typedIRLoopFresh(p *Package,n ast.Node)(bool,error) {
	if p==nil||p.Info==nil||n==nil{return false,fmt.Errorf("missing checked loop source")}
	for _,file:=range p.Files {
		if file.Pos()<=n.Pos()&&n.End()<=file.End(){
			v:=p.Info.FileVersions[file]
			if !version.IsValid(v){return false,fmt.Errorf("missing effective Go source version for loop variable semantics")}
			return version.Compare(v,"go1.22")>=0,nil
		}
	}
	return false,fmt.Errorf("loop is not owned by a checked source file")
}

func(q *typedIRInstanceGraph) collectLexicalOwners(p *Package,f *ast.File) error {
    return q.collectLexicalOwnersIn(p,f)
}
func(q *typedIRInstanceGraph) collectLexicalOwnersIn(p *Package,root ast.Node) error {
	parent:=parentNodes(root)
	for n:=range ast.Preorder(root) {
		switch x:=n.(type) {
		case *ast.FuncDecl,*ast.FuncLit:
			q.lexicalParent[n]=typedIRNearestOwner(parent,n)
		case *ast.Ident:
			v,_:=p.Info.Defs[x].(*types.Var)
			if v==nil || v.IsField() {continue}
			o:=typedIRVariableOwner{owner:typedIRNearestOwner(parent,x),decl:x}
			switch decl:=parent[x].(type) {
			case *ast.RangeStmt:
				if decl.Tok==token.DEFINE && (decl.Key==x || decl.Value==x) {
					fresh,err:=typedIRLoopFresh(p,decl);if err!=nil{return err}
					if fresh{o.iteration=typedIRCaptureRangeIteration}
				}
			case *ast.AssignStmt:
				if loop,ok:=parent[decl].(*ast.ForStmt);ok && loop.Init==decl && decl.Tok==token.DEFINE {
					fresh,err:=typedIRLoopFresh(p,loop);if err!=nil{return err}
					if fresh{o.iteration=typedIRCaptureForIteration}
				}
			}
			q.owners[v]=o
		case *ast.CaseClause:
			// A type-switch variable is implicit and distinct in each
			// original case. A closure must capture the actual arm slot.
			v,_:=p.Info.Implicits[x].(*types.Var)
			if v!=nil {q.owners[v]=typedIRVariableOwner{owner:typedIRNearestOwner(parent,x),decl:x}}
		}
	}
	return nil
}
func(q *typedIRInstanceGraph) ancestor(owner,inside ast.Node)bool {
	for n:=q.lexicalParent[inside];n!=nil;n=q.lexicalParent[n] {
		if n==owner {return true}
	}
	return false
}

// Lowering already consumes checker-valued constants as one IRConst,
// without evaluating their operand tree. The reachable callable graph
// and transitive closure captures must observe that same boundary; a
// function literal/reference inside constant len/cap, for example, is
// not a runtime callable or captured use. No syntax-based constant
// inference: a checker-nonconstant expression must keep its effects.
func typedIRCheckerConstant(p *Package,n ast.Node)bool {
	e,ok:=n.(ast.Expr)
	return ok&&p!=nil&&p.Info!=nil&&p.Info.Types[ast.Unparen(e)].Value!=nil
}

func typedIRRuntimePreorder(p *Package,root ast.Node)iter.Seq[ast.Node] {
	return func(yield func(ast.Node)bool) {
		more:=true
		var walk func(ast.Node)
		walk=func(root ast.Node){
			if root==nil||!more{return}
			ast.Inspect(root,func(n ast.Node)bool {
				if !more||n==nil||typedIRCheckerConstant(p,n){return false}
				more=yield(n)
				if !more{return false}
				if call,ok:=n.(*ast.CallExpr);ok{
					if _,layout:=typedIRGoLayoutCall(p,call);layout{return false}
				}
				if rangeStmt,ok:=n.(*ast.RangeStmt);ok&&p!=nil&&p.Info!=nil&&
					typedIRIndexOnlyArrayRangeElidesOperand(p,rangeStmt,p.Info.TypeOf(rangeStmt.X)){
					// Capture traversal has the same boundary as lowerer and
					// callable graph. Only X is unevaluated, not the
					// actual iteration binding or loop body.
					for _,child:=range []ast.Node{rangeStmt.Key,rangeStmt.Value,rangeStmt.Body}{walk(child)}
					return false
				}
				return true
			})
		}
		walk(root)
	}
}

// A nested closure may be the only user of a variable outside this
// closure. Capture it transitively so constructing the inner closure
// later still has the actual same cell. Package globals are not
// copied into closure environments.
func(q *typedIRInstanceGraph) captures(inst *typedIRInstance,lit *ast.FuncLit)([]typedIRCapture,error) {
	p:=inst.Package
	seen:=map[*types.Var]bool{}
	var out []typedIRCapture
	for n:=range typedIRRuntimePreorder(p,lit.Body) {
		id,_:=n.(*ast.Ident)
		if id==nil {continue}
		v,_:=p.Info.Uses[id].(*types.Var)
		if v==nil || v.IsField() || seen[v] {continue}
		o,known:=q.owners[v]
		if !known {
			if v.Pkg()==nil || v.Parent()==v.Pkg().Scope() {continue}
			// A variable from another package is a global, not an
			// unseen lexical declaration of this function.
			if v.Pkg()!=p.Type {continue}
			return nil,fmt.Errorf("closure: unknown lexical owner for %s",v.Name())
		}
		if o.owner==nil || o.owner==lit || !q.ancestor(o.owner,lit) {continue}
		t,err:=inst.sub.Type(v.Type())
		if err!=nil {return nil,fmt.Errorf("closure capture %s: %w",v.Name(),err)}
		seen[v]=true
		out=append(out,typedIRCapture{Var:v,Type:t,Owner:o.owner,Declaration:o.decl,
			Iteration:o.iteration,SharedCell:true})
		q.captured[inst.ID][v]=true
	}
	return out,nil
}

// The source call signature excludes hidden receiver/closure fields,
// even when go/types associates a receiver with a method-value
// signature. For a method expression its explicit receiver parameter
// is already contained in Params and remains there.
func typedIRCallSignature(sub *typedIRSubstitution,t types.Type)(*types.Signature,error) {
	if t==nil {return nil,fmt.Errorf("untyped callable expression")}
	// A type parameter with an underlying function constraint is
	// callable in Go, but the template's Underlying is an interface.
	// Resolve its actual type before selecting the invocation ABI.
	if _,param:=types.Unalias(t).(*types.TypeParam);param {
		actual,err:=sub.Type(t);if err!=nil{return nil,err};t=actual
	}
	sig,_:=types.Unalias(t).Underlying().(*types.Signature)
	if sig==nil {return nil,fmt.Errorf("non-callable Go type %s",t)}
	p,err:=sub.tuple(sig.Params())
	if err!=nil {return nil,err}
	r,err:=sub.tuple(sig.Results())
	if err!=nil {return nil,err}
	return types.NewSignatureType(nil,nil,nil,p,r,sig.Variadic()),nil
}
func(q *typedIRInstanceGraph) addClosure(inst *typedIRInstance,lit *ast.FuncLit,parent IRClosureID)(typedIRCallableRef,error) {
	if existing:=q.closureIDs[inst.ID][lit];existing!=0 {
		c:=q.Closure(existing)
		return typedIRCallableRef{Kind:typedIRClosureValue,Closure:existing,Signature:c.Signature},nil
	}
	if lit.Body==nil {return typedIRCallableRef{},fmt.Errorf("closure has no body")}
	sig,err:=typedIRCallSignature(inst.sub,inst.Package.Info.TypeOf(lit))
	if err!=nil {return typedIRCallableRef{},err}
	held,err:=q.captures(inst,lit)
	if err!=nil {return typedIRCallableRef{},err}
	id:=IRClosureID(len(q.closures)+1)
	c:=&typedIRClosure{ID:id,Instance:inst.ID,Parent:parent,Package:inst.Package,
		Literal:lit,Signature:sig,Captures:held}
	q.closures=append(q.closures,c)
	q.closureIDs[inst.ID][lit]=id
	return typedIRCallableRef{Kind:typedIRClosureValue,Closure:id,Signature:sig},nil
}

func typedIRGenericIdent(x ast.Expr)*ast.Ident {
	switch t:=ast.Unparen(x).(type) {
	case *ast.Ident:return t
	case *ast.SelectorExpr:return t.Sel
	case *ast.IndexExpr:return typedIRGenericIdent(t.X)
	case *ast.IndexListExpr:return typedIRGenericIdent(t.X)
	}
	return nil
}
func(q *typedIRInstanceGraph) functionRef(inst *typedIRInstance,id *ast.Ident)(typedIRCallableRef,bool,error) {
	if id==nil {return typedIRCallableRef{},false,nil}
	info:=inst.Package.Info
	fn,_:=info.Uses[id].(*types.Func)
	if fn==nil {return typedIRCallableRef{},false,nil}
	sig,_:=fn.Origin().Type().(*types.Signature)
	if sig==nil {return typedIRCallableRef{},false,fmt.Errorf("missing function signature")}
	// Methods are resolved from the actual Selection, not a Sel
	// identifier's spelling or a receiver-free function reference.
	if sig.Recv()!=nil {return typedIRCallableRef{},false,nil}
	if err:=q.foreignBodylessFailure(fn,id);err!=nil{return typedIRCallableRef{},false,err}
	raw,has:=info.Instances[id]
	var args []types.Type
	if has {
		args=typedIRCopyTypeArgs(raw.TypeArgs)
		for i,t:=range args {
			v,err:=inst.sub.Type(t)
			if err!=nil {return typedIRCallableRef{},false,err}
			args[i]=v
		}
	}
	if len(args)!=typedIRParamLen(sig.TypeParams()) {
		return typedIRCallableRef{},false,fmt.Errorf("function %s lacks checker type arguments",fn.FullName())
	}
	target,err:=q.intern(fn,args)
	if err!=nil {return typedIRCallableRef{},false,err}
	origin:=q.Instance(target)
	actual,err:=typedIRCallSignature(inst.sub,origin.Signature)
	if err!=nil {return typedIRCallableRef{},false,err}
	return typedIRCallableRef{Kind:typedIRDirectFunction,Instance:target,Origin:fn.Origin(),Signature:actual},true,nil
}

func typedIRNamedReceiver(t types.Type)*types.Named {
	if t==nil {return nil}
	t=types.Unalias(t)
	if p,ok:=t.(*types.Pointer);ok {t=types.Unalias(p.Elem())}
	n,_:=t.(*types.Named)
	return n
}
func typedIRReceiverIsInterface(t types.Type)bool {
	if t==nil {return false}
	_,ok:=types.Unalias(t).Underlying().(*types.Interface)
	return ok
}
// Follow the checker-selected embedded path on the actual substituted
// receiver. This is independent of how an instantiated method object
// happens to retain its declaration's receiver parameter variables.
func typedIRSelectedReceiver(t types.Type,path []int)(types.Type,error) {
	for _,i:=range path {
		t=types.Unalias(t)
		if p,ok:=t.(*types.Pointer);ok {t=types.Unalias(p.Elem())}
		st,_:=t.Underlying().(*types.Struct)
		if st==nil || i<0 || i>=st.NumFields() {return nil,fmt.Errorf("invalid promoted method receiver field")}
		field:=st.Field(i)
		if !field.Embedded() {return nil,fmt.Errorf("method path uses non-embedded field")}
		t=field.Type()
	}
	return t,nil
}
// Resolve a concrete go/types method selection into the same actual
// function-instance root used by ordinary selectors and an interface
// box's demanded method set. A promoted interface method remains
// dynamic; it is never replaced by an abstract method's nonexistent body.
func typedIRRootForSelection(sel *types.Selection)(typedIRRoot,types.Type,[]int,bool,error) {
	if sel==nil{return typedIRRoot{},nil,nil,false,fmt.Errorf("missing actual checker method selection")}
	return typedIRRootForConcreteSelection(sel,sel.Recv())
}
func typedIRRootForConcreteSelection(sel *types.Selection,recv types.Type)(typedIRRoot,types.Type,[]int,bool,error) {
	if sel==nil || recv==nil || sel.Kind()!=types.MethodVal&&sel.Kind()!=types.MethodExpr {
		return typedIRRoot{},nil,nil,false,fmt.Errorf("missing actual checker method selection")
	}
	f,_:=sel.Obj().(*types.Func)
	if f==nil{return typedIRRoot{},nil,nil,false,fmt.Errorf("actual method selection lacks Func")}
	path:=sel.Index()
	if len(path)==0{return typedIRRoot{},nil,nil,false,fmt.Errorf("method selection lacks checker index")}
	fields:=append([]int(nil),path[:len(path)-1]...)
	reached,err:=typedIRSelectedReceiver(recv,fields)
	if err!=nil{return typedIRRoot{},nil,nil,false,err}
	if typedIRReceiverIsInterface(reached) {
		return typedIRRoot{},reached,fields,true,nil
	}
	origin:=f.Origin()
	sig,_:=origin.Type().(*types.Signature)
	if sig==nil||sig.Recv()==nil {
		return typedIRRoot{},nil,nil,false,fmt.Errorf("concrete method lacks declaring receiver")
	}
	expected,actual:=typedIRNamedReceiver(sig.Recv().Type()),typedIRNamedReceiver(reached)
	if expected==nil||actual==nil||expected.Origin()!=actual.Origin() {
		return typedIRRoot{},nil,nil,false,fmt.Errorf("method receiver origin differs from checked selection: %s",origin.FullName())
	}
	var declaring types.Type=actual
	if _,pointer:=types.Unalias(sig.Recv().Type()).(*types.Pointer);pointer {
		declaring=types.NewPointer(actual)
	}
	args:=typedIRCopyTypeArgs(actual.TypeArgs())
	if len(args)!=typedIRParamLen(sig.RecvTypeParams())||typedIRParamLen(sig.TypeParams())!=0 {
		return typedIRRoot{},nil,nil,false,fmt.Errorf("selected method missing actual receiver type arguments: %s",origin.FullName())
	}
	return typedIRRoot{Func:origin,TypeArgs:args},declaring,fields,false,nil
}

// The original source Selection stays attached to the callable reference.
// For a type parameter, choose the same actual concrete method after
// checked substitution and constraint satisfaction. Native operation
// proofs may reuse this pure selection without interning or lowering
// another callable/receiver.
func typedIRConcreteMethodSelection(inst *typedIRInstance,sel *types.Selection)(*types.Selection,*types.Func,types.Type,error) {
	if inst==nil||sel==nil{return nil,nil,nil,fmt.Errorf("missing checked method selection instance")}
	f,_:=sel.Obj().(*types.Func)
	if f==nil || sel.Kind()!=types.MethodVal && sel.Kind()!=types.MethodExpr {
		return nil,nil,nil,fmt.Errorf("checker selection is not a method")
	}
	staticRecv,err:=inst.sub.Type(sel.Recv())
	if err!=nil {return nil,nil,nil,err}
	// A constraint method belongs to the type parameter's interface
	// before monomorphization. Resolve it on the actual checker-validated
	// type argument, including promoted methods, rather than emitting
	// the interface declaration as a concrete body.
	chosen:=sel
	if tp,ok:=types.Unalias(sel.Recv()).(*types.TypeParam);ok {
		bound,err:=inst.sub.Type(tp.Constraint())
		if err!=nil {return nil,nil,nil,err}
		iface,_:=bound.Underlying().(*types.Interface)
		if iface==nil || !types.Satisfies(staticRecv,iface) {
			return nil,nil,nil,fmt.Errorf("actual method receiver does not satisfy constraint")
		}
		chosen=types.NewMethodSet(staticRecv).Lookup(f.Pkg(),f.Name())
		if chosen==nil {return nil,nil,nil,fmt.Errorf("actual type has no selected constraint method")}
		f,_=chosen.Obj().(*types.Func)
		if f==nil {return nil,nil,nil,fmt.Errorf("actual constraint selection is not a method")}
	}
	return chosen,f,staticRecv,nil
}

func(q *typedIRInstanceGraph) methodRef(inst *typedIRInstance,x *ast.SelectorExpr,
	sel *types.Selection)(typedIRCallableRef,error) {
	chosen,f,staticRecv,err:=typedIRConcreteMethodSelection(inst,sel)
	if err!=nil{return typedIRCallableRef{},err}
	root,declaring,fields,dynamic,err:=typedIRRootForConcreteSelection(chosen,staticRecv)
	if err!=nil{return typedIRCallableRef{},err}
	ref:=typedIRCallableRef{Origin:f.Origin(),Selection:sel,
		ReceiverBase:x.X,ReceiverType:staticRecv,ReceiverPath:fields,
		Indirect:chosen.Indirect(),DynamicInterface:dynamic,DeclaredReceiver:declaring}
	if sel.Kind()==types.MethodExpr {
		ref.Kind,ref.ReceiverMode=typedIRMethodExpression,typedIRExplicitReceiver
		ref.ReceiverBase=nil
	} else {
		ref.Kind=typedIRBoundMethod
	}
	_,constraint:=types.Unalias(sel.Recv()).(*types.TypeParam)
	if dynamic {
		// Preserve the actual original declaration even when the
		// substituted receiver's anonymous interface required new Func
		// objects. The binder will check this lineage and the concrete
		// receiver/signature independently.
		ref.Origin=q.interfaceMethodOrigin(f)
		if ref.Kind==typedIRBoundMethod{
			if constraint&&len(fields)!=0{
				// The dictionary-selected method expression reaches
				// this embedded interface only when invoked. Retain
				// T, rather than binding its current interface field.
				ref.ReceiverMode=typedIRConstraintInterfaceReceiver
			}else{ref.ReceiverMode=typedIRInterfaceReceiver}
		}
		ref.Signature,err=typedIRCallSignature(inst.sub,sel.Type())
		return ref,err
	}
	if ref.Kind==typedIRBoundMethod {
		if constraint&&(len(fields)!=0||!types.Identical(staticRecv,declaring)) {
			// The Go compiler curries the original T with the dictionary
			// method expression. Copying T now and selecting the actual
			// embedded/declaring receiver only on invocation matters even
			// when the selected receiver differs solely by indirection.
			// With no field path and identical actual Go receiver types,
			// there is no projection at all: the ordinary bound mode
			// samples exactly the same T value/header and is equivalent.
			ref.ReceiverMode=typedIRConstraintReceiver
		} else if _,pointer:=types.Unalias(declaring).(*types.Pointer);pointer {
			ref.ReceiverMode=typedIRPointerReceiver
		}else{ref.ReceiverMode=typedIRCopyReceiver}
	}
	ref.Instance,err=q.intern(root.Func,root.TypeArgs)
	if err!=nil{return typedIRCallableRef{},err}
	actualSig:=q.Instance(ref.Instance).Signature
	if actualSig.Recv()==nil || !types.Identical(actualSig.Recv().Type(),ref.DeclaredReceiver) {
		return typedIRCallableRef{},fmt.Errorf("selected receiver and instance differ for %s",f.FullName())
	}
	params:=actualSig.Params()
	if ref.Kind==typedIRMethodExpression {
		v:=make([]*types.Var,params.Len()+1)
		v[0]=types.NewVar(token.NoPos,nil,"",staticRecv)
		for i:=0;i<params.Len();i++ {v[i+1]=params.At(i)}
		params=types.NewTuple(v...)
	}
	ref.Signature=types.NewSignatureType(nil,nil,nil,params,actualSig.Results(),actualSig.Variadic())
	checked,err:=typedIRCallSignature(inst.sub,sel.Type())
	if err!=nil {return typedIRCallableRef{},err}
	if !types.Identical(checked,ref.Signature) {
		return typedIRCallableRef{},fmt.Errorf("checker call signature and method instance differ for %s",f.FullName())
	}
	return ref,nil
}

// Process every typed expression in a reachable body, including
// first-class function references not immediately called.
// Report an exact actual use before generating any Place for an explicitly
// source-only private initializer. This early diagnostic is supplementary:
// the completed source and graph proof still checks all retained observers.
func(q *typedIRInstanceGraph) privateInitializerUseFailure(inst *typedIRInstance,id *ast.Ident)error{
	if q==nil||q.selectedSourceProgram==nil||inst==nil||inst.Package==nil||id==nil{return nil}
	p:=q.selectedSourceProgram;partition:=p.privateInitializerPartition
	if partition==nil{return nil}
	v,_:=inst.Package.Info.Uses[id].(*types.Var);r:=partition.byVar[v]
	if r==nil{return nil}
	if v==nil||q.packages[v.Pkg()]!=r.pkg||!partition.omitsVar(r.pkg,v){
		return fmt.Errorf("instance graph: changed actual selected private initializer identity")
	}
	span:=p.SpanNode(id);pos:=p.Compiler.fs.PositionFor(id.Pos(),false)
	reason:="selected source-only private initializer storage is reached: "+r.id
	if span.File==0||!pos.IsValid(){return fmt.Errorf("%s",reason)}
	return irLowerFailure{pos:id.Pos(),source:pos,span:span,reason:reason}
}

func(q *typedIRInstanceGraph) scan(inst *typedIRInstance,root ast.Node,parent IRClosureID)error {
	if inst==nil || inst.Package==nil || root==nil {return fmt.Errorf("untyped instance body")}
	info:=inst.Package.Info
	skips:=map[*ast.Ident]bool{}
	var failure error
	var visit func(ast.Node)bool
	visit=func(n ast.Node)bool {
		if failure!=nil||typedIRCheckerConstant(inst.Package,n) {return false}
		// A checked layout query has no evaluated callee or operand,
		// even when the original generic checker result was variable.
		// Keep its type metadata but never root an operand-only call,
		// method selection, function literal or captured cell.
		if call,ok:=n.(*ast.CallExpr);ok{
			if _,layout:=typedIRGoLayoutCall(inst.Package,call);layout{return false}
            if cut:=q.archiveCutObservation;cut!=nil&&cut.deferredStartup!=nil{
                if err:=cut.deferredStartup.observeCall(q,inst,parent,call);err!=nil{failure=err;return false}
            }
		}
		switch x:=n.(type) {
		case *ast.RangeStmt:
			yield,isRange,err:=typedIRRangeYield(inst,x)
			if err!=nil {failure=err;return false}
			if !isRange{
				if typedIRIndexOnlyArrayRangeElidesOperand(inst.Package,x,info.TypeOf(x.X)){
					// The fixed-array lowerer omits only X. Do not
					// root a literal/call/reference solely in that
					// unevaluated operand; bindings/body stay in
					// the actual existing enclosing frame.
					for _,child:=range []ast.Node{x.Key,x.Value,x.Body}{
						if child!=nil{ast.Inspect(child,visit)}
						if failure!=nil{return false}
					}
					return false
				}
				return true
			}
			// Iterator expression remains evaluated in the original
			// frame; only assignment/body execute in the callback.
			if err=q.scan(inst,x.X,parent);err!=nil{failure=err;return false}
			c,err:=q.addRangeClosure(inst,x,parent,yield)
			if err!=nil{failure=err;return false}
			for _,root:=range []ast.Node{x.Key,x.Value,x.Body}{
				if root!=nil{if err=q.scan(inst,root,c.ID);err!=nil{failure=err;return false}}
			}
			return false
		case *ast.FuncLit:
            if cut:=q.archiveCutObservation;cut!=nil&&cut.deferredStartup!=nil{
                selected,err:=cut.deferredStartup.observeRegistration(q,inst,root,parent,x)
                if err!=nil{failure=err;return false}
                if selected{return false} // only this nonemitting stored-value body projection
            }
			ref,err:=q.addClosure(inst,x,parent)
			if err!=nil {failure=err;return false}
			q.refs[inst.ID][x]=ref
			failure=q.scan(inst,x.Body,ref.Closure)
			return false
		case *ast.SelectorExpr:
			skips[x.Sel]=true
			if sel:=info.Selections[x];sel!=nil {
				if sel.Kind()==types.MethodVal || sel.Kind()==types.MethodExpr {
					ref,err:=q.methodRef(inst,x,sel)
					if err!=nil {failure=err;return false}
					q.refs[inst.ID][x]=ref
				}
				return true
			}
			ref,yes,err:=q.functionRef(inst,x.Sel)
			if err!=nil {failure=err;return false}
			if yes {q.refs[inst.ID][x]=ref}
		case *ast.IndexExpr:
			// A checker Instance distinguishes actual generic
			// instantiation from a function-valued container index.
			id:=typedIRGenericIdent(x.X)
			if id!=nil {
				if _,has:=info.Instances[id];has {
					ref,yes,err:=q.functionRef(inst,id)
					if err!=nil {failure=err;return false}
					if yes {q.refs[inst.ID][x]=ref}
				}
			}
		case *ast.IndexListExpr:
			id:=typedIRGenericIdent(x.X)
			if id!=nil {
				if _,has:=info.Instances[id];has {
					ref,yes,err:=q.functionRef(inst,id)
					if err!=nil {failure=err;return false}
					if yes {q.refs[inst.ID][x]=ref}
				}
			}
		case *ast.Ident:
			if err:=q.privateInitializerUseFailure(inst,x);err!=nil{failure=err;return false}
			if skips[x] {return true}
            if cut:=q.archiveCutObservation;cut!=nil&&cut.deferredStartup!=nil{
                if err:=cut.deferredStartup.observeGlobalReference(q,inst,parent,x);err!=nil{failure=err;return false}
                selected,err:=cut.deferredStartup.observeRegistration(q,inst,root,parent,x)
                if err!=nil{failure=err;return false}
                if selected{return false} // exact source value operand, never a callable target grant
            }
			ref,yes,err:=q.functionRef(inst,x)
			if err!=nil {failure=err;return false}
			if yes {q.refs[inst.ID][x]=ref}
		}
		return true
	}
	ast.Inspect(root,visit)
	return failure
}

// Resolve the original exact expression in its instance. A local
// func variable, func-valued field/index, or returned callable uses
// dynamic invocation of the actual evaluated value; it never acquires
// a fake direct target based on its signature or name.
func(q *typedIRInstanceGraph) Resolve(id IRInstanceID,expr ast.Expr)(typedIRCallableRef,bool) {
	inst:=q.Instance(id)
	if inst==nil || inst.Package==nil || expr==nil {return typedIRCallableRef{},false}
	expr=ast.Unparen(expr)
	if r,ok:=q.refs[id][expr];ok {
		r.ReceiverPath=append([]int(nil),r.ReceiverPath...)
		return r,true
	}
	t:=inst.Package.Info.TypeOf(expr)
	if t==nil {return typedIRCallableRef{},false}
	sig,err:=typedIRCallSignature(inst.sub,t)
	if err!=nil {return typedIRCallableRef{},false}
	return typedIRCallableRef{Kind:typedIRIndirectFunction,Signature:sig},true
}
