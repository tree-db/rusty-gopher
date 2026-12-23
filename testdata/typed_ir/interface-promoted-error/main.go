package main

import "fmt"

type Base struct { N int }
func (b *Base) Add(n int) int { b.N += n; return b.N }
func (b *Base) Read() int { return b.N }
type Wrapper struct { *Base }
type Adds interface { Add(int) int }
type Complete interface { Adds; Read() int }
type Readable interface { Read() int }

type Message string
func (m Message) Error() string { return string(m) }

func main() {
    b := &Base{N:5}
    w := Wrapper{Base:b}
    var a Adds = w
    both, ok := a.(Complete)
    fmt.Println(ok, both.Add(3), both.Read())
    var r Readable = both
    fmt.Println(r.Read())
    var e error = Message("boom")
    fmt.Println(e != nil, e.Error())
}
