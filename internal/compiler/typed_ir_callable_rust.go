package compiler

import (
	"fmt"
	"go/token"
	"go/types"
	"strings"
)

// A function value has exactly one ABI, regardless of how it arose:
// plain declaration, instantiated generic, method value or literal.
// The callable tuple excludes hidden receiver/capture parameters.
func (e irRustEmitter) callableSignature(id IRTypeID)(IRType,bool,error) {
	t,err:=e.base(id)
	return t,err==nil&&t.Kind==IRTypeSignature,err
}
func(e irRustEmitter) callableType(id IRTypeID)(string,bool,error) {
	t,ok,err:=e.callableSignature(id)
	if err!=nil || !ok {return "",ok,err}
	if t.Receiver!=0 {return "",true,fmt.Errorf("Go callable signature contains a hidden receiver")}
 if e.recursiveCallableMember(id){return e.recursiveCallableCarrier(id),true,nil}
	args,result,err:=e.callableABI(t)
	if err!=nil {return "",true,err}
	return "crate::go_callable::Func<"+args+", "+result+">",true,nil
}
func(e irRustEmitter) callableZero(id IRTypeID)(string,bool,error) {
	_,ok,err:=e.callableSignature(id)
	if err!=nil || !ok {return "",ok,err}
	if e.recursiveCallableMember(id){return e.recursiveCallableCarrier(id)+"::default()",true,nil}
 return "crate::go_callable::Func::default()",true,nil
}
func(e irRustEmitter) callableABI(t IRType)(string,string,error) {
	var a,r []string
	for _,id:=range t.Params {x,err:=e.rustType(id);if err!=nil{return "","",err};a=append(a,x)}
	for _,id:=range t.Results {x,err:=e.rustType(id);if err!=nil{return "","",err};r=append(r,x)}
	return irTuple(a),irResultType(r),nil
}
func(e irRustEmitter) callableTypesSame(a,b IRTypeID)bool {
	if a==0 || b==0 || int(a)>=len(e.p.Types) || int(b)>=len(e.p.Types) {return false}
	x,y:=e.p.Types[a],e.p.Types[b]
	return a==b || x.Go!=nil&&y.Go!=nil&&types.Identical(x.Go,y.Go)
}
func(e irRustEmitter) callableTypeListsSame(a,b []IRTypeID)bool {
	if len(a)!=len(b) {return false}
	for i:=range a {if !e.callableTypesSame(a[i],b[i]) {return false}}
	return true
}
func(e irRustEmitter) callableResultSignature(i IRInstr)(IRType,error) {
	if len(i.Results)!=1 {return IRType{},irUnsupported(i.Span,"callable construction requires one result")}
	id,err:=e.valueType(i.Results[0]);if err!=nil{return IRType{},err}
	t,ok,err:=e.callableSignature(id);if err!=nil{return IRType{},err}
	if !ok {return IRType{},irUnsupported(i.Span,"function value result lacks a checked signature")}
	return t,nil
}
func(e irRustEmitter) callableFunction(i IRInstr)(*IRFunction,IRType,error) {
	fn:=e.p.Function(i.Symbol)
	if fn==nil {return nil,IRType{},irUnsupported(i.Span,"function value requires an actual translated function")}
	if i.Instance!=0 && fn.Instance!=i.Instance {return nil,IRType{},irUnsupported(i.Span,"function value instance differs from checked target")}
	sig,ok,err:=e.callableSignature(fn.Signature)
	if err!=nil{return nil,IRType{},err}
	if !ok{return nil,IRType{},irUnsupported(i.Span,"translated function lacks a checked signature")}
	return fn,sig,nil
}

// A marked synthetic range frame receives only the original lexical
// function's private defer-registration capability. It is not a Go
// argument, captured variable, result, or runtime storage type. The
// source binding and whole-program verifier prove the actual range
// ancestry and constructor; recheck the exact owner shell here.
func(e irRustEmitter) callableRangeDeferScope(fn *IRFunction)(bool,error) {
	if fn==nil||e.p==nil{return false,fmt.Errorf("missing callable defer owner")}
	if fn.RangeDeferOwner==0{return false,nil}
	owner:=e.p.Function(fn.RangeDeferOwner)
	if owner==nil||owner.Symbol!=fn.RangeDeferOwner||owner.RangeDeferOwner!=owner.Symbol||
		owner.Instance!=fn.Instance||owner.Package!=fn.Package||owner.InitOwner||owner.Body==nil{
		return false,fmt.Errorf("different lexical range defer owner")
	}
	if owner==fn{return false,nil} // original owner creates its own scope at entry
	if fn.Closure==0||fn.InitOwner||fn.Decl!=nil||fn.Body==nil{
		return false,fmt.Errorf("range defer scope requires an actual synthetic callback")
	}
	return true,nil
}

