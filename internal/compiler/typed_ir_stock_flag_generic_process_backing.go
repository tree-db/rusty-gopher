package compiler

// Unsealed, predecessor-gated internal flag process backing helpers.
// The planned generic flag provider variant and explicit internalFlag
// fields do not yet exist in production. Never integrate or invoke this
// draft independently of the actual common source owner and review.
import (
 "encoding/json"
 "fmt"
 "go/ast"
 "go/types"
)

// A transitive stock package alone is never authority. Only the same
// prepared finite generic flag original source/physical nomination may
// request the private process argument backing. This initial independent
// path has zero direct os source import, source occurrence or IR demand.
func typedIRFlagInternalProcessCandidate(s *preparedTypedIRStock)(*flagCommandSourcePlan,error){
 if s==nil||s.flagBool==nil||s.flagBool.generic==nil{return nil,nil}
 bad:=func(detail string)(*flagCommandSourcePlan,error){return nil,fmt.Errorf("unproved private generic flag process backing: %s",detail)}
 r:=s.flagBool;g:=r.generic;p:=s.program
 if p==nil||s.owner==nil||s.bindings==nil||s.profile==nil||s.owner.program!=p||s.bindings.Program!=p||
  r.transaction!=s||r.plan!=nil||g.self!=g||g.p!=p||g.b!=s.bindings||
  g.source==nil||g.source.Type==nil||g.canonical==nil||g.os==nil||g.console==nil||
  !typedIRProcessExitOrdinary(p){return bad("actual sole internal flag owner")}
 if e:=g.revalidate();e!=nil{return nil,e}
 canonical,e:=s.owner.actualStockPackage("flag");if e!=nil||canonical!=g.canonical{return bad("actual flag export graph owner")}
 osPkg,e:=s.owner.actualStockPackage("os");if e!=nil||osPkg!=g.os{return bad("actual os export graph owner")}
 fmtPkg,e:=s.owner.actualStockPackage("fmt");if e!=nil||fmtPkg!=g.console{return bad("actual fmt export graph owner")}
 for path,want:=range map[string]*types.Package{"flag":g.canonical,"os":g.os,"fmt":g.console}{
  actual,e:=typedIRFlagBoundaryCanonicalStock(p,path);if e!=nil||actual!=want{return bad("actual selected stock export owner "+path)}
 }
 directFlag:=0
 for _,dep:=range g.source.Type.Imports(){if dep==g.canonical{directFlag++}}
 if directFlag!=1{return bad("actual source flag import")}
 actualEdge:=0
 for _,dep:=range g.canonical.Imports(){if dep==g.os{actualEdge++}}
 meta,e:=typedIRPrivateInitActualStockMetadata(s.profile,"flag","flag")
 if e!=nil||actualEdge!=1||len(meta.ImportMap)!=0||!typedIRProcessExitContainsOnce(meta.Imports,"os"){return bad("actual selected flag to os dependency")}
 paired,e:=typedIRFlagLogPairedNomination(s,g);if e!=nil{return nil,e}
 if g.stock.osArgs!=typedIRProcessArgsVariable(g.os)||typedIRProcessExitDemand(p,g.os)!=(paired!=nil)||typedIRProcessArgsDemand(p,g.os){return bad("unexpected direct user process IR operation")}
 if _,e:=typedIRFlagGenericDirectStreamRole(s,g);e!=nil{return nil,e}
 direct,e:=typedIRProcessArgsSourceFor(s,g.os)
 if e!=nil{return nil,e};if direct!=nil{return bad("unexpected direct evaluated or folded Args source")}
 return g,nil
}

// Preserve the existing direct checkedPhysical method's mandatory
// nonempty physical observation requirement. An explicit private role
// is prepared from exact zero source/IR demand and the same authentic
// selected stock Args observer/heap/source proof, never by relaxing it.
func prepareTypedIRFlagInternalArgs(s *preparedTypedIRStock,target,console *types.Package,want *flagCommandSourcePlan)(*typedIRProcessArgs,error){
 g,e:=typedIRFlagInternalProcessCandidate(s)
 if e!=nil{return nil,e}
 if g==nil||g!=want||target!=g.os||console!=g.console{return nil,fmt.Errorf("different actual private flag Args owner")}
 q:=&typedIRProcessArgs{transaction:s,flagObserver:s.flagBool,internalFlag:g,variable:g.stock.osArgs,
  allowed:map[*ast.Ident]bool{},source:map[ast.Expr]*Package{},folded:map[ast.Expr]typedIRProcessArgsFolded{},
  spans:map[IRSpan]ast.Expr{},physical:map[*IRFunction]map[IRPlaceID]typedIRProcessArgsSite{}}
 if e=q.checkedSource();e!=nil{return nil,e}
 if len(q.allowed)!=0||len(q.source)!=0||len(q.folded)!=0||len(q.spans)!=0||len(q.physical)!=0{return nil,fmt.Errorf("different actual zero direct Args source/physical roster")}
 if q.root,q.classes,q.proof,e=authenticateTypedIRProcessArgs(s);e!=nil{return nil,e}
 if q.root==""||q.classes==""||q.proof==""{return nil,fmt.Errorf("missing actual private flag Args source/heap backing")}
 return q,nil
}

