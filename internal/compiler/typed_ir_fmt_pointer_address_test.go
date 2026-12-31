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


const typedIRPointerAddressUnrelatedNeutral = `package main
import "fmt"
func main(){
 i:=5
 b:=true
 fmt.Printf("int=%p alias=%p bool=%p\n",&i,&i,&b)
}
`
func typedIRPointerAddressUnrelatedOutput(raw []byte)bool{
 m:=regexp.MustCompile(`^int=(0x[1-9a-f][0-9a-f]{0,15}) alias=(0x[1-9a-f][0-9a-f]{0,15}) bool=(0x[1-9a-f][0-9a-f]{0,15})\n$`).FindSubmatch(raw)
 return len(m)==4&&bytes.Equal(m[1],m[2])&&!bytes.Equal(m[1],m[3])
}

func TestTypedIRBarePointerAddressLayoutRelations(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,program string}{
  {"unrelated-scalars",typedIRPointerAddressUnrelatedNeutral},
  {"unrelated-records",`package main
import "fmt"
type first struct{ A byte; B int64 }
type second struct{ Text string; Flag bool }
func main(){a:=first{7,9};b:=second{"hello",true};fmt.Printf("%p %p",&a,&b)}
`},
  {"zero-length-field-pointer-only",`package main
import "fmt"
type record struct{ Z [0]byte; Tail int64 }
func main(){r:=record{Tail:9};x:=byte(7);fmt.Printf("%p %p",&r,&x)}
`},
  {"direct-fresh-legacy-slice-data",`package main
import "fmt"
func main(){x:=7;println([]bool{true});fmt.Printf("%p",&x)}
`},
  {"declared-fresh-legacy-slice-data",`package main
import "fmt"
func main(){x:=7;var s=[]bool{true};println(s);fmt.Printf("%p",&x)}
`},
  {"unrelated-legacy-slice-data",`package main
import "fmt"
type record struct{ Z [0]byte; Tail int64 }
func main(){r:=record{Tail:9};s:=[]bool{true};println(s);fmt.Printf("%p",&r)}
`},
  {"legacy-same-pointer",`package main
import "fmt"
func main(){x:=1;p:=&x;println(p);fmt.Printf("%p",p)}
`},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=readableStraightActualSource(t,row.program)
   q,_,e:=typedIRErrorsJoinPrepareOrdinary(p);if e!=nil||q==nil||!q.fmtPointerAddressCompatible(){t.Fatal("unrelated or same concrete address diagnostic refused",e)}
   if e:=emitTypedIR(p,q);e!=nil{t.Fatal("actual supported pointer address source emission",e)}
   if !bytes.Contains(p.Compiler.files["src/go/main.rs"],[]byte(".diagnostic_address_bytes()")){t.Fatal("missing actual address renderer")}
  })
 }
 for _,row:=range []struct{name,program string}{
  {"native-mixed-alignment",`package main
import "fmt"
type mixed struct{ A byte; B int64 }
func main(){
 m:=mixed{A:7,B:9}
 fmt.Printf("base=%p first=%p second=%p\n",&m,&m.A,&m.B)
}
`},
  {"different-format-sites",`package main
import "fmt"
type mixed struct{ A byte; B int64 }
func main(){m:=mixed{7,9};fmt.Printf("%p",&m);fmt.Printf("%p",&m.B)}
`},
  {"nested-projection",`package main
import "fmt"
type inner struct{ Small byte; Large int64 }
type outer struct{ Nested inner; End int64 }
func main(){m:=outer{inner{7,9},3};fmt.Printf("%p %p",&m,&m.Nested.Small)}
`},
  {"array-projection",`package main
import "fmt"
func main(){a:=[2]int{7,9};fmt.Printf("%p %p",&a,&a[0])}
`},
  {"existing-builtin-address",`package main
import "fmt"
type mixed struct{ A byte; B int64 }
func main(){m:=mixed{7,9};println(&m);fmt.Printf("%p",&m.A)}
`},
  {"leading-zero-length-array-slice",`package main
import "fmt"
type leading struct{ Z [0]byte; Tail int64 }
func main(){r:=leading{Tail:9};println(r.Z[:]);fmt.Printf("%p",&r)}
`},
  {"nonleading-zero-length-array-slice",`package main
import "fmt"
type nonleading struct{ Head int64; Z [0]byte; Tail int64 }
func main(){r:=nonleading{Head:7,Tail:9};println(r.Z[:]);fmt.Printf("%p",&r)}
`},
  {"nested-zero-length-array-slice",`package main
import "fmt"
type nested struct{ Z [0]byte; Tail int64 }
type record struct{ Child nested; End int64 }
func main(){r:=record{Child:nested{Tail:9},End:7};println(r.Child.Z[:]);fmt.Printf("%p",&r)}
`},
  {"leading-sibling-zero-array-slice",`package main
import "fmt"
type record struct{ Z [0]byte; Tail int64 }
func main(){r:=record{Tail:9};println(r.Z[:]);fmt.Printf("%p",&r.Tail)}
`},
  {"nonleading-sibling-zero-array-slice",`package main
import "fmt"
type record struct{ Head int64; Z [0]byte; Tail int64 }
func main(){r:=record{Head:7,Tail:9};println(r.Z[:]);fmt.Printf("%p",&r.Tail)}
`},
  {"empty-fresh-slice-data",`package main
import "fmt"
func main(){x:=7;println([]bool{});fmt.Printf("%p",&x)}
`},
  {"aliased-slice-data",`package main
import "fmt"
func main(){x:=7;s:=[]bool{true};alias:=s;println(alias);fmt.Printf("%p",&x)}
`},
  {"resliced-data",`package main
import "fmt"
func main(){x:=7;s:=[]bool{true,false};println(s[1:]);fmt.Printf("%p",&x)}
`},
  {"forwarded-slice-data",`package main
import "fmt"
func show(s []bool){println(s)}
func main(){x:=7;show([]bool{true});fmt.Printf("%p",&x)}
`},
  {"rebound-slice-data",`package main
import "fmt"
func main(){x:=7;s:=[]bool{true};s=[]bool{false};println(s);fmt.Printf("%p",&x)}
`},
  {"existing-builtin-slice-data",`package main
import "fmt"
func main(){a:=[2]int{7,9};println(a[:]);fmt.Printf("%p",&a)}
`},
  {"potential-pointer-conversion",`package main
import "fmt"
type named int
func main(){a:=named(7);b:=int(9);fmt.Printf("%p %p",&a,&b)}
`},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=readableStraightActualSource(t,row.program)
   b,e:=prepareTypedIRReachableFunctions(p)
   if e!=nil||b==nil{t.Fatal("actual adjacent function graph",e)}
   if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual adjacent source lowers before diagnostic proof",e)}
   checked:=&typedIRInterfacePlanner{program:p,familyBindings:b}
   observations,ok:=checked.fmtPointerAddressObservations()
   // The prior type-only relation is insufficient for sibling
   // zero-array views. Require actual fresh backing before admitting
   // any legacy slice-data observation together with bare %p.
   unprovedBacking:=map[string]bool{
    "leading-zero-length-array-slice":true,"nonleading-zero-length-array-slice":true,
    "nested-zero-length-array-slice":true,"existing-builtin-slice-data":true,
    "leading-sibling-zero-array-slice":true,"nonleading-sibling-zero-array-slice":true,
    "empty-fresh-slice-data":true,"aliased-slice-data":true,"resliced-data":true,
    "forwarded-slice-data":true,"rebound-slice-data":true,
   }
   if unprovedBacking[row.name]{
    if ok||checked.fmtPointerAddressCompatible(){t.Fatal("unproved legacy slice-data backing acquired mixed pointer authority",observations)}
   }else if !ok||len(observations)<2||checked.fmtPointerAddressCompatible(){
    t.Fatal("actual physical address observations did not expose a distinct potentially overlapping pair",observations)
   }
   p=readableStraightActualSource(t,row.program)
   if _,_,e:=typedIRErrorsJoinPrepareOrdinary(p);e==nil{t.Fatal("potentially overlapping distinct pointer address family acquired authority")}
  })
 }
}


