package compiler

import (
    "encoding/json"
    "go/ast"
    "go/importer"
    "go/parser"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

const typedIRRootBytesEqualNeutral = `package base
import by "bytes"
type Probe struct{tag uint16;data []byte}
func permit(x uint16)bool{return x!=0}
func localEqual(a,b []byte)bool{return false}
func(p *Probe) Whole(a,b []byte)bool{
    if permit(p.tag){return by.Equal(a,b)}
    return false
}
func(p *Probe) View(a,b []byte,end int)bool{
    allowed:=permit(p.tag)
    if allowed&&by.Equal(a[:end],b[:end]){return true}
    return false
}
func(p *Probe) Guard(a,b []byte)bool{
    if permit(p.tag){
        if by.Equal(a,b){return true}
        return false
    }
    return false
}
func Run(){var p Probe;_=p.Whole(nil,nil);_=p.View(nil,nil,0);_=p.Guard(nil,nil)}
`

func TestTypedIRArchiveRootCutCanonicalBytesEqualLocalIR(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source")}
    archiveTestProfile(t)
    probes:=[]struct{name,method,source,use,reason string;fragment,local bool}{
        {"whole","Whole",typedIRRootBytesEqualNeutral,"direct_return","",false,false},
        {"view","View",typedIRRootBytesEqualNeutral,"right_short_circuit_guard","",false,false},
        {"guard","Guard",typedIRRootBytesEqualNeutral,"direct_guard","",false,false},
        {"fragment-refused","View",typedIRRootBytesEqualNeutral,"right_short_circuit_guard","",true,false},
        {"adjacent-stock-same-ABI","Whole",strings.Replace(typedIRRootBytesEqualNeutral,"return by.Equal(a,b)","return by.HasPrefix(a,b)",1),"","only exact opaque bytes.Equal source calls",false,false},
        {"full-slice","View",strings.Replace(typedIRRootBytesEqualNeutral,"a[:end]","a[:end:end]",1),"","exact two checked byte descriptor operands",false,false},
        {"field-descriptor-outside-lexical-profile","Whole",strings.Replace(typedIRRootBytesEqualNeutral,"return by.Equal(a,b)","return by.Equal(p.data,b)",1),"","exact two checked byte descriptor operands",false,false},
        {"same-shape-local-cut","Whole",strings.Replace(typedIRRootBytesEqualNeutral,"return by.Equal(a,b)","return localEqual(a,b)",1),"","",false,true},
    }
    for _,probe:=range probes{t.Run(probe.name,func(t *testing.T){
        app:=archiveTestMakeFixture(t,archiveTestVariation{base:probe.source,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Run()}\n",
            main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
        work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
        out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
        root:="go.method/v1:example.test/base#Probe."+probe.method
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-focus-cut-local-ir"}
        if probe.fragment{args=append(args,"--archive-admission-focus-cut-fragment")}
        oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
        log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}();if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatal("different exact private stock source stop",got,string(raw))}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private bytes.Equal emitted application")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        a:=report.ArchiveAdmission
        if a==nil||a.TypecheckStarted||a.DiagnosticCheckedSource==nil||a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.Stage!="source"||report.GraphState!="not_built"{t.Fatal("different private stock source scope")}
        focus:=a.DiagnosticCheckedSource.FocusedSourceCalls;ir:=focus.RootCutLocalIR
        if !focus.CompleteRootCutCensus||ir==nil||ir.Root!=root||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority{t.Fatal("different exact stock source/IR scope",focus)}
        if probe.reason!=""{
            if ir.Status!="refused"||!strings.Contains(ir.Failure,probe.reason)||ir.Instructions!=0||ir.Blocks!=0||len(ir.BytesEqualCalls)!=0||ir.Fragment!=nil{t.Fatalf("different canonical bytes.Equal refusal: %+v",ir)}
            return
        }
        if probe.local{
            if ir.Status!="local_ir_checked"||len(ir.BytesEqualCalls)!=0||len(ir.Calls)!=2||len(focus.CutDeclarations)!=2||ir.Fragment!=nil{t.Fatal("local cut acquired stock receipt",ir)}
            return
        }
        if ir.Status!="local_ir_checked"||len(ir.BytesEqualCalls)!=1||len(ir.Calls)!=1||len(focus.CutDeclarations)!=1{t.Fatalf("different actual canonical bytes.Equal IR: %+v",ir)}
        row:=ir.BytesEqualCalls[0]
        if row.Site.Kind!="opaque_callable"||row.Site.Package!="bytes"||row.Site.Name!="Equal"||row.Signature!="func(a []byte, b []byte) bool"&&row.Signature!="func(a, b []byte) bool"&&row.Signature!="func([]byte, []byte) bool"||
            row.SDKFile!="bytes/bytes.go"||row.SDKFileSHA256!=typedIRRootBytesEqualFileSHA||row.SDKDeclarationSHA256!=typedIRRootBytesEqualDeclSHA||row.Instance==0||row.Symbol==0||row.Block==0||
            len(row.Inputs)!=2||row.Inputs[0]==0||row.Inputs[1]==0||row.Inputs[0]==row.Inputs[1]||row.Result==0||row.ResultUse!=probe.use||row.ProviderAuthority||row.ExecutionAuthority{
            t.Fatal("different exact canonical stock receipt",row)
        }
        if probe.use=="right_short_circuit_guard"{
            if row.LogicalHead==0||row.LogicalSkip==0||row.LogicalJoin==0||row.LogicalSlot==0||ir.Operations["slice_view"]!=2{t.Fatal("missing exact stock conditional and views",row)}
        }else if row.LogicalHead!=0||row.LogicalSlot!=0{t.Fatal("unexpected stock logical receipt",row)}
        if probe.fragment{if ir.Fragment==nil||ir.Fragment.Status!="refused"||!strings.Contains(ir.Fragment.Failure,"checked canonical bytes.Equal calls are private local IR only")||ir.Fragment.Rust!=""{t.Fatal("stock receipt acquired fragment authority",ir.Fragment)}}else if ir.Fragment!=nil{t.Fatal("unrequested stock fragment")}
    })}
}

