package main
type Runner[T any] struct{value T}
func(r *Runner[T]) apply(op func(T)T)T{return op(r.value)}
func(r *Runner[T]) other(op func(T)T)T{return op(r.value)}
func worker(out chan any){out<-uint16(21)}
func main(){
 r:=&Runner[int]{value:7}
 out:=make(chan any,1);go worker(out)
 n:=r.apply(func(v int)int{return v+2})
 println(n,(<-out).(uint16))
}
