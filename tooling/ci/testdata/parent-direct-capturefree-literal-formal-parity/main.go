package main
func apply(op func([]int,int)[]int,rows []int,a,b int)([]int,[]int){
 alias:=op
 first:=alias(rows,a)
 second:=op(rows,b)
 return first,second
}
func worker(out chan any){out<-uint16(19)}
func main(){
 rows:=[]int{5,8}
 out:=make(chan any,1);go worker(out)
 first,second:=apply(func(v []int,d int)[]int{v[0]+=d;return v},rows,3,7)
 first[1]+=4
 println(rows[0],rows[1],first[0],second[1],(<-out).(uint16))
}
