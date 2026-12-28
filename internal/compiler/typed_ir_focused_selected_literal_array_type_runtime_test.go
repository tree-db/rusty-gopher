package compiler

import(
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "runtime"
    "strconv"
    "strings"
    "testing"
)

const typedIRSelectedWholeArraySource=`package base
type Item struct{ Visible uint32; Hidden uint32 }
type Observation struct{ Nil bool; Len,Cap int; Equal,LocalEqual bool; FirstHidden,LastHidden,OtherHidden uint32 }
func Keep(v uint32)bool{return v!=0}
func Probe(mode int)Observation{
 type LeafOnly struct{ Wrong uint32 }
 _=LeafOnly{Wrong:99}
 type worker struct{ ignored uint32; rows [][2][1]Item; equal,localEqual bool }
 w:=worker{ignored:77}
 makeItem:=func(hidden uint32)[2][1]Item{return [2][1]Item{{{Visible:7,Hidden:hidden}},{{Visible:8,Hidden:22}}}}
 if mode==3{w.rows=make([][2][1]Item,1,1);w.rows[0]=makeItem(99)}
 f:=func(key uint32,left,right [2][1]Item){
  if !Keep(key){return}
  if w.rows==nil{w.rows=make([][2][1]Item,0,2)}
  w.rows=append(w.rows,left)
  w.equal=left==right
  type LeafOnly struct{ Visible uint32; Hidden uint32 }
  w.localEqual=LeafOnly{Visible:7,Hidden:key}==LeafOnly{Visible:7,Hidden:2}
 }
 var left,right uint32=17,17
 if mode==1{left,right=11,11}
 if mode==2{right=18}
 f(uint32(mode),makeItem(left),makeItem(right))
 if w.ignored!=77{panic("unobserved caller field changed")}
 out:=Observation{Nil:w.rows==nil,Len:len(w.rows),Cap:cap(w.rows),Equal:w.equal,LocalEqual:w.localEqual}
 if len(w.rows)>0{out.FirstHidden=w.rows[0][0][0].Hidden;last:=w.rows[len(w.rows)-1];out.LastHidden=last[0][0].Hidden;out.OtherHidden=last[1][0].Hidden}
 return out
}
`
const typedIRSelectedWholeArrayNativeDriver=`package main
import("fmt";"example.test/base")
func main(){for i:=0;i<4;i++{q:=base.Probe(i);fmt.Printf("array/%d %t %d %d %t %t %d %d %d\n",i,q.Nil,q.Len,q.Cap,q.Equal,q.LocalEqual,q.FirstHidden,q.LastHidden,q.OtherHidden)}}
`
const typedIRSelectedWholeArrayExpected="array/0 true 0 0 false false 0 0 0\narray/1 false 1 2 true false 11 11 22\narray/2 false 1 2 false true 17 17 22\narray/3 false 2 2 true false 99 17 22\n"
const typedIRSelectedWholeArrayRustDriver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_root_cut_abi;
@EXTRA_RUNTIME@
mod leaf;
use go_memory::{Array,Place,Slice};
use go_memory_types::{@ITEM@ as Item,@WORKER@ as Worker};
struct Cut;
impl go_root_cut_abi::RootCuts for Cut{fn @CUT@(v:u32)->bool{v!=0}}
type Row=Array<Array<Item,1>,2>;
fn row(hidden:u32)->Row{
 Array([Array([Item{f_0_g_Visible:7,f_1_g_Hidden:hidden}]),Array([Item{f_0_g_Visible:8,f_1_g_Hidden:22}])])
}
fn main(){
 for mode in 0..4{
  let initial=if mode==3{Slice::literal(vec![row(99)])}else{Slice::default()};
  let w=Place::new(Worker{f_1_g_rows:initial,f_2_g_equal:false,f_3_g_localEqual:false});
  let left=if mode==1{11}else{17};let right=if mode==2{18}else{left};
  leaf::@SYMBOL@::<Cut>(w.clone(),mode,row(left),row(right));
  let out=w.load();let rows=out.f_1_g_rows;
  let (a,b,c)=if rows.len()>0{let first=rows.get(0);let last=rows.get(rows.len()-1);(first.0[0].0[0].f_1_g_Hidden,last.0[0].0[0].f_1_g_Hidden,last.0[1].0[0].f_1_g_Hidden)}else{(0,0,0)};
  println!("array/{} {} {} {} {} {} {} {} {}",mode,rows.is_nil(),rows.len(),rows.cap(),out.f_2_g_equal,out.f_3_g_localEqual,a,b,c);
 }
}
`

// This adjacent neutral leaf uses a whole nested array both as an
// appended value and as an equality operand. Its Hidden fields are
// not selected in the leaf; both nonetheless must survive value copies
// and compare. A distinct same-spelling leaf-local type is demanded
// by ordinary composite equality, not by a fabricated nominal shell.
func TestTypedIRSelectedLexicalWholeArrayAndLocalTypeNativeRuntime(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    base:=typedIRSelectedWholeArraySource
    offset:=strings.Index(base,"func(key uint32,left,right [2][1]Item)")
    if offset<0{t.Fatal("missing exact selected neutral literal")}
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:base,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Probe(0)}\n",main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
    work,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    out,diag:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
    args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
        "--diagnostics",diag,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
        "--archive-admission-focus","go.func/v1:example.test/base#Probe","--archive-admission-focus-cuts-only","--archive-admission-focus-closure",strconv.Itoa(offset),
        "--archive-admission-focus-closure-local-ir","--archive-admission-focus-closure-fragment-profile",heapMode}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
    log,err:=os.Create(filepath.Join(work,"stderr"));if err!=nil{t.Fatal(err)}
    oldStderr:=os.Stderr;got:=0
    func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
    if err=log.Close();err!=nil{t.Fatal(err)}
    raw,err:=os.ReadFile(filepath.Join(work,"stderr"));if err!=nil{t.Fatal(err)}
    var reject Reject
    if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different private selected array leaf source stop %d %s",got,raw)}
    if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("selected private array leaf emitted application")}
    raw,err=os.ReadFile(diag);if err!=nil{t.Fatal(err)}
    var report typedIRDiagnosticReport
    if err=json.Unmarshal(raw,&report);err!=nil{t.Fatal(err)}
    a:=report.ArchiveAdmission
    if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticFocusCutsOnlyStop||a.DiagnosticFocusClosureFragmentProfile!=heapMode||a.DiagnosticCheckedSource==nil||
        report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("different selected private array leaf admission")}
    f:=a.DiagnosticCheckedSource.FocusedSourceCalls
    if f==nil||!f.CompleteSelectedLiteralCutCensus||!f.SelectedLiteralFragmentRequested||f.SelectedLiteralLocalIR==nil||f.SelectedLiteralLocalIR.Status!="selected_literal_local_ir_checked"||
        f.SelectedLiteralLocalIR.Fragment==nil||f.SelectedLiteralLocalIR.Fragment.Status!="fragment_rendered"{t.Fatalf("different actual selected whole array leaf fragment: %+v",f)}
    local:=f.SelectedLiteralLocalIR;r:=local.Fragment
    if r.StartupAuthority||r.ApplicationAuthority||r.CutImplementationAuthority||r.ExecutionAuthority||r.ParentStorageMaterialized||r.AncestorBodiesLowered!=0||r.AncestorCallGraphExpanded||
        r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||r.TraitRustSHA256!=externalSHA([]byte(r.TraitRust))||
        r.HeapProfile!=heapMode||r.HeapSHA256!=externalSHA([]byte(r.HeapReceipt))||len(r.Captures)!=1||len(r.Formals)!=3||len(r.Cuts)!=1||len(r.Records)!=3||
        local.Frame.SelectedClosure==0||local.Frame.StorageMaterialized||local.Frame.AncestorBodiesLowered!=0{t.Fatal("different exact selected whole array fragment/runtime authority")}
    if r.Captures[0].Slot.Name!="w"||r.Captures[0].Slot!=local.Frame.Captures[0]{t.Fatal("different original selected array capture ABI")}
    cut:=r.Cuts[0]
    if cut.Declaration.ID!="go.func/v1:example.test/base#Keep"||cut.Receiver!=nil||cut.Calls!=1||!cut.NeedsIndependentImplementation||
        len(cut.Params)!=1||cut.Params[0].GoType!="uint32"||cut.Params[0].RustType!="u32"||len(cut.Results)!=1||cut.Results[0].RustType!="bool"{t.Fatal("different exact selected array scalar cut ABI")}
    type fld struct{name,typ,disp string}
    type expect struct{decl,disp string;fields []fld}
    const item="example.test/base.Item"
    const worker="example.test/base.worker"
    const leaf="example.test/base.LeafOnly"
    const array="[2][1]"+item
    wants:=map[string]expect{
        item:{"Item struct{ Visible uint32; Hidden uint32 }","complete_checked_data_record",[]fld{{"Visible","uint32","complete_checked_data"},{"Hidden","uint32","complete_checked_data"}}},
        leaf:{"LeafOnly struct{ Visible uint32; Hidden uint32 }","complete_checked_data_record",[]fld{{"Visible","uint32","complete_checked_data"},{"Hidden","uint32","complete_checked_data"}}},
        worker:{"worker struct{ ignored uint32; rows [][2][1]Item; equal,localEqual bool }","root_field_projection",[]fld{{"ignored","uint32","omitted_nonobserved"},{"rows","[]"+array,"root_projected"},{"equal","bool","root_projected"},{"localEqual","bool","root_projected"}}},
    }
    names:=map[string]string{}
    for _,row:=range r.Records{
        want,ok:=wants[row.GoType];pos:=strings.Index(base,want.decl)
        if !ok||names[row.GoType]!=""||pos<0||row.GoSHA256!=externalSHA([]byte(base))||row.GoStart!=pos||row.GoEnd!=pos+len(want.decl)||
            row.DeclarationSHA256!=externalSHA([]byte(want.decl))||row.Disposition!=want.disp||len(row.Fields)!=len(want.fields)||row.Type==0||row.RustName!=fmt.Sprintf("Record_%d",row.Type)||row.GoFile!=f.Bodies[0].GoFile{t.Fatalf("different exact whole array/local nominal source %+v",row)}
        if row.GoType==leaf&&pos<offset{t.Fatal("leaf-local TypeSpec resolved to outer same spelling")}
        names[row.GoType]=row.RustName
    }
    if len(names)!=3{t.Fatal("missing exact whole array/leaf-local nominal type roster")}
    rtItem:="crate::go_memory_types::"+names[item]
    rtArray:="crate::go_memory::Array<crate::go_memory::Array<"+rtItem+", 1>, 2>"
    rtWorker:="crate::go_memory_types::"+names[worker]
    rt:=func(t string)string{
        switch t{case "uint32":return "u32";case "bool":return "bool";case "[]"+array:return "crate::go_memory::Slice<"+rtArray+">"}
        return ""
    }
    var module strings.Builder
    for _,row:=range r.Records{
        var one strings.Builder
        fmt.Fprintf(&one,"#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct %s {\n",row.RustName)
        for j,field:=range row.Fields{
            want:=wants[row.GoType].fields[j]
            if field.Ordinal!=j||field.GoName!=want.name||field.GoType!=want.typ||field.Disposition!=want.disp{t.Fatalf("different exact whole array field source %+v",field)}
            if want.disp=="omitted_nonobserved"{if field.RustName!=""||field.RustType!=""{t.Fatal("unobserved parent field materialized")};continue}
            if field.RustName!=fmt.Sprintf("f_%d_g_%s",j,want.name)||field.RustType!=rt(want.typ)||field.RustType==""{t.Fatalf("different exact whole array field Rust ABI %+v",field)}
            fmt.Fprintf(&one,"    pub %s: %s,\n",field.RustName,field.RustType)
        }
        one.WriteString("}\n")
        if externalSHA([]byte(one.String()))!=row.RustSHA256{t.Fatal("different independent whole array nominal source")}
        module.WriteString(one.String());module.WriteByte('\n')
    }
    if module.String()!=r.TypesRust{t.Fatal("different exact complete whole array nominal module")}
    if r.Captures[0].RustType!=rtWorker||r.Captures[0].RustCellType!="crate::go_memory::Place<"+rtWorker+">"||r.Formals[0].GoType!="uint32"||r.Formals[0].RustType!="u32"||
        r.Formals[1].GoType!=array||r.Formals[1].RustType!=rtArray||r.Formals[2]!=r.Formals[1]{t.Fatal("different exact whole array capture/formal ABI")}
    files:=map[string][]byte{"leaf.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_cut_abi.rs":[]byte(r.TraitRust)}
    extra:="";memory:=false
    for _,asset:=range r.RuntimeSources{
        if _,ok:=files[asset.Path];ok||asset.SHA256!=externalSHA([]byte(asset.Source)){t.Fatal("different selected array actual runtime source custody")}
        switch asset.Path{case "go_memory.rs":if asset.Source!=genericMemoryRuntime{t.Fatal("different actual ordinary memory source")};memory=true
        case "typed_ir_runtime.rs":if asset.Source!=typedIRRustRuntime{t.Fatal("different actual primitive runtime")};extra="mod typed_ir_runtime;"
        default:t.Fatal("unexpected selected array runtime source",asset.Path)}
        files[asset.Path]=[]byte(asset.Source)
    }
    if !memory{t.Fatal("missing actual array memory runtime")}
    driver:=strings.NewReplacer("@ITEM@",names[item],"@WORKER@",names[worker],"@SYMBOL@",r.RustSymbol,"@CUT@",cut.RustName,"@EXTRA_RUNTIME@",extra).Replace(typedIRSelectedWholeArrayRustDriver)
    if strings.Contains(driver,"@"){t.Fatal("unreconciled selected array caller template")}
    files["main.rs"]=[]byte(driver)
    q:=typedIRPrepareNeutralFragmentRuntime(t,work,"selected-whole-array-runtime");if q==nil{return}
    q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),"base.go":[]byte(base),"cmd/neutral/main.go":[]byte(typedIRSelectedWholeArrayNativeDriver)},
        []string{heapBuildFlag},[]string{"array"},map[string]string{"array":typedIRSelectedWholeArrayExpected})
    q.runFragment(t,"array",files)
}
