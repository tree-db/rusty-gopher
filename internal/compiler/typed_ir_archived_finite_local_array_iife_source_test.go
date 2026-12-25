package compiler
import(
 "encoding/binary"
 "go/ast"
 "go/parser"
 "go/token"
 "go/types"
 "testing"
)
func TestTypedIROwnedArchivedFiniteArrayIIFESource(t *testing.T){
 raw:=[]byte(`package p
 const maxLen=33
 func effect() uint8{return 1}
 var one=func()(r [4]uint8){for i:=range r{r[i]=0xff};return r}()
 var two=func()(t [32]uint32){for s:=range t{switch{case s==0||s>175:t[s]=1;case s<16:t[s]=uint32(s);default:b,m:=(s+16)>>3,(s+16)&7;t[s]=uint32(8+m)<<(b-3)|uint32(b-3)<<24}};return t}()
 var three=func()(tab [256]uint64){for t:=range tab{ml:=t>>2;v:=uint64(t>>1&1)<<12;switch{case t>199||ml>33&&t&1!=0:v|=1<<50;case ml>33:v|=1<<33|uint64(ml-34)<<40;default:v|=uint64(ml)|uint64(t&1^1)<<19;if ml==maxLen+1{v|=1<<26}};tab[t]=v};return tab}()
 var wrong=func()(r [4]uint8){for i:=range r{r[i+1]=1};return r}()
 var call=func()(r [4]uint8){for i:=range r{r[i]=effect()};return r}()
 var hidden=func()(r [4]uint8){for i:=range r{if i==99{r[i]=effect()};r[i]=1};return r}()
 `)
 fs:=token.NewFileSet();file,err:=parser.ParseFile(fs,"p.go",raw,0);if err!=nil{t.Fatal(err)}
 info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{}}
 sizes:=types.SizesFor("gc","amd64");conf:=types.Config{Sizes:sizes};ty,err:=conf.Check("example.test/p",fs,[]*ast.File{file},info);if err!=nil{t.Fatal(err)}
 pkg:=&Package{Type:ty,Info:info};p:=&IRProgram{Compiler:&Compiler{fs:fs},GoSizes:sizes,Files:[]IRFile{{},{ID:1,Path:"p.go",AST:file,Source:raw}}}
 if len(info.InitOrder)!=6{t.Fatalf("actual source root census %d",len(info.InitOrder))}
 expected:=[][]uint64{make([]uint64,4),make([]uint64,32),make([]uint64,256)}
 for i:=range expected[0]{expected[0][i]=255}
 for i:=range expected[1]{switch{case i==0||i>175:expected[1][i]=1;case i<16:expected[1][i]=uint64(i);default:b,m:=(i+16)>>3,(i+16)&7;expected[1][i]=uint64(uint32(8+m)<<(b-3)|uint32(b-3)<<24)}}
 for t:=range expected[2]{ml:=t>>2;v:=uint64(t>>1&1)<<12;switch{case t>199||ml>33&&t&1!=0:v|=1<<50;case ml>33:v|=1<<33|uint64(ml-34)<<40;default:v|=uint64(ml)|uint64(t&1^1)<<19;if ml==34{v|=1<<26}};expected[2][t]=v}
 for j,row:=range info.InitOrder{
  sp:=p.SpanNode(row.Rhs)
  root:=typedIROwnedArchivedRetainedRoot{pkg:pkg,initializer:row,Request:typedIROwnedArchivedRetainedRootRequest{Package:ty.Path(),Kind:"variable_initializer",Ordinal:j,GoFile:"p.go",GoSHA256:typedIRManualDigest(raw),RootSHA256:typedIRManualDigest(raw[sp.Start:sp.End])}}
  fact,err:=typedIROwnedArchivedFiniteArrayIIFESourceFor(p,root)
  if j<3{
   enc:=make([]byte,len(expected[j])*8);for i,v:=range expected[j]{binary.LittleEndian.PutUint64(enc[i*8:],v)}
   if err!=nil||fact==nil||fact.Length!=int64(len(expected[j]))||fact.IndexedWrites!=fact.Length||fact.CanonicalValueSHA256!=typedIRManualDigest(enc){t.Fatalf("actual finite source values %d: %+v %v",j,fact,err)}
  }else if err==nil||fact!=nil{t.Fatalf("different index or arbitrary external source effect accepted %d",j)}
 }
}
