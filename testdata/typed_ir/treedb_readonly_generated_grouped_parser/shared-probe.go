package main

import (
 "bytes"
 "treedb.dev/internal/valuelog"
)

func inputLiteral(raw string,present bool) []byte {
 if !present{return nil}
 out:=make([]byte,len(raw))
 for i:=0;i<len(raw);i++{out[i]=raw[i]}
 return out
}
func hexBytes(b []byte) string {
 if b==nil{return "n"}
 const digits="0123456789abcdef"
 out:=make([]byte,2+len(b)*2)
 out[0]='b';out[1]=':'
 for i:=0;i<len(b);i++ {
  out[2+2*i]=digits[int(b[i]>>4)]
  out[3+2*i]=digits[int(b[i]&15)]
 }
 return string(out)
}
func offsetsHex(offsets [valuelog.MaxFrameK+1]uint32) string {
 const digits="0123456789abcdef"
 out:=make([]byte,(valuelog.MaxFrameK+1)*8)
 for i:=0;i<len(offsets);i++{
  for j:=0;j<8;j++{
   shift:=uint((7-j)*4)
   out[i*8+j]=digits[int((offsets[i]>>shift)&15)]
  }
 }
 return string(out)
}
func groupedProbe(name string,bodyRaw string,present bool){
 in:=inputLiteral(bodyRaw,present)
 before:=inputLiteral(bodyRaw,present)
 frame,k,offsets,rawLen,payload,err:=valuelog.QualificationParseGroupedFrame(in)
 kind:=valuelog.QualificationGroupedErrorKind(err)
 alias:=-1
 if len(payload)>0{
  for i:=0;i<len(in);i++{
   if &payload[0]==&in[i]{alias=i;break}
  }
 }
 mutation:=false
 if len(payload)>0&&alias>=0{
  saved:=payload[0]
  payload[0]^=1
  mutation=in[alias]==(saved^1)
  payload[0]=saved
 }
 inverse:=bytes.Equal(in,before)&&(in==nil)==(before==nil)
 println("grouped",name,frame.Version,frame.Flags,frame.K,frame.Reserved,frame.DictID,k,rawLen,kind,len(payload),cap(payload),payload==nil,alias,mutation,inverse,offsetsHex(offsets),hexBytes(payload))
}
func groupedArrayValueProbe(firstRaw,secondRaw string){
 _,_,first,_,_,err1:=valuelog.QualificationParseGroupedFrame(inputLiteral(firstRaw,true))
 before:=offsetsHex(first)
 _,_,second,_,_,err2:=valuelog.QualificationParseGroupedFrame(inputLiteral(secondRaw,true))
 secondBefore:=offsetsHex(second)
 second[0]^=1
 stable:=offsetsHex(first)==before
 changed:=offsetsHex(second)!=secondBefore
 println("array-value-copy",valuelog.QualificationGroupedErrorKind(err1),valuelog.QualificationGroupedErrorKind(err2),stable,changed)
}
