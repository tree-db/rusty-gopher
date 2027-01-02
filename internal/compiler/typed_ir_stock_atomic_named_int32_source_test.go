package compiler

import (
 "bytes"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

func TestTypedIROrdinaryNamedInt32Source(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 const input=`package main
import "sync/atomic"
type counter struct { value atomic.Int32 }
func main(){
 var a atomic.Int32
 var c counter
 a.Store(7)
 c.value.Store(11)
 println(a.Load(),c.value.Add(2),c.value.CompareAndSwap(13,4),c.value.Load(),a.Add(-2))
}
`
 for _,readable:=range []bool{false,true}{layout:="default";if readable{layout="readable"};t.Run(layout,func(t *testing.T){
  dir:=t.TempDir();for name,raw:=range map[string]string{"go.mod":"module example.test/named_atomic_int32\n\ngo 1.26.3\n","main.go":input}{if e:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);e!=nil{t.Fatal(e)}}
  before:=typedIRFlagOrdinaryTree(t,dir);p,e:=loadTypedIR(dir,".","omit");if e!=nil{t.Fatal(e)};p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
  q,s,e:=typedIRErrorsJoinPrepareOrdinary(p);if e!=nil||q==nil||s==nil||s.atomics==nil||s.atomics.namedInt32Owner==nil{t.Fatal("actual named Int32 source owner",e)};owner:=s.atomics.namedInt32Owner;if e=s.atomics.revalidateNamedInt32();e!=nil||len(owner.sites)!=7{t.Fatal("different named Int32 actual census",e)}
  methods:=map[string]int{};var first,second typedIRAtomicNamedInt32Site
  for _,site:=range owner.sites{methods[site.receipt.ref.Origin.Name()]++;if first.receipt==nil{first=site}else if second.receipt==nil&&site.root!=first.root{second=site}}
  if len(methods)!=4||methods["Store"]!=2||methods["Load"]!=2||methods["Add"]!=2||methods["CompareAndSwap"]!=1||first.receipt==nil||second.receipt==nil{t.Fatal("different actual method roster",methods)}
  // Corrupt one actual producer, one actual address projection, and one
  // sole invocation independently; restore after each pure proof.
  ref:=&owner.frame.Blocks[first.receipt.block].Instrs[first.receipt.instructionIndex];old:=ref.Inputs;ref.Inputs=append([]IRValueID(nil),old...);ref.Inputs[0]=second.receipt.instruction.Inputs[0];refused:=s.atomics.revalidateNamedInt32()!=nil;ref.Inputs=old;if !refused||s.atomics.revalidateNamedInt32()!=nil{t.Fatal("different sampled receiver refusal")}
  ix:=newTypedIRStaticCallableIndex(s.bindings,owner.frame,newTypedIRRecursiveMethodFileIndex(p));at:=ix.positions[first.receipt.instruction.Inputs[0]];addr:=&owner.frame.Blocks[at.block].Instrs[at.index];oldP:=addr.Places;addr.Places=append([]IRPlaceID(nil),oldP...);addr.Places[0]=second.address.Places[0];refused=s.atomics.revalidateNamedInt32()!=nil;addr.Places=oldP;if !refused||s.atomics.revalidateNamedInt32()!=nil{t.Fatal("different sampled place refusal")}
  var invoke *IRInstr;for k:=range owner.frame.Blocks[1:]{block:=&owner.frame.Blocks[k+1];for j:=range block.Instrs{if block.Instrs[j].Callee==first.receipt.instruction.Results[0]{invoke=&block.Instrs[j]}}};if invoke==nil{t.Fatal("missing exact invocation")};callee:=invoke.Callee;invoke.Callee=0;refused=s.atomics.revalidateNamedInt32()!=nil;invoke.Callee=callee;if !refused||s.atomics.revalidateNamedInt32()!=nil{t.Fatal("different actual invocation refusal")}
  if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary source emission",e)};raw:=p.Compiler.files["src/go/main.rs"];if len(raw)==0||bytes.Count(raw,[]byte("let slot = receiver.deref_place().field(1,"))!=7||bytes.Count(raw,[]byte("slot.load().wrapping_add(arguments.0)"))!=2||bytes.Count(raw,[]byte("let matched = slot.load() == arguments.0"))!=1||!reflect.DeepEqual(before,typedIRFlagOrdinaryTree(t,dir)){t.Fatal("different emitted named Int32 source")};t.Logf("ACTUAL_ORDINARY_NAMED_INT32_SOURCE layout=%s methods=7 copied=3 no_runtime",layout)
 })}
}
func TestTypedIROrdinaryNamedInt32RefusesUnownedSource(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 for _,tc:=range []struct{name,body string}{
  {"copy-before-use","func main(){var a atomic.Int32; b:=a; println(b.Load())}"},
  {"retained-method","func main(){var a atomic.Int32; f:=a.Load; println(f())}"},
  {"unsupported-swap","func main(){var a atomic.Int32; println(a.Swap(2))}"},
  {"pointer-alias","func main(){var a atomic.Int32; p:=&a; println(p.Load())}"},
  {"nested-only","type counter struct{ value atomic.Int32 }; func main(){var c counter; _=c}"},
 }{t.Run(tc.name,func(t *testing.T){
  dir:=t.TempDir();for name,raw:=range map[string]string{"go.mod":"module example.test/named_atomic_int32_refusal\n\ngo 1.26.3\n","main.go":"package main\nimport \"sync/atomic\"\n"+tc.body+"\n"}{if e:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);e!=nil{t.Fatal(e)}};before:=typedIRFlagOrdinaryTree(t,dir);p,e:=loadTypedIR(dir,".","omit");if e!=nil{t.Fatal(e)};_,s,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if tc.name=="nested-only"{if e==nil&&s!=nil&&s.atomics!=nil&&s.atomics.namedInt32Owner!=nil{t.Fatal("nested type granted direct owner")}}else if e==nil||!strings.Contains(e.Error(),"unproved ordinary named atomic.Int32"){t.Fatal("different direct named Int32 refusal",e)}
  if len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0||!reflect.DeepEqual(before,typedIRFlagOrdinaryTree(t,dir)){t.Fatal("unexpected source emission")};t.Logf("ACTUAL_ORDINARY_NAMED_INT32_REFUSAL case=%s no_grant",tc.name)
 })}
}

func TestTypedIRImportOnlyNamedInt32MustBeInactive(t *testing.T){
 p:=&IRProgram{}
 q:=&typedIRInterfacePlanner{program:p}
 s:=&preparedTypedIRStock{program:p,owner:q};q.stock=s
 owners,e:=typedIRImportOnlyKnownProviders(p,q)
 if e!=nil||len(owners)!=2||owners[0].owner!=q||owners[1].owner!=s{t.Fatal("different fixed inactive capsule owner census",e)}
 s.atomics=&typedIRAtomicUint64Provider{namedInt32Owner:&typedIRAtomicNamedInt32Owner{}}
 if owners,e=typedIRImportOnlyKnownProviders(p,q);e==nil||owners!=nil||!strings.Contains(e.Error(),"actual ordinary named Int32 atomic provider is outside dependency capsule scope"){t.Fatal("active ordinary named Int32 acquired capsule scope",e)}
 t.Log("ACTUAL_IMPORT_ONLY_NAMED_INT32_REFUSED no_runtime")
}
