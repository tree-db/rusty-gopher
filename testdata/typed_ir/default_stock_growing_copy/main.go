package main

type Copier interface { Copy([]byte) []byte }
type Rows struct { row []byte }
func (r *Rows) Copy(dst []byte) []byte {
 v:=r.row
 if v==nil{return nil}
 return append(dst[:0],v...)
}
var escaped []byte
func observe(c Copier, dst []byte) []byte {
 result:=c.Copy(dst)
 escaped=result
 return result
}
var callCopy = observe
func main(){
 for _,n:=range []int{-1,0,1,2,3,7,8,9,16,31,32,33,63,64,127,128,255,256,257,511,512,513,1024,4097}{
  var v []byte
  if n>=0{v=make([]byte,n);for j:=range v{v[j]=byte(j*17+3)}}
  r:=&Rows{row:v}
  out:=callCopy(r,nil)
  if len(out)==0{println("nil-copy",n,out==nil,len(out),cap(out));continue}
  first,last:=out[0],out[len(out)-1]
  out[0]=99
  println("nil-copy",n,out==nil,len(out),cap(out),first,last,v[0],out[0],escaped[0])
 }
 for _,capHint:=range []int{2,8,257}{
  dst:=make([]byte,0,capHint)
  backing:=dst[:capHint]
  backing[0]=11
  v:=[]byte{17,18,19}
  out:=callCopy(&Rows{row:v},dst)
  out[0]=77
  println("reuse-or-grow",capHint,len(out),cap(out),backing[0],out[0],out[2],v[0],escaped[0])
 }
}
