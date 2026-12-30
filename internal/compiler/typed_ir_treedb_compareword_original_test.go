package compiler

import (
 "crypto/sha256"
 "fmt"
 "strings"
 "testing"
)

// Exact untouched original source: tree-db/treedb 2981ed978647a4c197912596e2581eec663cd9fd,
// internal/node/leaf.go Git blob 913593ff4c8dfe486f62f51879f3d9b9e090bce6.
// Bytes [939,3133) and [3493,4390), including original terminal LF.
const typedIRTreeDBCompareLeafKeyOriginal = `func compareLeafKey(a, b []byte) int {
	la, lb := len(a), len(b)
	minLen := la
	if lb < minLen {
		minLen = lb
	}
	if minLen >= 8 {
		av0 := binary.BigEndian.Uint64(a[:8])
		bv0 := binary.BigEndian.Uint64(b[:8])
		if av0 != bv0 {
			if av0 < bv0 {
				return -1
			}
			return 1
		}
		if minLen <= 16 {
			if minLen > 8 {
				av1 := binary.BigEndian.Uint64(a[minLen-8 : minLen])
				bv1 := binary.BigEndian.Uint64(b[minLen-8 : minLen])
				if av1 != bv1 {
					if av1 < bv1 {
						return -1
					}
					return 1
				}
			}
			if la < lb {
				return -1
			}
			if la > lb {
				return 1
			}
			return 0
		}
		av1 := binary.BigEndian.Uint64(a[8:16])
		bv1 := binary.BigEndian.Uint64(b[8:16])
		if av1 != bv1 {
			if av1 < bv1 {
				return -1
			}
			return 1
		}
		if minLen <= 24 {
			av2 := binary.BigEndian.Uint64(a[minLen-8 : minLen])
			bv2 := binary.BigEndian.Uint64(b[minLen-8 : minLen])
			if av2 != bv2 {
				if av2 < bv2 {
					return -1
				}
				return 1
			}
			if la < lb {
				return -1
			}
			if la > lb {
				return 1
			}
			return 0
		}
		if minLen <= 32 {
			av2 := binary.BigEndian.Uint64(a[16:24])
			bv2 := binary.BigEndian.Uint64(b[16:24])
			if av2 != bv2 {
				if av2 < bv2 {
					return -1
				}
				return 1
			}
			av3 := binary.BigEndian.Uint64(a[minLen-8 : minLen])
			bv3 := binary.BigEndian.Uint64(b[minLen-8 : minLen])
			if av3 != bv3 {
				if av3 < bv3 {
					return -1
				}
				return 1
			}
			if la < lb {
				return -1
			}
			if la > lb {
				return 1
			}
			return 0
		}
		return bytes.Compare(a[16:], b[16:])
	}
	if minLen >= 4 {
		av0 := binary.BigEndian.Uint32(a[:4])
		bv0 := binary.BigEndian.Uint32(b[:4])
		if av0 != bv0 {
			if av0 < bv0 {
				return -1
			}
			return 1
		}
		if minLen > 4 {
			av1 := binary.BigEndian.Uint32(a[minLen-4 : minLen])
			bv1 := binary.BigEndian.Uint32(b[minLen-4 : minLen])
			if av1 != bv1 {
				if av1 < bv1 {
					return -1
				}
				return 1
			}
		}
		if la < lb {
			return -1
		}
		if la > lb {
			return 1
		}
		return 0
	}
	for i := 0; i < minLen; i++ {
		if a[i] != b[i] {
			if a[i] < b[i] {
				return -1
			}
			return 1
		}
	}
	if la < lb {
		return -1
	}
	if la > lb {
		return 1
	}
	return 0
}
`
const typedIRTreeDBCompareLeafKeyFromWordOriginal = `func compareLeafKeyFromWord(a, b []byte, skip int) (int, int) {
	la, lb := len(a), len(b)
	if skip > la || skip > lb {
		return compareLeafKey(a, b), 0
	}
	minLen := la
	if lb < minLen {
		minLen = lb
	}
	off := skip
	for off+8 <= minLen {
		av := binary.BigEndian.Uint64(a[off : off+8])
		bv := binary.BigEndian.Uint64(b[off : off+8])
		if av != bv {
			if av < bv {
				return -1, off
			}
			return 1, off
		}
		off += 8
	}
	if off < minLen {
		if minLen >= 8 {
			av := binary.BigEndian.Uint64(a[minLen-8 : minLen])
			bv := binary.BigEndian.Uint64(b[minLen-8 : minLen])
			if av != bv {
				if av < bv {
					return -1, off
				}
				return 1, off
			}
		} else {
			for i := off; i < minLen; i++ {
				if a[i] != b[i] {
					if a[i] < b[i] {
						return -1, off
					}
					return 1, off
				}
			}
		}
	}
	if la < lb {
		return -1, off
	}
	if la > lb {
		return 1, off
	}
	return 0, off
}
`

