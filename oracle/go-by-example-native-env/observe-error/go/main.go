package main
import ( out "fmt"; process "os"; words "strings" )
func main(){
 out.Println("before:",process.Getenv("BAR"),process.Getenv(""),process.Getenv("MISSING"))
 process.Setenv("BAR","left=right")
 process.Setenv("NEW","\xff raw")
 e:=process.Setenv("BAR","last"); out.Println(e)
 out.Println("after:",process.Getenv("BAR"),process.Getenv("NEW"))
 for _,record:=range process.Environ(){
  p:=words.SplitN(record,"=",2)
  out.Println(p[0])
 }
 process.Setenv("tail","")
 for _,line:=range process.Environ(){
  key:=words.SplitN(line,"=",2)
  out.Println(key[0])
 }
}
