package compiler

import(
    "bytes"
    "go/ast"
    "go/types"
    "strings"
    "testing"
)

const typedIRMapRangeNoGrowthDirectSource=`package main
func keys[K comparable,V any](m,other map[K]V) []K {
 r:=make([]K,0,len(m))
 for k:=range m {r=append(r,k)}
 return r
}
func values[K comparable,V any](m map[K]V) []V {
 r:=make([]V,0,len(m))
 for _,v:=range m {r=append(r,v)}
 return r
}
func main(){
 m:=map[int]int{1:20,3:40}
 other:=map[int]int{99:100}
 ks:=keys(m,other)
 var sum int
 for _,k:=range ks{sum+=k}
 println("keys",len(ks),cap(ks),sum,ks!=nil)
 vs:=values(m)
 sum=0
 for _,v:=range vs{sum+=v}
 println("values",len(vs),cap(vs),sum,vs!=nil)
 var absent map[int]int
 nilKeys:=keys(absent,other)
 emptyValues:=values(map[int]int{})
 println("nil",len(nilKeys),cap(nilKeys),nilKeys!=nil)
 println("empty",len(emptyValues),cap(emptyValues),emptyValues!=nil)
 words:=keys(map[string]int{"red":2,"blue":3},nil)
 red,blue:=false,false
 for _,w:=range words{if w=="red"{red=true};if w=="blue"{blue=true}}
 println("words",len(words),cap(words),red,blue)
}
`
const typedIRMapRangeNoGrowthProjectedSource=`package main
type Bag[K comparable,V any] struct{ Live map[K]V; Spare map[K]V }
func (b Bag[K,V]) values() []V {
 r:=make([]V,0,len(b.Live))
 for _,v:=range b.Live {r=append(r,v)}
 return r
}
func main(){
 b:=Bag[string,int]{map[string]int{"x":2,"y":5},map[string]int{"spare":99}}
 got:=b.values()
 var sum int
 for _,v:=range got{sum+=v}
 println("projected",len(got),cap(got),sum,got!=nil)
 zero:=Bag[string,int]{nil,b.Spare}
 absent:=zero.values()
 println("nil",len(absent),cap(absent),absent!=nil)
 zero.Live=map[string]int{}
 empty:=zero.values()
 println("empty",len(empty),cap(empty),empty!=nil)
}
`

func TestTypedIRCheckedMapRangeNoGrowthBothLayouts(t *testing.T){
    for _,row:=range []struct{name,module,source,stderr string;sites int}{
        {"direct","example.test/map-range-nogrowth-direct",typedIRMapRangeNoGrowthDirectSource,
            "keys 2 2 4 true\nvalues 2 2 60 true\nnil 0 0 true\nempty 0 0 true\nwords 2 2 true true\n",3},
        {"projected","example.test/map-range-nogrowth-projected",typedIRMapRangeNoGrowthProjectedSource,
            "projected 2 2 7 true\nnil 0 0 true\nempty 0 0 true\n",1},
    }{
        t.Run(row.name,func(t *testing.T){
            typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
                layout:"readable",
                source:map[string]string{"go.mod":"module "+row.module+"\n\ngo 1.23\n","main.go":row.source},
                aliases:map[string]string{row.module:"map_range_nogrowth_"+row.name},packages:map[string]string{"main.go":row.module},
                expectedStderr:row.stderr,expectedExit:0,
                verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
                    t.Helper()
                    for _,dir:=range []string{plain,readable}{
                        raw:=readFile(dir,"src/go/main.rs")
                        if bytes.Count(raw,[]byte("checked ordinary no-growth append proof reached growth"))!=row.sites||
                            bytes.Contains(raw,[]byte("qualified_heap_capacity(")){t.Fatal("different actual no-growth map-range source authority",dir)}
                    }
                },
            })
        })
    }
}

