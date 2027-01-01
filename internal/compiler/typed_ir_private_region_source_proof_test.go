package compiler

// Source/IR proof regression tests; no alternate admission or test-only lowering.
import (
 "go/ast"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

const typedIRByteRegionA = `package main
func FoldPair(dst, observe []byte, rounds int, carry uint64) uint64 {
 for i:=0;i<rounds;i++ {
  j:=i&7
  word:=uint32(i)*37+0x91
  dst[j+1]=byte(word)
  dst[j+3]=byte(word>>8)
  carry+=uint64(observe[j+2])<<8+uint64(observe[j])
 }
 return carry
}
func main(){a:=make([]byte,32);println(FoldPair(a[5:21:29],a[4:24:30],9,3))}`
const typedIRByteRegionB = `package main
func scatterBytes(p []byte,pos int,word uint32){
 _=p[pos+4]
 p[pos+2]=byte(word>>16)
 p[pos+4]=byte(word)
}
func sendBytes(p []byte,pos int,word uint32){scatterBytes(p,pos,word)}
func FoldWire(w,v []byte,n int,total uint64)uint64{
 for i:=0;i<n;i++{
  k:=i&3
  word:=uint32(i)*257+0x362be1
  sendBytes(w,k,word)
  total+=uint64(v[k+1])+uint64(v[k+3])<<8
 }
 return total
}
func main(){a:=make([]byte,32);println(FoldWire(a[2:16:26],a[3:20:29],5,3))}`

const typedIRByteRegionCrossMain = `package main
import "example.test/region-cross-proof/writer"
func FoldCross(w,v []byte,n int,total uint64)uint64{
 for i:=0;i<n;i++{
  k:=i&1
  word:=uint32(i)*73+0x1a9b
  writer.PutPair(w,k,word)
  total+=uint64(v[k+3])<<8+uint64(v[k+1])
 }
 return total
}
func main(){
 a:=[]byte{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31}
 println(FoldCross(a[5:15:18],a[4:20:23],3,3))
}`
const typedIRByteRegionCrossWriter = `package writer
func PutPair(dst []byte,pos int,value uint32){putPair(dst,pos,value)}
func putPair(dst []byte,pos int,value uint32){
 _=dst[pos+2]
 dst[pos]=byte(value>>8)
 dst[pos+2]=byte(value)
}
`
const typedIRByteRegionDynamic = `package main
func SweepCarry(dst,observe []byte,rounds int,carry uint64)uint64{
 for i:=0;i<rounds;i++{
  j:=i&3
  word:=uint32(i)*19+0x53
  dst[j+1]=byte(word)
  probe:=int(carry)
  carry+=uint64(observe[probe])
  dst[j+2]=byte(word>>8)
 }
 return carry
}
func main(){
 a:=[]byte{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15}
 println(SweepCarry(a[3:7:8],a[4:12:16],1,0))
}`

func typedIRByteRegionProgram(t *testing.T,source string,writer string)(*IRProgram,*typedIRInterfacePlanner){
 t.Helper();dir:=t.TempDir()
 files:=map[string]string{"go.mod":"module example.test/region-proof\n\ngo 1.26.0\n","main.go":source}
 if writer!=""{
  files["go.mod"]="module example.test/region-cross-proof\n\ngo 1.26.0\n"
  files["writer/pair.go"]=writer
 }
 for name,body:=range files{
  physical:=filepath.Join(dir,filepath.FromSlash(name))
  if err:=os.MkdirAll(filepath.Dir(physical),0700);err!=nil{t.Fatal(err)}
  if err:=os.WriteFile(physical,[]byte(body),0600);err!=nil{t.Fatal(err)}
 }
 p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatalf("actual ordinary source load: %v",err)}
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil||q==nil{t.Fatalf("actual ordinary graph prepare: %v",err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatalf("actual final verified graph: %v",err)}
 return p,q
}
func TestTypedIRPrivateRegionSourceProof(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 type effectShape struct{write bool;window int;lo,hi int64}
 for _,row:=range []struct{name,source,writer string;extent [2]int64;writes,reads,helperCalls int;order []effectShape;transition string}{
  {"direct",typedIRByteRegionA,"",[2]int64{11,10},2,2,0,[]effectShape{{true,0,1,8},{true,0,3,10},{false,1,2,9},{false,1,0,7}},"(sum+((u64(r2)<<c8:u64)+u64(r3):u64):u64)"},
  {"forwarded",typedIRByteRegionB,"",[2]int64{8,7},2,3,2,[]effectShape{{false,0,4,7},{true,0,2,5},{true,0,4,7},{false,1,1,4},{false,1,3,6}},"(sum+(u64(r3)+(u64(r4)<<c8:u64):u64):u64)"},
  {"qualified-local",typedIRByteRegionCrossMain,typedIRByteRegionCrossWriter,[2]int64{4,5},2,3,2,[]effectShape{{false,0,2,3},{true,0,0,1},{true,0,2,3},{false,1,3,4},{false,1,1,2}},"(sum+((u64(r3)<<c8:u64)+u64(r4):u64):u64)"},
 }{t.Run(row.name,func(t *testing.T){
  p,q:=typedIRByteRegionProgram(t,row.source,row.writer)
  var before map[string][]byte;if p.Compiler.files!=nil{before=make(map[string][]byte);for k,v:=range p.Compiler.files{if v==nil{before[k]=nil}else{before[k]=append(make([]byte,0,len(v)),v...)}}}
  var f *IRFunction
  // Candidate discovery is actual canonical signature, no source name.
  for _,fn:=range p.Functions{if fn!=nil&&len(fn.Params)==4&&len(fn.Results)==1&&
   typedIRByteRegionType(p.Symbols[fn.Params[0]].Object.Type())=="window"&&
   typedIRByteRegionType(p.Symbols[fn.Params[1]].Object.Type())=="window"&&
   typedIRByteRegionType(p.Symbols[fn.Params[2]].Object.Type())=="int"&&
   typedIRByteRegionType(p.Symbols[fn.Params[3]].Object.Type())=="u64"{
    if f!=nil{t.Fatal("multiple actual candidate shapes")};f=fn
   }}
  if f==nil{t.Fatal("missing actual candidate")}
  got,why:=typedIRByteRegionProofFor(p,q,f);if got==nil{t.Fatal("no checked region plan:",why)}
  writes,reads:=0,0;var order []effectShape
  for _,e:=range got.effects{if e.write{writes++}else{reads++};order=append(order,effectShape{e.write,e.window,e.index.lo,e.index.hi})}
  if !reflect.DeepEqual(order,row.order)||got.transition!=row.transition{t.Fatalf("different source-specific predicted assertion: %v %s",order,got.transition)}
  if got.extent!=row.extent||got.writer!=0||got.observer!=1||writes!=row.writes||reads!=row.reads||len(got.calls)!=row.helperCalls||got.rows==0||!got.noReduction||got.emissionAuthority{t.Fatalf("different conditional proof: %+v",got)}
  if !reflect.DeepEqual(before,p.Compiler.files){t.Fatal("private report changed normal output assets")}
  // Real registered action API is the only startup predicate; these
  // copied markers are negative controls, not real stock owner grants.
  originalStock:=*q.stock
  for _,activate:=range []func(*preparedTypedIRStock){
   func(s *preparedTypedIRStock){s.iterStartup=&typedIRIterStartup{}},
   func(s *preparedTypedIRStock){s.flagBool=&typedIRFlagBoolProvider{ready:true}},
   func(s *preparedTypedIRStock){s.syncStartup=&typedIRSyncStartup{}},
  }{
   activate(q.stock)
   actionCount:=len(q.stock.initializationActions())
   x,why:=typedIRByteRegionProofFor(p,q,f)
   *q.stock=originalStock
   if actionCount!=1||x!=nil||why!="no plan: nonordinary or active startup owner"{t.Fatal("active stock action admitted or scope control missed",why)}
  }
  // The same-program eligibility marker is required, not forbidden;
  // the actual completed graph separately records whether it reduced.
  g:=q.familyBindings.Graph
  foreign:=*p
  savedOwner:=g.constantEarlyReturnProgram
  g.constantEarlyReturnProgram=&foreign
  wrongOwner,_:=typedIRByteRegionProofFor(p,q,f)
  g.constantEarlyReturnProgram=savedOwner
  if wrongOwner!=nil{t.Fatal("foreign copied graph owner admitted")}
  g.expanded--
  incomplete,_:=typedIRByteRegionProofFor(p,q,f)
  g.expanded++
  if incomplete!=nil{t.Fatal("incomplete actual instance census admitted")}
  originalBindings:=q.familyBindings
  copiedBindings:=*originalBindings
  q.familyBindings=&copiedBindings
  foreignBinding,_:=typedIRByteRegionProofFor(p,q,f)
  q.familyBindings=originalBindings
  if foreignBinding!=nil{t.Fatal("foreign concrete binding acquired authority")}
  if row.writer!=""{
   // Actual two selected packages; qualified root call then original
   // same-writer private leaf. No source path or name in proof rules.
   if len(p.Packages)!=3||p.Function(got.calls[0]).Package==f.Package||p.Function(got.calls[0]).Package!=p.Function(got.calls[1]).Package{t.Fatal("different actual two-local-package helper chain")}
   info:=p.SourcePackage(f.Package).Info
   var selected *ast.SelectorExpr
   ast.Inspect(f.Body,func(n ast.Node)bool{if c,ok:=n.(*ast.CallExpr);ok{if z,ok:=ast.Unparen(c.Fun).(*ast.SelectorExpr);ok{if selected!=nil{t.Fatal("multiple actual qualified helper calls")};selected=z}};return true})
   if selected==nil{t.Fatal("missing actual qualified helper call")}
   base,ok:=ast.Unparen(selected.X).(*ast.Ident);if !ok{t.Fatal("missing checked package name")}
   pkgUse:=info.Uses[base];if _,ok:=pkgUse.(*types.PkgName);!ok{t.Fatal("missing actual checked import binding")}
   var selectedImport *ast.ImportSpec
   for _,spec:=range p.Files[f.File].AST.Imports{
    var binding types.Object;if spec.Name==nil{binding=info.Implicits[spec]}else{binding=info.Defs[spec.Name]}
    if binding==pkgUse{if selectedImport!=nil{t.Fatal("duplicate actual selected import binding")};selectedImport=spec}
   }
   if selectedImport==nil{t.Fatal("missing exact lexical selected import")}
   // Copied AST import mode markers, not valid rechecked sources.
   // Restore original before another proof/ordinary source emission.
   for _,name:=range []string{"_", "."}{
    savedName:=selectedImport.Name;selectedImport.Name=ast.NewIdent(name)
    wrong,why:=typedIRByteRegionProofFor(p,q,f);selectedImport.Name=savedName
    if wrong!=nil||why!="no plan: nonordinary or active startup owner"{t.Fatal("copied blank/dot import mode admitted",why)}
   }
   // Copied checker identities are explicit adverse controls (not a
   // valid re-typechecked source); exact original map restored.
   info.Uses[base]=p.Symbols[f.Params[0]].Object
   wrongPkg,_:=typedIRByteRegionProofFor(p,q,f);info.Uses[base]=pkgUse
   if wrongPkg!=nil{t.Fatal("nonpackage selector base admitted")}
   originalSel:=info.Uses[selected.Sel]
   info.Uses[selected.Sel]=p.Symbols[got.calls[1]].Object
   wrongSel,_:=typedIRByteRegionProofFor(p,q,f);info.Uses[selected.Sel]=originalSel
   if wrongSel!=nil{t.Fatal("different same-signature canonical selector target admitted")}
  }
  // An actual caller uses different same-typed sampled slice arguments.
  // Changing their copied operand ordinals must not retain the exact
  // source/physical ingress proof even though checked types still fit.
  caller:=p.Function(p.Entry);didIngress:=false
  if caller==nil{t.Fatal("missing actual command caller")}
  for i,b:=range caller.Blocks{for j,r:=range b.Instrs{if r.Op==IRCall&&r.Symbol==f.Symbol&&r.Instance==f.Instance{
   if len(r.Inputs)!=4||r.Inputs[0]==r.Inputs[1]||caller.Values[r.Inputs[0]].Type!=caller.Values[r.Inputs[1]].Type{if row.writer!=""{t.Fatal("different actual qualified ingress samples")};continue}
   old:=r.Inputs;swapped:=append([]IRValueID(nil),old...);swapped[0],swapped[1]=swapped[1],swapped[0]
   caller.Blocks[i].Instrs[j].Inputs=swapped
   wrong,_:=typedIRByteRegionProofFor(p,q,f);caller.Blocks[i].Instrs[j].Inputs=old
   if wrong!=nil{t.Fatal("wrong actual direct ingress operand ordinal admitted")};didIngress=true
  }}}
  if !didIngress{t.Fatal("missing actual ingress order control")}
  // Same physical original graph with one copied place changed to
  // another checked same-type formal. Restore before any further use.
  didPlace:=false
  for i,pl:=range f.Places{if pl.Kind==IRPlaceSymbol&&pl.Symbol==f.Params[0]{
   didPlace=true
   orig:=f.Places[i];f.Places[i].Symbol=f.Params[1]
   wrong,_:=typedIRByteRegionProofFor(p,q,f);f.Places[i]=orig
   if wrong!=nil{t.Fatal("wrong same-type source formal admitted")};break
  }}
  if !didPlace{t.Fatal("missing actual place control")}
  // Swap two actual distinct same-typed operands on a live binary
  // row. No semantic commutativity guess may bypass source order.
  didOrdinal:=false
  for i,b:=range f.Blocks{if !didOrdinal{for j,r:=range b.Instrs{if r.Op==IRBinary&&r.Token==token.ADD&&len(r.Inputs)==2&&r.Inputs[0]!=r.Inputs[1]&&
    f.Values[r.Inputs[0]].Type==f.Values[r.Inputs[1]].Type{
    old:=r.Inputs;f.Blocks[i].Instrs[j].Inputs=[]IRValueID{old[1],old[0]}
    wrong,_:=typedIRByteRegionProofFor(p,q,f);f.Blocks[i].Instrs[j].Inputs=old
    if wrong!=nil{t.Fatal("wrong same-typed physical operand ordinal admitted")};didOrdinal=true;break
  }}}}
  if !didOrdinal{t.Fatal("missing actual operand ordinal control")}
  // Reverse the two actual branch targets; do not fabricate a new IR.
  didBranch:=false
  for i,b:=range f.Blocks{if b.Term.Kind==IRBranch{
   didBranch=true
   orig:=append([]IRBlockID(nil),b.Term.Targets...)
   f.Blocks[i].Term.Targets[0],f.Blocks[i].Term.Targets[1]=orig[1],orig[0]
   wrong,_:=typedIRByteRegionProofFor(p,q,f);copy(f.Blocks[i].Term.Targets,orig)
   if wrong!=nil{t.Fatal("wrong physical branch polarity admitted")};break
  }}
  if !didBranch{t.Fatal("missing actual branch control")}
  if row.helperCalls!=0{
   didCall:=false
   for i,b:=range f.Blocks{for j,r:=range b.Instrs{if r.Op==IRCall{
    orig:=f.Blocks[i].Instrs[j];f.Blocks[i].Instrs[j].Instance=p.Function(got.calls[1]).Instance
    wrong,_:=typedIRByteRegionProofFor(p,q,f);f.Blocks[i].Instrs[j]=orig
    if wrong!=nil{t.Fatal("wrong actual helper instance admitted")};didCall=true
   }}}
   if !didCall{t.Fatal("missing actual call control")}
  }else{
   didOrder:=false
   for i,b:=range f.Blocks{
    var stores []int
    for j,r:=range b.Instrs{if r.Op==IRStore&&f.Places[r.Places[0]].Kind==IRPlaceIndex{stores=append(stores,j)}}
    if len(stores)==2{
     orig:=f.Blocks[i].Instrs;copyRows:=append([]IRInstr(nil),orig...)
     first,last:=stores[0],stores[1];saved:=copyRows[first];copy(copyRows[first:last],copyRows[first+1:last+1]);copyRows[last]=saved
     f.Blocks[i].Instrs=copyRows;wrong,_:=typedIRByteRegionProofFor(p,q,f);f.Blocks[i].Instrs=orig
     if wrong!=nil{t.Fatal("reordered actual byte store admitted")};didOrder=true
    }
   }
   if !didOrder{t.Fatal("missing actual store-order control")}
  }
  again,why:=typedIRByteRegionProofFor(p,q,f);if !reflect.DeepEqual(got,again){t.Fatalf("restored actual proof changed: %v",why)}
  if !reflect.DeepEqual(before,p.Compiler.files){t.Fatal("private proof or refusal changed ordinary output")}
  if err:=emitTypedIR(p,q);err!=nil||len(p.Compiler.files["src/go/main.rs"])==0{t.Fatal("ordinary source emission after private proof",err)}
  t.Logf("actual checked source/IR only: rows=%d extents=%v effects=%v calls=%v no_reduction=%v emission_authority=%v",got.rows,got.extent,got.effects,got.calls,got.noReduction,got.emissionAuthority)
 })}
}

// Read-only actual source/physical witness for the dynamic feedback
// refusal: the ordinary graph really samples the live accumulator,
// converts to signed int, stores the probe, and reads its observer in
// between two writer stores. No fabricated invalid index or native run.
func typedIRByteRegionDynamicIndexWitness(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction)bool{
 if !typedIRByteRegionScope(p,q)||f==nil||len(f.Params)!=4||f.Body==nil{return false}
 src:=p.SourcePackage(f.Package);if src==nil||src.Info==nil{return false}
 carry:=p.Symbols[f.Params[3]].Object
 type site struct{row int;instr IRInstr}
 witnesses:=0
 for _,b:=range f.Blocks{
  producers:=map[IRValueID]site{}
  for i,r:=range b.Instrs{for _,id:=range r.Results{if id==0||int(id)>=len(f.Values){return false};if _,ok:=producers[id];ok{return false};producers[id]=site{i,r}}}
  getPlace:=func(id IRPlaceID)(IRPlace,bool){
   if id==0||int(id)>=len(f.Places){return IRPlace{},false}
   pl:=f.Places[id];return pl,pl.ID==id&&pl.Parent==0&&len(pl.Field)==0
  }
  loadSlot:=func(id IRValueID,sym IRSymbolID,before int)bool{
   pr,ok:=producers[id];if !ok||pr.row>=before||pr.instr.Op!=IRLoad||len(pr.instr.Places)!=1{return false}
   pl,ok:=getPlace(pr.instr.Places[0]);return ok&&pl.Kind==IRPlaceSymbol&&pl.Symbol==sym&&pl.Base==0&&pl.Index==0
  }
  for i,r:=range b.Instrs{
   if r.Op!=IRConvert||len(r.Inputs)!=1||len(r.Results)!=1||r.Type==0||int(r.Type)>=len(p.Types)||!types.Identical(p.Types[r.Type].Go,types.Typ[types.Int]){continue}
   in:=r.Inputs[0]
   if in==0||int(in)>=len(f.Values)||f.Values[in].Type!=p.Symbols[f.Params[3]].Type||!loadSlot(in,f.Params[3],i){continue}
   sourceMatches:=0
   ast.Inspect(f.Body,func(n ast.Node)bool{
    if c,ok:=n.(*ast.CallExpr);ok&&p.Span(f.File,c)==r.Span&&len(c.Args)==1&&src.Info.Types[c.Fun].IsType()&&types.Identical(src.Info.TypeOf(c),types.Typ[types.Int]){
     if id,ok:=ast.Unparen(c.Args[0]).(*ast.Ident);ok&&src.Info.Uses[id]==carry{sourceMatches++}
    }
    return true
   })
   if sourceMatches!=1{return false}
   var probe IRSymbolID;probeStore:=-1
   for j,st:=range b.Instrs{if j>i&&st.Op==IRStore&&len(st.Inputs)==1&&st.Inputs[0]==r.Results[0]&&len(st.Places)==1{
    pl,ok:=getPlace(st.Places[0]);if !ok||pl.Kind!=IRPlaceSymbol||probe!=0||pl.Symbol==0{return false}
    probe=pl.Symbol;probeStore=j
   }}
   if probe==0||int(probe)>=len(p.Symbols)||probeStore<0{return false}
   object:=p.Symbols[probe].Object
   if object==nil||q.familyBindings.locals[f.Instance][object]!=probe||!types.Identical(object.Type(),types.Typ[types.Int]){return false}
   local:=false;for _,id:=range f.Locals{if id==probe{local=true}}
   if !local{return false}
   var writerRows,observerRows []int
   for j,op:=range b.Instrs{
    if (op.Op!=IRStore&&op.Op!=IRLoad)||len(op.Places)!=1{continue}
    pl,ok:=getPlace(op.Places[0]);if !ok||pl.Kind!=IRPlaceIndex{continue}
    if op.Op==IRStore&&loadSlot(pl.Base,f.Params[0],j){writerRows=append(writerRows,j)}
    if op.Op==IRLoad&&loadSlot(pl.Base,f.Params[1],j)&&loadSlot(pl.Index,probe,j){
     if indexProducer:=producers[pl.Index];indexProducer.row<=probeStore{return false}
     observerRows=append(observerRows,j)
    }
   }
   if len(writerRows)!=2||len(observerRows)!=1||!(writerRows[0]<i&&i<probeStore&&probeStore<observerRows[0]&&observerRows[0]<writerRows[1]){return false}
   witnesses++
  }
 }
 return witnesses==1
}

func TestTypedIRPrivateRegionNoReductionPreservesOrdinary(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 // Valid ordinary source with a genuine inner branch. This is not a
 // supported region; normal source rendering must remain available.
 innerBranch:=`package main
func candidate(a,b []byte,n int,s uint64)uint64{
 for i:=0;i<n;i++{if i&1==0{a[i&1]=byte(i)};s+=uint64(b[i&1])}
 return s
}
func main(){a:=[]byte{1,2};println(candidate(a,a,2,3))}`
 // A genuine, separately demanded checked early-return reduction
 // must forbid this first optional region plan, not ordinary output.
 const anchor="func main(){"
 if strings.Count(typedIRByteRegionA,anchor)!=1{t.Fatal("different authored fixture anchor")}
 withReduction:=strings.Replace(typedIRByteRegionA,anchor,"func dormant(){if true{return};println(77)}\nfunc main(){dormant();",1)
 // Actual selected local initialization remains ordinary, but the
 // first cross-package region profile explicitly excludes it.
 withInit:=typedIRByteRegionCrossWriter+"\nvar marker=7\nfunc init(){marker++;println(marker)}\n"
 for _,tc:=range []struct{name,source,writer string;reduced int;hasInit bool;why string}{
  {"inner-branch",innerBranch,"",0,false,""},
  {"actual-reduced-sibling",withReduction,"",1,false,""},
  {"dynamic-carry-index",typedIRByteRegionDynamic,"",0,false,"unsupported scalar conversion"},
  {"actual-local-init",typedIRByteRegionCrossMain,withInit,0,true,"no plan: nonordinary or active startup owner"},
 }{t.Run(tc.name,func(t *testing.T){
  p,q:=typedIRByteRegionProgram(t,tc.source,tc.writer)
  g:=q.familyBindings.Graph
  if g.constantEarlyReturnProgram!=p||!g.constantEarlyReturnOrdinaryGraph()||g.expanded!=len(g.instances){t.Fatal("missing actual ordinary graph eligibility")}
  reductions:=0
  for i,inst:=range g.instances{
   if inst==nil||inst.ID!=IRInstanceID(i+1){t.Fatal("missing actual concrete instance")}
   if inst.constantEarlyReturn!=nil{
    reductions++
    if inst.Origin==nil||inst.Origin.Name()!="dormant"{t.Fatal("different actual reduced sibling")}
   }
  }
  if reductions!=tc.reduced{t.Fatal("different actual reduced-instance census",reductions)}
  initializers:=0
  for _,pkg:=range p.Packages[1:]{if len(pkg.InitOrder)!=0||len(pkg.InitFuncs)!=0||pkg.InitFunction!=0{
   if len(pkg.InitOrder)!=1||len(pkg.InitFuncs)!=1||pkg.InitFunction==0||len(pkg.Source.Info.InitOrder)!=1{t.Fatal("different selected actual initializer roster")}
   initializers++
  }}
  if (initializers==1)!=tc.hasInit||initializers>1{t.Fatal("different actual local package startup",initializers)}
  var f *IRFunction
  for _,fn:=range p.Functions{if fn!=nil&&len(fn.Params)==4&&len(fn.Results)==1{f=fn}}
  if f==nil{t.Fatal("missing actual unsupported candidate")}
  if tc.name=="dynamic-carry-index"&&!typedIRByteRegionDynamicIndexWitness(p,q,f){t.Fatal("missing genuine checked live carry conversion and ordered physical fault frontier")}
  got,why:=typedIRByteRegionProofFor(p,q,f)
  if got!=nil||(tc.why!=""&&why!=tc.why){t.Fatal("unsupported ordinary graph acquired unproved region or wrong refusal",why)}
  if err:=verifyTypedIR(p);err!=nil{t.Fatal("ordinary graph vetoed",err)}
  if err:=emitTypedIR(p,q);err!=nil||len(p.Compiler.files["src/go/main.rs"])==0{t.Fatal("ordinary source emission vetoed",err)}
 })}
}
