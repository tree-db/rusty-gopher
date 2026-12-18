package main

import ("fmt";"replay.invalid/latefield/late")
func capture(f func()) (kind string) {
	kind="ok"
	defer func(){if v:=recover();v!=nil{if s,ok:=v.(string);ok&&s=="rhs"{kind="rhs"}else{kind="trap"}}}()
	f()
	return
}
func main(){
	for mode:=0;mode<5;mode++{
		a:=[]uint64{1,2}
		b:=[]uint64{3,4}
		m:=[]int{0}
		s:=&late.State{Values:a}
		status:=capture(func(){
		switch mode{
		case 0:late.Rebind(s,0,b[1:],m)
		case 1:late.Rebind(s,0,b[:0],m)
		case 2:late.Store(s,2,m)
		case 3:late.Store(nil,0,m)
		case 4:late.Throw(nil,2,m)
		}
		})
		fmt.Printf("%d:%s:%d:%v:%v:%d\n",mode,status,m[0],a,b,len(s.Values))
	}
}
