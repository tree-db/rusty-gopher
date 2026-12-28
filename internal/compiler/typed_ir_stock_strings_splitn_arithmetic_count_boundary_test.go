package compiler

import "testing"

// A fresh complete ordinary command for expression-valued counts.
// Same canonical SplitN call, but no precomputed temporary hides the
// checked unary/binary source producers or evaluation order.
func TestTypedIRStockStringsSplitNArithmeticCountFreshSourceFirst(t *testing.T){
    const source=`package main
import "strings"
func plus(s,sep string,n int)[]string{return strings.SplitN(s,sep,n+1)}
func negative(s,sep string,n int)[]string{return strings.SplitN(s,sep,-n)}
func mixed(s,sep string,n,d int)[]string{return strings.SplitN(s,sep,(n+1)*(d-1))}
var order int
func sampled(tag,n int)int{order=order*10+tag;return n}
func main(){
    a:=plus("a:b:c",":",1)
    println("plus",len(a),cap(a),a[0],a[1])
    b:=negative("x:y:z",":",1)
    println("negative",len(b),cap(b),b[0],b[2])
    c:=mixed("p:q:r:s",":",1,2)
    println("mixed",len(c),cap(c),c[0],c[1])
    d:=strings.SplitN("a,b,c,d",",",sampled(1,1)+sampled(2,2))
    println("sample",len(d),cap(d),d[0],d[1],d[2],order)
    e:=strings.SplitN("one:two",":",sampled(3,1)-sampled(4,1))
    println("zero",e==nil,len(e),cap(e),order)
}
`
    const expected="plus 2 2 a b:c\nnegative 3 3 x z\nmixed 2 2 p q:r:s\nsample 3 3 a b c,d 12\nzero true 0 0 1234\n"
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/stock-splitn-arithmetic-count-fresh",func(*testing.T)string{return source},"",expected)
}
