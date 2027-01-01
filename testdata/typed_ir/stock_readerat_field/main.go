package main

import "io"

type localReader struct {
    b byte
    calls int
}

func (r *localReader) ReadAt(p []byte, off int64) (int,error) {
    r.calls++
    if len(p)==0 { return 0,nil }
    p[0]=byte(int64(r.b)+off)
    return 1,nil
}

type readerPair struct {
    first io.ReaderAt
    second io.ReaderAt
}

func (rr readerPair) invoke(other readerPair, p []byte, off int64) (int,error) {
    if other.second==nil { println("unexpected nil alternate") }
    return rr.first.ReadAt(p,off)
}

func main() {
    a:=&localReader{b:50}
    z:=&localReader{b:80}
    rr:=readerPair{first:a,second:z}
    other:=readerPair{first:z,second:a}
    p:=[]byte{9,9,9}
    n,e:=rr.invoke(other,p[1:2],3)
    println("field-read",n,e==nil,p[0],p[1],p[2],a.calls,z.calls)
    n,e=other.invoke(rr,p[0:1],2)
    println("different-parent",n,e==nil,p[0],p[1],p[2],a.calls,z.calls)
}
