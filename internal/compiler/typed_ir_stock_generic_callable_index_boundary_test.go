package compiler

import "testing"

// Independent same-shape ordinary generic callback transport. The
// second command passes the actual canonical stock strings.Index as
// a first-class function, with an independently live direct Index
// site. No Unicode operation or general stock callable permission.
func TestTypedIRStockGenericCallableIndexFreshSourceBoundary(t *testing.T){
    const local=`package main
func apply[T any,R any](f func(T,T)R,a,b T)R{return f(a,b)}
func delta(a,b string)int{return len(a)-len(b)}
func main(){println("local",apply(delta,"abcd","a"))}
`
    const stock=`package main
import "strings"
func apply[T any,R any](f func(T,T)R,a,b T)R{return f(a,b)}
func delta(a,b string)int{return len(a)-len(b)}
func main(){
    println("direct",strings.Index("ababa","ba"))
    println("local",apply(delta,"abcd","a"))
    println("argument",apply(strings.Index,"a\xffb","\xff"))
    finder:=strings.Index
    println("stored",apply(finder,"abc","missing"))
}
`
    for _,row:=range []struct{name,source,expected string}{
        {"local",local,"local 3\n"},
        {"stock",stock,"direct 1\nlocal 3\nargument 1\nstored -1\n"},
    }{
        t.Run(row.name,func(t *testing.T){
            typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-generic-callable-index/"+row.name,func(*testing.T)string{return row.source},"",row.expected)
        })
    }
}
