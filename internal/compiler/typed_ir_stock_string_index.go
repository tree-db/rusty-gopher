package compiler

// Canonical stock strings.Index on checked ordinary direct call sites.
// The selected source and the import's private initialization proof
// are independent of the value-semantic raw-byte lowering. No other
// string operation, retained function, or stock state is authorized.

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
)

type typedIRStringIndexSource struct {
    program *IRProgram
    stock *types.Package
    profile *typedIRStockProfile
    selections [2]typedIRMathPureSelection
    cut bool // independently checked canonical Cut source when selected
    splitN bool // independently checked canonical SplitN source when selected
    fieldsFunc bool // independently checked canonical direct FieldsFunc source
    joinStrings bool // independently checked canonical direct Join source
    trimSpace bool // independently checked canonical direct TrimSpace source
    trimSpaceProof typedIRTrimSpaceReceipt
    replace,replaceAll bool // direct checked ordinary Replace/ReplaceAll only
    replaceUTF8 typedIRUTF8SDKSnapshot
    replaceUTF8Inventory typedIRStockInventoryReceipt
    split,hasPrefix,hasSuffix bool // independently checked direct wrapper/source operations
    trimPrefix,trimSuffix bool // canonical checked direct ordinary raw-byte slice projection
    unit bool // independent actual original-unit source/use receipt required
    splitUTF8 typedIRUTF8SDKSnapshot
    splitUTF8Inventory typedIRStockInventoryReceipt
    caseSource typedIRStringCaseSource
    localStartupProjection [32]byte // exact whole selected DAG equality, zero for old singleton scope
}

func typedIRStringIndexPins()map[string]string{
    return map[string]string{
        "builder.go":"02370c56ffbd50bbe8e8ab02f8cc0a0ecf934f02981aeb9a85b025daffdb428b",
        "clone.go":"5c18eb3b45b7d9ae63d0cc43f9e337c077de05dd47fd5a1ea49dafeb7e1b862b",
        "compare.go":"af4e0fa7dfe63018d9808f89a4c511eeb8d773bd6f3b030f1c9592a1e0de7a85",
        "iter.go":"067603fe06f2cec8ec607f9c9d469493901820f76af7f9e3e51136824fe8b04a",
        "reader.go":"cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d",
        "replace.go":"fbe8467c532ea7e5cdb848577423c4f218cbe2776907fb5c8c091006c786cdba",
        "search.go":"4fdef1f79f6e854789d9140b17ce2c2bbdbf0d4067a801e42607cf7877698cd1",
        "strings.go":"ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef",
    }
}

func typedIRStringIndexSignature(fn *types.Func)bool{
    if fn==nil||fn.Origin()!=fn||fn.Name()!="Index"||fn.Pkg()==nil||fn.Pkg().Scope().Lookup("Index")!=fn{return false}
    sig,ok:=fn.Type().(*types.Signature)
    return ok&&sig.Recv()==nil&&typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0&&
        irStdSignature(sig,false,[]types.Type{types.Typ[types.String],types.Typ[types.String]},[]types.Type{types.Typ[types.Int]})
}

