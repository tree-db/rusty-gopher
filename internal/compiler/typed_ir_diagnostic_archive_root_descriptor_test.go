package compiler

import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRArchiveNoCutReceiverDescriptorSource(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const header=`package base
type Cursor struct { data,other []byte; fixed bool }
func New() *Cursor { return &Cursor{} }
`
    const one=`func(c *Cursor) Probe(n int) []byte {
        if n==0{return []byte{}}
        if cap(c.data)<n{if c.fixed{return nil};c.data=make([]byte,n)}
        c.data=c.data[:n]
        return c.data
    }
`
    const two=`func(c *Cursor) Probe(n int) []byte {
        if c.fixed{return c.data}
        if n<0{return nil}
        if cap(c.other)<n{c.other=make([]byte,n)}else{c.other=c.other[:n]}
        return c.other
    }
`
    for _,row:=range []struct{name,method string;pass bool}{
        {"nested",one,true},{"independent_branch_and_field",two,true},
        {"cross_field_resize",strings.Replace(one,"c.data=c.data[:n]","c.data=c.other[:n]",1),false},
        {"extra_scalar_store",strings.Replace(one,"return c.data","c.fixed=false;return c.data",1),false},
        {"receiver_alias",strings.Replace(one,"if n==0","same:=c;_ = same;if n==0",1),false},
        {"explicit_low",strings.Replace(one,"c.data[:n]","c.data[0:n]",1),false},
        {"unproved_return_allocation",strings.Replace(one,"return c.data","return make([]byte,n)",1),false},
        {"unproved_arithmetic_capacity",strings.Replace(one,"make([]byte,n)","make([]byte,n+1)",1),false},
    }{
        t.Run(row.name,func(t *testing.T){
            app:=archiveTestMakeFixture(t,archiveTestVariation{
                base:header+row.method,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){_ = base.New().Probe(0)}\n",
                main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
            work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
            out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
            const root="go.method/v1:example.test/base#Cursor.Probe"
            args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
                "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
                "--archive-admission-focus",root,"--archive-admission-focus-cut-local-ir","--archive-admission-focus-cut-fragment"}
            oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
            log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            oldStderr:=os.Stderr;got:=0
            func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
            if e=log.Close();e!=nil{t.Fatal(e)}
            raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            var reject Reject
            if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different clean no-cut observer stop: %d %s",got,raw)}
            if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private no-cut observer emitted an ordinary project")}
            raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
            var report typedIRDiagnosticReport
            if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
            admission:=report.ArchiveAdmission
            if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||!admission.DiagnosticFocusCutsOnlyStop||
                report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("no-cut source acquired ordinary authority")}
            checked:=admission.DiagnosticCheckedSource
            if checked==nil||!checked.Complete||!checked.CensusOnly{t.Fatal("missing actual independently checked source")}
            focus:=checked.FocusedSourceCalls
            if focus==nil||!focus.CompleteRootCutCensus||focus.Complete||focus.Root!=root||len(focus.Bodies)!=1||len(focus.CutDeclarations)!=0{t.Fatal("different actual no-cut root census")}
            ir:=focus.RootCutLocalIR
            if ir==nil||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority{t.Fatal("different private no-cut scope")}
            if !row.pass{
                if ir.Status!="refused"||ir.Failure==""||ir.ReceiverDescriptor!=nil||ir.Fragment!=nil||len(ir.InstructionRows)!=0{t.Fatal("unsupported no-cut source acquired physical descriptor evidence")};return
            }
            proof:=ir.ReceiverDescriptor
            if ir.Status!="local_ir_checked"||proof==nil||proof.EmissionAuthority||proof.Conditions<2||proof.DescriptorStores!=2||proof.Returns<2||
                len(ir.Calls)!=0||ir.Operations["make"]!=1||ir.Operations["store"]!=2||len(ir.InstructionRows)!=ir.Instructions||ir.Fragment==nil||
                ir.Fragment.Status!="fragment_rendered"||ir.Fragment.Failure!=""||!ir.Fragment.FullRootControl||ir.Fragment.FullGoLayout||ir.Fragment.ApplicationAuthority||ir.Fragment.CutImplementationAuthority||
                len(ir.Fragment.Cuts)!=0||ir.Fragment.CutTraitRust!=""||ir.Fragment.CutTraitSHA256!=""||len(ir.Fragment.Writes)!=2||
                ir.Fragment.RustSHA256!=externalSHA([]byte(ir.Fragment.Rust))||ir.Fragment.TypesRustSHA256!=externalSHA([]byte(ir.Fragment.TypesRust))||
                !strings.Contains(ir.Fragment.Rust,".view(None, Some(")||!strings.Contains(ir.Fragment.Rust,".cap()")||strings.Contains(ir.Fragment.Rust,"RootCuts"){
                t.Fatalf("different actual verified no-cut structural descriptor IR: %+v",ir)
            }
            // The emitter already joined the actual physical CFG;
            // mutate a copy of that independently qualified output
            // and retain its exact expected direct arm statements.
            frag:=ir.Fragment
            if len(proof.Rows)==0||proof.Rows[0].Block==0{t.Fatal("missing actual source-ordered descriptor entry")}
            entry:=proof.Rows[0].Block
            dispatch,outside,e:=typedIRFocusedRootCutDispatchLines(frag.Rust,ir.Blocks,entry);if e!=nil{t.Fatal(e)}
            predicates:=map[IRValueID]bool{}
            for _,row:=range proof.Rows{if row.Role=="conditional_branch"{
                if row.Value==0||predicates[row.Value]{t.Fatal("different actual descriptor branch predicate roster")}
                predicates[row.Value]=true
            }}
            if len(predicates)!=proof.Conditions{t.Fatal("different actual descriptor predicate count")}
            expected:=map[IRBlockID][]string{}
            expectedOutside:=[]string{}
            for _,line:=range outside{if line.code!=""{expectedOutside=append(expectedOutside,line.raw)}}
            branch,store,constant,makeValue,viewValue,emptyValue:="","","","","",""
            for id,lines:=range dispatch{for _,line:=range lines{
                if line.code==""{continue}
                expected[id]=append(expected[id],line.raw)
                if branch==""&&strings.HasPrefix(line.code,"pc = if "){branch=line.raw}
                if store==""&&strings.Contains(line.code,".store("){store=line.raw}
                if constant==""&&strings.HasPrefix(line.code,"t_")&&strings.HasSuffix(line.code," = (0i64);"){constant=line.raw}
                if makeValue==""&&strings.HasPrefix(line.code,"t_")&&strings.Contains(line.code," = crate::go_memory::Slice::make("){makeValue=line.raw}
                if viewValue==""&&strings.HasPrefix(line.code,"t_")&&strings.Contains(line.code,".view(None, Some("){viewValue=line.raw}
                if emptyValue==""&&strings.Contains(line.code,"let __rg_composite:"){emptyValue=line.raw}
            }}
            if branch==""||store==""||constant==""||makeValue==""||viewValue==""||(row.name=="nested"&&emptyValue==""){t.Fatal("missing actual descriptor full-arm adversarial source")}
            if e=typedIRFocusedRootDescriptorDispatchProof(frag.Rust,frag.RustSHA256,ir.Blocks,entry,expected,expectedOutside);e!=nil{t.Fatal(e)}
            initialPC:=fmt.Sprintf("let mut pc: u32 = %d;",entry)
            alt:=IRBlockID(1);if alt==entry{alt=2}
            if int(alt)>ir.Blocks||strings.Count(frag.Rust,initialPC)!=1{t.Fatal("missing exact descriptor dispatch entry control")}
            comparison,inverse:="",""
            for _,op:=range ir.InstructionRows{if op.Op=="binary"&&len(op.Results)==1&&predicates[op.Results[0]]&&len(op.Inputs)==2{
                opposite:=map[string]string{"<":">=","<=":">",">":"<=",">=":"<","==":"!=","!=":"=="}[op.Token]
                if opposite==""{t.Fatal("different actual checked branch comparison")}
                if comparison==""||op.Token=="<"{
                    comparison=fmt.Sprintf("t_%d = (t_%d %s t_%d);",op.Results[0],op.Inputs[0],op.Token,op.Inputs[1])
                    inverse=fmt.Sprintf("t_%d = (t_%d %s t_%d);",op.Results[0],op.Inputs[0],opposite,op.Inputs[1])
                }
            }}
            if comparison==""||strings.Count(frag.Rust,comparison)!=1{t.Fatal("missing actual exact branch comparison source control")}
            head,rest,ok:=strings.Cut(branch," { ");if !ok{t.Fatal("different actual branch syntax")}
            yes,rest,ok:=strings.Cut(rest," } else { ");if !ok{t.Fatal("different actual branch target syntax")}
            no,ok:=strings.CutSuffix(rest," };");if !ok||yes==no{t.Fatal("different actual branch target values")}
            replace:=func(from,to string)string{
                t.Helper()
                if strings.Count(frag.Rust,from)!=1||from==to{t.Fatal("missing unique actual copied descriptor source")}
                return strings.Replace(frag.Rust,from,to,1)
            }
            nilValue:=func(line string)string{lhs,_,ok:=strings.Cut(line," = ");if !ok{t.Fatal("different actual descriptor assignment syntax")};return lhs+" = <crate::go_memory::Slice<u8>>::default();"}
            altered:=[]string{
                replace(branch,"\"extra\"\n"+branch),
                replace(branch,"// extra\n"+branch),
                typedIRRootCutMoveWildcardFirst(t,frag.Rust),
                replace(branch,head+" { "+no+" } else { "+yes+" };"),
                replace(store,"if false {\n"+store+"\n}"),
                replace(initialPC,fmt.Sprintf("let mut pc: u32 = %d;",alt)),
                replace(comparison,inverse),
                replace(constant,strings.Replace(constant,"(0i64)","(1i64)",1)),
                replace(branch,"continue;\n"+branch),
                replace(makeValue,nilValue(makeValue)),
                replace(viewValue,nilValue(viewValue)),
                replace(constant,"/*\n"+constant+"\n*/"),
            }
            altered=append(altered,typedIRRootCutMalformedDelimiters(t,frag.Rust)...)
            if emptyValue!=""{altered=append(altered,replace(emptyValue,nilValue(emptyValue)))}
            for _,line:=range expectedOutside{
                if strings.HasPrefix(line,"let mut v_")&&strings.Contains(line," = crate::go_memory::Place::new(v_"){
                    lhs,_,ok:=strings.Cut(line," = ");if !ok{t.Fatal("missing actual parameter prelude syntax")}
                    altered=append(altered,replace(line,lhs+" = crate::go_memory::Place::new(Default::default());"))
                    break
                }
            }
            for _,changed:=range altered{
                if changed==frag.Rust||typedIRFocusedRootDescriptorDispatchProof(changed,externalSHA([]byte(changed)),ir.Blocks,entry,expected,expectedOutside)==nil{
                    t.Fatal("recomputed changed descriptor full-arm source retained authority")
                }
                if e=typedIRFocusedRootDescriptorDispatchProof(frag.Rust,frag.RustSHA256,ir.Blocks,entry,expected,expectedOutside);e!=nil{t.Fatal("restored exact descriptor source refused",e)}
            }
            if _,e=typedIRFocusedRootDescriptorRecordProof(frag.TypesRust,frag.TypesRustSHA256,frag.Records);e!=nil{t.Fatal(e)}
            omitted:=""
            for _,record:=range frag.Records{for _,field:=range record.Fields{if omitted==""&&field.RustName!=""{
                omitted="    pub "+field.RustName+": "+field.RustType+",\n"
            }}}
            if omitted==""||strings.Count(frag.TypesRust,omitted)!=1{t.Fatal("missing exact actual projected field omission control")}
            changedTypes:=strings.Replace(frag.TypesRust,omitted,"",1)
            if _,e=typedIRFocusedRootDescriptorRecordProof(changedTypes,externalSHA([]byte(changedTypes)),frag.Records);e==nil{
                t.Fatal("omitted projected field with recomputed module digest retained authority")
            }
            if row.name=="nested"{typedIRNeutralDescriptorInitialBytes(t,work,header+row.method,frag)}
        })
    }
}

