package readonly

// Private independent native root observer in an isolated authenticated
// original package. No original source changes, storage writes or public API
// are intended; this synthetic file is removed after qualification.
import (
 "bytes"
 "sort"
 "strconv"
 "crypto/sha256"
 "encoding/hex"
 "fmt"

 "treedb.dev/engine/page"
 "treedb.dev/internal/node"
)

type QualificationRootRow struct {
 Index int
 KeyHex string
 Kind uint8
 Page uint64
 FileID uint32
 Offset uint64
 RawHint uint32
 SubIndex uint16
 PtrFileID uint32
 PtrOffset uint64
 PtrLength uint32
}
type QualificationRootReceipt struct {
 UserRootPageID uint64
 TotalPages uint64
 Flags uint16
 Count uint16
 PageSHA256 string
 Indexed []QualificationRootRow
 Sequential []QualificationRootRow
}
func qualificationRootRow(i int,key []byte,ref page.ChildRef)(QualificationRootRow,error){
 if ref.Kind!=page.ChildRefLeafLog||ref.Page!=0 {
  return QualificationRootRow{},fmt.Errorf("native root has non-leaf-log child")
 }
 ptr:=ref.Log.ValuePtr()
 return QualificationRootRow{Index:i,KeyHex:hex.EncodeToString(key),Kind:uint8(ref.Kind),Page:ref.Page,
  FileID:ref.Log.FileID,Offset:ref.Log.Offset,RawHint:ref.Log.RecordLengthHint,SubIndex:ref.Log.SubIndex,
  PtrFileID:ptr.FileID,PtrOffset:ptr.Offset,PtrLength:ptr.Length},nil
}

// QualificationCaptureSelectedRoot uses the authentic original root
// selector under the already acquired readonly Open lock.
func QualificationCaptureSelectedRoot(db *DB)(QualificationRootReceipt,error){
 if db==nil||db.closed.Load(){return QualificationRootReceipt{},fmt.Errorf("native root requires open DB")}
 selected,err:=selectRoot(db.pager,db.vlog,false)
 if err!=nil{return QualificationRootReceipt{},err}
 if selected.userRootPageID<2||selected.userRootPageID>=selected.totalPages{
  return QualificationRootReceipt{},fmt.Errorf("native selected root outside actual closure")
 }
 img,err:=db.pager.Get(selected.userRootPageID)
 if err!=nil{return QualificationRootReceipt{},err}
 if len(img)!=page.PageSize||!page.VerifyChecksumNonMutating(img){
  return QualificationRootReceipt{},fmt.Errorf("native selected root checksum/size")
 }
 hdr:=page.DecodeHeader(img)
 if hdr.PageID!=selected.userRootPageID||hdr.Flags!=0x9083||hdr.Count==0{
  return QualificationRootReceipt{},fmt.Errorf("native selected root not bounded compact leaf-log profile")
 }
 before:=sha256.Sum256(img)
 n:=node.NewNodeView(img)
 if n.Type()!=page.PageTypeInternal||n.Count()!=hdr.Count{
  return QualificationRootReceipt{},fmt.Errorf("native original Node header mismatch")
 }
 receipt:=QualificationRootReceipt{UserRootPageID:selected.userRootPageID,TotalPages:selected.totalPages,
  Flags:hdr.Flags,Count:hdr.Count,PageSHA256:hex.EncodeToString(before[:])}
 for i:=uint16(0);i<n.Count();i++{
  key,ref,e:=n.GetInternalEntryRefView(i)
  if e!=nil{return QualificationRootReceipt{},e}
  row,e:=qualificationRootRow(int(i),key,ref)
  if e!=nil{return QualificationRootReceipt{},e}
  receipt.Indexed=append(receipt.Indexed,row)
 }
 i:=0
 err=n.ForEachInternalEntryRef(func(key []byte,ref page.ChildRef)error{
  if i>=len(receipt.Indexed){return fmt.Errorf("native root sequential excess")}
  row,e:=qualificationRootRow(i,key,ref)
  if e!=nil{return e}
  if row!=receipt.Indexed[i]{return fmt.Errorf("native root indexed/sequential mismatch")}
  receipt.Sequential=append(receipt.Sequential,row)
  i++
  return nil
 })
 if err!=nil{return QualificationRootReceipt{},err}
 if i!=len(receipt.Indexed)||sha256.Sum256(img)!=before{
  return QualificationRootReceipt{},fmt.Errorf("native root count or input inverse mismatch")
 }
 return receipt,nil
}

