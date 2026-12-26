package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

const typedIRAtomicPointerRecursiveRecordSourceRefusal = "stock Pointer recursive record has unproved source/IR use"

// Scoped ordinary scalar siblings. Neither an additional owner nor
// aggregate/opaque field is inferred from a type name. Initial support
// is the checked predeclared int/bool field shapes, whose ordinary
// carrier and direct field operations are already emitted.
func typedIRAtomicPointerSiblingType(t types.Type)bool{
    return types.Identical(t,types.Typ[types.Int])||types.Identical(t,types.Typ[types.Bool])
}
type typedIRAtomicPointerFieldInitializer struct {
    ordinal int
    field *types.Var
    expr ast.Expr
    scalar constant.Value
}
type typedIRAtomicPointerFieldSibling struct {
    selector *ast.SelectorExpr
    ordinal int
    field *types.Var
    write *ast.AssignStmt
    scalar constant.Value
}

// Only actual checked ordinary literals are admitted in the narrow
// fresh keyed record/sibling write source. An implicit contextual
// constant conversion, when present, is independently checked in IR.
func typedIRAtomicPointerSiblingConstant(info *types.Info,expr ast.Expr,field *types.Var)(constant.Value,bool){
    if info==nil||expr==nil||field==nil||!typedIRAtomicPointerSiblingType(field.Type()){return nil,false}
    tv,ok:=info.Types[expr]
    if !ok||tv.Type==nil||tv.Value==nil||!types.AssignableTo(tv.Type,field.Type()){return nil,false}
    switch x:=expr.(type){
    case *ast.BasicLit:
        if x.Kind!=token.INT||!types.Identical(field.Type(),types.Typ[types.Int])||tv.Value.Kind()!=constant.Int{return nil,false}
    case *ast.Ident:
        if info.Uses[x]!=types.Universe.Lookup("true")&&info.Uses[x]!=types.Universe.Lookup("false"){return nil,false}
        if !types.Identical(field.Type(),types.Typ[types.Bool])||tv.Value.Kind()!=constant.Bool{return nil,false}
    default:return nil,false
    }
    return tv.Value,true
}

// This is an unsupported source-shape diagnostic for the actual
// original checked local recursive nominal record declaration. It is
// deliberately not a blanket way to locate arbitrary compiler errors.
func(q *typedIRAtomicUint64Provider) pointerRecursiveRecordShapeReject(o *typedIRAtomicPointerOwner)error{
    fallback:=fmt.Errorf("stock Pointer pointee is outside ordinary concrete safe types")
    if q==nil||q.program==nil||o==nil{return fallback}
    named,ok:=o.elem.(*types.Named)
    if !ok||named==nil||named.Origin()!=named||named.Obj()==nil||named.Obj().Pkg()==nil||
        named.Obj().Pkg()==q.stock||typedIRParamLen(named.TypeParams())!=0{return fallback}
    record,ok:=named.Underlying().(*types.Struct)
    if !ok{return fallback}
    // It must be this exact selected self-recursive owner-slice
    // candidate. Other unproved pointee shapes keep the old
    // unlocated preflight refusal, not a fabricated source rejection.
    candidate:=false
    for j:=0;j<record.NumFields();j++{if q.pointerOwnerSlice(record.Field(j).Type())==o{candidate=true}}
    if !candidate{return fallback}
    p:=q.program
    var checked ast.Node
    count:=0
    for _,pkg:=range p.Packages[1:]{
        src:=pkg.Source
        if src==nil||src.Type!=named.Obj().Pkg()||src.Info==nil{continue}
        for _,file:=range src.Files{
            ast.Inspect(file,func(n ast.Node)bool{
                spec,ok:=n.(*ast.TypeSpec)
                if ok&&spec.Name!=nil&&src.Info.Defs[spec.Name]==named.Obj()&&!spec.Assign.IsValid()&&
                    types.Identical(src.Info.TypeOf(spec.Type),named.Underlying()){
                    checked=spec;count++
                }
                return true
            })
        }
    }
    if count!=1||checked==nil{return fallback}
    span:=p.SpanNode(checked)
    if span.File==0||span.End<=span.Start{return fallback}
    return irUnsupported(span,typedIRAtomicPointerRecursiveRecordSourceRefusal)
}

// Exact actual source constant carrier for the ordinary scalar
// sibling initializer or write. Its contextual conversion (if any)
// is one adjacent, source-tied implicit constant assignment only.
// Return the first evaluated instruction index for source-order proof.
func(q *typedIRAtomicUint64Provider) pointerSiblingActualConstant(f *IRFunction,allSites map[IRValueID]typedIRAtomicPointerSliceSite,
    value IRValueID,expr ast.Expr,field *types.Var,expected constant.Value,info *types.Info)(int,bool){
    if q==nil||q.program==nil||f==nil||value==0||int(value)>=len(f.Values)||expr==nil||field==nil||
        expected==nil||info==nil||!typedIRAtomicPointerSiblingType(field.Type()){return 0,false}
    p:=q.program
    goType:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
        return p.Types[id].Go
    }
    v:=f.Values[value]
    if !types.Identical(goType(v.Type),field.Type())||v.Span!=p.SpanNode(expr){return 0,false}
    oneUse:=func(v IRValueID)bool{
        uses:=0
        for _,b:=range f.Blocks[1:]{
            for _,i:=range b.Instrs{
                for _,arg:=range i.Inputs{if arg==v{uses++}}
                if i.Callee==v{uses++}
                if len(i.SelectCases)!=0{return false}
            }
            for _,arg:=range b.Term.Inputs{if arg==v{uses++}}
        }
        for _,pl:=range f.Places[1:]{if pl.Base==v||pl.Index==v{return false}}
        return uses==1
    }
    site:=allSites[value]
    i:=site.instr
    if site.block!=f.Entry||i.Span!=p.SpanNode(expr)||len(i.Results)!=1||i.Results[0]!=value||
        i.Type!=v.Type||len(i.Places)!=0||i.Symbol!=0||i.Callee!=0||i.Instance!=0||!oneUse(value){return 0,false}
    matches:=func(i IRInstr)bool{
        return i.Op==IRConst&&i.Constant!=nil&&i.Constant.Kind()==expected.Kind()&&
            constant.Compare(i.Constant,token.EQL,expected)&&len(i.Inputs)==0&&len(i.Places)==0&&
            i.Span==p.SpanNode(expr)&&i.Symbol==0&&i.Callee==0&&i.Instance==0
    }
    if matches(i){return site.index,true}
    if i.Op!=IRConvert||len(i.Inputs)!=1{return 0,false}
    operand:=i.Inputs[0]
    if operand==0||int(operand)>=len(f.Values)||!oneUse(operand){return 0,false}
    prior:=allSites[operand]
    typ:=goType(f.Values[operand].Type)
    basic,ok:=typ.(*types.Basic)
    if !ok||basic.Info()&types.IsUntyped==0||!types.AssignableTo(typ,field.Type())||
        !types.Identical(info.TypeOf(expr),typ)||prior.block!=f.Entry||prior.index!=site.index-1||
        len(prior.instr.Results)!=1||prior.instr.Results[0]!=operand||!matches(prior.instr){return 0,false}
    return prior.index,true
}
