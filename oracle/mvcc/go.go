package main
import("fmt";"treedb.dev/internal/mvcckey")
var rng uint32=142091
func next() byte {rng=rng*1664525+1013904223;return byte(rng>>24)}
func errnum(err error) int {switch err {case nil:return 0;case mvcckey.ErrZeroTimestamp:return 1;case mvcckey.ErrKeyTooLarge:return 2;case mvcckey.ErrWrongNamespace:return 3;case mvcckey.ErrMalformedKey:return 4};panic(err)}
func out(prefix string,b []byte,e error){fmt.Printf("%s %t %d %d %x %d\n",prefix,b==nil,len(b),cap(b),b,errnum(e))}
func check(k []byte,i int){
 ts:=uint64(i) | (1<<63)
 n,e:=mvcckey.EncodedLen(k);fmt.Printf("L %d %d\n",n,errnum(e))
 p,e:=mvcckey.Encode(k,ts);out("P",p,e)
 ap,e:=mvcckey.Append([]byte{8,9},k,ts);out("A",ap,e)
 ap,e=mvcckey.Append([]byte{8,9},k,0);out("Z",ap,e)
 for _,dst:=range [][]byte{nil,{7,6}}{
   b,t,e:=mvcckey.DecodeAppend(dst,p);fmt.Printf("T %d\n",t);out("D",b,e)
 }
 b,t,e:=mvcckey.Decode(p);fmt.Printf("T %d\n",t);out("D",b,e)
 lo,e:=mvcckey.AppendKeyVersionsLower(nil,k);out("l",lo,e)
 hi,e:=mvcckey.AppendKeyVersionsUpper(nil,k);out("h",hi,e)
 lp,e:=mvcckey.AppendLogicalPrefixLower(nil,k);out("a",lp,e)
 hp,e:=mvcckey.AppendLogicalPrefixUpper(nil,k);out("z",hp,e)
 for _,q:=range [][]byte{p,lo,hi,append([]byte{9},p...)}{
  a,ok:=mvcckey.VersionAffinityPrefix(q);fmt.Printf("F %t %t %x\n",mvcckey.InNamespace(q),ok,a)
  b,ok:=mvcckey.VersionPrefix(q);fmt.Printf("V %t %x\n",ok,b)
  c,ok:=mvcckey.ExactVersionRange(q,hi);fmt.Printf("X %t %x\n",ok,c)
 }
 if p!=nil{
  // Prefix deliberately borrows the original encoded backing.
  prefix,ok:=mvcckey.VersionPrefix(p);if !ok{panic("version prefix")}
  prefix[0]=42;fmt.Printf("S %d\n",p[0])
 }
}
func main(){
 out("N",mvcckey.AppendNamespaceLower([]byte{3}),nil)
 out("U",mvcckey.AppendNamespaceUpper([]byte{3}),nil)
 for i:=0;i<1800;i++{
  k:=make([]byte,i%47);for j:=range k{k[j]=next();if k[j]%5==0{k[j]=0}}
  check(k,i)
 }
 for _,n:=range []int{32758,32759,65517,65518,65519,65535,65536}{
  for _,fill:=range []byte{0,255}{
   k:=make([]byte,n);for j:=range k{k[j]=fill};p,e:=mvcckey.Encode(k,1);fmt.Printf("B %d %d %d %d\n",n,fill,len(p),errnum(e))
  }
 }
 for i:=0;i<2240;i++{
   q,_:=mvcckey.Encode([]byte{2,0,255,1},1)
   if i%2==0 { q=q[:i%len(q)] } else {q[i%len(q)]=next()}
   b,t,e:=mvcckey.DecodeAppend([]byte{3},q);fmt.Printf("M %d\n",t);out("m",b,e)
 }
}
