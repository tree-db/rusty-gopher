package compiler

import(
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "regexp"
    "strconv"
    "strings"
    "testing"
)

const typedIRSelectedLeafNeutralSource=`package base
type Item struct{ Page uint64; Hidden int }
type Value struct{ Offset uint64; ID uint32 }
type Observation struct{ Nil bool; Len,Cap int; First,Last,Offset uint64; ID uint32; Back uint64; OldNil bool; OldCap int; OldFirst uint64 }
func Keep(v uint32)bool{return v!=0}
func Probe(mode int)Observation{
 type span struct{ start,end int }
 type scanned struct{ page uint64; ptr Value }
 type worker struct{ ignored int; ptrs []scanned }
 r:=span{5,6};w:=worker{ignored:123}
 back:=[]scanned{{page:91},{page:92},{page:93},{page:94}}
 switch mode{case 2:r.end=86;case 3:r.end=5005;case 4:w.ptrs=back[1:1:3];case 5:w.ptrs=back[1:2:2]}
 old:=w.ptrs
 run:=func(){
  type worker struct{ wrong int } // same spelling, different checked lexical object
  f:=func(item Item,ptr Value){
   if !Keep(ptr.ID){return}
   if w.ptrs==nil{
    initial:=r.end-r.start
    if initial<64{initial=64}else if initial>4096{initial=4096}
    w.ptrs=make([]scanned,0,initial)
   }
   w.ptrs=append(w.ptrs,scanned{page:item.Page,ptr:ptr})
  }
  if mode==6{f(Item{7,17},Value{10,0});r=span{5,200}}
  id:=uint32(9);if mode==0{id=0}
  f(Item{7,17},Value{10,id})
  if mode==7{old=w.ptrs;w.ptrs=back[1:1:3];f(Item{8,18},Value{11,10})}
 }
 run()
 if w.ignored!=123{panic("unobserved caller field changed")}
 out:=Observation{Nil:w.ptrs==nil,Len:len(w.ptrs),Cap:cap(w.ptrs),Back:back[1].page,OldNil:old==nil,OldCap:cap(old)}
 if len(w.ptrs)>0{a,b:=w.ptrs[0],w.ptrs[len(w.ptrs)-1];out.First,out.Last,out.Offset,out.ID=a.page,b.page,b.ptr.Offset,b.ptr.ID}
 if cap(old)>0{out.OldFirst=old[:1][0].page}
 return out
}
`
const typedIRSelectedLeafNativeDriver=`package main
import("fmt";"example.test/base")
func main(){for i:=0;i<8;i++{q:=base.Probe(i);fmt.Printf("leaf/%d %t %d %d %d %d %d %d %d %t %d %d\n",i,q.Nil,q.Len,q.Cap,q.First,q.Last,q.Offset,q.ID,q.Back,q.OldNil,q.OldCap,q.OldFirst)}}
`
const typedIRSelectedLeafExpected="leaf/0 true 0 0 0 0 0 0 92 true 0 0\nleaf/1 false 1 64 7 7 10 9 92 true 0 0\nleaf/2 false 1 81 7 7 10 9 92 true 0 0\nleaf/3 false 1 4096 7 7 10 9 92 true 0 0\nleaf/4 false 1 2 7 7 10 9 7 false 2 7\nleaf/5 false 2 2 92 7 10 9 92 false 1 92\nleaf/6 false 1 195 7 7 10 9 92 true 0 0\nleaf/7 false 1 2 8 8 11 10 8 false 64 7\n"

