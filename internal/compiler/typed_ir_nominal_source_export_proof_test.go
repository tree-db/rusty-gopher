package compiler

import (
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

const typedIRNominalProofNeutral=`package nominal
type Node struct{ Next *Node; Owner *Owner; Value any }
type Owner struct{ Head Node; Length int }
func New() *Owner { return new(Owner) }
func (n *Node) NextNode() *Node { return n.Next }
func (o *Owner) Set(n *Node) { o.Head=*n; n.Owner=o }
func (o *Owner) hidden() int { return o.Length }
`
const typedIRNominalProofStockCaller=`package main
import "container/list"
func main(){var a list.List;println(a.Len())}
`

func TestTypedIRUninstalledNominalSourceProof(t *testing.T){
 sizes:=types.SizesFor("gc","amd64")
 const language="go1.23"
 raw:=[]byte(typedIRNominalProofNeutral)
 fs,file,src,info,err:=typedIRNominalSourceCheck(raw,"example.invalid/nominal","neutral.go",sizes,language)
 if err!=nil{t.Fatal(err)}
 _,_,export,_,err:=typedIRNominalSourceCheck(raw,src.Path(),"export.go",sizes,language);if err!=nil{t.Fatal(err)}
 verify:=func(export *types.Package)(*typedIRNominalSourceObservation,error){return typedIRNominalSourceCertificate(raw,fs,file,src,export,info,sizes,language)}
 proof,err:=verify(export)
 if err!=nil||proof==nil||proof.Roots!=2||proof.Fields!=5||proof.Methods!=3||proof.Functions!=1||len(proof.Rows)==0{t.Fatal("actual independent recursive nominal positive",proof,err)}
 t.Logf("NOMINAL PROOF neutral accepted roots=%d fields=%d methods=%d functions=%d ledger=%d",proof.Roots,proof.Fields,proof.Methods,proof.Functions,len(proof.Rows))
 for _,tc:=range []struct{name,changed string}{
  {"wrong-graph-edge",strings.Replace(strings.Replace(typedIRNominalProofNeutral,"Next *Node","Next *Owner",1),"NextNode() *Node","NextNode() *Owner",1)},
  {"wrong-field-order",strings.Replace(typedIRNominalProofNeutral,"Next *Node; Owner *Owner","Owner *Owner; Next *Node",1)},
  {"wrong-field-type",strings.Replace(typedIRNominalProofNeutral,"Value any","Value string",1)},
  {"missing-private-method",strings.Replace(typedIRNominalProofNeutral,"func (o *Owner) hidden() int { return o.Length }","",1)},
  {"extra-method",typedIRNominalProofNeutral+"func (o *Owner) Extra() int{return 1}\n"},
  {"wrong-receiver",strings.Replace(typedIRNominalProofNeutral,"(n *Node) NextNode()","(n Node) NextNode()",1)},
  {"wrong-function-signature",strings.Replace(typedIRNominalProofNeutral,"func New() *Owner { return new(Owner) }","func New() *Node { return new(Node) }",1)},
 }{t.Run(tc.name,func(t *testing.T){
  _,_,other,_,err:=typedIRNominalSourceCheck([]byte(tc.changed),src.Path(),"changed.go",sizes,language)
  if err!=nil{t.Fatal("negative must be checked source",err)}
  if cert,err:=verify(other);err==nil||cert!=nil{t.Fatal("different independent export admitted",tc.name)}
  t.Log("NOMINAL PROOF independent mismatch refused",tc.name)
 })}
 for _,tc:=range []struct{name,source string}{
  {"global",typedIRNominalProofNeutral+"var Root Owner\n"},
  {"alias",typedIRNominalProofNeutral+"type Alias = Node\n"},
  {"embedded",typedIRNominalProofNeutral+"type Embedded struct{Node}\n"},
  {"callback",typedIRNominalProofNeutral+"func Callback(f func()){}\n"},
  {"explicit-init",typedIRNominalProofNeutral+"func init(){}\n"},
 }{t.Run(tc.name,func(t *testing.T){
  b:=[]byte(tc.source)
  fs,file,a,info,err:=typedIRNominalSourceCheck(b,"example.invalid/unsupported","unsupported.go",sizes,language);if err!=nil{t.Fatal("unsupported control must typecheck",err)}
  _,_,other,_,err:=typedIRNominalSourceCheck(b,a.Path(),"independent.go",sizes,language);if err!=nil{t.Fatal(err)}
  if proof,err:=typedIRNominalSourceCertificate(b,fs,file,a,other,info,sizes,language);err==nil||proof!=nil{t.Fatal("unsupported source class admitted",tc.name)}
  t.Log("NOMINAL PROOF unsupported checked source refused",tc.name)
 })}
 t.Run("copied-source-metadata",func(t *testing.T){
  var root *ast.TypeSpec;var fn *ast.FuncDecl
  for _,d:=range file.Decls{switch x:=d.(type){case *ast.GenDecl:for _,sp:=range x.Specs{if ts,ok:=sp.(*ast.TypeSpec);ok&&ts.Name.Name=="Node"{root=ts}};case *ast.FuncDecl:if x.Name.Name=="NextNode"{fn=x}}}
  if root==nil||fn==nil{t.Fatal("missing actual source declarations")}
  st:=root.Type.(*ast.StructType);field:=st.Fields.List[0];recv:=fn.Recv.List[0]
  rootUse:=field.Type.(*ast.StarExpr).X.(*ast.Ident)
  recvUse:=recv.Type.(*ast.StarExpr).X.(*ast.Ident)
  reject:=func(name string,undo func()){
   t.Helper();cert,err:=verify(export);undo()
   restored,restoreErr:=verify(export)
   if err==nil||cert!=nil||restoreErr!=nil||restored==nil{t.Fatal("copied current metadata admitted or failed restore",name,err,restoreErr)}
   t.Log("NOMINAL PROOF copied metadata refused/restored",name)
  }
  d:=info.Defs[root.Name];info.Defs[root.Name]=export.Scope().Lookup("Node");reject("root object owner",func(){info.Defs[root.Name]=d})
  d=info.Defs[field.Names[0]];delete(info.Defs,field.Names[0]);reject("field Def missing",func(){info.Defs[field.Names[0]]=d})
  d=info.Defs[recv.Names[0]];delete(info.Defs,recv.Names[0]);reject("receiver Def missing",func(){info.Defs[recv.Names[0]]=d})
  d=info.Defs[fn.Name];delete(info.Defs,fn.Name);reject("method Def missing",func(){info.Defs[fn.Name]=d})
  u:=info.Uses[rootUse];info.Uses[rootUse]=src.Scope().Lookup("Owner");reject("field lexical type retarget",func(){info.Uses[rootUse]=u})
  u=info.Uses[recvUse];info.Uses[recvUse]=export.Scope().Lookup("Node");reject("receiver lexical export copy",func(){info.Uses[recvUse]=u})
  tv:=info.Types[field.Type];delete(info.Types,field.Type);reject("field checked type missing",func(){info.Types[field.Type]=tv})
  tv=info.Types[recv.Type];delete(info.Types,recv.Type);reject("receiver checked type missing",func(){info.Types[recv.Type]=tv})
 })
 t.Run("actual-selected-stock-list",func(t *testing.T){
  t.Setenv("CGO_ENABLED","0")
  typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
  dir:=t.TempDir();input:=map[string]string{"main.go":typedIRNominalProofStockCaller,"go.mod":"module example.invalid/nominal-owner-proof\n\ngo 1.26.3\n"}
  for name,raw:=range input{if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}}
  defer func(){entries,err:=os.ReadDir(dir);if err!=nil||len(entries)!=len(input){t.Fatal("exact input roster inverse",err)};for name,want:=range input{b,e:=os.ReadFile(filepath.Join(dir,name));if e!=nil||string(b)!=want{t.Fatal("exact input inverse",name,e)}};t.Log("NOMINAL PROOF exact stock caller input inverse")}()
  p,err:=loadTypedIR(dir,".","omit")
  if err!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.GoSizes==nil{t.Fatalf("NOMINAL PROOF failed actual loader: %v",err)}
  const path="container/list"
  const digest="88d1eadd6ac199fe42872bf52ff71264235fa51b0c5034be3d099fcfddcf640e"
  spec:=typedIRStockInventorySpec{path:path,name:"list",selected:[]string{"list.go"},sources:map[string]string{"list.go":digest}}
  inventory,err:=authenticateTypedIRStockInventory(p.StockProfile,spec)
  if err!=nil||inventory==nil{t.Fatalf("NOMINAL PROOF failed selected inventory: %v",err)}
  defer func(){again,e:=authenticateTypedIRStockInventory(p.StockProfile,spec);if e!=nil||again==nil||!inventory.same(again)||len(p.Compiler.files)!=0||p.checkSourceSnapshot()!=nil{t.Fatal("exact selected source inverse",e)};t.Log("NOMINAL PROOF exact selected source inverse")}()
  var owner *types.Package
  for _,pkg:=range p.Packages[1:]{if pkg.Source==nil||pkg.Source.Type==nil{t.Fatal("missing actual source owner")};for _,dep:=range pkg.Source.Type.Imports(){if dep!=nil&&dep.Path()==path{if owner!=nil&&owner!=dep{t.Fatal("different canonical export owners")};owner=dep}}}
  if owner==nil||!owner.Complete()||!p.StockPaths[path]||p.packageIDs[owner]!=0{t.Fatal("different actual selected opaque canonical owner")}
  raw,err:=typedIRPrivateInitReadPinned(inventory.dir,"list.go",digest)
  if err!=nil||len(raw)!=6428{t.Fatal("actual selected original SDK bytes",err)}
  fs,file,src,info,err:=typedIRNominalSourceCheck(raw,path,filepath.Join(inventory.dir,"list.go"),p.GoSizes,p.StockProfile.GoVersion)
  if err!=nil||src==nil||src==owner||p.packageIDs[src]!=0{t.Fatalf("NOMINAL PROOF failed actual independent checker: %v",err)}
  proof,err:=typedIRNominalSourceCertificate(raw,fs,file,src,owner,info,p.GoSizes,p.StockProfile.GoVersion)
  if err!=nil||proof==nil{t.Fatalf("NOMINAL PROOF failed actual selected certificate: %v",err)}
  if proof.Roots!=2||proof.Fields!=6||proof.Methods!=22||proof.Functions!=1||len(proof.Rows)==0{t.Fatal("different actual selected complete proof",proof)}
  t.Logf("NOMINAL PROOF actual selected accepted roots=%d fields=%d methods=%d functions=%d ledger=%d sourceIndependent=true output0",proof.Roots,proof.Fields,proof.Methods,proof.Functions,len(proof.Rows))
 })
}