type typedIRTreeDBCompareWordCase struct { a,b []byte; skip int }

func typedIRTreeDBCompareWordCases() []typedIRTreeDBCompareWordCase {
 var rows []typedIRTreeDBCompareWordCase
 fresh:=func(n int)[]byte{a:=make([]byte,n);for i:=range a{a[i]=byte(129+37*i)};return a}
 clone:=func(a []byte)[]byte{if a==nil{return nil};b:=make([]byte,len(a));copy(b,a);return b}
 add:=func(a,b []byte,skip int){rows=append(rows,typedIRTreeDBCompareWordCase{clone(a),clone(b),skip})}
 // Distinct threshold lengths around each word boundary; equal and
 // prefix cases exercise the returned count, including zero-length.
 for _,n:=range []int{0,1,3,4,7,8,9,15,16,17,23,24,25,31,32,33,40}{
  a,b:=fresh(n),fresh(n+1)
  skip:=n/8*8
  add(a,a,0)
  if skip!=0{add(a,a,skip)}
  add(a,b,skip);add(b,a,skip)
  if n>0{
   x,y:=fresh(n),fresh(n)
   x[n-1],y[n-1]=0x80,0xff
   add(x,y,0);add(y,x,(n-1)/8*8)
  }
 }
 // The first differing unsigned byte on either side of every sampled
 // boundary. Each skip is backed by a truly equal prefix.
 for _,pos:=range []int{0,3,4,7,8,15,16,23,24,31,32,39}{
  a,b:=fresh(40),fresh(40)
  a[pos],b[pos]=0x7f,0x80
  skip:=pos/8*8
  add(a,b,skip);add(b,a,skip)
  if skip!=0{add(a,b,0)}
 }
 // Nil and allocated empty are distinct descriptors. Out-of-range
 // skips exercise the original fallback, not replayed comparator rows.
 add(nil,nil,0);add(nil,[]byte{},0);add([]byte{},nil,0)
 add(nil,[]byte{0xff},8);add([]byte{0xff},nil,8)
 add(fresh(7),fresh(9),8);add(fresh(9),fresh(7),8)
 add(fresh(16),fresh(16),24)
 add([]byte{0x80},[]byte{0xff},8)
 add([]byte{0xff},[]byte{0x80},8)
 return rows
}

// Independent byte-wise reference, not a copy of the original
// word-loading or tail-overlap algorithm. All in-range skips must be
// nonnegative multiples of eight with the promised equal prefix.
func typedIRTreeDBCompareWordOracle(t *testing.T,row typedIRTreeDBCompareWordCase)(int,int){
 t.Helper()
 min:=len(row.a);if len(row.b)<min{min=len(row.b)}
 if row.skip<0||row.skip%8!=0{t.Fatal("invalid fixture skip")}
 cmp,first:=0,min
 for j:=0;j<min;j++{
  if row.a[j]==row.b[j]{continue};first=j
  if row.a[j]<row.b[j]{cmp=-1}else{cmp=1};break
 }
 if cmp==0{if len(row.a)<len(row.b){cmp=-1}else if len(row.a)>len(row.b){cmp=1}}
 if row.skip>min{return cmp,0}
 if first<row.skip{t.Fatal("fixture violates promised equal prefix",row.skip,first)}
 return cmp,first/8*8
}