// Hidden lexical bindings are Place handles, never freshly allocated
// value copies. B's shared memory emitter uses these same symbol IDs
// for loads/stores, while function constructors clone actual handles.
// A synthetic range defer scope is separate compiler-private metadata
// and follows all real Go capture-place parameters.
func(e irRustEmitter) callableCaptureParams(fn *IRFunction)([]string,map[IRSymbolID]bool,error) {
	names:=[]string{}
	seen:=map[IRSymbolID]bool{}
	if fn==nil{return nil,nil,fmt.Errorf("missing callable function")}
	for _,id:=range fn.Captures {
		if seen[id] {return nil,nil,fmt.Errorf("duplicate callable capture")}
		s,err:=e.symbolRow(id);if err!=nil{return nil,nil,err}
		if s.Kind!=IRSymbolVar || s.Global{return nil,nil,fmt.Errorf("capture is not an actual local storage symbol")}
		t,err:=e.rustType(s.Type);if err!=nil{return nil,nil,err}
		names=append(names,e.local(id)+": "+e.placeCarrier()+"<"+t+">")
		seen[id]=true
	}
	withScope,err:=e.callableRangeDeferScope(fn);if err!=nil{return nil,nil,err}
	if withScope{names=append(names,"go_deferred: crate::typed_ir_goexit::DeferredScope")}
	return names,seen,nil
}
func(e irRustEmitter) callableClosureArgs(t IRType)([]string,string,error) {
	a,_,err:=e.callableABI(t);if err!=nil{return nil,"",err}
	names:=make([]string,len(t.Params))
	for j:=range names {names[j]=fmt.Sprintf("_g_arg_%d",j)}
	return names,irTuple(names)+": "+a,nil
}
func(e irRustEmitter) callableAssign(i IRInstr,expr string)(string,error) {
	switch len(i.Results) {
	case 0:return "let _ = "+expr+";\n",nil
	case 1:return e.value(i.Results[0])+" = "+expr+";\n",nil
	default:
		var b strings.Builder
		names:=make([]string,len(i.Results))
		for j:=range names {names[j]=fmt.Sprintf("_g_call_result_%d",j)}
		b.WriteString("{ let "+irTuple(names)+" = "+expr+";\n")
		for j,v:=range i.Results {b.WriteString(e.value(v)+" = "+names[j]+";\n")}
		b.WriteString("}\n")
		return b.String(),nil
	}
}

// A bound constraint MethodVal curries the sampled concrete T. The
// method expression selected by the dictionary follows embedded fields
// and any final pointer/value adaptation only when the callable runs.
// Use the same projector as an ordinary explicit MethodExpr; it starts
// with a Go value copy (or shared pointer/header copy) of root per call.
func(e irRustEmitter) callableConstraintReceiver(i IRInstr,root string)(string,error) {
	if i.Op!=IRMethodRef||i.Receiver!=IRReceiverConstraint||i.DeclaringReceiver==0||
		i.Instance==0||i.Symbol==0||len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0||
		i.Callee!=0||i.Closure!=0||root=="" {
		return "",irUnsupported(i.Span,"invalid bound constraint receiver")
	}
	sampled,err:=e.valueType(i.Inputs[0]);if err!=nil{return "",err}
	rootType,err:=e.typ(sampled);if err!=nil{return "",err}
	declared,err:=e.typ(i.DeclaringReceiver);if err!=nil{return "",err}
	row,err:=e.symbolRow(i.Symbol);if err!=nil{return "",err}
	method,_:=row.Object.(*types.Func)
	if rootType.Go==nil||declared.Go==nil||method==nil||typedIRReceiverIsInterface(rootType.Go){
		return "",irUnsupported(i.Span,"missing concrete constraint receiver identity")
	}
	// Recheck the actual method set of the captured T against the
	// declaring method and its typed projection. A same Rust shape or
	// same bare method name cannot authorize a different target.
	selected:=types.NewMethodSet(rootType.Go).Lookup(method.Pkg(),method.Name())
	target,recv,path,dynamic,err:=typedIRRootForSelection(selected)
	if err!=nil||dynamic||target.Func!=method.Origin()||recv==nil||
		!types.Identical(recv,declared.Go)||!typedIRSameMethodSitePath(path,i.FieldPath){
		return "",irUnsupported(i.Span,"different checked constraint receiver projection")
	}
	v,err:=e.callableMethodReceiver(root,sampled,i.DeclaringReceiver,i.FieldPath)
	if err!=nil{return "",irUnsupported(i.Span,"%s",err)}
	return v,nil
}

