package compiler
import (
    "bytes"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Source-only focused ordinary qualification; no native or Rust child
// is launched. The independent normal command and retained profiles are
// deliberately separate tests of actual capacity and alias semantics.
func TestTypedIRDefaultPointerFieldAggregateAppendSource(t *testing.T){
    typedIRMathPureTestProfile(t)
    for _,row:=range []struct{name,entry,body,call string;scan,accept bool}{
        {"pointer-receiver","type Rec struct{key int;ptr *int}","func(b *Box) Add(e Rec){b.items=append(b.items,e)}","b.Add(e)",true,true},
        {"pointer-parameter","type Rec struct{key int;ptr *int}","func Add(b *Box,e Rec){b.items=append(b.items,e)}","Add(&b,e)",true,true},
        {"unscanned-receiver","type Rec struct{key int;val int}","func(b *Box) Add(e Rec){b.items=append(b.items,e)}","b.Add(e)",false,true},
        {"local-value","type Rec struct{key int;ptr *int}","func Add(e Rec) Box{b:=Box{};b.items=append(b.items,e);return b}","b=Add(e)",true,false},
        {"different-pointer","type Rec struct{key int;ptr *int}","func Add(b,c *Box,e Rec){b.items=append(c.items,e)}","c:=Box{};Add(&b,&c,e)",true,false},
        {"effectful-argument","type Rec struct{key int;ptr *int}","func pass(e Rec)Rec{return e};func Add(b *Box,e Rec){b.items=append(b.items,pass(e))}","Add(&b,e)",true,false},
        {"spread","type Rec struct{key int;ptr *int}","func Add(b *Box,e Rec){s:=Records{e};b.items=append(b.items,s...)}","Add(&b,e)",true,false},
    }{
        t.Run(row.name,func(t *testing.T){for _,readable:=range []bool{false,true}{
            layout:="default";if readable{layout="readable"}
            t.Run(layout,func(t *testing.T){
                value:="Rec{key:7,ptr:&value}";prelude:="value:=11;"
                if !row.scan{value="Rec{key:7,val:11}";prelude=""}
                fixture:=fmt.Sprintf(`package main
%s
type Records []Rec
type Box struct{spare int;items Records;other Records}
%s
func main(){%sb:=Box{};e:=%s;%s;println(len(b.items),cap(b.items),b.items[0].key)}
`,row.entry,row.body,prelude,value,row.call)
                dir:=t.TempDir()
                for name,body:=range map[string]string{"go.mod":"module example.org/fieldappendsource\n\ngo 1.26.3\n","main.go":fixture}{
                    if err:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);err!=nil{t.Fatal(err)}
                }
                p,err:=loadTypedIR(dir,".","omit")
                if err!=nil||p==nil{t.Fatal("actual ordinary load",err)}
                if p.Compiler.heapClasses!=""{t.Fatal("unexpected explicit heap profile")}
                p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
                q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
                if err!=nil||q==nil||q.familyBindings==nil{t.Fatal("actual ordinary preparation",err)}
                if err=verifyTypedIR(p);err!=nil{t.Fatal("ordinary IR",err)}
                count,copied:=0,0
                for _,f:=range p.Functions{
                    for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{
                        if op.Op!=IRAppend{continue}
                        count++
                        e:=irRustEmitter{p:p,fn:f,block:block.ID,instructionIndex:at,interfaces:q,defaultGlobalAppend:&typedIRDefaultGlobalAppendTransaction{program:p}}
                        if got:=e.defaultPointerFieldAppendSite(op);got!=row.accept{t.Fatal("different actual field append proof",got,row.accept)}
                        classes:=e.defaultPointerFieldAppendClasses(op)
                        if (classes!="")!=row.accept{t.Fatal("different actual pointer field SDK/capacity proof",classes!="",row.accept)}
                        if !row.accept{continue}
                        // A copied Store cannot borrow the differently sampled RHS place.
                        original:=f.Blocks[block.ID].Instrs[at+1]
                        wrong:=original;wrong.Places=append([]IRPlaceID(nil),f.Blocks[block.ID].Instrs[at-2].Places...)
                        f.Blocks[block.ID].Instrs[at+1]=wrong
                        ok:=e.defaultPointerFieldAppendSite(op)
                        f.Blocks[block.ID].Instrs[at+1]=original
                        if ok||!e.defaultPointerFieldAppendSite(op){t.Fatal("different copied/restored destination place")}
                        copied++
                        // A copied physical dereference cannot borrow the LHS pointer for the RHS sample.
                        header:=f.Blocks[block.ID].Instrs[at-2]
                        field:=f.Places[header.Places[0]]
                        actual:=f.Places[field.Parent];wrongBase:=actual
                        wrongBase.Base=f.Blocks[block.ID].Instrs[at-4].Results[0]
                        f.Places[field.Parent]=wrongBase
                        ok=e.defaultPointerFieldAppendSite(op)
                        f.Places[field.Parent]=actual
                        if ok||!e.defaultPointerFieldAppendSite(op){t.Fatal("different copied/restored physical pointer sample")}
                        copied++
                    }}
                }
                if count!=1{t.Fatal("different append physical census",count)}
                err=emitTypedIR(p,q)
                if !row.accept{
                    if err==nil||!strings.Contains(err.Error(),"append needs the authenticated Go target heap-growth profile")||len(p.Compiler.files)!=0{t.Fatal("different strict ordinary refusal",err)}
                    t.Logf("EXACT_POINTER_FIELD_AGGREGATE_REFUSAL case=%s layout=%s",row.name,layout)
                    return
                }
                if err!=nil||p.Compiler.heapClasses!=""||len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("actual ordinary source emission",err)}
                emitted:=0;needle:=[]byte(fmt.Sprintf("qualified_heap_capacity(old, new_len, 16, %t,",row.scan))
                for name,raw:=range p.Compiler.files{if strings.HasPrefix(name,"src/go/")&&strings.HasSuffix(name,".rs"){emitted+=bytes.Count(raw,needle)}}
                if emitted!=1||copied!=2{t.Fatal("different actual typed width/scan emission or restored controls",emitted,copied)}
                t.Logf("EXACT_POINTER_FIELD_AGGREGATE_SOURCE case=%s layout=%s width=16 scan=%t emitted=%d copied=%d",row.name,layout,row.scan,emitted,copied)
            })
        }})
    }
}

