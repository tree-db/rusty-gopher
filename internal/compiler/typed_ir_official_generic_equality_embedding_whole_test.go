package compiler

import(
 "bytes"
 "testing"
)

// These dependency-free and ordinary stock-fmt whole commands were
// admitted unmodified by the checked source pipeline. The independent
// neutrals exercise nominal dynamic identity and a two-level promoted
// mutable receiver, rather than reconstructing the original examples.
const typedIRGenericNominalEqualityNeutral= `package main
type tagged interface{ mark() }
type taggedComparable interface{ comparable; tagged }
type Code int
type OtherCode int
func(Code)mark(){}
func(OtherCode)mark(){}
type Record[T comparable] struct{ Value T; Key string }
type Distinct Record[string]
func same[T comparable](a,b T)bool{return a==b}
func boxed[T comparable](a T,b any)bool{return a==b}
func taggedBoxed[T taggedComparable](a T,b tagged)bool{return a==b}
func main(){
 a:=Record[string]{"oak","1"}
 b:=Record[string]{"oak","2"}
 results:=[]bool{
  same(a,a),same(a,b),boxed(a,a),boxed(a,b),
  boxed(a,Distinct(a)),boxed(a,nil),
  taggedBoxed(Code(7),Code(7)),taggedBoxed(Code(7),OtherCode(7)),
  boxed([2]int{3,4},[2]int{3,4}),boxed([2]int{3,4},[2]int{4,3}),
 }
 for _,v:=range results{println(v)}
}
`

const typedIRGenericNestedEmbeddedIdentityNeutral= `package main
type Slot[T any] struct{ item T }
func(s *Slot[T])Read()T{return s.item}
func(s *Slot[T])Write(v T){s.item=v}
type Layer[T any] struct{ Slot[T] }
type Record[T any] struct{ Layer[T] }
type Reader[T any] interface{ Read()T }
type Writer[T any] interface{ Write(T) }
func read[T any](r Reader[T])T{return r.Read()}
func unpack[T any](x any)(T,bool){
 r,ok:=x.(Reader[T])
 if !ok{var zero T;return zero,false}
 return r.Read(),true
}
func main(){
 numbers:=Record[int]{Layer[int]{Slot[int]{8}}}
 words:=Record[string]{Layer[string]{Slot[string]{"pine"}}}
 var r Reader[int]=&numbers
 var w Writer[int]=&numbers
 w.Write(13)
 n,ok:=unpack[int](&numbers)
 s,textOK:=unpack[string](&words)
 missing,wrongOK:=unpack[int](&words)
 println(read(r),n,ok, numbers.item)
 println(s,textOK,missing,wrongOK)
}
`

func TestTypedIRWholeGenericEqualityAndPromotedEmbeddingBothLayouts(t *testing.T){
 type fixture struct{
  name,module,alias,path,blob,source,stderr string
  length int
  stockFmt bool
  equality,panic,assertion,fields,boxes int
 }
 for _,row:=range []fixture{
  {name:"official-equal",module:"example.test/official-equal",alias:"official_equal",
   path:"typeparam/equal.go",blob:"21e210345bb0e1429c98c4a6f1069759cfcb4f31",length:1318,
   equality:4,panic:1,boxes:12},
  {name:"neutral-equal",module:"example.test/generic-nominal-equality",alias:"generic_nominal_equality",
   source:typedIRGenericNominalEqualityNeutral,length:774,stderr:"true\nfalse\ntrue\nfalse\nfalse\nfalse\ntrue\nfalse\ntrue\nfalse\n",
   equality:3,boxes:10},
  {name:"official-genembed",module:"example.test/official-genembed",alias:"official_genembed",
   path:"typeparam/genembed.go",blob:"6a11be1cb6912ae402c6a4211b5e893a6dd104bb",length:901,stockFmt:true,
   panic:2,assertion:1,fields:4,boxes:6},
  {name:"neutral-genembed",module:"example.test/generic-nested-embedded-identity",alias:"generic_nested_embedded_identity",
   source:typedIRGenericNestedEmbeddedIdentityNeutral,length:809,stderr:"13 13 true 13\npine true 0 false\n",
   assertion:2,fields:22,boxes:5},
 }{
  t.Run(row.name,func(t *testing.T){
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalStockFmt:row.stockFmt,
    sourceLoader:func(t *testing.T)map[string]string{
     t.Helper()
     source:=row.source
     if row.path!=""{source=string(typedIRReadablePinnedOfficialSource(t,row.path,row.blob))}
     if len(source)!=row.length{t.Fatal("different actual pinned source length",row.name,len(source))}
     return map[string]string{"go.mod":"module "+row.module+"\n\ngo 1.23\n","main.go":source}
    },
    aliases:map[string]string{row.module:row.alias},packages:map[string]string{"main.go":row.module},
    expectedStderr:row.stderr,expectedExit:0,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     t.Helper()
     for _,dir:=range []string{plain,readable}{
      raw:=readFile(dir,"src/go/main.rs")
      for _,marker:=range []struct{text string;count int}{
       {".go_equal(",row.equality},{"let mut go_panic_message",row.panic},
       {".assert_interface(",row.assertion},{".field(",row.fields},{"go_interface::BoxBuilder",row.boxes},
      }{
       if got:=bytes.Count(raw,[]byte(marker.text));got!=marker.count{
        t.Fatal("different actual emitted generic identity receipt",row.name,dir,marker.text,got,marker.count)
       }
      }
     }
    },
   })
  })
 }
}
