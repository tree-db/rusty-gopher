package main
import(
 "fmt"
 lib "example.invalid/initialized-library-resource-mixed-runtime-smoke"
)
func owned(v []byte)[]byte{
 if v==nil{return nil}
 out:=make([]byte,len(v));copy(out,v);return out
}
func show(label string,v []byte,e error){
 cls:="nil"
 if e==lib.Missing{cls="Missing"}else if e==lib.Other{cls="Other"}else if e!=nil{panic("unknown")}
 fmt.Printf("%s %t %x %s\n",label,v==nil,v,cls)
}
func main(){
 v,e:=lib.Direct(0);held:=owned(v);show("direct",held,e)
 v,e=lib.Via(1);show("flow",owned(v),e)
 v,e=lib.Direct(2);show("loop",owned(v),e)
 v,e=lib.Via(-1);show("empty",owned(v),e)
 v,e=lib.Direct(-1);show("nil",owned(v),e)
 show("held",held,nil)
 v,e=lib.Via(0);show("flow ok",owned(v),e)
}
