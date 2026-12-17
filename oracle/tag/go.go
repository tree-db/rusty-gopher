package main

import (
 "fmt"
 "golang.org/x/text/internal/tag"
)

func main() {
 s:=tag.Index("AAA0AAA1AAB0ABA0aaa0xxxx\xff\xff\xff\xff")
 for i:=0;i<7;i++ {fmt.Printf("E %x\n",s.Elem(i))}
 for a:=0;a<255;a++ {
   keys:=[][]byte{{},{byte(a)},{byte(a),'A'},{'A','A',byte(a)},{'A','A','A',byte(a)}}
   for _,k:=range keys {
     idx:=s.Index(k); next:=-1
     if idx>=0 {next=s.Next(k,idx)}
     fmt.Printf("I %d %d %d\n",idx,next,tag.Compare("AAB0",k))
   }
 }
 for i:=0;i<256;i++ {for j:=0;j<256;j++ {
   b:=[]byte{byte(i),byte(j),'z'}
   ok:=tag.FixCase("AaA",b)
   fmt.Printf("F %t %x\n",ok,b)
 }}
}
