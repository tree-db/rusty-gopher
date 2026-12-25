package compiler
import(
 "go/ast"
 "go/parser"
 "go/token"
 "go/types"
 "testing"
)
func TestTypedIROwnedArchivedFreshBitsetSource(t *testing.T){
 raw:=[]byte(`package p
 type Feature uint8
 type Word uint64
 type Set [2]Word
 type Features *Set
 const shift=6
 const mask=63
 func (s *Set) put(f Feature){s[f>>shift] |= 1<<(f&mask)}
 func Combine(ids ...Feature) Features { var v Set; for _,id:=range ids{v.put(id)}; return &v }
 func More(ids ...Feature) Features { var v Set; v.put(0); for _,id:=range ids{v.put(id)}; return &v }
 var one=Combine(1,64,127)
 var arr=[2]Features{Combine(0),Combine(65)}
 var beyond=Combine(128)
 var extra=More(1)
 var iface any=Combine(1)
 var ifaceArr=[1]any{Combine(2)}
 `)
 fs:=token.NewFileSet();file,err:=parser.ParseFile(fs,"p.go",raw,0);if err!=nil{t.Fatal(err)}
 info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
 conf:=types.Config{Sizes:types.SizesFor("gc","amd64")};ty,err:=conf.Check("example.test/p",fs,[]*ast.File{file},info);if err!=nil{t.Fatal(err)}
 pkg:=&Package{Type:ty,Info:info}
 p:=&IRProgram{Compiler:&Compiler{fs:fs},Files:[]IRFile{{},{ID:1,Path:"p.go",AST:file,Source:raw}}}
 if len(info.InitOrder)!=6{t.Fatalf("actual root census %d",len(info.InitOrder))}
 for i,row:=range info.InitOrder{
  sp:=p.SpanNode(row.Rhs)
  root:=typedIROwnedArchivedRetainedRoot{pkg:pkg,initializer:row,Request:typedIROwnedArchivedRetainedRootRequest{Package:ty.Path(),Kind:"variable_initializer",Ordinal:i,GoFile:"p.go",GoSHA256:typedIRManualDigest(raw),RootSHA256:typedIRManualDigest(raw[sp.Start:sp.End])}}
  facts,err:=typedIROwnedArchivedFreshBitsetSourceFor(p,root)
  if i<2{
   if err!=nil||facts==nil||facts.ArrayLength!=2||facts.WordBits!=64||facts.IndexShift!=6||facts.BitMask!=63||len(facts.Calls)!=i+1{t.Fatalf("actual finite fresh bitset root %d: %+v %v",i,facts,err)}
  }else if err==nil||facts!=nil{t.Fatalf("out-of-bounds bit, extra actual effect or interface boxing accepted at %d",i)}
  changed:=root;changed.Request.RootSHA256=typedIRManualDigest([]byte("changed"))
  if _,err:=typedIROwnedArchivedFreshBitsetSourceFor(p,changed);err==nil{t.Fatal("wrong actual physical root accepted")}
 }
}
