package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/parser"
    "go/token"
    "go/types"
    "math"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// The checked concrete-shape walk is bounded even for a by-value
// shared DAG. This deliberately does not call the stock opaque
// Sizeof/Alignof on the deep expanded graph: that first query's
// recursion is a separate upstream layout algorithm limitation.
func TestTypedIRGoLayoutConcreteSharedByValueDAGSource(t *testing.T){
    // This proof targets the concrete-shape walk, not the full
    // source loader or target layout algorithm. Keep the acyclic
    // source graph modest and use the actual Go parser/checker
    // directly, without invoking a compiler subprocess or querying
    // a deep opaque target layout.
    const depth=16
    var source strings.Builder
    source.WriteString("package main\ntype D0 struct{}\n")
    for j:=1;j<=depth;j++{fmt.Fprintf(&source,"type D%d struct { left,right D%d }\n",j,j-1)}
    fmt.Fprintf(&source,"type TopArray [2]D%d\nfunc main(){println(0)}\n",depth)
    files:=token.NewFileSet()
    file,e:=parser.ParseFile(files,"shared_value_layout.go",source.String(),parser.AllErrors)
    if e!=nil||file==nil{t.Fatal("actual parsed shared value graph",e)}
    config:=types.Config{GoVersion:"go1.26",Sizes:types.SizesFor("gc","amd64")}
    pkg,e:=config.Check("example.test/layoutsharedbyvalue",files,[]*ast.File{file},nil)
    if e!=nil||pkg==nil||!pkg.Complete(){t.Fatal("actual Go checked shared value graph",e)}
    var previous *types.Named
    for j:=0;j<=depth;j++{
        obj,ok:=pkg.Scope().Lookup(fmt.Sprintf("D%d",j)).(*types.TypeName)
        if !ok||obj==nil{t.Fatal("actual checked graph declaration")}
        named,ok:=obj.Type().(*types.Named)
        if !ok||named.Obj()!=obj||named.Origin()!=named{t.Fatal("actual checked graph node")}
        record,ok:=named.Underlying().(*types.Struct)
        if !ok{t.Fatal("actual by-value record node")}
        if j==0{
            if record.NumFields()!=0{t.Fatal("actual empty graph leaf")}
        }else{
            if record.NumFields()!=2||record.Field(0).Type()!=previous||record.Field(1).Type()!=previous{
                t.Fatal("actual two by-value edges to the same checked predecessor",j)
            }
        }
        previous=named
    }
    obj,ok:=pkg.Scope().Lookup("TopArray").(*types.TypeName)
    if !ok||obj==nil{t.Fatal("actual checked array declaration")}
    array,ok:=obj.Type().Underlying().(*types.Array)
    if !ok||array.Len()!=2||array.Elem()!=previous{t.Fatal("actual checked array of shared graph")}
    walk:=&typedIRGoLayoutConcreteTraversal{active:map[types.Type]bool{},complete:map[types.Type]bool{}}
    if !walk.visit(previous)||len(walk.active)!=0||len(walk.complete)!=walk.expanded||
        walk.expanded>2*(depth+1){t.Fatal("actual bounded concrete by-value shape walk",walk.expanded)}
    prior:=walk.expanded
    if !walk.visit(obj.Type())||len(walk.active)!=0||walk.expanded>prior+2||len(walk.complete)!=walk.expanded{
        t.Fatal("actual array shape reuses completed shared element proof",prior,walk.expanded)
    }
}

// Exact original target authority, observable only by delegated call
// counts. No timing, synthetic ABI or pre-fix deep intrinsic query.
type typedIRCountedLayoutAuthority struct{
    types.Sizes
    widths,alignments,offsets int
}
func(v *typedIRCountedLayoutAuthority) Sizeof(t types.Type)int64{v.widths++;return v.Sizes.Sizeof(t)}
func(v *typedIRCountedLayoutAuthority) Alignof(t types.Type)int64{v.alignments++;return v.Sizes.Alignof(t)}
func(v *typedIRCountedLayoutAuthority) Offsetsof(fields []*types.Var)[]int64{v.offsets++;return v.Sizes.Offsetsof(fields)}

