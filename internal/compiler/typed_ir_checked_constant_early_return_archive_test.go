package compiler

import(
    "go/ast"
    "go/types"
    "os"
    "runtime"
    "testing"
)

// A real plain archive can deliberately have no selected-source policy.
// Its actual IRProgram still carries archive source custody, so the
// ordinary constant-return optimization must leave its graph untouched.
func TestTypedIRCheckedConstantEarlyReturnPlainArchiveKeepsExpansion(t *testing.T){
    if runtime.Version()!="go1.26.3"||(runtime.GOOS!="linux"&&runtime.GOOS!="darwin"){
        if os.Getenv("RG_CONSTANT_EARLY_RETURN_STARTUP_OUT")!=""{t.Fatal("explicit plain archive control requires the pinned local Go1.26.3 Unix SDK")}
        t.Skip("ordinary archive source uses the pinned local Go1.26.3 Unix SDK")
    }
    archiveTestProfile(t)
    const source=`package main
import "example.test/middle"
func disabled(){if true{return};println("archived-unreachable")}
func main(){disabled();middle.Run(1)}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:source})
    p,e:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true)
    if e!=nil||p==nil||p.archiveSource==nil||p.manualPlan!=nil||p.selectedSourceDispositions!=nil||p.ownedV7!=nil{
        t.Fatal("actual plain ordinary archive checked source",e)
    }
    pkg:=p.Compiler.pkgs["example.test/command"]
    if pkg==nil||pkg.Type==nil||pkg.Info==nil{t.Fatal("actual archive main checked package")}
    fn,_:=pkg.Type.Scope().Lookup("disabled").(*types.Func)
    if fn==nil{t.Fatal("actual checked archive source disabled declaration")}
    var decl *ast.FuncDecl
    for _,file:=range pkg.Files{for _,raw:=range file.Decls{
        d,ok:=raw.(*ast.FuncDecl)
        if ok&&pkg.Info.Defs[d.Name]==fn{if decl!=nil{t.Fatal("duplicate actual checked declaration")};decl=d}
    }}
    if decl==nil{t.Fatal("actual checked archive source body")}
    proof,e:=typedIRCheckedConstantEarlyReturnSourceFor(pkg.Info,decl,fn)
    if e!=nil||proof==nil||proof.TailStatements!=1{t.Fatal("actual source shape otherwise eligible for ordinary reduction",e)}
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual plain ordinary archive graph",e)}
    q:=b.Graph
    ids:=q.byOrigin[fn]
    if q.selectedSourceProgram!=nil||q.constantEarlyReturnProgram!=nil||q.constantEarlyReturnOrdinaryGraph()||
        len(ids)!=1||q.Instance(ids[0]).constantEarlyReturn!=nil{
        t.Fatal("plain archive without source policy incorrectly selected ordinary graph reduction")
    }
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual archive ordinary lower remains legal",e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual archive verified IR",e)}
    f:=p.Function(b.functions[ids[0]])
    if f==nil||f.Decl!=decl||len(f.Blocks)<=2{t.Fatal("actual original archive conditional CFG retained")}
    call:=decl.Body.List[1].(*ast.ExprStmt).X.(*ast.CallExpr)
    found:=false
    branch:=false
    for _,block:=range f.Blocks[1:]{
        if block.Term.Kind==IRBranch&&block.Term.Span==p.SpanNode(decl.Body.List[0]){branch=true}
        for _,i:=range block.Instrs{
            if i.Op==IRCall&&i.Span==p.SpanNode(call)&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println"){
                found=true
            }
        }
    }
    if !found||!branch{t.Fatal("actual original archive source branch and lexical tail lost")}
    if reduced,e:=typedIRCheckedConstantEarlyReturnIRFor(p,b,f);e!=nil||reduced!=nil{
        t.Fatal("plain archive acquired ordinary reduction receipt",e)
    }
}
