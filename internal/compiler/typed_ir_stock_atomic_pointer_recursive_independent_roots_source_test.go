package compiler

import (
    "errors"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Independently allocated local backing and direct standalone zero
// owner are roots, not node-owned edges. Actual unknown element/slot
// escape and Node cycles remain refusals, without any runtime replay.
func TestTypedIRSequentialAtomicPointerRecursiveIndependentRootsSource(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    prefix:="package main\nimport \"sync/atomic\"\ntype Node struct{links []atomic.Pointer[Node]}\n"
    main:="\nfunc main(){for i:=0;i<3;i++{run()}}\n"
    start:="n:=&Node{links:make([]atomic.Pointer[Node],2)};"
    for _,row:=range []struct{name,body,refusal string}{
        {"independent_slice_and_alias","func run(){"+start+"slots:=make([]atomic.Pointer[Node],2);alias:=slots;alias[0].Store(n);println(slots[0].Load()==n);println(alias[0].Swap(nil)==n)}",""},
        {"standalone_zero_owner","func run(){"+start+"var slot atomic.Pointer[Node];slot.Store(n);println(slot.Load()==n,slot.CompareAndSwap(n,nil))}",""},
        {"independent_roots_with_node_edge","func run(){"+start+"other:=&Node{links:make([]atomic.Pointer[Node],2)};other.links[0].Store(n);slots:=make([]atomic.Pointer[Node],1);alias:=slots;alias[0].Store(other);var slot atomic.Pointer[Node];slot.Store(n);println(slot.Load()==n,slots[0].Swap(nil)==other,other.links[0].Load()==n)}",""},
        {"independent_mixed_canonical_owner_types","func run(){"+start+"slots:=make([]atomic.Pointer[Node],1);slots[0].Store(n);ints:=make([]atomic.Pointer[int],2);value:=7;ints[0].Store(&value);println(ints[0].Load()==&value,slots[0].Load()==n)}",""},
        {"cannot_rebind_node_to_independent_backing","func run(){"+start+"slots:=make([]atomic.Pointer[Node],2);n.links=slots;println(n.links[0].Load()==nil)}","source"},
        {"unknown_independent_header_escape","func run(){"+start+"slots:=make([]atomic.Pointer[Node],2);slots[0].Store(n);var box any=slots;println(box!=nil)}","source"},
        {"unknown_standalone_owner_escape","func consume(p *atomic.Pointer[Node]){println(p!=nil)}\nfunc run(){"+start+"var slot atomic.Pointer[Node];slot.Store(n);consume(&slot)}","proof"},
        {"unknown_independent_element_address_escape","func consume(p *atomic.Pointer[Node]){println(p!=nil)}\nfunc run(){"+start+"slots:=make([]atomic.Pointer[Node],2);slots[0].Store(n);consume(&slots[0])}","proof"},
        {"node_cycle_despite_independent_root","func run(){"+start+"slots:=make([]atomic.Pointer[Node],2);slots[0].Store(n);n.links[0].Store(n)}","source"},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir();source:=prefix+row.body+main
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/atomicpointerindependentroots\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
            p,_,q,stock,e:=typedIRRecursiveAcyclicSourcePrepare(root)
            if row.refusal!=""{
                if e==nil{t.Fatal("unexpected ordinary source admission")}
                if row.refusal=="source"{
                    var located *irRustError
                    if !errors.As(e,&located)||located==nil||located.span.File==0||located.span.Start<0||
                        located.span.End<=located.span.Start||located.span.End>len(source)||
                        located.Error()!=typedIRAtomicPointerRecursiveSourceRefusal&&located.Error()!=typedIRAtomicPointerFieldSliceSourceRefusal{
                        t.Fatal("different actual located source refusal",e)
                    }
                }else if e.Error()!="stock Pointer recursive allocation graph differs from actual checked source/IR"{
                    t.Fatal("different actual independent owner custody refusal",e)
                }
                return
            }
            if e!=nil||stock==nil||stock.atomics==nil{t.Fatal("actual ordinary independent owner root source/IR",e)}
            if row.name=="independent_mixed_canonical_owner_types"&&len(stock.atomics.pointerOwners)!=2{t.Fatal("actual distinct canonical instantiated owners")}
            frames:=0
            for _,f:=range p.Functions{
                field,e:=stock.atomics.pointerFieldSliceFrame(f);if e!=nil{t.Fatal(e)}
                if field==nil||field.recursive==nil{continue}
                frames++
                slice,e:=stock.atomics.pointerSliceFrameWithField(f,field)
                if e!=nil||slice==nil||stock.atomics.pointerRecursiveAcyclic(f,field,slice)!=nil{t.Fatal("actual independent root proof",e)}
            }
            if frames!=1{t.Fatal("actual one recursive local frame")}
            if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary independent owner root Rust emission",e)}
            emitted:=""
            for path,data:=range p.Compiler.files{if strings.HasSuffix(path,".rs"){emitted+=string(data)}}
            if !strings.Contains(emitted,"__rg_pointer_value")||!strings.Contains(emitted,"__rg_store"){t.Fatal("actual independent canonical owner emission")}
        })
    }
}
