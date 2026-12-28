package compiler

import(
    "fmt"
    "strings"
    "testing"
)

// Exercise the common source checker on a genuinely lowered ordinary
// capture closure, not on a fabricated result-bearing root or textual
// pseudo-frame. The scratch view only selects the existing verified
// function for renderer custody; no actual provider/startup executes.
func TestTypedIRFocusedOrdinaryDispatchRealVoidCapture(t *testing.T){
    p:=lowerConcreteIRSource(t,`package main
func main(){
 x:=1
 f:=func(){if x>0{x=2}else{x=3}}
 f()
}
`)
    var f *IRFunction
    for _,row:=range p.Functions{if row.Closure!=0{if f!=nil{t.Fatal("different actual neutral void capture closure roster")};f=row}}
    if f==nil||f.Receiver!=0||len(f.Results)!=0||len(f.Captures)!=1{t.Fatal("missing actual ordinary void captured frame")}
    scratch:=*p
    scratch.Functions=[]*IRFunction{f}
    scratch.funcBySymbol=map[IRSymbolID]*IRFunction{f.Symbol:f}
    scratch.Entry=0;scratch.InitPackages=nil
    if err:=verifyTypedIRFunction(&scratch,f);err!=nil{t.Fatal("different ordinarily verified selected source frame",err)}
    cap:=&typedIRFocusedRootCutFragment{p:&scratch,f:f,cutCalls:map[typedIRFocusedRootCutSite]typedIRFocusedRootCutBinding{},methodRefs:map[typedIRFocusedRootCutSite]typedIRFocusedRootCutBinding{},
        original:map[typedIRFocusedRootCutSite]IRInstr{},errors:map[IRTypeID]bool{},rendered:map[typedIRFocusedRootCutSite]bool{},panicSites:map[typedIRFocusedRootCutSite]bool{},errorNilSites:map[typedIRFocusedRootCutSite]bool{}}
    e:=irRustEmitter{p:&scratch,fn:f,focusedRootCutFragment:cap}
    rust,err:=e.function(f);if err!=nil{t.Fatal(err)}
    verify:=func(raw string)error{return typedIRFocusedRootCutRenderedOrdinaryDispatch(raw,externalSHA([]byte(raw)),e,f,0)}
    if err=verify(rust);err!=nil{t.Fatal("actual ordinary void capture dispatch refused",err)}
    refuse:=func(old,new string){
        if old==new||strings.Count(rust,old)!=1{t.Fatal("different unique actual copied ordinary dispatch seam",old)}
        copied:=strings.Replace(rust,old,new,1)
        if verify(copied)==nil{t.Fatal("copied rehashed ordinary dispatch source accepted")}
        if verify(rust)!=nil{t.Fatal("different original ordinary dispatch restoration")}
    }
    var branch *IRBlock
    for _,row:=range f.Blocks[1:]{if row.Term.Kind==IRBranch{
        if branch!=nil{t.Fatal("different actual one-branch void capture fixture")}
        copy:=row;branch=&copy
    }}
    if branch==nil||len(branch.Term.Inputs)!=1||len(branch.Term.Targets)!=2||branch.Term.Targets[0]==branch.Term.Targets[1]{t.Fatal("missing actual distinct void capture branch targets")}
    term:=branch.Term
    old:=fmt.Sprintf("pc = if t_%d { %d } else { %d };",term.Inputs[0],term.Targets[0],term.Targets[1])
    retarget:=fmt.Sprintf("pc = if t_%d { %d } else { %d };",term.Inputs[0],term.Targets[1],term.Targets[0])
    refuse(old,retarget)
    other:=term.Targets[0];if other==f.Entry{other=term.Targets[1]}
    refuse(fmt.Sprintf("let mut pc: u32 = %d;",f.Entry),fmt.Sprintf("let mut pc: u32 = %d;",other))
}
