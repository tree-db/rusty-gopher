package main

type Packet struct{
 Code int
 Spare []int
}
var observations int

func observe(want string){
 v:=recover()
 if v==nil{panic("missing runtime panic")}
 got:=v.(error).Error()
 if got!=want{panic("want: "+want+"; have: "+got)}
 observations++
 println(got)
}
func badAssert(){
 defer observe("interface conversion: interface {} is int, not float32")
 var item int=17
 v:=any(item)
 println(v.(float32))
}
func badCompare(){
 defer observe("runtime error: comparing uncomparable type main.Packet")
 var item Packet
 v:=any(item)
 println(v!=v)
}
func badMap(){
 defer observe("runtime error: hash of unhashable type main.Packet")
 var item Packet
 v:=any(item)
 m:=make(map[any]int)
 m[v]=1
}
func safe(){
 var item int=17
 v:=any(item)
 println(v.(int),v==v)
 m:=make(map[any]int)
 m[v]=5
 println(m[v])
}
func main(){
 safe()
 badAssert()
 badCompare()
 badMap()
 println("continued",observations)
}
