package main
import (
 out "fmt"
 cut "strings"
)
func observed() string {
 out.Println("operand once")
 return "\xffx\x00\n\x00"
}
func main(){
 out.Println(cut.TrimRight(observed(), "\x00\n"))
 out.Println(cut.TrimRight("\xff\xc0x\xff\n\n", "\n"))
 out.Println(cut.TrimRight("\n\n", "\n"))
 out.Println(cut.TrimRight("no match\x00", "\n"))
 out.Println(cut.TrimRight("aAbaAba", "aAb"))
 out.Println(cut.TrimRight("", ""))
 out.Println(cut.TrimRight("\xff", ""))
}
