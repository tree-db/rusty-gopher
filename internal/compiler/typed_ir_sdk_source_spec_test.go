package compiler

import (
 "bytes"
 "context"
 "encoding/json"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
 "time"
)

const typedIRSDKSourceSpecUTF16Scalar=`package main

import "unicode/utf16"

func main() {
    values := []rune{-1, 0, 65, 0xd7ff, 0xd800, 0xdfff, 0xe000, 0xffff, 0x10000, 0x1f600, 0x10ffff, 0x110000}
    for _, r := range values {
        a, b := utf16.EncodeRune(r)
        println(r, utf16.IsSurrogate(r), utf16.RuneLen(r), a, b)
    }
    pairs := [][2]rune{{0xd800, 0xdc00}, {0xdbff, 0xdfff}, {0xd800, 65}, {0xdc00, 0xd800}, {-1, 0xdc00}, {0xd800, 0x110000}}
    for _, p := range pairs {
        println(p[0], p[1], utf16.DecodeRune(p[0], p[1]))
    }
}
`
const typedIRSDKSourceSpecCmpScalar=`package main

import "cmp"

func main() {
    println(cmp.Less(-2, 3), cmp.Compare(3, -2), cmp.Compare(2, 2))
    println(cmp.Less("a", "b"), cmp.Compare("b", "a"), cmp.Compare("x", "x"))
    var z float64
    n := z/z
    println(cmp.Compare(n, 1.0), cmp.Compare(1.0, n), cmp.Less(n, n), cmp.Compare(z, -z))
}
`
const typedIRSDKSourceSpecUTF16All=`package main

import "unicode/utf16"

func main() {
    values := []rune{-1,0,65,0xd7ff,0xd800,0xdfff,0xe000,0xffff,0x10000,0x1f600,0x10ffff,0x110000}
    for _, r := range values {
        a,b := utf16.EncodeRune(r)
        println(r,utf16.IsSurrogate(r),utf16.RuneLen(r),a,b)
    }
    println(utf16.DecodeRune(0xd800,0xdc00),utf16.DecodeRune(0xdbff,0xdfff),utf16.DecodeRune(0xd800,65),utf16.DecodeRune(0xdc00,0xd800))
    words := utf16.Encode(values)
    println(len(words),cap(words),words==nil)
    for _, w := range words { println(w) }
    bad := []uint16{0xd800,0xdc00,0xd800,65,0xdc00,0xdbff,0xdfff,0xffff}
    decoded := utf16.Decode(bad)
    println(len(decoded),cap(decoded),decoded==nil)
    for _, r := range decoded { println(r) }
    var nilRunes []rune
    var nilWords []uint16
    e := utf16.Encode(nilRunes)
    d := utf16.Decode(nilWords)
    println(e==nil,len(e),cap(e),d==nil,len(d),cap(d))
    base := make([]uint16,1,8)
    base[0]=7
    view:=base[:cap(base)]
    extended:=utf16.AppendRune(base,0x1f600)
    extended=utf16.AppendRune(extended,-1)
    println(len(extended),cap(extended),view[0],view[1],view[2],view[3])
    extended[0]=9
    println(base[0],view[0])
    small:=[]uint16{12}
    grown:=utf16.AppendRune(small,0x10000)
    grown[0]=33
    println(len(grown),small[0],grown[0],grown[1],grown[2])
}
`

// Exact measured complete ordinary input programs. No fixture-specific
// admission in the compiler; real Run flag parsing and output transaction.
func TestTypedIRSDKSourceSpecCLIChild(t *testing.T){
 if os.Getenv("RG_SDK_SOURCE_SPEC_CLI_CHILD")!="1"{return}
 for j,arg:=range os.Args{if arg=="--"{os.Args=append([]string{"go2rust"},os.Args[j+1:]...);os.Exit(Run())}}
 t.Fatal("missing actual SDK source spec CLI arguments")
}

