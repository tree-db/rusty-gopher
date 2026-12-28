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

const typedIRSelectedLexicalMapNeutral=`package base
type Cell struct{ generation uint64; payload *byte; limit uint64 }
type Catalog struct{ entries map[uint16]*Cell }
type CacheError struct{ key uint16; unavailable bool }
func(e CacheError) Error()string{return "catalog"}
func RejectCell(key uint16, unavailable bool)error{return CacheError{key,unavailable}}
type Owner struct{}
func New()*Owner{return &Owner{}}
func(o *Owner) Probe(reg *Catalog){
 process:=func(){
  var cachedKey uint16
  var hasCached bool
  var cached Cell
  lookup:=func(key uint16){
   if hasCached&&cachedKey==key{var result *Cell=&cached;_=result;return}
   cell,present:=reg.entries[key]
   if !present||cell==nil{var e error=RejectCell(key,false);_=e;return}
   if cell.payload==nil{var e error=RejectCell(key,true);_=e;return}
   cachedKey=key
   cached=*cell
   hasCached=true
   var result *Cell=&cached
   _=result
  }
  _=lookup
 }
 _=process
}
`

func TestTypedIRArchiveSelectedLexicalMapFrameDiagnostic(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const root="go.method/v1:example.test/base#Owner.Probe"
    const cut="go.func/v1:example.test/base#RejectCell"
    for _,tc:=range []struct{name,source string;admit bool}{
        {"checked_comma_ok",typedIRSelectedLexicalMapNeutral,true},
        {"adjacent_one_result",strings.Replace(typedIRSelectedLexicalMapNeutral,"cell,present:=reg.entries[key]","cell:=reg.entries[key];present:=cell!=nil",1),false},
    }{t.Run(tc.name,func(t *testing.T){
        source:=tc.source;offset:=strings.Index(source,"func(key uint16){")
        if offset<0{t.Fatal("missing exact selected neutral literal")}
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
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different exact selected map source stop %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("selected map diagnostic emitted ordinary project")}
        raw,e=os.ReadFile(diag);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        a:=report.ArchiveAdmission
        if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticCensusOnly||!a.DiagnosticFocusCutsOnly||!a.DiagnosticFocusCutsOnlyStop||!a.DiagnosticFocusClosureLocalIR||a.DiagnosticFocusClosureFragmentProfile!=""||
            a.DiagnosticCheckedSource==nil||!a.DiagnosticCheckedSource.Complete||report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("different selected map diagnostic authority")}
        f:=a.DiagnosticCheckedSource.FocusedSourceCalls
        if f==nil||!f.CompleteSelectedLiteralCutCensus||f.Status!="complete_selected_literal_cut_census"||f.Failure!=""||!f.RootCutsOnly||f.Complete||f.CompleteRootCutCensus||f.RootCutLocalIR!=nil||f.RootCutLocalIRRequested||f.RootCutFragmentRequested||
            f.LocalBody!=nil||!f.SelectedLiteralLocalIRRequested||f.SelectedLiteralFragmentRequested||len(f.Bodies)!=1||f.Bodies[0].ID!=root||len(f.CutDeclarations)!=1||f.CutDeclarations[0].ID!=cut||len(f.Sites)!=2{t.Fatalf("different checked selected source/cuts %+v",f)}
        r:=f.SelectedLiteral
        if r==nil||!r.Complete||r.StorageAuthority||r.EmissionAuthority||r.Root!=root||r.GoSHA!=externalSHA([]byte(source))||r.Selected!=2||!reflect.DeepEqual(r.SelectedPath,[]int{1,2})||
            len(r.Literals)!=2||r.Literals[1].Source.Start!=offset||r.Literals[1].Signature!="func(key uint16)"||len(r.Captures)!=4||len(r.Uses)!=8||len(r.Demands)!=4{t.Fatalf("different selected map exact source captures %+v",r)}
        expected:=map[string]struct{owner,start,uses int;typ string}{
            "reg":{0,strings.Index(source,"reg *Catalog"),1,"*example.test/base.Catalog"},
            "cachedKey":{1,strings.Index(source,"var cachedKey")+4,2,"uint16"},
            "hasCached":{1,strings.Index(source,"var hasCached")+4,2,"bool"},
            "cached":{1,strings.Index(source,"var cached Cell")+4,3,"example.test/base.Cell"},
        }
        checkedSpan:=func(s typedIRArchiveLexicalSpan)string{if s.Start<0||s.Start>=s.End||s.End>len(source)||s.SHA!=externalSHA([]byte(source[s.Start:s.End])){t.Fatal("different exact checked source extent")};return source[s.Start:s.End]}
        byID:=map[int]typedIRArchiveLexicalVariable{};names:=map[string]bool{}
        for _,v:=range r.Captures{w,ok:=expected[v.Name];if !ok||names[v.Name]||v.ID<=0||byID[v.ID].ID!=0||v.Owner!=w.owner||v.ObjectStart!=w.start||v.Definition.Start!=w.start||v.Type!=w.typ||checkedSpan(v.Definition)!=v.Name{t.Fatalf("different checked map capture %+v",v)};byID[v.ID]=v;names[v.Name]=true}
        counts:=map[string]int{};seen:=map[int]bool{}
        for _,u:=range r.Uses{v:=byID[u.Variable];if v.ID==0||u.Literal!=2||seen[u.Source.Start]||checkedSpan(u.Source)!=v.Name{t.Fatalf("different checked map capture use %+v",u)};seen[u.Source.Start]=true;counts[v.Name]++}
        for name,w:=range expected{if counts[name]!=w.uses{t.Fatalf("different exact checked capture use count %s",name)}}
        demands:=map[int]bool{};for _,d:=range r.Demands{if d.Literal!=2||!d.Direct||d.Transitive||byID[d.Variable].ID==0||demands[d.Variable]{t.Fatalf("different source scope demand %+v",d)};demands[d.Variable]=true}
        for i,row:=range f.Sites{
            want:=[]string{"RejectCell(key,false)","RejectCell(key,true)"}[i];s:=row.Site
            if row.Boundary!="nested_closure"||s.Kind!="direct_function"||s.Target!=cut||s.Package!="example.test/base"||s.Name!="RejectCell"||s.ClosureDepth!=2||s.Invocation!="call"||s.Start!=strings.Index(source,want)||s.End!=s.Start+len(want)||s.SHA256!=externalSHA([]byte(want)){t.Fatalf("different actual selected typed local error cut %+v",row)}
        }
        local:=f.SelectedLiteralLocalIR
        if local==nil||local.Frame==nil||local.Fragment!=nil||local.StartupExpanded||local.ProviderAuthority||local.EmissionAuthority||local.RuntimeAuthority{t.Fatalf("different selected map retained abstract frame %+v",local)}
        frame:=local.Frame
        if frame.StorageMaterialized||frame.AncestorBodiesLowered!=0||frame.AncestorCallGraphExpanded||frame.SelectedClosure==0||frame.Symbol==0||len(frame.Ancestors)!=2||len(frame.Captures)!=4||len(frame.FormalRows)!=1{t.Fatal("different checked abstract map capture frame")}
        captures:=map[string]IRSymbolID{};usedSlots:=map[IRSymbolID]bool{}
        for _,v:=range frame.Captures{c:=byID[v.Variable];if c.ID==0||v.Name!=c.Name||v.Type!=c.Type||v.Definition!=c.Definition||v.OwnerLiteral!=c.Owner||!v.SharedCell||!v.CallerOwnedEnvironment||v.Slot==0||usedSlots[v.Slot]||captures[v.Name]!=0{t.Fatalf("different actual abstract map capture %+v",v)};captures[v.Name]=v.Slot;usedSlots[v.Slot]=true}
        formal:=frame.FormalRows[0];if formal.Symbol==0||usedSlots[formal.Symbol]||formal.Name!="key"||formal.Type!="uint16"{t.Fatal("different checked map key formal")}
        if !tc.admit{
            if local.Status!="refused"||local.Failure!="selected literal verified ordinary IR: selected lexical map source: requires actual comma-ok short declaration"||local.Blocks!=0||local.Instructions!=0||len(local.MapLookups)!=0{t.Fatalf("different adjacent legal one-result refusal %+v",local)}
            return
        }
        if local.Status!="selected_literal_local_ir_checked"||local.Failure!=""||local.Entry==0||local.Blocks<=0||local.Instructions<=0||len(local.MapLookups)!=1||local.Operations["map_lookup"]!=1||local.Operations["address"]!=2||len(local.Calls)!=2{t.Fatalf("different actual ordinary verified selected map receipt %+v",local)}
        row:=local.MapLookups[0]
        span:=func(want string)typedIRArchiveLocalIRSpan{start:=strings.Index(source,want);if start<offset{t.Fatal("missing exact selected map span",want)};return typedIRArchiveLocalIRSpan{Known:true,Start:start,End:start+len(want)}}
        if row.Source!=span("reg.entries[key]")||row.Assignment!=span("cell,present:=reg.entries[key]")||row.FieldOrdinal!=0||row.CaptureSymbol!=captures["reg"]||row.KeySymbol!=formal.Symbol||row.ElementSymbol==0||row.OKSymbol==0||row.ElementSymbol==row.OKSymbol||
            row.Block==0||row.Instruction<0||row.ElementStore<=row.Instruction||row.OKStore<=row.ElementStore||row.MapValue==0||row.KeyValue==0||row.Element==0||row.OK==0||row.Element==row.OK{t.Fatalf("different checked physical map receipt %+v",row)}
        place:=func(id IRPlaceID)typedIRArchiveLocalIRPlace{if id==0||int(id)>len(local.PlaceRows)||local.PlaceRows[id-1].ID!=id{t.Fatal("different exact map place index",id)};return local.PlaceRows[id-1]}
        mp:=place(row.MapPlace);if mp.Kind!="index"||mp.Span!=row.Source||mp.Base!=row.MapValue||mp.Index!=row.KeyValue||mp.Type!="*example.test/base.Cell"{t.Fatalf("different actual checked map pseudo-place %+v",mp)}
        point:=func(block IRBlockID,index int)typedIRSelectedLiteralInstructionRow{for _,v:=range local.InstructionRows{if v.Block==block&&v.Index==index{return v}};t.Fatal("missing actual selected physical instruction");return typedIRSelectedLiteralInstructionRow{}}
        producer:=func(id IRValueID)typedIRSelectedLiteralInstructionRow{var found typedIRSelectedLiteralInstructionRow;count:=0;for _,v:=range local.InstructionRows{for _,z:=range v.Results{if z==id{found=v;count++}}};if count!=1{t.Fatal("different actual selected unique producer",id)};return found}
        lookup:=point(row.Block,row.Instruction);if lookup.Op!="map_lookup"||lookup.Span!=row.Source||len(lookup.Inputs)!=0||!reflect.DeepEqual(lookup.Places,[]IRPlaceID{row.MapPlace})||!reflect.DeepEqual(lookup.Results,[]IRValueID{row.Element,row.OK}){t.Fatalf("different actual comma-ok lookup %+v",lookup)}
        for j,q:=range []struct{at int;value IRValueID;symbol IRSymbolID}{{row.ElementStore,row.Element,row.ElementSymbol},{row.OKStore,row.OK,row.OKSymbol}}{
            op:=point(row.Block,q.at);if op.Op!="store"||op.Span!=row.Assignment||!reflect.DeepEqual(op.Inputs,[]IRValueID{q.value})||len(op.Places)!=1||place(op.Places[0]).Symbol!=q.symbol{t.Fatalf("different actual map result store %d %+v",j,op)}
        }
        base,key:=producer(row.MapValue),producer(row.KeyValue)
        if base.Op!="load"||base.Span!=span("reg.entries")||key.Op!="load"||base.Block!=row.Block||key.Block!=row.Block||base.Index>=key.Index||key.Index>=row.Instruction||len(base.Places)!=1||len(key.Places)!=1||place(key.Places[0]).Symbol!=formal.Symbol{t.Fatal("different actual ordered map descriptor/key loads")}
        field:=place(base.Places[0]);if field.Kind!="field"||!reflect.DeepEqual(field.Field,[]int{0})||field.Span!=span("reg.entries"){t.Fatal("different actual checked selected map field")}
        deref:=place(field.Parent);if deref.Kind!="deref"||deref.Base==0{t.Fatal("different actual map capture dereference")}
        recv:=producer(deref.Base);if recv.Op!="load"||len(recv.Places)!=1||place(recv.Places[0]).Symbol!=captures["reg"]||recv.Block!=base.Block||recv.Index>=base.Index{t.Fatal("different actual map capture sample")}
        copyStores,addresses:=0,0
        for _,op:=range local.InstructionRows{
            switch op.Op{
            case "store":
                if len(op.Places)==1&&place(op.Places[0]).Symbol==captures["cached"]{
                    if op.Span!=span("cached=*cell")||len(op.Inputs)!=1{t.Fatal("different captured whole record copy destination")}
                    p:=producer(op.Inputs[0]);if p.Op!="load"||p.Span!=span("*cell")||len(p.Places)!=1||place(p.Places[0]).Kind!="deref"{t.Fatal("different actual captured whole record copy source")};copyStores++
                }
            case "address":
                if len(op.Places)!=1||place(op.Places[0]).Symbol!=captures["cached"]||op.Span.Start<offset||source[op.Span.Start:op.Span.End]!="&cached"{t.Fatal("different actual captured record address source")};addresses++
            }
        }
        if copyStores!=1||addresses!=2{t.Fatalf("different checked selected copy/address census %d/%d",copyStores,addresses)}
        for _,call:=range local.Calls{if call.Declaration.ID!=cut||len(call.Inputs)!=2||len(call.Results)!=1{t.Fatalf("different actual typed local error cut IR %+v",call)}}
        t.Logf("actual selected lexical map row verified: %d blocks/%d ops, map comma-ok and ordered stores, four abstract captures, one copy/two addresses; no emission/storage/runtime",local.Blocks,local.Instructions)
    })}
}
