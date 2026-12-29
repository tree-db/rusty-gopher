package compiler

// Current ordinary typed-IR regression proposal. Both writer functions and
// the named Record declaration are byte-for-byte from the pinned original
// TreeDB source. The observation driver and independently evaluated test
// vectors are separate; no Writer implementation, raw I/O or manual cut.
import (
 "crypto/sha256"
 "fmt"
 "strconv"
 "strings"
 "testing"
)

const typedIRWriterCompressionRecord = `type Record struct {
	RID   uint64
	Value []byte
}`
const typedIRWriterCompressionEntropy = `func isUltraLowEntropySample(value []byte) bool {
	// EncodeAllParts can be faster than concatenating into a contiguous payload
	// for ultra-compressible workloads (where the zstd/dict encode itself is very
	// fast and the memcpy dominates). However, EncodeAllParts can emit more
	// (smaller) blocks for many small parts which can degrade ratio and
	// throughput on higher-entropy payloads, so we gate the no-copy path on a
	// cheap entropy proxy.
	//
	// We use a prefix+suffix unique byte count to detect highly repetitive
	// values even when high-entropy bytes appear only in the tail.
	if len(value) == 0 {
		return false
	}
	const sampleBytes = 512
	prefixLen := len(value)
	suffixLen := 0
	if prefixLen > sampleBytes {
		prefixLen = sampleBytes / 2
		suffixLen = sampleBytes - prefixLen
	}

	var seen [4]uint64
	for i := 0; i < prefixLen; i++ {
		b := value[i]
		seen[b>>6] |= 1 << (b & 63)
	}
	if suffixLen > 0 {
		start := len(value) - suffixLen
		for i := start; i < len(value); i++ {
			b := value[i]
			seen[b>>6] |= 1 << (b & 63)
		}
	}
	unique := bits.OnesCount64(seen[0]) + bits.OnesCount64(seen[1]) + bits.OnesCount64(seen[2]) + bits.OnesCount64(seen[3])
	return unique <= 32
}`
const typedIRWriterCompressionDecision = `func shouldUseEncodeAllParts(records []Record, rawPayloadBytes int) bool {
	k := len(records)
	if k <= 1 || rawPayloadBytes <= 0 {
		return false
	}
	const (
		noCopyMinRawBytes = 128 << 10
		noCopyMinAvgBytes = 8 << 10
		// Allow a more aggressive no-copy path for ultra-compressible payloads
		// where the memcpy becomes a measurable fraction of wall time.
		noCopyUltraMinAvgBytes = 4 << 10
		// Small-value grouped frames (e.g. 128B values at large K) can still be
		// copy-bound on ultra-low-entropy streams.
		noCopyTinyUltraMinRawBytes = 8 << 10
		noCopyTinyUltraMinAvgBytes = 96
	)
	avg := rawPayloadBytes / k
	if rawPayloadBytes >= noCopyMinRawBytes && avg >= noCopyMinAvgBytes {
		return true
	}
	if rawPayloadBytes >= noCopyMinRawBytes && avg >= noCopyUltraMinAvgBytes {
		return isUltraLowEntropySample(records[0].Value)
	}
	if rawPayloadBytes >= noCopyTinyUltraMinRawBytes && avg >= noCopyTinyUltraMinAvgBytes {
		return isUltraLowEntropySample(records[0].Value)
	}
	return false
}`

