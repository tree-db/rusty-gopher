package compiler

// Runnable renderer fragments require the same actual combined graph
// and a distinct exact strict or observer-only active credential.
// Unentered original startup is not executed in the experiment.
import(
 "bytes"
 "fmt"
 "go/types"
 "reflect"
 "strings"
)

func (e irRustEmitter) archivedOwnedCarrierBinding()*typedIROwnedArchiveLibraryBinding{
 if e.archiveRunnable==nil{return e.archiveLibrary}
 if e.archiveLibrary!=nil{return nil}
 r:=e.archiveRunnable
 if !typedIROwnedArchivedRunnableIRScope(r,e.p,r.bindings,r.source)||e.interfaces!=r.planner{return nil}
 return r.carriers
}

func(e irRustEmitter) renderArchivedRunnableStartupCall(i IRInstr)(string,bool,error){
 r:=e.archiveRunnable
 if r==nil||i.Op!=IRCall{return "",false,nil}
 if !typedIROwnedArchivedRunnableIRScope(r,e.p,r.bindings,r.source)||e.interfaces!=r.planner||e.fn==nil{return "",true,fmt.Errorf("missing exact final runnable startup IR credential")}
 plan:=r.boolStartup
 inst:=r.bindings.Graph.Instance(i.Instance)
 var origin *types.Func
 if inst!=nil{origin=inst.Origin}
 if origin==nil&&i.Symbol!=0&&int(i.Symbol)<len(e.p.Symbols){origin,_=e.p.Symbols[i.Symbol].Object.(*types.Func)}
 if origin==nil{return "",false,nil}
 if _,ok:=plan.sourcePlan.matchOrigin(origin);!ok{return "",false,nil}
 var matched *typedIROwnedStartupBoolIRSite
 for _,site:=range plan.sites{
  if site.frame==e.fn&&site.receipt.Block==e.block&&site.receipt.Instruction==e.instructionIndex{
   if matched!=nil{return "",true,fmt.Errorf("duplicate exact runnable startup call site")};matched=site
  }
 }
 if matched==nil||matched.source.origin!=origin||!reflect.DeepEqual(matched.call,i){return "",true,fmt.Errorf("different actual selected startup bool instruction/source binding")}
 hand:=matched.receipt.Source.Hand
 var module string
 for _,row:=range r.input.spec.StartupHandModules{if row.RustFile==hand.RustFile&&row.RustSHA256==hand.RustSHA256{if module!=""{return "",true,fmt.Errorf("duplicate exact startup hand module")};module=row.Module}}
 if module==""{return "",true,fmt.Errorf("missing actual exact startup hand module")}
 code,err:=typedIROwnedStartupBoolIRFragment(e,plan,e.block,e.instructionIndex,module,hand.RustFile,r.input.startupHand[hand.RustFile])
 return code,true,err
}

func(e irRustEmitter) renderArchivedRunnableNilCopy(i IRInstr,x IRType,base string)(string,bool,error){
 r:=e.archiveRunnable
 fail:=func(detail string)(string,bool,error){return "",true,fmt.Errorf("unproved bounded runnable selected nil Copy: %s",detail)}
 if r==nil||!typedIROwnedArchivedRunnableIRScope(r,e.p,r.bindings,r.source)||r.planner!=e.interfaces||e.fn==nil||
 !i.Spread||len(i.Inputs)!=2||x.Kind!=IRTypeSlice||!e.memoryByteType(x.Elem)||len(i.Results)!=1{return fail("same final actual resource byte spread call")}
 cap:=r.input.combined.library.spec.NilCopyMaximum
 if cap<=0||cap>64*1024*1024{return fail("exact explicit bounded hand resource byte maximum")}
 tailID,ok:=e.memoryValueType(i.Inputs[1]);tail,ok2:=e.memoryShape(tailID)
 if !ok||!ok2||tail.Kind!=IRTypeSlice||tail.Elem!=x.Elem{return fail("actual byte spread tail carrier")}
 classes,err:=typedIROwnedArchiveLibraryStockClasses(r.carriers);if err!=nil||!bytes.Equal(classes,e.archiveRunnableClasses){return fail("exact actual previously qualified stock-default allocator class bytes")}
 count:=0
 for _,proof:=range r.singleView{
  if proof.matchesRunnableCombinedNilCopyAppend(r,e.p,r.bindings,r.source,e.fn,e.block,e.instructionIndex,i){count++}
 }
 if count!=1{return fail("unique exact actual combined original nil Copy append proof")}
 return fmt.Sprintf("crate::go_native_checked_nil_copy::checked_nil_copy(%s, &(%s), %di64, crate::go_native_nil_copy_classes::GO_CLASSES)",base,e.value(i.Inputs[1]),cap),true,nil
}

