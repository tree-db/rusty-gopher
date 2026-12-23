package main
func pair(x int)(int,int){ return x*2,x+3 }
func positive(x int)bool { return x>0 }
func calculate(n int)(result int) {
    var a,b=2,5
    a,b=b,a
    x,y:=pair(a)
    result=x+y
outer:
    for i:=0;i<n;i++{
        if i==1 {continue}
        switch i {
        case 0:
            result+=b
            fallthrough
        case 2:
            result+=i+3
        default:
            result-=1
        }
        if result>30 {break outer}
    }
    for j:=range 3 {result+=j}
    if n<0||(n==4&&positive(result)){result++}
    return
}
func jump(x int)int { if x>=0 {goto done}; x+=2; done: return x }
var shared int
func change()int{shared=10;return 2}
func compound()int{shared=3;shared+=change();return shared}
func contextual(v int8)int8{if v==1.0{return v+2};return v-1}
func main(){println(calculate(4),calculate(0),calculate(-1),jump(1),jump(-4),compound(),contextual(1),contextual(4))}

