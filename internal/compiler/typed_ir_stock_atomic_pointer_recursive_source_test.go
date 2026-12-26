package compiler

import (
    "crypto/sha1"
    "errors"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Maintained ordinary source/IR/emitter proof of the separately
// qualified finite local recursive pointee carrier. This does not
// run the original historical native/Rust parity or claim GC.
func TestTypedIRSequentialAtomicPointerRecursiveLocalNodeSourceEmission(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    root:=t.TempDir()
    base:=filepath.Join("..","..","testdata","typed_ir","atomic_pointer_recursive_node_neutral")
    for _,input:=range []struct{name,git string; size int}{
        {"go.mod","bf80787c90720de80ba83f802ca61a1e6ed72180",61},
        {"main.go","2845094e9331bd53c3b9f65bb25fffdb19937aac",1645},
    }{
        data,e:=os.ReadFile(filepath.Join(base,input.name+".txt"))
        if e!=nil||len(data)!=input.size||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(data))),data...)))!=input.git{
            t.Fatal("different exact authored ordinary recursive node fixture",input.name,e)
        }
        if e=os.WriteFile(filepath.Join(root,input.name),data,0600);e!=nil{t.Fatal(e)}
    }
    p,_,q,stock,e:=typedIRSequentialAtomicPointerSourcePrepare(root)
    if e!=nil||stock==nil||stock.atomics==nil{t.Fatal("actual ordinary recursive local Node source/IR/stock",e)}
    atomics:=stock.atomics
    main:=p.Compiler.pkgs["example.test/atomic-pointer-recursive-node"]
    if main==nil||main.Type==nil||len(main.Type.Imports())!=1||main.Type.Imports()[0]!=atomics.stock||
        atomics.source==nil||!atomics.ownsStandardImport(main.Type,atomics.stock)||
        len(atomics.pointerOwners)!=1||atomics.typedUint64Owner!=nil||atomics.recheckSource()!=nil{
        t.Fatal("actual selected recursive canonical owner source")
    }
    var owner *typedIRAtomicPointerOwner
    for _,o:=range atomics.pointerOwners{owner=o}
    if owner==nil||!atomics.pointerRecursiveLocalOwner(owner){t.Fatal("actual exact finite recursive pointee carrier")}
    shape:=atomics.pointerOwnerFieldShape(owner.elem)
    if shape==nil||shape.owner!=owner||shape.named.Obj().Pkg()!=main.Type||shape.field.Name()!="children"{
        t.Fatal("actual same nominal recursive Node checked field shape")
    }
    frames,indices,captured:=0,0,0
    want:=map[string]int{"Load":15,"Store":1,"Swap":1,"CompareAndSwap":4}
    seen:=map[string]int{}
    snippets:=[]string{}
    for _,f:=range p.Functions{
        field,e:=atomics.pointerFieldSliceFrame(f)
        if e!=nil{t.Fatal("actual recursive field source proof",e)}
        proof,e:=atomics.pointerSliceFrameWithField(f,field)
        if e!=nil{t.Fatal("actual recursive shared index proof",e)}
        if field!=nil{
            frames++
            if f.Decl==nil||f.Decl.Name.Name!="main"||len(field.locals)!=3||len(field.values)!=59||
                len(field.headers)!=21||len(field.headerValues)!=21||len(field.headerPlaces)!=21||len(field.makeValues)!=3{
                t.Fatalf("actual recursive local parent/header census %d/%d/%d/%d/%d/%d",
                    len(field.locals),len(field.values),len(field.headers),len(field.headerValues),len(field.headerPlaces),len(field.makeValues))
            }
            for _,local:=range field.locals{
                if local==nil||local.shape==nil||local.shape.owner!=owner||local.literal==nil||local.makeCall==nil||
                    local.length!=2||local.alias!=nil||local.storeIndex<2{t.Fatal("actual independent fresh local recursive Node")}
            }
            if proof==nil||len(proof.locals)!=1||len(proof.values)!=29||len(proof.indices)!=23{
                t.Fatal("actual recursive fixed slice header/index census")
            }
            for id,index:=range proof.indices{
                if id==0||int(id)>=len(f.Places)||index==nil||f.Places[id].Kind!=IRPlaceIndex||
                    f.Places[id].Span!=p.SpanNode(index)||atomics.pointerOwnerID(f.Places[id].Type)!=owner{
                    t.Fatal("actual recursive indexed owner Place")
                }
                indices++
            }
            recursive:=field.recursive
            if recursive==nil||recursive.owner!=owner||recursive.frame!=f||len(recursive.calls)!=21||
                len(recursive.sourceUses)!=15||len(recursive.allowedCallInputs)!=10||
                len(recursive.callableValues)!=22||len(recursive.callableLocals)!=1||len(recursive.callablePlaces)!=2{
                t.Fatal("actual recursive known local pointer/nil source/IR use census")
            }
            for value,input:=range recursive.allowedCallInputs{
                site:=input.site
                if site.block==0||int(site.block)>=len(f.Blocks)||site.index<0||site.index>=len(f.Blocks[site.block].Instrs)||
                    !recursive.allowsCallInput(f,site.block,site.index,f.Blocks[site.block].Instrs[site.index],value){
                    t.Fatal("actual canonical recursive call-input exception must be exact")
                }
            }
        }else if proof!=nil{t.Fatal("unexpected independent plain slice frame")}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if i.Op!=IRMethodRef||!atomics.pointerMethodCandidate(atomics.symbol(i.Symbol)){continue}
            plan,e:=atomics.checkPointerRef(f,i)
            if e!=nil||plan==nil||plan.owner!=owner||want[plan.op]==0{t.Fatal("actual recursive canonical owner method",e)}
            seen[plan.op]++
            emitter:=irRustEmitter{p:p,fn:f,interfaces:q}
            code,handled,e:=atomics.pointerInstruction(emitter,i)
            if e!=nil||!handled{t.Fatal("actual recursive method renderer",e)}
            snippets=append(snippets,code)
            if plan.op=="CompareAndSwap"{
                for _,bb:=range f.Blocks[1:]{for _,use:=range bb.Instrs{
                    if use.Op==IRStore&&len(use.Inputs)==1&&len(i.Results)==1&&use.Inputs[0]==i.Results[0]{
                        if atomics.checkPointerLocalCallable(f,i)!=nil{t.Fatal("actual retained recursive indexed callable custody")}
                        clone,closure:=strings.Index(code,".clone()"),strings.Index(code,"move |arguments")
                        if clone<0||closure<=clone{t.Fatal("actual sampled original recursive index receiver")}
                        captured++
                    }
                }}
            }
        }}
    }
    if frames!=1||indices!=23||captured!=1{t.Fatalf("actual recursive frame/index/capture census %d/%d/%d",frames,indices,captured)}
    for name,count:=range want{if seen[name]!=count{t.Fatalf("actual recursive stock Pointer %s refs %d want %d",name,seen[name],count)}}
    emitter:=irRustEmitter{p:p,interfaces:q}
    ownerCode,handled,e:=atomics.pointerRecordDecl(emitter,owner.id)
    if e!=nil||!handled||!strings.Contains(ownerCode,"__rg_pointer_value: crate::go_memory::Ptr<"){t.Fatal("actual private recursive owner indirection",e)}
    recordCode,handled,e:=emitter.memoryRecordDecl(owner.elemID)
    if e!=nil||!handled||!strings.Contains(recordCode,"crate::go_memory::Slice<"){t.Fatal("actual ordinary recursive Node slice indirection",e)}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary recursive owner Rust emission",e)}
    memory:=string(p.Compiler.files["src/go_memory_types.rs"])
    if !strings.Contains(memory,ownerCode)||!strings.Contains(memory,recordCode){t.Fatal("actual emitted finite recursive carrier declarations")}
    physicalIndices:=0
    for path,data:=range p.Compiler.files{
        rendered:=string(data)
        if strings.HasSuffix(path,".rs")&&strings.Contains(rendered,"::__rg_compare_and_swap(&receiver"){
            physicalIndices+=strings.Count(rendered,".index_place(")
        }
    }
    if physicalIndices!=indices{t.Fatalf("actual recursive indexed Place emission %d want %d",physicalIndices,indices)}
    for _,snippet:=range snippets{
        found:=false
        for path,data:=range p.Compiler.files{if strings.HasSuffix(path,".rs")&&strings.Contains(string(data),snippet){found=true;break}}
        if !found{t.Fatal("actual recursive canonical method emission lost")}
    }
}

