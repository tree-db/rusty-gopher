package compiler

import (
    "crypto/sha1"
    "fmt"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Recurring ordinary checked source/IR/emitter coverage. Historical
// independent native/Debug/Release qualification is not repeated here.
func TestTypedIRSequentialAtomicPointerOrdinarySourceEmission(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    root:=t.TempDir()
    base:=filepath.Join("..","..","testdata","typed_ir","atomic_pointer_typed_neutral")
    for _,input:=range []struct{name,git string; size int}{
        {"go.mod","c2cea067db3314d912e398e5f36298bc216d9df3",50},
        {"main.go","5a71ea8f714d2016b140e20118a11b14307a4782",3419},
    }{
        data,e:=os.ReadFile(filepath.Join(base,input.name+".txt"))
        if e!=nil||len(data)!=input.size||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(data))),data...)))!=input.git{
            t.Fatal("different exact authored ordinary Pointer source fixture",input.name,e)
        }
        if e=os.WriteFile(filepath.Join(root,input.name),data,0600);e!=nil{t.Fatal(e)}
    }
    p,b,q,stock,e:=typedIRSequentialAtomicPointerSourcePrepare(root)
    if e!=nil||stock==nil||stock.atomics==nil{t.Fatal("actual ordinary Pointer source/IR/stock",e)}
    atomics:=stock.atomics
    main:=p.Compiler.pkgs["example.test/atomicpointertyped"]
    if main==nil||main.Type==nil||len(main.Type.Imports())!=1{t.Fatal("actual ordinary selected source import")}
    dep:=main.Type.Imports()[0]
    if dep.Path()!="sync/atomic"||atomics.stock!=dep||atomics.source==nil||len(atomics.owners)!=1||
        !atomics.owners[main.Type]||len(atomics.startupOnlyOwners)!=0||!atomics.ownsStandardImport(main.Type,dep)||
        atomics.typedUint64Owner!=nil||atomics.recheckSource()!=nil||
        len(atomics.pointerOwners)!=2{t.Fatal("actual distinct prepared sequential Pointer stock owners")}
    canonical,ok:=dep.Scope().Lookup("Pointer").(*types.TypeName)
    if !ok||canonical.IsAlias(){t.Fatal("actual canonical generic Pointer origin")}
    origin,ok:=canonical.Type().(*types.Named)
    if !ok||origin.Obj()!=canonical||typedIRParamLen(origin.TypeParams())!=1{t.Fatal("actual canonical owner declaration")}
    want:=map[string]map[string]int{
        "Item":{"Load":1,"Store":3,"Swap":3,"CompareAndSwap":6},
        "Meta":{"Load":6,"Store":1,"Swap":1,"CompareAndSwap":2},
    }
    seen:=map[string]map[string]int{}
    records:=map[string]string{}
    snippets:=[]string{}
    captured,initializers,ordinaryLookalike:=0,0,0
    for id,owner:=range atomics.pointerOwners{
        if owner==nil||owner.origin!=origin||owner.named.Origin()!=origin||owner.id!=id||
            owner.elemID==0||int(owner.elemID)>=len(p.Types)||!types.Identical(p.Types[owner.elemID].Go,owner.elem){
            t.Fatal("actual instantiated canonical stock Pointer record")
        }
        pointee,ok:=owner.elem.(*types.Named)
        if !ok||pointee.Obj().Pkg()!=main.Type||want[pointee.Obj().Name()]==nil{
            t.Fatal("actual distinct ordinary concrete pointee nominal identity")
        }
        name:=pointee.Obj().Name()
        if seen[name]!=nil{t.Fatal("duplicate actual concrete Pointer instantiation")}
        seen[name]=map[string]int{}
        emitter:=irRustEmitter{p:p,interfaces:q}
        code,handled,e:=atomics.pointerRecordDecl(emitter,id)
        if e!=nil||!handled||!strings.Contains(code,"__rg_pointer_value: crate::go_memory::Ptr<")||
            !strings.Contains(code,"let matched = slot.load().same(&expected); if matched { slot.store(value); } matched"){
            t.Fatal("actual private typed owner record emission",e)
        }
        records[name]=code
    }
    for _,f:=range p.Functions{
        for value,place:=range atomics.pointerInitialOwnerZeros(f){
            if value==0||place==0||int(value)>=len(f.Values)||int(place)>=len(f.Places){t.Fatal("actual owner zero initialization")}
            owner:=atomics.pointerOwnerID(f.Values[value].Type)
            if owner==nil||owner.elem.(*types.Named).Obj().Name()!="Meta"||f.Places[place].Type!=owner.id{
                t.Fatal("actual original sole initial local zero owner")
            }
            initializers++
        }
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if i.Op!=IRMethodRef||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
            obj:=p.Symbols[i.Symbol].Object
            if !atomics.pointerMethodCandidate(obj){
                if fn,ok:=obj.(*types.Func);ok&&fn.Pkg()==main.Type&&fn.Type()!=nil{
                    sig,ok:=fn.Type().(*types.Signature)
                    if ok&&sig.Recv()!=nil{
                        ptr,ok:=types.Unalias(sig.Recv().Type()).(*types.Pointer)
                        if ok{if n,ok:=types.Unalias(ptr.Elem()).(*types.Named);ok&&n.Obj().Name()=="Lookalike"{
                            inst:=b.Graph.Instance(i.Instance)
                            if inst==nil||inst.External||atomics.pointerOwnerType(n)!=nil{
                                t.Fatal("ordinary lookalike incorrectly treated as canonical stock")
                            }
                            ordinaryLookalike++
                        }}
                    }
                }
                continue
            }
            plan,e:=atomics.checkPointerRef(f,i)
            if e!=nil||plan==nil||plan.owner==nil||plan.sig==nil||plan.op!=obj.Name(){
                t.Fatal("actual checked instantiated canonical Pointer method binding",e)
            }
            name:=plan.owner.elem.(*types.Named).Obj().Name()
            if want[name][plan.op]==0{t.Fatal("unexpected selected concrete Pointer method",name,plan.op)}
            seen[name][plan.op]++
            emitter:=irRustEmitter{p:p,fn:f,interfaces:q}
            code,handled,e:=atomics.pointerInstruction(emitter,i)
            lower:=map[string]string{
                "Load":"::__rg_load(&receiver)",
                "Store":"::__rg_store(&receiver, arguments.0)",
                "Swap":"::__rg_swap(&receiver, arguments.0)",
                "CompareAndSwap":"::__rg_compare_and_swap(&receiver, arguments.0, arguments.1)",
            }[plan.op]
            if e!=nil||!handled||!strings.Contains(code,lower){t.Fatal("actual canonical typed pointer renderer",e)}
            snippets=append(snippets,code)
            // Actual retained method value has a unique store use of
            // its sampled callable, checked by the provider's own full
            // use census; direct calls do not satisfy this observation.
            if plan.op=="CompareAndSwap"{
                for _,bb:=range f.Blocks[1:]{for _,use:=range bb.Instrs{
                    if use.Op==IRStore&&len(use.Inputs)==1&&len(i.Results)==1&&use.Inputs[0]==i.Results[0]{
                        if name!="Item"||atomics.checkPointerLocalCallable(f,i)!=nil{
                            t.Fatal("actual retained original sampled canonical Pointer callable")
                        }
                        clone,closure:=strings.Index(code,".clone()"),strings.Index(code,"move |arguments")
                        if clone<0||closure<=clone{t.Fatal("sampled original receiver must be cloned before bound closure")}
                        captured++
                    }
                }}
            }
        }}
    }
    if initializers!=1||captured!=1||ordinaryLookalike!=6{
        t.Fatalf("actual zero/retained/ordinary lookalike census %d/%d/%d",initializers,captured,ordinaryLookalike)
    }
    for typ,methods:=range want{
        for name,count:=range methods{if seen[typ][name]!=count{
            t.Fatalf("actual canonical stock Pointer[%s].%s census %d want %d",typ,name,seen[typ][name],count)
        }}
    }
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary Pointer Rust emission",e)}
    if len(p.Compiler.files["Cargo.toml"])==0||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual emitted ordinary crate")}
    memory:=string(p.Compiler.files["src/go_memory_types.rs"])
    if strings.Count(memory,"__rg_pointer_value:")!=2{t.Fatal("actual exact private typed owner record census")}
    for _,code:=range records{if !strings.Contains(memory,code){t.Fatal("actual emitted private owner record lost")}}
    for _,snippet:=range snippets{
        found:=false
        for path,data:=range p.Compiler.files{if strings.HasSuffix(path,".rs")&&strings.Contains(string(data),snippet){found=true;break}}
        if !found{t.Fatal("actual emitted canonical stock Pointer method lost")}
    }
}

