package compiler

// A source-only shape witness for bounded array/record value initializers.
// The checked AST and Go constants establish the literal form only. No
// inference of runtime no-observer, startup omission, provider ownership,
// external effect equivalence, or authority to emit is made here.
import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRArchivedConstantAggregateFact struct {
    ValueType string `json:"checked_value_type"`
    Arrays int `json:"array_literals"`
    Records int `json:"record_literals"`
    ConstantLeaves int `json:"checked_constant_leaves"`
    ExplicitElements int `json:"explicit_elements"`
    ZeroElements int `json:"implicit_zero_elements"`
    Status string `json:"status"`
}

const typedIRArchivedConstantAggregateElementLimit = 16384

// The constant result alone is not enough: len/unsafe.Sizeof calls can have
// syntactically richer operands. This deliberately accepts only checked
// constants composed of literal, constant references, and ordinary unary/
// binary constant operators. No call, variable value reference, closure,
// address, composite, unsafe operation or conversion syntax is accepted in
// scalar leaves. Constant type and exact value are taken from Go's checker.
func typedIRArchivedCheckedLiteralConstant(info *types.Info,e ast.Expr) bool {
    if info==nil||e==nil{return false}
    tv,ok:=info.Types[e]
    if !ok||tv.Type==nil||tv.Value==nil||tv.Value.Kind()==constant.Unknown{return false}
    switch x:=e.(type){
    case *ast.BasicLit:
        return true
    case *ast.Ident:
        _,ok:=info.Uses[x].(*types.Const);return ok
    case *ast.SelectorExpr:
        name,ok:=x.X.(*ast.Ident);if !ok{return false}
        pkg,ok:=info.Uses[name].(*types.PkgName);if !ok||pkg.Imported()==nil{return false}
        c,ok:=info.Uses[x.Sel].(*types.Const)
        return ok&&c.Pkg()==pkg.Imported()&&pkg.Imported().Scope().Lookup(c.Name())==c
    case *ast.ParenExpr:
        return typedIRArchivedCheckedLiteralConstant(info,x.X)
    case *ast.UnaryExpr:
        switch x.Op{case token.ADD,token.SUB,token.XOR,token.NOT:return typedIRArchivedCheckedLiteralConstant(info,x.X)}
    case *ast.BinaryExpr:
        // Go's checked constant Value is the arithmetic/typing proof.
        return typedIRArchivedCheckedLiteralConstant(info,x.X)&&typedIRArchivedCheckedLiteralConstant(info,x.Y)
    }
    return false
}

func typedIRArchivedCheckedConstantAggregate(info *types.Info,e ast.Expr)(typedIRArchivedConstantAggregateFact,bool){
    var zero typedIRArchivedConstantAggregateFact
    if info==nil||e==nil{return zero,false}
    // Exact checked aggregate root; scalar values remain in the existing
    // checker-constant-root census.
    tv,ok:=info.Types[e]
    if !ok||tv.Type==nil{return zero,false}
    switch types.Unalias(tv.Type).Underlying().(type){case *types.Array,*types.Struct:default:return zero,false}
    out:=typedIRArchivedConstantAggregateFact{ValueType:types.TypeString(tv.Type,func(p *types.Package)string{return p.Path()}),
        Status:"checked_constant_array_record_source_shape_only_no_execution_or_omission_authority"}
    budget:=typedIRArchivedConstantAggregateElementLimit
    var visit func(ast.Expr)bool
    visit=func(expr ast.Expr)bool{
        if expr==nil||budget<=0{return false};budget--
        if p,ok:=expr.(*ast.ParenExpr);ok{return visit(p.X)}
        if typedIRArchivedCheckedLiteralConstant(info,expr){out.ConstantLeaves++;return true}
        lit,ok:=expr.(*ast.CompositeLit);if !ok{return false}
        checked,ok:=info.Types[lit];if !ok||checked.Type==nil{return false}
        switch shape:=types.Unalias(checked.Type).Underlying().(type){
        case *types.Array:
            if shape.Len()<0||shape.Len()>typedIRArchivedConstantAggregateElementLimit{return false}
            out.Arrays++
            seen:=map[int64]bool{};index:=int64(0)
            for _,elem:=range lit.Elts{
                value:=elem
                if kv,ok:=elem.(*ast.KeyValueExpr);ok{
                    if !typedIRArchivedCheckedLiteralConstant(info,kv.Key){return false}
                    key:=info.Types[kv.Key].Value;if key==nil||key.Kind()!=constant.Int{return false}
                    v,ok:=constant.Int64Val(key);if !ok{return false}
                    index=v;value=kv.Value
                }
                if index<0||index>=shape.Len()||seen[index]||!visit(value){return false}
                seen[index]=true;index++;out.ExplicitElements++
            }
            out.ZeroElements+=int(shape.Len())-len(seen)
        case *types.Struct:
            if shape.NumFields()>typedIRArchivedConstantAggregateElementLimit{return false}
            out.Records++
            if len(lit.Elts)>shape.NumFields(){return false}
            seen:=map[int]bool{};keyed:=false;unkeyed:=false
            for ordinal,elem:=range lit.Elts{
                ix:=ordinal;value:=elem
                if kv,ok:=elem.(*ast.KeyValueExpr);ok{
                    keyed=true;if unkeyed{return false}
                    ident,ok:=kv.Key.(*ast.Ident);if !ok{return false}
                    field,ok:=info.Uses[ident].(*types.Var);if !ok||field==nil||!field.IsField(){return false}
                    ix=-1
                    for i:=0;i<shape.NumFields();i++{if shape.Field(i)==field{ix=i;break}}
                    value=kv.Value
                }else{unkeyed=true;if keyed{return false}}
                if ix<0||ix>=shape.NumFields()||seen[ix]||!visit(value){return false}
                seen[ix]=true;out.ExplicitElements++
            }
            out.ZeroElements+=shape.NumFields()-len(seen)
        default:
            // Slice/map backing allocation, pointer/address, interface
            // and other value shapes require distinct checked proof.
            return false
        }
        if out.ExplicitElements+out.ZeroElements>typedIRArchivedConstantAggregateElementLimit{return false}
        return true
    }
    if !visit(e)||out.Arrays+out.Records==0{return zero,false}
    return out,true
}
