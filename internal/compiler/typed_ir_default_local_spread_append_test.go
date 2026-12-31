package compiler

import (
 "crypto/sha256"
 "fmt"
 "go/ast"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

const typedIRDefaultLocalSpreadNeutral = `package main

func collect[T ~int | ~byte](a, b, c []T, replacement T) {
	var dst []T
	dst = append(dst, a...)
	firstCap := cap(dst)
	initial := dst
	dst = append(dst, b...)
	secondCap := cap(dst)
	shared := &initial[0] == &dst[0]
	if shared {
		initial[0] = replacement
	}
	old := dst
	dst = append(dst, c...)
	growth := &old[0] != &dst[0]
	dst[0] = replacement
	println(len(initial), firstCap, len(old), secondCap, len(dst), cap(dst))
	println(shared, growth, initial[0], old[0], dst[0], dst[len(dst)-1])
}

func main() {
	collect([]int{1}, []int{2}, []int{3, 4, 5, 6, 7, 8, 9, 10}, 99)
	collect([]byte{11}, []byte{12}, []byte{13, 14, 15, 16, 17, 18, 19, 20}, byte(77))
}
`

const typedIRDefaultLocalSpreadViewNeutral = `package main

func exercise(a, b []byte) {
	var out []byte
	out = append(out, a[1:3]...)
	first := out
	out = append(out, out[:2]...)
	out[2] = 9
	same := &first[0] == &out[0]
	first[1] = 8
	before := out
	out = append(out, b[1:]...)
	detach := &before[0] != &out[0]
	out[0] = 7
	out = append(out, out[:0]...)
	println(len(first), cap(first), len(before), cap(before), len(out), cap(out))
	println(same, detach, first[0], first[1], before[2], out[0], out[1], out[2], out[len(out)-1])
}

func main() {
	exercise([]byte{1, 2, 3, 4}, []byte{10, 11, 12, 13, 14, 15, 16, 17, 18})
}
`

func typedIRDefaultLocalSpreadActual(t *testing.T,source string)(*IRProgram,*typedIRInterfacePlanner){
 t.Helper()
 p:=diagnosticCheckedCommand(t,source)
 // In-memory source/IR proof is not SDK authentication. This deliberately
 // incomplete target profile must never authorize actual capacity classes.
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:runtime.Version(),GoOS:runtime.GOOS,GoArch:runtime.GOARCH}
 b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
 inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
 roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected actual root request",roots,err)}
 q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
 if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
 roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected actual dynamic roots",roots,err)}
 if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
 if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
 if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 return p,q
}

func typedIRDefaultLocalSpreadEmitters(p *IRProgram,q *typedIRInterfacePlanner)[]irRustEmitter{
 var out []irRustEmitter
 memo:=&typedIRDefaultGlobalAppendTransaction{program:p}
 for _,f:=range p.Functions{
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op==IRAppend&&i.Spread{out=append(out,irRustEmitter{p:p,fn:f,block:block.ID,instructionIndex:j,interfaces:q,defaultGlobalAppend:memo})}
  }}
 }
 return out
}

