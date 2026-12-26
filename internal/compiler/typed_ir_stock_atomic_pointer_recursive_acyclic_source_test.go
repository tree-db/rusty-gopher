package compiler

import (
    "errors"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func typedIRRecursiveAcyclicSourcePrepare(root string)(*IRProgram,*typedIRInstanceBindings,*typedIRInterfacePlanner,*preparedTypedIRStock,error){
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil{return nil,nil,nil,nil,e}
    if p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil{return nil,nil,nil,nil,fmt.Errorf("different ordinary source")}
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil{return nil,nil,nil,nil,e}
    if b==nil||b.Graph==nil||b.Graph.archiveCutObservation!=nil||b.Graph.manualPlan!=nil{return nil,nil,nil,nil,fmt.Errorf("different ordinary graph")}
    if e=lowerTypedIRInstances(p,b);e!=nil{return nil,nil,nil,nil,e}
    inventory,e:=collectTypedIRInterfaceInventory(p,b);if e!=nil{return nil,nil,nil,nil,e}
    roots,e:=inventory.localRoots();if e!=nil||len(roots)!=0{return nil,nil,nil,nil,fmt.Errorf("different ordinary local roots: %v",e)}
    q,e:=inventory.finish();if e!=nil{return nil,nil,nil,nil,e}
    stock,e:=prepareTypedIRStock(q,b);if e!=nil{return nil,nil,nil,nil,e}
    roots,e=q.dynamicMethodRoots();if e!=nil||len(roots)!=0{return nil,nil,nil,nil,fmt.Errorf("different ordinary dynamic roots: %v",e)}
    if e=b.Graph.AddRoots(roots);e!=nil{return nil,nil,nil,nil,e}
    if e=b.AddConcreteBodies();e!=nil{return nil,nil,nil,nil,e}
    if e=q.bindDynamicMethods(b);e!=nil{return nil,nil,nil,nil,e}
    if e=verifyTypedIR(p);e!=nil{return nil,nil,nil,nil,e}
    return p,b,q,stock,nil
}


// Fresh maintained source-only recursive graph controls. The bounded
// Rust strong-pointer carrier can represent acyclic local graphs, not
// Go GC cycles. Exercise a helper repeatedly without running it here;
// the checked actual source/IR and emitted Rust are the proof target.
func TestTypedIRSequentialAtomicPointerRecursiveAcyclicSource(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    prefix:="package main\nimport \"sync/atomic\"\ntype Node struct{links []atomic.Pointer[Node]}\n"
    main:="\nfunc main(){for i:=0;i<3;i++{run()}}\n"
    start:="older:=&Node{links:make([]atomic.Pointer[Node],2)};newer:=&Node{links:make([]atomic.Pointer[Node],2)};"
    for _,row:=range []struct{name,body string;allowed bool}{
        {"dag_backward_allocation_order","func run(){"+start+"alias:=newer;header:=alias.links;idx:=0;saved:=&header[idx];bound:=saved.CompareAndSwap;idx=1;println(bound(nil,older),bound(older,older),saved.Load()==older);newer.links[idx].Store(older);println(header[idx].Swap(nil)==older);println(saved.Swap(nil)==older)}",true},
        {"self_link_repeated_helper","func run(){a:=&Node{links:make([]atomic.Pointer[Node],2)};a.links[0].Store(a)}",false},
        {"forward_then_backedge","func run(){"+start+"older.links[0].Store(newer);newer.links[0].Store(older)}",false},
        {"saved_receiver_alias_cycle","func run(){"+start+"older.links[0].Store(newer);alias:=newer;header:=alias.links;saved:=&header[0];saved.Store(older)}",false},
        {"retained_cas_cycle","func run(){"+start+"older.links[0].Store(newer);bound:=newer.links[1].CompareAndSwap;println(bound(nil,older))}",false},
        {"temporarily_cyclic_even_if_cleared","func run(){"+start+"older.links[0].Store(newer);newer.links[0].Store(older);println(newer.links[0].Swap(nil)==older)}",false},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir();source:=prefix+row.body+main
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/atomicpointeracyclic\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
            p,_,q,stock,e:=typedIRRecursiveAcyclicSourcePrepare(root)
            if !row.allowed{
                var located *irRustError
                if e==nil||!errors.As(e,&located)||located==nil||located.span.File==0||located.span.Start<0||
                    located.span.End<=located.span.Start||located.span.End>len(source)||located.Error()!=typedIRAtomicPointerRecursiveSourceRefusal{
                    t.Fatal("different actual located source cycle refusal",e)
                }
                return
            }
            if e!=nil||stock==nil||stock.atomics==nil{t.Fatal("actual ordinary recursive DAG source/IR",e)}
            frames:=0
            for _,f:=range p.Functions{
                field,e:=stock.atomics.pointerFieldSliceFrame(f)
                if e!=nil{t.Fatal(e)}
                if field==nil||field.recursive==nil{continue}
                frames++
                slice,e:=stock.atomics.pointerSliceFrameWithField(f,field)
                if e!=nil||slice==nil||stock.atomics.pointerRecursiveAcyclic(f,field,slice)!=nil{t.Fatal("actual allocation graph proof",e)}
                if len(field.recursive.calls)!=6||len(field.locals)!=3||len(slice.locals)!=1{t.Fatalf("actual DAG frame census %d/%d/%d",len(field.recursive.calls),len(field.locals),len(slice.locals))}
            }
            if frames!=1{t.Fatal("actual one recursive DAG frame")}
            if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual recursive DAG Rust emission",e)}
            emitted:=""
            for path,data:=range p.Compiler.files{if strings.HasSuffix(path,".rs"){emitted+=string(data)}}
            if !strings.Contains(emitted,"__rg_compare_and_swap")||!strings.Contains(emitted,"__rg_pointer_value")||!strings.Contains(emitted,".index_place("){
                t.Fatal("actual private recursive DAG operations missing from emitted Rust")
            }
        })
    }
}
