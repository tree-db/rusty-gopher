package compiler

import (
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "testing"
)

func TestArchivedStockLocalValueConstructionGrammar(t *testing.T){
    for _,tc:=range []struct{name,extra string;all bool;bad string;explicit int}{
        {"pure","",true,"",0},
        {"ordinary_call","var bad=helper()\n",false,"bad",0},
        {"mutable_index","var bad=m[a]\n",false,"bad",0},
        {"explicit","func init(){a=8}\n",false,"",1},
    }{
        t.Run(tc.name,func(t *testing.T){
            source:=`package stock
type record struct{A int}
var a=3
var b=a
var m=map[int]int{1:b}
var r=&record{A:b}
var stored=func(){_ = helper()}
var slots=make([]int,4)
func helper()int{return a}
`+tc.extra
            path:=filepath.Join(t.TempDir(),"stock.go")
            if err:=os.WriteFile(path,[]byte(source),0600);err!=nil{t.Fatal(err)}
            fs:=token.NewFileSet();file,err:=parser.ParseFile(fs,path,source,parser.ParseComments);if err!=nil{t.Fatal(err)}
            info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{}}
            conf:=types.Config{Sizes:types.SizesFor("gc","amd64"),GoVersion:"go1.26"}
            pkg,err:=conf.Check("example.test/stock",fs,[]*ast.File{file},info);if err!=nil{t.Fatal(err)}
            canonical:=types.NewPackage(pkg.Path(),pkg.Name());canonical.MarkComplete()
            checked:=&typedIRCheckedStockStartupSource{owner:canonical,checked:pkg,fs:fs,files:[]*ast.File{file},info:info}
            receipt:=typedIROwnedArchivedStockLocalSourceReceipt{Original:typedIROwnedArchivedStartupOpaqueDisposition{Package:pkg.Path()},
                SourceSHA:map[string]string{"stock.go":typedIRManualDigest([]byte(source))},CheckedSourceInitOrder:true,
                InitializerCount:len(info.InitOrder),ExplicitInitCount:tc.explicit,PhysicalSourceAuthenticated:true}
            got,err:=typedIROwnedArchivedStockLocalValueEffectsFor(&IRProgram{GoSizes:conf.Sizes},checked,receipt)
            if err!=nil||got==nil||got.AllLocalValueConstructionCandidate!=tc.all||len(got.Roots)!=len(info.InitOrder){
                t.Fatalf("actual checked fixture grammar: %+v error=%v",got,err)
            }
            sawBad,sawDeferred,sawFresh,sawPrior:=false,false,false,false
            for _,r:=range got.Roots{
                if len(r.LHS)!=1||!typedIRManualCanonicalDigest(r.RHS_SHA256){t.Fatalf("unjoined actual physical root %+v",r)}
                if r.LHS[0]==tc.bad&&r.Failure!=""{sawBad=true}
                sawDeferred=sawDeferred||r.DeferredCallableValues!=0
                sawFresh=sawFresh||r.FreshStorageNodes!=0
                sawPrior=sawPrior||len(r.PriorStorageReads)!=0
            }
            if tc.bad!=""&&!sawBad||!sawDeferred||!sawFresh||!sawPrior{t.Fatalf("missing explicit source-only grammar control evidence: %+v",got)}
        })
    }
}
func TestArchivedRunnableOwnershipContractIDPinsModeAndPhysicalRoot(t *testing.T){
    a:=typedIROwnedArchivedRunnableOwnershipContract{Mode:"hand-private-finite-value/v1",Scope:"bounded",MaterialSHA:"one",
        Root:&typedIROwnedArchivedRootEffectCandidate{Source:typedIROwnedArchivedRetainedRootRequest{Package:"example.test",Kind:"variable_initializer",Ordinal:1}}}
    id,err:=typedIROwnedArchivedRunnableContractID(a);if err!=nil{t.Fatal(err)}
    again,err:=typedIROwnedArchivedRunnableContractID(a);if err!=nil||again!=id{t.Fatal("different same actual contract digest")}
    a.Root.Source.Ordinal++
    changed,err:=typedIROwnedArchivedRunnableContractID(a);if err!=nil||changed==id{t.Fatal("root identity did not bind contract")}
    a.Mode="runtime-zero-local-storage-replaced-dependency/v1"
    other,err:=typedIROwnedArchivedRunnableContractID(a);if err!=nil||other==changed{t.Fatal("ownership mode did not bind exact contract")}
}
