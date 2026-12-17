package main
import("fmt"; "golang.org/x/text/internal/stringset"; "strings")
func render(s stringset.Set){
 fmt.Printf("S %d %d %d %x\n",s.Len(),len(s.Index),cap(s.Index),s.Data)
 for j:=0;j<s.Len();j++{fmt.Printf("E %x %d\n",s.Elem(j),stringset.Search(&s,s.Elem(j)))}
}
func main(){
 vocab:=[]string{"","A","aa","banana","moon","∫","🐈","\xff"}
 for mask:=0;mask<256;mask++{
  b:=stringset.NewBuilder(); var snap stringset.Set
  for j,s:=range vocab{
   if j==4{snap=b.Set()}
   if mask&(1<<j)!=0{b.Add(s,s)}
  }
  for j,s:=range vocab{
   if mask&(1<<j)!=0{b.Add([]string{s}...)}
   fmt.Printf("I %d %d\n",j,b.Index(s))
  }
  current:=b.Set();render(snap);render(current);fmt.Printf("M %d\n",stringset.Search(&current,"not there"))
 }
 b:=stringset.NewBuilder();b.Add(strings.Repeat("x",65535))
 s:=b.Set();fmt.Printf("B %d %d %d\n",s.Len(),len(s.Data),s.Index[1])
 defer func(){fmt.Printf("P %t\n",recover()!=nil)}()
 b.Add("y")
}