func TestTypedIRDefaultLocalSpreadActualSourceProof(t *testing.T){
 for _,tc:=range []struct{name,source string;count int}{
  {"two-instances",typedIRDefaultLocalSpreadNeutral,6},
  {"renamed-two-instances",strings.ReplaceAll(strings.ReplaceAll(typedIRDefaultLocalSpreadNeutral,"collect","gather"),"dst","out"),6},
  {"nil-empty",`package main
func main(){var out []int; var empty []int; out=append(out,empty...);println(out==nil,len(out),cap(out))}
`,1},
  {"self-overlap",`package main
func main(){var out []int; tail:=[]int{5,6};out=append(out,tail...);out=append(out,out...);println(len(out),cap(out),out[3])}
`,2},
  {"computed-view",typedIRDefaultLocalSpreadViewNeutral,4},
  {"renamed-computed-view",strings.ReplaceAll(strings.ReplaceAll(typedIRDefaultLocalSpreadViewNeutral,"exercise","collect"),"out","dst"),4},
  {"mixed-direct-full-view",`package main
func main(){var d []int;a:=[]int{1,2};d=append(d,a[:]...);d=append(d,a...);println(len(d),cap(d))}
`,2},
 }{t.Run(tc.name,func(t *testing.T){
  p,q:=typedIRDefaultLocalSpreadActual(t,tc.source);sites:=typedIRDefaultLocalSpreadEmitters(p,q)
  if len(sites)!=tc.count{t.Fatal("different actual spread site roster",len(sites))}
  for _,e:=range sites{
   i:=e.fn.Blocks[e.block].Instrs[e.instructionIndex]
   if !e.defaultLocalSpreadAppendSite(i){t.Fatal("actual ordinary spread source proof refused",e.fn.Symbol,e.block,e.instructionIndex)}
   if e.defaultLocalSpreadAppendClasses(i)!=""{t.Fatal("in-memory unbound profile supplied capacity classes")}
   if e.defaultGlobalSelfAppendSite(i){t.Fatal("old fixed-arity global proof accepted local spread")}
  }
 })}
}

func TestTypedIRDefaultLocalSpreadSourceRefusals(t *testing.T){
 for _,tc:=range []struct{name,source string}{
  {"fixed-mixed",`package main
func main(){var d []int;a:=[]int{1};d=append(d,a...);d=append(d,2);println(len(d))}
`},
  {"header-rebind",`package main
func main(){var d []int;a:=[]int{1};d=append(d,a...);d=a;println(len(d))}
`},
  {"nonzero-origin",`package main
func main(){d:=make([]int,0,2);a:=[]int{1};d=append(d,a...);println(len(d))}
`},
  {"different-destination",`package main
func main(){var d,e []int;a:=[]int{1};e=append(d,a...);println(len(e))}
`},
  {"header-address",`package main
func main(){var d []int;a:=[]int{1};d=append(d,a...);p:=&d;println(len(*p))}
`},
  {"header-forward",`package main
func size(a []int)int{return len(a)}
func main(){var d []int;a:=[]int{1};d=append(d,a...);println(size(d))}
`},
  {"computed-call",`package main
func sample(a []int) []int{return a}
func main(){var d []int;a:=[]int{1,2};d=append(d,sample(a)...);println(len(d))}
`},
  {"computed-view-base",`package main
func sample(a []int) []int{return a}
func main(){var d []int;a:=[]int{1,2};d=append(d,sample(a)[:1]...);println(len(d))}
`},
  {"computed-view-bound",`package main
func bound()int{return 1}
func main(){var d []int;a:=[]int{1,2};d=append(d,a[:bound()]...);println(len(d))}
`},
  {"dynamic-view-bound",`package main
func main(){var d []int;a:=[]int{1,2};n:=1;d=append(d,a[:n]...);println(len(d))}
`},
  {"three-index-view",`package main
func main(){var d []int;a:=[]int{1,2};d=append(d,a[:1:2]...);println(len(d))}
`},
  {"reference-element",`package main
func main(){var d []*int;n:=1;a:=[]*int{&n};d=append(d,a...);println(len(d))}
`},
 }{t.Run(tc.name,func(t *testing.T){
  p,q:=typedIRDefaultLocalSpreadActual(t,tc.source);sites:=typedIRDefaultLocalSpreadEmitters(p,q)
  if len(sites)!=1{t.Fatal("different actual negative spread count",len(sites))}
  e:=sites[0];i:=e.fn.Blocks[e.block].Instrs[e.instructionIndex]
  if e.defaultLocalSpreadAppendSite(i){t.Fatal("unproved source family acquired ordinary heap capacity")}
 })}
}

