package compiler

import (
	"go/types"
	"testing"
)

func TestTypedIROwnedLifecycleActualLayoutObservers(t *testing.T){
	for _,row:=range []struct{suffix string;want bool}{
		{"",true},
		{"func alias(r *Roster)*Roster{return r}",true},
		{"func hiddenField(r *Roster)int{return len(r.value)}",false},
		{"func hiddenCopy(r *Roster)Roster{return *r}",false},
		{"func hiddenNew()*Roster{return new(Roster)}",false},
		{"func hiddenLiteral()*Roster{return &Roster{}}",false},
		{"func hiddenArray()[2]Roster{return [2]Roster{}}",false},
		{"type hiddenRecord struct{ value Roster }",false},
		{"var hiddenMap map[string]Roster",false},
		{"type wrapper struct{ *Roster };func hiddenPromoted(w wrapper)int{return len(w.value)}",false},
		{"type wrapper struct{ *Roster };func hiddenPromoted(w wrapper)bool{x,_:=w.Has(nil);return x}",false},
		{"func (r *Roster) Other()int{return 9};func hiddenMethod(r *Roster)int{return r.Other()}",false},
	}{
		p:=diagnosticCheckedCommand(t,ownedLifecycleV2NeutralSource+"\n"+row.suffix+"\n")
		scope:=p.SourcePackage(1).Type.Scope()
		owner:=scope.Lookup("Roster").Type().(*types.Named)
		child:=scope.Lookup("cursor").Type().(*types.Named)
		contracts:=[]*typedIROwnedLifecycleContract{}
		add:=func(n *types.Named,method,mode string,d *types.Named){
			t.Helper()
			var fn *types.Func
			if mode=="construct_owned"{fn=scope.Lookup(method).(*types.Func)}else{
				sel:=types.NewMethodSet(types.NewPointer(n)).Lookup(n.Obj().Pkg(),method)
				if sel==nil{t.Fatal("missing checked source method")};fn=sel.Obj().(*types.Func)
			}
			c,err:=typedIROwnedLifecycleContractFor(p,n,fn,mode,d)
			if err!=nil{t.Fatal(err)}
			contracts=append(contracts,c)
		}
		add(owner,"Open","construct_owned",nil)
		add(owner,"Get","read_owned",nil)
		add(owner,"Has","read_owned",nil)
		add(owner,"Close","retire_idempotent",nil)
		add(owner,"Walk","derive_owned_interface",child)
		add(child,"Valid","observe_scalar",nil)
		add(child,"Next","operate_void",nil)
		add(child,"View","read_owned",nil)
		add(child,"Close","retire_idempotent",nil)
		if err:=typedIROwnedLifecycleLayoutFence(p,owner,child,contracts);(err==nil)!=row.want{
			t.Fatalf("different original layout observation %q: %v",row.suffix,err)
		}
	}
}
