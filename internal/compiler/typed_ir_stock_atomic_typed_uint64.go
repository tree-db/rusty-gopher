package compiler

import (
	"fmt"
	"go/types"
)

// The canonical typed stock Uint64 owner retains the checked Go record
// and shares the existing sequential unsigned scalar operation family.
// Its source and zero-size markers are already authenticated by the
// stock sync/atomic provider; no new native storage or concurrency.
type typedIRAtomicTypedUint64Owner struct {
	value *types.Named
	ptr *types.Pointer
	field *types.Var
}

func typedIRAtomicTypedUint64CheckedOwner(pkg *types.Package, int64Owner *typedIRAtomicInt64Owner) (*typedIRAtomicTypedUint64Owner,error) {
	if pkg==nil||int64Owner==nil{return nil,fmt.Errorf("typed sequential atomic: missing checked stock Uint64 owner prerequisites")}
	o,_:=pkg.Scope().Lookup("Uint64").(*types.TypeName)
	if o==nil||o.Pkg()!=pkg||o.IsAlias(){return nil,fmt.Errorf("typed sequential atomic: different stock Uint64 declaration")}
	n,ok:=o.Type().(*types.Named)
	if !ok||n.Obj()!=o||typedIRParamLen(n.TypeParams())!=0{return nil,fmt.Errorf("typed sequential atomic: different stock Uint64 nominal type")}
	record,ok:=n.Underlying().(*types.Struct)
	if !ok||record.NumFields()!=3{return nil,fmt.Errorf("typed sequential atomic: different stock Uint64 layout")}
	for j:=0;j<2;j++{
		marker:=record.Field(j)
		if int64Owner.markers[j]==nil||marker.Pkg()!=pkg||marker.Name()!="_"||marker.Embedded()||record.Tag(j)!=""||
			!types.Identical(types.Unalias(marker.Type()),int64Owner.markers[j]){
			return nil,fmt.Errorf("typed sequential atomic: different actual Uint64 marker field %d",j)
		}
	}
	field:=record.Field(2)
	if field.Pkg()!=pkg||field.Name()!="v"||field.Embedded()||record.Tag(2)!=""||
		!types.Identical(field.Type(),types.Typ[types.Uint64]){
		return nil,fmt.Errorf("typed sequential atomic: different actual Uint64 value field")
	}
	return &typedIRAtomicTypedUint64Owner{value:n,ptr:types.NewPointer(n),field:field},nil
}

func(o *typedIRAtomicTypedUint64Owner) ownsRecordType(t types.Type)bool{
	return o!=nil&&t!=nil&&types.Identical(types.Unalias(t),o.value)
}
func(o *typedIRAtomicTypedUint64Owner) methodCandidate(obj types.Object)bool{
	if o==nil{return false}
	fn,ok:=obj.(*types.Func)
	if !ok||fn==nil||fn.Pkg()!=o.value.Obj().Pkg(){return false}
	sig,ok:=fn.Type().(*types.Signature)
	return ok&&sig.Recv()!=nil&&types.Identical(sig.Recv().Type(),o.ptr)
}

type typedIRAtomicTypedUint64Plan struct{
	op typedIRAtomicUint64Op
	sig *types.Signature
}