func TestTypedIRDefaultLocalSpreadCopiedControls(t *testing.T){
 p,q:=typedIRDefaultLocalSpreadActual(t,typedIRDefaultLocalSpreadNeutral)
 sites:=typedIRDefaultLocalSpreadEmitters(p,q)
 if len(sites)!=6{t.Fatal("different actual spread roster")}
 e:=sites[0];f:=e.fn;at:=e.instructionIndex;block:=e.block
 i:=f.Blocks[block].Instrs[at]
 if !e.defaultLocalSpreadAppendSite(i){t.Fatal("initial actual source receipt absent")}
 // The original zero declaration allocates an unused identifier Place
 // immediately before the actual ValueSpec zero-store Place.
 baseLoad:=f.Blocks[block].Instrs[at-2]
 if baseLoad.Op!=IRLoad||len(baseLoad.Places)!=1{t.Fatal("different original owner sample")}
 ownerSlot:=f.Places[baseLoad.Places[0]].Symbol
 var zeroStore *IRInstr
 var zeroPid IRPlaceID
 for bi:=range f.Blocks{for j:=range f.Blocks[bi].Instrs{
  op:=&f.Blocks[bi].Instrs[j]
  if op.Op!=IRStore||len(op.Places)!=1||len(op.Inputs)!=1||f.Places[op.Places[0]].Symbol!=ownerSlot{continue}
  producer,ok:=typedIRNoGrowthProducer(f,op.Inputs[0]);if !ok||producer.op.Op!=IRZero{continue}
  if zeroStore!=nil{t.Fatal("multiple actual owner zero stores")}
  zeroStore,zeroPid=op,op.Places[0]
 }}
 if zeroStore==nil||zeroPid<=1{t.Fatal("missing actual reserved identifier Place")}
 reserved:=zeroPid-1
 savedReserved:=f.Places[reserved]
 if savedReserved.Symbol!=ownerSlot||savedReserved.Span==f.Places[zeroPid].Span{t.Fatal("different exact reserved identifier/source Place")}
 f.Places[reserved].Span=f.Places[zeroPid].Span
 if err:=verifyTypedIR(p);err!=nil{f.Places[reserved]=savedReserved;t.Fatal("copied reserved span not ordinary valid",err)}
 if e.defaultLocalSpreadAppendSite(i){f.Places[reserved]=savedReserved;t.Fatal("wrong reserved source span admitted")}
 f.Places[reserved]=savedReserved
 originalPlaces:=f.Places
 f.Places=append(append([]IRPlace(nil),f.Places...),savedReserved)
 f.Places[len(f.Places)-1].ID=IRPlaceID(len(f.Places)-1)
 if err:=verifyTypedIR(p);err!=nil{f.Places=originalPlaces;t.Fatal("copied additional unused Place not ordinary valid",err)}
 if e.defaultLocalSpreadAppendSite(i){f.Places=originalPlaces;t.Fatal("unproved extra unused Place admitted")}
 f.Places=originalPlaces
 storePlaces:=zeroStore.Places
 zeroStore.Places=[]IRPlaceID{reserved}
 if err:=verifyTypedIR(p);err!=nil{zeroStore.Places=storePlaces;t.Fatal("copied same-slot reserved store not ordinary valid",err)}
 if e.defaultLocalSpreadAppendSite(i){zeroStore.Places=storePlaces;t.Fatal("used reserved identifier Place admitted")}
 zeroStore.Places=storePlaces
 // A deliberately malformed parent alias must fail the receipt too;
 // no claim this copied parent row is ordinary-verifier valid.
 var unrelated IRPlaceID
 for _,pl:=range f.Places[1:]{
  if pl.Symbol!=0&&pl.Symbol!=ownerSlot&&p.Symbols[pl.Symbol].Object!=nil&&p.Symbols[pl.Symbol].Object.Name()=="initial"{unrelated=pl.ID;break}
 }
 if unrelated==0{t.Fatal("missing actual unrelated alias Place")}
 parentPlace:=f.Places[unrelated]
 f.Places[unrelated].Parent=reserved
 if e.defaultLocalSpreadAppendSite(i){f.Places[unrelated]=parentPlace;t.Fatal("reserved parent reference admitted")}
 f.Places[unrelated]=parentPlace
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("restored declaration geometry",err)}
 if !e.defaultLocalSpreadAppendSite(i){t.Fatal("restored reserved Place source receipt absent")}
 tail:=f.Blocks[block].Instrs[at-1]
 if tail.Op!=IRLoad||len(tail.Places)!=1||len(f.Params)<3{t.Fatal("different actual tail sample")}
 pid:=tail.Places[0];original:=f.Places[pid]
 other:=f.Params[1]
 if other==original.Symbol||p.Symbols[other].Type!=original.Type{t.Fatal("different adjacent actual same-typed argument")}
 f.Places[pid].Symbol=other
 if err:=verifyTypedIR(p);err!=nil{f.Places[pid]=original;t.Fatal("copied retarget not ordinary valid",err)}
 if e.defaultLocalSpreadAppendSite(i){f.Places[pid]=original;t.Fatal("same-typed tail retarget gained source proof")}
 f.Places[pid]=original
 if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 if !e.defaultLocalSpreadAppendSite(i){t.Fatal("restored tail source proof absent")}
 src:=p.SourcePackage(f.Package);var base *ast.Ident
 ast.Inspect(f.Body,func(n ast.Node)bool{
  c,ok:=n.(*ast.CallExpr);if ok&&p.SpanNode(c)==i.Span{base,_=c.Args[0].(*ast.Ident)};return true
 })
 if base==nil||src.Info.Uses[base]==nil{t.Fatal("missing actual source base")}
 binding:=src.Info.Uses[base];delete(src.Info.Uses,base)
 if e.defaultLocalSpreadAppendSite(i){src.Info.Uses[base]=binding;t.Fatal("omitted checker source occurrence accepted")}
 src.Info.Uses[base]=binding
 if !e.defaultLocalSpreadAppendSite(i){t.Fatal("restored source occurrence proof absent")}
 copyFlag:=i;copyFlag.Ellipsis=true
 if e.defaultLocalSpreadAppendSite(copyFlag){t.Fatal("detached altered spread metadata accepted")}
 pgo:=filepath.Join(filepath.Dir(p.Files[f.File].Physical),"default.pgo")
 if err:=os.WriteFile(pgo,[]byte("not an authenticated profile"),0600);err!=nil{t.Fatal(err)}
 if e.defaultLocalSpreadAppendSite(i){t.Fatal("automatic PGO accepted")}
 if err:=os.Remove(pgo);err!=nil{t.Fatal(err)}
 if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 if !e.defaultLocalSpreadAppendSite(i){t.Fatal("restored ordinary source receipt absent")}
}

