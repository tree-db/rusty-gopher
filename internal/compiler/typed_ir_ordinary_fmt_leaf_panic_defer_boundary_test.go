package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Source-only ordinary panic ownership boundary. Existing canonical
// Sprintf with a direct builtin integer box is already checked as a
// callback-free fmt leaf. The entered defer-context graph currently
// refuses any imported package, even that exact proved leaf.
// No source program or generated Rust workload is executed.
func TestTypedIROrdinaryFmtLeafPanicDeferBoundary(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,row:=range []struct{
        name,body string
        defers,admit bool
    }{
        {"leaf",`func main(){println(render(7));panic("after")}`,false,true},
        {"completed",`func finished(){defer note(4);println(render(7))}
func main(){finished();panic("after")}`,true,false},
        {"active",`func crash(){println(render(7));panic("after")}
func main(){defer note(4);crash()}`,true,false},
    } {
        t.Run(row.name,func(t *testing.T){
            dir:=t.TempDir()
            source:=`package main
import "fmt"
func render(n int) string{return fmt.Sprintf("%d",n)}
func note(n int){println(n)}
`+row.body+"\n"
            for name,data:=range map[string]string{"go.mod":"module example.test/fmt-leaf-panic-defer\n\ngo 1.23\n","main.go":source}{
                if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
            }
            p,err:=loadTypedIR(dir,".","omit")
            if err!=nil||p==nil||p.Entry==0||p.Function(p.Entry)==nil||
                p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil{t.Fatal("ordinary source load",err)}
            q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err!=nil||q==nil||stock==nil||q.familyBindings==nil||
                q.stock!=stock||!stock.matches(p,q){t.Fatal("ordinary prepared stock/source transaction",err)}
            pkg:=p.SourcePackage(p.Function(p.Entry).Package)
            if pkg==nil||pkg.Type==nil||len(pkg.Type.Imports())!=1{t.Fatal("actual source imports")}
            imported:=pkg.Type.Imports()[0]
            if imported.Path()!="fmt"||!typedIRPlainPanicFmtLeaf(p,q,pkg.Type,imported){
                t.Fatal("existing actual callback-free fmt leaf not authenticated")
            }
            sprintf,ok:=imported.Scope().Lookup("Sprintf").(*types.Func)
            if !ok||sprintf.Pkg()!=imported{t.Fatal("actual canonical Sprintf")}
            var owner *IRFunction
            var panicOp IRInstr
            formats,registrations:=0,0
            for _,f:=range p.Functions{for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
                if i.Op==IRDefer{registrations++}
                if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
                obj:=p.Symbols[i.Symbol].Object
                if obj==sprintf&&i.Op==IRCall{
                    if f.Decl==nil||f.Decl.Name.Name!="render"||len(i.Inputs)!=2||len(i.Results)!=1||
                        i.Callee!=0||i.Ellipsis||i.Spread{t.Fatal("different actual direct Sprintf call")}
                    formats++
                }
                if obj==types.Universe.Lookup("panic")&&i.Op==IRCall{
                    if owner!=nil||len(i.Inputs)!=1||len(i.Results)!=0{t.Fatal("different actual direct panic")}
                    owner,panicOp=f,i
                }
            }}}
            wantDefer:=0
            if row.defers{wantDefer=1}
            if formats!=1||registrations!=wantDefer||owner==nil||
                panicOp.Span.File==0||int(panicOp.Span.File)>=len(p.Files){
                t.Fatal("actual call/registration census",formats,registrations)
            }
            f:=p.Files[panicOp.Span.File]
            if panicOp.Span.Start<0||panicOp.Span.End>len(f.Source)||panicOp.Span.Start>panicOp.Span.End||
                string(f.Source[panicOp.Span.Start:panicOp.Span.End])!=`panic("after")`{
                t.Fatal("actual source panic span")
            }
            if proof,ok:=prepareTypedIRPanicDeferContexts(p,q.familyBindings);ok||proof!=nil{
                t.Fatal("existing import-free entered-context boundary changed")
            }
            const refusal="builtin panic with an actual deferred registration requires the unwind owner"
            err=typedIRPlainStringPanicScope(p,q,owner)
            if row.admit{
                if err!=nil{t.Fatal("existing leaf-only panic scope refused",err)}
            }else if err==nil||err.Error()!=refusal{t.Fatal("different actual entered-context refusal",err)}
            err=emitTypedIR(p,q)
            if row.admit{
                if err!=nil{t.Fatal("existing admitted leaf-only ordinary source emission",err)}
                if !strings.Contains(string(p.Compiler.files["src/go/main.rs"]),"std::process::exit(2)"){
                    t.Fatal("missing actual existing emitted fatal string path")
                }
                return
            }
            got,ok:=err.(*irRustError)
            if !ok||got.message!=refusal||got.span!=panicOp.Span{
                t.Fatalf("different actual ordinary source boundary: %v",err)
            }
            if len(p.Compiler.files)!=0{t.Fatal("refused ordinary source published a crate")}
        })
    }
}
