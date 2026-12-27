package compiler

import "testing"

// Fresh maintained direct scalar Sort parity. Mutation rows expose
// the entire original backing slice (including both outside-view
// sentinels) and all four positions through a pre-existing alias of
// the sorted view. No detached Vec-only result satisfies the oracle.
const typedIRDirectScalarSortParityProgram=`package main
import "slices"
type ID int64
type IDs []ID
type Label string
type Labels []Label
type Token uintptr
type Tokens []Token
type Ordered interface{~uint64|~int64|~string|~uintptr}
func genericSort[S ~[]T,T Ordered](x S){slices.Sort(x)}
// Injective for these short raw strings: length prefix and each
// byte+1 in base257, including NUL and invalid UTF-8. No expected
// encoded values are passed to either implementation.
func code(s string)uint64{
    value:=uint64(len(s))
    for i:=0;i<len(s);i++{value=value*257+uint64(s[i])+1}
    return value
}
func main(){
    var absent []uint64
    slices.Sort(absent)
    println(1,len(absent),cap(absent),absent==nil)
    empty:=[]uint64{}
    genericSort(empty)
    println(2,len(empty),cap(empty),empty==nil)

    a:=[]uint64{90,8,2,8,4,70}
    av:=a[1:5]
    aa:=av
    slices.Sort(av)
    println(3,len(av),cap(av),av==nil,a[0],a[1],a[2],a[3],a[4],a[5],aa[0],aa[1],aa[2],aa[3])

    b:=[]uint64{91,18446744073709551615,2,9223372036854775808,9223372036854775808,71}
    bv:=b[1:5]
    ba:=bv
    genericSort(ba)
    println(4,len(bv),cap(bv),bv==nil,b[0],b[1],b[2],b[3],b[4],b[5],bv[0],bv[1],bv[2],bv[3])

    c:=IDs{50,9223372036854775807,-2,-9223372036854775808,-2,60}
    cv:=c[1:5]
    ca:=cv
    slices.Sort[IDs,ID](cv)
    println(5,len(cv),cap(cv),cv==nil,c[0],c[1],c[2],c[3],c[4],c[5],ca[0],ca[1],ca[2],ca[3])

    d:=IDs{-50,4,-9,0,4,-60}
    dv:=d[1:5]
    da:=dv
    genericSort(da)
    println(6,len(dv),cap(dv),dv==nil,d[0],d[1],d[2],d[3],d[4],d[5],dv[0],dv[1],dv[2],dv[3])

    e:=[]string{"L","\xff\x00","a","","\xfe\x00","R"}
    ev:=e[1:5]
    ea:=ev
    slices.Sort(ev)
    println(7,len(ev),cap(ev),ev==nil,code(e[0]),code(e[1]),code(e[2]),code(e[3]),code(e[4]),code(e[5]),code(ea[0]),code(ea[1]),code(ea[2]),code(ea[3]))

    f:=Labels{"L","\xff\x00","a","a","\xff","R"}
    fv:=f[1:5]
    fa:=fv
    genericSort(fa)
    println(8,len(fv),cap(fv),fv==nil,code(string(f[0])),code(string(f[1])),code(string(f[2])),code(string(f[3])),code(string(f[4])),code(string(f[5])),code(string(fv[0])),code(string(fv[1])),code(string(fv[2])),code(string(fv[3])))

    g:=[]uintptr{11,0xffffffffffffffff,0x8000000000000000,0,0x8000000000000000,12}
    gv:=g[1:5]
    ga:=gv
    slices.Sort(gv)
    println(9,len(gv),cap(gv),gv==nil,g[0],g[1],g[2],g[3],g[4],g[5],ga[0],ga[1],ga[2],ga[3])

    h:=Tokens{21,0xfffffffffffffffe,0x8000000000000002,0x7fffffffffffffff,1,22}
    hv:=h[1:5]
    ha:=hv
    genericSort(ha)
    println(10,len(hv),cap(hv),hv==nil,h[0],h[1],h[2],h[3],h[4],h[5],hv[0],hv[1],hv[2],hv[3])

    var absentLabels Labels
    slices.Sort(absentLabels)
    println(11,len(absentLabels),cap(absentLabels),absentLabels==nil)
    emptyLabels:=Labels{}
    genericSort(emptyLabels)
    println(12,len(emptyLabels),cap(emptyLabels),emptyLabels==nil)
}
`

func TestTypedIRDirectScalarSortProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-scalar-sort-native",typedIRDirectScalarSortParityProgram,12)
}
