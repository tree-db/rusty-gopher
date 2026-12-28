package compiler

import(
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "runtime"
    "slices"
    "strconv"
    "strings"
    "testing"
)

const typedIRSelectedEmptyCutSource=`package base
var trace, seedValue uint32
func Seed()uint32{trace=trace*10+1;return seedValue}
func Observe(v uint32){if v!=7{panic("different observed scalar")};trace=trace*10+2}
func Tick(){trace=trace*10+3}
func Probe(mode int)(bool,int,int,uint32,uint32,uint32){
 type bucket struct{ hidden uint32; rows []uint32 }
 w:=bucket{hidden:99}
 back:=[]uint32{4,5,6}
 if mode==2{w.rows=back[1:1:3]}
 trace=0
 seedValue=7
 if mode==0{seedValue=0}
 run:=func(){
  n:=Seed()
  if n==0{return}
  Observe(n)
  Tick()
  if w.rows==nil{w.rows=make([]uint32,0,4)}
  w.rows=append(w.rows,n)
 }
 run()
 if w.hidden!=99{panic("different unrelated caller field")}
 first:=uint32(0)
 if len(w.rows)>0{first=w.rows[0]}
 return w.rows==nil,len(w.rows),cap(w.rows),first,back[1],trace
}
`
const typedIRSelectedEmptyCutNativeDriver=`package main
import("fmt";"example.test/base")
func main(){for i:=0;i<3;i++{nilView,n,c,first,back,trace:=base.Probe(i);fmt.Printf("cut/%d %t %d %d %d %d %d\n",i,nilView,n,c,first,back,trace)}}
`
const typedIRSelectedEmptyCutExpected="cut/0 true 0 0 0 5 1\ncut/1 false 1 4 7 5 123\ncut/2 false 1 2 7 7 123\n"
const typedIRSelectedEmptyCutRustDriver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_root_cut_abi;
@EXTRA@
mod leaf;
use go_memory::{Place,Slice};
use go_memory_types::@BUCKET@ as Bucket;
use std::cell::Cell;
thread_local!{
 static TRACE: Cell<u32> = Cell::new(0);
 static SEED: Cell<u32> = Cell::new(0);
}
fn mark(n:u32){TRACE.with(|v|v.set(v.get()*10+n));}
struct Cut;
impl go_root_cut_abi::RootCuts for Cut{
 fn @SEED@()->u32{mark(1);SEED.with(|v|v.get())}
 fn @OBSERVE@(v:u32)->(){assert_eq!(v,7);mark(2);}
 fn @TICK@()->(){mark(3);}
}
fn main(){
 for mode in 0..3{
  let back=Slice::literal(vec![4u32,5,6]);
  let initial=if mode==2{back.view(Some(1),Some(1),Some(3))}else{Slice::default()};
  let w=Place::new(Bucket{f_1_g_rows:initial});
  TRACE.with(|v|v.set(0));SEED.with(|v|v.set(if mode==0{0}else{7}));
  leaf::@SYMBOL@::<Cut>(w.clone());
  let rows=w.load().f_1_g_rows;
  let first=if rows.len()>0{rows.get(0)}else{0};
  println!("cut/{} {} {} {} {} {} {}",mode,rows.is_nil(),rows.len(),rows.cap(),first,back.get(1),TRACE.with(|v|v.get()));
 }
}
`
func TestTypedIRSelectedLiteralEmptyCutOperandNativeRuntime(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    base:=typedIRSelectedEmptyCutSource
    offset:=strings.Index(base,"func(){\n  n:=Seed()")
    if offset<0{t.Fatal("missing exact selected empty-cut literal")}
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:base,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Probe(0)}\n",main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
    work,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    out,diag:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
    const root="go.func/v1:example.test/base#Probe"
    args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
        "--diagnostics",diag,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
        "--archive-admission-focus",root,"--archive-admission-focus-cuts-only","--archive-admission-focus-closure",strconv.Itoa(offset),
        "--archive-admission-focus-closure-local-ir","--archive-admission-focus-closure-fragment-profile",heapMode}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
    log,err:=os.Create(filepath.Join(work,"stderr"));if err!=nil{t.Fatal(err)}
    oldStderr:=os.Stderr;got:=0
    func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
    if err=log.Close();err!=nil{t.Fatal(err)}
    raw,err:=os.ReadFile(filepath.Join(work,"stderr"));if err!=nil{t.Fatal(err)}
    var reject Reject
    if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different private selected empty-cut stop %d %s",got,raw)}
    if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("selected empty-cut source emitted application")}
    raw,err=os.ReadFile(diag);if err!=nil{t.Fatal(err)}
    var report typedIRDiagnosticReport
    if err=json.Unmarshal(raw,&report);err!=nil{t.Fatal(err)}
    a:=report.ArchiveAdmission
    if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticFocusCutsOnlyStop||a.DiagnosticFocusClosureFragmentProfile!=heapMode||a.DiagnosticCheckedSource==nil||
        report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("different selected empty-cut admission")}
    f:=a.DiagnosticCheckedSource.FocusedSourceCalls
    if f==nil||!f.CompleteSelectedLiteralCutCensus||!f.SelectedLiteralFragmentRequested||f.SelectedLiteralLocalIR==nil||f.SelectedLiteralLocalIR.Status!="selected_literal_local_ir_checked"||
        f.SelectedLiteralLocalIR.Fragment==nil||f.SelectedLiteralLocalIR.Fragment.Status!="fragment_rendered"{t.Fatalf("different actual selected empty-cut fragment: %+v",f)}
    local:=f.SelectedLiteralLocalIR;r:=local.Fragment
    if r.Root!=root||r.StartupAuthority||r.ApplicationAuthority||r.CutImplementationAuthority||r.ExecutionAuthority||r.ParentStorageMaterialized||r.AncestorBodiesLowered!=0||r.AncestorCallGraphExpanded||
        r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||r.TraitRustSHA256!=externalSHA([]byte(r.TraitRust))||
        r.HeapProfile!=heapMode||r.HeapSHA256!=externalSHA([]byte(r.HeapReceipt))||len(r.Captures)!=1||len(r.Formals)!=0||len(r.Cuts)!=3||len(r.Records)!=1||
        local.Frame==nil||len(local.Frame.Captures)!=1||local.Frame.StorageMaterialized||local.Frame.AncestorBodiesLowered!=0||len(local.Calls)!=3||len(f.CutDeclarations)!=3||len(f.Sites)!=5{t.Fatal("different exact selected empty-cut source/fragment authority")}
    exp:=map[string]struct{source,placeholder string;in,out int}{
        "go.func/v1:example.test/base#Seed":{"Seed()","@SEED@",0,1},
        "go.func/v1:example.test/base#Observe":{"Observe(n)","@OBSERVE@",1,0},
        "go.func/v1:example.test/base#Tick":{"Tick()","@TICK@",0,0},
    }
    driver:=typedIRSelectedEmptyCutRustDriver
    used:=map[string]bool{};physical:=map[string]bool{}
    for _,c:=range r.Cuts{
        w,ok:=exp[c.Declaration.ID];if !ok||used[c.Declaration.ID]||c.Receiver!=nil||c.Calls!=1||!c.NeedsIndependentImplementation||len(c.Params)!=w.in||len(c.Results)!=w.out||c.RustName==""{t.Fatalf("different exact selected empty-cut ABI %+v",c)}
        used[c.Declaration.ID]=true
        for _,p:=range append(append([]typedIRFocusedMethodFragmentABI{},c.Params...),c.Results...){if p.GoType!="uint32"||p.RustType!="u32"{t.Fatal("different scalar empty-cut ABI")}}
        driver=strings.ReplaceAll(driver,w.placeholder,c.RustName)
    }
    // Check all source call coordinates and physical section rows, not
    // merely the rendered method count.
    for _,c:=range local.Calls{
        w,ok:=exp[c.Declaration.ID];pos:=strings.Index(base[offset:],w.source)+offset
        if !ok||physical[c.Declaration.ID]||pos<offset||c.Site.Start!=pos||c.Site.End!=pos+len(w.source)||c.Site.SHA256!=externalSHA([]byte(w.source))||
            len(c.Inputs)!=w.in||len(c.Results)!=w.out||c.Block==0||c.Instance==0||c.Symbol==0{t.Fatalf("different exact selected empty-cut physical row %+v",c)}
        physical[c.Declaration.ID]=true
        count:=0
        for _,op:=range local.InstructionRows{if op.Block==c.Block&&op.Index==c.Instruction{
            count++
            if op.Op!="call"||!slices.Equal(op.Inputs,c.Inputs)||!slices.Equal(op.Results,c.Results)||op.Span.Start!=pos||op.Span.End!=pos+len(w.source){t.Fatalf("different emitted cut coordinate %+v",op)}
        }}
        if count!=1{t.Fatal("missing unique actual empty-cut IR row")}
    }
    if len(used)!=3||len(physical)!=3{t.Fatal("different complete selected empty cut roster")}
    rec:=r.Records[0];decl:="bucket struct{ hidden uint32; rows []uint32 }";pos:=strings.Index(base,decl)
    if rec.GoType!="example.test/base.bucket"||rec.GoFile!=f.Bodies[0].GoFile||rec.GoSHA256!=externalSHA([]byte(base))||pos<0||rec.GoStart!=pos||rec.GoEnd!=pos+len(decl)||rec.DeclarationSHA256!=externalSHA([]byte(decl))||
        rec.Disposition!="root_field_projection"||rec.RustName!=fmt.Sprintf("Record_%d",rec.Type)||len(rec.Fields)!=2||rec.Fields[0].Ordinal!=0||rec.Fields[0].GoName!="hidden"||rec.Fields[0].Disposition!="omitted_nonobserved"||
        rec.Fields[0].RustName!=""||rec.Fields[0].RustType!=""||rec.Fields[1].Ordinal!=1||rec.Fields[1].GoName!="rows"||rec.Fields[1].GoType!="[]uint32"||rec.Fields[1].Disposition!="root_projected"||rec.Fields[1].RustName!="f_1_g_rows"||
        rec.Fields[1].RustType!="crate::go_memory::Slice<u32>"{t.Fatalf("different actual selected empty-cut caller type %+v",rec)}
    expectedType:=fmt.Sprintf("#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct %s {\n    pub f_1_g_rows: crate::go_memory::Slice<u32>,\n}\n",rec.RustName)
    if rec.RustSHA256!=externalSHA([]byte(expectedType))||r.TypesRust!=expectedType+"\n"||r.Captures[0].Slot!=local.Frame.Captures[0]||r.Captures[0].Slot.Name!="w"||
        r.Captures[0].RustType!="crate::go_memory_types::"+rec.RustName||r.Captures[0].RustCellType!="crate::go_memory::Place<crate::go_memory_types::"+rec.RustName+">"{t.Fatal("different actual selected empty-cut capture ABI")}
    files:=map[string][]byte{"leaf.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_cut_abi.rs":[]byte(r.TraitRust)}
    memory:=false;extra:=""
    for _,asset:=range r.RuntimeSources{
        if _,ok:=files[asset.Path];ok||asset.SHA256!=externalSHA([]byte(asset.Source)){t.Fatal("different selected empty-cut runtime asset custody")}
        switch asset.Path{
        case "go_memory.rs":if asset.Source!=genericMemoryRuntime{t.Fatal("different ordinary memory source")};memory=true
        case "typed_ir_runtime.rs":if asset.Source!=typedIRRustRuntime{t.Fatal("different primitive runtime")};extra="mod typed_ir_runtime;"
        default:t.Fatal("unexpected selected empty-cut runtime source",asset.Path)
        }
        files[asset.Path]=[]byte(asset.Source)
    }
    if !memory{t.Fatal("missing actual selected memory source")}
    driver=strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(driver,"@EXTRA@",extra),"@BUCKET@",rec.RustName),"@SYMBOL@",r.RustSymbol)
    if strings.Contains(driver,"@"){t.Fatal("unreconciled selected empty-cut caller template")}
    files["main.rs"]=[]byte(driver)
    q:=typedIRPrepareNeutralFragmentRuntime(t,work,"selected-empty-cut-runtime");if q==nil{return}
    q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),"base.go":[]byte(base),"cmd/neutral/main.go":[]byte(typedIRSelectedEmptyCutNativeDriver)},
        []string{heapBuildFlag},[]string{"emptycut"},map[string]string{"emptycut":typedIRSelectedEmptyCutExpected})
    q.runFragment(t,"emptycut",files)
}

func TestTypedIRSelectedLiteralCutOrderedIDReceipt(t *testing.T){
    p:=lowerConcreteIRSource(t,`package main