// Same ordinary source pipeline as the production emitter, no archive,
// foreign provider, runtime execution or new source authority.
func typedIRSequentialAtomicPointerSourcePrepare(root string)(*IRProgram,*typedIRInstanceBindings,*typedIRInterfacePlanner,*preparedTypedIRStock,error){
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

func TestTypedIRSequentialAtomicPointerOwnerCopyRefusals(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    for _,row:=range []struct{name,body,detail string}{
        {"owner_copy","func main(){var slot atomic.Pointer[Entry];slot.Store(&Entry{n:9});other:=slot;println(other.Load()==nil)}","stock Pointer refuses an unsafe or by-value owner SSA value"},
        {"containing_copy","type Owner struct{p atomic.Pointer[Entry]}\nfunc main(){var o Owner;o.p.Store(&Entry{n:8});copy:=o;println(copy.p.Load()==nil)}","stock Pointer refuses an unsafe or by-value owner SSA value"},
        {"later_zero_assignment","func main(){var slot atomic.Pointer[Entry];slot.Store(&Entry{n:7});slot=atomic.Pointer[Entry]{};println(slot.Load()==nil)}","stock Pointer refuses an unsafe or by-value owner SSA value"},
        {"slice_element_copy","func main(){slots:=make([]atomic.Pointer[Entry],2);slots[0].Store(&Entry{n:4});copied:=slots[0];println(copied.Load()==nil)}","stock Pointer fixed owner slice has unproved source/IR use"},
        {"slice_element_store","func main(){slots:=make([]atomic.Pointer[Entry],2);slots[0].Store(&Entry{n:5});slots[1]=slots[0];println(slots[1].Load()==nil)}","stock Pointer fixed owner slice has unproved source/IR use"},
        {"slice_header_rebind","func main(){slots:=make([]atomic.Pointer[Entry],2);slots[0].Store(&Entry{n:6});alias:=slots;alias=make([]atomic.Pointer[Entry],2);println(alias[0].Load()==nil)}","stock Pointer fixed owner slice has unproved source/IR use"},
        {"slice_append","func main(){slots:=make([]atomic.Pointer[Entry],2);slots[0].Store(&Entry{n:7});slots=append(slots,atomic.Pointer[Entry]{});println(len(slots))}","stock Pointer fixed owner slice has unproved source/IR use"},
        {"slice_copy","func main(){slots:=make([]atomic.Pointer[Entry],2);slots[0].Store(&Entry{n:8});other:=make([]atomic.Pointer[Entry],2);println(copy(other,slots))}","stock Pointer fixed owner slice has unproved source/IR use"},
        {"slice_clear","func main(){slots:=make([]atomic.Pointer[Entry],2);slots[0].Store(&Entry{n:9});clear(slots);println(slots[0].Load()==nil)}","stock Pointer fixed owner slice has unproved source/IR use"},
        {"slice_opaque_alias","func main(){slots:=make([]atomic.Pointer[Entry],2);alias:=slots;var box any=alias;println(box!=nil)}","stock Pointer fixed owner slice has unproved source/IR use"},
        {"slice_subslice","func main(){slots:=make([]atomic.Pointer[Entry],2);alias:=slots[1:];println(alias[0].Load()==nil)}","stock Pointer fixed owner slice has unproved source/IR use"},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir()
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/atomicpointeradverse\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            source:="package main\nimport \"sync/atomic\"\ntype Entry struct{n int}\n"+row.body+"\n"
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
            _,_,_,_,e:=typedIRSequentialAtomicPointerSourcePrepare(root)
            if e==nil||!strings.Contains(e.Error(),row.detail){t.Fatal("different actual stock Pointer owner-copy refusal",e)}
        })
    }
}

