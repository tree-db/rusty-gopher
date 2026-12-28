package compiler

import (
    "encoding/json"
    "fmt"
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

const typedIRRootSameOwnerErrorNeutral = `package base
import "errors"
var First = errors.New("first")
var Second = errors.New("second")
type Probe struct{flag,other bool}
func(p *Probe) touch(){}
func(p *Probe) Pick()error{
    p.touch()
    if p.flag{return First}
    if p.other{return First}
    return Second
}
func Run(){var p Probe;_=p.Pick()}
`

func TestTypedIRArchiveRootCutSameOwnerErrorLocalIR(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive checked source")}
    archiveTestProfile(t)
    probes:=[]struct{name,source,reason string;fragment bool}{
        {"local",typedIRRootSameOwnerErrorNeutral,"",false},
        {"fragment-refused",typedIRRootSameOwnerErrorNeutral,"",true},
        {"write",strings.Replace(typedIRRootSameOwnerErrorNeutral,"p.touch()","First=Second\n    p.touch()",1),"unproved direct same-owner error read source",false},
        {"alias",strings.Replace(typedIRRootSameOwnerErrorNeutral,"if p.flag{return First}","if p.flag{alias:=First;return alias}",1),"unproved direct same-owner error read source",false},
        {"noncanonical-declaration",strings.Replace(typedIRRootSameOwnerErrorNeutral,"var First = errors.New(\"first\")","func makeError()error{return errors.New(\"first\")}\nvar First = makeError()",1),"unproved direct same-owner error read source",false},
    }
    for _,probe:=range probes{t.Run(probe.name,func(t *testing.T){
        app:=archiveTestMakeFixture(t,archiveTestVariation{base:probe.source,
            middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Run()}\n",
            main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n",
        })
        work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
        out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
        root:="go.method/v1:example.test/base#Probe.Pick"
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-focus-cut-local-ir"}
        if probe.fragment{args=append(args,"--archive-admission-focus-cut-fragment")}
        oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
        log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}();if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatal("different exact private error source stop",got,string(raw))}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private same-owner error read emitted application")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        a:=report.ArchiveAdmission
        if a==nil||a.TypecheckStarted||a.DiagnosticCheckedSource==nil||a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.Stage!="source"||report.GraphState!="not_built"{t.Fatal("different private same-owner error source scope")}
        focus:=a.DiagnosticCheckedSource.FocusedSourceCalls;ir:=focus.RootCutLocalIR
        if !focus.CompleteRootCutCensus||len(focus.CutDeclarations)!=1||len(focus.Sites)!=1||ir==nil||ir.Root!=root||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority{t.Fatal("different exact same-owner error source/IR scope",focus)}
        if probe.reason!=""{
            if ir.Status!="refused"||!strings.Contains(ir.Failure,probe.reason)||ir.Instructions!=0||ir.Blocks!=0||len(ir.SameOwnerErrorReads)!=0||ir.Fragment!=nil{t.Fatalf("different same-owner error refusal: %+v",ir)}
            return
        }
        if ir.Status!="local_ir_checked"||len(ir.SameOwnerErrorReads)!=3||len(ir.ErrorReads)!=0||len(ir.Calls)!=1{t.Fatalf("different actual same-owner error IR: %+v",ir)}
        first,again,second:=ir.SameOwnerErrorReads[0],ir.SameOwnerErrorReads[1],ir.SameOwnerErrorReads[2]
        if first.Declaration.Name!="First"||again.Declaration!=first.Declaration||second.Declaration.Name!="Second"||first.Symbol!=again.Symbol||
            first.Symbol==second.Symbol||first.Place==again.Place||first.Value==again.Value||first.Span==again.Span||first.Block==again.Block{t.Fatal("same-object source occurrence incorrectly merged or retargeted",first,again,second)}
        for _,row:=range ir.SameOwnerErrorReads{
            if row.Declaration.Package!="example.test/base"||row.Declaration.Type!="error"||row.Declaration.GoFile==""||row.Declaration.GoSHA256==""||
                row.Declaration.DeclarationSHA256==""||row.Symbol==0||row.Place==0||row.Value==0||row.Block==0{t.Fatal("different exact selected error declaration/read",row)}
        }
        if probe.fragment{if ir.Fragment==nil||ir.Fragment.Status!="refused"||!strings.Contains(ir.Fragment.Failure,"checked same-owner error reads are private local IR only")||ir.Fragment.Rust!=""{t.Fatal("same-owner error read acquired fragment authority",ir.Fragment)}}else if ir.Fragment!=nil{t.Fatal("unrequested same-owner error fragment")}
    })}
}

