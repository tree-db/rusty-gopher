package main
import("fmt";"encoding/hex"; "gopher.example/slicewriter-replay/internal/coverage/slicewriter")
func status(e error) string {if e==nil{return "nil"};return hex.EncodeToString([]byte(e.Error()))}
func main(){
 var w slicewriter.WriteSeeker
 n,e:=w.Write(nil);fmt.Printf("zero %d %s %t\n",n,status(e),w.BytesWritten()==nil)
 n,e=w.Write([]byte{1,2});fmt.Printf("start %d %s %x %d\n",n,status(e),w.BytesWritten(),cap(w.BytesWritten()))
 keep:=w.BytesWritten();w.Seek(1,0);w.Write([]byte{9});fmt.Printf("overlap %x %x\n",keep,w.BytesWritten())
 w.Seek(1,0);p:=[]byte{0xcc,0xcc,0xcc};n,e=w.Read(p);fmt.Printf("short %d %s %x\n",n,status(e),p)
 n,e=w.Read(p);fmt.Printf("eof %d %s %x\n",n,status(e),p)
 body:=make([]byte,513);for i:=range body{body[i]=0x5a};w.Write(body);keep[0]=0x44
 fmt.Printf("grow %x %x %d %d\n",keep,w.BytesWritten()[:3],len(w.BytesWritten()),cap(w.BytesWritten()))
 for mode:=-1;mode<=4;mode++{for _,delta:=range []int64{-600,-1,0,1,511,514,515,600}{w.Seek(3,0);next,err:=w.Seek(delta,mode);current,_:=w.Seek(0,1);fmt.Printf("seek %d %d %d %d %s\n",mode,delta,next,current,status(err))}}
}
