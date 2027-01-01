package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strings"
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

func TestTypedIRReaderAtActualFieldSourceCopies(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
    p:=typedIRStringIndexTestProgram(t,`package main

import "io"

type localReader struct {
    b byte
    calls int
}

func (r *localReader) ReadAt(p []byte, off int64) (int,error) {
    r.calls++
    if len(p)==0 { return 0,nil }
    p[0]=byte(int64(r.b)+off)
    return 1,nil
}

type readerPair struct {
    first io.ReaderAt
    second io.ReaderAt
}

func (rr readerPair) invoke(other readerPair, p []byte, off int64) (int,error) {
    if other.second==nil { println("unexpected nil alternate") }
    return rr.first.ReadAt(p,off)
}

func main() {
    a:=&localReader{b:50}
    z:=&localReader{b:80}
    rr:=readerPair{first:a,second:z}
    other:=readerPair{first:z,second:a}
    p:=[]byte{9,9,9}
    n,e:=rr.invoke(other,p[1:2],3)
    println("field-read",n,e==nil,p[0],p[1],p[2],a.calls,z.calls)
    n,e=other.invoke(rr,p[0:1],2)
    println("different-parent",n,e==nil,p[0],p[1],p[2],a.calls,z.calls)
}
`)
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||q.familyBindings==nil{t.Fatal("actual field-only ordinary ReaderAt source",e)}
    b:=q.familyBindings
    var f *IRFunction
    var i IRInstr
    var method *types.Func
    count:=0
    for _,fn:=range p.Functions{for _,block:=range fn.Blocks{for _,op:=range block.Instrs{
        if op.Op!=IRCallInterface||op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
        m,_:=p.Symbols[op.Symbol].Object.(*types.Func)
        if m==nil||m.Pkg()==nil||m.Pkg().Path()!="io"||m.Name()!="ReadAt"{continue}
        count++;f,i,method=fn,op,m
    }}}
    if count!=1||method==nil{t.Fatal("different actual canonical field ReadAt census",count)}
    obj,_:=method.Pkg().Scope().Lookup("ReaderAt").(*types.TypeName)
    if obj==nil{t.Fatal("missing actual canonical ReaderAt")}
    named,_:=obj.Type().(*types.Named)
    sig:=typedIRSignatureWithoutReceiver(method.Type())
    check:=func()(*ast.CallExpr,error){return typedIRReaderAtDynamicPrecheck(q,b,f,i,method,named,sig)}
    call,e:=check()
    if e!=nil||call==nil{t.Fatal("actual field-only canonical receiver",e)}
    source:=p.SourcePackage(f.Package)
    sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if source==nil||sel==nil{t.Fatal("missing actual field call source")}
    field,_:=ast.Unparen(sel.X).(*ast.SelectorExpr)
    if field==nil{t.Fatal("missing actual lexical field receiver")}
    base,_:=ast.Unparen(field.X).(*ast.Ident)
    priorSel:=source.Info.Selections[field]
    if base==nil||priorSel==nil||len(priorSel.Index())!=1||priorSel.Index()[0]!=0{t.Fatal("missing actual first field source")}
    var other *ast.SelectorExpr
    for _,astFile:=range source.Files{ast.Inspect(astFile,func(n ast.Node)bool{
        candidate,ok:=n.(*ast.SelectorExpr)
        if !ok||candidate.Sel.Name!="second"{return true}
        id,_:=ast.Unparen(candidate.X).(*ast.Ident)
        if id!=nil&&id.Name=="other"{other=candidate}
        return true
    })}
    if other==nil{t.Fatal("missing actual alternative checked field")}
    otherSel:=source.Info.Selections[other]
    otherBase,_:=ast.Unparen(other.X).(*ast.Ident)
    if otherSel==nil||otherBase==nil||len(otherSel.Index())!=1||otherSel.Index()[0]!=1||
        !typedIRReaderAtIdentical(otherSel.Recv(),priorSel.Recv())||
        !typedIRReaderAtIdentical(otherSel.Type(),priorSel.Type()){t.Fatal("different actual alternative field type")}
    restore:=func(refusal error){
        t.Helper()
        if _,e:=check();e!=nil{t.Fatal("restored actual field receiver refused",e)}
        if refusal==nil{t.Fatal("copied actual field receiver admitted")}
    }
    source.Info.Selections[field]=otherSel
    _,e=check();source.Info.Selections[field]=priorSel;restore(e)
    priorUse:=source.Info.Uses[field.Sel]
    source.Info.Uses[field.Sel]=source.Info.Uses[other.Sel]
    _,e=check();source.Info.Uses[field.Sel]=priorUse;restore(e)
    priorBase:=source.Info.Uses[base]
    source.Info.Uses[base]=source.Info.Uses[otherBase]
    _,e=check();source.Info.Uses[base]=priorBase;restore(e)
    tv,ok:=source.Info.Types[field]
    if !ok{t.Fatal("missing checked field type")}
    delete(source.Info.Types,field)
    _,e=check();source.Info.Types[field]=tv;restore(e)
    var nilNamed *types.Named
    copiedTV:=tv;copiedTV.Type=nilNamed;source.Info.Types[field]=copiedTV
    _,e=check();source.Info.Types[field]=tv;restore(e)
    value:=i.Inputs[0]
    var loadBlock IRBlockID
    loadIndex:=-1
    var pid IRPlaceID
    for _,block:=range f.Blocks{for k,op:=range block.Instrs{
        if op.Op==IRLoad&&len(op.Results)==1&&op.Results[0]==value&&len(op.Places)==1{
            if pid!=0{t.Fatal("duplicate actual receiver load")}
            pid,loadBlock,loadIndex=op.Places[0],block.ID,k
        }
    }}
    if pid==0||loadBlock==0||loadIndex<0||int(pid)>=len(f.Places){t.Fatal("missing actual field receiver load")}
    original:=f.Places[pid]
    if original.Kind!=IRPlaceField||len(original.Field)!=1||original.Field[0]!=0||original.Parent==0||int(original.Parent)>=len(f.Places){
        t.Fatal("missing actual field place/parent")
    }
    parent:=f.Places[original.Parent]
    otherObject,_:=source.Info.Uses[otherBase].(*types.Var)
    if otherObject==nil{t.Fatal("missing actual alternative base")}
    otherSlot:=b.locals[f.Instance][otherObject]
    if otherSlot==0||int(otherSlot)>=len(p.Symbols)||otherSlot==parent.Symbol||
        p.Symbols[otherSlot].Type!=parent.Type||parent.Symbol!=f.Receiver{t.Fatal("different receiver/alternate physical slots")}
    copyPlace:=original;copyPlace.Field=[]int{1};f.Places[pid]=copyPlace
    _,e=check();f.Places[pid]=original;restore(e)
    copyParent:=parent;copyParent.Symbol=otherSlot;f.Places[original.Parent]=copyParent
    _,e=check();f.Places[original.Parent]=parent;restore(e)
    copyPlace=original;copyPlace.Span=i.Span;f.Places[pid]=copyPlace
    _,e=check();f.Places[pid]=original;restore(e)
    copyParent=parent;copyParent.Span=original.Span;f.Places[original.Parent]=copyParent
    _,e=check();f.Places[original.Parent]=parent;restore(e)
    priorLoad:=f.Blocks[loadBlock].Instrs[loadIndex]
    copyLoad:=priorLoad;copyLoad.Span=original.Span;f.Blocks[loadBlock].Instrs[loadIndex]=copyLoad
    _,e=check();f.Blocks[loadBlock].Instrs[loadIndex]=priorLoad;restore(e)
}

