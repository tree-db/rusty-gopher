package compiler

import (
    "strings"
    "testing"
)

const typedIRPlainByteHeaderCensusSource = `package main
type namedBytes []byte
type namedByte byte
type marker int
func private(data,other []byte) []byte {
    data=data[1:]
    p:=&other
    *p=data
    return data
}
func addressed(data []byte) []byte { p:=&data; return *p }
func captured(data []byte) []byte { f:=func(){data=nil}; f(); return data }
func named(data namedBytes) namedBytes { return data }
func namedElement(data []namedByte) []namedByte { return data }
func generic[T any](data []T) []T { return data }
func (marker) method(data []byte) []byte { return data }
func main(){
    println(len(private([]byte{1,2},[]byte{3})),len(addressed([]byte{4})),len(captured([]byte{5})))
    println(len(named(namedBytes{6})),len(namedElement([]namedByte{7})),len(generic[byte]([]byte{8})))
    println(len(marker(0).method([]byte{9})))
}
`

func TestTypedIRPlainByteHeaderActualSourceCensus(t *testing.T){
    p:=typedIRStringIndexTestProgram(t,typedIRPlainByteHeaderCensusSource)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil{t.Fatal("actual ordinary checked source",err)}
    e:=irRustEmitter{p:p,interfaces:q}
    e.plainScalarEnabled=typedIRPlainScalarCommand(e)
    if !e.plainScalarEnabled{t.Fatal("missing exact ordinary serial command")}
    frames:=map[string]*IRFunction{}
    for _,f:=range p.Functions{
        if f!=nil&&f.Decl!=nil&&f.Closure==0{
            name:=f.Decl.Name.Name
            if frames[name]!=nil{t.Fatal("duplicate actual authored frame",name)}
            frames[name]=f
        }
    }
    f:=frames["private"]
    if f==nil||len(f.Params)!=2{t.Fatal("missing actual two header formals")}
    data,other:=f.Params[0],f.Params[1]
    e.fn=f
    plan:=prepareTypedIRPlainByteHeaderSlots(e)
    if !plan.owns(p,f,data)||plan.owns(p,f,other){t.Fatal("private sampled descriptor or addressed second formal classified wrongly")}
    for _,name:=range []string{"addressed","captured","named","namedElement","generic","method"}{
        e.fn=frames[name]
        if e.fn==nil||len(e.fn.Params)!=1{t.Fatal("missing actual negative frame",name)}
        if prepareTypedIRPlainByteHeaderSlots(e)!=nil{t.Fatal("unproved source formal acquired private carrier",name)}
    }
    e.fn=f
    if p.pureSDKDiagnostic!=nil{t.Fatal("unexpected SDK marker")}
    p.pureSDKDiagnostic=&typedIRPureSDKDiagnosticSource{}
    if prepareTypedIRPlainByteHeaderSlots(e)!=nil{p.pureSDKDiagnostic=nil;t.Fatal("selected SDK owner acquired header fast path")}
    p.pureSDKDiagnostic=nil
    if !prepareTypedIRPlainByteHeaderSlots(e).owns(p,f,data){t.Fatal("restored actual private header")}
    p.constantEarlyReturnExplicitAppend=true
    if prepareTypedIRPlainByteHeaderSlots(e)!=nil{p.constantEarlyReturnExplicitAppend=false;t.Fatal("explicit append profile acquired header fast path")}
    p.constantEarlyReturnExplicitAppend=false

    // Three copied same-type discriminators, all checked by the
    // generic verifier. A location-use plan must not trust type
    // equivalence or an earlier issuance after a source retarget.
    var loadPlace IRPlaceID
    var address,store *IRInstr
    for bi:=range f.Blocks{
        for ri:=range f.Blocks[bi].Instrs{
            i:=&f.Blocks[bi].Instrs[ri]
            if len(i.Places)!=1||i.Places[0]==0{continue}
            x:=f.Places[i.Places[0]]
            if x.Kind!=IRPlaceSymbol{continue}
            if i.Op==IRLoad&&x.Symbol==data{loadPlace=x.ID}
            if i.Op==IRAddress&&x.Symbol==other{address=i}
            if i.Op==IRStore&&x.Symbol==data{store=i}
        }
    }
    if loadPlace==0||address==nil||store==nil{t.Fatal("missing actual source/discriminator rows")}
    place:=&f.Places[loadPlace]
    old:=place.Symbol
    place.Symbol=other
    if err=verifyTypedIR(p);err!=nil{place.Symbol=old;t.Fatal("same-type copied place must be generic-verifier-valid",err)}
    if prepareTypedIRPlainByteHeaderSlots(e).owns(p,f,data){place.Symbol=old;t.Fatal("missing authentic source load accepted")}
    place.Symbol=old
    oldPlaces:=address.Places
    address.Places=[]IRPlaceID{loadPlace}
    if err=verifyTypedIR(p);err!=nil{address.Places=oldPlaces;t.Fatal("same-type copied header address must remain generic-verifier-valid",err)}
    if prepareTypedIRPlainByteHeaderSlots(e).owns(p,f,data){address.Places=oldPlaces;t.Fatal("foreign storage address accepted")}
    address.Places=oldPlaces
    oldSpan:=store.Span
    store.Span=place.Span
    if err=verifyTypedIR(p);err!=nil{store.Span=oldSpan;t.Fatal("same-type copied Store span must remain generic-verifier-valid",err)}
    if prepareTypedIRPlainByteHeaderSlots(e).owns(p,f,data){store.Span=oldSpan;t.Fatal("unjoined sampled assignment site accepted")}
    store.Span=oldSpan
    if verifyTypedIR(p)!=nil||!prepareTypedIRPlainByteHeaderSlots(e).owns(p,f,data){t.Fatal("restored exact actual normal source")}
}