func TestTypedIRSDKSourceSpecCLI(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 binary,e:=os.Executable();if e!=nil{t.Fatal(e)}
 type corpus struct{key,module,source,digest,version string;sourceBytes int}
 cases:=[]corpus{
  {"unicode/utf16","example.test/utf16-scalar",typedIRSDKSourceSpecUTF16Scalar,"1cb673be712d86294ea3bd1a940106605e106b1775ccad55355169e7eeded8ab","1.26.0",521},
  {"cmp","example.test/private-sdk-cmp",typedIRSDKSourceSpecCmpScalar,"80f2e7b8c77bb1a03a14bbb525ae2cf4e521bc0f7cc3fde8be029bc637dc051d","1.26.0",311},
  {"container/list","example.invalid/list-owner",typedIRPrivateSDKNominalCaller,"bb534a875e622adda7a5485bc571e16f269eeeea8694fd4559665de3a50cbe40","1.26.3",577},
 }
 writeInput:=func(t *testing.T,root,module,source string,versions ...string)string{
  t.Helper();version:="1.26.0";if len(versions)>1{t.Fatal("different fixture module version")};if len(versions)==1{version=versions[0]};dir:=filepath.Join(root,"source");if err:=os.Mkdir(dir,0700);err!=nil{t.Fatal(err)}
  for k,v:=range map[string]string{"go.mod":"module "+module+"\n\ngo "+version+"\n","main.go":source}{if err:=os.WriteFile(filepath.Join(dir,k),[]byte(v),0600);err!=nil{t.Fatal(err)}}
  t.Cleanup(func(){for k,v:=range map[string]string{"go.mod":"module "+module+"\n\ngo "+version+"\n","main.go":source}{raw,err:=os.ReadFile(filepath.Join(dir,k));if err!=nil||string(raw)!=v{t.Fatal("different actual user input inverse",k,err)}}})
  return dir
 }
 run:=func(t *testing.T,dir,out,layout,selection string,extra ...string)(int,[]byte,[]byte){
  t.Helper();args:=[]string{"-test.run=^TestTypedIRSDKSourceSpecCLIChild$","--","translate","--source",dir,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out}
  if layout!="default"{args=append(args,"--rust-layout",layout)}
  if selection!=""{args=append(args,"--sdk-source-spec",selection)}
  args=append(args,extra...)
  ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second);defer cancel()
  cmd:=exec.CommandContext(ctx,binary,args...);cmd.Dir=dir;cmd.Env=append(os.Environ(),"RG_SDK_SOURCE_SPEC_CLI_CHILD=1")
  var stdout,stderr bytes.Buffer;cmd.Stdout=&stdout;cmd.Stderr=&stderr
  status:=0;if err:=cmd.Run();err!=nil{exit,ok:=err.(*exec.ExitError);if !ok||ctx.Err()!=nil{t.Fatal("actual CLI execution error",err,ctx.Err())};status=exit.ExitCode()}
  return status,stdout.Bytes(),stderr.Bytes()
 }
 requireRefusal:=func(t *testing.T,out string,status int,stdout,stderr []byte,code,detail string){
  t.Helper();var r Reject
  if status!=2||len(stdout)!=0||json.Unmarshal(stderr,&r)!=nil||r.Code!=code||!strings.Contains(r.Detail,detail){t.Fatalf("different scoped refusal status=%d stdout=%q stderr=%q",status,stdout,stderr)}
  if _,err:=os.Lstat(out);!os.IsNotExist(err){t.Fatal("refusal published output",out,err)}
  t.Logf("actual refusal %s %s:%d:%d %s",r.Code,r.Path,r.Line,r.Column,r.Detail)
 }
 for _,row:=range cases{t.Run(strings.ReplaceAll(row.key,"/","-"),func(t *testing.T){
  if len(row.source)!=row.sourceBytes||typedIRManualDigest([]byte(row.source))!=row.digest{t.Fatal("different historical complete scalar input")}
  spec,ok:=typedIRPureSDKSpecForKey(row.key);if !ok{t.Fatal("missing immutable SDK corpus")}
  root:=t.TempDir();dir:=writeInput(t,root,row.module,row.source,row.version)
  selection:="go1.26.3-linux-amd64-v1/"+row.key
  p,err:=loadTypedIRWithPrivateSDKSourceSpecDiagnostic(dir,".","omit","","","",false,nil,"","",false,nil,false,nil,row.key)
  if err!=nil||p==nil||p.pureSDKDiagnostic==nil{t.Fatal("actual source adoption failed",err)}
  s:=p.pureSDKDiagnostic
  q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||stock==nil||verifyTypedIR(p)!=nil||s.checkProgram(p)!=nil{t.Fatal("actual ordinary source verification failed",err)}
  opaque,err:=q.actualStockPackage(row.key);if err!=nil||opaque!=nil||p.StockPaths[row.key]{t.Fatal("dual opaque SDK owner",err)}
  if row.key=="cmp"&&(stock.order==nil||stock.order.stock!=nil||len(stock.order.calls)!=0||len(stock.order.usedBy)!=0){t.Fatal("old stock_order must be inactive only in selected source route")}
  if row.key=="container/list"{
   if s.nominalProof==nil||s.nominalProof.roots!=2||s.nominalProof.fields!=6||s.nominalProof.methods!=22||s.nominalProof.functions!=1||s.nominalProof.rows!=89{t.Fatal("different actual nominal selected-source certificate")}
   ordinary,err:=loadTypedIR(dir,".","omit");if err!=nil||ordinary==nil||ordinary.pureSDKDiagnostic!=nil||!ordinary.StockPaths[row.key]{t.Fatal("ordinary list route must not adopt explicit selected source",err)}
  }
  oldMeta:=p.StockProfile.packages[row.key];badMeta:=oldMeta;badMeta.DepOnly=false;p.StockProfile.packages[row.key]=badMeta
  if s.checkProgram(p)==nil{t.Fatal("accepted copied SDK metadata mutation")};p.StockProfile.packages[row.key]=oldMeta
  oldCGO:=s.checkedCGO;s.checkedCGO="1";if s.checkProgram(p)==nil{t.Fatal("accepted copied profile mutation")};s.checkedCGO=oldCGO
  if s.checkProgram(p)!=nil{t.Fatal("actual restored SDK source/profile rejected")}
  // No attempted output under the actual SDK; validate without filesystem writes.
  if _,err=s.publicOutput(p,filepath.Join(filepath.Dir(s.sdkRoot),"__go2rust_invalid_output__"));err==nil{t.Fatal("SDK-root output permitted")}
  for _,layout:=range []string{"default","readable"}{t.Run(layout,func(t *testing.T){
   out:=filepath.Join(root,"out-"+layout)
   status,stdout,stderr:=run(t,dir,out,layout,selection)
   if status!=0||string(stdout)!="typed-ir: generated 2 Go source counterparts\n"||len(stderr)!=0{t.Fatalf("actual SDK CLI source failed %d stdout=%q stderr=%q",status,stdout,stderr)}
   read:=func(name string)[]byte{t.Helper();raw,err:=os.ReadFile(filepath.Join(out,filepath.FromSlash(name)));if err!=nil||len(raw)==0{t.Fatal("missing actual emitted source",name,err)};return raw}
   var receipt typedIRSDKSourceSpecReceipt
   virtual:="__go2rust_sdk__/"+row.key+"/"+spec.file
   rust:="src/go/"+strings.TrimSuffix(virtual,".go")+".rs"
   if err=json.Unmarshal(read(typedIRSDKSourceSpecReceiptPath),&receipt);err!=nil||receipt.Schema!="go2rust-sdk-source-spec/v1"||receipt.Selection!=selection||receipt.Package!=row.key||receipt.Language!="1.26"||receipt.GoVersion!="go1.26.3"||receipt.GOOS!="linux"||receipt.GOARCH!="amd64"||receipt.GOAMD64!="v1"||receipt.CGOEnabled!="0"||receipt.GoSource!=virtual||receipt.RustSource!=rust||receipt.SourceSHA256!=spec.digest||receipt.SourceBytes!=spec.bytes||receipt.PackageID==0||receipt.FileID==0{t.Fatal("different actual emitted SDK receipt",receipt,err)}
   var manifest struct{Schema,Backend string;Files []Entry}
   if json.Unmarshal(read("go2rust-manifest.json"),&manifest)!=nil||manifest.Schema!="go2rust-manifest/v1"||manifest.Backend!="typed-ir"||len(manifest.Files)!=2{t.Fatal("different actual source manifest")}
   want:=map[string][3]string{virtual:{row.key,rust,spec.digest},"main.go":{row.module,"src/go/main.rs",row.digest}}
   for _,entry:=range manifest.Files{w,ok:=want[entry.Go];if !ok||entry.Package!=w[0]||entry.Rust!=w[1]||entry.SHA256!=w[2]||entry.Role!="production"{t.Fatal("different actual SDK counterpart",entry)};read(entry.Rust);delete(want,entry.Go)}
   if len(want)!=0||!bytes.Equal(read("LICENSE-Go"),go1263License)||!bytes.Equal(read("PATENTS-Go"),go1263Patents){t.Fatal("missing authentic counterpart/license")}
   t.Logf("actual %s SDK counterpart %s SHA=%s",layout,rust,typedIRManualDigest(read(rust)))
   old:=filepath.Join(root,"old-"+layout)
   status,stdout,stderr=run(t,dir,old,layout,"")
   if row.key=="cmp"{
    if status!=0||string(stdout)!="typed-ir: generated 1 Go source counterparts\n"||len(stderr)!=0{t.Fatalf("ordinary stock cmp control failed %d %q %q",status,stdout,stderr)}
    for _,name:=range []string{typedIRSDKSourceSpecReceiptPath,"src/go/__go2rust_sdk__"}{if _,err=os.Lstat(filepath.Join(old,name));!os.IsNotExist(err){t.Fatal("ordinary route unexpectedly adopted SDK source",name)}}
   }else if row.key=="unicode/utf16"{requireRefusal(t,old,status,stdout,stderr,"typed-ir-unsupported","typed-ir external package initialization not yet lowered: unicode/utf16")
   }else{
    // The exact old no-flag boundary for this full caller has not been emitted in the historical source graph diagnostic. Preserve the actual no-adoption route, and report its result without guessing a specific first refusal.
    if status==0{if string(stdout)!="typed-ir: generated 1 Go source counterparts\n"||len(stderr)!=0{t.Fatal("different ordinary list source result")};for _,name:=range []string{typedIRSDKSourceSpecReceiptPath,"src/go/__go2rust_sdk__"}{if _,err=os.Lstat(filepath.Join(old,name));!os.IsNotExist(err){t.Fatal("ordinary list unexpectedly adopted SDK source",name)}}
    }else{var refusal Reject;if status!=2||len(stdout)!=0||json.Unmarshal(stderr,&refusal)!=nil||refusal.Code!="typed-ir-unsupported"||refusal.Detail==""{t.Fatalf("different ordinary list source refusal %d %q %q",status,stdout,stderr)};requireRefusal(t,old,status,stdout,stderr,refusal.Code,refusal.Detail)}
    t.Logf("actual ordinary no-key list source status=%d",status)
   }
  })}
 })}

 t.Run("frozen-persisted-profile",func(t *testing.T){
  root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(root){t.Fatal("canonical synthetic GOENV root",err)}
  realGo,err:=exec.LookPath("go");if err!=nil{t.Fatal(err)}
  realGo,err=filepath.Abs(realGo);if err!=nil{t.Fatal(err)}
  dir:=writeInput(t,root,"example.test/sdk-frozen-goenv","package main\nimport \"cmp\"\nfunc main(){println(cmp.Less(selectedProfile(),2))}\n")
  const v1Source="//go:build amd64.v1 && !amd64.v2 && !cgo\n\npackage main\nfunc selectedProfile() int {return 1}\n"
  const changedSource="//go:build amd64.v2 || cgo\n\npackage main\nfunc selectedProfile() int {return 2}\n"
  variants:=map[string]string{"profile_v1.go":v1Source,"profile_changed.go":changedSource}
  for name,source:=range variants{if err=os.WriteFile(filepath.Join(dir,name),[]byte(source),0600);err!=nil{t.Fatal(err)}}
  // Only this synthetic configuration is changed; never the user's
  // ambient persisted Go configuration or SDK files.
  config:=filepath.Join(root,"goenv")
  marker:=filepath.Join(root,"probe-changed")
  listReceipt:=filepath.Join(root,"list-profile")
  const original="GOAMD64=v1\nCGO_ENABLED=0\n"
  const changed="GOAMD64=v2\nCGO_ENABLED=1\n"
  if err=os.WriteFile(config,[]byte(original),0600);err!=nil{t.Fatal(err)}
  t.Setenv("GOENV",config)
  t.Setenv("GOAMD64","")
  t.Setenv("CGO_ENABLED","")
  // Explicitly prove the intended persisted values are effective before
  // introducing the wrapper that changes them after the actual probe.
  probe:=exec.Command(realGo,"env","GOAMD64","CGO_ENABLED");probe.Dir=dir
  initial,err:=probe.Output();if err!=nil||string(initial)!="v1\n0\n"{t.Fatal("different synthetic persisted profile before probe",string(initial),err)}
  wrapperDir:=filepath.Join(root,"bin");if err=os.Mkdir(wrapperDir,0700);err!=nil{t.Fatal(err)}
  const script=`#!/bin/sh
set -eu
umask 077
if [ "${1-}" = env ] && [ "${2-}" = -json ] && [ ! -e "$RG_SDK_FREEZE_MARKER" ]; then
    "$RG_SDK_FREEZE_REAL_GO" "$@"
    printf 'GOAMD64=v2\nCGO_ENABLED=1\n' > "$RG_SDK_FREEZE_CONFIG"
    printf 'after-probe\n' > "$RG_SDK_FREEZE_MARKER"
    exit 0
fi
if [ "${1-}" = list ] && [ ! -e "$RG_SDK_FREEZE_LIST_RECEIPT" ]; then
    printf '%s\n%s\n%s\n' "${GOENV-}" "${GOAMD64-}" "${CGO_ENABLED-}" > "$RG_SDK_FREEZE_LIST_RECEIPT"
fi
exec "$RG_SDK_FREEZE_REAL_GO" "$@"
`
  if err=os.WriteFile(filepath.Join(wrapperDir,"go"),[]byte(script),0700);err!=nil{t.Fatal(err)}
  t.Setenv("RG_SDK_FREEZE_REAL_GO",realGo)
  t.Setenv("RG_SDK_FREEZE_CONFIG",config)
  t.Setenv("RG_SDK_FREEZE_MARKER",marker)
  t.Setenv("RG_SDK_FREEZE_LIST_RECEIPT",listReceipt)
  t.Setenv("PATH",wrapperDir+string(os.PathListSeparator)+os.Getenv("PATH"))
  p,err:=loadTypedIRWithPrivateSDKSourceSpecDiagnostic(dir,".","omit","","","",false,nil,"","",false,nil,false,nil,"cmp")
  if err!=nil||p==nil||p.pureSDKDiagnostic==nil||p.StockProfile==nil{t.Fatal("actual selected SDK loader after synthetic persisted profile change",err)}
  if p.StockProfile.GoAMD64!="v1"||p.pureSDKDiagnostic.checkedCGO!="0"||p.pureSDKDiagnostic.checkProgram(p)!=nil{t.Fatal("different actual SDK profile receipt after source selection")}
  read:=func(path string)string{t.Helper();info,e:=os.Lstat(path);if e!=nil||!info.Mode().IsRegular(){t.Fatal("different synthetic GOENV observation file",path,e)};raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};return string(raw)}
  if read(marker)!="after-probe\n"||read(config)!=changed{t.Fatal("synthetic persisted change not actually observed")}
  receipt:=strings.Split(strings.TrimSuffix(read(listReceipt),"\n"),"\n")
  if len(receipt)!=3||receipt[0]==config||!filepath.IsAbs(receipt[0])||receipt[1]!="v1"||receipt[2]!="0"{t.Fatal("actual go list did not use the frozen probed profile",receipt)}
  if _,e:=os.Lstat(receipt[0]);!os.IsNotExist(e){t.Fatal("frozen GOENV copy not removed",e)}
  versionFiles:=0
  for _,file:=range p.Files[1:]{
   switch file.Path{
   case "profile_v1.go":
    if file.Physical!=filepath.Join(dir,"profile_v1.go")||string(file.Source)!=v1Source{t.Fatal("different actual selected v1/cgo-off source")}
    versionFiles++
   case "profile_changed.go":t.Fatal("actual source list selected changed v2/cgo-on file")
   }
  }
  if versionFiles!=1{t.Fatal("missing actual selected v1/cgo-off variant")}
  for name,source:=range variants{if read(filepath.Join(dir,name))!=source{t.Fatal("different synthetic variant input inverse",name)}}
  t.Log("actual synthetic GOENV changed after probe; frozen list selected only original amd64.v1/cgo-off source; frozen config removed")
 })
 t.Run("refusals",func(t *testing.T){
  root:=t.TempDir();dir:=writeInput(t,root,"example.test/private-sdk-cmp",typedIRSDKSourceSpecCmpScalar)
  const key="go1.26.3-linux-amd64-v1/cmp"
  for _,row:=range []struct{name,selection,detail string;extra []string}{
   {"empty","","exactly one known nonempty",[]string{"--sdk-source-spec",""}},
   {"unknown","go1.26.3-linux-amd64-v1/not-registered","exactly one known nonempty",nil},
   {"private-fixed-utf8","go1.26.3-linux-amd64-v1/unicode/utf8","exactly one known nonempty",nil},
   {"absent-nominal-list","go1.26.3-linux-amd64-v1/container/list","different selected private SDK corpus metadata",nil},
   {"repeat",key,"exactly one known nonempty",[]string{"--sdk-source-spec",key}},
   {"partial-layout",key,"default or combined readable",[]string{"--rust-layout","readable-locals"}},
   {"manual-empty",key,"incompatible explicit option --manual-adapters",[]string{"--manual-adapters",""}},
   {"source-map",key,"incompatible explicit option --rust-source-map",[]string{"--rust-source-map"}},
   {"append-empty",key,"incompatible explicit option --append-profile",[]string{"--append-profile",""}},
   {"diagnostic-empty",key,"incompatible explicit option --diagnostics",[]string{"--diagnostics",""}},
   {"legacy",key,"explicit selected ordinary typed-ir",[]string{"--backend","legacy"}},
   {"unit",key,"explicit selected ordinary typed-ir",[]string{"--tests","unit"}},
   {"absent-package","go1.26.3-linux-amd64-v1/unicode/utf16","different selected private SDK corpus metadata",nil},
  }{t.Run(row.name,func(t *testing.T){out:=filepath.Join(root,row.name);status,stdout,stderr:=run(t,dir,out,"default",row.selection,row.extra...);requireRefusal(t,out,status,stdout,stderr,"typed-ir-sdk-source-spec",row.detail)})}
  t.Run("user-root-output",func(t *testing.T){out:=filepath.Join(dir,"out");status,stdout,stderr:=run(t,dir,out,"default",key);requireRefusal(t,out,status,stdout,stderr,"typed-ir-sdk-source-spec","disjoint from original source")})
  t.Run("reserved-prefix",func(t *testing.T){prefix:=filepath.Join(dir,"__go2rust_sdk__");if err:=os.Mkdir(prefix,0700);err!=nil{t.Fatal(err)};defer os.Remove(prefix);out:=filepath.Join(root,"reserved");status,stdout,stderr:=run(t,dir,out,"default",key);requireRefusal(t,out,status,stdout,stderr,"typed-ir-sdk-source-spec","logical prefix collides")})
 })
 t.Run("whole-utf16-still-heap-refusal",func(t *testing.T){
  if len(typedIRSDKSourceSpecUTF16All)!=1341||typedIRManualDigest([]byte(typedIRSDKSourceSpecUTF16All))!="240aee1f640763a304c0eb48a8c685a9f610583b017313a0c7c7231e1274bd3a"{t.Fatal("different whole UTF16 baseline")}
  root:=t.TempDir();dir:=writeInput(t,root,"example.test/readable_straight",typedIRSDKSourceSpecUTF16All)
  for _,layout:=range []string{"default","readable"}{t.Run(layout,func(t *testing.T){out:=filepath.Join(root,layout);status,stdout,stderr:=run(t,dir,out,layout,"go1.26.3-linux-amd64-v1/unicode/utf16");requireRefusal(t,out,status,stdout,stderr,"typed-ir-unsupported","append needs the authenticated Go target heap-growth profile")})}
 })
}

