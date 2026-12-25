package compiler

import (
	"go/types"
	"strings"
	"testing"
)

const ownedLifecycleGuardSource=`package main
type closedError string
func(e closedError) Error()string{return string(e)}
var ErrClosed error=closedError("closed")
type Roster struct{ closed bool }
type Cursor interface{ View()([]byte,error); Close()error }
type cursor struct{ parent *Roster; closed bool }
func Open()(*Roster,error){return &Roster{},nil}
func(r *Roster) Close()error{if r==nil||r.closed{return nil};r.closed=true;return nil}
func(r *Roster) Read()([]byte,error){if r==nil||r.closed{return nil,ErrClosed};return []byte{9},nil}
func(r *Roster) Has()(bool,error){if r==nil||r.closed{return false,ErrClosed};return true,nil}
func(r *Roster) Walk()(Cursor,error){if r==nil||r.closed{return nil,ErrClosed};return &cursor{parent:r},nil}
func(c *cursor) View()([]byte,error){if c==nil||c.closed||c.parent==nil||c.parent.closed{return nil,ErrClosed};return []byte{7},nil}
func(c *cursor) Close()error{if c==nil||c.closed{return nil};c.closed=true;return nil}
func main(){}
`

func TestTypedIROwnedLifecycleActualGuardAndRetire(t *testing.T){
	for _,row:=range []struct{name,old,replacement string;want bool}{
		{"exact","","",true},
		{"wrong-error","return nil,ErrClosed};return []byte{9}","return nil,closedError(\"closed\")};return []byte{9}",false},
		{"wrong-zero","return false,ErrClosed","return true,ErrClosed",false},
		{"wrong-order","if r==nil||r.closed{return nil,ErrClosed};return []byte{9}","if r.closed||r==nil{return nil,ErrClosed};return []byte{9}",false},
		{"wrong-retire","r.closed=true","r.closed=false",false},
		{"wrong-parent","c.parent==nil||c.parent.closed","c.parent==nil||c.closed",false},
	}{
		t.Run(row.name,func(t *testing.T){
			src:=ownedLifecycleGuardSource
			if row.old!=""{
				if strings.Count(src,row.old)!=1{t.Fatal("different exact test source")}
				src=strings.Replace(src,row.old,row.replacement,1)
			}
			p:=diagnosticCheckedCommand(t,src)
			scope:=p.SourcePackage(1).Type.Scope()
			owner:=scope.Lookup("Roster").Type().(*types.Named)
			child:=scope.Lookup("cursor").Type().(*types.Named)
			root:=scope.Lookup("ErrClosed").(*types.Var)
			contract:=func(n *types.Named,name,mode string,d *types.Named)*typedIROwnedLifecycleContract{
				t.Helper()
				sel:=types.NewMethodSet(types.NewPointer(n)).Lookup(n.Obj().Pkg(),name)
				if sel==nil{t.Fatal("missing actual source method")}
				got,err:=typedIROwnedLifecycleContractFor(p,n,sel.Obj().(*types.Func),mode,d)
				if err!=nil{t.Fatal(err)}
				return got
			}
			rclose:=contract(owner,"Close","retire_idempotent",nil)
			rc,err:=typedIROwnedLifecycleGuardFor(p,rclose,nil,nil)
			if err!=nil{t.Fatal(err)}
			good:=typedIROwnedLifecycleDirectBoolRetire(p,rc)==nil
			for _,name:=range []string{"Read","Has","Walk"}{
				mode:="read_owned";var d *types.Named
				if name=="Walk"{mode="derive_owned_interface";d=child}
				c:=contract(owner,name,mode,d)
				g,err:=typedIROwnedLifecycleGuardFor(p,c,nil,nil)
				if err!=nil||g.SourceError!=root||g.Closed!=rc.Closed{good=false}
			}
			derive:=contract(owner,"Walk","derive_owned_interface",child)
			parent,err:=typedIROwnedLifecycleDirectParentCapture(p,derive)
			if err!=nil{t.Fatal(err)}
			view:=contract(child,"View","read_view",nil)
			vg,err:=typedIROwnedLifecycleGuardFor(p,view,parent,rc.Closed)
			if err!=nil||vg.SourceError!=root{good=false}
			closeChild:=contract(child,"Close","retire_idempotent",nil)
			cc,err:=typedIROwnedLifecycleGuardFor(p,closeChild,nil,nil)
			if err!=nil||typedIROwnedLifecycleDirectBoolRetire(p,cc)!=nil||vg!=nil&&vg.Closed!=cc.Closed{good=false}
			if good!=row.want{t.Fatalf("different actual original lifecycle guard proof %s: %v",row.name,good)}
		})
	}
}
