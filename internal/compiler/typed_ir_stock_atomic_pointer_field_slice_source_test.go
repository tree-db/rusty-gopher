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

// Maintained ordinary checked local record-field owner-element
// backing proof and Rust emission; independent historical parity is
// not executed by this recurring source-only test.
func TestTypedIRSequentialAtomicPointerFieldSliceSourceEmission(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    root:=t.TempDir()
    base:=filepath.Join("..","..","testdata","typed_ir","atomic_pointer_field_slice_neutral")
    for _,input:=range []struct{name,git string; size int}{
        {"go.mod","6d98c4f9d2a4ee3fda073f597558b1419506ec3f",58},
        {"main.go","22c5e3aca3fab924383c3a5a2028d9d3d5d5b3ca",1939},
    }{
        data,e:=os.ReadFile(filepath.Join(base,input.name+".txt"))
        if e!=nil||len(data)!=input.size||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(data))),data...)))!=input.git{
            t.Fatal("different exact authored ordinary fixed field owner slice fixture",input.name,e)
        }
        if e=os.WriteFile(filepath.Join(root,input.name),data,0600);e!=nil{t.Fatal(e)}
    }
    p,_,q,stock,e:=typedIRSequentialAtomicPointerSourcePrepare(root)
    if e!=nil||stock==nil||stock.atomics==nil{t.Fatal("actual ordinary fixed field owner source/IR/stock",e)}
    atomics:=stock.atomics
    main:=p.Compiler.pkgs["example.test/atomic-pointer-field-slice"]
    if main==nil||main.Type==nil||len(main.Type.Imports())!=1||main.Type.Imports()[0]!=atomics.stock||
        atomics.source==nil||!atomics.ownsStandardImport(main.Type,atomics.stock)||
        len(atomics.pointerOwners)!=1||atomics.typedUint64Owner!=nil||atomics.recheckSource()!=nil{
        t.Fatal("actual selected fixed record-field canonical Pointer source/owner")
    }
    frames,indices,captured:=0,0,0
    want:=map[string]int{"Load":19,"Store":3,"Swap":2,"CompareAndSwap":4}
    seen:=map[string]int{}
    snippets:=[]string{}
    for _,f:=range p.Functions{
        field,e:=atomics.pointerFieldSliceFrame(f)
        if e!=nil{t.Fatal("actual fresh record-field owner proof",e)}
        proof,e:=atomics.pointerSliceFrameWithField(f,field)
        if e!=nil{t.Fatal("actual field-backed shared slice index proof",e)}
        if field!=nil{
            frames++
            if f.Decl==nil||f.Decl.Name.Name!="main"||len(field.locals)!=3||len(field.values)!=25||
                len(field.headers)!=22||len(field.headerValues)!=22||len(field.headerPlaces)!=22||len(field.makeValues)!=2{
                t.Fatalf("actual immutable local parent/field header census %d/%d/%d/%d/%d/%d",
                    len(field.locals),len(field.values),len(field.headers),len(field.headerValues),len(field.headerPlaces),len(field.makeValues))
            }
            roots,aliases:=0,0
            for id,local:=range field.locals{
                if local==nil||local.symbol!=id||local.decl==nil||local.storeIndex<2||local.shape==nil||local.shape.owner==nil{
                    t.Fatal("actual checked local field parent")
                }
                if local.literal!=nil{
                    if local.makeCall==nil||local.length!=3||local.alias!=nil{t.Fatal("actual fixed fresh record field allocation")}
                    roots++
                }else if local.alias!=nil{aliases++}else{t.Fatal("unproved actual parent alias")}
            }
            if roots!=2||aliases!=1{t.Fatal("actual distinct fresh owner records and local parent alias")}
            for selector,header:=range field.headers{
                if header==nil||header.selector!=selector||header.parent==nil||header.place==0||header.value==0||
                    int(header.place)>=len(f.Places)||int(header.value)>=len(f.Values)||field.headerValues[header.value]!=header||
                    field.headerPlaces[header.place]!=header{t.Fatal("actual checked source field header load")}
                pl:=f.Places[header.place]
                if pl.Kind!=IRPlaceField||pl.Span!=p.SpanNode(selector)||pl.Parent==0||int(pl.Parent)>=len(f.Places)||
                    f.Places[pl.Parent].Kind!=IRPlaceDeref||pl.Type!=header.parent.slice||
                    f.Values[header.value].Type!=header.parent.slice{t.Fatal("actual exact field/deref header Place and value")}
            }
            if proof==nil||len(proof.locals)!=1||len(proof.values)!=36||len(proof.indices)!=31{
                t.Fatal("actual shared field/header index census")
            }
            for id,index:=range proof.indices{
                if id==0||int(id)>=len(f.Places)||index==nil||f.Places[id].Kind!=IRPlaceIndex||
                    f.Places[id].Span!=p.SpanNode(index)||atomics.pointerOwnerID(f.Places[id].Type)==nil{
                    t.Fatal("actual stable indexed owner address")
                }
                indices++
            }
        }else if proof!=nil{t.Fatal("unexpected independent plain slice frame")}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if i.Op!=IRMethodRef||!atomics.pointerMethodCandidate(atomics.symbol(i.Symbol)){continue}
            plan,e:=atomics.checkPointerRef(f,i)
            if e!=nil||plan==nil||plan.owner==nil||want[plan.op]==0{t.Fatal("actual field-backed canonical owner method",e)}
            seen[plan.op]++
            emitter:=irRustEmitter{p:p,fn:f,interfaces:q}
            code,handled,e:=atomics.pointerInstruction(emitter,i)
            if e!=nil||!handled{t.Fatal("actual field-backed method emission",e)}
            snippets=append(snippets,code)
            if plan.op=="CompareAndSwap"{
                for _,bb:=range f.Blocks[1:]{for _,use:=range bb.Instrs{
                    if use.Op==IRStore&&len(use.Inputs)==1&&len(i.Results)==1&&use.Inputs[0]==i.Results[0]{
                        if atomics.checkPointerLocalCallable(f,i)!=nil{t.Fatal("actual retained field index original receiver")}
                        clone,closure:=strings.Index(code,".clone()"),strings.Index(code,"move |arguments")
                        if clone<0||closure<=clone{t.Fatal("actual sampled receiver before bound closure")}
                        captured++
                    }
                }}
            }
        }}
    }
    if frames!=1||indices!=31||captured!=1{t.Fatalf("actual field frame/index/capture census %d/%d/%d",frames,indices,captured)}
    for name,count:=range want{if seen[name]!=count{t.Fatalf("actual field-backed Pointer %s refs %d want %d",name,seen[name],count)}}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary field-backed owner Rust emission",e)}
    if len(p.Compiler.files["Cargo.toml"])==0||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual emitted field-backed crate")}
    physicalIndices:=0
    for path,data:=range p.Compiler.files{
        rendered:=string(data)
        if strings.HasSuffix(path,".rs")&&strings.Contains(rendered,"::__rg_compare_and_swap(&receiver"){
            physicalIndices+=strings.Count(rendered,".index_place(")
        }
    }
    if physicalIndices!=indices{t.Fatalf("actual emitted indexed Place census %d want %d",physicalIndices,indices)}
    for _,snippet:=range snippets{
        found:=false
        for path,data:=range p.Compiler.files{if strings.HasSuffix(path,".rs")&&strings.Contains(string(data),snippet){found=true;break}}
        if !found{t.Fatal("actual emitted field-backed canonical method absent")}
    }
}

