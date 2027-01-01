package compiler

import (
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "testing"
)

// This is the receipt's defensive type-domain control, not a simulated
// successful source or native provider. Each copied type is removed or
// poisoned and restored without changing the canonical expected type.
func TestTypedIRReaderAtTypeReceiptCopiedNil(t *testing.T) {
    pkg:=types.NewPackage("example.test/readeratreceipt","readeratreceipt")
    named:=types.NewNamed(types.NewTypeName(token.NoPos,pkg,"Receiver",nil),types.NewStruct(nil,nil),nil)
    ptr:=types.NewPointer(named)
    slice:=types.NewSlice(types.Typ[types.Uint8])
    param:=types.NewVar(token.NoPos,pkg,"dst",slice)
    off:=types.NewVar(token.NoPos,pkg,"off",types.Typ[types.Int64])
    count:=types.NewVar(token.NoPos,pkg,"n",types.Typ[types.Int])
    err:=types.NewVar(token.NoPos,pkg,"err",types.Universe.Lookup("error").Type())
    sig:=types.NewSignatureType(nil,nil,nil,types.NewTuple(param,off),types.NewTuple(count,err),false)
    var nilNamed *types.Named
    var nilPointer *types.Pointer
    var nilBasic *types.Basic
    var nilSlice *types.Slice
    var nilSignature *types.Signature
    badParam:=types.NewVar(token.NoPos,pkg,"off",nilBasic)
    badSig:=types.NewSignatureType(nil,nil,nil,types.NewTuple(param,badParam),types.NewTuple(count,err),false)
    cases:=[]struct{name string;want,bad types.Type}{
        {"deleted",ptr,nil},{"nil-named",named,nilNamed},{"nil-pointer",ptr,nilPointer},
        {"nil-pointer-element",ptr,types.NewPointer(nilNamed)},
        {"nil-basic",types.Typ[types.Int64],nilBasic},{"nil-slice",slice,nilSlice},
        {"nil-slice-element",slice,types.NewSlice(nilBasic)},
        {"nil-signature",sig,nilSignature},{"nil-signature-member",sig,badSig},
    }
    for _,c:=range cases{
        t.Run(c.name,func(t *testing.T){
            actual:=c.want
            if !typedIRReaderAtIdentical(actual,c.want){t.Fatal("missing original exact type")}
            actual=c.bad
            if typedIRReaderAtIdentical(actual,c.want){t.Fatal("admitted copied missing type")}
            actual=c.want
            if !typedIRReaderAtIdentical(actual,c.want){t.Fatal("failed exact type restore")}
        })
    }
}

