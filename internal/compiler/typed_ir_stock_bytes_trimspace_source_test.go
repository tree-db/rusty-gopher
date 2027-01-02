package compiler

import(
 "os"
 "path/filepath"
 "strings"
 "testing"
)

const typedIRBytesTrimSpaceOrdinarySource = `package main
import "bytes"
type part struct{ low,high int }
type record struct{ data,other []byte; parts []part }
func neutral(v,other []byte,lo,hi int) []byte {
 _=len(other)
 out:=bytes.TrimSpace(v[lo:hi])
 return out
}
func(r *record) clean(i int,key []byte) []byte {
 v:=bytes.TrimSpace(r.data[r.parts[i].low:r.parts[i].high])
 if len(v)>=len(key)+1 { v=bytes.TrimSpace(v[len(key)+1:]) }
 return v
}
func main(){
 a:=[]byte("  a xyz  ");other:=[]byte("other")
 v:=neutral(a,other,0,len(a));if len(v)>0 {v[0]='X'}
 r:=record{data:a,other:other,parts:[]part{{0,len(a)}}}
 n:=r.clean(0,[]byte("X"));println(len(n),cap(n),a[2]=='X')
}
`
func typedIRBytesTrimSpaceTestProgram(t *testing.T,src string,readable bool)*IRProgram{
 t.Helper();root:=t.TempDir()
 for name,body:=range map[string]string{"go.mod":"module example.invalid/ordinary-byte-trimspace\n\ngo 1.26.3\n","main.go":src}{if err:=os.WriteFile(filepath.Join(root,name),[]byte(body),0600);err!=nil{t.Fatal(err)}}
 p,err:=loadTypedIR(root,".","omit");if err!=nil||p==nil||p.Compiler==nil{t.Fatal("actual ordinary checked source",err)}
 p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
 return p
}
func TestTypedIRStockBytesTrimSpaceActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,true)
 for _,layout:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{t.Run(layout.name,func(t *testing.T){
  p:=typedIRBytesTrimSpaceTestProgram(t,typedIRBytesTrimSpaceOrdinarySource,layout.readable)
  q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||s==nil||s.bytesProvider==nil||s.bytesProvider.trimSpace==nil{t.Fatal("actual ordinary byte TrimSpace owner",err)}
  r:=s.bytesProvider.trimSpace
  if err=r.revalidate(s.bytesProvider);err!=nil{t.Fatal("actual complete byte TrimSpace receipt",err)}
  direct,copies:=0,0
  for f,sites:=range r.sites{for k,site:=range sites{
   direct++;i:=site.instruction;bb:=&f.Blocks[k.block];view,pos,ok:=typedIRStockSearchProducer(f,i.Inputs[0])
   if !ok||view.Op!=IRSliceView||pos.block!=k.block||pos.index!=k.row-1{t.Fatal("actual slice view geometry")}
   refuse:=func(){
    t.Helper()
    if err:=verifyTypedIRFunction(p,f);err!=nil{t.Fatal("copied physical ordinary IR is invalid",err)}
    if _,err:=r.checked(f,k.block,k.row);err==nil{t.Fatal("unproved copied view or result admitted")}
    if r.revalidate(s.bytesProvider)==nil{t.Fatal("unproved copied final receipt admitted")};copies++
   }
   if f.Decl.Name.Name=="neutral"{
    load,_,ok:=typedIRStockSearchProducer(f,view.Inputs[0]);if !ok||len(load.Places)!=1||len(f.Params)!=4{t.Fatal("actual direct byte descriptor producer")}
    pid:=load.Places[0];orig:=f.Places[pid];f.Places[pid].Symbol=f.Params[1];refuse();f.Places[pid]=orig
    vi:=pos.index;origView:=bb.Instrs[vi]
    changed:=origView;changed.Inputs=append([]IRValueID(nil),origView.Inputs...);changed.Inputs[1],changed.Inputs[2]=changed.Inputs[2],changed.Inputs[1];bb.Instrs[vi]=changed;refuse();bb.Instrs[vi]=origView
    store:=bb.Instrs[k.row+2];if store.Op!=IRStore||len(store.Places)!=1{t.Fatal("actual typed local result store",store)}
    pid=store.Places[0];old:=f.Places[pid];f.Places[pid].Symbol=f.Params[1];refuse();f.Places[pid]=old
   }
   if f.Decl.Name.Name=="clean"&&view.BoundMask==3{
    load,_,ok:=typedIRStockSearchProducer(f,view.Inputs[0]);if !ok||len(load.Places)!=1{t.Fatal("actual pointer field byte view")}
    pid:=load.Places[0];old:=f.Places[pid]
    if old.Kind!=IRPlaceField||len(old.Field)!=1||old.Field[0]!=0{t.Fatal("different checked first descriptor field")}
    change:=old;change.Field=append([]int(nil),old.Field...);change.Field[0]=1;f.Places[pid]=change;refuse();f.Places[pid]=old
    load,_,ok=typedIRStockSearchProducer(f,view.Inputs[1]);if !ok||len(load.Places)!=1{t.Fatal("actual nested bound field")}
    pid=load.Places[0];old=f.Places[pid];if old.Kind!=IRPlaceField||len(old.Field)!=1||old.Field[0]!=0{t.Fatal("different checked first bound field")}
    change=old;change.Field=append([]int(nil),old.Field...);change.Field[0]=1;f.Places[pid]=change;refuse();f.Places[pid]=old
   }
   if err:=r.revalidate(s.bytesProvider);err!=nil{t.Fatal("restored exact measured byte TrimSpace receipt",err)}
  }}
  if direct!=3||copies!=5{t.Fatal("different actual source and copied receipt counts",direct,copies)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary byte TrimSpace source emission",err)}
  var views,nils int
  for name,raw:=range p.Compiler.files{if strings.HasPrefix(name,"src/go/")&&strings.HasSuffix(name,".rs"){views+=strings.Count(string(raw),"__rg_input.view(Some(__rg_begin as i64), Some(__rg_end as i64), None)");nils+=strings.Count(string(raw),"else { crate::go_memory::Slice::<u8>::default() }")}}
  if views!=3||nils!=3{t.Fatal("different actual alias-preserving TrimSpace source markers",views,nils)}
  t.Logf("ACTUAL_ORDINARY_BYTES_TRIMSPACE_SOURCE layout=%s direct=%d copied=%d view=%d nil=%d no_runtime",layout.name,direct,copies,views,nils)
 })}
}
func TestTypedIRStockBytesTrimSpaceRefusesUnprovedSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,true)
 for _,row:=range []struct{name,imports,body string}{
  {"direct","bytes",`func main(){a:=[]byte(" a ");v:=bytes.TrimSpace(a);println(len(v))}`},
  {"returned","bytes",`func t(a []byte)[]byte{return bytes.TrimSpace(a[:])};func main(){println(len(t([]byte("a"))))}`},
  {"full-view","bytes",`func main(){a:=[]byte(" a ");v:=bytes.TrimSpace(a[0:len(a):cap(a)]);println(len(v))}`},
  {"retained","bytes",`func main(){a:=[]byte(" a ");f:=bytes.TrimSpace;v:=f(a[:]);println(len(v))}`},
  {"mixed","bytes",`func main(){a:=[]byte(" a ");v:=bytes.TrimSpace(a[:]);println(bytes.Equal(v,a))}`},
  {"unicode-contact","bytes",`func main(){a:=[]byte(" a ");v:=bytes.TrimSpace(a[:]);println(len(v),unicode.IsSpace(' '))}`},
  {"dormant","bytes",`func dormant(a []byte){v:=bytes.TrimSpace(a[:]);println(len(v))};func main(){println("ordinary")}`},
 }{t.Run(row.name,func(t *testing.T){
   imports:="import \"bytes\"\n";if row.name=="unicode-contact"{imports+="import \"unicode\"\n"}
   p:=typedIRBytesTrimSpaceTestProgram(t,"package main\n"+imports+row.body+"\n",false)
   q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err==nil&&q!=nil&&s!=nil{err=emitTypedIR(p,q)}
   if err==nil{t.Fatal("unproved adjacent ordinary byte TrimSpace source acquired authority")}
   t.Logf("ACTUAL_ORDINARY_BYTES_TRIMSPACE_REFUSAL=%s",row.name)
 })}
}
func TestTypedIRImportOnlyBytesTrimSpaceMustBeInactive(t *testing.T){
 p:=&IRProgram{};q:=&typedIRInterfacePlanner{program:p};s:=&preparedTypedIRStock{program:p,owner:q};q.stock=s
 owners,e:=typedIRImportOnlyKnownProviders(p,q)
 if e!=nil||len(owners)!=2||owners[0].role!="interface"||owners[0].owner!=q||owners[1].role!="stock"||owners[1].owner!=s{t.Fatal("different fixed capsule inactive provider census",e)}
 s.bytesProvider=&typedIRBytesProvider{trimSpace:&typedIRBytesTrimSpaceProvider{}}
 if owners,e=typedIRImportOnlyKnownProviders(p,q);e==nil||owners!=nil||!strings.Contains(e.Error(),"actual stock bytes.TrimSpace provider is outside dependency capsule scope"){t.Fatal("nonnil unary bytes.TrimSpace acquired fixed capsule scope",e)}
}
