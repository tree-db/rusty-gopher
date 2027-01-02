package compiler

import (
 "bytes"
 "fmt"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
const typedIRWALTrimsSelected = `package main

import ("strings"; "strconv")

func parseLogSeq(name string) (int, uint64, bool, bool) {
	const (
		commitPrefix = "commit-"
		valuePrefix  = "value-"
		walPrefix    = "wal-"
		vlogPrefix   = "vlog-"
		suffix       = ".log"
	)
	if !strings.HasSuffix(name, suffix) {
		return 0, 0, false, false
	}
	base := strings.TrimSuffix(name, suffix)

	parseLaneSeq := func(rest string) (int, uint64, bool) {
		parts := strings.SplitN(rest, "-", 2)
		if len(parts) != 2 {
			return 0, 0, false
		}
		lane, err := strconv.Atoi(parts[0])
		if err != nil || lane < 0 {
			return 0, 0, false
		}
		seq, err := strconv.ParseUint(parts[1], 10, 64)
		if err != nil {
			return 0, 0, false
		}
		return lane, seq, true
	}

	if strings.HasPrefix(base, "commit-l") {
		lane, seq, ok := parseLaneSeq(strings.TrimPrefix(base, "commit-l"))
		return lane, seq, false, ok
	}
	if strings.HasPrefix(base, "value-l") {
		lane, seq, ok := parseLaneSeq(strings.TrimPrefix(base, "value-l"))
		return lane, seq, true, ok
	}
	if strings.HasPrefix(base, commitPrefix) {
		num := strings.TrimPrefix(base, commitPrefix)
		seq, err := strconv.ParseUint(num, 10, 64)
		if err != nil {
			return 0, 0, false, false
		}
		return 0, seq, false, true
	}
	if strings.HasPrefix(base, valuePrefix) {
		num := strings.TrimPrefix(base, valuePrefix)
		seq, err := strconv.ParseUint(num, 10, 64)
		if err != nil {
			return 0, 0, false, false
		}
		return 0, seq, true, true
	}
	if strings.HasPrefix(base, walPrefix) {
		num := strings.TrimPrefix(base, walPrefix)
		seq, err := strconv.ParseUint(num, 10, 64)
		if err != nil {
			return 0, 0, false, false
		}
		return 0, seq, false, true
	}
	if strings.HasPrefix(base, vlogPrefix) {
		num := strings.TrimPrefix(base, vlogPrefix)
		seq, err := strconv.ParseUint(num, 10, 64)
		if err != nil {
			return 0, 0, false, false
		}
		return 0, seq, true, true
	}
	return 0, 0, false, false
}
`
const typedIRWALTrimsDriver = `package main

func main(){
    for _, name := range []string{
        "commit-1.log", "commit-000042.log", "commit-18446744073709551615.log",
        "value-9.log", "value-000001.log", "wal-23.log", "wal-4294967296.log",
        "vlog-17.log", "vlog-9223372036854775808.log", "commit-l0-1.log",
        "commit-l3-000042.log", "value-l1-9.log", "value-l7-18446744073709551615.log",
    } {
        lane, seq, value, ok := parseLogSeq(name)
        println(name, lane, seq, value, ok)
    }
}
`
const typedIRWALTrimsModule = `module example.org/ordinary-wal-logseq-selected

go 1.26.3
`

// Reproduce the ordinary local demand fixed point before the existing
// stock discovery refuses the selected source. No new provider authority.
func typedIRObserveWALTrimsGraph(p *IRProgram)(*typedIRInterfacePlanner,*typedIRInstanceBindings,error){
 b,e:=prepareTypedIRReachableFunctions(p)
 if e!=nil||b==nil||b.Graph==nil{return nil,nil,fmt.Errorf("actual ordinary graph: %v",e)}
 for{
  if e=lowerTypedIRInstances(p,b);e!=nil{return nil,nil,e}
  inv,e:=collectTypedIRInterfaceInventory(p,b);if e!=nil{return nil,nil,e}
  roots,e:=inv.localRoots();if e!=nil{return nil,nil,e}
  beforeInstances,beforeClosures:=len(b.Graph.instances),len(b.Graph.closures)
  if b.Graph.expanded!=beforeInstances{return nil,nil,fmt.Errorf("incomplete actual local demand graph")}
  if e=b.Graph.AddRoots(roots);e!=nil{return nil,nil,e}
  localInstances,localClosures:=len(b.Graph.instances),len(b.Graph.closures)
  if localInstances<beforeInstances||localClosures<beforeClosures||b.Graph.expanded!=localInstances{return nil,nil,fmt.Errorf("different actual local demand graph")}
  if beforeInstances!=localInstances||beforeClosures!=localClosures{if e=b.AddConcreteBodies();e!=nil{return nil,nil,e};continue}
  q,e:=inv.finish();if e!=nil||q==nil{return nil,nil,fmt.Errorf("actual ordinary interface inventory: %v",e)}
  if e=verifyTypedIR(p);e!=nil{return nil,nil,e}
  return q,b,nil
 }
}


// Ordinary source-only: prove exactly the separately checked TrimPrefix and
// TrimSuffix contact, retain the established SplitN/HasPrefix/HasSuffix owner,
// then emit the exact neutral source in each ordinary layout.
func TestTypedIRStockStringsTrimAffixSource(t *testing.T){
 for _,layout:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
  t.Run(layout.name,func(t *testing.T){
   p:=typedIRStringIndexTestProgram(t,`package main
import s "strings"
func apply(value,first,last string){
 x:=s.TrimPrefix(value,first)
 y:=s.TrimSuffix(value,last)
 println(x,y,s.HasPrefix(value,first),s.HasSuffix(value,last),len(s.SplitN(value,"-",2)))
}
func main(){
 apply("β-猫","β","猫")
 apply("word","","")
 apply("word","word","word")
 apply("abc","larger","wrong")
}
`)
   p.Compiler.typedIRReadableLocals=layout.readable
   p.Compiler.typedIRReadableModules=layout.readable
   q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual ordinary direct Trim affixes",err)}
   s:=stock.stringIndex
   if !s.sealed||s.source==nil||!s.source.trimPrefix||!s.source.trimSuffix||!s.source.hasPrefix||!s.source.hasSuffix||!s.source.splitN||
      s.trimPrefix==nil||s.trimSuffix==nil||len(s.references)!=0||len(s.unrooted)!=0||len(s.sites)!=5||s.revalidate()!=nil{
      t.Fatal("different direct trim source/site roster")
   }
   trims:=0
   for _,site:=range s.sites{
    if site.origin!=s.trimPrefix&&site.origin!=s.trimSuffix{continue}
    f:=site.caller
    i:=f.Blocks[site.block].Instrs[site.index]
    if !s.owns(site.source.Type,s.origin.Pkg())||!q.ownsStandardImport(site.source.Type,s.origin.Pkg()){t.Fatal("missing existing checked affix owner")}
    code,handled,err:=s.instruction(irRustEmitter{p:p,fn:f,interfaces:q},i)
    marker:="starts_with"
    if site.origin==s.trimSuffix{marker="ends_with"}
    if err!=nil||!handled||!strings.Contains(code,marker)||!strings.Contains(code,".to_vec()")||!strings.Contains(code,"__rg_affix.len()"){t.Fatal("different raw bounded trim expression",err)}
    altered:=i;altered.Inputs=append([]IRValueID(nil),i.Inputs...)
    altered.Inputs[0],altered.Inputs[1]=altered.Inputs[1],altered.Inputs[0]
    f.Blocks[site.block].Instrs[site.index]=altered
    ordinary:=verifyTypedIR(p)
    _,bad:=s.checkedSite(f,site.block,site.index)
    f.Blocks[site.block].Instrs[site.index]=i
    if ordinary!=nil||bad==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{t.Fatal("different actual same-type operand provenance",ordinary,bad)}
    trims++
   }
   if trims!=2{t.Fatal("different complete direct trim roster",trims)}
   if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual exact ordinary neutral trim source",err)}
   t.Logf("ACTUAL_WAL_TRIM_NEUTRAL=%s trims=%d total=%d",layout.name,trims,len(s.sites))
  })
 }
}