// Same actual installed Go selection as the ordinary loader. The
// string and stringslite source bodies are independently checked;
// the private bytealg and CPU implementations retain their existing
// exact physical selection/header receipts. Their platform dispatch
// does not change the observable first exact byte match.
func authenticateTypedIRStringIndexSource(p *IRProgram,actual *types.Package)(*typedIRStringIndexSource,error){
    return authenticateTypedIRStringOperationsSource(p,actual,false,false)
}
func authenticateTypedIRStringOperationsSource(p *IRProgram,actual *types.Package,cut,splitN bool)(*typedIRStringIndexSource,error){
    return authenticateTypedIRStringOperationsAndCaseSource(p,actual,cut,splitN,false,false)
}
func authenticateTypedIRStringOperationsAndCaseSource(p *IRProgram,actual *types.Package,cut,splitN,equalFold,toLower bool)(*typedIRStringIndexSource,error){
    return authenticateTypedIRStringAllOperationSource(p,actual,cut,splitN,equalFold,toLower,false,false,false)
}
func authenticateTypedIRStringAllOperationSource(p *IRProgram,actual *types.Package,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix bool)(*typedIRStringIndexSource,error){
    return authenticateTypedIRStringAllOperationSourceWithUnit(p,actual,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix,nil)
}
func authenticateTypedIRStringAllOperationSourceWithUnit(p *IRProgram,actual *types.Package,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix bool,unit *typedIRStringDirectUnitReceipt)(*typedIRStringIndexSource,error){
    return authenticateTypedIRStringAllOperationSourceWithFields(p,actual,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix,unit,false)
}
func authenticateTypedIRStringAllOperationSourceWithFields(p *IRProgram,actual *types.Package,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix bool,unit *typedIRStringDirectUnitReceipt,fieldsFunc bool)(*typedIRStringIndexSource,error){
    return authenticateTypedIRStringAllOperationSourceWithDirectExtras(p,actual,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix,unit,fieldsFunc,false)
}
func authenticateTypedIRStringAllOperationSourceWithJoin(p *IRProgram,actual *types.Package,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix bool,unit *typedIRStringDirectUnitReceipt,joinStrings bool)(*typedIRStringIndexSource,error){
    return authenticateTypedIRStringAllOperationSourceWithDirectExtras(p,actual,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix,unit,false,joinStrings)
}
func authenticateTypedIRStringAllOperationSourceWithDirectExtras(p *IRProgram,actual *types.Package,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix bool,unit *typedIRStringDirectUnitReceipt,fieldsFunc,joinStrings bool)(*typedIRStringIndexSource,error){
    return authenticateTypedIRStringAllOperationSourceWithTrims(p,actual,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix,unit,fieldsFunc,joinStrings,false,false)
}
func authenticateTypedIRStringAllOperationSourceWithTrims(p *IRProgram,actual *types.Package,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix bool,unit *typedIRStringDirectUnitReceipt,fieldsFunc,joinStrings,trimPrefix,trimSuffix bool)(*typedIRStringIndexSource,error){
    return authenticateTypedIRStringAllOperationSourceWithTrimSpaceAndTrims(p,actual,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix,unit,fieldsFunc,joinStrings,trimPrefix,trimSuffix,false)
}
func authenticateTypedIRStringAllOperationSourceWithTrimSpace(p *IRProgram,actual *types.Package,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix bool,unit *typedIRStringDirectUnitReceipt,trimSpace bool)(*typedIRStringIndexSource,error){
    return authenticateTypedIRStringAllOperationSourceWithTrimSpaceAndTrims(p,actual,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix,unit,false,false,false,false,trimSpace)
}
func authenticateTypedIRStringAllOperationSourceWithTrimSpaceAndDirectExtras(p *IRProgram,actual *types.Package,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix bool,unit *typedIRStringDirectUnitReceipt,fieldsFunc,joinStrings,trimSpace bool)(*typedIRStringIndexSource,error){
    return authenticateTypedIRStringAllOperationSourceWithTrimSpaceAndTrims(p,actual,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix,unit,fieldsFunc,joinStrings,false,false,trimSpace)
}
func authenticateTypedIRStringAllOperationSourceWithTrimSpaceAndTrims(p *IRProgram,actual *types.Package,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix bool,unit *typedIRStringDirectUnitReceipt,fieldsFunc,joinStrings,trimPrefix,trimSuffix,trimSpace bool)(*typedIRStringIndexSource,error){
    return authenticateTypedIRStringAllOperationSourceWithReplacementAndDirectExtras(p,actual,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix,unit,fieldsFunc,joinStrings,trimPrefix,trimSuffix,trimSpace,false,false)
}
func authenticateTypedIRStringAllOperationSourceWithReplace(p *IRProgram,actual *types.Package,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix bool,unit *typedIRStringDirectUnitReceipt,replace,replaceAll bool)(*typedIRStringIndexSource,error){
    return authenticateTypedIRStringAllOperationSourceWithReplacementAndDirectExtras(p,actual,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix,unit,false,false,false,false,false,replace,replaceAll)
}
func authenticateTypedIRStringAllOperationSourceWithReplacementAndDirectExtras(p *IRProgram,actual *types.Package,cut,splitN,equalFold,toLower,split,hasPrefix,hasSuffix bool,unit *typedIRStringDirectUnitReceipt,fieldsFunc,joinStrings,trimPrefix,trimSuffix,trimSpace,replace,replaceAll bool)(*typedIRStringIndexSource,error){
    bad:=func(reason string)(*typedIRStringIndexSource,error){return nil,fmt.Errorf("stock strings.Index source: %s",reason)}
    if p==nil||p.StockProfile==nil||p.Compiler==nil||p.Compiler.ext==nil||p.GoSizes==nil||
        actual==nil||actual.Path()!="strings"||actual.Name()!="strings"||!actual.Complete()||
        p.packageIDs[actual]!=0||!p.StockPaths["strings"]||p.IntBits!=64||
        p.GoSizes.Sizeof(types.Typ[types.Int])!=8||p.GoSizes.Sizeof(types.Typ[types.Uint8])!=1{return bad("different actual ordinary stock owner or integer width")}
    profile:=p.StockProfile
    if !(unit==nil&&typedIRMathPureOrdinaryCommand(p,profile)||unit!=nil&&unit.matches(p,actual))||
        profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
        profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||os.Getenv("GOCOMPILEDEBUG")!=""||os.Getenv("GOEXPERIMENT")!=""{
        return bad("different actual selected ordinary stock profile")
    }
    if (replace||replaceAll)&&(unit!=nil||cut||splitN||equalFold||toLower||split||hasPrefix||hasSuffix||fieldsFunc||joinStrings||trimPrefix||trimSuffix||trimSpace||len(p.Packages)!=2){return bad("unproved mixed selected strings replacement profile")}
    if trimSpace&&(unit!=nil||cut||splitN||equalFold||toLower||split||hasPrefix||hasSuffix||fieldsFunc||joinStrings||trimPrefix||trimSuffix){return bad("unproved mixed TrimSpace source profile")}
    if (trimPrefix||trimSuffix)&&(unit!=nil||cut||equalFold||toLower||fieldsFunc||joinStrings||trimSpace||!typedIRStringTrimAffixCallerScope(p,actual)){return bad("unproved mixed selected strings TrimPrefix/TrimSuffix source profile")}
    if fieldsFunc&&(unit!=nil||cut||splitN||equalFold||toLower||split||hasPrefix||hasSuffix||joinStrings){return bad("unproved mixed FieldsFunc source profile")}
    if joinStrings&&(unit!=nil||cut||splitN||equalFold||toLower||split||hasPrefix||hasSuffix||fieldsFunc){return bad("unproved mixed Join source profile")}
    if unit!=nil{
        // No case/Cut, retained callables, fatal Repeat, or arbitrary
        // testing effects inherit the direct checked-unit source proof.
        if cut||equalFold||toLower{return bad("unproved selected strings unit operation")}
        if err:=unit.revalidate();err!=nil{return nil,err}
    }
    // Retain the old one-source route and all other operation/unit
    // limitations. For ordinary Index and HasPrefix, the exact complete selected
    // DAG must project to the existing local initializer schedule.
    var localStartupProjection [32]byte
    if len(p.Packages)!=2{
        if unit!=nil||cut||splitN||equalFold||toLower||split||hasSuffix||fieldsFunc||joinStrings||trimSpace||replace||replaceAll{return bad("multiple local source packages require stock initialization order proof")}
        var equal bool
        localStartupProjection,equal=typedIRWholeSelectedLocalStartupProjection(p)
        if !equal{return bad("multiple local source packages require stock initialization order proof")}
    }
    // Keep separately proved Cut and Unicode case/retained domains
    // unchanged, including their existing callback-free panic scope.
    if (split||hasPrefix||hasSuffix)&&(cut||equalFold||toLower){return bad("unproved mixed selected strings Split/affix and other operation profile")}
    result:=&typedIRStringIndexSource{program:p,stock:actual,profile:profile,cut:cut,splitN:splitN,fieldsFunc:fieldsFunc,joinStrings:joinStrings,replace:replace,replaceAll:replaceAll,trimSpace:trimSpace,trimPrefix:trimPrefix,trimSuffix:trimSuffix,split:split,hasPrefix:hasPrefix,hasSuffix:hasSuffix,unit:unit!=nil,localStartupProjection:localStartupProjection}
    fs:=token.NewFileSet()
    paths:=[]string{"internal/stringslite","strings"}
    pinMaps:=[]map[string]string{
        {"strings.go":"764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"},typedIRStringIndexPins()}
    selected:=map[string][]*ast.File{}
    for j,path:=range paths{
        files,receipt,err:=typedIRMathPureSelected(profile,path,pinMaps[j],fs)
        if err!=nil{return nil,err}
        result.selections[j]=receipt
        selected[path]=files
        if receipt.root!=result.selections[0].root{return bad("different selected dependency SDK root")}
    }
    root:=result.selections[0].root
    if err:=authenticateTypedIRByteSearchDependencySelection(profile,root,filepath.Join(root,"src","internal","bytealg"),"");err!=nil{return nil,err}
    imports:=map[string][]string{
        "internal/cpu":{"unsafe"},
        "internal/bytealg":{"internal/cpu","unsafe"},
        "internal/stringslite":{"internal/bytealg","unsafe"},
        "strings":{"errors","internal/abi","internal/bytealg","internal/stringslite","io","iter","math/bits","sync","unicode","unicode/utf8","unsafe"},
    }
    for _,path:=range []string{"internal/cpu","internal/bytealg","internal/stringslite","strings"}{
        meta:=profile.packages[path]
        if !typedIRStockInventorySameSet(meta.Imports,imports[path]){return bad("different selected direct imports: "+path)}
        for from,to:=range meta.ImportMap{if from!=to{return bad("remapped selected dependency: "+path)}}
    }
    // Dependencies not reached by the projected Index computation
    // are checked export objects from this same selected metadata,
    // not substitutes for arbitrary library calls or startup.
    exports:=map[string]*types.Package{"unsafe":types.Unsafe}
    imported:=func(path string)(*types.Package,error){
        if pkg:=exports[path];pkg!=nil{return pkg,nil}
        meta,ok:=profile.packages[path]
        if !ok||!meta.Standard||!meta.Goroot||meta.ImportPath!=path||meta.ForTest!=""||meta.Export==""{
            return nil,fmt.Errorf("missing selected stock export: %s",path)
        }
        pkg,err:=p.Compiler.ext.Import(path)
        if err!=nil{return nil,err}
        if pkg==nil||pkg.Path()!=path||!pkg.Complete()||p.packageIDs[pkg]!=0{return nil,fmt.Errorf("different actual stock export: %s",path)}
        exports[path]=pkg;return pkg,nil
    }
    infos:=map[string]*types.Info{}
    checked:=map[string]*types.Package{}
    for _,path:=range []string{"internal/stringslite","strings"}{
        info:=typedIRMathPureInfo()
        conf:=types.Config{GoVersion:"go1.26",Sizes:p.GoSizes,Importer:typedIRMathPureImporter(func(dep string)(*types.Package,error){
            if pkg:=checked[dep];pkg!=nil{return pkg,nil}
            return imported(dep)
        })}
        pkg,err:=conf.Check(path,fs,selected[path],info)
        if err!=nil{return bad(err.Error())}
        deps:=[]string{}
        for _,d:=range pkg.Imports(){deps=append(deps,d.Path())}
        if !typedIRStockInventorySameSet(deps,imports[path]){return bad("different checked source dependencies: "+path)}
        infos[path]=info;checked[path]=pkg
    }
    stockSource,lite:=checked["strings"],checked["internal/stringslite"]
    si,li:=infos["strings"],infos["internal/stringslite"]
    // No explicit init functions are admitted by selected(). The
    // public strings owner has exactly its private constant bitmap;
    // stringslite has no variable initialization. Neither projection
    // enters any other public strings declaration.
    if len(si.InitOrder)!=1||len(li.InitOrder)!=0{return bad("different selected private initializer census")}
    init:=si.InitOrder[0]
    bitmap,ok:=stockSource.Scope().Lookup("asciiSpace").(*types.Var)
    if !ok||bitmap==nil||bitmap.Exported()||len(init.Lhs)!=1||init.Lhs[0]!=bitmap||!typedIRMathPureConstantInit(si,init.Rhs){
        return bad("different selected private constant initializer")
    }
    for _,pkg:=range []*types.Package{stockSource,lite,actual}{
        for _,name:=range pkg.Scope().Names(){if v,ok:=pkg.Scope().Lookup(name).(*types.Var);ok&&v.Exported(){return bad("unexpected exported string state")}}
    }
    public,_:=stockSource.Scope().Lookup("Index").(*types.Func)
    external,_:=actual.Scope().Lookup("Index").(*types.Func)
    internal,_:=lite.Scope().Lookup("Index").(*types.Func)
    indexByte,_:=lite.Scope().Lookup("IndexByte").(*types.Func)
    if !typedIRStringIndexSignature(public)||!typedIRStringIndexSignature(external)||!typedIRStringIndexSignature(internal)||
        !types.Identical(public.Type(),external.Type())||indexByte==nil{return bad("different checked source/actual Index signatures")}
    exactDecl:=func(path string,owner *types.Func,info *types.Info)*ast.FuncDecl{
        var match *ast.FuncDecl
        for _,file:=range selected[path]{for _,raw:=range file.Decls{
            if fn,ok:=raw.(*ast.FuncDecl);ok&&info.Defs[fn.Name]==owner{
                if match!=nil||fn.Recv!=nil||fn.Body==nil{return nil}
                match=fn
            }
        }}
        return match
    }
    wrapper:=exactDecl("strings",public,si)
    body:=exactDecl("internal/stringslite",internal,li)
    byteWrapper:=exactDecl("internal/stringslite",indexByte,li)
    if wrapper==nil||body==nil||byteWrapper==nil||len(wrapper.Body.List)!=1||len(byteWrapper.Body.List)!=1{return bad("different actual selected wrapper/body")}
    directReturn:=func(d *ast.FuncDecl,info *types.Info,fn,target *types.Func)bool{
        ret,ok:=d.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return false}
        call,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr);if !ok||call.Ellipsis.IsValid(){return false}
        selector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
        if !ok||info.Selections[selector]!=nil||info.Uses[selector.Sel]!=target{return false}
        sig:=fn.Type().(*types.Signature)
        if len(call.Args)!=sig.Params().Len(){return false}
        for j,arg:=range call.Args{id,ok:=ast.Unparen(arg).(*ast.Ident);if !ok||info.Uses[id]!=sig.Params().At(j){return false}}
        return true
    }
    alg:=exports["internal/bytealg"]
    if alg==nil{return bad("missing actual checked bytealg owner")}
    byteTarget,_:=alg.Scope().Lookup("IndexByteString").(*types.Func)
    if byteTarget==nil||!directReturn(wrapper,si,public,internal)||!directReturn(byteWrapper,li,indexByte,byteTarget){
        return bad("different exact checked public/internal delegation")
    }
    // The pinned internal body uses local data, Universe len, its
    // exact IndexByte wrapper, and only the selected private bytealg
    // search/dispatch objects. No arbitrary state or other helper
    // gets authority. The Rust scan projects platform dispatch away.
    permitted:=map[string]bool{"IndexString":true,"MaxLen":true,"MaxBruteForce":true,"Cutover":true,"IndexRabinKarp":true}
    seen:=map[string]bool{}
    valid:=true
    ast.Inspect(body.Body,func(n ast.Node)bool{
        if !valid{return false}
        switch n.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:valid=false;return false}
        id,ok:=n.(*ast.Ident);if !ok{return true}
        obj:=li.Uses[id]
        if obj==nil{return true}
        if obj.Pkg()==nil{return true}
        if obj.Pkg()==lite{
            if obj.Parent()==lite.Scope(){if obj!=indexByte{valid=false}else{seen["IndexByte"]=true}}
            return valid
        }
        if _,pkgName:=obj.(*types.PkgName);pkgName{return true}
        if obj.Pkg()!=alg||!permitted[obj.Name()]||alg.Scope().Lookup(obj.Name())!=obj{valid=false;return false}
        seen[obj.Name()]=true;return true
    })
    if !valid||!seen["IndexByte"]||len(seen)!=len(permitted)+1{return bad("different checked internal raw-byte dependency roster")}
    if replace||replaceAll{
        publicReplace,_:=stockSource.Scope().Lookup("Replace").(*types.Func)
        publicAll,_:=stockSource.Scope().Lookup("ReplaceAll").(*types.Func)
        actualReplace,_:=actual.Scope().Lookup("Replace").(*types.Func)
        actualAll,_:=actual.Scope().Lookup("ReplaceAll").(*types.Func)
        count,_:=stockSource.Scope().Lookup("Count").(*types.Func)
        if !typedIRStringReplaceSignature(publicReplace,"Replace")||!typedIRStringReplaceSignature(publicAll,"ReplaceAll")||
            !typedIRStringReplaceSignature(actualReplace,"Replace")||!typedIRStringReplaceSignature(actualAll,"ReplaceAll")||
            !types.Identical(publicReplace.Type(),actualReplace.Type())||!types.Identical(publicAll.Type(),actualAll.Type()){
            return bad("different checked source/actual strings replacement signatures")
        }
        var bodies [3]*ast.FuncDecl
        for j,fn:=range []*types.Func{publicReplace,publicAll,count}{if fn==nil{return bad("missing exact selected strings replacement dependency")};bodies[j]=exactDecl("strings",fn,si)}
        if !typedIRStringReplaceSourceBodies(stockSource,si,publicReplace,publicAll,count,public,bodies,exports["unicode/utf8"],alg){
            return bad("different checked selected strings replacement source dependencies")
        }
        utf8SDK,inventory,err:=typedIRReadUTF8Profile(profile)
        if err!=nil||inventory==nil||inventory.profile!=profile||inventory.root!=root{return bad("different checked strings replacement UTF8 source inventory")}
        result.replaceUTF8=utf8SDK;result.replaceUTF8Inventory=*inventory
    }
    if trimSpace{
        if proof,err:=authenticateTypedIRTrimSpaceSource(p,actual,stockSource,si,selected["strings"],exports["unicode"],exports["unicode/utf8"],root);err!=nil{return nil,err}else{result.trimSpaceProof=proof}
    }
    if fieldsFunc{
        publicFields,_:=stockSource.Scope().Lookup("FieldsFunc").(*types.Func)
        actualFields,_:=actual.Scope().Lookup("FieldsFunc").(*types.Func)
        if !typedIRFieldsFuncSignature(publicFields)||!typedIRFieldsFuncSignature(actualFields)||!types.Identical(publicFields.Type(),actualFields.Type())||
            !typedIRFieldsFuncSelectedBody(stockSource,si,publicFields,exactDecl("strings",publicFields,si)){return bad("different checked selected FieldsFunc source/callback")}
    }
    if joinStrings{
        publicJoin,_:=stockSource.Scope().Lookup("Join").(*types.Func)
        actualJoin,_:=actual.Scope().Lookup("Join").(*types.Func)
        if !typedIRJoinSignature(publicJoin)||!typedIRJoinSignature(actualJoin)||!types.Identical(publicJoin.Type(),actualJoin.Type())||
            !typedIRJoinSelectedBody(stockSource,si,publicJoin,exactDecl("strings",publicJoin,si)){return bad("different checked selected Join source/local builder receipt")}
    }
    if cut{
        publicCut,_:=stockSource.Scope().Lookup("Cut").(*types.Func)
        actualCut,_:=actual.Scope().Lookup("Cut").(*types.Func)
        innerCut,_:=lite.Scope().Lookup("Cut").(*types.Func)
        if !typedIRStringCutSignature(publicCut)||!typedIRStringCutSignature(actualCut)||!typedIRStringCutSignature(innerCut)||
            !types.Identical(publicCut.Type(),actualCut.Type()){return bad("different checked source/actual Cut signatures")}
        publicDecl:=exactDecl("strings",publicCut,si)
        innerDecl:=exactDecl("internal/stringslite",innerCut,li)
        if publicDecl==nil||innerDecl==nil||len(publicDecl.Body.List)!=1||!directReturn(publicDecl,si,publicCut,innerCut)||
            !typedIRStringCutInternalBody(innerDecl,li,innerCut,internal){return bad("different exact checked public/internal Cut source")}
    }
    if splitN||split{
        publicSplit,_:=stockSource.Scope().Lookup("SplitN").(*types.Func)
        actualSplit,_:=actual.Scope().Lookup("SplitN").(*types.Func)
        gen,_:=stockSource.Scope().Lookup("genSplit").(*types.Func)
        explode,_:=stockSource.Scope().Lookup("explode").(*types.Func)
        count,_:=stockSource.Scope().Lookup("Count").(*types.Func)
        if !typedIRStringSplitNSignature(publicSplit)||!typedIRStringSplitNSignature(actualSplit)||
            !types.Identical(publicSplit.Type(),actualSplit.Type()){return bad("different checked source/actual SplitN signatures")}
        var bodies [4]*ast.FuncDecl
        for j,fn:=range []*types.Func{publicSplit,gen,explode,count}{
            if fn==nil{return bad("missing exact selected SplitN dependency")}
            bodies[j]=exactDecl("strings",fn,si)
        }
        if !typedIRStringSplitNSourceBodies(stockSource,si,publicSplit,gen,explode,count,public,bodies,exports["unicode/utf8"],alg){
            return bad("different checked selected SplitN source dependencies")
        }
        utf8SDK,inventory,err:=typedIRReadUTF8Profile(profile)
        if err!=nil||inventory==nil||inventory.profile!=profile||inventory.root!=root{return bad("different checked SplitN UTF8 dependency source inventory")}
        result.splitUTF8=utf8SDK
        result.splitUTF8Inventory=*inventory
        if split{
            direct,_:=stockSource.Scope().Lookup("Split").(*types.Func)
            actualDirect,_:=actual.Scope().Lookup("Split").(*types.Func)
            if !typedIRStringSplitAffixSignature(direct,"Split")||!typedIRStringSplitAffixSignature(actualDirect,"Split")||
                !types.Identical(direct.Type(),actualDirect.Type())||
                !typedIRStringSplitPublicSource(exactDecl("strings",direct,si),si,direct,gen){
                return bad("different actual selected Split wrapper source")
            }
        }
    }
    for _,row:=range []struct{name string;used bool}{{"HasPrefix",hasPrefix},{"HasSuffix",hasSuffix}}{
        if !row.used{continue}
        direct,_:=stockSource.Scope().Lookup(row.name).(*types.Func)
        actualDirect,_:=actual.Scope().Lookup(row.name).(*types.Func)
        inner,_:=lite.Scope().Lookup(row.name).(*types.Func)
        if !typedIRStringSplitAffixSignature(direct,row.name)||!typedIRStringSplitAffixSignature(actualDirect,row.name)||
            !typedIRStringSplitAffixSignature(inner,row.name)||!types.Identical(direct.Type(),actualDirect.Type())||
            !typedIRStringAffixPublicSource(exactDecl("strings",direct,si),si,direct,inner,row.name)||
            !typedIRStringAffixInternalSource(exactDecl("internal/stringslite",inner,li),li,inner,row.name){
            return bad("different actual selected "+row.name+" source")
        }
    }
    for _,row:=range []struct{name,guard string;used bool}{{"TrimPrefix","HasPrefix",trimPrefix},{"TrimSuffix","HasSuffix",trimSuffix}}{
        if !row.used{continue}
        direct,_:=stockSource.Scope().Lookup(row.name).(*types.Func)
        actualDirect,_:=actual.Scope().Lookup(row.name).(*types.Func)
        inner,_:=lite.Scope().Lookup(row.name).(*types.Func)
        guard,_:=lite.Scope().Lookup(row.guard).(*types.Func)
        if !typedIRStringSplitAffixSignature(direct,row.name)||!typedIRStringSplitAffixSignature(actualDirect,row.name)||
            !typedIRStringSplitAffixSignature(inner,row.name)||!types.Identical(direct.Type(),actualDirect.Type())||
            !typedIRStringAffixPublicSource(exactDecl("strings",direct,si),si,direct,inner,row.name)||
            !typedIRStringAffixInternalSource(exactDecl("internal/stringslite",guard,li),li,guard,row.guard)||
            !typedIRStringTrimAffixInternalSource(exactDecl("internal/stringslite",inner,li),li,inner,guard,row.name){
            return bad("different actual selected "+row.name+" checked source/guard")
        }
    }
    if equalFold||toLower{
        caseSource,err:=authenticateTypedIRStringCaseSource(p,actual,stockSource,si,selected["strings"],exports["unicode"],exports["unicode/utf8"],root,equalFold,toLower)
        if err!=nil{return nil,err}
        result.caseSource=caseSource
    }
    return result,nil
}

