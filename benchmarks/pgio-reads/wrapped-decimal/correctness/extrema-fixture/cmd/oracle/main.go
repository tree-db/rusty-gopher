package main

import ("fmt"; p "example.invalid/decimalprobe")
func main() {
 fmt.Println(p.Text(p.Signed(-128,-32768,-2147483648,-9223372036854775808,-9223372036854775808)))
 fmt.Println(p.Text(p.Signed(127,32767,2147483647,9223372036854775807,9223372036854775807)))
 fmt.Println(p.Text(p.Unsigned(255,65535,4294967295,18446744073709551615,18446744073709551615)))
 fmt.Println(p.Text(p.Unsigned(0,0,0,0,0)))
 cause:=p.Cause("bad\xff\x00")
 wrapped:=p.Decorate(-9223372036854775808,cause,18446744073709551615)
 fmt.Println(p.Text(wrapped),p.Link(wrapped,cause),p.Link(wrapped,p.Cause("bad\xff\x00")))
}
