package main

import (
 "encoding/binary"
 "encoding/json"
 "os"
 "path/filepath"
 "strings"
 "treedb.dev/internal/valuelog"
)

type witnessCase struct {Name string; Body []byte}
func clone(b []byte)[]byte{
 if b==nil{return nil}
 out:=make([]byte,len(b));copy(out,b);return out
}
func originalFrame(records []valuelog.Record)[]byte{
 body,head,err:=valuelog.EncodeFrame(0,nil,records)
 if err!=nil||head.Version!=valuelog.FrameVersion||int(head.K)!=len(records)||head.Flags!=0{panic("different original neutral frame")}
 return body
}
func directControls() []witnessCase{
 plain:=originalFrame([]valuelog.Record{{RID:11,Value:[]byte{11,22}},{RID:22,Value:[]byte{33}}})
 many:=make([]valuelog.Record,valuelog.MaxFrameK)
 for i:=range many{many[i]=valuelog.Record{RID:uint64(i+1),Value:[]byte{byte(i%251)}}}
 max:=originalFrame(many)
 empty:=originalFrame([]valuelog.Record{{RID:1}})
 first:=clone(plain)
 // A neutral private plain frame with a nonzero first monotone offset.
 binary.LittleEndian.PutUint32(first[28:32],1)
 zeroK:=clone(plain);zeroK[2]=0
 zeroRID:=clone(plain);for i:=12;i<20;i++{zeroRID[i]=0}
 nonmonotone:=clone(plain);binary.LittleEndian.PutUint32(nonmonotone[36:40],1)
 summaryShort:=clone(plain);summaryShort[1]=valuelog.FrameFlagHasValuePtrSummary
 encoded:=clone(plain);encoded[1]=valuelog.FrameFlagEncrypted
 unknown:=clone(plain);unknown[1]=8
 return []witnessCase{
  {"control-plain-two",plain},
  {"control-plain-max",max},
  {"control-plain-empty",empty},
  {"control-first-offset",first},
  {"control-nil",nil},
  {"control-empty-nonnil",[]byte{}},
  {"control-short-header",clone(plain[:11])},
  {"control-zero-count",zeroK},
  {"control-short-prefix",clone(plain[:39])},
  {"control-zero-rid",zeroRID},
  {"control-partial-offsets",nonmonotone},
  {"control-summary-short",summaryShort},
  {"control-plain-short",clone(plain[:len(plain)-1])},
  {"control-encoded-flag",encoded},
  {"control-unknown-flag",unknown},
 }
}
func main(){
 if len(os.Args)!=3{panic("expected checked real input roster and fresh actual native case output")}
 input,output:=os.Args[1],os.Args[2]
 for _,path:=range []string{input,output}{if !filepath.IsAbs(path)||filepath.Clean(path)!=path{panic("noncanonical private witness path")}}
 for _,path:=range []string{input,filepath.Dir(output)}{v,e:=filepath.EvalSymlinks(path);if e!=nil||v!=path{panic("nonphysical private witness path")}}
 if _,e:=os.Lstat(output);!os.IsNotExist(e){panic("output not fresh")}
 raw,e:=os.ReadFile(input);if e!=nil{panic(e)}
 var cases []witnessCase
 if e=json.Unmarshal(raw,&cases);e!=nil||len(cases)!=194{panic("different authenticated real input roster")}
 names:=map[string]bool{}
 for _,row:=range cases{
  if !strings.HasPrefix(row.Name,"real-")||names[row.Name]||len(row.Body)>4*1024*1024||row.Body==nil{panic("different bounded real input")}
  names[row.Name]=true
 }
 controls:=directControls();if len(controls)!=15{panic("different neutral direct control roster")}
 cases=append(cases,controls...)
 for _,row:=range cases{groupedProbe(row.Name,string(row.Body),row.Body!=nil)}
 groupedArrayValueProbe(string(controls[0].Body),string(controls[1].Body))
 b,e:=json.Marshal(cases);if e!=nil{panic(e)}
 f,e:=os.OpenFile(output,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{panic(e)}
 if _,e=f.Write(append(b,'\n'));e!=nil{f.Close();panic(e)}
 if e=f.Sync();e!=nil{f.Close();panic(e)}
 if e=f.Close();e!=nil{panic(e)}
}
