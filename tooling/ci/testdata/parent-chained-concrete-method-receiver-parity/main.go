package main
type Word struct{n int}
func(w Word) Next(trace []int)Word{trace[0]=trace[0]*10+w.n;return Word{w.n+1}}
func(w Word) Read(trace []int)int{trace[0]=trace[0]*10+w.n;return w.n}
func worker(out chan any){out<-uint16(21)}
func main(){
 trace:=[]int{0}
 w:=Word{3}
 f:=w.Next(trace).Read
 bound:=trace[0]
 w=Word{7}
 a:=f(trace)
 immediate:=w.Next(trace).Read(trace)
 println(a,immediate,bound,trace[0],w.n)
 out:=make(chan any,1);go worker(out)
 println((<-out).(uint16))
}