// A promoted constraint method can reach a genuine runtime interface,
// rather than an ordinary translated declaring receiver. Its method
// symbol was bound by InterfaceMethodSymbol to the original checker
// lineage and concrete selected signature. Recheck the actual captured
// T method set, exact embedded path, and concrete interface call
// signature here without mutating the type or dynamic method tables.
func typedIRConstraintInterfaceProjection(p *IRProgram,f *IRFunction,i IRInstr)(IRTypeID,IRTypeID,*types.Func,error) {
	fail:=func()(IRTypeID,IRTypeID,*types.Func,error){
		return 0,0,nil,irUnsupported(i.Span,"different checked constraint interface receiver projection")
	}
	if p==nil||f==nil||i.Op!=IRMethodRef||i.Receiver!=IRReceiverConstraintInterface||
		i.Instance!=0||i.Callee!=0||i.Closure!=0||len(i.Inputs)!=1||len(i.Results)!=1||
		len(i.Places)!=0||len(i.FieldPath)==0||i.DeclaringReceiver==0||i.Symbol==0||
		int(i.Symbol)>=len(p.Symbols)||p.Function(i.Symbol)!=nil||i.Spread||i.Ellipsis{
		return fail()
	}
	if i.Inputs[0]==0||int(i.Inputs[0])>=len(f.Values)||f.Values[i.Inputs[0]].ID!=i.Inputs[0]||
		i.Results[0]==0||int(i.Results[0])>=len(f.Values)||f.Values[i.Results[0]].ID!=i.Results[0]{
		return fail()
	}
	rootID:=f.Values[i.Inputs[0]].Type
	declID:=i.DeclaringReceiver
	root,decl:=typedIRMethodSiteType(p,rootID),typedIRMethodSiteType(p,declID)
	if root==nil||decl==nil||typedIRReceiverIsInterface(root){return fail()}
	if _,ok:=typedIRRuntimeInterface(decl);!ok{return fail()}
	row:=p.Symbols[i.Symbol]
	method,_:=row.Object.(*types.Func)
	if row.ID!=i.Symbol||row.Kind!=IRSymbolFunc||method==nil{return fail()}
	selected:=types.NewMethodSet(root).Lookup(method.Pkg(),method.Name())
	_,reached,path,dynamic,err:=typedIRRootForSelection(selected)
	if err!=nil||!dynamic||reached==nil||!types.Identical(reached,decl)||
		!typedIRSameMethodSitePath(path,i.FieldPath){return fail()}
	actual,_:=selected.Obj().(*types.Func)
	if actual==nil||actual.Pkg()!=method.Pkg()||actual.Name()!=method.Name(){return fail()}
	// As with InterfaceMethodSymbol, the concrete selected signature
	// is authoritative; the original method object may belong to a
	// generic anonymous interface rebuilt during substitution.
	expected:=typedIRSignatureWithoutReceiver(selected.Type())
	symbolSig:=typedIRSignatureWithoutReceiver(typedIRMethodSiteType(p,row.Type))
	opSig:=typedIRSignatureWithoutReceiver(typedIRMethodSiteType(p,i.Type))
	resultSig:=typedIRSignatureWithoutReceiver(typedIRMethodSiteType(p,f.Values[i.Results[0]].Type))
	if expected==nil||symbolSig==nil||opSig==nil||resultSig==nil||
		!types.Identical(expected,symbolSig)||!types.Identical(expected,opSig)||
		!types.Identical(expected,resultSig){return fail()}
	return rootID,declID,method,nil
}

func(e irRustEmitter) callableConstraintInterfaceReceiver(i IRInstr,root string)(string,error) {
	rootID,declID,_,err:=typedIRConstraintInterfaceProjection(e.p,e.fn,i)
	if err!=nil{return "",err}
	v,err:=e.callableMethodReceiver(root,rootID,declID,i.FieldPath)
	if err!=nil{return "",irUnsupported(i.Span,"%s",err)}
	return v,nil
}

