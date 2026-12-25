package compiler

// Actual ordinary checked source exercises the recursive unsafe type
// predicate only. No resource plan, provider or runtime admission is
// fabricated by this test.
import (
    "go/ast"
    "go/importer"
    "go/parser"
    "go/token"
    "go/types"
    "testing"
)

func TestTypedIRManualUnsafeExactOpaquePointerTerminals(t *testing.T){
    const source=`package neutral
import "unsafe"
type Outer struct { raw unsafe.Pointer }
type Inner struct { raw unsafe.Pointer }
type Decoy struct { raw unsafe.Pointer }
type Borrowed struct { outer *Outer; inner *Inner }
type DirectValue struct { outer *Outer; inner Inner }
type OtherRaw struct { outer *Outer; raw unsafe.Pointer }
type InnerAlias = Inner
func outerPtr()*Outer { return nil }
func innerPtr()*Inner { return nil }
func aliasPtr()*InnerAlias { return nil }
func decoyPtr()*Decoy { return nil }
func rawPtr()*unsafe.Pointer { return nil }
func both(a *Outer,b *Inner)(*Outer,*Inner){ return a,b }
`
    fs:=token.NewFileSet()
    file,err:=parser.ParseFile(fs,"neutral.go",source,parser.SkipObjectResolution)
    if err!=nil{t.Fatal(err)}
    cfg:=types.Config{Importer:importer.Default(),GoVersion:"go1.26",Sizes:types.SizesFor("gc","amd64")}
    pkg,err:=cfg.Check("example.invalid/opaque_types",fs,[]*ast.File{file},nil)
    if err!=nil{t.Fatal(err)}
    named:=func(name string)*types.Named{
        obj,ok:=pkg.Scope().Lookup(name).(*types.TypeName)
        if !ok{t.Fatal("missing actual checked original type",name)}
        n,ok:=types.Unalias(obj.Type()).(*types.Named)
        if !ok||n.Obj()!=obj{t.Fatal("different actual checked original nominal",name)}
        return n
    }
    signature:=func(name string)*types.Signature{
        obj,ok:=pkg.Scope().Lookup(name).(*types.Func)
        if !ok{t.Fatal("missing actual checked original function",name)}
        sig,ok:=obj.Type().(*types.Signature)
        if !ok{t.Fatal("missing actual checked original signature",name)}
        return sig
    }
    outer,inner,decoy:=named("Outer"),named("Inner"),named("Decoy")
    if outer==inner||inner==decoy||outer==decoy||
        !types.Identical(outer.Underlying(),inner.Underlying())||
        !types.Identical(inner.Underlying(),decoy.Underlying()){
        t.Fatal("expected three different actual nominal identities with same raw-pointer layout")
    }
    outerPtr:=signature("outerPtr").Results().At(0).Type()
    innerPtr:=signature("innerPtr").Results().At(0).Type()
    aliasPtr:=signature("aliasPtr").Results().At(0).Type()
    decoyPtr:=signature("decoyPtr").Results().At(0).Type()
    rawPtr:=signature("rawPtr").Results().At(0).Type()
    both:=signature("both")
    if typedIRManualUnsafeFreeType(outerPtr,map[types.Type]bool{})||
        typedIRManualUnsafeFreeType(innerPtr,map[types.Type]bool{})||
        !typedIRManualUnsafeFreeActiveType(outerPtr,map[types.Type]bool{},outer)||
        typedIRManualUnsafeFreeActiveType(innerPtr,map[types.Type]bool{},outer)||
        typedIRManualUnsafeFreeActiveType(both,map[types.Type]bool{},outer){
        t.Fatal("old no-terminal or single exact terminal behavior changed")
    }
    terminals:=map[*types.Named]bool{outer:true,inner:true}
    for _,tc:=range []struct{name string;ty types.Type;want bool}{
        {"outer_pointer",outerPtr,true},
        {"inner_pointer",innerPtr,true},
        {"same_canonical_alias_pointer",aliasPtr,true},
        {"same_signature_two_independent_pointers",both,true},
        {"recursive_pointer_fields_only",named("Borrowed"),true},
        {"outer_bare_value",outer,false},
        {"inner_bare_value",inner,false},
        {"same_layout_different_nominal_pointer",decoyPtr,false},
        {"direct_unsafe_pointer",types.Typ[types.UnsafePointer],false},
        {"pointer_to_raw_unsafe_pointer",rawPtr,false},
        {"bare_owned_nominal_in_aggregate",named("DirectValue"),false},
        {"unrelated_raw_unsafe_field",named("OtherRaw"),false},
    }{
        t.Run(tc.name,func(t *testing.T){
            got:=typedIRManualUnsafeFreeActiveTypeWithOpaqueTerminals(tc.ty,map[types.Type]bool{},terminals)
            if got!=tc.want{t.Fatalf("exact checked type terminal result: got %v, want %v",got,tc.want)}
        })
    }
    // A successful terminal traversal must not mark the nominal's
    // underlying bare value as proved. The active IR scan shares seen
    // across symbols, so exercise the same traversal order.
    seen:=map[types.Type]bool{}
    if !typedIRManualUnsafeFreeActiveTypeWithOpaqueTerminals(both,seen,terminals)||
        typedIRManualUnsafeFreeActiveTypeWithOpaqueTerminals(inner,seen,terminals){
        t.Fatal("opaque pointer traversal incorrectly certified the underlying bare value")
    }
}
