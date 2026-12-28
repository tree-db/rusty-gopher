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

func TestTypedIRArchiveRootCutLocalIR(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const source=`package base
type frame struct {Index int}
type state struct {n int}
func (s *state) adjust(index int){s.n=index}
type Cursor struct{stack []frame; active bool; state state}
func (c *Cursor) load(){c.active=false}
func (c *Cursor) Advance(){
    if !c.active{return}
    if len(c.stack)==0{return}
    top:=&c.stack[len(c.stack)-1]
    top.Index++
    c.state.adjust(top.Index)
    c.load()
}
func New() *Cursor {return &Cursor{}}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{
        base:source,
        middle:"package middle\nimport \"example.test/base\"\nfunc Value() {base.New().Advance()}\n",
        main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n",
    })
    const root="go.method/v1:example.test/base#Cursor.Advance"
    const adjust="go.method/v1:example.test/base#state.adjust"
    const load="go.method/v1:example.test/base#Cursor.load"
    for _,probe:=range []struct{name,mode string; local,fragment bool}{{"cuts","--archive-admission-focus-cuts-only",false,false},{"ir","--archive-admission-focus-cut-local-ir",true,false},{"fragment","--archive-admission-focus-cut-local-ir",true,true}}{
        t.Run(probe.name,func(t *testing.T){
            work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
            out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
            args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
                "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
                "--archive-admission-focus",root,probe.mode}
            if probe.fragment{args=append(args,"--archive-admission-focus-cut-fragment")}
            oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
            log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            oldStderr:=os.Stderr;got:=0
            func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
            if e=log.Close();e!=nil{t.Fatal(e)}
            raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            var reject Reject
            if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different clean opt-in stop: %d %s",got,raw)}
            if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("clean root cut emitted a project")}
            raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
            var report typedIRDiagnosticReport
            if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
            admission:=report.ArchiveAdmission
            if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||admission.DiagnosticFocus!=root||
                admission.DiagnosticFocusCutsOnly==probe.local||admission.DiagnosticFocusCutLocalIR!=probe.local||admission.DiagnosticFocusCutFragment!=probe.fragment||!admission.DiagnosticFocusCutsOnlyStop||
                admission.DiagnosticLocalBody||admission.DiagnosticLocalFragment||report.NormalFailure!=reject||report.Stage!="source"||
                report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("clean root cut obtained ordinary graph or emission authority")}
            for _,m:=range admission.Modules{if m.Status!="manifest_authenticated"{t.Fatal("clean fixture did not authenticate module",m.Status)}}
            for _,p:=range admission.Packages{if p.Status!="source_preflight_checked"{t.Fatal("clean fixture had an ordinary preflight refusal",p.Status)}}
            checked:=admission.DiagnosticCheckedSource
            if checked==nil||!checked.Complete||!checked.CensusOnly||checked.SourceCalls!=nil||checked.SourceReferences!=nil||checked.StartupRoots!=nil{t.Fatal("clean stop omitted exact independent checked source")}
            focus:=checked.FocusedSourceCalls
            if focus==nil||!focus.RootCutsOnly||focus.Complete||!focus.CompleteRootCutCensus||focus.Status!="complete_root_cut_census"||focus.Failure!=""||focus.LocalBody!=nil||
                focus.RootCutLocalIRRequested!=probe.local||focus.RootCutFragmentRequested!=probe.fragment||len(focus.Bodies)!=1||focus.Bodies[0].ID!=root||len(focus.Sites)!=4||len(focus.CutDeclarations)!=2{t.Fatalf("different checked root cut census: %+v",focus)}
            byID:=map[string]typedIRArchiveDiagnosticSourceDeclaration{}
            for _,row:=range focus.CutDeclarations{byID[row.ID]=row}
            if byID[adjust].Signature!="func(index int)"||byID[load].Signature!="func()"{t.Fatalf("different actual checked cut signatures: %+v",byID)}
            if !probe.local{if focus.RootCutLocalIR!=nil{t.Fatal("cuts-only acquired private IR")};return}
            ir:=focus.RootCutLocalIR
            if ir==nil||ir.Status!="local_ir_checked"||ir.Root!=root||ir.Declaration==nil||*ir.Declaration!=focus.Bodies[0]||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority||
                ir.Alias==nil||len(ir.Calls)!=2||ir.Operations["store"]<2||ir.Operations["method_ref"]!=2||len(ir.Fields)<5||len(ir.InstructionRows)!=ir.Instructions||
                len(ir.ValueRows)!=ir.Values||len(ir.PlaceRows)!=ir.Places{t.Fatalf("different actual verified private root IR: %+v",ir)}
            for _,call:=range ir.Calls{if call.Declaration!=byID[call.Site.Target]||call.Instance==0||call.Symbol==0||call.MethodValue==0||call.ReceiverValue==0{t.Fatal("unproved checked cut physical ABI")}}
            if !probe.fragment{if ir.Fragment!=nil{t.Fatal("IR-only acquired fragment")};return}
            frag:=ir.Fragment
            if frag==nil||frag.Status!="fragment_rendered"||!frag.FullRootControl||frag.FullGoLayout||frag.CutImplementationAuthority||frag.ApplicationAuthority||
                len(frag.Records)==0||len(frag.Cuts)!=2||len(frag.Writes)!=1||frag.RustSHA256!=externalSHA([]byte(frag.Rust))||frag.TypesRustSHA256!=externalSHA([]byte(frag.TypesRust))||frag.CutTraitSHA256!=externalSHA([]byte(frag.CutTraitRust)){
                t.Fatalf("different actual private generated root fragment: %+v",frag)
            }
            for _,cut:=range frag.Cuts{if !cut.NeedsIndependentImplementation||cut.Receiver==nil||cut.Calls!=1{t.Fatal("different checked private cut trait")}}
            compileWork:=filepath.Join(work,"neutral compile workspace with spaces")
            if e:=os.Mkdir(compileWork,0700);e!=nil{t.Fatal(e)}
            compileNeutralArchiveRootCutFragment(t,compileWork,frag)
        })
    }
}

func TestTypedIRArchiveRootCutArgumentIdentity(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
    archiveTestProfile(t)
    const source=`package main
func sink(a,b []byte){println(len(a),len(b))}
func probe(left,right []byte){sink(left,right)}
func main(){var left,right []byte;probe(left,right)}
`
    p:=diagnosticCheckedCommand(t,source)
    p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
    binding,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,binding);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{
        if p.Symbols[candidate.Symbol].Name=="probe"{
            if f!=nil{t.Fatal("different actual root")};f=candidate
        }
    }
    if f==nil||f.Decl==nil||f.Body==nil{t.Fatal("missing actual checked root")}
    info:=p.SourcePackage(f.Package).Info
    var call *ast.CallExpr
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if x,ok:=n.(*ast.CallExpr);ok{if call!=nil{t.Fatal("unexpected second call")};call=x}
        return true
    })
    if call==nil||len(call.Args)!=2{t.Fatal("different actual original cut call")}
    target,ok:=info.Uses[ast.Unparen(call.Fun).(*ast.Ident)].(*types.Func);if !ok||target.Name()!="sink"{t.Fatal("missing checked direct target")}
    var cut *IRInstr;var block IRBlockID;at:=-1
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for j:=1;j<len(f.Blocks);j++{
        b:=&f.Blocks[j]
        for i:=range b.Instrs{
            op:=&b.Instrs[i]
            if op.Op==IRCall&&op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Object==target{
                if op.Span!=p.SpanNode(call){t.Fatal("different actual direct target physical source span")}
                if cut!=nil{t.Fatal("different actual cut instruction")};cut,block,at=op,b.ID,i
            }
            for _,v:=range op.Results{if _,found:=points[v];found{t.Fatal("repeated checked SSA result")};points[v]=typedIRArchiveRootCutProducer{op:*op,block:b.ID,index:i}}
        }
    }
    if cut==nil||len(cut.Inputs)!=2||cut.Inputs[0]==cut.Inputs[1]{t.Fatal("missing actual same-type cut operands")}
    prove:=func()bool{
        after:=-1
        for j,arg:=range call.Args{
            var e error
            after,e=typedIRArchiveRootCutArgument(p,f,info,arg,cut.Inputs[j],points,nil,block,after,at)
            if e!=nil{return false}
        }
        return true
    }
    if !prove(){t.Fatal("actual direct source arguments failed independent identity check")}
    saved:=cut.Inputs
    cut.Inputs=[]IRValueID{saved[1],saved[0]}
    verifyErr:=verifyTypedIR(p)
    accepted:=prove()
    cut.Inputs=saved
    if verifyErr!=nil||accepted||!prove()||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid equal-type cut swap was not independently refused and restored",verifyErr)}
}

func TestTypedIRArchiveRootCutAliasOperatorIdentity(t *testing.T){
    const source=`package main
type Frame struct{ Index int }
type Cursor struct{ stack []Frame }
func (c *Cursor) next(){ top:=&c.stack[len(c.stack)-1];top.Index++ }
func main(){ c:=Cursor{stack:make([]Frame,2)};c.next() }
`
    p:=diagnosticCheckedCommand(t,source)
    p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,fn:=range p.Functions{if p.Symbols[fn.Symbol].Name=="next"{if f!=nil{t.Fatal("ambiguous actual method")};f=fn}}
    if f==nil||f.Body==nil{t.Fatal("missing actual lowered method")}
    info:=p.SourcePackage(f.Package).Info
    var index *ast.IndexExpr
    fieldNodes:=map[IRSpan]*ast.SelectorExpr{}
    ast.Inspect(f.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.IndexExpr:if index!=nil{t.Fatal("ambiguous source index")};index=x
        case *ast.SelectorExpr:
            if sel:=info.Selections[x];sel!=nil&&sel.Kind()==types.FieldVal{fieldNodes[p.SpanNode(x)]=x}
        }
        return true
    })
    if index==nil{t.Fatal("missing original source index")}
    fields:=map[IRPlaceID]typedIRArchiveRootCutField{}
    var indexPlace IRPlaceID
    for _,pl:=range f.Places[1:]{
        if pl.Kind==IRPlaceField{
            x:=fieldNodes[pl.Span];if x==nil{t.Fatal("different actual field source")}
            sel:=info.Selections[x];field:=sel.Obj().(*types.Var)
            fields[pl.ID]=typedIRArchiveRootCutField{expr:x,ordinal:sel.Index()[0],field:field}
        }
        if pl.Kind==IRPlaceIndex&&pl.Span==p.SpanNode(index){if indexPlace!=0{t.Fatal("ambiguous actual alias index")};indexPlace=pl.ID}
    }
    if indexPlace==0{t.Fatal("missing actual index place")}
    indexValue:=f.Places[indexPlace].Index
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    var indexOp *IRInstr;var address typedIRArchiveRootCutProducer
    for j:=1;j<len(f.Blocks);j++{block:=&f.Blocks[j];for i:=range block.Instrs{
        op:=&block.Instrs[i];pt:=typedIRArchiveRootCutProducer{op:*op,block:block.ID,index:i}
        for _,id:=range op.Results{points[id]=pt;if id==indexValue{indexOp=op}}
        if op.Op==IRAddress&&len(op.Places)==1&&op.Places[0]==indexPlace{address=pt}
    }}
    if indexOp==nil||indexOp.Op!=IRBinary||indexOp.Token!=token.SUB||address.op.Op!=IRAddress{t.Fatal("missing actual index subtraction/address")}
    prove:=func()error{return typedIRArchiveRootCutAliasIndex(p,f,info,index,indexPlace,points,fields,address)}
    if e=prove();e!=nil{t.Fatal("actual canonical last-element index",e)}
    saved:=indexOp.Token;indexOp.Token=token.ADD
    before:=points[indexValue];wrong:=before;wrong.op=*indexOp;points[indexValue]=wrong
    verifyErr:=verifyTypedIR(p);accepted:=prove()==nil
    indexOp.Token=saved;points[indexValue]=before
    if verifyErr!=nil||accepted||prove()!=nil||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid changed alias operator not refused/restored",verifyErr)}
    // The field receiver must read the exact initialized checked alias
    // slot, not a duplicate same-object local or a pre-initialization load.
    var assign *ast.AssignStmt
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if a,ok:=n.(*ast.AssignStmt);ok&&a.Tok==token.DEFINE&&len(a.Rhs)==1{if x,ok:=ast.Unparen(a.Rhs[0]).(*ast.UnaryExpr);ok&&x.Op==token.AND{assign=a}}
        return true
    })
    if assign==nil||len(assign.Lhs)!=1{t.Fatal("missing exact original alias definition")}
    def,ok:=assign.Lhs[0].(*ast.Ident);if !ok{t.Fatal("different actual alias source")}
    object,ok:=info.Defs[def].(*types.Var);if !ok{t.Fatal("missing actual checked alias object")}
    addr,ok:=ast.Unparen(assign.Rhs[0]).(*ast.UnaryExpr);if !ok{t.Fatal("missing actual address expression")}
    alias:=&typedIRArchiveRootCutAlias{local:object,index:index,address:addr,assign:assign}
    freshPoints:=func()map[IRValueID]typedIRArchiveRootCutProducer{
        rows:=map[IRValueID]typedIRArchiveRootCutProducer{}
        for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{for _,id:=range op.Results{rows[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j}}}}
        return rows
    }
    storage:=func()error{return typedIRArchiveRootCutAliasStorage(p,f,alias,address.op.Results[0],freshPoints())}
    if e=storage();e!=nil{t.Fatal("actual exact initialized alias storage",e)}
    var loaded typedIRArchiveRootCutProducer;var initialized typedIRArchiveRootCutProducer
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        if len(op.Places)!=1{continue};pl:=f.Places[op.Places[0]]
        if pl.Kind!=IRPlaceSymbol||pl.Symbol==0||p.Symbols[pl.Symbol].Object!=object{continue}
        row:=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j}
        if op.Op==IRLoad{if loaded.block!=0{t.Fatal("different sole actual alias receiver load")};loaded=row}
        if op.Op==IRStore&&len(op.Inputs)==1&&op.Inputs[0]==address.op.Results[0]{initialized=row}
    }}
    if loaded.block==0||initialized.block!=loaded.block||initialized.index>=loaded.index{t.Fatal("different actual alias initialization/sample chronology")}
    place:=&f.Places[loaded.op.Places[0]];oldPlace:=*place
    oldSymbols,oldLocals:=p.Symbols,f.Locals
    duplicate:=p.Symbols[place.Symbol];duplicate.ID=IRSymbolID(len(oldSymbols))
    p.Symbols=append(append([]IRSymbol{},oldSymbols...),duplicate);f.Locals=append(append([]IRSymbolID{},oldLocals...),duplicate.ID)
    place.Symbol=duplicate.ID
    ordinary:=verifyTypedIR(p);bad:=storage();*place=oldPlace;p.Symbols=oldSymbols;f.Locals=oldLocals
    if ordinary!=nil||bad==nil{t.Fatal("different verifier-valid duplicate same-object alias load",ordinary,bad)}
    original:=f.Blocks[loaded.block].Instrs
    moved:=append([]IRInstr{},original[:initialized.index]...)
    moved=append(moved,original[loaded.index]);moved=append(moved,original[initialized.index:loaded.index]...)
    moved=append(moved,original[loaded.index+1:]...)
    f.Blocks[loaded.block].Instrs=moved;ordinary=verifyTypedIR(p);bad=storage();f.Blocks[loaded.block].Instrs=original
    if ordinary!=nil||bad==nil||verifyTypedIR(p)!=nil||storage()!=nil{t.Fatal("different verifier-valid alias pre-initialization load control",ordinary,bad)}
}

func TestTypedIRArchiveRootCutFinalDeclarationBudget(t *testing.T){
    actual:=diagnosticCheckedCommand(t,"package main\nfunc probe(v int) int{return v+1}\nfunc main(){println(probe(0))}\n")
    owner:=actual.SourcePackage(1);origin:=diagnosticOrigin(t,actual,"probe")
    if owner==nil||len(owner.Files)!=1||len(actual.Files)!=2{t.Fatal("different actual checked root budget owner")}
    file:=owner.Files[0];var decl *ast.FuncDecl
    for _,node:=range file.Decls{if d,ok:=node.(*ast.FuncDecl);ok&&owner.Info.Defs[d.Name]==origin{decl=d}}
    if decl==nil||decl.Body==nil{t.Fatal("missing actual checked budget root declaration")}
    raw:=typedIRArchiveDiagnosticPhysicalFile{actual.Files[1].Path,actual.Files[1].Source}
    l:=&typedIRLoader{c:actual.Compiler}
    row,e:=typedIRArchiveDiagnosticSourceDeclarationFor(l,owner,file,raw,decl,owner.ImportPath)
    if e!=nil{t.Fatal("actual checked budget declaration",e)}
    root:=&typedIRArchiveFocusDecl{owner:owner,file:file,decl:decl,origin:origin,raw:raw,fileSHA:row.GoSHA256,row:row}
    // The whole file passes; independent declaration/body hashes or the
    // checked source signature exhaust the remaining budget.
    declBytes:=row.End-row.Start
    bodyBytes:=int(decl.Body.End()-decl.Body.Pos())
    if declBytes<=1||bodyBytes<=1{t.Fatal("different actual budget source extent")}
    for _,probe:=range []struct{name,reason string;budget typedIRArchiveFocusBudget;charged int}{
        {"declaration","focused checked source hash bytes exceed bound",typedIRArchiveFocusBudget{hashBytes:typedIRArchiveFocusHashMax-len(raw.raw)-declBytes+1},len(raw.raw)},
        {"body","focused checked source hash bytes exceed bound",typedIRArchiveFocusBudget{hashBytes:typedIRArchiveFocusHashMax-len(raw.raw)-declBytes-bodyBytes+1},len(raw.raw)+declBytes},
        {"signature","focused checked type display exceeds bound",typedIRArchiveFocusBudget{typeBytes:typedIRArchiveFocusTypeBudgetMax-1},len(raw.raw)+declBytes},
    }{
        t.Run(probe.name,func(t *testing.T){
            before:=probe.budget.hashBytes
            if e:=typedIRFocusedRootCutFinalDeclaration(l,root,&probe.budget);e==nil||e.Error()!=probe.reason||
                probe.budget.hashBytes-before!=probe.charged{t.Fatalf("different actual budget refusal or charging: %v",e)}
        })
    }
    if e=typedIRFocusedRootCutFinalDeclaration(l,root,&typedIRArchiveFocusBudget{});e!=nil{t.Fatal("actual adequate-budget root recheck",e)}
    root.row.Signature+=" changed"
    e=typedIRFocusedRootCutFinalDeclaration(l,root,&typedIRArchiveFocusBudget{})
    root.row=row
    if e==nil||!strings.Contains(e.Error(),"same final physical original root declaration")||
        typedIRFocusedRootCutFinalDeclaration(l,root,&typedIRArchiveFocusBudget{})!=nil{t.Fatal("different actual declaration mismatch/refusal restore",e)}
}

func TestTypedIRArchiveRootCutDirectErrorCompile(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const source=`package base
type Cursor struct { value int }
func check(v int) error {return nil}
func (c *Cursor) Advance(){
    err:=check(c.value)
    if err!=nil{panic("private crate::fake::literal")}
    c.value=1
}
func New() *Cursor {return &Cursor{}}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{
        base:source,
        middle:"package middle\nimport \"example.test/base\"\nfunc Value() {base.New().Advance()}\n",
        main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n",
    })
    const root="go.method/v1:example.test/base#Cursor.Advance"
    const cut="go.func/v1:example.test/base#check"
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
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
    if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different clean opt-in stop: %d %s",got,raw)}
    if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("neutral direct cut emitted a project")}
    raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
    var report typedIRDiagnosticReport
    if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
    admission:=report.ArchiveAdmission
    if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticFocusCutsOnlyStop||
        !admission.DiagnosticFocusCutLocalIR||!admission.DiagnosticFocusCutFragment||report.Stage!="source"||report.GraphState!="not_built"||
        len(report.Functions)!=0||len(report.OverrideCandidates)!=0||report.NormalFailure!=reject{t.Fatal("neutral direct cut acquired ordinary authority")}
    checked:=admission.DiagnosticCheckedSource
    if checked==nil||!checked.Complete||!checked.CensusOnly{t.Fatal("missing neutral checked source")}
    focus:=checked.FocusedSourceCalls
    if focus==nil||!focus.CompleteRootCutCensus||focus.Complete||focus.Status!="complete_root_cut_census"||len(focus.Sites)!=2||
        len(focus.CutDeclarations)!=1||focus.CutDeclarations[0].ID!=cut||focus.CutDeclarations[0].Signature!="func(v int) error"{t.Fatalf("different direct checked function census: %+v",focus)}
    ir:=focus.RootCutLocalIR
    if ir==nil||ir.Status!="local_ir_checked"||ir.Root!=root||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority||
        ir.Operations["is_nil"]!=1||ir.Operations["method_ref"]!=0||len(ir.Calls)!=1||ir.Calls[0].Declaration.ID!=cut||ir.Calls[0].MethodValue!=0{
        t.Fatalf("different actual neutral direct/error IR: %+v",ir)
    }
    frag:=ir.Fragment
    if frag==nil||frag.Status!="fragment_rendered"||!frag.FullRootControl||frag.FullGoLayout||frag.ApplicationAuthority||frag.CutImplementationAuthority||
        !frag.ErrorNilnessOnly||frag.ExplicitUnsupportedPanicEdges!=1||len(frag.Cuts)!=1||len(frag.Writes)!=1||
        frag.Cuts[0].Receiver!=nil||frag.Cuts[0].Calls!=1||len(frag.Cuts[0].Results)!=1||
        frag.Cuts[0].Results[0].RustType!="crate::go_root_cut_abi::RootCutError"||!frag.Cuts[0].NeedsIndependentImplementation||
        !strings.Contains(frag.Rust,".is_nil()")||!strings.Contains(frag.Rust,"unsupported private checked Go panic edge"){
        t.Fatalf("different direct error/panic/field-write source fragment: %+v",frag)
    }
    compileWork:=filepath.Join(work,"neutral direct error compile workspace with spaces")
    if e=os.Mkdir(compileWork,0700);e!=nil{t.Fatal(e)}
    compileNeutralArchiveRootCutFragment(t,compileWork,frag)
}

