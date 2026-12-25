package compiler

import(
 "go/ast"
 "go/token"
 "go/types"
 "testing"
)

// Pure private-query controls. Actual source inventory and physical
// root custody are independently exercised by the original source
// projection target, not synthesized by this pointer isolation test.
func TestTypedIROwnedArchivedRetainedStartupExactPointerQuery(t *testing.T){
 ty:=types.NewPackage("example.test/startup","startup")
 v:=types.NewVar(token.NoPos,ty,"x",types.Typ[types.Int])
 y:=types.NewVar(token.NoPos,ty,"y",types.Typ[types.Int])
 a:=&types.Initializer{Lhs:[]*types.Var{v},Rhs:ast.NewIdent("a")}
 z:=&types.Initializer{Lhs:[]*types.Var{y},Rhs:ast.NewIdent("z")}
 name:=ast.NewIdent("init");decl:=&ast.FuncDecl{Name:name,Body:&ast.BlockStmt{}}
 fn:=types.NewFunc(token.NoPos,ty,"init",types.NewSignatureType(nil,nil,nil,nil,nil,false))
 pkg:=&Package{Type:ty,Info:&types.Info{InitOrder:[]*types.Initializer{a,z},Defs:map[*ast.Ident]types.Object{name:fn}}}
 p:=&IRProgram{Packages:[]IRPackage{{},{ID:1,Source:pkg}},packageIDs:map[*types.Package]IRPackageID{ty:1}}
 selected:=&typedIROwnedArchivedRetainedStartupSelection{program:p,Status:"source_only_retained_root_projection_no_omission_or_execution_authority",
 allInitializers:map[*types.Initializer]typedIROwnedArchivedRetainedRoot{
 a:{Request:typedIROwnedArchivedRetainedRootRequest{Ordinal:0},pkg:pkg,initializer:a,Status:"selected_for_nonemitting_retained_root_projection"},
 z:{Request:typedIROwnedArchivedRetainedRootRequest{Ordinal:1},pkg:pkg,initializer:z,Status:"original_root_unselected_unexecuted"}},
 allExplicit:map[*types.Func]typedIROwnedArchivedRetainedRoot{
 fn:{Request:typedIROwnedArchivedRetainedRootRequest{Ordinal:0},pkg:pkg,explicit:fn,decl:decl,Status:"selected_for_nonemitting_retained_root_projection"}}}
 if yes,err:=selected.checkedInitializer(pkg,0,a);err!=nil||!yes{t.Fatalf("same checked root rejected: %v",err)}
 if yes,err:=selected.checkedInitializer(pkg,1,z);err!=nil||yes{t.Fatalf("unselected exact original root changed disposition: %v",err)}
 if _,err:=selected.checkedInitializer(pkg,1,a);err==nil{t.Fatal("wrong original ordinal/pointer accepted")}
 if _,err:=selected.checkedInitializer(pkg,0,&types.Initializer{Lhs:a.Lhs,Rhs:a.Rhs});err==nil{t.Fatal("copied root accepted")}
 if yes,err:=selected.checkedExplicit(pkg,0,fn,decl);err!=nil||!yes{t.Fatalf("same exact explicit init rejected: %v",err)}
 if _,err:=selected.checkedExplicit(pkg,0,fn,&ast.FuncDecl{Name:name,Body:decl.Body});err==nil{t.Fatal("different actual explicit AST accepted")}
}
