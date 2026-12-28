package compiler

import "testing"

// Distinct actual ParseInt consumers of the already qualified shared
// sampled proof. Each command preserves its own checked parentheses,
// base/bit-size source expressions, and ordinary signed parse results.
func TestTypedIRStockParseIntParenthesizedArgumentsFreshBoundary(t *testing.T){
    for _,row:=range []struct{name,arguments string}{
        {"plain","base+1,width+1"},
        {"right","base+(1),width+(1)"},
        {"left","(1)+base,(1)+width"},
    }{
        t.Run(row.name,func(t *testing.T){
            const prefix=`package main
import "strconv"
func parse(text string,base,width int)(int64,error){return strconv.ParseInt(text,`
            const suffix=`)}
func main(){
    a,e:=parse("-17",8,7);println("ok",a,e==nil)
    a,e=parse("99",8,7);println("syntax",a,e==nil)
    a,e=parse("200",8,7);println("range",a,e==nil)
    a,e=parse("-200",8,7);println("negative-range",a,e==nil)
}
`
            source:=prefix+row.arguments+suffix
            typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-parseint-parenthesized/"+row.name,func(*testing.T)string{return source},"",
                "ok -16 true\nsyntax 0 false\nrange 127 false\nnegative-range -128 false\n")
        })
    }
}
