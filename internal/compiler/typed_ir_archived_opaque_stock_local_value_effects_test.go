package compiler

import (
    "encoding/json"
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
// Legacy strict requested IDs remain historical descriptor metadata
// for the observer-only original root identity join, never a current
// ownership/effect proof. Nonempty contract payloads remain visible
// to the separate prior observer receipt rejection check.
func TestArchivedObserverOnlyStartupCustodyDoesNotSealLegacyContracts(t *testing.T){
    const h="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
    raw:=[]byte(`{"schema":"go2rust-archived-original-startup-dispositions/v1","policy":"bounded-readonly-observer-explicit-original-startup-ownership/v1","combined_input_sha256":"`+h+`","stock_source_snapshot_sha256":"`+h+`","original_root_dispositions":[{"source":{"package":"example.test","kind":"variable_initializer","ordinal":1,"owner":"example.test/root","go_file":"root.go","go_sha256":"`+h+`","root_sha256":"`+h+`"},"native_package_index":0,"mode":"explicit_hand_owned_private_source_effect","contract_id":"historical-not-current-proof"}],"opaque_owner_dispositions":[]}`)
    got,err:=typedIRDecodeArchivedRunnableStartupDisposition(raw)
    if err!=nil||got==nil||len(got.OriginalRoots)!=1||got.OriginalRoots[0].ContractID!="historical-not-current-proof"{t.Fatalf("missing exact legacy custody row: %v",err)}
    row:=typedIROwnedArchivedRunnableRootReceipt{Spec:got.OriginalRoots[0],Status:"original_source_startup_NOT_EXECUTED_unentered_no_equivalence"}
    body,err:=json.Marshal(row);if err!=nil{t.Fatal(err)}
    var decoded map[string]json.RawMessage
    if err=json.Unmarshal(body,&decoded);err!=nil{t.Fatal(err)}
    if _,ok:=decoded["checked_explicit_ownership_contract"];ok{t.Fatal("observer custody row fabricated a strict contract")}
    // Historical/counterfeit payload stays visible for rejection, not
    // interpreted as ownership by a retained strict proof type.
    var reported typedIROwnedArchivedRunnableRootReceipt
    if err=json.Unmarshal([]byte(`{"checked_explicit_ownership_contract":{"mode":"old"}}`),&reported);err!=nil||reported.OwnershipContract==nil{t.Fatal("nonempty legacy contract hidden from observer receipt guard")}
}
