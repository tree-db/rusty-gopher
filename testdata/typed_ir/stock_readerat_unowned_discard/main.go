package main

import "io"

type positional struct{ calls int }
func (r *positional) ReadAt(p []byte,off int64)(int,error) {
    r.calls++
    if len(p)==0{return 0,nil}
    p[0]=byte(off)
    return 1,nil
}

type unrelated interface{ ReadAt(struct{ X int }) int }
type different struct{}
func (*different) ReadAt(x struct{ X int })int{return x.X+1}

func main(){
    r:=&positional{}
    var at io.ReaderAt=r
    p:=[]byte{9,9,9}
    at.ReadAt(p[0:1],31)
    n,e:=at.ReadAt(p[1:2],42)
    var other unrelated=&different{}
    v:=other.ReadAt(struct{ X int }{X:5})
    println("discard-and-read",p[0],p[1],p[2],n,e==nil,r.calls,v)
}
