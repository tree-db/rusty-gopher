package compiler

import (
    "go/types"
    "reflect"
    "strings"
    "testing"
)

// Go's checked selection signature can be reconstructed on each call
// to Selection.Type(). Distinct actual pointer allocation for those
// unnamed types is not a different observer census. Match each actual
// type occurrence by semantic identity and concrete type kind, retaining
// exact checked object identity for nominal/alias types.
func typedIRImportOnlySameVisitedTypes(a,b map[types.Type]bool)bool{
    if len(a)!=len(b){return false}
    pending:=make([]types.Type,0,len(b))
    for t,seen:=range b{if !seen{return false};pending=append(pending,t)}
    qualifier:=func(pkg *types.Package)string{return pkg.Path()}
    for t,seen:=range a{
        if !seen{return false}
        found:=-1
        for j,u:=range pending{
            if reflect.TypeOf(t)!=reflect.TypeOf(u)||!types.Identical(t,u)||
                types.TypeString(t,qualifier)!=types.TypeString(u,qualifier){continue}
            switch x:=t.(type){
            case *types.Named:if x.Obj()!=u.(*types.Named).Obj(){continue}
            case *types.Alias:if x.Obj()!=u.(*types.Alias).Obj(){continue}
            case *types.TypeParam:if x.Obj()!=u.(*types.TypeParam).Obj(){continue}
            }
            found=j;break
        }
        if found<0{return false}
        pending[found]=pending[len(pending)-1]
        pending=pending[:len(pending)-1]
    }
    return len(pending)==0
}

// A checked ordinary command with real source, reached callables, lowered
// IR, and a completed interface planner. Compare every observed per-owner
// count and error against independent full-prelude scans. No capsule or
// provider authority is manufactured by this neutral fixture.
func TestTypedIRImportOnlySharedPreludeMatchesIndependentScans(t *testing.T){
    p,b,q,_:=typedIRManualCapsuleLocalOwnedNeutralProgram(t,"println(0)")
    prelude,err:=prepareTypedIRImportOnlyScanPrelude(p,b,q,nil,"")
    if err!=nil{t.Fatal(err)}
    deps:=[]*types.Package{types.NewPackage("example.com/unused-one","one"),
        types.NewPackage("example.com/unused-two","two")}
    run:=func(c *typedIRImportOnlyScan,prepared bool)error{
        if prepared{
            if err:=c.sourceAndGraphPrepared();err!=nil{return err}
        }else{
            if err:=c.sourceAndGraph();err!=nil{return err}
        }
        if err:=c.ir();err!=nil{return err}
        return c.dynamic()
    }
    for _,dep:=range deps{
        fresh:=&typedIRImportOnlyScan{p:p,b:b,q:q,dep:dep,seen:map[types.Type]bool{}}
        if err:=run(fresh,false);err!=nil{t.Fatal(err)}
        shared,err:=prelude.forDependency(dep,nil);if err!=nil{t.Fatal(err)}
        if err=run(shared,true);err!=nil{t.Fatal(err)}
        if shared.counts!=fresh.counts||shared.counts.sourceRegions==0||
            shared.counts.instructions==0||shared.counts.functions==0||
            shared.inactiveTypeMetadataSHA!=fresh.inactiveTypeMetadataSHA||
            !typedIRImportOnlySameVisitedTypes(shared.seen,fresh.seen){
            t.Fatalf("shared and independent actual observer censuses differ: %+v %+v, visited %d/%d",shared.counts,fresh.counts,len(shared.seen),len(fresh.seen))
        }
    }
    if prelude.common.seen!=nil||prelude.common.counts!=(typedIRImportOnlyCounts{}){
        t.Fatal("actual owner scan contaminated the common source prelude")
    }
}

// A permitted member in one owner never becomes permission in another
// scan; same-path different checker identity is refused independently.
func TestTypedIRImportOnlySharedPreludeIsolatesPolicyAndVisitedTypes(t *testing.T){
    p,b,q,_:=typedIRManualCapsuleLocalOwnedNeutralProgram(t,"println(0)")
    prelude,err:=prepareTypedIRImportOnlyScanPrelude(p,b,q,nil,"")
    if err!=nil{t.Fatal(err)}
    a:=types.NewPackage("example.com/owner-a","a")
    other:=types.NewPackage("example.com/owner-b","b")
    v:=types.NewVar(0,a,"Member",types.NewSlice(types.Typ[types.Uint8]))
    hits:=0
    allow,err:=prelude.forDependency(a,func(o types.Object)error{
        if o!=v{t.Fatalf("different actual target object: %v",o)}
        hits++
        return nil
    });if err!=nil{t.Fatal(err)}
    deny,err:=prelude.forDependency(a,nil);if err!=nil{t.Fatal(err)}
    unrelated,err:=prelude.forDependency(other,nil);if err!=nil{t.Fatal(err)}
    if err=allow.object(v);err!=nil||hits!=1||len(allow.seen)==0{
        t.Fatalf("selected owner member missing or failed: %d %v",hits,err)
    }
    if len(deny.seen)!=0||len(unrelated.seen)!=0||deny.counts!=(typedIRImportOnlyCounts{})||
        unrelated.counts!=(typedIRImportOnlyCounts{}){
        t.Fatal("shared prelude leaked target type/observer state")
    }
    if err=deny.object(v);err==nil||!strings.Contains(err.Error(),"actual retained observer of explicit import-only package"){
        t.Fatalf("empty member policy was silently granted after another scan: %v",err)
    }
    if err=unrelated.object(v);err!=nil{t.Fatal(err)}
    forged:=types.NewPackage(a.Path(),"a")
    if err=allow.packageUse(forged);err==nil||!strings.Contains(err.Error(),"different retained object identity"){
        t.Fatalf("same-path different actual checker package was admitted: %v",err)
    }
    if prelude.common.seen!=nil||prelude.common.counts!=(typedIRImportOnlyCounts{}){
        t.Fatal("shared source prelude acquired target observer state")
    }
}