func TestTypedIRArchiveRootCutCanonicalBytesEqualCopiedPhysical(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source")}
    archiveTestProfile(t)
    const template=`package main
import by "bytes"
type Probe struct{tag uint16}
func(p *Probe) probe(a,b []byte,end int,allow bool)bool{
    __BODY__
    return false
}
func main(){var p Probe;_=p.probe(nil,nil,0,false)}
`
    for _,logical:=range []bool{false,true}{
        label,body:="direct","if by.Equal(a[:end],b[:end]){return true}"
        if logical{label,body="logical","if allow&&by.Equal(a[:end],b[:end]){return true}"}
        t.Run(label,func(t *testing.T){
            source:=strings.Replace(template,"__BODY__",body,1)
            rootPath:=t.TempDir();fs:=token.NewFileSet()
            file,e:=parser.ParseFile(fs,filepath.Join(rootPath,"program.go"),source,parser.SkipObjectResolution);if e!=nil{t.Fatal(e)}
            info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},
                Scopes:map[ast.Node]*types.Scope{},Implicits:map[ast.Node]types.Object{},Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{}}
            sizes:=types.SizesFor("gc","amd64");cfg:=types.Config{GoVersion:"go1.26",Sizes:sizes,Importer:importer.Default()}
            checked,e:=cfg.Check("arbitrary/bytesproof",fs,[]*ast.File{file},info);if e!=nil{t.Fatal(e)}
            pkg:=&Package{GoPackage:GoPackage{ImportPath:checked.Path(),Name:checked.Name(),Dir:rootPath},Type:checked,Info:info,Files:[]*ast.File{file},State:2}
            c:=&Compiler{root:rootPath,fs:fs,pkgs:map[string]*Package{checked.Path():pkg}}
            var decl *ast.FuncDecl
            for _,item:=range file.Decls{if d,ok:=item.(*ast.FuncDecl);ok&&d.Name.Name=="probe"{if decl!=nil{t.Fatal("ambiguous checked root")};decl=d}}
            if decl==nil{t.Fatal("missing checked root")}
            origin,ok:=info.Defs[decl.Name].(*types.Func);if !ok{t.Fatal("missing actual root object")}
            raw:=typedIRArchiveDiagnosticPhysicalFile{"program.go",[]byte(source)};loader:=&typedIRLoader{c:c,sizes:sizes}
            sourceRow,e:=typedIRArchiveDiagnosticSourceDeclarationFor(loader,pkg,file,raw,decl,pkg.ImportPath);if e!=nil{t.Fatal(e)}
            root:=&typedIRArchiveFocusDecl{owner:pkg,decl:decl,origin:origin,file:file,raw:raw,fileSHA:externalSHA(raw.raw),row:sourceRow}
            p:=&IRProgram{Compiler:c,Packages:make([]IRPackage,2),Files:make([]IRFile,1),Types:make([]IRType,1),Symbols:make([]IRSymbol,1),
                IntBits:64,GoSizes:sizes,StockPaths:map[string]bool{},packageIDs:map[*types.Package]IRPackageID{checked:1},fileIDs:map[*ast.File]IRFileID{file:1},
                symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
            p.Packages[1]=IRPackage{ID:1,Path:pkg.ImportPath,Name:pkg.Name,Source:pkg,Files:[]IRFileID{1}}
            p.Files=append(p.Files,IRFile{ID:1,Package:1,Path:raw.logical,Physical:filepath.Join(rootPath,"program.go"),Source:[]byte(source),AST:file})
            scope:=&typedIRArchiveFocusLocalScope{program:p,root:root}
            graph,e:=buildTypedIRInstanceGraphWithFocusedLocal([]*Package{pkg},[]typedIRRoot{{Func:origin}},nil,nil,nil,nil,scope);if e!=nil{t.Fatal(e)}
            b,e:=newTypedIRInstanceBindings(p,graph);if e!=nil{t.Fatal(e)}
            if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
            scratch:=&typedIRBodyDiagnosticScratch{p:p,b:b,focusedExtent:scope}
            res,e:=scratch.probeFocusedMethod(scope);if e!=nil||res.failure!=nil{t.Fatal("actual local ordinary frame",e,res.failure)}
            f:=res.function
            if res.stage!="local_ir_checked"||f==nil||f.Body!=decl.Body||len(p.Functions)!=1||p.Functions[0]!=f||p.Entry!=0||len(p.InitPackages)!=0{t.Fatal("different actual single-root checked method")}
            if e=verifyTypedIRFunction(p,f);e!=nil{t.Fatal(e)}
            guard:=decl.Body.List[0].(*ast.IfStmt);call,ok:=guard.Cond.(*ast.CallExpr)
            var land *ast.BinaryExpr
            if logical{land=guard.Cond.(*ast.BinaryExpr);call=land.Y.(*ast.CallExpr);ok=true}
            if !ok{t.Fatal("missing actual checked stock call")}
            selector:=call.Fun.(*ast.SelectorExpr);fn,ok:=info.Uses[selector.Sel].(*types.Func);if !ok{t.Fatal("missing checked SDK Equal object")}
            sdk,e:=os.ReadFile(filepath.Join(runtime.GOROOT(),"src","bytes","bytes.go"))
            if e!=nil||len(sdk)!=36356||externalSHA(sdk)!=typedIRRootBytesEqualFileSHA||externalSHA(sdk[548:685])!=typedIRRootBytesEqualDeclSHA{t.Fatal("different actual pinned SDK Equal source")}
            src:=&typedIRArchiveRootCutBytesEqualSource{root:root,fn:fn,call:call,qualifier:selector.X.(*ast.Ident),guard:guard,logical:land,next:decl.Body.List[1]}
            ref,ok:=b.Graph.Resolve(f.Instance,call.Fun);if !ok{t.Fatal("missing actual direct stock graph")}
            symbol,e:=b.FunctionSymbol(ref.Instance);if e!=nil{t.Fatal(e)}
            var callBlock IRBlockID;callIndex:=-1
            for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{if op.Op==IRCall&&op.Span==p.SpanNode(call){if callIndex>=0{t.Fatal("duplicate stock call")};callBlock,callIndex=block.ID,i}}}
            if callIndex<0{t.Fatal("missing actual stock physical call")}
            points:=func()map[IRValueID]typedIRArchiveRootCutProducer{
                out:=map[IRValueID]typedIRArchiveRootCutProducer{}
                for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{for _,id:=range op.Results{out[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}}}};return out
            }
            prove:=func()(typedIRArchiveRootCutBytesEqualRow,error){
                return typedIRArchiveRootCutBytesEqualPhysical(p,b,f,info,src,callBlock,callIndex,f.Blocks[callBlock].Instrs[callIndex],points(),nil,symbol,ref.Instance,&typedIRArchiveFocusBudget{})
            }
            row,e:=prove();if e!=nil||row.Result==0{t.Fatal("actual ordinary stock proof",row,e)}
            check:=func(label string,change,restore func(),why string){
                change();ordinary:=verifyTypedIRFunction(p,f);_,rejected:=prove();restore();_,again:=prove()
                if ordinary!=nil||rejected==nil||!strings.Contains(rejected.Error(),why)||again!=nil||verifyTypedIRFunction(p,f)!=nil{t.Fatalf("%s ordinary-valid stock contradiction not refused/restored: %v / %v / %v",label,ordinary,rejected,again)}
            }
            op:=&f.Blocks[callBlock].Instrs[callIndex];inputs:=append([]IRValueID(nil),op.Inputs...)
            check("same typed swapped views",func(){op.Inputs=[]IRValueID{inputs[1],inputs[0]}},func(){op.Inputs=inputs},"exact ordered canonical sampled byte descriptor operands")
            pts:=points();leftBase:=pts[pts[inputs[0]].op.Inputs[0]].op.Places[0];rightBase:=pts[pts[inputs[1]].op.Inputs[0]].op.Places[0]
            lp:=&f.Places[leftBase];prior:=lp.Symbol
            check("same type alternate source slot",func(){lp.Symbol=f.Places[rightBase].Symbol},func(){lp.Symbol=prior},"exact ordered canonical sampled byte descriptor operands")
            // The original source object/type can be copied into a
            // different owned slot. The inherited source argument
            // checker counts one owned same-object symbol, but only
            // the instance binding identifies the actual lexical slot.
            paramAt:=-1
            for j,id:=range f.Params{if id==prior{paramAt=j}}
            if paramAt<0{t.Fatal("missing actual left descriptor formal")}
            oldCount:=len(p.Symbols);clone:=p.Symbols[prior];alternate:=IRSymbolID(oldCount);clone.ID=alternate
            p.Symbols=append(p.Symbols,clone);f.Params[paramAt]=alternate;lp.Symbol=alternate
            ordinary:=verifyTypedIRFunction(p,f)
            _,legacy:=typedIRArchiveRootCutArgument(p,f,info,src.call.Args[0],inputs[0],points(),nil,callBlock,-1,callIndex)
            _,rejected:=prove()
            lp.Symbol=prior;f.Params[paramAt]=prior;p.Symbols=p.Symbols[:oldCount]
            _,restored:=prove()
            if ordinary!=nil||legacy!=nil||rejected==nil||!strings.Contains(rejected.Error(),"exact ordered canonical sampled byte descriptor operands")||restored!=nil||verifyTypedIRFunction(p,f)!=nil{
                t.Fatalf("copied same-object owned alternate slot: %v / %v / %v / %v",ordinary,legacy,rejected,restored)
            }
            savedSpan:=op.Span
            check("copied call source span",func(){op.Span=p.SpanNode(guard)},func(){op.Span=savedSpan},"exact direct checked stock symbol/signature/operation")
            wrong,ok:=fn.Pkg().Scope().Lookup("HasPrefix").(*types.Func);if !ok{t.Fatal("missing next canonical stock function")}
            check("same ABI wrong checked source function",func(){src.fn=wrong},func(){src.fn=fn},"exact direct checked stock symbol/signature/operation")
            if logical{
                head:=&f.Blocks[row.LogicalHead].Term;targets:=append([]IRBlockID(nil),head.Targets...)
                leftPoint:=points()[head.Inputs[0]];leftOp:=&f.Blocks[leftPoint.block].Instrs[leftPoint.index];savedToken:=leftOp.Token
                check("copied irrelevant left sample token",func(){leftOp.Token=token.NEQ},func(){leftOp.Token=savedToken},"exact lexical left boolean sample")
                check("short circuit wrong reached arm",func(){head.Targets=[]IRBlockID{targets[1],targets[0]}},func(){head.Targets=targets},"exact logical right branch owner")
                rightStore:=&f.Blocks[callBlock].Instrs[callIndex+1];saved:=append([]IRValueID(nil),rightStore.Inputs...)
                check("short circuit wrong right result",func(){rightStore.Inputs=append([]IRValueID(nil),head.Inputs...)},func(){rightStore.Inputs=saved},"sole actual stock boolean result")
            }else{
                term:=&f.Blocks[callBlock].Term;targets:=append([]IRBlockID(nil),term.Targets...)
                check("direct stock guard swapped source arms",func(){term.Targets=[]IRBlockID{targets[1],targets[0]}},func(){term.Targets=targets},"exact direct stock boolean branch and source arms")
            }
        })
    }
}
