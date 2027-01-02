package compiler

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
)

const typedIRSlicesConcatOriginal = `package main

import "slices"

type words []string

func join(a, b []int) {
    r := slices.Concat(a, b)
    println(len(r), r == nil)
    for _, v := range r { println(v) }
    if len(a) > 0 {
        r[0] = 99
        println(r[0], a[0])
    }
}

func named(a, b words) {
    r := slices.Concat(a, b)
    println(len(r), r == nil, r[0], r[1])
    r[1] = "new"
    println(r[1], b[0])
}

func main() {
    join([]int{3, 4}, []int{7, 9})
    join(nil, []int{})
    named(words{"alpha"}, words{"beta"})
}
`
const typedIRSlicesConcatWitness = `package main
import "slices"
type series []int16
func merge(x,y series){
 out:=slices.Concat(x,x,y)
 println(out==nil,len(out))
 for j,v:=range out{println(j,v)}
 if len(x)>0{out[0]=int16(-12);println(out[0],out[len(x)],x[0])}
}
func main(){
 merge(series{4,8},series{9})
 merge(nil,series{})
}`

// Ordinary source emission only. The frozen original native output is
// separate evidence; this focus also checks valid adjacent refusal shapes.
func TestTypedIRStockDirectScalarConcatSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,true)
 cases:=[]struct{name,source,want string}{
 {"original",typedIRSlicesConcatOriginal,""},
 {"renamed",typedIRSlicesConcatWitness,""},
 {"capacity",`package main
import "slices"
func merge(a,b []int){r:=slices.Concat(a,b);println(cap(r))}
func main(){merge([]int{3},[]int{4})}`,"stock Concat"},
 {"escape",`package main
import "slices"
func merge(a,b []int)[]int{r:=slices.Concat(a,b);return r}
func main(){println(len(merge([]int{3},[]int{4})))}`,"stock Concat"},
 {"retained",`package main
import "slices"
func main(){a,b:=[]int{3},[]int{4};fn:=slices.Concat[[]int,int];r:=fn(a,b);println(len(r))}`,"stock Concat"},
 {"explicit-spread",`package main
import "slices"
func merge(a,b []int){parts:=[][]int{a,b};r:=slices.Concat(parts...);println(len(r))}
func main(){merge([]int{3},[]int{4})}`,"stock Concat"},
 {"mixed",`package main
import "slices"
func merge(a,b []int){slices.Sort(a);r:=slices.Concat(a,b);println(len(r))}
func main(){merge([]int{3},[]int{4})}`,"stock Concat"},
 }
 for _,layout:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
  for _,c:=range cases{t.Run(layout.name+"-"+c.name,func(t *testing.T){
   dir:=t.TempDir()
   module:=`module example.test/ordinary-slices-concat

go 1.26.3
`
   for name,raw:=range map[string]string{"go.mod":module,"concatprobe.go":c.source}{
    if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}
   }
   p,err:=loadTypedIR(dir,".","omit")
   if err!=nil||p==nil||p.StockProfile==nil{t.Fatal("actual checked ordinary source",err)}
   p.Compiler.typedIRReadableLocals=layout.readable;p.Compiler.typedIRReadableModules=layout.readable
   q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if c.want!=""{
    if err==nil&&q!=nil{err=emitTypedIR(p,q)}
    if err==nil||!strings.Contains(err.Error(),c.want)&&!strings.Contains(err.Error(),"stock SortFunc lacks its actual direct callable site"){t.Fatal("different actual Concat conservative refusal",err)}
    if len(p.Compiler.files)!=0{t.Fatal("source-only refusal emitted files")}
    t.Logf("ACTUAL_CONCAT_CONSERVATIVE_REFUSAL layout=%s case=%s detail=%v",layout.name,c.name,err)
    return
   }
   if err!=nil||q==nil||stock==nil||stock.sorts==nil||stock.sorts.inventory==nil||stock.sorts.cmpInventory!=nil||stock.iterStartup==nil||!stock.iterStartup.dueFor(1){t.Fatal("actual selected Concat and iter startup receipt",err)}
   if err:=stock.sorts.recheck(stock);err!=nil{t.Fatal("final actual Concat receipt",err)}
   want:=2;if c.name=="renamed"{want=1}
   if len(stock.sorts.calls)!=want{t.Fatal("different actual concrete Concat instances",len(stock.sorts.calls),want)}
   for _,call:=range stock.sorts.calls{if !call.scalarConcat||call.origin==nil||call.origin.Name()!="Concat"{t.Fatal("different actual concrete owner")}}
   if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary Concat emitted source",err)}
   hits:=0;for path,raw:=range p.Compiler.files{
    if strings.HasSuffix(path,"go_slices_sort.rs"){t.Fatal("unexpected unrelated provider module")}
    if !strings.HasSuffix(path,".rs"){continue}
    body:=string(raw)
    if strings.Contains(body,"_g_concat_pack"){
     for _,marker:=range []string{"_g_concat_size == 0","crate::go_memory::Slice::default()","_g_concat_values.push(_g_concat_part.get(_g_concat_i))","crate::go_memory::Slice::literal(_g_concat_values)"}{if !strings.Contains(body,marker){t.Fatal("missing actual fresh Concat source marker",marker)}}
     hits+=strings.Count(body,"let _g_concat_pack =")
    }
   }
   if hits!=want{t.Fatal("different actual fresh Concat source site count",hits,want)}
   t.Logf("ACTUAL_CONCAT_SOURCE layout=%s case=%s direct=%d selectedIter=true freshOrNil=true",layout.name,c.name,hits)
  })}
 }
}
