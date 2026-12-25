package compiler

import (
    "go/types"
    "testing"
)

func TestTypedIRComplexOrdinaryScalarMapType(t *testing.T) {
    p:=diagnosticCheckedCommand(t,`package main
type C complex64
type D complex128
type Good map[C]D
type GoodKey map[C]int
type GoodValue map[int]D
type Noncomplex map[int]int
type AggregateKey map[[1]C]int
type AggregateValue map[C][1]D
type Nested map[C]map[int]D
type Wrapped struct { M map[C]D }
type AnyValue map[C]any
type HookValue map[C]func()
type Generic[T any] map[C]T
func main(){}
`)
    scope:=p.SourcePackage(1).Type.Scope()
    for _,name:=range []string{"Good","GoodKey","GoodValue","Noncomplex","AggregateKey","AggregateValue","Nested","Wrapped","AnyValue","HookValue","Generic"}{
        typ:=scope.Lookup(name).Type()
        m,ok:=typedIRComplexScalarMap(typ,p.GoSizes)
        want:=name=="Good"||name=="GoodKey"||name=="GoodValue"
        if ok!=want||(m!=nil)!=want{t.Fatalf("%s scalar map=%v want %v",name,ok,want)}
        if want {
            actual:=types.Unalias(typ).Underlying().(*types.Map)
            if m!=actual||!types.Identical(m.Key(),actual.Key())||!types.Identical(m.Elem(),actual.Elem()){
                t.Fatalf("%s lost actual checked map identity",name)
            }
        }
        // The existing finite aggregate closure must not admit map-containing
        // shapes merely because their scalar component representations exist.
        if typedIRComplexStorageType(typ,p.GoSizes,map[types.Type]bool{},map[types.Type]bool{}){
            t.Fatalf("%s entered finite non-map storage closure",name)
        }
    }
}
