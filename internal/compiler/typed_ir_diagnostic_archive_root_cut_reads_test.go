package compiler

import (
    "encoding/json"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// Actual selected archived source and checked private IR with a direct
// primitive descriptor read, evaluated typed cut argument and imported
// singleton-error return observation. These rows remain structural only.
func TestTypedIRArchiveRootCutReadSource(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const base=`package base
import "errors"
var ErrBroken = errors.New("broken")
`
    const middle=`package middle
import "example.test/base"
type Cursor struct {data []byte; offset int}
func(c *Cursor) update(v int,ok bool){if ok{c.offset=v}}
func(c *Cursor) Probe(i int)(byte,error){
    data:=c.data
    if i<0{return 0,base.ErrBroken}
    v:=data[c.offset+i]
    c.update(c.offset+i,true)
    return v,nil
}
func Value(){var c Cursor; _,_=c.Probe(0)}
`
    for _,row:=range []struct{name,base,middle string;qualified,fragment bool}{
        {"source",base,middle,true,false},
        {"fragment-refused",base,middle,true,true},
        {"element-write",base,strings.Replace(middle,"v:=data[c.offset+i]","data[c.offset+i]=7;v:=data[c.offset+i]",1),false,false},
        {"error-assignment",base,strings.Replace(middle,"return 0,base.ErrBroken","e:=base.ErrBroken;return 0,e",1),false,false},
        {"unproved-error-initializer",strings.Replace(base,"var ErrBroken = errors.New(\"broken\")","func makeBroken() error{return errors.New(\"broken\")}\nvar ErrBroken=makeBroken()",1),middle,false,false},
        {"unproved-computed-cut",base,strings.Replace(middle,"c.update(c.offset+i,true)","c.update(c.offset/i,true)",1),false,false},
    }{
        t.Run(row.name,func(t *testing.T){
            app:=archiveTestMakeFixture(t,archiveTestVariation{base:row.base,middle:row.middle,
                main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
            work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
            out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
            const root="go.method/v1:example.test/middle#Cursor.Probe"
            args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
                "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
                "--archive-admission-focus",root,"--archive-admission-focus-cut-local-ir"}
            if row.fragment{args=append(args,"--archive-admission-focus-cut-fragment")}
            oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
            log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            oldStderr:=os.Stderr;got:=0
            func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
            if e=log.Close();e!=nil{t.Fatal(e)}
            raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            var reject Reject
            if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different actual source-only root stop %d %s",got,raw)}
            if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("actual source-only root emitted ordinary project")}
            raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
            var report typedIRDiagnosticReport
            if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
            admission:=report.ArchiveAdmission
            if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||admission.DiagnosticFocus!=root||
                !admission.DiagnosticFocusCutLocalIR||admission.DiagnosticFocusCutFragment!=row.fragment||admission.DiagnosticLocalBody||admission.DiagnosticLocalFragment||
                report.NormalFailure!=reject||report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{
                t.Fatal("source-only root acquired ordinary graph authority")}
            checked:=admission.DiagnosticCheckedSource
            if checked==nil||!checked.Complete||!checked.CensusOnly{t.Fatal("missing actual selected checked source")}
            focus:=checked.FocusedSourceCalls
            if focus==nil||!focus.CompleteRootCutCensus||focus.Complete||focus.Status!="complete_root_cut_census"||
                len(focus.Bodies)!=1||focus.Bodies[0].ID!=root||len(focus.CutDeclarations)!=1{t.Fatalf("different actual checked direct source cuts: %+v",focus)}
            ir:=focus.RootCutLocalIR
            if ir==nil||ir.Root!=root||ir.Declaration==nil||*ir.Declaration!=focus.Bodies[0]||
                ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority||(ir.Status=="local_ir_checked")!=row.qualified{
                t.Fatalf("different actual read-only private root result: %+v",ir)}
            if !row.qualified{
                if ir.Failure==""||ir.Instructions!=0||len(ir.ReadIndexes)!=0||len(ir.ErrorReads)!=0||ir.Fragment!=nil{
                    t.Fatal("refused source acquired physical rows")}
                return
            }
            if len(ir.Calls)!=1||len(ir.ReadIndexes)!=1||len(ir.ErrorReads)!=1||ir.Operations["load"]==0||
                len(ir.InstructionRows)!=ir.Instructions||len(ir.PlaceRows)!=ir.Places||len(ir.ValueRows)!=ir.Values{
                t.Fatalf("different actual physical direct read roster: %+v",ir)}
            read,errRead:=ir.ReadIndexes[0],ir.ErrorReads[0]
            if read.Base==0||read.Index==0||read.Place==0||read.Value==0||errRead.Symbol==0||errRead.Place==0||errRead.Value==0||
                errRead.Declaration.Package!="example.test/base"||errRead.Declaration.Name!="ErrBroken"||errRead.Declaration.Type!="error"||
                errRead.Declaration.DeclarationSHA256==""{t.Fatal("different actual source-bound direct read receipts")}
            if row.fragment{
                if ir.Fragment==nil||ir.Fragment.Status!="refused"||!strings.Contains(ir.Fragment.Failure,"private structural IR only"){
                    t.Fatal("new structural source reads obtained emission authority")}
            }else if ir.Fragment!=nil{t.Fatal("local IR obtained generated fragment")}
        })
    }
}

// Independently use actual verifier-valid ordinary IR. The same typed
// swapped arithmetic operands/token and bool constant cannot retain
// their original source credential for a direct index or cut input.
func TestTypedIRArchiveRootCutReadOperandIdentity(t *testing.T){
    const source=`package main
func sink(x int,ok bool){println(x,ok)}
func probe(data []byte,a,b int){v:=data[a+b];sink(a+b,true);println(v)}
func main(){probe([]byte{1,2},0,0)}
`
    p:=diagnosticCheckedCommand(t,source)
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{
        if p.Symbols[candidate.Symbol].Name=="probe"{if f!=nil{t.Fatal("duplicate actual root")};f=candidate}
    }
    if f==nil||f.Body==nil{t.Fatal("missing actual checked root")}
    info:=p.SourcePackage(f.Package).Info
    var expr *ast.IndexExpr;var call *ast.CallExpr
    ast.Inspect(f.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.IndexExpr:if expr!=nil{t.Fatal("duplicate actual index")};expr=x
        case *ast.CallExpr:if id,ok:=ast.Unparen(x.Fun).(*ast.Ident);ok&&id.Name=="sink"{if call!=nil{t.Fatal("duplicate actual cut")};call=x}
        }
        return true
    })
    if expr==nil||call==nil||len(call.Args)!=2{t.Fatal("missing exact actual source operands")}
    var pl IRPlace
    for _,p0:=range f.Places[1:]{if p0.Kind==IRPlaceIndex&&p0.Span==p.SpanNode(expr){if pl.ID!=0{t.Fatal("duplicate actual index place")};pl=p0}}
    if pl.ID==0{t.Fatal("missing actual index place")}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    ptrs:=map[IRValueID]*IRInstr{}
    var read,cut *IRInstr;var rb,cb IRBlockID;ri,ci:=-1,-1
    for j:=1;j<len(f.Blocks);j++{
        block:=&f.Blocks[j]
        for i:=range block.Instrs{
            op:=&block.Instrs[i]
            for _,id:=range op.Results{points[id]=typedIRArchiveRootCutProducer{op:*op,block:block.ID,index:i};ptrs[id]=op}
            if op.Op==IRLoad&&len(op.Places)==1&&op.Places[0]==pl.ID{read,rb,ri=op,block.ID,i}
            if op.Op==IRCall&&op.Span==p.SpanNode(call){cut,cb,ci=op,block.ID,i}
        }
    }
    if read==nil||cut==nil||len(cut.Inputs)!=2{t.Fatal("missing actual physical sampled operations")}
    target,_:=info.Uses[ast.Unparen(call.Fun).(*ast.Ident)].(*types.Func)
    if target==nil||cut.Symbol==0||p.Symbols[cut.Symbol].Object!=target{t.Fatal("different actual direct cut target")}
    proveIndex:=func()bool{return typedIRArchiveRootCutReadIndexPhysical(p,f,info,expr,pl,*read,rb,ri,points,nil)==nil}
    proveCut:=func()bool{
        after:=-1
        for i,arg:=range call.Args{var e error;after,e=typedIRArchiveRootCutArgument(p,f,info,arg,cut.Inputs[i],points,nil,cb,after,ci);if e!=nil{return false}}
        return true
    }
    if !proveIndex()||!proveCut(){t.Fatal("actual ordinary direct readonly index and computed cut proof refused")}
    mutate:=func(id IRValueID,modify func(*IRInstr),prove func()bool){
        op:=ptrs[id];if op==nil{t.Fatal("missing actual mutation producer")}
        old:=*op;old.Inputs=append([]IRValueID(nil),op.Inputs...);before:=points[id]
        modify(op);now:=before;now.op=*op;points[id]=now
        verifyErr:=verifyTypedIR(p);accepted:=prove()
        *op=old;points[id]=before
        if verifyErr!=nil||accepted||!prove()||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid different checked source operand not refused/restored",verifyErr)}
    }
    for _,row:=range []struct{id IRValueID;prove func()bool}{{pl.Index,proveIndex},{cut.Inputs[0],proveCut}}{
        mutate(row.id,func(op *IRInstr){if op.Op!=IRBinary||op.Token!=token.ADD||len(op.Inputs)!=2{t.Fatal("different actual checked binary source")};op.Token=token.SUB},row.prove)
        mutate(row.id,func(op *IRInstr){if op.Op!=IRBinary||len(op.Inputs)!=2{t.Fatal("different actual checked binary operands")};op.Inputs=append([]IRValueID(nil),op.Inputs[1],op.Inputs[0])},row.prove)
    }
    boolID:=cut.Inputs[1]
    for ptrs[boolID]!=nil&&ptrs[boolID].Op==IRConvert{boolID=ptrs[boolID].Inputs[0]}
    mutate(boolID,func(op *IRInstr){if op.Op!=IRConst||op.Constant==nil||op.Constant.Kind()!=constant.Bool||!constant.BoolVal(op.Constant){t.Fatal("different actual canonical bool constant")};op.Constant=constant.MakeBool(false)},proveCut)
}

