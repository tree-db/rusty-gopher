package compiler

// Canonical strings.Repeat selected source facts for the EXISTING
// ordinary strings operation owner. No second strings provider, stock
// import grant or startup effect waiver. The caller must join the same
// checked stock/source transaction, complete selected dependency effects,
// exact sampled arguments and an independently qualified runtime kernel.
import(
    "fmt"
    "go/ast"
    "go/types"
)

type typedIRStringRepeatSourceFacts struct{
    source *typedIRCheckedStockStartupSource
    canonical *types.Func
    pins []typedIRByteLexicalSourcePin
}

func typedIRStringRepeatSignature(fn *types.Func)bool{
    if fn==nil||fn.Name()!="Repeat"||fn.Pkg()==nil||fn.Origin()!=fn||
        fn.Parent()!=fn.Pkg().Scope()||fn.Pkg().Scope().Lookup("Repeat")!=fn{return false}
    sig,_:=fn.Type().(*types.Signature)
    return sig!=nil&&typedIRParamLen(sig.TypeParams())==0&&
        irStdSignature(sig,false,[]types.Type{types.Typ[types.String],types.Typ[types.Int]},[]types.Type{types.Typ[types.String]})
}

// Independently measured exact regions in the same pinned strings.go
// and builder.go bytes already owned by typedIRStringIndexPins.
// The actual selected source and all dependency files must still be
// authenticated by the existing stock owner and full effect projection.
func typedIRStringRepeatRegionPins()[]typedIRByteLexicalSourcePin{
    const stringsFile="ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"
    const builderFile="02370c56ffbd50bbe8e8ab02f8cc0a0ecf934f02981aeb9a85b025daffdb428b"
    return []typedIRByteLexicalSourcePin{
        {"strings","strings.go","Repeat",15986,18053,"ed26be5a9dc34d54cfba97fcbeb172f81865d56606645606fe859381197d0bf1",stringsFile},
        {"strings","strings.go","HasPrefix",13183,13265,"e20cb6bb420d980d0eb0380d7085ff154a39eeeb68c6bd4f5e08d29f0f5cbfa3",stringsFile},
        {"strings","builder.go","Builder.copyCheck",1062,1495,"3996ca61da2dce56eaebafe8790503707061f49fc90c0984e443f6a0a00353b9",builderFile},
        {"strings","builder.go","Builder.String",1539,1635,"e6dda1eceb1c89a0ecb9a25fe540298e9c8ae9c2b8e8f81528313b793070d5c0",builderFile},
        {"strings","builder.go","Builder.Len",1713,1762,"d79da173293fd1e9ef0d863ab0451ecbff52f9167d4fa3ab8145c960b7f9bd3b",builderFile},
        {"strings","builder.go","Builder.grow",2208,2330,"0595300b4c703508fe6c42ed3f732af370da44ed1217ff733dbd57551a7d07f2",builderFile},
        {"strings","builder.go","Builder.Grow",2531,2689,"9bdc234382a2ebfe6eacd42a524601f23ac82a6445108303f84a0e72f8c47178",builderFile},
        {"strings","builder.go","Builder.WriteString",3456,3576,"97c227cc469b89c164b766c908769608044cfdcdb04cf0e64ab0afc1d016324b",builderFile},
    }
}

