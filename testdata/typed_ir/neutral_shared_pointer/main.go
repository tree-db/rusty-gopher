package main

type Inner struct{ A [3]int64 }
type Record struct{ N int64; Inner Inner }
type Envelope struct{ Link *int64; Count int64 }

func main() {
 root:=Record{1,Inner{[3]int64{2,3,4}}}
 p:=&root; alias:=p; a:=&root.N; b:=&root.Inner.A[1]
 println(p==alias,a==&p.N,b==&p.Inner.A[1],b!=&p.Inner.A[2],p!=new(Record))
 input:=make(chan *Record); ack:=make(chan *Record)
 go func(){q:=<-input;q.N=21;q.Inner.A[2]=43;ack<-q}()
 input<-p; returned:=<-ack
 println(returned==p,root.N,root.Inner.A[2],*a)
 root=Record{9,Inner{[3]int64{10,11,12}}}
 println(*a,*b,b==&root.Inner.A[1]); *b=77; println(root.Inner.A[1])
 projected:=make(chan *int64); done:=make(chan bool)
 go func(){q:=<-projected;*q=65;done<-true}()
 projected<-a; <-done; println(root.N,*a)
 snapshot:=root; root.N=72; println(snapshot.N,root.N)
 env:=Envelope{a,7}; copy:=env; env.Count=9; *copy.Link=73
 println(copy.Count,env.Count,copy.Link==env.Link,root.N)
 env.Link=new(int64); println(copy.Link!=env.Link,*copy.Link)
 var nilp *Record; println(nilp==nil,nilp==nilp,nilp!=p)
}
