package compiler

import (
	"go/types"
	"strings"
	"testing"
)

// Independent ordinary Go source. No TreeDB names, fixture recognition,
// native resources or compiler-owned implementation in the checked AST.
const ownedLifecycleV2NeutralSource = `package main
type Options struct { Limit int; Label string }
type Roster struct { value []byte; closed bool }
type Cursor interface { Valid() bool; Next(); View() ([]byte,error); Close() error }
type cursor struct { parent *Roster; index int; closed bool }
func Open(o Options) (*Roster,error) { return &Roster{value: []byte(o.Label)},nil }
func (r *Roster) Get(key []byte) ([]byte,error) { return append([]byte(nil),r.value...),nil }
func (r *Roster) Has(key []byte) (bool,error) { return len(r.value)>0,nil }
func (r *Roster) Close() error { if r!=nil { r.closed=true }; return nil }
func (r *Roster) Walk() (Cursor,error) { return &cursor{parent:r},nil }
func (c *cursor) Valid() bool { return c.index==0 && !c.closed }
func (c *cursor) Next() { c.index++ }
func (c *cursor) View() ([]byte,error) { return c.parent.Get(nil) }
func (c *cursor) Close() error { c.closed=true; return nil }
func main(){ r,_:=Open(Options{Label:"hello"}); c,_:=r.Walk(); if c.Valid(){ c.Next() }; _=c.Close(); _=r.Close(); _=r.Close() }
`

