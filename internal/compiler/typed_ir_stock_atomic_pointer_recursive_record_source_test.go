package compiler

import (
    "crypto/sha1"
    "errors"
    "fmt"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Maintained ordinary source/IR/emitter proof, separate from the
// historical fresh native/Rust parity of this authored shape.
func TestTypedIRSequentialAtomicPointerRecursiveScalarSiblingsSourceEmission(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    root:=t.TempDir()
    fixture:=filepath.Join("..","..","testdata","typed_ir","atomic_pointer_recursive_record_neutral")
    for _,input:=range []struct{name,git string;size int}{
        {"go.mod","91d5b22732ed2c99ce27b9b4ea0c22fe693a8c10",63},
        {"main.go","97eab6f6ddc96cf66f969ade342fb2f0c37f8fab",1669},
    }{
        data,e:=os.ReadFile(filepath.Join(fixture,input.name+".txt"))
        if e!=nil||len(data)!=input.size||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(data))),data...)))!=input.git{
            t.Fatal("different authored scalar sibling fixture",input.name,e)
        }
        if e=os.WriteFile(filepath.Join(root,input.name),data,0600);e!=nil{t.Fatal(e)}
    }
    p,_,q,stock,e:=typedIRRecursiveAcyclicSourcePrepare(root)
    if e!=nil||stock==nil||stock.atomics==nil{t.Fatal("actual ordinary recursive sibling source/IR",e)}
    atomics:=stock.atomics
    if len(atomics.pointerOwners)!=1||atomics.recheckSource()!=nil{t.Fatal("actual selected canonical typed atomic owner")}
    var owner *typedIRAtomicPointerOwner
    for _,o:=range atomics.pointerOwners{owner=o}
    if owner==nil||!atomics.pointerRecursiveLocalOwner(owner){t.Fatal("actual checked finite recursive carrier")}
    shape:=atomics.pointerOwnerFieldShape(owner.elem)
    if shape==nil||shape.owner!=owner||shape.ordinal!=1||shape.field.Name()!="children"||len(shape.siblings)!=2||
        shape.siblings[0]==nil||shape.siblings[2]==nil||!types.Identical(shape.siblings[0].Type(),types.Typ[types.Int])||
        !types.Identical(shape.siblings[2].Type(),types.Typ[types.Bool]){t.Fatal("actual nominal checked owner and ordinary sibling ordinals")}
    frames,roots,aliases,writes,reads:=0,0,0,0,0
    orders:=map[string]bool{}
    for _,f:=range p.Functions{
        field,e:=atomics.pointerFieldSliceFrame(f)
        if e!=nil{t.Fatal(e)}
        if field==nil||field.recursive==nil{continue}
        frames++
        slice,e:=atomics.pointerSliceFrameWithField(f,field)
        if e!=nil||slice==nil||atomics.pointerRecursiveAcyclic(f,field,slice)!=nil{t.Fatal("actual stable backing and acyclic allocation graph",e)}
        for _,local:=range field.locals{
            if local.literal!=nil{
                roots++
                if len(local.initializers)!=3||local.length!=2{t.Fatal("actual complete checked keyed record initializer")}
                order:=""
                for _,init:=range local.initializers{order+=fmt.Sprint(init.ordinal)}
                orders[order]=true
            }else if local.alias!=nil{aliases++}else{t.Fatal("unproved actual record alias")}
        }
        for _,sibling:=range field.siblings{
            if sibling==nil||sibling.selector==nil||shape.siblings[sibling.ordinal]!=sibling.field{t.Fatal("actual checked sibling field source/IR token")}
            if sibling.write==nil{reads++}else{writes++}
        }
        if len(field.recursive.callableLocals)!=1||len(slice.indices)==0{t.Fatal("actual retained indexed receiver and stable element addresses")}
    }
    if frames!=1||roots!=2||aliases!=2||writes!=4||reads==0||len(orders)!=2||!orders["210"]||!orders["021"]{
        t.Fatalf("actual sibling source/IR census %d/%d/%d/%d/%d %v",frames,roots,aliases,writes,reads,orders)
    }
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual emitted ordinary scalar sibling recursive Rust",e)}
    memory:=string(p.Compiler.files["src/go_memory_types.rs"])
    if !strings.Contains(memory,"__rg_pointer_value: crate::go_memory::Ptr<")||!strings.Contains(memory,"crate::go_memory::Slice<"){
        t.Fatal("actual recursive private pointer and backing carrier")
    }
    emitted:=""
    for path,data:=range p.Compiler.files{if strings.HasSuffix(path,".rs"){emitted+=string(data)}}
    if !strings.Contains(emitted,".index_place(")||!strings.Contains(emitted,"__rg_compare_and_swap"){t.Fatal("actual original checked indexed operation emission")}
}