type QualificationLongLeafKey struct {Index int; KeyHex string; Flags byte}
type QualificationLongBoundary struct {RestartIndex int; BeforeHex string; RestartHex string; AfterHex string; SharedBytes int; OddQueryHex string; NULQueryHex string; OddIndex uint16; NULIndex uint16}
type QualificationLongLeaf struct {RootIndex int; PageID uint64; Flags uint16; Count uint16; SHA256 string; Keys []QualificationLongLeafKey; Boundaries []QualificationLongBoundary}
type QualificationLongGeometry struct {Root QualificationRootReceipt; Leaves []QualificationLongLeaf; Live int; Tombstones int; PointerLive int; InlineLive int; LongBoundaries int}

func longSharedPrefix(a,b []byte)int{
 n:=len(a);if len(b)<n{n=len(b)};i:=0;for i<n&&a[i]==b[i]{i++};return i
}
func longLeafLowerBound(n *node.Node,keys [][]byte,target []byte)(uint16,error){
 want:=sort.Search(len(keys),func(i int)bool{return bytes.Compare(keys[i],target)>=0})
 got,found,err:=n.SearchLeaf(target)
 if err!=nil{return 0,err}
 expectedFound:=want<len(keys)&&bytes.Equal(keys[want],target)
 if int(got)!=want||found!=expectedFound||found{return 0,fmt.Errorf("native exact lower bound mismatch for selected miss")}
 return got,nil
}
func QualificationCaptureLongGeometry(db *DB)(QualificationLongGeometry,error){
 root,err:=QualificationCaptureSelectedRoot(db);if err!=nil{return QualificationLongGeometry{},err}
 if len(root.Indexed)<2||root.Indexed[0].KeyHex!=""{return QualificationLongGeometry{},fmt.Errorf("not actual multiple-leaf root with empty separator")}
 out:=QualificationLongGeometry{Root:root}
 var previousGlobal []byte
 seenPages:=map[string]bool{}
 for ix,r:=range root.Indexed{
  boundary,err:=hex.DecodeString(r.KeyHex);if err!=nil{return QualificationLongGeometry{},err}
  var limit []byte
  if ix+1<len(root.Indexed){limit,err=hex.DecodeString(root.Indexed[ix+1].KeyHex);if err!=nil{return QualificationLongGeometry{},err};if bytes.Compare(boundary,limit)>=0{return QualificationLongGeometry{},fmt.Errorf("native root keys not strict")}}
  // These three scalar fields came from the original LogRecordRef.ValuePtr
  // in the separately checked original indexed/sequential root receipt.
  data,err:=db.vlog.Read(page.ValuePtr{FileID:r.PtrFileID,Offset:r.PtrOffset,Length:r.PtrLength});if err!=nil{return QualificationLongGeometry{},err}
  if len(data)!=page.PageSize||!page.VerifyChecksumNonMutating(data){return QualificationLongGeometry{},fmt.Errorf("native actual leaf checksum/size")}
  hdr:=page.DecodeHeader(data)
  if hdr.Flags!=0xf044||hdr.Count==0{return QualificationLongGeometry{},fmt.Errorf("native actual leaf not bounded packed prefix-v2 revision profile: %x/%d",hdr.Flags,hdr.Count)}
  digest:=fmt.Sprintf("%x",sha256.Sum256(data));if seenPages[digest]{return QualificationLongGeometry{},fmt.Errorf("duplicate actual leaf page")};seenPages[digest]=true
  n:=node.NewNodeView(data)
  if n.Type()!=page.PageTypeLeaf||n.Count()!=hdr.Count{return QualificationLongGeometry{},fmt.Errorf("native actual leaf header mismatch")}
  leaf:=QualificationLongLeaf{RootIndex:ix,PageID:hdr.PageID,Flags:hdr.Flags,Count:hdr.Count,SHA256:digest}
  keys:=make([][]byte,0,n.Count())
  for i:=uint16(0);i<n.Count();i++{
   key,flags,err:=n.GetLeafKeyFlagsView(i);if err!=nil{return QualificationLongGeometry{},err}
   copied:=append([]byte(nil),key...)
   if len(copied)!=204||bytes.Compare(copied,boundary)<0||(limit!=nil&&bytes.Compare(copied,limit)>=0)||(previousGlobal!=nil&&bytes.Compare(previousGlobal,copied)>=0){return QualificationLongGeometry{},fmt.Errorf("native actual leaf key length/order/closure")}
   previousGlobal=copied;keys=append(keys,copied)
   leaf.Keys=append(leaf.Keys,QualificationLongLeafKey{int(i),hex.EncodeToString(copied),flags})
   if flags&node.FlagTombstone!=0{out.Tombstones++}else{out.Live++;if flags&node.FlagPointer!=0{out.PointerLive++}else{out.InlineLive++}}
  }
  for i:=16;i+1<len(keys);i+=16{
   if leaf.Keys[i-1].Flags&node.FlagTombstone!=0||leaf.Keys[i].Flags&node.FlagTombstone!=0||leaf.Keys[i+1].Flags&node.FlagTombstone!=0{continue}
   shared:=longSharedPrefix(keys[i-1],keys[i]);if q:=longSharedPrefix(keys[i],keys[i+1]);q<shared{shared=q}
   if shared<128{continue}
   // Actual three adjacent long, live keys around the restart. Derive
   // one odd-key miss immediately after the actual restart and a NUL
   // suffix miss; verify both using actual original SearchLeaf against
   // independently sorted physical rows. The authored logical roster
   // independently verifies that these are not live input keys.
   idx,e:=strconv.Atoi(string(keys[i][len(keys[i])-4:]));if e!=nil||idx%2!=0||idx>254{return QualificationLongGeometry{},fmt.Errorf("unexpected actual authored key suffix")}
   odd:=append(append([]byte(nil),keys[i][:len(keys[i])-4]...),[]byte(fmt.Sprintf("%04d",idx+1))...)
   nul:=append(append([]byte(nil),keys[i]...),0)
   // Keep probes inside actual leaf bounds, to measure the selected
   // native leaf and its restart rather than a different leaf.
   if bytes.Compare(odd,boundary)<0||bytes.Compare(nul,boundary)<0||(limit!=nil&&(bytes.Compare(odd,limit)>=0||bytes.Compare(nul,limit)>=0)){continue}
   oi,err:=longLeafLowerBound(&n,keys,odd);if err!=nil{return QualificationLongGeometry{},err}
   ni,err:=longLeafLowerBound(&n,keys,nul);if err!=nil{return QualificationLongGeometry{},err}
   leaf.Boundaries=append(leaf.Boundaries,QualificationLongBoundary{i,leaf.Keys[i-1].KeyHex,leaf.Keys[i].KeyHex,leaf.Keys[i+1].KeyHex,shared,hex.EncodeToString(odd),hex.EncodeToString(nul),oi,ni})
   out.LongBoundaries++
  }
  if fmt.Sprintf("%x",sha256.Sum256(data))!=digest{return QualificationLongGeometry{},fmt.Errorf("native actual leaf bytes changed")}
  out.Leaves=append(out.Leaves,leaf)
 }
 if out.Live!=381||out.PointerLive==0||out.InlineLive==0||out.LongBoundaries==0{return QualificationLongGeometry{},fmt.Errorf("actual authored long fixture coverage gate: live %d pointer %d inline %d boundaries %d",out.Live,out.PointerLive,out.InlineLive,out.LongBoundaries)}
 return out,nil
}

 // Qualification-only direct original node search observations on the same
 // validated selected native root page; not public Get/Has instrumentation.
 type QualificationRootSearch struct {
  KeyHex string
  Method string
  RootSHA256 string
  Found bool
  Ref QualificationRootRow
 }
 func QualificationObserveRootSearch(db *DB,root QualificationRootReceipt,queries []string)([]QualificationRootSearch,error){
  if db==nil||db.closed.Load(){return nil,fmt.Errorf("native search requires open DB")}
  selected,err:=selectRoot(db.pager,db.vlog,false);if err!=nil{return nil,err}
  if selected.userRootPageID!=root.UserRootPageID||selected.totalPages!=root.TotalPages{return nil,fmt.Errorf("different native selected root for search")}
  img,err:=db.pager.Get(selected.userRootPageID);if err!=nil{return nil,err}
  if len(img)!=page.PageSize||!page.VerifyChecksumNonMutating(img){return nil,fmt.Errorf("native search root checksum/size")}
  hdr:=page.DecodeHeader(img);before:=sha256.Sum256(img)
  if hdr.PageID!=root.UserRootPageID||hdr.Flags!=0x9083||hdr.Count!=root.Count||fmt.Sprintf("%x",before)!=root.PageSHA256{return nil,fmt.Errorf("different actual native root image")}
  n:=node.NewNodeView(img)
  if n.Type()!=page.PageTypeInternal||n.Count()!=root.Count{return nil,fmt.Errorf("native search original Node header mismatch")}
  out:=make([]QualificationRootSearch,0,2*len(queries))
  for _,q:=range queries{
   key,err:=hex.DecodeString(q);if err!=nil{return nil,err}
   for _,method:=range []string{"get","has"}{
    idx,found:=n.SearchInternal(key)
    ref,refFound,e:=n.SearchInternalChildRef(key)
    if e!=nil{return nil,e}
    if found!=refFound||!found||idx>=root.Count{return nil,fmt.Errorf("native original root search result")}
    // Search returns no key; do not fabricate a returned separator.
    row,e:=qualificationRootRow(int(idx),nil,ref);if e!=nil{return nil,e}
    out=append(out,QualificationRootSearch{q,method,root.PageSHA256,found,row})
   }
  }
  if sha256.Sum256(img)!=before{return nil,fmt.Errorf("native root search bytes changed")}
  return out,nil
 }
