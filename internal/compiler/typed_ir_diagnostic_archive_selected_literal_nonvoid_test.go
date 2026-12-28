package compiler

import(
    "encoding/json"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "testing"
)

const typedIRSelectedNonvoidNeutral=`package base
type Entry struct{ gen uint64; link *byte; sealed uint64 }
type Table struct{ rows map[uint8]*Entry }
type LocalFailure struct{ key uint8; unavailable bool }
func(e LocalFailure) Error()string{return "entry"}
func LocalErr(key uint8, unavailable bool)error{return LocalFailure{key,unavailable}}
type Owner struct{}
func New()*Owner{return &Owner{}}
func(o *Owner) Resolve(table *Table){
 scope:=func(){
  var lastKey uint8
  var lastOK bool
  var saved Entry
  choose:=func(k uint8)(*Entry,error){
   if lastOK&&lastKey==k{return &saved,nil}
   item,ok:=table.rows[k]
   if !ok||item==nil{return nil,LocalErr(k,false)}
   if item.link==nil{return nil,LocalErr(k,true)}
   lastKey=k
   saved=*item
   lastOK=true
   return &saved,nil
  }
  _=choose
 }
 _=scope
}
`

func TestTypedIRArchiveSelectedLexicalUnnamedResultDiagnostic(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const root="go.method/v1:example.test/base#Owner.Resolve"
    const cut="go.func/v1:example.test/base#LocalErr"
    for _,tc:=range []struct{name,source,signature string;named,fragment bool}{
        {"checked_pointer_error",typedIRSelectedNonvoidNeutral,"func(k uint8) (*example.test/base.Entry, error)",false,false},
        {"nonvoid_fragment_refused",typedIRSelectedNonvoidNeutral,"func(k uint8) (*example.test/base.Entry, error)",false,true},
        {"adjacent_named_return_slots",strings.Replace(typedIRSelectedNonvoidNeutral,"func(k uint8)(*Entry,error)","func(k uint8)(result *Entry, err error)",1),"func(k uint8) (result *example.test/base.Entry, err error)",true,false},
    }{t.Run(tc.name,func(t *testing.T){
        source:=tc.source;offset:=strings.Index(source,"func(k uint8)")
        if offset<0{t.Fatal("missing actual selected nonvoid literal")}
        app:=archiveTestMakeFixture(t,archiveTestVariation{base:source,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.New().Resolve(nil)}\n",main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
        work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
        out,diag:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diag,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-focus-cuts-only","--archive-admission-focus-closure",strconv.Itoa(offset),"--archive-admission-focus-closure-local-ir"}
        profile:="";if tc.fragment{profile=heapMode;args=append(args,"--archive-admission-focus-closure-fragment-profile",profile)}
        oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
        log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different selected unnamed result diagnostic stop %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("selected result diagnostic emitted ordinary project")}
        raw,e=os.ReadFile(diag);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        a:=report.ArchiveAdmission
        if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticCensusOnly||!a.DiagnosticFocusCutsOnly||!a.DiagnosticFocusCutsOnlyStop||!a.DiagnosticFocusClosureLocalIR||a.DiagnosticFocusClosureFragmentProfile!=profile||
            a.DiagnosticCheckedSource==nil||!a.DiagnosticCheckedSource.Complete||report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("different selected result diagnostic authority")}
        f:=a.DiagnosticCheckedSource.FocusedSourceCalls
        if f==nil||!f.CompleteSelectedLiteralCutCensus||f.Status!="complete_selected_literal_cut_census"||f.Failure!=""||!f.RootCutsOnly||f.Complete||f.CompleteRootCutCensus||f.RootCutLocalIR!=nil||f.RootCutLocalIRRequested||f.RootCutFragmentRequested||
            f.LocalBody!=nil||!f.SelectedLiteralLocalIRRequested||f.SelectedLiteralFragmentRequested!=tc.fragment||len(f.Bodies)!=1||f.Bodies[0].ID!=root||len(f.CutDeclarations)!=1||f.CutDeclarations[0].ID!=cut||len(f.Sites)!=2{t.Fatalf("different selected result source/cut scope %+v",f)}
        r:=f.SelectedLiteral
        if r==nil||!r.Complete||r.StorageAuthority||r.EmissionAuthority||r.Root!=root||r.GoSHA!=externalSHA([]byte(source))||r.Selected!=2||!reflect.DeepEqual(r.SelectedPath,[]int{1,2})||
            len(r.Literals)!=2||r.Literals[1].Source.Start!=offset||r.Literals[1].Signature!=tc.signature||len(r.Captures)!=4||len(r.Uses)!=8||len(r.Demands)!=4{t.Fatalf("different selected result source identities %+v",r)}
        expected:=map[string]struct{owner,start,uses int;typ string}{
            "table":{0,strings.Index(source,"table *Table"),1,"*example.test/base.Table"},
            "lastKey":{1,strings.Index(source,"var lastKey")+4,2,"uint8"},
            "lastOK":{1,strings.Index(source,"var lastOK")+4,2,"bool"},
            "saved":{1,strings.Index(source,"var saved Entry")+4,3,"example.test/base.Entry"},
        }
        checkedSpan:=func(s typedIRArchiveLexicalSpan)string{if s.Start<0||s.Start>=s.End||s.End>len(source)||s.SHA!=externalSHA([]byte(source[s.Start:s.End])){t.Fatal("different actual selected result lexical span")};return source[s.Start:s.End]}
        byID:=map[int]typedIRArchiveLexicalVariable{};names:=map[string]bool{}
        for _,v:=range r.Captures{w,ok:=expected[v.Name];if !ok||names[v.Name]||v.ID<=0||byID[v.ID].ID!=0||v.Owner!=w.owner||v.ObjectStart!=w.start||v.Definition.Start!=w.start||v.Type!=w.typ||checkedSpan(v.Definition)!=v.Name{t.Fatalf("different selected result capture %+v",v)};byID[v.ID]=v;names[v.Name]=true}
        counts:=map[string]int{};seen:=map[int]bool{}
        for _,u:=range r.Uses{v:=byID[u.Variable];if v.ID==0||u.Literal!=2||seen[u.Source.Start]||checkedSpan(u.Source)!=v.Name{t.Fatalf("different checked result capture use %+v",u)};seen[u.Source.Start]=true;counts[v.Name]++}
        for name,w:=range expected{if counts[name]!=w.uses{t.Fatalf("different actual capture use count %s",name)}}
        demanded:=map[int]bool{};for _,d:=range r.Demands{if d.Literal!=2||!d.Direct||d.Transitive||byID[d.Variable].ID==0||demanded[d.Variable]{t.Fatal("different source result capture demand")};demanded[d.Variable]=true}
        for i,row:=range f.Sites{want:=[]string{"LocalErr(k,false)","LocalErr(k,true)"}[i];s:=row.Site
            if row.Boundary!="nested_closure"||s.Kind!="direct_function"||s.Target!=cut||s.Package!="example.test/base"||s.Name!="LocalErr"||s.ClosureDepth!=2||s.Invocation!="call"||s.Start!=strings.Index(source,want)||s.End!=s.Start+len(want)||s.SHA256!=externalSHA([]byte(want)){t.Fatalf("different checked selected result typed cut %+v",row)}
        }
        local:=f.SelectedLiteralLocalIR
        if local==nil||local.StartupExpanded||local.ProviderAuthority||local.EmissionAuthority||local.RuntimeAuthority{t.Fatalf("different selected result diagnostic authority %+v",local)}
        if tc.named{
            if local.Status!="refused"||local.Failure!="selected leaf named result slots are unproved"||local.Frame!=nil||local.Fragment!=nil||local.Blocks!=0||len(local.ExplicitReturns)!=0{t.Fatalf("different adjacent named-slot refusal %+v",local)}
            return
        }
        if local.Status!="selected_literal_local_ir_checked"||local.Failure!=""||local.Frame==nil||local.Entry==0||local.Blocks<=0||local.Instructions<=0||len(local.MapLookups)!=1||len(local.ExplicitReturns)!=4||len(local.Calls)!=2||local.Operations["map_lookup"]!=1||local.Operations["address"]!=2{t.Fatalf("different complete selected unnamed result IR %+v",local)}
        if tc.fragment{
            fr:=local.Fragment
            if fr==nil||fr.Status!="refused"||fr.Failure!="selected nonvoid leaf fragment emission is unproved"||fr.Root!=root||fr.SelectedLiteral!=r.Selected||fr.Rust!=""||fr.TypesRust!=""||fr.TraitRust!=""||fr.RustSHA256!=""||fr.TypesRustSHA256!=""||fr.TraitRustSHA256!=""||len(fr.RuntimeSources)!=0||fr.ParentStorageMaterialized||fr.AncestorBodiesLowered!=0||fr.AncestorCallGraphExpanded||fr.StartupAuthority||fr.ApplicationAuthority||fr.CutImplementationAuthority||fr.ExecutionAuthority{t.Fatalf("different explicit nonvoid fragment refusal %+v",fr)}
        }else if local.Fragment!=nil{t.Fatal("unrequested result fragment")}
        frame:=local.Frame
        if frame.StorageMaterialized||frame.AncestorBodiesLowered!=0||frame.AncestorCallGraphExpanded||frame.SelectedClosure==0||frame.Symbol==0||len(frame.Ancestors)!=2||len(frame.Captures)!=4||len(frame.FormalRows)!=1||len(frame.ResultRows)!=2{t.Fatal("different abstract selected result frame")}
        captures:=map[string]IRSymbolID{};slots:=map[IRSymbolID]bool{}
        for _,v:=range frame.Captures{c:=byID[v.Variable];if c.ID==0||v.Name!=c.Name||v.Type!=c.Type||v.Definition!=c.Definition||v.OwnerLiteral!=c.Owner||!v.SharedCell||!v.CallerOwnedEnvironment||v.Slot==0||slots[v.Slot]||captures[v.Name]!=0{t.Fatalf("different abstract selected result capture %+v",v)};captures[v.Name]=v.Slot;slots[v.Slot]=true}
        formal:=frame.FormalRows[0];if formal.Symbol==0||slots[formal.Symbol]||formal.Name!="k"||formal.Type!="uint8"{t.Fatal("different selected result exact formal")}
        from:=func(start int,want string)typedIRArchiveLocalIRSpan{at:=strings.Index(source[start:],want);if at<0{t.Fatal("missing exact selected source",want)};at+=start;return typedIRArchiveLocalIRSpan{Known:true,Start:at,End:at+len(want)}}
        wantTypes:=[]string{"*example.test/base.Entry","error"}
        slots[formal.Symbol]=true
        for i,want:=range []string{"*Entry","error"}{row:=frame.ResultRows[i];if row.Index!=i||row.Slot==0||slots[row.Slot]||row.Type!=wantTypes[i]||row.Source!=from(offset,want){t.Fatalf("different exact selected result type source/abstract symbol %+v",row)};slots[row.Slot]=true}
        mapRow:=local.MapLookups[0];if mapRow.Source!=from(offset,"table.rows[k]")||mapRow.Assignment!=from(offset,"item,ok:=table.rows[k]")||mapRow.CaptureSymbol!=captures["table"]||mapRow.KeySymbol!=formal.Symbol||mapRow.ElementStore<=mapRow.Instruction||mapRow.OKStore<=mapRow.ElementStore{t.Fatalf("different selected result map row %+v",mapRow)}
        type returnWant struct{source typedIRArchiveLocalIRSpan;operands []typedIRArchiveLocalIRSpan;ops []string}
        wants:=map[int]returnWant{};start:=offset
        for _,pair:=range []struct{text,left,right string;leftOp,rightOp string}{
            {"return &saved,nil","&saved","nil","address","zero"},
            {"return nil,LocalErr(k,false)","nil","LocalErr(k,false)","zero","call"},
            {"return nil,LocalErr(k,true)","nil","LocalErr(k,true)","zero","call"},
            {"return &saved,nil","&saved","nil","address","zero"},
        }{whole:=from(start,pair.text);left:=from(whole.Start,pair.left);right:=from(left.End,pair.right);wants[whole.Start]=returnWant{whole,[]typedIRArchiveLocalIRSpan{left,right},[]string{pair.leftOp,pair.rightOp}};start=whole.End}
        producer:=func(id IRValueID)typedIRSelectedLiteralInstructionRow{var out typedIRSelectedLiteralInstructionRow;count:=0;for _,op:=range local.InstructionRows{for _,v:=range op.Results{if v==id{out=op;count++}}};if count!=1{t.Fatal("different unique returned SSA producer",id)};return out}
        for _,row:=range local.ExplicitReturns{
            want,ok:=wants[row.Source.Start]
            if !ok||row.Source!=want.source||!reflect.DeepEqual(row.Operands,want.operands)||len(row.Inputs)!=2||row.Block==0||int(row.Block)>len(local.BlockRows){t.Fatalf("different exact selected explicit return %+v",row)}
            delete(wants,row.Source.Start)
            term:=local.BlockRows[row.Block-1]
            if term.Block!=row.Block||term.Term!="return"||term.Span!=row.Source||len(term.Targets)!=0||!reflect.DeepEqual(term.Inputs,row.Inputs){t.Fatalf("different ordinary returned term %+v",term)}
            last:=-1
            for i,id:=range row.Inputs{
                if id==0||int(id)>len(local.ValueRows){t.Fatal("different returned value ID")}
                value:=local.ValueRows[id-1];op:=producer(id)
                if value.ID!=id||value.Type!=wantTypes[i]||value.Span!=row.Operands[i]||op.Op!=want.ops[i]||op.Block!=row.Block||op.Index<=last||op.Span!=row.Operands[i]||!reflect.DeepEqual(op.Results,[]IRValueID{id}){t.Fatalf("different actual ordered returned producer %+v / %+v",op,value)}
                if op.Op=="call"{if op.Type!="func(key uint8, unavailable bool) error"||value.Type!="error"{t.Fatal("different actual returned callable signature/result type")}}else if op.Type!=value.Type{t.Fatal("different actual returned producer value type")}
                if op.Op=="address"{if len(op.Places)!=1||local.PlaceRows[op.Places[0]-1].Symbol!=captures["saved"]{t.Fatal("different returned captured address")}}
                if op.Op=="zero"&&(len(op.Inputs)!=0||len(op.Places)!=0){t.Fatal("different returned typed zero")}
                last=op.Index
            }
        }
        if len(wants)!=0{t.Fatal("missing actual explicit selected return roster")}
        for _,row:=range local.Calls{if row.Declaration.ID!=cut||len(row.Inputs)!=2||len(row.Results)!=1{t.Fatalf("different actual typed local error cut %+v",row)}}
        t.Logf("selected unnamed pointer/error result: four explicit checked returns, ordinary verified map row, caller-owned abstract captures; nonvoid fragment requested=%t and no emitter/runtime/storage",tc.fragment)
    })}
}

 // The actual ordinary closure shell has two distinct same-type unnamed
 // descriptors, independently checked from source. Copied slot mutations
 // retain valid type shapes but must not substitute a different object.
