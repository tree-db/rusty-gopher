package compiler

import (
	"fmt"
	"go/types"
	"strings"
)

// Ordinary normal-exit defer lowering. The original IR has already
// evaluated the callable and argument values in source order. Keep
// precisely those values in the generated function's LIFO queue. Full
// Go panic/recover/Goexit transport requires the separate unwind owner.

func(e irRustEmitter) functionHasDefer()bool{
	if e.fn==nil{return false}
	// Synthetic range callbacks register on their original lexical
	// owner's queue; only that owner runs a deferred epilogue.
	if e.fn.RangeDeferOwner!=0{return e.fn.RangeDeferOwner==e.fn.Symbol}
	for _,b:=range e.fn.Blocks[1:]{for _,i:=range b.Instrs{if i.Op==IRDefer{return true}}}
	return false
}

func(e irRustEmitter) functionNamedResults()bool{
	if e.fn==nil||len(e.fn.Results)==0{return false}
	for _,s:=range e.fn.Results{if s==0||int(s)>=len(e.p.Symbols)||e.p.Symbols[s].Name==""{return false}}
	return true
}
func(e irRustEmitter) namedResultExpression()string{
	var values []string
	for _,s:=range e.fn.Results{
		x:=e.local(s)
		if e.memoryUsesPlaces(){x+=".load()"}else{x+=".clone()"}
		values=append(values,x)
	}
	return irResultType(values)
}

func(e irRustEmitter) normalDeferredCall(i IRInstr)(string,error){
	if e.fn==nil||len(i.Results)!=0||len(i.Places)!=0{return "",irUnsupported(i.Span,"malformed captured deferred call")}
	if e.recoverPlan!=nil{
        if owner:=e.waitGroupOwner();owner!=nil{
            site:=typedIRRecoverSite{owner:e.fn,block:e.block,index:e.instructionIndex}
            if owner.sites[site].kind=="defer"{return "",irUnsupported(i.Span,"literal deferred WaitGroup is a normal-completion profile")}
        }
        return e.recoverDeferredCall(i)
    }
	// Ordinary local direct declarations and already constructed Func
	// values share the exact common call ABI. External providers and
	// interface receiver bindings require their own actual defer receipt.
	if i.Receiver==IRReceiverInterface{return "",irUnsupported(i.Span,"deferred dynamic interface method not yet lowered")}
	call:=i
	call.Op=IRCall
	if i.Callee!=0 {
		if i.Symbol!=0{return "",irUnsupported(i.Span,"deferred indirect call has a conflicting direct symbol")}
	}else{
		s,err:=e.symbolRow(i.Symbol);if err!=nil{return "",err}
		builtin:=s.Object==types.Universe.Lookup("print")||s.Object==types.Universe.Lookup("println")
		// A legal deferred mutation builtin has the same checked
		// sampled operands as its ordinary effect-only operation.
		// Render that actual memory operation inside the existing
		// LIFO closure, after the captures below have been cloned.
		// In particular copy reads the captured source backing when
		// invoked, not a snapshot of its elements at registration.
		switch s.Object{
		case types.Universe.Lookup("clear"):
			call.Op=IRClear
		case types.Universe.Lookup("copy"):
			call.Op=IRCopy
		case types.Universe.Lookup("delete"):
			call.Op=IRDelete
		}
		if call.Op!=IRCall{
			if s.Kind!=IRSymbolBuiltin||i.Instance!=0||i.Closure!=0||
				i.Receiver!=IRReceiverNone||len(i.FieldPath)!=0||i.Spread||i.Ellipsis{
				return "",irUnsupported(i.Span,"malformed captured deferred mutation builtin")
			}
			// The same memory renderer checks arity, exact slice/map
			// and key/element types, and effect-only result transport.
		}else if e.p.Function(i.Symbol)==nil&&!builtin{
			// An ordinary immediate provider receipt is not authority
			// to retain its arguments until a later function exit.
			// Admit only the same planner's actual original defer
			// receipt. The normalized call below is code generation,
			// not an invocation at registration; it is placed inside
			// the same move closure after its operands are captured.
			if e.interfaces==nil||(!e.interfaces.ownsDeferredFmt(e.fn,i)&&!e.interfaces.ownsDeferredTesting(e.fn,i)){
				return "",irUnsupported(i.Span,"deferred external call lacks its actual adapter")
			}
		}
	}
	// A stock WaitGroup's deferred bound callable is authorized only by
    // the exact original registration receipt. The resulting ordinary
    // callable invocation is staged inside this existing LIFO closure;
    // the general stock dispatcher never accepts a normalized copy.
    code,handled,err:=e.waitGroupOwner().deferredInvocation(e,i,call)
    if !handled&&err==nil{code,err=e.instruction(call)}
	if err!=nil{return "",err}
	var b strings.Builder
	b.WriteString("{\n")
	seen:=map[IRValueID]bool{}
	capture:=func(v IRValueID)error{
		if seen[v]{return nil}
		if _,err:=e.valueType(v);err!=nil{return err}
		seen[v]=true
		x:=e.value(v)
		fmt.Fprintf(&b,"let %s = %s.clone();\n",x,x)
		return nil
	}
	if i.Callee!=0{if err:=capture(i.Callee);err!=nil{return "",err}}
	for _,v:=range i.Inputs{if err:=capture(v);err!=nil{return "",err}}
	b.WriteString("go_deferred.push(Box::new(move || {\n")
	b.WriteString(code)
	b.WriteString("\n}));\n}\n")
	return b.String(),nil
}
