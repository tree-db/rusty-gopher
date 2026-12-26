package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Isolated source eligibility measurement of a distinct ordinary
// local generic record with fixed array fields. This records the
// actual current source boundary, not a successful lowering/runtime
// or a permanent maintained refusal.
func TestTypedIRLocalGenericFixedArrayBoundarySource(t *testing.T){
    const source=`package main
func measure[A ~int | ~uint16](a A) int {
    type Block[B any] struct { outer [2]A; inner [3]B }
    x:=Block[int]{outer:[2]A{a,a},inner:[3]int{1,2,3}}
    saved:=x
    x.inner[1]=9
    return int(saved.outer[0])+saved.inner[1]+x.inner[1]
}
func main(){println(measure[int](4),measure[uint16](7))}
`
    root:=t.TempDir()
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/localgenericfixedarrayboundary\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil||p.Compiler==nil{t.Fatal("actual legal ordinary checked fixed-array local record source",e)}
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil||b==nil||b.Graph==nil||b.Graph.localGenericProgram!=p{t.Fatal("actual selected ordinary checked generic graph",e)}
    q:=b.Graph
    pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if pkg==nil||pkg.Info==nil{t.Fatal("actual selected checked source owner")}
    outer:=typedIRNamedFunction(t,pkg,"measure")
    decl:=q.decls[outer].decl
    sig,ok:=outer.Type().(*types.Signature)
    if !ok||sig.TypeParams().Len()!=1||decl==nil||decl.Body==nil{t.Fatal("actual checked outer generic declaration")}
    var origin *types.Named
    var lit *ast.CompositeLit
    var xObj,savedObj *types.Var
    var mutation *ast.IndexExpr
    info:=pkg.Info
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.TypeSpec:
            obj,ok:=info.Defs[x.Name].(*types.TypeName)
            if !ok||obj==nil||x.TypeParams==nil{t.Fatal("actual original local nominal declaration")}
            origin,_=obj.Type().(*types.Named)
            if origin==nil||origin.Obj()!=obj||origin.Origin()!=origin||origin.TypeParams().Len()!=1||
                q.templateLocalOwners[obj]!=decl{t.Fatal("actual original lexical local record binder")}
        case *ast.AssignStmt:
            if len(x.Lhs)!=1||len(x.Rhs)!=1{return true}
            if x.Tok==token.DEFINE{
                ident,ok:=x.Lhs[0].(*ast.Ident);if !ok{return true}
                switch rhs:=x.Rhs[0].(type){
                case *ast.CompositeLit:
                    lit=rhs;xObj,_=info.Defs[ident].(*types.Var)
                case *ast.Ident:
                    if xObj==nil||info.Uses[rhs]!=xObj{t.Fatal("actual source record value copy")}
                    savedObj,_=info.Defs[ident].(*types.Var)
                }
            }
            if x.Tok==token.ASSIGN{
                idx,ok:=x.Lhs[0].(*ast.IndexExpr)
                if ok{mutation=idx
                    value:=info.Types[x.Rhs[0]].Value
                    if value==nil||value.Kind()!=constant.Int||value.ExactString()!="9"{t.Fatal("actual indexed field assignment value")}
                }
            }
        }
        return true
    })
    if origin==nil||lit==nil||xObj==nil||savedObj==nil||xObj==savedObj||mutation==nil{
        t.Fatal("actual nominal composite, independent source copy and indexed mutation")
    }
    record,ok:=origin.Underlying().(*types.Struct)
    if !ok||record.NumFields()!=2{t.Fatal("actual original record fields")}
    for j,want:=range []types.Type{sig.TypeParams().At(0),origin.TypeParams().At(0)}{
        array,ok:=record.Field(j).Type().(*types.Array)
        if !ok||array.Len()!=int64(j+2)||array.Elem()!=want{t.Fatal("actual independent fixed array and lexical parameter",j)}
    }
    sourceNamed,ok:=info.TypeOf(lit).(*types.Named)
    if !ok||sourceNamed.Origin()!=origin||sourceNamed.TypeArgs().Len()!=1||
        !types.Identical(sourceNamed.TypeArgs().At(0),types.Typ[types.Int])||
        !types.Identical(xObj.Type(),sourceNamed)||!types.Identical(savedObj.Type(),sourceNamed){
        t.Fatal("actual source nominal inner tuple and independent copy type")
    }
    selectedRecord,ok:=sourceNamed.Underlying().(*types.Struct)
    if !ok||selectedRecord.NumFields()!=2{t.Fatal("actual checked selected source record shape")}
    sel,ok:=mutation.X.(*ast.SelectorExpr)
    if !ok{t.Fatal("actual source indexed record field")}
    selected:=info.Selections[sel]
    ident,ok:=sel.X.(*ast.Ident)
    bound:=info.Types[mutation.Index].Value
    if !ok||info.Uses[ident]!=xObj||selected==nil||selected.Kind()!=types.FieldVal||
        len(selected.Index())!=1||selected.Index()[0]!=1||bound==nil||bound.Kind()!=constant.Int||bound.ExactString()!="1"{
        t.Fatal("actual selected source field ordinal, record object and checked index")
    }
    seen:=map[types.BasicKind]bool{}
    for _,inst:=range q.Instances(){
        if inst==nil||inst.Origin!=outer{continue}
        if len(inst.Args)!=1||inst.Decl!=decl{t.Fatal("actual concrete outer invocation")}
        actual,ok:=inst.Args[0].(*types.Basic)
        if !ok||seen[actual.Kind()]||(actual.Kind()!=types.Int&&actual.Kind()!=types.Uint16){t.Fatal("actual distinct scalar outer type")}
        seen[actual.Kind()]=true
        for j,want:=range []types.Type{actual,types.Typ[types.Int]}{
            converted,e:=q.ActualType(inst.ID,selectedRecord.Field(j).Type())
            array,ok:=converted.(*types.Array)
            if e!=nil||!ok||array.Len()!=int64(j+2)||!types.Identical(array.Elem(),want){
                t.Fatal("actual fixed-array lexical substitution before nominal materialization",j,e)
            }
        }
        if _,e=q.ActualType(inst.ID,sourceNamed);e==nil||!strings.Contains(e.Error(),"unproved concrete local generic record storage"){
            t.Fatal("actual measured local nominal array-storage refusal at substitution",e)
        }
    }
    if len(seen)!=2{t.Fatal("actual int and uint16 outer instances checked")}
    if e=lowerTypedIRInstances(p,b);e==nil||!strings.Contains(e.Error(),"unproved concrete local generic record storage")||
        len(p.Compiler.files["src/go/main.rs"])!=0{
        t.Fatal("actual ordinary lower boundary before generated source",e)
    }
}
