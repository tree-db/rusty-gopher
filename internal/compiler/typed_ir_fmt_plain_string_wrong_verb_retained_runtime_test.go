package compiler

import (
    "fmt"
    "strings"
    "testing"
)

// Distinct frozen generated continuation of the exact native guard
// reached before #1928's stock-free asset roster refusal. No native
// binary/transcript file custody or native replay is claimed.
func TestTypedIRFmtPlainStringWrongVerbRetainedNativeCLIParity(t *testing.T){
    const module="example.test/fmt_plain_string_wrong_verb"
    typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
        layout:"readable",source:map[string]string{
            "go.mod":"module "+module+"\n\ngo 1.26.0\n",
            "main.go":`package main
import "fmt"
func render(s string)string{return fmt.Sprintf("%t|%b|%d|%o|%O|%c|%U|%f|%F|%e|%E|%g|%G",s,s,s,s,s,s,s,s,s,s,s,s,s)}
func main(){println(render(""));println(render("\xff\x00A"))}
`,
        },aliases:map[string]string{module:"fmt_plain_string_wrong_verb"},packages:map[string]string{"main.go":module},
        expectedStderr:"%!t(string=)|%!b(string=)|%!d(string=)|%!o(string=)|%!O(string=)|%!c(string=)|%!U(string=)|%!f(string=)|%!F(string=)|%!e(string=)|%!E(string=)|%!g(string=)|%!G(string=)\n%!t(string=\xff\x00A)|%!b(string=\xff\x00A)|%!d(string=\xff\x00A)|%!o(string=\xff\x00A)|%!O(string=\xff\x00A)|%!c(string=\xff\x00A)|%!U(string=\xff\x00A)|%!f(string=\xff\x00A)|%!F(string=\xff\x00A)|%!e(string=\xff\x00A)|%!E(string=\xff\x00A)|%!g(string=\xff\x00A)|%!G(string=\xff\x00A)\n",
        retainedNative:&typedIRReadableRetainedNativeObservation{
            jobID:161367731419,head:"cac22c49b38be915142fdd7d4db689b00771bf04",sourcePath:"main.go",sourceSHA256:"dd796fc3d37a1b509136b8dc22725e98a7e7ffee1dd6e676e4e5d3ea6c4077a6",status:0,stdout:"",stderr:"%!t(string=)|%!b(string=)|%!d(string=)|%!o(string=)|%!O(string=)|%!c(string=)|%!U(string=)|%!f(string=)|%!F(string=)|%!e(string=)|%!E(string=)|%!g(string=)|%!G(string=)\n%!t(string=\xff\x00A)|%!b(string=\xff\x00A)|%!d(string=\xff\x00A)|%!o(string=\xff\x00A)|%!O(string=\xff\x00A)|%!c(string=\xff\x00A)|%!U(string=\xff\x00A)|%!f(string=\xff\x00A)|%!F(string=\xff\x00A)|%!e(string=\xff\x00A)|%!E(string=\xff\x00A)|%!g(string=\xff\x00A)|%!G(string=\xff\x00A)\n",canonicalStockFmt:true,
        },
        verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
            t.Helper()
            for _,root:=range []string{plain,readable}{
                raw:=string(readFile(root,"src/go/main.rs"))
                for _,verb:=range "tbdoOcUfFeEgG"{
                    marker:=fmt.Sprintf("verb: %du8, flags: 0u8, width: None, precision: None",verb)
                    if strings.Count(raw,marker)!=1{t.Fatalf("actual plain wrong-verb piece %c missing or duplicated",verb)}
                }
                if len(readFile(root,"src/go_fmt_scalar.rs"))==0{t.Fatal("actual reusable scalar formatter missing")}
            }
        },
    })
}
