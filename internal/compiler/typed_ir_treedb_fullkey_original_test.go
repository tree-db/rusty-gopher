package compiler

import (
    "bytes"
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "strconv"
    "strings"
    "testing"
)

// Actual exact original TreeDB prefix-V2 key reader declaration capsule,
// tree-db/treedb 2981ed978647a4c197912596e2581eec663cd9fd.
// leaf.go Git 913593ff4c8dfe486f62f51879f3d9b9e090bce6, lines
// 264–291, 1649–1687, 1720–1801. No original body rewritten.
// The fixed scratch setup additionally retains original node.go
// Git 19d2e66ed14bf807759a152419c17c4abf7fd0e1 lines 203–221.
const typedIRTreeDBFullKeyLeafAdditions = `
func (n *Node) ensureKeyScratch(size int) []byte {
	if size < 0 {
		return nil
	}
	if size == 0 {
		return []byte{}
	}
	if cap(n.keyScratch) < size {
		if n.fixedKeyScratch {
			return nil
		}
		nextCap := cap(n.keyScratch)
		if nextCap < 64 {
			nextCap = 64
		}
		// Grow geometrically so repeated small key-length increases do not
		// allocate on every decode step.
		for nextCap < size {
			if nextCap > int(^uint(0)>>1)/2 {
				nextCap = size
				break
			}
			nextCap *= 2
		}
		n.keyScratch = make([]byte, nextCap)
	}
	return n.keyScratch[:size]
}

func (n *Node) leafColumnarPrefixV2KeyMetaAt(index uint16) (prefixLen int, suffix []byte, flags byte, err error) {
	count := n.Count()
	if index >= count {
		return 0, nil, 0, ErrCorruptedNode
	}
	if err := n.leafColumnarPrefixV2EnsureMeta(); err != nil {
		return 0, nil, 0, err
	}
	data := n.data

	keyOff := NodeHeaderSize + int(index)*2
	if keyOff+2 > len(data) {
		return 0, nil, 0, ErrCorruptedNode
	}
	keyStart := int(getUint16At(data, keyOff))
	keyEnd := len(data)
	if index+1 < count {
		nextKeyOff := keyOff + 2
		if nextKeyOff+2 > len(data) {
			return 0, nil, 0, ErrCorruptedNode
		}
		keyEnd = int(getUint16At(data, nextKeyOff))
	}
	if keyStart < n.leafColPrefixKeysBlobBase || keyEnd < keyStart || keyEnd > len(data) {
		return 0, nil, 0, ErrCorruptedNode
	}

	flags = data[n.leafColPrefixFlagsStart+int(index)]
	prefixOff := n.leafColPrefixPrefixStart + int(index)*2
	if prefixOff+2 > len(data) {
		return 0, nil, 0, ErrCorruptedNode
	}
	prefixLen = int(getUint16At(data, prefixOff))
	suffix = data[keyStart:keyEnd]
	if prefixLen < 0 || prefixLen > math.MaxInt-len(suffix) {
		return 0, nil, 0, ErrCorruptedNode
	}
	return prefixLen, suffix, flags, nil
}

func (n *Node) leafColumnarPrefixV2FullKeyFlagsAt(index uint16) ([]byte, byte, error) {
	count := n.Count()
	if index >= count {
		return nil, 0, ErrCorruptedNode
	}
	if n.leafValid && n.leafIndex == index {
		return n.leafKey, n.leafFlags, nil
	}

	if n.leafValid && n.leafIndex+1 == index {
		prefixLen, suffix, flags, err := n.leafColumnarPrefixV2KeyMetaAt(index)
		if err != nil {
			return nil, 0, err
		}
		if index%leafPrefixRestartInterval == 0 && prefixLen != 0 {
			return nil, 0, ErrCorruptedNode
		}
		if prefixLen > len(n.leafKey) {
			return nil, 0, ErrCorruptedNode
		}

		var key []byte
		if prefixLen == 0 {
			key = suffix
		} else {
			keyLen := prefixLen + len(suffix)
			key = n.ensureKeyScratch(keyLen)
			if len(key) != keyLen {
				return nil, 0, ErrCorruptedNode
			}
			sameBacking := len(n.leafKey) > 0 && len(key) > 0 && &n.leafKey[0] == &key[0]
			if !sameBacking && prefixLen > 0 {
				copy(key, n.leafKey[:prefixLen])
			}
			copy(key[prefixLen:], suffix)
		}
		n.leafKey = key
		n.leafIndex = index
		n.leafFlags = flags
		n.leafValid = true
		return key, flags, nil
	}

	restart := index - (index % leafPrefixRestartInterval)
	var prev []byte
	for i := restart; i <= index; i++ {
		prefixLen, suffix, flags, err := n.leafColumnarPrefixV2KeyMetaAt(i)
		if err != nil {
			return nil, 0, err
		}
		var key []byte
		if i == restart {
			if prefixLen != 0 {
				return nil, 0, ErrCorruptedNode
			}
			key = suffix
		} else {
			if prefixLen > len(prev) {
				return nil, 0, ErrCorruptedNode
			}
			keyLen := prefixLen + len(suffix)
			key = n.ensureKeyScratch(keyLen)
			if len(key) != keyLen {
				return nil, 0, ErrCorruptedNode
			}
			sameBacking := len(prev) > 0 && len(key) > 0 && &prev[0] == &key[0]
			if !sameBacking && prefixLen > 0 {
				copy(key, prev[:prefixLen])
			}
			copy(key[prefixLen:], suffix)
		}
		prev = key
		if i == index {
			n.leafKey = key
			n.leafIndex = index
			n.leafFlags = flags
			n.leafValid = true
			return key, flags, nil
		}
	}
	return nil, 0, ErrCorruptedNode
}
`
const typedIRTreeDBFullKeyScratchSetters = `
// SetKeyScratch installs caller-owned key scratch for prefix key reconstruction.
// The slice must not be mutated concurrently while the node is in use.
func (n *Node) SetKeyScratch(buf []byte) {
	if n == nil {
		return
	}
	if cap(buf) == 0 {
		n.keyScratch = nil
		return
	}
	n.keyScratch = buf[:0]
}

// SetFixedKeyScratch installs caller-owned bounded reconstruction storage.
// Oversized encoded keys fail with ErrCorruptedNode instead of growing it.
func (n *Node) SetFixedKeyScratch(buf []byte) {
	n.SetKeyScratch(buf)
	n.fixedKeyScratch = true
}
`

