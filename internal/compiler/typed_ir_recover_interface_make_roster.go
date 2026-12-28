package compiler

import (
 "go/types"
 "reflect"
)

// A composed global descriptor transaction may coexist with a distinct
// independently checked finite ordinary interface data frame. A map
// make is not a second global descriptor or a generic exemption: only
// a real fresh checked map construction in that existing complete
// private data receipt enters this explicit exact unrelated-site roster.
type typedIRRecoverInterfaceMakeRoster struct{
 program *IRProgram
 planner *typedIRInterfacePlanner
 frames map[*IRFunction]*typedIRRecoverInterfaceFrame
 sites map[typedIRRecoverSite]IRInstr
}

func typedIRRecoverInterfaceMakeType(p *IRProgram,i IRInstr)bool{
 if p==nil||i.Op!=IRMake||i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].Go==nil{return false}
 _,ok:=types.Unalias(p.Types[i.Type].Go).Underlying().(*types.Map)
 return ok
}
func(r *typedIRRecoverInterfaceMakeRoster) matchesSite(p *IRProgram,k typedIRRecoverSite,i IRInstr)bool{
 if r==nil||r.program!=p||r.planner==nil||r.planner.program!=p||k.owner==nil||k.owner.InitOwner||
    !typedIRRecoverInterfaceMakeType(p,i)||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||
    p.Symbols[i.Symbol].Object!=types.Universe.Lookup("make")||i.Callee!=0||
    len(i.Inputs)!=0||len(i.Places)!=0||len(i.Results)!=1{return false}
 result:=i.Results[0]
 if result==0||int(result)>=len(k.owner.Values)||k.owner.Values[result].ID!=result||
    !typedIRRecoverSame(p,k.owner.Values[result].Type,i.Type){return false}
 old,ok:=r.sites[k]
 return ok&&reflect.DeepEqual(old,i)&&typedIRRecoverInterfaceFrameOperation(p,r.frames[k.owner],k,i)
}

func typedIRPrepareRecoverInterfaceMakeRoster(p *IRProgram,q *typedIRInterfacePlanner)(*typedIRRecoverInterfaceMakeRoster,bool){
 fail:=func()(*typedIRRecoverInterfaceMakeRoster,bool){return nil,false}
 if p==nil||q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p{return fail()}
 r:=&typedIRRecoverInterfaceMakeRoster{program:p,planner:q,frames:map[*IRFunction]*typedIRRecoverInterfaceFrame{},sites:map[typedIRRecoverSite]IRInstr{}}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f{return fail()}
  var actual []typedIRRecoverSite
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if typedIRRecoverInterfaceMakeType(p,i){actual=append(actual,typedIRRecoverSite{f,block.ID,j})}
  }}
  if len(actual)==0{continue}
  // This independent complete proof joins the checked original
  // single map binding, canonical initializer, storage and every
  // sampled use. Never skip a physical make on its type alone.
  data,ok:=typedIRRecoverInterfaceDataFrame(p,q,f)
  if !ok||data==nil||data.owner!=f||r.frames[f]!=nil{return fail()}
  r.frames[f]=data
  for _,k:=range actual{
   if k.owner!=f||k.block==0||int(k.block)>=len(f.Blocks)||k.index<0||k.index>=len(f.Blocks[k.block].Instrs){return fail()}
   i:=f.Blocks[k.block].Instrs[k.index]
   if _,exists:=r.sites[k];exists{return fail()}
   r.sites[k]=typedIRRecoverCopiedInstruction(i)
   if !r.matchesSite(p,k,i){return fail()}
  }
 }
 if len(r.sites)==0{return nil,true}
 return r,true
}

func(r *typedIRRecoverInterfaceMakeRoster) current(p *IRProgram)(*typedIRRecoverInterfaceMakeRoster,bool){
 if r==nil{return nil,true}
 if r.program!=p||r.planner==nil{return nil,false}
 fresh,ok:=typedIRPrepareRecoverInterfaceMakeRoster(p,r.planner)
 return fresh,ok&&fresh!=nil&&reflect.DeepEqual(r,fresh)
}

// The new combination is intentionally narrower than the existing
// single-class/transitive owner profiles. Every actual language trap
// site is directly inside a frame with its own independently proved
// original named runtime-error observation registration. No new
// replacement literal, unrelated panic, signed shift, indirect nil
// call, startup behavior, or transitive mixed-marker authority.
func typedIRRecoverMixedNamedTrapOwners(p *IRProgram,s *typedIRRecoverPlan,frames map[*IRFunction]*typedIRRecoverFrame)bool{
 if p==nil||s==nil||s.program!=p||s.sliceIndexes==nil||len(s.errorProjections)==0||
    len(s.shifts)+len(s.literals)+len(s.nilCalls)!=0||!s.errorGuardPanicsOnly(){return false}
 traps:=0
 for f,frame:=range frames{
  if f==nil||p.Function(f.Symbol)!=f||frame==nil||len(frame.nilSites)+len(frame.callNilSites)+len(frame.shiftSites)!=0{return false}
  n:=len(frame.divisionSites)+len(frame.sliceIndexSites)+len(frame.sliceViewSites)+len(frame.interfaceTrapSites)
  if n==0{continue}
  traps+=n
  if f.InitOwner||frame.defers!=1||len(frame.callbacks)!=1||s.errorProjections[frame.callbacks[0]]==nil||
     !s.errorGuardCallback(f,frame.callbacks[0]){return false}
 }
 return traps!=0
}
