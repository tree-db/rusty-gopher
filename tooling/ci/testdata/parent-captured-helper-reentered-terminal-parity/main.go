package main
type Runner struct{rows []int}
func(r *Runner) apply(op func([]int,int)[]int,a,b int)[]int{
 alias:=op
 result:=r.rows
 for step:=a;step<=b;step+=4{
  result=alias(r.rows,step)
 }
 return result
}
func worker(out chan any){out<-uint16(21)}
func main(){
 rows:=[]int{6,9};r:=&Runner{rows:rows}
 count:=1;scratch:=[]int{5};old:=scratch
 out:=make(chan any,1);go worker(out)
 last:=r.apply(func(v []int,d int)[]int{count+=d;scratch[0]+=count;v[0]+=scratch[0];scratch=[]int{scratch[0]+2};return v},3,7)
 last[1]+=4
 println(rows[0],rows[1],old[0],scratch[0],count,(<-out).(uint16))
}