type typedIRStringIndexProvider struct{
    program *IRProgram
    bindings *typedIRInstanceBindings
    origin *types.Func // exact canonical Index, even if Cut-only provider
    indexActive bool
    cut *types.Func // exact physically selected Cut, nil if absent
    splitN *types.Func // exact physically selected SplitN, nil if absent
    fieldsFunc *types.Func // exact physically selected ordinary direct callback route
    joinStrings *types.Func // exact physically selected ordinary direct sampled slice route
    equalFold,toLower *types.Func // exact physically selected Unicode case operations
    trimSpace *types.Func // exact physically selected ordinary direct sampled scalar route
    replace,replaceAll *types.Func // checked direct ordinary command only
    split,hasPrefix,hasSuffix *types.Func // direct-only checked wrappers
    trimPrefix,trimSuffix *types.Func // canonical checked direct ordinary raw-byte slice projection
    unit *typedIRStringDirectUnitReceipt // nil for original command owner
    repeat *types.Func // checked nonpanicking direct unit only
    unitRepeat *typedIRStringUnitRepeatReceipt
    source *typedIRStringIndexSource
    owners map[*types.Package]bool
    sites []*typedIRCheckedExternalFunctionSite
    references []*typedIRCheckedExternalFunctionReferenceSite
    unrooted map[*ast.Ident]*ast.CallExpr
    checkedUses map[*ast.Ident]bool
    preparedFunctions,preparedInstances int
    sealed bool
}