type typedIRMapRangeNoGrowthTestSite struct{
    emitter irRustEmitter
    instruction IRInstr
    proof *typedIRCheckedNoGrowthAppendProof
}
func typedIRMapRangeNoGrowthTestSites(p *IRProgram,q *typedIRInterfacePlanner)[]typedIRMapRangeNoGrowthTestSite{
    var out []typedIRMapRangeNoGrowthTestSite
    for _,f:=range p.Functions{
        if f==nil{continue}
        for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
            if op.Op!=IRAppend{continue}
            e:=irRustEmitter{p:p,fn:f,interfaces:q,block:block.ID,instructionIndex:j}
            out=append(out,typedIRMapRangeNoGrowthTestSite{e,op,e.checkedOrdinaryMapRangeNoGrowthAppend(op)})
        }}
    }
    return out
}
func typedIRMapRangeNoGrowthLog(t *testing.T,p *IRProgram,f *IRFunction){
    t.Helper()
    if f==nil{return}
    t.Logf("actual map range frame symbol=%d instance=%d entry=%d receiver=%d params=%v locals=%v results=%v captures=%v cells=%v blocks=%d",
        f.Symbol,f.Instance,f.Entry,f.Receiver,f.Params,f.Locals,f.Results,f.Captures,f.CapturedCells,len(f.Blocks))
    for j,pl:=range f.Places{t.Logf("actual map range place %d %+v",j,pl)}
    for _,block:=range f.Blocks[1:]{
        for j,op:=range block.Instrs{t.Logf("actual map range block %d row %d %+v",block.ID,j,op)}
        t.Logf("actual map range block %d term %+v",block.ID,block.Term)
    }
}
func TestTypedIRCheckedMapRangeNoGrowthActualSourceAndCopiedIR(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,row:=range []struct{name,source string;sites int}{
        {"direct",typedIRMapRangeNoGrowthDirectSource,3},
        {"projected",typedIRMapRangeNoGrowthProjectedSource,1},
    }{
        t.Run(row.name,func(t *testing.T){
            mod:=[]byte("module example.test/map-range-nogrowth-"+row.name+"\n\ngo 1.23\n")
            p,_,q,err:=typedIRNoGrowthPrepare(t,mod,[]byte(row.source))
            if err!=nil||p==nil||q==nil{t.Fatal("actual common map-range source",err)}
            sites:=typedIRMapRangeNoGrowthTestSites(p,q)
            if len(sites)!=row.sites{t.Fatal("different actual instantiated map range sites",len(sites))}
            for _,site:=range sites{
                proof:=site.proof
                if proof==nil||!proof.MapRange||proof.Added!=1||proof.RangeMapSlot==0||proof.RangeInitBlock==0||
                    proof.RangeNextBlock==0||proof.CheckedDirectCallers!=0||proof.DynamicSpread||
                    proof.RangeProjected!=(row.name=="projected"){
                    typedIRMapRangeNoGrowthLog(t,p,site.emitter.fn)
                    t.Fatal("missing actual distinct dynamic map-capacity no-growth proof",proof)
                }
                wrapper:=site.emitter.checkedOrdinaryNoGrowthAppend(site.instruction)
                if wrapper==nil||!wrapper.MapRange||wrapper.Status!=proof.Status{t.Fatal("missing canonical default no-growth union")}
            }
            controls:=0
            for _,site:=range sites{
                e,op,proof:=site.emitter,site.instruction,site.proof
                f:=e.fn
                entry,next:=&f.Blocks[proof.RangeInitBlock],&f.Blocks[proof.RangeNextBlock]
                body:=&f.Blocks[proof.AppendBlock]
                check:=func(label string,restore func()){
                    t.Helper()
                    ordinary:=verifyTypedIRFunction(p,f)
                    fresh:=e.checkedOrdinaryMapRangeNoGrowthAppend(op)
                    restore()
                    if ordinary!=nil||fresh!=nil||verifyTypedIRFunction(p,f)!=nil||e.checkedOrdinaryMapRangeNoGrowthAppend(op)==nil{
                        t.Fatal(label,ordinary,fresh)
                    }
                    controls++
                }
                // The source maps in len and range have identical type.
                // Retarget only the length load's real Place.
                if proof.RangeProjected{
                    place:=entry.Instrs[1].Places[0]
                    original:=f.Places[place]
                    if original.Kind!=IRPlaceField||len(original.Field)!=1||original.Field[0]!=0{t.Fatal("different actual projected cap map")}
                    changed:=original
                    changed.Field=[]int{1}
                    f.Places[place]=changed
                    check("copied same-type receiver field capacity source",func(){f.Places[place]=original})
                }else if !proof.RangeSelectedValue{
                    if len(f.Params)!=2{t.Fatal("missing same-type other map formal")}
                    place:=entry.Instrs[1].Places[0]
                    original:=f.Places[place]
                    if original.Kind!=IRPlaceSymbol||original.Symbol!=proof.RangeMapSlot||
                        original.Type!=p.Symbols[f.Params[1]].Type||original.Symbol==f.Params[1]{t.Fatal("different actual direct cap map")}
                    changed:=original
                    changed.Symbol=f.Params[1]
                    f.Places[place]=changed
                    check("copied same-type direct map capacity source",func(){f.Places[place]=original})
                }
                // A valid same-type int input cannot replace the actual
                // sampled map cardinality with the zero length.
                makeOp:=&entry.Instrs[3]
                originalMake:=*makeOp
                changedMake:=typedIRRecoverCopiedInstruction(originalMake)
                changedMake.Inputs[1]=changedMake.Inputs[0]
                *makeOp=changedMake
                check("copied zero instead of dynamic preallocation capacity",func(){*makeOp=originalMake})
                targets:=append([]IRBlockID(nil),next.Term.Targets...)
                next.Term.Targets[0],next.Term.Targets[1]=next.Term.Targets[1],next.Term.Targets[0]
                check("copied wrong range success edge",func(){next.Term.Targets=targets})
                if row.name=="direct"&&proof.RangeSelectedValue{
                    // Here K and V are int, but only the actual value row
                    // feeds the selected binder (not the ignored key).
                    store:=&body.Instrs[1]
                    originalStore:=*store
                    changedStore:=typedIRRecoverCopiedInstruction(originalStore)
                    if len(next.Instrs[0].Results)!=3||
                        f.Values[next.Instrs[0].Results[1]].Type!=f.Values[next.Instrs[0].Results[2]].Type{t.Fatal("missing same-type key/value control")}
                    changedStore.Inputs[0]=next.Instrs[0].Results[1]
                    *store=changedStore
                    check("copied range key in selected value store",func(){*store=originalStore})
                }
            }
            want:=9
            if row.name=="projected"{want=3}
            if controls!=want{t.Fatal("different copied physical control census",controls,want)}
            if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual default no-growth map range source emission",err)}
            if p.Compiler.heapClasses!=""||len(p.Compiler.files["go2rust-append-profile.json"])!=0{
                t.Fatal("ordinary map-range proof invented heap allocation authority")
            }
            raw:=p.Compiler.files["src/go/main.rs"]
            if bytes.Count(raw,[]byte("checked ordinary no-growth append proof reached growth"))!=row.sites||
                bytes.Contains(raw,[]byte("qualified_heap_capacity(")){t.Fatal("different actual no-growth emitted source receipt")}
        })
    }
}

