package compiler

import(
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "go/ast"
 "go/types"
 "io/fs"
 "os"
 "path/filepath"
 "reflect"
 "testing"
)

const typedIRStockEncodingNeutral = `package main
import "encoding"
type value int
func(value) MarshalBinary() ([]byte,error){return nil,nil}
func keep[T encoding.BinaryMarshaler](v T)T{return v}
func main(){println(int(keep(value(7))))}
`

const typedIRStockEncodingBlank = `package main
import _ "encoding"
func main(){println(8)}
`

func typedIRStockEncodingSourceFiles(t *testing.T,files map[string]string)*IRProgram{
 t.Helper()
 dir:=t.TempDir()
 if err:=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte("module example.test/encoding-noop\n\ngo 1.26.0\n"),0600);err!=nil{t.Fatal(err)}
 for name,raw:=range files{
  path:=filepath.Join(dir,name)
  if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
  if err:=os.WriteFile(path,[]byte(raw),0600);err!=nil{t.Fatal(err)}
 }
 p,err:=loadTypedIR(dir,".","omit")
 if err!=nil||p==nil||p.Entry==0||p.StockProfile==nil{t.Fatal("actual ordinary encoding source",err)}
 return p
}

func typedIRStockEncodingPrepare(t *testing.T,files map[string]string)(*IRProgram,*typedIRInterfacePlanner,*preparedTypedIRStock){
 t.Helper()
 p:=typedIRStockEncodingSourceFiles(t,files)
 q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||s==nil||!s.matches(p,q)||s.noopStartup==nil{t.Fatal("actual ordinary encoding preparation",err)}
 return p,q,s
}

func typedIRStockEncodingAssertReceipt(t *testing.T,p *IRProgram,q *typedIRInterfacePlanner,s *preparedTypedIRStock,want int){
 t.Helper()
 noop:=s.noopStartup
 specs:=typedIRStockOrdinaryNoopSpecs(q)
 if len(specs)!=2||!reflect.DeepEqual(specs[0],typedIRStockCmpSourceSpec())||!reflect.DeepEqual(specs[1],typedIRStockEncodingSourceSpec())||
  len(noop.specs)!=2||!reflect.DeepEqual(noop.specs["cmp"],specs[0])||!reflect.DeepEqual(noop.specs["encoding"],specs[1]){
  t.Fatal("different actual ordinary conditional no-work descriptor roster")
 }
 dep,err:=q.actualStockPackage("encoding")
 if err!=nil||dep==nil||len(noop.nodes)!=1||noop.nodes["encoding"]==nil||noop.nodes["encoding"].owner!=dep||
  len(noop.edges)!=want{t.Fatal("different actual encoding node/edge roster",err,len(noop.edges))}
 seen:=map[IRPackageID]bool{}
 for _,row:=range p.Packages[1:]{
  for _,d:=range row.Source.Type.Imports(){
   if d!=dep{continue}
   if seen[row.ID]||!noop.owns(p,q,row.Source.Type,dep)||!q.ownsStandardImport(row.Source.Type,dep)||
     q.standardUses[row.Source.Type][dep]{t.Fatal("different actual direct edge or invented operation grant")}
   seen[row.ID]=true
  }
 }
 if len(seen)!=want{t.Fatal("different direct package edge roster",len(seen))}
 raw,err:=noop.finalReceipt(p,q)
 if err!=nil||len(raw)==0{t.Fatal("actual encoding final no-work receipt",err)}
 var receipt struct{
  Schema string `json:"schema"`
  GoVersion string `json:"go_version"`
  Packages []typedIRStockNoopPackageReceipt `json:"packages"`
  Edges []typedIRStockNoopEdgeReceipt `json:"direct_import_edges"`
 }
 if err=json.Unmarshal(raw,&receipt);err!=nil||receipt.Schema!="go2rust-stock-noop-init/v1"||receipt.GoVersion!="go1.26.3"||
  len(receipt.Packages)!=1||len(receipt.Edges)!=want{t.Fatal("different actual final encoding receipt",err)}
 n:=receipt.Packages[0]
 if n.Path!="encoding"||n.Name!="encoding"||!reflect.DeepEqual(n.Selected,[]string{"encoding.go"})||
  !reflect.DeepEqual(n.Compiled,[]string{"encoding.go"})||len(n.Ignored)!=0||
  !reflect.DeepEqual(n.Sources,typedIRStockEncodingSourceSpec().sources){t.Fatal("different physical encoding source receipt")}
 for _,edge:=range receipt.Edges{
  if !seen[edge.Source]||edge.Dependency!="encoding"||edge.SourcePath!=p.SourcePackage(edge.Source).Type.Path(){t.Fatal("different physical direct import receipt")}
  delete(seen,edge.Source)
 }
 if len(seen)!=0{t.Fatal("incomplete direct import receipt")}
 t.Logf("actual encoding no-work packages=%d edges=%d operation_grant=false",len(receipt.Packages),len(receipt.Edges))
}

