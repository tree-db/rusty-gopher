package main

import (
    "fmt"
    "io"
)

type Source struct { calls int }
func (s *Source) Read(p []byte) (int,error) {
    s.calls += 100
    return 0,io.EOF
}
func (s *Source) WriteTo(w io.Writer) (int64,error) {
    s.calls++
    n,err := w.Write([]byte{65,66,67})
    return int64(n),err
}
type ReaderOnly struct { calls int }
func (s *ReaderOnly) Read(p []byte) (int,error) {
    s.calls++
    if s.calls > 1 { return 0,io.EOF }
    p[0] = 88
    return 1,nil
}
type Sink struct { writes, receives int }
func (s *Sink) Write(p []byte) (int,error) {
    s.writes += len(p)
    return len(p),nil
}
func (s *Sink) ReadFrom(r io.Reader) (int64,error) {
    s.receives++
    b := make([]byte,1)
    n,err := r.Read(b)
    if err != nil { return int64(n),err }
    wrote,err := s.Write(b[:n])
    return int64(wrote),err
}

func main() {
    a := &Source{}
    b := &Sink{}
    n,err := io.Copy(b,a)
    fmt.Println(n,err == nil,a.calls,b.writes,b.receives)
    c := &ReaderOnly{}
    d := &Sink{}
    n,err = io.Copy(d,c)
    fmt.Println(n,err == nil,c.calls,d.writes,d.receives)
}