// Fixture-only extension of established source-first native/D/R parity.
func TestTypedIRSDKSourceSpecHostedParity(t *testing.T){
 const utf16Expected=`-1 false -1 65533 65533
0 false 1 65533 65533
65 false 1 65533 65533
55295 false 1 65533 65533
55296 true -1 65533 65533
57343 true -1 65533 65533
57344 false 1 65533 65533
65535 false 1 65533 65533
65536 false 2 55296 56320
128512 false 2 55357 56832
1114111 false 2 56319 57343
1114112 false -1 65533 65533
55296 56320 65536
56319 57343 1114111
55296 65 65533
56320 55296 65533
-1 56320 65533
55296 1114112 65533
`
 const cmpExpected="true 1 0\ntrue 1 0\n-1 1 false 0\n"
 const listExpected="0 true true\n3 true true true true\ntrue true true\ntrue 3 1\n3 true x true true true 2\n3 true x\n"
 for _,row:=range []struct{key,module,source,sourceSHA,expected,nativeSHA,version string;sourceBytes,nativeBytes int}{
  {"unicode/utf16","example.test/utf16-scalar",typedIRSDKSourceSpecUTF16Scalar,"1cb673be712d86294ea3bd1a940106605e106b1775ccad55355169e7eeded8ab",utf16Expected,"7287d8fd254d21b28e86a2250d5b0e03981b8bc02715a1e8b032443bb4fa03ca","1.26.0",521,415},
  {"cmp","example.test/private-sdk-cmp",typedIRSDKSourceSpecCmpScalar,"80f2e7b8c77bb1a03a14bbb525ae2cf4e521bc0f7cc3fde8be029bc637dc051d",cmpExpected,"c1cd1814351e38482a9be312aaf224dac22e8b01e05b014fc2880c1524c9add0","1.26.0",311,31},
  {"container/list","example.invalid/list-owner",typedIRPrivateSDKNominalCaller,"bb534a875e622adda7a5485bc571e16f269eeeea8694fd4559665de3a50cbe40",listExpected,"f2a4e60575c606ff3507d1b5f27ab4f6603b71cd6a82ef591c3c84b5ca062eec","1.26.3",577,93},
 }{for _,layout:=range []string{"default","readable"}{t.Run(strings.ReplaceAll(row.key,"/","-")+"/"+layout,func(t *testing.T){
  if len(row.source)!=row.sourceBytes||typedIRManualDigest([]byte(row.source))!=row.sourceSHA||len(row.expected)!=row.nativeBytes||typedIRManualDigest([]byte(row.expected))!=row.nativeSHA{t.Fatal("different exact previously measured SDK parity input/native oracle")}
  factory:=func(t *testing.T)typedIRNumericParityArchiveFixture{
   t.Helper()
   root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(root){t.Fatal("different canonical fresh SDK parity root",err)}
   spec,ok:=typedIRPureSDKSpecForKey(row.key);if !ok{t.Fatal("missing exact selected SDK source")}
   sdkRoot:=filepath.Join(runtime.GOROOT(),"src")
   sdkPath:=filepath.Join(sdkRoot,filepath.FromSlash(spec.path),spec.file)
   sdkRaw,err:=typedIRPureSDKDiagnosticFile(sdkRoot,sdkPath,spec.digest);if err!=nil||len(sdkRaw)!=spec.bytes{t.Fatal("different actual original selected SDK source",err)}
   inputs:=map[string][]byte{filepath.Join(root,"go.mod"):[]byte("module "+row.module+"\n\ngo "+row.version+"\n"),filepath.Join(root,"main.go"):[]byte(row.source)}
   for path,data:=range inputs{if err=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}}
   virtual:="__go2rust_sdk__/"+spec.path+"/"+spec.file
   rust:="src/go/"+strings.TrimSuffix(virtual,".go")+".rs"
   selection:="go1.26.3-linux-amd64-v1/"+row.key
   verify:=func(t *testing.T,generated string){
    t.Helper()
    live,err:=typedIRPureSDKDiagnosticFile(sdkRoot,sdkPath,spec.digest);if err!=nil||!bytes.Equal(live,sdkRaw){t.Fatal("actual original SDK source changed",err)}
    read:=func(name string)[]byte{t.Helper();path:=filepath.Join(generated,filepath.FromSlash(name));info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual regular generated SDK counterpart",name,err)};b,err:=os.ReadFile(path);if err!=nil||len(b)==0{t.Fatal("empty actual generated SDK asset",name,err)};return b}
    var receipt typedIRSDKSourceSpecReceipt
    if json.Unmarshal(read(typedIRSDKSourceSpecReceiptPath),&receipt)!=nil||receipt.Schema!="go2rust-sdk-source-spec/v1"||receipt.Selection!=selection||receipt.Package!=spec.path||receipt.Language!="1.26"||receipt.GoVersion!="go1.26.3"||receipt.GOOS!="linux"||receipt.GOARCH!="amd64"||receipt.GOAMD64!="v1"||receipt.CGOEnabled!="0"||receipt.GoSource!=virtual||receipt.RustSource!=rust||receipt.SourceSHA256!=spec.digest||receipt.SourceBytes!=spec.bytes||receipt.PackageID==0||receipt.FileID==0{t.Fatal("different actual emitted SDK receipt",receipt)}
    var manifest struct{Schema,Backend string;Files []Entry}
    if json.Unmarshal(read("go2rust-manifest.json"),&manifest)!=nil||manifest.Schema!="go2rust-manifest/v1"||manifest.Backend!="typed-ir"||len(manifest.Files)!=2{t.Fatal("different actual SDK source manifest")}
    want:=map[string][3]string{virtual:{spec.path,rust,spec.digest},"main.go":{row.module,"src/go/main.rs",row.sourceSHA}}
    for _,entry:=range manifest.Files{w,ok:=want[entry.Go];if !ok||entry.Package!=w[0]||entry.Rust!=w[1]||entry.SHA256!=w[2]||entry.Role!="production"{t.Fatal("different actual emitted SDK source counterpart",entry)};read(entry.Rust);delete(want,entry.Go)}
    if len(want)!=0||!bytes.Equal(read("LICENSE-Go"),go1263License)||!bytes.Equal(read("PATENTS-Go"),go1263Patents){t.Fatal("missing actual SDK source/license")}
    if typedIRManualDigest(read("Cargo.toml"))!="e6f2cd0034bb888ab72279fb958b1afe7825bda9e98fe93b4283a145afb190b7"||typedIRManualDigest(read("Cargo.lock"))!="b4f98944171cdf2b0dc73f188b8575003f630c29bcb2735808e9a692ea715771"{t.Fatal("different actual no-dependency SDK project")}
    t.Logf("actual %s authentic SDK counterpart %s source SHA=%s Rust SHA=%s",layout,rust,spec.digest,typedIRManualDigest(read(rust)))
   }
   return typedIRNumericParityArchiveFixture{root:root,inputs:inputs,mainRust:"src/go/main.rs",linkedRust:[]string{"src/go/main.rs",rust},verifyEmission:verify,sdkSourceSelection:selection}
  }
  expected:=row.expected
  if layout=="readable"{typedIRNumericProductionParityCheckedReadableFixtureMode(t,strings.Count(expected,"\n"),"",&expected,factory)
  }else{typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,strings.Count(expected,"\n"),"",&expected,true,factory)}
 })}}
}