func TestTypedIRReaderAtPriorOwnedLegacyDispatchForms(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
    p:=typedIRStringIndexTestProgram(t,`package main

import "io"

type localReader struct {
    b byte
    calls int
}

func (r *localReader) ReadAt(p []byte, off int64) (int,error) {
    r.calls++
    if off<0 { return 0,io.EOF }
    if len(p)==0 { return 0,nil }
    p[0]=byte(int64(r.b)+off)
    return 1,nil
}

type port interface { io.ReaderAt }

func args(p []byte, off int64) ([]byte,int64) { return p,off }

func main() {
    r:=&localReader{b:70}
    var at io.ReaderAt=r
    p:=[]byte{9,9,9,9}
    // An independently checked canonical io.EOF load owns this import
    // before the new ReaderAt-only admission is considered.
    _,e:=at.ReadAt(p[0:1],-1)
    println("prior-eof",e==io.EOF,r.calls,p[0])
    at.ReadAt(p[0:1],1)
    println("discard",p[0],r.calls)
    n,e:=at.ReadAt(args(p[1:2],2))
    println("tuple",n,e==nil,p[1],r.calls)
    var embedded port=r
    n,e=embedded.ReadAt(p[2:3],3)
    println("embedded",n,e==nil,p[2],r.calls)
    captured:=func(dst []byte,off int64)(int,error){return at.ReadAt(dst,off)}
    n,e=captured(p[3:4],4)
    println("capture",n,e==nil,p[3],r.calls)
    bound:=at.ReadAt
    n,e=bound(p[0:1],5)
    println("method-value",n,e==nil,p[0],r.calls)
    methodExpr:=io.ReaderAt.ReadAt
    n,e=methodExpr(at,p[1:2],6)
    println("method-expression",n,e==nil,p[1],r.calls)
}
`)
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||q.familyBindings==nil||stock.ioStartup==nil{
        t.Fatal("preexisting independently authorized io.ReaderAt dispatcher",e)
    }
    var calls,discarded,refs int
    for _,fn:=range p.Functions{for _,block:=range fn.Blocks{for _,op:=range block.Instrs{
        if op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
        m,_:=p.Symbols[op.Symbol].Object.(*types.Func)
        if m==nil||m.Pkg()==nil||m.Pkg().Path()!="io"||m.Name()!="ReadAt"{continue}
        switch op.Op{
        case IRCallInterface:
            calls++
            if len(op.Results)==0{discarded++}
        case IRMethodRef:refs++
        }
    }}}
    if calls!=5||discarded!=1||refs!=2{t.Fatal("actual prior-owned dispatch form census",calls,discarded,refs)}
}

