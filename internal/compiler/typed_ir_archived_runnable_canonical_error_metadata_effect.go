package compiler

import(
    "fmt"
    "go/ast"
    "go/types"
    "path/filepath"
)

// The active canonical errors.New/Is provider has one further
// actual stock local initializer in Go 1.26.3: the private error
// interface type metadata used by errors.As. Prove its exact checked
// typed-nil reflection shape and pinned stock implementation. No
// arbitrary reflect/unsafe operation or errors.As provider is granted.
type typedIROwnedArchivedCanonicalErrorMetadataEffect struct{
    Ordinal int `json:"actual_local_initorder_ordinal"`
    Global string `json:"actual_private_local_type_metadata_global"`
    File string `json:"actual_physical_selected_source_file"`
    RHSStart,RHSEnd int
    RHSSHA256 string `json:"actual_physical_rhs_sha256"`
    ReflectliteTypeSHA256 string `json:"actual_selected_reflectlite_type_source_sha256"`
    ABITypeSHA256 string `json:"actual_selected_abi_type_source_sha256"`
    ABIEscapeSHA256 string `json:"actual_selected_abi_escape_source_sha256"`
    OnlyOriginalSourceObserver string `json:"actual_only_original_source_observer"`
    Status string `json:"status_no_reflection_or_unsafe_provider"`
}
func typedIROwnedArchivedCanonicalErrorMetadataFor(observed *typedIROwnedArchivedCombinedObservation,
    proof *typedIRStockTextErrorEffects,pkg *typedIRStockTextErrorPackageEffects)(*typedIROwnedArchivedCanonicalErrorMetadataEffect,error){
    fail:=func(reason string)(*typedIROwnedArchivedCanonicalErrorMetadataEffect,error){return nil,fmt.Errorf("unproved exact canonical stock error type metadata initializer: %s",reason)}
    if observed==nil||observed.Errors==nil||proof==nil||pkg==nil||pkg.source==nil||pkg.source.info==nil||pkg.source.node==nil||
        pkg.source.graph!=proof.graph||proof.graph!=observed.Errors.dependency||pkg.source.owner==nil||pkg.source.owner.Path()!="errors"||
        len(pkg.otherInit)!=1||len(pkg.otherLocal)!=1||len(observed.Errors.Calls)==0||observed.OpaqueSource==nil{
        return fail("exact actual remaining local canonical errors source root")
    }
    src:=pkg.source;index:=pkg.otherInit[0];site:=pkg.otherLocal[0]
    if index<0||index>=len(src.info.InitOrder)||site.kind!="variable"||site.name==""||site.file!="wrap.go"{return fail("actual checked private metadata initializer/local declaration")}
    init:=src.info.InitOrder[index]
    if init==nil||len(init.Lhs)!=1||init.Lhs[0]==nil||init.Rhs==nil{return fail("one actual checked local type metadata store")}
    v:=init.Lhs[0]
    if v.Pkg()!=src.checked||v.Parent()!=src.checked.Scope()||v.Exported()||v.Name()!=site.name||src.checked.Scope().Lookup(v.Name())!=v{
        return fail("actual private stock package variable")
    }
    elem,ok:=ast.Unparen(init.Rhs).(*ast.CallExpr)
    if !ok||elem.Ellipsis.IsValid()||len(elem.Args)!=0{return fail("actual direct selected Elem invocation")}
    sel,ok:=ast.Unparen(elem.Fun).(*ast.SelectorExpr);if !ok{return fail("actual selected metadata method")}
    call,ok:=ast.Unparen(sel.X).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=1{return fail("actual canonical TypeOf call")}
    fnSel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return fail("actual canonical imported TypeOf selector")}
    pkgID,ok:=fnSel.X.(*ast.Ident);if !ok{return fail("actual checked imported reflectlite package")}
    imported,ok:=src.info.Uses[pkgID].(*types.PkgName)
    reflectOwner:=proof.graph.owners["internal/reflectlite"]
    if !ok||reflectOwner==nil||imported.Imported()!=reflectOwner||reflectOwner.Path()!="internal/reflectlite"||
        reflectOwner.Scope().Lookup("TypeOf")!=src.info.Uses[fnSel.Sel]{return fail("exact canonical selected reflectlite TypeOf object")}
    fn,ok:=src.info.Uses[fnSel.Sel].(*types.Func);if !ok||fn.Pkg()!=reflectOwner||fn.Origin()!=fn{return fail("actual canonical receiverless TypeOf function")}
    sig,ok:=fn.Type().(*types.Signature);if !ok||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=1||sig.Results().Len()!=1{return fail("exact checked TypeOf signature")}
    ty:=sig.Results().At(0).Type()
    if reflectOwner.Scope().Lookup("Type")==nil||!types.Identical(reflectOwner.Scope().Lookup("Type").Type(),ty)||
        !types.Identical(v.Type(),ty)||!types.Identical(src.info.TypeOf(call),ty)||!types.Identical(src.info.TypeOf(elem),ty){return fail("exact canonical reflectlite.Type source result")}
    selection:=src.info.Selections[sel];method,ok:=src.info.Uses[sel.Sel].(*types.Func)
    if !ok||selection==nil||selection.Kind()!=types.MethodVal||selection.Obj()!=method||method.Pkg()!=reflectOwner||
        method.Name()!="Elem"||!types.Identical(selection.Recv(),ty){return fail("exact canonical reflectlite.Type.Elem selection")}
    m:=types.NewMethodSet(ty).Lookup(reflectOwner,"Elem")
    msig,ok:=method.Type().(*types.Signature)
    if !ok||m==nil||m.Obj()!=method||msig.Params().Len()!=0||msig.Results().Len()!=1||!types.Identical(msig.Results().At(0).Type(),ty){
        return fail("exact canonical metadata Elem ABI")
    }
    conversion,ok:=ast.Unparen(call.Args[0]).(*ast.CallExpr)
    if !ok||conversion.Ellipsis.IsValid()||len(conversion.Args)!=1{return fail("actual typed nil pointer argument")}
    typeOperand:=src.info.Types[conversion.Fun]
    if !typeOperand.IsType()||typeOperand.Type==nil{return fail("actual checked typed nil conversion")}
    ptr,ok:=types.Unalias(typeOperand.Type).(*types.Pointer)
    id,ident:=ast.Unparen(conversion.Args[0]).(*ast.Ident)
    errorType:=types.Universe.Lookup("error")
    if !typeOperand.IsType()||!ok||errorType==nil||!types.Identical(ptr.Elem(),errorType.Type())||
        !ident||src.info.Uses[id]!=types.Universe.Lookup("nil")||!types.Identical(src.info.TypeOf(conversion),ptr){
        return fail("actual exact typed nil pointer to canonical builtin error interface")
    }
    // This exact actual source global is read only by the unentered
    // errors.As path, not the actual checked New/Is provider.
    if typedIRStockRootHasWriteOrAddress(src.files,src.info,map[types.Object]bool{v:true}){return fail("no mutable/address use of original private metadata")}
    reads:=0
    for _,file:=range src.files{for _,decl:=range file.Decls{
        d,ok:=decl.(*ast.FuncDecl);if !ok||d.Body==nil{continue}
        owner,_:=src.info.Defs[d.Name].(*types.Func)
        invalid:=false
        ast.Inspect(d.Body,func(n ast.Node)bool{
            id,ok:=n.(*ast.Ident);if !ok||src.info.Uses[id]!=v{return true}
            if owner==nil||owner.Name()!="As"||owner.Pkg()!=src.checked||owner!=src.checked.Scope().Lookup("As"){invalid=true;return false}
            reads++;return true
        })
        if invalid{return fail("different original metadata observer")}
    }}
    if reads!=1{return fail("exact single original unentered As metadata observer")}
    for _,call:=range observed.Errors.Calls{if call.Operation!="New"&&call.Operation!="Is"{return fail("unexpected actual entered canonical error provider")}}
    // Exact selected current source pins for the implementation:
    // reflectlite.TypeOf -> abi.TypeOf, reflectlite.rtype.Elem -> abi.Type.Elem
    // and its nonnil pointer element; abi.NoEscape is pointer identity.
    // For typed nil *error the pointer TYPE descriptor is nonnil,
    // and Elem takes the exact pointer branch, not the invalid-type panic.
    expected:=map[string]map[string]string{
        "internal/reflectlite":{"type.go":"5ce048cf76070f0c0734694bc5c15e96886bd44f726c32f5f72ca33a1c5f94dd"},
        "internal/abi":{"type.go":"b7245bd743802e2b5eced71a1f87963c395c2536cd7ea1b77f2364d20a79bf3d","escape.go":"494d85e5231a20cd88b56fbcf02028e927a56e62c8d4f7212c08156bbed58457"},
    }
    seen:=map[string]bool{}
    for _,row:=range observed.OpaqueSource.Rows{
        pins,ok:=expected[row.Original.Package];if !ok{continue}
        if !row.PhysicalSourceAuthenticated||!row.Original.Standard||!row.Original.GORoot{return fail("actual authenticated stock type metadata supplier")}
        for _,file:=range row.PhysicalSourceFiles{if sha,ok:=pins[file.Name];ok{
            key:=row.Original.Package+"/"+file.Name
            if seen[key]||file.Role!="go"||file.SHA!=sha{return fail("different exact selected stock type metadata implementation")}
            seen[key]=true
        }}
    }
    if len(seen)!=3{return fail("complete exact selected type metadata implementation source pins")}
    tf:=src.fs.File(init.Rhs.Pos())
    if tf==nil||src.fs.File(init.Rhs.End())!=tf||filepath.Base(tf.Name())!=site.file{return fail("actual physical metadata RHS")}
    raw,err:=typedIRPrivateInitReadPinned(src.node.inventory.dir,site.file,src.node.spec.sources[site.file]);if err!=nil{return nil,err}
    a,b:=tf.Offset(init.Rhs.Pos()),tf.Offset(init.Rhs.End())
    if tf.Size()!=len(raw)||a<0||b<=a||b>len(raw){return fail("actual physical selected metadata RHS extent")}
    return &typedIROwnedArchivedCanonicalErrorMetadataEffect{Ordinal:index,Global:v.Name(),File:site.file,RHSStart:a,RHSEnd:b,RHSSHA256:typedIRManualDigest(raw[a:b]),
        ReflectliteTypeSHA256:expected["internal/reflectlite"]["type.go"],ABITypeSHA256:expected["internal/abi"]["type.go"],
        ABIEscapeSHA256:expected["internal/abi"]["escape.go"],OnlyOriginalSourceObserver:"errors.As",
        Status:"actual_checked_builtin_error_type_metadata_unentered_As_source_effect_owned_by_canonical_runtime_no_reflection_or_unsafe_provider"},nil
}
