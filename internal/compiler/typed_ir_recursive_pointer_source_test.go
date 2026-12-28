package compiler

import (
    "fmt"
    "go/types"
    "strings"
    "testing"
)

// Distinct ordinary source exercises both a self-edge and a mutual
// recursive named pointer SCC with acyclic live values. Direct pointer
// headers preserve assignability, nilness and pointer identity.
const typedIRRecursivePointerPositiveSource = `package main
type Link *Link
type A *B
type B *A
func main(){
 var zero Link
 one:=new(Link)
 two:=new(Link)
 *one=two
 var alias Link=one
 var left A
 var right B
 x:=new(A)
 y:=new(B)
 *x=y
 var xa B=x
 var ya A=y
 println(zero==nil,alias==one,alias!=two,*one==two,left==nil,right==nil,xa==x,ya==y,*x==ya,*y==nil)
}
`
func TestTypedIRRecursiveNamedPointerFiniteSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const method="recursive named pointers require checked ordinary finite nominal-pointer storage"
    cases:=[]struct{name,src string;accept bool}{
        {"closed",typedIRRecursivePointerPositiveSource,true},
        {"interface",strings.Replace(typedIRRecursivePointerPositiveSource,"println(zero==nil","var observed any=alias; _=observed; println(zero==nil",1),false},
        {"closure",strings.Replace(typedIRRecursivePointerPositiveSource,"println(zero==nil","f:=func()*Link{return alias}; _=f(); println(zero==nil",1),false},
        {"unrelated-recursive-slice",strings.Replace(typedIRRecursivePointerPositiveSource,"type A *B","type S []S\ntype A *B",1),false},
    }
    for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
        if tc.name=="unrelated-recursive-slice"{tc.src=strings.Replace(tc.src,"var zero Link","var s S; _=s; var zero Link",1)}
        p:=readableStraightActualSource(t,tc.src)
        q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err==nil{
            if q==nil||stock==nil||!stock.matches(p,q){t.Fatal("different exact ordinary source profile")}
            err=emitTypedIR(p,q)
        }
        if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual ordinary checked recursive pointer graph invalid",e)}
        if !tc.accept{
            if err==nil{t.Fatal("unproved recursive pointer mixed use acquired ordinary authority")}
            t.Logf("actual exact adjacent recursive pointer refusal: %v (private pointer route diagnostic=%t)",err,strings.Contains(err.Error(),method))
            return
        }
        if err!=nil{t.Fatal("actual closed recursive pointer source refused",err)}
        f:=readableStraightActualFunction(t,p,"main")
        sp:=p.SourcePackage(f.Package)
        members:=typedIRRecursivePointerMembers(p)
        if sp==nil||sp.Type==nil||len(members)!=3{t.Fatal("different actual finite recursive pointer SCC roster")}
        want:=map[string]string{"Link":"Link","A":"B","B":"A"}
        seen:=map[string]bool{}
        raw:=string(p.Compiler.files["src/go_memory_types.rs"])
        for id,m:=range members{
            target,ok:=members[m.elem]
            if !ok||m.id!=id||m.named.Obj()!=sp.Type.Scope().Lookup(m.named.Obj().Name())||
                target.named.Obj().Name()!=want[m.named.Obj().Name()]||seen[m.named.Obj().Name()]||
                !types.Identical(m.named.Underlying(),p.Types[m.underlying].Go){t.Fatal("different actual checked named recursive pointer edge")}
            seen[m.named.Obj().Name()]=true
            line:=fmt.Sprintf("pub struct RecursivePointer_%d(crate::go_memory::Ptr<crate::go_memory_types::RecursivePointer_%d>);",id,m.elem)
            if strings.Count(raw,line)!=1{t.Fatal("different finite Rust nominal shell",line)}
        }
        if len(seen)!=len(want)||strings.Contains(raw,"pub struct RecursiveSlice_"){t.Fatal("different exact selected nominal pointer declarations")}
    })}
}
