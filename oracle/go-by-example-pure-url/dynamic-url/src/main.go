package main
import ( output "fmt"; address "net"; uri "net/url" )
func main() {
 constSelfNotUsed := "postgres://a%2Bb:p%40ss@[fe80::1%25zone]:5555/caf%C3%A9%2Fx?k=one&k=two&space+key=a+b&raw=%FF&bad=%ZZ&drop;x=y&encoded=%3B&bare#fr%C3%A4g"
 node, failure := uri.Parse(constSelfNotUsed[:len(constSelfNotUsed)])
 if failure != nil { panic(failure) }
 output.Println(node.User)
 output.Println(node.User.Username())
 second, _ := node.User.Password()
 output.Println(second)
 first, last, _ := address.SplitHostPort(node.Host)
 output.Println(first)
 output.Println(last)
 output.Println(node.Path)
 output.Println(node.Fragment)
 q, _ := uri.ParseQuery(node.RawQuery)
 output.Println(q)
 output.Println(q["k"][1])
 output.Println(q["raw"][0])
}
