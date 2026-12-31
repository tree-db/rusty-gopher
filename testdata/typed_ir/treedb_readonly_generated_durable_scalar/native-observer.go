package main

// Private qualification observer only. Original Go decoders and transparent
// direct validate bridges own the results; never mutate the frozen index.
import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "io"
 "os"
 "path/filepath"

 "treedb.dev/engine/page"
 "treedb.dev/internal/rootpublication"
)
const maxIndex = 64 << 20
type slotRow struct {
 Slot uint64
 MetaImageSHA string
 RecordImageSHA string
 RecordPageID uint64
 MetaDecode string
 RecordDecode string
 MetaValidate string
 RootValidate string
 Meta page.DurableMetaV1
 Root rootpublication.DurableRootRecordV1
}
type metaControl struct {Slot uint64;Label string;Value page.DurableMetaV1;Result string}
type rootControl struct {Slot uint64;Label string;PageID uint64;Value rootpublication.DurableRootRecordV1;Result string}
type result struct {
 IndexBytes int
 Slots []slotRow
 MetaControls []metaControl
 RootControls []rootControl
 SameOwnedFile bool
 ValuesUnchanged bool
}
func require(ok bool, phase string){if !ok{panic(phase)}}
func hash(b []byte) string {h:=sha256.Sum256(b);return hex.EncodeToString(h[:])}
func metaResult(e error) string {
 if e==nil{return "nil"}
 if e==page.ErrDurableMetaFormat{return "meta-format"}
 panic("unknown meta validator identity")
}
func rootResult(e error) string {
 if e==nil{return "nil"}
 if e==rootpublication.ErrDurableRootRecordFormat{return "root-format"}
 panic("unknown root validator identity")
}
func exactRead(f *os.File, size int) []byte {
 b:=make([]byte,size)
 n,e:=f.ReadAt(b,0)
 require(n==size&&e==nil,"complete same-owned index read")
 var tail [1]byte
 n,e=f.ReadAt(tail[:],int64(size));require(n==0&&e==io.EOF,"no index trailing growth")
 return b
}
func checkedPage(b []byte,id uint64,typ page.PageType) []byte {
 require(id<uint64(len(b)/page.PageSize),"page extent")
 start:=int(id)*page.PageSize
 p:=b[start:start+page.PageSize]
 h:=page.DecodeHeader(p)
 require(h.PageID==id&&page.PageType(h.Flags&0x003f)==typ&&h.Count==0&&page.VerifyChecksumNonMutating(p),"actual page header/checksum")
 return p
}
func main(){
 require(len(os.Args)==2,"private index argument")
 path:=os.Args[1];require(filepath.IsAbs(path)&&filepath.Clean(path)==path,"canonical index path")
 real,e:=filepath.EvalSymlinks(path);require(e==nil&&real==path,"physical index path")
 a,e:=os.Lstat(path);require(e==nil&&a.Mode().IsRegular()&&a.Mode().Perm()==0400,"frozen index owner")
 f,e:=os.Open(path);require(e==nil,"same-owned index open")
 b,e:=f.Stat();require(e==nil&&os.SameFile(a,b)&&b.Size()>=2*page.PageSize&&b.Size()<=maxIndex&&b.Size()%page.PageSize==0,"actual bounded index")
 data:=exactRead(f,int(b.Size()))
 out:=result{IndexBytes:len(data)}
 for slot:=uint64(0);slot<2;slot++{
  m:=checkedPage(data,slot,page.PageTypeMeta)
  meta,me:=page.DecodeDurableMetaV1(m[16:])
  require(me==nil,"actual original meta decode")
  savedMeta:=meta
  mv:=metaResult(page.QualificationMetaValidateV1(meta))
  require(mv=="nil"&&meta==savedMeta,"actual original meta validator/inverse")
  id:=meta.RootRecordPageID;require(id>=2,"actual root record identity")
  r:=checkedPage(data,id,page.PageTypeDurableRootRecord)
  require(r[24]==1&&r[25]==0,"actual V1 only")
  record,re:=rootpublication.DecodeDurableRootRecordV1(r,id,meta.RootRecordDigest)
  require(re==nil,"actual original root record decode")
  savedRoot:=record
  rv:=rootResult(rootpublication.QualificationRootValidateV1(record,id))
  require(rv=="nil"&&record==savedRoot&&record.CommitSeq==meta.CommitSeq&&record.DurableSeq==meta.DurableSeq&&record.MetaProjectionDigest==meta.MetaProjectionDigest,"actual joined original validator")
  out.Slots=append(out.Slots,slotRow{slot,hash(m),hash(r),id,"nil","nil",mv,rv,meta,record})
  md:=meta;md.CommitSeq=0;mr:=metaResult(page.QualificationMetaValidateV1(md))
  rd:=record;rd.CommitSeq=0;rr:=rootResult(rootpublication.QualificationRootValidateV1(rd,id))
  require(mr=="meta-format"&&rr=="root-format"&&meta==savedMeta&&record==savedRoot&&md.CommitSeq==0&&rd.CommitSeq==0,"actual detached commit-zero typed controls")
  out.MetaControls=append(out.MetaControls,metaControl{slot,"commit-zero",md,mr})
  out.RootControls=append(out.RootControls,rootControl{slot,"commit-zero",id,rd,rr})
 }
 after:=exactRead(f,len(data));c,e:=f.Stat();require(e==nil&&os.SameFile(b,c)&&b.Size()==c.Size()&&b.ModTime().Equal(c.ModTime())&&b.Mode()==c.Mode(),"descriptor inverse")
 d,e:=os.Lstat(path);require(e==nil&&os.SameFile(c,d)&&d.Mode()==a.Mode()&&d.Size()==a.Size()&&d.ModTime().Equal(a.ModTime()),"path inverse")
 require(bytes.Equal(data,after),"frozen byte inverse")
 require(f.Close()==nil,"index close")
 out.SameOwnedFile=true;out.ValuesUnchanged=true
 require(json.NewEncoder(os.Stdout).Encode(out)==nil,"private actual typed receipt")
}
