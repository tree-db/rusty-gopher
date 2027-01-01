package compiler

import (
 "bytes"
 "encoding/json"
 "fmt"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

// These are ordinary authored source controls, not a handwritten
// imitation of the stock return family or the original Hexdec module.
const rgOwnedStringSourcePrefix=`package main
import("fmt";"strconv")
func Anchor(s string)(uint64,error){return strconv.ParseUint(s,10,64)}
func Quiet(){}
func Decode(raw,alternate string)(uint64,error){
`
const rgOwnedStringSourceSuffix=`
}
func main(){
 n,e:=Decode("10","side")
 fmt.Println(n)
 fmt.Println(e)
 m,f:=Anchor("invalid")
 fmt.Println(m)
 fmt.Println(f)
}
`
type rgOwnedStringSite struct{ e irRustEmitter; op *IRInstr }
func rgOwnedStringPrepared(t *testing.T,body string)(*IRProgram,*typedIRInterfacePlanner,*IRFunction,[]rgOwnedStringSite){
 t.Helper()
 return rgOwnedStringPreparedText(t,rgOwnedStringSourcePrefix+body+rgOwnedStringSourceSuffix)
}
func rgOwnedStringPreparedText(t *testing.T,source string)(*IRProgram,*typedIRInterfacePlanner,*IRFunction,[]rgOwnedStringSite){
 t.Helper()
 p:=readableStraightActualSource(t,source)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||q.nativeNumError==nil||
    q.nativeReturned==nil||q.nativeReturned.revalidate(stock)!=nil||verifyTypedIR(p)!=nil{
  t.Fatal("actual ordinary native returned family/source",err)
 }
 f:=readableStraightActualFunction(t,p,"Decode")
 e:=irRustEmitter{p:p,interfaces:q,fn:f,ownedStringLastUseEnabled:true}
 e.plainScalarEnabled=typedIRPlainScalarCommand(e)
 e.plainScalarSlots=prepareTypedIRPlainScalarSlots(e)
 e.plainByteHeaderSlots=prepareTypedIRPlainByteHeaderSlots(e)
 sites:=[]rgOwnedStringSite{}
 for bi:=range f.Blocks[1:]{b:=&f.Blocks[bi+1];for j:=range b.Instrs{
  op:=&b.Instrs[j]
  if op.Op==IRCall&&op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Object==q.nativeNumError.parse{
   local:=e;local.block=b.ID;local.instructionIndex=j
   sites=append(sites,rgOwnedStringSite{local,op})
  }
 }}
 if len(sites)==0||len(p.Compiler.files)!=0{t.Fatal("missing actual checked parser site or unexpected emission")}
 return p,q,f,sites
}

func TestTypedIRLastUseOwnedStringExactSourceAndPhysicalRows(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p,q,f,sites:=rgOwnedStringPrepared(t,"return strconv.ParseUint(raw,7,64)")
 if len(sites)!=1{t.Fatal("actual one direct wrapper call")}
 at:=sites[0];e:=at.e
 s:=typedIRLastUseOwnedStringSSA(e,*at.op,0)
 formal:=typedIRLastUseOwnedStringFormal(e,s)
 if s==nil||formal==nil||formal.sample==nil||formal.formalOrdinal!=0||
    s.nativeReceipt==nil||s.nativeReceipt.ordinal!=1||s.nativeProof!=q.nativeReturned||
    s.nativeContract!=s.nativeReceipt.contract||s.nativeReceipt.site.function!=f||
    s.returned==nil||!reflect.DeepEqual(f.Blocks[1].Term.Inputs,at.op.Results)||
    s.slot!=f.Params[0]||s.producer.block!=1||s.producer.index!=0||s.consumer.index!=3||
    len(f.Blocks[1].Instrs)!=4||s.object!=p.Symbols[f.Params[0]].Object||
    s.src.Info.Uses[s.argument]!=s.object||len(f.Params)!=2{
  t.Fatal("different actual source/SSA/formal/native returned receipt")
 }
 check:=func(){
  t.Helper()
  now:=typedIRLastUseOwnedStringSSA(e,*at.op,0)
  if now==nil||!reflect.DeepEqual(now,s)||!reflect.DeepEqual(typedIRLastUseOwnedStringFormal(e,now),formal)||
     verifyTypedIR(p)!=nil||q.nativeReturned.revalidate(q.stock)!=nil||len(p.Compiler.files)!=0{
   t.Fatal("original source/physical receipt did not restore")
  }
 }
 alt,ok:=p.Symbols[f.Params[1]].Object.(*types.Var)
 if !ok||alt==nil||alt==s.object||alt.Type()!=types.Typ[types.String]{t.Fatal("actual same-type different formal")}
 pl:=&f.Places[s.place.ID]
 oldPlace:=pl.Symbol
 pl.Symbol=f.Params[1]
 ordinary:=verifyTypedIR(p);refused:=typedIRLastUseOwnedStringSSA(e,*at.op,0)
 pl.Symbol=oldPlace
 if ordinary!=nil||refused!=nil{t.Fatal("copied actual same-type physical string formal",ordinary)}
 check()
 oldObject:=s.src.Info.Uses[s.argument]
 s.src.Info.Uses[s.argument]=alt
 pl.Symbol=f.Params[1]
 ordinary=verifyTypedIR(p);refused=typedIRLastUseOwnedStringSSA(e,*at.op,0)
 pl.Symbol=oldPlace;s.src.Info.Uses[s.argument]=oldObject
 if ordinary!=nil||refused!=nil{t.Fatal("copied same-type lexical object and physical slot",ordinary)}
 check()
 original:=s.nativeReceipt
 copied:=*original
 q.nativeReturned.sites[original.site]=&copied
 refused=typedIRLastUseOwnedStringSSA(e,*at.op,0)
 q.nativeReturned.sites[original.site]=original
 if refused!=nil{t.Fatal("copied native returned producer authority")}
 check()
 // The physical record accepts only the exact old emitted rows. A
 // changed newline is not an alternative spelling or fallback grant.
 emission:=prepareTypedIRLastUseStringEmission(e)
 if emission==nil||emission.formal==nil{t.Fatal("actual owned string emission receipt")}
 var raw strings.Builder
 for j,i:=range f.Blocks[1].Instrs{
  local:=e;local.block=1;local.instructionIndex=j
  row,err:=local.instruction(i);if err!=nil{t.Fatal(err)}
  start:=raw.Len()
  if j==0{
   if err=emission.record(local,i,start,row+"\n");err==nil||emission.load.start!=-1{
    t.Fatal("different physical formal row accepted or partially committed")
   }
  }
  if j==3{
   if err=emission.record(local,i,start,strings.TrimSuffix(row,"\n"));err==nil||emission.call.start!=-1{
    t.Fatal("different physical provider row accepted or partially committed")
   }
  }
  if err=emission.record(local,i,start,row);err!=nil{t.Fatal("actual original rendered row",j,err)}
  raw.WriteString(row)
 }
 body,err:=emission.finish(e,raw.String())
 if err!=nil||strings.Count(body,"std::mem::take(")!=2||
    strings.Contains(body,emission.load.old)||strings.Contains(body,emission.call.old){
  t.Fatal("actual reversible owned string physical transaction",err)
 }
 old:=e;old.ownedStringLastUseEnabled=false
 legacy,err:=old.function(f);if err!=nil{t.Fatal("actual ordinary legacy function",err)}
 selected,err:=e.function(f)
 if err!=nil||strings.Count(selected,emission.load.new)!=1||strings.Count(selected,emission.call.new)!=1||
    strings.Count(legacy,emission.load.old)!=1||strings.Count(legacy,emission.call.old)!=1||
    strings.Replace(strings.Replace(selected,emission.load.new,emission.load.old,1),emission.call.new,emission.call.old,1)!=legacy||
    len(p.Compiler.files)!=0{
  t.Fatal("different actual whole-function two-row emission inverse",err)
 }
}

// An otherwise unused pointer formal makes the ordinary frame use
// stable Places. The lexical string remains copied into its owned SSA
// sample. Only the independent consumer transfer is authorized.
func TestTypedIRLastUseOwnedStringSSAOnlyPlaceFormal(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 source:=strings.Replace(rgOwnedStringSourcePrefix,"raw,alternate string","raw string, alternate *int",1)+
  "return strconv.ParseUint(raw,7,64)"+strings.Replace(rgOwnedStringSourceSuffix,`Decode("10","side")`,`Decode("10",nil)`,1)
 p,q,f,sites:=rgOwnedStringPreparedText(t,source)
 if len(sites)!=1{t.Fatal("actual one Place-backed string parser")}
 at:=sites[0];e:=at.e
 sample:=typedIRLastUseOwnedStringSSA(e,*at.op,0)
 if sample==nil||typedIRLastUseOwnedStringFormal(e,sample)!=nil||!e.memoryUsesPlaces(){
  t.Fatal("actual SSA ownership must not imply direct Place-backed formal transfer")
 }
 local:=e;local.block=sample.producer.block;local.instructionIndex=sample.producer.index
 oldSample,err:=local.load(sample.place.ID)
 if err!=nil||!strings.Contains(oldSample,".load()")||oldSample==local.local(sample.slot)+".clone()"{
  t.Fatal("different actual ordinary Place-backed string sample",oldSample,err)
 }
 receipt:=prepareTypedIRLastUseStringEmission(e)
 if receipt==nil||receipt.formal!=nil{t.Fatal("SSA-only physical receipt")}
 old:=e;old.ownedStringLastUseEnabled=false
 legacy,err:=old.function(f);if err!=nil{t.Fatal(err)}
 selected,err:=e.function(f)
 before:="let input=("+e.value(sample.value)+").clone();"
 after:="let input=std::mem::take(&mut "+e.value(sample.value)+");"
 if err!=nil||strings.Count(legacy,before)!=1||strings.Count(selected,after)!=1||
    strings.Count(selected,"std::mem::take(&mut ")!=1||strings.Count(selected,oldSample)==0||
    strings.Replace(selected,after,before,1)!=legacy||len(p.Compiler.files)!=0||
    verifyTypedIR(p)!=nil||q.nativeReturned.revalidate(q.stock)!=nil{
  t.Fatal("different actual SSA-only one-row inverse",err)
 }
}

func TestTypedIRLastUseOwnedStringStrictAdjacentSourceFallbacks(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,body string}{
  {"retained-formal","n,e:=strconv.ParseUint(raw,7,64); println(len(raw)); return n,e"},
  {"local-copy","copy:=raw; return strconv.ParseUint(copy,7,64)"},
  {"loop","for j:=0;j<1;j++{println(j)};return strconv.ParseUint(raw,7,64)"},
  {"branch","if len(raw)==0{return strconv.ParseUint(raw,7,64)};return strconv.ParseUint(raw,7,64)"},
  {"deferred","defer Quiet();return strconv.ParseUint(raw,7,64)"},
  {"address","address:=&raw; _=*address;return strconv.ParseUint(raw,7,64)"},
  {"discarded-result","strconv.ParseUint(raw,7,64);return 0,nil"},
  {"variable-base","return strconv.ParseUint(raw,len(alternate),64)"},
  {"variable-bits","return strconv.ParseUint(raw,7,len(alternate))"},
 }{t.Run(row.name,func(t *testing.T){
  p,q,_,sites:=rgOwnedStringPrepared(t,row.body)
  for _,at:=range sites{
   s:=typedIRLastUseOwnedStringSSA(at.e,*at.op,0)
   if s!=nil||typedIRLastUseOwnedStringFormal(at.e,s)!=nil||
      prepareTypedIRLastUseStringEmission(at.e)!=nil{
    t.Fatal("strict direct terminal source/SSA proof broadened",row.name)
   }
  }
  if verifyTypedIR(p)!=nil||q.nativeReturned.revalidate(q.stock)!=nil||len(p.Compiler.files)!=0{
   t.Fatal("ordinary fallback acquired emission or changed native owner")
  }
 })}
}

