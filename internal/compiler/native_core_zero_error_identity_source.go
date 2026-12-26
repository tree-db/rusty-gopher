package compiler

import (
	"go/ast"
	"go/types"
)

// A zero-size pointer's equality is not a generic Ptr slot guarantee in
// Go. Separate actual private cause-only births from those exposed at an
// error/Any/Iterator boundary. This proves the ordinary source record
// path only; the final closed external renderer/data observer is still
// required before any zero-size identity may be erased.
type nativeCoreZeroCausePath struct {
	inner *ordinaryLocalErrorSite
	outer *ordinaryLocalErrorSite
	field *types.Var
	reads []*ast.CallExpr
}

type nativeCoreZeroIdentitySource struct {
	core *nativeCoreErrorDomainSource
	causes map[*ast.UnaryExpr]nativeCoreZeroCausePath
	exposed map[*ast.UnaryExpr]*ordinaryLocalErrorSite
	allCauseOnly map[*types.Named]bool
}

func nativeCoreCauseReads(p *Package, owner *ordinaryLocalErrorRecord, field *types.Var) []*ast.CallExpr {
	if p==nil || p.Info==nil || owner==nil || field==nil || !goError(field.Type()) {
		return nil
	}
	// The checked method is the only concrete record observer. The
	// cause may be invoked as error.Error, never compared, returned,
	// rendered as a general interface, or exposed through Unwrap.
	seen:=map[*ast.Ident]bool{}
	var calls []*ast.CallExpr
	for _,observer:=range owner.observers {
		if observer.kind!=ordinaryErrorObserverCause || observer.call==nil ||
			observer.fn==nil || observer.call.Ellipsis.IsValid() || len(observer.call.Args)!=0 {
			continue
		}
		sel,_:=ast.Unparen(observer.call.Fun).(*ast.SelectorExpr)
		if sel==nil {
			return nil
		}
		read,_:=ast.Unparen(sel.X).(*ast.SelectorExpr)
		if read==nil || owner.reads[read.Sel]!=field {
			continue
		}
		if seen[read.Sel] {
			return nil
		}
		seen[read.Sel]=true
		calls=append(calls,observer.call)
	}
	for id,v:=range owner.reads {
		if v==field && !seen[id] {
			return nil
		}
	}
	if len(calls)==0 {
		return nil
	}
	return calls
}

func (q *nativeCoreZeroIdentitySource) causePath(site *ordinaryLocalErrorSite) *nativeCoreZeroCausePath {
	if q==nil || q.core==nil || q.core.records==nil || site==nil || site.ptr==nil || site.owner==nil ||
		!site.owner.zero || site.owner.layout.NumFields()!=0 || !goError(site.target) {
		return nil
	}
	var found *nativeCoreZeroCausePath
	p, record:=q.core.p,q.core.records
	// The physical child is nested in precisely one retained immutable
	// record constructor, not stored in a general concrete pointer local.
	for _,outer:=range record.ordered {
		if outer==site || outer.owner==nil || outer.owner.zero ||
			!record.ownsWrapCause(p,outer.value,site.ptr) {
			continue
		}
		for i,expr:=range outer.value.Elts {
			if ast.Unparen(expr)!=site.ptr {
				continue
			}
			field:=outer.owner.layout.Field(i)
			reads:=nativeCoreCauseReads(p,outer.owner,field)
			if found!=nil || len(reads)==0 {
				return nil
			}
			found=&nativeCoreZeroCausePath{site,outer,field,reads}
		}
	}
	return found
}

func prepareNativeCoreZeroIdentitySource(core *nativeCoreErrorDomainSource) *nativeCoreZeroIdentitySource {
	if core==nil || core.records==nil || len(core.empty)==0 || core.p!=core.records.pkg {
		return nil
	}
	q:=&nativeCoreZeroIdentitySource{core:core,causes:map[*ast.UnaryExpr]nativeCoreZeroCausePath{},
		exposed:map[*ast.UnaryExpr]*ordinaryLocalErrorSite{},allCauseOnly:map[*types.Named]bool{}}
	seen:=map[*types.Named]bool{}
	for _,n:=range core.empty {
		r:=core.records.records[n]
		if r==nil || !r.zero || r.layout.NumFields()!=0 || len(r.observers)!=0 || seen[n] {
			return nil
		}
		seen[n]=true
		q.allCauseOnly[n]=true
	}
	count:=map[*types.Named]int{}
	for _,site:=range core.records.ordered {
		if site==nil || site.owner==nil || site.ptr==nil {
			return nil
		}
		n:=site.owner.named
		if !site.owner.zero {
			continue
		}
		if !seen[n] || q.causes[site.ptr].inner!=nil || q.exposed[site.ptr]!=nil {
			return nil
		}
		count[n]++
		if path:=q.causePath(site); path!=nil {
			q.causes[site.ptr]=*path
		} else {
			q.exposed[site.ptr]=site
			q.allCauseOnly[n]=false
		}
	}
	for _,n:=range core.empty {
		if count[n]==0 {
			return nil
		}
	}
	return q
}

// Exact receipt for the original private cause field and its sole kind
// of observer. This does NOT claim generic Error interface equality,
// formatter behavior or that the entire zero-sized family is closed.
func (q *nativeCoreZeroIdentitySource) ownsCauseRead(p *Package, inner *ast.UnaryExpr,
	outer *ast.CompositeLit, observer *ast.CallExpr) bool {
	if q==nil || q.core==nil || p!=q.core.p || inner==nil || outer==nil || observer==nil {
		return false
	}
	path:=q.causes[inner]
	if path.inner==nil || path.outer==nil || path.outer.value!=outer {
		return false
	}
	for _,call:=range path.reads {
		if call==observer {
			return true
		}
	}
	return false
}
