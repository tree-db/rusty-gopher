package compiler

import "testing"

// Independent source-first discrimination of ordinary contextual
// constant conversion geometry. The three checked commands differ
// only in source parentheses/operand order, never in lowered inputs
// supplied by the test. Native execution remains after admission.
func TestTypedIRStockSampledIntegerParenthesizedCountBoundary(t *testing.T){
    for _,row:=range []struct{name,expression string}{
        {"plain","n+1"},
        {"parenthesized-right","n+(1)"},
        {"parenthesized-left","(1)+n"},
    }{
        t.Run(row.name,func(t *testing.T){
            const prefix=`package main
import "strings"
func split(text string,n int)[]string{return strings.SplitN(text,":",`
            const suffix=`)}
func main(){
    got:=split("alpha:beta:gamma",1)
    println(len(got),cap(got),got[0],got[1])
}
`
            source:=prefix+row.expression+suffix
            typedIRNumericProductionParityExactSourceFirst(t,"example.test/stock-sampled-parenthesized-count/"+row.name,func(*testing.T)string{return source},"","2 2 alpha beta:gamma\n")
        })
    }
}
