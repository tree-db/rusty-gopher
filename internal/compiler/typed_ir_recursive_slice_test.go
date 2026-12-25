package compiler

import (
    "strings"
    "testing"
)

func TestTypedIRRecursiveNominalSliceSCC(t *testing.T){
    p:=diagnosticCheckedCommand(t,`package main
type T []T
type A []B
type B []A
type U []T
type Plain []int
func count(args ...T) int {return len(args)}
func main(){var t T;var a A;var b B;var u U;var plain Plain
println(t==nil,a==nil,b==nil,u==nil,plain==nil,count(t))}
`)
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    actual:=map[string]IRTypeID{}
    scope:=p.SourcePackage(1).Type.Scope()
    for _,name:=range []string{"T","A","B","U","Plain"}{
        want:=scope.Lookup(name).Type()
        for _,row:=range p.Types{
            if row.Go==want{
                if _,ok:=actual[name];ok{t.Fatalf("duplicate actual named type %s",name)}
                actual[name]=row.ID
            }
        }
        if actual[name]==0{t.Fatalf("missing actual named type %s",name)}
    }
    members:=typedIRRecursiveSliceMembers(p)
    if len(members)!=3||members[actual["T"]].elem!=actual["T"]||members[actual["A"]].elem!=actual["B"]||
        members[actual["B"]].elem!=actual["A"]{t.Fatalf("different actual recursive slice SCC")}
    if _,ok:=members[actual["U"]];ok{t.Fatal("noncycle predecessor became nominal SCC member")}
    if _,ok:=members[actual["Plain"]];ok{t.Fatal("ordinary named slice became nominal SCC member")}
    plan,err:=prepareTypedIRRecursiveSlices(p,nil)
    if err!=nil||plan==nil||len(plan.members)!=3{t.Fatalf("actual ordinary recursive slice scope: %v",err)}
    e:=irRustEmitter{p:p,recursiveSlices:plan}
    for _,name:=range []string{"T","A","B"}{
        got,err:=e.rustType(actual[name])
        if err!=nil||got!=e.recursiveSliceCarrier(actual[name]){t.Fatalf("recursive %s type %q %v",name,got,err)}
    }
    ordinary,err:=e.rustType(actual["Plain"])
    if err!=nil||ordinary!="crate::go_memory::Slice<i64>"{t.Fatalf("ordinary slice type changed: %s %v",ordinary,err)}
    predecessor,err:=e.rustType(actual["U"])
    if err!=nil||predecessor!="crate::go_memory::Slice<"+e.recursiveSliceCarrier(actual["T"])+">"{t.Fatalf("noncycle predecessor %s %v",predecessor,err)}
    defs,err:=e.memoryRecordModule([]IRTypeID{actual["T"],actual["A"],actual["B"],actual["U"],actual["Plain"]})
    if err!=nil||strings.Count(defs,"pub struct RecursiveSlice_")!=3||strings.Count(defs,"impl Default for RecursiveSlice_")!=3||
        strings.Count(defs,"impl Clone for RecursiveSlice_")!=3{t.Fatalf("actual recursive layout module: %s %v",defs,err)}
}
