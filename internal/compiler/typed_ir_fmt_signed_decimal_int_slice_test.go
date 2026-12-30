package compiler

import (
 "bytes"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

const typedIRFmtSignedDecimalSliceProgram=`package main
import "fmt"
type IntsAlias = []int
func box[T any](v T) any{return v}
func main(){
 backing:=[]int{99,-9223372036854775808,-7,0,9223372036854775807,88}
 alias:=backing
 view:=IntsAlias(backing[1:5])
 saved:=box(view)
 alias[2]=17
 view=view[:1]
 println(fmt.Sprintf("%d|%d",saved,view))
 println(backing[0],backing[5],len(view),cap(view))
 var absent []int
 empty:=make([]int,0)
 println(fmt.Sprintf("%d|%d",box(absent),box(empty)))
 println(fmt.Sprintf("%d|%d",[]byte{0,255},32))
 println(fmt.Sprintf("%s|%q",[]string{"a","b"},[]string{"c","d"}))
}
`

func TestTypedIRFmtSignedDecimalIntSliceBothLayouts(t *testing.T){
 const module="example.test/dynamic-signed-decimal-slice"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",canonicalStockFmt:true,
  source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":typedIRFmtSignedDecimalSliceProgram},
  aliases:map[string]string{module:"dynamic_signed_decimal_slice"},packages:map[string]string{"main.go":module},
  expectedStderr:"[-9223372036854775808 17 0 9223372036854775807]|[-9223372036854775808]\n99 88 1 5\n[]|[]\n[0 255]|32\n[a b]|[\"c\" \"d\"]\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/main.rs")
    for _,marker:=range []string{"aggregate_signed_decimal(i64::from(item), spec)","aggregate_bytes(","aggregate_raw_string(&item, spec)","aggregate_quoted_string(&item, spec)"}{
     if !bytes.Contains(raw,[]byte(marker)){t.Fatal("missing actual preserved or new aggregate formatter",marker,dir)}
    }
   }
  },
 })
}

func TestTypedIRFmtSignedDecimalIntSliceExactPredicate(t *testing.T){
 base:=types.NewSlice(types.Typ[types.Int])
 pkg:=types.NewPackage("example.test/decimal-types","decimal")
 alias:=types.NewAlias(types.NewTypeName(0,pkg,"Alias",nil),base)
 named:=types.NewNamed(types.NewTypeName(0,pkg,"Named",nil),base,nil)
 element:=types.NewNamed(types.NewTypeName(0,pkg,"Element",nil),types.Typ[types.Int],nil)
 bare:=&typedIRFmtSpec{verb:'d',width:-1,precision:-1}
 for _,row:=range []struct{typ types.Type;spec *typedIRFmtSpec;want bool}{
  {base,bare,true},{alias,bare,true},{named,bare,false},
  {types.NewSlice(element),bare,false},{types.NewSlice(base),bare,false},
  {types.NewSlice(types.Typ[types.Int64]),bare,false},{types.NewSlice(types.Typ[types.Uint8]),bare,false},
  {base,&typedIRFmtSpec{verb:'d',flags:irFmtPlus,width:-1,precision:-1},false},
  {base,&typedIRFmtSpec{verb:'d',width:4,precision:-1},false},
  {base,&typedIRFmtSpec{verb:'d',width:-1,precision:2},false},
  {base,&typedIRFmtSpec{verb:'v',width:-1,precision:-1},false},
  {base,nil,false},{nil,bare,false},
 }{
  if got:=typedIRFmtSignedDecimalIntSliceSpec(row.spec,row.typ);got!=row.want{t.Fatal("different exact dynamic signed decimal slice predicate",row.typ,row.spec,got)}
 }
}

const typedIRFmtSignedDecimalSliceCopiedProgram=`package main
import "fmt"
func main(){
 narrow:=[]int16{3,4}
 previous:=any(narrow)
 wide:=[]int{7,-2}
 selected:=any(wide)
 println(fmt.Sprintf("%v",previous))
 println(fmt.Sprintf("%d",selected))
}
`

