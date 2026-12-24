package main

var calls int
func sample() int { calls++; return calls+4 }
type count int

func boxed[T any](x T) *T { return new(x) }

func main() {
    p,q := new(sample()), new(sample())
    println(*p,*q,p!=q)
    println(calls)
    var a *int = new(7)
    var r *rune = new('z')
    var f *float64 = new(2.5)
    println(*a,*r,*f==2.5)
    var typed *count = boxed(count(9))
    println(*typed==count(9),*new(int)==0)

    arr:=[2]int{2,3}
    ap:=new(arr)
    arr[0]=17
    println((*ap)[0],arr[0])

    s:=[]int{4,5}
    sp:=new(s)
    s[0]=12
    s=[]int{33}
    println((*sp)[0],len(*sp),s[0])

    var missing *int
    mp:=new(missing)
    println(mp!=nil,*mp==nil)

    captured:=10
    cp:=new(func()int{captured++;return captured})
    println((*cp)(),(*cp)())
    println(captured)
}