func TestTypedIRGoLayoutMemoExactAuthoritySource(t *testing.T){
    const source=`package main
type Empty struct{}
type Pair struct { first byte; middle uint64; tail Empty }
type Alias = Pair
type Array [2]Pair
func main(){println(0)}
`
    root:=t.TempDir()
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/layoutmemoauthority\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil||p.GoSizes==nil{t.Fatal("actual checked source and selected Go target",e)}
    pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if pkg==nil||pkg.Type==nil{t.Fatal("actual selected type owner")}
    checked:=func(s string)types.Type{
        obj,ok:=pkg.Type.Scope().Lookup(s).(*types.TypeName)
        if !ok||obj==nil{t.Fatal("actual checked source type",s)};return obj.Type()
    }
    pair,alias,array:=checked("Pair"),checked("Alias"),checked("Array")
    if types.Unalias(alias)!=pair{t.Fatal("actual exact alias type identity")}
    record,ok:=pair.Underlying().(*types.Struct)
    if !ok||record.NumFields()!=3{t.Fatal("actual ordered shallow checked record")}
    fields:=make([]*types.Var,record.NumFields())
    for j:=range fields{fields[j]=record.Field(j)}
    target:=p.GoSizes
    counted:=&typedIRCountedLayoutAuthority{Sizes:target}
    memo:=newTypedIRGoLayoutMemo(counted)
    for _,ty:=range []types.Type{pair,alias,pair,array,array}{
        if got:=memo.sizeof(ty);got!=target.Sizeof(ty){t.Fatal("actual unchanged authoritative width",got)}
        if got:=memo.alignof(ty);got!=target.Alignof(ty){t.Fatal("actual unchanged authoritative alignment",got)}
    }
    expected:=target.Offsetsof(fields)
    first:=memo.offsetsof(record,fields)
    if len(first)!=len(expected){t.Fatal("actual authoritative field offsets")}
    for j,v:=range first{if v!=expected[j]{t.Fatal("actual unchanged authoritative offset",j,v)}}
    first[0]=-99
    again:=memo.offsetsof(record,fields)
    for j,v:=range again{if v!=expected[j]{t.Fatal("actual memo-owned offset result was changed",j,v)}}
    if counted.widths!=2||counted.alignments!=2||counted.offsets!=1||
        memo.sizeCalls!=2||memo.alignCalls!=2||memo.offsetCalls!=1{
        t.Fatal("actual one authority call per exact unaliased type/field sequence",counted)
    }
    // Metadata only: delegate exact existing negative layout result
    // for a shallow overflow shape. No allocation or runtime source.
    oversized:=types.NewArray(types.Typ[types.Uint64],math.MaxInt64)
    width:=target.Sizeof(oversized)
    if width>=0||memo.sizeof(oversized)!=width||memo.sizeof(oversized)!=width||
        counted.widths!=3{t.Fatal("actual unchanged cached authoritative overflow refusal")}
    other:=&typedIRCountedLayoutAuthority{Sizes:target}
    next:=typedIRGoLayoutMemoFor(other,memo)
    if next==memo||!next.matches(other)||next.sizeof(pair)!=target.Sizeof(pair)||other.widths!=1{
        t.Fatal("actual distinct target transaction must not reuse result memo")
    }
}

// Actual variable-layout source with a modest shared by-value type
// graph and repeated canonical queries. The first opaque stock call
// is still authoritative; subsequent identical actual queries in
// this graph transaction do not repeat that call.
func TestTypedIRLocalGenericRepeatedCanonicalLayoutSource(t *testing.T){
    const depth=6
    var source strings.Builder
    source.WriteString("package main\nimport \"unsafe\"\ntype D0 struct{}\n")
    for j:=1;j<=depth;j++{fmt.Fprintf(&source,"type D%d struct { left,right D%d }\n",j,j-1)}
    source.WriteString(`func f[A any]() uintptr {
    type Cell[B any] struct { outer A; inner B }
    return unsafe.Sizeof(Cell[byte]{})+unsafe.Sizeof(Cell[byte]{})+
        unsafe.Alignof(Cell[byte]{})+unsafe.Alignof(Cell[byte]{})+
        unsafe.Offsetof(Cell[byte]{}.inner)+unsafe.Offsetof(Cell[byte]{}.inner)
}
`)
    fmt.Fprintf(&source,"func main(){println(f[D%d]())}\n",depth)
    root:=t.TempDir()
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/localgenericlayoutmemo\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source.String()),0600);e!=nil{t.Fatal(e)}
    p,b,q,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
    if e!=nil||p==nil||b==nil||q==nil||b.Graph==nil||b.Graph.localGenericProgram!=p{
        t.Fatal("actual checked ordinary repeated variable-layout source",e)
    }
    memo:=b.Graph.localGenericLayoutMemo
    if memo==nil||!memo.matches(p.GoSizes)||memo.sizeCalls!=1||memo.alignCalls!=1||memo.offsetCalls!=1{
        t.Fatal("actual source graph reuses exact repeated authoritative layout results",memo)
    }
    pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
    original:=typedIRNamedFunction(t,pkg,"f")
    var inst *typedIRInstance
    for _,actual:=range b.Graph.Instances(){if actual!=nil&&actual.Origin==original{
        if inst!=nil{t.Fatal("actual unique selected source layout instance")};inst=actual
    }}
    if inst==nil||inst.Decl==nil{t.Fatal("actual selected source layout frame")}
    fn:=p.Function(b.functions[inst.ID])
    if fn==nil{t.Fatal("actual selected lowered frame")}
    expected:=map[typedIRGoLayoutOp]uint64{typedIRGoSizeof:1,typedIRGoAlignof:1,typedIRGoOffsetof:0}
    counts:=map[typedIRGoLayoutOp]int{}
    ast.Inspect(inst.Decl.Body,func(n ast.Node)bool{
        call,ok:=n.(*ast.CallExpr)
        if !ok{return true}
        kind,ok:=typedIRGoLayoutCall(pkg,call)
        if !ok{return true}
        if pkg.Info.Types[call].Value!=nil{t.Fatal("actual original variable-layout source must not be checker constant")}
        found:=0
        for _,bb:=range fn.Blocks[1:]{for _,i:=range bb.Instrs{
            if i.Span==p.SpanNode(call){
                if i.Op!=IRConst||i.Constant==nil||len(i.Results)!=1||len(i.Inputs)!=0||len(i.Places)!=0||i.Callee!=0{
                    t.Fatal("actual canonical layout query must lower to unevaluated scalar constant")
                }
                value,ok:=constant.Uint64Val(i.Constant)
                if !ok||value!=expected[kind]{t.Fatal("actual independent target source layout value",kind,value)}
                found++
            }
        }}
        if found!=1{t.Fatal("actual unique source layout constant",found)}
        counts[kind]++
        return false
    })
    for kind:=range expected{if counts[kind]!=2{t.Fatal("actual two repeated source layout calls",kind,counts[kind])}}
}