func TestTypedIRFmtSignedDecimalIntSliceCopiedDynamicType(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRFmtSignedDecimalSliceCopiedProgram)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual signed decimal copied fixture",err)}
 f:=p.Function(p.Entry)
 if f==nil{t.Fatal("missing actual entry frame")}
 var narrow,wide *IRInstr
 var sink IRInstr
 var plan *typedIRStdCallPlan
 d,e:=q.nativeFmtDomainCensus(f)
 if e!=nil{t.Fatal(e)}
 for b:=1;b<len(f.Blocks);b++{for j:=range f.Blocks[b].Instrs{
  i:=&f.Blocks[b].Instrs[j]
  if i.Op==IRBox&&len(i.Inputs)==1&&len(i.Results)==1{
   actual,e:=irInterfaceValueType(p,f,i.Inputs[0])
   if e!=nil{t.Fatal(e)}
   slice,ok:=types.Unalias(actual).(*types.Slice)
   if !ok{continue}
   switch{
   case types.Identical(slice.Elem(),types.Typ[types.Int16]):
    if narrow!=nil{t.Fatal("different actual narrow box census")};narrow=i
   case types.Identical(slice.Elem(),types.Typ[types.Int]):
    if wide!=nil{t.Fatal("different actual wide box census")};wide=i
   }
  }
  if i.Op==IRCall&&len(i.Inputs)==2{
   candidate,e:=q.standardInterfaceCall(i.Symbol)
   if e!=nil{t.Fatal(e)}
   if candidate==nil||candidate.kind!=typedIRStdSprintf{continue}
   format,e:=d.formatLiteral(i.Inputs[0],map[IRValueID]bool{})
   if e!=nil{t.Fatal(e)}
   if format=="%d"{if plan!=nil{t.Fatal("different actual decimal sink census")};sink=*i;plan=candidate}
  }
 }}
 if narrow==nil||wide==nil||plan==nil||narrow.Type!=wide.Type{t.Fatal("missing actual prior narrow box and selected interface receiver")}
 if e=q.proveNativeFmtDomain(f,sink,plan);e!=nil{t.Fatal("actual exact []int formatting not proved",e)}
 // The earlier []int16 value is a legal sampled concrete input to
 // the same any box, but is not the exact admitted decimal slice
 // family. Ordinary IR validity alone cannot grant that directive.
 old:=*wide
 copied:=typedIRMethodSiteCloneInstruction(old)
 copied.Inputs[0]=narrow.Inputs[0];*wide=copied
 ordinary:=verifyTypedIR(p)
 copiedErr:=q.proveNativeFmtDomain(f,sink,plan)
 *wide=old
 if ordinary!=nil||copiedErr==nil{t.Fatal("copied different dynamic concrete slice admitted",ordinary,copiedErr)}
 if e=q.proveNativeFmtDomain(f,sink,plan);e!=nil||verifyTypedIR(p)!=nil{t.Fatal("restored exact dynamic []int",e)}
}

func TestTypedIRFmtSignedDecimalIntSliceAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,tc:=range []struct{name,source string}{
  {"named-slice",`package main
import "fmt"
type Values []int
func main(){println(fmt.Sprintf("%d",any(Values{3})))}
`},
  {"named-element",`package main
import "fmt"
type Number int
func main(){println(fmt.Sprintf("%d",any([]Number{3})))}
`},
  {"other-integer",`package main
import "fmt"
func main(){println(fmt.Sprintf("%d",any([]int64{3})))}
`},
  {"nested",`package main
import "fmt"
func main(){println(fmt.Sprintf("%d",any([][]int{{3}})))}
`},
  {"modifier",`package main
import "fmt"
func main(){println(fmt.Sprintf("%+d",any([]int{3})))}
`},
  {"width",`package main
import "fmt"
func main(){println(fmt.Sprintf("%04d",any([]int{3})))}
`},
  {"true-nil",`package main
import "fmt"
func main(){println(fmt.Sprintf("%d",any(nil)))}
`},
 }{
  t.Run(tc.name,func(t *testing.T){
   dir:=typedIRScalarBinarySearchFixture(t,tc.source)
   out:=filepath.Join(t.TempDir(),"generated")
   var recovered any
   func(){defer func(){recovered=recover()}();_ = runTypedIR(dir,".",out,"none","","omit")}()
   reject,ok:=recovered.(Reject)
   if !ok||reject.Code!="typed-ir-unsupported"{t.Fatalf("adjacent source unexpectedly admitted: %#v",recovered)}
   if _,e:=os.Stat(out);!os.IsNotExist(e){t.Fatal("adjacent refused source generated output",e)}
  })
 }
}


// This exercises only the emitter's width-independent expression.
// The public typed-IR loader still requires Linux/amd64; a synthetic
// IntBits value is not a supported public 32-bit translation profile.
func TestTypedIRFmtSignedDecimalIntSliceEmitterWidthNormalization(t *testing.T){
 typ:=types.NewSlice(types.Typ[types.Int])
 for _,bits:=range []int{32,64}{
  e:=irRustEmitter{p:&IRProgram{IntBits:bits}}
  branches,err:=e.staticAggregateFmtBranches(typ,"value")
  if err!=nil{t.Fatal("different checked slice formatter expression",bits,err)}
  source:=strings.Join(branches,"\n")
  if strings.Count(source,"aggregate_signed_decimal(i64::from(item), spec)")!=1||
   strings.Contains(source,"aggregate_signed_decimal(item, spec)"){
   t.Fatal("missing explicit sign-preserving widening in emitted slice callback",bits,source)
  }
 }
}

// Even without a fmt import or a format call, Rust type-checks the
// attached boxed dynamic formatter callback. Keep an independently
// observable ordinary box/assertion and require its emitted widening
// in both supported naming layouts.
func TestTypedIRFmtSignedDecimalIntSliceBoxOnlyBothLayouts(t *testing.T){
 const module="example.test/boxed-int-slice-without-fmt"
 const program=`package main
func main(){
 v:=any([]int{-2147483648,2147483647})
 got,ok:=v.([]int)
 println(ok,len(got),got[0],got[1])
}
`
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":program},
  aliases:map[string]string{module:"boxed_int_slice_without_fmt"},packages:map[string]string{"main.go":module},
  expectedStderr:"true 2 -2147483648 2147483647\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/main.rs")
    if bytes.Count(raw,[]byte("aggregate_signed_decimal(i64::from(item), spec)"))!=1{
     t.Fatal("missing exact boxed slice callback widening without fmt use",dir)
    }
   }
  },
 })
}
