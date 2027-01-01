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
  s.owner.processStreams!=nil||!typedIRProcessExitOrdinary(p){return bad("actual sole internal flag owner")}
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
 if g.stock.osArgs!=typedIRProcessArgsVariable(g.os)||typedIRProcessExitDemand(p,g.os)||typedIRProcessArgsDemand(p,g.os){return bad("unexpected direct user process IR operation")}
 for _,row:=range p.Packages[1:]{
  src:=row.Source
  if src==nil||src.Type==nil||src.Info==nil||p.SourcePackage(row.ID)!=src{return bad("complete current source owner")}
  for _,dep:=range src.Type.Imports(){if dep==nil||dep.Path()=="os"{return bad("unexpected direct user os source import")}}
  for _,obj:=range src.Info.Uses{if obj!=nil&&obj.Pkg()==g.os{return bad("unexpected direct user os source occurrence")}}
 }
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
  s.flagBool==nil||s.flagBool.generic!=u.internalFlag||!s.flagBool.ready||u.exit||u.streams!=nil||u.independent!=nil||
  u.foldedArgs!=nil||len(u.foldedOwners)!=0||u.args==nil||u.args.internalFlag!=u.internalFlag||u.args.flagObserver!=s.flagBool||
  len(u.args.source)!=0||len(u.args.folded)!=0||len(u.args.physical)!=0{return nil,fmt.Errorf("different final private flag process backing receipt")}
 g,e:=typedIRFlagInternalProcessCandidate(s);if e!=nil{return nil,e};if g!=u.internalFlag{return nil,fmt.Errorf("different actual internal flag backing owner")}
 for _,deps:=range s.owner.standardUses{if deps[u.os]{return nil,fmt.Errorf("private flag backing cannot publish a direct os operation owner")}}
 if !s.owner.standardUses[g.source.Type][g.canonical]||!s.owner.ownsStandardImport(g.source.Type,g.console){return nil,fmt.Errorf("missing exact final flag and actual formatter owner")}
 return json.MarshalIndent(map[string]any{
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
 },"","  ")
}
