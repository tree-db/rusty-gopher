package compiler

import (
    "go/ast"
    "go/types"
)

// Bounded type-parameter keyed literal source proof.
// Both the ordinary lowerer and region source revalidation invoke it
// after normal concrete-origin matching fails and the original checked
// literal (after pointer normalization) has a TypeParam.
// No runtime adapter or new aggregate emitter.
func typedIRConstraintCompositeFieldIndex(graph *typedIRInstanceGraph,instance IRInstanceID,parameter *types.TypeParam,key *ast.Ident,field *types.Var,actual *types.Struct)(int,bool){
    if graph==nil||instance==0||parameter==nil||key==nil||field==nil||!field.IsField()||field.Name()!=key.Name||actual==nil{return -1,false}
    instantiate:=func(t types.Type)types.Type{v,err:=graph.ActualType(instance,t);if err!=nil{return nil};return v}
    checked:=parameter.Constraint()
    iface,ok:=types.Unalias(checked).Underlying().(*types.Interface)
    if !ok{return -1,false}
    // Only one explicit structural type term, optionally inherited
    // through named/embedded interfaces with method constraints.
    // This uses public go/types identity and actual instantiation;
    // it is not a wholesale reimplementation of private commonUnder.
    var template *types.Struct
    active:=map[types.Type]bool{}
    visited:=map[types.Type]bool{}
    budget:=128
    var visit func(types.Type,int)bool
    visit=func(input types.Type,depth int)bool{
        if input==nil||depth>16||budget<=0{return false}
        budget--
        t:=types.Unalias(input)
        if active[t]{return false}
        if visited[t]{return true}
        active[t]=true
        defer delete(active,t)
        if embedded,ok:=t.Underlying().(*types.Interface);ok{
            for j:=0;j<embedded.NumEmbeddeds();j++{
                if !visit(embedded.EmbeddedType(j),depth+1){return false}
            }
            visited[t]=true
            return true
        }
        if union,ok:=t.(*types.Union);ok{
            if union.Len()!=1||!union.Term(0).Tilde(){return false}
            record,ok:=types.Unalias(union.Term(0).Type()).Underlying().(*types.Struct)
            if !ok||template!=nil{return false}
            template=record
            visited[t]=true
            return true
        }
        return false
    }
    if !visit(iface,0)||template==nil||template.NumFields()!=actual.NumFields(){return -1,false}
    concrete:=instantiate(parameter)
    if concrete==nil{return -1,false}
    concreteStruct,ok:=types.Unalias(concrete).Underlying().(*types.Struct)
    if !ok||!types.Identical(concreteStruct,actual){return -1,false}
    instantiatedConstraint:=instantiate(checked)
    if instantiatedConstraint==nil{return -1,false}
    concreteConstraint,ok:=types.Unalias(instantiatedConstraint).Underlying().(*types.Interface)
    if !ok||!types.Satisfies(concrete,concreteConstraint.Complete()){return -1,false}
    instantiatedTemplate:=instantiate(template)
    if instantiatedTemplate==nil||!types.Identical(instantiatedTemplate,actual){return -1,false}
    index:=-1
    for j:=0;j<template.NumFields();j++{
        source:=template.Field(j)
        if source!=field&&source.Origin()!=field.Origin(){continue}
        selected:=actual.Field(j)
        actualFieldType:=instantiate(source.Type())
        if index>=0||actualFieldType==nil||types.Id(source.Pkg(),source.Name())!=types.Id(selected.Pkg(),selected.Name())||
            source.Embedded()!=selected.Embedded()||template.Tag(j)!=actual.Tag(j)||
            !types.Identical(actualFieldType,selected.Type()){return -1,false}
        index=j
    }
    return index,index>=0
}
