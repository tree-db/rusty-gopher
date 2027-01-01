package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"regexp"
	"strings"
)

// Keep the original pinned runtime and the landed direct-load-only
// version exact. A range step selects this additional version only
// after actual final emitted row census succeeds, never for range
// recognition alone.
const typedIRImmediateSliceRangeReadV1SHA = "0d8042aa61cf2f64632301854bef36851dc1b5e7db12ef0bfec7a55bfe1bea11"

func typedIRImmediateSliceRangeReadRuntime(direct string)(string,bool){
	if typedIRManualDigest([]byte(direct))!=typedIRImmediateSliceReadV1SHA{return "",false}
	const anchor=`impl<T: Clone + 'static> Iterator for SliceRange<T> {
`
	const addition=`// Value-only range step: retain the sampled header and advance exactly
// as Iterator::next; no borrowed reference survives the completed load.
impl<T: Clone + 'static> SliceRange<T> {
    pub fn read_next(&mut self) -> Option<(i64, T)> {
        let index = self.next;
        if index >= self.source.len() {
            return None;
        }
        self.next += 1;
        Some((index, self.source.read_value(index)))
    }
}

`
	if strings.Count(direct,anchor)!=1{return "",false}
	out:=strings.Replace(direct,anchor,addition+anchor,1)
	if typedIRManualDigest([]byte(out))!=typedIRImmediateSliceRangeReadV1SHA{return "",false}
	return out,true
}

// Rejoin the actual non-instantiated, receiverless source function and
// its one genuine checked range statement. The original descriptor
// sample is the one already produced by the actual source expression;
// no current variable value is substituted, even after an alias rebind.
func typedIRImmediateSliceRangeSource(e irRustEmitter,i,init IRInstr,source IRType) bool {
	p,f,q:=e.p,e.fn,e.interfaces
	if p==nil||p.IntBits!=64||f==nil||p.Function(f.Symbol)!=f||f.Instance==0||
		f.InitOwner||f.Closure!=0||f.Decl==nil||f.Body==nil||f.Receiver!=0||
		f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0||
		len(f.Captures)!=0||len(f.CapturedCells)!=0||
		q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||
		q.familyBindings.Program!=p||q.familyBindings.Graph==nil||i.Span.File==0||
		i.Span.File!=f.File||init.Span!=i.Span||len(init.Inputs)!=1{return false}
	b:=q.familyBindings
	pkg,inst,roots:=typedIRMethodSiteSourceRoots(b,f)
	if pkg==nil||pkg.Info==nil||inst==nil||inst.ID!=f.Instance||inst.External||
		inst.Origin==nil||inst.Signature==nil||inst.Decl!=f.Decl||
		f.Decl.Name==nil||pkg.Info.Defs[f.Decl.Name]!=inst.Origin||
		f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Symbols[f.Symbol].Object!=inst.Origin||
		b.functions[f.Instance]!=f.Symbol||len(inst.Args)!=0||
		len(roots)!=1||roots[0]!=f.Body{return false}
	sig,ok:=inst.Origin.Type().(*types.Signature)
	if !ok||(sig.TypeParams()!=nil&&sig.TypeParams().Len()!=0)||
		(sig.RecvTypeParams()!=nil&&sig.RecvTypeParams().Len()!=0){return false}
	var exact *ast.RangeStmt
	count:=0
	ast.Inspect(f.Body,func(n ast.Node)bool{
		switch x:=n.(type){
		case *ast.FuncLit:return false
		case *ast.RangeStmt:
			if b.Graph.RangeClosure(f.Instance,x)!=nil{return false}
			if p.SpanNode(x)==i.Span{exact=x;count++}
		}
		return true
	})
	if count!=1||exact==nil||exact.Key==nil||exact.Value==nil||exact.X==nil{return false}
	checked:=pkg.Info.TypeOf(exact.X)
	if checked==nil{return false}
	expr,err:=b.Graph.ActualType(f.Instance,checked)
	if err!=nil||expr==nil||!types.Identical(types.Unalias(expr),source.Go){return false}
	if _,ok:=types.Unalias(expr).(*types.Slice);!ok{return false}
	sample:=init.Inputs[0]
	return sample!=0&&int(sample)<len(f.Values)&&f.Values[sample].ID==sample&&
		f.Values[sample].Type==source.ID&&f.Values[sample].Span==p.SpanNode(exact.X)
}

