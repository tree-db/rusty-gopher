package compiler

import (
 "bytes"
 "encoding/json"
 "go/ast"
 "go/importer"
 "go/parser"
 "go/token"
 "go/types"
 "io"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

const typedIRSeededRandTransitiveDemandSource=`package main
import "math/big"
var _ *big.Int
type holder struct{}
func (*holder) run() int {return 7}
func main(){println((&holder{}).run())}
`
const typedIRSeededRandDirectDemandSource=`package main
import "math/rand"
func main(){
 a:=rand.New(rand.NewSource(4));b:=rand.New(rand.NewSource(4))
 println(a.Intn(10)==b.Intn(10),a.Uint64()==b.Uint64())
 a.Seed(9);b.Seed(9)
 println(a.Int63n(17)==b.Int63n(17))
}
`

// Real selected Go export inputs and the same gc importer as the ordinary
// loader. The small partial IR shell below is only a unit probe of native
// demand dispatch; it grants no startup or output authority for math/big.
func typedIRSeededRandDemandChecked(t *testing.T,source string)(*IRProgram,*types.Info,*types.Package){
 t.Helper()
 dir:=t.TempDir();path:=filepath.Join(dir,"main.go")
 for name,body:=range map[string]string{"go.mod":"module example.test/seeded_rand_demand\n\ngo 1.26.0\n","main.go":source}{
  if err:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);err!=nil{t.Fatal(err)}
 }
 raw,err:=typedIRListOutput(dir,"","list","-mod=readonly","-deps","-export","-compiled","-json",".")
 if err!=nil{t.Fatal("actual pinned source metadata",err)}
 exports:=map[string]string{};stock:=map[string]bool{};seen:=map[string]bool{}
 dec:=json.NewDecoder(bytes.NewReader(raw))
 for{var row GoPackage
  err=dec.Decode(&row);if err==io.EOF{break};if err!=nil{t.Fatal(err)}
  if row.ImportPath==""||seen[row.ImportPath]{t.Fatal("different actual selected package metadata")};seen[row.ImportPath]=true
  if row.Standard&&row.Goroot{stock[row.ImportPath]=true;if row.Export!=""{exports[row.ImportPath]=row.Export}}
 }
 if !stock["math/rand"]{t.Fatal("missing actual selected transitive rand metadata")}
 fs:=token.NewFileSet()
 file,err:=parser.ParseFile(fs,path,[]byte(source),parser.ParseComments|parser.SkipObjectResolution)
 if err!=nil{t.Fatal(err)}
 info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
 gc:=importer.ForCompiler(fs,"gc",func(path string)(io.ReadCloser,error){
  file:=exports[path]
  if file==""{return nil,os.ErrNotExist}
  return os.Open(file)
 })
 cfg:=types.Config{Importer:gc,Sizes:types.SizesFor("gc","amd64"),GoVersion:"go1.26"}
 checked,err:=cfg.Check("example.test/seeded_rand_demand",fs,[]*ast.File{file},info)
 if err!=nil||checked==nil{t.Fatal("actual ordinary source checker",err)}
 sourcePkg:=&Package{Type:checked,Info:info,Files:[]*ast.File{file}}
 p:=&IRProgram{Packages:[]IRPackage{{},{ID:1,Path:checked.Path(),Name:checked.Name(),Source:sourcePkg}},
  StockPaths:stock,packageIDs:map[*types.Package]IRPackageID{checked:1},IntBits:64}
 return p,info,checked
}

