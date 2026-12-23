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
	// Ordinary local direct declarations and already constructed Func
	// values share the exact common call ABI. External providers and
	// interface receiver bindings require their own actual defer receipt.
	if i.Receiver==IRReceiverInterface{return "",irUnsupported(i.Span,"deferred dynamic interface method not yet lowered")}
	if i.Callee!=0 {
		if i.Symbol!=0{return "",irUnsupported(i.Span,"deferred indirect call has a conflicting direct symbol")}
	}else{
		s,err:=e.symbolRow(i.Symbol);if err!=nil{return "",err}
		builtin:=s.Object==types.Universe.Lookup("print")||s.Object==types.Universe.Lookup("println")
		if e.p.Function(i.Symbol)==nil&&!builtin{return "",irUnsupported(i.Span,"deferred external call lacks its actual adapter")}
	}
	call:=i
	call.Op=IRCall
	code,err:=e.instruction(call)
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
