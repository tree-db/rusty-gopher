package main
type Word int
func(w Word) Read(n int)int{return int(w)+n}
type Amount float64
func(a Amount) Read(n int)int{return int(a)+n}
type Bytes []byte
func(b Bytes) Size(n int)int{return len(b)+n}
type Inner struct{W,Other Word}
type Outer struct{Inner}
type PointerHolder struct{*Inner}
func next(trace []int,v Word)Word{trace[0]=trace[0]*10+int(v);return v}
func makeWord(trace []int,v Word)Word{trace[0]=trace[0]*10+9;return v+1}
func worker(out chan any){out<-uint16(21)}
func main(){
 out:=make(chan any,1);go worker(out)
 w:=Word(7)
 a:=(-w).Read(2);fa:=(-w).Read;w=Word(8);b:=fa(3)
 u,v:=Amount(2.5),Amount(3.5)
 c:=(u+v).Read(1);fc:=(u-v).Read;u,v=Amount(10),Amount(8);d:=fc(2)
 n:=12
 e:=Word(n).Read(4);fe:=Word(n).Read;n=99;f:=fe(5)
 holder:=Outer{Inner:Inner{W:20,Other:90}}
 g:=holder.W.Read(6);fg:=holder.W.Read;holder.W=55;h:=fg(7)
 pointer:=PointerHolder{Inner:&Inner{W:30,Other:99}}
 i:=pointer.W.Read(8);fi:=pointer.W.Read;pointer.W=60;j:=fi(9)
 data:=Bytes{1,2,3,4}
 k:=data[1:].Size(10);fk:=data[:2].Size;data=Bytes{9};l:=fk(11)
 trace:=[]int{0};w=Word(7)
 m:=makeWord(trace,next(trace,w)).Read(12)
 fm:=makeWord(trace,next(trace,w)).Read;traceAtBinding:=trace[0];w=Word(9);o:=fm(13)
 println(a,b,c,d,e,f,g,h,i,j,k,l,m,o,w,n,holder.W,pointer.W,len(data),trace[0],traceAtBinding,(<-out).(uint16))
}
