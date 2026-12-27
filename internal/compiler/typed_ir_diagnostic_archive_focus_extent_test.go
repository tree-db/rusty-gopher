package compiler

import (
    "fmt"
    "go/ast"
    "go/types"
    "strings"
    "testing"
)

func TestTypedIRFocusedLocalExtentBeforeVerify(t *testing.T){
    // A valid checked source body is below the source-node and source
    // extent limits but lowers to more than the focused block budget.
    // The same ordinary probe continues to verify it.
    source:="package main\nfunc wide(v int) int {\n"
    for i:=0;i<100;i++{source+=fmt.Sprintf("if v==%d {v=v+1}\n",i)}
    source+="return v\n}\nfunc main(){println(wide(0))}\n"
    actual:=diagnosticCheckedCommand(t,source)
    origin:=diagnosticOrigin(t,actual,"wide")
    ordinary,e:=typedIRNewBodyDiagnosticScratch(actual,nil);if e!=nil{t.Fatal(e)}
    verified,e:=ordinary.probe(origin)
    if e!=nil||verified.failure!=nil||verified.stage!="local_ir_checked"||verified.function==nil||
        len(verified.function.Blocks)<=257{
        t.Fatalf("valid oversized ordinary root did not verify: %+v %v",verified,e)
    }
    owner:=actual.SourcePackage(1)
    if owner==nil||len(owner.Files)!=1||len(actual.Files)!=2{t.Fatal("actual checked source owner")}
    file:=owner.Files[0]
    var decl *ast.FuncDecl
    for _,node:=range file.Decls{if d,ok:=node.(*ast.FuncDecl);ok&&owner.Info.Defs[d.Name]==origin{decl=d}}
    if decl==nil{t.Fatal("actual checked wide root")}
    nodes:=0;ast.Inspect(decl.Body,func(n ast.Node)bool{if n!=nil{nodes++};return true})
    if nodes>4096||decl.End()-decl.Pos()>64<<10{t.Fatal("control exceeds focused source bounds before lowering")}
    raw:=typedIRArchiveDiagnosticPhysicalFile{actual.Files[1].Path,actual.Files[1].Source}
    row,e:=typedIRArchiveDiagnosticSourceDeclarationFor(&typedIRLoader{c:actual.Compiler},owner,file,raw,decl,owner.ImportPath)
    if e!=nil{t.Fatal("actual checked declaration",e)}
    root:=&typedIRArchiveFocusDecl{owner:owner,file:file,decl:decl,origin:origin,raw:raw,fileSHA:row.GoSHA256,row:row}
    p:=&IRProgram{Compiler:actual.Compiler,Packages:make([]IRPackage,2),Files:make([]IRFile,1),Types:make([]IRType,1),
        Symbols:make([]IRSymbol,1),IntBits:actual.IntBits,GoSizes:actual.GoSizes,StockPaths:map[string]bool{},
        packageIDs:map[*types.Package]IRPackageID{owner.Type:1},fileIDs:map[*ast.File]IRFileID{file:1},
        symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
    p.Packages[1]=IRPackage{ID:1,Path:owner.ImportPath,Name:owner.Name,Source:owner,Files:[]IRFileID{1},
        InitOrder:append([]*types.Initializer(nil),owner.Info.InitOrder...)}
    p.Files=append(p.Files,actual.Files[1])
    scope:=&typedIRArchiveFocusLocalScope{program:p,root:root}
    graph,e:=buildTypedIRInstanceGraphWithFocusedLocal([]*Package{owner},[]typedIRRoot{{Func:origin}},nil,nil,nil,nil,scope)
    if e!=nil||graph==nil{t.Fatal("actual private focused graph",e)}
    b,e:=newTypedIRInstanceBindings(p,graph);if e!=nil{t.Fatal(e)}
    if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
    scratch:=&typedIRBodyDiagnosticScratch{p:p,b:b,focusedExtent:scope}
    result,e:=scratch.probe(origin)
    if e!=nil||result.stage!="extent"||result.failure==nil||!strings.Contains(result.failure.Error(),"block extent exceeds bound")||
        result.function!=nil||len(result.frames)!=0||result.bindings!=nil||scratch.p!=nil||scratch.b!=nil||scratch.focusedExtent!=nil||!scratch.used{
        t.Fatalf("focused actual lowered extent did not fail closed before verify: %+v %v",result,e)
    }
    if result.span.File!=1||result.span.Start!=row.Start||result.span.End!=row.End{t.Fatal("different exact focused root extent source span")}
    // Pure accounting boundaries: no malformed IR is submitted to
    // the verifier. The actual positive control above verified a valid
    // ordinary frame; these rows only test the count predicates.
    bounded:=&IRFunction{Blocks:make([]IRBlock,257),Values:make([]IRValue,8193),Places:make([]IRPlace,8193)}
    bounded.Blocks[1].Instrs=make([]IRInstr,4096)
    bounded.Blocks[2].Instrs=make([]IRInstr,4096)
    if e=typedIRFocusedLocalExtent(bounded);e!=nil{t.Fatal("exact focused extent boundary refused",e)}
    bounded.Blocks[2].Instrs=append(bounded.Blocks[2].Instrs,IRInstr{})
    if e=typedIRFocusedLocalExtent(bounded);e==nil||!strings.Contains(e.Error(),"instruction extent"){t.Fatal("aggregate instructions above bound accepted",e)}
    bounded.Blocks[2].Instrs=bounded.Blocks[2].Instrs[:4096]
    bounded.Values=append(bounded.Values,IRValue{})
    if e=typedIRFocusedLocalExtent(bounded);e==nil||!strings.Contains(e.Error(),"value extent"){t.Fatal("values above bound accepted",e)}
    bounded.Values=bounded.Values[:8193]
    bounded.Places=append(bounded.Places,IRPlace{})
    if e=typedIRFocusedLocalExtent(bounded);e==nil||!strings.Contains(e.Error(),"place extent"){t.Fatal("places above bound accepted",e)}
    bounded.Places=bounded.Places[:8193]
    bounded.Blocks=append(bounded.Blocks,IRBlock{})
    if e=typedIRFocusedLocalExtent(bounded);e==nil||!strings.Contains(e.Error(),"block extent"){t.Fatal("blocks above bound accepted",e)}
}
