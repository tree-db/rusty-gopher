package compiler

import (
 "encoding/json"
 "go/ast"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Actual hosted qualification manifest author. These fixture names,
// source pins and entry command belong exclusively to the witness,
// never to product loading/selection.
func TestTypedIROwnedV8ActualDirectByteOwnerManifest(t *testing.T){
 root,output:=os.Getenv("RUSTY_GOPHER_OWNED_V8_SOURCE"),os.Getenv("RUSTY_GOPHER_OWNED_V8_MANIFEST")
 if root==""&&output==""{return}
 if root==""||output==""||!filepath.IsAbs(root)||!filepath.IsAbs(output)||!in(root,output){t.Fatal("expected exact absolute fixture source and new internal manifest path")}
 want:=map[string]string{
  "go.mod":"596282f00048acfbc7ddc5595d597e20a9fa14b2e06be83f2e44a54ed709860e",
  "catalog/catalog.go":"ea9577119157d3cde931a1acd8eeb456a3d622e661404099145eb6162ee5a6d1",
  "cmd/probe/main.go":"b62732361fc67943dcaa2914db49a834b67d1c145f416191c414dccc0320b673",
  "hand_operations.rs":"b0114f04b1c2989684271276b2e8fbb830acb36f8d0a57a513a82aceae9038d0",
 }
 for path,sha:=range want{raw,err:=os.ReadFile(filepath.Join(root,path));if err!=nil||typedIRManualDigest(raw)!=sha{t.Fatalf("fixture pin %s: %v",path,err)}}
 p,err:=loadTypedIR(root,"./cmd/probe","omit");if err!=nil{t.Fatal(err)}
 pkg:=p.Compiler.pkgs["example.com/catalogbyteprobe/catalog"]
 if pkg==nil||pkg.Type==nil||pkg.Info==nil{t.Fatal("missing actual original checked package")}
 obj,_:=pkg.Type.Scope().Lookup("Catalog").(*types.TypeName);if obj==nil{t.Fatal("missing Catalog type")}
 owner,_:=obj.Type().(*types.Named);if owner==nil{t.Fatal("missing exact Catalog nominal")}
 m:=typedIROwnedV7Manifest{Schema:typedIROwnedV8Schema,Resource:typedIROwnedV7ResourceSpec{Package:pkg.Type.Path(),Type:"Catalog",GoFile:"catalog/catalog.go",GoSHA256:want["catalog/catalog.go"],RustFile:"hand_operations.rs",RustSHA256:want["hand_operations.rs"],State:"Roster"}}
 for _,f:=range pkg.Files{fid:=p.fileIDs[f];if fid==0{t.Fatal("missing physical file")}
  for _,decl:=range f.Decls{g,ok:=decl.(*ast.GenDecl);if !ok{continue}
   for _,node:=range g.Specs{
    if ts,ok:=node.(*ast.TypeSpec);ok&&g.Tok==token.TYPE&&pkg.Info.Defs[ts.Name]==obj{
     m.Resource.TypeSHA256,err=typedIRManualMaintenanceRegionSHA(p,fid,ts);if err!=nil{t.Fatal(err)}
    }
    if vs,ok:=node.(*ast.ValueSpec);ok&&g.Tok==token.VAR&&len(vs.Names)==1&&len(vs.Values)==1&&(vs.Names[0].Name=="ErrClosed"||vs.Names[0].Name=="ErrDisabled"){
     v,ok:=pkg.Info.Defs[vs.Names[0]].(*types.Var);if !ok||v!=pkg.Type.Scope().Lookup(vs.Names[0].Name){t.Fatal("different actual root")}
     a,e:=typedIRManualMaintenanceRegionSHA(p,fid,vs);if e!=nil{t.Fatal(e)}
     b,e:=typedIRManualMaintenanceRegionSHA(p,fid,vs.Values[0]);if e!=nil{t.Fatal(e)}
     m.ErrorRoots=append(m.ErrorRoots,typedIROwnedV7RootSpec{Variable:v.Name(),GoFile:p.Files[fid].Path,GoSHA256:typedIRManualDigest(p.Files[fid].Source),DeclarationSHA256:a,RHSSHA256:b})
    }
   }
  }
 }
 methods:=types.NewMethodSet(types.NewPointer(owner))
 var contracts []*typedIROwnedLifecycleContract
 for _,w:=range []struct{name,mode,hand string}{{"Open","construct_owned","open_fields"},{"Read","read_owned","read"},{"Has","read_owned","has"},{"Close","retire_idempotent","close"}}{
  var fn *types.Func
  if w.mode=="construct_owned"{fn,_=pkg.Type.Scope().Lookup(w.name).(*types.Func)}else{sel:=methods.Lookup(pkg.Type,w.name);if sel!=nil{fn,_=sel.Obj().(*types.Func)}}
  c,e:=typedIROwnedLifecycleContractFor(p,owner,fn,w.mode,nil);if e!=nil{t.Fatal(e)}
  contracts=append(contracts,c)
  spec:=typedIROwnedV7AdapterSpec{ID:c.Declaration.ID,Function:w.name,Mode:w.mode,Hand:w.hand,GoFile:c.Declaration.GoFile,GoSHA256:c.Declaration.GoSHA256,DeclarationSHA256:c.Declaration.DeclarationSHA256,BodySHA256:c.Declaration.BodySHA256,ABISHA256:c.ABI}
  if w.mode=="read_owned"{
   mode:=typedIROwnedVisibleByteMode{Parameter:0,Maximum:64}
   spec.VisibleByte=&mode;spec.ABISHA256=typedIROwnedVisibleByteABISHA(c.ABI,mode)
  }
  m.Adapters=append(m.Adapters,spec)
 }
 if len(m.ErrorRoots)!=2||m.Resource.TypeSHA256==""{t.Fatal("incomplete source-pinned manifest")}
 for j,spec:=range m.Adapters{if spec.VisibleByte!=nil{
  proof,err:=typedIROwnedLifecycleVisibleByteProofFor(p,contracts[j],contracts,*spec.VisibleByte)
  if err!=nil{t.Fatal(err)}
  want:=9;if spec.Function=="Has"{want=5}
  if len(proof.sites)!=want||spec.ABISHA256==""{t.Fatalf("different actual visible-byte source sites/ABI %s",spec.Function)}
 }}
 raw,err:=json.MarshalIndent(m,"","  ");if err!=nil{t.Fatal(err)};raw=append(raw,'\n')
 decoded,err:=typedIROwnedV7Decode(raw);if err!=nil||len(decoded.Adapters)!=4{t.Fatalf("closed manifest: %v",err)}
 for _,guard:=range []struct{before,after string}{{"\"schema\":","\"Schema\":"},{"\"state\": \"Roster\"","\"state\": \"Roster\", \"unexpected\": true"},{"go2rust-manual-adapters/v8","go2rust-manual-adapters/v7"},{"\"maximum\": 64","\"maximum\": 0"},{"\"parameter\": 0","\"parameter\": null"}}{
  bad:=[]byte(strings.Replace(string(raw),guard.before,guard.after,1));if _,e:=typedIROwnedV7Decode(bad);e==nil{t.Fatal("accepted different closed manifest")}
 }
 f,err:=os.OpenFile(output,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if err!=nil{t.Fatal(err)}
 if _,err=f.Write(raw);err!=nil{f.Close();t.Fatal(err)};if err=f.Close();err!=nil{t.Fatal(err)}
}
