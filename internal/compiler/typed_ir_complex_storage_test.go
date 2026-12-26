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

// The source-scope refusal must precede the ordinary lowering that
// turns a zero/index-only range into a counted loop. In particular a
// constant nil array-pointer range need not evaluate its operand.
func TestTypedIRComplexRangeSourceBoundaryBeforeCountedLowering(t *testing.T){
    for _,row:=range []struct{name,decl,loop string}{
        {"slice-index","var s []complex128",`for i:=range s{println(i)}`},
        {"slice-zero","type C complex64;type R struct{V C};var s []R",`for range s{println(1)}`},
        {"array-index","var a [2]complex64",`for i:=range a{println(i)}`},
        {"array-zero","type C complex128;var a [2]C",`for range a{println(1)}`},
        {"pointer-index","var p *[2]complex128",`for i:=range p{println(i)}`},
        {"pointer-zero","type C complex64;var p *[2]C",`for range p{println(1)}`},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=diagnosticCheckedCommand(t,"package main\n"+row.decl+"\nfunc main(){"+row.loop+"}\n")
            b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
            err=lowerTypedIRInstances(p,b)
            failure,ok:=err.(irLowerFailure)
            if !ok||failure.reason!="typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"||
                failure.span.File==0||int(failure.span.File)>=len(p.Files)||failure.span.Start<0||
                failure.span.End<failure.span.Start||failure.span.End>len(p.Files[failure.span.File].Source)||
                string(p.Files[failure.span.File].Source[failure.span.Start:failure.span.End])!=row.loop{
                t.Fatalf("complex source range bypassed checked prelower refusal: %v",err)
            }
        })
    }
    // Ordinary len of complex storage, and counted ranges over
    // noncomplex storage, still lower and verify as before.
    p:=diagnosticCheckedCommand(t,`package main
var a [2]complex64
var p *[2]complex64
var s []complex128
func main(){
    println(len(a),len(p),len(s))
    for i:=range []int{1,2}{println(i)}
    for range [2]int{}{println(1)}
    var nilp *[2]int
    for i:=range nilp{println(i)}
}
`)
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatalf("ordinary len/noncomplex counted range regressed: %v",err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
}
