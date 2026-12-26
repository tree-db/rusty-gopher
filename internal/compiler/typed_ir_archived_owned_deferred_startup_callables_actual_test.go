//go:build rg_archived_deferred_startup_callables

package compiler

import (
    "encoding/json"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "testing"
)

// A new neutral actual archive registry. Its checked initializer
// contains both an eager allocation and source callable values,
// and separate unentered source bodies can read those globals.
const archivedDeferredNeutralBase=`package base
type inner struct{active map[int]bool; run func(int)int}
type outer struct{inner inner; other func(int)int}
func first(v int)int{return v+1}
func second(v int)int{return v+2}
func factory()func(int)int{return first}
var stored=&outer{inner:inner{active:make(map[int]bool),run:first},other:second}
var closure=func(v int)int{return first(v)}
var direct=first
var nested=&outer{inner:inner{run:func(v int)int{return second(v)}}}
var factoryValue=factory()
var immediate=func(v int)int{return second(v)}(3)
var directCall=first(4)
var Exported=first
func Read(v int)int{return stored.inner.run(v)+stored.other(v)+closure(v)+direct(v)}
`
const archivedDeferredNeutralMiddle=`package middle
import "example.test/base"
func Read(v int)int{return base.Read(v)}
`
const archivedDeferredNeutralCommand=`package main
import "example.test/middle"
func main(){println(middle.Read(7))}
`

