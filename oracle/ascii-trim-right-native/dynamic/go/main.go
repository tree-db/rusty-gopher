package main
import ("fmt";"strings")
func do(s,c string) string {return strings.TrimRight(s,c)}
func main(){fmt.Println(do("abc","c"))}
