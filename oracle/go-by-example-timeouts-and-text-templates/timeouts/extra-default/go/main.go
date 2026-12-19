package main
import ( fm "fmt"; tm "time" )
func main() {
 a := make(chan string, 1)
 go func(){ tm.Sleep(160*tm.Millisecond); a <- "A: \xff\x00" }()
 select {
 case <-tm.After(30*tm.Millisecond): fm.Println("a expired")
 case v := <-a: fm.Println(v); default: fm.Println("busy")
 }
 b := make(chan string, 1)
 go func(){ tm.Sleep(30*tm.Millisecond); b <- "B: \x00\xff" }()
 select {
 case w := <-b: fm.Println(w)
 case <-tm.After(160*tm.Millisecond): fm.Println("b expired")
 }
}