const rgOwnedStringLinkedModule="example.invalid/owned-string-transfer"
const rgOwnedStringLinkedLibrary=`package seed
import "strconv"
func Read(raw string)(uint64,error){return strconv.ParseUint(raw,10,64)}
func Small(raw string)(uint64,error){return strconv.ParseUint(raw,16,8)}
func PlaceRead(raw string, unused *int)(uint64,error){return strconv.ParseUint(raw,7,64)}
func Keep(raw string)(uint64,error){
 number,problem:=strconv.ParseUint(raw,10,64)
 if len(raw)==0{return number,problem}
 return number,problem
}
`
const rgOwnedStringLinkedMain=`package main
import (
 "fmt"
 "example.invalid/owned-string-transfer/seed"
)
func main(){
 for _,raw:=range [13]string{"0","42","18446744073709551615","18446744073709551616","18446744073709551616!","!18446744073709551616","","\xff\x00","1\x00\xff","184467440737095516150","00","+1"," 1"}{
  number,problem:=seed.Read(raw)
  fmt.Println(number)
  fmt.Println(problem)
 }
 for _,raw:=range [3]string{"ff","100","100!"}{
  number,problem:=seed.Small(raw)
  fmt.Println(number)
  fmt.Println(problem)
 }
 raw:="18446744073709551616!"
 alias:=raw
 first,kept:=seed.Read(raw)
 raw="10"
 second,later:=seed.Read(raw)
 fmt.Println(alias)
 fmt.Println(raw)
 fmt.Println(first)
 fmt.Println(kept)
 fmt.Println(second)
 fmt.Println(later)
 number,problem:=seed.Keep("17")
 fmt.Println(number)
 fmt.Println(problem)
 place,placeError:=seed.PlaceRead("10",nil)
 fmt.Println(place)
 fmt.Println(placeError)
}
`

