package main
import bin "encoding/binary"

var visits int
func sample() []byte {
    visits++
    return []byte{0xac,0x02}
}
func main() {
    buf := []byte{7,0xac,0x02,42}
    a,n := bin.Uvarint(buf[1:])
    b,m := bin.Uvarint(buf[1+n:])
    println(a,n,b,m)
    s,sn := bin.Varint([]byte{0x53})
    t,tn := bin.Varint([]byte{0x54})
    println(s,sn,t,tn)
    u,un := bin.Varint([]byte{0xac,0x02})
    v,vn := bin.Varint([]byte{0xad,0x02})
    println(u,un,v,vn)
    value,count := bin.Uvarint(sample())
    println(value,count)
    _,count = bin.Uvarint(sample())
    println(count)
    bin.Varint(sample())
    println(visits)
}