func TestTypedIRCheckedMapRangeNoGrowthAdjacentRefusals(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    direct:=typedIRMapRangeNoGrowthDirectSource
    projected:=typedIRMapRangeNoGrowthProjectedSource
    for _,row:=range []struct{name,source,decl string}{
        {"different-map",strings.Replace(direct,"len(m)","len(other)",1),"keys"},
        {"smaller-capacity",strings.Replace(direct,"len(m)","len(m)-1",1),"keys"},
        {"map-rebind",strings.Replace(direct,"for k:=range m","m=other; for k:=range m",1),"keys"},
        {"two-appends",strings.Replace(direct,"append(r,k)","append(r,k,k)",1),"keys"},
        {"map-insertion",strings.Replace(direct,"{r=append(r,k)}","{for sk,sv:=range other{m[sk]=sv};r=append(r,k)}",1),"keys"},
        {"result-address",strings.Replace(direct,"return r","_ = &r; return r",1),"keys"},
        {"different-field",strings.Replace(projected,"len(b.Live)","len(b.Spare)",1),"values"},
    }{
        t.Run(row.name,func(t *testing.T){
            mod:=[]byte("module example.test/map-range-no-growth-adjacent\n\ngo 1.23\n")
            p,_,q,err:=typedIRNoGrowthPrepare(t,mod,[]byte(row.source))
            if err!=nil||p==nil||q==nil{t.Fatal("adjacent checked source must reach ordinary IR",err)}
            found:=0
            for _,site:=range typedIRMapRangeNoGrowthTestSites(p,q){
                f:=site.emitter.fn
                if f.Decl==nil||f.Decl.Name==nil||f.Decl.Name.Name!=row.decl{continue}
                found++
                if site.proof!=nil{t.Fatal("unproved adjacent source obtained map-range growth authority",site.proof)}
            }
            if found==0{t.Fatal("missing actual adjacent append source")}
        })
    }
}