func give()uint32{return 5}
func take(v uint32){}
func ping(){}
func mix(a,b uint32){}
func main(){a:=give();take(a);ping();mix(a,a+1)}
`)
    calls:=map[string]IRInstr{};var owner *IRFunction
    for _,f:=range p.Functions{for _,b:=range f.Blocks[1:]{for _,op:=range b.Instrs{
        if op.Op!=IRCall||op.Symbol==0{continue}
        name:=p.Symbols[op.Symbol].Name
        switch name{case "give","take","ping","mix":if _,ok:=calls[name];ok{t.Fatal("duplicate actual cut control",name)};calls[name]=op;if owner!=nil&&owner!=f{t.Fatal("different actual shared cut control frame")};owner=f}
    }}}
    if owner==nil||len(calls["mix"].Inputs)!=2||calls["mix"].Inputs[0]==calls["mix"].Inputs[1]{t.Fatal("missing actual alternative typed SSA controls")}
    alternate:=func(old IRValueID)IRValueID{
        if old==0||int(old)>=len(owner.Values){t.Fatal("different actual original ordered ID")}
        for _,id:=range calls["mix"].Inputs{if id!=0&&int(id)<len(owner.Values)&&id!=old&&owner.Values[id].Type==owner.Values[old].Type{return id}}
        t.Fatal("missing actual same-type different SSA");return 0
    }
    for name,arity:=range map[string][2]int{"give":{0,1},"take":{1,0},"ping":{0,0},"mix":{2,0}}{
        op,ok:=calls[name]
        if !ok||len(op.Inputs)!=arity[0]||len(op.Results)!=arity[1]{t.Fatalf("different actual ordinary cut control %s %+v",name,op)}
        row:=typedIRArchiveRootCutIRCallRow{Inputs:append([]IRValueID{},op.Inputs...),Results:append([]IRValueID{},op.Results...)}
        if !typedIRSelectedLiteralCutOperandIDs(op,row){t.Fatal("different actual ordered diagnostic list",name)}
        // Opposite zero representation is equivalent in either direction.
        alt:=op
        if arity[0]==0{alt.Inputs=nil;row.Inputs=[]IRValueID{}}
        if arity[1]==0{alt.Results=[]IRValueID{};row.Results=nil}
        if !typedIRSelectedLiteralCutOperandIDs(alt,row){t.Fatal("different copied nil/empty ordered diagnostic list",name)}
        if arity[0]==0{alt.Inputs=[]IRValueID{};row.Inputs=nil}
        if arity[1]==0{alt.Results=nil;row.Results=[]IRValueID{}}
        if !typedIRSelectedLiteralCutOperandIDs(alt,row){t.Fatal("different reversed copied nil/empty ordered list",name)}
        if arity[0]>0{wrong:=row;wrong.Inputs=append([]IRValueID{},row.Inputs...);wrong.Inputs[0]=alternate(row.Inputs[0])
            if typedIRSelectedLiteralCutOperandIDs(op,wrong){t.Fatal("wrong nonempty input accepted",name)}}
        if arity[1]>0{wrong:=row;wrong.Results=append([]IRValueID{},row.Results...);wrong.Results[0]=alternate(row.Results[0])
            if typedIRSelectedLiteralCutOperandIDs(op,wrong){t.Fatal("wrong nonempty result accepted",name)}}
        if arity[0]==0{wrong:=row;wrong.Inputs=[]IRValueID{1};if typedIRSelectedLiteralCutOperandIDs(op,wrong){t.Fatal("added input accepted",name)}}
        if arity[1]==0{wrong:=row;wrong.Results=[]IRValueID{1};if typedIRSelectedLiteralCutOperandIDs(op,wrong){t.Fatal("added result accepted",name)}}
        if name=="mix"{if row.Inputs[0]==row.Inputs[1]{t.Fatal("different actual distinct copied order control")};wrong:=row;wrong.Inputs=[]IRValueID{row.Inputs[1],row.Inputs[0]}
            if typedIRSelectedLiteralCutOperandIDs(op,wrong){t.Fatal("reordered nonempty operands accepted")}}
    }
}
