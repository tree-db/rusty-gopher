package compiler

import (
 "bytes"
 "context"
 "encoding/json"
 "go/types"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "runtime"
 "strings"
 "testing"
 "time"
)

const typedIRPointerAddressNeutral = `package main
import "fmt"
type Pair[T any] struct{ Left,Right T }
func report[T ~int](record *Pair[T]){
 a:=&record.Left
 alias:=&record.Left
 other:=&record.Right
 var nilPointer *T
 fmt.Printf("same=%t distinct=%t left=%p alias=%p right=%p nil=%p\n",a==alias,a!=other,a,alias,&record.Right,nilPointer)
}
func main(){ record:=Pair[int]{7,9};report(&record) }
`

// Actual lower-case hexadecimal process-local addresses are not a
// native-versus-Rust numerical byte oracle. Compare the exact non-address
// bytes and the actual within-process alias relations, including nil.
func typedIRPointerAddressOutput(raw []byte)bool{
 matches:=regexp.MustCompile(`^same=true distinct=true left=(0x[1-9a-f][0-9a-f]{0,15}) alias=(0x[1-9a-f][0-9a-f]{0,15}) right=(0x[1-9a-f][0-9a-f]{0,15}) nil=0x0\n$`).FindSubmatch(raw)
 return len(matches)==4&&bytes.Equal(matches[1],matches[2])&&!bytes.Equal(matches[1],matches[3])
}

func TestTypedIRBarePointerAddressActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRPointerAddressNeutral)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("actual ordinary pointer diagnostic source",err)}
 var f *IRFunction;var first IRPlaceID;var pointer types.Type
 hits:=0
 for site,pieces:=range q.fmtPieces{
  d,err:=q.nativeFmtDomainCensus(site.fn);if err!=nil{t.Fatal(err)}
  values,err:=d.packedValues(site.pack);if err!=nil{t.Fatal(err)}
  for _,piece:=range pieces{
   if piece.index<0||piece.spec.verb!='p'{continue}
   box:=d.defs[values[piece.index]]
   if box.Op!=IRBox||len(box.Inputs)!=1{t.Fatal("different actual pointer diagnostic box")}
   typ,err:=irInterfaceValueType(p,site.fn,box.Inputs[0]);if err!=nil{t.Fatal(err)}
   demanded,e:=q.fmtPointerAddressDemand(p,typ);if e!=nil||!demanded{t.Fatal("actual finalized pointer diagnostic demand",e)}
   hits++
   if first==0{
    op:=d.defs[box.Inputs[0]]
    if op.Op!=IRLoad||len(op.Places)!=1{t.Fatal("different actual local pointer sample")}
    f,first,pointer=site.fn,op.Places[0],typ
   }
  }
 }
 if hits!=4||f==nil||first==0{t.Fatal("different actual pointer diagnostic site roster",hits)}
 a:=f.Places[first]
 var b IRPlace
 for _,place:=range f.Places[1:]{
  if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||place.Type!=a.Type{continue}
  if obj,ok:=p.Symbols[place.Symbol].Object.(*types.Var);ok&&obj.Name()=="other"{b=place}
 }
 if a.Kind!=IRPlaceSymbol||b.Kind!=IRPlaceSymbol||b.Symbol==0||a.Symbol==b.Symbol||a.Type!=b.Type{t.Fatal("different actual distinct same-type pointer local controls")}
 // Retarget only the actual source pointer Place to the distinct
 // same-typed local, retaining the format, all spans and SSA IDs.
 // The ordinary verifier must still accept the copied physical IR.
 f.Places[first].Symbol=b.Symbol
 if err:=verifyTypedIR(p);err!=nil{f.Places[first]=a;t.Fatal("same-type pointer sample control is not ordinary-valid",err)}
 admitted,e:=q.fmtPointerAddressDemand(p,pointer)
 f.Places[first]=a
 if e==nil||admitted{t.Fatal("retargeted actual pointer sample gained diagnostic authority")}
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("restored actual pointer source",err)}
 if got,e:=q.fmtPointerAddressDemand(p,pointer);e!=nil||!got{t.Fatal("restored actual pointer demand",e)}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual exact pointer diagnostic Rust emission",err)}
 main:=p.Compiler.files["src/go/main.rs"]
 if !bytes.Contains(main,[]byte(".diagnostic_address_bytes()"))||!bytes.Contains(main,[]byte("spec.bare_pointer_address()"))||
  !bytes.Contains(main,[]byte("crate::go_fmt_scalar::print_discard(")){t.Fatal("missing actual checked pointer diagnostic emitter")}
 // Same source literal format cannot authorize a computed address
 // string or a type outside the exact concrete ordinary pointer leaf.
 for _,row:=range []struct{name,body string}{
  {"flags",`a:=new(int);fmt.Printf("%#p",a)`},
  {"width",`a:=new(int);fmt.Printf("%20p",a)`},
  {"true-nil",`fmt.Printf("%p",nil)`},
  {"zero-size",`a:=new(struct{});fmt.Printf("%p",a)`},
  {"stored-string",`a:=new(int);s:=fmt.Sprintf("%p",a);println(s)`},
  {"forwarded-interface",`a:=new(int);var v any=a;fmt.Printf("%p",v)`},
 }{
  t.Run(row.name,func(t *testing.T){
   negative:=readableStraightActualSource(t,"package main\nimport \"fmt\"\nfunc main(){"+row.body+"}\n")
   if _,_,e:=typedIRErrorsJoinPrepareOrdinary(negative);e==nil{t.Fatal("unsupported adjacent pointer diagnostic acquired proof")}
  })
 }
 // At the ordinary formatter stage the sole actual terminal Sprintf
 // consumer is known; this is not a whole imported panic-owner grant.
 terminal:=readableStraightActualSource(t,`package main
import "fmt"
func main(){ x:=1;p:=&x;panic(fmt.Sprintf("pointer %p",p)) }
`)
 terminalQ,_,err:=typedIRErrorsJoinPrepareOrdinary(terminal)
 if err!=nil||terminalQ==nil{t.Fatal("actual direct terminal pointer diagnostic source proof",err)}
}