const typedIRMapRangeNoGrowthOrderedStringsSource=`package main
import "sort"
func keys[K comparable,V any](m,other map[K]V) []K {
 r:=make([]K,0,len(m))
 for k:=range m {r=append(r,k)}
 return r
}
func main(){
 ks:=[]string{"outer"}
 {
  m:=map[string]int{"z":1,"a":2,"az":3,"\xff":4}
  ks:=keys(m,nil)
  sort.Strings(ks)
  println("keys",len(ks),cap(ks),ks!=nil)
  for _,k:=range ks {println(len(k),int(k[0]))}
 }
 println(ks[0])
}
`
const typedIRMapRangeNoGrowthOrderedMixedSource=`package main
import "sort"
func keys[K comparable,V any](m,other map[K]V) []K {
 r:=make([]K,0,len(m))
 for k:=range m {r=append(r,k)}
 return r
}
func main(){
 ks:=[]string{"outer"}
 {
  m:=map[string]int{"z":1,"a":2,"az":3,"\xff":4}
  ks:=keys(m,nil)
  sort.Strings(ks)
  println("keys",len(ks),cap(ks),ks!=nil)
  for _,k:=range ks {println(len(k),int(k[0]))}
 }
 println(ks[0])
 ints:=keys(map[int]int{7:1,-3:2},nil)
 sort.Ints(ints)
 println("ints",len(ints),cap(ints),ints[0],ints[1])
}
`

func TestTypedIRCheckedMapRangeNoGrowthOrderedSortActualAndCopies(t *testing.T){
    typedIRSortStringsRequiredProfile(t)
    for _,row:=range []struct{name,source string;sites int}{
        {"strings",typedIRMapRangeNoGrowthOrderedStringsSource,1},
        {"mixed",typedIRMapRangeNoGrowthOrderedMixedSource,2},
    }{t.Run(row.name,func(t *testing.T){
        mod:=[]byte("module example.test/map-range-ordered-"+row.name+"\n\ngo 1.26.0\n")
        p,b,q,err:=typedIRNoGrowthPrepare(t,mod,[]byte(row.source))
        if err!=nil||p==nil||b==nil||q==nil||q.stock==nil||q.stock.sortInts==nil{t.Fatal("actual ordered map collection",err)}
        stock:=q.stock.sortInts
        dep:=stock.origin.Pkg()
        var stringsSite *typedIRCheckedExternalFunctionSite
        count:=0
        for _,rows:=range stock.sites{for _,site:=range rows{
            origin,kind:=stock.operation(site.origin)
            if origin==nil{t.Fatal("missing canonical ordered sort operation")}
            count++
            if kind==types.String{if stringsSite!=nil{t.Fatal("duplicate actual Strings site")};stringsSite=site}
        }}
        if count!=row.sites||stringsSite==nil||stringsSite.source==nil||
            !typedIRCallbackFreeOrderedSortLeaf(p,q,stringsSite.source.Type,dep,true)||
            typedIRPlainPanicSortIntsLeaf(p,q,stringsSite.source.Type,dep){t.Fatal("different map-only sort authority or terminal fence",count)}
        sites:=typedIRMapRangeNoGrowthTestSites(p,q)
        if len(sites)!=row.sites{t.Fatal("different actual map append sites",len(sites))}
        verifyAll:=func(want bool){
            t.Helper()
            for _,site:=range sites{
                fresh:=site.emitter.checkedOrdinaryMapRangeNoGrowthAppend(site.instruction)
                if (fresh!=nil)!=want||fresh!=nil&&(!fresh.MapRange||fresh.Added!=1){t.Fatal("different callback-free map range proof",fresh,want)}
                canonical:=site.emitter.checkedOrdinaryNoGrowthAppend(site.instruction)
                if (canonical!=nil)!=want||canonical!=nil&&!canonical.MapRange{t.Fatal("different ordinary append union",canonical,want)}
            }
        }
        verifyAll(true)
        // Same-name, same-type outer lexical declaration exists and dominates
        // the actual inner sampled slot; changing both semantic and physical
        // rows must not authenticate the outer object at the inner use.
        id,ok:=ast.Unparen(stringsSite.expression.Args[0]).(*ast.Ident)
        if !ok||id==nil||id.Name!="ks"{t.Fatal("missing actual sort sample")}
        actual,_:=stringsSite.source.Info.Uses[id].(*types.Var)
        var alternate *types.Var
        for node,obj:=range stringsSite.source.Info.Defs{
            v,ok:=obj.(*types.Var)
            if node.Name=="ks"&&ok&&v!=nil&&v!=actual{
                if alternate!=nil{t.Fatal("multiple alternate lexical owners")}
                alternate=v
            }
        }
        if actual==nil||alternate==nil||!types.Identical(actual.Type(),alternate.Type()){t.Fatal("missing same-name same-type lexical control")}
        f:=stringsSite.caller
        bindings:=q.familyBindings
        if bindings==nil||bindings.Program!=p{t.Fatal("missing actual common graph")}
        slot:=bindings.locals[f.Instance][alternate]
        var pid IRPlaceID
        occurrences:=0
        for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
            if op.Op==IRLoad&&len(op.Results)==1&&op.Results[0]==stringsSite.instruction.Inputs[0]&&len(op.Places)==1{
                pid=op.Places[0];occurrences++
            }
        }}
        if occurrences!=1||pid==0||int(pid)>=len(f.Places)||slot==0||int(slot)>=len(p.Symbols){t.Fatal("missing exact copied sort sample")}
        original:=f.Places[pid]
        if original.Kind!=IRPlaceSymbol||slot==original.Symbol||original.Type!=p.Symbols[slot].Type||
            original.Symbol!=bindings.locals[f.Instance][actual]{t.Fatal("different exact lexical sample slot")}
        changed:=original;changed.Symbol=slot
        f.Places[pid]=changed
        stringsSite.source.Info.Uses[id]=alternate
        verifyAll(false)
        if typedIRCallbackFreeOrderedSortLeaf(p,q,stringsSite.source.Type,dep,true){t.Fatal("copied same-name source and physical sample admitted")}
        stringsSite.source.Info.Uses[id]=actual
        f.Places[pid]=original
        if verifyTypedIR(p)!=nil{t.Fatal("restored actual source/physical graph")}
        verifyAll(true)
        // Old local map capacity proof remains independently restrictive.
        first:=sites[0]
        proof:=first.proof
        owner:=first.emitter.fn
        if proof==nil||len(owner.Params)!=2||proof.RangeMapSlot!=owner.Params[0]{t.Fatal("missing actual map formal proof")}
        capPlace:=owner.Blocks[proof.RangeInitBlock].Instrs[1].Places[0]
        before:=owner.Places[capPlace]
        if before.Symbol!=owner.Params[0]||before.Type!=p.Symbols[owner.Params[1]].Type{t.Fatal("missing distinct capacity map source")}
        other:=before;other.Symbol=owner.Params[1];owner.Places[capPlace]=other
        refused:=first.emitter.checkedOrdinaryMapRangeNoGrowthAppend(first.instruction)
        owner.Places[capPlace]=before
        if refused!=nil||verifyTypedIR(p)!=nil{t.Fatal("copied map capacity source admitted or restore failed",refused)}
        verifyAll(true)
        if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary map-ordered source",err)}
        raw:=p.Compiler.files["src/go/main.rs"]
        if bytes.Count(raw,[]byte("checked ordinary no-growth append proof reached growth"))!=row.sites||
            bytes.Count(raw,[]byte("_g_scalar_sort_values.sort_unstable()"))!=row.sites||
            bytes.Contains(raw,[]byte("qualified_heap_capacity("))||len(p.Compiler.files["go2rust-append-profile.json"])!=0{
            t.Fatal("different ordinary map-range and ordered-sort emission")
        }
        t.Log("EXACT_MAP_RANGE_ORDERED_SORT_COPIES_2_RESTORED")
    })}
}