// Actual checked SDK importer and a disposable one-root ordinary
// private graph. The named package globals are not initialized or
// executed. Challenge source/slot identity against actual verifier-valid
// copies independently of the positive selected archive fixture.
func TestTypedIRArchiveRootCutSameOwnerErrorPhysicalControls(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive checked source")}
    archiveTestProfile(t)
    const source=`package main
import "errors"
var First = errors.New("first")
var Second = errors.New("second")
type Probe struct{flag,other bool}
func(p *Probe) probe()error{
    if p.flag{return First}
    if p.other{return First}
    return Second
}
func main(){var p Probe;_=p.probe()}
`
    rootPath:=t.TempDir();fs:=token.NewFileSet()
    file,e:=parser.ParseFile(fs,filepath.Join(rootPath,"program.go"),source,parser.SkipObjectResolution);if e!=nil{t.Fatal(e)}
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
        Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},Scopes:map[ast.Node]*types.Scope{},Implicits:map[ast.Node]types.Object{},
        Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{}}
    sizes:=types.SizesFor("gc","amd64")
    cfg:=types.Config{GoVersion:"go1.26",Sizes:sizes,Importer:importer.Default()}
    checked,e:=cfg.Check("arbitrary/errorreads",fs,[]*ast.File{file},info);if e!=nil{t.Fatal(e)}
    pkg:=&Package{GoPackage:GoPackage{ImportPath:checked.Path(),Name:checked.Name(),Dir:rootPath},Type:checked,Info:info,Files:[]*ast.File{file},State:2}
    c:=&Compiler{root:rootPath,fs:fs,pkgs:map[string]*Package{checked.Path():pkg}}
    var decl *ast.FuncDecl
    for _,item:=range file.Decls{if d,ok:=item.(*ast.FuncDecl);ok&&d.Name.Name=="probe"{if decl!=nil{t.Fatal("ambiguous actual method")};decl=d}}
    if decl==nil{t.Fatal("missing checked method")}
    origin,ok:=info.Defs[decl.Name].(*types.Func);if !ok{t.Fatal("missing canonical method")}
    raw:=typedIRArchiveDiagnosticPhysicalFile{"program.go",[]byte(source)}
    loader:=&typedIRLoader{c:c,sizes:sizes}
    sourceRow,e:=typedIRArchiveDiagnosticSourceDeclarationFor(loader,pkg,file,raw,decl,pkg.ImportPath);if e!=nil{t.Fatal(e)}
    root:=&typedIRArchiveFocusDecl{owner:pkg,decl:decl,origin:origin,file:file,raw:raw,fileSHA:externalSHA([]byte(source)),row:sourceRow}
    entries:=map[string]*typedIRArchiveDiagnosticSourcePackage{checked.Path():{Package:checked.Path(),Status:"source_typechecked",
        Sources:[]typedIRArchiveDiagnosticSourceFile{{GoFile:raw.logical,SHA256:externalSHA(raw.raw),Bytes:len(raw.raw)}}}}
    physical:=map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile{checked.Path():{file:raw}}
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
    result,e:=scratch.probeFocusedMethod(scope);if e!=nil||result.failure!=nil{t.Fatal("actual single-root ordinary lowering",e,result.failure)}
    f:=result.function
    if result.stage!="local_ir_checked"||f==nil||f.Body!=decl.Body||len(p.Functions)!=1||p.Functions[0]!=f||p.Entry!=0||len(p.InitPackages)!=0{t.Fatal("different exact single-root checked method")}
    if e=verifyTypedIRFunction(p,f);e!=nil{t.Fatal(e)}
    parents:=typedIRArchiveRootCutParents(decl.Body);sources:=map[IRSpan]typedIRArchiveRootCutSameOwnerErrorSource{}
    cache:=map[*types.Var]typedIRArchiveRootCutErrorDeclaration{};budget:=&typedIRArchiveFocusBudget{}
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if id,ok:=n.(*ast.Ident);ok&&(id.Name=="First"||id.Name=="Second"){
            row,e:=typedIRArchiveRootCutSameOwnerErrorSourceFor(loader,entries,physical,root,id,parents,budget,cache);if e!=nil{t.Fatal("actual checked same-owner source declaration",e)}
            sources[p.SpanNode(id)]=row
        };return true
    })
    if len(sources)!=3||len(cache)!=2{t.Fatal("different exact selected source occurrence census")}
    prove:=func()([]typedIRArchiveRootCutErrorReadRow,error){
        uses:=typedIRArchiveRootCutValueUses(f);reads:=map[IRPlaceID]typedIRArchiveRootCutSameOwnerErrorSource{};symbols:=map[IRSymbolID]bool{};places:=map[IRPlaceID]bool{}
        for _,pl:=range f.Places[1:]{if src:=sources[pl.Span];src.object!=nil{
            if !typedIRArchiveRootCutSameOwnerErrorPlace(p,f,src,pl){return nil,fmt.Errorf("different exact canonical same-owner error place")}
            reads[pl.ID]=src;symbols[pl.Symbol]=true;places[pl.ID]=true
        }}
        rows:=[]typedIRArchiveRootCutErrorReadRow{};seen:=map[IRPlaceID]bool{}
        for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{
            if e:=typedIRArchiveRootCutReadOnlyStorage(f,op,places,symbols);e!=nil{return nil,e}
            if len(op.Places)!=1{continue}
            pl:=op.Places[0];src:=reads[pl];if src.object==nil{continue}
            if seen[pl]{return nil,fmt.Errorf("duplicate same-owner read")}
            place,v,e:=typedIRArchiveRootCutSameOwnerErrorLoad(p,f,origin.Type().(*types.Signature),src,block.ID,at,uses,parents);if e!=nil{return nil,e}
            if place!=pl{return nil,fmt.Errorf("different same-owner place")}
            rows=append(rows,typedIRArchiveRootCutErrorReadRow{Declaration:src.declaration,Place:pl,Symbol:f.Places[pl].Symbol,Value:v,Block:block.ID,Instruction:at});seen[pl]=true
        }}
        if len(rows)!=3||len(seen)!=len(reads){return nil,fmt.Errorf("missing complete same-owner read roster")}
        return rows,nil
    }
    rows,e:=prove();if e!=nil||rows[0].Symbol!=rows[1].Symbol||rows[0].Symbol==rows[2].Symbol{t.Fatal("actual ordinary same-owner error proof",rows,e)}
    place:=&f.Places[rows[0].Place];saved:=place.Symbol
    place.Symbol=rows[2].Symbol;ordinary:=verifyTypedIRFunction(p,f);_,rejected:=prove();place.Symbol=saved;_,restored:=prove()
    if ordinary!=nil||rejected==nil||!strings.Contains(rejected.Error(),"different exact canonical same-owner error place")||restored!=nil||verifyTypedIRFunction(p,f)!=nil{
        t.Fatalf("same-type alternate package-global source read not refused/restored: %v / %v / %v",ordinary,rejected,restored)
    }
}
