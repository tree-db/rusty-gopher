package main
type Word int
func(w Word) Read(n int)int{return int(w)+n}
type Flag bool
func(f Flag) Read(n int)int{if f{return n+10};return n}
func number(trace []int,n Word)Word{trace[0]=trace[0]*10+int(n);return n}
func touch(trace []int,v Flag)Flag{trace[0]++;return v}
func worker(out chan any){out<-uint16(21)}
func main(){
 out:=make(chan any,1);go worker(out)
 trace,counter:=[]int{0},[]int{0}
 seven,three,two,four:=Word(7),Word(3),Word(2),Word(4)
 x:=(number(trace,seven)-number(trace,three)).Read(2)
 f:=(number(trace,two)+number(trace,four)).Read
 traceAtBinding:=trace[0]
 y:=f(3)
 i:=1;buckets:=[]Word{11,22,33}
 z:=buckets[i+1].Read(5)
 g:=buckets[i-1].Read
 w:=g(2)
 no,yes:=Flag(false),Flag(true)
 u:=(no&&touch(counter,yes)).Read(5)
 h:=(yes||touch(counter,no)).Read
 skipAtBinding:=counter[0]
 v:=h(6)
 p:=(yes&&touch(counter,yes)).Read(7)
 j:=(no||touch(counter,yes)).Read
 takenAtBinding:=counter[0]
 q:=j(8)
 values:=map[Flag]Word{false:40,true:80}
 m:=values[yes&&touch(counter,no)].Read(3)
 k:=values[no&&touch(counter,yes)].Read
 n:=k(4)
 println(x,y,z,w,u,v,p,q,m,n,trace[0],counter[0],traceAtBinding,skipAtBinding,takenAtBinding,(<-out).(uint16))
}