func TestTypedIRStockEncodingNoopOrdinaryEdges(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 cases:=[]struct{name string;files map[string]string;want int}{
  {"direct-type-only",map[string]string{"main.go":typedIRStockEncodingNeutral},1},
  {"blank",map[string]string{"main.go":typedIRStockEncodingBlank},1},
  {"multiple",map[string]string{
   "main.go":`package main
import _ "encoding"
import "example.test/encoding-noop/helper"
func main(){println(helper.Run())}
`,
   "helper/helper.go":`package helper
import enc "encoding"
type value int
func(value) MarshalBinary()([]byte,error){return nil,nil}
func keep[T enc.BinaryMarshaler](v T)T{return v}
func Run()int{return int(keep(value(9)))}
`,
  },2},
 }
 for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
  p,q,s:=typedIRStockEncodingPrepare(t,tc.files)
  typedIRStockEncodingAssertReceipt(t,p,q,s,tc.want)
  if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary encoding source emission",err)}
 })}
}

func TestTypedIRStockEncodingNoopSingletonIsolation(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 cases:=[]struct{name string;files map[string]string}{
  {"no-import",map[string]string{"main.go":"package main\nfunc main(){println(1)}\n"}},
  {"cmp-only",map[string]string{"main.go":"package main\nimport _ \"cmp\"\nfunc main(){println(2)}\n"}},
  {"own-translated-encoding-name",map[string]string{
   "main.go":"package main\nimport \"example.test/encoding-noop/encoding\"\nfunc main(){println(encoding.Value())}\n",
   "encoding/encoding.go":"package encoding\nfunc Value()int{return 3}\n",
  }},
 }
 for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
  p,q,s:=typedIRStockEncodingPrepare(t,tc.files)
  if got:=typedIRStockOrdinaryNoopSpecs(q);!reflect.DeepEqual(got,[]typedIRStockInventorySpec{typedIRStockCmpSourceSpec()})||
   len(s.noopStartup.specs)!=1||!reflect.DeepEqual(s.noopStartup.specs["cmp"],typedIRStockCmpSourceSpec())||s.noopStartup.registered("encoding"){
   t.Fatal("unrelated ordinary no-work descriptor drift")
  }
  if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary unrelated source emission",err)}
 })}
}

