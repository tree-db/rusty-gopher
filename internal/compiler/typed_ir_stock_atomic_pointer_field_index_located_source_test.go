package compiler

import (
    "errors"
    "os"
    "path/filepath"
    "testing"
)

// Source-only location regression for both selected direct field and
// local header alias. The later actual IR producer/order/place proof
// remains independently checked and its invariant errors stay unlocated.
func TestTypedIRSequentialAtomicPointerFieldIndexLocatedSourceRefusals(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    prefix:="package main\nimport \"sync/atomic\"\ntype Entry struct{n int}\ntype Holder struct{entries []atomic.Pointer[Entry]}\n"
    for _,row:=range []struct{name,expression string}{
        {"direct_field_compound","h.entries[i+1].Load()"},
        {"alias_header_compound","alias[i+1].Load()"},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir()
            init:="h:=&Holder{entries:make([]atomic.Pointer[Entry],3)};i:=0;"
            if row.name=="alias_header_compound"{init+="alias:=h.entries;"}
            source:=prefix+"func main(){"+init+"println("+row.expression+"==nil)}\n"
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/atomicpointerfieldindex\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
            _,_,_,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
            var located *irRustError
            if e==nil||!errors.As(e,&located)||located==nil||located.span.File==0||located.span.Start<0||
                located.span.End<=located.span.Start||located.span.End>len(source)||located.Error()!=typedIRAtomicPointerFieldSliceSourceRefusal||
                source[located.span.Start:located.span.End]!="i+1"{
                t.Fatal("expected actual compound index source span, not unlocated actual IR mismatch",e)
            }
        })
    }
}
