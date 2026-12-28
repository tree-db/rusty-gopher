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
func contextual(){
 defer observe("interface conversion: interface {} is int, not float32")
 var v any=int(17)
 println(v.(float32))
}
func badByte(){
 defer observe("interface conversion: interface {} is uint8, not int32")
 var v any=byte(7)
 println(v.(rune))
}
func badRune(){
 defer observe("interface conversion: interface {} is int32, not uint8")
 var v any=rune(65)
 println(v.(byte))
}
func safeByte(){
 var v any=byte(8)
 println(v.(uint8),v==v)
}
func safeRune(){
 var v any=rune(65)
 println(v.(int32),v==v)
}
func main(){
 safeByte()
 safeRune()
 contextual()
 badByte()
 badRune()
 println("continued",observations)
}
