package compiler

import (
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestTypedIROwnedTransientCopyActualSourceBound(t *testing.T){
 base,e:=filepath.Abs("../../testdata/typed_ir/neutral_owned_resource");if e!=nil{t.Fatal(e)}
 files:=map[string]string{}
 for name,digest:=range map[string]string{
  "go.mod":"16ac40bcf4b22ef058ddcc5390c0f0173a56b655e2cd88235a49fbf70165c2ca",
  "roster/roster.go":"89cae21dae43a7f84eadb3c46f2c232fc2d8364a90ee4ddb3f4aea296852d3e3",
  "roster/cursor.go":"3209bb3e588f398bac3befe7ea7b1d586ee3fd26c03fd1378f68609a5fdac5d6",
  "cmd/probe/main.go":"0282e0ff132f10230e0ba8b5ca2ddf9d7a5c57937fea360652c1781f857a1765",
 }{
  raw,e:=os.ReadFile(filepath.Join(base,filepath.FromSlash(name)));if e!=nil||typedIRManualDigest(raw)!=digest{t.Fatal("different exact source fixture")}
  files[name]=string(raw)
 }
 check:=func(t *testing.T,file,old,new string,positive bool){
  t.Helper();root,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
  for name,body:=range files{
   if name==file{if strings.Count(body,old)!=1{t.Fatal("different source test anchor")};body=strings.Replace(body,old,new,1)}
   path:=filepath.Join(root,filepath.FromSlash(name));if e:=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)}
   if e:=os.WriteFile(path,[]byte(body),0600);e!=nil{t.Fatal(e)}
  }
  p,e:=loadTypedIR(root,"./cmd/probe","omit");if e!=nil{t.Fatal(e)}
  pkg:=p.Compiler.pkgs["example.com/rosterprobe/roster"];scope:=pkg.Type.Scope()
  owner:=scope.Lookup("Roster").Type().(*types.Named);child:=scope.Lookup("RosterCursor").Type().(*types.Named)
  mk:=func(n *types.Named,name,mode string,d *types.Named)*typedIROwnedLifecycleContract{
   selected:=types.NewMethodSet(types.NewPointer(n)).Lookup(n.Obj().Pkg(),name)
   x,e:=typedIROwnedLifecycleContractFor(p,n,selected.Obj().(*types.Func),mode,d);if e!=nil{t.Fatal(e)};return x
  }
  open,e:=typedIROwnedLifecycleContractFor(p,owner,scope.Lookup("Open").(*types.Func),"construct_owned",nil);if e!=nil{t.Fatal(e)}
  derive:=mk(owner,"Cursor","derive_owned_interface",child);v:=mk(child,"View","read_view",nil);c:=mk(child,"Copy","generated_method",nil)
  source,e:=typedIROwnedTransientViewSourceFence(p,derive,v,c);if e!=nil{t.Fatal(e)}
  bound,e:=typedIROwnedTransientCopyBoundFor(p,open,derive,v,source)
  if positive{
   if e!=nil||bound==nil||bound.MaxViewBytes!=2||bound.MinDestinationCapacity!=8||!bound.RequiresRuntimeNoGrowth||!typedIRManualCanonicalDigest(bound.ConstructorLiteralSHA256){t.Fatalf("different actual neutral checked bound: %+v %v",bound,e)}
  }else if e==nil||bound!=nil{t.Fatal("accepted counterfeit source row bound")}
 }
 check(t,"","","",true)
 for _,x:=range []struct{name,file,old,new string}{
  {"oversized","roster/roster.go","{opts.Seed, opts.Seed + 1}","{1,2,3,4,5,6,7,8,9}"},
  {"outer-alias","roster/roster.go","v := r.rows[index]","rows := r.rows; _ = rows; v := r.rows[index]"},
  {"row-rebind","roster/roster.go","v := r.rows[index]","r.rows[index] = []byte{1,2,3}; v := r.rows[index]"},
  {"other-view","roster/cursor.go","return c.parent.rows[c.index], nil","return []byte{1,2,3}, nil"},
  {"alias-owner","roster/roster.go","v := r.rows[index]","type Alias = Roster; _ = Alias{}; v := r.rows[index]"},
 }{t.Run(x.name,func(t *testing.T){check(t,x.file,x.old,x.new,false)})}
}
