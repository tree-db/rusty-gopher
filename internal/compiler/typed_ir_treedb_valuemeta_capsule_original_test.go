package compiler

import (
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Exact original declaration capsule from tree-db/treedb
// 2981ed978647a4c197912596e2581eec663cd9fd, independently source-admitted
// on compiler 9e96ce82904a5f545b07aea04de66128ea6a8cfe in both public layouts.
// The import envelopes, observer and command are synthetic. Unrelated
// original page nativeLittleEndian unsafe startup/CRC and other bodies
// are not in this declaration-only capsule; no full package or DB claim.
// Actual original declarations and complete node error group are preserved.
const typedIRTreeDBValueMetaPageSource = `package page

const (
	// PageSize is the fixed size of a page in bytes.
	PageSize = 4096

	// DefaultInlineThreshold determines when a value is stored in the value log.
	DefaultInlineThreshold = 512

	// PageHeaderSize is the size of the PageHeader struct.
	PageHeaderSize = 16

	// ValuePtrSize is the size of the ValuePtr struct.
	ValuePtrSize = 16

	// PackedValuePtrSize is the on-disk size of a packed ValuePtr encoding.
	//
	// Layout: Offset32 (u32 LE) | Length (u32 LE) | FileID (u32 LE).
	// This is used by experimental leaf encodings to reduce pointer payload.
	PackedValuePtrSize = 12

	// EntryRevisionSize is the on-page size of a native raw-KV entry revision.
	EntryRevisionSize = 8
)

type PageType uint16

const (
	PageTypeMeta     PageType = 0x01
	PageTypeFreelist PageType = 0x02
	PageTypeInternal PageType = 0x03
	PageTypeLeaf     PageType = 0x04
	// Page types 0x05-0x08 are reserved by the standalone COW freelist V1
	// codec. Production metas do not reference them until the format cutover.
	PageTypeFreelistGeneration  PageType = 0x05
	PageTypeFreelistIndex       PageType = 0x06
	PageTypeFreelistChunk       PageType = 0x07
	PageTypeFreelistReservation PageType = 0x08
	PageTypeDependencyManifest  PageType = 0x09
	PageTypeDurableRootRecord   PageType = 0x0a
	PageTypePrimaryDirectory    PageType = 0x0b
	PageTypePrimaryCapsule      PageType = 0x0c
)

type EntryRevision uint64

const LegacyEntryRevision EntryRevision = 0
`
const typedIRTreeDBValueMetaNodeSource = `package node

import (
 "errors"
 "treedb.dev/engine/page"
)

var (
	ErrKeyTooLarge                 = errors.New("key too large")
	ErrValueTooLarge               = errors.New("value too large")
	ErrNodeFull                    = errors.New("node is full")
	ErrInvalidType                 = errors.New("invalid node type")
	ErrKeyNotFound                 = errors.New("key not found")
	ErrCorruptedNode               = errors.New("corrupted node: invalid offsets")
	ErrInternalBaseDeltaOutOfRange = errors.New("internal base-delta child range exceeds uint32")
)

const (
	// NodeHeaderSize is the size of the page header (16 bytes).
	NodeHeaderSize = page.PageHeaderSize

	// DirectoryEntrySize is the size of an offset (uint16).
	DirectoryEntrySize = 2

	smallSearchThreshold = 16

	leafPrefixCompressedFlag     uint16 = 0x8000
	leafColumnarFlag             uint16 = 0x4000
	leafPrefixV2Flag             uint16 = 0x2000
	leafPackedValuePtrFlag       uint16 = 0x1000
	internalBaseDeltaFlag        uint16 = 0x0800
	leafColumnarV2Flag           uint16 = 0x0400
	internalBaseDeltaU16Flag     uint16 = 0x0200
	internalFenceBoundsFlag      uint16 = 0x0100
	internalLeafLogRefsFlag      uint16 = 0x0080
	leafEntryRevisionFlag        uint16 = 0x0040
	internalPrefixCompressedFlag uint16 = 0x8000 // shares bit with leafPrefixCompressedFlag (disjoint by PageType)
	internalCompactChildRefsFlag uint16 = 0x1000 // shares bit with leafPackedValuePtrFlag (disjoint by PageType)

	// NOTE: TreeDB is currently pre-alpha; on-disk formats are not yet stable and
	// backward compatibility is not guaranteed. Leaf/internal flags may change.
	leafNodeFlagMask     = leafPrefixCompressedFlag | leafColumnarFlag | leafPrefixV2Flag | leafPackedValuePtrFlag | leafColumnarV2Flag | leafEntryRevisionFlag
	internalNodeFlagMask = internalBaseDeltaFlag | internalBaseDeltaU16Flag | internalFenceBoundsFlag | internalLeafLogRefsFlag
	nodeFlagMask         = leafNodeFlagMask | internalNodeFlagMask
	pageTypeMask         = ^nodeFlagMask

	leafPrefixRestartInterval = 16
)

func getUint16At(b []byte, off int) uint16 {
	_ = b[off+1]
	return uint16(b[off]) | uint16(b[off+1])<<8
}

type Node struct {
	data            []byte        // The raw page data (4096 bytes)
	count           uint16        // Cached count
	ptype           page.PageType // Cached type
	keyScratch      []byte
	fixedKeyScratch bool
	leafKey         []byte
	leafLayout      leafEntryLayout
	leafEntry       int
	leafIndex       uint16
	leafFlags       byte
	leafValid       bool

	leafColPrefixMetaValid     bool
	leafColPrefixMetaCount     uint16
	leafColPrefixValDirStart   int
	leafColPrefixFlagsStart    int
	leafColPrefixPrefixStart   int
	leafColPrefixRevisionStart int
	leafColPrefixHeaderEnd     int
	leafColPrefixKeysBlobBase  int

	internalMetaValid bool
	internalMetaCount uint16
	internalMetaFlags uint16
	internalMeta      internalBaseDeltaMeta
}

func NewNode(data []byte) *Node {
	n := &Node{data: data}
	if len(data) >= NodeHeaderSize {
		flags := getUint16At(data, 12)
		n.ptype = page.PageType(flags & pageTypeMask)
		n.count = getUint16At(data, 14)
	}
	return n
}

func (n *Node) rawFlags() uint16 {
	return getUint16At(n.data, 12)
}

func (n *Node) leafEntryRevisions() bool {
	if n.ptype != page.PageTypeLeaf {
		return false
	}
	return n.rawFlags()&leafEntryRevisionFlag != 0
}

func (n *Node) Count() uint16 {
	return n.count
}
`
const typedIRTreeDBValueMetaLeafSource = `package node

import "treedb.dev/engine/page"

type leafEntryLayout struct {
	headerSize int
	prefixLen  int
	suffixLen  int
	keyLen     int
	valLen     int
	flags      byte
	revision   page.EntryRevision
	keyOff     int
	valOff     int
}

func (n *Node) leafColumnarPrefixV2EnsureMeta() error {
	count := n.Count()
	if count == 0 {
		n.leafColPrefixMetaValid = true
		n.leafColPrefixMetaCount = 0
		n.leafColPrefixValDirStart = NodeHeaderSize
		n.leafColPrefixFlagsStart = NodeHeaderSize
		n.leafColPrefixPrefixStart = NodeHeaderSize
		n.leafColPrefixRevisionStart = NodeHeaderSize
		n.leafColPrefixHeaderEnd = NodeHeaderSize
		n.leafColPrefixKeysBlobBase = len(n.data)
		return nil
	}
	if n.leafColPrefixMetaValid && n.leafColPrefixMetaCount == count {
		return nil
	}
	valDirStart := NodeHeaderSize + int(count)*DirectoryEntrySize
	flagsStart := valDirStart + int(count)*DirectoryEntrySize
	prefixStart := flagsStart + int(count)
	revisionStart := prefixStart + int(count)*DirectoryEntrySize
	headerEnd := revisionStart
	if n.leafEntryRevisions() {
		headerEnd += int(count) * page.EntryRevisionSize
	}
	if headerEnd > len(n.data) {
		return ErrCorruptedNode
	}
	keysStart := int(getUint16At(n.data, NodeHeaderSize))
	if keysStart < headerEnd || keysStart > len(n.data) {
		return ErrCorruptedNode
	}
	n.leafColPrefixMetaValid = true
	n.leafColPrefixMetaCount = count
	n.leafColPrefixValDirStart = valDirStart
	n.leafColPrefixFlagsStart = flagsStart
	n.leafColPrefixPrefixStart = prefixStart
	n.leafColPrefixRevisionStart = revisionStart
	n.leafColPrefixHeaderEnd = headerEnd
	n.leafColPrefixKeysBlobBase = keysStart
	return nil
}

func (n *Node) leafColumnarPrefixV2ValueMetaAt(index uint16) (flags byte, valStart int, valEnd int, err error) {
	count := n.Count()
	if index >= count {
		return 0, 0, 0, ErrCorruptedNode
	}
	if err := n.leafColumnarPrefixV2EnsureMeta(); err != nil {
		return 0, 0, 0, err
	}
	data := n.data

	flags = data[n.leafColPrefixFlagsStart+int(index)]

	valOff := n.leafColPrefixValDirStart + int(index)*2
	if valOff+2 > len(data) {
		return 0, 0, 0, ErrCorruptedNode
	}
	valStart = int(getUint16At(data, valOff))
	valEnd = n.leafColPrefixKeysBlobBase
	if index+1 < count {
		nextValOff := valOff + 2
		if nextValOff+2 > len(data) {
			return 0, 0, 0, ErrCorruptedNode
		}
		valEnd = int(getUint16At(data, nextValOff))
	}
	if valStart < n.leafColPrefixHeaderEnd || valEnd < valStart || valEnd > n.leafColPrefixKeysBlobBase {
		return 0, 0, 0, ErrCorruptedNode
	}
	return flags, valStart, valEnd, nil
}
`
const typedIRTreeDBValueMetaInternalSource = `package node

type internalBaseDeltaMeta struct {
	low         []byte
	high        []byte
	prefix      []byte
	baseChildID uint64
	footerStart int
	tailStart   int
}
`
const typedIRTreeDBValueMetaObserverSource = `package node

// Synthetic observer of the original unexported method, not production source.
func ObserveValueMeta(n *Node,index uint16)(byte,int,int,error) {
 return n.leafColumnarPrefixV2ValueMetaAt(index)
}
`

const typedIRTreeDBValueMetaCachedObserver = `
// Test-only observer of the original private cache fields.
func MatchCachedMeta(n *Node,valid bool,count uint16,valDir,flags,prefix,revision,header,keys int)bool{
 return n.leafColPrefixMetaValid==valid&&n.leafColPrefixMetaCount==count&&
 n.leafColPrefixValDirStart==valDir&&n.leafColPrefixFlagsStart==flags&&
 n.leafColPrefixPrefixStart==prefix&&n.leafColPrefixRevisionStart==revision&&
 n.leafColPrefixHeaderEnd==header&&n.leafColPrefixKeysBlobBase==keys
}
`

type typedIRTreeDBValueMetaCache struct {
 valid bool
 count uint16
 valDir,flags,prefix,revision,header,keys int
}
type typedIRTreeDBValueMetaQuery struct {
 index uint16
 flags byte
 start,end int
 corrupt bool
 cache typedIRTreeDBValueMetaCache
}
type typedIRTreeDBValueMetaCase struct {
 label string
 data []byte
 queries []typedIRTreeDBValueMetaQuery
}

func typedIRTreeDBValueMetaCases() []typedIRTreeDBValueMetaCase {
 // Physical fixtures are formed independently from the explicit
 // header/directory wire offsets, not by the original search or
 // metadata helper. Expectations below are fixed hand-decoded rows.
 set16:=func(data []byte,at int,v uint16){data[at]=byte(v);data[at+1]=byte(v>>8)}
 base:=func(rawFlags uint16,length int,keys,first,next uint16,f0,f1 byte)[]byte{
  data:=make([]byte,length);set16(data,12,rawFlags);set16(data,14,2)
  set16(data,16,keys);set16(data,18,keys+3)
  set16(data,20,first);set16(data,22,next)
  data[24],data[25]=f0,f1
  return data
 }
 plain:=typedIRTreeDBValueMetaCache{true,2,20,24,26,30,30,35}
 revision:=typedIRTreeDBValueMetaCache{true,2,20,24,26,30,46,51}
 single:=typedIRTreeDBValueMetaCache{true,1,18,20,21,23,23,26}
 zero:=typedIRTreeDBValueMetaCache{}
 bad:=func(index uint16,cache typedIRTreeDBValueMetaCache)typedIRTreeDBValueMetaQuery{
  return typedIRTreeDBValueMetaQuery{index,0,0,0,true,cache}
 }
 valid:=func(index uint16,flags byte,start,end int,cache typedIRTreeDBValueMetaCache)typedIRTreeDBValueMetaQuery{
  return typedIRTreeDBValueMetaQuery{index,flags,start,end,false,cache}
 }
 full:=base(0xe004,40,35,30,32,0,2)
 short:=append([]byte(nil),full[:15]...)
 truncated:=append([]byte(nil),full[:29]...)
 empty:=make([]byte,16);set16(empty,12,0xe004)
 one:=make([]byte,28);set16(one,12,0xe004);set16(one,14,1)
 set16(one,16,26);set16(one,18,23);one[20]=1
 return []typedIRTreeDBValueMetaCase{
  {"valid-cached-and-invalid-index",full,[]typedIRTreeDBValueMetaQuery{
   valid(0,0,30,32,plain),valid(1,2,32,35,plain),bad(2,plain)}},
  {"original-revision-header",base(0xe044,56,51,46,48,1,3),[]typedIRTreeDBValueMetaQuery{
   valid(0,1,46,48,revision),valid(1,3,48,51,revision)}},
  {"packed-flag-raw-meta-only",base(0xf004,40,35,30,32,1,3),[]typedIRTreeDBValueMetaQuery{
   valid(0,1,30,32,plain),valid(1,3,32,35,plain)}},
  {"zero-count",empty,[]typedIRTreeDBValueMetaQuery{bad(0,zero)}},
  {"short-header",short,[]typedIRTreeDBValueMetaQuery{bad(0,zero)}},
  {"truncated-directory",truncated,[]typedIRTreeDBValueMetaQuery{bad(0,zero)}},
  {"keys-below-header",base(0xe004,40,29,30,32,0,2),[]typedIRTreeDBValueMetaQuery{bad(0,zero)}},
  {"keys-beyond-length",base(0xe004,40,41,30,32,0,2),[]typedIRTreeDBValueMetaQuery{bad(0,zero)}},
  {"value-below-header",base(0xe004,40,35,29,32,0,2),[]typedIRTreeDBValueMetaQuery{bad(0,plain)}},
  {"reversed-value-range",base(0xe004,40,35,34,32,0,2),[]typedIRTreeDBValueMetaQuery{bad(0,plain)}},
  {"next-value-beyond-keys",base(0xe004,40,35,30,36,0,2),[]typedIRTreeDBValueMetaQuery{bad(0,plain)}},
  {"last-value-beyond-keys",base(0xe004,40,35,30,36,0,2),[]typedIRTreeDBValueMetaQuery{bad(1,plain)}},
  {"zero-width-value",base(0xe004,40,35,30,30,0,2),[]typedIRTreeDBValueMetaQuery{
   valid(0,0,30,30,plain),valid(1,2,30,35,plain)}},
  {"single-last-boundary",one,[]typedIRTreeDBValueMetaQuery{valid(0,1,23,26,single)}},
  {"nil-data",nil,[]typedIRTreeDBValueMetaQuery{bad(0,zero)}},
  {"allocated-empty",[]byte{},[]typedIRTreeDBValueMetaQuery{bad(0,zero)}},
 }
}

func TestTypedIROriginalTreeDBValueMetaAtDeclarationCapsule(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 // These file digests are the actual source-admitted declaration
 // capsule files, not guessed or regenerated original declarations.
 source:=map[string]string{
  "engine/page/page.go":typedIRTreeDBValueMetaPageSource,
  "internal/node/node.go":typedIRTreeDBValueMetaNodeSource,
  "internal/node/leaf.go":typedIRTreeDBValueMetaLeafSource,
  "internal/node/internal.go":typedIRTreeDBValueMetaInternalSource,
  "internal/node/observe_capsule.go":typedIRTreeDBValueMetaObserverSource,
 }
 for path,want:=range map[string]string{
  "engine/page/page.go":"47b864feb90599f6dc567384d04efbe02a56b5b52a1b77decb071701d2b8a802",
  "internal/node/node.go":"3201d109660baf03f484857c8ae46509c38df58193cd9995a6dd5cd4c193e6ac",
  "internal/node/leaf.go":"feba7bd2d33a4154cc94241e3d6addca3498c769ebcc96a0510d3d5ea92e5abd",
  "internal/node/internal.go":"d9839a8251ea856635f93f15fa53838924a7fc32850f3b63764df3f23d311de0",
  "internal/node/observe_capsule.go":"970e206d1e0883b473eedae5ea5a69f8f7b901ff85640c848a71fefc2b99f244",

 }{
  if fmt.Sprintf("%x",sha256.Sum256([]byte(source[path])))!=want{t.Fatal("different actual admitted original declaration capsule",path)}
 }
 source["internal/node/observe_capsule.go"]+=typedIRTreeDBValueMetaCachedObserver
 // Root command relocation and new synthetic matrix only. Canonical
 // original node/page package paths and declarations are unchanged.
 // The existing source-first fixture runner translates the exact new
 // command before native/Rust execution; prior two-layout admission
 // was the smaller cmd/probe observer, not this runtime result.
 var main,expected strings.Builder
 main.WriteString(`package main
import "treedb.dev/internal/node"
func equalBacking(a,b []byte)bool{
 if len(a)!=len(b){return false}
 for i:=0;i<len(a);i++{if a[i]!=b[i]{return false}}
 return true
}
func main(){
`)
 rows:=0
 for i,row:=range typedIRTreeDBValueMetaCases(){
  // Full backing independently constructed with an offset and either
  // exact or spare cap. Malformed-length cases have spare capacity
  // which cannot be mistaken for the actual source slice length.
  var backing []byte
  lo,hi,limit:=0,0,0
  if row.data!=nil{
   lo=1+i%3;hi=lo+len(row.data)
   backing=make([]byte,hi+16)
   for j:=range backing{backing[j]=byte(0x9d^byte(j+i))}
   copy(backing[lo:],row.data)
   limit=len(backing)
   if i<3&&i%2==1{limit=hi}
  }
  literal:=typedIRTreeDBCompareWordLiteral(backing)
  data:="backing"
  if backing!=nil{data=fmt.Sprintf("backing[%d:%d:%d]",lo,hi,limit)}
  fmt.Fprintf(&main,"{ var backing []byte=%s; var original []byte=%s; data:=%s; n:=node.NewNode(data)\n",literal,literal,data)
  for _,query:=range row.queries{
   c:=query.cache
   fmt.Fprintf(&main,"{ f,s,e,err:=node.ObserveValueMeta(n,%d); println(f,s,e,err==nil,err==node.ErrCorruptedNode,len(data),cap(data),data==nil,equalBacking(backing,original),node.MatchCachedMeta(n,%t,%d,%d,%d,%d,%d,%d,%d)) }\n",
    query.index,c.valid,c.count,c.valDir,c.flags,c.prefix,c.revision,c.header,c.keys)
   fmt.Fprintf(&expected,"%d %d %d %t %t %d %d %t true true\n",query.flags,query.start,query.end,!query.corrupt,query.corrupt,len(row.data),limit-lo,row.data==nil)
   rows++
  }
  main.WriteString("}\n")
 }
 main.WriteString("}\n")
 if rows!=21{t.Fatal("different exact original value metadata observation count",rows)}
 source["main.go"]=main.String()
 expectedStream:=expected.String()
 typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,rows,"",&expectedStream,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
  root,err:=filepath.EvalSymlinks(t.TempDir())
  if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical ordinary value-meta capsule root",root,err)}
  inputs:=map[string][]byte{filepath.Join(root,"go.mod"):[]byte("module treedb.dev\n\ngo 1.23\n")}
  linked:=make([]string,0,len(source))
  paths:=map[string]string{}
  owners:=map[string]string{}
  for name,data:=range source{
   if !filepath.IsLocal(name)||!strings.HasSuffix(name,".go")||strings.HasSuffix(name,"_test.go")||data==""{t.Fatal("different ordinary value-meta source",name)}
   inputs[filepath.Join(root,name)]=[]byte(data)
   rust:="src/go/"+strings.TrimSuffix(name,".go")+".rs"
   paths[name]=rust;linked=append(linked,rust)
   if dir:=filepath.ToSlash(filepath.Dir(name));dir=="."{owners[name]="treedb.dev"}else{owners[name]="treedb.dev/"+dir}
  }
  for path,data:=range inputs{
   if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
   if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}
  }
  return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:paths["main.go"],linkedRust:linked,
   verifyEmission:func(t *testing.T,generated string){
    raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
    var m struct{Schema,Backend string;Files []Entry}
    if err!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=len(paths){t.Fatal("different exact ordinary value-meta manifest",err)}
    seen:=map[string]bool{}
    for _,row:=range m.Files{
     want,ok:=paths[row.Go]
     if !ok||seen[row.Go]||row.Rust!=want||row.Package!=owners[row.Go]||row.Role!="production"||row.SHA256!=fmt.Sprintf("%x",sha256.Sum256([]byte(source[row.Go]))){t.Fatal("different exact actual value-meta counterpart",row)}
     seen[row.Go]=true
     if info,err:=os.Lstat(filepath.Join(generated,want));err!=nil||!info.Mode().IsRegular(){t.Fatal("missing ordinary value-meta counterpart",want,err)}
    }
    leaf,err:=os.ReadFile(filepath.Join(generated,paths["internal/node/leaf.go"]))
    if err!=nil||!strings.Contains(string(leaf),"_g_leafColumnarPrefixV2ValueMetaAt(")||
     !strings.Contains(string(leaf),"_g_leafColumnarPrefixV2EnsureMeta("){t.Fatal("missing actual original generated value-meta methods",err)}
   }}
 })
}
