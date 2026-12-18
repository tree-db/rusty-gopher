package main

import ("fmt";"replay.invalid/latefield/late")
func catch(f func()) (status string) {
	status="ok"
	defer func(){if e:=recover();e!=nil{if e=="rhs"{status="rhs"}else{status="trap"}}}()
	f();return
}
func main(){
	for mode:=0;mode<6;mode++{
		a:=[]uint64{1,2,6}
		b:=[]uint64{3,4,5}
		m:=[]int{0}
		s:=&late.State{Values:a[:1]}
		if mode==5{s.Values=nil}
		status:=catch(func(){
		switch mode{
		case 0:late.Append(s,b[1:2],m)
		case 1:late.Append(s,b[1:2:2],m)
		case 2:late.AppendOrdinary(nil,m)
		case 3:late.AppendThrow(nil,m)
		case 4:late.AppendOrdinary(s,m)
		case 5:late.AppendOrdinary(s,m)
		}
		})
		// Observe whether the grown result aliases the appended-to source.
		if mode==1{s.Values[0]=7}
		fmt.Printf("%d:%s:%d:%v:%v:%v:%d\n",mode,status,m[0],a,b,s.Values,cap(s.Values))
	}
}
