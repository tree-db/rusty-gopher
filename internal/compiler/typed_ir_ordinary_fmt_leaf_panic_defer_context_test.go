package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Source-only qualification of the existing callback-free integer fmt
// leaf in the ordinary entered-defer context. No application, fatal
// path, Go native workload, or generated Rust execution occurs.
func TestTypedIROrdinaryFmtLeafPanicDeferContextActualSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,row:=range []struct{
        name,format,body string
        active,leaf,context,admit bool
    }{
        {"completed","%d",`func done(){defer record(6);println(render(3))}
func main(){done();panic("finished")}`,false,true,true,true},
        {"active","%d",`func stop(){println(render(3));panic("finished")}
func main(){defer record(6);stop()}`,true,true,true,false},
        {"completed-default","%v",`func done(){defer record(6);println(render(3))}
func main(){done();panic("finished")}`,false,true,false,false},
        {"active-default","%v",`func stop(){println(render(3));panic("finished")}
func main(){defer record(6);stop()}`,true,true,false,false},
        {"unproved-format","%+v",`func done(){defer record(6);println(render(3))}
func main(){done();panic("finished")}`,false,false,false,false},
    }{
        t.Run(row.name,func(t *testing.T){
            dir:=t.TempDir()
            source:=`package main
import "fmt"
func render(n int) string{return fmt.Sprintf("`+row.format+`",n)}
func record(n int){println(n)}
`+row.body+"\n"
            for name,data:=range map[string]string{"go.mod":"module example.test/ordinary-fmt-context\n\ngo 1.23\n","main.go":source}{
                if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
            }
            p,err:=loadTypedIR(dir,".","omit")
            if err!=nil||p==nil||p.Entry==0||p.Function(p.Entry)==nil||
                p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil{t.Fatal("actual ordinary checked source",err)}
            q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err!=nil||q==nil||stock==nil||q.familyBindings==nil||q.stock!=stock||!stock.matches(p,q){
                t.Fatal("actual ordinary prepared stock and source graph",err)
            }
            pkg:=p.SourcePackage(p.Function(p.Entry).Package)
            if pkg==nil||pkg.Type==nil||len(pkg.Type.Imports())!=1{t.Fatal("actual selected fmt source import")}
            imported:=pkg.Type.Imports()[0]
            if imported.Path()!="fmt"||typedIRPlainPanicFmtLeaf(p,q,pkg.Type,imported)!=row.leaf{
                t.Fatal("different existing direct callback-free fmt leaf acceptance")
            }
            var owner *IRFunction
            var panicOp IRInstr
            registrations:=0
            frames:=map[string]*IRFunction{}
            for _,f:=range p.Functions{
                if f.Decl!=nil&&f.Decl.Name!=nil{frames[f.Decl.Name.Name]=f}
                for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
                    if i.Op==IRDefer{registrations++}
                    if i.Op==IRCall&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("panic"){
                        if owner!=nil||len(i.Inputs)!=1||len(i.Results)!=0{t.Fatal("actual unique direct checked panic")}
                        owner,panicOp=f,i
                    }
                }}
            }
            if owner==nil||registrations!=1||frames["render"]==nil||frames["record"]==nil||
                panicOp.Span.File==0||int(panicOp.Span.File)>=len(p.Files){t.Fatal("actual entered source frames and defer registration")}
            file:=p.Files[panicOp.Span.File]
            if panicOp.Span.Start<0||panicOp.Span.End<panicOp.Span.Start||panicOp.Span.End>len(file.Source)||
                string(file.Source[panicOp.Span.Start:panicOp.Span.End])!=`panic("finished")`{
                t.Fatal("actual checked fatal panic source span")
            }
            b:=q.familyBindings
            if proof,ok:=prepareTypedIRPanicDeferContexts(p,b);ok||proof!=nil{
                t.Fatal("unprepared import-free entry point gained authority")
            }
            other:=*b
            if proof,ok:=prepareTypedIRPanicDeferContextsWithPlanner(p,&other,q);ok||proof!=nil{
                t.Fatal("different checked binding gained ordinary fmt authority")
            }
            copyPlanner:=*q
            if proof,ok:=prepareTypedIRPanicDeferContextsWithPlanner(p,b,&copyPlanner);ok||proof!=nil{
                t.Fatal("different prepared planner gained ordinary fmt authority")
            }
            tx:=&typedIRPanicDeferContextTransaction{program:p,bindings:b,planner:q}
            proof:=tx.get(p,b)
            if tx.get(p,b)!=proof||!tx.attempted{t.Fatal("actual transaction-local proof memo not reused")}
            // The ordinary no-unwind leaf and the entered-defer
            // receipt are independent. Default %v remains outside
            // the latter even when its direct integer leaf is exact.
            if row.context{
                if proof==nil||proof.program!=p||proof.active[owner]!=row.active||
                    !proof.active[frames["render"]]||!proof.active[frames["record"]]{
                    t.Fatal("different actual defer context or callback-free direct leaf graph")
                }
            }else if proof!=nil{t.Fatal("unproved format gained entered-context authority")}
            const deferReason="builtin panic with an actual deferred registration requires the unwind owner"
            const opaqueReason="builtin panic with opaque imported package fmt requires the unwind owner"
            err=typedIRPlainStringPanicScopeWithTransaction(p,q,tx,owner)
            if row.admit{
                if err!=nil{t.Fatal("completed disjoint defer with actual fmt leaf refused",err)}
            }else{
                want:=deferReason;if !row.leaf{want=opaqueReason}
                if err==nil||err.Error()!=want{t.Fatal("different actual panic ownership boundary",err)}
            }
            err=emitTypedIR(p,q)
            if row.admit{
                if err!=nil{t.Fatal("actual ordinary source emission refused",err)}
                mapped:=string(p.Compiler.files["src/go/main.rs"])
                if strings.Count(mapped,"std::process::exit(2)")!=1||
                    !strings.Contains(mapped,"crate::typed_ir_goexit::with_defers"){
                    t.Fatal("actual separate normal defer and fatal string paths not both emitted")
                }
                return
            }
            want:=deferReason;if !row.leaf{want=opaqueReason}
            got,ok:=err.(*irRustError)
            if !ok||got.message!=want||got.span!=panicOp.Span||len(p.Compiler.files)!=0{
                t.Fatalf("different actual ordinary emitted-source refusal: %v",err)
            }
        })
    }
}