// Independently sample a real checked source selector returned through
// both ordinary result modes. The archived imported-variable source
// fixture above separately proves origin custody; this neutral frame
// exercises the same direct source/physical return join without a
// fabricated imported object or a new active external provider.
func TestTypedIRArchiveRootCutReturnedReadIdentity(t *testing.T){
    const source=`package main
type Carrier struct { Err error }
func named(c *Carrier)(left error,right error){return nil,c.Err}
func unnamed(c *Carrier)(error,error){return nil,c.Err}
func main(){var c Carrier;_,_=named(&c);_,_=unnamed(&c)}
`
    p:=diagnosticCheckedCommand(t,source)
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    for _,label:=range []string{"named","unnamed"}{t.Run(label,func(t *testing.T){
        var f *IRFunction
        for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name==label{if f!=nil{t.Fatal("duplicate actual root")};f=candidate}}
        if f==nil||f.Decl==nil||f.Body==nil{t.Fatal("missing actual ordinary frame")}
        info:=p.SourcePackage(f.Package).Info
        checked,ok:=info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("missing checked actual original signature")}
        sig:=checked.Type().(*types.Signature)
        var expr *ast.SelectorExpr
        ast.Inspect(f.Body,func(node ast.Node)bool{
            if x,ok:=node.(*ast.SelectorExpr);ok{if expr!=nil{t.Fatal("duplicate actual read source")};expr=x}
            return true
        })
        if expr==nil{t.Fatal("missing actual ordinary selector return")}
        var block *IRBlock
        at:=-1;var value IRValueID
        for j:=1;j<len(f.Blocks);j++{for k,op:=range f.Blocks[j].Instrs{
            if op.Op==IRLoad&&op.Span==p.SpanNode(expr)&&len(op.Results)==1{
                if block!=nil{t.Fatal("duplicate actual read producer")};block=&f.Blocks[j];at=k;value=op.Results[0]
            }
        }}
        if block==nil||block.Term.Kind!=IRReturn||value==0{t.Fatal("missing actual direct return producer")}
        var left,right *IRValueID
        var rightPlace IRPlaceID
        if label=="named"{
            if !block.Term.UseResultSlots||len(block.Term.Inputs)!=0||len(f.Results)!=2{t.Fatal("different actual named result shape")}
            for j:=range block.Instrs{op:=&block.Instrs[j];if op.Op!=IRStore||len(op.Places)!=1||len(op.Inputs)!=1{continue}
                pl:=f.Places[op.Places[0]]
                if pl.Kind!=IRPlaceSymbol||op.Span!=block.Term.Span{continue}
                if pl.Symbol==f.Results[0]{left=&op.Inputs[0]}
                if pl.Symbol==f.Results[1]{right=&op.Inputs[0];rightPlace=pl.ID}
            }
        }else{
            if block.Term.UseResultSlots||len(block.Term.Inputs)!=2{t.Fatal("different actual unnamed result shape")}
            left,right=&block.Term.Inputs[0],&block.Term.Inputs[1]
        }
        if left==nil||right==nil||*right!=value||*left==value||*left==0||
            !types.Identical(p.Types[f.Values[*left].Type].Go,p.Types[f.Values[value].Type].Go){t.Fatal("missing actual same-typed returned value control")}
        parents:=typedIRArchiveRootCutParents(f.Body)
        prove:=func()bool{return typedIRArchiveRootCutReturnedReadPhysical(p,f,sig,expr,block.ID,at,value,typedIRArchiveRootCutValueUses(f),parents)==nil}
        if !prove(){t.Fatal("actual checked direct return source refused")}
        mutate:=func(slot *IRValueID,replacement IRValueID){
            old:=*slot;*slot=replacement
            verifyErr:=verifyTypedIR(p);accepted:=prove()
            *slot=old
            if verifyErr!=nil||accepted||!prove()||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid changed or duplicate returned read retained authority",verifyErr)}
        }
        mutate(right,*left) // the original read remains physically present, but is no longer returned
        mutate(left,value) // duplicate same-typed read use, original return still consumes it
        if label=="named"{
            if rightPlace==0{t.Fatal("missing actual returned named slot")}
            // Keep the actual read and its unique original authenticated
            // store. A later same-typed overwrite with a different source
            // span would otherwise invalidate the returned-value claim.
            before:=block.Instrs
            block.Instrs=append(block.Instrs,IRInstr{Op:IRStore,Places:[]IRPlaceID{rightPlace},Inputs:[]IRValueID{*left},Span:p.SpanNode(expr)})
            verifyErr:=verifyTypedIR(p);accepted:=prove()
            block.Instrs=before
            if verifyErr!=nil||accepted||!prove()||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid later named result overwrite retained read authority",verifyErr)}
            // Both ordinary zeroing forms can write the result slot
            // while leaving the original authenticated load/store use.
            for _,zero:=range []IRInstr{
                {Op:IRZero,Symbol:f.Results[1],Type:f.Places[rightPlace].Type,Span:p.SpanNode(expr)},
                {Op:IRZero,Places:[]IRPlaceID{rightPlace},Type:f.Places[rightPlace].Type,Span:p.SpanNode(expr)},
            }{
                block.Instrs=append(before,zero)
                verifyErr,accepted=verifyTypedIR(p),prove()
                block.Instrs=before
                if verifyErr!=nil||accepted||!prove()||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid later direct/placed named zero retained read authority",verifyErr)}
            }

        }
    })}
}

 // A real ordinary checked global/read-only field sample gives the
 // target census an independently verified physical symbol/place,
 // not an invented provider. The private imported-source fixture
 // separately authenticates actual imported read-only source identity.
 func TestTypedIRArchiveRootCutReadOnlyStorageTargetForms(t *testing.T){
    const source=`package main
var sentinel error
type Carrier struct { N int }
func read()error{return sentinel}
func(c *Carrier) field()int{return c.N}
func main(){var c Carrier;_ = read();_ = c.field()}
`
    p:=diagnosticCheckedCommand(t,source)
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    for _,name:=range []string{"read","field"}{t.Run(name,func(t *testing.T){
        var f *IRFunction
        for _,x:=range p.Functions{if p.Symbols[x.Symbol].Name==name{if f!=nil{t.Fatal("different unique checked frame")};f=x}}
        if f==nil||f.Body==nil||f.Decl==nil{t.Fatal("missing actual checked ordinary frame")}
        var block *IRBlock;var place IRPlaceID
        for j:=1;j<len(f.Blocks);j++{for _,op:=range f.Blocks[j].Instrs{
            if op.Op!=IRLoad||len(op.Places)!=1{continue}
            pl:=f.Places[op.Places[0]]
            if (name=="read"&&pl.Kind==IRPlaceSymbol&&pl.Symbol!=0&&p.Symbols[pl.Symbol].Global)||(name=="field"&&pl.Kind==IRPlaceField){
                if block!=nil{t.Fatal("different unique actual read-only target")};block=&f.Blocks[j];place=pl.ID
            }
        }}
        if block==nil||place==0||block.Term.Kind!=IRReturn{t.Fatal("missing actual sampled readonly storage")}
        pl:=f.Places[place]
        var prove func()bool
        if name=="read"{
            slots:=map[IRPlaceID]bool{place:true};symbols:=map[IRSymbolID]bool{pl.Symbol:true}
            prove=func()bool{for _,op:=range block.Instrs{if typedIRArchiveRootCutReadOnlyStorage(f,op,slots,symbols)!=nil{return false}};return true}
        }else{
            var selector *ast.SelectorExpr
            ast.Inspect(f.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.SelectorExpr);ok{if selector!=nil{t.Fatal("different unique actual checked field")};selector=x};return true})
            if selector==nil||p.SpanNode(selector)!=pl.Span{t.Fatal("different source/physical field read")}
            sel:=p.SourcePackage(f.Package).Info.Selections[selector];obj,ok:=sel.Obj().(*types.Var);if !ok{t.Fatal("different actual checked field object")}
            plan:=&typedIRArchiveFocusRootCutPlan{root:&typedIRArchiveFocusDecl{decl:f.Decl},fields:map[*ast.SelectorExpr]typedIRArchiveRootCutField{selector:{expr:selector,field:obj,ordinal:sel.Index()[0]}}}
            local:=&typedIRArchiveRootCutIRReport{Fields:[]typedIRArchiveRootCutFieldRow{{Place:place}}}
            prove=func()bool{writes,e:=typedIRFocusedRootCutWrites(p,f,plan,local);return e==nil&&len(writes)==0}
        }
        if !prove(){t.Fatal("actual checked read-only storage refused")}
        before:=block.Instrs
        cases:=[]IRInstr{{Op:IRZero,Places:[]IRPlaceID{place},Type:pl.Type,Span:pl.Span}}
        if name=="read"{cases=append(cases,IRInstr{Op:IRZero,Symbol:pl.Symbol,Type:pl.Type,Span:pl.Span})}else{
            if pl.Parent==0{t.Fatal("missing actual projected ancestor place")};ancestor:=f.Places[pl.Parent]
            cases=append(cases,IRInstr{Op:IRZero,Places:[]IRPlaceID{ancestor.ID},Type:ancestor.Type,Span:pl.Span})
        }
        for _,zero:=range cases{
            block.Instrs=append(before,zero)
            verified,accepted:=verifyTypedIR(p),prove()
            block.Instrs=before
            if verified!=nil||accepted||!prove()||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid readonly target zero retained authority",verified)}
        }
    })}
 }

 func TestTypedIRArchiveRootCutPrimitiveConsumerIdentity(t *testing.T){
    const source=`package main
func assigned(data []byte,i int,other byte){prior:=other;v:=data[i];println(prior,v)}
func returned(data []byte,i int,other byte)(byte,byte){return other,data[i]}
func main(){assigned([]byte{1},0,7);_,_=returned([]byte{1},0,7)}
`
    p:=diagnosticCheckedCommand(t,source)
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    for _,name:=range []string{"assigned","returned"}{t.Run(name,func(t *testing.T){
        var f *IRFunction
        for _,x:=range p.Functions{if p.Symbols[x.Symbol].Name==name{if f!=nil{t.Fatal("duplicate actual checked frame")};f=x}}
        if f==nil||f.Body==nil||f.Decl==nil{t.Fatal("missing actual checked frame")}
        info:=p.SourcePackage(f.Package).Info
        checked,ok:=info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("missing actual checked signature")}
        sig:=checked.Type().(*types.Signature);parents:=typedIRArchiveRootCutParents(f.Body)
        var expr *ast.IndexExpr
        ast.Inspect(f.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.IndexExpr);ok{if expr!=nil{t.Fatal("duplicate actual index source")};expr=x};return true})
        if expr==nil{t.Fatal("missing actual index source")}
        var block *IRBlock;at:=-1;var value IRValueID
        for j:=1;j<len(f.Blocks);j++{for k,op:=range f.Blocks[j].Instrs{if op.Op==IRLoad&&op.Span==p.SpanNode(expr)&&len(op.Results)==1{
            if block!=nil{t.Fatal("duplicate actual index load")};block=&f.Blocks[j];at=k;value=op.Results[0]
        }}}
        if block==nil||value==0{t.Fatal("missing actual index load")}
        var other IRValueID;var consumer *IRValueID
        if name=="returned"{
            if len(block.Term.Inputs)!=2||block.Term.Inputs[1]!=value{t.Fatal("different actual tuple return")}
            other=block.Term.Inputs[0];consumer=&block.Term.Inputs[1]
        }else{
            for j:=range block.Instrs{op:=&block.Instrs[j];if op.Op!=IRStore||len(op.Inputs)!=1{continue}
                if j<at&&f.Values[op.Inputs[0]].Type==f.Values[value].Type{other=op.Inputs[0]}
                if j>at&&op.Inputs[0]==value{if consumer!=nil{t.Fatal("duplicate actual sampled consumer")};consumer=&op.Inputs[0]}
            }
        }
        if other==0||consumer==nil||other==value||f.Values[other].Type!=f.Values[value].Type{t.Fatal("missing actual same-typed source consumer control")}
        prove:=func()bool{return typedIRArchiveRootCutReadIndexConsumer(p,b,f,info,sig,expr,block.ID,at,value,typedIRArchiveRootCutValueUses(f),parents)==nil}
        if !prove(){t.Fatal("actual direct index source consumer refused")}
        *consumer=other
        verifyErr:=verifyTypedIR(p);accepted:=prove()
        *consumer=value
        if verifyErr!=nil||accepted||!prove()||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid same-typed index consumer substitution retained authority",verifyErr)}
    })}
 }

 func TestTypedIRArchiveRootCutAliasStorageIdentity(t *testing.T){
    const source=`package main
type Item struct{ N int }
type Carrier struct{ Items []Item }
func(c *Carrier) probe()int{p:=&c.Items[len(c.Items)-1];return p.N}
func main(){var c Carrier;_ = c.probe()}
`
    p:=diagnosticCheckedCommand(t,source)
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,x:=range p.Functions{if p.Symbols[x.Symbol].Name=="probe"{if f!=nil{t.Fatal("duplicate actual checked alias frame")};f=x}}
    if f==nil||f.Body==nil{t.Fatal("missing actual checked alias frame")}
    info:=p.SourcePackage(f.Package).Info
    var a *typedIRArchiveRootCutAlias
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if x,ok:=n.(*ast.AssignStmt);ok&&x.Tok==token.DEFINE&&len(x.Lhs)==1&&len(x.Rhs)==1{
            if unary,ok:=ast.Unparen(x.Rhs[0]).(*ast.UnaryExpr);ok&&unary.Op==token.AND{
                id:=x.Lhs[0].(*ast.Ident);obj,_:=info.Defs[id].(*types.Var);idx:=ast.Unparen(unary.X).(*ast.IndexExpr)
                if a!=nil||obj==nil{t.Fatal("different actual alias source")};a=&typedIRArchiveRootCutAlias{local:obj,address:unary,index:idx,assign:x}
            }
        };return true
    })
    if a==nil{t.Fatal("missing actual source alias")}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    var address IRValueID;var place IRPlaceID;var block *IRBlock
    for j:=1;j<len(f.Blocks);j++{b:=&f.Blocks[j];for k,op:=range b.Instrs{
        for _,id:=range op.Results{points[id]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:k}}
        if op.Op==IRAddress&&op.Span==p.SpanNode(a.address)&&len(op.Results)==1{address=op.Results[0]}
        if op.Op==IRStore&&op.Span==p.SpanNode(a.assign)&&len(op.Places)==1{place=op.Places[0];block=b}
    }}
    if address==0||place==0||block==nil{t.Fatal("missing actual alias address/store")}
    pl:=f.Places[place]
    prove:=func()bool{return typedIRArchiveRootCutAliasStorage(p,f,a,address,points)==nil}
    if !prove(){t.Fatal("actual checked alias storage refused")}
    before:=block.Instrs
    for _,zero:=range []IRInstr{
        {Op:IRZero,Symbol:pl.Symbol,Type:pl.Type,Span:p.SpanNode(a.address)},
        {Op:IRZero,Places:[]IRPlaceID{place},Type:pl.Type,Span:p.SpanNode(a.address)},
    }{
        block.Instrs=append(before,zero)
        verifyErr:=verifyTypedIR(p);accepted:=prove()
        block.Instrs=before
        if verifyErr!=nil||accepted||!prove()||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid alias zero retained authority",verifyErr)}
    }
 }