func TestTypedIRDefaultLocalSpreadProductionParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const expected="1 1 2 2 10 10\nfalse true 1 1 99 10\n1 8 2 8 10 16\ntrue true 77 77 77 20\n"
 const module="example.test/default-spread-growth"
 load:=func(t *testing.T)string{
  t.Helper()
  if len(typedIRDefaultLocalSpreadNeutral)!=674||fmt.Sprintf("%x",sha256.Sum256([]byte(typedIRDefaultLocalSpreadNeutral)))!="ed10cbee8ab4c2f0d0a6db5bbb228100b35f5d299a5aad7897a8558edaa0c10f"||
   len(expected)!=71||fmt.Sprintf("%x",sha256.Sum256([]byte(expected)))!="327c6d80e4dfdb4bcef55b2b08dc1bad551e9f5cde549fecc8b06918f96af9a6"{t.Fatal("different exact measured source/native capacity oracle")}
  return typedIRDefaultLocalSpreadNeutral
 }
 for _,tc:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
  t.Run(tc.name,func(t *testing.T){
   stderr:=expected
   typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,module,"",load,4,"",&stderr,true,nil,"",tc.readable)
  })
 }
}

func TestTypedIRDefaultLocalSpreadViewCopiedControls(t *testing.T){
 p,q:=typedIRDefaultLocalSpreadActual(t,typedIRDefaultLocalSpreadViewNeutral)
 sites:=typedIRDefaultLocalSpreadEmitters(p,q)
 if len(sites)!=4{t.Fatal("different actual view roster")}
 e:=sites[0];f:=e.fn;at:=e.instructionIndex;block:=e.block
 i:=f.Blocks[block].Instrs[at]
 if !e.defaultLocalSpreadAppendSite(i){t.Fatal("initial actual computed view receipt absent")}
 view:=&f.Blocks[block].Instrs[at-1]
 if view.Op!=IRSliceView||view.BoundMask!=3||len(view.Inputs)!=3||len(f.Params)!=2{t.Fatal("different actual initial view geometry")}
 base:=&f.Blocks[block].Instrs[at-4]
 if base.Op!=IRLoad||len(base.Places)!=1||len(base.Results)!=1||base.Results[0]!=view.Inputs[0]{t.Fatal("different actual view base")}
 pid:=base.Places[0];savedPlace:=f.Places[pid]
 if savedPlace.Symbol!=f.Params[0]||p.Symbols[f.Params[1]].Type!=savedPlace.Type{t.Fatal("different same-typed view counterpart")}
 f.Places[pid].Symbol=f.Params[1]
 if err:=verifyTypedIR(p);err!=nil{f.Places[pid]=savedPlace;t.Fatal("copied view base retarget not ordinary valid",err)}
 if e.defaultLocalSpreadAppendSite(i){f.Places[pid]=savedPlace;t.Fatal("same-typed view base retarget accepted")}
 f.Places[pid]=savedPlace
 savedInputs:=view.Inputs
 view.Inputs=[]IRValueID{savedInputs[0],savedInputs[2],savedInputs[1]}
 if err:=verifyTypedIR(p);err!=nil{view.Inputs=savedInputs;t.Fatal("copied view bounds swap not ordinary valid",err)}
 if e.defaultLocalSpreadAppendSite(i){view.Inputs=savedInputs;t.Fatal("reordered view bounds accepted")}
 view.Inputs=savedInputs
 // Deliberately malformed bound-mask metadata must refuse; no claim
 // that this adversarial copied view is ordinary-verifier valid.
 savedMask:=view.BoundMask
 view.BoundMask=5
 if e.defaultLocalSpreadAppendSite(i){view.BoundMask=savedMask;t.Fatal("copied non-source view mask accepted")}
 view.BoundMask=savedMask
 low,high:=&f.Blocks[block].Instrs[at-3],&f.Blocks[block].Instrs[at-2]
 if low.Op!=IRConst||high.Op!=IRConst||low.Results[0]!=view.Inputs[1]||high.Results[0]!=view.Inputs[2]{t.Fatal("different actual bound producers")}
 savedConstant:=low.Constant
 low.Constant=high.Constant
 if err:=verifyTypedIR(p);err!=nil{low.Constant=savedConstant;t.Fatal("copied view constant not ordinary valid",err)}
 if e.defaultLocalSpreadAppendSite(i){low.Constant=savedConstant;t.Fatal("copied view constant accepted")}
 low.Constant=savedConstant
 src:=p.SourcePackage(f.Package);var sourceBase *ast.Ident
 ast.Inspect(f.Body,func(n ast.Node)bool{
  c,ok:=n.(*ast.CallExpr);if ok&&p.SpanNode(c)==i.Span{
   if v,ok:=c.Args[1].(*ast.SliceExpr);ok{sourceBase,_=v.X.(*ast.Ident)}
  };return true
 })
 if sourceBase==nil||src.Info.Uses[sourceBase]==nil{t.Fatal("missing actual view source base")}
 binding:=src.Info.Uses[sourceBase];delete(src.Info.Uses,sourceBase)
 if e.defaultLocalSpreadAppendSite(i){src.Info.Uses[sourceBase]=binding;t.Fatal("omitted view source base binding accepted")}
 src.Info.Uses[sourceBase]=binding
 if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 for _,site:=range sites{
  op:=site.fn.Blocks[site.block].Instrs[site.instructionIndex]
  if !site.defaultLocalSpreadAppendSite(op){t.Fatal("restored actual view family receipt absent")}
 }
}

