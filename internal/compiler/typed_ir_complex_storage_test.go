package compiler

import (
    "go/token"
    "go/types"
    "testing"
)

func TestTypedIRComplexOrdinaryFiniteStorageType(t *testing.T) {
    p:=diagnosticCheckedCommand(t,`package main
type C complex128
type Good struct { A [2]C; P *C; S []C; N int }
type Rec struct { V C; Next *Rec }
type Peer struct { Next *Peer; V C }
type HiddenMap struct { V C; M map[int]int }
type HiddenChan struct { V C; C chan int }
type HiddenInterface struct { V C; A any }
type HiddenCallable struct { V C; F func() }
type HiddenUintptr struct { V C; U uintptr }
type Empty [0]C
type EmptyPtr *Empty
type HiddenEmptyPtr struct { V C; P *[0]int }
type Generic[T any] struct { V C; T T }
func main(){}
`)
    scope:=p.SourcePackage(1).Type.Scope()
    for _,name:=range []string{"C","Good","Rec","Peer","HiddenMap","HiddenChan","HiddenInterface","HiddenCallable","HiddenUintptr","Empty","EmptyPtr","HiddenEmptyPtr","Generic"} {
        typ:=scope.Lookup(name).Type()
        active,done:=map[types.Type]bool{},map[types.Type]bool{}
        got:=typedIRComplexStorageType(typ,p.GoSizes,active,done)
        want:=name=="C"||name=="Good"||name=="Empty"
        if got!=want||len(active)!=0||done[typ]!=want{
            t.Fatalf("%s finite storage=%v want %v (active %d root memo %v)",name,got,want,len(active),done[typ])
        }
    }
    // The positive memo ensures a repeated finite shared DAG does not
    // need exponential traversals; active recursive paths independently
    // refuse rather than accepting by memoizing a premature positive.
    var root types.Type=types.Typ[types.Complex128]
    const depth=20
    for j:=0;j<depth;j++{
        ptr:=types.NewPointer(root)
        root=types.NewStruct([]*types.Var{
            types.NewField(token.NoPos,nil,"A",ptr,false),
            types.NewField(token.NoPos,nil,"B",ptr,false),
        },nil)
    }
    active,done:=map[types.Type]bool{},map[types.Type]bool{}
    if !typedIRComplexStorageType(root,p.GoSizes,active,done)||len(active)!=0||len(done)!=1+2*depth{
        t.Fatalf("wrong shared complex storage proof: active %d done %d",len(active),len(done))
    }
}
