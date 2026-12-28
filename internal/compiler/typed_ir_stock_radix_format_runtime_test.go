package compiler

import(
    "fmt"
    "math/big"
    "strings"
    "testing"
)

// Fresh ordinary stock radix observations for every checked constant base.
// Independent big.Int.Text expected values accompany the native Go and
// Go-free Rust pair; the translated command imports only strconv.
func TestTypedIRStockRadixFormatProductionParity(t *testing.T){
    var source,want strings.Builder
    source.WriteString(`package main
import "strconv"
var sampled int
func nextSigned()int64{sampled=sampled*10+1;return -42}
func nextUnsigned()uint64{sampled=sampled*10+2;return 18446744073709551615}
func main(){
`)
    signed:=[]int64{-9223372036854775808,-42,0,42,9223372036854775807}
    unsigned:=[]uint64{0,42,18446744073709551615}
    var number big.Int
    for base:=2;base<=36;base++{
        source.WriteString("    println(")
        var row []string
        for j,value:=range signed{
            if j!=0{source.WriteByte(',')}
            fmt.Fprintf(&source,"strconv.FormatInt(%d,%d)",value,base)
            row=append(row,number.SetInt64(value).Text(base))
        }
        for _,value:=range unsigned{
            fmt.Fprintf(&source,",strconv.FormatUint(%d,%d)",value,base)
            row=append(row,number.SetUint64(value).Text(base))
        }
        source.WriteString(")\n")
        want.WriteString(strings.Join(row," "))
        want.WriteByte('\n')
    }
    source.WriteString(`    println(strconv.FormatInt(nextSigned(),16),strconv.FormatUint(nextUnsigned(),36),sampled)
    strconv.FormatInt(nextSigned(),2)
    strconv.FormatUint(nextUnsigned(),10)
    println("discarded",sampled)
}
`)
    want.WriteString(number.SetInt64(-42).Text(16))
    want.WriteByte(' ')
    want.WriteString(number.SetUint64(18446744073709551615).Text(36))
    want.WriteString(" 12\ndiscarded 1212\n")
    typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-stock-radix-format-exact-parity",func(t *testing.T)string{return source.String()},"",want.String())
}
