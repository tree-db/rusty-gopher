package compiler
import(
 "go/ast"
 "go/parser"
 "go/token"
 "go/types"
 "testing"
)

func TestTypedIRArchivedGuardedProjectedDelegateShape(t *testing.T){
 for _,tc:=range []struct{name,tail string;want bool}{
  {"exact","return o.view.Read(key)",true},
  {"different-field","return o.other.Read(key)",false},
  {"different-method","return o.view.Other(key)",false},
  {"changed-argument","return o.view.Read([]byte{1})",false},
  {"extra-local","v:=o.view; return v.Read(key)",false},
  {"method-value","f:=o.view.Read; return f(key)",false},
 }{
  t.Run(tc.name,func(t *testing.T){
   raw:=`package fixture
type Owner struct { view *View; other *View }
type View struct {}
func (*View) Read(k []byte)(bool,error){ return len(k)>0,nil }
func (*View) Other(k []byte)(bool,error){ return false,nil }
func (o *Owner) Probe(key []byte)(bool,error){
 if o==nil {return false,nil}
 `+tc.tail+`
}
`
   fs:=token.NewFileSet();file,e:=parser.ParseFile(fs,"fixture.go",raw,0);if e!=nil{t.Fatal(e)}
   info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
   pkg,e:=(&types.Config{}).Check("fixture.test/projected",fs,[]*ast.File{file},info);if e!=nil{t.Fatal(e)}
   owner:=pkg.Scope().Lookup("Owner").Type().(*types.Named)
   view:=pkg.Scope().Lookup("View").Type().(*types.Named)
   field:=owner.Underlying().(*types.Struct).Field(0)
   target:=types.NewMethodSet(types.NewPointer(view)).Lookup(pkg,"Read").Obj().(*types.Func)
   var decl *ast.FuncDecl;for _,node:=range file.Decls{if d,ok:=node.(*ast.FuncDecl);ok&&d.Name.Name=="Probe"{decl=d}}
   if decl==nil{t.Fatal("missing checked source declaration")}
   origin:=info.Defs[decl.Name].(*types.Func);guard:=decl.Body.List[0].(*ast.IfStmt)
   got,e:=typedIRArchivedGuardedProjectedDelegateShapeFor(info,decl,origin,guard,field,view,target)
   if (e==nil)!=tc.want||(got!=nil)!=tc.want{t.Fatalf("checked shape success=%v, want=%v: %v",e==nil,tc.want,e)}
   if got!=nil&&(got.field!=field||got.method!=target||got.child!=view||got.index!=0){t.Fatal("different actual field/target objects")}
  })
 }
}
