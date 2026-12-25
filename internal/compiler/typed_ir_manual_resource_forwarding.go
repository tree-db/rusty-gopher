package compiler

// The explicit selected v4 readonly resource may be borrowed through
// a finite acyclic chain of ordinary direct local calls. Every edge
// was already joined to the actual original checked call, original
// positional formal, and sole sampled pointer SSA/Place. This proof
// joins those edges to one actual resource owner independently of IR
// function order. It never grants an additional resource operation,
// pointer store/alias, callback, recursive borrow or retirement.

import (
	"fmt"
	"go/ast"
	"sort"
)

func(r *typedIRManualResourceUseProof) rootedForwardingSlots()(map[IRSymbolID]typedIRManualResourceSlot,map[*IRFunction]bool,error){
	fail:=func(reason string)(map[IRSymbolID]typedIRManualResourceSlot,map[*IRFunction]bool,error){
		return nil,nil,fmt.Errorf("unproved actual resource owner-rooted forwarding (%s)",reason)
	}
	if r==nil||r.program==nil||r.bindings==nil||r.bindings.Program!=r.program||r.bindings.Graph==nil||
		r.root==nil||r.root.open==nil||r.root.close==nil||r.root.slot.function==nil||
		r.root.slot.function!=r.root.open.function||r.root.slot.function!=r.root.close.function||
		r.pointerType==0{return fail("owner")}
	p:=r.program
	// The legacy resource keeps its exact explicit selected v4
	// bound; the independently selected local resource calls the
	// shared theorem only after its own explicit source/use proof.
	if p.dependencyCapsuleInput==nil||p.dependencyCapsuleInput.plan==nil||
		!p.dependencyCapsuleInput.plan.resourceBorrowDAG(){return fail("explicit-v4-owner")}
	return typedIRManualResourceRootedForwardingSlots(p,r.bindings,r.root.slot,r.pointerType,r.forwards)
}

