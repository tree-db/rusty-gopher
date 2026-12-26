package compiler

import (
    "encoding/json"
    "fmt"
    "go/constant"
    "go/types"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
)

type typedIRNoGrowthPhysical struct{
    Bytes int `json:"bytes"`
    SHA256 string `json:"sha256"`
}
func typedIRNoGrowthPrepare(t *testing.T,mod,main []byte)(*IRProgram,*typedIRInstanceBindings,*typedIRInterfacePlanner,error){
    t.Helper()
    dir:=t.TempDir()
    for name,raw:=range map[string][]byte{"go.mod":mod,"main.go":main}{
        if e:=os.WriteFile(filepath.Join(dir,name),raw,0600);e!=nil{return nil,nil,nil,e}
    }
    p,e:=loadTypedIR(dir,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||
        p.Compiler.heapClasses!=""{return nil,nil,nil,fmt.Errorf("actual ordinary default-profile source: %v",e)}
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil||b==nil||b.Graph==nil{return nil,nil,nil,fmt.Errorf("actual ordinary graph: %v",e)}
    var planner *typedIRInterfacePlanner
    for{
        if e=lowerTypedIRInstances(p,b);e!=nil{return nil,nil,nil,e}
        inventory,e:=collectTypedIRInterfaceInventory(p,b);if e!=nil{return nil,nil,nil,e}
        roots,e:=inventory.localRoots();if e!=nil{return nil,nil,nil,e}
        beforeInstances,beforeClosures:=len(b.Graph.instances),len(b.Graph.closures)
        if b.Graph.expanded!=beforeInstances{return nil,nil,nil,fmt.Errorf("incomplete actual local graph")}
        if e=b.Graph.AddRoots(roots);e!=nil{return nil,nil,nil,e}
        localInstances,localClosures:=len(b.Graph.instances),len(b.Graph.closures)
        if localInstances<beforeInstances||localClosures<beforeClosures||b.Graph.expanded!=localInstances{return nil,nil,nil,fmt.Errorf("nonmonotone local graph")}
        if localInstances!=beforeInstances||localClosures!=beforeClosures{
            if e=b.AddConcreteBodies();e!=nil{return nil,nil,nil,e}
            continue
        }
        planner,e=inventory.finish();if e!=nil{return nil,nil,nil,e}
        if _,e=prepareTypedIRStock(planner,b);e!=nil{return nil,nil,nil,e}
        roots,e=planner.dynamicMethodRoots();if e!=nil{return nil,nil,nil,e}
        beforeInstances,beforeClosures=len(b.Graph.Instances()),len(b.Graph.Closures())
        if e=b.Graph.AddRoots(roots);e!=nil{return nil,nil,nil,e}
        if e=b.AddConcreteBodies();e!=nil{return nil,nil,nil,e}
        if len(b.Graph.Instances())==beforeInstances&&len(b.Graph.Closures())==beforeClosures{
            if e=planner.bindDynamicMethods(b);e!=nil{return nil,nil,nil,e}
            break
        }
    }
    if e=verifyTypedIR(p);e!=nil{return nil,nil,nil,e}
    return p,b,planner,nil
}
func typedIRNoGrowthTestEmitter(t *testing.T,p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(irRustEmitter,IRInstr){
    t.Helper()
    pkg:=p.Compiler.pkgs["example.test/nogrowthappend"]
    if pkg==nil||pkg.Type==nil{t.Fatal("actual checked ordinary no-growth package")}
    origin,ok:=pkg.Type.Scope().Lookup("extend").(*types.Func)
    if !ok||origin==nil{t.Fatal("actual checked ordinary guard function")}
    ids:=b.Graph.byOrigin[origin]
    if len(ids)!=1{t.Fatal("actual unique checked append function")}
    f:=p.Function(b.functions[ids[0]])
    if f==nil||f.Decl==nil{t.Fatal("actual checked append frame")}
    var emitter irRustEmitter
    var op IRInstr
    found:=0
    for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        if i.Op==IRAppend{
            found++
            op=i
            emitter=irRustEmitter{p:p,fn:f,interfaces:q,block:block.ID,instructionIndex:j}
        }
    }}
    if found!=1{t.Fatal("actual unique append in ordinary source guard",found)}
    return emitter,op
}
func TestTypedIRCheckedOrdinaryNoGrowthAppendActualSource(t *testing.T){
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_no_growth_append")
    mod,e:=os.ReadFile(filepath.Join(fixture,"go.mod.txt"));if e!=nil||len(mod)!=46||typedIRManualDigest(mod)!="6afbf386ea78d67788474bb83a8669d3abb1d3a512781fc136d6933eb87dfe52"{t.Fatal("exact ordinary no-growth module",e)}
    main,e:=os.ReadFile(filepath.Join(fixture,"main.go.txt"));if e!=nil||len(main)!=689||typedIRManualDigest(main)!="0a7f36cb6820f3ad040323a49e93b12176fd6576c03cfba687a3047d2062982c"{t.Fatal("exact ordinary no-growth source",e)}
    p,b,q,e:=typedIRNoGrowthPrepare(t,mod,main)
    if e!=nil{t.Fatal("actual common no-growth source graph",e)}
    emitter,op:=typedIRNoGrowthTestEmitter(t,p,b,q)
    proof:=emitter.checkedOrdinaryNoGrowthAppendDiagnostic(op,func(reason string){t.Logf("no-growth exact refusing checked guard: %s",reason)})
    if proof==nil||proof.Added!=2||proof.CheckedDirectCallers!=4{
        // Diagnostic only: record the actual checked frame/source/IR
        // for the existing refusal, never grant new source authority.
        for _,f:=range p.Functions{
            if f==nil{continue}
            t.Logf("actual frame symbol=%d instance=%d entry=%d receiver=%d params=%v locals=%v results=%v captures=%v cells=%v blocks=%d",
                f.Symbol,f.Instance,f.Entry,f.Receiver,f.Params,f.Locals,f.Results,f.Captures,f.CapturedCells,len(f.Blocks))
            for j,pl:=range f.Places{t.Logf("actual place %d %+v",j,pl)}
            for _,block:=range f.Blocks[1:]{
                for j,i:=range block.Instrs{t.Logf("actual block %d instruction %d %+v",block.ID,j,i)}
                t.Logf("actual block %d terminator %+v",block.ID,block.Term)
            }
        }
        t.Fatal("actual checked same-formal true-edge append and closed descriptor provenance",proof)
    }
    structural:=[]string{}
    t.Run("swapped_same_type_formal",func(t *testing.T){
        f:=emitter.fn
        f.Params[1],f.Params[2]=f.Params[2],f.Params[1]
        defer func(){f.Params[1],f.Params[2]=f.Params[2],f.Params[1]}()
        if e:=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("structural same-type formal substitution must pass generic IR",e)}
        if emitter.checkedOrdinaryNoGrowthAppend(op)!=nil{t.Fatal("swapped formal ordinal granted no-growth")}
        structural=append(structural,"swapped_same_type_formal")
    })
    t.Run("swapped_guard_edges",func(t *testing.T){
        f:=emitter.fn
        term:=&f.Blocks[f.Entry].Term
        term.Targets[0],term.Targets[1]=term.Targets[1],term.Targets[0]
        defer func(){term.Targets[0],term.Targets[1]=term.Targets[1],term.Targets[0]}()
        if e:=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("structural edge swap must remain general IR",e)}
        if emitter.checkedOrdinaryNoGrowthAppend(op)!=nil{t.Fatal("wrong true branch granted no-growth")}
        structural=append(structural,"swapped_guard_edges")
    })
    t.Run("caller_make_capacity_changed",func(t *testing.T){
        pkg:=p.Compiler.pkgs["example.test/nogrowthappend"]
        origin:=pkg.Type.Scope().Lookup("main").(*types.Func)
        ids:=b.Graph.byOrigin[origin]
        if len(ids)!=1{t.Fatal("actual unique ordinary caller")}
        f:=p.Function(b.functions[ids[0]])
        var candidate *IRInstr
        for j:=1;j<len(f.Blocks);j++{for k:=range f.Blocks[j].Instrs{
            i:=&f.Blocks[j].Instrs[k]
            if i.Op!=IRConst||i.Constant==nil||i.Constant.Kind()!=constant.Int{continue}
            n,ok:=constant.Int64Val(i.Constant)
            if ok&&n==8{if candidate!=nil{t.Fatal("actual unique explicit capacity producer")};candidate=i}
        }}
        if candidate==nil{t.Fatal("actual local make capacity constant")}
        old:=candidate.Constant;candidate.Constant=constant.MakeInt64(1)
        defer func(){candidate.Constant=old}()
        if e:=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("structural capacity substitution must remain general IR",e)}
        if emitter.checkedOrdinaryNoGrowthAppend(op)!=nil{t.Fatal("forged caller capacity granted no-growth")}
        structural=append(structural,"caller_make_capacity_changed")
    })
    // Mutate actual same-frame call coverage, leaving the ordinary
    // generic IR verifier valid. The independent source-site census
    // must reject duplication and omission, not simply count rows.
    callerSite:=func(t *testing.T)(*IRFunction,IRBlockID,int){
        t.Helper()
        for _,candidate:=range p.Functions{
            if candidate==nil||candidate==emitter.fn{continue}
            for _,block:=range candidate.Blocks[1:]{for j,i:=range block.Instrs{
                if i.Op==IRCall&&i.Symbol==emitter.fn.Symbol&&i.Instance==emitter.fn.Instance&&len(i.Results)==1{
                    return candidate,block.ID,j
                }
            }}
        }
        t.Fatal("actual selected ordinary caller site absent")
        return nil,0,0
    }
    t.Run("duplicate_actual_caller_source_site",func(t *testing.T){
        f,blockID,index:=callerSite(t)
        block:=&f.Blocks[blockID]
        oldInstrs,oldValues:=block.Instrs,f.Values
        defer func(){block.Instrs=oldInstrs;f.Values=oldValues}()
        duplicate:=block.Instrs[index]
        oldValue:=f.Values[duplicate.Results[0]]
        duplicate.Results=[]IRValueID{f.NewValue(oldValue.Type,oldValue.Span)}
        block.Instrs=append(append(append([]IRInstr(nil),oldInstrs[:index+1]...),duplicate),oldInstrs[index+1:]...)
        if e:=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("duplicated source site must remain general valid IR",e)}
        reasons:=[]string{}
        if emitter.checkedOrdinaryNoGrowthAppendDiagnostic(op,func(reason string){reasons=append(reasons,reason)})!=nil{
            t.Fatal("duplicated actual source call granted closed proof")
        }
        if !strings.Contains(strings.Join(reasons,";"),"duplicate/unmatched actual source site"){
            t.Fatal("duplicate actual source-site proof refusal not reached",reasons)
        }
        structural=append(structural,"duplicate_actual_caller_source_site")
    })
    t.Run("missing_actual_caller_source_site",func(t *testing.T){
        f,blockID,index:=callerSite(t)
        block:=&f.Blocks[blockID]
        old:=block.Instrs[index]
        defer func(){block.Instrs[index]=old}()
        result:=old.Results[0]
        block.Instrs[index]=IRInstr{Op:IRZero,Type:f.Values[result].Type,Results:[]IRValueID{result},Span:old.Span}
        if e:=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("omitted source site must remain general valid IR",e)}
        reasons:=[]string{}
        if emitter.checkedOrdinaryNoGrowthAppendDiagnostic(op,func(reason string){reasons=append(reasons,reason)})!=nil{
            t.Fatal("missing actual source call granted closed proof")
        }
        if !strings.Contains(strings.Join(reasons,";"),"source call missing actual IR site"){
            t.Fatal("missing actual source-site proof refusal not reached",reasons)
        }
        structural=append(structural,"missing_actual_caller_source_site")
    })
    if emitter.checkedOrdinaryNoGrowthAppend(op)==nil{t.Fatal("restored exact proof refused")}
    negatives:=[]struct{name,source string}{
        {"insufficient_guard",strings.Replace(string(main),"cap(s)-len(s) >= 2","cap(s)-len(s) >= 1",1)},
        {"overflow_prone_guard",strings.Replace(string(main),"cap(s)-len(s) >= 2","len(s)+2 <= cap(s)",1)},
        {"write_header_inside_branch",strings.Replace(string(main),"return append(s, a, b)","s = make([]byte, 0, 8); return append(s, a, b)",1)},
        {"unknown_caller_capacity",`package main
func extend(s []byte,a,b byte) []byte {if cap(s)-len(s)>=2{return append(s,a,b)};return s}
func main(){s:=extend([]byte("unknown"),1,2);println(len(s))}
`},
        {"wrong_guard_slot",`package main
func extend(s,t []byte,a,b byte) []byte {if cap(t)-len(t)>=2{return append(s,a,b)};return s}
func main(){s:=extend(make([]byte,1,1),make([]byte,0,8),1,2);println(len(s))}
`},
        {"caller_header_alias",`package main
func extend(s []byte,a,b byte) []byte {if cap(s)-len(s)>=2{return append(s,a,b)};return s}
func main(){s:=make([]byte,0,8);ptr:=&s;*ptr=make([]byte,0,1);out:=extend(s,1,2);println(len(out))}
`},
        {"escaped_callable",`package main
func extend(s []byte,a,b byte) []byte {if cap(s)-len(s)>=2{return append(s,a,b)};return s}
func main(){fn:=extend;out:=fn(make([]byte,0,2),1,2);println(len(out))}
`},
    }
    refused:=[]string{}
    for _,negative:=range negatives{
        t.Run(negative.name,func(t *testing.T){
            np,nb,nq,e:=typedIRNoGrowthPrepare(t,mod,[]byte(negative.source))
            if e!=nil{t.Fatal("adjacent ordinary source must reach actual common IR before refusal",e)}
            ne,ni:=typedIRNoGrowthTestEmitter(t,np,nb,nq)
            if ne.checkedOrdinaryNoGrowthAppend(ni)!=nil{t.Fatal("unproved source granted default no-growth append")}
            if e=emitTypedIR(np,nq);e==nil||!strings.Contains(e.Error(),"append needs the authenticated Go target heap-growth profile"){
                t.Fatal("unproved ordinary append must retain existing heap-profile refusal",e)
            }
            refused=append(refused,negative.name)
        })
    }
    if len(structural)!=5||len(refused)!=7{t.Fatal("actual independent negative controls")}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual generic ordinary no-growth append emission",e)}
    if len(p.Compiler.files["Cargo.toml"])==0||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual ordinary Rust output")}
    if _,ok:=p.Compiler.files["go2rust-append-profile.json"];ok||p.Compiler.heapClasses!=""{t.Fatal("no-growth proof invented heap profile")}
    physical:=map[string]typedIRNoGrowthPhysical{};names:=[]string{}
    for name,code:=range p.Compiler.files{
        if name==""||filepath.IsAbs(name)||filepath.ToSlash(filepath.Clean(name))!=name||strings.Contains(name,"\\")||strings.HasPrefix(name,"../"){t.Fatal("different actual emitted source",name)}
        physical[name]=typedIRNoGrowthPhysical{len(code),typedIRManualDigest([]byte(code))}
        names=append(names,name)
    }
    receipt:=struct{
        Schema,Status string
        SourceFiles map[string]typedIRNoGrowthPhysical
        Proof *typedIRCheckedNoGrowthAppendProof
        NegativeSourceControls,StructuralControls []string
        AllocatorAuthority,RuntimeExecuted bool
        PhysicalFiles map[string]typedIRNoGrowthPhysical
    }{"typed-ir-ordinary-no-growth-append-source-ir-emission/v1","checked_actual_ordinary_no_growth_append_closed_callers_emitted_not_executed",
        map[string]typedIRNoGrowthPhysical{"go.mod":{len(mod),typedIRManualDigest(mod)},"main.go":{len(main),typedIRManualDigest(main)}},
        proof,refused,structural,false,false,physical}
    sort.Strings(names)
    if out:=os.Getenv("RG_ORDINARY_NO_GROWTH_APPEND_OUT");out!=""{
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
