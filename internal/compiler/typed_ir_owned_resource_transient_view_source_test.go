package compiler

import (
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Actual checked original neutral fixture only. No native observer is
// executed: #994 retained it once. This test qualifies source-consumer
// candidates, not generated dynamic dispatch or a Rust view ABI.
func TestTypedIROwnedTransientViewSourceFence(t *testing.T){
 base,err:=filepath.Abs("../../testdata/typed_ir/neutral_owned_resource");if err!=nil{t.Fatal(err)}
 pins:=map[string]string{
  "go.mod":"16ac40bcf4b22ef058ddcc5390c0f0173a56b655e2cd88235a49fbf70165c2ca",
  "roster/roster.go":"89cae21dae43a7f84eadb3c46f2c232fc2d8364a90ee4ddb3f4aea296852d3e3",
  "roster/cursor.go":"3209bb3e588f398bac3befe7ea7b1d586ee3fd26c03fd1378f68609a5fdac5d6",
  "cmd/probe/main.go":"0282e0ff132f10230e0ba8b5ca2ddf9d7a5c57937fea360652c1781f857a1765",
 }
 files:=map[string]string{}
 for name,digest:=range pins{
  raw,e:=os.ReadFile(filepath.Join(base,filepath.FromSlash(name)));if e!=nil||typedIRManualDigest(raw)!=digest{t.Fatalf("different actual original neutral file %s",name)}
  files[name]=string(raw)
 }
 check:=func(t *testing.T,changedFile,old,new,want string){
  t.Helper();root:=t.TempDir()
  for name,source:=range files{
   if name==changedFile{if strings.Count(source,old)!=1{t.Fatal("different exact source control anchor")};source=strings.Replace(source,old,new,1)}
   target:=filepath.Join(root,filepath.FromSlash(name));if err:=os.MkdirAll(filepath.Dir(target),0700);err!=nil{t.Fatal(err)}
   if err:=os.WriteFile(target,[]byte(source),0600);err!=nil{t.Fatal(err)}
  }
  p,err:=loadTypedIR(root,"./cmd/probe","omit");if err!=nil{t.Fatalf("actual source control failed typecheck: %v",err)}
  pkg:=p.Compiler.pkgs["example.com/rosterprobe/roster"];if pkg==nil||pkg.Type==nil{t.Fatal("missing exact checked fixture")}
  scope:=pkg.Type.Scope()
  owner:=scope.Lookup("Roster").Type().(*types.Named);child:=scope.Lookup("RosterCursor").Type().(*types.Named)
  mk:=func(n *types.Named,name,mode string,derived *types.Named)*typedIROwnedLifecycleContract{
   s:=types.NewMethodSet(types.NewPointer(n)).Lookup(n.Obj().Pkg(),name);if s==nil{t.Fatal("missing actual source method")}
   c,e:=typedIROwnedLifecycleContractFor(p,n,s.Obj().(*types.Func),mode,derived);if e!=nil{t.Fatal(e)};return c
  }
  derive:=mk(owner,"Cursor","derive_owned_interface",child)
  view:=mk(child,"View","read_view",nil)
  copyMethod:=mk(child,"Copy","generated_method",nil)
  proof,err:=typedIROwnedTransientViewSourceFence(p,derive,view,copyMethod)
  if want!=""{
   if err==nil||proof!=nil||!strings.Contains(err.Error(),want){t.Fatalf("different checked source refusal: %v",err)}
   return
  }
  if err!=nil{t.Fatal(err)}
  if proof==nil||len(proof.Views)!=2||len(proof.Copies)!=1||proof.Copies[0].DestinationCapacity!=8{t.Fatalf("different actual view/copy source census: %+v",proof)}
  counts:=map[string]int{}
  for _,site:=range proof.Views{
   if site.ConcreteDeclaration!=view.Declaration.ID||!typedIRManualCanonicalDigest(site.CallSHA256){t.Fatal("different source view identity")}
   for _,use:=range site.Uses{counts[use.Kind]++;if !typedIRManualCanonicalDigest(use.SHA256){t.Fatal("different exact source use digest")}}
  }
  if len(counts)!=3||counts["nil_test"]!=2||counts["byte_read"]!=1||counts["independent_copy_out"]!=1{t.Fatalf("different exact readonly use census: %v",counts)}
 }
 t.Run("actual-unchanged",func(t *testing.T){check(t,"","","","")})
 for _,tc:=range []struct{name,file,old,new,want string}{
  {"after-next","cmd/probe/main.go","nextErr := cAlias.Next()","nextErr := cAlias.Next()\n\tprintln(view[0])","intervening control"},
  {"mutate-view","cmd/probe/main.go","println(\"view\", viewErr == nil, view != nil, int(view[0]))","view[0] = 99\n\tprintln(\"view\", viewErr == nil, view != nil, int(view[0]))","intervening control"},
  {"alias-view","cmd/probe/main.go","println(\"view\", viewErr == nil, view != nil, int(view[0]))","shadow := view\n\tprintln(shadow[0])\n\tprintln(\"view\", viewErr == nil, view != nil, int(view[0]))","view alias"},
  {"escaping-method","cmd/probe/main.go","view, viewErr := c.View()","_ = c.View\n\tview, viewErr := c.View()","not an immediate"},
  {"unknown-intervention","cmd/probe/main.go","println(\"view\", viewErr == nil, view != nil, int(view[0]))","_, _ = c.Has()\n\tprintln(\"view\", viewErr == nil, view != nil, int(view[0]))","intervening control"},
  {"borrowed-copy-destination","cmd/probe/main.go","out, outErr := c.Copy(dst)","out, outErr := c.Copy(view)","view passed to unsupported callable"},
  {"rebound-copy-destination","cmd/probe/main.go","out, outErr := c.Copy(dst)","dst = make([]byte, 0, 8)\n\tout, outErr := c.Copy(dst)","intervening copy destination effect"},
  {"copy-parameter-rebound","roster/cursor.go","v, err := c.View()","dst = c.parent.rows[0]\n\tv, err := c.View()","generated copy destination parameter"},
 }{t.Run(tc.name,func(t *testing.T){check(t,tc.file,tc.old,tc.new,tc.want)})}
}
