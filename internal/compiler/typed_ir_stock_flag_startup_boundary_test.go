package compiler

import (
    "os"
    "path/filepath"
    "reflect"
    "strings"
    "testing"
)

func typedIRFlagBoundaryProgram(t *testing.T,earlier string)(*IRProgram,*typedIRFlagBoolSourcePlan){
    t.Helper()
    typedIRMathPureTestProfile(t)
    root:=t.TempDir()
    if err:=os.Mkdir(filepath.Join(root,"converter"),0700);err!=nil{t.Fatal(err)}
    files:=map[string]string{
        "go.mod":"module example.invalid/flag-startup-boundary\n\ngo 1.26.0\n",
        "converter/converter.go":`package converter
import "fmt"
`+earlier+`
func Value(v int64) string { return fmt.Sprintf("%d",v) }
`,
        "main.go":`package main
import (
    "flag"
    "fmt"
    "os"
    "strconv"
    "example.invalid/flag-startup-boundary/converter"
)
var Version = "dev"
func main(){
    q:=flag.Bool("q",false,"toggle")
    flag.Parse()
    v,err:=strconv.ParseInt("17",10,64)
    if err==nil { fmt.Println(*q,Version,len(os.Args),converter.Value(v)) }
}
`,
    }
    for name,source:=range files{if err:=os.WriteFile(filepath.Join(root,name),[]byte(source),0600);err!=nil{t.Fatal(err)}}
    p,err:=loadTypedIR(root,".","omit");if err!=nil{t.Fatal(err)}
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    plan,err:=prepareTypedIRFlagBoolSourcePlan(p,b);if err!=nil{t.Fatal(err)}
    return p,plan
}

// This test only checks the genuine selected Go-source and local order
// receipt before any product provider/startup action. It must not emit.
func TestTypedIRFlagStartupBoundaryActualSelectedDependencyDelta(t *testing.T){
    p,plan:=typedIRFlagBoundaryProgram(t,"")
    r,err:=prepareTypedIRFlagStartupBoundary(plan)
    if err!=nil{t.Fatal(err)}
    if !reflect.DeepEqual(r.delta,[]string{"encoding","flag","strings"})||
        len(r.baseline)!=61||len(r.rows)!=64||len(r.order)!=2||len(r.prior)!=1||
        r.order[0]!=r.prior[0]||r.order[1]!=r.owner||r.owner!=plan.entry.Package||
        r.nomination!=plan||r.b!=plan.b||r.os!=plan.os||r.flag!=plan.canonical{
        t.Fatal("different actual two-source flag startup boundary")
    }
    if len(p.Packages[r.owner].InitOrder)!=1||p.Packages[r.owner].InitOrder[0].Lhs[0].Name()!="Version"{
        t.Fatal("lost actual entry initializer which must follow flag startup")
    }
    // Source facts cannot create an action, or a final stock transaction.
    if err:=r.rejoinExistingOwners(nil);err==nil||len(p.Compiler.files)!=0{
        t.Fatal("flag boundary source receipt unexpectedly obtained effect ownership")
    }
    // A copied metadata edge alone changes the startup delta despite
    // every local source and physical stock source remaining unchanged.
    old:=p.StockProfile.packages["fmt"]
    changed:=old
    changed.Imports=append(append([]string(nil),old.Imports...),"strings")
    p.StockProfile.packages["fmt"]=changed
    if next,err:=prepareTypedIRFlagStartupBoundary(plan);err==nil||next!=nil||
        !strings.Contains(err.Error(),"additional flag startup dependency closure"){
        t.Fatal("copied earlier strings dependency accepted",err)
    }
    p.StockProfile.packages["fmt"]=old
    if _,err:=prepareTypedIRFlagStartupBoundary(plan);err!=nil{t.Fatal("restored actual boundary",err)}
}

func TestTypedIRFlagStartupBoundaryEarlierLocalInitializerRefused(t *testing.T){
    p,plan:=typedIRFlagBoundaryProgram(t,"var Earlier = 1")
    if r,err:=prepareTypedIRFlagStartupBoundary(plan);err==nil||r!=nil||
        !strings.Contains(err.Error(),"earlier live local initializer"){
        t.Fatal("unowned earlier local source initialization accepted",err)
    }
    if len(p.Compiler.files)!=0{t.Fatal("refused boundary emitted output")}
}
