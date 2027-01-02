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

// The exact benign review case previously regressed when a lexical-only
// TrimSpace helper activated the active unary provider. Only a genuinely
// unreferenced private direct declaration remains inactive; the existing
// binary comparison owner must still authenticate and emit its own call.
const typedIRBytesTrimSpaceDormantComparisonSource=`package main
import "bytes"
func unused(a []byte)bool {v:=bytes.TrimSpace(a[:]);return len(v)>0}
func main(){a:=[]byte("abc");b:=[]byte("abc");println(bytes.Equal(a,b))}
`
func TestTypedIRStockBytesTrimSpaceDormantComparisonInactive(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,true)
 for _,layout:=range []string{"default","readable"}{t.Run(layout,func(t *testing.T){
  p:=typedIRBytesTrimSpaceTestProgram(t,typedIRBytesTrimSpaceDormantComparisonSource,layout=="readable")
  q,s,e:=typedIRErrorsJoinPrepareOrdinary(p);if e!=nil||q==nil||s==nil||s.bytesProvider==nil||s.bytesProvider.trimSpace!=nil{t.Fatal("dormant lexical helper activated unary owner or lost actual old comparison",e)}
  direct:=0;for _,f:=range p.Functions{for _,bb:=range f.Blocks[1:]{for _,op:=range bb.Instrs{obj:=s.bytesProvider.symbol(op.Symbol);if obj==nil||obj.Pkg()!=s.bytesProvider.stock{continue};checked,e:=s.bytesProvider.checkCall(f,op);if e!=nil||checked.name!="Equal"{t.Fatal("different actual old direct comparison",e)};direct++}}}
  if direct!=1{t.Fatal("different actual physical binary-only census",direct)}
  if e=emitTypedIR(p,q);e!=nil{t.Fatal("ordinary old comparison source refused",e)}
  main:=p.Compiler.files["src/go/main.rs"]
  if strings.Count(string(main),"if __rg_na != __rg_nb { false } else { let mut __rg_eq = true;")!=1||strings.Contains(string(main),"__rg_input.view(Some(__rg_begin as i64)"){t.Fatal("different old binary or dormant unary source marker")}
  t.Logf("ACTUAL_DORMANT_BYTES_COMPARISON_INACTIVE layout=%s equal=1 trim=0 no_runtime",layout)
 })}
}
func TestTypedIRStockBytesTrimSpaceInactiveNearRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,true)
 for _,c:=range []struct{name,source string}{
  {"reached",strings.Replace(typedIRBytesTrimSpaceDormantComparisonSource,"println(bytes.Equal(a,b))","println(bytes.Equal(a,b),unused(a))",1)},
  {"referenced-dormant",typedIRBytesTrimSpaceDormantComparisonSource+`func Wrapper(a []byte)bool{return unused(a)}` },
  {"exported",strings.Replace(typedIRBytesTrimSpaceDormantComparisonSource,"func unused(","func Unused(",1)},
  {"retained-dormant",strings.Replace(typedIRBytesTrimSpaceDormantComparisonSource,"v:=bytes.TrimSpace(a[:])","trim:=bytes.TrimSpace;v:=trim(a[:])",1)},
  {"method-dormant",strings.Replace(typedIRBytesTrimSpaceDormantComparisonSource,"func unused(","type receiver struct{};func (receiver) unused(",1)},
  {"closure-dormant",strings.Replace(typedIRBytesTrimSpaceDormantComparisonSource,"v:=bytes.TrimSpace(a[:]);return len(v)>0","f:=func()bool{v:=bytes.TrimSpace(a[:]);return len(v)>0};return f()",1)},
 }{t.Run(c.name,func(t *testing.T){for _,layout:=range []string{"default","readable"}{t.Run(layout,func(t *testing.T){
  p:=typedIRBytesTrimSpaceTestProgram(t,c.source,layout=="readable")
  q,s,e:=typedIRErrorsJoinPrepareOrdinary(p);if e==nil&&q!=nil&&s!=nil{e=emitTypedIR(p,q)}
  if e==nil||!strings.Contains(e.Error(),"bytes.TrimSpace"){t.Fatal("different actual non-exempt source refusal",e)}
  if len(p.Compiler.files)!=0{t.Fatal("unexpected output on unproved near-inactive source")}
  t.Logf("ACTUAL_DORMANT_BYTES_COMPARISON_NEAR_REFUSAL case=%s layout=%s no_runtime",c.name,layout)
 })}})}
}


