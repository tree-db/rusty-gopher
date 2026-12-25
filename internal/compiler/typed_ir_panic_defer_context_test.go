package compiler

import "testing"

func TestTypedIRPanicNoActiveDeferContexts(t *testing.T){
    for _,row:=range []struct{
        name,source string
        active,inactive []string
        ranges bool
        reject bool
    }{
        {"disjoint",`package main
func note(v int){println(v)}
func work(){defer note(2);println(1)}
func crash(){panic("after")}
func main(){work();crash()}
`,[]string{"work","note"},[]string{"main","crash"},false,false},
        {"transitive",`package main
func note(){println(1)}
func crash(){panic("inside")}
func mid(){crash()}
func work(){defer note();mid()}
func main(){work()}
`,[]string{"work","note","mid","crash"},nil,false,false},
        {"dynamic",`package main
func note(v int){println(v)}
func crash(){panic("inside")}
func invoke(f func()){f()}
func work(){defer note(1);invoke(crash)}
func main(){work()}
`,[]string{"work","note","invoke","crash"},nil,false,false},
        {"range-owner",`package main
func seq(yield func(int)bool){if yield(1){yield(2)}}
func note(v int){println(v)}
func own(){defer note(9);for v:=range seq{defer note(v)}}
func crash(){panic("after")}
func main(){own();crash()}
`,[]string{"own","seq","note"},[]string{"main","crash"},true,false},
        {"physical-worker",`package main
func note(){println(1)}
func done(){defer note()}
func dormant(){go done()}
func main(){done();panic("after")}
`,nil,nil,false,true},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=diagnosticCheckedCommand(t,row.source)
            b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
            if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
            if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
            proof,ok:=prepareTypedIRPanicDeferContexts(p,b)
            tx:=&typedIRPanicDeferContextTransaction{program:p,bindings:b}
            if tx.attempted||tx.proof!=nil{t.Fatal("new emission memo already prepared")}
            cached:=tx.get(p,b)
            if !tx.attempted||tx.get(p,b)!=cached||tx.get(p,nil)!=nil{
                t.Fatal("actual transaction proof not reused or mismatched binding admitted")
            }
            other:=*b
            if tx.get(p,&other)!=nil{t.Fatal("foreign binding reused prepared proof")}
            if row.reject{
                if cached!=nil{t.Fatal("memo accepted rejected source graph")}
                if ok||proof!=nil{t.Fatal("unproved source worker entered sole-thread defer proof")}
                return
            }
            if !ok||proof==nil||proof.program!=p||cached==nil||cached.program!=p{t.Fatal("missing complete checked ordinary call-context proof")}
            independent:=&typedIRPanicDeferContextTransaction{program:p,bindings:b}
            if next:=independent.get(p,b);next==nil||next==cached{t.Fatal("proof leaked across separate emission transactions")}
            for _,f:=range p.Functions{if proof.active[f]!=cached.active[f]{t.Fatal("memoized proof changed actual taint")}}
            byName:=map[string]*IRFunction{}
            ranges:=0
            for _,f:=range p.Functions{
                if f.Decl!=nil&&f.Decl.Name!=nil{byName[f.Decl.Name.Name]=f}
                if f.Closure!=0&&f.RangeDeferOwner!=0&&f.RangeDeferOwner!=f.Symbol{
                    ranges++
                    if !proof.active[f]{t.Fatal("synthetic shared defer body lost active lexical context")}
                }
            }
            if row.ranges&&ranges==0{t.Fatal("missing actual synthetic range defer owner")}
            for _,name:=range row.active{
                f:=byName[name]
                if f==nil||!proof.active[f]{t.Fatalf("actual %s lost potential active ancestor",name)}
            }
            for _,name:=range row.inactive{
                f:=byName[name]
                if f==nil||proof.active[f]{t.Fatalf("actual separate %s acquired false active ancestor",name)}
            }
        })
    }
}