func(s *typedIRStringIndexProvider) symbol(id IRSymbolID)types.Object{
    if s==nil||s.program==nil||id==0||int(id)>=len(s.program.Symbols){return nil}
    return s.program.Symbols[id].Object
}
func(s *typedIRStringIndexProvider) allowedOrigin(fn *types.Func)bool{
    return s!=nil&&fn!=nil&&(s.indexActive&&fn==s.origin||s.cut!=nil&&fn==s.cut||s.splitN!=nil&&fn==s.splitN||s.equalFold!=nil&&fn==s.equalFold||s.toLower!=nil&&fn==s.toLower||s.splitAffixOrigin(fn)||s.fieldsFunc!=nil&&fn==s.fieldsFunc||s.joinStrings!=nil&&fn==s.joinStrings||s.trimSpace!=nil&&fn==s.trimSpace||s.replaceOrigin(fn)||s.repeat!=nil&&fn==s.repeat&&s.unit!=nil)
}
func(s *typedIRStringIndexProvider) matchesSymbol(id IRSymbolID)bool{
    fn,_:=s.symbol(id).(*types.Func)
    return s.allowedOrigin(fn)
}
func(s *typedIRStringIndexProvider) owns(source,dep *types.Package)bool{
    if s==nil||!s.sealed||s.source==nil||s.source.program!=s.program||s.source.profile!=s.program.StockProfile||
        s.origin==nil||dep!=s.origin.Pkg()||s.source.stock!=dep||s.source.cut!=(s.cut!=nil)||s.source.splitN!=(s.splitN!=nil)||s.source.fieldsFunc!=(s.fieldsFunc!=nil)||s.source.joinStrings!=(s.joinStrings!=nil)||s.source.trimSpace!=(s.trimSpace!=nil)||s.source.replace!=(s.replace!=nil)||s.source.replaceAll!=(s.replaceAll!=nil)||
        s.source.split!=(s.split!=nil)||s.source.hasPrefix!=(s.hasPrefix!=nil)||s.source.hasSuffix!=(s.hasSuffix!=nil)||s.source.trimPrefix!=(s.trimPrefix!=nil)||s.source.trimSuffix!=(s.trimSuffix!=nil)||s.source.unit!=(s.unit!=nil)||
        s.trimAffixActive()&&(s.trimSpace!=nil||s.unit!=nil||len(s.program.Packages)!=2||s.cut!=nil||s.equalFold!=nil||s.toLower!=nil||s.fieldsFunc!=nil||s.joinStrings!=nil||len(s.references)!=0||len(s.unrooted)!=0)||
        s.unit!=nil&&(!s.unit.matches(s.program,dep)||s.unit.source!=source||s.cut!=nil||s.equalFold!=nil||s.toLower!=nil||len(s.references)!=0||len(s.unrooted)!=0)||
        (s.split!=nil||s.hasPrefix!=nil||s.hasSuffix!=nil)&&(s.cut!=nil||s.equalFold!=nil||s.toLower!=nil)||s.source.caseSource.equalFold!=(s.equalFold!=nil)||s.source.caseSource.toLower!=(s.toLower!=nil)||!s.owners[source]{return false}
    if s.replace!=nil||s.replaceAll!=nil{
        if s.indexActive||s.cut!=nil||s.splitN!=nil||s.equalFold!=nil||s.toLower!=nil||s.split!=nil||s.hasPrefix!=nil||s.hasSuffix!=nil||
            s.repeat!=nil||s.unit!=nil||s.fieldsFunc!=nil||s.joinStrings!=nil||s.trimSpace!=nil||s.trimPrefix!=nil||s.trimSuffix!=nil||len(s.program.Packages)!=2||len(s.references)!=0||len(s.unrooted)!=0||
            s.source.replaceUTF8==(typedIRUTF8SDKSnapshot{})||s.source.replaceUTF8Inventory.profile!=s.program.StockProfile||
            s.source.replaceUTF8Inventory.root!=s.source.selections[0].root{return false}
    }
    if s.repeat!=nil{
        if s.unitRepeat==nil||!s.unitRepeat.matches(s)||len(s.unitRepeat.sites)==0{return false}
    }else if s.unitRepeat!=nil{return false}
    if s.trimSpace!=nil&&(s.source.trimSpaceProof==(typedIRTrimSpaceReceipt{})||s.source.trimSpaceProof.utf8Inventory.profile!=s.program.StockProfile||s.source.trimSpaceProof.utf8Inventory.root!=s.source.selections[0].root){return false}
    if (s.splitN!=nil||s.split!=nil)&&(s.source.splitUTF8==(typedIRUTF8SDKSnapshot{})||
        s.source.splitUTF8Inventory.profile!=s.program.StockProfile||
        s.source.splitUTF8Inventory.root!=s.source.selections[0].root){return false}
    return true
}

// Join the two sampled physical argument rows back to the actual
// source expression spans and checked raw-string types. This narrow
// direct root does not admit multi-result forwarding or hidden
// assignment conversion.
func(s *typedIRStringIndexProvider) checkedSite(f *IRFunction,block IRBlockID,index int)(*typedIRCheckedExternalFunctionSite,error){
    if f==nil||block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){return nil,fmt.Errorf("missing actual strings operation site")}
    physical:=f.Blocks[block].Instrs[index]
    origin,_:=s.symbol(physical.Symbol).(*types.Func)
    if !s.allowedOrigin(origin){return nil,irUnsupported(physical.Span,"unproved actual selected strings operation")}
    if s.unit!=nil&&(!s.unit.ownsSite(f,s.origin.Pkg())||origin!=s.origin&&origin!=s.splitN&&!s.splitAffixOrigin(origin)&&origin!=s.repeat){
        return nil,irUnsupported(physical.Span,"strings unit operation lacks checked post-initialization Test reachability")
    }
    site,err:=typedIRCheckedDirectDependencyFunctionCall(s.bindings,f,block,index,origin)
    if err!=nil{return nil,err}
    if s.repeat!=nil&&origin==s.repeat{
        if s.unitRepeat==nil{return nil,irUnsupported(physical.Span,"missing actual checked unit Repeat source")}
        if err:=s.unitRepeat.checkSite(s,site);err!=nil{return nil,err}
        return site,nil
    }
    if s.fieldsFunc!=nil&&origin==s.fieldsFunc{
        if err:=s.checkedFieldsFuncArguments(site);err!=nil{return nil,err}
        return site,nil
    }
    if s.joinStrings!=nil&&origin==s.joinStrings{
        if err:=s.checkedJoinArguments(site);err!=nil{return nil,err}
        return site,nil
    }
    if s.replaceOrigin(origin){
        if err:=s.checkReplaceArguments(site);err!=nil{return nil,err}
        return site,nil
    }
    if s.trimSpace!=nil&&origin==s.trimSpace{
        if err:=s.checkedTrimSpaceArguments(site);err!=nil{return nil,err}
        return site,nil
    }
    if s.splitAffixOrigin(origin){
        if err:=s.checkSplitAffixArguments(site);err!=nil{return nil,err}
        return site,nil
    }
    if origin==s.cut{
        if err:=s.checkCutArguments(site);err!=nil{return nil,err}
        return site,nil
    }
    if origin==s.splitN{
        if err:=s.checkSplitNArguments(site);err!=nil{return nil,err}
        return site,nil
    }
    if s.caseOrigin(origin){
        if err:=s.checkCaseArguments(site);err!=nil{return nil,err}
        return site,nil
    }
    if s.unit!=nil&&origin==s.origin{
        if err:=s.checkUnitIndexArguments(site);err!=nil{return nil,err}
        return site,nil
    }
    op:=site.instruction
    if len(site.expression.Args)!=2||len(op.Inputs)!=2{return nil,irUnsupported(op.Span,"different direct strings.Index source arguments")}
    for j,arg:=range site.expression.Args{
        expr:=ast.Unparen(arg)
        actual:=site.source.Info.TypeOf(expr)
        if actual==nil||!types.Identical(actual,types.Typ[types.String])&&!types.Identical(actual,types.Typ[types.UntypedString]){
            return nil,irUnsupported(op.Span,"different checked raw-string source argument")
        }
        span:=f.Values[op.Inputs[j]].Span
        if span!=s.program.SpanNode(arg)&&span!=s.program.SpanNode(expr){
            return nil,irUnsupported(op.Span,"different actual strings.Index operand provenance")
        }
    }
    return site,nil
}