func TestTypedIRArchiveRootCutArrayEqualityProjectionCompile(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const source=`package base
type Item struct{ X,Y int }
type Cursor struct{ A,B [1]Item; Items []Item; opaque *Cursor }
func (c *Cursor) observe(equal bool,x int){}
func (c *Cursor) Advance(){
    top:=&c.Items[len(c.Items)-1]
    equal:=c.A==c.B
    c.observe(equal,top.X)
}
func New() *Cursor{return &Cursor{}}
`
    named:=strings.Replace(source,"type Cursor struct{ A,B [1]Item; Items []Item; opaque *Cursor }","type NamedArray [1]Item\ntype Cursor struct{ A NamedArray; B [1]Item; Items []Item; opaque *Cursor }",1)
    named=strings.Replace(named,"package base\n","package base\nimport \"fmt\"\n",1)
    named=strings.Replace(named,"func (c *Cursor) observe(equal bool,x int){}","func (c *Cursor) observe(equal bool,x int){fmt.Printf(\"%t|%d\\n\",equal,x)}",1)
    empty:=strings.Replace(source,"A,B [1]Item","A,B [0]Item",1)
    empty=strings.Replace(empty,"package base\n","package base\nimport \"fmt\"\n",1)
    empty=strings.Replace(empty,"func (c *Cursor) observe(equal bool,x int){}","func (c *Cursor) observe(equal bool,x int){fmt.Printf(\"%t|%d\\n\",equal,x)}",1)
    for _,row:=range []struct{name,source string;runtime,empty bool}{{"same-array",source,false,false},{"named-and-unnamed",named,true,false},{"empty-array",empty,true,true}}{
        t.Run(row.name,func(t *testing.T){typedIRArchiveRootCutArrayEqualityProjectionProbe(t,row.source,row.runtime,row.empty)})
    }
}
func typedIRArchiveRootCutArrayEqualityProjectionProbe(t *testing.T,source string,native,empty bool){
    t.Helper()
    app:=archiveTestMakeFixture(t,archiveTestVariation{
        base:source,
        middle:"package middle\nimport \"example.test/base\"\nfunc Value() {base.New().Advance()}\n",
        main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n",
    })
    const root="go.method/v1:example.test/base#Cursor.Advance"
    const cut="go.method/v1:example.test/base#Cursor.observe"
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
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
    if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different clean opt-in stop: %d %s",got,raw)}
    if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("neutral direct cut emitted a project")}
    raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
    var report typedIRDiagnosticReport
    if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
    admission:=report.ArchiveAdmission
    if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticFocusCutsOnlyStop||
        !admission.DiagnosticFocusCutLocalIR||!admission.DiagnosticFocusCutFragment||report.Stage!="source"||report.GraphState!="not_built"||
        len(report.Functions)!=0||len(report.OverrideCandidates)!=0||report.NormalFailure!=reject{t.Fatal("neutral direct cut acquired ordinary authority")}
    checked:=admission.DiagnosticCheckedSource
    if checked==nil||!checked.Complete||!checked.CensusOnly{t.Fatal("missing neutral checked source")}
    focus:=checked.FocusedSourceCalls
    if focus==nil||!focus.CompleteRootCutCensus||focus.Complete||focus.Status!="complete_root_cut_census"||
        len(focus.CutDeclarations)!=1||focus.CutDeclarations[0].ID!=cut{t.Fatalf("different actual checked array equality cut census: %+v",focus)}
    ir:=focus.RootCutLocalIR
    if ir==nil||ir.Status!="local_ir_checked"||ir.Root!=root||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority||
        ir.Alias==nil||len(ir.Calls)!=1||ir.Calls[0].Declaration.ID!=cut{t.Fatalf("different actual checked array equality root: %+v",ir)}
    frag:=ir.Fragment
    if frag==nil||frag.Status!="fragment_rendered"||!frag.FullRootControl||frag.FullGoLayout||frag.ApplicationAuthority||frag.CutImplementationAuthority||
        len(frag.Cuts)!=1||len(frag.Writes)!=0{t.Fatalf("different actual generated array equality projection: %+v",frag)}
    itemCount,cursorCount:=0,0
    for _,row:=range frag.Records{
        if row.GoType=="example.test/base.Cursor"{
            cursorCount++
            if row.Disposition!="root_field_projection"||len(row.Fields)!=4||row.Fields[3].GoName!="opaque"||row.Fields[3].Disposition!="omitted_nonobserved"{t.Fatal("fixture failed to limit receiver to actual projected fields")}
        }
        if row.GoType!="example.test/base.Item"{continue}
        itemCount++
        if len(row.Fields)!=2||row.Disposition!="root_field_projection"||
            row.Fields[0].Ordinal!=0||row.Fields[0].GoName!="X"||row.Fields[0].Disposition!="root_projected"||
            row.Fields[1].Ordinal!=1||row.Fields[1].GoName!="Y"{t.Fatalf("different exact element field projection: %+v",row)}
        y:=row.Fields[1]
        if empty{
            if y.Disposition!="omitted_nonobserved"||y.RustName!=""||y.RustType!=""||strings.Contains(frag.TypesRust,"f_1_g_Y"){
                t.Fatalf("empty array equality demanded an unobserved element field: %+v",row)
            }
        }else if y.Disposition!="root_projected"||!strings.Contains(frag.TypesRust,"pub "+y.RustName+":")||!strings.Contains(frag.Rust,y.RustName){
            t.Fatalf("missing recursively demanded nonselected equality field: %+v",row)
        }
    }
    if itemCount!=1||cursorCount!=1{t.Fatal("different unique projected nested array equality record") }
    compileWork:=filepath.Join(work,"neutral array equality compile workspace with spaces")
    if e=os.Mkdir(compileWork,0700);e!=nil{t.Fatal(e)}
    compileNeutralArchiveRootCutFragment(t,compileWork,frag)
    if empty{typedIRNeutralEmptyArrayOperandProof(t,ir,frag)}
    if native{typedIRNeutralAssignableArrayEqualityRuntime(t,work,source,frag,empty)}
}

