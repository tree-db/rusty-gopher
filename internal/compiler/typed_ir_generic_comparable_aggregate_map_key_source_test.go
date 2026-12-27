package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Fresh ordinary source-only eligibility of concrete instantiations
// of a generic nominal comparable aggregate key. This does not run
// Go or emitted Rust and does not assert runtime map behavior.
func TestTypedIRGenericComparableAggregateMapKeySource(t *testing.T){
    root:=t.TempDir()
    source:=`package main
type Key[T comparable] struct { words [2]T; shard int }
func sample[T comparable](a,b T) (int,bool,bool,int) {
    m:=make(map[Key[T]]int)
    k:=Key[T]{words:[2]T{a,b},shard:4}
    saved:=k
    m[k]=11
    k.words[0]=b
    alias:=m
    alias[saved]=17
    v,ok:=m[saved]
    _,changed:=m[k]
    delete(alias,saved)
    return v,ok,changed,len(m)
}
func main(){
    vi,oi,ci,ni:=sample(2,9)
    println(vi,oi,ci,ni)
    vs,os,cs,ns:=sample("a","z")
    println(vs,os,cs,ns)
}
`
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/genericaggregatekey\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,b,q,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
    if e!=nil||p==nil||b==nil||q==nil{t.Fatal("actual ordinary checked generic aggregate key preparation",e)}
    pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if pkg==nil||pkg.Type==nil||pkg.Info==nil{t.Fatal("actual ordinary source owner")}
    keyObject,ok:=pkg.Type.Scope().Lookup("Key").(*types.TypeName)
    if !ok{t.Fatal("actual nominal generic key declaration")}
    keyOrigin,ok:=keyObject.Type().(*types.Named)
    if !ok||keyOrigin.Origin()!=keyOrigin||keyOrigin.TypeParams().Len()!=1||
        !types.Identical(keyOrigin.TypeParams().At(0).Constraint(),types.Universe.Lookup("comparable").Type()){
        t.Fatal("actual exact comparable generic nominal key origin")
    }
    sample:=typedIRNamedFunction(t,pkg,"sample")
    decl:=b.Graph.decls[sample].decl
    if decl==nil||decl.Body==nil||len(decl.Body.List)!=11||len(decl.Type.Params.List)!=1||
        len(decl.Type.Params.List[0].Names)!=2{t.Fatal("actual selected original sample source")}
    stmts:=decl.Body.List
    assignment:=func(i int)*ast.AssignStmt{
        a,ok:=stmts[i].(*ast.AssignStmt);if !ok{t.Fatal("actual checked assignment",i)};return a
    }
    object:=func(i int)*types.Var{
        a:=assignment(i);if len(a.Lhs)!=1||a.Tok!=token.DEFINE{t.Fatal("actual checked local declaration",i)}
        id,ok:=a.Lhs[0].(*ast.Ident);if !ok{t.Fatal("actual checked local identifier",i)}
        v,ok:=pkg.Info.Defs[id].(*types.Var);if !ok{t.Fatal("actual checked local object",i)};return v
    }
    mObj,kObj,savedObj,aliasObj:=object(0),object(1),object(2),object(5)
    bObj,ok:=pkg.Info.Defs[decl.Type.Params.List[0].Names[1]].(*types.Var)
    if !ok||mObj==aliasObj||kObj==savedObj{t.Fatal("actual distinct source objects")}
    mutation,ok:=assignment(4).Lhs[0].(*ast.IndexExpr)
    if !ok{t.Fatal("actual selected key mutation")}
    field,ok:=mutation.X.(*ast.SelectorExpr)
    if !ok{t.Fatal("actual checked key field")}
    selection:=pkg.Info.Selections[field]
    fieldBase,ok:=field.X.(*ast.Ident)
    if !ok||pkg.Info.Uses[fieldBase]!=kObj||selection==nil||selection.Kind()!=types.FieldVal||
        len(selection.Index())!=1||selection.Index()[0]!=0||selection.Indirect(){
        t.Fatal("actual direct key array-field selection")
    }
    delStmt,ok:=stmts[9].(*ast.ExprStmt)
    if !ok{t.Fatal("actual delete statement")}
    del,ok:=delStmt.X.(*ast.CallExpr)
    if !ok||len(del.Args)!=2{t.Fatal("actual canonical delete call")}
    delName,ok:=del.Fun.(*ast.Ident)
    if !ok||pkg.Info.Uses[delName]!=types.Universe.Lookup("delete"){t.Fatal("actual checked canonical delete builtin")}

    type physical struct{fn *IRFunction; keyID,recordID IRTypeID; lines []string}
    selected:=map[IRInstanceID]physical{}
    seen:=map[types.BasicKind]IRTypeID{}
    for _,f:=range p.Functions{
        if f==nil||f.Decl!=decl{continue}
        instance:=b.Graph.Instance(f.Instance)
        if instance==nil||instance.Origin!=sample||instance.Decl!=decl||b.functions[f.Instance]!=f.Symbol||
            len(instance.Args)!=1||len(f.Params)!=2{t.Fatal("actual selected concrete generic sample frame")}
        concrete,ok:=instance.Args[0].(*types.Basic)
        if !ok||(concrete.Kind()!=types.Int&&concrete.Kind()!=types.String)||seen[concrete.Kind()]!=0{
            t.Fatal("actual independently selected int/string specialization")
        }
        slot:=func(obj *types.Var)IRSymbolID{
            var found IRSymbolID
            for _,id:=range f.Locals{if p.Symbols[id].Object==obj{
                if found!=0{t.Fatal("duplicate actual source local slot",obj.Name())};found=id
            }}
            if found==0{t.Fatal("missing actual source local slot",obj.Name())};return found
        }
        m,k,saved,alias:=slot(mObj),slot(kObj),slot(savedObj),slot(aliasObj)
        if p.Symbols[f.Params[1]].Object!=bObj{t.Fatal("actual sampled generic rhs formal")}
        keyID:=p.Symbols[k].Type
        row:=p.Types[keyID]
        key,ok:=row.Go.(*types.Named)
        if !ok||row.Kind!=IRTypeNamed||row.Underlying==0||key.Origin()!=keyOrigin||
            key.TypeArgs().Len()!=1||!types.Identical(key.TypeArgs().At(0),concrete)||
            !types.Comparable(key)||p.Symbols[saved].Type!=keyID{
            t.Fatal("actual concrete comparable nominal key identity")
        }
        record:=p.Types[row.Underlying]
        if record.Kind!=IRTypeStruct||len(record.Fields)!=2||record.Fields[0].Name!="words"||
            record.Fields[1].Name!="shard"{
            t.Fatal("actual ordered concrete key field roster")
        }
        array:=p.Types[record.Fields[0].Type]
        if array.Kind!=IRTypeArray||array.Len!=2||!types.Identical(p.Types[array.Elem].Go,concrete)||
            !types.Identical(p.Types[record.Fields[1].Type].Go,types.Typ[types.Int]){
            t.Fatal("actual concrete array/scalar key field types")
        }
        mapID:=p.Symbols[m].Type
        mrow:=p.Types[mapID]
        if mrow.Kind!=IRTypeMap||mrow.Key!=keyID||p.Symbols[alias].Type!=mapID||
            !types.Identical(p.Types[mrow.Elem].Go,types.Typ[types.Int]){
            t.Fatal("actual map keyed by exact concrete nominal row")
        }
        seen[concrete.Kind()]=keyID
        type placed struct{op IRInstr; at int}
        op:=func(kind IROp,n ast.Node)placed{
            var found placed
            count:=0
            for _,bb:=range f.Blocks[1:]{for at,i:=range bb.Instrs{
                if i.Op==kind&&i.Span==p.SpanNode(n){
                    if bb.ID!=f.Entry{t.Fatal("unexpected non-entry control flow")}
                    found=placed{i,at};count++
                }
            }}
            if count!=1{t.Fatalf("actual unique operation %v count %d",kind,count)}
            return found
        }
        localPlace:=func(id IRPlaceID,s IRSymbolID)bool{
            if id==0||int(id)>=len(f.Places){return false}
            pl:=f.Places[id]
            return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==s&&pl.Parent==0&&pl.Base==0&&pl.Index==0
        }
        load:=func(n ast.Expr,s IRSymbolID)placed{
            id,ok:=n.(*ast.Ident);if !ok||pkg.Info.Uses[id]!=p.Symbols[s].Object{t.Fatal("actual source load object")}
            l:=op(IRLoad,n)
            if len(l.op.Places)!=1||!localPlace(l.op.Places[0],s)||len(l.op.Results)!=1{
                t.Fatal("actual sampled source local load")
            }
            return l
        }
        copySlot:=func(i int,from,to IRSymbolID)placed{
            a:=assignment(i);l:=load(a.Rhs[0],from);st:=op(IRStore,a)
            if len(st.op.Places)!=1||!localPlace(st.op.Places[0],to)||len(st.op.Inputs)!=1||
                st.op.Inputs[0]!=l.op.Results[0]||st.at<=l.at{
                t.Fatal("actual copied local source value/header")
            }
            return st
        }
        savedCopy:=copySlot(2,k,saved)
        aliasCopy:=copySlot(5,m,alias)
        mutate:=op(IRStore,assignment(4))
        rhs:=load(assignment(4).Rhs[0],f.Params[1])
        if len(mutate.op.Places)!=1||len(mutate.op.Inputs)!=1||mutate.op.Inputs[0]!=rhs.op.Results[0]||mutate.at<=rhs.at{
            t.Fatal("actual sampled key mutation store")
        }
        ix:=f.Places[mutate.op.Places[0]]
        if ix.Kind!=IRPlaceIndex||ix.Parent==0||ix.Base!=0||ix.Index==0{t.Fatal("actual key array index place")}
        fp:=f.Places[ix.Parent]
        if fp.Kind!=IRPlaceField||fp.Parent==0||fp.Base!=0||len(fp.Field)!=1||fp.Field[0]!=0||
            !localPlace(fp.Parent,k)||fp.Type!=record.Fields[0].Type||ix.Type!=array.Elem{
            t.Fatal("actual mutation of original key only, not saved key or map pseudo-place")
        }

        keyRust:=fmt.Sprintf("crate::go_memory_types::Record_%d",record.ID)
        words:="f_0_"+name("words")
        shard:="f_1_"+name("shard")
        // Independent literal equality oracle for the exact checked
        // field/array roster, not the production instruction renderer.
        eq:=fmt.Sprintf("((&(a).%s).0.iter().zip((&(b).%s).0.iter()).all(|(a, b)| (a == b)) && (&(a).%s == &(b).%s))",words,words,shard,shard)
        ops:=fmt.Sprintf("crate::go_map::KeyOps::new(|_: &%s| {}, |a: &%s, b: &%s| %s)",keyRust,keyRust,keyRust,eq)
        lines:=[]string{}
        mapOperand:=func(n ast.Expr,owner,keySlot IRSymbolID,actual placed)(IRPlace,placed,placed){
            ix,ok:=n.(*ast.IndexExpr);if !ok{t.Fatal("actual source map element")}
            base:=load(ix.X,owner);keyLoad:=load(ix.Index,keySlot)
            if len(actual.op.Places)!=1{t.Fatal("actual map pseudo-place operand")}
            pl:=f.Places[actual.op.Places[0]]
            if pl.Kind!=IRPlaceIndex||pl.Parent!=0||pl.Base!=base.op.Results[0]||pl.Index!=keyLoad.op.Results[0]||
                f.Values[pl.Base].Type!=mapID||f.Values[pl.Index].Type!=keyID||pl.Type!=mrow.Elem||
                !(base.at<keyLoad.at&&keyLoad.at<actual.at){
                t.Fatal("actual sampled map/key pseudo-place dataflow")
            }
            return pl,base,keyLoad
        }
        put:=func(i int,owner,keySlot IRSymbolID)placed{
            a:=assignment(i);st:=op(IRStore,a);pl,_,_:=mapOperand(a.Lhs[0],owner,keySlot,st)
            if len(st.op.Inputs)!=1||len(st.op.Results)!=0{t.Fatal("actual map value write")}
            lines=append(lines,fmt.Sprintf("(t_%d).put((t_%d).clone(), (t_%d).clone(), &(%s));",pl.Base,pl.Index,st.op.Inputs[0],ops))
            return st
        }
        first:=put(3,m,k);second:=put(6,alias,saved)
        lookup:=func(i int,keySlot IRSymbolID)placed{
            a:=assignment(i);actual:=op(IRMapLookup,a.Rhs[0]);pl,_,_:=mapOperand(a.Rhs[0],m,keySlot,actual)
            if len(actual.op.Results)!=2||f.Values[actual.op.Results[0]].Type!=mrow.Elem||
                !types.Identical(p.Types[f.Values[actual.op.Results[1]].Type].Go,types.Typ[types.Bool]){
                t.Fatal("actual exact map comma-ok result types")
            }
            lines=append(lines,fmt.Sprintf("(t_%d).lookup(&(t_%d), &(%s))",pl.Base,pl.Index,ops))
            return actual
        }
        old:=lookup(7,saved);changed:=lookup(8,k)
        remove:=op(IRDelete,del)
        dm:=load(del.Args[0],alias);dk:=load(del.Args[1],saved)
        if len(remove.op.Inputs)!=2||remove.op.Inputs[0]!=dm.op.Results[0]||remove.op.Inputs[1]!=dk.op.Results[0]||
            remove.op.Symbol==0||p.Symbols[remove.op.Symbol].Object!=types.Universe.Lookup("delete")||
            !(dm.at<dk.at&&dk.at<remove.at){
            t.Fatal("actual sampled alias/saved key delete")
        }
        lines=append(lines,fmt.Sprintf("(t_%d).delete(&(t_%d), &(%s));",remove.op.Inputs[0],remove.op.Inputs[1],ops))
        if !(savedCopy.at<first.at&&first.at<mutate.at&&mutate.at<aliasCopy.at&&aliasCopy.at<second.at&&
            second.at<old.at&&old.at<changed.at&&changed.at<remove.at){
            t.Fatal("actual ordered original copy/key mutation/header alias/map operations")
        }
        selected[f.Instance]=physical{f,keyID,record.ID,lines}
    }
    if len(selected)!=2||seen[types.Int]==0||seen[types.String]==0||seen[types.Int]==seen[types.String]{
        t.Fatal("actual exact two distinct concrete key instances")
    }
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary generic comparable aggregate key source eligibility",e)}
    rust:=string(p.Compiler.files["src/go/main.rs"])
    for id,plan:=range selected{
        renderer:=irRustEmitter{p:p,interfaces:q,fn:plan.fn}
        marker:="pub fn "+renderer.unqualified(plan.fn.Symbol)+"("
        if strings.Count(rust,marker)!=1{t.Fatal("actual unique physical concrete instance",id,marker)}
        body:=rust[strings.Index(rust,marker):]
        if next:=strings.Index(body[len(marker):],"\npub fn ");next>=0{body=body[:len(marker)+next]}
        if strings.Count(body,"crate::go_map::KeyOps::new(")!=5||strings.Count(body,".put(")!=2||
            strings.Count(body,".lookup(")!=2||strings.Count(body,".delete(")!=1{
            t.Fatal("actual per-instance aggregate key comparison/map operation census",id)
        }
        consumed:=0
        for _,line:=range plan.lines{
            if strings.Count(body,line)!=1{t.Fatal("actual independent physical map operands/comparator",id,line)}
            ix:=strings.Index(body[consumed:],line)
            if ix<0{t.Fatal("actual independently expected physical map operation order",id,line)}
            consumed+=ix+len(line)
        }
    }
}
