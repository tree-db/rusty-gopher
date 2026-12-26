package compiler

import(
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRInterfacePointerCopyAndSyntheticOrigins(t *testing.T){
 rows:=[]struct{name,source string;refuse bool}{
  {"checked-map-pointer-copy-and-missing-key",`package main
func main(){p:=new(int);m:=map[int]*int{1:p};x:=m[1];y,ok:=m[1];z,missing:=m[2];if !ok||missing{panic("lookup flags")};var a any=p;var b any=x;var c any=y;var d any=z;println("map-copy",a,b,c,d)}
`,false},
  {"checked-map-pointer-copy-with-named-ok",`package main
type Flag bool
func main(){p:=new(int);m:=map[int]*int{1:p};var y,z *int;var present,missing Flag;y,present=m[1];z,missing=m[2];if !present||missing{panic("lookup flags")};var a any=p;var b any=y;var c any=z;println("named-map-copy",a,b,c)}
`,false},
  {"checked-range-pointer-values-and-keys",`package main
func main(){p:=new(int);q:=new(int);s:=[]*int{p};for _,v:=range s{var a any=v;var b any=p;println("slice-range",a,b)};m:=map[*int]*int{p:q};for k,v:=range m{var a any=k;var b any=p;var c any=v;var d any=q;println("map-range",a,b,c,d)}}
`,false},
  {"promoted-existing-pointer-receiver-copy",`package main
type Inner struct{ N int }
func(p *Inner) Show(){var a any=p;var b any=p;println("promoted-pointer",a,b)}
type Outer struct{ *Inner }
type Marker interface{ Show() }
func main(){i:=new(Inner);var m Marker=Outer{i};m.Show();f:=Outer.Show;f(Outer{i})}
`,false},
  {"implicit-interface-promoted-value-receiver-held",`package main
type Inner struct{ N int }
func(p *Inner) Show(){var a any=p;println("projected-receiver",a,a)}
type Outer struct{ Inner }
type Marker interface{ Show() }
func main(){var m Marker=&Outer{};m.Show()}
`,true},
  {"implicit-method-expression-promoted-value-receiver-held",`package main
type Inner struct{ N int }
func(p *Inner) Show(){var a any=p;println("projected-receiver",a,a)}
type Outer struct{ Inner }
func main(){f:=(*Outer).Show;f(&Outer{})}
`,true},
  {"implicit-constraint-promoted-value-receiver-held",`package main
type Inner struct{ N int }
func(p *Inner) Show(){var a any=p;println("projected-receiver",a,a)}
type Outer struct{ Inner }
type Marker interface{ Show() }
func use[T Marker](x T){f:=x.Show;f()}
func main(){use(&Outer{})}
`,true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  var q *typedIRInterfacePlanner
  complete:=false
  // Match the actual loader's monotone local/dynamic body inventory
  // fixed point; a newly selected promoted method may itself box a
  // pointer, so checking a stale initial inventory is not evidence.
  for pass:=0;pass<32;pass++{
   if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
   inv,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
   local,err:=inv.localRoots();if err!=nil{t.Fatal(err)}
   before,closures:=len(b.Graph.Instances()),len(b.Graph.Closures())
   if err=b.Graph.AddRoots(local);err!=nil{t.Fatal(err)}
   if len(b.Graph.Instances())!=before||len(b.Graph.Closures())!=closures{
    if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)};continue
   }
   q,err=inv.finish();if err!=nil{t.Fatal(err)}
   if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
   roots,err:=q.dynamicMethodRoots();if err!=nil{t.Fatal(err)}
   before,closures=len(b.Graph.Instances()),len(b.Graph.Closures())
   if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   if len(b.Graph.Instances())==before&&len(b.Graph.Closures())==closures{
    if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
    complete=true;break
   }
  }
  if !complete||q==nil{t.Fatal("actual interface demand graph did not converge")}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  if !typedIRInterfaceHeaderPrintScope(p,q){t.Fatal("different checked ordinary diagnostic scope")}
  pointerTags,syntheticRefusals,copyRows,namedOKRows:=0,0,0,0
  for _,d:=range q.dynamic{if d==nil||!q.boxed[d.ID]{continue}
   if _,ok:=typedIRDiagnosticPointerType(d.Go);!ok{continue}
   pointerTags++
   syntheticSafe:=typedIRDiagnosticSyntheticPointerOrigins(p,q,map[IRTypeID]bool{d.ID:true})
   fullSafe:=typedIRInterfaceDiagnosticPointerScope(p,q,d.Go)
   if !syntheticSafe{syntheticRefusals++;if fullSafe{t.Fatal("related synthetic projected pointer admitted")}}
   if !row.refuse&&!fullSafe{t.Fatal("different checked pointer copy origin scope",d.Go,row.name)}
  }
  for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
   for _,v:=range i.Results{
    if v==0||int(v)>=len(f.Values){continue}
    tGo:=p.Types[f.Values[v].Type].Go;if _,ok:=typedIRDiagnosticPointerType(tGo);!ok{continue}
    switch i.Op{
    case IRMapLookup:
     if !typedIRDiagnosticMapPointerCopy(p,f,i,v,tGo){t.Fatal("actual checked map pointer copy not proved")};copyRows++
     if len(i.Results)==2{flag,e:=irInterfaceValueType(p,f,i.Results[1]);if e!=nil{t.Fatal(e)};if named,yes:=types.Unalias(flag).(*types.Named);yes&&named.Obj().Name()=="Flag"{namedOKRows++}}
    case IRRangeNext:if !typedIRDiagnosticRangePointerCopy(p,f,i,v,tGo){t.Fatal("actual checked range pointer copy not proved")};copyRows++
    }
   }
  }}}
  if row.name=="checked-map-pointer-copy-with-named-ok"&&(copyRows!=2||namedOKRows!=2){t.Fatalf("actual named comma-ok pointer result not tied to both lookups: %d/%d",copyRows,namedOKRows)}
  if pointerTags==0{t.Fatal("actual pointer diagnostic tags missing")}
  if (row.name=="checked-map-pointer-copy-and-missing-key"||row.name=="checked-range-pointer-values-and-keys")&&copyRows==0{t.Fatal("missing actual checked pointer copy rows")}
  err=emitTypedIR(p,q)
  if row.refuse{
   if syntheticRefusals==0||err==nil||!strings.Contains(err.Error(),"proved stable direct Go location"){t.Fatal("related synthetic embedded-value receiver not specifically refused",err)}
   return
  }
  if syntheticRefusals!=0||err!=nil{t.Fatal("existing embedded pointer or checked pointer copy refused",err)}
  if !strings.Contains(string(p.Compiler.files["src/go/program.rs"]),"crate::go_interface::diagnostic_header_bytes"){t.Fatal("actual interface pointer diagnostic omitted")}
 })}
}