func typedIRManualResourceRootedForwardingSlots(p *IRProgram,b *typedIRInstanceBindings,
	owner typedIRManualResourceSlot,pointerType IRTypeID,forwards []typedIRManualResourceForward)(map[IRSymbolID]typedIRManualResourceSlot,map[*IRFunction]bool,error){
	fail:=func(reason string)(map[IRSymbolID]typedIRManualResourceSlot,map[*IRFunction]bool,error){
		return nil,nil,fmt.Errorf("unproved actual resource owner-rooted forwarding (%s)",reason)
	}
	if p==nil||b==nil||b.Program!=p||b.Graph==nil||owner.function==nil||pointerType==0{return fail("owner")}
	g:=b.Graph
	if g.expanded!=len(g.instances){return fail("complete-graph")}
	checked:=func(slot typedIRManualResourceSlot,formal bool)bool{
		f:=slot.function
		if f==nil||slot.variable==nil||slot.symbol==0||int(slot.symbol)>=len(p.Symbols)||
			p.Symbols[slot.symbol].Type!=pointerType||p.Function(f.Symbol)!=f||
			f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||f.Receiver!=0||
			f.Decl==nil||f.Body==nil||f.Body!=f.Decl.Body||f.Instance==0||b.functions[f.Instance]!=f.Symbol{return false}
		x:=g.Instance(f.Instance)
		if x==nil||x.External||x.Origin==nil||x.Decl!=f.Decl||x.Package==nil||
			x.Package!=p.SourcePackage(f.Package)||x.Signature==nil||x.Signature.Recv()!=nil||
			x.Signature.Variadic()||len(x.Args)!=0{return false}
		list:=f.Locals
		if formal{list=f.Params}
		actual,ok:=typedIRManualResourceSlotFor(p,f,slot.variable,list)
		if !ok||actual!=slot{return false}
		if formal{
			n:=0
			for _,id:=range f.Params{
				if id==0||int(id)>=len(p.Symbols){return false}
				if p.Symbols[id].Type==pointerType{
					if id!=slot.symbol{return false}
					n++
				}
			}
			if n!=1{return false}
		}
		return true
	}
	if !checked(owner,false){return fail("actual-owner-local")}
	allowed:=map[IRSymbolID]typedIRManualResourceSlot{owner.symbol:owner}
	targets:=map[*IRFunction]bool{}
	byFunction:=map[*IRFunction]typedIRManualResourceSlot{owner.function:owner}
	order:=[]typedIRManualResourceSlot{owner}
	firstIncoming:=map[*IRFunction]typedIRManualResourceForward{}

	// First register all actual borrower formals. A function with
	// multiple direct incoming sites still has one exact source and IR
	// slot. No other formal/local, including the owner's slot, may
	// be installed as a borrowed destination.
	for _,edge:=range forwards{
		if edge.from.function==nil||edge.location.function!=edge.from.function||
			!checked(edge.to,true){return nil,nil,irUnsupported(edge.instruction.Span,"different actual resource forwarding source or borrowed formal")}
		if edge.to.function==owner.function{
			return nil,nil,irUnsupported(edge.instruction.Span,"resource forwarding cannot reenter the original owner")
		}
		if edge.from.function==edge.to.function{
			return nil,nil,irUnsupported(edge.instruction.Span,"recursive actual resource forwarding site")
		}
		if prior,ok:=byFunction[edge.to.function];ok{
			if prior!=edge.to{return nil,nil,irUnsupported(edge.instruction.Span,"different actual resource borrower formal in the same function")}
		}else{
			byFunction[edge.to.function]=edge.to
			order=append(order,edge.to)
			firstIncoming[edge.to.function]=edge
		}
		if prior,ok:=allowed[edge.to.symbol];ok&&prior!=edge.to{
			return nil,nil,irUnsupported(edge.instruction.Span,"different actual resource borrowed symbol")
		}
		allowed[edge.to.symbol]=edge.to
		targets[edge.to.function]=true
	}
	// Next prove every source is precisely the original owner local
	// or one of these original borrowed formals. A second local alias,
	// another handle, or an unrooted caller cannot acquire authority.
	adj:=map[*IRFunction][]*IRFunction{}
	indegree:=map[*IRFunction]int{}
	for _,edge:=range forwards{
		from,ok:=byFunction[edge.from.function]
		if !ok||from!=edge.from||allowed[edge.from.symbol]!=from||
			!checked(from,from!=owner){
			return nil,nil,irUnsupported(edge.instruction.Span,"unproved actual resource forwarding source (not owner or exact borrowed formal)")
		}
		adj[from.function]=append(adj[from.function],edge.to.function)
		indegree[edge.to.function]++
	}
	if indegree[owner.function]!=0{return fail("owner-incoming")}
	// Explicit reachability independent of source/IR discovery order.
	seen:=map[*IRFunction]bool{}
	queue:=[]*IRFunction{owner.function}
	for len(queue)>0{
		f:=queue[0];queue=queue[1:]
		if seen[f]{continue};seen[f]=true
		queue=append(queue,adj[f]...)
	}
	for _,slot:=range order{
		if !seen[slot.function]{
			edge:=firstIncoming[slot.function]
			return nil,nil,irUnsupported(edge.instruction.Span,"actual resource borrower is not reachable from the original owner")
		}
	}
	// Directed multigraph Kahn census: each actual ordinary call site
	// is an edge (including parallel legitimate sequential call sites).
	// Every borrower must become ready exactly once. A reachable cycle
	// cannot be licensed merely because it also has an owner edge.
	ready:=[]*IRFunction{owner.function}
	drained:=map[*IRFunction]bool{}
	for len(ready)>0{
		f:=ready[0];ready=ready[1:]
		if drained[f]||indegree[f]!=0{return fail("acyclic-census")}
		drained[f]=true
		for _,to:=range adj[f]{
			indegree[to]--
			if indegree[to]<0{return fail("acyclic-edge-count")}
			if indegree[to]==0{ready=append(ready,to)}
		}
	}
	for _,slot:=range order{
		if !drained[slot.function]{
			edge:=firstIncoming[slot.function]
			return nil,nil,irUnsupported(edge.instruction.Span,"cyclic actual resource owner-rooted forwarding graph")
		}
	}
	// Also refuse a concrete original call/reference cycle through
	// any resource-bearing instance, even via an ordinary helper
	// that does not receive the header (e.g. owner reentry). Unrelated
	// ordinary original cycles are not a new resource restriction.
	if err:=typedIRManualResourceOriginalReferenceCycles(p,b,order);err!=nil{return nil,nil,err}
	return allowed,targets,nil
}