func TestTypedIRPlainByteHeaderNoRuntimeChange(t *testing.T){
    p:=typedIRStringIndexTestProgram(t,`package main
func id(data []byte) []byte { return data }
func main(){println(len(id([]byte{1,2,3})))}
`)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil{t.Fatal("actual ordinary checked no-index source",err)}
    e:=irRustEmitter{p:p,interfaces:q}
    e.plainScalarEnabled=typedIRPlainScalarCommand(e)
    var f *IRFunction
    for _,x:=range p.Functions{if x.Decl!=nil&&x.Decl.Name.Name=="id"{f=x}}
    if f==nil||len(f.Params)!=1{t.Fatal("missing actual checked formal")}
    e.fn=f
    if !prepareTypedIRPlainByteHeaderSlots(e).owns(p,f,f.Params[0]){t.Fatal("missing private byte descriptor")}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary product emitter",err)}
    name:=e.local(f.Params[0])
    body:=string(p.Compiler.files["src/go/main.rs"])
    if !strings.Contains(body,"mut "+name+": crate::go_memory::Slice<u8>")||
        strings.Contains(body,"let mut "+name+" = crate::go_memory::Place::new("+name+");")||
        !strings.Contains(body,name+".clone()"){t.Fatal("different native header carrier or value copy")}
    if string(p.Compiler.files["src/go_memory.rs"])!=genericMemoryRuntime{t.Fatal("header optimization changed independent no-demand runtime bytes")}
}

const typedIRPlainByteHeaderAliasSource = `package main
func view(data []byte,n int)([]byte,[]byte,*byte){
    old:=data
    data=data[n:]
    var elem *byte
    if len(data)>0{
        elem=&data[0]
        data[0]++
    }
    return old,data,elem
}
func addressed(data,replacement []byte) []byte {
    p:=&data
    *p=replacement
    return data
}
func main(){
    a:=[6]byte{10,20,30,40,50,60}
    old,v,p:=view(a[1:5],2)
    println(len(old),cap(old),len(v),cap(v),a[3],*p)
    a[3]=90
    println(v[0],*p)
    *p=7
    println(old[2],a[3],v[0],&a[3]==p)
    var nilb []byte
    old,v,p=view(nilb,0)
    println(old==nil,v==nil,p==nil,len(v),cap(v))
    empty:=[]byte{}
    old,v,p=view(empty,0)
    println(old==nil,v==nil,p==nil,len(v),cap(v))
    first:=[]byte{12}
    replacement:=[]byte{66}
    got:=addressed(first,replacement)
    println(got[0],first[0])
}
`

