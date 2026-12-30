package compiler

import (
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// A genuine held-out ordinary library unit source, not a command
// rewritten as a test and not the upstream go-glob program.
const typedIRStringDirectUnitLibrary=`package parts
import "strings"
func split(text,sep string) []string { return strings.Split(text,sep) }
func prefix(text,part string) bool { return strings.HasPrefix(text,part) }
func suffix(text,part string) bool { return strings.HasSuffix(text,part) }
func first(text,part string) int { return strings.Index(text,part) }
func limited(text,sep string,n int) []string { return strings.SplitN(text,sep,n) }
`
const typedIRStringDirectUnitTests=`package parts
import "testing"
func TestFieldBoundaries(t *testing.T){
 a:=split("a::b","::")
 if len(a)!=2 || cap(a)!=2 || a[0]!="a" || a[1]!="b" { t.Error("partition") }
 e:=split("","")
 if e==nil || len(e)!=0 || cap(e)!=0 { t.Error("empty") }
 r:=limited("a:b:c",":",2)
 if len(r)!=2 || r[1]!="b:c" { t.Error("limited") }
}
func TestRawEdges(t *testing.T){
 raw:="雪\xff\x00"
 if !prefix(raw,"\xe9") || !suffix(raw,"\xff\x00") || first(raw,"\xff")!=3 { t.Error("raw edges") }
 if prefix("","x") || !suffix(raw,"") { t.Error("empty affix") }
}
`
func typedIRStringDirectUnitLoad(t *testing.T,library,tests string)(string,*IRProgram,*typedIRInstanceBindings){
    t.Helper()
    typedIRMathPureTestProfile(t)
    dir:=t.TempDir()
    for name,data:=range map[string]string{
        "go.mod":"module example.invalid/parts-unit-proof\n\ngo 1.23\n",
        "parts.go":library,"parts_test.go":tests,
    }{if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}}
    p,err:=loadTypedIR(dir,".","unit")
    if err!=nil{t.Fatal(err)}
    roots:=[]typedIRRoot{}
    for _,test:=range p.TestRoots{roots=append(roots,typedIRRoot{Func:test.Object})}
    b,err:=prepareTypedIRReachableFunctions(p,roots...)
    if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    if err=bindTypedIRTestRoots(p,b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    return dir,p,b
}
func typedIRStringDirectUnitOwner(t *testing.T,p *IRProgram,b *typedIRInstanceBindings)(*typedIRStringIndexProvider,error){
    t.Helper()
    q:=newTypedIRInterfacePlanner(p)
    if q==nil{t.Fatal("missing actual unit source planner")}
    q.familyBindings=b
    return prepareTypedIRStringIndexProvider(q,b,false)
}
func TestTypedIRStockStringsDirectUnitActualSource(t *testing.T){
    dir,p,b:=typedIRStringDirectUnitLoad(t,typedIRStringDirectUnitLibrary,typedIRStringDirectUnitTests)
    if p.Entry!=0||len(p.TestRoots)!=2||typedIRMathPureOrdinaryCommand(p,p.StockProfile)||!typedIRMathPureOrdinaryUnit(p,p.StockProfile){
        t.Fatal("different actual original library unit profile")
    }
    s,err:=typedIRStringDirectUnitOwner(t,p,b)
    if err!=nil||s==nil||s.unit==nil||s.source==nil||!s.source.unit||!s.sealed||
        s.split==nil||s.hasPrefix==nil||s.hasSuffix==nil||s.splitN==nil||!s.indexActive||
        len(s.sites)!=5||len(s.unrooted)!=0||len(s.references)!=0||s.revalidate()!=nil{
        t.Fatal("different actual unit-only source/operation receipt",err)
    }
    if _,err=authenticateTypedIRStringIndexSource(p,s.origin.Pkg());err==nil{
        t.Fatal("old ordinary command-only source helper acquired unit authority")
    }
    for _,site:=range s.sites{
        if !s.unit.ownsSite(site.caller,s.origin.Pkg())||!s.owns(site.source.Type,s.origin.Pkg()){
            t.Fatal("missing actual unit-only post-initialization physical source owner")
        }
    }
    t.Run("copied-profile",func(t *testing.T){
        old:=p.TestingProfile
        p.TestingProfile=append([]byte(nil),old...);p.TestingProfile[0]^=1
        _,e:=typedIRStringDirectUnitOwner(t,p,b)
        stale:=s.revalidate()
        p.TestingProfile=old
        if e==nil||stale==nil||s.revalidate()!=nil{t.Fatal("copied damaged testing profile",e,stale)}
    })
    t.Run("copied-root",func(t *testing.T){
        old:=p.TestRoots[0].Name
        p.TestRoots[0].Name="TestDifferent"
        _,e:=typedIRStringDirectUnitOwner(t,p,b)
        stale:=s.revalidate()
        p.TestRoots[0].Name=old
        if e==nil||stale==nil||s.revalidate()!=nil{t.Fatal("copied different original Test root",e,stale)}
    })
    t.Run("copied-operand",func(t *testing.T){
        count:=0
        for _,site:=range s.sites{
            if !s.splitAffixOrigin(site.origin)&&site.origin!=s.origin{continue}
            f:=site.caller;i:=f.Blocks[site.block].Instrs[site.index]
            if len(i.Inputs)!=2||i.Inputs[0]==i.Inputs[1]{t.Fatal("different actual ordered source sample")}
            altered:=i;altered.Inputs=append([]IRValueID(nil),i.Inputs...)
            altered.Inputs[0],altered.Inputs[1]=altered.Inputs[1],altered.Inputs[0]
            f.Blocks[site.block].Instrs[site.index]=altered
            ordinary:=verifyTypedIR(p)
            _,e:=s.checkedSite(f,site.block,site.index)
            stale:=s.revalidate()
            f.Blocks[site.block].Instrs[site.index]=i
            if ordinary!=nil||e==nil||stale==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{t.Fatal("copied ordinary unit source operand",ordinary,e,stale)}
            count++
        }
        if count!=4{t.Fatal("different actual direct unit operation copied census",count)}
    })
    // Fresh actual ordinary full source-only translation, no native
    // Go test or Rust build/run. Real source roots, no hand-written
    // test harness or altered input.
    out:=filepath.Join(t.TempDir(),"emitted")
    if status:=runTypedIR(dir,".",out,"none","","unit");status!=0{t.Fatal("actual ordinary original unit source translation",status)}
    var code []byte
    if err:=filepath.WalkDir(filepath.Join(out,"src"),func(path string,d os.DirEntry,e error)error{
        if e!=nil{return e}
        if !d.IsDir()&&strings.HasSuffix(path,".rs"){raw,e:=os.ReadFile(path);if e!=nil{return e};code=append(code,raw...)}
        return nil
    });err!=nil{t.Fatal(err)}
    for _,marker:=range []string{"TestFieldBoundaries","TestRawEdges","let __rg_n = -1i64;",".starts_with(",".ends_with(",
        "crate::go_string_range::raw_rune_width"}{
        if !strings.Contains(string(code),marker){t.Fatal("missing actual generated ordinary unit source marker",marker)}
    }
}
func TestTypedIRStockStringsDirectUnitStartupRefusals(t *testing.T){
    for _,row:=range []struct{name,source string}{
        {"direct-initializer",`var early=split("a:b",":")
`},
        {"synchronous-startup",`func startup(){println(prefix("abc","a"))}
func init(){startup()}
`},
        {"asynchronous-startup",`func startup(){println(prefix("abc","a"))}
func init(){go startup()}
`},
    }{
        t.Run(row.name,func(t *testing.T){
            tests:=typedIRStringDirectUnitTests
            // Ensure the same actual async/sync target is also Test
            // reachable; not a trivial unreachable-source refusal.
            if row.name!="direct-initializer"{tests=strings.Replace(tests,"func TestRawEdges(t *testing.T){","func TestRawEdges(t *testing.T){startup();",1)}
            _,p,b:=typedIRStringDirectUnitLoad(t,typedIRStringDirectUnitLibrary+row.source,tests)
            got,err:=typedIRStringDirectUnitOwner(t,p,b)
            if err==nil||got!=nil||!strings.Contains(err.Error(),"unit startup graph"){
                t.Fatal("actual original startup acquired strings unit authority",row.name,err)
            }
        })
    }
}
func TestTypedIRStockStringsDirectUnitAdjacentRefusals(t *testing.T){
    fixtures:=[]struct{name,library,tests string}{
        {"retained",`package parts
import "strings"
func prefix(a,b string)bool{f:=strings.HasPrefix;return f(a,b)}
`,`package parts
import "testing"
func TestValue(t *testing.T){if !prefix("a","a"){t.Error("prefix")}}
`},
        {"dormant",typedIRStringDirectUnitLibrary+`func dormant(a,b string)bool{return strings.HasSuffix(a,b)}
`,typedIRStringDirectUnitTests},
        {"alternate-member",typedIRStringDirectUnitLibrary+`func other(a string)string{return strings.ToLower(a)}
`,strings.Replace(typedIRStringDirectUnitTests,"func TestRawEdges(t *testing.T){","func TestRawEdges(t *testing.T){println(other(\"a\"));",1)},
        {"extra-root",typedIRStringDirectUnitLibrary,strings.Replace(typedIRStringDirectUnitTests,`import "testing"`,`import("testing";"math")`,1)},
    }
    fixtures[3].tests=strings.Replace(fixtures[3].tests,"func TestRawEdges(t *testing.T){","func TestRawEdges(t *testing.T){println(math.Abs(-2));",1)
    for _,row:=range fixtures{
        t.Run(row.name,func(t *testing.T){
            _,p,b:=typedIRStringDirectUnitLoad(t,row.library,row.tests)
            got,err:=typedIRStringDirectUnitOwner(t,p,b)
            if err==nil||got!=nil{t.Fatal("different broader unit source acquired strings owner",row.name,err)}
        })
    }
}