func TestTypedIRBarePointerAddressCopiedCrossTypeObservation(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,`package main
import "fmt"
type mixed struct{ A byte; B int64 }
func main(){m:=mixed{7,9};parent:=&m;parent.A=8;b:=true;fmt.Printf("%p %p",&m.A,&b)}
`)
 q,_,e:=typedIRErrorsJoinPrepareOrdinary(p);if e!=nil||q==nil||!q.fmtPointerAddressCompatible(){t.Fatal("actual unrelated observations",e)}
 f:=p.Function(p.Entry);if f==nil{t.Fatal("actual entry")}
 var parent IRValueID
 var blockID IRBlockID
 parentRow:=-1
 var selected types.Type
 targetRow:=-1
 for _,block:=range f.Blocks[1:]{for at,i:=range block.Instrs{
  if i.Op==IRAddress&&len(i.Results)==1{
   actual:=typedIRMethodSiteValueType(p,f,i.Results[0]);if actual==nil{continue}
   ptr,ok:=types.Unalias(actual).(*types.Pointer);if !ok{continue}
   if _,ok:=types.Unalias(ptr.Elem()).Underlying().(*types.Struct);ok&&parent==0{parent=i.Results[0];blockID=block.ID;parentRow=at}
  }
  if i.Op==IRBox&&len(i.Inputs)==1{
   actual:=typedIRMethodSiteValueType(p,f,i.Inputs[0]);if actual==nil{continue}
   ptr,ok:=types.Unalias(actual).(*types.Pointer);if !ok{continue}
   if types.Identical(ptr.Elem(),types.Typ[types.Uint8]){selected=actual}
   if types.Identical(ptr.Elem(),types.Typ[types.Bool])&&block.ID==blockID&&at>parentRow{if targetRow>=0{t.Fatal("ambiguous actual second diagnostic")};targetRow=at}
  }
 }}
 if parent==0||blockID==0||targetRow<=parentRow||selected==nil{t.Fatal("different actual cross-type copied observation geometry")}
 row:=&f.Blocks[blockID].Instrs[targetRow];original:=row.Inputs[0]
 row.Inputs[0]=parent
 if e:=verifyTypedIR(p);e!=nil{row.Inputs[0]=original;t.Fatal("ordinary-valid copied cross-type address observation",e)}
 observations,ok:=q.fmtPointerAddressObservations()
 compatible:=q.fmtPointerAddressCompatible()
 demanded,err:=q.fmtPointerAddressDemand(p,selected)
 row.Inputs[0]=original
 if !ok||len(observations)!=2||compatible||err==nil||demanded{t.Fatal("copied actual cross-type parent acquired address authority",observations,err)}
 if e:=verifyTypedIR(p);e!=nil||!q.fmtPointerAddressCompatible(){t.Fatal("restored unrelated source",e)}
 if got,e:=q.fmtPointerAddressDemand(p,selected);e!=nil||!got{t.Fatal("restored actual diagnostic demand",e)}
}


