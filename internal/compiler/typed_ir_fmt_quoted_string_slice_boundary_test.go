package compiler

import "testing"

// A new independent ordinary command exercises direct %q formatting of
// predeclared string slices. The source-first gate records the actual
// compiler boundary before any native or Rust execution. No SplitN or
// existing application source is involved.
func TestTypedIRFmtQuotedStringSliceFreshSourceFirst(t *testing.T){
    const source=`package main
import "fmt"
func main(){
    var nilSlice []string
    empty:=[]string{}
    words:=[]string{"head","a b","\xff","\"","\n","tail"}
    view:=words[1:5]
    fmt.Printf("nil=%q empty=%q\n",nilSlice,empty)
    fmt.Printf("view=%q\n",view)
    words[2]="a\x00b"
    fmt.Printf("aliased=%q\n",view)
}
`
    const expected="nil=[] empty=[]\nview=[\"a b\" \"\\xff\" \"\\\"\" \"\\n\"]\naliased=[\"a b\" \"a\\x00b\" \"\\\"\" \"\\n\"]\n"
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/fmt-quoted-string-slice-fresh",func(*testing.T)string{return source},expected,"")
}