// A function value is a distinct checked physical/source occurrence.
// The initial callable provider admits only the canonical Index leaf;
// Cut and SplitN still require their exact direct invocation receipts.
func(s *typedIRStringIndexProvider) checkedReference(f *IRFunction,block IRBlockID,index int)(*typedIRCheckedExternalFunctionReferenceSite,error){
    if s==nil||f==nil||block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){return nil,fmt.Errorf("missing actual strings reference site")}
    physical:=f.Blocks[block].Instrs[index]
    origin,_:=s.symbol(physical.Symbol).(*types.Func)
    if s.unit!=nil||s.trimAffixActive()||!(s.indexActive&&origin==s.origin&&typedIRStringIndexSignature(origin))&&!(s.caseOrigin(origin)&&typedIRStringCaseSignature(origin)){
        return nil,irUnsupported(physical.Span,"unproved actual selected strings function reference")
    }
    return typedIRCheckedDirectDependencyFunctionReference(s.bindings,f,block,index,origin)
}

// A checked use outside the expanded instance graph is not a generated
// operation. Permit only an exact direct call in an unreferenced,
// unexported ordinary named declaration belonging to a live Index owner.
// Retained values, nested closures, go/defer, methods, generic origins,
// init and all other stock uses remain outside this narrow receipt.
func(s *typedIRStringIndexProvider) unrootedDirectUses()map[*ast.Ident]*ast.CallExpr{
    result:=map[*ast.Ident]*ast.CallExpr{}
    if s==nil||s.unit!=nil||s.trimAffixActive()||s.program==nil||s.bindings==nil||s.bindings.Program!=s.program||s.bindings.Graph==nil{return result}
    g:=s.bindings.Graph
    if g.expanded!=len(g.instances){return result}
    referenced:=map[*types.Func]bool{}
    physical:=map[*types.Func]bool{}
    for _,pkg:=range s.program.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Info==nil{return map[*ast.Ident]*ast.CallExpr{}}
        for _,obj:=range pkg.Source.Info.Uses{
            if fn,ok:=obj.(*types.Func);ok&&fn!=nil{referenced[fn.Origin()]=true}
        }
    }
    for _,f:=range s.program.Functions{
        if fn,ok:=s.symbol(f.Symbol).(*types.Func);ok&&fn!=nil{physical[fn.Origin()]=true}
    }
    for _,instance:=range g.instances{
        if instance==nil{return map[*ast.Ident]*ast.CallExpr{}}
        if instance.Origin==nil{if instance.InitOwner{continue};return map[*ast.Ident]*ast.CallExpr{}}
        physical[instance.Origin.Origin()]=true
    }
    for fn,decl:=range g.decls{
        if fn==nil||fn.Origin()!=fn||fn.Exported()||fn.Name()=="init"||fn.Name()=="main"||
            referenced[fn]||physical[fn]||len(g.byOrigin[fn])!=0||
            decl.p==nil||decl.p.Type!=fn.Pkg()||!s.owners[decl.p.Type]||g.packages[fn.Pkg()]!=decl.p||
            decl.p.Info==nil||decl.decl==nil||decl.decl.Recv!=nil||decl.decl.Body==nil||decl.p.Info.Defs[decl.decl.Name]!=fn{continue}
        sig,ok:=fn.Type().(*types.Signature)
        if !ok||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{continue}
        for use,call:=range s.directDeclUses(decl){result[use]=call}
    }
    return result
}

// Exact checked direct Index source uses within a single original
// declaration. Neither the unrooted receipt nor provisional discovery
// accepts a retained use, nested literal, go or defer.
func(s *typedIRStringIndexProvider) directDeclUses(decl typedIRDeclaration)map[*ast.Ident]*ast.CallExpr{
    return s.directDeclUsesFor(decl,nil)
}
// pendingCut is only supplied by the temporary deferred-method census.
// It never enters the physically selected provider's allowedOrigin.
func(s *typedIRStringIndexProvider) directDeclUsesFor(decl typedIRDeclaration,pendingCut *types.Func)map[*ast.Ident]*ast.CallExpr{
    info:=decl.p.Info
    valid:=true
    sites:=map[*ast.Ident]*ast.CallExpr{}
    ast.Inspect(decl.decl.Body,func(n ast.Node)bool{
        if !valid{return false}
        switch n.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:valid=false;return false}
        call,ok:=n.(*ast.CallExpr)
        if !ok{return true}
        var use *ast.Ident
        switch target:=ast.Unparen(call.Fun).(type){
        case *ast.Ident:
            use=target
        case *ast.SelectorExpr:
            if info.Selections[target]!=nil{return true}
            qualifier,ok:=ast.Unparen(target.X).(*ast.Ident)
            if !ok{return true}
            pkg,ok:=info.Uses[qualifier].(*types.PkgName)
            if !ok||pkg.Imported()!=s.origin.Pkg(){return true}
            use=target.Sel
        }
        if use==nil{return true}
        origin,_:=info.Uses[use].(*types.Func)
        if !s.allowedOrigin(origin)&&(pendingCut==nil||origin!=pendingCut){return true}
        // Case operations require a live physical call or reference.
        if s.caseOrigin(origin)||s.splitAffixOrigin(origin)||origin==s.fieldsFunc||origin==s.joinStrings||origin==s.trimSpace||s.replaceOrigin(origin){return true}
        var result types.Type=types.Typ[types.Int]
        if origin==s.cut||origin==pendingCut{result=origin.Type().(*types.Signature).Results()}
        arity:=2
        if origin==s.splitN{result=types.NewSlice(types.Typ[types.String]);arity=3}
        if call.Ellipsis.IsValid()||len(call.Args)!=arity||!types.Identical(info.TypeOf(call.Fun),origin.Type())||
            !types.Identical(info.TypeOf(call),result){valid=false;return false}
        for j,arg:=range call.Args{
            t:=info.TypeOf(ast.Unparen(arg))
            want,untyped:=types.Typ[types.String],types.Typ[types.UntypedString]
            if j==2{want,untyped=types.Typ[types.Int],types.Typ[types.UntypedInt]}
            if t==nil||!types.Identical(t,want)&&!types.Identical(t,untyped){valid=false;return false}
        }
        sites[use]=call
        return true
    })
    if !valid{return nil}
    return sites
}

// This receipt is only a temporary allowance to reach the existing
// ordinary dynamic-method discovery pass. It does not own any import,
// emit a call or classify an unused method as reachable.
func(s *typedIRStringIndexProvider) deferredMethodUses()map[*ast.Ident]*ast.CallExpr{
    return s.deferredMethodUsesFor(nil)
}
func(s *typedIRStringIndexProvider) deferredMethodUsesFor(pendingCut *types.Func)map[*ast.Ident]*ast.CallExpr{
    result:=map[*ast.Ident]*ast.CallExpr{}
    if s==nil||s.unit!=nil||s.trimAffixActive()||s.program==nil||s.bindings==nil||s.bindings.Program!=s.program||s.bindings.Graph==nil{return result}
    g:=s.bindings.Graph
    if g.expanded!=len(g.instances){return result}
    physical:=map[*types.Func]bool{}
    for _,f:=range s.program.Functions{
        if f==nil{return map[*ast.Ident]*ast.CallExpr{}}
        if fn,ok:=s.symbol(f.Symbol).(*types.Func);ok&&fn!=nil{physical[fn.Origin()]=true}
    }
    for _,instance:=range g.instances{
        if instance==nil{return map[*ast.Ident]*ast.CallExpr{}}
        if instance.Origin==nil{if instance.InitOwner{continue};return map[*ast.Ident]*ast.CallExpr{}}
        physical[instance.Origin.Origin()]=true
    }
    for fn,decl:=range g.decls{
        if fn==nil||fn.Origin()!=fn||physical[fn]||len(g.byOrigin[fn])!=0||
            decl.p==nil||decl.p.Type!=fn.Pkg()||!s.owners[decl.p.Type]||g.packages[fn.Pkg()]!=decl.p||
            decl.p.Info==nil||decl.decl==nil||decl.decl.Recv==nil||decl.decl.Body==nil||decl.p.Info.Defs[decl.decl.Name]!=fn{continue}
        sig,ok:=fn.Type().(*types.Signature)
        if !ok||sig.Recv()==nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{continue}
        for use,call:=range s.directDeclUsesFor(decl,pendingCut){result[use]=call}
    }
    return result
}

