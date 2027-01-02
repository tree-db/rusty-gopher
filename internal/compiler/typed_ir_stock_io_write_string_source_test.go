package compiler

import (
 "bytes"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

func TestTypedIROrdinaryIOWriteStringSource(t *testing.T) {
 typedIRFlagOrdinaryRequireProfile(t)
 for _,readable:=range []bool{false,true}{
  layout:="default";if readable{layout="readable"}
  t.Run(layout,func(t *testing.T){
   dir:=t.TempDir()
   for n,raw:=range map[string]string{"go.mod":"module example.test/ordinary_io_write_string\n\ngo 1.26.3\n","main.go":typedIRPrivateIOWriteStringFixture}{if e:=os.WriteFile(filepath.Join(dir,n),[]byte(raw),0600);e!=nil{t.Fatal(e)}}
   before:=typedIRFlagOrdinaryTree(t,dir)
   p,e:=loadTypedIR(dir,".","omit");if e!=nil{t.Fatal(e)}
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   q,s,e:=typedIRErrorsJoinPrepareOrdinary(p);if e!=nil||q==nil||s==nil||s.ioStartup==nil{t.Fatal("missing actual ordinary selected io startup/method plan",e)}
   canonical,e:=q.actualStockPackage("io");if e!=nil||canonical==nil{t.Fatal("missing actual selected canonical io owner",e)}
   target,_:=canonical.Scope().Lookup("WriteString").(*types.Func)
   var frame *IRFunction;var physical *IRInstr
   for _,f:=range p.Functions{if f==nil{continue};for bi:=1;bi<len(f.Blocks);bi++{for k:=range f.Blocks[bi].Instrs{
    in:=&f.Blocks[bi].Instrs[k]
    if in.Op==IRCall&&in.Symbol!=0&&int(in.Symbol)<len(p.Symbols)&&p.Symbols[in.Symbol].Object==target{
     if physical!=nil{t.Fatal("duplicate actual canonical WriteString call")};frame=f;physical=in
    }
   }}}
   if frame==nil||physical==nil{t.Fatal("missing actual canonical io.WriteString physical operation")}
   source:=p.SourcePackage(frame.Package);if source==nil||source.Type==nil||!s.ioStartup.owns(p,canonical)||!q.ownsStandardImport(source.Type,canonical)||!q.standardUses[source.Type][canonical]||q.proveOrdinaryIOWriteString(frame,*physical)!=nil{
    t.Fatal("different actual ordinary io source/effect ownership")
   }
   plan,e:=q.standardInterfaceCall(physical.Symbol)
   if e!=nil||plan==nil||plan.kind!=typedIRStdIOWriteString||plan.write==0||plan.writeString==0||!q.demanded[plan.write]||!q.demanded[plan.writeString]{t.Fatal("missing actual typed Writer and StringWriter method demands",e)}
   w:=canonical.Scope().Lookup("Writer").Type().Underlying().(*types.Interface)
   sw:=canonical.Scope().Lookup("StringWriter").Type().Underlying().(*types.Interface)
   receivers,special,methods:=0,0,0
   writerIDs:=map[IRTypeID]bool{}
   for _,d:=range q.dynamic{
    if d==nil||!q.boxed[d.ID]||!types.Implements(d.Go,w){continue}
    receivers++;writerIDs[d.ID]=true
    expectSpecial:=types.Implements(d.Go,sw);if expectSpecial{special++}
    seenWrite,seenString:=false,false
    for _,m:=range d.Methods{if m.ID==plan.write||m.ID==plan.writeString{
     if q.methodSymbols[m.Selection]==0||p.Function(q.methodSymbols[m.Selection])==nil{t.Fatal("missing actual local generated writer method binding")}
     methods++
     if m.ID==plan.write{seenWrite=true}else{seenString=true}
    }}
    if !seenWrite||seenString!=expectSpecial{t.Fatal("different actual dynamic StringWriter/fallback method selection")}
   }
   if receivers!=2||special!=1||methods!=3{t.Fatal("different actual local writer roster",receivers,special,methods)}
   // Three bounded copied controls remove actual source, physical
   // argument identity, or possible local writer ownership. Restore
   // each exact original before source emission.
   original:=source.typedIRStockOriginalCalls;copied:=*original;source.typedIRStockOriginalCalls=&copied
   reject:=q.proveOrdinaryIOWriteString(frame,*physical);source.typedIRStockOriginalCalls=original
   if reject==nil||q.proveOrdinaryIOWriteString(frame,*physical)!=nil{t.Fatal("different actual original receipt refusal/restoration",reject)}
   args:=physical.Inputs;physical.Inputs=append([]IRValueID(nil),args...);physical.Inputs[0]=args[1]
   reject=q.proveOrdinaryIOWriteString(frame,*physical);physical.Inputs=args
   if reject==nil||q.proveOrdinaryIOWriteString(frame,*physical)!=nil{t.Fatal("different actual physical argument refusal/restoration",reject)}
   boxed:=q.boxed;q.boxed=map[IRTypeID]bool{}
   for id,v:=range boxed{if !writerIDs[id]{q.boxed[id]=v}}
   reject=q.proveOrdinaryIOWriteString(frame,*physical);q.boxed=boxed
   if reject==nil||q.proveOrdinaryIOWriteString(frame,*physical)!=nil{t.Fatal("different actual local writer roster refusal/restoration",reject)}
   incoming,ok:=typedIRClosedDirectIncomingRoster(p,q.familyBindings,frame)
   if !ok||len(incoming)!=2{t.Fatal("different actual complete local Writer incoming roster")}
   first:=incoming[0];callerOp:=&first.caller.Blocks[first.at.block].Instrs[first.at.index]
   callerArgs:=callerOp.Inputs;callerOp.Inputs=append([]IRValueID(nil),callerArgs...);callerOp.Inputs[0]=callerArgs[1]
   reject=q.proveOrdinaryIOWriteString(frame,*physical);callerOp.Inputs=callerArgs
   if reject==nil||q.proveOrdinaryIOWriteString(frame,*physical)!=nil{t.Fatal("different actual incoming writer operand refusal/restoration",reject)}
   if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary io.WriteString source emission",e)}
   out:=p.Compiler.files
   if bytes.Count(out["src/go/main.rs"],[]byte("crate::go_interface_std::write_string("))!=1||
      !bytes.Equal(out["src/go_interface_std.rs"],typedIRInterfaceStdRuntime)||
      bytes.Count(out["src/go_interface_std.rs"],[]byte("pub fn write_string(writer:InterfaceValue"))!=1||
      len(p.Compiler.manifest)!=1||p.Compiler.manifest[0].Go!="main.go"||!reflect.DeepEqual(before,typedIRFlagOrdinaryTree(t,dir)){
     t.Fatal("different actual ordinary io.WriteString generated counterpart")
   }
   t.Logf("ACTUAL_ORDINARY_IO_WRITESTRING_SOURCE layout=%s direct=1 local=2 special=1 fallback=1 method_bindings=3 copied=4 actual_io_startup=1",layout)
  })
 }
}

// Only source preparation and generation are invoked here. The nil forms
// are valid Go source outside the ordinary selected Writer provider; no
// nil application or panic is executed.
func TestTypedIROrdinaryIOWriteStringNonNilBoundary(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 const concrete=`package main
import "io"
type sink struct{}
func (w *sink) Write(p []byte)(int,error){return len(p),nil}
`
 const direct=concrete+`func main(){var w sink; n,e:=io.WriteString(&w,"λ"); println(n,e==nil)}`
 const nilInterface=concrete+`func main(){var w sink; _,_=io.WriteString(&w,"ok"); var absent io.Writer; _,_=io.WriteString(absent,"x")}`
 const typedNil=concrete+`func dispatch(w io.Writer,s string)(int,error){return io.WriteString(w,s)}
func main(){var w sink; _,_=dispatch(&w,"ok"); var absent *sink; _,_=dispatch(absent,"x")}`
 const nilFormal=concrete+`func dispatch(w io.Writer,s string)(int,error){return io.WriteString(w,s)}
func main(){var w sink; _,_=dispatch(&w,"ok"); _,_=dispatch(nil,"x")}`
 for _,tc:=range []struct{name,module,source string;positive bool}{
  {"owned-copy","example.test/ordinary_io_write_string_ownedcopy",typedIRIOWriteStringOwnedCopyFixture,true},
  {"direct-local","example.test/ordinary_io_write_string_nonnil",direct,true},
  {"nil-interface","example.test/ordinary_io_write_string_nonnil",nilInterface,false},
  {"typed-nil-formal","example.test/ordinary_io_write_string_nonnil",typedNil,false},
  {"nil-formal","example.test/ordinary_io_write_string_nonnil",nilFormal,false},
 }{
  t.Run(tc.name,func(t *testing.T){
   for _,readable:=range []bool{false,true}{
    layout:="default";if readable{layout="readable"}
    t.Run(layout,func(t *testing.T){
     dir:=t.TempDir()
     for n,raw:=range map[string]string{"go.mod":"module "+tc.module+"\n\ngo 1.26.3\n","main.go":tc.source}{if e:=os.WriteFile(filepath.Join(dir,n),[]byte(raw),0600);e!=nil{t.Fatal(e)}}
     before:=typedIRFlagOrdinaryTree(t,dir)
     p,e:=loadTypedIR(dir,".","omit");if e!=nil{t.Fatal(e)}
     p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
     q,s,e:=typedIRErrorsJoinPrepareOrdinary(p)
     if !tc.positive{
      if e==nil||!strings.Contains(e.Error(),"actual nonnil local Writer operand or immutable direct callers")||len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0{t.Fatal("different actual source-only unsupported nil Writer boundary",e)}
      t.Logf("ACTUAL_IO_WRITESTRING_NONNULL_REFUSAL case=%s layout=%s source_only=true",tc.name,layout)
     }else{
      if e!=nil||q==nil||s==nil||s.ioStartup==nil{t.Fatal("different actual proved nonnil Writer",e)}
      if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual nonnil Writer source emission",e)}
      if bytes.Count(p.Compiler.files["src/go/main.rs"],[]byte("crate::go_interface_std::write_string("))!=1||len(p.Compiler.manifest)!=1||!bytes.Equal(p.Compiler.files["src/go_interface_std.rs"],typedIRInterfaceStdRuntime){t.Fatal("different actual nonnil Writer source emission")}
      t.Logf("ACTUAL_IO_WRITESTRING_NONNULL_SOURCE case=%s layout=%s source_only=true",tc.name,layout)
     }
     if !reflect.DeepEqual(before,typedIRFlagOrdinaryTree(t,dir)){t.Fatal("different original source after source-only observation")}
    })
   }
  })
 }
}