// Three actual checked source-local storage modes: a new slot, an
// existing formal and the canonical named-result slot. Ordinary IR owns each real destination, but the
// source proof must not admit a second verifier-valid owned physical
// symbol merely because it carries the same Go object.
func TestTypedIRArchiveRootCutReadIndexCanonicalConsumer(t *testing.T){
    const source=`package main
func probe(data []byte,old byte)(result byte){local:=data[0];old=data[1];result=data[0];return local+old+result}
func main(){println(probe([]byte{1,2},0))}
`
    p:=diagnosticCheckedCommand(t,source)
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    var f *IRFunction
    for _,candidate:=range p.Functions{
        if p.Symbols[candidate.Symbol].Name=="probe"{if f!=nil{t.Fatal("duplicate actual index consumer root")};f=candidate}
    }
    if f==nil||f.Body==nil||f.Decl==nil{t.Fatal("missing actual index consumer root")}
    info:=p.SourcePackage(f.Package).Info
    fn,ok:=info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("missing actual checked consumer signature")}
    sig:=fn.Type().(*types.Signature)
    parents:=typedIRArchiveRootCutParents(f.Body)
    var exprs []*ast.IndexExpr
    ast.Inspect(f.Body,func(n ast.Node)bool{if expr,ok:=n.(*ast.IndexExpr);ok{exprs=append(exprs,expr)};return true})
    if len(exprs)!=3{t.Fatal("different actual three index consumer roots")}
    for idx,expr:=range exprs{
        label:=[]string{"local","old","result"}[idx]
        t.Run(label,func(t *testing.T){
            assign,ok:=parents[expr].(*ast.AssignStmt)
            if !ok||len(assign.Lhs)!=1||len(assign.Rhs)!=1{t.Fatal("different actual direct assignment shape")}
            lhs,ok:=assign.Lhs[0].(*ast.Ident);if !ok||lhs.Name!=label{t.Fatal("different actual checked destination")}
            obj,newSlot:=info.Defs[lhs].(*types.Var);if !newSlot{obj,_=info.Uses[lhs].(*types.Var)}
            if obj==nil||newSlot!=(idx==0){t.Fatal("different actual checked source storage owner")}
            canonical:=b.locals[f.Instance][obj]
            if canonical==0||p.Symbols[canonical].Object!=obj{t.Fatal("missing real canonical symbol")}
            var blockID IRBlockID
            at:=-1;var value IRValueID
            for j:=1;j<len(f.Blocks);j++{for k,op:=range f.Blocks[j].Instrs{
                if op.Op==IRLoad&&op.Span==p.SpanNode(expr)&&len(op.Results)==1{
                    if blockID!=0{t.Fatal("duplicate physical index read")}
                    blockID,at,value=f.Blocks[j].ID,k,op.Results[0]
                }
            }}
            if blockID==0||at<0||value==0{t.Fatal("missing actual physical index sample")}
            var store,declare *IRInstr
            for j:=range f.Blocks[blockID].Instrs{
                op:=&f.Blocks[blockID].Instrs[j]
                if op.Span!=p.SpanNode(assign){continue}
                if op.Op==IRStore&&len(op.Inputs)==1&&op.Inputs[0]==value{
                    if store!=nil||len(op.Places)!=1{t.Fatal("different unique physical readonly store")};store=op
                }
                if op.Op==IRDeclare&&op.Symbol==canonical{
                    if declare!=nil{t.Fatal("duplicate actual readonly slot declaration")};declare=op
                }
            }
            if store==nil||newSlot!=(declare!=nil){t.Fatal("missing original physical storage chronology")}
            originalPlace:=f.Places[store.Places[0]]
            if originalPlace.Kind!=IRPlaceSymbol||originalPlace.Symbol!=canonical{t.Fatal("different original physical store symbol")}
            prove:=func()bool{
                return typedIRArchiveRootCutReadIndexConsumer(p,b,f,info,sig,expr,blockID,at,value,typedIRArchiveRootCutValueUses(f),parents)==nil
            }
            if !prove(){t.Fatal("actual checked index assignment refused")}
            // Copy a second physically owned typed symbol with exactly
            // the same checked Go object; retain the canonical symbol
            // map and original declaration. The ordinary verifier
            // permits this physical representation, but it is not the
            // uniquely checked source assignment destination.
            for _,moveDeclare:=range []bool{false,true}{
                if moveDeclare&&!newSlot{continue}
                oldSymbols,oldLocals,oldPlaces:=p.Symbols,f.Locals,f.Places
                oldStorePlaces:=store.Places
                duplicate:=p.Symbols[canonical];duplicate.ID=IRSymbolID(len(p.Symbols))
                p.Symbols=append(append([]IRSymbol(nil),p.Symbols...),duplicate)
                f.Locals=append(append([]IRSymbolID(nil),f.Locals...),duplicate.ID)
                f.Places=append([]IRPlace(nil),f.Places...)
                copiedPlace:=originalPlace;copiedPlace.Symbol=duplicate.ID
                copiedID:=f.NewPlace(copiedPlace)
                store.Places=[]IRPlaceID{copiedID}
                if moveDeclare{declare.Symbol=duplicate.ID}
                verifyErr:=verifyTypedIR(p);accepted:=prove()
                if moveDeclare{declare.Symbol=canonical}
                store.Places=oldStorePlaces;p.Symbols,f.Locals,f.Places=oldSymbols,oldLocals,oldPlaces
                if b.locals[f.Instance][obj]!=canonical||verifyErr!=nil||accepted||!prove()||verifyTypedIR(p)!=nil{
                    t.Fatalf("verifier-valid copied same-object physical destination retained source authority (move declaration %t): %v",moveDeclare,verifyErr)
                }
            }
        })
    }
}
