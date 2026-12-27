package main
type Runner struct{rows []int}
func(r *Runner) apply(op func([]int,int)[]int,a,b int)([]int,[]int){
 alias:=op;first:=alias(r.rows,a);second:=op(r.rows,b);return first,second
}
func worker(out chan any){out<-uint16(21)}
func main(){
 first:=&Runner{rows:[]int{6}}
 second:=&Runner{rows:[]int{80}}
 rs:=[]*Runner{first}
 rs=[]*Runner{second}
 out:=make(chan any,1);go worker(out)
 a,c:=rs[0].apply(func(v []int,d int)[]int{v[0]+=d;return v},3,7)
 println(a[0],c[0],first.rows[0],second.rows[0],(<-out).(uint16))
}