func TestTypedIRArchiveNoCutReceiverDescriptorPhysicalIdentity(t *testing.T){
    const source=`package main
type Cache struct { data []byte }
func(c *Cache) probe(want,alloc int) []byte {
    if cap(c.data)<want { c.data=make([]byte,alloc) }
    c.data=c.data[:want]
    return c.data
}
func main(){var c Cache;_ = c.probe(2,3)}
`
    p:=diagnosticCheckedCommand(t,source)
    p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
    binding,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,binding);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,x:=range p.Functions{if p.Symbols[x.Symbol].Name=="probe"{if f!=nil{t.Fatal("different unique actual source method")};f=x}}
    if f==nil||f.Body==nil||f.File==0||int(f.File)>=len(p.Files){t.Fatal("missing actual checked ordinary descriptor method")}
    pkg,file:=p.SourcePackage(f.Package),p.Files[f.File]
    obj,ok:=pkg.Info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("missing actual checked method object")}
    l:=&typedIRLoader{c:p.Compiler};budget:=&typedIRArchiveFocusBudget{}
    raw:=typedIRArchiveDiagnosticPhysicalFile{logical:file.Path,raw:file.Source};hash:=externalSHA(raw.raw)
    declaration,e:=typedIRArchiveDiagnosticSourceDeclarationWithReceipt(l,pkg,file.AST,raw,f.Decl,pkg.ImportPath,hash,budget.spendHash,budget.typeText)
    if e!=nil{t.Fatal(e)}
    root:=&typedIRArchiveFocusDecl{owner:pkg,file:file.AST,decl:f.Decl,origin:obj,raw:raw,fileSHA:hash,row:declaration}
    sig,owner,e:=typedIRArchiveFocusLocalSignature(root);if e!=nil{t.Fatal(e)}
    focus:=&typedIRArchiveDiagnosticFocusedCalls{Root:declaration.ID,Bodies:[]typedIRArchiveDiagnosticSourceDeclaration{declaration},RootCutsOnly:true,CompleteRootCutCensus:true,Status:"complete_root_cut_census"}
    ast.Inspect(f.Body,func(n ast.Node)bool{
        call,ok:=n.(*ast.CallExpr);if !ok{return true}
        id,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok||pkg.Info.Uses[id]!=types.Universe.Lookup(id.Name){t.Fatal("different actual builtin")}
        sp:=p.SpanNode(call)
        focus.Sites=append(focus.Sites,typedIRArchiveDiagnosticFocusedCall{Site:typedIRArchiveDiagnosticSourceCall{Owner:declaration.ID,Kind:"builtin",Invocation:"call",Name:id.Name,GoFile:raw.logical,GoSHA256:hash,Start:sp.Start,End:sp.End,SHA256:externalSHA(raw.raw[sp.Start:sp.End])}})
        return true
    })
    plan:=&typedIRArchiveFocusRootCutPlan{fields:map[*ast.SelectorExpr]typedIRArchiveRootCutField{},calls:map[*ast.CallExpr]typedIRArchiveRootCutCall{}}
    sourcePlan,e:=typedIRArchiveRootDescriptorSourcePlan(l,root,focus,sig,owner,plan,budget);if e!=nil{t.Fatal(e)}
    fields:=map[IRPlaceID]typedIRArchiveRootCutField{}
    for _,pl:=range f.Places[1:]{if pl.Kind==IRPlaceField{for expr,row:=range plan.fields{if p.SpanNode(expr)==pl.Span{fields[pl.ID]=row}}}}
    points:=func()map[IRValueID]typedIRArchiveRootCutProducer{
        pts:=map[IRValueID]typedIRArchiveRootCutProducer{}
        for _,b:=range f.Blocks[1:]{for i,op:=range b.Instrs{for _,v:=range op.Results{pts[v]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:i}}}}
        return pts
    }
    prove:=func()error{_,e:=sourcePlan.physical(p,f,points(),fields,&typedIRArchiveFocusBudget{});return e}
    if e=prove();e!=nil{t.Fatal(e)}
    var compare,makeOp *IRInstr
    for j:=1;j<len(f.Blocks);j++{for i:=range f.Blocks[j].Instrs{
        op:=&f.Blocks[j].Instrs[i]
        if op.Op==IRBinary&&op.Token==token.LSS{compare=op}
        if op.Op==IRMake{makeOp=op}
    }}
    if compare==nil||makeOp==nil||len(makeOp.Inputs)!=1{t.Fatal("missing actual capacity guard/allocation")}
    compare.Token=token.GTR
    verifyErr,proofErr:=verifyTypedIR(p),prove()
    compare.Token=token.LSS
    if verifyErr!=nil||proofErr==nil||prove()!=nil{t.Fatal("verifier-valid opposite cap guard accepted",verifyErr,proofErr)}
    prod:=points()[makeOp.Inputs[0]].op
    if prod.Op!=IRLoad||len(prod.Places)!=1||len(f.Params)!=2{t.Fatal("missing actual allocation size sample")}
    pl:=&f.Places[prod.Places[0]];before:=pl.Symbol
    if before!=f.Params[1]{t.Fatal("different original sampled allocation formal")}
    pl.Symbol=f.Params[0]
    verifyErr,proofErr=verifyTypedIR(p),prove()
    pl.Symbol=before
    if verifyErr!=nil||proofErr==nil||prove()!=nil||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid same-type wrong sampled size accepted",verifyErr,proofErr)}
}