func typedIRNeutralAssignableArrayEqualityRuntime(t *testing.T,workspace,source string,r *typedIRFocusedRootCutFragmentReceipt,empty bool){
    t.Helper()
    q:=typedIRPrepareNeutralFragmentRuntime(t,workspace,"neutral-assignable-array-equality")
    if q==nil{return}
    observer:=`package base
func Run(){
    c:=&Cursor{A:NamedArray{{X:1,Y:2}},B:[1]Item{{X:1,Y:2}},Items:[]Item{{X:7,Y:9}}}
    c.Advance()
    c.B[0].Y=3
    c.Items[0].X=8
    c.Advance()
}
`
    expected:="true|7\nfalse|8\n"
    if empty{observer=strings.Replace(observer,"A:NamedArray{{X:1,Y:2}},B:[1]Item{{X:1,Y:2}},","",1);observer=strings.Replace(observer,"    c.B[0].Y=3\n","",1);expected="true|7\ntrue|8\n"}
    q.prepareNative(t,map[string][]byte{
        "go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),
        "array.go":[]byte(source),
        "observer.go":[]byte(observer),
        "cmd/neutral/main.go":[]byte("package main\nimport \"example.test/base\"\nfunc main(){base.Run()}\n"),
    },nil,[]string{"array-equality"},map[string]string{"array-equality":expected})
    if r==nil||len(r.Cuts)!=1||len(r.Params)!=0||len(r.Results)!=0||
        r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||
        r.CutTraitSHA256!=externalSHA([]byte(r.CutTraitRust)){t.Fatal("different actual assignable array fragment ABI")}
    records:=map[string]typedIRFocusedRootCutRecord{}
    for _,row:=range r.Records{if _,ok:=records[row.GoType];ok{t.Fatal("duplicate actual projected record")};records[row.GoType]=row}
    item,recv:=records["example.test/base.Item"],records["example.test/base.Cursor"]
    ptr:="crate::go_memory::Ptr<crate::go_memory_types::"+recv.RustName+">"
    itemType:="crate::go_memory_types::"+item.RustName
    array:="crate::go_memory::Array<"+itemType+", 1>"
    goA,goB:="example.test/base.NamedArray","[1]example.test/base.Item"
    wantY:="i64"
    if empty{array="crate::go_memory::Array<"+itemType+", 0>";goA="[0]example.test/base.Item";goB=goA;wantY=""}
    if item.RustName==""||recv.RustName==""||len(item.Fields)!=2||len(recv.Fields)!=4||
        item.Fields[0].GoName!="X"||item.Fields[1].GoName!="Y"||
        item.Fields[0].RustType!="i64"||item.Fields[1].RustType!=wantY||
        recv.Fields[0].GoName!="A"||recv.Fields[0].GoType!=goA||recv.Fields[0].RustType!=array||
        recv.Fields[1].GoName!="B"||recv.Fields[1].GoType!=goB||recv.Fields[1].RustType!=array||
        recv.Fields[2].GoName!="Items"||recv.Fields[2].RustType!="crate::go_memory::Slice<"+itemType+">"||
        recv.Fields[3].GoName!="opaque"||recv.Fields[3].Disposition!="omitted_nonobserved"||recv.Fields[3].RustType!=""||r.Receiver.RustType!=ptr{t.Fatal("different distinct actual assignable named/unnamed physical array shapes")}
    cut:=r.Cuts[0]
    if cut.Receiver==nil||cut.Receiver.RustType!=ptr||len(cut.Params)!=2||len(cut.Results)!=0||
        cut.Params[0].RustType!="bool"||cut.Params[1].RustType!="i64"||cut.Calls!=1||
        cut.Declaration.ID!="go.method/v1:example.test/base#Cursor.observe"||!cut.NeedsIndependentImplementation{
        t.Fatal("different actual neutral observation cut ABI")
    }
    rust:=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_root_cut_abi;
mod root;
@EXTRA@
use go_memory::{Array,Ptr,Slice};
use go_memory_types::{@ITEM@,@CURSOR@};
struct ObserveCuts;
impl go_root_cut_abi::RootCuts for ObserveCuts {
    fn @CUT@(_receiver: @PTR@, equal:bool, x:i64) -> () { println!("{}|{}",equal,x); }
}
fn item(x:i64,y:i64)->@ITEM@{
    @ITEM@{@X@:x,@Y@:y}
}
fn main(){
    let c=Ptr::new(@CURSOR@{@A@:Array([item(1,2)]),@B@:Array([item(1,2)]),@ITEMS@:Slice::literal(vec![item(7,9)])});
    root::@ROOT@::<ObserveCuts>(c.clone());
    let mut value=c.deref_place().load();
    value.@B@=Array([item(1,3)]);
    value.@ITEMS@.index_place(0).store(item(8,9));
    c.deref_place().store(value);
    root::@ROOT@::<ObserveCuts>(c);
}
`
    if empty{
        rust=strings.Replace(rust,"@ITEM@{@X@:x,@Y@:y}","@ITEM@{@X@:x}",1)
        rust=strings.Replace(rust,"@A@:Array([item(1,2)]),@B@:Array([item(1,2)])","@A@:Array([]),@B@:Array([])",1)
        rust=strings.Replace(rust,"    value.@B@=Array([item(1,3)]);\n","",1)
    }
    files:=map[string][]byte{"root.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_cut_abi.rs":[]byte(r.CutTraitRust)}
    extra:=""
    for _,row:=range r.RuntimeAssets{
        if files[row.Path]!=nil{t.Fatal("duplicate actual runtime asset")}
        var raw []byte
        switch row.Path{
        case "go_memory.rs":raw=[]byte(genericMemoryRuntime)
        case "go_callable.rs":raw=typedIRCallableRuntime();extra+="mod go_callable;\n"
        case "typed_ir_runtime.rs":raw=[]byte(typedIRRustRuntime);extra+="mod typed_ir_runtime;\n"
        default:t.Fatal("different actual array runtime asset",row.Path)
        }
        if externalSHA(raw)!=row.SHA256{t.Fatal("different actual array runtime asset hash")}
        files[row.Path]=raw
    }
    if files["go_memory.rs"]==nil{t.Fatal("missing actual array memory runtime")}
    driver:=strings.NewReplacer("@EXTRA@",extra,"@ITEM@",item.RustName,"@CURSOR@",recv.RustName,
        "@CUT@",cut.RustName,"@PTR@",ptr,"@X@",item.Fields[0].RustName,"@Y@",item.Fields[1].RustName,
        "@A@",recv.Fields[0].RustName,"@B@",recv.Fields[1].RustName,"@ITEMS@",recv.Fields[2].RustName,"@ROOT@",r.RustSymbol).Replace(rust)
    if strings.Contains(driver,"@"){t.Fatal("unresolved actual assignable array runtime ABI")}
    files["main.rs"]=[]byte(driver)
    q.runFragment(t,"array-equality",files)
}

 // The zero-length comparator is a constant after both ordinary
 // Go operand samples. Independently rejoin the two actual source field
 // loads and their emitted statements before the comparison result.
 func typedIRNeutralEmptyArrayOperandProof(t *testing.T,ir *typedIRArchiveRootCutIRReport,frag *typedIRFocusedRootCutFragmentReceipt){
    t.Helper()
    values:=map[IRValueID]typedIRArchiveLocalIRValue{}
    places:=map[IRPlaceID]typedIRArchiveLocalIRPlace{}
    producers:=map[IRValueID]typedIRArchiveLocalIRInstruction{}
    for _,v:=range ir.ValueRows{values[v.ID]=v}
    for _,p:=range ir.PlaceRows{places[p.ID]=p}
    for _,op:=range ir.InstructionRows{for _,id:=range op.Results{
        if _,ok:=producers[id];ok{t.Fatal("duplicate actual zero-array value producer")}
        producers[id]=op
    }}
    array:="[0]example.test/base.Item"
    var comparison typedIRArchiveLocalIRInstruction
    for _,op:=range ir.InstructionRows{
        if op.Op=="binary"&&op.Token=="=="&&len(op.Inputs)==2&&values[op.Inputs[0]].Type==array&&values[op.Inputs[1]].Type==array{
            if len(comparison.Results)!=0||len(op.Results)!=1{t.Fatal("different actual empty-array equality IR census")}
            comparison=op
        }
    }
    if len(comparison.Results)!=1{t.Fatal("missing actual same-type empty-array equality")}
    var receiver typedIRFocusedRootCutRecord
    for _,record:=range frag.Records{if record.GoType=="example.test/base.Cursor"{receiver=record}}
    if len(receiver.Fields)!=4{t.Fatal("different actual zero-array receiver")}
    code,e:=typedIRRustCodeOnly(frag.Rust);if e!=nil{t.Fatal(e)}
    rhs:=fmt.Sprintf("t_%d = true;",comparison.Results[0])
    if strings.Count(code,rhs)!=1{t.Fatal("empty array comparison emitted element expression rather than checked true")}
    stop:=strings.Index(code,rhs)
    prior,priorCode:=-1,-1
    for ordinal,id:=range comparison.Inputs{
        op:=producers[id]
        if op.Op!="load"||op.Block!=comparison.Block||op.Index<=prior||op.Index>=comparison.Index||len(op.Places)!=1||len(op.Results)!=1||op.Results[0]!=id{
            t.Fatal("different actual ordinary empty-array operand sampling")
        }
        field:=places[op.Places[0]];parent:=places[field.Parent];member:=receiver.Fields[ordinal]
        if field.Kind!="field"||len(field.Field)!=1||field.Field[0]!=ordinal||parent.Kind!="deref"||parent.Base==0||member.RustName==""||
            member.GoName!=[]string{"A","B"}[ordinal]||member.GoType!=array{
            t.Fatal("different independently checked empty-array field operand")
        }
        found:=false
        for _,actual:=range ir.Fields{if actual.Place==field.ID&&actual.Ordinal==ordinal&&actual.Name==member.GoName&&actual.Type==array{found=true}}
        if !found{t.Fatal("missing exact checked source field operand")}
        expected:=fmt.Sprintf("t_%d = (((t_%d).deref_place()).field(%d, |v| &v.%s, |v| &mut v.%s)).load();",
            id,parent.Base,ordinal,member.RustName,member.RustName)
        at:=strings.Index(code,expected)
        if strings.Count(code,expected)!=1||at<=priorCode||at>=stop{t.Fatal("ordinary empty-array operand evaluation disappeared or reordered before true")}
        priorCode,prior=at,op.Index
    }
    if strings.Contains(code,".0.iter().zip("){t.Fatal("empty-array equality retained a typechecked element comparator")}
 }
