package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Source-only ordinary direct Sprint qualification. No application,
// generated Rust build, callback execution or spread forwarding.
func TestTypedIRDirectSprintActualSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    prepare:=func(source string)(*IRProgram,*typedIRInterfacePlanner,error){
        t.Helper()
        dir:=t.TempDir()
        for name,data:=range map[string]string{"go.mod":"module example.test/ordinary-direct-sprint\n\ngo 1.23\n","main.go":source}{
            if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
        }
        p,err:=loadTypedIR(dir,".","omit");if err!=nil{return p,nil,err}
        q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
        return p,q,err
    }
    p,q,err:=prepare(`package main
import "fmt"
func value(n int,s string) string {return fmt.Sprint(n,s,n)}
func main(){
    empty:=fmt.Sprint()
    println(empty,fmt.Sprint(1,2),value(3,"middle"))
    fmt.Sprint(true,"",uint64(7))
    println(fmt.Sprintf("%d",8))
}
`)
    if err!=nil||p==nil||q==nil||q.stock==nil||!q.stock.matches(p,q){t.Fatal("actual ordinary direct Sprint source prep",err)}
    pkg:=p.SourcePackage(p.Function(p.Entry).Package)
    if pkg==nil||pkg.Type==nil||len(pkg.Type.Imports())!=1{t.Fatal("actual direct source package")}
    imported:=pkg.Type.Imports()[0]
    sprint,ok:=imported.Scope().Lookup("Sprint").(*types.Func)
    sprintf,yes:=imported.Scope().Lookup("Sprintf").(*types.Func)
    if !ok||!yes||imported.Path()!="fmt"||!q.ownsStandardImport(pkg.Type,imported){t.Fatal("actual canonical direct fmt startup use")}
    calls,live,empty,discard,old:=0,0,0,0,0
    badComposite,badBox,badZero:=false,false,false
    var stringID IRTypeID
    for _,typ:=range p.Types[1:]{if types.Identical(typ.Go,types.Typ[types.String]){stringID=typ.ID;break}}
    if stringID==0{t.Fatal("actual checked string IR type")}
    for _,f:=range p.Functions{
        defs:=map[IRValueID]IRInstr{}
        for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{for _,v:=range i.Results{defs[v]=i}}}
        for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{
            if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
            obj:=p.Symbols[i.Symbol].Object
            if obj==sprintf&&i.Op==IRCall{old++}
            if obj!=sprint{continue}
            plan,err:=q.standardInterfaceCall(i.Symbol)
            if err!=nil||plan==nil||plan.kind!=typedIRStdSprint||!q.directSprintSite(f,i)||len(i.Inputs)!=1{
                t.Fatal("actual canonical Sprint direct source receipt",err)
            }
            if _,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:0,pack:i.Inputs[0],symbol:i.Symbol}];!ok{t.Fatal("actual plain Sprint pack receipt")}
            pack:=defs[i.Inputs[0]]
            if pack.Op==IRZero{empty++}else if pack.Op!=IRComposite{t.Fatal("actual private sequential Sprint argument pack")}
            if len(i.Results)==1{live++}else if len(i.Results)==0{discard++}else{t.Fatal("actual Sprint result shape")}
            find:=func(id IRValueID)*IRInstr{
                var out *IRInstr
                for bi:=range f.Blocks{for j:=range f.Blocks[bi].Instrs{
                    row:=&f.Blocks[bi].Instrs[j]
                    for _,v:=range row.Results{if v==id{if out!=nil{t.Fatal("duplicate actual producer")};out=row}}
                }}
                if out==nil{t.Fatal("missing actual typed producer")}
                return out
            }
            rejectMetadata:=func(label string,mutate func()func()){
                undo:=mutate()
                if !q.directSprintSite(f,i){undo();t.Fatal(label,"original direct checked call must still match")}
                bad:=q.proveNativeFmtDomain(f,i,plan)
                undo()
                if bad==nil{t.Fatal(label,"unproved instruction metadata admitted")}
                if err:=verifyTypedIR(p);err!=nil{t.Fatal(label,"restored actual IR",err)}
                if err:=q.proveNativeFmtDomain(f,i,plan);err!=nil{t.Fatal(label,"restored original proof",err)}
            }
            if pack.Op==IRComposite&&!badComposite{
                actual:=find(i.Inputs[0])
                rejectMetadata("wrong composite instruction type",func()func(){
                    saved:=actual.Type;actual.Type=stringID;return func(){actual.Type=saved}
                })
                badComposite=true
                if len(actual.Inputs)==0{t.Fatal("actual boxed pack elements")}
                box:=find(actual.Inputs[0])
                rejectMetadata("wrong box instruction type",func()func(){
                    saved:=box.Type;box.Type=stringID;return func(){box.Type=saved}
                })
                badBox=true
            }
            if pack.Op==IRZero&&!badZero{
                if len(f.Locals)==0{t.Fatal("actual adjacent local slot")}
                actual:=find(i.Inputs[0])
                rejectMetadata("storage form instead of empty value",func()func(){
                    saved:=actual.Symbol;actual.Symbol=f.Locals[0];return func(){actual.Symbol=saved}
                })
                badZero=true
            }
            changed:=i;changed.Ellipsis=true
            if q.directSprintSite(f,changed){t.Fatal("altered direct call gained explicit spread authority")}
            calls++
        }}
    }
    if calls!=4||live!=3||empty!=1||discard!=1||old!=1||!badComposite||!badBox||!badZero{t.Fatal("actual direct/default and old formatted source roster",calls,live,empty,discard,old)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary direct Sprint source emission",err)}
    mapped:=string(p.Compiler.files["src/go/main.rs"])
    if strings.Count(mapped,"crate::go_interface_std::print_bytes(")!=4||
        strings.Count(mapped,"checked direct Go fmt.Sprint domain")!=4||
        !strings.Contains(mapped,"crate::go_fmt_scalar::render(")||
        strings.Contains(mapped,"crate::go_interface_std::print_discard(")||
        len(p.Compiler.files["src/go_interface_std.rs"])==0||len(p.Compiler.files["src/go_fmt_scalar.rs"])==0{
        t.Fatal("actual no-I/O Sprint result and existing Sprintf source/asset custody")
    }
    for _,row:=range []struct{name,source string}{
        {"spread",`package main
import "fmt"
func forward(v ...any)string{return fmt.Sprint(v...)}
func main(){println(forward(1,2))}
`},
        {"named-callback",`package main
import "fmt"
type Count int
func(Count)String()string{return "callback"}
func main(){println(fmt.Sprint(Count(3)))}
`},
        {"interface-load",`package main
import "fmt"
func main(){var x any=3;println(fmt.Sprint(x))}
`},
        {"retained",`package main
import "fmt"
func main(){saved:=fmt.Sprint;println(saved(1))}
`},
    }{
        t.Run(row.name,func(t *testing.T){
            p,q,err:=prepare(row.source)
            if p==nil{t.Fatal("adjacent actual checked source did not load",err)}
            if err==nil{err=emitTypedIR(p,q)}
            if err==nil||len(p.Compiler.files)!=0{t.Fatal("adjacent unproved ordinary Sprint scope admitted",err)}
        })
    }
}
