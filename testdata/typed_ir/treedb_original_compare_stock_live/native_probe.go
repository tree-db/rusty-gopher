package main
import (
    "fmt"
    "os"
    "treedb.dev/internal/tree"
)
func dump(s []byte)string{return fmt.Sprintf("%t/%d/%d/%x",s==nil,len(s),cap(s),s)}
func main(){
    probe:=func(label string,a,b []byte){
        fmt.Fprintf(os.Stderr,"%s\t%s\t%s\t%d\n",label,dump(a),dump(b),tree.RustyGopherCompareWitness(a,b))
    }
    probe("nil-nil",nil,nil)
    probe("nil-empty",nil,[]byte{})
    probe("empty-zero",[]byte{},[]byte{0})
    probe("prefix",[]byte{0,255},[]byte{0,255,0})
    probe("unsigned-short",[]byte{255},[]byte{128})
    probe("unsigned-reverse",[]byte{128},[]byte{255})
    probe("word-equal",[]byte{1,2,3,4,5,6,7,8},[]byte{1,2,3,4,5,6,7,8})
    probe("word-first",[]byte{0,255,255,255,255,255,255,255},[]byte{128,0,0,0,0,0,0,0})
    probe("word-last",[]byte{1,2,3,4,5,6,7,255},[]byte{1,2,3,4,5,6,7,128})
    probe("word-unsigned",[]byte{255,0,0,0,0,0,0,0},[]byte{127,255,255,255,255,255,255,255})
    probe("word-vs-prefix",[]byte{1,2,3,4,5,6,7,8},[]byte{1,2,3,4,5,6,7})
    a:=[]byte{99,1,2,3,4,5,6,7,8,99}
    b:=[]byte{77,1,2,3,4,5,6,7,8,66,55}
    probe("word-shifted",a[1:9],b[1:9])
    b[8]=9
    probe("word-shifted-last",a[1:9],b[1:9])
    tail:=[]byte{1,255,255,255,255,255,255,255}
    probe("cap-tail",tail[:1],[]byte{1,0,0,0,0,0,0,0})
}
