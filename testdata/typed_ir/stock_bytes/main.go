package main

import bb "bytes"

var visits int

func sample(s []byte) []byte {
    visits++
    return s
}

func Compare(a, b []byte) int { return 10+len(a)+len(b) }

func main() {
    var missing []byte
    empty := []byte{}
    println(bb.Equal(missing,empty),bb.Compare(missing,empty))
    a := []byte{0,0x80,0xff,1}
    b := []byte{0,0x80,0xff,2}
    println(bb.Equal(a,b),bb.Compare(a,b),bb.Compare(b,a))
    println(bb.Equal(a[:3],b[:3]),bb.Compare(a[:3],b[:3]),bb.Compare(a[:3],b))
    println(bb.Compare([]byte{0xff},[]byte{0x80}),bb.Compare([]byte{0x80},[]byte{0xff}))
    backing := []byte{3,4,3}
    x,y := backing[:2],backing[1:]
    println(bb.Equal(x,y),bb.Compare(x,y))
    backing[1] = 3
    println(bb.Equal(x,y),bb.Compare(x,y),bb.Compare(x,x))
    println(bb.Compare(sample(a),sample(b)),bb.Equal(sample(a),sample(a)))
    bb.Equal(sample(x),sample(y))
    println(visits)
    println(Compare(a,b))
}