// Native capacity, spare-alias and prior-backing behavior of ordinary
// same-pointer field aggregate append is measured by the full production
// parity harness, not by a special append profile. Both naming layouts
// compile and link against the same genuine Go reference program.
func TestTypedIRDefaultPointerFieldAggregateAppendProductionParity(t *testing.T){
 const source=`package main
type Rec struct{ key int; link *int }
type Records []Rec
type Box struct{ spare int; items Records }
func (b *Box) Add(e Rec){ b.items=append(b.items,e) }
func Add(b *Box,e Rec){ b.items=append(b.items,e) }

type Pair struct{ key int; value int }
type Pairs []Pair
type PlainBox struct{ spare int; items Pairs }
func (b *PlainBox) Add(e Pair){ b.items=append(b.items,e) }

func main(){
 x:=11
 b:=Box{}
 for i:=0;i<74;i++{
  e:=Rec{key:i,link:&x}
  if i%2==0 { b.Add(e) } else { Add(&b,e) }
  println("scan",len(b.items),cap(b.items),b.items[i].key,*b.items[i].link)
 }
 // A descriptor alias remains attached to the old backing array after
 // actual growth; mutation through a retained pointer still aliases.
 for len(b.items)==cap(b.items){ e:=Rec{key:800,link:&x}; b.Add(e) }
 spare:=b.items
 e:=Rec{key:801,link:&x}
 b.Add(e)
 spare[0].key=71
 println("scan-spare",len(b.items),cap(b.items),len(spare),cap(spare),spare[0].key,b.items[0].key)
 old:=b.items
 saved:=cap(b.items)
 for len(b.items)<=saved{
  e:=Rec{key:900,link:&x}
  b.Add(e)
 }
 old[0].key=81
 x=99
 println("scan-growth",len(b.items),cap(b.items),len(old),cap(old),old[0].key,b.items[0].key,*old[0].link,*b.items[0].link)

 p:=PlainBox{}
 for i:=0;i<74;i++{
  e:=Pair{key:i,value:i+100}
  p.Add(e)
  println("plain",len(p.items),cap(p.items),p.items[i].key,p.items[i].value)
 }
 for len(p.items)==cap(p.items){ e:=Pair{key:800,value:800}; p.Add(e) }
 sparePlain:=p.items
 extra:=Pair{key:802,value:803}
 p.Add(extra)
 sparePlain[0].key=72
 println("plain-spare",len(p.items),cap(p.items),len(sparePlain),cap(sparePlain),sparePlain[0].key,p.items[0].key)
 prior:=p.items
 bound:=cap(p.items)
 for len(p.items)<=bound{
  e:=Pair{key:901,value:902}
  p.Add(e)
 }
 prior[0].key=82
 println("plain-growth",len(p.items),cap(p.items),len(prior),cap(prior),prior[0].key,p.items[0].key,p.items[0].value)
}
`
 const native=`scan 1 1 0 11
scan 2 2 1 11
scan 3 4 2 11
scan 4 4 3 11
scan 5 8 4 11
scan 6 8 5 11
scan 7 8 6 11
scan 8 8 7 11
scan 9 16 8 11
scan 10 16 9 11
scan 11 16 10 11
scan 12 16 11 11
scan 13 16 12 11
scan 14 16 13 11
scan 15 16 14 11
scan 16 16 15 11
scan 17 32 16 11
scan 18 32 17 11
scan 19 32 18 11
scan 20 32 19 11
scan 21 32 20 11
scan 22 32 21 11
scan 23 32 22 11
scan 24 32 23 11
scan 25 32 24 11
scan 26 32 25 11
scan 27 32 26 11
scan 28 32 27 11
scan 29 32 28 11
scan 30 32 29 11
scan 31 32 30 11
scan 32 32 31 11
scan 33 71 32 11
scan 34 71 33 11
scan 35 71 34 11
scan 36 71 35 11
scan 37 71 36 11
scan 38 71 37 11
scan 39 71 38 11
scan 40 71 39 11
scan 41 71 40 11
scan 42 71 41 11
scan 43 71 42 11
scan 44 71 43 11
scan 45 71 44 11
scan 46 71 45 11
scan 47 71 46 11
scan 48 71 47 11
scan 49 71 48 11
scan 50 71 49 11
scan 51 71 50 11
scan 52 71 51 11
scan 53 71 52 11
scan 54 71 53 11
scan 55 71 54 11
scan 56 71 55 11
scan 57 71 56 11
scan 58 71 57 11
scan 59 71 58 11
scan 60 71 59 11
scan 61 71 60 11
scan 62 71 61 11
scan 63 71 62 11
scan 64 71 63 11
scan 65 71 64 11
scan 66 71 65 11
scan 67 71 66 11
scan 68 71 67 11
scan 69 71 68 11
scan 70 71 69 11
scan 71 71 70 11
scan 72 143 71 11
scan 73 143 72 11
scan 74 143 73 11
scan-spare 75 143 74 143 71 71
scan-growth 144 303 75 143 81 71 99 99
plain 1 1 0 100
plain 2 2 1 101
plain 3 4 2 102
plain 4 4 3 103
plain 5 8 4 104
plain 6 8 5 105
plain 7 8 6 106
plain 8 8 7 107
plain 9 16 8 108
plain 10 16 9 109
plain 11 16 10 110
plain 12 16 11 111
plain 13 16 12 112
plain 14 16 13 113
plain 15 16 14 114
plain 16 16 15 115
plain 17 32 16 116
plain 18 32 17 117
plain 19 32 18 118
plain 20 32 19 119
plain 21 32 20 120
plain 22 32 21 121
plain 23 32 22 122
plain 24 32 23 123
plain 25 32 24 124
plain 26 32 25 125
plain 27 32 26 126
plain 28 32 27 127
plain 29 32 28 128
plain 30 32 29 129
plain 31 32 30 130
plain 32 32 31 131
plain 33 64 32 132
plain 34 64 33 133
plain 35 64 34 134
plain 36 64 35 135
plain 37 64 36 136
plain 38 64 37 137
plain 39 64 38 138
plain 40 64 39 139
plain 41 64 40 140
plain 42 64 41 141
plain 43 64 42 142
plain 44 64 43 143
plain 45 64 44 144
plain 46 64 45 145
plain 47 64 46 146
plain 48 64 47 147
plain 49 64 48 148
plain 50 64 49 149
plain 51 64 50 150
plain 52 64 51 151
plain 53 64 52 152
plain 54 64 53 153
plain 55 64 54 154
plain 56 64 55 155
plain 57 64 56 156
plain 58 64 57 157
plain 59 64 58 158
plain 60 64 59 159
plain 61 64 60 160
plain 62 64 61 161
plain 63 64 62 162
plain 64 64 63 163
plain 65 128 64 164
plain 66 128 65 165
plain 67 128 66 166
plain 68 128 67 167
plain 69 128 68 168
plain 70 128 69 169
plain 71 128 70 170
plain 72 128 71 171
plain 73 128 72 172
plain 74 128 73 173
plain-spare 75 128 74 128 72 72
plain-growth 129 256 75 128 82 72 100
`
 for _,readable:=range []bool{false,true}{
  name:="default";if readable{name="readable"}
  t.Run(name,func(t *testing.T){
   stderr:=native
   typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"example.org/fieldappendgrowth",source,nil,152,"",&stderr,true,nil,"",readable)
  })
 }
}
