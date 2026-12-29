package compiler

import (
    "go/ast"
    "go/types"
)

// Bounded type-parameter keyed literal source proof.
// Invoke only from compositeFieldIndex after normal concrete-origin
// matching fails and the original checked literal type is a TypeParam.
// No runtime adapter or new aggregate emitter.
func(l *irASTLower) constraintCompositeFieldIndex(literal *ast.CompositeLit,key *ast.Ident,field *types.Var,actual *types.Struct)(int,bool){
    original:=l.p.Info.TypeOf(literal)
    if original==nil{return -1,false}
    parameter,ok:=types.Unalias(original).(*types.TypeParam)
    if !ok||field==nil||!field.IsField()||field.Name()!=key.Name{return -1,false}
    checked:=parameter.Constraint()
    iface,ok:=types.Unalias(checked).Underlying().(*types.Interface)
    if !ok{return -1,false}
    // Only one explicit structural type term, optionally inherited
    // through named/embedded interfaces with method constraints.
    // This uses public go/types identity and actual instantiation;
    // it is not a wholesale reimplementation of private commonUnder.
    var template *types.Struct
    active:=map[types.Type]bool{}
    budget:=128
    var visit func(types.Type,int)bool
    visit=func(input types.Type,depth int)bool{
        if input==nil||depth>16||budget<=0{return false}
        budget--
        t:=types.Unalias(input)
        if active[t]{return false}
        active[t]=true
        defer delete(active,t)
        if embedded,ok:=t.Underlying().(*types.Interface);ok{
            for j:=0;j<embedded.NumEmbeddeds();j++{
                if !visit(embedded.EmbeddedType(j),depth+1){return false}
            }
            return true
        }
        if union,ok:=t.(*types.Union);ok{
            if union.Len()!=1||!union.Term(0).Tilde(){return false}
            record,ok:=types.Unalias(union.Term(0).Type()).Underlying().(*types.Struct)
            if !ok||template!=nil{return false}
            template=record
            return true
        }
        return false
    }
    if !visit(iface,0)||template==nil||template.NumFields()!=actual.NumFields(){return -1,false}
    concrete:=l.actual(parameter,literal)
    if concrete==nil{return -1,false}
    concreteStruct,ok:=types.Unalias(concrete).Underlying().(*types.Struct)
    if !ok||!types.Identical(concreteStruct,actual){return -1,false}
    instantiatedConstraint:=l.actual(checked,literal)
    if instantiatedConstraint==nil{return -1,false}
    concreteConstraint,ok:=types.Unalias(instantiatedConstraint).Underlying().(*types.Interface)
    if !ok||!types.Satisfies(concrete,concreteConstraint.Complete()){return -1,false}
    instantiatedTemplate:=l.actual(template,key)
    if instantiatedTemplate==nil||!types.Identical(instantiatedTemplate,actual){return -1,false}
    index:=-1
    for j:=0;j<template.NumFields();j++{
        source:=template.Field(j)
        if source!=field&&source.Origin()!=field.Origin(){continue}
        selected:=actual.Field(j)
        if index>=0||types.Id(source.Pkg(),source.Name())!=types.Id(selected.Pkg(),selected.Name())||
            source.Embedded()!=selected.Embedded()||template.Tag(j)!=actual.Tag(j)||
            !types.Identical(l.actual(source.Type(),key),selected.Type()){return -1,false}
        index=j
    }
    return index,index>=0
}
