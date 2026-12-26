package main
import(
 "fmt"
 lib "example.invalid/initialized-library-resource-mixed-runtime-smoke"
)
func open(mode int)*lib.Reader{
 r,e:=lib.Open(mode)
 cls:="nil"
 if e==lib.Missing{cls="Missing"}else if e==lib.Other{cls="Other"}else if e!=nil{panic("unknown")}
 fmt.Println("open",mode,r==nil,cls)
 return r
}
func main(){
 if open(0)!=nil{panic("unexpected handle")}
 r:=open(1)
 fmt.Println("partial",r.Read(),r.Divide(1))
 fmt.Println("close",r.Close(),r.Close())
 r=open(2)
 fmt.Println("success",r.Read())
}
