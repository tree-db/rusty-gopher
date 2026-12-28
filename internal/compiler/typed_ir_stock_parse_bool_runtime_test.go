package compiler

import "testing"

// Independent native/Rust matrix: canonical literal, parameter,
// composed direct call and ignored-return use, including fresh and
// shared error identities rather than only displaying error text.
func TestTypedIRStockParseBoolProductionParity(t *testing.T){
 const source=`package main
import "strconv"
func read(s string)(bool,error){return strconv.ParseBool(s)}
func row(name,value string){
    n,e:=read(value)
    if e==nil{
        r,ok:=e.(*strconv.NumError)
        println(name,n,"success",r==nil,!ok)
        return
    }
    r,ok:=e.(*strconv.NumError)
    if !ok||r==nil{println("different bool error",name);return}
    println(name,n,r.Func,"["+r.Num+"]",r.Err==strconv.ErrSyntax,r.Err==strconv.ErrRange,r.Unwrap()==r.Err,r.Error())
}
var sampled int
func tag(n int,s string)string{sampled=sampled*10+n;return s}
func second(a,b string)string{return b}
func main(){
    row("TRUE","TRUE")
    row("True","True")
    row("true","true")
    row("T","T")
    row("t","t")
    row("1","1")
    row("FALSE","FALSE")
    row("False","False")
    row("false","false")
    row("F","F")
    row("f","f")
    row("0","0")
    row("bad-empty","")
    row("bad-upper-prefix","TRue")
    row("bad-lower-prefix","fALSE")
    row("bad-leading"," false")
    row("bad-trailing","true ")
    row("bad-sign","+1")
    row("bad-decimal","00")
    row("bad-word","no")
    row("bad-unicode","１")
    n,e:=strconv.ParseBool(second(tag(1,"unused"),tag(2,"True")))
    println("nested",n,e==nil,sampled)
    n,e=strconv.ParseBool("FALSE")
    println("direct",n,e==nil)
    strconv.ParseBool(tag(3,"bad"))
    println("discard",sampled)
    _,first:=strconv.ParseBool("bad")
    _,secondErr:=strconv.ParseBool("bad")
    a:=first.(*strconv.NumError)
    b:=secondErr.(*strconv.NumError)
    println("identity",first!=secondErr,a!=b,a.Err==b.Err,a.Err==strconv.ErrSyntax)
    var nilRecord *strconv.NumError
    var typed error=nilRecord
    found,ok:=typed.(*strconv.NumError)
    println("typed-nil",typed!=nil,ok,found==nil)
}
`
 const expected=`TRUE true success true true
True true success true true
true true success true true
T true success true true
t true success true true
1 true success true true
FALSE false success true true
False false success true true
false false success true true
F false success true true
f false success true true
0 false success true true
bad-empty false ParseBool [] true false true strconv.ParseBool: parsing "": invalid syntax
bad-upper-prefix false ParseBool [TRue] true false true strconv.ParseBool: parsing "TRue": invalid syntax
bad-lower-prefix false ParseBool [fALSE] true false true strconv.ParseBool: parsing "fALSE": invalid syntax
bad-leading false ParseBool [ false] true false true strconv.ParseBool: parsing " false": invalid syntax
bad-trailing false ParseBool [true ] true false true strconv.ParseBool: parsing "true ": invalid syntax
bad-sign false ParseBool [+1] true false true strconv.ParseBool: parsing "+1": invalid syntax
bad-decimal false ParseBool [00] true false true strconv.ParseBool: parsing "00": invalid syntax
bad-word false ParseBool [no] true false true strconv.ParseBool: parsing "no": invalid syntax
bad-unicode false ParseBool [１] true false true strconv.ParseBool: parsing "１": invalid syntax
nested true true 12
direct false true
discard 123
identity true true true true
typed-nil true true true
`
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-stock-parse-bool-exact-parity",func(t *testing.T)string{return source},"",expected)
}