type typedIRManualResourceOriginalReference struct{
	target IRInstanceID
	expression ast.Expr
}

func typedIRManualResourceOriginalReferenceCycles(p *IRProgram,b *typedIRInstanceBindings,slots []typedIRManualResourceSlot)error{
	fail:=func()error{return fmt.Errorf("different actual resource-bearing original graph reference")}
	if p==nil||b==nil||b.Program!=p||b.Graph==nil{return fail()}
	g:=b.Graph
	cache:=map[IRInstanceID][]typedIRManualResourceOriginalReference{}
	references:=func(id IRInstanceID)([]typedIRManualResourceOriginalReference,error){
		if rows,ok:=cache[id];ok{return rows,nil}
		inst:=g.Instance(id)
		refs,ok:=g.refs[id]
		if inst==nil||inst.External||!ok||refs==nil{return nil,fail()}
		rows:=[]typedIRManualResourceOriginalReference{}
		for expr,ref:=range refs{
			if expr==nil{return nil,fail()}
			if ref.Closure!=0{
				// A lexical closure/range frame is not another call
				// to the original enclosing function. Its actual
				// source references are already retained under this
				// same graph instance. Never ignore a ref to some
				// other original instance on that basis. The header
				// census below separately excludes retained capture
				// or asynchronous/deferred use of the resource.
				c:=g.Closure(ref.Closure)
				if c==nil||c.Instance!=id||ref.Origin!=nil||
					(ref.Instance!=0&&ref.Instance!=id){return nil,fail()}
				continue
			}
			// An original concrete callable reference needs both
			// its actual origin and the bound graph instance. An
			// unresolved/interface/indirect value is not guessed
			// to be a concrete original invocation.
			if ref.Instance==0||ref.Origin==nil{continue}
			target:=g.Instance(ref.Instance)
			if target==nil{return nil,fail()}
			if target.External{continue}
			if target.Origin==nil||target.Origin.Origin()!=ref.Origin.Origin(){return nil,fail()}
			rows=append(rows,typedIRManualResourceOriginalReference{target.ID,expr})
		}
		// Graph refs are a map. Retain deterministic actual source
		// ordering for a refusal, not a map traversal accident.
		sort.Slice(rows,func(i,j int)bool{
			a,b:=rows[i],rows[j]
			if a.expression.Pos()!=b.expression.Pos(){return a.expression.Pos()<b.expression.Pos()}
			if a.expression.End()!=b.expression.End(){return a.expression.End()<b.expression.End()}
			return a.target<b.target
		})
		cache[id]=rows
		return rows,nil
	}
	for _,slot:=range slots{
		if slot.function==nil||slot.function.Instance==0{return fail()}
		start:=slot.function.Instance
		seen:=map[IRInstanceID]bool{}
		queue:=[]IRInstanceID{start}
		for len(queue)>0{
			id:=queue[0];queue=queue[1:]
			if seen[id]{continue};seen[id]=true
			rows,err:=references(id);if err!=nil{return err}
			for _,row:=range rows{
				// Even a retained source reference is a potential
				// ordinary invocation, so refuse a known cycle
				// rather than infer it cannot happen at runtime.
				if row.target==start{
					return irUnsupported(p.SpanNode(row.expression),"recursive concrete original resource-bearing call/reference graph")
				}
				if !seen[row.target]{queue=append(queue,row.target)}
			}
		}
	}
	return nil
}
