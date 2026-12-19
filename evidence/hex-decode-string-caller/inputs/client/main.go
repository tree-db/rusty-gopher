package main
import ("errors"; hx "encoding/hex"; "fmt")
func check(s string) {
    b, err := hx.DecodeString(s)
    fmt.Println(len(b), cap(b), b == nil)
    for _, v := range b[:cap(b)] { fmt.Println(v) }
    if err != nil { fmt.Println(err.Error()) }
}
func main() {
    check("")
    check("aB00Ff")
    check("61Z020")
    check("61fZ")
    check("61F")
    check("61Z")
    check("!")
    check("\xff")
    check("\xc3\xa9")
    check("00\x00\xff")
    check("00\xa0")
    check("00\xa1")
    _, a := hx.DecodeString("00z0")
    _, b := hx.DecodeString("00z")
    _, other := hx.DecodeString("00y0")
    _, odd := hx.DecodeString("f")
    _, odd2 := hx.DecodeString("000")
    sameText := errors.New(a.Error())
    fmt.Println(a == b, a == other, odd == odd2, odd == a, a == sameText)
    one, _ := hx.DecodeString("0aFf")
    two, _ := hx.DecodeString("0aFf")
    shadow := one[:]
    one[0] = 99
    fmt.Println(shadow[0], two[0])
}
