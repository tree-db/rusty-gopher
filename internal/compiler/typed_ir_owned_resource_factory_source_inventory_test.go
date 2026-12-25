package compiler

import (
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

const ownedFactoryNeutralEngine=`package engine
type Class uint8
const Alternate Class = 3
type Root struct { code Class }
func (r *Root) Class() Class { return r.code }
type Engine struct { root Root }
type Cursor interface { Next() }
type Base struct { engine *Engine }
type Other struct { engine *Engine }
func (b *Base) Next(){}
func (b *Other) Next(){}
func New() *Engine { return &Engine{} }
func (e *Engine) regular() *Base { return &Base{engine:e} }
func (e *Engine) choose(root *Root) (*Other,error) {
 if root.Class()!=Alternate { return nil,nil }
 return &Other{engine:e},nil
}
func (e *Engine) Walk() Cursor {
 b:=e.regular()
 if a,err:=e.choose(&e.root);a!=nil||err!=nil {
  if err!=nil { return b }
  return a
 }
 return b
}
`
const ownedFactoryNeutralAPI=`package api
import "example.com/factoryscope/engine"
type DB struct { engine *engine.Engine }
func Open() *DB {return &DB{engine:engine.New()}}
func (d *DB) Walk() (engine.Cursor,error) {
 if d==nil {return nil,nil}
 return d.engine.Walk(),nil
}
`
func ownedFactoryNeutralProgram(t *testing.T, engine string)*IRProgram{
 t.Helper()
 root,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 for name,body:=range map[string]string{
  "go.mod":"module example.com/factoryscope\n\ngo 1.26\n",
  "engine/engine.go":engine,
  "api/api.go":ownedFactoryNeutralAPI,
  "cmd/probe/main.go":"package main\nimport \"example.com/factoryscope/api\"\nfunc main(){d:=api.Open();c,_:=d.Walk();c.Next()}\n",
 }{
  path:=filepath.Join(root,filepath.FromSlash(name));if e:=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)}
  if e:=os.WriteFile(path,[]byte(body),0600);e!=nil{t.Fatal(e)}
 }
 p,e:=loadTypedIR(root,"./cmd/probe","omit");if e!=nil{t.Fatal(e)}
 return p
}
func ownedFactoryNeutralSelected(t *testing.T,p *IRProgram)([]*types.Func,[]*types.Named,*types.Func,*types.Const){
 t.Helper()
 a:=p.Compiler.pkgs["example.com/factoryscope/api"].Type.Scope()
 b:=p.Compiler.pkgs["example.com/factoryscope/engine"].Type.Scope()
 method:=func(n *types.Named,name string)*types.Func{
  t.Helper()
  s:=types.NewMethodSet(types.NewPointer(n)).Lookup(n.Obj().Pkg(),name);if s==nil{t.Fatalf("missing %s",name)}
  return s.Obj().(*types.Func)
 }
 db:=a.Lookup("DB").Type().(*types.Named);engine:=b.Lookup("Engine").Type().(*types.Named)
 root:=b.Lookup("Root").Type().(*types.Named)
 funcs:=[]*types.Func{method(db,"Walk"),method(engine,"Walk"),method(engine,"regular"),method(engine,"choose")}
 alts:=[]*types.Named{b.Lookup("Base").Type().(*types.Named),b.Lookup("Other").Type().(*types.Named)}
 return funcs,alts,method(root,"Class"),b.Lookup("Alternate").(*types.Const)
}
func TestTypedIROwnedFactorySourceInventoryActualCrossPackage(t *testing.T){
 p:=ownedFactoryNeutralProgram(t,ownedFactoryNeutralEngine)
 fs,alts,rootClass,excluded:=ownedFactoryNeutralSelected(t,p)
 q,e:=typedIROwnedFactoryInventoryFor(p,fs[0],fs,alts)
 if e!=nil||q==nil||len(q.Declarations)!=4||len(q.Calls)!=3||len(q.Returns)!=8||len(q.ConcreteAlternatives)!=2||q.OwnershipAuthority||!q.RequiresRuntimeAlternativeExclusion{
  t.Fatalf("missing exact factory source inventory: %+v %v",q,e)
 }
 foundField:=false
 for _,c:=range q.Calls{if c.ReceiverField=="example.com/factoryscope/api#DB.engine"{foundField=true}}
 if !foundField{t.Fatal("lost exact source cross-package receiver field")}
 if _,e:=typedIROwnedFactoryRootGateFor(p,fs[3],rootClass,0,excluded);e!=nil{t.Fatal(e)}
 if _,e:=typedIROwnedFactoryInventoryFor(p,fs[0],fs,alts[:1]);e==nil{t.Fatal("accepted omitted alternate")}
 fakePkg:=types.NewPackage(alts[1].Obj().Pkg().Path(),alts[1].Obj().Pkg().Name())
 fakeName:=types.NewTypeName(0,fakePkg,alts[1].Obj().Name(),nil);fakePkg.Scope().Insert(fakeName)
 fake:=types.NewNamed(fakeName,alts[1].Underlying(),nil)
 if _,e:=typedIROwnedFactoryInventoryFor(p,fs[0],fs,[]*types.Named{alts[0],fake});e==nil{t.Fatal("accepted same path/name impostor concrete nominal")}
 unused:=types.NewMethodSet(types.NewPointer(alts[0])).Lookup(alts[0].Obj().Pkg(),"Next").Obj().(*types.Func)
 if _,e:=typedIROwnedFactoryInventoryFor(p,fs[0],append(fs,unused),alts);e==nil{t.Fatal("accepted unreachable selected source")}
 for _,body:=range []string{
  strings.Replace(ownedFactoryNeutralEngine,"root.Class()!=Alternate","root.Class()==Alternate",1),
  strings.Replace(ownedFactoryNeutralEngine,"root.Class()!=Alternate","root.Class()!=Class(3)",1),
  strings.Replace(ownedFactoryNeutralEngine,"if root.Class()!=Alternate","x:=root; if x.Class()!=Alternate",1),
  strings.Replace(ownedFactoryNeutralEngine,"return nil,nil","return &Other{},nil",1),
 }{
  x:=ownedFactoryNeutralProgram(t,body)
  f,_,m,c:=ownedFactoryNeutralSelected(t,x)
  if _,e:=typedIROwnedFactoryRootGateFor(x,f[3],m,0,c);e==nil{t.Fatal("accepted wrong source root class gate")}
 }
}