const typedIRWriterCompressionObserve = `
func unchangedBytes(a,b []byte) bool {
 if len(a)!=len(b){return false}
 for i:=0;i<len(a);i++{
  if a[i]!=b[i]{return false}
 }
 return true
}
func sameView(a,b []byte) bool {
 if (a==nil)!=(b==nil)||len(a)!=len(b)||cap(a)!=cap(b){return false}
 return unchangedBytes(a,b)
}
func snapshot(a []byte) []byte {
 b:=make([]byte,len(a))
 copy(b,a)
 return b
}
func observeEntropy(label string,back []byte,lo,hi,max int) {
 before:=snapshot(back)
 a:=back[lo:hi:max]
 n,c,wasNil:=len(a),cap(a),a==nil
 got:=isUltraLowEntropySample(a)
 ok:=unchangedBytes(back,before)&&len(a)==n&&cap(a)==c&&(a==nil)==wasNil
 println(label,got,len(a),cap(a),a==nil,ok)
}
func observeDecision(label string,k,raw int,back []byte,aLo,aHi,aMax,bLo,bHi,bMax int,aNil,bNil bool) {
 before:=snapshot(back)
 var a,b []byte
 if !aNil{a=back[aLo:aHi:aMax]}
 if !bNil{b=back[bLo:bHi:bMax]}
 var records []Record
 if k>=0{records=make([]Record,k)}
 for i:=0;i<len(records);i++{
  if i==0{records[i]=Record{RID:101,Value:a}}else{
   records[i]=Record{RID:uint64(i)+101,Value:b}
  }
 }
 n,c,wasNil:=len(records),cap(records),records==nil
 got:=shouldUseEncodeAllParts(records,raw)
 ok:=unchangedBytes(back,before)&&len(records)==n&&cap(records)==c&&(records==nil)==wasNil
 for i:=0;i<len(records);i++{
  expected:=b
  if i==0{expected=a}
  ok=ok&&records[i].RID==uint64(i)+101&&sameView(records[i].Value,expected)
 }
 println(label,got,len(records),cap(records),records==nil,ok)
}
`

type typedIRWriterCompressionRange struct{lo,hi,max int; nilValue bool}
type typedIRWriterCompressionEntropyCase struct{label string; backing []byte; view typedIRWriterCompressionRange}
type typedIRWriterCompressionDecisionCase struct{label string; k,raw int; backing []byte; a,b typedIRWriterCompressionRange}

func typedIRWriterCompressionPattern(n,distinct,offset int)[]byte{
 b:=make([]byte,n)
 for i:=range b{b[i]=byte((i%distinct+offset)&255)}
 return b
}
func typedIRWriterCompressionLiteral(b []byte) string {
 if b==nil{return "nil"}
 return "[]byte("+strconv.Quote(string(b))+")"
}
func typedIRWriterCompressionSlice(b []byte,r typedIRWriterCompressionRange)[]byte{
 if r.nilValue{return nil}
 return b[r.lo:r.hi:r.max]
}
// Independent set oracle. It intentionally does not duplicate the original
// 4-word bitset, shift/index expression or count_ones implementation.
func typedIRWriterCompressionEntropyOracle(b []byte)bool{
 if len(b)==0{return false}
 seen:=map[byte]struct{}{}
 if len(b)<=512{
  for _,x:=range b{seen[x]=struct{}{}}
 }else{
  for _,x:=range b[:256]{seen[x]=struct{}{}}
  for _,x:=range b[len(b)-256:]{seen[x]=struct{}{}}
 }
 return len(seen)<=32
}
func typedIRWriterCompressionDecisionOracle(k,raw int,a []byte)bool{
 if k<2||raw<=0{return false}
 avg:=raw/k
 if raw>=131072&&avg>=8192{return true}
 // Large ultra-low threshold and tiny threshold are checked separately in
 // the original; the independent union is equivalent for all low-entropy
 // rows, including the original large threshold branch.
 eligible:=(raw>=131072&&avg>=4096)||(raw>=8192&&avg>=96)
 return eligible&&typedIRWriterCompressionEntropyOracle(a)
}

