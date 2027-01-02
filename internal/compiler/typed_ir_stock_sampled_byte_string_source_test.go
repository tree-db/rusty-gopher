package compiler

import (
 "strings"
 "testing"
)

const typedIRStockSampledByteStringNeutral = `package main
import "strconv"
func compare(v1,v2 []byte) bool {
 n1,_:=strconv.ParseFloat(string(v1),64)
 n2,_:=strconv.ParseFloat(string(v2),64)
 return n1<n2
}
func main(){println(compare([]byte("12.5"),[]byte("13.5")))}
`

// Ordinary checked source only. Neither the neutral program nor the
// parser/target is executed. Retarget the actual typed physical samples
// independently, restore them, and require the owner's own strict rejoin.
func TestTypedIRStockSampledByteStringConversionSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,layout:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
  t.Run(layout.name,func(t *testing.T){
   p:=readableStraightActualSource(t,typedIRStockSampledByteStringNeutral)
   p.Compiler.typedIRReadableLocals=layout.readable;p.Compiler.typedIRReadableModules=layout.readable
   q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
   if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||q.nativeNumError==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary exact sampled byte-string source",e)}
   o:=q.nativeNumError
   f:=readableStraightActualFunction(t,p,"compare")
   if len(o.parseFloatSites)!=1||len(o.parseFloatSites[f])!=2||o.revalidateParseFloatSites()!=nil{t.Fatal("different actual checked ParseFloat roster")}
   type point struct{block IRBlockID;row int}
   calls:=[]point{}
   for _,bb:=range f.Blocks[1:]{for row,i:=range bb.Instrs{if o.symbol(i.Symbol)==o.parseFloat{calls=append(calls,point{bb.ID,row})}}}
   if len(calls)!=2||calls[0].block!=calls[1].block{t.Fatal("different actual direct call roster",calls)}
   first:=&f.Blocks[calls[0].block].Instrs[calls[0].row]
   second:=&f.Blocks[calls[1].block].Instrs[calls[1].row]
   frame:=o.signedParseFrame(f);if frame==nil{t.Fatal("missing exact sampler frame")}
   conv1,cp1,ok1:=frame.arguments.producer(f,first.Inputs[0],typedIRFormatFloatPoint{block:calls[0].block,row:calls[0].row})
   conv2,cp2,ok2:=frame.arguments.producer(f,second.Inputs[0],typedIRFormatFloatPoint{block:calls[1].block,row:calls[1].row})
   if !ok1||!ok2||conv1.Op!=IRConvert||conv2.Op!=IRConvert||len(conv1.Inputs)!=1||len(conv2.Inputs)!=1{t.Fatal("different actual direct string conversions")}
   load1,_,ok1:=frame.arguments.producer(f,conv1.Inputs[0],cp1)
   load2,_,ok2:=frame.arguments.producer(f,conv2.Inputs[0],cp2)
   if !ok1||!ok2||load1.Op!=IRLoad||load2.Op!=IRLoad||len(load1.Places)!=1||len(load2.Places)!=1||f.Places[load1.Places[0]].Symbol==f.Places[load2.Places[0]].Symbol{t.Fatal("missing distinct actual lexical slice samples")}
   control:=func(name string,mutate func()func()){
    restore:=mutate()
    ordinary:=verifyTypedIR(p)
    refusal:=o.checkSignedParse(f,*second)
    rejoin:=o.revalidateParseFloatSites()
    restore()
    if ordinary!=nil||refusal==nil||rejoin==nil||verifyTypedIR(p)!=nil||o.checkSignedParse(f,*second)!=nil||o.revalidateParseFloatSites()!=nil{t.Fatal("different ordinary-valid copied sample refusal",name,ordinary,refusal,rejoin)}
   }
   control("earlier conversion",func()func(){old:=*second;copy:=typedIRRecoverCopiedInstruction(old);copy.Inputs[0]=first.Inputs[0];*second=copy;return func(){*second=old}})
   c2:=&f.Blocks[cp2.block].Instrs[cp2.row]
   control("earlier slice sample",func()func(){old:=*c2;copy:=typedIRRecoverCopiedInstruction(old);copy.Inputs[0]=conv1.Inputs[0];*c2=copy;return func(){*c2=old}})
   pl:=&f.Places[load2.Places[0]]
   control("same typed lexical slot",func()func(){old:=*pl;pl.Symbol=f.Places[load1.Places[0]].Symbol;return func(){*pl=old}})
   if len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0{t.Fatal("source proof emitted output")}
   t.Logf("ACTUAL_STOCK_SAMPLED_BYTE_STRING layout=%s direct=2 copied=3 no native or emitted runtime",layout.name)
  })
 }
}

// The argument expression must remain the exact direct local/formal
// descriptor identifier. These are valid Go source shapes, not runtime
// error/panic cases. No blanket slice/string conversion authority.
func TestTypedIRStockSampledByteStringConversionRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,tc:=range []struct{name,source string}{
  {"view",`package main
import "strconv"
func main(){v:=[]byte("12.5");n,_:=strconv.ParseFloat(string(v[:]),64);println(n)}
`},
  {"computed",`package main
import "strconv"
func data()[]byte{return []byte("12.5")}
func main(){n,_:=strconv.ParseFloat(string(data()),64);println(n)}
`},
  {"global",`package main
import "strconv"
var v=[]byte("12.5")
func main(){n,_:=strconv.ParseFloat(string(v),64);println(n)}
`},
  {"field",`package main
import "strconv"
type holder struct{v []byte}
func main(){h:=holder{v:[]byte("12.5")};n,_:=strconv.ParseFloat(string(h.v),64);println(n)}
`},
 }{
  t.Run(tc.name,func(t *testing.T){
   p:=readableStraightActualSource(t,tc.source)
   _,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
   if e==nil||!strings.Contains(e.Error(),"different checked signed parse sampled argument source/order"){t.Fatal("different conservative sampled conversion boundary",e)}
   if len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0{t.Fatal("refusal emitted source")}
   t.Logf("ACTUAL_STOCK_SAMPLED_BYTE_STRING_REFUSAL=%s",tc.name)
  })
 }
}
