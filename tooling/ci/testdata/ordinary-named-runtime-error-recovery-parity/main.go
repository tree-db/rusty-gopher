package main
var observations int
func observe(want string){
 v:=recover()
 if v==nil{panic("missing runtime panic")}
 got:=v.(error).Error()
 if got!=want{panic("want: "+want+"; have: "+got)}
 observations++
 println(got)
}
func quotient(a,b int){println(a/b)}
func trap(a,b int,want string){defer observe(want);quotient(a,b)}
func main(){trap(12,0,"runtime error: integer divide by zero");println("continued",observations)}
