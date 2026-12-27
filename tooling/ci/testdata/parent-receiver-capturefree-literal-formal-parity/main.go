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
 other:=&Runner{rows:[]int{80,90}}
 out:=make(chan any,1);go worker(out)
 first,second:=r.apply(func(v []int,d int)[]int{v[0]+=d;return v},3,7)
 first[1]+=4
 println(rows[0],rows[1],first[0],second[1],other.rows[0],(<-out).(uint16))
}