// Rejoin all selected source uses; provisional method sites can never
// participate in final ownership and must disappear on graph growth.
func(s *typedIRStringIndexProvider) checkSourceUses(checked map[*ast.Ident]bool,unrooted,deferred map[*ast.Ident]*ast.CallExpr)error{
    return s.checkSourceUsesFor(checked,unrooted,deferred,nil)
}
func(s *typedIRStringIndexProvider) checkSourceUsesFor(checked map[*ast.Ident]bool,unrooted,deferred map[*ast.Ident]*ast.CallExpr,pendingCut *types.Func)error{
    for _,pkg:=range s.program.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Info==nil{return fmt.Errorf("missing actual strings caller source")}
        for ident,obj:=range pkg.Source.Info.Uses{
            if obj!=nil&&obj.Pkg()==s.origin.Pkg(){
                fn,_:=obj.(*types.Func)
                // Only this exact checked method source use may await
                // ordinary dynamic graph discovery. No checked physical
                // or dormant ordinary declaration can borrow it.
                provisional:=pendingCut!=nil&&fn==pendingCut&&deferred[ident]!=nil
                if !provisional&&(!s.allowedOrigin(fn)||!checked[ident]&&unrooted[ident]==nil&&deferred[ident]==nil){return irUnsupported(s.program.SpanNode(ident),"unproved checked source strings use")}
            }
        }
    }
    return nil
}

func(s *typedIRStringIndexProvider) sealSourceUses()error{
    if s==nil{return nil}
    if s.bindings==nil||s.bindings.Program!=s.program||s.bindings.Graph==nil||
        len(s.program.Functions)!=s.preparedFunctions||len(s.bindings.Graph.instances)!=s.preparedInstances||
        s.bindings.Graph.expanded!=s.preparedInstances{return fmt.Errorf("different actual final strings.Index graph")}
    actualUses:=map[*ast.Ident]bool{}
    for _,site:=range s.sites{
        actual,err:=s.checkedSite(site.caller,site.block,site.index)
        if err!=nil{return err}
        if !site.same(actual){return fmt.Errorf("changed actual final strings.Index call site")}
        var use *ast.Ident
        switch fun:=ast.Unparen(actual.expression.Fun).(type){case *ast.Ident:use=fun;case *ast.SelectorExpr:use=fun.Sel}
        if use==nil||actual.source.Info.Uses[use]!=actual.origin||!s.allowedOrigin(actual.origin){return fmt.Errorf("different actual final strings.Index/Cut source use")}
        actualUses[use]=true
    }
    type refKey struct{caller *IRFunction;block IRBlockID;index int}
    refRoster:=map[refKey]bool{}
    for _,site:=range s.references{
        if site==nil||site.caller==nil{return fmt.Errorf("missing final strings.Index function reference")}
        key:=refKey{site.caller,site.block,site.index}
        if refRoster[key]{return fmt.Errorf("duplicate final strings.Index function reference")}
        actual,err:=s.checkedReference(site.caller,site.block,site.index)
        if err!=nil{return err}
        if !site.same(actual)||actual.source.Info.Uses[actual.use]!=actual.origin{return fmt.Errorf("changed actual final strings.Index function reference")}
        actualUses[actual.use]=true
        refRoster[key]=true
    }
    for _,f:=range s.program.Functions{
        if f==nil{return fmt.Errorf("missing final strings reference frame")}
        for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
            if op.Op!=IRFuncRef{continue}
            obj:=s.symbol(op.Symbol)
            if obj!=nil&&obj.Pkg()==s.origin.Pkg()&&!refRoster[refKey{f,block.ID,j}]{
                return fmt.Errorf("unproved additional actual strings function reference")
            }
        }}
    }
    if !reflect.DeepEqual(s.checkedUses,actualUses){return fmt.Errorf("different complete actual final strings.Index physical use census")}
    if err:=s.checkSourceUses(actualUses,s.unrooted,nil);err!=nil{return err}
    if !reflect.DeepEqual(s.unrooted,s.unrootedDirectUses()){return fmt.Errorf("changed actual unrooted strings.Index source use")}
    if s.unit!=nil{if err:=s.unit.checkOperationRoster(s);err!=nil{return err}}
    s.sealed=true
    return nil
}