func TestTypedIRBarePointerAddressNativeRust(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned ordinary Linux toolchain")}
 need:=func(name string)string{
  t.Helper();path,e:=exec.LookPath(name);if e!=nil{
   if os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"{t.Fatal("required native/Rust qualification tool",name,e)}
   t.Skip("optional native/Rust qualification tool",name)
  }
  path,e=filepath.Abs(path);if e!=nil{t.Fatal(e)};return path
 }
 pinned:="1.93.1-x86_64-unknown-linux-gnu"
 rustup:=need("rustup")
 listing,e:=exec.Command(rustup,"toolchain","list").CombinedOutput()
 if e!=nil{t.Fatal("actual Rust toolchain inventory",e,string(listing))}
 found:=false
 for _,line:=range strings.Split(string(listing),"\n"){fields:=strings.Fields(line);if len(fields)>0&&fields[0]==pinned{found=true}}
 if !found{
  if os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"{t.Fatal("required exact pinned Rust compiler absent")}
  t.Skip("optional exact pinned Rust compiler absent")
 }
 rustTool:=func(name string)string{
  t.Helper();raw,e:=exec.Command(rustup,"which","--toolchain",pinned,name).Output()
  if e!=nil{t.Fatal(e)}
  path,e:=filepath.EvalSymlinks(strings.TrimSpace(string(raw)));if e!=nil||!filepath.IsAbs(path){t.Fatal("actual pinned tool path",name,e)}
  return path
 }
 cargo,rustc:=rustTool("cargo"),rustTool("rustc")
 version,e:=exec.Command(rustc,"-vV").Output()
 if e!=nil||!bytes.Contains(version,[]byte("release: 1.93.1\n"))||!bytes.Contains(version,[]byte("host: x86_64-unknown-linux-gnu\n")){t.Fatal("actual exact pinned Rust compiler",e,string(version))}
 root,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil||!filepath.IsAbs(root){t.Fatal(e)}
 input,tools,home,empty,tmp,cargoHome:=filepath.Join(root,"input"),filepath.Join(root,"tools"),filepath.Join(root,"home"),filepath.Join(root,"empty"),filepath.Join(root,"tmp"),filepath.Join(root,"cargo-home")
 for _,path:=range []string{input,tools,home,empty,tmp,cargoHome}{if e:=os.Mkdir(path,0700);e!=nil{t.Fatal(e)}}
 for _,name:=range []string{"cc","gcc","ld","as","ar","ranlib","strip","objcopy"}{if e:=os.Symlink(need(name),filepath.Join(tools,name));e!=nil{t.Fatal(e)}}
 if _,e:=os.Lstat(filepath.Join(tools,"go"));!os.IsNotExist(e){t.Fatal("Go present in Rust linker path")}
 inputs:=map[string]string{"go.mod":"module example.test/pointer-address\n\ngo 1.23\n","main.go":typedIRPointerAddressNeutral}
 for name,raw:=range inputs{if e:=os.WriteFile(filepath.Join(input,name),[]byte(raw),0600);e!=nil{t.Fatal(e)}}
 for _,readable:=range []bool{false,true}{
  label:="default";if readable{label="readable"}
  generated:=filepath.Join(root,label)
  if readable{
   if status:=runTypedIRWithOrdinaryResourcesLayout(input,".",generated,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",true,true);status!=0{t.Fatal("actual readable pointer diagnostic source",status)}
  }else if status:=runTypedIR(input,".",generated,"none","","omit");status!=0{t.Fatal("actual default pointer diagnostic source",status)}
  raw,e:=os.ReadFile(filepath.Join(generated,"src","go","main.rs"))
  if e!=nil||!bytes.Contains(raw,[]byte(".diagnostic_address_bytes()")){t.Fatal("actual generated pointer diagnostic counterpart",e)}
 }
 goTool:=need("go")
 native:=filepath.Join(root,"native")
 goEnv:=append(os.Environ(),"GOENV=off","GOTOOLCHAIN=local","GOWORK=off","GOPROXY=off","GOSUMDB=off","GOFLAGS=","GOEXPERIMENT=","GOOS=linux","GOARCH=amd64","GOAMD64=v1","CGO_ENABLED=0")
 build:=exec.Command(goTool,"build","-mod=readonly","-buildvcs=false","-o",native,".")
 build.Dir=input;build.Env=goEnv
 if raw,e:=build.CombinedOutput();e!=nil{t.Fatal("actual native diagnostic build",e,string(raw))}
 observe:=func(bin string){
  t.Helper();ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second);defer cancel()
  cmd:=exec.CommandContext(ctx,bin);cmd.Env=[]string{"PATH="+empty,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C"}
  var out,errOut bytes.Buffer;cmd.Stdout=&out;cmd.Stderr=&errOut
  if e:=cmd.Run();e!=nil||ctx.Err()!=nil||errOut.Len()!=0||!typedIRPointerAddressOutput(out.Bytes()){t.Fatalf("actual pointer diagnostic %s: %v %q %q",bin,e,out.Bytes(),errOut.Bytes())}
  t.Logf("actual raw pointer diagnostic %s: %s",bin,out.Bytes())
 }
 observe(native)
 for _,readable:=range []bool{false,true}{
  label:="default";if readable{label="readable"}
  generated:=filepath.Join(root,label)
  source:=filepath.Join(generated,"src","go","main.rs")
  for _,mode:=range []string{"debug","release"}{
   target:=filepath.Join(root,label+"-"+mode)
   manifest:=filepath.Join(generated,"Cargo.toml")
   args:=[]string{"build","--manifest-path",manifest,"--target-dir",target,"--locked","--offline","--message-format=json"}
   if mode=="release"{args=append(args,"--release")}
   cmd:=exec.Command(cargo,args...);cmd.Dir=generated;cmd.Env=[]string{"PATH="+tools,"HOME="+home,"TMPDIR="+tmp,"CARGO_HOME="+cargoHome,"RUSTC="+rustc,"LC_ALL=C"}
   var output,errOut bytes.Buffer;cmd.Stdout=&output;cmd.Stderr=&errOut
   if e:=cmd.Run();e!=nil{t.Fatalf("actual %s %s Go-free Cargo build: %v %s %s",label,mode,e,errOut.Bytes(),output.Bytes())}
   binaries:=map[string]bool{}
   for _,line:=range bytes.Split(output.Bytes(),[]byte{'\n'}){
    if len(line)==0{continue}
    var row struct{Reason string `json:"reason"`;Manifest string `json:"manifest_path"`;Executable string `json:"executable"`;Target struct{Kind []string `json:"kind"`} `json:"target"`}
    if e:=json.Unmarshal(line,&row);e!=nil{t.Fatal(e)}
    if row.Reason!="compiler-artifact"||row.Executable==""{continue}
    for _,kind:=range row.Target.Kind{if kind=="bin"{
     if row.Manifest!=manifest||filepath.Dir(row.Executable)!=filepath.Join(target,mode){t.Fatal("different actual linked binary",row)}
     binaries[row.Executable]=true
    }}
   }
   if len(binaries)!=1{t.Fatal("different actual binary inventory",binaries)}
   for binary:=range binaries{
    dep,e:=os.ReadFile(binary+".d");if e!=nil{t.Fatal(e)}
    has,e:=typedIRBitsDepInfoHasMain(dep,generated,binary,source);if e!=nil||!has{t.Fatal("actual linked counterpart absent",e)}
    observe(binary)
   }
  }
 }
 for name,want:=range inputs{raw,e:=os.ReadFile(filepath.Join(input,name));if e!=nil||string(raw)!=want{t.Fatal("actual original pointer source changed",name,e)}}
}
