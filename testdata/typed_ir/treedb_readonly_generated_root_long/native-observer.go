package main

// Authored qualification-only observer. It consumes no writer reference or
// expected values. Actual native geometry supplies physical boundary queries.
import (
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "sort"
 "strings"

 "treedb.dev/engine/iterator"
 "treedb.dev/internal/node"
 "treedb.dev/readonly"
)
type point struct {KeyHex string; ValueHex string; Nil bool; Has bool}
type taggedPoint struct {Boundary int; Kind string; KeyHex string; ValueHex string; Nil bool; Has bool}
type scanRow struct {KeyHex string; ValueHex string; Nil bool}
type scanReceipt struct {Tag string; Rows []scanRow; ErrorNil bool; CloseNil bool}
type modeReceipt struct {Verify bool; Geometry readonly.QualificationLongGeometry; Points []point; Tagged []taggedPoint; RootSearch []readonly.QualificationRootSearch; Scans []scanReceipt; Close1 bool; Close2 bool; ClosedGet bool; ClosedHas bool; ClosedIterator bool}
type result struct {Schema string; Modes []modeReceipt}
func longKey(sector string,i int)string{return "long/"+sector+"/"+strings.Repeat("p",192)+"/"+fmt.Sprintf("%04d",2*i)}
func hx(s string)string{return hex.EncodeToString([]byte(s))}
func queryKeys(g readonly.QualificationLongGeometry)([]string,error){
 set:=map[string]bool{}
 for _,leaf:=range g.Leaves{
  for _,row:=range leaf.Keys{if row.Flags&node.FlagTombstone==0{if set[row.KeyHex]{return nil,fmt.Errorf("duplicate physical live key")};set[row.KeyHex]=true}}
 }
 if len(set)!=381{return nil,fmt.Errorf("different physical live roster")}
 // Verify tombstone/deleted and external misses, and add actual long
 // restart-side neighbor probes discovered by the original native node.
 for _,k:=range []string{"","0000","zzzz",longKey("A",5),longKey("B",42),longKey("C",127),"long/B/"+strings.Repeat("p",192)+"/"}{
  q:=hx(k);if set[q]{return nil,fmt.Errorf("expected miss is physical live key")};set[q]=false
 }
 for _,leaf:=range g.Leaves{for _,b:=range leaf.Boundaries{
  for _,hit:=range []string{b.BeforeHex,b.RestartHex,b.AfterHex}{if !set[hit]{return nil,fmt.Errorf("restart hit not physical live")}}
  for _,q:=range []string{b.OddQueryHex,b.NULQueryHex}{if set[q]{return nil,fmt.Errorf("restart miss is physical live")};set[q]=false}
 }}
 out:=make([]string,0,len(set))
 for k:=range set{out=append(out,k)}
 sort.Strings(out);return out,nil
}
func taggedKeys(g readonly.QualificationLongGeometry)([]taggedPoint,error){
 rows,leaves:=g.Root.Indexed,g.Leaves
 if len(rows)!=4||len(leaves)!=4{return nil,fmt.Errorf("different separator fixture geometry")}
 out:=make([]taggedPoint,0,9)
 seen:=map[string]bool{}
 for i:=1;i<len(rows);i++{
  sep:=rows[i].KeyHex
  if len(sep)<256{return nil,fmt.Errorf("missing actual long separator")}
  if len(leaves[i].Keys)==0||leaves[i].Keys[0].KeyHex!=sep{return nil,fmt.Errorf("different actual separator tie")}
  left:=""
  for _,k:=range leaves[i-1].Keys{if k.Flags&node.FlagTombstone==0&&k.KeyHex>=rows[i-1].KeyHex&&k.KeyHex<sep{left=k.KeyHex}}
  right:=sep+"00"
  if left==""||(i+1<len(rows)&&right>=rows[i+1].KeyHex){return nil,fmt.Errorf("missing actual neighboring separator route")}
  for _,p:=range []taggedPoint{{Boundary:i,Kind:"left",KeyHex:left},{Boundary:i,Kind:"tie",KeyHex:sep},{Boundary:i,Kind:"right",KeyHex:right}}{
   if seen[p.KeyHex]{return nil,fmt.Errorf("duplicate tagged query")};seen[p.KeyHex]=true;out=append(out,p)
  }
 }
 return out,nil
}
func scan(db *readonly.DB,tag string,start,end []byte,reverse bool)(scanReceipt,error){
 var it iterator.Iterator;var err error
 if reverse{it,err=db.ReverseIterator(start,end)}else{it,err=db.Iterator(start,end)}
 if err!=nil{return scanReceipt{},err}
 out:=scanReceipt{Tag:tag}
 for ;it.Valid();it.Next(){
  key,value:=it.KeyCopy(nil),it.ValueCopy(nil)
  out.Rows=append(out.Rows,scanRow{hex.EncodeToString(key),hex.EncodeToString(value),value==nil})
 }
 out.ErrorNil=it.Error()==nil;out.CloseNil=it.Close()==nil
 if !out.ErrorNil||!out.CloseNil{return scanReceipt{},fmt.Errorf("native scan error %s",tag)}
 return out,nil
}
func observe(dir string,verify bool)(modeReceipt,error){
 out:=modeReceipt{Verify:verify}
 db,err:=readonly.Open(readonly.Options{Dir:dir,VerifyChecksums:verify});if err!=nil{return out,err}
 // defer only in private native harness, not translated application code.
 defer db.Close()
 g,err:=readonly.QualificationCaptureLongGeometry(db);if err!=nil{return out,err};out.Geometry=g
 queries,err:=queryKeys(g);if err!=nil{return out,err}
 for _,q:=range queries{
  key,err:=hex.DecodeString(q);if err!=nil{return out,err}
  v,e:=db.Get(key);if e!=nil{return out,e};has,e:=db.Has(key);if e!=nil{return out,e}
  if has!=(v!=nil){return out,fmt.Errorf("native Get/Has nil mismatch")}
  out.Points=append(out.Points,point{q,hex.EncodeToString(v),v==nil,has})
 }
 tagged,err:=taggedKeys(g);if err!=nil{return out,err}
 for _,p:=range tagged{
  key,err:=hex.DecodeString(p.KeyHex);if err!=nil{return out,err}
  v,e:=db.Get(key);if e!=nil{return out,e}
  has,e:=db.Has(key);if e!=nil{return out,e}
  if has!=(v!=nil){return out,fmt.Errorf("native tagged Get/Has nil mismatch")}
  p.ValueHex,p.Nil,p.Has=hex.EncodeToString(v),v==nil,has
  out.Tagged=append(out.Tagged,p)
 }
 routeQueries:=append([]string(nil),queries...)
 for _,p:=range tagged{routeQueries=append(routeQueries,p.KeyHex)}
 out.RootSearch,err=readonly.QualificationObserveRootSearch(db,g.Root,routeQueries);if err!=nil{return out,err}
 for _,r:=range []struct{Tag string; Start,End []byte; Reverse bool}{
  {"forward",nil,nil,false},{"reverse",nil,nil,true},{"long-B-forward",[]byte("long/B/"),[]byte("long/C/"),false},{"long-B-reverse",[]byte("long/B/"),[]byte("long/C/"),true},
 }{
  s,e:=scan(db,r.Tag,r.Start,r.End,r.Reverse);if e!=nil{return out,e};out.Scans=append(out.Scans,s)
 }
 out.Close1=db.Close()==nil;out.Close2=db.Close()==nil
 _,e1:=db.Get([]byte(longKey("A",0)));_,e2:=db.Has([]byte(longKey("A",0)));_,e3:=db.Iterator(nil,nil)
 out.ClosedGet=errors.Is(e1,readonly.ErrClosed);out.ClosedHas=errors.Is(e2,readonly.ErrClosed);out.ClosedIterator=errors.Is(e3,readonly.ErrClosed)
 if !out.Close1||!out.Close2||!out.ClosedGet||!out.ClosedHas||!out.ClosedIterator{return out,fmt.Errorf("native reader close contract")}
 return out,nil
}
func main(){
 if len(os.Args)!=3{panic("private native observer expects DB and new output")}
 dir,dest:=os.Args[1],os.Args[2]
 if !filepath.IsAbs(dir)||filepath.Clean(dir)!=dir||!filepath.IsAbs(dest)||filepath.Clean(dest)!=dest{panic("noncanonical private paths")}
 actual,err:=filepath.EvalSymlinks(dir);if err!=nil||actual!=dir{panic("nonphysical DB")}
 actual,err=filepath.EvalSymlinks(filepath.Dir(dest));if err!=nil||actual!=filepath.Dir(dest){panic("nonphysical output parent")}
 rel,err:=filepath.Rel(dir,dest);if err!=nil||rel=="."||(rel!=".."&&!strings.HasPrefix(rel,".."+string(filepath.Separator))){panic("output inside DB")}
 if _,err=os.Lstat(dest);!os.IsNotExist(err){panic("output not fresh")}
 checked,err:=observe(dir,true);if err!=nil{panic(err)}
 unchecked,err:=observe(dir,false);if err!=nil{panic(err)}
 // These are independent actual original Open/reader calls.
 checkWithoutMode:=checked;checkWithoutMode.Verify=false
 if !reflect.DeepEqual(checkWithoutMode,unchecked){panic("actual native checksum modes differ")}
 raw,err:=json.Marshal(result{"TREEDB_AUTHORED_LONG381_NATIVE_V1",[]modeReceipt{checked,unchecked}});if err!=nil{panic(err)}
 f,err:=os.OpenFile(dest,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if err!=nil{panic(err)}
 if _,err=f.Write(append(raw,'\n'));err!=nil{f.Close();panic(err)}
 if err=f.Sync();err!=nil{f.Close();panic(err)}
 if err=f.Close();err!=nil{panic(err)}
}