func prepareTypedIRStringIndexProvider(q *typedIRInterfacePlanner,b *typedIRInstanceBindings,discovery bool)(*typedIRStringIndexProvider,error){
    p:=q.program
    var indexOrigin,cutOrigin,splitNOrigin,equalFoldOrigin,toLowerOrigin,splitOrigin,prefixOrigin,suffixOrigin,repeatOrigin,fieldsOrigin,joinOrigin,trimPrefixOrigin,trimSuffixOrigin,trimOrigin,replaceOrigin,replaceAllOrigin *types.Func
    unitProfile:=typedIRMathPureOrdinaryUnit(p,p.StockProfile)
    // Only the new direct operations belong to the checked ordinary routes.
    // Explicit capsule byte lexical owners must see their original calls.
    directSplitAffixProfile:=typedIRMathPureOrdinaryCommand(p,p.StockProfile)||unitProfile
    // Do not change the existing Reader-only provider or empty import
    // treatment. Activate only on actual physical canonical operations (including Index value references).
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
        if op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
        fn,_:=p.Symbols[op.Symbol].Object.(*types.Func)
        if fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="strings"||!p.Symbols[op.Symbol].External{continue}
        switch fn.Name(){
        case "Index":
            if indexOrigin!=nil&&indexOrigin!=fn{return nil,fmt.Errorf("different actual stock Index origin")}
            indexOrigin=fn
        case "Cut":
            if cutOrigin!=nil&&cutOrigin!=fn{return nil,fmt.Errorf("different actual stock Cut origin")}
            cutOrigin=fn
        case "SplitN":
            if splitNOrigin!=nil&&splitNOrigin!=fn{return nil,fmt.Errorf("different actual stock SplitN origin")}
            splitNOrigin=fn
        case "EqualFold":
            if equalFoldOrigin!=nil&&equalFoldOrigin!=fn{return nil,fmt.Errorf("different actual stock EqualFold origin")}
            equalFoldOrigin=fn
        case "ToLower":
            if toLowerOrigin!=nil&&toLowerOrigin!=fn{return nil,fmt.Errorf("different actual stock ToLower origin")}
            toLowerOrigin=fn
        case "Split":
            if !directSplitAffixProfile{continue}
            if splitOrigin!=nil&&splitOrigin!=fn{return nil,fmt.Errorf("different actual stock Split origin")}
            splitOrigin=fn
        case "HasPrefix":
            if !directSplitAffixProfile{continue}
            if prefixOrigin!=nil&&prefixOrigin!=fn{return nil,fmt.Errorf("different actual stock HasPrefix origin")}
            prefixOrigin=fn
        case "HasSuffix":
            if !directSplitAffixProfile{continue}
            if suffixOrigin!=nil&&suffixOrigin!=fn{return nil,fmt.Errorf("different actual stock HasSuffix origin")}
            suffixOrigin=fn
        case "Replace":
            if !typedIRMathPureOrdinaryCommand(p,p.StockProfile){continue}
            if replaceOrigin!=nil&&replaceOrigin!=fn{return nil,fmt.Errorf("different actual stock Replace origin")}
            replaceOrigin=fn
        case "ReplaceAll":
            if !typedIRMathPureOrdinaryCommand(p,p.StockProfile){continue}
            if replaceAllOrigin!=nil&&replaceAllOrigin!=fn{return nil,fmt.Errorf("different actual stock ReplaceAll origin")}
            replaceAllOrigin=fn
        case "TrimSpace":
            if !typedIRMathPureOrdinaryCommand(p,p.StockProfile){continue}
            if trimOrigin!=nil&&trimOrigin!=fn{return nil,fmt.Errorf("different actual stock TrimSpace origin")}
            trimOrigin=fn
        case "TrimPrefix":
            if !typedIRMathPureOrdinaryCommand(p,p.StockProfile){continue}
            if trimPrefixOrigin!=nil&&trimPrefixOrigin!=fn{return nil,fmt.Errorf("different actual stock TrimPrefix origin")}
            trimPrefixOrigin=fn
        case "TrimSuffix":
            if !typedIRMathPureOrdinaryCommand(p,p.StockProfile){continue}
            if trimSuffixOrigin!=nil&&trimSuffixOrigin!=fn{return nil,fmt.Errorf("different actual stock TrimSuffix origin")}
            trimSuffixOrigin=fn
        case "FieldsFunc":
            if !typedIRMathPureOrdinaryCommand(p,p.StockProfile){continue}
            if fieldsOrigin!=nil&&fieldsOrigin!=fn{return nil,fmt.Errorf("different actual stock FieldsFunc origin")}
            fieldsOrigin=fn
        case "Join":
            if !typedIRMathPureOrdinaryCommand(p,p.StockProfile){continue}
            if joinOrigin!=nil&&joinOrigin!=fn{return nil,fmt.Errorf("different actual stock Join origin")}
            joinOrigin=fn
        case "Repeat":
            if !unitProfile{continue} // existing command route unchanged
            if repeatOrigin!=nil&&repeatOrigin!=fn{return nil,fmt.Errorf("different actual stock Repeat unit origin")}
            repeatOrigin=fn
        }
    }}}
    if indexOrigin==nil&&cutOrigin==nil&&splitNOrigin==nil&&equalFoldOrigin==nil&&toLowerOrigin==nil&&splitOrigin==nil&&prefixOrigin==nil&&suffixOrigin==nil&&repeatOrigin==nil&&fieldsOrigin==nil&&joinOrigin==nil&&trimPrefixOrigin==nil&&trimSuffixOrigin==nil&&trimOrigin==nil&&replaceOrigin==nil&&replaceAllOrigin==nil{return nil,nil}
    if (replaceOrigin!=nil||replaceAllOrigin!=nil)&&(indexOrigin!=nil||cutOrigin!=nil||splitNOrigin!=nil||equalFoldOrigin!=nil||toLowerOrigin!=nil||splitOrigin!=nil||prefixOrigin!=nil||suffixOrigin!=nil||repeatOrigin!=nil||fieldsOrigin!=nil||joinOrigin!=nil||trimOrigin!=nil||trimPrefixOrigin!=nil||trimSuffixOrigin!=nil){return nil,fmt.Errorf("unproved mixed selected strings replacement profile")}
    actual,err:=q.actualStockPackage("strings")
    if err!=nil{return nil,err}
    origin,_:=actual.Scope().Lookup("Index").(*types.Func)
    if !typedIRStringIndexSignature(origin)||origin.Pkg()!=actual||indexOrigin!=nil&&indexOrigin!=origin{return nil,fmt.Errorf("different canonical stock strings.Index")}
    if cutOrigin!=nil&&(!typedIRStringCutSignature(cutOrigin)||cutOrigin.Pkg()!=actual){return nil,fmt.Errorf("different canonical stock strings.Cut")}
    if splitNOrigin!=nil&&(!typedIRStringSplitNSignature(splitNOrigin)||splitNOrigin.Pkg()!=actual){return nil,fmt.Errorf("different canonical stock strings.SplitN")}
    for _,fn:=range []*types.Func{equalFoldOrigin,toLowerOrigin}{
        if fn!=nil&&(!typedIRStringCaseSignature(fn)||fn.Pkg()!=actual){return nil,fmt.Errorf("different canonical stock strings case operation")}
    }
    for _,row:=range []struct{fn *types.Func;name string}{{splitOrigin,"Split"},{prefixOrigin,"HasPrefix"},{suffixOrigin,"HasSuffix"},{trimPrefixOrigin,"TrimPrefix"},{trimSuffixOrigin,"TrimSuffix"}}{
        if row.fn!=nil&&(!typedIRStringSplitAffixSignature(row.fn,row.name)||row.fn.Pkg()!=actual){return nil,fmt.Errorf("different canonical stock "+row.name)}
    }
    for _,row:=range []struct{fn *types.Func;name string}{{replaceOrigin,"Replace"},{replaceAllOrigin,"ReplaceAll"}}{
        if row.fn!=nil&&(!typedIRStringReplaceSignature(row.fn,row.name)||row.fn.Pkg()!=actual){return nil,fmt.Errorf("different canonical stock "+row.name)}
    }
    if fieldsOrigin!=nil&&(!typedIRFieldsFuncSignature(fieldsOrigin)||fieldsOrigin.Pkg()!=actual||indexOrigin!=nil||cutOrigin!=nil||splitNOrigin!=nil||equalFoldOrigin!=nil||toLowerOrigin!=nil||splitOrigin!=nil||prefixOrigin!=nil||suffixOrigin!=nil||repeatOrigin!=nil||joinOrigin!=nil){return nil,fmt.Errorf("unproved mixed or different canonical direct stock FieldsFunc")}
    if joinOrigin!=nil&&(!typedIRJoinSignature(joinOrigin)||joinOrigin.Pkg()!=actual||indexOrigin!=nil||cutOrigin!=nil||splitNOrigin!=nil||equalFoldOrigin!=nil||toLowerOrigin!=nil||splitOrigin!=nil||prefixOrigin!=nil||suffixOrigin!=nil||repeatOrigin!=nil||fieldsOrigin!=nil){return nil,fmt.Errorf("unproved mixed or different canonical direct stock Join")}
    if trimOrigin!=nil&&(!typedIRTrimSpaceSignature(trimOrigin)||trimOrigin.Pkg()!=actual||indexOrigin!=nil||cutOrigin!=nil||splitNOrigin!=nil||equalFoldOrigin!=nil||toLowerOrigin!=nil||splitOrigin!=nil||prefixOrigin!=nil||suffixOrigin!=nil||repeatOrigin!=nil||fieldsOrigin!=nil||joinOrigin!=nil||trimPrefixOrigin!=nil||trimSuffixOrigin!=nil){return nil,fmt.Errorf("unproved mixed or different canonical direct stock TrimSpace")}
    if (trimPrefixOrigin!=nil||trimSuffixOrigin!=nil)&&(cutOrigin!=nil||equalFoldOrigin!=nil||toLowerOrigin!=nil||fieldsOrigin!=nil||joinOrigin!=nil||repeatOrigin!=nil||trimOrigin!=nil||len(p.Packages)!=2){return nil,fmt.Errorf("unproved mixed selected strings TrimPrefix/TrimSuffix operation")}
    var unit *typedIRStringDirectUnitReceipt
    if !typedIRMathPureOrdinaryCommand(p,p.StockProfile)&&unitProfile{
        if cutOrigin!=nil||equalFoldOrigin!=nil||toLowerOrigin!=nil{return nil,fmt.Errorf("unproved selected strings unit operation")}
        unit,err=prepareTypedIRStringDirectUnitReceipt(p,actual)
        if err!=nil{return nil,err}
    }
    source,err:=authenticateTypedIRStringAllOperationSourceWithReplacementAndDirectExtras(p,actual,cutOrigin!=nil,splitNOrigin!=nil,equalFoldOrigin!=nil,toLowerOrigin!=nil,splitOrigin!=nil,prefixOrigin!=nil,suffixOrigin!=nil,unit,fieldsOrigin!=nil,joinOrigin!=nil,trimPrefixOrigin!=nil,trimSuffixOrigin!=nil,trimOrigin!=nil,replaceOrigin!=nil,replaceAllOrigin!=nil)
    if err!=nil{return nil,err}
    s:=&typedIRStringIndexProvider{program:p,bindings:b,origin:origin,indexActive:indexOrigin!=nil,cut:cutOrigin,splitN:splitNOrigin,fieldsFunc:fieldsOrigin,joinStrings:joinOrigin,trimSpace:trimOrigin,replace:replaceOrigin,replaceAll:replaceAllOrigin,equalFold:equalFoldOrigin,toLower:toLowerOrigin,split:splitOrigin,hasPrefix:prefixOrigin,hasSuffix:suffixOrigin,trimPrefix:trimPrefixOrigin,trimSuffix:trimSuffixOrigin,unit:unit,repeat:repeatOrigin,source:source,owners:map[*types.Package]bool{}}
    if repeatOrigin!=nil{
        s.unitRepeat,err=prepareTypedIRStringUnitRepeatReceipt(q,unit,repeatOrigin)
        if err!=nil{return nil,err}
    }
    // No arbitrary mixed strings authority in this first route.
    // Existing Reader-only remains untouched above. Every physical
    // use and original checked source object must be one exact physically selected operation.
    for _,t:=range p.Types[1:]{
        switch v:=t.Go.(type){
        case *types.Named:if v.Obj()!=nil&&v.Obj().Pkg()==actual{return nil,fmt.Errorf("unproved strings stock named storage")}
        case *types.Alias:if v.Obj()!=nil&&v.Obj().Pkg()==actual{return nil,fmt.Errorf("unproved strings stock alias storage")}
        }
    }
    checkedUses:=map[*ast.Ident]bool{}
    for _,f:=range p.Functions{
        for _,place:=range f.Places[1:]{if obj:=s.symbol(place.Symbol);obj!=nil&&obj.Pkg()==actual{return nil,irUnsupported(place.Span,"unproved strings stock state")}}
        for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
            obj:=s.symbol(op.Symbol)
            if obj==nil||obj.Pkg()!=actual{continue}
            fn,_:=obj.(*types.Func)
            if !s.allowedOrigin(fn){return nil,irUnsupported(op.Span,"unproved mixed strings stock operation")}
            if op.Op==IRFuncRef{
                site,err:=s.checkedReference(f,block.ID,j)
                if err!=nil{return nil,err}
                if site.use==nil||site.source.Info.Uses[site.use]!=site.origin||site.origin!=fn{
                    return nil,irUnsupported(op.Span,"different actual strings.Index checked function value use")
                }
                checkedUses[site.use]=true
                s.references=append(s.references,site)
                s.owners[site.source.Type]=true
                continue
            }
            site,err:=s.checkedSite(f,block.ID,j)
            if err!=nil{return nil,err}
            var use *ast.Ident
            switch fun:=ast.Unparen(site.expression.Fun).(type){case *ast.Ident:use=fun;case *ast.SelectorExpr:use=fun.Sel}
            if use==nil||site.source.Info.Uses[use]!=site.origin||site.origin!=fn{return nil,irUnsupported(op.Span,"different actual strings.Index/Cut checked source use")}
            checkedUses[use]=true
            s.sites=append(s.sites,site)
            if repeatOrigin!=nil&&site.origin==repeatOrigin{
                if err:=s.unitRepeat.sealSite(s,site);err!=nil{return nil,err}
            }
            s.owners[site.source.Type]=true
        }}
    }
    s.unrooted=s.unrootedDirectUses()
    s.checkedUses=checkedUses
    s.preparedFunctions=len(p.Functions)
    s.preparedInstances=len(b.Graph.instances)
    var deferred map[*ast.Ident]*ast.CallExpr
    var pendingCut *types.Func
    if discovery{
        if s.cut==nil&&s.unit==nil&&s.fieldsFunc==nil&&s.joinStrings==nil&&!s.trimAffixActive()&&s.trimSpace==nil&&s.replace==nil&&s.replaceAll==nil{
            candidate,_:=actual.Scope().Lookup("Cut").(*types.Func)
            if typedIRStringCutSignature(candidate)&&candidate.Pkg()==actual{pendingCut=candidate}
        }
        deferred=s.deferredMethodUsesFor(pendingCut)
        // Preserve the complete selected-source receipt for the active
        // provider. A provisional Cut must independently authenticate
        // the extended exact SDK source, but never changes s.cut,
        // s.source, its physical sites, or its import ownership.
        if pendingCut!=nil{
            needed:=false
            for use:=range deferred{
                for _,pkg:=range p.Packages[1:]{
                    if pkg.Source==nil||pkg.Source.Info==nil{return nil,fmt.Errorf("missing actual strings caller source")}
                    if pkg.Source.Info.Uses[use]==pendingCut{needed=true;break}
                }
                if needed{break}
            }
            if needed{
                pendingSource,err:=authenticateTypedIRStringAllOperationSource(p,actual,true,s.splitN!=nil,s.equalFold!=nil,s.toLower!=nil,s.split!=nil,s.hasPrefix!=nil,s.hasSuffix!=nil)
                if err!=nil{return nil,err}
                if pendingSource==nil||!pendingSource.cut{return nil,fmt.Errorf("different provisional canonical strings.Cut source")}
                // Rejoin every already authenticated active source
                // field, including SplitN's selected UTF-8 dependency
                // receipt. Only the newly checked Cut bit may differ.
                active:=*pendingSource
                active.cut=false
                if active!=*s.source{return nil,fmt.Errorf("different provisional canonical strings.Cut source")}
            }else{pendingCut=nil}
        }
    }
    // Final preparation still requires every live Cut to have
    // materialized and passed the ordinary physical tuple/operand proof.
    if err:=s.checkSourceUsesFor(checkedUses,s.unrooted,deferred,pendingCut);err!=nil{return nil,err}
    if !discovery{if err:=s.sealSourceUses();err!=nil{return nil,err}}
    if len(s.sites)+len(s.references)==0{return nil,fmt.Errorf("no actual selected strings operation sites")}
    return s,nil
}