func TestTypedIRDefaultLocalSpreadViewProductionParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const expected="2 8 4 8 12 16\ntrue true 2 8 9 7 8 9 18\n"
 const module="example.test/computed-spread-tail"
 load:=func(t *testing.T)string{
  t.Helper()
  if len(typedIRDefaultLocalSpreadViewNeutral)!=577||fmt.Sprintf("%x",sha256.Sum256([]byte(typedIRDefaultLocalSpreadViewNeutral)))!="e7e281232d5fbebb44fce10ed97d4745eec062853896e440ce98e64d7f803d98"||
   len(expected)!=39||fmt.Sprintf("%x",sha256.Sum256([]byte(expected)))!="2c3ad19a0d06f69ad877fe6d0903536ee5919069b25071b565a5dce448fc49be"{t.Fatal("different exact measured source/native view capacity oracle")}
  return typedIRDefaultLocalSpreadViewNeutral
 }
 for _,tc:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
  t.Run(tc.name,func(t *testing.T){
   stderr:=expected
   typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,module,"",load,2,"",&stderr,true,nil,"",tc.readable)
  })
 }
}

const typedIRDefaultLocalSpreadOverlapNeutral = `package main

func main() {
	var d []byte
	var nilTail []byte
	d = append(d, nilTail...)
	println(d == nil, len(d), cap(d))
	empty := []byte{}
	d = append(d, empty...)
	println(d == nil, len(d), cap(d))

	var dst []byte
	initial := []byte{1, 2}
	dst = append(dst, initial...)
	alias := dst[:cap(dst)]
	alias[2] = 3
	alias[3] = 4
	alias[4] = 5
	alias[5] = 6
	alias[6] = 7
	alias[7] = 8
	tail := alias[:4]
	dst = append(dst, tail...)
	println(len(dst), cap(dst), &dst[0] == &alias[0], dst[0], dst[1], dst[2], dst[3], dst[4], dst[5], alias[6], alias[7])
	dst[0] = 9
	alias[5] = 10
	tail[3] = 11
	println(dst[0], dst[1], dst[2], dst[3], dst[4], dst[5], alias[0], alias[1], alias[2], alias[3], alias[4], alias[5], alias[6], alias[7], tail[0], tail[1], tail[2], tail[3])
}
`