func TestTypedIROriginalTreeDBWriterCompressionDecisionParity(t *testing.T){
 for _,row:=range []struct{body,sha string;n int}{
  {typedIRWriterCompressionRecord,"d7f8f76b6de956ae496c800157cfba9817e0c7d6d5a213dea0609a438e475e95",50},
  {typedIRWriterCompressionEntropy,"53a57c81c1309ffb967ef33e152902c5cf44ceb1ad7fdf95043e9526373ff6f4",1198},
  {typedIRWriterCompressionDecision,"62cb973c2ff6d05166a6b107b5e61d502a1153b4f2951b12f611042d0dfa1f19",996},
 }{
  if len(row.body)!=row.n||fmt.Sprintf("%x",sha256.Sum256([]byte(row.body)))!=row.sha{t.Fatal("original TreeDB writer declaration bytes changed")}
 }
 // All source-authenticated original declarations above are the actual
 // production route. Construct deterministic input source from independent
 // host-side fixture bytes, not expected answers embedded in the driver.
 var source,expected strings.Builder
 source.WriteString("package main\nimport \"math/bits\"\n")
 source.WriteString(typedIRWriterCompressionRecord+"\n")
 source.WriteString(typedIRWriterCompressionEntropy+"\n")
 source.WriteString(typedIRWriterCompressionDecision+"\n")
 source.WriteString(typedIRWriterCompressionObserve)
 source.WriteString("\nfunc main(){\n")
 full:=func(b []byte)typedIRWriterCompressionRange{return typedIRWriterCompressionRange{0,len(b),len(b),false}}
 entropy:=[]typedIRWriterCompressionEntropyCase{}
 addEntropy:=func(label string,b []byte){entropy=append(entropy,typedIRWriterCompressionEntropyCase{label,b,full(b)})}
 addEntropy("nil",nil)
 addEntropy("empty",[]byte{})
 addEntropy("single",[]byte{255})
 groups:=[]byte{}
 for g:=0;g<4;g++{
  for _,bit:=range []int{0,1,7,15,31,47,62,63}{groups=append(groups,byte(g*64+bit))}
 }
 addEntropy("all-four-words-32",groups)
 addEntropy("all-four-words-33",append(append([]byte(nil),groups...),byte(60)))
 for _,n:=range []int{255,256,511,512,513,1024}{
  addEntropy(fmt.Sprintf("len-%d-low",n),typedIRWriterCompressionPattern(n,32,0))
  addEntropy(fmt.Sprintf("len-%d-high",n),typedIRWriterCompressionPattern(n,33,0))
 }
 middle:=typedIRWriterCompressionPattern(513,32,0)
 middle[256]=200
 addEntropy("middle-513-skipped-33rd",middle)
 whole:=typedIRWriterCompressionPattern(512,32,0)
 whole[256]=200
 addEntropy("middle-512-included-33rd",whole)
 wide:=typedIRWriterCompressionPattern(1025,32,0)
 for i:=256;i<len(wide)-256;i++{wide[i]=byte(i)}
 addEntropy("wide-middle-ignored",wide)
 tail:=append([]byte(nil),wide...);tail[len(tail)-2]=200
 addEntropy("wide-tail-included",tail)
 prefix:=append([]byte(nil),wide...);prefix[1]=200
 addEntropy("wide-prefix-included",prefix)
 spare:=typedIRWriterCompressionPattern(600,256,0)
 copy(spare[13:13+96],typedIRWriterCompressionPattern(96,32,100))
 entropy=append(entropy,typedIRWriterCompressionEntropyCase{"spare-cap-visible-only",spare,typedIRWriterCompressionRange{13,109,600,false}})
 for _,row:=range entropy{
  a:=typedIRWriterCompressionSlice(row.backing,row.view)
  fmt.Fprintf(&source,"observeEntropy(%q,%s,%d,%d,%d)\n",row.label,typedIRWriterCompressionLiteral(row.backing),row.view.lo,row.view.hi,row.view.max)
  fmt.Fprintf(&expected,"%s %t %d %d %t true\n",row.label,typedIRWriterCompressionEntropyOracle(a),len(a),cap(a),a==nil)
 }
 // First record low, second high: different views of the same backing,
 // overlapping by 32 bytes, with distinct RIDs and capacities.
 backing:=typedIRWriterCompressionPattern(640,33,0)
 copy(backing[:256],typedIRWriterCompressionPattern(256,8,0))
 low:=typedIRWriterCompressionRange{0,256,640,false}
 high:=typedIRWriterCompressionRange{224,512,544,false}
 if !typedIRWriterCompressionEntropyOracle(typedIRWriterCompressionSlice(backing,low))||typedIRWriterCompressionEntropyOracle(typedIRWriterCompressionSlice(backing,high)){t.Fatal("invalid independent low/high fixture")}
 empty:=typedIRWriterCompressionRange{0,0,640,false}
 nilView:=typedIRWriterCompressionRange{nilValue:true}
 rows:=[]typedIRWriterCompressionDecisionCase{}
 addDecision:=func(label string,k,raw int,a,b typedIRWriterCompressionRange){rows=append(rows,typedIRWriterCompressionDecisionCase{label,k,raw,backing,a,b})}
 addDecision("nil-records",-1,131072,low,high)
 addDecision("empty-records",0,131072,low,high)
 addDecision("one-record",1,131072,low,high)
 addDecision("negative-raw",2,-1,low,high)
 addDecision("zero-raw",2,0,low,high)
 for _,raw:=range []int{8191,8192,8193}{
  addDecision(fmt.Sprintf("tiny-raw-%d-low-first",raw),2,raw,low,high)
  addDecision(fmt.Sprintf("tiny-raw-%d-high-first",raw),2,raw,high,low)
 }
 for _,avg:=range []int{95,96,97}{
  addDecision(fmt.Sprintf("tiny-avg-%d-low-first",avg),87,87*avg,low,high)
  addDecision(fmt.Sprintf("tiny-avg-%d-high-first",avg),87,87*avg,high,low)
 }
 // 87*96-1 is above the tiny raw gate but has floor average 95, not 96.
 addDecision("tiny-avg-floor-below-cut-low-first",87,8351,low,high)
 for _,raw:=range []int{131071,131072,131073}{
  addDecision(fmt.Sprintf("large-raw-%d-high-first",raw),16,raw,high,low)
  addDecision(fmt.Sprintf("large-raw-%d-low-first",raw),16,raw,low,high)
 }
 for _,avg:=range []int{8191,8192,8193}{
  addDecision(fmt.Sprintf("large-avg-%d-high-first",avg),17,17*avg,high,low)
 }
 // 17*8192-1 has floor average 8191, so high entropy cannot bypass.
 addDecision("large-avg-floor-below-cut-high-first",17,139263,high,low)
 for _,avg:=range []int{4095,4096,4097}{
  addDecision(fmt.Sprintf("ultra-avg-%d-low-first",avg),33,33*avg,low,high)
  addDecision(fmt.Sprintf("ultra-avg-%d-high-first",avg),33,33*avg,high,low)
 }
 addDecision("empty-first",2,8192,empty,low)
 addDecision("nil-first",2,8192,nilView,low)
 addDecision("high-first-large-bypass",2,131072,high,low)
 addDecision("same-low-alias",2,8192,low,low)
 addDecision("same-high-alias",2,8192,high,high)
 for _,row:=range rows{
  a,b:=row.a,row.b
  fmt.Fprintf(&source,"observeDecision(%q,%d,%d,%s,%d,%d,%d,%d,%d,%d,%t,%t)\n",row.label,row.k,row.raw,typedIRWriterCompressionLiteral(row.backing),a.lo,a.hi,a.max,b.lo,b.hi,b.max,a.nilValue,b.nilValue)
  n:=row.k;if n<0{n=0}
  fmt.Fprintf(&expected,"%s %t %d %d %t true\n",row.label,typedIRWriterCompressionDecisionOracle(row.k,row.raw,typedIRWriterCompressionSlice(row.backing,a)),n,n,row.k<0)
 }
 if len(entropy)!=23||len(rows)!=39{t.Fatalf("different independent observation roster entropy=%d decision=%d",len(entropy),len(rows))}
 source.WriteString("}\n")
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-original-writer-compression",func(*testing.T)string{return source.String()},"",expected.String())
}