// Keep the same exact benign review fixtures. Inactive nomination of
// the unary provider must not take authority away from either old owner.
func typedIRBytesTrimSpaceDormantOldOwnerSources() []struct{name,source string; markers []string}{
 return []struct{name,source string;markers []string}{
  {"buffer",typedIRNonEntryLocalBytesBufferProgram+`
func unused(a []byte)bool {v:=bytes.TrimSpace(a[:]);return len(v)>0}
`,[]string{"buf.load().view(Some(off.load()), None, None).to_vec()","data.extend_from_slice(&arguments.0)"}},
  {"search",`package main
import "bytes"
func unused(a []byte)bool {v:=bytes.TrimSpace(a[:]);return len(v)>0}
func main(){a:=[]byte("abc");b:=[]byte("bc");println(bytes.Index(a,b),bytes.IndexByte(a,'c'))}
`,[]string{"__rg_na - __rg_nb","let __rg_c: u8"}},
 }
}
func TestTypedIRStockBytesTrimSpaceDormantOldOwnersInactive(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,true)
 for _,c:=range typedIRBytesTrimSpaceDormantOldOwnerSources(){t.Run(c.name,func(t *testing.T){for _,layout:=range []string{"default","readable"}{t.Run(layout,func(t *testing.T){
  p:=typedIRBytesTrimSpaceTestProgram(t,c.source,layout=="readable")
  q,s,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if e!=nil||q==nil||s==nil||s.bytesProvider==nil||s.bytesProvider.trimSpace!=nil{t.Fatal("dormant lexical helper activated unary owner or lost actual old operation",e)}
  r:=s.bytesProvider;direct:=0
  for _,f:=range p.Functions{for _,bb:=range f.Blocks[1:]{for _,op:=range bb.Instrs{
   obj:=r.symbol(op.Symbol);if obj==nil||obj.Pkg()!=r.stock{continue}
   if c.name=="buffer"{
    if r.buffer==nil||r.searchSource!=nil||!r.buffer.method(obj){t.Fatal("different old Buffer owner",obj)}
    if _,e=r.buffer.checkedMethod(f,op);e!=nil{t.Fatal(e)}
   }else{
    if r.buffer!=nil||r.searchSource==nil{t.Fatal("missing old search source receipt")}
    checked,e:=r.checkCall(f,op);if e!=nil||(checked.name!="Index"&&checked.name!="IndexByte"){t.Fatal("different old search owner",e)}
   }
   direct++
  }}}
  if direct!=2{t.Fatal("different exact existing physical old operation census",direct)}
  if e=emitTypedIR(p,q);e!=nil{t.Fatal("ordinary old operation source refused",e)}
  main:=string(p.Compiler.files["src/go/main.rs"])
  for _,marker:=range c.markers{if strings.Count(main,marker)!=1{t.Fatal("different exact old owner marker",marker)}}
  if strings.Contains(main,"__rg_input.view(Some(__rg_begin as i64)"){t.Fatal("unexpected dormant unary marker")}
  t.Logf("ACTUAL_DORMANT_BYTES_OLDOWNERS_INACTIVE case=%s layout=%s direct=2 trim=0 no_runtime",c.name,layout)
 })}})}
}
func TestTypedIRStockBytesTrimSpaceDormantOldOwnersNearRefusal(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,true)
 for _,c:=range typedIRBytesTrimSpaceDormantOldOwnerSources(){t.Run(c.name,func(t *testing.T){
  for _,v:=range []struct{name,source string}{
   {"active",strings.Replace(c.source,"func main(){","func main(){println(unused([]byte(\" x \")));",1)},
   {"retained",strings.Replace(c.source,"v:=bytes.TrimSpace(a[:])","trim:=bytes.TrimSpace;v:=trim(a[:])",1)},
   {"referenced",c.source+`func Wrapper(a []byte)bool{return unused(a)}` },
   {"method",strings.Replace(c.source,"func unused(","type receiver struct{};func (receiver) unused(",1)},
  }{t.Run(v.name,func(t *testing.T){for _,layout:=range []string{"default","readable"}{t.Run(layout,func(t *testing.T){
   p:=typedIRBytesTrimSpaceTestProgram(t,v.source,layout=="readable")
   q,s,e:=typedIRErrorsJoinPrepareOrdinary(p);if e==nil&&q!=nil&&s!=nil{e=emitTypedIR(p,q)}
   if e==nil||!strings.Contains(e.Error(),"bytes.TrimSpace"){t.Fatal("different actual non-exempt old-owner refusal",e)}
   if len(p.Compiler.files)!=0{t.Fatal("unexpected output on unproved old-owner source")}
   t.Logf("ACTUAL_DORMANT_BYTES_OLDOWNERS_NEAR_REFUSAL case=%s variant=%s layout=%s no_runtime",c.name,v.name,layout)
  })}})}
 })}
}


