package compiler

// These are advisory relationships from the exact current checked graph,
// not a proposed manifest edit or proof that a replacement will compile.
// A currently selected handwritten body still requires reachable graph
// entry. If every observed reference belongs to a body in the proposed
// replacement batch, that existing selection may become unneeded; retain
// the user's original hand source and requalify a new manifest explicitly.

import (
	"go/types"
	"sort"
)

type typedIRDiagnosticOverrideBatchRisk struct {
	ExistingOverrideID string `json:"existing_override_id"`
	ReplacingAllReferenceOwnerIDs []string `json:"replacing_all_reference_owner_ids"`
	Kind string `json:"kind"`
}

func typedIRDiagnosticManualReferenceOwners(b *typedIRInstanceBindings) map[string][]string {
	if b==nil||b.Program==nil||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances){
		return nil
	}
	p,g:=b.Program,b.Graph
	plan:=p.manualPlan
	if plan==nil||g.manualPlan!=plan||plan.program!=p||!typedIRManualProgramProfile(p) {
		return nil
	}
	spec,err:=typedIRManualDecode(plan.manifest)
	if err!=nil||spec.Schema!="go2rust-manual-adapters/v1"||len(plan.initializers)!=0||len(plan.omissions)!=0{
		return nil
	}
	// The same exact compiler-owned identity and callable provenance
	// used by the candidate selector; never infer an original reference
	// from a runtime type, signature or generated spelling.
	targets:=map[*types.Func]*typedIRInstance{}
	ids:=map[*types.Func]string{}
	frames:=map[IRInstanceID][]*IRFunction{}
	ownerIDs:=map[IRInstanceID]string{}
	for _,f:=range p.Functions {
		row,err:=typedIRDiagnosticInstanceForFunction(b,f)
		if err!=nil{return nil}
		frames[f.Instance]=append(frames[f.Instance],f)
		if f.Closure!=0{continue}
		inst:=g.Instance(f.Instance)
		if inst==nil{return nil}
		if row.ManualOwned {
			if row.Role!="function"||row.origin==nil||inst.Manual==nil||
				plan.declaration(row.origin)!=inst.Manual||targets[row.origin]!=nil{
				return nil
			}
			targets[row.origin],ids[row.origin]=inst,row.DeclarationID
		}else if row.Role=="function"&&row.ProbeEligible&&row.origin!=nil&&f.Symbol!=p.Entry{
			ownerIDs[inst.ID]=row.DeclarationID
		}
	}
	if len(targets)!=len(plan.decls)||len(targets)==0{return nil}
	bad:=map[*types.Func]bool{}
	owners:=map[*types.Func]map[string]bool{}
	parents:=map[IRFileID]typedIRDiagnosticSourceParents{}
	for _,inst:=range g.Instances(){
		if inst==nil||g.refs[inst.ID]==nil{return nil}
		for expression,ref:=range g.refs[inst.ID]{
			target:=targets[ref.Origin]
			if target==nil{continue}
			owner:=ownerIDs[inst.ID]
			span:=p.SpanNode(expression)
			if owner==""||span.File==0||int(span.File)>=len(p.Files)||
				p.Files[span.File].AST==nil||p.Files[span.File].ID!=span.File||
				p.fileIDs[p.Files[span.File].AST]!=span.File{
				bad[ref.Origin]=true
				continue
			}
			book,ok:=parents[span.File]
			if !ok{
				book=typedIRDiagnosticParents(p.Files[span.File].AST)
				parents[span.File]=book
			}
			if !typedIRDiagnosticDirectManualRef(b,inst,target,expression,ref,book,frames[inst.ID]){
				bad[ref.Origin]=true
				continue
			}
			if owners[ref.Origin]==nil{owners[ref.Origin]=map[string]bool{}}
			owners[ref.Origin][owner]=true
		}
	}
	out:=map[string][]string{}
	for origin,id:=range ids{
		if bad[origin]||len(owners[origin])==0{continue}
		for owner:=range owners[origin]{out[id]=append(out[id],owner)}
		sort.Strings(out[id])
	}
	return out
}

// Project only simultaneous replacement of the recorded owners. Unknown
// references or unrecorded owners cannot gain a positive risk assertion.
// This detects a precise one-hop hazard; it is not a complete transitive
// reachability analysis, nor proof of any candidate combination.
func typedIRDiagnosticOverrideBatchRisks(owners map[string][]string,candidates []typedIRDiagnosticOverrideCandidate) []typedIRDiagnosticOverrideBatchRisk {
	batch:=map[string]bool{}
	for _,c:=range candidates{batch[c.ID]=true}
	out:=[]typedIRDiagnosticOverrideBatchRisk{}
	for existing,refs:=range owners{
		if len(refs)==0{continue}
		all:=true
		for _,id:=range refs{if !batch[id]{all=false;break}}
		if all{
			out=append(out,typedIRDiagnosticOverrideBatchRisk{
				ExistingOverrideID:existing,
				ReplacingAllReferenceOwnerIDs:append([]string(nil),refs...),
				Kind:"all_observed_reference_owners_replaced",
			})
		}
	}
	sort.Slice(out,func(i,j int)bool{return out[i].ExistingOverrideID<out[j].ExistingOverrideID})
	return out
}
