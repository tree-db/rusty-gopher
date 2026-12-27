package main
func apply(op func([]int,int)[]int,rows []int,a,b int)([]int,[]int){
 alias:=op
 first:=alias(rows,a)
 second:=op(rows,b)
 return first,second
}
func worker(out chan any){out<-uint16(17)}
func main(){
 rows:=[]int{4,7}
 out:=make(chan any,1);go worker(out)
 root:=func(v []int,d int)[]int{v[0]+=d;return v}
 copied:=root
 before:=copied(rows,2)
 snapshot:=before[0]
 first,second:=apply(copied,rows,3,5)
 first[1]+=4
 println(snapshot,rows[0],rows[1],before[0],first[0],second[1],(<-out).(uint16))
}
