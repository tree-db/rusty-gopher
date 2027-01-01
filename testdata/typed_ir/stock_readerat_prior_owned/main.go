package main

import "io"

type localReader struct {
    b byte
    calls int
}

func (r *localReader) ReadAt(p []byte, off int64) (int,error) {
    r.calls++
    if off<0 { return 0,io.EOF }
    if len(p)==0 { return 0,nil }
    p[0]=byte(int64(r.b)+off)
    return 1,nil
}

type port interface { io.ReaderAt }

func args(p []byte, off int64) ([]byte,int64) { return p,off }

func main() {
    r:=&localReader{b:70}
    var at io.ReaderAt=r
    p:=[]byte{9,9,9,9}
    // An independently checked canonical io.EOF load owns this import
    // before the new ReaderAt-only admission is considered.
    _,e:=at.ReadAt(p[0:1],-1)
    println("prior-eof",e==io.EOF,r.calls,p[0])
    at.ReadAt(p[0:1],1)
    println("discard",p[0],r.calls)
    n,e:=at.ReadAt(args(p[1:2],2))
    println("tuple",n,e==nil,p[1],r.calls)
    var embedded port=r
    n,e=embedded.ReadAt(p[2:3],3)
    println("embedded",n,e==nil,p[2],r.calls)
    captured:=func(dst []byte,off int64)(int,error){return at.ReadAt(dst,off)}
    n,e=captured(p[3:4],4)
    println("capture",n,e==nil,p[3],r.calls)
    bound:=at.ReadAt
    n,e=bound(p[0:1],5)
    println("method-value",n,e==nil,p[0],r.calls)
    methodExpr:=io.ReaderAt.ReadAt
    n,e=methodExpr(at,p[1:2],6)
    println("method-expression",n,e==nil,p[1],r.calls)
}
