package compiler

import(
    "encoding/json"
    "os"
    "path/filepath"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "testing"
)

// Distinct evaluated lookup, direct place destinations and a checked
// constant length whose array-valued map operand is never evaluated.
const typedIRSelectedMapEvaluationNeutral=`package base
type Cell struct{ revision uint32 }
type Registry struct{ entries map[uint16]*Cell }
type Owner struct{}
func New()*Owner{return &Owner{}}
func(o *Owner) Probe(reg *Registry){
 choose:=func(key uint16,updates []*Cell,arrayMap map[int][4]int,nested map[uint16]uint16){
  (reg.entries[key])=nil
  for _, (reg.entries[key]) = range updates {}
  n:=len(arrayMap[0])
  if n!=4{return}
  cell,present:=((reg.entries[key]))
  if present&&cell!=nil{return}
 }
 _=choose
}
`
func TestTypedIRSelectedLexicalMapEvaluationClassification(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const root="go.method/v1:example.test/base#Owner.Probe"
    const read="  cell,present:=((reg.entries[key]))\n  if present&&cell!=nil{return}\n"
    for _,tc:=range []struct{name,source string;lookups int;refuse bool}{
        {"direct_places_constant_and_parenthesized_lookup",typedIRSelectedMapEvaluationNeutral,1,false},
        {"only_direct_places_and_constant",strings.Replace(typedIRSelectedMapEvaluationNeutral,read,"",1),0,false},
        {"nested_evaluated_destination_key",strings.Replace(typedIRSelectedMapEvaluationNeutral,"(reg.entries[key])=nil","(reg.entries[nested[key]])=nil",1),0,true},
    }{t.Run(tc.name,func(t *testing.T){
        source:=tc.source;offset:=strings.Index(source,"func(key uint16,updates")
        if offset<0{t.Fatal("missing exact selected map evaluation literal")}
        app:=archiveTestMakeFixture(t,archiveTestVariation{base:source,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.New().Probe(nil)}\n",main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
        work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
        out,diag:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diag,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-focus-cuts-only","--archive-admission-focus-closure",strconv.Itoa(offset),"--archive-admission-focus-closure-local-ir"}
        oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
        log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different exact selected map evaluation diagnostic stop %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("selected map evaluation emitted application")}
        raw,e=os.ReadFile(diag);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        a:=report.ArchiveAdmission
        if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticCensusOnly||!a.DiagnosticFocusCutsOnly||!a.DiagnosticFocusCutsOnlyStop||!a.DiagnosticFocusClosureLocalIR||a.DiagnosticFocusClosureFragmentProfile!=""||
            a.DiagnosticCheckedSource==nil||!a.DiagnosticCheckedSource.Complete||report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("different selected map evaluation authority")}
        focus:=a.DiagnosticCheckedSource.FocusedSourceCalls
        if focus==nil||!focus.CompleteSelectedLiteralCutCensus||focus.Status!="complete_selected_literal_cut_census"||focus.Failure!=""||!focus.RootCutsOnly||focus.Complete||focus.CompleteRootCutCensus||
            focus.RootCutLocalIR!=nil||focus.RootCutLocalIRRequested||focus.RootCutFragmentRequested||focus.LocalBody!=nil||!focus.SelectedLiteralLocalIRRequested||focus.SelectedLiteralFragmentRequested||
            len(focus.Bodies)!=1||focus.Bodies[0].ID!=root||len(focus.CutDeclarations)!=0||len(focus.Sites)!=1{t.Fatalf("different selected map evaluation source census %+v",focus)}
        src:=focus.SelectedLiteral
        wantUses:=2;if tc.lookups==1||tc.refuse{wantUses=3}
        if src==nil||!src.Complete||src.StorageAuthority||src.EmissionAuthority||src.Root!=root||src.GoSHA!=externalSHA([]byte(source))||src.Selected!=1||!reflect.DeepEqual(src.SelectedPath,[]int{1})||
            len(src.Literals)!=1||src.Literals[0].Source.Start!=offset||len(src.Captures)!=1||len(src.Uses)!=wantUses||len(src.Demands)!=1{t.Fatalf("different checked map evaluation captures %+v",src)}
        capture:=src.Captures[0]
        pos:=strings.Index(source,"reg *Registry")
        if pos<0||capture.ID<=0||capture.Name!="reg"||capture.Owner!=0||capture.ObjectStart!=pos||capture.Type!="*example.test/base.Registry"||capture.Definition.Start!=pos||capture.Definition.End!=pos+len("reg")||capture.Definition.SHA!=externalSHA([]byte("reg")){t.Fatalf("different selected map capture %+v",capture)}
        seen:=map[int]bool{}
        for _,u:=range src.Uses{if u.Variable!=capture.ID||u.Literal!=1||u.Source.Start<offset||u.Source.End!=u.Source.Start+len("reg")||u.Source.End>len(source)||seen[u.Source.Start]||source[u.Source.Start:u.Source.End]!="reg"||u.Source.SHA!=externalSHA([]byte("reg")){t.Fatalf("different selected map evaluation capture use %+v",u)};seen[u.Source.Start]=true}
        demand:=src.Demands[0];if demand.Variable!=capture.ID||demand.Literal!=1||!demand.Direct||demand.Transitive{t.Fatal("different actual selected map capture demand")}
        site:=focus.Sites[0].Site;constant:="len(arrayMap[0])";constPos:=strings.Index(source,constant)
        if constPos<offset||site.Kind!="builtin"||site.Name!="len"||site.Target!=""||site.Start!=constPos||site.End!=constPos+len(constant)||site.SHA256!=externalSHA([]byte(constant)){t.Fatalf("different checked no-eval builtin source %+v",site)}
        local:=focus.SelectedLiteralLocalIR
        if local==nil||local.Frame==nil||local.Fragment!=nil||local.StartupExpanded||local.ProviderAuthority||local.EmissionAuthority||local.RuntimeAuthority{t.Fatalf("different selected map evaluation retained scope %+v",local)}
        frame:=local.Frame
        if frame.StorageMaterialized||frame.AncestorBodiesLowered!=0||frame.AncestorCallGraphExpanded||frame.SelectedClosure==0||frame.Symbol==0||len(frame.Ancestors)!=1||len(frame.Captures)!=1||len(frame.FormalRows)!=4||len(frame.ResultRows)!=0{t.Fatal("different checked map evaluation abstract frame")}
        c:=frame.Captures[0];if c.Variable!=capture.ID||c.Name!=capture.Name||c.Type!=capture.Type||c.Definition!=capture.Definition||c.OwnerLiteral!=0||!c.SharedCell||!c.CallerOwnedEnvironment||c.Slot==0{t.Fatal("different exact caller-owned map evaluation capture")}
        slots:=map[IRSymbolID]bool{c.Slot:true}
        for j,want:=range []struct{name,typ string}{{"key","uint16"},{"updates","[]*example.test/base.Cell"},{"arrayMap","map[int][4]int"},{"nested","map[uint16]uint16"}}{
            row:=frame.FormalRows[j];if row.Index!=j||row.Symbol==0||slots[row.Symbol]||row.Name!=want.name||row.Type!=want.typ{t.Fatalf("different actual selected map evaluation formal %+v",row)};slots[row.Symbol]=true
        }
        if tc.refuse{
            if local.Status!="refused"||local.Failure!="selected literal verified ordinary IR: selected lexical map source: requires actual comma-ok short declaration"||
                local.Entry!=0||local.Blocks!=0||local.Instructions!=0||len(local.MapLookups)!=0{t.Fatalf("different adjacent evaluated nested map read refusal %+v",local)}
            return
        }
        if local.Status!="selected_literal_local_ir_checked"||local.Failure!=""||local.Entry==0||local.Blocks<=0||local.Instructions<=0||len(local.Calls)!=0||
            len(local.MapLookups)!=tc.lookups||local.Operations["map_lookup"]!=tc.lookups{t.Fatalf("different actual selected map evaluation verified receipt %+v",local)}
        from:=func(start int,want string)typedIRArchiveLocalIRSpan{at:=strings.Index(source[start:],want);if at<0{t.Fatal("missing exact selected source",want)};at+=start;return typedIRArchiveLocalIRSpan{Known:true,Start:at,End:at+len(want)}}
        place:=func(id IRPlaceID)typedIRArchiveLocalIRPlace{if id==0||int(id)>len(local.PlaceRows)||local.PlaceRows[id-1].ID!=id{t.Fatal("different physical map evaluation place")};return local.PlaceRows[id-1]}
        pstore:=from(offset,"(reg.entries[key])=nil")
        rangeStore:=from(pstore.End,"for _, (reg.entries[key]) = range updates {}")
        constantSpan:=from(rangeStore.End,constant)
        unevaluated:=from(constantSpan.Start,"arrayMap[0]")
        places:=[]typedIRArchiveLocalIRSpan{from(pstore.Start,"reg.entries[key]"),from(rangeStore.Start,"reg.entries[key]")}
        sources:=[]typedIRArchiveLocalIRSpan{pstore,rangeStore}
        // Independently require both actual direct index places to be
        // consumed by stores, and neither to be mistaken for IRMapLookup.
        stores:=[2]int{}
        constants:=0;lookupOps:=0
        for _,op:=range local.InstructionRows{
            if op.Op=="map_lookup"{lookupOps++}
            if op.Span.Start>=unevaluated.Start&&op.Span.End<=unevaluated.End{t.Fatalf("evaluated operand of actual checked constant %+v",op)}
            if op.Span==constantSpan{
                if op.Op!="const"||op.Type!="int"||op.ScalarConstant!="4"||len(op.Inputs)!=0||len(op.Places)!=0||len(op.Results)!=1{t.Fatalf("different exact checked constant length %+v",op)}
                constants++
            }
            if op.Op!="store"||len(op.Places)!=1{continue}
            pl:=place(op.Places[0])
            for j,want:=range places{if pl.Span==want{
                if op.Span!=sources[j]||pl.Kind!="index"||pl.Type!="*example.test/base.Cell"||pl.Base==0||pl.Index==0||pl.Parent!=0||len(op.Inputs)!=1||len(op.Results)!=0{t.Fatalf("different actual direct map place/store %d %+v %+v",j,op,pl)}
                stores[j]++
            }}
        }
        if stores!=[2]int{1,1}||constants!=1||lookupOps!=tc.lookups||local.Operations["range_init"]!=1||local.Operations["range_next"]!=1{t.Fatalf("different complete evaluation role census stores=%v constants=%d lookups=%d range=%v",stores,constants,lookupOps,local.Operations)}
        for _,pl:=range local.PlaceRows{if pl.Span.Start>=unevaluated.Start&&pl.Span.End<=unevaluated.End{t.Fatalf("physical place for unevaluated constant operand %+v",pl)}}
        if tc.lookups==1{
            row:=local.MapLookups[0];assign:=from(constantSpan.End,"cell,present:=((reg.entries[key]))");inner:=from(assign.Start,"reg.entries[key]")
            if row.Source!=inner||row.Assignment!=assign||row.CaptureSymbol!=c.Slot||row.KeySymbol!=frame.FormalRows[0].Symbol||row.FieldOrdinal!=0||row.ElementStore<=row.Instruction||row.OKStore<=row.ElementStore||place(row.MapPlace).Span!=inner{t.Fatalf("different exact parenthesized evaluated lookup %+v",row)}
        }
        t.Logf("selected ordinary map evaluation classification: two direct places/stores, one checked no-eval constant, %d evaluated two-result lookup; no emitter/runtime authority",tc.lookups)
    })}
}
