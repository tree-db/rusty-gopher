package compiler

import (
 "bytes"
 "encoding/json"
 "os"
 "path/filepath"
 "reflect"
 "testing"
)

const typedIRGenericFlagUsageMeasuredMain="package main\n\nimport (\n\t\"flag\"\n\t\"fmt\"\n\t\"os\"\n)\n\nvar name = flag.String(\"name\", \"world\", \"greet `name`\")\nvar verbose = flag.Bool(\"v\", false, \"verbose output\")\nvar show = flag.Bool(\"usage\", false, \"show usage and return\")\n\nfunc usage() {\n\tfmt.Fprintf(os.Stderr, \"usage callback\\n\")\n\tflag.PrintDefaults()\n}\n\nfunc main() {\n\tflag.Usage = usage\n\tflag.Parse()\n\tif *show {\n\t\tflag.Usage()\n\t\tfmt.Println(\"continued\")\n\t\treturn\n\t}\n\tfmt.Printf(\"name=%q verbose=%t\\n\", *name, *verbose)\n}\n"
const typedIRGenericFlagUsageMeasuredModule="module example.test/flag_usage\n\ngo 1.26.3\n"

func TestTypedIRGenericFlagUsageCallbackSource(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 for _,readable:=range []bool{false,true}{
  layout:="default";if readable{layout="readable"}
  t.Run(layout,func(t *testing.T){
   dir:=t.TempDir()
   if err:=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte(typedIRGenericFlagUsageMeasuredModule),0600);err!=nil{t.Fatal(err)}
   if err:=os.WriteFile(filepath.Join(dir,"main.go"),[]byte(typedIRGenericFlagUsageMeasuredMain),0600);err!=nil{t.Fatal(err)}
   before:=typedIRFlagOrdinaryTree(t,dir)
   p,err:=loadTypedIR(dir,".","omit");if err!=nil{t.Fatal(err)}
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||s==nil||s.flagBool==nil||s.flagBool.generic==nil||s.processExit==nil{t.Fatal("missing actual flag Usage and stream preparation",err)}
   owner:=s.flagBool;g:=owner.generic;u:=s.processExit
   if !owner.genericFinalOwner(s)||owner.revalidate()!=nil||len(g.registrations)!=3||len(g.args)!=0||
     g.usage==nil||g.usageOriginal==nil||g.usageOriginal!=g.source.typedIRStockOriginalUsage||
     g.usage.ref.frame!=g.entry||g.usage.store.frame!=g.entry||g.usage.target==nil||len(g.usage.calls)!=1||len(g.usage.defaults)!=1||
     u.exit||u.independent!=nil||u.streams==nil||u.streams!=q.processStreams||len(u.streams.sites)!=1||u.internalFlag!=g||
     u.args==nil||u.args.internalFlag!=g||len(u.args.source)!=0||len(u.args.physical)!=0||len(u.args.folded)!=0||
     !q.ownsStandardImport(g.source.Type,g.canonical)||!q.ownsStandardImport(g.source.Type,g.os){t.Fatal("different exact Usage physical/private Args/direct stream owner")}
   if g.usage.defaults[0].frame!=g.usage.target||u.streams.sites[0].fn!=g.usage.target||
     u.streams.sites[0].source.variable.Name()!="Stderr"{t.Fatal("different actual callback physical effects")}
   reject:=func(label string,change func()func()){
    t.Helper()
    undo:=change();err:=owner.revalidate();undo()
    if err==nil||owner.revalidate()!=nil{t.Fatal("different actual copied Usage refusal/restoration: "+label,err)}
   }
   reject("missing original actual Usage receipt",func()func(){saved:=g.source.typedIRStockOriginalUsage;g.source.typedIRStockOriginalUsage=nil;return func(){g.source.typedIRStockOriginalUsage=saved}})
   reject("different physical callable store",func()func(){i:=&g.entry.Blocks[g.usage.store.at.block].Instrs[g.usage.store.at.index];v:=i.Inputs[0];i.Inputs[0]=0;return func(){i.Inputs[0]=v}})
   reject("different physical callable load",func()func(){x:=g.usage.calls[0].load;i:=&g.entry.Blocks[x.at.block].Instrs[x.at.index];v:=i.Places[0];i.Places[0]=0;return func(){i.Places[0]=v}})
   reject("different physical indirect call",func()func(){x:=g.usage.calls[0].invoke;i:=&g.entry.Blocks[x.at.block].Instrs[x.at.index];v:=i.Callee;i.Callee=0;return func(){i.Callee=v}})
   reject("missing independent direct stream owner",func()func(){saved:=q.processStreams;q.processStreams=nil;return func(){q.processStreams=saved}})
   reject("missing independent writable-effect stream role",func()func(){saved:=owner.effects.streams;owner.effects.streams=nil;return func(){owner.effects.streams=saved}})
   reject("different internal private process grant",func()func(){saved:=u.args.internalFlag;u.args.internalFlag=nil;return func(){u.args.internalFlag=saved}})
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary flag Usage source emission",err)}
   out:=p.Compiler.files;rs:=out["src/go/main.rs"]
   if !bytes.HasPrefix(rs,[]byte("// Typed Go source counterpart: main.go\n"))||
     bytes.Count(rs,[]byte("crate::go_typed_flag_bool::flag_usage_store("))!=1||
     bytes.Count(rs,[]byte("crate::go_typed_flag_bool::flag_usage_load("))!=1||
     bytes.Count(rs,[]byte("crate::go_typed_flag_bool::flag_print_defaults("))!=1||
     bytes.Count(rs,[]byte("crate::go_process_stream::write_discard("))!=1||
     !bytes.Equal(out["src/go_typed_flag_bool.rs"],typedIRFlagBoolRuntime)||len(out["src/go_process_args.rs"])==0||len(out["src/go_callable.rs"])==0||
     len(out["src/go_process_stream.rs"])==0{t.Fatal("different actual emitted Usage storage/callback/stream/runtime roster")}
   var command struct{Schema string;Usage map[string]any `json:"usage_callback"`}
   var process struct{Schema string;Direct bool `json:"direct_user_os_owner"`;StreamSites int `json:"stream_sites"`;Source *int `json:"args_actual_checked_source_sites"`;Physical *int `json:"args_actual_physical_loads"`}
   if err=json.Unmarshal(out["go2rust-stock-flag-command.json"],&command);err!=nil||command.Schema!="go2rust-stock-flag-command/v2"||command.Usage==nil{t.Fatal("different actual Usage operation receipt",err)}
   if err=json.Unmarshal(out["go2rust-stock-process-exit.json"],&process);err!=nil||process.Schema!="go2rust-ordinary-flag-private-backing-with-inherited-streams/v1"||!process.Direct||process.StreamSites!=1||process.Source==nil||*process.Source!=0||process.Physical==nil||*process.Physical!=0{t.Fatal("different actual composite private Args/inherited stream receipt",err)}
   if len(p.Compiler.manifest)!=1||p.Compiler.manifest[0].Go!="main.go"||!reflect.DeepEqual(before,typedIRFlagOrdinaryTree(t,dir)){t.Fatal("different untouched measured original Usage source")}
   t.Logf("GENERIC_FLAG_USAGE_SOURCE layout=%s registrations=3 parse=1 defaults=1 callback_store=1 callback_load=1 callback_call=1 inherited_stream=1 private_args=1 copied=7",layout)
  })
 }
}
