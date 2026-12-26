package compiler

import (
    "go/ast"
    "strings"
    "testing"
)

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
        {"predecessor-value-receiver",`package main
type T []T
type W []T
func(w W) Size()int{return len(w)}
func main(){w:=make(W,1);println(w.Size())}
`,false},
        {"predecessor-pointer-receiver",`package main
type T []T
type W []T
func(w *W) Size()int{return len(*w)}
func main(){w:=make(W,1);println((&w).Size())}
`,false},
        {"predecessor-storage-only",`package main
type T []T
type W []T
func main(){w:=make(W,1);w[0]=make(T,1);println(len(w),len(w[0]))}
`,true},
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

// Compare the indexed exact source/result census to the existing
// WorkerLocal queries across many real checked method sites, including
// exclusion of a nested function's source body from the outer frame.
// This recurring compiler-only test is not a timing threshold or replay.
func TestTypedIRRecursiveImmediateMethodIndexMatchesLegacyLookup(t *testing.T){
    source:=`package main
type T []T
func(t T) Count()int{return len(t)}
func main(){
    x:=make(T,1)
    unrelated:=func(){println(9)}
    unrelated()
`+strings.Repeat("    println(x.Count(),T.Count(x))\n",32)+"}\n"
    p:=diagnosticCheckedCommand(t,source)
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    if plan,err:=prepareTypedIRRecursiveSlices(p,nil,b);err!=nil||plan==nil{t.Fatalf("actual indexed scope refused: %v",err)}
    f:=p.Function(p.Entry)
    if f==nil{t.Fatal("no actual main frame")}
    files:=newTypedIRRecursiveMethodFileIndex(p)
    lookup:=newTypedIRRecursiveMethodIndex(b,p,f,files)
    if lookup==nil||len(files.files)!=1{t.Fatal("missing exact physical file/frame index")}
    methods:=0
    for _,block:=range f.Blocks[1:]{
        for j,i:=range block.Instrs{
            if i.Op!=IRMethodRef{continue}
            methods++
            accept:=func(x ast.Expr)bool{
                selector,ok:=ast.Unparen(x).(*ast.SelectorExpr);if !ok{return false}
                ref,ok:=b.Graph.Resolve(f.Instance,selector)
                return ok&&(ref.Kind==typedIRBoundMethod||ref.Kind==typedIRMethodExpression)&&ref.Instance==i.Instance
            }
            a,as,ap,aok:=typedIRWorkerLocalSource(b,f,i.Span,accept)
            z,zs,zp,zok:=lookup.sourceLookup(i.Span,accept)
            if !aok||!zok||a!=z||as!=zs||ap!=zp{t.Fatal("indexed physical/frame source differs from old query")}
            sig:=typedIRWorkerLocalValueSignature(p,f,i.Results[0])
            if !typedIRWorkerLocalResult(p,f,i,sig)||!lookup.resultLookup(i,sig){t.Fatal("indexed actual method producer differs")}
            use:=lookup.uses[i.Results[0]]
            if use.forbidden||use.calls!=1||use.block!=block.ID||use.index<=j||use.consumer.Callee!=i.Results[0]{
                t.Fatal("indexed actual immediate sole consumer differs")
            }
        }
    }
    if methods!=64{t.Fatalf("different many-site source census: %d",methods)}
    var nested ast.Expr
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if lit,ok:=n.(*ast.FuncLit);ok{
            ast.Inspect(lit.Body,func(m ast.Node)bool{
                if c,ok:=m.(*ast.CallExpr);ok{nested=c;return false}
                return nested==nil
            })
            return false
        }
        return nested==nil
    })
    if nested==nil{t.Fatal("missing actual nested body expression")}
    span:=p.SpanNode(nested)
    onlyNested:=func(e ast.Expr)bool{return e==nested}
    if _,_,_,ok:=typedIRWorkerLocalSource(b,f,span,onlyNested);ok{t.Fatal("unrelated old source lookup accepted foreign frame")}
    if _,_,_,ok:=lookup.sourceLookup(span,onlyNested);ok{t.Fatal("indexed source lookup accepted nested foreign frame")}
}

