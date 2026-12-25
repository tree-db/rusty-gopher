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

var typedIROwnedV10FixturePins=map[string]string{
 "go.mod":"16ac40bcf4b22ef058ddcc5390c0f0173a56b655e2cd88235a49fbf70165c2ca",
 "roster/roster.go":"89cae21dae43a7f84eadb3c46f2c232fc2d8364a90ee4ddb3f4aea296852d3e3",
 "roster/cursor.go":"3209bb3e588f398bac3befe7ea7b1d586ee3fd26c03fd1378f68609a5fdac5d6",
 "cmd/probe/main.go":"0282e0ff132f10230e0ba8b5ca2ddf9d7a5c57937fea360652c1781f857a1765",
}

func typedIROwnedV10FixtureContracts(t *testing.T,p *IRProgram)(*Package,*types.Named,*types.Named,*types.Named,[]*typedIROwnedLifecycleContract,[]typedIROwnedV7AdapterSpec){
 t.Helper()
 pkg:=p.Compiler.pkgs["example.com/rosterprobe/roster"]
 if pkg==nil||pkg.Type==nil||pkg.Info==nil{t.Fatal("missing exact original checked resource package")}
 scope:=pkg.Type.Scope()
 owner:=scope.Lookup("Roster").Type().(*types.Named);child:=scope.Lookup("RosterCursor").Type().(*types.Named);target:=scope.Lookup("Cursor").Type().(*types.Named)
 type row struct{owner,name,mode,hand,delegate string}
 rows:=[]row{
 {"owner","Open","construct_owned","open_fields",""},{"owner","Read","read_owned","read",""},
 {"owner","Has","read_owned","has",""},{"owner","Cursor","derive_owned_interface","derive",""},
 {"owner","Close","retire_idempotent","close",""},
 {"child","Read","read_owned","cursor_read","Read"},{"child","Has","read_owned","cursor_has","Has"},
 {"child","Next","write_error","next",""},{"child","Seek","write_error","seek",""},
 {"child","View","read_view","cursor_view",""},{"child","Copy","generated_method","",""},
 {"child","Close","retire_idempotent","close_cursor",""},
 }
 var out []*typedIROwnedLifecycleContract
 by:=map[string]*typedIROwnedLifecycleContract{}
 for _,w:=range rows{
  n:=owner;if w.owner=="child"{n=child}
  var fn *types.Func
  if w.mode=="construct_owned"{fn,_=scope.Lookup(w.name).(*types.Func)}else{
   sel:=types.NewMethodSet(types.NewPointer(n)).Lookup(pkg.Type,w.name);if sel!=nil{fn,_=sel.Obj().(*types.Func)}
  }
  var derived *types.Named;if w.mode=="derive_owned_interface"{derived=child}
  c,err:=typedIROwnedLifecycleContractFor(p,n,fn,w.mode,derived);if err!=nil{t.Fatal(err)}
  out=append(out,c);by[w.owner+":"+w.name]=c
 }
 var specs []typedIROwnedV7AdapterSpec
 for j,w:=range rows{
  c:=out[j];spec:=typedIROwnedV7AdapterSpec{Owner:w.owner,ID:c.Declaration.ID,Function:w.name,Mode:w.mode,Hand:w.hand,
   GoFile:c.Declaration.GoFile,GoSHA256:c.Declaration.GoSHA256,DeclarationSHA256:c.Declaration.DeclarationSHA256,BodySHA256:c.Declaration.BodySHA256,ABISHA256:c.ABI}
  if w.delegate!=""{
   parent:=by["owner:"+w.delegate];spec.Delegate=parent.Declaration.ID;spec.DelegateFields=[]string{"index"}
   proof,e:=typedIROwnedLifecycleDelegatedReadFor(p,by["owner:Cursor"],parent,c,spec.DelegateFields);if e!=nil{t.Fatal(e)}
   spec.ABISHA256=proof.ABISHA256
  }
  specs=append(specs,spec)
 }
 return pkg,owner,child,target,out,specs
}