// Same checked ordinary source-bound pointer sampling used by the
// existing Int64 and Bool method adapters; only the new canonical
// Uint64 nominal carrier and actual checked method family are admitted.
func(q *typedIRAtomicUint64Provider) checkTypedUint64Ref(f *IRFunction,i IRInstr)(*typedIRAtomicTypedUint64Plan,error){
	o:=q.typedUint64Owner
	fn,_:=q.symbol(i.Symbol).(*types.Func)
	if o==nil||!o.methodCandidate(fn)||fn.Origin()!=fn||fn.Pkg()!=q.stock||
		i.Op!=IRMethodRef||i.Instance==0||i.Callee!=0||i.Closure!=0||
		(i.Receiver!=IRReceiverPointer&&i.Receiver!=IRReceiverConstraint)||
		(i.Receiver==IRReceiverPointer&&i.DeclaringReceiver!=0)||i.Spread||i.Ellipsis||
		len(i.Places)!=0||len(i.Inputs)!=1||len(i.Results)!=1||
		i.Type==0||int(i.Type)>=len(q.program.Types){
		return nil,irUnsupported(i.Span,"typed sequential atomic: expected sampled canonical Uint64 pointer method")
	}
	sig,ok:=fn.Type().(*types.Signature)
	if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),o.ptr)||
		typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{
		return nil,irUnsupported(i.Span,"typed sequential atomic: different Uint64 method receiver")
	}
	sel:=types.NewMethodSet(o.ptr).Lookup(q.stock,fn.Name())
	if sel==nil||len(sel.Index())!=1||sel.Obj()!=fn{
		return nil,irUnsupported(i.Span,"typed sequential atomic: different actual Uint64 method identity")
	}
	plan:=&typedIRAtomicTypedUint64Plan{sig:typedIRSignatureWithoutReceiver(sig)}
	word:=types.Typ[types.Uint64]
	var params,results []types.Type
	switch fn.Name(){
	case "Load":plan.op=atomicUint64Load;results=[]types.Type{word}
	case "Store":plan.op=atomicUint64Store;params=[]types.Type{word}
	case "Add":plan.op=atomicUint64Add;params,results=[]types.Type{word},[]types.Type{word}
	case "Swap":plan.op=atomicUint64Swap;params,results=[]types.Type{word},[]types.Type{word}
	case "CompareAndSwap":plan.op=atomicUint64CAS;params,results=[]types.Type{word,word},[]types.Type{types.Typ[types.Bool]}
	default:return nil,irUnsupported(i.Span,"typed sequential atomic: unsupported Uint64 method %s",fn.Name())
	}
	if !irStdSignature(plan.sig,false,params,results)||
		!typedIRStockBoundSignatureMatches(q.program.Types[i.Type].Go,plan.sig)||
		(i.Receiver==IRReceiverPointer&&!q.valueMatches(f,i.Inputs[0],o.ptr)){
		return nil,irUnsupported(i.Span,"typed sequential atomic: different checked Uint64 callable types")
	}
	resultType,err:=irInterfaceValueType(q.program,f,i.Results[0])
	if err!=nil||!typedIRStockBoundSignatureMatches(resultType,plan.sig){
		return nil,irUnsupported(i.Span,"typed sequential atomic: different retained Uint64 callable type")
	}
	if err=q.checkPromotedSampledRef(f,i,fn,o.ptr,plan.sig);err!=nil{return nil,err}
	return plan,nil
}

// Reuse the existing actual sampled Ptr and field projection. The
// unsigned operations have the same value semantics as the existing
// receiverless family, but target the real typed stock record field.
func(q *typedIRAtomicUint64Provider) typedUint64Instruction(e irRustEmitter,i IRInstr)(string,bool,error){
	p,err:=q.checkTypedUint64Ref(e.fn,i)
	if err!=nil{return "",true,err}
	recv,capture,callReceiver,err:=q.atomicMethodReceiver(e,i)
	if err!=nil{return "",true,err}
	ptr,ok:=e.memoryShape(recv)
	if !ok||ptr.Kind!=IRTypePointer||ptr.Elem==0||int(ptr.Elem)>=len(e.p.Types)||
		!types.Identical(e.p.Types[ptr.Elem].Go,q.typedUint64Owner.value){
		return "",true,irUnsupported(i.Span,"typed sequential atomic: different actual Uint64 pointer record")
	}
	shape,ok:=e.memoryShape(ptr.Elem)
	if !ok||shape.Kind!=IRTypeStruct||len(shape.Fields)!=3||shape.Fields[2].Name!=q.typedUint64Owner.field.Name(){
		return "",true,irUnsupported(i.Span,"typed sequential atomic: different actual Uint64 field projection")
	}
	fieldType,err:=e.rustType(shape.Fields[2].Type)
	if err!=nil{return "",true,err}
	receiverType,err:=e.rustType(recv)
	if err!=nil{return "",true,err}
	if fieldType!="u64"||receiverType!="crate::go_memory::Ptr<crate::go_memory_types::"+e.memoryRecordName(ptr.Elem)+">"{
		return "",true,irUnsupported(i.Span,"typed sequential atomic: different ordinary Uint64 carrier")
	}
	field:=e.memoryFieldName(2,q.typedUint64Owner.field.Name())
	a,r,err:=e.interfaceMethodTypes(p.sig)
	if err!=nil{return "",true,err}
	body:=callReceiver+fmt.Sprintf("let slot = receiver.deref_place().field(2, |v| &v.%s, |v| &mut v.%s); ",field,field)
	switch p.op{
	case atomicUint64Load:body+="slot.load()"
	case atomicUint64Store:body+="slot.store(arguments.0); ()"
	case atomicUint64Add:body+="let next = slot.load().wrapping_add(arguments.0); slot.store(next); next"
	case atomicUint64Swap:body+="let previous = slot.load(); slot.store(arguments.0); previous"
	case atomicUint64CAS:body+="let matched = slot.load() == arguments.0; if matched { slot.store(arguments.1); } matched"
	default:return "",true,irUnsupported(i.Span,"typed sequential atomic: missing prepared Uint64 method operation")
	}
	expr:=fmt.Sprintf("{ %scrate::go_callable::Func::<%s,%s>::new(move |arguments: %s| -> %s { %s }) }",capture,a,r,a,r,body)
	return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}