func TestTypedIRSequentialAtomicPointerRecursiveScalarSiblingsLocatedRefusals(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    for _,row:=range []struct{name,source string}{
        {"record-copy",`package main
import "sync/atomic"
type Node struct{ mark int; children []atomic.Pointer[Node]; active bool }
func main(){a:=&Node{mark:1,children:make([]atomic.Pointer[Node],2),active:true};b:=&Node{children:make([]atomic.Pointer[Node],2),mark:2,active:false};a.children[0].Store(b);copy:=*a;println(copy.mark)}
`},
        {"owner-copy",`package main
import "sync/atomic"
type Node struct{ mark int; children []atomic.Pointer[Node]; active bool }
func main(){a:=&Node{mark:1,children:make([]atomic.Pointer[Node],2),active:true};b:=&Node{children:make([]atomic.Pointer[Node],2),mark:2,active:false};a.children[0].Store(b);copy:=a.children[0];println(copy.Load()==b)}
`},
        {"owner-store",`package main
import "sync/atomic"
type Node struct{ mark int; children []atomic.Pointer[Node]; active bool }
func main(){a:=&Node{mark:1,children:make([]atomic.Pointer[Node],2),active:true};b:=&Node{children:make([]atomic.Pointer[Node],2),mark:2,active:false};a.children[0].Store(b);a.children[1]=a.children[0];println(a.children[1].Load()==b)}
`},
        {"field-rebind",`package main
import "sync/atomic"
type Node struct{ mark int; children []atomic.Pointer[Node]; active bool }
func main(){a:=&Node{mark:1,children:make([]atomic.Pointer[Node],2),active:true};b:=&Node{children:make([]atomic.Pointer[Node],2),mark:2,active:false};a.children[0].Store(b);a.children=make([]atomic.Pointer[Node],2);println(a.children[0].Load()==nil)}
`},
        {"owner-append",`package main
import "sync/atomic"
type Node struct{ mark int; children []atomic.Pointer[Node]; active bool }
func main(){a:=&Node{mark:1,children:make([]atomic.Pointer[Node],2),active:true};b:=&Node{children:make([]atomic.Pointer[Node],2),mark:2,active:false};a.children[0].Store(b);a.children=append(a.children,atomic.Pointer[Node]{});println(len(a.children))}
`},
        {"unknown-result-deref",`package main
import "sync/atomic"
type Node struct{ mark int; children []atomic.Pointer[Node]; active bool }
func main(){a:=&Node{mark:1,children:make([]atomic.Pointer[Node],2),active:true};b:=&Node{children:make([]atomic.Pointer[Node],2),mark:2,active:false};a.children[0].Store(b);loaded:=a.children[0].Load();println(loaded.mark)}
`},
        {"opaque-parent",`package main
import "sync/atomic"
type Node struct{ mark int; children []atomic.Pointer[Node]; active bool }
func main(){a:=&Node{mark:1,children:make([]atomic.Pointer[Node],2),active:true};b:=&Node{children:make([]atomic.Pointer[Node],2),mark:2,active:false};a.children[0].Store(b);var box any=a;println(box!=nil)}
`},
        {"constructor-return",`package main
import "sync/atomic"
type Node struct{ mark int; children []atomic.Pointer[Node]; active bool }
func build()*Node{return &Node{mark:1,children:make([]atomic.Pointer[Node],2),active:true}}
func main(){a:=build();println(a.mark)}
`},
        {"global-parent",`package main
import "sync/atomic"
type Node struct{ mark int; children []atomic.Pointer[Node]; active bool }
var root *Node
func main(){root=&Node{mark:1,children:make([]atomic.Pointer[Node],2),active:true};println(root.mark)}
`},
        {"sibling-address",`package main
import "sync/atomic"
type Node struct{ mark int; children []atomic.Pointer[Node]; active bool }
func main(){a:=&Node{mark:1,children:make([]atomic.Pointer[Node],2),active:true};b:=&Node{children:make([]atomic.Pointer[Node],2),mark:2,active:false};a.children[0].Store(b);p:=&a.mark;println(*p)}
`},
        {"two-owner-fields",`package main
import "sync/atomic"
type Node struct{ mark int; first []atomic.Pointer[Node]; second []atomic.Pointer[Node] }
func main(){a:=&Node{mark:1,first:make([]atomic.Pointer[Node],2),second:make([]atomic.Pointer[Node],2)};println(a.first[0].Load()==nil)}
`},
        {"direct-atomic-sibling",`package main
import "sync/atomic"
type Node struct{ mark int; children []atomic.Pointer[Node]; extra atomic.Pointer[Node] }
func main(){a:=&Node{mark:1,children:make([]atomic.Pointer[Node],2)};println(a.children[0].Load()==nil)}
`},
        {"aggregate-sibling",`package main
import "sync/atomic"
type Node struct{ mark [2]int; children []atomic.Pointer[Node] }
func main(){a:=&Node{mark:[2]int{1,2},children:make([]atomic.Pointer[Node],2)};println(a.children[0].Load()==nil)}
`},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir()
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/atomicpointerrecursivesiblingsadverse\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(row.source),0600);e!=nil{t.Fatal(e)}
            _,_,_,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
            var located *irRustError
            if e==nil||!errors.As(e,&located)||located==nil||located.span.File==0||located.span.Start<0||
                located.span.End<=located.span.Start||located.span.End>len(row.source){t.Fatal("expected actual located source refusal",e)}
            switch located.Error(){
            case typedIRAtomicPointerRecursiveRecordSourceRefusal,typedIRAtomicPointerFieldSliceSourceRefusal,
                typedIRAtomicPointerRecursiveSourceRefusal,"stock Pointer fixed owner slice has unproved source/IR use",
                "stock Pointer refuses an unsafe or by-value owner SSA value":
            default:t.Fatal("different actual scalar sibling source refusal",e)
            }
        })
    }
}