func(e irRustEmitter) originalRunnableGlobalSlot(row typedIROwnedArchiveLibraryGlobal)(string,error){
 r:=e.archiveRunnable
 if r==nil||!typedIROwnedArchivedRunnableIRScope(r,e.p,r.bindings,r.source)||row.Symbol==0||int(row.Symbol)>=len(e.p.Symbols){
  return "",fmt.Errorf("missing exact final actual original global slot proof")
 }
 count:=0
 for _,x:=range r.globals.Slots.Rows{if reflect.DeepEqual(x,row){count++}}
 if count!=1{return "",fmt.Errorf("different actual final global slot source row")}
 sym:=e.p.Symbols[row.Symbol];obj,ok:=sym.Object.(*types.Var)
 if !ok||!sym.Global||sym.External||sym.Type!=row.Type||typedIRArchiveDiagnosticGlobalID(obj)!=row.Source.ID{return "",fmt.Errorf("actual original checked global zero storage object")}
 rt,err:=e.rustType(row.Type);if err!=nil{return "",err}
 z,err:=e.zero(row.Type);if err!=nil{return "",err}
 if z==""{return "",fmt.Errorf("missing actual Go zero value renderer")}
 // Original Go zero storage exists before source package initializer
 // calls. The actual common generated original assignment still runs;
 // this never substitutes a sentinel, key snapshot or nonzero default.
 return fmt.Sprintf("thread_local! { pub(crate) static %s: crate::go_memory::Place<%s> = crate::go_memory::Place::new(%s); }\n",e.unqualified(row.Symbol),rt,z),nil
}

type typedIROwnedArchivedRunnableStartupRustRow struct{
 NativeIndex int `json:"native_index"`
 Package string `json:"package"`
 Kind string `json:"kind"`
 Source IRPackageID `json:"source_package,omitempty"`
 Instance IRInstanceID `json:"source_instance,omitempty"`
 Symbol IRSymbolID `json:"source_symbol,omitempty"`
 ActionIndex int `json:"stock_action_index,omitempty"`
 Start int `json:"rust_start"`
 End int `json:"rust_end"`
 SHA256 string `json:"rust_span_sha256"`
}

