package compiler

import (
 "go/token"
 "go/types"
 "testing"
)

func TestTypedIROwnedV12DisposableTerminalIsolation(t *testing.T){
 pkg:=types.NewPackage("example.test/terminal","terminal")
 named:=func(name string)*types.Named{
  field:=types.NewField(token.NoPos,pkg,"value",types.Typ[types.Int],false)
  return types.NewNamed(types.NewTypeName(token.NoPos,pkg,name,nil),types.NewStruct([]*types.Var{field},nil),nil)
 }
 owner,child,other:=named("Owner"),named("Child"),named("Other")
 source:=&IRProgram{Types:make([]IRType,1)}
 scratch:=&IRProgram{Types:make([]IRType,1)}
 selection:=&typedIROwnedV12EntryDynamicRoots{program:source,owner:owner,roster:&typedIROwnedV11InterfaceRoster{child:child},layout:&typedIROwnedV11EntryLayoutReport{Status:"checked_entry_source_layout_only",program:source}}
 q:=&typedIRInstanceGraph{selectedSourceProgram:source,archiveCutObservation:&typedIROwnedV11GraphObservation{program:source,entryOnly:true,dynamicRoots:selection}}
 selection.layout.graph=q
 scratch.archiveDisposableTerminal=&typedIROwnedV12DisposableTerminal{scratch:scratch,graph:q,selection:selection}
 if x:=scratch.TypeID(owner);x==0||scratch.Types[x].Kind!=IRTypeNamed||scratch.Types[x].Underlying!=0{t.Fatal("selected scratch owner not terminal")}
 if x:=scratch.TypeID(child);x==0||scratch.Types[x].Kind!=IRTypeNamed||scratch.Types[x].Underlying!=0{t.Fatal("selected scratch child not terminal")}
 if x:=scratch.TypeID(other);x==0||scratch.Types[x].Underlying==0{t.Fatal("unrelated scratch record lost layout")}
 if x:=source.TypeID(owner);x==0||source.Types[x].Underlying==0{t.Fatal("actual source program acquired scratch terminal")}
 copyProgram:=&IRProgram{Types:make([]IRType,1),archiveDisposableTerminal:scratch.archiveDisposableTerminal}
 if x:=copyProgram.TypeID(child);x==0||copyProgram.Types[x].Underlying==0{t.Fatal("different registry acquired scratch terminal")}
}

func TestTypedIROwnedV12CanonicalBuiltinErrorInterface(t *testing.T){
 typ:=types.Universe.Lookup("error").Type()
 iface:=typ.Underlying().(*types.Interface)
 method:=iface.Method(0)
 if !typedIROwnedV12CanonicalErrorInterfaceMethod(typ,method){t.Fatal("actual builtin error.Error rejected")}
 impostor:=types.NewFunc(token.NoPos,nil,"Error",method.Type().(*types.Signature))
 if typedIROwnedV12CanonicalErrorInterfaceMethod(typ,impostor)||typedIROwnedV12CanonicalErrorInterfaceMethod(iface,method){
  t.Fatal("same spelling/signature or unnamed interface accepted as canonical builtin error")
 }
}
