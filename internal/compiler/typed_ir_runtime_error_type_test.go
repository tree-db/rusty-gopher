package compiler

import (
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "testing"
)

// This is a checked source/IR receipt test, not a runtime.Error
// representation or dynamic recovery test.
func typedIRRuntimeErrorTypeFixture(t *testing.T,source string) *IRProgram {
    t.Helper()
    dir:=t.TempDir()
    if err:=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte("module example.test/runtime-error-type\n\ngo 1.23\n"),0600);err!=nil{t.Fatal(err)}
    if err:=os.WriteFile(filepath.Join(dir,"main.go"),[]byte(source),0600);err!=nil{t.Fatal(err)}
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil||p==nil||p.StockProfile==nil||p.Compiler==nil||p.archiveSource!=nil||p.manualPlan!=nil{
        t.Fatal("actual checked ordinary source",err)
    }
    return p
}

// Failure-only actual checker/physical evidence. A changed SDK export
// representation or later lowering shape must be measured, not inferred
// from the spelling of runtime.Error.
func typedIRRuntimeErrorTypeDiagnostic(t *testing.T,p *IRProgram){
    t.Helper()
    if p==nil{return}
    expected:=types.Universe.Lookup("error").Type().Underlying().(*types.Interface).Complete().Method(0)
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil||pkg.Source.Info==nil{continue}
        for _,dep:=range pkg.Source.Type.Imports(){
            if dep.Path()!="runtime"{continue}
            obj:=dep.Scope().Lookup("Error")
            t.Logf("RUNTIME_ERROR_CHECKED_SOURCE owner=%s stock=%p object=%T node=%v",pkg.Source.Type.Path(),dep,obj,obj)
            var named *types.Named
            if obj!=nil{named,_=obj.Type().(*types.Named)}
            if named!=nil{
                if iface,ok:=named.Underlying().(*types.Interface);ok{
                    iface.Complete()
                    t.Logf("RUNTIME_ERROR_METHOD_SET type=%v methods=%d explicit=%d embeddings=%d method_set=%t",named,iface.NumMethods(),iface.NumExplicitMethods(),iface.NumEmbeddeds(),iface.IsMethodSet())
                    for j:=0;j<iface.NumMethods();j++{m:=iface.Method(j);t.Logf("RUNTIME_ERROR_METHOD name=%s package=%v sig=%v universe_error_identity=%t",m.Name(),m.Pkg(),m.Type(),m==expected)}
                    for j:=0;j<iface.NumEmbeddeds();j++{t.Logf("RUNTIME_ERROR_EMBEDDED type=%v",iface.EmbeddedType(j))}
                }
            }
            for _,file:=range pkg.Source.Files{
                ast.Inspect(file,func(n ast.Node)bool{
                    var expr ast.Expr
                    switch x:=n.(type){
                    case *ast.SelectorExpr:if obj!=nil&&pkg.Source.Info.Uses[x.Sel]==obj{expr=x}
                    case *ast.Ident:if obj!=nil&&pkg.Source.Info.Uses[x]==obj{expr=x}
                    }
                    if expr!=nil{tv,ok:=pkg.Source.Info.Types[expr];if ok{t.Logf("RUNTIME_ERROR_TYPE_SITE span=%v checked_type=%v is_type=%t actual_named_identity=%t",p.SpanNode(expr),tv.Type,tv.IsType(),tv.Type==named)}}
                    return true
                })
            }
        }
    }
    for _,typ:=range p.Types[1:]{
        var obj *types.TypeName
        switch x:=typ.Go.(type){case *types.Named:obj=x.Obj();case *types.Alias:obj=x.Obj()}
        if obj!=nil&&obj.Pkg()!=nil&&obj.Pkg().Path()=="runtime"{t.Logf("RUNTIME_ERROR_PHYSICAL_TYPE id=%d kind=%d type=%v underlying=%d",typ.ID,typ.Kind,typ.Go,typ.Underlying)}
    }
    for _,row:=range p.Symbols[1:]{
        if row.Object!=nil&&row.Object.Pkg()!=nil&&row.Object.Pkg().Path()=="runtime"{
            t.Logf("RUNTIME_ERROR_PHYSICAL_SYMBOL id=%d object=%v kind=%d type=%d external=%t global=%t package=%d",row.ID,row.Object,row.Kind,row.Type,row.External,row.Global,row.Package)
        }
    }
}