func TestTypedIROwnedLifecycleV2ActualCheckedContracts(t *testing.T) {
	p:=diagnosticCheckedCommand(t,ownedLifecycleV2NeutralSource)
	scope:=p.SourcePackage(1).Type.Scope()
	owner:=scope.Lookup("Roster").Type().(*types.Named)
	child:=scope.Lookup("cursor").Type().(*types.Named)
	method:=func(n *types.Named,name string)*types.Func{
		t.Helper()
		s:=types.NewMethodSet(types.NewPointer(n)).Lookup(n.Obj().Pkg(),name)
		if s==nil{t.Fatalf("missing checked method %s",name)}
		return s.Obj().(*types.Func)
	}
	contract:=func(n *types.Named,fn *types.Func,mode string,d *types.Named)*typedIROwnedLifecycleContract{
		t.Helper()
		c,err:=typedIROwnedLifecycleContractFor(p,n,fn,mode,d)
		if err!=nil||c==nil||len(c.ABI)!=64||c.Declaration.origin!=fn||c.Declaration.BodySHA256==""{
			t.Fatalf("missing actual %s contract: %+v %v",mode,c,err)
		}
		return c
	}
	open:=contract(owner,scope.Lookup("Open").(*types.Func),"construct_owned",nil)
	get:=contract(owner,method(owner,"Get"),"read_owned",nil)
	has:=contract(owner,method(owner,"Has"),"read_owned",nil)
	close:=contract(owner,method(owner,"Close"),"retire_idempotent",nil)
	derive:=contract(owner,method(owner,"Walk"),"derive_owned_interface",child)
	valid:=contract(child,method(child,"Valid"),"observe_scalar",nil)
	next:=contract(child,method(child,"Next"),"operate_void",nil)
	view:=contract(child,method(child,"View"),"read_owned",nil)
	childClose:=contract(child,method(child,"Close"),"retire_idempotent",nil)
	if get.ABI==has.ABI||close.ABI==childClose.ABI||open.Declaration.ID!="go.func/v1:arbitrary/diagnostics#Open"||
		get.Declaration.ID!="go.method/v1:arbitrary/diagnostics#Roster.Get"{
		t.Fatal("resource ABI or stable checked declaration lost its actual identity")
	}
	for _,c:=range []*typedIROwnedLifecycleContract{open,derive}{
		if err:=typedIROwnedLifecycleDirectFreshReturns(p,c);err!=nil{t.Fatal(err)}
	}
	if err:=typedIROwnedLifecycleDerivedMethods(derive,[]*typedIROwnedLifecycleContract{valid,next,view,childClose});err!=nil{t.Fatal(err)}
	parent,err:=typedIROwnedLifecycleDirectParentCapture(p,derive)
	if err!=nil||parent==nil||parent.Name()!="parent"{t.Fatalf("missing exact checked source parent field: %v %v",parent,err)}
	for _,bad:=range [][]*typedIROwnedLifecycleContract{
		{valid,next,view},{valid,next,view,close},{valid,next,view,view},
	}{
		if err:=typedIROwnedLifecycleDerivedMethods(derive,bad);err==nil{t.Fatal("incomplete/foreign/duplicate concrete method set")}
	}
	if _,err:=typedIROwnedLifecycleContractFor(p,owner,method(owner,"Get"),"retire_idempotent",nil);err==nil{t.Fatal("wrong actual result mode accepted")}
	if _,err:=typedIROwnedLifecycleContractFor(p,owner,method(owner,"Walk"),"derive_owned_interface",owner);err==nil{t.Fatal("wrong concrete dynamic nominal accepted")}
	// Canonical original ABI changes when an options field layout
	// changes, even though the display signature remains Open(Options).
	revised:=diagnosticCheckedCommand(t,strings.Replace(ownedLifecycleV2NeutralSource,"Limit int","Limit int64",1))
	ns:=revised.SourcePackage(1).Type.Scope()
	changed,err:=typedIROwnedLifecycleContractFor(revised,ns.Lookup("Roster").Type().(*types.Named),
		ns.Lookup("Open").(*types.Func),"construct_owned",nil)
	if err!=nil||changed.ABI==open.ABI||changed.Declaration.ID!=open.Declaration.ID{
		t.Fatalf("changed checked record shape lost stable declaration/ABI distinction: %+v %v",changed,err)
	}
	// Same-name interface method signature drift must change the derived
	// ABI, even if the declaration ID and selected nominal are unchanged.
	methodChanged:=strings.NewReplacer("c.Next()","c.Next(1)","Next()","Next(step int)","c.index++","c.index+=step").Replace(ownedLifecycleV2NeutralSource)
	md:=diagnosticCheckedCommand(t,methodChanged)
	ms:=md.SourcePackage(1).Type.Scope()
	mowner:=ms.Lookup("Roster").Type().(*types.Named)
	mder,err:=typedIROwnedLifecycleContractFor(md,mowner,method(mowner,"Walk"),"derive_owned_interface",ms.Lookup("cursor").Type().(*types.Named))
	if err!=nil||mder.ABI==derive.ABI||mder.Declaration.ID!=derive.Declaration.ID{
		t.Fatalf("same-name interface member signature drift lost: %+v %v",mder,err)
	}
	// An interface value or delegated factory is not transparent
	// concrete return provenance in this first direct-only theorem.
	bad:=diagnosticCheckedCommand(t,strings.Replace(ownedLifecycleV2NeutralSource,
		"return &cursor{parent:r},nil","var x Cursor = &cursor{parent:r}; return x,nil",1))
	bs:=bad.SourcePackage(1).Type.Scope()
	bn:=bs.Lookup("Roster").Type().(*types.Named)
	bder,err:=typedIROwnedLifecycleContractFor(bad,bn,method(bn,"Walk"),"derive_owned_interface",bs.Lookup("cursor").Type().(*types.Named))
	if err!=nil{t.Fatal(err)}
	if err:=typedIROwnedLifecycleDirectFreshReturns(bad,bder);err==nil{t.Fatal("unproved delegated return accepted")}
	// A fresh outer concrete allocation can still fail the exact
	// checked parent relation (and confers no ownership grant).
	other:=diagnosticCheckedCommand(t,strings.Replace(ownedLifecycleV2NeutralSource,"&cursor{parent:r}","&cursor{parent:&Roster{}}",1))
	os:=other.SourcePackage(1).Type.Scope()
	on:=os.Lookup("Roster").Type().(*types.Named)
	od,err:=typedIROwnedLifecycleContractFor(other,on,method(on,"Walk"),"derive_owned_interface",os.Lookup("cursor").Type().(*types.Named))
	if err!=nil{t.Fatal(err)}
	if err:=typedIROwnedLifecycleDirectFreshReturns(other,od);err!=nil{t.Fatal(err)}
	if _,err:=typedIROwnedLifecycleDirectParentCapture(other,od);err==nil{t.Fatal("fresh outer allocation with different parent accepted")}
}
