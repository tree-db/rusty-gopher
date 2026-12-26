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

// Normal maintained source-only coverage for the canonical sequential
// Bool and Int64 CAS operations and typed Uint64 methods. Independent qualifications ran
// native and Rust once; this recurring unit checks the actual ordinary
// source/IR/stock binding and Rust emitter only, not those executions.
func TestTypedIRSequentialAtomicCASOrdinarySourceEmission(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    for _,row:=range []struct{
        name,dir,module,modGit,mainGit,carrier,rendered string
        modBytes,mainBytes,casRefs int
    }{
        {"bool","atomic_bool_cas_neutral","example.test/atomicboolcas",
            "569c34c3d249cce0247f0edd04a79c69c1088fcc","fbf0dc02b5f79aa7838e8d68fd8b02cd8487123d","Bool",
            "let expected = if arguments.0 { 1u32 } else { 0u32 }; let matched = slot.load() == expected; if matched { slot.store(if arguments.1 { 1u32 } else { 0u32 }); } matched",
            45,1553,9},
        {"int64","atomic_int64_cas_neutral","example.test/atomicint64cas",
            "874f911f9e27c9210342beab2b30ce14fa9de1ad","88bb450317be1536a9ce89d50e45fa7f60cbd009","Int64",
            "let matched = slot.load() == arguments.0; if matched { slot.store(arguments.1); } matched",
            46,1948,10},
        {"uint64","atomic_uint64_typed_neutral","example.test/atomicuint64typed",
            "33fd26887a657a7a4d065d1e3894753fce03a849","d681d282b3032e5fb19c368f9ca2ce5f0a9675f2","Uint64",
            "let matched = slot.load() == arguments.0; if matched { slot.store(arguments.1); } matched",
            49,1902,8},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir()
            base:=filepath.Join("..","..","testdata","typed_ir",row.dir)
            for _,input:=range []struct{name,git string; size int}{
                {"go.mod",row.modGit,row.modBytes},{"main.go",row.mainGit,row.mainBytes},
            }{
                raw,e:=os.ReadFile(filepath.Join(base,input.name+".txt"))
                if e!=nil||len(raw)!=input.size||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!=input.git{
                    t.Fatal("different exact authored ordinary CAS fixture",input.name,e)
                }
                if e=os.WriteFile(filepath.Join(root,input.name),raw,0600);e!=nil{t.Fatal(e)}
            }
            p,e:=loadTypedIR(root,".","omit")
            if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil{
                t.Fatal("actual checked ordinary source",e)
            }
            b,e:=prepareTypedIRReachableFunctions(p)
            if e!=nil||b==nil||b.Graph==nil||b.Graph.archiveCutObservation!=nil||b.Graph.manualPlan!=nil{t.Fatal("actual ordinary graph",e)}
            if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
            inventory,e:=collectTypedIRInterfaceInventory(p,b);if e!=nil{t.Fatal(e)}
            roots,e:=inventory.localRoots();if e!=nil||len(roots)!=0{t.Fatal("different actual ordinary local roots",e)}
            q,e:=inventory.finish();if e!=nil{t.Fatal(e)}
            stock,e:=prepareTypedIRStock(q,b)
            if e!=nil||stock==nil||stock.atomics==nil{t.Fatal("actual canonical stock atomic preparation",e)}
            main:=p.Compiler.pkgs[row.module]
            if main==nil||main.Type==nil||len(main.Type.Imports())!=1{t.Fatal("actual ordinary stock import")}
            dep:=main.Type.Imports()[0]
            atomics:=stock.atomics
            if dep.Path()!="sync/atomic"||atomics.stock!=dep||atomics.source==nil||len(atomics.owners)!=1||
                !atomics.owners[main.Type]||len(atomics.startupOnlyOwners)!=0||!atomics.ownsStandardImport(main.Type,dep)||
                atomics.recheckSource()!=nil{t.Fatal("actual canonical sequential operation/source ownership")}
            roots,e=q.dynamicMethodRoots();if e!=nil||len(roots)!=0{t.Fatal("different actual ordinary dynamic roots",e)}
            if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)}
            if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
            if e=q.bindDynamicMethods(b);e!=nil{t.Fatal(e)}
            if e=verifyTypedIR(p);e!=nil{t.Fatal("actual checked CAS IR",e)}
            owner,ok:=dep.Scope().Lookup(row.carrier).(*types.TypeName)
            if !ok||owner.IsAlias(){t.Fatal("actual canonical checked CAS carrier")}
            pointer:=types.NewPointer(owner.Type())
            selected:=types.NewMethodSet(pointer).Lookup(dep,"CompareAndSwap")
            if selected==nil{t.Fatal("actual canonical stock CAS method")}
            count:=0
            for _,f:=range p.Functions{for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{
                if i.Op!=IRMethodRef||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=selected.Obj(){continue}
                count++
                if row.carrier=="Bool"{
                    plan,e:=atomics.checkBoolRef(f,i)
                    if e!=nil||plan==nil||plan.op!="CompareAndSwap"{t.Fatal("actual canonical Bool CAS signature/binding",e)}
                }else if row.carrier=="Int64"{
                    plan,e:=atomics.checkInt64Ref(f,i)
                    if e!=nil||plan==nil||plan.op!="CompareAndSwap"{t.Fatal("actual canonical Int64 CAS signature/binding",e)}
                }else{
                    plan,e:=atomics.checkTypedUint64Ref(f,i)
                    if e!=nil||plan==nil||plan.op!=atomicUint64CAS{t.Fatal("actual canonical typed Uint64 CAS signature/binding",e)}
                }
            }}}
            if count!=row.casRefs{t.Fatalf("actual checked CAS method reference census %d want %d",count,row.casRefs)}
            var typedSnippets []string
            if row.carrier=="Uint64"{
                if atomics.typedUint64Owner==nil||!types.Identical(atomics.typedUint64Owner.value,owner.Type()){
                    t.Fatal("actual specifically demanded canonical typed Uint64 owner")
                }
                expected:=map[string]struct{op typedIRAtomicUint64Op; count int; body string}{
                    "Load":{atomicUint64Load,8,"slot.load()"},
                    "Store":{atomicUint64Store,2,"slot.store(arguments.0); ()"},
                    "Add":{atomicUint64Add,2,"let next = slot.load().wrapping_add(arguments.0); slot.store(next); next"},
                    "Swap":{atomicUint64Swap,1,"let previous = slot.load(); slot.store(arguments.0); previous"},
                    "CompareAndSwap":{atomicUint64CAS,8,row.rendered},
                }
                seen:=map[string]int{}
                for _,f:=range p.Functions{for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{
                    if i.Op!=IRMethodRef||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
                    obj:=p.Symbols[i.Symbol].Object
                    if !atomics.typedUint64Owner.methodCandidate(obj){continue}
                    want,ok:=expected[obj.Name()]
                    if !ok{t.Fatal("unexpected demanded typed Uint64 method",obj.Name())}
                    plan,e:=atomics.checkTypedUint64Ref(f,i)
                    if e!=nil||plan==nil||plan.op!=want.op{t.Fatal("actual canonical typed Uint64 operation",obj.Name(),e)}
                    emitter:=irRustEmitter{p:p,fn:f,interfaces:q}
                    code,handled,e:=atomics.typedUint64Instruction(emitter,i)
                    if e!=nil||!handled||!strings.Contains(code,want.body){t.Fatal("actual typed Uint64 operation renderer",obj.Name(),e)}
                    typedSnippets=append(typedSnippets,code)
                    seen[obj.Name()]++
                }}}
                for name,want:=range expected{
                    if seen[name]!=want.count{t.Fatalf("actual typed Uint64 %s census %d want %d",name,seen[name],want.count)}
                }
            }else if atomics.typedUint64Owner!=nil{
                t.Fatal("ordinary Bool/Int64 source unexpectedly gained typed Uint64 storage authority")
            }
            if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary CAS Rust emission",e)}
            if len(p.Compiler.files["Cargo.toml"])==0||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual emitted crate")}
            emittedRefs:=0
            for path,raw:=range p.Compiler.files{
                if strings.HasSuffix(path,".rs"){emittedRefs+=strings.Count(string(raw),row.rendered)}
            }
            if emittedRefs!=count{t.Fatalf("actual Rust CAS operation census %d want %d",emittedRefs,count)}
            for _,snippet:=range typedSnippets{
                found:=false
                for path,data:=range p.Compiler.files{if strings.HasSuffix(path,".rs")&&strings.Contains(string(data),snippet){found=true;break}}
                if !found{t.Fatal("actual emitted Rust lost selected typed Uint64 operation")}
            }
        })
    }
}
