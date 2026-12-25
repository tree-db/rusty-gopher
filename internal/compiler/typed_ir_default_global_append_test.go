package compiler

import (
    "os"
    "path/filepath"
    "testing"
)

func TestTypedIRDefaultGlobalSelfAppendSite(t *testing.T){
    for _,row:=range []struct{name,source string;want bool}{
        {"global",`package main
var g []int
func push(v int){g=append(g,v)}
func main(){push(1)}
`,true},
        {"named-element",`package main
type Byte uint8
var g []Byte
func push(v Byte){g=append(g,v,v,3)}
func main(){push(1)}
`,true},
        {"local",`package main
func main(){var g []int;g=append(g,1);println(len(g))}
`,false},
        {"different-global",`package main
var g,h []int
func main(){h=append(g,1);println(len(h))}
`,false},
        {"spread",`package main
var g []int
func main(){a:=[]int{1};g=append(g,a...);println(len(g))}
`,false},
        {"field",`package main
var g struct{items []int}
func main(){g.items=append(g.items,1);println(len(g.items))}
`,false},
        {"effectful",`package main
var g []int
func arg() int {g=nil;return 1}
func main(){g=append(g,arg());println(len(g))}
`,false},
        {"pointer-element",`package main
var g []*int
func main(){v:=1;g=append(g,&v);println(len(g))}
`,false},
        {"named-slice",`package main
type S []int
var g S
func main(){g=append(g,1);println(len(g))}
`,false},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=diagnosticCheckedCommand(t,row.source)
            b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
            if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
            if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
            count:=0
            for _,f:=range p.Functions{
                for _,block:=range f.Blocks[1:]{
                    for j,op:=range block.Instrs{
                        if op.Op!=IRAppend{continue}
                        count++
                        e:=irRustEmitter{p:p,fn:f,block:block.ID,instructionIndex:j,defaultGlobalAppend:&typedIRDefaultGlobalAppendTransaction{program:p}}
                        if got:=e.defaultGlobalSelfAppendSite(op);got!=row.want{
                            t.Fatalf("actual checked site proof = %t, want %t",got,row.want)
                        }
                        if !row.want{continue}
                        // In-memory source proof is not SDK qualification.
                        if e.defaultGlobalSelfAppendClasses(op)!=""||!e.defaultGlobalAppend.attempted{t.Fatal("unbound profile granted heap capacity or failed to memoize refusal")}
                        altered:=op;altered.Spread=true
                        if e.defaultGlobalSelfAppendSite(altered){t.Fatal("detached changed append admitted")}
                        old:=f.Blocks[block.ID].Instrs[j+1]
                        f.Blocks[block.ID].Instrs[j+1].Places=nil
                        if e.defaultGlobalSelfAppendSite(op){t.Fatal("actual changed store admitted")}
                        f.Blocks[block.ID].Instrs[j+1]=old
                        path:=filepath.Join(filepath.Dir(p.Files[f.File].Physical),"default.pgo")
                        if err:=os.WriteFile(path,[]byte("not an authenticated default profile"),0600);err!=nil{t.Fatal(err)}
                        if e.defaultGlobalSelfAppendSite(op){t.Fatal("automatic PGO path admitted")}
                        if err:=os.Remove(path);err!=nil{t.Fatal(err)}
                        if !e.defaultGlobalSelfAppendSite(op){t.Fatal("restored actual site no longer proves")}
                    }
                }
            }
            if count!=1{t.Fatalf("expected one actual append, got %d",count)}
        })
    }
}
