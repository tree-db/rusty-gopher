package compiler

import (
    "encoding/json"
    "go/constant"
    "go/types"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
)

func typedIRNoGrowthSpreadTestEmitter(t *testing.T,p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(irRustEmitter,IRInstr){
    t.Helper()
    pkg:=p.Compiler.pkgs["example.test/nogrowthspread"]
    if pkg==nil||pkg.Type==nil{t.Fatal("actual checked ordinary no-growth spread package")}
    origin,ok:=pkg.Type.Scope().Lookup("extendSpread").(*types.Func)
    if !ok||origin==nil{t.Fatal("actual checked ordinary spread function")}
    ids:=b.Graph.byOrigin[origin]
    if len(ids)!=1{t.Fatal("actual unique checked spread function")}
    f:=p.Function(b.functions[ids[0]])
    if f==nil||f.Decl==nil{t.Fatal("actual checked spread frame")}
    var emitter irRustEmitter
    var op IRInstr
    n:=0
    for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        if i.Op==IRAppend{
            n++;op=i;emitter=irRustEmitter{p:p,fn:f,interfaces:q,block:block.ID,instructionIndex:j}
        }
    }}
    if n!=1||!op.Spread{t.Fatal("actual unique ordinary explicit slice spread",n)}
    return emitter,op
}
func TestTypedIRCheckedOrdinaryNoGrowthSpreadActualSource(t *testing.T){
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_no_growth_spread")
    mod,e:=os.ReadFile(filepath.Join(fixture,"go.mod.txt"));if e!=nil||len(mod)!=46||typedIRManualDigest(mod)!="54231937013724ce0e999cc46daea769f6fc896e89ac9a4c78e075c667fef2e9"{t.Fatal("exact ordinary no-growth spread module",e)}
    main,e:=os.ReadFile(filepath.Join(fixture,"main.go.txt"));if e!=nil||len(main)!=1504||typedIRManualDigest(main)!="20d754ba2c71f63d819f7e44eecfc3b9237293989b480c258f4befa4300373ed"{t.Fatal("exact ordinary no-growth spread source",e)}
    p,b,q,e:=typedIRNoGrowthPrepare(t,mod,main)
    if e!=nil{t.Fatal("actual common ordinary spread source graph",e)}
    emitter,op:=typedIRNoGrowthSpreadTestEmitter(t,p,b,q)
    proof:=emitter.checkedOrdinaryNoGrowthAppendDiagnostic(op,func(reason string){t.Logf("actual spread refusing checked guard: %s",reason)})
    if proof==nil||!proof.DynamicSpread||proof.Added!=0||proof.SourceSliceSlot==0||proof.SourceSliceSlot==proof.SliceSlot||proof.CheckedDirectCallers!=7{
        for _,f:=range p.Functions{
            if f==nil{continue}
            t.Logf("actual spread frame symbol=%d instance=%d params=%v locals=%v entry=%d",f.Symbol,f.Instance,f.Params,f.Locals,f.Entry)
            for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{t.Logf("actual block=%d instruction=%d %+v",block.ID,j,i)};t.Logf("actual term %+v",block.Term)}
        }
        t.Fatal("actual checked cap-minus-len dynamic spread and closed source views",proof)
    }
    structural:=[]string{}
    t.Run("swap_same_type_spread_formals",func(t *testing.T){
        f:=emitter.fn
        f.Params[0],f.Params[1]=f.Params[1],f.Params[0]
        defer func(){f.Params[0],f.Params[1]=f.Params[1],f.Params[0]}()
        if e:=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("actual same-type formal mutation remains generic valid IR",e)}
        if emitter.checkedOrdinaryNoGrowthAppend(op)!=nil{t.Fatal("swapped actual spread formal granted no-growth")}
        structural=append(structural,"swap_same_type_spread_formals")
    })
    t.Run("substitute_dynamic_guard_source_load",func(t *testing.T){
        f:=emitter.fn
        entry:=&f.Blocks[f.Entry]
        var lens []*IRInstr
        for j:=range entry.Instrs{if entry.Instrs[j].Op==IRLen{lens=append(lens,&entry.Instrs[j])}}
        if len(lens)!=2||len(lens[0].Inputs)!=1||len(lens[1].Inputs)!=1{t.Fatal("actual two exact guard length producers")}
        old:=lens[1].Inputs
        lens[1].Inputs=[]IRValueID{lens[0].Inputs[0]}
        defer func(){lens[1].Inputs=old}()
        if e:=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("same-typed earlier guard operand remains generic IR",e)}
        if emitter.checkedOrdinaryNoGrowthAppend(op)!=nil{t.Fatal("wrong actual dynamic spread source load granted no-growth")}
        structural=append(structural,"substitute_dynamic_guard_source_load")
    })
    t.Run("mutate_actual_view_bound_constant",func(t *testing.T){
        var frame *IRFunction
        var bound *IRInstr
        for _,f:=range p.Functions{
            if f==nil{continue}
            for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
                if i.Op!=IRCall||i.Instance!=emitter.fn.Instance||i.Symbol!=emitter.fn.Symbol||len(i.Inputs)!=2{continue}
                view,ok:=typedIRNoGrowthProducer(f,i.Inputs[0])
                if !ok||view.op.Op!=IRSliceView||len(view.op.Inputs)!=2{continue}
                literal,ok:=typedIRNoGrowthProducer(f,view.op.Inputs[1])
                if !ok||literal.op.Op!=IRConst||literal.op.Constant==nil{continue}
                number,ok:=constant.Int64Val(literal.op.Constant)
                if !ok||number!=2{continue}
                if bound!=nil{t.Fatal("actual unique selected two-index destination bound")}
                frame=f;bound=&f.Blocks[literal.block].Instrs[literal.index]
            }}
        }
        if bound==nil||frame==nil{t.Fatal("actual destination high-bound producer")}
        old:=bound.Constant;bound.Constant=constant.MakeInt64(3)
        defer func(){bound.Constant=old}()
        if e:=verifyTypedIRFunction(p,frame);e!=nil{t.Fatal("actual bound mutation remains generic valid IR",e)}
        if emitter.checkedOrdinaryNoGrowthAppend(op)!=nil{t.Fatal("forged actual view bound granted no-growth")}
        structural=append(structural,"mutate_actual_view_bound_constant")
    })
    if emitter.checkedOrdinaryNoGrowthAppend(op)==nil{t.Fatal("restored exact dynamic spread proof refused")}
    header:=`package main
func extendSpread(dst,src []byte) []byte {if cap(dst)-len(dst)>=len(src){return append(dst,src...)};return dst}
`
    negatives:=[]struct{name,source string}{
        {"wrong_guard_source_slot",strings.Replace(string(main),"cap(dst)-len(dst) >= len(src)","cap(dst)-len(dst) >= len(dst)",1)},
        {"overflow_prone_dynamic_guard",strings.Replace(string(main),"cap(dst)-len(dst) >= len(src)","len(dst)+len(src) <= cap(dst)",1)},
        {"write_spread_source_header",strings.Replace(string(main),"return append(dst, src...)","src=make([]byte,0,8); return append(dst, src...)",1)},
        {"write_spread_destination_header",strings.Replace(string(main),"return append(dst, src...)","dst=make([]byte,0,1); return append(dst, src...)",1)},
        {"unknown_spread_source_descriptor",header+`func main(){out:=extendSpread(make([]byte,0,8),[]byte("raw"));println(len(out))}
`},
        {"dynamic_view_bound",header+`func main(){buf:=make([]byte,4,8);n:=2;out:=extendSpread(buf[:n],buf[1:3]);println(len(out))}
`},
        {"out_of_bounds_source_view",header+`func main(){buf:=make([]byte,1,2);out:=extendSpread(buf[:3],nil);println(len(out))}
`},
        {"aliased_caller_header",header+`func main(){buf:=make([]byte,0,8);ptr:=&buf;*ptr=make([]byte,0,1);out:=extendSpread(buf,make([]byte,2,2));println(len(out))}
`},
        {"escaped_spread_callable",header+`func main(){fn:=extendSpread;out:=fn(make([]byte,0,8),nil);println(len(out))}
`},
    }
    refused:=[]string{}
    for _,negative:=range negatives{
        t.Run(negative.name,func(t *testing.T){
            np,nb,nq,e:=typedIRNoGrowthPrepare(t,mod,[]byte(negative.source))
            if e!=nil{t.Fatal("adjacent ordinary spread source must reach actual common IR before refusal",e)}
            ne,ni:=typedIRNoGrowthSpreadTestEmitter(t,np,nb,nq)
            if ne.checkedOrdinaryNoGrowthAppend(ni)!=nil{t.Fatal("unproved actual source granted no-growth spread")}
            if e=emitTypedIR(np,nq);e==nil||!strings.Contains(e.Error(),"append needs the authenticated Go target heap-growth profile"){
                t.Fatal("unproved actual spread must retain existing heap-profile refusal",e)
            }
            refused=append(refused,negative.name)
        })
    }
    if len(structural)!=3||len(refused)!=9{t.Fatal("actual independent dynamic spread adverse controls")}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual generic ordinary no-growth spread emission",e)}
    primary:=p.Compiler.files["src/go/main.rs"]
    if len(primary)==0||strings.Count(string(primary),"checked ordinary no-growth append proof reached growth")!=1||
        !strings.Contains(string(primary),".append_slice(")||
        !strings.Contains(string(p.Compiler.files["src/go_memory.rs"]),"self.append_values(tail.to_vec(), grow)"){
        t.Fatal("actual generated spread and shared overlap-safe ordinary runtime")
    }
    if _,ok:=p.Compiler.files["go2rust-append-profile.json"];ok||p.Compiler.heapClasses!=""{t.Fatal("no-growth spread proof invented heap profile")}
    physical:=map[string]typedIRNoGrowthPhysical{};names:=[]string{}
    for name,code:=range p.Compiler.files{
        if name==""||filepath.IsAbs(name)||filepath.ToSlash(filepath.Clean(name))!=name||strings.Contains(name,"\\")||strings.HasPrefix(name,"../"){t.Fatal("different actual emitted source",name)}
        physical[name]=typedIRNoGrowthPhysical{len(code),typedIRManualDigest([]byte(code))};names=append(names,name)
    }
    receipt:=struct{
        Schema,Status string
        SourceFiles map[string]typedIRNoGrowthPhysical
        Proof *typedIRCheckedNoGrowthAppendProof
        NegativeSourceControls,StructuralControls []string
        ActualOverlapSnapshotRuntimeSource,AllocatorAuthority,RuntimeExecuted bool
        PhysicalFiles map[string]typedIRNoGrowthPhysical
    }{"typed-ir-ordinary-no-growth-spread-source-ir-emission/v1","checked_actual_ordinary_dynamic_no_growth_spread_closed_callers_emitted_not_executed",
        map[string]typedIRNoGrowthPhysical{"go.mod":{len(mod),typedIRManualDigest(mod)},"main.go":{len(main),typedIRManualDigest(main)}},
        proof,refused,structural,true,false,false,physical}
    sort.Strings(names)
    if out:=os.Getenv("RG_ORDINARY_NO_GROWTH_SPREAD_OUT");out!=""{
        if !filepath.IsAbs(out)||filepath.Clean(out)!=out{t.Fatal("fresh absolute output")}
        parent,e:=filepath.EvalSymlinks(filepath.Dir(out));if e!=nil||parent!=filepath.Dir(out){t.Fatal("exact output parent",e)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("output exists")}
        if _,e=os.Lstat(out+".receipt.json");!os.IsNotExist(e){t.Fatal("receipt exists")}
        if e=os.Mkdir(out,0700);e!=nil{t.Fatal(e)}
        for _,name:=range names{
            path:=filepath.Join(out,filepath.FromSlash(name))
            if e=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)}
            if e=os.WriteFile(path,[]byte(p.Compiler.files[name]),0600);e!=nil{t.Fatal(e)}
        }
        raw,e:=json.MarshalIndent(receipt,"","  ");if e!=nil{t.Fatal(e)}
        if e=os.WriteFile(out+".receipt.json",append(raw,'\n'),0600);e!=nil{t.Fatal(e)}
    }
}