func TestTypedIRSequentialAtomicPointerRecursiveLocalNodeLocatedRefusals(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    prefix:="package main\nimport \"sync/atomic\"\ntype Node struct{links []atomic.Pointer[Node]}\n"
    init:="a:=&Node{links:make([]atomic.Pointer[Node],2)};b:=&Node{links:make([]atomic.Pointer[Node],2)};a.links[0].Store(b);"
    for _,row:=range []struct{name,body string}{
        {"record_copy","func main(){"+init+"copy:=*a;println(copy.links[0].Load()==b)}"},
        {"owner_copy","func main(){"+init+"copy:=a.links[0];println(copy.Load()==b)}"},
        {"owner_store","func main(){"+init+"a.links[1]=a.links[0];println(a.links[1].Load()==b)}"},
        {"unknown_deref","func main(){"+init+"loaded:=a.links[0].Load();println(loaded.links[0].Load()==nil)}"},
        {"opaque","func main(){"+init+"var box any=a;println(box!=nil)}"},
        {"constructor","func build()*Node{return &Node{links:make([]atomic.Pointer[Node],2)}}\nfunc main(){a:=build();println(a.links[0].Load()==nil)}"},
        {"global","var root *Node\nfunc main(){root=&Node{links:make([]atomic.Pointer[Node],2)};println(root.links[0].Load()==nil)}"},
        {"field_rebind","func main(){"+init+"a.links=make([]atomic.Pointer[Node],2);println(a.links[0].Load()==nil)}"},
        {"owner_append","func main(){"+init+"a.links=append(a.links,atomic.Pointer[Node]{});println(len(a.links))}"},
        {"alias_rebind","func main(){"+init+"alias:=a;alias=b;println(alias.links[0].Load()==nil)}"},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir()
            source:=prefix+row.body+"\n"
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/atomicpointerrecursiveadverse\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
            _,_,_,_,e:=typedIRSequentialAtomicPointerSourcePrepare(root)
            var located *irRustError
            if e==nil||!errors.As(e,&located)||located==nil||located.span.File==0||located.span.Start<0||
                located.span.End<=located.span.Start||located.span.End>len(source)||
                located.Error()!=typedIRAtomicPointerFieldSliceSourceRefusal&&located.Error()!=typedIRAtomicPointerRecursiveSourceRefusal{
                t.Fatal("different actual located recursive owner source refusal",e)
            }
        })
    }
}
