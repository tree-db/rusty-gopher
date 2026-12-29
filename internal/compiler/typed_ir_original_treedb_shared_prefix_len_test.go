package compiler

// Exact untouched self-contained TreeDB declaration on the ordinary
// production typed-IR route. The surrounding command is a fresh
// independent test driver; no TreeDB package initialization, database,
// focused archive exception or application identity is supplied.
import(
    "fmt"
    "strings"
    "testing"
)

const typedIRTreeDBSharedPrefixSourceCommit="2981ed978647a4c197912596e2581eec663cd9fd"
const typedIRTreeDBSharedPrefixSourcePath="internal/node/builder.go"
const typedIRTreeDBSharedPrefixSourceBlob="80eb7b7cd620478ff2deb74c4a13fe90e09db655"
const typedIRTreeDBSharedPrefixSourceSHA="305c92b87be83af6f5d210281294fe69ec905cbe9ece1c86dc840c788b3d0c7d"
const typedIRTreeDBSharedPrefixDeclStart=61573
const typedIRTreeDBSharedPrefixDeclEnd=61910
const typedIRTreeDBSharedPrefixDeclSHA="10eb87a92963c6aa365d7faf653e2ca1155a1f9c36efef51b16894a5b2a74604"
const typedIRTreeDBSharedPrefixDecl=`func sharedPrefixLen(a, b []byte) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	i := 0
	for i+8 <= n {
		diff := binary.LittleEndian.Uint64(a[i:]) ^ binary.LittleEndian.Uint64(b[i:])
		if diff != 0 {
			return i + bits.TrailingZeros64(diff)>>3
		}
		i += 8
	}
	for ; i < n; i++ {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}`

// Independent ordinary source fixture and host byte-by-byte oracle.
// The generated/native command receives only actual inputs, never
// expected answer bytes. Word/bit/tail positions and descriptor
// offsets are varied independently of the source algorithm.
func TestTypedIROriginalTreeDBSharedPrefixLenOrdinaryParity(t *testing.T){
    if len(typedIRTreeDBSharedPrefixDecl)!=typedIRTreeDBSharedPrefixDeclEnd-typedIRTreeDBSharedPrefixDeclStart||
        externalSHA([]byte(typedIRTreeDBSharedPrefixDecl))!=typedIRTreeDBSharedPrefixDeclSHA||
        typedIRTreeDBSharedPrefixSourceCommit!="2981ed978647a4c197912596e2581eec663cd9fd"||typedIRTreeDBSharedPrefixSourcePath!="internal/node/builder.go"||
        typedIRTreeDBSharedPrefixSourceBlob!="80eb7b7cd620478ff2deb74c4a13fe90e09db655"||typedIRTreeDBSharedPrefixSourceSHA!="305c92b87be83af6f5d210281294fe69ec905cbe9ece1c86dc840c788b3d0c7d"{t.Fatal("different exact pinned original sharedPrefixLen declaration custody")}
    type observation struct{a,b []byte;as,bs string}
    rows:=[]observation{}
    literal:=func(v []byte)string{
        if v==nil{return "nil"}
        var s strings.Builder;s.WriteString("[]byte{")
        for i,x:=range v{if i!=0{s.WriteByte(',')};fmt.Fprintf(&s,"%d",x)}
        s.WriteByte('}');return s.String()
    }
    add:=func(a,b []byte){rows=append(rows,observation{a,b,literal(a),literal(b)})}
    pattern:=func(n int)[]byte{v:=make([]byte,n);for j:=range v{v[j]=byte((j*37+131)%256)};return v}
    clone:=func(x []byte)[]byte{return append([]byte{},x...)}
    // Distinct nil and allocated empty descriptors.
    add(nil,nil);add(nil,[]byte{});add([]byte{},nil);add(nil,[]byte{1});add([]byte{1},nil)
    // Every equal length from empty through two complete words
    // and two byte-tail elements, with separately allocated backing.
    for n:=0;n<=18;n++{v:=pattern(n);add(v,clone(v))}
    // First mismatch at every byte of three complete words and
    // one tail byte. Rotate the changed bit within the differing byte.
    for i:=0;i<25;i++{a,b:=pattern(25),pattern(25);b[i]^=byte(1<<uint(i%8));add(a,b)}
    // All eight changed bit positions within the same byte of a word.
    for k:=0;k<8;k++{a,b:=pattern(16),pattern(16);b[11]^=byte(1<<uint(k));add(a,b)}
    // Unequal lengths, both orientations, around word boundaries.
    for _,pair:=range [][2]int{{3,8},{8,3},{8,9},{9,8},{16,17},{17,16},{0,9},{9,0}}{add(pattern(pair[0]),pattern(pair[1]))}
    view:=func(a,b []byte,alo,ahi,blo,bhi int){
        rows=append(rows,observation{a[alo:ahi],b[blo:bhi],fmt.Sprintf("(%s)[%d:%d]",literal(a),alo,ahi),fmt.Sprintf("(%s)[%d:%d]",literal(b),blo,bhi)})
    }
    // Nonzero descriptor offsets and backing capacity beyond length.
    base:=pattern(28)
    a:=append([]byte{9,8,7},base...);b:=append([]byte{1,2},base...)
    view(a,b,3,21,2,20)
    changed:=clone(b);changed[2+9]^=128;view(a,changed,3,21,2,20)
    view(a,b,3,10,2,18)
    view(a,b,3,3,2,20)
    if len(rows)!=69{t.Fatal("different exact independent source matrix count",len(rows))}
    var source,expected strings.Builder
    source.WriteString("package main\nimport (\"encoding/binary\"; \"math/bits\")\n")
    source.WriteString(typedIRTreeDBSharedPrefixDecl)
    source.WriteString("\nfunc main(){\n")
    for j,row:=range rows{
        fmt.Fprintf(&source,"println(%d,sharedPrefixLen(%s,%s))\n",j,row.as,row.bs)
        n:=0
        for n<len(row.a)&&n<len(row.b)&&row.a[n]==row.b[n]{n++}
        fmt.Fprintf(&expected,"%d %d\n",j,n)
    }
    source.WriteString("}\n")
    typedIRNumericProductionParityExactStreams(t,"example.invalid/original-shared-prefix-len",source.String(),"",expected.String())
}
