package main
type Flag bool
func(f Flag)Read(k int)int{if f{return k+10};return k}
func tick(trace []int,n int,v Flag)Flag{trace[0]=trace[0]*10+n;return v}
func worker(out chan any){out<-uint16(21)}
func main(){
 trace:=[]int{0}
 a,b,c:=Flag(false),Flag(true),Flag(false)
 one:=(!(a&&tick(trace,1,b))).Read(1)
 snap0:=trace[0]
 a,b,c=Flag(true),Flag(false),Flag(true)
 f:=(a&&(b||tick(trace,2,c))).Read
 snap1:=trace[0]
 a,b,c=Flag(false),Flag(true),Flag(false)
 two:=f(2)
 a,b,c=Flag(true),Flag(false),Flag(true)
 three:=Flag.Read((a&&tick(trace,3,b))||tick(trace,4,c),3)
 snap2:=trace[0]
 a,b,c=Flag(false),Flag(false),Flag(true)
 four:=Flag.Read(a&&(b||tick(trace,5,c)),4)
 a,b,c=Flag(true),Flag(true),Flag(false)
 five:=((a&&tick(trace,6,b))||tick(trace,7,c)).Read(5)
 snap3:=trace[0]
 out:=make(chan any,1);go worker(out)
 println(one,two,three,four,five,snap0,snap1,snap2,snap3,trace[0],bool(a),bool(b),bool(c),(<-out).(uint16))
}