// Whole actual .d roster for the selected SDK branch only; do not pin
// historical file counts against future legitimate renderer changes.
func typedIRSDKSourceSpecExactLinkedPrerequisites(t *testing.T,generated string,selected []string){
 t.Helper()
 expected:=map[string]bool{}
 err:=filepath.WalkDir(generated,func(path string,entry os.DirEntry,walkErr error)error{
  if walkErr!=nil{return walkErr}
  if entry.Type()&os.ModeSymlink!=0{t.Fatalf("unexpected generated SDK symlink %s",path)}
  if entry.IsDir(){return nil}
  info,err:=entry.Info();if err!=nil{return err};if !info.Mode().IsRegular(){t.Fatalf("nonregular generated SDK asset %s",path)}
  if strings.HasSuffix(path,".rs"){expected[path]=true}
  return nil
 })
 if err!=nil||len(expected)==0||len(selected)!=len(expected){t.Fatal("different complete actual SDK linked prerequisites",len(selected),len(expected),err)}
 for _,path:=range selected{actual,err:=filepath.EvalSymlinks(path);if err!=nil||actual!=path||!expected[path]{t.Fatal("unexpected or duplicate exact SDK linked prerequisite",path,err)};delete(expected,path)}
 if len(expected)!=0{t.Fatal("missing actual emitted Rust prerequisites",expected)}
 t.Logf("complete actual selected SDK dependency roster: %d",len(selected))
}