func TestTypedIRRecursiveSliceArrayConversionRenderer(t *testing.T){
    p:=diagnosticCheckedCommand(t,`package main
type T []T
type A [1]T
func main(){
    var nilT T
    empty:=[0]T(nilT)
    t:=make(T,1);t[0]=make(T,2)
    a:=[1]T(t);named:=A(t);ptr:=(*[1]T)(t);namedPtr:=(*A)(t)
    println(len(empty),len(a[0]),len(named[0]),len(ptr[0]),len(namedPtr[0]))
}
`)
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    plan,err:=prepareTypedIRRecursiveSlices(p,nil,b);if err!=nil||plan==nil{t.Fatalf("checked recursive array scope: %v",err)}
    copies,aliases:=0,0
    for _,f:=range p.Functions{
        for _,block:=range f.Blocks[1:]{
            for _,i:=range block.Instrs{
                if i.Op!=IRConvert||len(i.Inputs)!=1||len(i.Results)!=1{continue}
                e:=irRustEmitter{p:p,fn:f,recursiveSlices:plan}
                from,ok:=e.memoryValueType(i.Inputs[0]);if !ok{continue}
                if _,member:=e.recursiveSliceMember(from);!member{continue}
                to,ok:=e.memoryValueType(i.Results[0]);if !ok{t.Fatal("missing checked conversion target")}
                dest,ok:=e.memoryShape(to);if !ok{t.Fatal("missing checked conversion target shape")}
                code,handled,err:=e.memoryConvert(i)
                if err!=nil||!handled{t.Fatalf("actual recursive conversion renderer: %v",err)}
                switch dest.Kind{
                case IRTypeArray:
                    if !strings.Contains(code,".to_array::<"){t.Fatal("array conversion did not select existing copy path")}
                    copies++
                case IRTypePointer:
                    if !strings.Contains(code,".array_ptr::<"){t.Fatal("array pointer conversion did not select existing alias path")}
                    aliases++
                default:t.Fatal("different checked recursive conversion target")
                }
            }
        }
    }
    if copies!=3||aliases!=2{t.Fatalf("different actual direct wrapper conversion census %d/%d",copies,aliases)}
}

func TestTypedIRRecursivePromotedImmediateMethodScope(t *testing.T){
    for _,row:=range []struct{name,source string;want bool}{
        {"embedded-pointer-promoted-bound-expression",`package main
type Chain []Chain
func(p *Chain) Score(extra ...int)int{if p==nil{return 100+len(extra)};return len(*p)+len(extra)}
type Holder struct{*Chain; Tag int}
func main(){
    x:=make(Chain,3);h:=Holder{Chain:&x,Tag:4}
    println(h.Score(1,2),(&h).Score(3),Holder.Score(h,4),(*Holder).Score(&h,5))
    var z Holder
    println(z.Score(),(&Holder{}).Score(1),Holder.Score(Holder{}),(*Holder).Score(&Holder{},1,2))
}
`,true},
        {"embedded-mutual-pointer-update",`package main
type Node []Link
type Link []Node
type Wrap struct{*Node; State int}
func(p *Node) Change(v Node){*p=v}
func(p *Node) Size()int{return len(*p)}
func main(){
    a:=make(Node,1);b:=make(Node,3);alias:=a;w:=Wrap{Node:&a,State:9}
    w.Change(b)
    println(len(a),len(alias),w.Size())
    empty:=Node{}
    (*Wrap).Change(&w,empty)
    println(len(a),len(b),Wrap.Size(w),w.State)
}
`,true},
        {"promoted-method-escaping-value",`package main
type R []R
type H struct{*R}
func(p *R) Score()int{return len(*p)}
func main(){v:=make(R,2);h:=H{&v};f:=h.Score;println(f())}
`,false},
        {"promoted-method-nested-embedding",`package main
type R []R
type H struct{*R}
type W struct{H}
func(p *R) Score()int{return len(*p)}
func main(){v:=make(R,3);w:=W{H{&v}};println(w.Score())}
`,false},
        {"promoted-method-unknown-pointer-root",`package main
type R []R
type H struct{*R}
func(p *R) Score()int{return len(*p)}
func main(){v:=make(R,4);h:=H{&v};q:=&h;println(q.Score())}
`,false},
        {"promoted-method-interface-box",`package main
type R []R
type H struct{*R}
type S interface{Score()int}
func(p *R) Score()int{return len(*p)}
func main(){v:=make(R,5);h:=H{&v};var k S=h;println(k.Score())}
`,false},
        {"promoted-method-effectful-receiver",`package main
type R []R
type H struct{*R}
func(p *R) Score(n int)int{return len(*p)+n}
func root(p *R)H{println(8);return H{p}}
func main(){v:=make(R,6);println(root(&v).Score(2))}
`,false},
        {"promoted-expression-effectful-first-arg",`package main
type R []R
type H struct{*R}
func(p *R) Score(n int)int{return len(*p)+n}
func root(p *R)H{println(9);return H{p}}
func main(){v:=make(R,7);println(H.Score(root(&v),2))}
`,false},
    }{
      t.Run(row.name,func(t *testing.T){
        p:=diagnosticCheckedCommand(t,row.source)
        b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
        if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
        if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
        plan,err:=prepareTypedIRRecursiveSlices(p,nil,b)
        if row.want{
          if err!=nil||plan==nil{t.Fatalf("actual checked promoted method scope: %v",err)}
        }else if err==nil||plan!=nil{t.Fatal("unproved promoted method entered immediate recursive scope")}
      })
    }
}