func TestTypedIRDefaultLocalSpreadOverlapActualSource(t *testing.T){
 p,q:=typedIRDefaultLocalSpreadActual(t,typedIRDefaultLocalSpreadOverlapNeutral)
 sites:=typedIRDefaultLocalSpreadEmitters(p,q)
 if len(sites)!=4{t.Fatal("different actual nil/overlap spread roster",len(sites))}
 for _,e:=range sites{
  op:=e.fn.Blocks[e.block].Instrs[e.instructionIndex]
  if !e.defaultLocalSpreadAppendSite(op){t.Fatal("actual nil/overlap direct source proof refused",e.fn.Symbol,e.block,e.instructionIndex)}
  if e.defaultLocalSpreadAppendClasses(op)!=""{t.Fatal("in-memory unbound profile supplied growth classes")}
  if e.defaultGlobalSelfAppendSite(op){t.Fatal("old fixed-arity global proof accepted local spread")}
 }
}

func TestTypedIRDefaultLocalSpreadOverlapProductionParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const expected="true 0 0\ntrue 0 0\n6 8 true 1 2 1 2 3 4 7 8\n9 2 1 11 3 10 9 2 1 11 3 10 7 8 9 2 1 11\n"
 const module="example.test/default-spread-overlap"
 load:=func(t *testing.T)string{
  t.Helper()
  if len(typedIRDefaultLocalSpreadOverlapNeutral)!=767||fmt.Sprintf("%x",sha256.Sum256([]byte(typedIRDefaultLocalSpreadOverlapNeutral)))!="f9d7ae823e356ffb811f0e9208dec1aab78a70bbef8cc717cd354eb05eea1111"||
   len(expected)!=84||fmt.Sprintf("%x",sha256.Sum256([]byte(expected)))!="71f5d92ecafa4e43098e40ec353c32c89aa87d7ce051161bab148a69719d61f0"{t.Fatal("different exact original nil/overlap source/native oracle")}
  return typedIRDefaultLocalSpreadOverlapNeutral
 }
 for _,tc:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
  t.Run(tc.name,func(t *testing.T){
   stderr:=expected
   typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,module,"",load,4,"",&stderr,true,nil,"",tc.readable)
  })
 }
}