func(e irRustEmitter) callableConstructor(i IRInstr)(string,error) {
	out,err:=e.callableResultSignature(i);if err!=nil{return "",err}
	fn,target,err:=e.callableFunction(i);if err!=nil{return "",err}
	if !e.callableTypeListsSame(out.Results,target.Results)||out.Variadic!=target.Variadic {
		return "",irUnsupported(i.Span,"callable result/variadic signature differs from translated target")
	}
	args,pattern,err:=e.callableClosureArgs(out);if err!=nil{return "",err}
	want:=target.Params
	var prefix,extra []string
	switch i.Op {
	case IRFuncRef:
		if fn.Receiver!=0||fn.Closure!=0||len(fn.Captures)!=0||len(i.Inputs)!=0||len(i.Places)!=0 {
			return "",irUnsupported(i.Span,"plain function reference unexpectedly has a receiver/environment")
		}
	case IRMakeClosure:
		if i.Closure==0||fn.Closure!=i.Closure||fn.Receiver!=0||len(i.Inputs)!=0||len(i.Places)!=len(fn.Captures) {
			return "",irUnsupported(i.Span,"literal closure does not match translated lexical capture frame")
		}
		for j,place:=range i.Places {
			p,err:=e.place(place);if err!=nil{return "",err}
			s,err:=e.symbolRow(fn.Captures[j]);if err!=nil{return "",err}
			if p.Kind!=IRPlaceSymbol||p.Symbol!=s.ID||!e.callableTypesSame(p.Type,s.Type) {
				return "",irUnsupported(i.Span,"captured Place differs from actual outer variable slot")
			}
			value,ty,err:=e.callableCapturePlace(e.fn,place);if err!=nil{return "",err}
			name:=fmt.Sprintf("_g_capture_%d",j)
			prefix=append(prefix,"let "+name+": "+ty+" = "+value+";")
			extra=append(extra,name+".clone()")
		}
		withScope,err:=e.callableRangeDeferScope(fn);if err!=nil{return "",err}
		if withScope {
			if e.fn==nil||e.fn.RangeDeferOwner!=fn.RangeDeferOwner||
				e.fn.Instance!=fn.Instance||e.fn.Package!=fn.Package{
				return "",irUnsupported(i.Span,"synthetic range callback lacks its actual lexical defer scope")
			}
			if _,err=e.callableRangeDeferScope(e.fn);err!=nil{return "",err}
			// Clone only the compiler-private Weak registration handle.
			// The original lexical invocation owns the strong queue.
			prefix=append(prefix,"let _g_defer_scope = go_deferred.clone();")
			extra=append(extra,"_g_defer_scope.clone()")
		}
	case IRMethodRef:
		if fn.Receiver==0||len(fn.Captures)!=0||fn.Closure!=0||len(i.Places)!=0 {
			return "",irUnsupported(i.Span,"method reference lacks its actual declaring receiver")
		}
		receiver,err:=e.symbolRow(fn.Receiver);if err!=nil{return "",err}
		switch i.Receiver {
		case IRReceiverCopy,IRReceiverPointer:
			if len(i.Inputs)!=1{return "",irUnsupported(i.Span,"bound method requires one evaluated receiver")}
			t,err:=e.valueType(i.Inputs[0]);if err!=nil{return "",err}
			if !e.callableTypesSame(t,receiver.Type){return "",irUnsupported(i.Span,"method receiver wasn't projected to declared type before binding")}
			base,err:=e.base(receiver.Type);if err!=nil{return "",err}
			if (i.Receiver==IRReceiverPointer)!=(base.Kind==IRTypePointer) {
				return "",irUnsupported(i.Span,"method receiver copy/pointer mode differs from declaration")
			}
			// The original staged receiver has already been evaluated:
			// copying it now preserves value receiver snapshot semantics;
			// pointer cloning preserves the actual receiver identity.
			prefix=append(prefix,"let _g_receiver = "+e.value(i.Inputs[0])+".clone();")
			extra=append(extra,"_g_receiver.clone()")
		case IRReceiverConstraint:
			if len(i.Inputs)!=1||!e.callableTypesSame(i.DeclaringReceiver,receiver.Type){
				return "",irUnsupported(i.Span,"constraint method differs from actual declaring receiver")
			}
			v,err:=e.callableConstraintReceiver(i,"_g_receiver");if err!=nil{return "",err}
			// The sole source receiver value is captured now; v is
			// an expression emitted only inside the invocation body.
			prefix=append(prefix,"let _g_receiver = "+e.value(i.Inputs[0])+".clone();")
			extra=append(extra,v)
		case IRReceiverExplicit:
			if len(i.Inputs)!=0||len(out.Params)==0{return "",irUnsupported(i.Span,"method expression lacks explicit receiver parameter")}
			v,err:=e.callableMethodReceiver(args[0],out.Params[0],receiver.Type,i.FieldPath)
			if err!=nil{return "",irUnsupported(i.Span,"%s",err)}
			extra=append(extra,v)
			want=append([]IRTypeID{out.Params[0]},want...)
			args=args[1:]
		default:return "",irUnsupported(i.Span,"concrete function value has unknown receiver mode")
		}
	default:return "",irUnsupported(i.Span,"unknown callable constructor")
	}
	if !e.callableTypeListsSame(out.Params,want) {
		return "",irUnsupported(i.Span,"callable parameter signature differs from actual declaration")
	}
	actual:=append(extra,args...)
	call:=e.symbol(fn.Symbol)+"("+strings.Join(actual,", ")+")"
	ctor:="crate::go_callable::Func::new(move |"+pattern+"| "+call+")"
	if i.Op==IRFuncRef{ctor="crate::go_callable::Func::direct(|"+pattern+"| "+call+")"}
	if len(prefix)!=0 {ctor="{ "+strings.Join(prefix," ")+" "+ctor+" }"}
 id,err:=e.valueType(i.Results[0]);if err!=nil{return "",err}
 if e.recursiveCallableMember(id){ctor=e.recursiveCallableCarrier(id)+"::from_target("+ctor+")"}
	return e.callableAssign(i,ctor)
}