const typedIRSelectedLeafRustDriver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_root_cut_abi;
@EXTRA_RUNTIME@
mod leaf;
use go_memory::{Place,Slice};
use go_memory_types::{@ITEM@ as Item,@VALUE@ as Value,@RANGE@ as Range,@WORKER@ as Worker,@SCANNED@ as Scanned};
struct Cut;
impl go_root_cut_abi::RootCuts for Cut{fn @CUT@(v:u32)->bool{v!=0}}
fn scanned(page:u64)->Scanned{Scanned{f_0_g_page:page,f_1_g_ptr:Value::default()}}
fn main(){
 for mode in 0..8{
  let mut end=6;if mode==2{end=86;}if mode==3{end=5005;}
  let r=Place::new(Range{f_0_g_start:5,f_1_g_end:end});
  let back=Slice::literal(vec![scanned(91),scanned(92),scanned(93),scanned(94)]);
  let initial=if mode==4{back.view(Some(1),Some(1),Some(3))}else if mode==5{back.view(Some(1),Some(2),Some(2))}else{Slice::default()};
  let w=Place::new(Worker{f_1_g_ptrs:initial.clone()});
  let mut old=initial;
  let call=|page:u64,offset:u64,id:u32|{leaf::@SYMBOL@::<Cut>(w.clone(),r.clone(),Item{f_0_g_Page:page},Value{f_0_g_Offset:offset,f_1_g_ID:id});};
  if mode==6{call(7,10,0);r.store(Range{f_0_g_start:5,f_1_g_end:200});}
  call(7,10,if mode==0{0}else{9});
  if mode==7{old=w.load().f_1_g_ptrs;w.store(Worker{f_1_g_ptrs:back.view(Some(1),Some(1),Some(3))});call(8,11,10);}
  let ptrs=w.load().f_1_g_ptrs;
  let (first,last,offset,id)=if ptrs.len()>0{let a=ptrs.get(0);let b=ptrs.get(ptrs.len()-1);(a.f_0_g_page,b.f_0_g_page,b.f_1_g_ptr.f_0_g_Offset,b.f_1_g_ptr.f_1_g_ID)}else{(0,0,0,0)};
  let first_old=if old.cap()>0{old.view(None,Some(1),None).get(0).f_0_g_page}else{0};
  println!("leaf/{} {} {} {} {} {} {} {} {} {} {} {}",mode,ptrs.is_nil(),ptrs.len(),ptrs.cap(),first,last,offset,id,back.get(1).f_0_g_page,old.is_nil(),old.cap(),first_old);
 }
}
`
func TestTypedIRSelectedLexicalLeafFragmentNativeRuntime(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    base:=typedIRSelectedLeafNeutralSource
    offset:=strings.Index(base,"func(item Item,ptr Value)")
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
    if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different private selected leaf source stop %d %s",got,raw)}
    if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("selected private leaf emitted application")}
    raw,err=os.ReadFile(diag);if err!=nil{t.Fatal(err)}
    var report typedIRDiagnosticReport
    if err=json.Unmarshal(raw,&report);err!=nil{t.Fatal(err)}
    a:=report.ArchiveAdmission
    if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticFocusCutsOnlyStop||a.DiagnosticFocusClosureFragmentProfile!=heapMode||a.DiagnosticCheckedSource==nil||
        report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("different selected private leaf admission")}
    f:=a.DiagnosticCheckedSource.FocusedSourceCalls
    if f==nil||!f.CompleteSelectedLiteralCutCensus||!f.SelectedLiteralFragmentRequested||f.SelectedLiteralLocalIR==nil||f.SelectedLiteralLocalIR.Status!="selected_literal_local_ir_checked"||
        f.SelectedLiteralLocalIR.Fragment==nil||f.SelectedLiteralLocalIR.Fragment.Status!="fragment_rendered"{t.Fatalf("different actual selected leaf fragment: %+v",f)}
    local:=f.SelectedLiteralLocalIR;r:=local.Fragment
    if !r.DispatchSourceVerified||r.StartupAuthority||r.ApplicationAuthority||r.CutImplementationAuthority||r.ExecutionAuthority||r.ParentStorageMaterialized||r.AncestorBodiesLowered!=0||r.AncestorCallGraphExpanded||
        r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||r.TraitRustSHA256!=externalSHA([]byte(r.TraitRust))||
        r.HeapProfile!=heapMode||r.HeapSHA256!=externalSHA([]byte(r.HeapReceipt))||len(r.Captures)!=2||len(r.Formals)!=2||len(r.Cuts)!=1||len(r.Records)!=5||
        local.Frame.SelectedClosure==0||local.Frame.StorageMaterialized||local.Frame.AncestorBodiesLowered!=0{t.Fatal("different exact selected fragment/runtime authority")}
    if r.Captures[0].Slot.Name!="w"||r.Captures[1].Slot.Name!="r"||r.Captures[0].Slot!=local.Frame.Captures[0]||r.Captures[1].Slot!=local.Frame.Captures[1]{t.Fatal("different original ordered selected capture ABI")}
    cut:=r.Cuts[0]
    if cut.Declaration.ID!="go.func/v1:example.test/base#Keep"||cut.Receiver!=nil||cut.Calls!=1||!cut.NeedsIndependentImplementation||
        len(cut.Params)!=1||cut.Params[0].GoType!="uint32"||cut.Params[0].RustType!="u32"||len(cut.Results)!=1||cut.Results[0].RustType!="bool"{t.Fatal("different selected exact typed scalar cut ABI")}
    type field struct{name,typ,disposition string}
    type expectation struct{placeholder,decl,disposition string;fields []field}
    wants:=map[string]expectation{
        "example.test/base.Item":{"@ITEM@","Item struct{ Page uint64; Hidden int }","root_field_projection",[]field{{"Page","uint64","root_projected"},{"Hidden","int","omitted_nonobserved"}}},
        "example.test/base.Value":{"@VALUE@","Value struct{ Offset uint64; ID uint32 }","complete_checked_data_record",[]field{{"Offset","uint64","complete_checked_data"},{"ID","uint32","complete_checked_data"}}},
        "example.test/base.span":{"@RANGE@","span struct{ start,end int }","root_field_projection",[]field{{"start","int","root_projected"},{"end","int","root_projected"}}},
        "example.test/base.worker":{"@WORKER@","worker struct{ ignored int; ptrs []scanned }","root_field_projection",[]field{{"ignored","int","omitted_nonobserved"},{"ptrs","[]example.test/base.scanned","root_projected"}}},
        "example.test/base.scanned":{"@SCANNED@","scanned struct{ page uint64; ptr Value }","complete_checked_data_record",[]field{{"page","uint64","complete_checked_data"},{"ptr","example.test/base.Value","complete_checked_data"}}},
    }
    driver:=typedIRSelectedLeafRustDriver
    names:=map[string]string{}
    seen:=map[string]bool{}
    for _,record:=range r.Records{
        want,ok:=wants[record.GoType]
        pos:=strings.Index(base,want.decl)
        if !ok||seen[record.GoType]||pos<0||record.GoSHA256!=externalSHA([]byte(base))||record.GoStart!=pos||record.GoEnd!=pos+len(want.decl)||
            record.DeclarationSHA256!=externalSHA([]byte(want.decl))||record.Disposition!=want.disposition||len(record.Fields)!=len(want.fields)||record.Type==0||record.RustName!=fmt.Sprintf("Record_%d",record.Type)||record.GoFile!=f.Bodies[0].GoFile{t.Fatalf("different exact selected lexical/package nominal record %+v",record)}
        seen[record.GoType]=true;names[record.GoType]=record.RustName
        for j,field:=range record.Fields{
            w:=want.fields[j]
            if field.Ordinal!=j||field.GoName!=w.name||field.GoType!=w.typ||field.Disposition!=w.disposition{t.Fatalf("different original selected ordinal %s %+v",record.GoType,field)}
            if w.disposition=="omitted_nonobserved"{if field.RustName!=""||field.RustType!=""{t.Fatal("unobserved field materialized")}}else if field.RustName!=fmt.Sprintf("f_%d_g_%s",j,w.name)||field.RustType==""{t.Fatal("different selected field Rust ABI")}
        }
        driver=strings.ReplaceAll(driver,want.placeholder,record.RustName)
    }
    rt:=func(goType string)string{
        switch goType{case "uint64":return "u64";case "uint32":return "u32";case "int":return "i64";case "[]example.test/base.scanned":return "crate::go_memory::Slice<crate::go_memory_types::"+names["example.test/base.scanned"]+">"}
        if name:=names[goType];name!=""{return "crate::go_memory_types::"+name}
        t.Fatal("different unsupported independent selected field ABI",goType);return ""
    }
    var complete strings.Builder
    for _,record:=range r.Records{
        var one strings.Builder
        fmt.Fprintf(&one,"#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct %s {\n",record.RustName)
        for _,field:=range record.Fields{
            if field.Disposition=="omitted_nonobserved"{continue}
            if field.RustType!=rt(field.GoType){t.Fatal("different independently expected selected field ABI")}
            fmt.Fprintf(&one,"    pub %s: %s,\n",field.RustName,field.RustType)
        }
        one.WriteString("}\n")
        if externalSHA([]byte(one.String()))!=record.RustSHA256{t.Fatal("different individual selected emitted type definition")}
        complete.WriteString(one.String());complete.WriteByte('\n')
    }
    if complete.String()!=r.TypesRust{t.Fatal("different entire selected emitted nominal type module")}
    for j,typ:=range []string{"example.test/base.Item","example.test/base.Value"}{if r.Formals[j].GoType!=typ||r.Formals[j].RustType!=rt(typ){t.Fatal("different independent selected formal ABI")}}
    first,_,_:=strings.Cut(r.Rust,"\n")
    sig:="^pub fn "+regexp.QuoteMeta(r.RustSymbol)+"<Cut: crate::go_root_cut_abi::RootCuts>\\([A-Za-z_][A-Za-z0-9_]*: "+regexp.QuoteMeta(r.Captures[0].RustCellType)+", [A-Za-z_][A-Za-z0-9_]*: "+regexp.QuoteMeta(r.Captures[1].RustCellType)+", mut [A-Za-z_][A-Za-z0-9_]*: "+regexp.QuoteMeta(r.Formals[0].RustType)+", mut [A-Za-z_][A-Za-z0-9_]*: "+regexp.QuoteMeta(r.Formals[1].RustType)+"\\) -> \\(\\) \\{$"
    if !regexp.MustCompile(sig).MatchString(first){t.Fatalf("different independent selected emitted capture/formal signature %s",first)}
    for _,row:=range []struct{abi typedIRSelectedLiteralFragmentCaptureABI;typ string}{{r.Captures[0],"example.test/base.worker"},{r.Captures[1],"example.test/base.span"}}{
        rt:="crate::go_memory_types::"+names[row.typ]
        if row.abi.Slot.Type!=row.typ||row.abi.RustType!=rt||row.abi.RustCellType!="crate::go_memory::Place<"+rt+">"{t.Fatal("different exact caller-owned selected capture cell ABI")}
    }
    driver=strings.ReplaceAll(strings.ReplaceAll(driver,"@SYMBOL@",r.RustSymbol),"@CUT@",cut.RustName)
    files:=map[string][]byte{"leaf.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_cut_abi.rs":[]byte(r.TraitRust)}
    extra:="";memory:=false
    for _,asset:=range r.RuntimeSources{
        if _,ok:=files[asset.Path];ok||asset.SHA256!=externalSHA([]byte(asset.Source)){t.Fatal("different selected actual runtime source custody")}
        switch asset.Path{case "go_memory.rs":if asset.Source!=genericMemoryRuntime{t.Fatal("different actual ordinary memory source")};memory=true
        case "typed_ir_runtime.rs":if asset.Source!=typedIRRustRuntime{t.Fatal("different actual primitive runtime")};extra="mod typed_ir_runtime;"
        default:t.Fatal("unexpected selected runtime source",asset.Path)}
        files[asset.Path]=[]byte(asset.Source)
    }
    if !memory||len(seen)!=len(wants){t.Fatal("missing complete selected actual source/assets")}
    driver=strings.ReplaceAll(driver,"@EXTRA_RUNTIME@",extra)
    if strings.Contains(driver,"@"){t.Fatal("unreconciled selected Rust caller template")}
    files["main.rs"]=[]byte(driver)
    q:=typedIRPrepareNeutralFragmentRuntime(t,work,"selected-leaf-runtime");if q==nil{return}
    q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),"base.go":[]byte(base),"cmd/neutral/main.go":[]byte(typedIRSelectedLeafNativeDriver)},
        []string{heapBuildFlag},[]string{"leaf"},map[string]string{"leaf":typedIRSelectedLeafExpected})
    q.runFragment(t,"leaf",files)
}

func TestTypedIRSelectedLeafFieldParentPhysicalSameTypeAlternate(t *testing.T){
    p:=lowerConcreteIRSource(t,`package main