func TestTypedIRReaderAtActualDynamicSourceCopies(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
    p:=typedIRStringIndexTestProgram(t,`package main
import ("io"; "strings")
func main(){
    r:=strings.NewReader("abc")
    var at io.ReaderAt=r
    var other io.ReaderAt=strings.NewReader("z")
    dst:=[]byte{0,0}
    n,e:=at.ReadAt(dst,0)
    println(n,e==nil,other==nil,dst[0])
    bound:=r.ReadAt
    n,e=bound(dst,1)
    println(n,e==nil,dst[0])
}
`)
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||q.familyBindings==nil{t.Fatal("actual prepared ordinary ReaderAt source",e)}
    b:=q.familyBindings
    var f *IRFunction
    var ins IRInstr
    var method *types.Func
    count:=0
    for _,fn:=range p.Functions{for _,block:=range fn.Blocks{for _,i:=range block.Instrs{
        if i.Op!=IRCallInterface||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
        m,_:=p.Symbols[i.Symbol].Object.(*types.Func)
        if m==nil||m.Pkg()==nil||m.Pkg().Path()!="io"||m.Name()!="ReadAt"{continue}
        count++;f,ins,method=fn,i,m
    }}}
    if count!=1||method==nil{t.Fatal("different actual canonical ReadAt call census",count)}
    obj,_:=method.Pkg().Scope().Lookup("ReaderAt").(*types.TypeName)
    if obj==nil{t.Fatal("missing actual canonical ReaderAt")}
    named,_:=obj.Type().(*types.Named)
    sig:=typedIRSignatureWithoutReceiver(method.Type())
    call,e:=typedIRReaderAtDynamicPrecheck(q,b,f,ins,method,named,sig)
    if e!=nil||call==nil{t.Fatal("missing actual checked dynamic edge",e)}
    source:=p.SourcePackage(f.Package)
    selector,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    ident,_:=ast.Unparen(selector.X).(*ast.Ident)
    if source==nil||ident==nil{t.Fatal("actual local receiver missing")}
    refs:=b.Graph.refs[f.Instance]
    key:=ast.Unparen(call.Fun)
    original,ok:=refs[key]
    if !ok{t.Fatal("missing current actual graph ref")}
    check:=func()error{
        _,e:=typedIRReaderAtDynamicPrecheck(q,b,f,ins,method,named,sig)
        return e
    }
    restore:=func(refusal error){
        t.Helper()
        if _,e:=typedIRReaderAtDynamicPrecheck(q,b,f,ins,method,named,sig);e!=nil{t.Fatal("restored actual dynamic metadata refused",e)}
        if refusal==nil{t.Fatal("copied actual dynamic metadata admitted")}
    }
    var nilNamed *types.Named
    var nilSignature *types.Signature
    for _,mutate:=range []func(*typedIRCallableRef){
        func(r *typedIRCallableRef){r.ReceiverType=nilNamed},
        func(r *typedIRCallableRef){r.DeclaredReceiver=nilNamed},
        func(r *typedIRCallableRef){r.Signature=nilSignature},
        func(r *typedIRCallableRef){r.Signature=nil},
    }{
        copied:=original;mutate(&copied);refs[key]=copied
        refusal:=check();refs[key]=original;restore(refusal)
    }
    tv,ok:=source.Info.Types[ident]
    if !ok{t.Fatal("missing actual receiver type")}
    wrong:=tv;wrong.Type=nilNamed;source.Info.Types[ident]=wrong
    refusal:=check();source.Info.Types[ident]=tv;restore(refusal)
    delete(source.Info.Types,ident)
    refusal=check();source.Info.Types[ident]=tv;restore(refusal)
    v:=ins.Inputs[0]
    typ:=f.Values[v].Type
    priorType:=p.Types[typ]
    copiedType:=priorType;copiedType.Go=nilNamed;p.Types[typ]=copiedType
    refusal=check();p.Types[typ]=priorType;restore(refusal)
    var other IRSymbolID
    for id,o:=range source.Info.Defs{
        if id.Name=="other"&&o!=nil{other=b.locals[f.Instance][o]}
    }
    var place IRPlaceID
    var loadBlock IRBlockID
    loadIndex:=-1
    loads:=0
    for _,block:=range f.Blocks{for index,i:=range block.Instrs{
        if i.Op==IRLoad&&len(i.Results)==1&&i.Results[0]==v&&len(i.Places)==1{
            place=i.Places[0];loadBlock=block.ID;loadIndex=index;loads++
        }
    }}
    if loads!=1||loadBlock==0||loadIndex<0||place==0||other==0||f.Places[place].Symbol==other||p.Symbols[other].Type!=typ{t.Fatal("missing actual same-type alternative local")}
    priorPlace:=f.Places[place]
    copyPlace:=priorPlace;copyPlace.Symbol=other;f.Places[place]=copyPlace
    refusal=check();f.Places[place]=priorPlace;restore(refusal)
    // The actual lowering uses the call span for the sampled Load and
    // the receiver identifier span for the Place. Swapping either
    // independently must fail and restore the original proof.
    lexical:=p.SpanNode(ident)
    occurrence:=ins.Span
    priorLoad:=f.Blocks[loadBlock].Instrs[loadIndex]
    if lexical==occurrence||priorPlace.Span!=lexical||priorLoad.Span!=occurrence||f.Values[v].Span!=occurrence{
        t.Fatal("different actual lexical/occurrence receiver lowering")
    }
    wrongLoad:=priorLoad;wrongLoad.Span=lexical
    f.Blocks[loadBlock].Instrs[loadIndex]=wrongLoad
    refusal=check();f.Blocks[loadBlock].Instrs[loadIndex]=priorLoad;restore(refusal)
    wrongPlace:=priorPlace;wrongPlace.Span=occurrence
    f.Places[place]=wrongPlace
    refusal=check();f.Places[place]=priorPlace;restore(refusal)
    if e:=emitTypedIR(p,q);e!=nil{t.Fatal("restored actual ordinary ReadAt source emission",e)}
    if len(p.Compiler.files["src/go/main.rs"])==0||len(p.Compiler.files["src/go_native_string_reader.rs"])==0{t.Fatal("missing restored actual emitted counterparts")}
}
