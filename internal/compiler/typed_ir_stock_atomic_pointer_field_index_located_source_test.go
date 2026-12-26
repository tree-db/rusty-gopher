package compiler

import (
    "errors"
    "go/token"
    "os"
    "path/filepath"
    "testing"
)

// Maintained source-only regression: direct selected field and local
// header alias now admit an actual checked pure integer expression.
// The prior located refusal regression remains for genuinely unknown
// effectful or indirect/aggregate index source forms instead.
func TestTypedIRSequentialAtomicPointerFieldComputedIndexSourceAdmission(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    prefix:="package main\nimport \"sync/atomic\"\ntype Entry struct{n int}\ntype Holder struct{entries []atomic.Pointer[Entry]}\n"
    for _,row:=range []struct{name,init,expression string}{
        {"direct_field_compound","","h.entries[i+1].Load()"},
        {"alias_header_compound","alias:=h.entries;","alias[i+1].Load()"},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir()
            source:=prefix+"func main(){h:=&Holder{entries:make([]atomic.Pointer[Entry],3)};i:=0;"+row.init+"println("+row.expression+"==nil)}\n"
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/atomicpointerfieldindex\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
            p,_,q,stock,e:=typedIRRecursiveAcyclicSourcePrepare(root)
            if e!=nil||stock==nil||stock.atomics==nil{t.Fatal("actual ordinary computed index source/IR",e)}
            checked:=0
            for _,f:=range p.Functions{
                proof,e:=stock.atomics.pointerSliceFrame(f)
                if e!=nil{t.Fatal(e)}
                if proof==nil{continue}
                for placeID,index:=range proof.indices{
                    span:=p.SpanNode(index.Index)
                    if span.File==0||span.Start<0||span.End<=span.Start||span.End>len(source)||source[span.Start:span.End]!="i+1"||
                        placeID==0||int(placeID)>=len(f.Places)||f.Places[placeID].Kind!=IRPlaceIndex{t.Fatal("actual original computed indexed place")}
                    rootValue:=f.Places[placeID].Index
                    found:=0
                    for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
                        if len(i.Results)==1&&i.Results[0]==rootValue{
                            if i.Op!=IRBinary||i.Token!=token.ADD||i.Span!=span||len(i.Inputs)!=2{t.Fatal("actual index SSA is not the original checked addition")}
                            found++
                        }
                    }}
                    if found!=1{t.Fatal("actual one evaluated checked integer index producer")}
                    checked++
                }
            }
            if checked!=1{t.Fatal("actual selected computed index census")}
            if e=emitTypedIR(p,q);e!=nil||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual ordinary computed index Rust emission",e)}
        })
    }
}

func TestTypedIRSequentialAtomicPointerFieldIndexLocatedSourceRefusals(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    prefix:="package main\nimport \"sync/atomic\"\ntype Entry struct{n int}\ntype Holder struct{entries []atomic.Pointer[Entry]}\n"
    for _,row:=range []struct{name,helper,init,expression,span string}{
        {"direct_field_effectful_call","func next(p *int)int{*p=*p+1;return *p}\n","","h.entries[next(&i)].Load()","next(&i)"},
        {"alias_header_indirect_load","","alias:=h.entries;p:=&i;","alias[*p].Load()","*p"},
        {"alias_header_aggregate_load","","alias:=h.entries;raw:=[]int{1};","alias[raw[i]].Load()","raw[i]"},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir()
            source:=prefix+row.helper+"func main(){h:=&Holder{entries:make([]atomic.Pointer[Entry],3)};i:=0;"+row.init+"println("+row.expression+"==nil)}\n"
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/atomicpointerfieldindex\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
            p,_,q,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
            var located *irRustError
            if p!=nil||q!=nil||e==nil||!errors.As(e,&located)||located==nil||located.span.File==0||located.span.Start<0||
                located.span.End<=located.span.Start||located.span.End>len(source)||located.Error()!=typedIRAtomicPointerFieldSliceSourceRefusal||
                source[located.span.Start:located.span.End]!=row.span{
                t.Fatal("expected actual unsupported index source span, not unlocated actual IR mismatch",e)
            }
        })
    }
}
