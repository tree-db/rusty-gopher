package compiler

import "testing"

// Separate direct canonical stock ParseBool source-first acceptance probe.
// Retain actual first refusal if source is not eligible; only admitted
// programs run native Go and Go-free Rust debug/release.
func TestTypedIRStockParseBoolFreshSourceFirst(t *testing.T){
 const source=`package main
import "strconv"
func observe(label string, b bool,e error){
    record,ok:=e.(*strconv.NumError)
    if e==nil{
        println(label,b,"ok",record==nil,!ok)
        return
    }
    if !ok||record==nil{println("different NumError",label);return}
    println(label,b,record.Func,"["+record.Num+"]",record.Err==strconv.ErrSyntax,record.Unwrap()==record.Err,record.Error())
}
func check(label,s string){b,e:=strconv.ParseBool(s);observe(label,b,e)}
var sampled int
func pick(s string)string{sampled=sampled+1;return s}
func main(){
    check("one","1")
    check("short-lower","t")
    check("short-upper","T")
    check("lower","true")
    check("upper","TRUE")
    check("title","True")
    check("zero","0")
    check("no-short-lower","f")
    check("no-short-upper","F")
    check("no-lower","false")
    check("no-upper","FALSE")
    check("no-title","False")
    check("empty","")
    check("mixed","TrUe")
    check("mixed-false","fAlse")
    check("space"," true")
    check("trailing","false ")
    check("numeric","2")
    check("yes","yes")
    check("unicode","Ｔ")
    b,e:=strconv.ParseBool("t")
    println("literal",b,e==nil)
    n,e:=strconv.ParseBool(pick("false"))
    println("sampled",n,e==nil,sampled)
    strconv.ParseBool(pick("not-bool"))
    println("discarded",sampled)
    _,a:=strconv.ParseBool("bad")
    _,c:=strconv.ParseBool("bad")
    first:=a.(*strconv.NumError)
    second:=c.(*strconv.NumError)
    println("identity",a!=c,first!=second,first.Err==second.Err,first.Err==strconv.ErrSyntax)
}
`
 const expected=`one true ok true true
short-lower true ok true true
short-upper true ok true true
lower true ok true true
upper true ok true true
title true ok true true
zero false ok true true
no-short-lower false ok true true
no-short-upper false ok true true
no-lower false ok true true
no-upper false ok true true
no-title false ok true true
empty false ParseBool [] true true strconv.ParseBool: parsing "": invalid syntax
mixed false ParseBool [TrUe] true true strconv.ParseBool: parsing "TrUe": invalid syntax
mixed-false false ParseBool [fAlse] true true strconv.ParseBool: parsing "fAlse": invalid syntax
space false ParseBool [ true] true true strconv.ParseBool: parsing " true": invalid syntax
trailing false ParseBool [false ] true true strconv.ParseBool: parsing "false ": invalid syntax
numeric false ParseBool [2] true true strconv.ParseBool: parsing "2": invalid syntax
yes false ParseBool [yes] true true strconv.ParseBool: parsing "yes": invalid syntax
unicode false ParseBool [Ｔ] true true strconv.ParseBool: parsing "Ｔ": invalid syntax
literal true true
sampled false true 1
discarded 2
identity true true true true
`
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-stock-parse-bool-fresh",func(t *testing.T)string{return source},"",expected)
}
