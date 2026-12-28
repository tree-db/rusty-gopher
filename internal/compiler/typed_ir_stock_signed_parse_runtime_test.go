package compiler

import "testing"

// Independent ordinary direct signed parse observations. The native
// command and generated Rust both have to match these exact expected
// results, including nominal errors and the original input text.
func TestTypedIRStockSignedParseProductionParity(t *testing.T){
 const source=`package main
import "strconv"
func observe(label string,n int64,e error){
    record,ok:=e.(*strconv.NumError)
    if e==nil{
        println(label,n,"ok",record==nil,!ok)
        return
    }
    if !ok||record==nil{println("different NumError",label);return}
    println(label,n,record.Func,"["+record.Num+"]",record.Err==strconv.ErrSyntax,record.Err==strconv.ErrRange,record.Unwrap()==record.Err,record.Error())
}
func decimal(label,s string){n,e:=strconv.Atoi(s);observe(label,int64(n),e)}
func signed(label,s string,b,w int){n,e:=strconv.ParseInt(s,b,w);observe(label,n,e)}
var sampled int
func input()string{sampled=sampled*10+1;return "-5"}
func base()int{sampled=sampled*10+2;return 10}
func width()int{sampled=sampled*10+3;return 8}
func main(){
    decimal("a-plus","+42")
    decimal("a-minus","-17")
    decimal("a-leading-zero","077")
    decimal("a-min","-9223372036854775808")
    decimal("a-max","9223372036854775807")
    decimal("a-high","9223372036854775808")
    decimal("a-low","-9223372036854775809")
    decimal("a-empty","")
    decimal("a-sign","+")
    decimal("a-prefix","0x10")
    decimal("a-underscore","1_2")
    decimal("a-space"," 7")
    signed("p-hex-min","-0x80",0,8)
    signed("p-hex-max","0x7f",0,8)
    signed("p-binary","+0B1_011",0,16)
    signed("p-octal","-0o20",0,16)
    signed("p-legacy-octal","077",0,8)
    signed("p-base16","-7f",16,8)
    signed("p-base36","Z",36,8)
    signed("p-prefix-underscore","0x_2a",0,8)
    signed("p-bad-separator","0x__2",0,8)
    signed("p-explicit-separator","1_2",10,8)
    signed("p-explicit-prefix","0x7f",16,8)
    signed("p-bad-digit","0b2",0,8)
    signed("p-high","128",10,8)
    signed("p-low","-129",10,8)
    signed("p-early-range","256x",10,8)
    signed("p-syntax-before-signed-range","128x",10,8)
    signed("p-width1-negative-overflow","-2",10,1)
    signed("p-width1-positive","1",10,1)
    signed("p-width1-negative","-1",10,1)
    signed("p-bad-base","1",1,65)
    signed("p-bad-width","1",10,65)
    signed("p-empty-precedence","",1,65)
    signed("p-sign-precedence","-",1,65)
    signed("p-min64","-9223372036854775808",10,64)
    signed("p-max64","9223372036854775807",10,64)
    signed("p-high64","9223372036854775808",10,64)
    signed("p-low64","-9223372036854775809",10,64)
    _,first:=strconv.Atoi("bad")
    _,second:=strconv.Atoi("bad")
    a:=first.(*strconv.NumError)
    b:=second.(*strconv.NumError)
    println("identity",first!=second,a!=b,a.Err==b.Err,a.Err==strconv.ErrSyntax)
    _,bad1:=strconv.ParseInt("1",1,64)
    _,bad2:=strconv.ParseInt("1",1,64)
    c:=bad1.(*strconv.NumError)
    d:=bad2.(*strconv.NumError)
    println("configuration-identity",bad1!=bad2,c.Err!=d.Err,c.Err!=strconv.ErrSyntax,c.Err!=strconv.ErrRange)
    var nilRecord *strconv.NumError
    var typed error=nilRecord
    found,ok:=typed.(*strconv.NumError)
    println("typed-nil",typed!=nil,ok,found==nil)
    n,e:=strconv.ParseInt(input(),base(),width())
    println("sampled",n,e==nil,sampled)
    strconv.Atoi(input())
    println("discarded",sampled)
}
`
 const expected=`a-plus 42 ok true true
a-minus -17 ok true true
a-leading-zero 77 ok true true
a-min -9223372036854775808 ok true true
a-max 9223372036854775807 ok true true
a-high 9223372036854775807 Atoi [9223372036854775808] false true true strconv.Atoi: parsing "9223372036854775808": value out of range
a-low -9223372036854775808 Atoi [-9223372036854775809] false true true strconv.Atoi: parsing "-9223372036854775809": value out of range
a-empty 0 Atoi [] true false true strconv.Atoi: parsing "": invalid syntax
a-sign 0 Atoi [+] true false true strconv.Atoi: parsing "+": invalid syntax
a-prefix 0 Atoi [0x10] true false true strconv.Atoi: parsing "0x10": invalid syntax
a-underscore 0 Atoi [1_2] true false true strconv.Atoi: parsing "1_2": invalid syntax
a-space 0 Atoi [ 7] true false true strconv.Atoi: parsing " 7": invalid syntax
p-hex-min -128 ok true true
p-hex-max 127 ok true true
p-binary 11 ok true true
p-octal -16 ok true true
p-legacy-octal 63 ok true true
p-base16 -127 ok true true
p-base36 35 ok true true
p-prefix-underscore 42 ok true true
p-bad-separator 0 ParseInt [0x__2] true false true strconv.ParseInt: parsing "0x__2": invalid syntax
p-explicit-separator 0 ParseInt [1_2] true false true strconv.ParseInt: parsing "1_2": invalid syntax
p-explicit-prefix 0 ParseInt [0x7f] true false true strconv.ParseInt: parsing "0x7f": invalid syntax
p-bad-digit 0 ParseInt [0b2] true false true strconv.ParseInt: parsing "0b2": invalid syntax
p-high 127 ParseInt [128] false true true strconv.ParseInt: parsing "128": value out of range
p-low -128 ParseInt [-129] false true true strconv.ParseInt: parsing "-129": value out of range
p-early-range 127 ParseInt [256x] false true true strconv.ParseInt: parsing "256x": value out of range
p-syntax-before-signed-range 0 ParseInt [128x] true false true strconv.ParseInt: parsing "128x": invalid syntax
p-width1-negative-overflow -1 ok true true
p-width1-positive 0 ParseInt [1] false true true strconv.ParseInt: parsing "1": value out of range
p-width1-negative -1 ok true true
p-bad-base 0 ParseInt [1] false false true strconv.ParseInt: parsing "1": invalid base 1
p-bad-width 0 ParseInt [1] false false true strconv.ParseInt: parsing "1": invalid bit size 65
p-empty-precedence 0 ParseInt [] true false true strconv.ParseInt: parsing "": invalid syntax
p-sign-precedence 0 ParseInt [-] true false true strconv.ParseInt: parsing "-": invalid syntax
p-min64 -9223372036854775808 ok true true
p-max64 9223372036854775807 ok true true
p-high64 9223372036854775807 ParseInt [9223372036854775808] false true true strconv.ParseInt: parsing "9223372036854775808": value out of range
p-low64 -9223372036854775808 ParseInt [-9223372036854775809] false true true strconv.ParseInt: parsing "-9223372036854775809": value out of range
identity true true true true
configuration-identity true true true true
typed-nil true true true
sampled -5 true 123
discarded 1231
`
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-stock-signed-parse-exact-parity",func(t *testing.T)string{return source},"",expected)
}

// A distinct command with genuine parameterized nested operand-producing
// calls and side effects. The first result must not use the second input,
// but both inputs and the outer base/width must be evaluated once in order.
func TestTypedIRStockSignedParseNestedOperandProductionParity(t *testing.T){
 const source=`package main
import "strconv"
var sampled int
func digit(n int,s string)string{sampled=sampled*10+n;return s}
func pick(a,b string)string{return a}
func integer(n,k int)int{sampled=sampled*10+n;return k}
func main(){
    a,e:=strconv.Atoi(pick(digit(1,"-7"),digit(2,"42")))
    println(a,e==nil,sampled)
    b,e:=strconv.ParseInt(pick(digit(3,"-0x80"),digit(4,"unused")),integer(5,0),integer(6,8))
    println(b,e==nil,sampled)
}
`
 const expected="-7 true 12\n-128 true 123456\n"
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-stock-signed-parse-nested-operands",func(t *testing.T)string{return source},"",expected)
}