func TestTypedIRPlainByteHeaderNativeAliasParity(t *testing.T){
    // The runtime-positive fixture itself must issue the actual header
    // receipt and emit direct storage. Parity through the old fallback
    // is not a qualified test of this optimization.
    p:=typedIRStringIndexTestProgram(t,typedIRPlainByteHeaderAliasSource)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil{t.Fatal("actual ordinary alias source",err)}
    e:=irRustEmitter{p:p,interfaces:q}
    e.plainScalarEnabled=typedIRPlainScalarCommand(e)
    var view,addressed *IRFunction
    for _,f:=range p.Functions{
        if f.Decl==nil{continue}
        switch f.Decl.Name.Name{case "view":view=f;case "addressed":addressed=f}
    }
    if view==nil||addressed==nil||len(view.Params)!=2||len(addressed.Params)!=2{t.Fatal("missing exact alias fixture frames")}
    e.fn=view
    if !prepareTypedIRPlainByteHeaderSlots(e).owns(p,view,view.Params[0]){t.Fatal("actual alias fixture did not qualify its private header")}
    name:=e.local(view.Params[0])
    // Join the actual selected IR Store and every Load to their own
    // physical direct fallback spelling. The ordinary unhandled store
    // path consumes the already sampled value as t_N.clone(), whereas
    // the original Place memory handler spelled (t_N).clone().
    storeRow:=""
    loadRows:=[]string{}
    for _,block:=range view.Blocks{
        for _,i:=range block.Instrs{
            if len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(view.Places){continue}
            place:=view.Places[i.Places[0]]
            if place.Kind!=IRPlaceSymbol||place.Symbol!=view.Params[0]{continue}
            switch i.Op{
            case IRStore:
                if storeRow!=""||len(i.Inputs)!=1||len(i.Results)!=0{t.Fatal("different actual alias header Store")}
                storeRow=name+" = "+e.value(i.Inputs[0])+".clone();\n"
            case IRLoad:
                if len(i.Results)!=1||len(i.Inputs)!=0{t.Fatal("different actual alias header Load")}
                loadRows=append(loadRows,e.value(i.Results[0])+" = "+name+".clone();\n")
            default:t.Fatal("different actual alias header place use")
            }
        }
    }
    if storeRow==""||len(loadRows)==0{t.Fatal("missing exact actual alias header rebind or loads")}
    e.fn=addressed
    if prepareTypedIRPlainByteHeaderSlots(e).owns(p,addressed,addressed.Params[0]){t.Fatal("actual addressed alias fixture acquired native header")}
    addressedName:=e.local(addressed.Params[0])
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual alias fixture emitter",err)}
    body:=string(p.Compiler.files["src/go/main.rs"])
    if strings.Contains(body,"let mut "+name+" = crate::go_memory::Place::new("+name+");")||
        strings.Count(body,storeRow)!=1||
        strings.Count(body,"let mut "+addressedName+" = crate::go_memory::Place::new("+addressedName+");")!=1{
        t.Fatal("alias fixture failed exact private IR Store or addressed fallback emission",storeRow)
    }
    for _,row:=range loadRows{if strings.Count(body,row)!=1{t.Fatal("different actual private header IR Load emission",row)}}
    typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/plain-byte-header-alias",func(*testing.T)string{return typedIRPlainByteHeaderAliasSource},"","4 5 2 3 41 41\n90 90\n7 7 7 true\ntrue true true 0 0\nfalse false true 0 0\n66 12\n")
}
