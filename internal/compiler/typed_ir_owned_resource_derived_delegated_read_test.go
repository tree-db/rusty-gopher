package compiler

import (
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Source-only delegated parent-read proof on the unchanged neutral
// Roster/Cursor that already ran natively in #994. No native here.
func TestTypedIROwnedDerivedDelegatedReadSource(t *testing.T){
 base,err:=filepath.Abs("../../testdata/typed_ir/neutral_owned_resource");if err!=nil{t.Fatal(err)}
 pins:=map[string]string{
  "go.mod":"16ac40bcf4b22ef058ddcc5390c0f0173a56b655e2cd88235a49fbf70165c2ca",
  "roster/roster.go":"89cae21dae43a7f84eadb3c46f2c232fc2d8364a90ee4ddb3f4aea296852d3e3",
  "roster/cursor.go":"3209bb3e588f398bac3befe7ea7b1d586ee3fd26c03fd1378f68609a5fdac5d6",
  "cmd/probe/main.go":"0282e0ff132f10230e0ba8b5ca2ddf9d7a5c57937fea360652c1781f857a1765",
 }
 files:=map[string]string{}
 for path,digest:=range pins{
  raw,e:=os.ReadFile(filepath.Join(base,filepath.FromSlash(path)));if e!=nil||typedIRManualDigest(raw)!=digest{t.Fatalf("different exact neutral source %s",path)}
  files[path]=string(raw)
 }
 type edit struct{file,old,new string}
 check:=func(t *testing.T,edits []edit,fields []string,want string){
  t.Helper();root:=t.TempDir()
  for name,body:=range files{
   for _,e:=range edits{if e.file==name{
    if strings.Count(body,e.old)!=1{t.Fatal("different exact source control anchor")}
    body=strings.Replace(body,e.old,e.new,1)
   }}
   target:=filepath.Join(root,filepath.FromSlash(name))
   if err:=os.MkdirAll(filepath.Dir(target),0700);err!=nil{t.Fatal(err)}
   if err:=os.WriteFile(target,[]byte(body),0600);err!=nil{t.Fatal(err)}
  }
  p,err:=loadTypedIR(root,"./cmd/probe","omit");if err!=nil{t.Fatalf("actual source control typecheck: %v",err)}
  pkg:=p.Compiler.pkgs["example.com/rosterprobe/roster"];if pkg==nil||pkg.Type==nil{t.Fatal("missing actual checked fixture")}
  scope:=pkg.Type.Scope();owner:=scope.Lookup("Roster").Type().(*types.Named);child:=scope.Lookup("RosterCursor").Type().(*types.Named)
  makeContract:=func(n *types.Named,name,mode string,derived *types.Named)*typedIROwnedLifecycleContract{
   sel:=types.NewMethodSet(types.NewPointer(n)).Lookup(n.Obj().Pkg(),name);if sel==nil{t.Fatal("missing actual source method")}
   c,e:=typedIROwnedLifecycleContractFor(p,n,sel.Obj().(*types.Func),mode,derived);if e!=nil{t.Fatal(e)};return c
  }
  derive:=makeContract(owner,"Cursor","derive_owned_interface",child)
  parentRead:=makeContract(owner,"Read","read_owned",nil);childRead:=makeContract(child,"Read","read_owned",nil)
  row,err:=typedIROwnedLifecycleDelegatedReadFor(p,derive,parentRead,childRead,fields)
  if want!=""{
   if err==nil||row!=nil||!strings.Contains(err.Error(),want){t.Fatalf("different actual checked source refusal: %v",err)}
   return
  }
  if err!=nil{t.Fatal(err)}
  if row==nil||row.ParentField!="parent"||row.ParentFieldIndex!=0||row.ChildClosedField!="closed"||row.ChildClosedFieldIndex!=2||
   row.ParentClosedField!="closed"||row.ParentClosedFieldIndex!=1||row.ErrorRoot!="example.com/rosterprobe/roster#ErrClosed"||
   len(row.Fields)!=1||row.Fields[0].Name!="index"||row.Fields[0].Index!=1||!typedIRManualCanonicalDigest(row.ABISHA256){
   t.Fatalf("different actual checked parent delegation: %+v",row)
  }
  parentHas:=makeContract(owner,"Has","read_owned",nil);childHas:=makeContract(child,"Has","read_owned",nil)
  has,err:=typedIROwnedLifecycleDelegatedReadFor(p,derive,parentHas,childHas,fields)
  if err!=nil||has==nil||has.ErrorRoot!=row.ErrorRoot||has.ABISHA256==row.ABISHA256||has.Fields[0].field!=row.Fields[0].field{
   t.Fatalf("different actual delegated Has contract: %+v %v",has,err)
  }
 }
 t.Run("unchanged-actual-read-and-has",func(t *testing.T){check(t,nil,[]string{"index"},"")})
 childFile:="roster/cursor.go";parentFile:="roster/roster.go"
 delegate:="return c.parent.Read(c.index)"
 for _,tc:=range []struct{name string;edits []edit;want string}{
  {"child-wrong-root",[]edit{{childFile,"func (c *RosterCursor) Read() ([]byte, error) {\n\tif c == nil || c.closed {\n\t\treturn nil, ErrClosed","func (c *RosterCursor) Read() ([]byte, error) {\n\tif c == nil || c.closed {\n\t\treturn nil, ErrDisabled"}},"source error roots differ"},
  {"parent-wrong-root",[]edit{{parentFile,"func (r *Roster) Read(index int) ([]byte, error) {\n\tif r == nil || r.closed {\n\t\treturn nil, ErrClosed","func (r *Roster) Read(index int) ([]byte, error) {\n\tif r == nil || r.closed {\n\t\treturn nil, ErrDisabled"}},"source error roots differ"},
  {"index-expression",[]edit{{childFile,delegate,"return c.parent.Read(c.index + 1)"}},"argument field differs"},
  {"wrong-child-field",[]edit{{childFile,"\tindex int\n","\tindex int\n\totherIndex int\n"},{childFile,delegate,"return c.parent.Read(c.otherIndex)"}},"argument field differs"},
  {"aliased-parent",[]edit{{childFile,delegate,"p := c.parent\n\treturn p.Read(c.index)"}},"only exact child guard"},
  {"intervening-source-effect",[]edit{{childFile,delegate,"c.index++\n\t"+delegate}},"only exact child guard"},
  {"callback-return",[]edit{{childFile,delegate,"f := func() ([]byte,error) { return c.parent.Read(c.index) }\n\treturn f()"}},"only exact child guard"},
  {"cross-parent-field",[]edit{{childFile,"\tparent *Roster\n","\tparent *Roster\n\totherParent *Roster\n"},{childFile,delegate,"return c.otherParent.Read(c.index)"}},"exact checked private parent pointer capture"},
  {"wrong-derived-capture",[]edit{{parentFile,"return &RosterCursor{parent: r}","return &RosterCursor{parent: nil}"}},"exact checked private parent pointer capture"},
  {"same-shaped-wrong-method",[]edit{{parentFile,"func (r *Roster) Has(index int) (bool, error) {","func (r *Roster) ReadOther(index int) ([]byte,error) { return r.Read(index) }\nfunc (r *Roster) Has(index int) (bool, error) {"},{childFile,delegate,"return c.parent.ReadOther(c.index)"}},"different actual delegated parent method"},
 }{t.Run(tc.name,func(t *testing.T){check(t,tc.edits,[]string{"index"},tc.want)})}
 t.Run("wrong-expected-field",func(t *testing.T){check(t,nil,[]string{"other"},"argument field differs")})
}