// Maintained source/IR/emitter check of the separately qualified
// local fixed owner-element backing. No recurring native/Rust
// qualification is claimed here.
func TestTypedIRSequentialAtomicPointerStableSliceSourceEmission(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    root:=t.TempDir()
    base:=filepath.Join("..","..","testdata","typed_ir","atomic_pointer_stable_slice_neutral")
    for _,input:=range []struct{name,git string; size int}{
        {"go.mod","6442f5c1c0d3bbec697901677317ce82b7ca3d67",52},
        {"main.go","67f8027c35a55747758701a3af5cc4d855a79b26",1850},
    }{
        data,e:=os.ReadFile(filepath.Join(base,input.name+".txt"))
        if e!=nil||len(data)!=input.size||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(data))),data...)))!=input.git{
            t.Fatal("different exact authored ordinary fixed owner slice fixture",input.name,e)
        }
        if e=os.WriteFile(filepath.Join(root,input.name),data,0600);e!=nil{t.Fatal(e)}
    }
    p,_,q,stock,e:=typedIRSequentialAtomicPointerSourcePrepare(root)
    if e!=nil||stock==nil||stock.atomics==nil{t.Fatal("actual ordinary fixed owner slice source/IR/stock",e)}
    atomics:=stock.atomics
    main:=p.Compiler.pkgs["example.test/atomic-pointer-slice"]
    if main==nil||main.Type==nil||len(main.Type.Imports())!=1||atomics.source==nil||
        main.Type.Imports()[0]!=atomics.stock||!atomics.ownsStandardImport(main.Type,atomics.stock)||
        len(atomics.pointerOwners)!=1||atomics.typedUint64Owner!=nil||atomics.recheckSource()!=nil{
        t.Fatal("actual selected canonical fixed owner-slice source and type")
    }
    frames,indices,makeRoots,aliases,captured:=0,0,0,0,0
    want:=map[string]int{"Load":27,"Store":3,"Swap":3,"CompareAndSwap":4}
    seen:=map[string]int{}
    snippets:=[]string{}
    for _,f:=range p.Functions{
        proof,e:=atomics.pointerSliceFrame(f)
        if e!=nil{t.Fatal("actual fixed owner slice proof",e)}
        if proof!=nil{
            frames++
            if f.Decl==nil||f.Decl.Name.Name!="main"||len(proof.locals)!=3||len(proof.values)!=44||len(proof.indices)!=39{
                t.Fatalf("actual immutable header/index census locals=%d values=%d indices=%d",len(proof.locals),len(proof.values),len(proof.indices))
            }
            for id,local:=range proof.locals{
                if local==nil||local.symbol!=id||local.decl==nil||local.storeIndex<2||local.owner==nil{
                    t.Fatal("actual immutable owner slice local header")
                }
                if local.makeCall!=nil{
                    if local.length!=3||local.alias!=nil{t.Fatal("actual fixed owner slice allocation")}
                    makeRoots++
                }else if local.alias!=nil{aliases++}else{t.Fatal("unproved actual local header")}
            }
            for id,source:=range proof.indices{
                if id==0||int(id)>=len(f.Places)||source==nil||f.Places[id].Kind!=IRPlaceIndex||
                    f.Places[id].Span!=p.SpanNode(source)||atomics.pointerOwnerID(f.Places[id].Type)==nil{
                    t.Fatal("actual source-tied owner element index Place")
                }
                indices++
            }
        }
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if i.Op!=IRMethodRef||!atomics.pointerMethodCandidate(atomics.symbol(i.Symbol)){continue}
            plan,e:=atomics.checkPointerRef(f,i)
            if e!=nil||plan==nil||plan.owner==nil||want[plan.op]==0{t.Fatal("actual fixed slice selected canonical pointer method",e)}
            seen[plan.op]++
            emitter:=irRustEmitter{p:p,fn:f,interfaces:q}
            code,handled,e:=atomics.pointerInstruction(emitter,i)
            if e!=nil||!handled{t.Fatal("actual fixed slice bound pointer operation emission",e)}
            snippets=append(snippets,code)
            if plan.op=="CompareAndSwap"{
                for _,bb:=range f.Blocks[1:]{for _,use:=range bb.Instrs{
                    if use.Op==IRStore&&len(use.Inputs)==1&&len(i.Results)==1&&use.Inputs[0]==i.Results[0]{
                        if atomics.checkPointerLocalCallable(f,i)!=nil{t.Fatal("actual retained indexed callable custody")}
                        clone,closure:=strings.Index(code,".clone()"),strings.Index(code,"move |arguments")
                        if clone<0||closure<=clone{t.Fatal("actual sampled original indexed receiver emission")}
                        captured++
                    }
                }}
            }
        }}
    }
    if frames!=1||indices!=39||makeRoots!=2||aliases!=1||captured!=1{
        t.Fatalf("actual fixed backing frame/index/make/alias/capture census %d/%d/%d/%d/%d",frames,indices,makeRoots,aliases,captured)
    }
    for name,count:=range want{if seen[name]!=count{t.Fatalf("actual fixed slice stock Pointer %s refs %d want %d",name,seen[name],count)}}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary fixed slice Rust emission",e)}
    if len(p.Compiler.files["Cargo.toml"])==0||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual emitted fixed slice crate")}
    physicalIndices:=0
    for path,data:=range p.Compiler.files{
        rendered:=string(data)
        if strings.HasSuffix(path,".rs")&&strings.Contains(rendered,"::__rg_compare_and_swap(&receiver"){
            physicalIndices+=strings.Count(rendered,".index_place(")
        }
    }
    if physicalIndices!=indices{t.Fatalf("actual emitted original indexed Place census %d want %d",physicalIndices,indices)}
    for _,snippet:=range snippets{
        found:=false
        for path,data:=range p.Compiler.files{if strings.HasSuffix(path,".rs")&&strings.Contains(string(data),snippet){found=true;break}}
        if !found{t.Fatal("actual emitted fixed slice stock Pointer operation absent")}
    }
}