func TestTypedIRSeededRandDemandActualTransitiveOwner(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p,info,checked:=typedIRSeededRandDemandChecked(t,typedIRSeededRandTransitiveDemandSource)
 var bigPkg,randPkg *types.Package
 for _,dep:=range checked.Imports(){if dep.Path()=="math/big"{bigPkg=dep}}
 if bigPkg==nil{t.Fatal("missing actual math/big source import")}
 for _,dep:=range bigPkg.Imports(){if dep.Path()=="math/rand"{randPkg=dep}}
 if randPkg==nil{t.Fatal("missing actual transitive checked math/rand owner")}
 original,originalErr:=checkedSeededRandOwner(p)
 if original!=nil||originalErr==nil||!strings.Contains(originalErr.Error(),"stock constructor signatures differ"){
  t.Fatal("actual transitive source graph no longer reproduces constructor-scope refusal",originalErr)
 }
 // These are the exact actual checker scope members, not synthesized
 // package declarations; preserve the measured distinction in logs.
 t.Logf("actual transitive stock NewSource present=%t New present=%t",randPkg.Scope().Lookup("NewSource")!=nil,randPkg.Scope().Lookup("New")!=nil)
 var local *types.Selection
 for _,sel:=range info.Selections{if sel.Obj().Name()=="run"&&sel.Obj().Pkg()==checked{
  if local!=nil{t.Fatal("different actual local method census")};local=sel
 }}
 if local==nil{t.Fatal("missing actual unrelated method selection")}
 fn,ok:=local.Obj().(*types.Func)
 if !ok{t.Fatal("missing checked local method function")}
 sig:=fn.Type().(*types.Signature)
 ref:=typedIRCallableRef{Origin:fn,ReceiverType:local.Recv(),DeclaredReceiver:sig.Recv().Type(),Selection:local}
 if _,handled,err:=seededRandNativeReceiver(p,ref);handled||err!=nil{
  t.Fatal("unrelated real local method was still classified as an actual native Rand demand",handled,err)
 }
 randObj,ok:=randPkg.Scope().Lookup("Rand").(*types.TypeName)
 if !ok{t.Fatal("missing actual checked Rand nominal object")}
 randType:=types.NewPointer(randObj.Type())
 sel:=types.NewMethodSet(randType).Lookup(randPkg,"Intn")
 if sel==nil{t.Fatal("missing actual transitive Rand.Intn")}
 randMethod:=sel.Obj().(*types.Func)
 randRef:=typedIRCallableRef{Origin:randMethod,ReceiverType:randType,DeclaredReceiver:randMethod.Type().(*types.Signature).Recv().Type(),Selection:sel}
 if _,handled,err:=seededRandNativeReceiver(p,randRef);!handled||err==nil||err.Error()!=originalErr.Error(){
  t.Fatal("actual demanded transitive Rand receiver lost full original authentication",handled,err)
 }
 // Exercise all other demand dispatch seams using actual checked Go
 // type/function identities. These tiny rows test only classification.
 p.Types=[]IRType{{},{ID:1,Go:local.Recv()},{ID:2,Go:randType}}
 p.Symbols=[]IRSymbol{{},{ID:1,Object:fn,Kind:IRSymbolFunc},{ID:2,Object:randMethod,Kind:IRSymbolFunc}}
 frame:=&IRFunction{Places:[]IRPlace{{},{ID:1,Type:1},{ID:2,Type:2}}}
 e:=irRustEmitter{p:p,fn:frame}
 q:=&typedIRInterfacePlanner{program:p}
 if e.seededRandOpaqueType(1){t.Fatal("unrelated type gained native opacity")}
 if _,handled,err:=e.seededRandType(1);handled||err!=nil{t.Fatal("unrelated type ran eager seeded owner",err)}
 if _,handled,err:=e.seededRandType(2);!handled||err==nil||err.Error()!=originalErr.Error(){t.Fatal("genuine demanded type did not re-authenticate",err)}
 if handled,err:=seededRandNativePlan(q,frame,IRInstr{Op:IRCall,Symbol:1});handled||err!=nil{t.Fatal("unrelated actual checked function ran seeded plan",err)}
 if handled,err:=seededRandNativePlan(q,frame,IRInstr{Op:IRCall,Symbol:2});!handled||err==nil||err.Error()!=originalErr.Error(){t.Fatal("actual demanded call did not re-authenticate",err)}
 for _,i:=range []IRInstr{{Op:IRCall,Symbol:1},{Op:IRLoad,Places:[]IRPlaceID{1}},{Op:IRNew,Type:1}}{
  if _,handled,err:=e.seededRandInstruction(i);handled||err!=nil{t.Fatal("unrelated instruction ran eager seeded owner",i.Op,err)}
 }
 for _,i:=range []IRInstr{{Op:IRCall,Symbol:2},{Op:IRLoad,Places:[]IRPlaceID{2}},{Op:IRNew,Type:2}}{
  if _,handled,err:=e.seededRandInstruction(i);!handled||err==nil||err.Error()!=originalErr.Error(){t.Fatal("actual demanded instruction did not re-authenticate",i.Op,err)}
 }
 if seededRandRuntimeNeeded(q){t.Fatal("no actual seeded use gained runtime authority")}
 q.standardUses=map[*types.Package]map[*types.Package]bool{checked:{randPkg:true}}
 if seededRandRuntimeNeeded(q){t.Fatal("unproved transitive owner gained runtime authority")}
 // The actual ordinary source route may refuse the unrelated math/big
 // startup or representation. Do not turn the above dispatch test into
 // ownership of that package.
}