// The newly authenticated ordinary import receipt must not depend on an
// unrelated method's finite stock type domain, nor require a physical output
// for an actual standalone discarded dynamic call. The strict result-edge
// caller remains unchanged and refuses the zero-result invocation.
func TestTypedIRReaderAtDiscardAndUnrelatedMethodReceipt(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
    p:=typedIRStringIndexTestProgram(t,`package main

import "io"

type positional struct{ calls int }
func (r *positional) ReadAt(p []byte,off int64)(int,error) {
    r.calls++
    if len(p)==0{return 0,nil}
    p[0]=byte(off)
    return 1,nil
}

type unrelated interface{ ReadAt(struct{ X int }) int }
type different struct{}
func (*different) ReadAt(x struct{ X int })int{return x.X+1}

func main(){
    r:=&positional{}
    var at io.ReaderAt=r
    p:=[]byte{9,9,9}
    at.ReadAt(p[0:1],31)
    n,e:=at.ReadAt(p[1:2],42)
    var other unrelated=&different{}
    v:=other.ReadAt(struct{ X int }{X:5})
    println("discard-and-read",p[0],p[1],p[2],n,e==nil,r.calls,v)
}
`)
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||q.familyBindings==nil||stock.ioStartup==nil{
        t.Fatal("actual ordinary unowned io.ReadAt discard and unrelated method",e)
    }
    var discard,consumed IRInstr
    var f *IRFunction
    var method *types.Func
    direct,other:=0,0
    for _,fn:=range p.Functions{for _,block:=range fn.Blocks{for _,i:=range block.Instrs{
        if i.Op!=IRCallInterface||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
        m,_:=p.Symbols[i.Symbol].Object.(*types.Func)
        if m==nil||m.Pkg()==nil||m.Name()!="ReadAt"{continue}
        if m.Pkg().Path()!="io"{other++;continue}
        direct++;f=fn;method=m
        if len(i.Results)==0{discard=i}else if len(i.Results)==2{consumed=i}
    }}}
    if direct!=2||other!=1||f==nil||method==nil||discard.Symbol==0||consumed.Symbol==0{t.Fatal("different actual ReadAt call roster",direct,other)}
    obj,_:=method.Pkg().Scope().Lookup("ReaderAt").(*types.TypeName)
    if obj==nil{t.Fatal("missing actual canonical ReaderAt")}
    named,_:=obj.Type().(*types.Named)
    sig:=typedIRSignatureWithoutReceiver(method.Type())
    key:=typedIRReaderAtDemandedKey(q,discard,method,sig)
    if key==0||typedIRReaderAtDemandedKey(q,consumed,method,sig)!=key{t.Fatal("different canonical demanded key")}
    unrelated:=0
    for _,m:=range q.methods{
        if m.IDName==types.Id(method.Pkg(),method.Name())&&m.SignatureID!=discard.Type{
            if m.ID==key||typedIRReaderAtTypeOK(m.Signature,0){t.Fatal("different unrelated signature control")}
            unrelated++
        }
    }
    if unrelated!=1{t.Fatal("missing same-spelling different-signature control",unrelated)}
    if proof,e:=typedIRCheckedDynamicFamilyCall(q,f,discard);e==nil||proof!=nil{t.Fatal("strict result-family caller accepted discarded result")}
    if proof,e:=typedIRCheckedDynamicFamilyInvocation(q,f,discard,key,true);e!=nil||proof==nil||proof.method!=key{t.Fatal("actual canonical discarded call proof",e)}
    // Copied omission from an expression that consumes the result is
    // not the actual standalone statement. Restore/verify prior row.
    missing:=consumed;missing.Results=nil
    if got,e:=typedIRReaderAtDynamicPrecheck(q,q.familyBindings,f,missing,method,named,sig);e==nil||got!=nil{t.Fatal("copied result omission admitted")}
    if got,e:=typedIRReaderAtDynamicPrecheck(q,q.familyBindings,f,consumed,method,named,sig);e!=nil||got==nil{t.Fatal("restored actual consumed call refused",e)}
    for j:=range q.methods{if q.methods[j].ID==key{
        prior:=q.methods[j]
        copied:=prior;copied.SignatureID=0;q.methods[j]=copied
        bad:=typedIRReaderAtDemandedKey(q,discard,method,sig)
        q.methods[j]=prior
        if bad!=0||typedIRReaderAtDemandedKey(q,discard,method,sig)!=key{t.Fatal("copied canonical key escaped proof or restoration")}
    }}
    if e:=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary restored source emission",e)}
    if len(p.Compiler.files["src/go/main.rs"])==0{t.Fatal("missing emitted ordinary counterpart")}
}

