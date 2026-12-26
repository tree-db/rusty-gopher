package main

import (
    "fmt"
    lib "example.invalid/initialized-library-raw-string-smoke"
)

func main() {
    absent, e := lib.NewToken("", false)
    fmt.Printf("absent %t %t\n", absent == nil, e == lib.Unavailable)
    caller := []byte{0x81,0,0xf5,0x6d}
    token,e := lib.NewToken(string(caller),true)
    if e != nil { panic("unexpected token error") }
    held := token.Contents()
    caller[0] = 0x22
    fmt.Printf("raw %x retained %x caller %x\n", held, token.Contents(), caller)
    closed := token.Close()
    closedNil := token.Contents()==nil
    empty,e := lib.NewToken("",true)
    if e != nil { panic("unexpected empty token error") }
    contents := empty.Contents()
    fmt.Printf("empty %t %d\n", contents == nil,len(contents))
    fmt.Printf("close %t %t held %x\n",closed,closedNil,held)
}