func TestTypedIRCheckedMapRangeNoGrowthOrderedSortParity(t *testing.T){
    typedIRSortStringsRequiredProfile(t)
    typedIRSortStringsLinkedProfile(t)
    for _,row:=range []struct{name,source,stderr string;sites int}{
        {"strings",typedIRMapRangeNoGrowthOrderedStringsSource,"keys 4 4 true\n1 97\n2 97\n1 122\n1 255\nouter\n",1},
        {"mixed",typedIRMapRangeNoGrowthOrderedMixedSource,"keys 4 4 true\n1 97\n2 97\n1 122\n1 255\nouter\nints 2 2 -3 7\n",2},
    }{t.Run(row.name,func(t *testing.T){
        module:="example.test/map-range-ordered-"+row.name
        typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
            layout:"readable",
            source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","main.go":row.source},
            aliases:map[string]string{module:"map_range_ordered_"+row.name},packages:map[string]string{"main.go":module},
            expectedStderr:row.stderr,expectedExit:0,canonicalStockIterStartup:true,
            verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
                t.Helper()
                for _,dir:=range []string{plain,readable}{
                    raw:=readFile(dir,"src/go/main.rs")
                    if bytes.Count(raw,[]byte("checked ordinary no-growth append proof reached growth"))!=row.sites||
                        bytes.Count(raw,[]byte("_g_scalar_sort_values.sort_unstable()"))!=row.sites||
                        bytes.Contains(raw,[]byte("qualified_heap_capacity(")){
                        t.Fatal("different linked ordinary map-range ordered-sort source authority",dir)
                    }
                }
            },
        })
    })}
}