// Exact unchanged original source with the earlier actual 21 lexical/physical
// contacts. This root authenticates the narrow existing strings owner first;
// the ordinary full stock transaction still decides everything else.
func TestTypedIRStockStringsTrimAffixOriginalWAL(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,true)
 for _,layout:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
  t.Run(layout.name,func(t *testing.T){
   dir:=t.TempDir()
   for name,raw:=range map[string]string{"go.mod":typedIRWALTrimsModule,"main.go":typedIRWALTrimsDriver,"wal_logseq_selected.go":typedIRWALTrimsSelected}{
    if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}
   }
   p,e:=loadTypedIR(dir,".","omit")
   if e!=nil||p==nil||p.Compiler==nil||p.Entry==0{t.Fatal("actual selected original",e)}
   p.Compiler.typedIRReadableLocals=layout.readable;p.Compiler.typedIRReadableModules=layout.readable
   q,b,e:=typedIRObserveWALTrimsGraph(p)
   if e!=nil||q==nil||b==nil||q.stock!=nil{t.Fatal("actual original graph",e)}
   entry:=p.Function(p.Entry);if entry==nil{t.Fatal("original entry")}
   original,driver:=0,0
   for _,f:=range p.Files{if f.Package==entry.Package{
    if bytes.Equal(f.Source,[]byte(typedIRWALTrimsSelected)){original++}
    if bytes.Equal(f.Source,[]byte(typedIRWALTrimsDriver)){driver++}
   }}
   if original!=1||driver!=1{t.Fatal("different exact selected original source",original,driver)}
   s,e:=prepareTypedIRStringIndexProvider(q,b,false)
   if e!=nil||s==nil||!s.sealed||s.source==nil||!s.source.trimPrefix||!s.source.trimSuffix||len(s.sites)!=15||
       len(s.references)!=0||len(s.unrooted)!=0||s.revalidate()!=nil{t.Fatal("actual original narrow complete strings roster",e)}
   got:=map[string]int{}
   for _,site:=range s.sites{
    if !s.owns(site.source.Type,s.origin.Pkg()){t.Fatal("different original strings checked source ownership")}
    got[site.origin.Name()]++
   }
   for k,n:=range map[string]int{"HasPrefix":6,"TrimPrefix":6,"HasSuffix":1,"TrimSuffix":1,"SplitN":1}{
    if got[k]!=n{t.Fatal("different original exact string operation roster",k,got[k],n)}
   }
   // Complete both checked stock contact rosters exactly. No ownership grant
   // for strconv is created by the narrow strings provider.
   numeric:=0
   for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
    obj:=s.symbol(op.Symbol)
    if obj==nil||obj.Pkg()==nil||obj.Pkg().Path()!="strconv"{continue}
    fn,ok:=obj.(*types.Func)
    if !ok||op.Op!=IRCall||fn.Name()!="Atoi"&&fn.Name()!="ParseUint"||len(op.Results)!=2{t.Fatal("different prior numeric tuple census")}
    numeric++
   }}}
   if numeric!=6||len(p.Compiler.files)!=0{t.Fatal("different exact original mixed physical census",numeric)}
   t.Logf("ACTUAL_WAL_TRIM_ORIGINAL=%s strings=%d numeric=%d",layout.name,len(s.sites),numeric)
   stock,e:=prepareTypedIRStockWithStringIndexDiscovery(q,b,true)
   if e!=nil{
    if stock!=nil||strings.Contains(e.Error(),"unproved mixed strings stock operation"){t.Fatal("different first original stock refusal",e)}
    t.Logf("ACTUAL_WAL_TRIM_NEXT=%s ordinary refusal=%v",layout.name,e)
   }else{
    if stock==nil||stock.stringIndex==nil{t.Fatal("missing actual complete stock transaction")}
    t.Logf("ACTUAL_WAL_TRIM_NEXT=%s ordinary stock preparation accepted (no emission claim)",layout.name)
   }
   if len(p.Compiler.files)!=0{t.Fatal("unexpected original emission")}
  })
 }
}

