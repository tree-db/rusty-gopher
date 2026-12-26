package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// A lexical local owner initialized inside a branch or loop must use
// its actual fresh block declaration, not the entry frame or a later
// assignment. This is an ordinary source/IR/emitter regression only.
func TestTypedIRSequentialAtomicPointerBlockLocalZeroSourceEmission(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    root:=t.TempDir()
    mod:="module example.test/atomicpointerblockzero\n\ngo 1.26.0\n"
    source:=`package main
import "sync/atomic"
type Item struct{ n int }
func main(){
    item:=&Item{n:19}
    if item.n==19{
        var branch atomic.Pointer[Item]
        branch.Store(item)
        println(branch.Load()==item)
    }
    var previous *atomic.Pointer[Item]
    for i:=0;i<2;i++{
        var loop atomic.Pointer[Item]
        println(previous==&loop,loop.Load()==nil)
        loop.Store(item)
        previous=&loop
    }
}
`
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte(mod),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,_,q,stock,e:=typedIRSequentialAtomicPointerSourcePrepare(root)
    if e!=nil||stock==nil||stock.atomics==nil{t.Fatal("actual block-local zero checked source/IR",e)}
    atomics:=stock.atomics
    names:=map[string]bool{}
    blocks:=map[IRBlockID]bool{}
    snippets:=[]string{}
    for _,f:=range p.Functions{
        allowed:=atomics.pointerInitialOwnerZeros(f)
        if len(allowed)==0{continue}
        if f.Decl==nil||f.Decl.Name.Name!="main"{t.Fatal("unexpected selected actual block frame")}
        for _,block:=range f.Blocks[1:]{for j,z:=range block.Instrs{
            if z.Op!=IRZero||len(z.Results)!=1||allowed[z.Results[0]]==0{continue}
            if block.ID==f.Entry||j==0||j+1>=len(block.Instrs)||blocks[block.ID]{t.Fatal("actual distinct nonentry zero declaration")}
            declare,write:=block.Instrs[j-1],block.Instrs[j+1]
            if declare.Op!=IRDeclare||write.Op!=IRStore||len(write.Places)!=1||write.Places[0]!=allowed[z.Results[0]]||
                len(write.Inputs)!=1||write.Inputs[0]!=z.Results[0]||declare.Symbol==0||int(declare.Symbol)>=len(p.Symbols){
                t.Fatal("actual block-local declaration/zero/store ordering")
            }
            object,ok:=p.Symbols[declare.Symbol].Object.(*types.Var)
            if !ok||object==nil{t.Fatal("actual checked block-local source object")}
            name:=object.Name()
            if name!="branch"&&name!="loop"||names[name]{t.Fatal("actual original block-local variable",name)}
            names[name]=true;blocks[block.ID]=true
            emitter:=irRustEmitter{p:p,fn:f,interfaces:q}
            rendered,handled,e:=emitter.memoryInstruction(declare)
            if e!=nil||!handled||!strings.Contains(rendered,"::new("){
                t.Fatal("actual fresh Place allocation at original block declaration",e)
            }
            snippets=append(snippets,rendered)
        }}
    }
    if len(names)!=2||!names["branch"]||!names["loop"]||len(blocks)!=2{
        t.Fatalf("actual branch and loop zero declaration census %v",names)
    }
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary block-local owner Rust emission",e)}
    for _,snippet:=range snippets{
        found:=false
        for path,data:=range p.Compiler.files{if strings.HasSuffix(path,".rs")&&strings.Contains(string(data),snippet){found=true;break}}
        if !found{t.Fatal("actual emitted fresh block-local Place declaration lost")}
    }
}

func TestTypedIRSequentialAtomicPointerBlockLocalResetRefused(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    for _,row:=range []struct{name,body string}{
        {"branch_reset","if item.n==19{var slot atomic.Pointer[Item];slot.Store(item);slot=atomic.Pointer[Item]{};println(slot.Load()==nil)}"},
        {"loop_reset","for i:=0;i<2;i++{var slot atomic.Pointer[Item];slot.Store(item);slot=atomic.Pointer[Item]{};println(slot.Load()==nil)}"},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir()
            source:="package main\nimport \"sync/atomic\"\ntype Item struct{n int}\nfunc main(){item:=&Item{n:19};"+row.body+"}\n"
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/atomicpointerblockreset\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
            _,_,_,_,e:=typedIRSequentialAtomicPointerSourcePrepare(root)
            if e==nil||!strings.Contains(e.Error(),"stock Pointer refuses an unsafe or by-value owner SSA value"){
                t.Fatal("actual later owner reset must not borrow the original block zero initialization proof",e)
            }
        })
    }
}
