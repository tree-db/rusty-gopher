package compiler

import "testing"

// Fresh ordinary command: actual direct method/range/dynamic formal calls
// execute, then compare independently authored complete native/Rust rows.
// Mutating a subsequent element must be observed rather than eagerly
// copying the range, and two same-text errors remain distinct identities.
const typedIROrdinaryMethodCallbackParityProgram = `package main
import "errors"
type Item struct { code uint32 }
type Entry struct { tag uint8; data []Item }
type Owner struct { rows []Entry }
func (o *Owner) Lookup(needle uint8) []Item {
    if o==nil||len(o.rows)==0 {return nil}
    lo,hi:=0,len(o.rows)
    for lo<hi {
        mid:=int(uint(lo+hi)>>1)
        if o.rows[mid].tag<needle {lo=mid+1} else {hi=mid}
    }
    if lo<len(o.rows)&&o.rows[lo].tag==needle{return o.rows[lo].data}
    return nil
}
func (o *Owner) Forward(needle uint8, f func(Item) error) error {
    for _,item:=range o.Lookup(needle) {
        if err:=f(item);err!=nil{return err}
    }
    return nil
}
var arena []Item
var visits,trace,stopAt uint64
var mutate bool
var stopErr,otherErr error
func visit(item Item) error {
    visits++
    trace=trace*100+uint64(item.code)
    if mutate&&visits==1{arena[2].code=9}
    if visits==stopAt{return stopErr}
    return nil
}
func main(){
    var absent *Owner
    println(1,absent.Forward(1,nil)==nil,visits,trace)
    empty:=&Owner{rows:[]Entry{}}
    println(2,empty.Forward(1,nil)==nil,visits,trace)
    arena=[]Item{{1},{4},{5},{6},{99}}
    o:=&Owner{rows:[]Entry{{1,arena[1:4:5]},{9,nil}}}
    println(3,o.Forward(8,nil)==nil,visits,trace)
    mutate=true
    err:=o.Forward(1,visit)
    println(4,err==nil,visits,trace,arena[0].code,arena[2].code,arena[4].code)
    arena[1].code=7;arena[2].code=8;arena[3].code=9
    visits=0;trace=0;stopAt=2;mutate=false
    stopErr=errors.New("same");otherErr=errors.New("same")
    err=o.Forward(1,visit)
    println(5,err==nil,err==stopErr,err==otherErr,visits,trace,arena[3].code)
}
`

func TestTypedIROrdinaryMethodCallbackForwardingParity(t *testing.T){
    typedIRNumericProductionParityExactStreams(t,"example.invalid/ordinary-method-callback",typedIROrdinaryMethodCallbackParityProgram,"",
        "1 true 0 0\n2 true 0 0\n3 true 0 0\n4 true 3 40906 1 9 99\n5 false true false 2 708 9\n")
}