func proveTypedIRStringRepeatSourceFacts(source *typedIRCheckedStockStartupSource)(*typedIRStringRepeatSourceFacts,error){
    fail:=func(reason string)(*typedIRStringRepeatSourceFacts,error){return nil,fmt.Errorf("unproved selected strings.Repeat source: %s",reason)}
    if source==nil||source.graph==nil||source.owner==nil||source.checked==nil||source.node==nil||
        source.node.owner!=source.owner||source.node.inventory==nil||source.owner.Path()!="strings"||source.checked.Path()!="strings"||
        source.graph.owners["strings"]!=source.owner||source.graph.nodes["strings"]!=source.node||source.info==nil{return fail("actual selected strings transaction")}
    canonical,_:=source.owner.Scope().Lookup("Repeat").(*types.Func)
    checked,_:=source.checked.Scope().Lookup("Repeat").(*types.Func)
    if !typedIRStringRepeatSignature(canonical)||!typedIRStringRepeatSignature(checked)||!types.Identical(canonical.Type(),checked.Type()){return fail("canonical Repeat ABI")}
    prefix,_:=source.checked.Scope().Lookup("HasPrefix").(*types.Func)
    if prefix==nil||prefix.Pkg()!=source.checked||prefix.Parent()!=source.checked.Scope()||prefix.Origin()!=prefix||
        !irStdSignature(prefix.Type().(*types.Signature),false,[]types.Type{types.Typ[types.String],types.Typ[types.String]},[]types.Type{types.Typ[types.Bool]}){
        return fail("canonical prefix delegate")
    }
    builderObj,_:=source.checked.Scope().Lookup("Builder").(*types.TypeName)
    if builderObj==nil||builderObj.IsAlias(){return fail("checked local Builder")}
    builder,_:=builderObj.Type().(*types.Named)
    if builder==nil||builder.Obj()!=builderObj{return fail("checked Builder identity")}
    st,_:=builder.Underlying().(*types.Struct);if st==nil||st.NumFields()!=2||
        st.Field(0).Name()!="addr"||st.Field(1).Name()!="buf"||
        !types.Identical(st.Field(0).Type(),types.NewPointer(builder))||
        !types.Identical(st.Field(1).Type(),types.NewSlice(types.Typ[types.Uint8])){return fail("actual local Builder fields")}
    methodSet:=types.NewMethodSet(types.NewPointer(builder))
    methods:=map[string]*types.Func{}
    for _,name:=range []string{"copyCheck","String","Len","grow","Grow","WriteString"}{
        sel:=methodSet.Lookup(source.checked,name)
        if sel==nil||len(sel.Index())!=1{return fail("actual Builder method")}
        method,_:=sel.Obj().(*types.Func)
        if method==nil||method.Pkg()!=source.checked||method.Origin()!=method{return fail("actual Builder method identity")}
        sig,_:=method.Type().(*types.Signature)
        if sig==nil||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),types.NewPointer(builder)){return fail("actual Builder receiver")}
        methods[name]=method
    }
    r:=&typedIRStringRepeatSourceFacts{source:source,canonical:canonical}
    repeat:=source.declaration(checked)
    for _,pin:=range typedIRStringRepeatRegionPins(){
        var d *ast.FuncDecl
        switch pin.name{
        case "Repeat":d=repeat
        case "HasPrefix":d=source.declaration(prefix)
        default:d=source.declaration(methods[pin.name[len("Builder."):]])
        }
        if d==nil||d.Body==nil{return fail("actual selected operation/body "+pin.name)}
        if err:=typedIRByteLexicalCheckRegion(source,d,pin);err!=nil{return nil,err}
        r.pins=append(r.pins,pin)
    }
    // Bind direct helpers to the exact checked imported identities;
    // no package initialization or stdlib body execution inferred.
    var bitsOwner,liteOwner *types.Package
    for _,dep:=range source.checked.Imports(){
        if dep.Path()=="math/bits"{bitsOwner=dep}
        if dep.Path()=="internal/stringslite"{liteOwner=dep}
    }
    if bitsOwner==nil||liteOwner==nil||source.graph.owners["math/bits"]!=bitsOwner||source.graph.owners["internal/stringslite"]!=liteOwner{return fail("actual imported helper owners")}
    mul,_:=bitsOwner.Scope().Lookup("Mul").(*types.Func)
    litePrefix,_:=liteOwner.Scope().Lookup("HasPrefix").(*types.Func)
    if mul==nil||litePrefix==nil||!irStdSignature(mul.Type().(*types.Signature),false,
        []types.Type{types.Typ[types.Uint],types.Typ[types.Uint]},[]types.Type{types.Typ[types.Uint],types.Typ[types.Uint]})||
        !typedIRByteLexicalForward(source,source.declaration(prefix),litePrefix){return fail("actual multiply/prefix delegation")}
    var localBuilder *types.Var
    calls:=map[*types.Func]int{}
    good:=true
    ast.Inspect(repeat.Body,func(n ast.Node)bool{
        if !good{return false}
        switch x:=n.(type){
        case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:good=false;return false
        case *ast.ValueSpec:
            for _,id:=range x.Names{
                v,_:=source.info.Defs[id].(*types.Var)
                if v!=nil&&types.Identical(v.Type(),builder){
                    if localBuilder!=nil||len(x.Values)!=0{good=false;return false}
                    localBuilder=v
                }
            }
        case *ast.CallExpr:
            if sel,ok:=ast.Unparen(x.Fun).(*ast.SelectorExpr);ok{
                if selection:=source.info.Selections[sel];selection!=nil{
                    chosen,_:=selection.Obj().(*types.Func)
                    if chosen==nil||chosen!=methods["Grow"]&&chosen!=methods["WriteString"]&&chosen!=methods["Len"]&&chosen!=methods["String"]||
                        localBuilder==nil||typedIRStockRootExprObject(sel.X,source.info)!=localBuilder{good=false;return false}
                    calls[chosen]++
                }else{
                    target,_:=source.info.Uses[sel.Sel].(*types.Func)
                    if target!=mul{good=false;return false}
                    calls[mul]++
                }
            }else if fn,_:=typedIRStockRootExprObject(x.Fun,source.info).(*types.Func);fn!=nil{
                if fn!=prefix{good=false;return false};calls[prefix]++
            }
        }
        return true
    })
    // The exact pinned source has no by-value Builder copy: one
    // zero local, only these same-local receiver calls and no escape
    // to another function. Fixed source pins bind all non-call paths.
    if !good||localBuilder==nil||calls[mul]!=1||calls[prefix]!=5||
        calls[methods["Grow"]]!=1||calls[methods["WriteString"]]!=2||
        calls[methods["Len"]]!=3||calls[methods["String"]]!=2{return fail("complete exact Repeat direct dependency census")}
    return r,nil
}
