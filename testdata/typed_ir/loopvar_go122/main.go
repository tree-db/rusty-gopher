package main
func main() {
	var f []func() int
	for i:=0;i<3;i++ {f=append(f,func()int{return i})}
	println(f[0](),f[1](),f[2]())
	var p []*int
	for _,x:=range []int{1,2,3}{p=append(p,&x)}
	println(*p[0],*p[1],*p[2],p[0]==p[2])
}