// The formerly rejected direct private dormant wrapper is now proved as
// part of a complete unrooted closure. A reference from an exported
// wrapper remains the old near-refusal above. Use the same three exact
// ordinary old-owner fixtures observed before and after the regression.
func typedIRBytesTrimSpaceDormantClosedOwnerSources() []struct{name,source string;markers []string}{
 rows:=[]struct{name,source string;markers []string}{
  {"equal",typedIRBytesTrimSpaceDormantComparisonSource,[]string{"if __rg_na != __rg_nb { false } else { let mut __rg_eq = true;"}},
 }
 rows=append(rows,typedIRBytesTrimSpaceDormantOldOwnerSources()...)
 for i:=range rows{rows[i].source+=`
func wrapper(a []byte)bool{return unused(a)}
func outer(a []byte)bool{return wrapper(a)}
`}
 return rows
}
func TestTypedIRStockBytesTrimSpaceDormantClosedOwnersInactive(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,true)
 rows:=typedIRBytesTrimSpaceDormantClosedOwnerSources()
 eq:=rows[0]
 for _,v:=range []struct{name,source string}{
  {"equal-async-edge",eq.source+`func delayed(a []byte){go outer(a)}`},
  {"equal-deferred-edge",eq.source+`func delayed(a []byte){defer outer(a)}`},
  {"equal-async-leaf",strings.Replace(eq.source,"v:=bytes.TrimSpace(a[:]);return len(v)>0","go bytes.TrimSpace(a[:]);return false",1)},
  {"equal-deferred-leaf",strings.Replace(eq.source,"v:=bytes.TrimSpace(a[:]);return len(v)>0","defer bytes.TrimSpace(a[:]);return false",1)},
 }{rows=append(rows,struct{name,source string;markers []string}{v.name,v.source,eq.markers})}
 for _,c:=range rows{t.Run(c.name,func(t *testing.T){for _,layout:=range []string{"default","readable"}{t.Run(layout,func(t *testing.T){
  p:=typedIRBytesTrimSpaceTestProgram(t,c.source,layout=="readable")
  q,s,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if e!=nil||q==nil||s==nil||s.bytesProvider==nil||s.bytesProvider.trimSpace!=nil{t.Fatal("closed unrooted lexical chain activated unary owner or lost actual old operation",e)}
  r:=s.bytesProvider;calls:=0
  for _,f:=range p.Functions{for _,bb:=range f.Blocks[1:]{for _,op:=range bb.Instrs{
   obj:=r.symbol(op.Symbol);if obj==nil||obj.Pkg()!=r.stock{continue}
   if c.name=="buffer"{
    if r.buffer==nil||r.searchSource!=nil||!r.buffer.method(obj){t.Fatal("different old Buffer owner",obj)}
    if _,e=r.buffer.checkedMethod(f,op);e!=nil{t.Fatal(e)}
   }else{
    if r.buffer!=nil||(c.name=="search")!=(r.searchSource!=nil){t.Fatal("different old binary/search receipt")}
    checked,e:=r.checkCall(f,op);if e!=nil||strings.HasPrefix(c.name,"equal")&&checked.name!="Equal"||c.name=="search"&&checked.name!="Index"&&checked.name!="IndexByte"{t.Fatal("different old binary/search site",e)}
   }
   calls++
  }}}
  if calls!=len(c.markers){t.Fatal("different exact old contact census",calls)}
  if e=emitTypedIR(p,q);e!=nil{t.Fatal("old operation source refused",e)}
  main:=string(p.Compiler.files["src/go/main.rs"])
  for _,marker:=range c.markers{if strings.Count(main,marker)!=1{t.Fatal("different old operation marker",marker)}}
  if strings.Contains(main,"__rg_input.view(Some(__rg_begin as i64)"){t.Fatal("unexpected dormant unary output")}
  t.Logf("ACTUAL_DORMANT_BYTES_CLOSED_OWNERS_INACTIVE case=%s layout=%s direct=%d trim=0 no_runtime",c.name,layout,calls)
 })}})}
}
func TestTypedIRStockBytesTrimSpaceDormantClosedOwnersNearRefusal(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,true)
 for _,c:=range typedIRBytesTrimSpaceDormantClosedOwnerSources(){t.Run(c.name,func(t *testing.T){
  cases:=[]struct{name,source string}{
   {"exported",c.source+`func Exported(a []byte)bool{return outer(a)}`},
   {"retained",c.source+`func holder(a []byte)bool{f:=outer;return f(a)}`},
   {"active",strings.Replace(c.source,"func main(){","func main(){println(outer([]byte(\" x \")));",1)},
   {"method",c.source+`type driver struct{};func(driver) call(a []byte)bool{return outer(a)}`},
   {"generic",c.source+`func generic[T any](a []byte)bool{return outer(a)}`},
   {"closure",c.source+`func nested(a []byte)bool{f:=func()bool{return outer(a)};return f()}`},
  }
  if c.name=="equal"{cases=append(cases,
   struct{name,source string}{"async-rooted",c.source+`func delayed(a []byte){go outer(a)};func Exported(a []byte){delayed(a)}`},
   struct{name,source string}{"deferred-retained",c.source+`func delayed(a []byte){defer outer(a)};func holder(a []byte){f:=delayed;f(a)}`})}
  for _,v:=range cases{t.Run(v.name,func(t *testing.T){for _,layout:=range []string{"default","readable"}{t.Run(layout,func(t *testing.T){
   p:=typedIRBytesTrimSpaceTestProgram(t,v.source,layout=="readable")
   q,s,e:=typedIRErrorsJoinPrepareOrdinary(p);if e==nil&&q!=nil&&s!=nil{e=emitTypedIR(p,q)}
   if e==nil||!strings.Contains(e.Error(),"bytes.TrimSpace"){t.Fatal("different actual non-exempt old-owner closure refusal",e)}
   if len(p.Compiler.files)!=0{t.Fatal("unexpected output on unproved old-owner closure")}
   t.Logf("ACTUAL_DORMANT_BYTES_CLOSED_OWNERS_NEAR_REFUSAL case=%s variant=%s layout=%s no_runtime",c.name,v.name,layout)
  })}})}
 })}
}
