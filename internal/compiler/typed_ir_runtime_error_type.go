package compiler

// A source-only import receipt for the actual checked stock runtime.Error
// interface. This admits the canonical type metadata, never a runtime
// function, state, method call, interface implementation or fault carrier.
// Ordinary interface planning and verification still own every dynamic
// assertion/dispatch and the separate recovery owner owns language traps.

import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
)

type typedIRRuntimeErrorTypeSource struct {
    root, compiledFile string
}

func authenticateTypedIRRuntimeErrorTypeSource(profile *typedIRStockProfile, target *typedIRRuntimeTargetSource) (*typedIRRuntimeErrorTypeSource,error) {
    if profile==nil||target==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
        !filepath.IsAbs(profile.GoRoot)||!filepath.IsAbs(target.root){
        return nil,fmt.Errorf("runtime.Error type-only receipt requires the selected Go 1.26.3 linux/amd64 profile")
    }
    root,err:=filepath.EvalSymlinks(profile.GoRoot)
    if err!=nil{return nil,err}
    if root!=target.root{return nil,fmt.Errorf("different actual runtime.Error Go source root")}
    m,ok:=profile.packages["runtime"]
    if !ok||!m.Standard||!m.Goroot||m.ImportPath!="runtime"||m.Name!="runtime"||m.ForTest!=""||
        m.Export==""||!filepath.IsAbs(m.Dir)||!typedIRRuntimeTargetSelectedOnce(m.GoFiles,"error.go"){
        return nil,fmt.Errorf("missing actual selected runtime.Error defining source")
    }
    dir:=filepath.Join(root,"src","runtime")
    actual,err:=filepath.EvalSymlinks(m.Dir)
    if err!=nil{return nil,err}
    physical,err:=filepath.EvalSymlinks(dir)
    if err!=nil{return nil,err}
    if actual!=dir||physical!=dir{return nil,fmt.Errorf("different actual runtime.Error source directory")}
    compiled,ok:=typedIRRuntimeTargetCompiledFile(dir,profile.compiledGoFiles["runtime"],"error.go")
    if !ok{return nil,fmt.Errorf("missing actual compiled runtime.Error defining source")}
    filename:=filepath.Join(dir,"error.go")
    info,err:=os.Lstat(filename)
    if err!=nil{return nil,err}
    if !info.Mode().IsRegular(){return nil,fmt.Errorf("runtime.Error defining source is not regular")}
    data,err:=os.ReadFile(filename)
    if err!=nil{return nil,err}
    if len(data)!=10023||fmt.Sprintf("%x",sha256.Sum256(data))!="138957e6d2a126af0d6b2d032466fbe2bc3c95bb57b058a00987e814b2385e1f"{
        return nil,fmt.Errorf("runtime.Error defining source digest differs")
    }
    return &typedIRRuntimeErrorTypeSource{root:root,compiledFile:compiled},nil
}

func(q *typedIRRuntimeTargetProvider) runtimeErrorTypeObject(obj types.Object) bool {
    name,ok:=obj.(*types.TypeName)
    return q!=nil&&q.stock!=nil&&q.stock.Path()=="runtime"&&ok&&name!=nil&&name.Pkg()==q.stock&&
        name.Name()=="Error"&&!name.IsAlias()&&q.stock.Scope().Lookup("Error")==name
}

func(q *typedIRRuntimeTargetProvider) checkedRuntimeErrorType(obj types.Object) (*types.Named,error) {
    if !q.runtimeErrorTypeObject(obj){return nil,fmt.Errorf("different actual canonical runtime.Error type object")}
    named,ok:=obj.Type().(*types.Named)
    if !ok||named.Obj()!=obj||named.Origin()!=named||named.TypeArgs().Len()!=0||named.TypeParams().Len()!=0{
        return nil,fmt.Errorf("different actual canonical runtime.Error named type")
    }
    iface,ok:=named.Underlying().(*types.Interface)
    if !ok||!iface.Complete().IsMethodSet()||iface.NumMethods()!=2{
        return nil,fmt.Errorf("different actual canonical runtime.Error method set")
    }
    builtin:=types.Universe.Lookup("error")
    if builtin==nil{return nil,fmt.Errorf("missing actual predeclared error type")}
    ordinary,ok:=builtin.Type().Underlying().(*types.Interface)
    if !ok||ordinary.Complete().NumMethods()!=1{return nil,fmt.Errorf("missing actual predeclared error method")}
    expected:=ordinary.Method(0)
    var errorMethod,runtimeMethod *types.Func
    for j:=0;j<iface.NumMethods();j++{
        method:=iface.Method(j)
        switch method.Name(){case "Error":errorMethod=method;case "RuntimeError":runtimeMethod=method}
    }
    if errorMethod!=expected||runtimeMethod==nil||runtimeMethod.Pkg()!=q.stock{
        return nil,fmt.Errorf("different actual runtime.Error or predeclared error method identity")
    }
    signature,ok:=runtimeMethod.Type().(*types.Signature)
    if !ok||signature.Variadic()||signature.TypeParams().Len()!=0||signature.RecvTypeParams().Len()!=0||
        signature.Params().Len()!=0||signature.Results().Len()!=0{
        return nil,fmt.Errorf("different actual runtime.Error distinguishing method signature")
    }
    if !types.Implements(named,ordinary){return nil,fmt.Errorf("runtime.Error does not contain the actual predeclared error method")}
    return named,nil
}

func(q *typedIRRuntimeTargetProvider) checkedRuntimeErrorTypeUse(owner *types.Package,info *types.Info,expr ast.Expr,obj types.Object) error {
    named,err:=q.checkedRuntimeErrorType(obj)
    if err!=nil{return err}
    if owner==nil||info==nil||expr==nil||q.errorTypeSites==nil{
        return fmt.Errorf("missing actual checked runtime.Error type-only site")
    }
    tv,ok:=info.Types[expr]
    if !ok||!tv.IsType()||tv.Type!=named||tv.Value!=nil{
        return fmt.Errorf("runtime.Error use is not its actual checked type expression")
    }
    if q.errorType!=nil&&q.errorType!=named{return fmt.Errorf("different actual runtime.Error type-only identity")}
    if _,exists:=q.errorTypeSites[expr];exists{return fmt.Errorf("duplicate actual runtime.Error type-only site")}
    if q.errorSource==nil{
        q.errorSource,err=authenticateTypedIRRuntimeErrorTypeSource(q.profile,q.source)
        if err!=nil{return err}
    }
    q.errorType=named
    q.errorTypeSites[expr]=owner
    return nil
}

// Permit only the exact original imported named interface as an IR type
// (or type-only symbol metadata). Runtime-valued symbols and every
// runtime-package operation/place still follow the existing refusal.
func(q *typedIRRuntimeTargetProvider) runtimeErrorTypeMetadata(id IRTypeID) bool {
    if q==nil||q.program==nil||q.errorSource==nil||q.errorType==nil||len(q.errorTypeSites)==0||
        id==0||int(id)>=len(q.program.Types){return false}
    t:=q.program.Types[id]
    if t.ID!=id||t.Go!=q.errorType||t.Kind!=IRTypeNamed||t.Underlying==0||int(t.Underlying)>=len(q.program.Types){
        return false
    }
    under:=q.program.Types[t.Underlying]
    return under.ID==t.Underlying&&under.Kind==IRTypeInterface&&under.Go!=nil&&types.Identical(under.Go,q.errorType.Underlying())
}
