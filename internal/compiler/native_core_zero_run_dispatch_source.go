package compiler

import (
	"go/ast"
	"go/types"
)

// Selected original Go source cannot introduce a hidden Run or
// RunWithContext interface dispatch in addition to the exact four
// direct call sites already prepared. Native/imported provider
// argument transport and arbitrary unsafe aliases are NOT proven by
// this source census; those remain final separate boundary owners.
type nativeCoreZeroRunDispatchSource struct {
	closure *nativeCoreZeroErrorSourceClosure
	order []*Package
}

func prepareNativeCoreZeroRunDispatchSource(q *nativeCoreZeroErrorSourceClosure,
	order []*Package) *nativeCoreZeroRunDispatchSource {
	if q==nil || q.zero==nil || q.zero.core==nil || q.zero.core.mixed==nil ||
		q.iter==nil || q.iter.unit==nil || q.iter.args==nil || q.iter.args.source==nil || q.iter.ingress==nil ||
		len(q.runSites)!=4 || !q.zero.core.mixed.matchesOrder(order) {
		return nil
	}
	p:=q.iter.unit.p
	code,query:=nativeCoreErrorScopeNamed(p,"Code"),nativeCoreErrorScopeNamed(p,"Query")
	if code==nil || query==nil {
		return nil
	}
	owners:=[]types.Type{types.NewPointer(code),types.NewPointer(query)}
	wanted:=map[*types.Func]bool{}
	for _,f:=range []*types.Func{q.iter.args.source.coreRun,q.iter.ingress.method,q.iter.queryRun,q.iter.queryContext} {
		if f==nil || wanted[f] {
			return nil
		}
		wanted[f]=true
	}
	for _,pkg:=range order {
		if pkg==nil || pkg.Info==nil || pkg.Type==nil {
			return nil
		}
		for _,file:=range pkg.Files {
			for node:=range ast.Preorder(file) {
				sel,_:=node.(*ast.SelectorExpr)
				if sel==nil {
					continue
				}
				f,_:=pkg.Info.Uses[sel.Sel].(*types.Func)
				if f!=nil && f.Pkg()!=nil && f.Pkg().Path()=="reflect" {
					// Method/MethodByName can manufacture a new
					// reflected callable; Call can invoke one without
					// a Run reference. This selected source role owns
					// none of that. Other reflect sites (actual
					// collection pointer/length, flag fields) keep
					// their separate physical provider receipts.
					switch f.Name() {
					case "Method","MethodByName","Call","CallSlice","MakeFunc":
						return nil
					}
				}
				selection:=pkg.Info.Selections[sel]
				if selection==nil || selection.Kind()==types.FieldVal || selection.Recv()==nil {
					continue
				}
				iface,_:=types.Unalias(selection.Recv()).Underlying().(*types.Interface)
				if iface==nil {
					continue
				}
				method,_:=selection.Obj().(*types.Func)
				if method==nil {
					return nil
				}
				for _,owner:=range owners {
					// Include a type-parameter constraint's method
					// set, not just ordinary interface values. We
					// reject any selected indirect route which could
					// call one of the four actual method identities.
					if !types.Implements(owner,iface) && !types.Satisfies(owner,iface) {
						continue
					}
					s:=types.NewMethodSet(owner).Lookup(method.Pkg(),method.Name())
					if s==nil {
						continue
					}
					actual,_:=s.Obj().(*types.Func)
					if wanted[actual] {
						return nil
					}
				}
			}
		}
	}
	return &nativeCoreZeroRunDispatchSource{q,append([]*Package(nil),order...)}
}

func (q *nativeCoreZeroRunDispatchSource) matchesSource(closure *nativeCoreZeroErrorSourceClosure,
	order []*Package) bool {
	if q==nil || closure==nil || q.closure!=closure || len(order)!=len(q.order) {
		return false
	}
	for i,p:=range order {
		if q.order[i]!=p {
			return false
		}
	}
	return true
}