// Fresh source-only negative cases require an actual located Reject
// rather than a matching unlocated compiler-invariant message.
func TestTypedIRSequentialAtomicPointerFieldSliceLocatedRefusals(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    prefix:="package main\nimport \"sync/atomic\"\ntype Entry struct{n int}\ntype Holder struct{entries []atomic.Pointer[Entry]}\n"
    init:="h:=&Holder{entries:make([]atomic.Pointer[Entry],2)};h.entries[0].Store(&Entry{n:27});"
    for _,row:=range []struct{name,body string}{
        {"field_rebind","func main(){"+init+"h.entries=make([]atomic.Pointer[Entry],2);println(h.entries[0].Load()==nil)}"},
        {"element_copy","func main(){"+init+"copy:=h.entries[0];println(copy.Load()==nil)}"},
        {"element_store","func main(){"+init+"h.entries[1]=h.entries[0];println(h.entries[1].Load()==nil)}"},
        {"append","func main(){"+init+"h.entries=append(h.entries,atomic.Pointer[Entry]{});println(len(h.entries))}"},
        {"copy","func main(){"+init+"other:=&Holder{entries:make([]atomic.Pointer[Entry],2)};println(copy(other.entries,h.entries))}"},
        {"clear","func main(){"+init+"clear(h.entries);println(h.entries[0].Load()==nil)}"},
        {"record_value_copy","func main(){"+init+"other:=*h;println(other.entries[0].Load()==nil)}"},
        {"opaque_parent","func main(){"+init+"var box any=h;println(box!=nil)}"},
        {"opaque_header","func main(){"+init+"alias:=h.entries;var box any=alias;println(box!=nil)}"},
        {"constructor","func build()*Holder{return &Holder{entries:make([]atomic.Pointer[Entry],2)}}\nfunc main(){h:=build();println(h.entries[0].Load()==nil)}"},
        {"global","var h *Holder\nfunc main(){h=&Holder{entries:make([]atomic.Pointer[Entry],2)};println(h.entries[0].Load()==nil)}"},
        {"header_rebind","func main(){"+init+"alias:=h.entries;alias=make([]atomic.Pointer[Entry],2);println(alias[0].Load()==nil)}"},
        {"subslice","func main(){"+init+"alias:=h.entries[1:];println(alias[0].Load()==nil)}"},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir()
            source:=prefix+row.body+"\n"
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/atomicpointerfieldadverse\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
            _,_,_,_,e:=typedIRSequentialAtomicPointerSourcePrepare(root)
            var located *irRustError
            if e==nil||!errors.As(e,&located)||located==nil||located.span.File==0||located.span.Start<0||
                located.span.End<=located.span.Start||located.span.End>len(source)||located.Error()!=typedIRAtomicPointerFieldSliceSourceRefusal{
                t.Fatal("different actual located field owner-slice source refusal",e)
            }
        })
    }
}
