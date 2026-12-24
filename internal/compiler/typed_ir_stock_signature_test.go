package compiler

import (
    "go/types"
    "testing"
)

func TestTypedIRStockFunctionSignatureCanonicalInterning(t *testing.T){
    pkg,_:=typedIRInterfaceCheck(t,"example/stock_function_signature",`package stock_function_signature
type Owner struct{}
func (Owner) Match(a,b []int) bool { return false }
func (Owner) Predicate(a,b int) bool { return false }
func Equivalent[S ~[]E,E comparable](a,b S) bool { return false }
`)
    fn,_:=pkg.Scope().Lookup("Equivalent").(*types.Func)
    owner:=pkg.Scope().Lookup("Owner").Type()
    methods:=types.NewMethodSet(owner)
    match,_:=methods.Lookup(nil,"Match").Obj().(*types.Func)
    predicate,_:=methods.Lookup(nil,"Predicate").Obj().(*types.Func)
    declared:=fn.Type().(*types.Signature)
    actual,err:=types.Instantiate(types.NewContext(),declared,[]types.Type{
        types.NewSlice(types.Typ[types.Int]),types.Typ[types.Int],
    },true)
    if err!=nil{t.Fatal(err)}
    p:=&IRProgram{Types:make([]IRType,1)}
    id:=p.TypeID(match.Type())
    if p.TypeID(actual)!=id{t.Fatal("identical Go callable signatures did not intern together")}
    retained,_:=p.Types[id].Go.(*types.Signature)
    if retained==nil||retained.Recv()==nil{t.Fatal("actual method declaration metadata was not retained")}
    origin,callable:=typedIRStockFunctionSignatures(fn,retained)
    if origin!=declared||origin.Recv()!=nil||callable==nil||callable.Recv()!=nil||!types.Identical(actual,callable){
        t.Fatal("receiverless stock function declaration/callable identity not separately preserved")
    }
    if fake,_:=typedIRStockFunctionSignatures(match,retained);fake!=nil{
        t.Fatal("a real method was incorrectly treated as a package function declaration")
    }
    // A callable parameter likewise uses Go function signature
    // identity, not inert receiver metadata of a bound method value.
    callback:=typedIRStockCallableSignature(predicate.Type())
    sig:=predicate.Type().(*types.Signature)
    if callback==nil||callback.Recv()!=nil||!types.Identical(callback,sig){
        t.Fatal("callback signature normalization changed its actual parameter/result identity")
    }
}
