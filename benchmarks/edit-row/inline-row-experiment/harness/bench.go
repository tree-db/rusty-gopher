package main
import(
 "bytes";"encoding/hex";"fmt";"os";"runtime";"strconv";"time"
 p "github.com/agnivade/levenshtein"
)
func decode(s []byte)string{if bytes.Equal(s,[]byte("-")){return ""};v,err:=hex.DecodeString(string(s));if err!=nil{panic(err)};return string(v)}
var allocationSink []byte
func main(){
 in,err:=os.ReadFile(os.Args[1]);if err!=nil{panic(err)}
 n,err:=strconv.Atoi(os.Args[2]);if err!=nil{panic(err)}
 var pairs [][2]string
 for _,l:=range bytes.Split(bytes.TrimSuffix(in,[]byte("\n")),[]byte("\n")){a,b,ok:=bytes.Cut(l,[]byte(" "));if !ok{panic("invalid line")};pairs=append(pairs,[2]string{decode(a),decode(b)})}
 if os.Args[3]=="check"{for _,q:=range pairs{fmt.Printf("%d %d\n",p.ComputeDistance(q[0],q[1]),p.ComputeDistance(q[1],q[0]))};return}
 _=p.ComputeDistance(pairs[0][0],pairs[0][1])
 var pre,post runtime.MemStats;var sum uint64
 if os.Args[3]=="cal-zero" || os.Args[3]=="cal-one"{
  runtime.ReadMemStats(&pre)
  for i:=0;i<n;i++{if os.Args[3]=="cal-one"{allocationSink=make([]byte,640);allocationSink[0]=byte(i)};sum+=uint64(i)}
  runtime.ReadMemStats(&post)
  fmt.Println(post.Mallocs-pre.Mallocs,post.TotalAlloc-pre.TotalAlloc,sum);return
 }
 if os.Args[3]=="alloc"{runtime.ReadMemStats(&pre)}
 start:=time.Now()
 for i:=0;i<n;i++{q:=pairs[i%len(pairs)];sum+=uint64(p.ComputeDistance(q[0],q[1]))}
 value:=uint64(time.Since(start).Nanoseconds())
 if os.Args[3]=="alloc"{runtime.ReadMemStats(&post);fmt.Println(post.Mallocs-pre.Mallocs,post.TotalAlloc-pre.TotalAlloc,sum);return}
 fmt.Println(value,sum)
}