// Native exact raw text and Go-free D/R of the very generated crate
// whose source counterparts must prove both optimizations and one
// unchanged ordinary fallback. Caller alias + retained earlier error
// remain observable after another successful parse and source rebind.
func rgOwnedStringLinkedFixtureInputs(t *testing.T)(string,map[string][]byte,map[string]string){
 t.Helper()
 root,err:=filepath.EvalSymlinks(t.TempDir())
 if err!=nil||!filepath.IsAbs(root){t.Fatal("actual canonical source fixture root",err)}
 files:=map[string]string{"main.go":rgOwnedStringLinkedMain,"seed/value.go":rgOwnedStringLinkedLibrary}
 inputs:=map[string][]byte{filepath.Join(root,"go.mod"):[]byte("module "+rgOwnedStringLinkedModule+"\n\ngo 1.26.0\n")}
 for name,source:=range files{
  path:=filepath.Join(root,filepath.FromSlash(name))
  if err=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
  inputs[path]=[]byte(source)
 }
 for path,raw:=range inputs{if err=os.WriteFile(path,raw,0600);err!=nil{t.Fatal(err)}}
 return root,inputs,files
}

func TestTypedIRLastUseOwnedStringOrdinaryLinkedParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const max="18446744073709551615"
 const rangeError=": value out of range\n"
 const syntaxError=": invalid syntax\n"
 const lead="strconv.ParseUint: parsing "
 stdout:="0\n<nil>\n42\n<nil>\n"+max+"\n<nil>\n"+
  max+"\n"+lead+"\"18446744073709551616\""+rangeError+
  max+"\n"+lead+"\"18446744073709551616!\""+rangeError+
  "0\n"+lead+"\"!18446744073709551616\""+syntaxError+
  "0\n"+lead+"\"\""+syntaxError+
  "0\n"+lead+"\"\\xff\\x00\""+syntaxError+
  "0\n"+lead+"\"1\\x00\\xff\""+syntaxError+
  max+"\n"+lead+"\"184467440737095516150\""+rangeError+
  "0\n<nil>\n0\n"+lead+"\"+1\""+syntaxError+
  "0\n"+lead+"\" 1\""+syntaxError+
  "255\n<nil>\n255\n"+lead+"\"100\""+rangeError+
  "255\n"+lead+"\"100!\""+rangeError+
  "18446744073709551616!\n10\n"+max+"\n"+lead+"\"18446744073709551616!\""+rangeError+
  "10\n<nil>\n17\n<nil>\n7\n<nil>\n"
 stderr:=""
 typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,0,stdout,&stderr,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
  root,inputs,files:=rgOwnedStringLinkedFixtureInputs(t)
  return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:"src/go/main.rs",
   linkedRust:[]string{"src/go/main.rs","src/go/seed/value.rs"},
   verifyEmission:func(t *testing.T,out string){
    raw,err:=os.ReadFile(filepath.Join(out,"go2rust-manifest.json"))
    var manifest struct{Schema,Backend string;Files []Entry}
    if err!=nil||json.Unmarshal(raw,&manifest)!=nil||manifest.Schema!="go2rust-manifest/v1"||
       manifest.Backend!="typed-ir"||len(manifest.Files)!=2{t.Fatal("actual linked source manifest",err)}
    seen:=map[string]bool{}
    for _,row:=range manifest.Files{
     source,ok:=files[row.Go];pkg:=rgOwnedStringLinkedModule
     if row.Go=="seed/value.go"{pkg+="/seed"}
     if !ok||seen[row.Go]||row.Package!=pkg||row.Role!="production"||row.SHA256!=typedIRManualDigest([]byte(source))||
        row.Rust!="src/go/"+strings.TrimSuffix(row.Go,".go")+".rs"{t.Fatal("different actual linked source counterpart",row)}
     seen[row.Go]=true
    }
    raw,err=os.ReadFile(filepath.Join(out,"src/go/seed/value.rs"))
    body:=string(raw)
    if err!=nil||strings.Count(body,"std::mem::take(&mut ")!=5||
       strings.Count(body,"let input=std::mem::take(&mut t_")!=3||
       strings.Count(body," = std::mem::take(&mut v_")!=2||
       strings.Count(body,"let input=(t_")!=1{
     t.Fatal("actual linked two direct transfers, one SSA-only transfer, retained fallback",err)
    }
    raw,err=os.ReadFile(filepath.Join(out,"src/go/main.rs"))
    if err!=nil||strings.Contains(string(raw),"std::mem::take(&mut "){t.Fatal("caller changed unrelated string storage",err)}
    core,err:=os.ReadFile(filepath.Join(out,"src/go_parse_uint_core.rs"))
    if err!=nil||!bytes.Equal(core,typedIRParseUintCoreRust){t.Fatal("different actual stock ParseUint runtime asset",err)}
    for _,path:=range []string{"src/go_interface_std.rs","src/go_fmt_scalar.rs"}{
     if info,err:=os.Lstat(filepath.Join(out,path));err!=nil||!info.Mode().IsRegular(){t.Fatal("missing same actual stock runtime",fmt.Sprint(path),err)}
    }
   },
  }
 })
}

