package compiler

import (
	"go/ast"
	"go/types"
)

// All actual CLI encoder ingress is through the existing private
// marshaler roster plus the two same-owner recursive child calls.
// The interface call at print may choose YAML or the Raw wrapper;
// retain even the conditional forwarding paths so E cannot infer
// successful encoder input simply from the nominal marshal signature.
type nativeCLIEncoderDynamicRoots struct {
	compiler *Compiler
	init *closedPackageInitPlan
	lender *nativeCLIMarshalWriterLender
	mapSource *nativeCLIEncoderMapSource
	fallbackSource *nativeCLIEncoderFallbackSource
	dynamic []nativeEncoderRootCall
	children []nativeEncoderRootCall
}

func (c *Compiler) prepareNativeCLIEncoderDynamicRoots(init *closedPackageInitPlan,lender *nativeCLIMarshalWriterLender,
	mapSource *nativeCLIEncoderMapSource,fallback *nativeCLIEncoderFallbackSource) *nativeCLIEncoderDynamicRoots {
	if c==nil || init==nil || init.stockTestOnly || lender==nil || lender.pkg==nil || lender.marshal==nil ||
		lender.drain==nil || lender.drain.p!=lender.pkg || mapSource==nil || fallback==nil ||
		mapSource.drain!=lender.drain || fallback.drain!=lender.drain ||
		mapSource.pkg!=lender.pkg || fallback.pkg!=lender.pkg ||
		!mapSource.owns(c,mapSource.pkg,mapSource.file,mapSource.spec) ||
		!fallback.owns(c,fallback.pkg,fallback.file,fallback.spec) ||
		c.selectedInitPackage(lender.pkg.Type)!=lender.pkg { return nil }
	p,d,m:=lender.pkg,lender.drain,lender.marshal
	if m.pkg!=p || len(m.calls)!=2 || m.calls[lender.out]==nil || m.calls[lender.forward]==nil ||
		m.receivers[d.owner]!=d.marshal || lender.debug==nil || lender.raw==nil { return nil }
	decl:=logicalDecl(p,d.marshal)
	if decl==nil || decl.Body==nil || len(decl.Body.List)!=4 { return nil }
	sig:=d.marshal.Type().(*types.Signature)
	_,entry:=cliDrainInit(p.Info,decl.Body.List[1])
	if entry==nil || cliDrainSelection(p,entry,sig.Recv(),d.encode)==nil ||
		len(entry.Args)!=1 || logicalID(p.Info,entry.Args[0],false)!=sig.Params().At(0) { return nil }
	out:=&nativeCLIEncoderDynamicRoots{compiler:c,init:init,lender:lender,mapSource:mapSource,fallbackSource:fallback}
	roots:=map[*ast.CallExpr]*types.Func{
		lender.out:m.method,lender.forward:m.method,lender.debug:d.marshal,lender.raw:lender.rawMethod,entry:d.encode,
	}
	if len(roots)!=5 { return nil }
	seen:=make(map[*ast.CallExpr]bool)
	seenUses:=make(map[*ast.Ident]bool)
	for i,f:=range p.Files {
		if f==nil || !c.explicitInitSelectedFile(p,i,f) { return nil }
		parents:=parentNodes(f)
		for n:=range ast.Preorder(f) {
			id,_:=n.(*ast.Ident)
			if id==nil { continue }
			fn,_:=p.Info.Uses[id].(*types.Func)
			if fn!=m.method && fn!=d.marshal && fn!=lender.rawMethod && fn!=d.encode { continue }
			call:=nativeEncoderDirectRootCall(p,parents,id,fn)
			if call==nil || len(call.Args)==0 { return nil }
			seenUses[id]=true
			row:=nativeEncoderRootCall{p,f,fn,call,call.Args[0]}
			if expected:=roots[call];expected!=nil {
				if expected!=fn || seen[call] { return nil }
				seen[call]=true
				out.dynamic=append(out.dynamic,row)
				continue
			}
			if fn!=d.encode || !nativeEncoderRecursiveChildForOwner(p,d.owner,mapSource.snapshot,parents,call) {
				return nil
			}
			out.children=append(out.children,row)
		}
	}
	for id,obj:=range p.Info.Uses {
		if (obj==m.method || obj==d.marshal || obj==lender.rawMethod || obj==d.encode) && !seenUses[id] { return nil }
	}
	if len(seen)!=len(roots) || len(out.children)!=2 || len(out.dynamic)!=5 { return nil }
	return out
}
