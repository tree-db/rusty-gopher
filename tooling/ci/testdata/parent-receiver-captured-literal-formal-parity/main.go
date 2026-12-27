package main
type Runner struct{rows []int}
func(r *Runner) apply(op func([]int,int)[]int,a,b int)([]int,[]int){
 alias:=op
 first:=alias(r.rows,a)
 second:=op(r.rows,b)
 return first,second
}
func worker(out chan any){out<-uint16(21)}
func main(){
 rows:=[]int{6,9}
 r:=&Runner{rows:rows}
 count:=1
 scratch:=[]int{5}
 old:=scratch
 out:=make(chan any,1);go worker(out)
 first,second:=r.apply(func(v []int,d int)[]int{count+=d;scratch[0]+=count;v[0]+=scratch[0];scratch=[]int{scratch[0]+2};return v},3,7)
 first[1]+=4
 println(rows[0],second[1],old[0],scratch[0],count,(<-out).(uint16))
}