func TestTypedIRStockEncodingNoopCopiedGuards(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p,q,s:=typedIRStockEncodingPrepare(t,map[string]string{"main.go":typedIRStockEncodingNeutral})
 typedIRStockEncodingAssertReceipt(t,p,q,s,1)
 singleton:=[]typedIRStockInventorySpec{typedIRStockCmpSourceSpec()}
 mustSingleton:=func(owner *typedIRInterfacePlanner){
  t.Helper()
  got:=typedIRStockOrdinaryNoopSpecs(owner)
  if !reflect.DeepEqual(got,singleton){t.Fatal("copied nonordinary or malformed profile activated encoding")}
  // Fresh preparation under the copied source/profile gets only the
  // old cmp descriptor, never an encoding startup receipt. This does
  // not assert cached stock revalidation of a mutated ordinary program.
  fresh,err:=prepareTypedIRStockNoopStartup(owner,owner.program.StockProfile,got...)
  if err!=nil||fresh==nil||len(fresh.specs)!=1||fresh.registered("encoding")||len(fresh.nodes)!=0||len(fresh.edges)!=0{
   t.Fatal("copied source/profile acquired a fresh no-work encoding receipt",err)
  }
 }
 // These copied flags are exclusion controls, not genuine profile or
 // ordinary-valid copied IR qualification.
 for _,tc:=range []struct{name string;mark func(*IRProgram)}{
  {"library",func(x *IRProgram){x.Entry=0}},
  {"archive",func(x *IRProgram){x.archiveSource=&typedIROrdinaryArchivedSource{}}},
  {"capsule",func(x *IRProgram){x.dependencyCapsuleInput=&typedIRDependencyCapsuleInput{}}},
  {"manual",func(x *IRProgram){x.manualPlan=&typedIRManualPlan{}}},
  {"test",func(x *IRProgram){x.TestingPackage=types.NewPackage("testing","testing")}},
  {"selected",func(x *IRProgram){x.selectedSourceDispositions=&typedIRSelectedSourceDispositions{}}},
  {"owned",func(x *IRProgram){x.ownedV7=&typedIROwnedV7Input{}}},
  {"external",func(x *IRProgram){x.externalPlan=&typedIRExternalPlan{}}},
 }{t.Run(tc.name,func(t *testing.T){
  copyProgram,copyPlanner:=*p,*q
  tc.mark(&copyProgram);copyPlanner.program=&copyProgram
  mustSingleton(&copyPlanner)
 })}
 dep,err:=q.actualStockPackage("encoding")
 if err!=nil||dep==nil{t.Fatal("actual stock encoding identity missing",err)}
 source:=p.SourcePackage(p.Symbols[p.Entry].Package)
 var spec *ast.ImportSpec
 for _,file:=range source.Files{for _,imp:=range file.Imports{if imp.Path.Value=="\"encoding\""{spec=imp}}}
 if spec==nil||spec.Name!=nil{t.Fatal("actual ordinary source import binding")}
 t.Run("copied-source-binding",func(t *testing.T){
  old:=source.Info.Implicits[spec]
  name,ok:=old.(*types.PkgName)
  if !ok||name.Imported()!=dep{t.Fatal("actual canonical source package binding")}
  delete(source.Info.Implicits,spec)
  mustSingleton(q)
  source.Info.Implicits[spec]=old
  fake:=types.NewPackage("encoding","encoding");fake.MarkComplete()
  source.Info.Implicits[spec]=types.NewPkgName(name.Pos(),source.Type,name.Name(),fake)
  mustSingleton(q)
  source.Info.Implicits[spec]=old
  if _,err:=authenticateTypedIRStockNoopNode(q,p.StockProfile,fake,typedIRStockEncodingSourceSpec());err==nil{t.Fatal("different canonical checked owner accepted")}
 })
 t.Run("copied-translated-owner",func(t *testing.T){
  copyProgram,copyPlanner:=*p,*q
  copyProgram.packageIDs=map[*types.Package]IRPackageID{}
  for owner,id:=range p.packageIDs{copyProgram.packageIDs[owner]=id}
  copyProgram.packageIDs[dep]=p.packageIDs[source.Type]
  copyPlanner.program=&copyProgram
  mustSingleton(&copyPlanner)
 })
 t.Run("copied-metadata",func(t *testing.T){
  profile:=p.StockProfile
  meta:=profile.packages["encoding"]
  if len(meta.GoFiles)!=1||len(profile.compiledGoFiles["encoding"])!=1{t.Fatal("actual selected/compiled source inventory")}
  wrong:=meta;wrong.GoFiles=[]string{"different.go"};profile.packages["encoding"]=wrong
  _,err:=s.noopStartup.finalReceipt(p,q)
  profile.packages["encoding"]=meta
  if err==nil{t.Fatal("copied selected source roster accepted")}
  compiled:=profile.compiledGoFiles["encoding"];profile.compiledGoFiles["encoding"]=nil
  _,err=s.noopStartup.finalReceipt(p,q)
  profile.compiledGoFiles["encoding"]=compiled
  if err==nil{t.Fatal("copied compiled source roster accepted")}
  wrong=meta;wrong.Imports=[]string{"other"};profile.packages["encoding"]=wrong
  _,err=s.noopStartup.finalReceipt(p,q)
  profile.packages["encoding"]=meta
  if err==nil{t.Fatal("copied dependency inventory accepted")}
  forged:=typedIRStockEncodingSourceSpec();forged.sources["encoding.go"]="0000000000000000000000000000000000000000000000000000000000000000"
  if _,err=authenticateTypedIRStockNoopNode(q,profile,dep,forged);err==nil{t.Fatal("copied production source pin accepted")}
 })
 t.Run("copied-direct-edge",func(t *testing.T){
  edge:=typedIRStockNoopEdge{source:p.packageIDs[source.Type],owner:source.Type,dep:dep}
  if !s.noopStartup.edges[edge]{t.Fatal("actual checked direct edge missing")}
  delete(s.noopStartup.edges,edge)
  owned:=s.noopStartup.owns(p,q,source.Type,dep)
  _,err:=s.noopStartup.finalReceipt(p,q)
  s.noopStartup.edges[edge]=true
  if owned||err==nil{t.Fatal("copied missing direct edge accepted")}
 })
 typedIRStockEncodingAssertReceipt(t,p,q,s,1)
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary restored receipt emission",err)}
}

 // Permanent whole independent neutral: exact actual previously observed
 // native streams and two checked source import edges. Use the existing
 // source-first ordinary linked-fixture harness, not an archive loader,
 // to freshly execute native Go and Go-free D/R in both layouts.
func TestTypedIRStockEncodingNoopProductionParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true")
 module:=`module example.test/encoding-noop-runtime

go 1.23
`
 main:=`package main

import (
 _ "encoding"
 "example.test/encoding-noop-runtime/codec"
)

func main() {
 first:=codec.Packet{State:"seed"}
 before,after,ok:=codec.Cycle(&first,[]byte("red"))
 println(before,after,ok,first.State,first.Reads)
 before,after,ok=codec.Cycle(&first,[]byte("blue"))
 println(before,after,ok,first.State,first.Reads)
 other:=codec.Packet{State:"other"}
 before,after,ok=codec.Cycle(&other,[]byte("green"))
 println(before,after,ok,other.State,other.Reads,first.State,first.Reads)
}
`
 codec:=`package codec

import "encoding"

type Wire interface {
 encoding.BinaryMarshaler
 encoding.BinaryUnmarshaler
}

type Packet struct {
 State string
 Reads int
}

func (p *Packet) MarshalBinary() ([]byte,error) {
 p.Reads++
 return []byte(p.State),nil
}

func (p *Packet) UnmarshalBinary(data []byte) error {
 p.State=string(data)
 return nil
}

func Cycle[T Wire](p T, data []byte)(string,string,bool) {
 before,e1:=p.MarshalBinary()
 e2:=p.UnmarshalBinary(data)
 after,e3:=p.MarshalBinary()
 return string(before),string(after),e1==nil&&e2==nil&&e3==nil
}
`
 expected:=`seed red true red 2
red blue true blue 4
other green true green 2 blue 4
`
 const modulePath="example.test/encoding-noop-runtime"
 const receiptSHA="d9c6eb5c02bb999f83a7d16272a7a5799ace15429c0ba9ce0cad4d4857617b30"
 const mainSHA="701cb2007ff32deef3b575c3d26ecbbda6cdcf119542d87d937e170c98f04bc6"
 const codecSHA="53b3864cb92b19013ed3d92718b5fe52558a8ae9fd7abdbd4ba183173787c417"
 hash:=func(raw []byte)string{return fmt.Sprintf("%x",sha256.Sum256(raw))}
 if len(module)!=51||hash([]byte(module))!="dd4feef3a2cea80aed7cb732202e87aa9509f1b86410583c1cf7947580d126fd"||
  len(main)!=502||hash([]byte(main))!=mainSHA||len(codec)!=557||hash([]byte(codec))!=codecSHA||
  len(expected)!=73||hash([]byte(expected))!="a05958b4e63e498b58ac27780a966e111a0113fa92d9393ef3691b629af514be"{
  t.Fatal("different exact independently measured complete source/native observation")
 }
 for _,row:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
  t.Run(row.name,func(t *testing.T){
   factory:=func(t *testing.T)typedIRNumericParityArchiveFixture{
    t.Helper()
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical fresh ordinary neutral source directory",err)}
    if err=os.Mkdir(filepath.Join(root,"codec"),0700);err!=nil{t.Fatal(err)}
    inputs:=map[string][]byte{
     filepath.Join(root,"go.mod"):[]byte(module),
     filepath.Join(root,"main.go"):[]byte(main),
     filepath.Join(root,"codec","codec.go"):[]byte(codec),
    }
    for path,raw:=range inputs{if err=os.WriteFile(path,raw,0600);err!=nil{t.Fatal(err)}}
    linked:=[]string{"src/go/main.rs","src/go/codec/codec.rs","src/go_callable.rs","src/go_exit.rs","src/go_fmt_scalar.rs",
     "src/go_interface.rs","src/go_interface_std.rs","src/go_map.rs","src/go_memory.rs","src/go_memory_types.rs",
     "src/go_string_range.rs","src/main.rs","src/typed_ir_runtime.rs"}
    if row.readable{linked=append(linked,"src/codec.rs","src/encoding_noop_runtime.rs")}else{
     linked=append(linked,"src/ir_pkg_1_g_main.rs","src/ir_pkg_2_g_codec.rs")
    }
    return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:"src/go/main.rs",linkedRust:linked,
     verifyEmission:func(t *testing.T,generated string){
      t.Helper()
      read:=func(name string)[]byte{
       t.Helper();path:=filepath.Join(generated,name)
       info,err:=os.Lstat(path)
       if err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual regular generated neutral file",name,err)}
       raw,err:=os.ReadFile(path);if err!=nil{t.Fatal(name,err)};return raw
      }
      var manifest struct{Schema,Backend string;Files []Entry}
      raw:=read("go2rust-manifest.json")
      if err=json.Unmarshal(raw,&manifest);err!=nil||manifest.Schema!="go2rust-manifest/v1"||manifest.Backend!="typed-ir"||len(manifest.Files)!=2{
       t.Fatal("different actual complete neutral source manifest",err)
      }
      type sourceIdentity struct{rust,pkg,sha string}
      want:=map[string]sourceIdentity{"main.go":{"src/go/main.rs",modulePath,mainSHA},"codec/codec.go":{"src/go/codec/codec.rs",modulePath+"/codec",codecSHA}}
      for _,entry:=range manifest.Files{
       x,ok:=want[entry.Go]
       if !ok||entry.Rust!=x.rust||entry.Package!=x.pkg||entry.SHA256!=x.sha||entry.Role!="production"{
        t.Fatal("different actual Go counterpart source identity",entry)
       }
       if len(read(entry.Rust))==0{t.Fatal("empty generated counterpart",entry.Rust)}
       delete(want,entry.Go)
      }
      if len(want)!=0{t.Fatal("missing actual Go counterpart source identity",want)}
      receipt:=read("go2rust-stock-noop-init.json")
      if len(receipt)!=817||hash(receipt)!=receiptSHA{t.Fatal("different actual exact no-work package/two direct edge receipt")}
      var work struct{
       Schema string `json:"schema"`
       Packages []typedIRStockNoopPackageReceipt `json:"packages"`
       Edges []typedIRStockNoopEdgeReceipt `json:"direct_import_edges"`
      }
      if err=json.Unmarshal(receipt,&work);err!=nil||work.Schema!="go2rust-stock-noop-init/v1"||
       len(work.Packages)!=1||work.Packages[0].Path!="encoding"||len(work.Edges)!=2||
       work.Edges[0].Source==0||work.Edges[0].Source==work.Edges[1].Source||
       work.Edges[0].SourcePath!=modulePath||work.Edges[1].SourcePath!=modulePath+"/codec"||
       work.Edges[0].Dependency!="encoding"||work.Edges[1].Dependency!="encoding"{
       t.Fatal("different actual canonical encoding package/direct source imports",err)
      }
      if hash(read("Cargo.lock"))!="b4f98944171cdf2b0dc73f188b8575003f630c29bcb2735808e9a692ea715771"||
       hash(read("Cargo.toml"))!="e6f2cd0034bb888ab72279fb958b1afe7825bda9e98fe93b4283a145afb190b7"{
       t.Fatal("different actual dependency-free generated crate")
      }
      // The existing runner proves each expected prerequisite appears
      // uniquely in the actual Cargo binary's dep-info. This independent
      // pre/post emission census additionally refuses any extra/missing
      // Rust source in the crate (not an assertion about other dep-info
      // prerequisite classes outside the generated src directory).
      missing:=map[string]bool{}
      for _,name:=range linked{
       if missing[name]{t.Fatal("duplicate expected neutral generated Rust source",name)}
       missing[name]=true
      }
      err=filepath.WalkDir(filepath.Join(generated,"src"),func(path string,d fs.DirEntry,e error)error{
       if e!=nil{return e}
       if d.IsDir(){return nil}
       rel,e:=filepath.Rel(generated,path)
       if e!=nil{return e}
       rel=filepath.ToSlash(rel)
       if !d.Type().IsRegular()||filepath.Ext(rel)!=".rs"||!missing[rel]{
        return fmt.Errorf("unexpected generated Rust source roster entry %s",rel)
       }
       delete(missing,rel)
       return nil
      })
      if err!=nil||len(missing)!=0||len(linked)!=15{t.Fatal("different actual complete generated Rust source roster",err,missing)}
     },
    }
   }
   typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"","",nil,3,"",&expected,true,factory,"",row.readable)
  })
 }
}