// Call through the actual typed callable tuple. Variadics have the
// exact final Go []T parameter already packed by the shared front end;
// an explicit spread passes the same copied slice header.
func(e irRustEmitter) callableIndirect(i IRInstr)(string,error) {
	if i.Symbol!=0||i.Callee==0{return "",irUnsupported(i.Span,"indirect call has ambiguous target")}
	id,err:=e.valueType(i.Callee);if err!=nil{return "",err}
	t,ok,err:=e.callableSignature(id);if err!=nil{return "",err}
	if !ok||len(i.Inputs)!=len(t.Params){return "",irUnsupported(i.Span,"indirect argument tuple does not match checked function signature")}
	args:=make([]string,len(i.Inputs))
	for j,v:=range i.Inputs {
		actual,err:=e.valueType(v);if err!=nil{return "",err}
		if !e.callableTypesSame(actual,t.Params[j]) {return "",irUnsupported(i.Span,"indirect argument not converted to checked parameter type")}
		args[j]=e.value(v)+".clone()"
	}
	if len(i.Results)!=0&&len(i.Results)!=len(t.Results) {return "",irUnsupported(i.Span,"indirect result arity differs from checked signature")}
	for j,v:=range i.Results {
		actual,err:=e.valueType(v);if err!=nil{return "",err}
		if !e.callableTypesSame(actual,t.Results[j]) {return "",irUnsupported(i.Span,"indirect result differs from checked signature")}
	}
	call:=e.value(i.Callee)+".call_or("+irTuple(args)+", crate::go_callable::nil_call)"
	return e.callableAssign(i,call)
}

func(e irRustEmitter) callableIsNil(i IRInstr)(string,bool,error) {
	if len(i.Inputs)!=1 || len(i.Results)!=1 {return "",true,irUnsupported(i.Span,"nil comparison requires one input/result")}
	id,err:=e.valueType(i.Inputs[0]);if err!=nil{return "",true,err}
	_,ok,err:=e.callableSignature(id);if err!=nil{return "",true,err}
	if !ok{return "",false,nil}
	if i.Token!=token.EQL&&i.Token!=token.NEQ{return "",true,irUnsupported(i.Span,"invalid nil comparison operator")}
	ty,err:=e.valueType(i.Results[0]);if err!=nil{return "",true,err}
	base,err:=e.base(ty);if err!=nil{return "",true,err}
	if base.Kind!=IRTypeBasic || base.Basic!=types.Bool&&base.Basic!=types.UntypedBool {
		return "",true,irUnsupported(i.Span,"nil comparison result is not bool")
	}
	expr:=e.value(i.Inputs[0])+".is_nil()"
	if i.Token==token.NEQ {expr="!"+expr}
	x,err:=e.callableAssign(i,expr)
	return x,true,err
}

