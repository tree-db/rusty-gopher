package compiler
import ("os";"path/filepath";"testing")
// Test-only source role: independent authored two-package program,
// no stock-provider preparation or emission. The dormant declaration
// varies across positives and is not matched by its text or signature.
const typedIRDormantFmtSourceMain = `package main
import ("flag";"fmt";"os";"example.invalid/typed-flag-command/value")
var caption = "ready"
func main(){
    mode:=flag.Bool("mode",false,"mode")
    flag.Parse()
    if *mode { fmt.Println(caption);os.Exit(0) }
    if len(os.Args)!=2 { fmt.Println("need input");os.Exit(1) }
    n,e:=value.Read(os.Args[1])
    if e!=nil { fmt.Printf("bad:%v\n",e);os.Exit(1) }
    fmt.Printf("n:%d\n",n);os.Exit(0)
}
`
// Go raw text above deliberately contains Go string escape, not an output oracle.
const typedIRDormantFmtValueA = `package value
import ("fmt";"strconv")
func Read(s string)(uint64,error){ return strconv.ParseUint(s,7,64) }
func Display(n uint64)string{ return fmt.Sprintf("oct:%o",n) }
`
const typedIRDormantFmtValueB = `package value
import (format "fmt";"strconv")
func Read(s string)(uint64,error){ return strconv.ParseUint(s,11,64) }
func Label(a string,b int)string{ return format.Sprintf("%s:%d",a,b) }
func Heading() string { return format.Sprintf("heading") }
`
func typedIRDormantFmtSourceFixture(t *testing.T,value,main string)(*IRProgram,*typedIRFlagStartupBoundary,typedIRFlagBoundaryEdge){
    t.Helper()
    root:=filepath.Join(t.TempDir(),"source")
    typedIRFlagOrdinaryFixture(t,root,main)
    if err:=os.WriteFile(filepath.Join(root,"value","value.go"),[]byte(value),0600);err!=nil{t.Fatal(err)}
    p,err:=loadTypedIR(root,".","omit");if err!=nil{t.Fatal("Go-valid source",err)}
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    plan,err:=prepareTypedIRFlagBoolSourcePlan(p,b);if err!=nil{t.Fatal(err)}
    r,err:=prepareTypedIRFlagStartupBoundary(plan);if err!=nil{t.Fatal(err)}
    for _,edge:=range r.edges{if edge.id!=r.owner&&edge.dep.Path()=="fmt"{return p,r,edge}}
    t.Fatal("no actual earlier direct fmt source edge");return nil,nil,typedIRFlagBoundaryEdge{}
}
func TestTypedIRPrivateFlagDormantFmtSourceTwoControls(t *testing.T){
    typedIRFlagOrdinaryRequireProfile(t)
    for _,row:=range []struct{name,value string;decls,calls int}{{"scalar",typedIRDormantFmtValueA,1,1},{"differently-shaped-multiple",typedIRDormantFmtValueB,2,2}}{
        t.Run(row.name,func(t *testing.T){
            p,r,edge:=typedIRDormantFmtSourceFixture(t,row.value,typedIRDormantFmtSourceMain)
            got,err:=prepareTypedIRFlagDormantFmtSource(r,edge)
            if err!=nil||got==nil||len(got.dormant)!=row.decls||len(got.calls)!=row.calls||len(got.earlierFrames)!=1{
                t.Fatal("missing actual checked dormant source proof",err)
            }
            next,err:=prepareTypedIRFlagDormantFmtSource(r,edge)
            if err!=nil||!got.same(next)||len(p.Compiler.files)!=0||r.rejoinExistingOwners(nil)==nil{t.Fatal("source-only proof changed stock/startup disposition",err)}
            g:=r.b.Graph;fn:=got.dormant[0]
            g.byOrigin[fn]=[]IRInstanceID{r.nomination.entry.Instance}
            bad,err:=prepareTypedIRFlagDormantFmtSource(r,edge)
            delete(g.byOrigin,fn)
            if err==nil||bad!=nil||verifyTypedIR(p)!=nil{t.Fatal("copied dormant demand not refused/restored",err)}
            next,err=prepareTypedIRFlagDormantFmtSource(r,edge)
            if err!=nil||!got.same(next){t.Fatal("restored source proof",err)}
        })
    }
}
func TestTypedIRPrivateFlagDormantFmtSourceAdjacentRefusals(t *testing.T){
    typedIRFlagOrdinaryRequireProfile(t)
    rows:=[]struct{name,value string}{
        {"source-only-reference",typedIRDormantFmtValueA+"\nfunc Other(n uint64)string{return Display(n)}\n"},
        {"different-member",typedIRDormantFmtValueA+"\nfunc Other(n uint64)string{return fmt.Sprint(n)}\n"},
        {"fmt-function-value",typedIRDormantFmtValueA+"\nfunc Other(n uint64)string{ f:=fmt.Sprintf;return f(\"%x\",n) }\n"},
        {"blank-import",`package value
import (_ "fmt";"strconv")
func Read(s string)(uint64,error){return strconv.ParseUint(s,7,64)}
`},
    }
    for _,row:=range rows{t.Run(row.name,func(t *testing.T){
        p,r,edge:=typedIRDormantFmtSourceFixture(t,row.value,typedIRDormantFmtSourceMain)
        got,err:=prepareTypedIRFlagDormantFmtSource(r,edge)
        if err==nil||got!=nil||len(p.Compiler.files)!=0{t.Fatal("adjacent original valid source contact was admitted",err)}
    })}
}
