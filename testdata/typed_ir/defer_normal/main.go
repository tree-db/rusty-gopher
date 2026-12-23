package main

var trace int
func note(v int){trace=trace*10+v}
func named(start int)(result int){
    result=start
    defer func(v int){note(v);result+=v}(2)
    defer func(){note(3);result*=2}()
    return result+1
}
func unnamed(x int)int{
    defer func(v int){note(v);x=99}(4)
    return x+1
}
func blank()(_ int){defer note(5);return 9}
func sampled(){x:=1;defer note(x);x=9}
func bare()(r int){r=2;defer func(){r++}();return}
func main(){
    a:=named(3);println(a,trace)
    b:=unnamed(7);println(b,trace)
    c:=blank();println(c,trace)
    sampled();println(trace)
    d:=bare();println(d)
}