type typedIRTreeDBFullKeyNativeFixture struct{
    Name string
    Packed,Revisions bool
    DataHex,SHA256 string
    HeaderEnd,KeyBase int
    ViewOffset,ViewLength,ViewCapacity int
    Rows []struct{Index uint16;Flags byte;Start,End int;Corrupt bool}
}
type typedIRTreeDBFullKeySpec struct{
    name,mode string
    count int
    packed,revisions bool
    digest string
}
type typedIRTreeDBFullKeyLogical struct{
    key string
    flags byte
    start int
}
func typedIRTreeDBFullKeySpecs()[]typedIRTreeDBFullKeySpec{
    return []typedIRTreeDBFullKeySpec{
        {"all-inline-odd","inline",3,false,false,"240d0b59a09f22ca20335b4d933d247afa962c8204e5ba6a7e73af2cdfdfae80"},
        {"inline-high-byte-crossing","inline-wide",2,false,false,"bbd4f42149fe9b56fffdb4801545ba914cf99562932908e159f05843a7aeaebb"},
        {"all-pointer-unpacked-odd","pointer",3,false,false,"20eee2458e0208b3e3061b0a21637c01afe41998853ad72c519f0e64ded12f24"},
        {"all-pointer-packed-even-revision","pointer",4,true,true,"0781dc91446a7ef80363233216b951d481cc2f6b7a8c8d0f9dfb3c2218ac1d73"},
        {"mixed-even-restart","mixed",18,false,false,"a0bf7cc21daa6ede129361191ff095fde7d14b354d2596a0909dd7e371570d54"},
        {"mixed-packed-odd-revision-restart","mixed",17,true,true,"14d6dbe701e03a069c65d3f3c673836de0df0027e0eec72605c8c2bdf99725ba"},
    }
}
// Independent fixture oracle: the actual native Builder input keys
// were meta-key-%03d, whose prefix, suffix and flag directories are
// verified directly from physical bytes, not from a reader result.
func typedIRTreeDBFullKeyWireOracle(t *testing.T,s typedIRTreeDBFullKeySpec,f typedIRTreeDBFullKeyNativeFixture)([]byte,[]typedIRTreeDBFullKeyLogical){
    t.Helper()
    data,err:=hex.DecodeString(f.DataHex)
    if err!=nil||len(data)!=4096||f.Name!=s.name||f.Packed!=s.packed||f.Revisions!=s.revisions||
        f.SHA256!=s.digest||fmt.Sprintf("%x",sha256.Sum256(data))!=s.digest||
        f.ViewOffset<1||f.ViewLength!=4096||f.ViewCapacity<4096||f.ViewOffset+f.ViewCapacity>4104||
        len(f.Rows)!=s.count+2{t.Fatal("different actual native FullKey fixture custody",s.name,err)}
    le:=func(at int)int{return int(data[at])|int(data[at+1])<<8}
    flags:=0xe004
    if s.packed{flags|=0x1000}
    if s.revisions{flags|=0x0040}
    count:=s.count
    flagDir,prefixDir,headerEnd:=16+4*count,16+5*count,16+7*count
    if s.revisions{headerEnd+=8*count}
    if le(12)!=flags||le(14)!=count||f.HeaderEnd!=headerEnd{t.Fatal("different exact native page header",s.name)}
    logical:=make([]typedIRTreeDBFullKeyLogical,count)
    prefixes:=make([]int,count)
    totalSuffix:=0
    for i:=range logical{
        row:=&logical[i]
        row.key=fmt.Sprintf("meta-key-%03d",i)
        if s.mode=="pointer"||s.mode=="mixed"&&i%3==1{row.flags=1}else if s.mode=="mixed"&&i%3==2{row.flags=2}
        if i%16!=0{
            prev:=logical[i-1].key
            for prefixes[i]<len(prev)&&prefixes[i]<len(row.key)&&prev[prefixes[i]]==row.key[prefixes[i]]{prefixes[i]++}
        }
        totalSuffix+=len(row.key)-prefixes[i]
    }
    off:=4096-totalSuffix
    if off!=f.KeyBase||off<headerEnd{t.Fatal("different independent key blob start",s.name,off,f.KeyBase)}
    for i:=range logical{
        row:=&logical[i];row.start=off
        suffix:=row.key[prefixes[i]:]
        if le(16+2*i)!=off||le(prefixDir+2*i)!=prefixes[i]||data[flagDir+i]!=row.flags||
            string(data[off:off+len(suffix)])!=suffix{t.Fatal("different actual original Builder key bytes",s.name,i)}
        off+=len(suffix)
    }
    if off!=4096{t.Fatal("different independent key blob end",s.name)}
    return data,logical
}
type typedIRTreeDBFullKeyExpected struct{
    valid bool
    cacheIndex uint16
    cacheFlags byte
    cacheKey string
    cacheCap int
    scratchLen,scratchCap int
    scratchKey string
    caller []byte
    previousKind int // 0 nil, 1 original page view, 2 scratch view
    previousStart int
    previousKey string
    previousCap int
}
// This bounded logical model is based on original key inputs and the
// documented cache/view policy, never on emitted IR or native reader
// answers. The native Go execution and each generated Rust execution
// must independently match all resulting observable rows.
func typedIRTreeDBFullKeyExpectedStream(expected *strings.Builder,f typedIRTreeDBFullKeyNativeFixture,logical []typedIRTreeDBFullKeyLogical,order []uint16,fixed int){
    state:=typedIRTreeDBFullKeyExpected{scratchCap:fixed}
    if fixed>0{state.caller=bytes.Repeat([]byte{0x5a},fixed)}
    for _,id:=range order{
        idx:=int(id)
        kind,start,key,kcap,flags:=0,-1,"",0,byte(0)
        failed:=idx>=len(logical)
        if !failed&&idx%16!=0&&fixed>0&&fixed<len(logical[idx].key){failed=true}
        if !failed{
            row:=logical[idx];key,flags=row.key,row.flags
            if idx%16==0{
                kind,start,kcap=1,row.start,f.ViewCapacity-row.start
            }else{
                kind=2
                if fixed==0&&state.scratchCap==0{state.scratchCap=64;state.scratchLen=64}
                kcap=state.scratchCap
                state.scratchKey=key
                if fixed>0{copy(state.caller,[]byte(key))}
            }
            state.valid=true;state.cacheIndex=id;state.cacheFlags=flags;state.cacheKey=key;state.cacheCap=kcap
        }
        prev:=state.previousKey
        if state.previousKind==2{prev=state.scratchKey}
        previousAlias:=kind!=0&&kind==state.previousKind&&(kind==2||start==state.previousStart)
        fmt.Fprintf(expected,"%d %s %d %t %t %d %d %t %t %d %d %s %d %d %t %d %d %t %t %t %s %d %d %t %t %t %s true\n",
            id,key,flags,!failed,failed,len(key),kcap,failed,state.valid,state.cacheIndex,state.cacheFlags,state.cacheKey,
            len(state.cacheKey),state.cacheCap,!failed,state.scratchLen,state.scratchCap,kind==2,kind==1,previousAlias,
            prev,len(prev),state.previousCap,state.previousKind==0,kind==2&&fixed>0,fixed>0,hex.EncodeToString(state.caller))
        if !failed{
            state.previousKind,state.previousStart,state.previousKey,state.previousCap=kind,start,key,kcap
        }
    }
}
func TestTypedIROriginalTreeDBFullKeyNativeBuilderFixtures(t *testing.T){
    raw,err:=os.ReadFile(filepath.Join("..","..","testdata","typed_ir","treedb_original_builder_valuemeta","native-fixtures.json"))
    if err!=nil||len(raw)!=58526||fmt.Sprintf("%x",sha256.Sum256(raw))!="5567d9f056aedbd9e73f2d2515514b670524748c1a31e5d60ffe88b891aed506"{
        t.Fatal("different exact native Builder-produced page artifact",err)
    }
    var fixtures []typedIRTreeDBFullKeyNativeFixture
    decoder:=json.NewDecoder(bytes.NewReader(raw));decoder.DisallowUnknownFields()
    if err=decoder.Decode(&fixtures);err!=nil||len(fixtures)!=6{t.Fatal("different exact native Builder input roster",err)}
    specs:=typedIRTreeDBFullKeySpecs()
    if strings.Count(typedIRTreeDBValueMetaLeafSource,`import "treedb.dev/engine/page"`)!=1{t.Fatal("different exact original base leaf capsule")}
    source:=map[string]string{
        "engine/page/page.go":typedIRTreeDBValueMetaPageSource,
        "internal/node/node.go":typedIRTreeDBValueMetaNodeSource+typedIRTreeDBFullKeyScratchSetters,
        "internal/node/internal.go":typedIRTreeDBValueMetaInternalSource,
        "internal/node/leaf.go":strings.Replace(typedIRTreeDBValueMetaLeafSource,`import "treedb.dev/engine/page"`,"import (\n \"math\"\n \"treedb.dev/engine/page\"\n)",1)+typedIRTreeDBFullKeyLeafAdditions,
        "internal/node/observe_capsule.go":typedIRTreeDBValueMetaObserverSource+`
func ObserveFullKey(n *Node,index uint16)([]byte,byte,error) {
 return n.leafColumnarPrefixV2FullKeyFlagsAt(index)
}
`,
    }
    for path,want:=range map[string]string{
        "engine/page/page.go":"47b864feb90599f6dc567384d04efbe02a56b5b52a1b77decb071701d2b8a802",
        "internal/node/node.go":"abe10ef0554d0465bfea087c39cfc3d075aac0eaac9828960ce207d4a46589b8",
        "internal/node/internal.go":"d9839a8251ea856635f93f15fa53838924a7fc32850f3b63764df3f23d311de0",
        "internal/node/leaf.go":"294bfe4f45f11c3e82b8b5095c523b044590a6df87a47812a8c304c11e3f1251",
        "internal/node/observe_capsule.go":"a2b1ac634f8aeb97c2c9cb6801776e4052b06e8df0fecb4f1563a78a8dd0bfa0",
    }{if fmt.Sprintf("%x",sha256.Sum256([]byte(source[path])))!=want{t.Fatal("different exact original FullKey declaration capsule",path)}}
    // Synthetic observation only: no original method body is changed.
    source["internal/node/observe_capsule.go"]+=`
func ObserveFullKeyCache(n *Node)(bool,uint16,byte,[]byte,[]byte) {
 return n.leafValid,n.leafIndex,n.leafFlags,n.leafKey,n.keyScratch
}
`
    var main,expected strings.Builder
    main.WriteString(`package main
import "treedb.dev/internal/node"
func sameStart(a,b []byte)bool{
 return len(a)>0&&len(b)>0&& &a[0]==&b[0]
}
func equalBacking(a,b []byte)bool{
 if len(a)!=len(b){return false}
 for i:=0;i<len(a);i++{if a[i]!=b[i]{return false}}
 return true
}
func scratchHex(data []byte)string{
 const digits="0123456789abcdef"
 out:=make([]byte,2*len(data))
 for i,b:=range data{out[2*i]=digits[b>>4];out[2*i+1]=digits[b&15]}
 return string(out)
}
func observe(raw []byte,off,viewCap,fixed int,order []uint16,starts []int){
 backing:=make([]byte,4104)
 for i:=0;i<len(backing);i++{backing[i]=0xa7}
 copy(backing[off:],raw)
 original:=make([]byte,len(backing));copy(original,backing)
 data:=backing[off:off+4096:off+viewCap]
 n:=node.NewNode(data)
 var callerFull []byte
 if fixed>0{
  callerScratch:=make([]byte,0,fixed)
  callerFull=callerScratch[:cap(callerScratch)]
  for i:=0;i<len(callerFull);i++{callerFull[i]=0x5a}
  n.SetFixedKeyScratch(callerScratch)
 }
 var previous []byte
 for pos,i:=range order{
  k,flags,err:=node.ObserveFullKey(n,i)
  valid,cIndex,cFlags,cKey,scratch:=node.ObserveFullKeyCache(n)
  inPage:=false
  if starts[pos]>=0&&starts[pos]<len(data){inPage=sameStart(k,data[starts[pos]:])}
  println(i,string(k),flags,err==nil,err==node.ErrCorruptedNode,len(k),cap(k),k==nil,valid,cIndex,cFlags,string(cKey),len(cKey),cap(cKey),sameStart(k,cKey),len(scratch),cap(scratch),sameStart(k,scratch[:cap(scratch)]),inPage,sameStart(k,previous),string(previous),len(previous),cap(previous),previous==nil,sameStart(k,callerFull),sameStart(scratch[:cap(scratch)],callerFull),scratchHex(callerFull),equalBacking(backing,original))
  if err==nil{previous=k}
 }
}
`)
    rows,cases:=0,0
    for i,f:=range fixtures{
        data,logical:=typedIRTreeDBFullKeyWireOracle(t,specs[i],f)
        count:=len(logical)
        emit:=func(order []uint16,fixed int){
            fmt.Fprintf(&main,"func observeCase%d(){\nobserve([]byte(%s),%d,%d,%d,[]uint16{",cases,strconv.Quote(string(data)),f.ViewOffset,f.ViewCapacity,fixed)
            for _,id:=range order{fmt.Fprintf(&main,"%d,",id)}
            main.WriteString("},[]int{")
            for _,id:=range order{
                start:=-1
                if int(id)<count{start=logical[id].start}
                fmt.Fprintf(&main,"%d,",start)
            }
            main.WriteString("})\n}\n")
            typedIRTreeDBFullKeyExpectedStream(&expected,f,logical,order,fixed)
            rows+=len(order);cases++
        }
        order:=make([]uint16,0,count+6)
        for j:=0;j<count;j++{order=append(order,uint16(j))}
        order=append(order,uint16(count-1),0,0,1,uint16(count),1)
        emit(order,0)
        if f.Name=="mixed-even-restart"{
            emit([]uint16{0,1,0},8)
            // After the failed 18, cache still holds 1. Jump to 17
            // and then backwards to 3: neither is sequential from cache.
            emit([]uint16{0,1,1,16,17,0,1,18,17,3},16)
        }
    }
    main.WriteString("func main(){\n")
    for i:=0;i<cases;i++{fmt.Fprintf(&main,"observeCase%d()\n",i)}
    main.WriteString("}\n")
    if rows!=96||cases!=8{t.Fatal("different independent native FullKey observation roster",rows,cases)}
    source["main.go"]=main.String()
    expectedStream:=expected.String()
    factory:=func(t *testing.T)typedIRNumericParityArchiveFixture{
        root,err:=filepath.EvalSymlinks(t.TempDir())
        if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical ordinary original FullKey capsule",root,err)}
        inputs:=map[string][]byte{filepath.Join(root,"go.mod"):[]byte("module treedb.dev\n\ngo 1.23\n")}
        linked:=make([]string,0,len(source))
        paths:=map[string]string{}
        owners:=map[string]string{}
        for name,data:=range source{
            if !filepath.IsLocal(name)||!strings.HasSuffix(name,".go")||strings.HasSuffix(name,"_test.go")||data==""{t.Fatal("different actual original FullKey source",name)}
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
                if err!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=len(paths){t.Fatal("different exact original FullKey manifest",err)}
                seen:=map[string]bool{}
                for _,row:=range m.Files{
                    want,ok:=paths[row.Go]
                    if !ok||seen[row.Go]||row.Rust!=want||row.Package!=owners[row.Go]||row.Role!="production"||row.SHA256!=fmt.Sprintf("%x",sha256.Sum256([]byte(source[row.Go]))){t.Fatal("different exact original FullKey source counterpart",row)}
                    seen[row.Go]=true
                    if info,err:=os.Lstat(filepath.Join(generated,want));err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual original FullKey counterpart",want,err)}
                }
                leaf,err:=os.ReadFile(filepath.Join(generated,paths["internal/node/leaf.go"]))
                if err!=nil{t.Fatal(err)}
                for _,name:=range []string{"leafColumnarPrefixV2FullKeyFlagsAt","leafColumnarPrefixV2KeyMetaAt","ensureKeyScratch","leafColumnarPrefixV2EnsureMeta"}{
                    if !strings.Contains(string(leaf),"_g_"+name+"("){t.Fatal("missing actual original generated key reader",name)}
                }
                node,err:=os.ReadFile(filepath.Join(generated,paths["internal/node/node.go"]))
                if err!=nil||!strings.Contains(string(node),"_g_SetFixedKeyScratch(")||!strings.Contains(string(node),"_g_SetKeyScratch("){t.Fatal("missing actual original scratch setters",err)}
            }}
    }
    t.Run("default",func(t *testing.T){
        typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,rows,"",&expectedStream,true,factory)
    })
    t.Run("readable",func(t *testing.T){
        typedIRNumericProductionParityCheckedReadableFixtureMode(t,rows,"",&expectedStream,factory)
    })
}