func TestTypedIRSeededRandDemandDirectAndCopiedIdentity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p,_,checked:=typedIRSeededRandDemandChecked(t,typedIRSeededRandDirectDemandSource)
 o,err:=checkedSeededRandOwner(p)
 if err!=nil||o==nil{t.Fatal("actual direct stock owner failed original authentication",err)}
 // Same spelling and actual package but not the canonical named type.
 foreign:=types.NewNamed(types.NewTypeName(token.NoPos,o.pkg,"Rand",nil),o.rand.Underlying(),nil)
 // Same path/name but not the actual checked owner package.
 forgedPkg:=types.NewPackage("math/rand","rand")
 forged:=types.NewNamed(types.NewTypeName(token.NoPos,forgedPkg,"Rand",nil),o.rand.Underlying(),nil)
 p.Types=[]IRType{{},{ID:1,Go:o.ptr},{ID:2,Go:types.NewPointer(foreign)},{ID:3,Go:types.NewPointer(forged)}}
 e:=irRustEmitter{p:p}
 if rt,handled,err:=e.seededRandType(1);!handled||err!=nil||rt!="crate::go_seeded_rand::RandHandle"||!e.seededRandOpaqueType(1){
  t.Fatal("actual direct nominal Rand demand lost authenticated representation",rt,err)
 }
 for _,id:=range []IRTypeID{2,3}{
  if _,handled,err:=e.seededRandType(id);!handled||err==nil||e.seededRandOpaqueType(id){t.Fatal("copied noncanonical Rand type acquired representation",id,err)}
 }
 if _,err:=checkedSeededRandDemand(p,forgedPkg);err==nil{t.Fatal("copied same-path package acquired actual stock owner")}
 if !seededRandRuntimeNeeded(&typedIRInterfacePlanner{program:p,standardUses:map[*types.Package]map[*types.Package]bool{checked:{o.pkg:true}}}){
  t.Fatal("actual direct prepared owner demand disappeared")
 }
 // The complete actual direct owner must not allow addressing or
 // reading/writing its private record through the evaluated pointer.
 // These small physical rows test dispatch, not whole-program lowering.
 p.Types=append(p.Types,IRType{ID:4,Go:o.rand})
 e.fn=&IRFunction{
  Values:[]IRValue{{},{ID:1,Type:1}},
  Places:[]IRPlace{{},{ID:1,Kind:IRPlaceSymbol,Type:1},{ID:2,Kind:IRPlaceDeref,Type:4,Base:1}},
 }
 for _,op:=range []IROp{IRLoad,IRStore,IRAddress}{
  code,handled,err:=e.seededRandInstruction(IRInstr{Op:op,Places:[]IRPlaceID{2}})
  if !handled||code!=""||err==nil||err.Error()!="typed seeded rand: opaque Rand private storage cannot be directly addressed or accessed"{
   t.Fatal("authenticated Rand dereference acquired private storage authority",op,handled,err)
  }
 }
 if code,handled,err:=e.seededRandInstruction(IRInstr{Op:IRLoad,Places:[]IRPlaceID{1}});handled||err!=nil||code!=""{
  t.Fatal("plain authenticated Rand pointer slot was treated as private storage",handled,err)
 }
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/actual-seeded-rand-demand",func(*testing.T)string{return typedIRSeededRandDirectDemandSource},"","true true\ntrue\n")
}