// The original TreeDB method's independent io.EOF ownership can bypass
// the new importer-only proof. Exercise that proof directly on the same
// unmodified source and actual field receiver without changing admission.
func TestTypedIRReaderAtOriginalTreeDBFieldReceipt(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
    typedIRMathPureTestProfile(t)
    fixture:=filepath.Join("..","..","testdata","typed_ir","treedb_original_remote_readerat")
    dir:=t.TempDir()
    if e:=os.Mkdir(filepath.Join(dir,"readonly"),0700);e!=nil{t.Fatal(e)}
    for _,name:=range []string{"go.mod","main.go","readonly/vlog.go","readonly/qualification_readerat.go"}{
        data,e:=os.ReadFile(filepath.Join(fixture,name))
        if e!=nil{t.Fatal(e)}
        if e=os.WriteFile(filepath.Join(dir,name),data,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(dir,".","omit")
    if e!=nil||p==nil{t.Fatal("actual unchanged original TreeDB source",e)}
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||stock.ioStartup==nil||q.familyBindings==nil{t.Fatal("actual independently owned original io startup",e)}
    var f *IRFunction
    var ins IRInstr
    var method *types.Func
    count:=0
    for _,fn:=range p.Functions{for _,block:=range fn.Blocks{for _,op:=range block.Instrs{
        if op.Op!=IRCallInterface||op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
        m,_:=p.Symbols[op.Symbol].Object.(*types.Func)
        if m==nil||m.Pkg()==nil||m.Pkg().Path()!="io"||m.Name()!="ReadAt"{continue}
        count++;f,ins,method=fn,op,m
    }}}
    if count!=1||f==nil||method==nil{t.Fatal("different actual original ReaderAt occurrence census",count)}
    obj,_:=method.Pkg().Scope().Lookup("ReaderAt").(*types.TypeName)
    if obj==nil{t.Fatal("missing actual canonical ReaderAt")}
    named,_:=obj.Type().(*types.Named)
    sig:=typedIRSignatureWithoutReceiver(method.Type())
    check:=func()(*ast.CallExpr,error){return typedIRReaderAtDynamicPrecheck(q,q.familyBindings,f,ins,method,named,sig)}
    call,e:=check()
    if e!=nil||call==nil{t.Fatal("actual unchanged original field receiver proof",e)}
    sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if sel==nil{t.Fatal("missing original method selector")}
    field,_:=ast.Unparen(sel.X).(*ast.SelectorExpr)
    if field==nil||field.Sel.Name!="r"{t.Fatal("missing original rr.r receiver")}
    base,_:=ast.Unparen(field.X).(*ast.Ident)
    if base==nil||base.Name!="rr"{t.Fatal("missing original receiver identifier")}
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Info==nil{t.Fatal("missing actual original checked package")}
    selection:=source.Info.Selections[field]
    if selection==nil||len(selection.Index())!=1||selection.Index()[0]!=0{t.Fatal("missing original field ordinal")}
    value:=ins.Inputs[0]
    var pid IRPlaceID
    for _,block:=range f.Blocks{for _,op:=range block.Instrs{
        if op.Op==IRLoad&&len(op.Results)==1&&op.Results[0]==value&&len(op.Places)==1{
            if pid!=0{t.Fatal("duplicate actual original receiver load")}
            pid=op.Places[0]
        }
    }}
    if pid==0||int(pid)>=len(f.Places){t.Fatal("missing original field load")}
    prior:=f.Places[pid]
    if prior.Kind!=IRPlaceField||len(prior.Field)!=1||prior.Field[0]!=0{t.Fatal("missing original field place")}
    copied:=prior;copied.Field=[]int{1};f.Places[pid]=copied
    bad,refusal:=check();f.Places[pid]=prior
    restored,restoreErr:=check()
    if bad!=nil||refusal==nil||restored!=call||restoreErr!=nil{t.Fatal("original field copy/refusal/restore",refusal,restoreErr)}
}

func TestTypedIRReaderAtPackageWitnessOrder(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
    const prefix=`package main
import "io"
type port interface{ io.ReaderAt }
type reader struct{}
func (*reader) ReadAt(p []byte,off int64)(int,error){
    if len(p)==0{return 0,nil}
    p[0]=byte(off);return 1,nil
}
func main(){
    r:=&reader{}
    var embedded port=r
    p:=[]byte{9,9}
    n,e:=embedded.ReadAt(p[0:1],23)
    println(n,e==nil,p[0])
`
    for _,tc:=range []struct{name,suffix string;want bool}{
        {"only-weak","}",false},
        {"weak-then-canonical",`var direct io.ReaderAt=r
n,e=direct.ReadAt(p[1:2],31)
println(n,e==nil,p[1])
}`,true},
    }{t.Run(tc.name,func(t *testing.T){
        p:=typedIRStringIndexTestProgram(t,prefix+tc.suffix)
        q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
        if !tc.want {
            if e==nil{t.Fatal("unowned embedded call acquired io ownership")}
            if !strings.Contains(e.Error(),"unproved current ordinary io.ReaderAt dynamic source edge"){t.Fatal("unexpected first refusal",e)}
            return
        }
        if e!=nil||q==nil||stock==nil||stock.ioStartup==nil{t.Fatal("independent canonical witness after embedded call",e)}
        if e=emitTypedIR(p,q);e!=nil{t.Fatal("shared dispatcher after actual witness",e)}
    })}
    t.Run("other-package-weak-only",func(t *testing.T){
        dir:=t.TempDir()
        if e:=os.Mkdir(filepath.Join(dir,"weak"),0700);e!=nil{t.Fatal(e)}
        files:=map[string]string{
            "go.mod":"module example.test/readeratorder\n\ngo 1.26.3\n",
            "weak/weak.go":`package weak
import "io"
type port interface{io.ReaderAt}
type reader struct{}
func (*reader) ReadAt(p []byte,off int64)(int,error){
    if len(p)==0{return 0,nil};p[0]=byte(off);return 1,nil
}
func Run(){
    r:=&reader{}
    var embedded port=r
    p:=[]byte{9}
    n,e:=embedded.ReadAt(p,23)
    println(n,e==nil,p[0])
}
`,
            "main.go":`package main
import ("io";"example.test/readeratorder/weak")
type reader struct{}
func (*reader) ReadAt(p []byte,off int64)(int,error){
    if len(p)==0{return 0,nil};p[0]=byte(off);return 1,nil
}
func main(){
    r:=&reader{}
    var direct io.ReaderAt=r
    p:=[]byte{9}
    n,e:=direct.ReadAt(p,31)
    println(n,e==nil,p[0])
    weak.Run()
}
`,
        }
        for path,raw:=range files{if e:=os.WriteFile(filepath.Join(dir,path),[]byte(raw),0600);e!=nil{t.Fatal(e)}}
        p,e:=loadTypedIR(dir,".","omit")
        if e!=nil||p==nil{t.Fatal("actual two-importer source failed before proof",e)}
        _,_,e=typedIRErrorsJoinPrepareOrdinary(p)
        if e==nil||!strings.Contains(e.Error(),"unproved current ordinary io.ReaderAt dynamic source edge"){
            t.Fatal("canonical main witness incorrectly owns a different importing package, or unexpected first refusal",e)
        }
    })
}

func TestTypedIRReaderAtTupleOnlyImporterWitness(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
    p:=typedIRStringIndexTestProgram(t,`package main
import "io"
type reader struct{}
func (*reader) ReadAt(p []byte,off int64)(int,error){
    if len(p)==0{return 0,nil};p[0]=byte(off);return 1,nil
}
func args(p []byte,off int64)([]byte,int64){return p,off}
func main(){
    var at io.ReaderAt=&reader{}
    p:=[]byte{9}
    n,e:=at.ReadAt(args(p,31))
    println(n,e==nil,p[0])
}
`)
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||stock.ioStartup==nil||stock.readerAtPending!=nil{t.Fatal("actual tuple-only importer witness",e)}
    var f *IRFunction;var i IRInstr;var method *types.Func
    count:=0
    for _,fn:=range p.Functions{for _,block:=range fn.Blocks{for _,op:=range block.Instrs{
        if op.Op!=IRCallInterface||op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
        m,_:=p.Symbols[op.Symbol].Object.(*types.Func)
        if m==nil||m.Pkg()==nil||m.Pkg().Path()!="io"||m.Name()!="ReadAt"{continue}
        f,i,method=fn,op,m;count++
    }}}
    if count!=1||method==nil{t.Fatal("missing actual sole tuple ReadAt",count)}
    obj,_:=method.Pkg().Scope().Lookup("ReaderAt").(*types.TypeName)
    if obj==nil{t.Fatal("missing actual canonical tuple ReaderAt")}
    named,_:=obj.Type().(*types.Named)
    sig:=typedIRSignatureWithoutReceiver(method.Type())
    call,e:=typedIRReaderAtDynamicPrecheck(q,q.familyBindings,f,i,method,named,sig)
    if e!=nil||call==nil||len(call.Args)!=1{t.Fatal("different actual checked tuple occurrence",e)}
    for j:=range f.Blocks{for k,op:=range f.Blocks[j].Instrs{
        if op.Op!=IRCall||len(op.Results)!=2||op.Results[0]!=i.Inputs[1]||op.Results[1]!=i.Inputs[2]{continue}
        copied:=op;copied.Results=[]IRValueID{op.Results[1],op.Results[0]};f.Blocks[j].Instrs[k]=copied
        bad,refusal:=typedIRReaderAtDynamicPrecheck(q,q.familyBindings,f,i,method,named,sig)
        f.Blocks[j].Instrs[k]=op
        restored,restoreErr:=typedIRReaderAtDynamicPrecheck(q,q.familyBindings,f,i,method,named,sig)
        if bad!=nil||refusal==nil||restored!=call||restoreErr!=nil{t.Fatal("actual tuple producer order copy/refusal/restore",refusal,restoreErr)}
        if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual tuple-only ordinary source emission",e)}
        return
    }}
    t.Fatal("missing actual direct ordered tuple producer")
}

func TestTypedIRReaderAtDeferredWitnessGraphGrowth(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
    p:=typedIRStringIndexTestProgram(t,`package main
import ("io";"errors")
type reader struct{}
func (*reader) ReadAt(p []byte,off int64)(int,error){
    if len(p)==0{return 0,nil};p[0]=byte(off);return 1,nil
}
type embedded interface{io.ReaderAt}
type localCause struct{ inner error }
func (e localCause) Error() string { return "local" }
func (e localCause) Unwrap() error {
    var at io.ReaderAt=&reader{}
    p:=[]byte{9}
    n,err:=at.ReadAt(p,31)
    if n!=1||err!=nil||p[0]!=31{return nil}
    return e.inner
}
func main(){
    var at embedded=&reader{}
    p:=[]byte{9}
    n,e:=at.ReadAt(p,23)
    println(n,e==nil,p[0])
    cause:=errors.New("root")
    var wrapped error=localCause{inner:cause}
    println(errors.Unwrap(wrapped)==cause)
}
`)
    var first *typedIRInterfacePlanner
    var pending *typedIRReaderAtUnprovedImport
    pendingSeen:=0
    q,stock,e:=typedIRErrorsJoinPrepareOrdinaryObserved(p,func(q *typedIRInterfacePlanner,s *preparedTypedIRStock)error{
        if s.readerAtPending!=nil{
            first=q;pending=s.readerAtPending;pendingSeen++
            if s.requireReaderAtConverged(p,q)==nil{return fmt.Errorf("actual provisional transaction acquired final authority")}
        }
        return nil
    })
    if e!=nil||q==nil||stock==nil||pendingSeen==0||first==nil||pending==nil||first==q||stock.readerAtPending!=nil||stock.ioStartup==nil{
        t.Fatal("canonical ReaderAt witness must first arrive through actual graph growth",pendingSeen,e)
    }
    // The common emitter must refuse a stale provisional receipt even
    // when the ordinary final transaction and its real witness are bound.
    stock.readerAtPending=pending
    err:=emitTypedIR(p,q)
    stock.readerAtPending=nil
    if err==nil||!strings.Contains(err.Error(),"unproved")||len(p.Compiler.files)!=0||p.readableModulePlan!=nil{
        t.Fatal("copied unresolved final import receipt reached emission",err)
    }
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual converged source emission",e)}
}

func TestTypedIRImportOnlyReaderAtPendingMustBeInactive(t *testing.T){
    p:=&IRProgram{}
    q:=&typedIRInterfacePlanner{program:p}
    s:=&preparedTypedIRStock{program:p,owner:q}
    q.stock=s
    inactive:=func(){
        t.Helper()
        rows,err:=typedIRImportOnlyKnownProviders(p,q)
        if err!=nil||len(rows)!=2||rows[0].role!="interface"||rows[0].owner!=q||
            rows[1].role!="stock"||rows[1].owner!=s{
            t.Fatalf("different fixed capsule inactive ReaderAt pending census: %v %v",rows,err)
        }
    }
    inactive()
    for _,pending:=range []*typedIRReaderAtUnprovedImport{{},{refusal:fmt.Errorf("copied unresolved ordinary import")}}{
        s.readerAtPending=pending
        if rows,err:=typedIRImportOnlyKnownProviders(p,q);err==nil||rows!=nil||
            !strings.Contains(err.Error(),"provisional ReaderAt import witness is outside dependency capsule scope"){
            t.Fatalf("ordinary pending ReaderAt witness entered fixed capsule: %v %v",rows,err)
        }
        s.readerAtPending=nil
        inactive()
    }
}
