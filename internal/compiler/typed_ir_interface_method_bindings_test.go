package compiler

import (
	"go/types"
	"testing"
)

func TestTypedIRInterfaceMethodConcreteSymbolDoesNotInternTemplate(t *testing.T) {
	p:=typedIRInstanceTestPackage(t,`package main
type I[T any] interface { M(T) T }
type Identity[T any] struct{}
func (Identity[T]) M(x T)T { return x }
type Holder[T any] struct { I[T] }
func Call[T any](i I[T],x T)T {
 f:=i.M
 expr:=I[T].M
 wrapped:=Holder[T]{I:i}
 projected:=wrapped.M
 method:=Holder[T].M
 return f(expr(i,projected(method(wrapped,i.M(x)))))
}
func main(){println(Call[int](Identity[int]{},1),Call[string](Identity[string]{},"b"))}
`)
	q,err:=buildTypedIRInstanceGraph([]*Package{p},[]typedIRRoot{{Func:typedIRNamedFunction(t,p,"main")}})
	if err!=nil{t.Fatal(err)}
	ir:=&IRProgram{Packages:[]IRPackage{{},{ID:1,Source:p}},
		Types:make([]IRType,1),Symbols:make([]IRSymbol,1),packageIDs:map[*types.Package]IRPackageID{p.Type:1}}
	b,err:=newTypedIRInstanceBindings(ir,q);if err!=nil{t.Fatal(err)}
	fn:=typedIRNamedFunction(t,p,"Call")
	var previous IRSymbolID
	for _,kind:=range []types.BasicKind{types.Int,types.String}{
		actual:=types.Typ[kind]
		inst:=typedIRInstanceByArgs(t,q,fn,actual)
		var unique IRSymbolID
		count:=0
		for _,ref:=range q.refs[inst.ID] {
			if !ref.DynamicInterface {continue}
			id,err:=b.InterfaceMethodSymbol(ref);if err!=nil{t.Fatal(err)}
			if unique!=0&&id!=unique{t.Fatal("bound and explicit method split same concrete signature")}
			unique=id;count++
			sig:=ir.Types[ir.Symbols[id].Type]
			if sig.Kind!=IRTypeSignature||len(sig.Params)!=1||len(sig.Results)!=1||
				!types.Identical(ir.Types[sig.Params[0]].Go,actual)||
				!types.Identical(ir.Types[sig.Results[0]].Go,actual){
				t.Fatal("abstract generic interface method escaped as a template signature")
			}
		}
		if count!=5||unique==0||unique==previous{t.Fatalf("actual distinct dynamic method symbols incomplete: %d",count)}
		previous=unique
	}
	for _,typ:=range ir.Types[1:]{
		if typ.Kind==IRTypeParam{t.Fatal("unbound interface template type entered concrete symbol table")}
	}
}
