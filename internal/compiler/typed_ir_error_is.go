package compiler

import (
    "crypto/sha256"
    "fmt"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strings"
)

// These are the exact exported anonymous interface method signatures
// used by selected errors.Is, not named stand-in interfaces or new
// native operations. Reuse the common package-aware MethodKey identity.
func(q *typedIRInterfacePlanner) nativeErrorIsMethod()(typedIRMethodID,error){
    errorType:=types.Universe.Lookup("error").Type()
    sig:=types.NewSignatureType(nil,nil,nil,types.NewTuple(types.NewVar(token.NoPos,nil,"",errorType)),
        types.NewTuple(types.NewVar(token.NoPos,nil,"",types.Typ[types.Bool])),false)
    return q.methodID(types.NewFunc(token.NoPos,nil,"Is",sig),sig)
}
func(q *typedIRInterfacePlanner) nativeErrorManyUnwrapMethod()(typedIRMethodID,error){
    errorType:=types.Universe.Lookup("error").Type()
    sig:=types.NewSignatureType(nil,nil,nil,types.NewTuple(),
        types.NewTuple(types.NewVar(token.NoPos,nil,"",types.NewSlice(errorType))),false)
    return q.methodID(types.NewFunc(token.NoPos,nil,"Unwrap",sig),sig)
}

// The first single-unwrap provider deliberately does not grant a
// multi-error traversal. Reject any actually boxed concrete error
// type in this closed concrete program that can expose the omitted
// structural method. This conservative census is independent of
// source/caller spelling and may refuse an unrelated boxed error.
// The existing private native errorString and single wrapError
// constructors have no multi-unwrap method; there is no typed Join
// provider. Future native error types must preserve this boundary.
func(s *preparedTypedIRStock) checkErrorIsSingleUnwrapDomain(many typedIRMethodID)error{
    if s==nil||s.program==nil||s.owner==nil||s.owner.program!=s.program||many==0{
        return fmt.Errorf("missing actual errors.Is single-unwrap method census")
    }
    p,q:=s.program,s.owner
    errorIface,_:=types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
    if errorIface==nil{return fmt.Errorf("missing checked builtin error interface")}
    for _,actual:=range q.dynamic{
        if actual==nil||actual.ID==0||int(actual.ID)>=len(p.Types)||actual.Go==nil||p.Types[actual.ID].Go==nil||
            !types.Identical(actual.Go,p.Types[actual.ID].Go){
            return fmt.Errorf("different actual dynamic type in errors.Is domain")
        }
        if !q.boxed[actual.ID]||!types.Implements(actual.Go,errorIface){continue}
        for _,method:=range actual.Methods{
            if method.ID==many{
                return fmt.Errorf("typed-ir errors.Is multi-unwrapper dynamic family is not yet implemented: %s",actual.Go)
            }
        }
    }
    return nil
}

// errors.Is observes reflectlite.TypeOf(target).Comparable(). The
// captured Go type and its canonical equality adapter already carry
// this language property in TypeInfo; do not translate unsafe ABI
// layout or admit any reflectlite/runtime function. Authenticate
// precisely the selected defining source files of that observation
// and their real selected dependency edges. This is not whole-package
// source, assembly, initialization, or reflection authority.
type typedIRErrorIsDefinitionReceipt struct{
    path,dir,goOrder,compiledOrder string
}
type typedIRErrorIsComparableSource struct{
    profile *typedIRStockProfile
    root string
    definitions [2]typedIRErrorIsDefinitionReceipt
}

func authenticateTypedIRErrorIsComparableSource(profile *typedIRStockProfile)(*typedIRErrorIsComparableSource,error){
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
        !filepath.IsAbs(profile.GoRoot){
        return nil,fmt.Errorf("errors.Is comparability requires the actual selected Go 1.26.3 linux/amd64 profile")
    }
    root,err:=filepath.EvalSymlinks(profile.GoRoot);if err!=nil{return nil,err}
    receipt:=&typedIRErrorIsComparableSource{profile:profile,root:root}
    hasDependency:=func(owner,dep string)bool{
        m,ok:=profile.packages[owner]
        if !ok||!m.Standard||!m.Goroot||m.ImportPath!=owner||m.ForTest!=""||m.Export==""{return false}
        for _,path:=range m.Imports{if path==dep{return true}}
        return false
    }
    if !hasDependency("errors","internal/reflectlite")||!hasDependency("internal/reflectlite","internal/abi"){
        return nil,fmt.Errorf("missing actual selected errors.Is comparability dependency edges")
    }
    pins:=[]struct{path,name,file,digest string}{
        {"internal/reflectlite","reflectlite","type.go","5ce048cf76070f0c0734694bc5c15e96886bd44f726c32f5f72ca33a1c5f94dd"},
        {"internal/abi","abi","type.go","b7245bd743802e2b5eced71a1f87963c395c2536cd7ea1b77f2364d20a79bf3d"},
    }
    for index,pin:=range pins{
        m,ok:=profile.packages[pin.path]
        if !ok||!m.Standard||!m.Goroot||m.ImportPath!=pin.path||m.Name!=pin.name||
            m.ForTest!=""||m.Export==""||!filepath.IsAbs(m.Dir){
            return nil,fmt.Errorf("missing actual errors.Is defining source metadata: %s",pin.path)
        }
        dir:=filepath.Join(root,"src",filepath.FromSlash(pin.path))
        actual,err:=filepath.EvalSymlinks(m.Dir)
        if err!=nil||actual!=dir{return nil,fmt.Errorf("different actual stock defining directory: %s",pin.path)}
        canonical,err:=filepath.EvalSymlinks(dir)
        if err!=nil||canonical!=dir{return nil,fmt.Errorf("noncanonical stock defining directory: %s",pin.path)}
        selected,err:=typedIRStockInventoryNames(dir,m.GoFiles,false);if err!=nil{return nil,err}
        compiled,err:=typedIRStockInventoryNames(dir,profile.compiledGoFiles[pin.path],true);if err!=nil{return nil,err}
        if !typedIRStockInventorySameSet(selected,compiled)||
            !typedIRRuntimeTargetSelectedOnce(selected,pin.file)||!typedIRRuntimeTargetSelectedOnce(compiled,pin.file){
            return nil,fmt.Errorf("missing independently selected errors.Is defining Go source: %s/%s",pin.path,pin.file)
        }
        file:=filepath.Join(dir,pin.file)
        physical,err:=filepath.EvalSymlinks(file)
        if err!=nil||physical!=file{return nil,fmt.Errorf("noncanonical errors.Is defining source: %s",pin.path)}
        info,err:=os.Lstat(file)
        if err!=nil||!info.Mode().IsRegular(){return nil,fmt.Errorf("nonregular errors.Is defining source: %s",pin.path)}
        contents,err:=os.ReadFile(file);if err!=nil{return nil,err}
        if fmt.Sprintf("%x",sha256.Sum256(contents))!=pin.digest{
            return nil,fmt.Errorf("pinned errors.Is defining source differs: %s/%s",pin.path,pin.file)
        }
        receipt.definitions[index]=typedIRErrorIsDefinitionReceipt{path:pin.path,dir:dir,
            goOrder:strings.Join(selected,"\x00"),compiledOrder:strings.Join(compiled,"\x00")}
    }
    return receipt,nil
}
func(a *typedIRErrorIsComparableSource) same(b *typedIRErrorIsComparableSource)bool{
    return a!=nil&&b!=nil&&*a==*b
}
