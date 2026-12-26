package compiler

import (
    "fmt"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Actual checked type graph with a linear number of declarations
// and a shared predecessor at each level. Prove bounded unique
// expansions directly, not a timing comparison or pre-fix run.
func TestTypedIRLocalGenericConcreteSharedTypeDAGSource(t *testing.T){
    const depth=32
    var source strings.Builder
    source.WriteString("package main\ntype Node0 struct { value int }\n")
    for j:=1;j<=depth;j++{
        fmt.Fprintf(&source,"type Node%d struct { left, right *Node%d }\n",j,j-1)
    }
    fmt.Fprintf(&source,"type TopAlias = Node%d\ntype Cycle struct { next *Cycle }\ntype Mixed struct { good *Node%d; bad any }\nfunc main(){println(0)}\n",depth,depth)
    root:=t.TempDir()
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/localgenericconcretedag\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source.String()),0600);e!=nil{t.Fatal(e)}
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil||p.Compiler==nil{t.Fatal("actual legal checked source type graph",e)}
    pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if pkg==nil||pkg.Type==nil||p.packageIDs[pkg.Type]==0{t.Fatal("actual selected checked package type owner")}
    lookup:=func(name string)*types.TypeName{
        obj,ok:=pkg.Type.Scope().Lookup(name).(*types.TypeName)
        if !ok||obj==nil||obj.Pkg()!=pkg.Type{t.Fatal("actual checked source type declaration",name)}
        return obj
    }
    var previous *types.Named
    for j:=0;j<=depth;j++{
        obj:=lookup(fmt.Sprintf("Node%d",j))
        node,ok:=obj.Type().(*types.Named)
        if !ok||node.Obj()!=obj||node.Origin()!=node||node.NumMethods()!=0{t.Fatal("actual checked named graph node",j)}
        record,ok:=node.Underlying().(*types.Struct)
        if !ok{t.Fatal("actual checked named struct",j)}
        if j==0{
            if record.NumFields()!=1||!types.Identical(record.Field(0).Type(),types.Typ[types.Int]){t.Fatal("actual primitive graph leaf")}
        }else{
            if record.NumFields()!=2{t.Fatal("actual repeated predecessor edges")}
            for k:=0;k<2;k++{
                ptr,ok:=record.Field(k).Type().(*types.Pointer)
                if !ok||ptr.Elem()!=previous{t.Fatal("actual exact shared checked predecessor",j,k)}
            }
        }
        previous=node
    }
    top:=previous
    alias:=lookup("TopAlias")
    if !alias.IsAlias()||types.Unalias(alias.Type())!=top{t.Fatal("actual unaliased shared root identity")}
    proof:=newTypedIRLocalGenericConcreteTraversal(p,nil)
    if !proof.visit(top){t.Fatal("actual acyclic shared type graph must be accepted")}
    if len(proof.active)!=0||len(proof.complete)!=proof.expanded||!proof.complete[top]||
        proof.expanded>4*(depth+1)+2{
        t.Fatal("actual bounded unique completed type traversal",proof.expanded,len(proof.complete),len(proof.active))
    }
    expanded:=proof.expanded
    if !proof.visit(alias.Type())||proof.expanded!=expanded{t.Fatal("actual unaliased root reuses completed proof within traversal")}

    // The same actual checker can describe a finite named reference
    // cycle, but the ordinary local record scope still rejects it.
    cycle:=lookup("Cycle").Type()
    cycleProof:=newTypedIRLocalGenericConcreteTraversal(p,nil)
    if cycleProof.visit(cycle)||cycleProof.complete[types.Unalias(cycle)]||len(cycleProof.active)!=0{
        t.Fatal("actual active recursion must be refused and never memoized as a success")
    }
    mixed:=lookup("Mixed").Type()
    mixedProof:=newTypedIRLocalGenericConcreteTraversal(p,nil)
    if mixedProof.visit(mixed)||mixedProof.complete[types.Unalias(mixed)]||len(mixedProof.active)!=0||
        !mixedProof.complete[top]{
        t.Fatal("actual shared valid subtree does not grant an unsupported component")
    }
    prior:=mixedProof.expanded
    if mixedProof.visit(mixed)||mixedProof.expanded<=prior||mixedProof.complete[types.Unalias(mixed)]{
        t.Fatal("failed type is not published as a completed success")
    }
}