func TestTypedIRSequentialAtomicPointerRecursiveScalarCycleArgumentSource(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    prefix:="package main\nimport \"sync/atomic\"\ntype Node struct{mark int;children []atomic.Pointer[Node];active bool}\n"+
        "func main(){a:=&Node{mark:1,children:make([]atomic.Pointer[Node],2),active:true};b:=&Node{mark:2,children:make([]atomic.Pointer[Node],2),active:false};a.children[0].Store("
    for _,row:=range []struct{name,arg string;allowed bool}{
        {"distinct_node","b",true},
        {"self_node_cycle","a",false},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir();source:=prefix+row.arg+");println(b.mark)}\n"
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/atomicpointerrecursivecyclearg\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
            p,_,q,stock,e:=typedIRRecursiveAcyclicSourcePrepare(root)
            if !row.allowed{
                var located *irRustError
                if p!=nil||q!=nil||e==nil||!errors.As(e,&located)||located==nil||located.span.File==0||
                    located.span.Start!=len(prefix)||located.span.End!=len(prefix)+len(row.arg)||
                    source[located.span.Start:located.span.End]!=row.arg||located.Error()!=typedIRAtomicPointerRecursiveSourceRefusal{
                    t.Fatal("expected exact actual cycle-closing Store argument refusal before any emission",e)
                }
                return
            }
            if e!=nil||p==nil||q==nil||stock==nil||stock.atomics==nil{t.Fatal("actual distinct-node source/IR",e)}
            if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual distinct-node ordinary Rust emission",e)}
            if len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual distinct-node generated source missing")}
        })
    }
}