func TestTypedIRArchivedDeferredStartupActualSourceRegistry(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Fatal("actual neutral archive registry requires pinned Linux/amd64 Go1.26.3")}
    archiveTestProfile(t)
    cache,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    for key,leaf:=range map[string]string{"GOPATH":"gopath","GOCACHE":"build"}{
        d:=filepath.Join(cache,leaf);if err=os.Mkdir(d,0700);err!=nil{t.Fatal(err)};t.Setenv(key,d)
    }
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:archivedDeferredNeutralBase,middle:archivedDeferredNeutralMiddle,main:archivedDeferredNeutralCommand})
    // Actual cache-only driver/source/export acquisition. No executable
    // application is built or run, no manual/provider/IR is installed.
    p,err:=loadTypedIROwnedArchiveAuthor(app,".");if err!=nil{t.Fatal(err)}
    if p==nil||p.archiveSource==nil||!p.archiveSource.ownedAuthor||p.Entry!=0||p.ownedV7!=nil||p.manualPlan!=nil||
        len(p.Types)!=1||len(p.Symbols)!=1||len(p.InitPackages)!=3{t.Fatal("different source-only actual author registry")}
    plan,err:=typedIRArchivedOwnedDeferredStartupCallables(p);if err!=nil{t.Fatal(err)}
    rows:=plan.receipts();if len(rows)!=5{t.Fatalf("different actual source-only stored callable roster: %+v",rows)}
    want:=map[string][]struct{path,target string}{
        "stored":{{"inner.run","first"},{"other","second"}},
        "closure":{{"",""}},
        "direct":{{"","first"}},
        "nested":{{"inner.run",""}},
    }
    seen:=map[string]int{}
    base:=p.Compiler.pkgs["example.test/base"]
    if base==nil||base.Info==nil||base.Type==nil{t.Fatal("missing actual selected donor source")}
    join:=func(fields []string)string{out:="";for _,f:=range fields{if out!=""{out+="."};out+=f};return out}
    for _,row:=range rows{
        name:=row.Global.Name
        accepted,ok:=want[name];index:=seen[name];seen[name]++
        if !ok||index>=len(accepted)||row.Package!="example.test/base"||row.Root.Index>=len(base.Info.InitOrder)||
            row.Root.GoSHA256!=typedIRManualDigest([]byte(archivedDeferredNeutralBase))||
            row.Root.GoFile!="@modules/example.test/base@v1.0.0/same.go"||row.Global.GoFile!=row.Root.GoFile||
            join(row.FieldPath)!=accepted[index].path||row.OperandSHA256==""||
            row.Disposition!="actual_selected_source_value_registration_body_demand_and_storage_effect_unproved_no_provider_or_omission"{
            t.Fatalf("different actual checked source registration: %+v",row)
        }
        init:=base.Info.InitOrder[row.Root.Index]
        if init==nil||len(init.Lhs)!=1||init.Lhs[0].Name()!=name{t.Fatal("different exact original checked InitOrder")}
        if accepted[index].target!=""{
            if row.Kind!="source_function_value_registration"||row.Target==nil||row.Target.Function!=accepted[index].target||
                len(row.TargetCalls)==0||len(row.TargetReferences)==0||len(row.ClosureCalls)!=0{t.Fatalf("different actual source target refs: %+v",row)}
            origin:=base.Type.Scope().Lookup(row.Target.Function).(*types.Func)
            matched:=0
            for use,b:=range plan.functions{
                if b.receipt.OperandStart!=row.OperandStart||b.receipt.Root.Owner!=row.Root.Owner{continue}
                if !plan.matchFunctionValueInRoot(origin,use,init.Rhs)||plan.matchFunctionValueInRoot(origin,use,&ast.Ident{Name:"differentRoot"}){t.Fatal("different actual registered source identity")}
                matched++
            }
            if matched!=1{t.Fatal("missing exact registered source operand")}
        }else{
            if row.Kind!="source_closure_value_registration"||row.Target!=nil||len(row.ClosureCalls)!=1||
                row.ClosureCalls[0].ClosureDepth==0||row.ClosureCalls[0].Kind!="direct_function"{t.Fatalf("different actual closure body observation: %+v",row)}
            matched:=0
            for literal,b:=range plan.closures{
                if b.receipt.OperandStart!=row.OperandStart||b.receipt.Root.Owner!=row.Root.Owner{continue}
                if !plan.matchClosureInRoot(literal,init.Rhs)||plan.matchClosureInRoot(literal,&ast.Ident{Name:"differentRoot"}){t.Fatal("different actual closure registration root")}
                matched++
            }
            if matched!=1{t.Fatal("missing exact actual registered closure operand")}
        }
        if name=="stored"{
            if len(row.RootCalls)!=1||row.RootCalls[0].Kind!="builtin"||row.RootCalls[0].Name!="make"||
                row.RootCalls[0].ClosureDepth!=0||len(row.RootGlobalReferences)!=2{
                t.Fatalf("eager sibling allocation or observer roster lost: %+v",row)
            }
        }
    }
    for name,expected:=range want{if seen[name]!=len(expected){t.Fatalf("missing actual source registration root %s",name)}}
    // This checked source contains actual direct calls of the registered
    // target, including eager directCall and nested closure bodies. A
    // call expression must never be accepted as a registration operand.
    calls:=0
    for _,file:=range base.Files{ast.Inspect(file,func(n ast.Node)bool{
        c,ok:=n.(*ast.CallExpr);if !ok{return true}
        id,ok:=ast.Unparen(c.Fun).(*ast.Ident)
        if ok{fn,_:=base.Info.Uses[id].(*types.Func);if fn!=nil&&fn.Name()=="first"{
            calls++
            if plan.matchFunctionValue(fn,id){t.Fatal("actual checked direct demand accepted as stored value")}
        }}
        return true
    })}
    if calls<2{t.Fatal("missing actual independent direct call sites")}
    evidence:=os.Getenv("RG_ARCHIVED_DEFERRED_CALLABLE_EVIDENCE")
    physical,err:=filepath.EvalSymlinks(evidence)
    if err!=nil||!filepath.IsAbs(evidence)||physical!=evidence||in(app,evidence)||in(evidence,app)||in(cache,evidence)||in(evidence,cache){t.Fatal("missing fresh disjoint source-only evidence directory")}
    entries,err:=os.ReadDir(evidence);if err!=nil||len(entries)!=0{t.Fatal("source evidence directory not empty")}
    write:=func(name string,raw []byte){
        t.Helper()
        if filepath.Base(name)!=name{t.Fatal("invalid evidence filename")}
        f,e:=os.OpenFile(filepath.Join(evidence,name),os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{t.Fatal(e)}
        if _,e=f.Write(raw);e!=nil{_ = f.Close();t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
    }
    jsonFile:=func(name string,data any){raw,e:=json.MarshalIndent(data,"","  ");if e!=nil{t.Fatal(e)};write(name,raw)}
    jsonFile("actual-deferred-callable-source-rows.json",rows)
    jsonFile("actual-selected-source-census.json",p.archiveSource.graph.ownedSource.report)
    jsonFile("actual-selected-driver-rows.json",p.archiveSource.rows)
    jsonFile("actual-source-input-pins.json",p.archiveSource.pin)
    write("original-base.go",[]byte(archivedDeferredNeutralBase));write("original-middle.go",[]byte(archivedDeferredNeutralMiddle));write("original-main.go",[]byte(archivedDeferredNeutralCommand))
    for _,name:=range []string{"go.mod","go.sum"}{b,e:=os.ReadFile(filepath.Join(app,name));if e!=nil{t.Fatal(e)};write("original-"+name,b)}
}