func TestTypedIRBarePointerAddressCopiedEmptySliceDataObservation(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,`package main
import "fmt"
type record struct{ Z [0]byte; Tail int64 }
func main(){r:=record{Tail:9};empty:=r.Z[:];println(len(empty));s:=[]bool{true};println(s);fmt.Printf("%p",&r)}
`)
 q,_,e:=typedIRErrorsJoinPrepareOrdinary(p);if e!=nil||q==nil||!q.fmtPointerAddressCompatible(){t.Fatal("actual unrelated slice-data and pointer",e)}
 f:=p.Function(p.Entry);if f==nil{t.Fatal("actual entry")}
 var sample IRValueID
 var blockID IRBlockID
 sampleRow:=-1
 targetRow:=-1
 var selected types.Type
 for _,block:=range f.Blocks[1:]{for at,i:=range block.Instrs{
  if i.Op==IRLen&&len(i.Inputs)==1{
   actual:=typedIRMethodSiteValueType(p,f,i.Inputs[0]);if actual==nil{continue}
   slice,ok:=types.Unalias(actual).Underlying().(*types.Slice)
   if ok&&types.Identical(slice.Elem(),types.Typ[types.Uint8]){if sample!=0{t.Fatal("ambiguous actual empty-view sample")};sample=i.Inputs[0];blockID=block.ID;sampleRow=at}
  }
  if i.Op==IRCall&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println")&&len(i.Inputs)==1{
   actual:=typedIRMethodSiteValueType(p,f,i.Inputs[0]);if actual==nil{continue}
   slice,ok:=types.Unalias(actual).Underlying().(*types.Slice)
   if ok&&types.Identical(slice.Elem(),types.Typ[types.Bool])&&block.ID==blockID&&at>sampleRow{if targetRow>=0{t.Fatal("ambiguous actual slice diagnostic")};targetRow=at}
  }
  if i.Op==IRBox&&len(i.Inputs)==1{
   actual:=typedIRMethodSiteValueType(p,f,i.Inputs[0]);if actual==nil{continue}
   ptr,ok:=types.Unalias(actual).(*types.Pointer);if !ok{continue}
   if _,ok:=types.Unalias(ptr.Elem()).Underlying().(*types.Struct);ok{selected=actual}
  }
 }}
 if sample==0||blockID==0||targetRow<=sampleRow||selected==nil{t.Fatal("different actual copied empty slice-data observation geometry")}
 row:=&f.Blocks[blockID].Instrs[targetRow];original:=row.Inputs[0]
 row.Inputs[0]=sample
 if e:=verifyTypedIR(p);e!=nil{row.Inputs[0]=original;t.Fatal("ordinary-valid copied empty slice-data observation",e)}
 observations,ok:=q.fmtPointerAddressObservations()
 compatible:=q.fmtPointerAddressCompatible()
 demanded,err:=q.fmtPointerAddressDemand(p,selected)
 row.Inputs[0]=original
 if ok||compatible||err==nil||demanded{t.Fatal("copied actual empty-array slice-data observation acquired pointer authority",observations,err)}
 if e:=verifyTypedIR(p);e!=nil||!q.fmtPointerAddressCompatible(){t.Fatal("restored unrelated source",e)}
 if got,e:=q.fmtPointerAddressDemand(p,selected);e!=nil||!got{t.Fatal("restored actual diagnostic demand",e)}
}