// Called at FINAL process receipt consumption after the existing exact
// same flag startup provider is ready. No fake source standardUses or
// user os operation is published. The existing single Args asset stays
// the only backing writer; direct v1/v2/v3 receipts remain unchanged.
func(u *typedIRProcessExitProvider) internalFlagReceipt(s *preparedTypedIRStock)([]byte,error){
 if u==nil||u.internalFlag==nil||u.transaction!=s||s==nil||s.owner==nil||s.owner.stock!=s||
  s.flagBool==nil||s.flagBool.generic!=u.internalFlag||!s.flagBool.ready||u.exit!=typedIRFlagLogPairedExit(s,u.internalFlag)||u.independent!=nil||
  u.foldedArgs!=nil||len(u.foldedOwners)!=0||u.args==nil||u.args.internalFlag!=u.internalFlag||u.args.flagObserver!=s.flagBool||
  len(u.args.source)!=0||len(u.args.folded)!=0||len(u.args.physical)!=0{return nil,fmt.Errorf("different final private flag process backing receipt")}
 g,e:=typedIRFlagInternalProcessCandidate(s);if e!=nil{return nil,e};if g!=u.internalFlag{return nil,fmt.Errorf("different actual internal flag backing owner")}
 streams,e:=typedIRFlagGenericDirectStreamRole(s,g);if e!=nil{return nil,e};if streams!=u.streams{return nil,fmt.Errorf("different actual direct stream and private flag role")}
 if streams!=nil{if e:=streams.revalidate(s);e!=nil{return nil,e}}
 if !s.owner.standardUses[g.source.Type][g.canonical]||!s.owner.ownsStandardImport(g.source.Type,g.console){return nil,fmt.Errorf("missing exact final flag and actual formatter owner")}
 receipt:=map[string]any{
  "schema":"go2rust-ordinary-flag-private-process-backing/v1",
  "operations":[]string{},
  "internal_flag_owner":g.source.Type.Path(),
  "startup":"actual_flag_to_os_private_backing_with_existing_iter_due",
  "selected_source_hook_census_sha256":u.sourceProof,
  "args_source_heap_census_sha256":u.args.proof,
  "args_actual_checked_source_sites":0,
  "args_actual_folded_source_sites":0,
  "args_actual_physical_loads":0,
  "args_storage":"shared_process_slice_raw_unix_bytes_authenticated_escaping_append_capacity",
  "private_parse_effect":"canonical_flag_Parse_ExitOnError_inherited_writable_stderr",
  "direct_user_os_owner":false,
 }
 if streams!=nil{
  receipt["schema"]="go2rust-ordinary-flag-private-backing-with-inherited-streams/v1"
  receipt["operations"]=[]string{"fmt.Fprintf(inherited standard stream)"}
  receipt["direct_user_os_owner"]=true
  receipt["inherited_stream_owners"]=streams.ownerNames()
  receipt["stream_sites"]=len(streams.sites)
  receipt["stream_descriptor_source_pins"]=typedIRProcessStreamDescriptorReceiptPins()
 }
 if u.exit{receipt["schema"]="go2rust-ordinary-flag-private-backing-with-exit-stream-log/v1";receipt["operations"]=[]string{"os.Exit(int)","fmt.Fprintf(inherited standard stream)"};receipt["direct_user_os_owner"]=true;receipt["exit_status"]="linux_amd64_int32_process_exit"}
 return json.MarshalIndent(receipt,"","  ")
}

// Private backing does not confer any user os authority. If there is a
// separately prepared stream owner, consume its exact checked source and
// physical roster; all other direct os observations remain unsupported.
func typedIRFlagGenericDirectStreamRole(s *preparedTypedIRStock,g *flagCommandSourcePlan)(*typedIRProcessStreams,error){
 bad:=func(detail string)(*typedIRProcessStreams,error){return nil,fmt.Errorf("unproved generic flag direct stream role: %s",detail)}
 if s==nil||s.owner==nil||g==nil||g.self!=g||s.program!=g.p||s.bindings!=g.b{return bad("different actual transaction")}
 p:=s.program;r:=s.owner.processStreams
 paired,e:=typedIRFlagLogPairedNomination(s,g);if e!=nil{return nil,e}
 if r!=nil{
  if g.usage==nil||r.self!=r||r.q!=s.owner||r.b!=s.bindings||r.os!=g.os||r.fmt!=g.console||
    (r.stock!=nil&&r.stock!=s)||len(r.sites)==0{return bad("different actual independent inherited stream owner")}
  if e:=r.revalidateGeometry();e!=nil{return nil,e}
  for _,site:=range r.sites{
   if site.source.source==nil||site.format==nil||!s.owner.ownsStandardImport(site.source.source.Type,g.os)||!s.owner.ownsStandardImport(site.source.source.Type,g.console){return bad("missing actual independent stream format and source owner")}
  }
 }
 for _,row:=range p.Packages[1:]{
  src:=row.Source
  if src==nil||src.Type==nil||src.Info==nil||p.SourcePackage(row.ID)!=src{return bad("complete current source owner")}
  for _,dep:=range src.Type.Imports(){
   if dep==nil{return bad("missing actual dependency")}
   if dep.Path()=="os"&&(r==nil||dep!=g.os||!s.owner.ownsStandardImport(src.Type,dep)){return bad("unproved direct user os source import")}
  }
  for id,obj:=range src.Info.Uses{if obj!=nil&&obj.Pkg()==g.os&&(r==nil||!r.allowed[id])&&(paired==nil||!paired.ownsExitSource(src,id)){return bad("unexpected direct user os source occurrence")}}
 }
 return r,nil
}