func TestTypedIRStockStringsTrimAffixRefusals(t *testing.T){
 for _,row:=range []struct{name,source string}{
  {"retained",`package main
import "strings"
func main(){f:=strings.TrimSuffix;println(f("abc","c"))}
`},
  {"dormant",`package main
import "strings"
func dormant(a,b string)string{return strings.TrimPrefix(a,b)}
func main(){println(strings.TrimSuffix("abc","c"))}
`},
  {"join",`package main
import "strings"
func main(){println(strings.TrimPrefix("abc","a"),strings.Join([]string{"a","b"},"-"))}
`},
  {"fields",`package main
import "strings"
func cut(r rune)bool{return r==' '}
func main(){println(strings.TrimPrefix("abc","a"),len(strings.FieldsFunc("a b",cut)))}
`},
  {"other-import",`package main
import ("strings";"math")
func main(){println(strings.TrimSuffix("abc","c"),math.Abs(1))}
`},
  {"case",`package main
import "strings"
func main(){println(strings.TrimSuffix("abc","c"),strings.ToLower("ABC"))}
`},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=typedIRStringIndexTestProgram(t,row.source)
   _,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err==nil||stock!=nil{t.Fatal("unproved adjacent trim scope accepted")}
   t.Logf("ACTUAL_WAL_TRIM_REFUSED=%s",row.name)
  })
 }
}