// Actual host author creates only the explicitly requested absent
// manifest in the frozen fixture copy. No original app executes here.
func TestTypedIROwnedV10ActualDerivedManifest(t *testing.T){
 root,output:=os.Getenv("RUSTY_GOPHER_OWNED_V10_SOURCE"),os.Getenv("RUSTY_GOPHER_OWNED_V10_MANIFEST")
 if root==""&&output==""{return}
 if root==""||output==""||!filepath.IsAbs(root)||!filepath.IsAbs(output)||!in(root,output){t.Fatal("expected exact absolute fixture source and new internal manifest path")}
 pins:=map[string]string{};for path,sha:=range typedIROwnedV10FixturePins{pins[path]=sha}
 pins["hand_operations.rs"]="9821f46dcc1683fbf91633cb2716a3d90567f32a6bdf2a1196e439718f8353a6"
 for path,sha:=range pins{raw,err:=os.ReadFile(filepath.Join(root,path));if err!=nil||typedIRManualDigest(raw)!=sha{t.Fatalf("fixture pin %s: %v",path,err)}}
 p,err:=loadTypedIR(root,"./cmd/probe","omit");if err!=nil{t.Fatal(err)}
 pkg,owner,child,target,contracts,specs:=typedIROwnedV10FixtureContracts(t,p)
 m:=typedIROwnedV7Manifest{Schema:typedIROwnedV10Schema,
 Resource:typedIROwnedV7ResourceSpec{Package:pkg.Type.Path(),Type:"Roster",GoFile:"roster/roster.go",GoSHA256:pins["roster/roster.go"],RustFile:"hand_operations.rs",RustSHA256:pins["hand_operations.rs"],State:"Roster"},
 Child:&typedIROwnedV10ChildSpec{Package:pkg.Type.Path(),Type:"RosterCursor",GoFile:"roster/cursor.go",GoSHA256:pins["roster/cursor.go"],State:"Cursor"},Adapters:specs}
 for _,f:=range pkg.Files{fid:=p.fileIDs[f];if fid==0{t.Fatal("actual physical source file")}
  for _,decl:=range f.Decls{g,ok:=decl.(*ast.GenDecl);if !ok{continue}
   for _,node:=range g.Specs{
    if ts,ok:=node.(*ast.TypeSpec);ok&&g.Tok==token.TYPE{
     switch pkg.Info.Defs[ts.Name]{
     case owner.Obj():m.Resource.TypeSHA256,err=typedIRManualMaintenanceRegionSHA(p,fid,ts)
     case child.Obj():m.Child.TypeSHA256,err=typedIRManualMaintenanceRegionSHA(p,fid,ts)
     };if err!=nil{t.Fatal(err)}
    }
    if vs,ok:=node.(*ast.ValueSpec);ok&&g.Tok==token.VAR&&len(vs.Names)==1&&len(vs.Values)==1&&(vs.Names[0].Name=="ErrClosed"||vs.Names[0].Name=="ErrDisabled"){
     v,ok:=pkg.Info.Defs[vs.Names[0]].(*types.Var);if !ok||v!=pkg.Type.Scope().Lookup(vs.Names[0].Name){t.Fatal("different actual source root")}
     a,e:=typedIRManualMaintenanceRegionSHA(p,fid,vs);if e!=nil{t.Fatal(e)}
     b,e:=typedIRManualMaintenanceRegionSHA(p,fid,vs.Values[0]);if e!=nil{t.Fatal(e)}
     m.ErrorRoots=append(m.ErrorRoots,typedIROwnedV7RootSpec{Variable:v.Name(),GoFile:p.Files[fid].Path,GoSHA256:typedIRManualDigest(p.Files[fid].Source),DeclarationSHA256:a,RHSSHA256:b})
    }
   }
  }
 }
 if len(m.ErrorRoots)!=2||m.Resource.TypeSHA256==""||m.Child.TypeSHA256==""||len(specs)!=12{t.Fatal("incomplete source-pinned group")}
 if err:=typedIROwnedDerivedHandleFence(p,owner,child,target,contracts,contracts[3],contracts[10]);err!=nil{t.Fatal(err)}
 if _,err:=typedIROwnedTransientViewSourceFence(p,contracts[3],contracts[9],contracts[10]);err!=nil{t.Fatal(err)}
 raw,err:=json.MarshalIndent(m,"","  ");if err!=nil{t.Fatal(err)};raw=append(raw,'\n')
 decoded,err:=typedIROwnedV7Decode(raw);if err!=nil||len(decoded.Adapters)!=12{t.Fatalf("closed derived manifest: %v",err)}
 for _,guard:=range []struct{before,after string}{
 {"\"schema\":","\"Schema\":"},{"go2rust-manual-adapters/v10","go2rust-manual-adapters/v9"},
 {"\"state\": \"Cursor\"","\"state\": \"Roster\""},{"\"owner\": \"child\"","\"owner\": null"},
 {"\"hand\": \"\"","\"hand\": \"invented\""},{"\"delegate_fields\": [","\"delegate_fields\": null, \"unexpected\": ["},
 }{
  bad:=[]byte(strings.Replace(string(raw),guard.before,guard.after,1));if _,e:=typedIROwnedV7Decode(bad);e==nil{t.Fatal("accepted different closed derived manifest")}
 }
 f,err:=os.OpenFile(output,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if err!=nil{t.Fatal(err)}
 if _,err=f.Write(raw);err!=nil{f.Close();t.Fatal(err)};if err=f.Close();err!=nil{t.Fatal(err)}
}

func TestTypedIROwnedV10DerivedHandleSourceFence(t *testing.T){
 base,err:=filepath.Abs("../../testdata/typed_ir/neutral_owned_resource");if err!=nil{t.Fatal(err)}
 files:=map[string]string{}
 for path,sha:=range typedIROwnedV10FixturePins{raw,e:=os.ReadFile(filepath.Join(base,path));if e!=nil||typedIRManualDigest(raw)!=sha{t.Fatal("different neutral source")};files[path]=string(raw)}
 impostor:=`
type alternative struct{}
func (alternative) Read() ([]byte,error){return nil,nil}
func (alternative) Has() (bool,error){return false,nil}
func (alternative) Next() error{return nil}
func (alternative) Seek(int) error{return nil}
func (alternative) View() ([]byte,error){return nil,nil}
func (alternative) Copy([]byte) ([]byte,error){return nil,nil}
func (alternative) Close() error{return nil}
`
 for _,tc:=range []struct{name,replace,extra string;deny bool}{
 {"actual-unchanged","","",false},
 {"same-method-roster-write","c = alternative{}\n\tcAlias := c",impostor,true},
 {"same-method-roster-init","var impostor roster.Cursor = alternative{}\n\t_ = impostor\n\tcAlias := c",impostor,true},
 {"same-method-roster-range","for _, c = range []alternative{alternative{}} {}\n\tcAlias := c",impostor,true},
 {"unknown-return","c = unusual()\n\tcAlias := c",impostor+"\nfunc unusual() roster.Cursor {return alternative{}}\n",true},
 {"closure-handle","_ = func(){ _ = c }\n\tcAlias := c","",true},
 {"saved-method","saved := c.Next\n\t_ = saved\n\tcAlias := c","",true},
 {"nil-method-expression","_, _ = (*roster.Roster).Read(nil, 0)\n\tcAlias := c","",true},
 {"interface-box","var erased any = c\n\t_ = erased\n\tcAlias := c","",true},
 }{t.Run(tc.name,func(t *testing.T){
  root:=t.TempDir()
  for path,body:=range files{
   if path=="cmd/probe/main.go"&&tc.replace!=""{
    if strings.Count(body,"cAlias := c")!=1{t.Fatal("different source control anchor")}
    body=strings.Replace(body,"cAlias := c",tc.replace,1)+tc.extra
   }
   name:=filepath.Join(root,path);if err:=os.MkdirAll(filepath.Dir(name),0700);err!=nil{t.Fatal(err)}
   if err:=os.WriteFile(name,[]byte(body),0600);err!=nil{t.Fatal(err)}
  }
  p,err:=loadTypedIR(root,"./cmd/probe","omit");if err!=nil{t.Fatalf("actual source control typecheck: %v",err)}
  _,owner,child,target,contracts,_:=typedIROwnedV10FixtureContracts(t,p)
  err=typedIROwnedDerivedHandleFence(p,owner,child,target,contracts,contracts[3],contracts[10])
  if tc.deny&&err==nil||!tc.deny&&err!=nil{t.Fatalf("unexpected actual derived source fence: %v",err)}
 })}
}