func TestTypedIRSelectedLexicalUnnamedResultSlotCustody(t *testing.T){
    pack:=typedIRInstanceTestPackage(t,`package main
func Owner()func(uint16)(uint16,uint16){
  return func(v uint16)(uint16,uint16){return v,v}
}
`)
    graph,e:=buildTypedIRInstanceGraph([]*Package{pack},[]typedIRRoot{{Func:typedIRNamedFunction(t,pack,"Owner")}})
    if e!=nil{t.Fatal(e)}
    children:=graph.Closures()
    if len(children)!=1||children[0].Literal==nil{t.Fatal("missing actual checked closure")}
    c:=children[0]
    program:=&IRProgram{Packages:make([]IRPackage,2),Files:make([]IRFile,2),Types:make([]IRType,1),Symbols:make([]IRSymbol,1),IntBits:64,GoSizes:types.SizesFor("gc","amd64"),StockPaths:map[string]bool{},
        packageIDs:map[*types.Package]IRPackageID{pack.Type:1},fileIDs:map[*ast.File]IRFileID{pack.Files[0]:1},symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
    program.Packages[1]=IRPackage{ID:1,Path:pack.ImportPath,Name:pack.Name,Source:pack,Files:[]IRFileID{1}}
    program.Files[1]=IRFile{ID:1,Package:1,AST:pack.Files[0]}
    binding,e:=newTypedIRInstanceBindings(program,graph);if e!=nil{t.Fatal(e)}
    id,e:=binding.ClosureSymbol(c.ID);if e!=nil{t.Fatal(e)}
    shell,e:=binding.closureShell(c,id);if e!=nil{t.Fatal(e)}
    sig,ok:=pack.Info.TypeOf(c.Literal).(*types.Signature)
    if !ok||sig.Results().Len()!=2||len(shell.Results)!=2||len(shell.Params)!=1||shell.Results[0]==shell.Results[1]{t.Fatal("different actual ordinary same-type unnamed descriptor roster")}
    slots,e:=typedIRSelectedLiteralResultSlots(program,binding,shell,sig);if e!=nil||len(slots)!=2{t.Fatalf("actual checked result slots rejected %v",e)}
    if e=typedIRSelectedLiteralResultSlotsUnused(shell,slots);e!=nil{t.Fatal(e)}
    first,second:=shell.Results[0],shell.Results[1]
    duplicate:=program.Symbols[first];alt:=binding.addSymbol(duplicate)
    for _,tc:=range []struct{name string;rows []IRSymbolID}{
        {"duplicate",[]IRSymbolID{first,first}},
        {"swapped_same_type",[]IRSymbolID{second,first}},
        {"alternate_same_object_type",[]IRSymbolID{alt,second}},
        {"formal_same_type",[]IRSymbolID{shell.Params[0],second}},
    }{t.Run(tc.name,func(t *testing.T){
        clone:=*shell;clone.Results=tc.rows
        if _,e:=typedIRSelectedLiteralResultSlots(program,binding,&clone,sig);e==nil||!strings.Contains(e.Error(),"canonical unnamed result symbol identity"){t.Fatalf("different copied noncanonical descriptor refusal %v",e)}
    })}
    for _,tc:=range []struct{name,want string;mutate func(*IRFunction)}{
        {"local","anonymous result local storage",func(f *IRFunction){f.Locals=[]IRSymbolID{first}}},
        {"place","anonymous result place",func(f *IRFunction){f.Places=append([]IRPlace{},f.Places...);f.Places=append(f.Places,IRPlace{Symbol:first})}},
        {"operation","anonymous result operation",func(f *IRFunction){f.Blocks=append([]IRBlock{},f.Blocks...);f.Blocks[f.Entry].Instrs=[]IRInstr{{Op:IRDeclare,Symbol:first}}}},
        {"named_return","named-slot return",func(f *IRFunction){f.Blocks=append([]IRBlock{},f.Blocks...);f.Blocks[f.Entry].Term.UseResultSlots=true}},
    }{t.Run(tc.name,func(t *testing.T){
        clone:=*shell;tc.mutate(&clone)
        if e:=typedIRSelectedLiteralResultSlotsUnused(&clone,slots);e==nil||!strings.Contains(e.Error(),tc.want){t.Fatalf("different copied anonymous result storage refusal %v",e)}
    })}
}