func(s *typedIRStringIndexProvider) revalidate()error{
    if s==nil{return nil}
    if !s.sealed{return fmt.Errorf("pending actual strings.Index source census")}
    if err:=s.sealSourceUses();err!=nil{return err}
    current,err:=authenticateTypedIRStringAllOperationSourceWithReplacementAndDirectExtras(s.program,s.source.stock,s.cut!=nil,s.splitN!=nil,s.equalFold!=nil,s.toLower!=nil,s.split!=nil,s.hasPrefix!=nil,s.hasSuffix!=nil,s.unit,s.fieldsFunc!=nil,s.joinStrings!=nil,s.trimPrefix!=nil,s.trimSuffix!=nil,s.trimSpace!=nil,s.replace!=nil,s.replaceAll!=nil)
    if err!=nil{return err}
    if *current!=*s.source{return fmt.Errorf("changed actual prepared strings.Index source")}
    if s.repeat!=nil{
        if err:=s.unitRepeat.revalidate(s);err!=nil{return err}
    }else if s.unitRepeat!=nil{return fmt.Errorf("unexpected checked unit Repeat source receipt")}
    for _,site:=range s.sites{
        actual,err:=s.checkedSite(site.caller,site.block,site.index)
        if err!=nil{return err}
        if !site.same(actual){return fmt.Errorf("changed actual prepared strings.Index call site")}
    }
    if !reflect.DeepEqual(s.unrooted,s.unrootedDirectUses()){return fmt.Errorf("changed actual unrooted strings.Index source use")}
    return nil
}

func typedIRStringIndexExpression(hay,needle string)string{
    return fmt.Sprintf("{ let __rg_hay = &(%s); let __rg_needle = &(%s); %s }",hay,needle,typedIRStringIndexRawScan)
}

func(s *typedIRStringIndexProvider) referenceInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
    var found *typedIRCheckedExternalFunctionReferenceSite
    for _,site:=range s.references{
        if site==nil{return "",true,fmt.Errorf("missing actual strings.Index function reference")}
        if site.caller==e.fn&&reflect.DeepEqual(site.instruction,i){
            if found!=nil{return "",true,fmt.Errorf("duplicate actual strings.Index function reference site")}
            found=site
        }
    }
    if found==nil||!s.owns(found.source.Type,s.origin.Pkg()){
        return "",true,irUnsupported(i.Span,"missing prepared strings.Index function reference")
    }
    actual,err:=s.checkedReference(found.caller,found.block,found.index)
    if err!=nil{return "",true,err}
    if !found.same(actual){return "",true,irUnsupported(i.Span,"changed actual strings.Index function reference")}
    if s.caseOrigin(found.origin){return typedIRStringCaseReferenceInstruction(e,i,found)}
    t,ok,err:=e.callableSignature(found.typ)
    if err!=nil{return "",true,err}
    if !ok||len(t.Params)!=2||len(t.Results)!=1||t.Variadic{return "",true,irUnsupported(i.Span,"different actual strings.Index callable ABI")}
    for _,id:=range t.Params{
        raw,err:=e.rustType(id);if err!=nil{return "",true,err}
        if raw!="Vec<u8>"{return "",true,irUnsupported(i.Span,"different raw Go string callable carrier")}
    }
    raw,err:=e.rustType(t.Results[0]);if err!=nil{return "",true,err}
    if raw!="i64"{return "",true,irUnsupported(i.Span,"different Go int callable result carrier")}
    args,pattern,err:=e.callableClosureArgs(t)
    if err!=nil{return "",true,err}
    if len(args)!=2{return "",true,irUnsupported(i.Span,"different strings.Index callable argument roster")}
    // No captured value, receiver, manual body, or provider-specific
    // invocation ABI. The ordinary callable receives both raw Go
    // strings at invocation and uses the same checked Index scan.
    expr:=typedIRStringIndexExpression(args[0],args[1])
    out,err:=e.callableAssign(i,"crate::go_callable::Func::direct(|"+pattern+"| "+expr+")")
    return out,true,err
}

func(s *typedIRStringIndexProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if !s.matchesSymbol(i.Symbol){return "",false,nil}
    if s.program!=e.p||e.fn==nil{return "",true,fmt.Errorf("different actual strings.Index provider graph")}
    if i.Op==IRFuncRef{return s.referenceInstruction(e,i)}
    var found *typedIRCheckedExternalFunctionSite
    for _,site:=range s.sites{
        if site.caller==e.fn&&reflect.DeepEqual(site.instruction,i){if found!=nil{return "",true,fmt.Errorf("duplicate actual strings.Index site")};found=site}
    }
    if found==nil||!s.owns(found.source.Type,s.origin.Pkg()){return "",true,irUnsupported(i.Span,"missing prepared strings.Index source site")}
    actual,err:=s.checkedSite(found.caller,found.block,found.index)
    if err!=nil{return "",true,err}
    if !found.same(actual){return "",true,irUnsupported(i.Span,"changed actual strings.Index site")}
    if s.repeat!=nil&&found.origin==s.repeat{
        if s.unitRepeat==nil||!s.unitRepeat.matches(s){return "",true,irUnsupported(i.Span,"missing actual checked unit Repeat receipt")}
        if _,ok:=s.unitRepeat.sites[typedIRStringUnitRepeatPoint{found.caller,found.block,found.index}];!ok{
            return "",true,irUnsupported(i.Span,"missing actual checked unit Repeat sampled bound")
        }
        return typedIRRawStringRepeatInstruction(e,i)
    }
    if s.fieldsFunc!=nil&&found.origin==s.fieldsFunc{return typedIRFieldsFuncInstruction(e,i)}
    if s.joinStrings!=nil&&found.origin==s.joinStrings{return typedIRJoinInstruction(e,i)}
    if s.replaceOrigin(found.origin){return typedIRStringReplaceInstruction(e,i,found.origin)}
    if s.trimSpace!=nil&&found.origin==s.trimSpace{return typedIRTrimSpaceInstruction(e,i)}
    if s.splitAffixOrigin(found.origin){return typedIRStringSplitAffixInstruction(e,i,found.origin)}
    if found.origin==s.splitN{return typedIRStringSplitNInstruction(e,i)}
    if s.caseOrigin(found.origin){return typedIRStringCaseInstruction(e,i,found.origin)}
    for _,v:=range i.Inputs{
        t,err:=e.valueType(v);if err!=nil{return "",true,err}
        rust,err:=e.rustType(t);if err!=nil{return "",true,err}
        if rust!="Vec<u8>"{return "",true,irUnsupported(i.Span,"different raw Go string carrier")}
    }
    if found.origin==s.cut{return typedIRStringCutInstruction(e,i)}
    if len(i.Results)==1{
        t,err:=e.valueType(i.Results[0]);if err!=nil{return "",true,err}
        rust,err:=e.rustType(t);if err!=nil{return "",true,err}
        if rust!="i64"{return "",true,irUnsupported(i.Span,"different Go int result carrier")}
    }
    // Values were already evaluated by Go lowering. Borrow immutable
    // byte strings, guard lengths before subtraction and search left
    // to right. No UTF-8, allocation, locale, or private CPU behavior.
    expr:=typedIRStringIndexExpression(e.value(i.Inputs[0]),e.value(i.Inputs[1]))
    if len(i.Results)==0{return "let _ = "+expr+";\n",true,nil}
    return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}