func typedIRSDKSourceSpecNoGoELF(t *testing.T,readelf,binary string){
 t.Helper()
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,readelf,"-W","-h","-d","-S","-s",binary)
 cmd.Env=[]string{"PATH=/usr/bin:/bin","LC_ALL=C"}
 var stdout,stderr bytes.Buffer;cmd.Stdout=&stdout;cmd.Stderr=&stderr
 if err:=cmd.Run();err!=nil||stderr.Len()!=0{t.Fatal("actual SDK ELF inspection",err,stderr.String())}
 raw:=stdout.String()
 if !strings.Contains(raw,"ELF64")||!strings.Contains(raw,"Advanced Micro Devices X86-64"){t.Fatal("different actual SDK linked ELF architecture")}
 for _,marker:=range []string{"libgo","libgccgo",".go.buildinfo",".gopclntab",".gosymtab",".note.go.buildid","runtime.main","runtime.morestack","runtime.newproc","_cgo_"}{if strings.Contains(raw,marker){t.Fatal("Go runtime marker in linked SDK ELF",marker)}}
 seen:=map[string]bool{}
 allowed:=map[string]bool{"libgcc_s.so.1":true,"libc.so.6":true,"ld-linux-x86-64.so.2":true,"libm.so.6":true}
 for _,line:=range strings.Split(raw,"\n"){if strings.Contains(line,"(NEEDED)"){
  name,ok:=strings.CutPrefix(strings.TrimSpace(strings.SplitN(line,"(NEEDED)",2)[1]),"Shared library: [");if !ok||!strings.HasSuffix(name,"]"){t.Fatal("different actual SDK ELF dynamic library row",line)}
  name=strings.TrimSuffix(name,"]");if !allowed[name]||seen[name]{t.Fatal("unexpected actual SDK ELF dynamic library",name)};seen[name]=true
 }}
 if !seen["libc.so.6"]||len(seen)!=strings.Count(raw,"(NEEDED)"){t.Fatal("different actual SDK ELF library census",seen)}
 t.Logf("actual linked SDK ELF platform libraries only: %v",seen)
}
