package compiler

// Focused source-authenticated stock calls in a sealed noninvokable
// library. This is not the normal stock startup/provider transaction.
// The actual original startup and native error identity stay unresolved;
// only the checked errors.Is rendering source and actual canonical error
// interface method identities are prepared for Rust compilation.
import(
 "fmt"
 "go/types"
 "os"
 "path/filepath"
 "regexp"
 "strconv"
 "strings"
)

func typedIROwnedArchiveLibraryStockClasses(b *typedIROwnedArchiveLibraryBinding)([]byte,error){
 fail:=func(reason string)([]byte,error){return nil,fmt.Errorf("unproved compile-only nil-copy stock class input: %s",reason)}
 if b==nil||b.source==nil||b.source.StockProfile==nil||b.source.Compiler==nil||b.source.Compiler.heapClasses!=""{return fail("actual ordinary stock-default source profile")}
 profile:=b.source.StockProfile
 if profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||profile.GoRoot==""{return fail("actual same stock Go source target")}
 var classes []string
 verify:=func(path,sha string)([]byte,error){raw,err:=os.ReadFile(filepath.Join(profile.GoRoot,"src",filepath.FromSlash(path)));if err!=nil||typedIRManualDigest(raw)!=sha{return nil,fmt.Errorf("changed actual stock source %s",path)};return raw,nil}
 for path,sha:=range heapSources{
  raw,err:=verify(path,sha);if err!=nil{return nil,err}
  if path=="internal/runtime/gc/sizeclasses.go"{
   m:=regexp.MustCompile(`var SizeClassToSize = [^{]+\{([0-9, ]+)\}`).FindSubmatch(raw)
   if len(m)!=2{return fail("actual pinned allocator class table")}
   for _,x:=range strings.Split(string(m[1]),","){x=strings.TrimSpace(x);if x==""{continue};n,err:=strconv.ParseUint(x,10,64);if err!=nil{return fail("actual checked class value")};classes=append(classes,strconv.FormatUint(n,10))}
  }
 }
 for path,sha:=range defaultByteSpreadSources{if _,err:=verify(path,sha);err!=nil{return nil,err}}
 raw:=[]byte("pub const GO_CLASSES:&[usize]=&["+strings.Join(classes,",")+"];\n")
 if len(classes)==0||typedIRManualDigest(raw)!=typedIROwnedArchiveNilCopyStockClassesSHA||
 typedIRManualDigest([]byte(genericMemoryRuntime))!=typedIROwnedArchiveNilCopyMemorySHA{return fail("same exact previously qualified stock default class and memory bytes")}
 return raw,nil
}

func typedIROwnedArchiveLibraryPrepareErrorSource(b *typedIROwnedArchiveLibraryBinding)error{
 fail:=func(reason string)error{return fmt.Errorf("unproved compile-only checked stock error call rendering: %s",reason)}
 if b==nil||b.source==nil||b.source.StockProfile==nil||b.scratch==nil||b.bindings==nil||b.bindings.Program!=b.scratch||
 b.planner==nil||b.planner.program!=b.scratch||b.planner.familyBindings!=b.bindings||b.planner.stock!=nil||b.scratch.StockProfile!=nil||
 b.dynamic==nil||b.dynamic.planner!=b.planner||b.scratch.archiveDisposableTerminal==nil||
 b.scratch.archiveDisposableTerminal.graph!=b.bindings.Graph{return fail("actual private bound compile-only source graph")}
 p,q:=b.scratch,b.planner
 p.StockProfile=b.source.StockProfile
 s:=&preparedTypedIRStock{program:p,owner:q,bindings:b.bindings,profile:p.StockProfile}
 calls:=0
 observedErrorSites:=map[IRSpan]bool{}
 for _,site:=range b.dynamic.OpaqueErrorInterfaceSites{if observedErrorSites[site.Source]||site.Status!="actual_builtin_error_interface_unresolved_concrete_and_provider"{return fail("unique actual nonresource canonical error call source")};observedErrorSites[site.Source]=true}
 for _,f:=range p.Functions{
  if b.bindings.Graph.archiveCutObservation.seen[f.Instance]!=""{continue}
  for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
   if i.Op==IRCallInterface&&observedErrorSites[i.Span]{
    if len(i.Inputs)!=1||len(i.Results)!=1{return fail("actual canonical error interface operands")}
    recv,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil{return err}
    method,err:=irInterfaceMethodObject(p,i.Symbol);if err!=nil{return err}
    if !typedIROwnedV12CanonicalErrorInterfaceMethod(recv,method){return fail("actual canonical builtin error method")}
    inv,err:=q.MethodFor(recv,method);if err!=nil{return err}
    if inv==nil||inv.Method==0||!types.Identical(inv.Signature,typedIRSignatureWithoutReceiver(method.Type())){return fail("actual checked canonical error method identity")}
    q.demanded[inv.Method]=true
    delete(observedErrorSites,i.Span)
    continue
   }
   if i.Op==IRCallInterface{
    found:=0;for _,site:=range b.dynamic.Sites{if site.function==f&&site.Block==block.ID&&site.Span==i.Span{found++}}
    if found!=1{return fail("different actual provisional selected child interface site")}
    continue
   }
   if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||!p.Symbols[i.Symbol].External{continue}
   fn,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
   if !ok||fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="errors"||fn.Name()!="Is"||i.Op!=IRCall||!typedIRErrorWrappingCandidate(p,i.Symbol){return fail("unexpected actual external callable in private compile-only entry graph")}
   if err:=s.checkExternalInstance(i);err!=nil{return err}
   if err:=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return err}
   plan,err:=q.standardInterfaceCall(i.Symbol);if err!=nil{return err}
   if plan==nil||plan.kind!=typedIRStdErrorIs{return fail("actual exact canonical errors.Is call source")}
   q.demandStandardMethods(plan)
   calls++
  }}
 }
 if calls==0||len(observedErrorSites)!=0{return fail("actual complete checked stock error use census")}
 var err error
 s.errorWrapping,err=prepareTypedIRErrorWrapping(s);if err!=nil{return err}
 if s.errorWrapping==nil||len(s.errorWrapping.sites)!=calls{return fail("actual authenticated errors.Is source operation census")}
 // This focused transaction is deliberately not passed to stock assets
 // or startup. It owns only the actual error wrapping renderer sites.
 q.stock=s
 return nil
}
