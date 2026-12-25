package compiler

import "testing"

func TestTypedIRRecursiveImmediateMethodScope(t *testing.T){
    for _,row:=range []struct{name,source string;want bool}{
        {"direct",`package main
type T []T
func (t T) Count(extra ...int)int{return len(t)+len(extra)}
func (p *T) Sum(extra ...int)int{return len(extra)}
func (*T) Unnamed(extra ...int)int{return len(extra)}
func (p *T) Put(v T){*p=v}
func (p *T) First()T{return (*p)[0]}
func main(){
    t:=make(T,2);p:=&t;var n *T
    println(t.Count(1,2),T.Count(t,1))
    println(n.Sum(3,4),(*T).Sum(nil,1,2),p.Sum(1))
    println(((*T)(nil)).Unnamed(4,5),(*T).Unnamed(nil,1),n.Unnamed())
    args:=[]int{5,6,7}
    println(p.Sum(args...),(*T).Sum(p,args...))
    z:=make(T,1)
    p.Put(z)
    t[0]=T{}
    first:=p.First()
    println(len(t),first==nil,len(z))
    var nilT T
    (*T).Put(p,nilT)
    println(t==nil,len(z),first==nil)
}
`,true},
        {"mutual",`package main
type A []B
type B []A
func(a A) Set(b B){a[0]=b}
func(a A) Size()int{return len(a)}
func(p *A) Replace(a A){*p=a}
func(b B) Child()A{return b[0]}
func main(){
    a:=make(A,1);b:=make(B,1)
    a.Set(b)
    alias:=a
    a[0][0]=A{}
    child:=B.Child(b)
    println(child==nil,A.Size(alias),len(a[0]))
    p:=&a;var nilA A
    (*A).Replace(p,nilA)
    println(a==nil,alias.Size(),len(alias[0]),child==nil)
    a=make(A,1)
    A.Set(a,b)
    println(a[0][0]==nil,len(a[0]))
}
`,true},
        {"bound-escape",`package main
type T []T
func(p *T) Count(n int)int{return n}
func main(){x:=make(T,1);p:=&x;f:=p.Count;println(f(1))}
`,false},
        {"expression-escape",`package main
type T []T
func(p *T) Count(n int)int{return n}
func main(){x:=make(T,1);p:=&x;f:=(*T).Count;println(f(p,1))}
`,false},
        {"receiver-call",`package main
type T []T
var m int
func recv(p *T)*T{m=2;return p}
func(p *T) Count(n int)int{return n}
func main(){x:=make(T,1);p:=&x;m=1;println(recv(p).Count(m))}
`,false},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=diagnosticCheckedCommand(t,row.source)
            b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
            if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
            if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
            plan,err:=prepareTypedIRRecursiveSlices(p,nil,b)
            if row.want{
                if err!=nil||plan==nil{t.Fatalf("actual checked immediate method scope: %v",err)}
            }else if err==nil||plan!=nil{t.Fatal("escaped checked method temporary entered immediate scope")}
        })
    }
}