type pair struct{x int}
func main(){a,b:=pair{1},pair{2};f:=func(){println(a.x,b.x)};f()}
`)
    var f *IRFunction
    for _,row:=range p.Functions{if row.Closure!=0{if f!=nil{t.Fatal("different actual neutral closure roster")};f=row}}
    if f==nil||len(f.Captures)!=2{t.Fatal("missing exact actual two same-type captures")}
    owner:=p.SourcePackage(f.Package)
    canonical:=map[types.Object]IRSymbolID{};owned:=map[IRSymbolID]bool{}
    for _,id:=range f.Captures{canonical[p.Symbols[id].Object]=id;owned[id]=true}
    if p.Symbols[f.Captures[0]].Type!=p.Symbols[f.Captures[1]].Type{t.Fatal("different actual same-type control geometry")}
    nodes:=map[IRSpan]*ast.SelectorExpr{}
    ast.Inspect(f.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.SelectorExpr);ok{nodes[p.SpanNode(x)]=x};return true})
    checked:=0
    for _,pl:=range f.Places[1:]{
        if pl.Kind!=IRPlaceField{continue}
        node:=nodes[pl.Span]
        if !typedIRSelectedLiteralFieldParent(p,f,pl,node,owner.Info,canonical,owned){t.Fatal("actual selected direct field parent unexpectedly refused")}
        parent:=&f.Places[pl.Parent];old:=parent.Symbol
        other:=f.Captures[0];if other==old{other=f.Captures[1]}
        if other==old||p.Symbols[other].Type!=p.Symbols[old].Type{t.Fatal("different copied same-type selected field parent control")}
        parent.Symbol=other
        ordinary:=verifyTypedIRFunction(p,f)
        bad:=typedIRSelectedLiteralFieldParent(p,f,pl,node,owner.Info,canonical,owned)
        parent.Symbol=old
        if ordinary!=nil{t.Fatalf("copied alternate did not retain ordinary verified IR: %v",ordinary)}
        if bad||verifyTypedIRFunction(p,f)!=nil{t.Fatal("same-type alternate selected field parent accepted or restoration failed")}
        checked++
    }
    if checked!=2{t.Fatal("different actual selected field-parent controls",checked)}
}
