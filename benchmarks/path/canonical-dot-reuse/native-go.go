package main
import("bytes";"encoding/hex";"fmt";"os";"path";"runtime";"strconv";"time")
func parse(p []byte)[]string{
 var lines []string
 for _,q:=range bytes.Split(bytes.TrimSuffix(p,[]byte("\n")),[]byte("\n")){
   if string(q)=="-" {lines=append(lines,"");continue}
   v,e:=hex.DecodeString(string(q));if e!=nil{panic(e)};lines=append(lines,string(v))
 }
 return lines
}
func output(s string)string{if s==""{return "-"};return hex.EncodeToString([]byte(s))}
var sink string
func main(){
 file,e:=os.ReadFile(os.Args[1]);if e!=nil{panic(e)}
 cases:=parse(file); mode:=os.Args[2]
 if mode=="check" {for _,s:=range cases {fmt.Println(output(path.Clean(s)))};return}
 if mode=="alloc-rows" {
    for _,s:=range cases {
        sink=path.Clean(s);var b,a runtime.MemStats;runtime.ReadMemStats(&b)
        for j:=0;j<100;j++{sink=path.Clean(s)}
        runtime.ReadMemStats(&a)
        fmt.Printf("%s %d %d\n",output(s),a.Mallocs-b.Mallocs,a.TotalAlloc-b.TotalAlloc)
    }
    return
 }
 n,e:=strconv.Atoi(os.Args[3]);if e!=nil{panic(e)}
 for _,s:=range cases {sink=path.Clean(s)}
 var b,a runtime.MemStats
 if mode=="alloc" {runtime.ReadMemStats(&b)}
 st:=time.Now();var sum uint64
 for j:=0;j<n;j++ {
    x:=path.Clean(cases[j%len(cases)])
    // Match Rust checksum while retaining a final output across the call.
    sink=x;sum+=uint64(len(x));if len(x)>0{sum+=uint64(x[0])+uint64(x[len(x)-1])}
 }
 delta:=uint64(time.Since(st).Nanoseconds())
 if mode=="alloc" {runtime.ReadMemStats(&a);fmt.Println(a.Mallocs-b.Mallocs,a.TotalAlloc-b.TotalAlloc,sum);return}
 fmt.Println(delta,sum)
}
