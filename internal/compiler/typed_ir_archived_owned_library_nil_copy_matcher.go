package compiler

// Match only the retained nil Copy IR in the explicit private
// original-caller compile-only library binding. The stock class asset
// and qualified memory kernel must be the exact previously observed
// Go 1.26.3 linux/amd64/v1 stock-default profile. This is not the
// executable append matcher, ordinary heap-profile grant or startup.
import "reflect"

const typedIROwnedArchiveNilCopyStockClassesSHA = "2866a9b74822af7a31ae75ad9e9307ddc76990873f58330d78e07388b44df291"
const typedIROwnedArchiveNilCopyMemorySHA = "996f4daefea2a27b565920eb9d21f172a0ae46d55a6a660c54e17841d127bd79"

func (r *typedIROwnedArchivedSingleViewIRProof) matchesEntryOnlyNilCopyAppend(library *typedIROwnedArchiveLibraryBinding,
 f *IRFunction,block IRBlockID,index int,i IRInstr,stockClasses,memory []byte)bool{
 if r==nil||r.Policy!="entry-only-disposable-source-and-ir-nil-copy-observation-not-execution"||
 r.OutsideDischarged!=0||r.CopyAppendSite==nil||library==nil||
 library.Status!="actual_compile_only_source_and_shell_binding_not_executable"||
 library.inputs==nil||library.source==nil||library.scratch==nil||library.bindings==nil||library.bindings.Graph==nil||
 library.planner==nil||library.dynamic==nil||library.dynamic.Status!="actual_provisional_dynamic_entry_cfg_bound_not_executable"||
 library.dynamic.IR==nil||library.dynamic.IR.scratch!=library.scratch||library.dynamic.IR.bindings!=library.bindings||
 library.dynamic.planner!=library.planner||library.bindings.Program!=library.scratch||
 library.planner.program!=library.scratch||library.planner.familyBindings!=library.bindings||
 library.scratch.archiveSource!=nil||library.scratch.archiveDisposableTerminal==nil||
 typedIRManualDigest(stockClasses)!=typedIROwnedArchiveNilCopyStockClassesSHA||
 typedIRManualDigest(memory)!=typedIROwnedArchiveNilCopyMemorySHA{return false}
 q:=library.bindings.Graph
 if q.selectedSourceProgram!=library.source||q.archiveCutObservation==nil||
 q.archiveCutObservation.program!=library.source||!q.archiveCutObservation.entryOnly||
 q.archiveCutObservation.startup!=nil||q.archiveCutObservation.dynamicRoots==nil||
 q.manualPlan!=nil||q.expanded!=len(q.instances)||
 library.scratch.archiveDisposableTerminal.graph!=q||
 library.scratch.archiveDisposableTerminal.selection!=q.archiveCutObservation.dynamicRoots{return false}
 if f==nil||r.appendFunction!=f||f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||f.Symbol==0||
 library.scratch.Function(f.Symbol)!=f||block==0||int(block)>=len(f.Blocks)||f.Blocks[block].ID!=block||
 index<0||index>=len(f.Blocks[block].Instrs)||r.CopyAppendSite.Instance!=f.Instance||
 r.CopyAppendSite.Block!=block||r.CopyAppendSite.Instruction!=index||r.CopyAppendSite.Span!=i.Span||
 i.Op!=IRAppend||!i.Spread||!reflect.DeepEqual(r.appendInstruction,typedIROwnedTransientCopyCloneInstruction(i))||
 !reflect.DeepEqual(r.appendInstruction,typedIROwnedTransientCopyCloneInstruction(f.Blocks[block].Instrs[index])){return false}
 selected:=0
 for _,candidate:=range library.SingleViewIR{if candidate==r{selected++}}
 if selected!=1{return false}
 inst:=q.Instance(f.Instance)
 if inst==nil||inst.External||inst.InitOwner||inst.Origin==nil||inst.Decl!=f.Decl||
 q.archiveCutObservation.seen[f.Instance]!=""{return false}
 source:=0
 for _,row:=range library.Generated{
  if row.ID==r.CopyAppendSite.Declaration&&row.origin==inst.Origin&&row.decl==f.Decl{source++}
 }
 return source==1
}