// The same actual ordinary fixture as linked parity must select the
// same code/assets with or without optional source-map recording. Each
// final declaration range independently distinguishes both-tier,
// SSA-only and unchanged fallback; the map owns the final runtime
// bytes, not pre-splice offsets or a claimed optimization marker.
func TestTypedIRLastUseOwnedStringOrdinaryMappedPlainInverse(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 emit:=func(mapped bool)map[string][]byte{
  t.Helper()
  root,_,_:=rgOwnedStringLinkedFixtureInputs(t)
  p,err:=loadTypedIR(root,".","omit")
  if err!=nil||p==nil{t.Fatal("actual ordinary linked source",err)}
  q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{
   t.Fatal("actual ordinary prepared stock source",err)
  }
  fmtAsset,err:=typedIRFmtRuntimeAssets(p.Compiler)
  if err!=nil{t.Fatal(err)}
  if mapped{
   capture,err:=newTypedIRRustSourceMapCapture(p,q.familyBindings)
   if err!=nil{t.Fatal(err)}
   if err=emitTypedIR(p,q,capture);err!=nil{t.Fatal("actual mapped emission",err)}
  }else if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual plain emission",err)}
  files:=p.Compiler.files
  if !bytes.Equal(files["src/go_parse_uint_core.rs"],typedIRParseUintCoreRust)||
     !bytes.Equal(files["src/go_memory.rs"],[]byte(genericMemoryRuntime))||
     !bytes.Equal(files["src/go_fmt_scalar.rs"],fmtAsset)||
     !bytes.Equal(files["src/go_interface_std.rs"],typedIRInterfaceStdRuntime){
   t.Fatal("owned string emission changed the selected existing runtime")
  }
  return files
 }
 plain,mapped:=emit(false),emit(true)
 raw,ok:=mapped[typedIRRustSourceMapPath]
 if !ok||len(raw)==0||len(mapped)!=len(plain)+1||plain[typedIRRustSourceMapPath]!=nil{
  t.Fatal("different optional owned string source-map outputs")
 }
 for path,body:=range plain{
  if !bytes.Equal(mapped[path],body){t.Fatal("ordinary selected output differs with map",path)}
 }
 m,err:=typedIRRustSourceMapDecode(raw)
 if err!=nil||m.Scope!="emitted"||len(m.Ownership.Files)!=len(plain){t.Fatal("different actual owned string map",err)}
 owned:=map[string]bool{}
 for _,o:=range m.Ownership.Files{
  body,ok:=plain[o.Path]
  if !ok||owned[o.Path]||o.Bytes!=int64(len(body))||o.SHA256!=typedIRManualDigest(body){
   t.Fatal("different actual final output owner/bytes",o.Path)
  }
  owned[o.Path]=true
 }
 want:=map[string]int{"Read":2,"Small":2,"PlaceRead":1,"Keep":0}
 seen:=map[string]bool{}
 for _,f:=range m.Files{
  if f.Path!="src/go/seed/value.rs"{continue}
  body:=mapped[f.Path]
  if len(body)==0||f.SHA256!=typedIRManualDigest(body){t.Fatal("different final linked declaration file digest")}
  for _,r:=range f.Ranges{
   if r.GoFile!="seed/value.go"||r.GoSHA256!=typedIRManualDigest([]byte(rgOwnedStringLinkedLibrary))||
      r.Ownership!=typedIRRustDiagnosticGeneratedBody||r.GoStart<0||r.GoEnd>len(rgOwnedStringLinkedLibrary)||r.GoStart>=r.GoEnd||
      r.Start<0||r.End>len(body)||r.Start>=r.End{t.Fatal("different actual final owned string range",r)}
   goBody:=rgOwnedStringLinkedLibrary[r.GoStart:r.GoEnd]
   rustBody:=string(body[r.Start:r.End])
   name:=""
   for f:=range want{if strings.HasPrefix(goBody,"func "+f+"("){name=f;break}}
   if name==""||seen[name]||strings.Count(rustBody,"std::mem::take(&mut ")!=want[name]||
      !strings.Contains(r.DeclarationID,"#"+name){t.Fatal("different exact original/physical selected rows",name,r)}
   seen[name]=true
  }
 }
 if len(seen)!=len(want){t.Fatal("incomplete actual final owner row census",seen)}
}