func TestTypedIRCanonicalRuntimeErrorTypeOnlySource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RG_RECOVER3_SOURCE_REQUIRED")=="1")
    tests:=[]struct{
        label,source string
        errors,goos,goarch,gosched,dynamicError int
        concurrency bool
    }{
        {"qualified",`package main
import r "runtime"
func main(){var v any; e,ok:=v.(r.Error);if ok{println(e.Error())};println(ok)}
`,1,0,0,0,1,false},
        {"dot-and-constant",`package main
import . "runtime"
func main(){var v any;_,ok:=v.(Error);println(ok,GOARCH)}
`,1,0,1,0,0,false},
        {"mixed-scheduler-type",`package main
import "runtime"
func worker(){}
func main(){var v any;_,ok:=v.(runtime.Error);println(ok);go worker();runtime.Gosched()}
`,1,0,0,1,0,false},
        {"old-scheduler-only",`package main
import "runtime"
func worker(){}
func main(){go worker();runtime.Gosched()}
`,0,0,0,1,0,true},
        {"local-lookalike",`package main
import "runtime"
type Error interface{ Error() string; RuntimeError() }
func main(){var v any;_,ok:=v.(Error);println(ok,runtime.GOOS)}
`,0,1,0,0,0,false},
    }
    for _,tc:=range tests{t.Run(tc.label,func(t *testing.T){
        p:=typedIRRuntimeErrorTypeFixture(t,tc.source)
        b,err:=prepareTypedIRReachableFunctions(p)
        if err!=nil||b==nil||b.Graph==nil{t.Fatal("actual ordinary graph",err)}
        if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual ordinary lowering",err)}
        if err=verifyTypedIR(p);err!=nil{t.Fatal("ordinary physical verifier",err)}
        q,err:=prepareTypedIRRuntimeTargetProvider(p,p.StockProfile,b)
        if err!=nil||q==nil||q.stock==nil||len(q.owners)!=1{typedIRRuntimeErrorTypeDiagnostic(t,p);t.Fatal("actual runtime source receipt",err)}
        var owner *types.Package
        for o,r:=range q.owners{
            owner=o
            if r.imports!=1||r.errorTypes!=tc.errors||r.goos!=tc.goos||r.goarch!=tc.goarch||r.gosched!=tc.gosched{
                t.Fatal("different complete runtime source receipt",r)
            }
        }
        if owner==nil||!q.ownsStandardImport(owner,q.stock)||q.ownsConcurrencyLeaf(p,owner,q.stock)!=tc.concurrency||
            len(q.errorTypeSites)!=tc.errors||len(q.schedulerCalls)!=tc.gosched||
            (q.errorSource!=nil)!=(tc.errors!=0)||(q.errorType!=nil)!=(tc.errors!=0)||(q.scheduler!=nil)!=(tc.gosched!=0){
            t.Fatal("different exact ordinary/concurrency/runtime-type ownership")
        }
        var canonical IRTypeID
        if tc.errors!=0{
            for id,typ:=range p.Types[1:]{if typ.Go==q.errorType{
                if canonical!=0||!q.runtimeErrorTypeMetadata(IRTypeID(id+1)){t.Fatal("different canonical runtime.Error IR metadata")}
                canonical=IRTypeID(id+1)
            }}
            if canonical==0{t.Fatal("missing actual runtime.Error IR type")}
        }
        casts,scheduler,dynamic,spawns:=0,0,0,0
        var assertionBool IRTypeID
        builtinError:=types.Universe.Lookup("error").Type().Underlying().(*types.Interface).Complete().Method(0)
        for _,f:=range p.Functions{
            for _,place:=range f.Places[1:]{if q.runtimeObject(place.Symbol)!=nil{t.Fatal("unexpected runtime place")}}
            for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
                if obj:=q.runtimeObject(op.Symbol);obj!=nil{
                    if q.schedulerObject(obj){
                        if q.checkSchedulerCall(f,op)!=nil{t.Fatal("different actual scheduler operation",op.Op)}
                        scheduler++
                    }else if _,err:=q.checkedConstant(obj);err!=nil||op.Op!=IRConst{
                        t.Fatal("unexpected executable runtime operation",op.Op,err)
                    }
                }
                if op.Op==IRGo{spawns++}
                if canonical!=0&&op.Op==IRTypeAssert&&op.Type==canonical{
                    if len(op.Results)!=2||op.Callee!=0||op.Symbol!=0||len(op.Inputs)!=1{t.Fatal("different ordinary comma-ok assertion")}
                    assertionBool=f.Values[op.Results[1]].Type
                    casts++
                }
                if op.Op==IRCallInterface&&op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Object==builtinError{
                    dynamic++
                }
            }}
        }
        if casts!=tc.errors||scheduler!=tc.gosched||dynamic!=tc.dynamicError||spawns!=tc.gosched{
            t.Fatal("different actual type-only vs ordinary operation census",casts,scheduler,dynamic,spawns)
        }
        if err=q.revalidate(p,p.StockProfile);err!=nil{t.Fatal("actual runtime import receipt revalidation",err)}
        t.Logf("RUNTIME_ERROR_TYPE_ONLY case=%s actual_type_sites=%d casts=%d checked_scheduler_calls=%d ordinary_dynamic_error=%d concurrency_leaf=%t",
            tc.label,len(q.errorTypeSites),casts,scheduler,dynamic,tc.concurrency)
        if tc.errors!=0{
            source:=p.SourcePackage(p.packageIDs[owner])
            if source==nil||source.Info==nil{t.Fatal("missing actual runtime.Error source owner")}
            for expr:=range q.errorTypeSites{
                saved:=source.Info.Types[expr]
                changed:=saved
                changed.Type=types.Universe.Lookup("error").Type()
                source.Info.Types[expr]=changed
                if err=q.revalidate(p,p.StockProfile);err==nil{t.Fatal("stale same-source runtime.Error receipt accepted")}
                source.Info.Types[expr]=saved
            }
            old:=p.Types[canonical]
            if assertionBool==0||!types.Identical(p.Types[assertionBool].Go,types.Typ[types.Bool]){
                t.Fatal("different actual assertion bool result")
            }
            changed:=old;changed.Underlying=assertionBool
            p.Types[canonical]=changed
            if err=q.revalidate(p,p.StockProfile);err==nil{t.Fatal("stale runtime.Error physical type metadata accepted")}
            p.Types[canonical]=old
            if err=q.revalidate(p,p.StockProfile);err!=nil{t.Fatal("restored original runtime.Error receipt",err)}
        }
    })}
    refusals:=map[string]string{
        "runtime-function":`package main
import "runtime"
func unused(){runtime.GC()}
func main(){var v any;_,ok:=v.(runtime.Error);println(ok)}
`,
        "other-runtime-type":`package main
import "runtime"
func unused(){var s runtime.MemStats;_ = s}
func main(){var v any;_,ok:=v.(runtime.Error);println(ok)}
`,
        "runtime-method":`package main
import "runtime"
func unused(e runtime.Error){e.RuntimeError()}
func main(){var v any;_,ok:=v.(runtime.Error);println(ok)}
`,
        "blank-runtime":`package main
import _ "runtime"
func main(){}
`,
    }
    for label,source:=range refusals{t.Run(label,func(t *testing.T){
        p:=typedIRRuntimeErrorTypeFixture(t,source)
        // Census the complete selected original source before reachability
        // can omit the adjacent actual unsupported runtime use.
        if q,err:=prepareTypedIRRuntimeTargetProvider(p,p.StockProfile);err==nil||q!=nil{
            t.Fatal("runtime.Error type metadata must not own adjacent runtime use",err)
        }
    })}
}
