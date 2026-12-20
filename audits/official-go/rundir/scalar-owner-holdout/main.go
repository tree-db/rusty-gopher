package main
import ("fmt"; "example.test/scalarhold/slot")
func main() {
 var zero slot.Parcel[int]
 var empty slot.Parcel[string]
 fmt.Println(zero.Read(), empty.Read() == "")
 ptr:=&zero
 slot.Move(ptr, -42)
 land:=zero
 ptr.Store(23)
 fmt.Println(land.Read(), slot.Peek(&zero), ptr.Read())
 p:=new(slot.Parcel[string])
 alias:=p
 p.Store("a")
 slot.Move(alias, "\xff\000A")
 fmt.Println(slot.Peek(p))
}