// The typed iterator and actual synthetic body have already been
// evaluated in source order. Keep their interaction synchronous.
func(e irRustEmitter) callableRange(i IRInstr)(string,error) {
	if e.fn==nil||len(e.fn.Blocks)<2||len(i.Inputs)!=2||len(i.Results)!=0||len(i.Places)!=0||
		i.Symbol!=0||i.Callee!=0||i.Closure==0||i.Instance!=e.fn.Instance{
		return "",irUnsupported(i.Span,"invalid range function operand tuple")
	}
	// The body operand is the actual synthetic lexical callback, not
	// an independently supplied function with a similar Rust ABI.
	var owner *IRFunction
	for _,block:=range e.fn.Blocks[1:]{
		for _,op:=range block.Instrs{
			for _,v:=range op.Results{
				if v!=i.Inputs[1]{continue}
				if owner!=nil||op.Op!=IRMakeClosure||op.Closure!=i.Closure||op.Instance!=i.Instance{
					return "",irUnsupported(i.Span,"range body differs from actual synthetic callback")
				}
				owner=e.p.Function(op.Symbol)
				if owner==nil||owner.Closure!=i.Closure||owner.Instance!=i.Instance||owner.Body==nil{
					return "",irUnsupported(i.Span,"missing translated range callback owner")
				}
			}
		}
	}
	if owner==nil{return "",irUnsupported(i.Span,"range body lacks its actual producer")}
	iterID,err:=e.valueType(i.Inputs[0]);if err!=nil{return "",err}
	bodyID,err:=e.valueType(i.Inputs[1]);if err!=nil{return "",err}
	if !e.callableTypesSame(bodyID,owner.Signature){return "",irUnsupported(i.Span,"range callback result signature differs from owner")}
	iter,ok,err:=e.callableSignature(iterID);if err!=nil{return "",err}
	if !ok||iter.Variadic||len(iter.Params)!=1||len(iter.Results)!=0 {
		return "",irUnsupported(i.Span,"iterator does not have the checked range function signature")
	}
	body,ok,err:=e.callableSignature(bodyID);if err!=nil{return "",err}
	if !ok||body.Variadic||len(body.Params)>2||len(body.Results)!=1 {
		return "",irUnsupported(i.Span,"range body lacks checked yield signature")
	}
	target,ok,err:=e.callableSignature(iter.Params[0]);if err!=nil{return "",err}
	if !ok||target.Variadic||!e.callableTypeListsSame(body.Params,target.Params)||
		!e.callableTypeListsSame(body.Results,target.Results) {
		return "",irUnsupported(i.Span,"range body signature differs from iterator's yield parameter")
	}
	cont,err:=e.base(body.Results[0]);if err!=nil{return "",err}
	if cont.Kind!=IRTypeBasic||cont.Basic!=types.Bool {
		return "",irUnsupported(i.Span,"range body continuation result must be actual bool")
	}
	return "crate::go_callable::range_run("+e.value(i.Inputs[0])+".clone(), "+e.value(i.Inputs[1])+".clone());\n",nil
}

// Integrate this dispatch before the scalar fallback cases. Interface
// method references are handled by the shared dynamic receiver owner;
// their result has this same Func<A,R> type.
func(e irRustEmitter) callableInstruction(i IRInstr)(string,bool,error) {
	switch i.Op {
	case IRFuncRef,IRMakeClosure:
		x,err:=e.callableConstructor(i);return x,true,err
	case IRMethodRef:
		if i.Receiver==IRReceiverInterface||i.Receiver==IRReceiverConstraintInterface{return "",false,nil}
		x,err:=e.callableConstructor(i);return x,true,err
	case IRCall:
		if i.Callee==0{return "",false,nil}
		x,err:=e.callableIndirect(i);return x,true,err
	case IRRangeFuncCall:
		x,err:=e.callableRange(i);return x,true,err
	case IRIsNil:
		return e.callableIsNil(i)
 case IRConvert:
  return e.recursiveCallableConvert(i)
	case IRBinary:
		// All valid function comparisons are IRIsNil. Never give
		// the generic Rust comparison path a function value.
		for _,v:=range i.Inputs {
			t,err:=e.valueType(v);if err!=nil{return "",true,err}
			_,ok,err:=e.callableSignature(t);if err!=nil{return "",true,err}
			if ok{return "",true,irUnsupported(i.Span,"function comparison requires typed nil operation")}
		}
	}
	return "",false,nil
}
