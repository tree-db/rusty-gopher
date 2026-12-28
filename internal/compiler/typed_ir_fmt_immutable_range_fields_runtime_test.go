package compiler

import "testing"

// Independent fresh command after the source-only field-domain gate.
// The branch samples the same private range record in a dominated
// successor, and every row prints its distinct concrete dynamic value.
// First check the actual ordinary source/emitter, then a single native
// oracle and Go-free Rust debug/release in the ordinary default layout.
func TestTypedIRFmtImmutableRangeFieldProductionParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import "fmt"
type Sample struct{ Value, Label any }
var catalog=[]Sample{{-3,"oak"},{true,"elm"},{"pine","fir"},{int64(-3),"ash"}}
func main(){
 show:=true
 for _,row:=range catalog{
  if show{fmt.Printf("[%q] ",row.Label)}
  fmt.Printf("%T=%v|%q\n",row.Value,row.Value,row.Label)
  show=!show
 }
}
`
 p:=readableStraightActualSource(t,source)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("fresh immutable range ordinary source",err)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("fresh immutable range actual source emission",err)}
 const expected="[\"oak\"] int=-3|\"oak\"\nbool=true|\"elm\"\n[\"fir\"] string=pine|\"fir\"\nint64=-3|\"ash\"\n"
 typedIRNumericProductionParityExactStreams(t,"example.invalid/immutable-range-field-live",source,expected,"")
}
