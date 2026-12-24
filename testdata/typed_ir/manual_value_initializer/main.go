package main

var before uint32 = 7
var after = seed.value + before

func init() {
    println(before, after)
}

func main() {
    p := &seed
    println(p.tag, p.value, after)
    p.tag += 2
    println(seed.tag)
}