func TestTypedIRBarePointerAddressNoPointerLegacySliceUntouched(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,`package main
type record struct{ Z [0]byte; Tail int64 }
func main(){r:=record{Tail:9};println(r.Z[:])}
`)
 q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil{t.Fatal("existing legacy slice-only source refused",e)}
 if e:=emitTypedIR(p,q);e!=nil{t.Fatal("existing legacy slice-only source emission",e)}
 if !bytes.Contains(p.Compiler.files["src/go/main.rs"],[]byte(".diagnostic_header_bytes()")){t.Fatal("missing existing legacy slice diagnostic")}
}

func TestTypedIRBarePointerAddressNativeRust(t *testing.T){
 t.Run("same-type-projected-aliases",func(t *testing.T){typedIRBarePointerAddressNativeRust(t,typedIRPointerAddressNeutral,typedIRPointerAddressOutput)})
 t.Run("unrelated-concrete-types",func(t *testing.T){typedIRBarePointerAddressNativeRust(t,typedIRPointerAddressUnrelatedNeutral,typedIRPointerAddressUnrelatedOutput)})
 t.Run("mixed-terminal-fatal",func(t *testing.T){
  typedIRBarePointerAddressNativeRustStatus(t,typedIRPlainPanicMixedTerminalSource("2"),2,typedIRPlainPanicMixedPointerOracle)
 })
}
func typedIRBarePointerAddressNativeRust(t *testing.T,program string,oracle func([]byte)bool){
 typedIRBarePointerAddressNativeRustStatus(t,program,0,oracle)
}
func typedIRBarePointerAddressNativeRustStatus(t *testing.T,program string,wantExit int,oracle func([]byte)bool){
 t.Helper()
 if wantExit!=0&&wantExit!=2{t.Fatal("different pointer diagnostic exit contract",wantExit)}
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
 inputs:=map[string]string{"go.mod":"module example.test/pointer-address\n\ngo 1.23\n","main.go":program}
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
  if wantExit==2{cmd.Env=append(cmd.Env,"GOTRACEBACK=none")}
  var out,errOut bytes.Buffer;cmd.Stdout=&out;cmd.Stderr=&errOut
  if wantExit==0{
   if e:=cmd.Run();e!=nil||ctx.Err()!=nil||errOut.Len()!=0||!oracle(out.Bytes()){t.Fatalf("actual pointer diagnostic %s: %v %q %q",bin,e,out.Bytes(),errOut.Bytes())}
   t.Logf("actual raw pointer diagnostic %s: %s",bin,out.Bytes())
   return
  }
  // Addresses are process-local. Each actual native or linked Rust
  // fatal observation must independently satisfy the same relation
  // oracle; never compare absolute addresses or normalize stderr.
  e:=cmd.Run()
  exit,ok:=e.(*exec.ExitError)
  if !ok||exit.ExitCode()!=2||ctx.Err()!=nil||out.Len()!=0||!oracle(errOut.Bytes()){
   t.Fatalf("actual fatal pointer diagnostic %s: %v %q %q",bin,e,out.Bytes(),errOut.Bytes())
  }
  t.Logf("actual raw fatal pointer diagnostic %s status=2 stderr=%q",bin,errOut.Bytes())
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

const typedIRPointerAddressRangeNeutral = `package main
import "fmt"
type Pair[T any] struct{ Left,Right T }
func report[T ~int](record *Pair[T], first,second []T){
 a:=&record.Left
 alias:=&record.Left
 other:=&record.Right
 total:=0
 for _,v:=range first{total+=int(v)}
 for _,v:=range second{total+=2*int(v)}
 fmt.Printf("sum=%d same=%t distinct=%t left=%p alias=%p right=%p\n",total,a==alias,a!=other,a,alias,other)
}
func main(){record:=Pair[int]{7,9};report(&record,[]int{1,2,3},[]int{4,5})}
`

func typedIRPointerAddressRangeOutput(raw []byte)bool{
 matches:=regexp.MustCompile(`^sum=24 same=true distinct=true left=(0x[1-9a-f][0-9a-f]{0,15}) alias=(0x[1-9a-f][0-9a-f]{0,15}) right=(0x[1-9a-f][0-9a-f]{0,15})\n$`).FindSubmatch(raw)
 return len(matches)==4&&bytes.Equal(matches[1],matches[2])&&!bytes.Equal(matches[1],matches[3])
}

func TestTypedIRCanonicalOrdinarySliceRangeStateActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRPointerAddressRangeNeutral)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("actual ordinary slice range and pointer diagnostic source",err)}
 var f *IRFunction
 var states []IRValue
 for _,fn:=range p.Functions{for _,v:=range fn.Values[1:]{
  if v.Type==0||int(v.Type)>=len(p.Types)||p.Types[v.Type].Kind!=IRTypeRangeState{continue}
  if f!=nil&&f!=fn{t.Fatal("different actual source range roster")}
  f=fn;states=append(states,v)
 }}
 if f==nil||len(states)!=2||states[0].Type!=states[1].Type{t.Fatal("different actual two range state roster",states)}
 proved:=func(v IRValue)bool{return typedIRClosedOrdinaryRangeState(p,q.familyBindings,f,v)}
 if !proved(states[0])||!proved(states[1])||!q.fmtPointerAddressCompatible(){t.Fatal("actual canonical range receipts")}
 var firstInit,secondInit,secondNext *IRInstr
 var secondNextBlock *IRBlock
 for bi:=range f.Blocks{for j:=range f.Blocks[bi].Instrs{
  op:=&f.Blocks[bi].Instrs[j]
  if op.Op==IRRangeInit&&len(op.Results)==1{
   if op.Results[0]==states[0].ID{firstInit=op}
   if op.Results[0]==states[1].ID{secondInit=op}
  }
  if op.Op==IRRangeNext&&len(op.Inputs)==1&&op.Inputs[0]==states[1].ID{secondNext=op;secondNextBlock=&f.Blocks[bi]}
 }}
 if firstInit==nil||secondInit==nil||secondNext==nil||secondNextBlock==nil||firstInit.Inputs[0]==secondInit.Inputs[0]{t.Fatal("different actual source range producer roster")}
 // Retarget the second source sample to the earlier same-typed
 // first slice sample: valid physical typing is not source identity.
 original:=secondInit.Inputs[0]
 secondInit.Inputs[0]=firstInit.Inputs[0]
 if err:=verifyTypedIR(p);err!=nil{secondInit.Inputs[0]=original;t.Fatal("copied range sample not ordinary-valid",err)}
 accepted:=proved(states[1])||q.fmtPointerAddressCompatible();secondInit.Inputs[0]=original
 if accepted||!proved(states[1])||!q.fmtPointerAddressCompatible(){t.Fatal("retargeted range expression accepted or restoration failed")}
 // A same-type state cannot be shared by another source range, even
 // if the copied operand is a dominating value of the canonical type.
 original=secondNext.Inputs[0];secondNext.Inputs[0]=states[0].ID
 if err:=verifyTypedIR(p);err!=nil{secondNext.Inputs[0]=original;t.Fatal("copied state consumer not ordinary-valid",err)}
 accepted=proved(states[0])||proved(states[1])||q.fmtPointerAddressCompatible();secondNext.Inputs[0]=original
 if accepted||!proved(states[0])||!proved(states[1])||!q.fmtPointerAddressCompatible(){t.Fatal("noncanonical state use accepted or restoration failed")}
 // The branch body/exit order is load-bearing even though swapping
 // these two edges preserves the ordinary CFG's reach and dominance.
 targets:=secondNextBlock.Term.Targets
 if len(targets)!=2{t.Fatal("missing actual range branch target order")}
 secondNextBlock.Term.Targets=[]IRBlockID{targets[1],targets[0]}
 if err:=verifyTypedIR(p);err!=nil{secondNextBlock.Term.Targets=targets;t.Fatal("copied ordered range edges not ordinary-valid",err)}
 accepted=proved(states[1])||q.fmtPointerAddressCompatible()
 secondNextBlock.Term.Targets=targets
 if accepted||!proved(states[1])||!q.fmtPointerAddressCompatible(){t.Fatal("swapped range body and exit retained fresh receipt or restoration failed")}
 // The Rust iterator carrier still uses the physical RangeState kind.
 // Neither a forged ordinary Go type nor that metadata combined with
 // a same-typed substituted source sample can bypass the census.
 metadata:=p.Types[states[0].Type]
 p.Types[states[0].Type].Go=types.Typ[types.Int]
 if err:=verifyTypedIR(p);err!=nil{p.Types[states[0].Type]=metadata;t.Fatal("copied nonnil range Go metadata not ordinary-valid",err)}
 accepted=proved(states[0])||proved(states[1])||q.fmtPointerAddressCompatible()
 if accepted{p.Types[states[0].Type]=metadata;t.Fatal("forged ordinary Go metadata hid actual range state")}
 original=secondInit.Inputs[0];secondInit.Inputs[0]=firstInit.Inputs[0]
 if err:=verifyTypedIR(p);err!=nil{p.Types[states[0].Type]=metadata;secondInit.Inputs[0]=original;t.Fatal("copied forged range metadata and source not ordinary-valid",err)}
 accepted=proved(states[0])||proved(states[1])||q.fmtPointerAddressCompatible()
 p.Types[states[0].Type]=metadata;secondInit.Inputs[0]=original
 if accepted||!proved(states[0])||!proved(states[1])||!q.fmtPointerAddressCompatible(){t.Fatal("forged metadata and retarget retained fresh receipt or restoration failed")}
 // An arbitrary missing Go type is not the synthetic state receipt.
 row:=p.Types[states[0].Type];p.Types[states[0].Type].Kind=IRTypeSlice
 accepted=proved(states[0])||q.fmtPointerAddressCompatible();p.Types[states[0].Type]=row
 if accepted||!proved(states[0])||!q.fmtPointerAddressCompatible(){t.Fatal("unknown missing Go type accepted or restoration failed")}
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("restored actual ordinary range source",err)}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual exact range/pointer Rust emission",err)}
 if !bytes.Contains(p.Compiler.files["src/go/main.rs"],[]byte(".diagnostic_address_bytes()")){t.Fatal("missing actual checked pointer diagnostic emitter")}
}

func TestTypedIRCanonicalOrdinarySliceRangeStateNativeRust(t *testing.T){
 typedIRBarePointerAddressNativeRust(t,typedIRPointerAddressRangeNeutral,typedIRPointerAddressRangeOutput)
}
