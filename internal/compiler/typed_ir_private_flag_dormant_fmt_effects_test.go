package compiler

import (
    "reflect"
    "testing"
)

// Actual selected SDK source proof only. No product stock transaction,
// dormant source admission, or generated runtime effect is installed.
func TestTypedIRFlagDormantFmtSelectedSourceInitialization(t *testing.T){
    p,plan:=typedIRFlagBoundaryProgram(t,"")
    facts,err:=authenticateTypedIRFlagDormantFmtSource(p,plan.console)
    if err!=nil||facts==nil||facts.stock!=plan.console||!reflect.DeepEqual(facts.initializers,[]string{"ppFree","space","ssFree","errComplex","errBool"})||
      !typedIRStockInventorySameSet(facts.imports,p.StockProfile.packages["fmt"].Imports){
        t.Fatal("actual independent selected stock fmt source initialization census",err)
    }
    // Complete actual earlier fmt startup closure is not reproduced by
    // strconv. This is a mathematical metadata check, never a deletion
    // of the selected source import.
    full,err:=typedIRFlagBoundaryStockClosure(p,[]string{"fmt","strconv"});if err!=nil{t.Fatal(err)}
    cut,err:=typedIRFlagBoundaryStockClosure(p,[]string{"strconv"});if err!=nil{t.Fatal(err)}
    if !full["fmt"]||!full["iter"]||cut["fmt"]||cut["iter"]||len(cut)>=len(full){
        t.Fatal("actual earlier fmt source relation is not the existing redundant import")
    }
    r,err:=prepareTypedIRFlagStartupBoundary(plan);if err!=nil{t.Fatal(err)}
    var edge typedIRFlagBoundaryEdge
    for _,x:=range r.edges{if x.id==r.prior[0]&&x.dep==plan.console{edge=x}}
    if edge.source==nil{t.Fatal("actual earlier fmt selected source edge missing")}
    if effect,err:=prepareTypedIRFlagDormantFmtEffects(r,nil,edge);err==nil||effect!=nil||len(p.Compiler.files)!=0{
        t.Fatal("source facts alone conferred runtime authority")
    }
    saved:=p.StockProfile.packages["fmt"];changed:=saved;changed.Imports=nil
    for _,x:=range saved.Imports{if x!="slices"{changed.Imports=append(changed.Imports,x)}}
    p.StockProfile.packages["fmt"]=changed
    if copied,err:=authenticateTypedIRFlagDormantFmtSource(p,plan.console);err==nil||copied!=nil{
        t.Fatal("copied metadata lost actual fmt iter predecessor",err)
    }
    p.StockProfile.packages["fmt"]=saved
    restored,err:=authenticateTypedIRFlagDormantFmtSource(p,plan.console)
    if err!=nil||!facts.same(restored)||len(p.Compiler.files)!=0{t.Fatal("actual source proof not restored",err)}
}
