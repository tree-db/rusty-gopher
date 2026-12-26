package compiler

// Final executable matcher only, intentionally not included in the combined
// diagnostic candidate. A combined observation is not a rendering grant.
// The final private runnable binding must independently prove the same actual
// complete source/IR graph, final selected providers/hand state, and original
// startup effect/observer disposition. Never match copied receipts or an
// arbitrary source/IR append, and keep old library/ordinary matchers separate.
import "reflect"

func (r *typedIROwnedArchivedSingleViewIRProof) matchesRunnableCombinedNilCopyAppend(binding *typedIROwnedArchivedRunnableBinding,
 p *IRProgram,b *typedIRInstanceBindings,source *IRProgram,f *IRFunction,block IRBlockID,index int,i IRInstr)bool{
 if r==nil||binding==nil||p==nil||b==nil||source==nil||f==nil||
  !typedIROwnedArchivedRunnableIRScope(binding,p,b,source)||
  !typedIROwnedArchivedRunnableOwnsSingleViewProof(binding,r)||
  r.Policy!="combined-source-and-ir-nil-copy-checked-observer-no-execution"||
  r.combinedProgram!=p||r.combinedBindings!=b||r.combinedSource!=source||
  r.OutsideEntryOnlyUnentered!=0||r.OutsideDischarged!=0||r.CopyAppendSite==nil||
  r.CopyViewSite==nil||r.appendFunction!=f||b.Program!=p||b.Graph==nil||
  f.Instance==0||r.CopyAppendSite.Instance!=f.Instance||r.CopyAppendSite.Block!=block||
  r.CopyAppendSite.Instruction!=index||r.CopyAppendSite.Span!=i.Span||
  block==0||int(block)>=len(f.Blocks)||f.Blocks[block].ID!=block||index<0||index>=len(f.Blocks[block].Instrs)||
  i.Op!=IRAppend||!i.Spread||len(i.Inputs)!=2||len(i.Results)!=1||
  !reflect.DeepEqual(r.appendInstruction,typedIROwnedTransientCopyCloneInstruction(i))||
  !reflect.DeepEqual(r.appendInstruction,typedIROwnedTransientCopyCloneInstruction(f.Blocks[block].Instrs[index])){
  return false
 }
 return true
}