func TestTypedIRDefaultLocalSpreadSeparateSDKPin(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 root:=t.TempDir()
 source:=`package main
var g []int
func put(){g=append(g,9)}
func main(){var d []byte;a:=[]byte{1,2};d=append(d,a...);put();println(len(d),len(g))}
`
 if err:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/spread-pin\n\ngo 1.23\n"),0600);err!=nil{t.Fatal(err)}
 if err:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);err!=nil{t.Fatal(err)}
 p,err:=loadTypedIR(root,".","omit");if err!=nil{t.Fatal(err)}
 b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
 inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
 roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected actual root request",roots,err)}
 q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
 if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
 roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected actual dynamic roots",roots,err)}
 if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
 if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
 if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 var spread,global irRustEmitter
 var spreadOp,globalOp IRInstr
 counts:=[2]int{}
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op!=IRAppend{continue}
  e:=irRustEmitter{p:p,fn:f,block:block.ID,instructionIndex:j,interfaces:q,defaultGlobalAppend:&typedIRDefaultGlobalAppendTransaction{program:p}}
  if i.Spread{spread,spreadOp=e,i;counts[0]++}else{global,globalOp=e,i;counts[1]++}
 }}}
 if counts!=([2]int{1,1})||!spread.defaultLocalSpreadAppendSite(spreadOp)||!global.defaultGlobalSelfAppendSite(globalOp){t.Fatal("actual source sites not independently admitted",counts)}
 const rel="cmd/compile/internal/slice/slice.go"
 original,ok:=defaultByteSpreadSources[rel]
 if !ok||original!="ea89798244a5a8418423fa9558f63fd55daec7a5bffaecd5afe6ea489fadb909"{t.Fatal("missing actual separate spread pin")}
 if _,ok:=typedIRDefaultGlobalAppendSources[rel];ok{t.Fatal("spread pin unexpectedly shared with fixed global")}
 if _,ok:=heapSources[rel];ok{t.Fatal("spread pin unexpectedly shared with allocator")}
 fresh:=func() *typedIRDefaultGlobalAppendTransaction{return &typedIRDefaultGlobalAppendTransaction{program:p}}
 memo:=fresh();spread.defaultGlobalAppend=memo;global.defaultGlobalAppend=memo
 want:=global.defaultGlobalSelfAppendClasses(globalOp)
 if want==""||spread.defaultLocalSpreadAppendClasses(spreadOp)!=want||!memo.attempted||!memo.spreadAttempted{t.Fatal("actual pinned SDK failed separate class receipts")}
 t.Cleanup(func(){defaultByteSpreadSources[rel]=original})
 defaultByteSpreadSources[rel]=strings.Repeat("0",64)
 memo=fresh();spread.defaultGlobalAppend=memo;global.defaultGlobalAppend=memo
 if !spread.defaultLocalSpreadAppendSite(spreadOp)||spread.defaultLocalSpreadAppendClasses(spreadOp)!=""||!memo.spreadAttempted||memo.attempted{t.Fatal("mutated separate source pin admitted or touched global cache")}
 if global.defaultGlobalSelfAppendClasses(globalOp)!=want||!memo.attempted{t.Fatal("spread-only pin mutation affected fixed global")}
 defaultByteSpreadSources[rel]=original
 if spread.defaultLocalSpreadAppendClasses(spreadOp)!=""||global.defaultGlobalSelfAppendClasses(globalOp)!=want{t.Fatal("immutable per-transaction receipt changed")}
 memo=fresh();spread.defaultGlobalAppend=memo;global.defaultGlobalAppend=memo
 if spread.defaultLocalSpreadAppendClasses(spreadOp)!=want||memo.attempted||global.defaultGlobalSelfAppendClasses(globalOp)!=want{t.Fatal("restored actual independent pin receipts refused")}
 t.Log("actual spread-only SDK pin refusal and restoration; fixed global unaffected; receipts cached independently")
}
