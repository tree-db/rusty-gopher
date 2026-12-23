package main

import (
    "fmt"
    "io"
)

type Source struct {
    data []byte
    pos int
}
func (s *Source) Read(p []byte) (int,error) {
    if s.pos == len(s.data) { return 0,io.EOF }
    n := copy(p,s.data[s.pos:])
    s.pos += n
    return n,nil
}
type Sink struct { total int }
func (s *Sink) Write(p []byte) (int,error) {
    s.total += len(p)
    return len(p),nil
}

func main() {
    src := &Source{data:[]byte{65,66,67}}
    dst := &Sink{}
    copied,err := io.Copy(dst,src)
    fmt.Println(copied,err == nil,dst.total,src.pos)

    next := &Source{data:[]byte{70,71,72,73,74}}
    buf := make([]byte,4)
    n,err := io.ReadAtLeast(next,buf,3)
    fmt.Println(n,err == nil,int(buf[0]),int(buf[3]),next.pos)

    last := &Source{data:[]byte{80,81,82}}
    final := make([]byte,3)
    n,err = io.ReadFull(last,final)
    fmt.Println(n,err == nil,int(final[0]),int(final[2]))
}
