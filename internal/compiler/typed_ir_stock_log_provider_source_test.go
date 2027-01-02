package compiler

import (
 "bytes"
 "encoding/json"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

const typedIROrdinaryLogMeasuredModule="module example.test/ordinary_log_output\n\ngo 1.26.3\n"
const typedIROrdinaryLogMeasuredMain=`package main
import "log"
func main() {
 log.SetFlags(0)
 log.SetPrefix("before: ")
 log.Printf("count=%d", 3)
 log.SetPrefix("after: ")
 log.Printf("%s", "line\n")
 log.Printf("%q", "λ 世界")
 log.SetPrefix("")
 log.Printf("%s", "")
 log.Fatalf("terminal %q", "done")
}
`
func TestTypedIROrdinaryLogProviderSource(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 for _,readable:=range []bool{false,true}{
  layout:="default";if readable{layout="readable"}
  t.Run(layout,func(t *testing.T){
   dir:=t.TempDir()
   for name,data:=range map[string]string{"go.mod":typedIROrdinaryLogMeasuredModule,"main.go":typedIROrdinaryLogMeasuredMain}{if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}}
   before:=typedIRFlagOrdinaryTree(t,dir)
   p,e:=loadTypedIR(dir,".","omit");if e!=nil{t.Fatal(e)}
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   q,s,e:=typedIRErrorsJoinPrepareOrdinary(p)
   if e!=nil||q==nil||s==nil||q.ordinaryLog==nil{t.Fatal("missing actual ordinary selected logger provider",e)}
   r:=q.ordinaryLog
   if !r.finalOwner()||r.revalidate()!=nil||r.stock!=s||len(r.plan.operations)!=9||len(r.formats)!=5||s.processExit!=nil||s.flagBool!=nil||q.processStreams!=nil||q.inheritedFile!=nil||
     !r.owns(r.plan.source.Type,r.plan.canonical)||!q.ownsStandardImport(r.plan.source.Type,r.plan.canonical)||q.ownsStandardImport(r.plan.source.Type,r.plan.selected.imports["os"])||q.ownsStandardImport(r.plan.source.Type,r.plan.selected.imports["fmt"]){t.Fatal("different ordinary private logger source/effect owner")}
   actions:=s.initializationActions()
   if len(actions)!=2||actions[0]!=s.iterStartup||actions[1]!=r{t.Fatal("different actual logger startup action order")}
   reject:=func(label string,change func()func()){
    t.Helper();undo:=change();err:=r.revalidate();undo();if err==nil||r.revalidate()!=nil{t.Fatal("different copied ordinary logger refusal/restoration "+label,err)}
   }
   reject("incomplete inherited descriptor proof",func()func(){saved:=r.startup.descriptorPins;r.startup.descriptorPins=nil;return func(){r.startup.descriptorPins=saved}})
   reject("different final scalar format receipt",func()func(){saved:=r.formats[0].pieces;copy:=append([]typedIRFmtPiece(nil),saved...);copy[0].text+="wrong";r.formats[0].pieces=copy;return func(){r.formats[0].pieces=saved}})
   reject("inactive stock effect owner",func()func(){saved:=r.ready;r.ready=false;return func(){r.ready=saved}})
   if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary logger source emission",e)}
   out:=p.Compiler.files;rs:=out["src/go/main.rs"];root:=out["src/main.rs"]
   if !bytes.HasPrefix(rs,[]byte("// Typed Go source counterpart: main.go\n"))||!bytes.Equal(out["src/go_ordinary_log.rs"],typedIROrdinaryLogRuntime)||
     bytes.Count(rs,[]byte("crate::go_ordinary_log::set_flags("))!=1||bytes.Count(rs,[]byte("crate::go_ordinary_log::set_prefix("))!=3||
     bytes.Count(rs,[]byte("crate::go_ordinary_log::write_discard("))!=5||bytes.Count(rs,[]byte("::std::process::exit(1)"))!=1||
     bytes.Count(root,[]byte("crate::go_ordinary_log::initialize();"))!=1||bytes.Index(root,[]byte("crate::go_iter_startup::initialize();"))<0||
     bytes.Index(root,[]byte("crate::go_iter_startup::initialize();"))>=bytes.Index(root,[]byte("crate::go_ordinary_log::initialize();")){t.Fatal("different actual ordinary logger source/runtime/startup counterpart")}
   var receipt struct{Schema,Owner,Stock string; Operations []struct{Operation string};Startup []string `json:"startup_action_order"`; Stderr bool `json:"actual_inherited_stderr"`;Direct bool `json:"direct_user_os_owner"`;Descriptor []string `json:"descriptor_source_pins"`}
   if e=json.Unmarshal(out["go2rust-stock-ordinary-log.json"],&receipt);e!=nil||receipt.Schema!="go2rust-stock-ordinary-log/v1"||receipt.Owner!="example.test/ordinary_log_output"||receipt.Stock!="log"||!receipt.Stderr||receipt.Direct||
     !reflect.DeepEqual(receipt.Startup,[]string{"iter","log"})||!reflect.DeepEqual(receipt.Descriptor,typedIRProcessStreamDescriptorReceiptPins()){t.Fatal("different exact ordinary logger receipt",e)}
   var operations []string;for _,row:=range receipt.Operations{operations=append(operations,row.Operation)}
   if !reflect.DeepEqual(operations,[]string{"SetFlags","SetPrefix","Printf","SetPrefix","Printf","Printf","SetPrefix","Printf","Fatalf"})||
     len(p.Compiler.manifest)!=1||p.Compiler.manifest[0].Go!="main.go"||!reflect.DeepEqual(before,typedIRFlagOrdinaryTree(t,dir)){t.Fatal("different ordinary logger operation/counterpart or untouched source roster",operations)}
   // The exact stock effect is private, not a forged user process receipt.
   if len(out["go2rust-stock-process-exit.json"])!=0||len(out["go2rust-stock-flag-command.json"])!=0{t.Fatal("unexpected user process or unrelated flag provider receipt")}
   t.Logf("ACTUAL_ORDINARY_LOG_PROVIDER_SOURCE layout=%s operations=9 formats=5 startup=iter,log stderr=1 fatal=1 copied=3",layout)
  })
 }
 for _,fixture:=range []struct{name,body,want string}{
  {"default-header",`package main;import "log";func main(){log.Printf("%s","line")}`,"actual formatted log write before deterministic flag state"},
  {"time-header",`package main;import "log";func main(){log.SetFlags(1);log.Printf("%s","line")}`,"actual SetFlags is outside checked deterministic zero-header scope"},
  {"extra-output-owner",`package main;import ("log";"fmt");func main(){log.SetFlags(0);log.Printf("%s","line");fmt.Println("extra")}`,"initial sole ordinary log source import"},
 }{
  t.Run(fixture.name,func(t *testing.T){
   dir:=t.TempDir();for name,data:=range map[string]string{"go.mod":typedIROrdinaryLogMeasuredModule,"main.go":fixture.body}{if e:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);e!=nil{t.Fatal(e)}}
   before:=typedIRFlagOrdinaryTree(t,dir);p,e:=loadTypedIR(dir,".","omit");if e!=nil{t.Fatal(e)}
   _,_,e=typedIRErrorsJoinPrepareOrdinary(p)
   if e==nil||!strings.Contains(e.Error(),fixture.want)||len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0||!reflect.DeepEqual(before,typedIRFlagOrdinaryTree(t,dir)){t.Fatal("different ordinary logger scope refusal",e)}
   t.Logf("ACTUAL_ORDINARY_LOG_PROVIDER_STOP case=%s actual=%v",fixture.name,e)
  })
 }
}

func TestTypedIROrdinaryLogEmptyInventoryDoesNotNominate(t *testing.T) {
 for _,p:=range []*IRProgram{{},{Packages:[]IRPackage{}},{Packages:[]IRPackage{{}}}}{
  r,e:=prepareTypedIROrdinaryLog(&typedIRInterfacePlanner{program:p})
  if e!=nil||r!=nil{t.Fatal("logger nomination on absent source owner",r,e)}
 }
}