func typedIRTreeDBCompareWordBacking(row []byte,seed int)([]byte,int,int,int){
 if row==nil{return nil,0,0,0}
 lo,tail:=1+seed%3,2+seed%5
 backing:=make([]byte,lo+len(row)+tail)
 for j:=range backing{backing[j]=byte(0xa5^byte(j+seed))}
 copy(backing[lo:],row)
 hi:=lo+len(row)
 limit:=len(backing)
 if seed%2==0{limit=hi} // Exact cap vs spare-cap view.
 return backing,lo,hi,limit
}

func typedIRTreeDBCompareWordLiteral(a []byte)string{
 if a==nil{return "nil"}
 var b strings.Builder
 b.WriteString("[]byte{")
 for _,v:=range a{fmt.Fprintf(&b,"%d,",v)}
 b.WriteByte('}')
 return b.String()
}

func TestTypedIROriginalTreeDBCompareLeafKeyFromWord(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 if len(typedIRTreeDBCompareLeafKeyOriginal)!=2194||fmt.Sprintf("%x",sha256.Sum256([]byte(typedIRTreeDBCompareLeafKeyOriginal)))!="271ce7c790ee701bbd0aa2eb23c342b92e77210b675d2e81ae27add246717fce"||
    len(typedIRTreeDBCompareLeafKeyFromWordOriginal)!=897||fmt.Sprintf("%x",sha256.Sum256([]byte(typedIRTreeDBCompareLeafKeyFromWordOriginal)))!="bf6373be2183eb224f3c64a4620645128ee47e8e1b1a723b9fb73301fa037db0"{t.Fatal("different exact original declarations")}
 rows:=typedIRTreeDBCompareWordCases()
 if len(rows)!=137{t.Fatal("different exact FromWord case count",len(rows))}
 var source,expected strings.Builder
 source.WriteString("package main\nimport (\"bytes\";\"encoding/binary\")\n")
 source.WriteString(typedIRTreeDBCompareLeafKeyOriginal)
 source.WriteString(typedIRTreeDBCompareLeafKeyFromWordOriginal)
 source.WriteString(`func observe(a,b,ab,bb,ac,bc []byte,skip int){
  cmp,matched:=compareLeafKeyFromWord(a,b,skip)
  println(cmp,matched,len(a),cap(a),len(b),cap(b),a==nil,b==nil,bytes.Equal(ab,ac),bytes.Equal(bb,bc))
 }
`)
 // Keep every original observation and the native oracle, but don't put
 // 137 expanded compound-literal fixtures in a single generated Rust
 // function: pinned rustc 1.93.1 overflowed its own stack on that caller.
 // Four rows per ordinary helper bounds the individual emitted frames.
 const perHelper=4
 for i,row:=range rows{
  if i%perHelper==0{fmt.Fprintf(&source,"func observeGroup%d(){\n",i/perHelper)}
  cmp,matched:=typedIRTreeDBCompareWordOracle(t,row)
  a,alo,ahi,alim:=typedIRTreeDBCompareWordBacking(row.a,i)
  b,blo,bhi,blim:=typedIRTreeDBCompareWordBacking(row.b,i+1)
  av,bv:=fmt.Sprintf("ab[%d:%d:%d]",alo,ahi,alim),fmt.Sprintf("bb[%d:%d:%d]",blo,bhi,blim)
  if a==nil{av="ab"};if b==nil{bv="bb"}
  astr,bstr:=typedIRTreeDBCompareWordLiteral(a),typedIRTreeDBCompareWordLiteral(b)
  fmt.Fprintf(&source,"{ var ab []byte=%s; var bb []byte=%s; observe(%s,%s,ab,bb,%s,%s,%d) }\n",astr,bstr,av,bv,astr,bstr,row.skip)
  fmt.Fprintf(&expected,"%d %d %d %d %d %d %t %t true true\n",cmp,matched,len(row.a),alim-alo,len(row.b),blim-blo,row.a==nil,row.b==nil)
  if i%perHelper==perHelper-1||i==len(rows)-1{source.WriteString("}\n")}
 }
 source.WriteString("func main(){\n")
 for i:=0;i<len(rows);i+=perHelper{fmt.Fprintf(&source,"observeGroup%d()\n",i/perHelper)}
 source.WriteString("}\n")
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/treedb-original-compareword",func(*testing.T)string{return source.String()},"",expected.String())
}
