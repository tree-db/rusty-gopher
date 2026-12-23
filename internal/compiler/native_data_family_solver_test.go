package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"testing"
)

func nativeDataTestHas(s nativeDataFamilySummary,want types.Type)bool {
	for _,got:=range s.types {if types.Identical(got,want) {return true}}
	return false
}

func TestNativeDataPhysicalNarrowingSemantics(t *testing.T) {
	p:=types.NewPackage("example.invalid/error-filter","filter")
	n:=types.NewNamed(types.NewTypeName(token.NoPos,p,"failure",nil),types.NewStruct(nil,nil),nil)
	ptr:=types.NewPointer(n)
	recv:=types.NewVar(token.NoPos,p,"recv",ptr)
	n.AddMethod(types.NewFunc(token.NoPos,p,"Error",types.NewSignature(recv,types.NewTuple(),
		types.NewTuple(types.NewVar(token.NoPos,nil,"",types.Typ[types.String])),false)))
	errType:=types.Universe.Lookup("error").Type()
	opaque:=nativeDataTerm{at:ast.NewIdent("unknownProvider"),kind:nativeDataForeign}
	src:=nativeDataFamilySummary{types:[]types.Type{ptr,types.Typ[types.Int],types.Typ[types.String]},nilValue:true,pending:[]nativeDataTerm{opaque}}
	guard:=nativeDataTerm{at:ast.NewIdent("guard"),kind:nativeDataNarrow,narrow:[]types.Type{errType}}
	got:=filterNativeDataFamily(src,guard)
	if len(got.types)!=1 || !nativeDataTestHas(got,ptr) || got.nilValue || len(got.pending)!=2 {t.Fatal("error guard did not retain exact nominal and unresolved edges")}
	guard.exclude=[]types.Type{ptr};guard.mayNil=true
	got=filterNativeDataFamily(src,guard)
	if len(got.types)!=0 || !got.nilValue || len(got.pending)!=2 {t.Fatal("earlier concrete case / comma-ok nil lost")}
	guard=nativeDataTerm{at:ast.NewIdent("default"),kind:nativeDataNarrow,narrowAll:true,
		exclude:[]types.Type{errType,types.Typ[types.Int]},narrowNil:true}
	got=filterNativeDataFamily(src,guard)
	if len(got.types)!=1 || !nativeDataTestHas(got,types.Typ[types.String]) || !got.nilValue || len(got.pending)!=2 {
		t.Fatal("default failed to exclude both explicit types or preserve unresolved producer")
	}
	closed:=nativeDataFamilySummary{types:[]types.Type{types.Typ[types.Int]}}
	bottom:=filterNativeDataFamily(closed,guard)
	if len(bottom.types)!=0 || bottom.nilValue || len(bottom.pending)!=0 || !bottom.filteredBottom {
		t.Fatal("closed guarded-out source should not become an unknown cycle")
	}
	cycle:=filterNativeDataFamily(nativeDataFamilySummary{},guard)
	if cycle.filteredBottom {t.Fatal("unseeded cycle is not an authenticated empty guard")}
}

func TestNativeDataMutualSlotFixedPoint(t *testing.T) {
	anyType:=types.Universe.Lookup("any").Type()
	a,b:=types.NewVar(token.NoPos,nil,"a",anyType),types.NewVar(token.NoPos,nil,"b",anyType)
	child:=nativeDataTerm{at:ast.NewIdent("childHeader"),kind:nativeDataChild}
	graph:=&nativeDataResultGraph{slot:map[*types.Var][]nativeDataTerm{
		a:{{kind:nativeDataSlot,slot:b},{kind:nativeDataConcrete,t:types.Typ[types.Int]}},
		b:{{kind:nativeDataSlot,slot:a},{kind:nativeDataConcrete,t:types.Typ[types.String]},{kind:nativeDataNil},child},
	}}
	got:=solveNativeDataFamilies(graph,nil,[]nativeDataTerm{{kind:nativeDataSlot,slot:a}})
	if len(got.types)!=2 || !nativeDataTestHas(got,types.Typ[types.Int]) || !nativeDataTestHas(got,types.Typ[types.String]) ||
		!got.nilValue || len(got.pending)!=1 || got.pending[0].at!=child.at {
		t.Fatal("mutual slot family failed to retain all concrete/nil/unresolved origins")
	}
}
