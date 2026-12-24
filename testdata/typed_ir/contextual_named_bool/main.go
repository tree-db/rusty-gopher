package main

type Flag bool
var calls int
func key() string { calls++; return "x" }
func pointerNil(p *int) Flag { return p == nil }

func main() {
    var p *int
    var isNil Flag = p == nil
    var notNil Flag = p != nil
    println(isNil,notNil,pointerNil(p))
    p = new(int)
    println(pointerNil(p))

    var sl []int
    var fn func()
    var iv any
    var nilSlice Flag = sl == nil
    var nilFunc Flag = fn == nil
    var nilInterface Flag = iv == nil
    println(nilSlice,nilFunc,nilInterface)

    m := map[string]int{"x": 7}
    var found Flag
    v,found := m[key()]
    println(v,found)
    println(calls)
    v,found = m["missing"]
    println(v,found)

    var boxed any = 8
    var asserted Flag
    n,asserted := boxed.(int)
    println(n,asserted)
    boxed = "ordinary"
    n,asserted = boxed.(int)
    println(n,asserted)

    var widened any
    widened,found = m["x"]
    n,asserted = widened.(int)
    println(n,found,asserted)
}