func (e irRustEmitter) memoryImmediateSliceRangeRead(i IRInstr,legacy string)(string,bool){
	plan:=e.immediateSliceReads
	if plan==nil||plan.program!=e.p||plan.rangeRuntime==""||e.fn==nil||
		e.sharedPointers!=nil||e.ordinaryRegion||e.recoverPlan!=nil||
		e.fn.RangeDeferOwner!=0||e.functionHasDefer()||i.Op!=IRRangeNext||
		i.Index!=2||len(i.Inputs)!=1||len(i.Results)!=3||len(i.Places)!=0||
		i.Callee!=0||i.Symbol!=0||i.Closure!=0||i.Instance!=0||
		e.block==0||int(e.block)>=len(e.fn.Blocks)||e.fn.Blocks[e.block].ID!=e.block||
		e.instructionIndex<0||e.instructionIndex>=len(e.fn.Blocks[e.block].Instrs)||
		!reflect.DeepEqual(e.fn.Blocks[e.block].Instrs[e.instructionIndex],i){return "",false}
	iter:=i.Inputs[0]
	t,ok:=e.memoryValueType(iter)
	state,known:=e.memoryShape(t)
	source,sourceOK:=e.memoryShape(state.RangeSource)
	if !ok||!known||t!=i.Type||state.Kind!=IRTypeRangeState||!sourceOK||
		source.ID!=state.RangeSource||source.Kind!=IRTypeSlice||source.Elem!=state.RangeValue||
		e.fn.Values[iter].Span!=i.Span{return "",false}
	if _,ok:=source.Go.(*types.Slice);!ok{return "",false}
	// Complete actual iterator SSA census. Its only use is the physical
	// RangeNext above, which may execute repeatedly. It cannot escape
	// through another input, callable, select, place or terminator.
	initCount,useCount:=0,0
	var init IRInstr
	var def typedIRStaticCallablePosition
	for _,block:=range e.fn.Blocks[1:]{
		if block.ID==0{return "",false}
		for at,op:=range block.Instrs{
			if op.Op==IRMakeClosure{return "",false}
			for _,id:=range op.Results{
				if id!=iter{continue}
				produced,yes:=IRTypeID(0),false
				if len(op.Inputs)==1{produced,yes=e.memoryValueType(op.Inputs[0])}
				if op.Op!=IRRangeInit||op.Index!=2||op.Type!=t||len(op.Results)!=1||
					len(op.Places)!=0||op.Symbol!=0||op.Callee!=0||op.Instance!=0||op.Closure!=0||
					!yes||produced!=state.RangeSource{return "",false}
				initCount++;init=op;def=typedIRStaticCallablePosition{block.ID,at}
			}
			for _,id:=range op.Inputs{
				if id!=iter{continue}
				if block.ID!=e.block||at!=e.instructionIndex{return "",false}
				useCount++
			}
			if op.Callee==iter{return "",false}
			for _,c:=range op.SelectCases{if c.Channel==iter||c.Send==iter{return "",false}}
		}
		for _,id:=range block.Term.Inputs{if id==iter{return "",false}}
	}
	for _,place:=range e.fn.Places[1:]{if place.Base==iter||place.Index==iter{return "",false}}
	use:=typedIRStaticCallablePosition{e.block,e.instructionIndex}
	if initCount!=1||useCount!=1||!typedIRStaticCallableDominates(e.fn,def,use)||
		!typedIRImmediateSliceRangeSource(e,i,init,source){return "",false}
	container:="("+e.value(iter)+")"
	present:=e.value(i.Results[0])
	expect:=fmt.Sprintf("match %s.next() { Some((key, value)) => { %s = true; %s = key; %s = value; }, None => { %s = false; } }\n",
		container,present,e.value(i.Results[1]),e.value(i.Results[2]),present)
	if legacy!=expect{return "",false}
	plan.rangeUsed++
	return strings.Replace(expect,container+".next()",container+".read_next()",1),true
}

var typedIRImmediateSliceRangeReadRow=regexp.MustCompile(`(?m)^match \(t_[0-9]+\)\.read_next\(\) \{ Some\(\(key, value\)\) => \{ t_[0-9]+ = true; t_[0-9]+ = key; t_[0-9]+ = value; \}, None => \{ t_[0-9]+ = false; \} \}$`)