// Exact absolute slice of emitted Rust used to prove actual source and
// stock startup action order before original generated main. The C
// final proof independently accounts for every unselected/opaque owner;
// projected scheduler rows may not be mistaken for such a proof.
func(e irRustEmitter) writeArchivedRunnableStartup(root *strings.Builder)([]typedIROwnedArchivedRunnableStartupRustRow,error){
 r:=e.archiveRunnable
 fail:=func(reason string)([]typedIROwnedArchivedRunnableStartupRustRow,error){return nil,fmt.Errorf("unproved actual bounded original startup scheduler: %s",reason)}
 if r==nil||root==nil||!typedIROwnedArchivedRunnableIRScope(r,e.p,r.bindings,r.source)||e.interfaces!=r.planner||
 r.source.archiveSource==nil||e.interfaces.stock==nil||!e.interfaces.stock.matches(e.p,e.interfaces){return fail("same final actual combined source/effect/provider registry")}
 archive:=r.source.archiveSource
 order,err:=typedIRArchivedStartupSchedule(archive.rows);if err!=nil{return nil,err}
 actual:=r.combined.disposition.selection.full.Packages
 if len(order)!=len(actual){return fail("actual original complete native package schedule")}
 for j,path:=range order{if actual[j].Index!=j||actual[j].Package!=path{return fail("same actual original native owner order")}}
 sources:=map[string]IRPackageID{}
 for _,pkg:=range e.p.Packages[1:]{
  if pkg.ID==0||pkg.Source==nil||pkg.Source.Type==nil||e.p.packageIDs[pkg.Source.Type]!=pkg.ID||pkg.Path!=pkg.Source.Type.Path()||sources[pkg.Path]!=0{return fail("actual exact original source package owner")}
  sources[pkg.Path]=pkg.ID
 }
 selected:=map[string]typedIRSelectedListPackage{};for _,row:=range archive.rows{if row.ImportPath==""||selected[row.ImportPath].ImportPath!=""{return fail("actual unique original native selected owner")};selected[row.ImportPath]=row}
 var actions []typedIRStockStartupAction
 if r.experiment!=nil{
  if r.startup!=nil||len(r.experiment.stockActions)!=0{return fail("observer-only original opaque startup actions are not executed")}
  actions=r.experiment.stockActions
 }else{
  if r.startup==nil{return fail("missing strict exact startup action plan")}
  actions=r.startup.stockActions
 }
 expected:=e.interfaces.stock.initializationActions()
 if len(actions)!=len(expected){return fail("exact final prepared stock action set")}
 bindings:=[]typedIRArchivedActionBinding{}
 for j,action:=range actions{
  a,b:=reflect.ValueOf(action),reflect.ValueOf(expected[j])
  if !a.IsValid()||!b.IsValid()||a.Kind()!=reflect.Pointer||b.Kind()!=reflect.Pointer||a.IsNil()||b.IsNil()||a.Type()!=b.Type()||a.Pointer()!=b.Pointer(){return fail("exact prepared final stock action identity")}
  owner,err:=action.startupOwner(e.p,e.interfaces);if err!=nil{return nil,err}
  if owner==nil||!owner.Complete()||e.p.packageIDs[owner]!=0||!e.p.StockPaths[owner.Path()]{return fail("actual final canonical opaque stock action owner")}
  row:=selected[owner.Path()];stock:=e.interfaces.stock.profile.packages[owner.Path()]
  if row.ImportPath!=owner.Path()||row.Name!=owner.Name()||!row.Standard||!row.Goroot||!row.DepOnly||row.ForTest!=""||!reflect.DeepEqual(row.GoPackage,stock){return fail("actual original selected opaque stock action owner metadata")}
  bind:=typedIRArchivedActionBinding{owner:owner.Path()}
  for _,id:=range r.source.InitPackages{if action.dueFor(id){bind.due=append(bind.due,id)}}
  bindings=append(bindings,bind)
 }
 steps,err:=typedIRArchivedProjectActions(order,sources,bindings);if err!=nil{return nil,err}
 byPackage:=map[string][]typedIROwnedArchivedCombinedScheduleStep{}
 for _,step:=range r.schedule.Steps{
  switch step.Kind{
  case "candidate_original_generated_variable_initializer_owner","candidate_original_explicit_init_function":
   byPackage[step.Package]=append(byPackage[step.Package],step)
  case "opaque_original_startup_owner_unresolved","original_source_roots_unresolved_not_scheduled_or_omitted":
   // Candidate ledger only. The strict mode independently sealed
   // each original row. The observer-only experiment instead records
   // each unentered original row as NOT EXECUTED, without equivalence.
  default:return fail("unknown actual source schedule candidate step")
  }
 }
 rows:=[]typedIROwnedArchivedRunnableStartupRustRow{}
 entries:=[]IRPackageID{};seen:=map[IRSymbolID]bool{}
 appendRow:=func(step typedIRArchivedActionStep,inst IRInstanceID,sym IRSymbolID,code string)error{
  if strings.TrimSpace(code)==""||!strings.HasSuffix(code,"\n"){return fmt.Errorf("actual nonempty original startup operation code")}
  start:=root.Len();root.WriteString(code);end:=root.Len()
  rows=append(rows,typedIROwnedArchivedRunnableStartupRustRow{NativeIndex:step.NativeIndex,Package:step.Owner,Kind:step.Kind,Source:step.Source,Instance:inst,Symbol:sym,ActionIndex:step.ActionIndex,Start:start,End:end,SHA256:typedIRManualDigest([]byte(root.String()[start:end]))})
  return nil
 }
 for _,step:=range steps{
  switch step.Kind{
  case "source":
   entries=append(entries,step.Source)
   for _,selected:=range byPackage[step.Owner]{
    f:=e.p.Function(selected.Symbol)
    if selected.NativeIndex!=step.NativeIndex||selected.Symbol==0||f==nil||f.Instance!=selected.Instance||f.Package!=step.Source||seen[f.Symbol]||
     len(f.Params)!=0||len(f.Results)!=0||f.Receiver!=0{return fail("actual original generated startup frame symbol/ABI")}
    seen[f.Symbol]=true
    actual:=step;actual.Kind=selected.Kind
    if err:=appendRow(actual,f.Instance,f.Symbol,"    "+e.symbol(f.Symbol)+"();\n");err!=nil{return nil,err}
   }
  case "stock-action":
   if step.ActionIndex<0||step.ActionIndex>=len(actions){return fail("actual verified stock action index")}
   code,err:=actions[step.ActionIndex].startupCode(e);if err!=nil{return nil,err}
   if err:=appendRow(step,0,0,code);err!=nil{return nil,err}
  default:return fail("unknown final original startup schedule operation")
  }
 }
 if len(entries)!=len(r.source.InitPackages){return fail("complete original source projection")}
 for j,id:=range entries{if id!=r.source.InitPackages[j]{return fail("same original source projection order")}}
 total:=0;for _,list:=range byPackage{total+=len(list)}
 if total!=len(seen){return fail("complete actual selected original generated startup frame schedule")}
 return rows,nil
}

func(e irRustEmitter) originalRunnableMainCall()(string,error){
 r:=e.archiveRunnable
 if r==nil||!typedIROwnedArchivedRunnableIRScope(r,e.p,r.bindings,r.source)||r.combined.entry==nil{return "",fmt.Errorf("missing actual original generated main binding")}
 ids:=r.bindings.Graph.byOrigin[r.combined.entry]
 if len(ids)!=1{return "",fmt.Errorf("different actual original main concrete instance")}
 id:=ids[0];sym:=r.bindings.functions[id];f:=e.p.Function(sym);inst:=r.bindings.Graph.Instance(id)
 if sym==0||f==nil||inst==nil||inst.Origin!=r.combined.entry||inst.External||inst.InitOwner||f.InitOwner||f.Instance!=id||
 len(f.Params)!=0||len(f.Results)!=0||f.Receiver!=0||len(f.Blocks)<2{return "",fmt.Errorf("actual exact original generated main frame and ABI")}
 return "    "+e.symbol(sym)+"();\n",nil
}
