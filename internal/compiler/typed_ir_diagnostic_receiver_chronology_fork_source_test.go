package compiler

import (
 "go/ast"
 "go/token"
 "runtime"
 "slices"
 "testing"
)

// The real disposable formatter diagnostic graph must preserve the
// independently checked ordinary bound-call proof without sharing
// its original writable snapshot maps or resealing current IR/source.
func TestTypedIRDiagnosticReceiverChronologyForkSource(t *testing.T){
 p:=frozenArrayCheckedPhysicalCommand(t,`package main
type Word int
func(w Word) Read(n int)int{return int(w)+n}
func main(){
 w:=Word(7)
 w=Word(9)
 n:=w.Read(3)
 println(n)
}
`)
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
 b,err:=prepareTypedIRReachableFunctions(p)
 if err!=nil{t.Fatal(err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 inventory,err:=collectTypedIRInterfaceInventory(p,b)
 if err!=nil{t.Fatal(err)}
 entry:=p.Function(p.Entry)
 if entry==nil{t.Fatal("actual original ordinary calling frame missing")}
 old:=b.receiverChronology[entry]
 if old==nil||len(old.sites)!=1||len(old.rootSnapshots)!=1||len(old.rootSnapshots[0].syntax)==0{
  t.Fatal("actual original sealed receiver/source-root roster missing")
 }
 var value IRValueID
 for id:=range old.sites{value=id}
 var call IRInstr
 calls:=0
 for _,block:=range entry.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRCall&&op.Callee==value{calls++;call=op}
 }}
 if calls!=1||value==0{t.Fatal("actual sole original bound receiver call missing")}
 checked:=func(bindings *typedIRInstanceBindings)(*typedIRStaticCallableEdge,error){
  index:=newTypedIRStaticCallableIndex(bindings,entry,newTypedIRRecursiveMethodFileIndex(bindings.Program))
  if index==nil{t.Fatal("actual ordinary receiver source index missing")}
  return typedIRCheckedStaticCallableEdgeWithIndex(bindings,entry,call,index)
 }
 original,err:=checked(b)
 if err!=nil||original==nil||original.target==nil||original.sourceCall==nil||original.ref.Kind!=typedIRBoundMethod{
  t.Fatal("actual normal original bound method source edge missing",err)
 }
 fork:=func()*typedIRInterfaceInventory{
  t.Helper()
  private,err:=typedIRDiagnosticInterfaceFork(inventory)
  if err!=nil||private==nil||private.bindings==nil{t.Fatal("actual independent formatter diagnostic fork refused",err)}
  copied:=private.bindings.receiverChronology[entry]
  if copied==nil||copied==old||copied.program==p||copied.bindings==b||copied.program!=private.bindings.Program||
     copied.bindings!=private.bindings||copied.function!=entry||copied.instance==old.instance||
     copied.instance!=private.bindings.Graph.Instance(old.instance.ID)||copied.source!=old.source||copied.info!=old.info||
     len(copied.sites)!=1||len(copied.rootSnapshots)!=1{
   t.Fatal("actual formatter fork borrowed original receiver chronology ownership")
  }
  edge,err:=checked(private.bindings)
  if err!=nil||edge==nil||edge.target!=original.target||edge.sourceCall!=original.sourceCall||
     !typedIRSameBoundMethodRef(edge.ref,original.ref)||
     edge.constructorBlock!=original.constructorBlock||edge.constructorIndex!=original.constructorIndex||
     edge.callBlock!=original.callBlock||edge.callIndex!=original.callIndex{
   t.Fatal("actual formatter fork did not retain original independently checked bound edge",err)
  }
  return private
 }
 private:=fork()
 copied:=private.bindings.receiverChronology[entry]
 // Source root bytes belong to the fork's copy of the original
 // snapshot. Alter only that stored copy; the original source and
 // normal receiver authority remain unchanged.
 before:=old.rootSnapshots[0].syntax[0]
 if copied.rootSnapshots[0].syntax[0]!=before{t.Fatal("actual fork source snapshot differs before control")}
 copied.rootSnapshots[0].syntax[0]^=1
 restoreBytes:=func(){copied.rootSnapshots[0].syntax[0]=before};defer restoreBytes()
 if old.rootSnapshots[0].syntax[0]!=before{t.Fatal("actual diagnostic snapshot mutation reached original")}
 if edge,err:=checked(private.bindings);err==nil||edge!=nil{t.Fatal("actual changed fork-only frozen root snapshot gained receiver authority")}
 if edge,err:=checked(b);err!=nil||edge==nil{t.Fatal("fork-only snapshot mutation changed normal checked receiver edge",err)}
 restoreBytes()
 // The saved site map also belongs to the fork, independently of
 // the original program's checked receipt map.
 site:=copied.sites[value];delete(copied.sites,value)
 restoreSite:=func(){copied.sites[value]=site};defer restoreSite()
 if _,ok:=old.sites[value];!ok{t.Fatal("fork-only site removal changed original source receipt")}
 if edge,err:=checked(private.bindings);err==nil||edge!=nil{t.Fatal("actual missing fork source site acquired receiver authority")}
 restoreSite()
 if edge,err:=checked(private.bindings);err!=nil||edge==nil{t.Fatal("actual fork source receipt did not restore",err)}
 // Keep every source node identity, checked receiver subtree and
 // original physical body, but move the actual prior assignment
 // and the call's statement inside the same enclosing root.
 statements:=slices.Clone(entry.Body.List)
 beforeCall,callIndex:=-1,-1
 for j,stmt:=range statements{
  if a,ok:=stmt.(*ast.AssignStmt);ok&&a.Tok==token.ASSIGN{
   if beforeCall>=0{t.Fatal("actual original single prior assignment differs")};beforeCall=j
  }
  contains:=false;ast.Inspect(stmt,func(node ast.Node)bool{if node==original.sourceCall{contains=true};return true})
  if contains{if callIndex>=0{t.Fatal("duplicate actual original bound call statement")};callIndex=j}
 }
 if beforeCall<0||callIndex!=beforeCall+1{t.Fatal("actual original enclosing statement order differs")}
 changed:=slices.Clone(statements);changed[beforeCall],changed[callIndex]=changed[callIndex],changed[beforeCall]
 entry.Body.List=changed
 restoreSource:=func(){entry.Body.List=statements};defer restoreSource()
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("actual AST-only order adversary must preserve physical verifier",err)}
 if !typedIRDiagnosticInterfaceGraphUnchanged(inventory){t.Fatal("actual source-only adversary changed original physical inventory")}
 if fresh,err:=typedIRDiagnosticInterfaceFork(inventory);err==nil||fresh!=nil{
  t.Fatal("formatter diagnostic fork resealed changed original AST source")
 }
 restoreSource();if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 if !typedIRDiagnosticInterfaceGraphUnchanged(inventory){t.Fatal("actual original source did not restore")}
 fork()
}
