package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type nativeRecursiveHeaderKind uint8

const (
	nativeRecursiveArray nativeRecursiveHeaderKind=iota+1
	nativeRecursiveObject
	nativeRecursiveMixed
	nativeRecursiveFixed
)

// Keep named slice/map aliases and fixed internal words distinct.
// Their element type can be Any, but that is not a Data authorization.
func nativeRecursiveHeader(t types.Type)(nativeRecursiveHeaderKind,bool) {
	if t==nil {
		return 0,false
	}
	t=types.Unalias(t)
	_,named:=t.(*types.Named)
	switch x:=t.Underlying().(type) {
	case *types.Slice:
		if exactRecursiveEmptyInterface(x.Elem()) {
			return nativeRecursiveArray,named
		}
	case *types.Map:
		if exactRecursiveEmptyInterface(x.Elem()) {
			if types.Identical(x.Key(),types.Typ[types.String]) {
				return nativeRecursiveObject,named
			}
			// In particular the real mixed YAML map is not a normal
			// string-keyed object. Its provider must own its keys too.
			return nativeRecursiveMixed,named
		}
	case *types.Array:
		if exactRecursiveEmptyInterface(x.Elem()) {
			return nativeRecursiveFixed,named
		}
	}
	return 0,false
}

type nativeRecursiveChildKind uint8

const (
	nativeRecursiveLiteralChild nativeRecursiveChildKind=iota+1
	nativeRecursiveZeroChild
	nativeRecursiveElementStore
	nativeRecursiveRangeStore
	nativeRecursiveAppendChild
	nativeRecursiveCopyChild
	nativeRecursiveVariadicChild
	nativeRecursiveRemoveChild
	nativeRecursiveMixedKey
)

type nativeRecursiveHeaderSite struct {
	p *Package
	file *ast.File
	expr ast.Expr
	t types.Type
	kind nativeRecursiveHeaderKind
	named bool
}

type nativeRecursiveChildSite struct {
	p *Package
	file *ast.File
	node ast.Node
	header,source ast.Expr
	t types.Type
	// A tuple source contributes exactly this original component.
	// Minus one denotes an ordinary scalar expression, a bulk
	// header, or a synthetic zero-initialization.
	component int
	kind nativeRecursiveChildKind
	bulk bool
}

// The selected command's recursive data source inventory is independent
// of its ABI metadata. A genuine completed owner must account for every
// header, mutable alias/effect, site and foreign origin before it can
// give the core Writer (or VM reflection) a recursive invariant.
type nativeRecursiveCollectionSource struct {
	c *Compiler
	init *closedPackageInitPlan
	order []*Package
	headers map[ast.Expr]nativeRecursiveHeaderSite
	children []nativeRecursiveChildSite
	// Even calls not returning collections may mutate a retained
	// collection through Any, a pointer, receiver or captured value.
	// All calls are retained in this inventory; later actual effect
	// proof must account for genuine direct, delayed and indirect use.
	calls map[*ast.CallExpr]*Package
	addresses map[*ast.UnaryExpr]*Package
	ranges map[*types.Var]ast.Expr
	mutated map[*types.Var]bool
}

func prepareNativeRecursiveCollectionSource(c *Compiler,init *closedPackageInitPlan,
	order []*Package) *nativeRecursiveCollectionSource {
	if c==nil || init==nil || init.stockTestOnly || c.closedPackageInit!=nil && c.closedPackageInit!=init ||
		len(order)==0 || len(order)!=len(c.pkgs) {
		return nil
	}
	q:=&nativeRecursiveCollectionSource{c:c,init:init,order:append([]*Package(nil),order...),
		headers:map[ast.Expr]nativeRecursiveHeaderSite{},calls:map[*ast.CallExpr]*Package{},
		addresses:map[*ast.UnaryExpr]*Package{},ranges:map[*types.Var]ast.Expr{},mutated:map[*types.Var]bool{}}
	seen:=map[*Package]bool{}
	for _,p:=range order {
		if p==nil || p.Info==nil || p.Type==nil || seen[p] || c.pkgs[p.ImportPath]!=p ||
			p.ForTest!="" || c.testOnly[p.ImportPath] || len(p.Files)==0 || len(p.Files)!=len(p.GoFiles) {
			return nil
		}
		seen[p]=true
		for i,file:=range p.Files {
			if file==nil || strings.HasSuffix(p.GoFiles[i],"_test.go") || !c.explicitInitSelectedFile(p,i,file) ||
				!q.collectFile(p,file) {
				return nil
			}
		}
	}
	return q
}

func (q *nativeRecursiveCollectionSource) add(p *Package,file *ast.File,node ast.Node,
	header,source ast.Expr,t types.Type,component int,kind nativeRecursiveChildKind,bulk bool) {
	q.children=append(q.children,nativeRecursiveChildSite{p,file,node,header,source,t,component,kind,bulk})
}

func (q *nativeRecursiveCollectionSource) builtin(p *Package,call *ast.CallExpr,n string)bool {
	id,_:=ast.Unparen(call.Fun).(*ast.Ident)
	return id!=nil && p.Info.ObjectOf(id)==types.Universe.Lookup(n)
}

func (q *nativeRecursiveCollectionSource) setVar(p *Package,x ast.Expr) {
	if id,yes:=ast.Unparen(x).(*ast.Ident);yes {
		if v,yes:=p.Info.Uses[id].(*types.Var);yes {
			q.mutated[v]=true
		}
	}
}

func (q *nativeRecursiveCollectionSource) elementTarget(p *Package,x ast.Expr) *ast.IndexExpr {
	index,_:=ast.Unparen(x).(*ast.IndexExpr)
	if index==nil {
		return nil
	}
	k,_:=nativeRecursiveHeader(p.Info.TypeOf(index.X))
	if k==0 {
		return nil
	}
	return index
}

func (q *nativeRecursiveCollectionSource) assignment(p *Package,file *ast.File,a *ast.AssignStmt)bool {
	for i,lhs:=range a.Lhs {
		q.setVar(p,lhs)
		index:=q.elementTarget(p,lhs)
		if index==nil {
			continue
		}
		if a.Tok!=token.ASSIGN || len(a.Rhs)==0 {
			return false
		}
		src,component:=ast.Expr(nil),-1
		var t types.Type
		if len(a.Lhs)==len(a.Rhs) {
			src=a.Rhs[i]
			t=p.Info.TypeOf(src)
		} else if len(a.Rhs)==1 {
			src=a.Rhs[0]
			tuple,_:=p.Info.TypeOf(src).(*types.Tuple)
			if tuple==nil || tuple.Len()!=len(a.Lhs) {
				return false
			}
			component,t=i,tuple.At(i).Type()
		}
		if src==nil || t==nil {
			return false
		}
		q.add(p,file,a,index.X,src,t,component,nativeRecursiveElementStore,false)
		k,_:=nativeRecursiveHeader(p.Info.TypeOf(index.X))
		if k==nativeRecursiveMixed {
			q.add(p,file,a,index.X,index.Index,p.Info.TypeOf(index.Index),-1,nativeRecursiveMixedKey,false)
		}
	}
	return true
}

func (q *nativeRecursiveCollectionSource) literal(p *Package,file *ast.File,lit *ast.CompositeLit)bool {
	k,_:=nativeRecursiveHeader(p.Info.TypeOf(lit))
	if k==0 {
		return true
	}
	// A keyed/sparse array or slice can initialize omitted positions;
	// a full unkeyed literal does not manufacture a nil child.
	sparse:=false
	if k==nativeRecursiveArray || k==nativeRecursiveFixed {
		for _,elt:=range lit.Elts {
			if _,keyed:=elt.(*ast.KeyValueExpr);keyed {
				sparse=true
			}
		}
		if a,yes:=types.Unalias(p.Info.TypeOf(lit)).Underlying().(*types.Array);yes && int64(len(lit.Elts))<a.Len() {
			sparse=true
		}
	}
	if sparse {
		q.add(p,file,lit,lit,nil,types.Typ[types.UntypedNil],-1,nativeRecursiveZeroChild,false)
	}
	for _,elt:=range lit.Elts {
		value:=elt
		pair,_:=elt.(*ast.KeyValueExpr)
		if pair!=nil {
			value=pair.Value
		} else if k==nativeRecursiveObject || k==nativeRecursiveMixed {
			return false
		}
		t:=p.Info.TypeOf(value)
		if t==nil {
			return false
		}
		q.add(p,file,lit,lit,value,t,-1,nativeRecursiveLiteralChild,false)
		if k==nativeRecursiveMixed {
			q.add(p,file,lit,lit,pair.Key,p.Info.TypeOf(pair.Key),-1,nativeRecursiveMixedKey,false)
		}
	}
	return true
}

func (q *nativeRecursiveCollectionSource) call(p *Package,file *ast.File,call *ast.CallExpr)bool {
	q.calls[call]=p
	info:=p.Info
	if q.builtin(p,call,"make") && len(call.Args)>0 {
		k,_:=nativeRecursiveHeader(info.TypeOf(call))
		if k==nativeRecursiveArray {
			q.add(p,file,call,call,nil,types.Typ[types.UntypedNil],-1,nativeRecursiveZeroChild,false)
		}
		return true
	}
	if len(call.Args)>0 {
		head:=call.Args[0]
		k,_:=nativeRecursiveHeader(info.TypeOf(head))
		if k!=0 {
			if q.builtin(p,call,"append") {
				if k!=nativeRecursiveArray {
					return false
				}
				if call.Ellipsis.IsValid() {
					if len(call.Args)!=2 {
						return false
					}
					src:=call.Args[1]
					q.add(p,file,call,head,src,info.TypeOf(src),-1,nativeRecursiveCopyChild,true)
				} else {
					for _,src:=range call.Args[1:] {
						q.add(p,file,call,head,src,info.TypeOf(src),-1,nativeRecursiveAppendChild,false)
					}
				}
				return true
			}
			if q.builtin(p,call,"copy") {
				if len(call.Args)!=2 || k!=nativeRecursiveArray {
					return false
				}
				src:=call.Args[1]
				q.add(p,file,call,head,src,info.TypeOf(src),-1,nativeRecursiveCopyChild,true)
				return true
			}
			if q.builtin(p,call,"delete") || q.builtin(p,call,"clear") {
				q.add(p,file,call,head,nil,nil,-1,nativeRecursiveRemoveChild,false)
				return true
			}
		}
	}
	// Real Go variadic Any creates an implicit ordinary slice header.
	// A fmt packet, callback scratch array or returned Iter may require
	// different custody. Keep its exact call argument positions; do
	// not label it user Data just because its static type is []any.
	if info.Types[call.Fun].IsType() {
		return true
	}
	t:=info.TypeOf(call.Fun)
	if t==nil {
		return true
	}
	sig,_:=t.Underlying().(*types.Signature)
	if sig==nil || !sig.Variadic() || sig.Params().Len()==0 {
		return true
	}
	last:=sig.Params().At(sig.Params().Len()-1).Type()
	k,_:=nativeRecursiveHeader(last)
	if k!=nativeRecursiveArray {
		return true
	}
	fixed:=sig.Params().Len()-1
	if len(call.Args)==1 && !call.Ellipsis.IsValid() {
		if tuple,yes:=info.TypeOf(call.Args[0]).(*types.Tuple);yes {
			if tuple.Len()<fixed {
				return false
			}
			for i:=fixed;i<tuple.Len();i++ {
				q.add(p,file,call,nil,call.Args[0],tuple.At(i).Type(),i,nativeRecursiveVariadicChild,false)
			}
			if tuple.Len()==fixed {
				q.add(p,file,call,nil,nil,types.Typ[types.UntypedNil],-1,nativeRecursiveVariadicChild,false)
			}
			return true
		}
	}
	if len(call.Args)<fixed {
		return false
	}
	for _,src:=range call.Args[fixed:] {
		q.add(p,file,call,nil,src,info.TypeOf(src),-1,nativeRecursiveVariadicChild,call.Ellipsis.IsValid())
	}
	// Zero variadic arguments supply the true nil slice header.
	if len(call.Args)==fixed {
		q.add(p,file,call,nil,nil,types.Typ[types.UntypedNil],-1,nativeRecursiveVariadicChild,false)
	}
	return true
}

func (q *nativeRecursiveCollectionSource) collectFile(p *Package,file *ast.File)bool {
	info:=p.Info
	for node:=range ast.Preorder(file) {
		if expr,yes:=node.(ast.Expr);yes && info.Types[expr].IsValue() {
			t:=info.TypeOf(expr)
			k,named:=nativeRecursiveHeader(t)
			if k!=0 {
				if _,duplicate:=q.headers[expr];duplicate {
					return false
				}
				q.headers[expr]=nativeRecursiveHeaderSite{p,file,expr,t,k,named}
			}
		}
		switch n:=node.(type) {
		case *ast.CompositeLit:
			if !q.literal(p,file,n) {
				return false
			}
		case *ast.AssignStmt:
			if !q.assignment(p,file,n) {
				return false
			}
		case *ast.RangeStmt:
			if n.Tok==token.ASSIGN {
				for i,x:=range []ast.Expr{n.Key,n.Value} {
					if x==nil {
						continue
					}
					q.setVar(p,x)
					if dest:=q.elementTarget(p,x);dest!=nil {
						q.add(p,file,n,dest.X,n.X,info.TypeOf(x),i,nativeRecursiveRangeStore,false)
						if k,_:=nativeRecursiveHeader(info.TypeOf(dest.X));k==nativeRecursiveMixed {
							q.add(p,file,n,dest.X,dest.Index,info.TypeOf(dest.Index),-1,nativeRecursiveMixedKey,false)
						}
					}
				}
			} else if n.Tok==token.DEFINE && n.Value!=nil {
				kind,_:=nativeRecursiveHeader(info.TypeOf(n.X))
				if kind!=0 {
					if v:=ordinaryKeysDefined(info,n.Value);v!=nil && exactRecursiveEmptyInterface(v.Type()) {
						q.ranges[v]=n.X
					}
				}
			}
		case *ast.IncDecStmt:
			q.setVar(p,n.X)
		case *ast.UnaryExpr:
			if n.Op==token.AND {
				// Pointer aliases can write outside the visible indexing
				// syntax; retain every actual address, even a non-Any
				// aggregate which might contain a recursive header.
				q.addresses[n]=p
				q.setVar(p,n.X)
			}
		case *ast.CallExpr:
			if !q.call(p,file,n) {
				return false
			}
		}
	}
	return true
}

// A small independent portion of the family equation: concrete births,
// known nil/zero, and reads of existing child elements. A recursion edge
// carries the exact original header, never a guessed dynamic type.
// All other Any/nominal-interface/tuple or mutable alias sources stay
// obligations. No claim is made yet that this header is ordinary Data.
type nativeRecursiveChildOrigin struct {
	site nativeRecursiveChildSite
	concrete types.Type
	nilValue bool
	transfer ast.Expr
	unresolved bool
}

func (q *nativeRecursiveCollectionSource) childOrigins()[]nativeRecursiveChildOrigin {
	if q==nil {
		return nil
	}
	var out []nativeRecursiveChildOrigin
	for _,site:=range q.children {
		r:=nativeRecursiveChildOrigin{site:site}
		switch {
		case site.kind==nativeRecursiveRemoveChild:
			// No child enters the family.
		case site.kind==nativeRecursiveZeroChild || site.t==types.Typ[types.UntypedNil]:
			r.nilValue=true
		case site.bulk:
			if h,yes:=q.headers[site.source];yes && h.kind==nativeRecursiveArray {
				r.transfer=site.source
			} else {
				r.unresolved=true
			}
		case site.kind==nativeRecursiveRangeStore || site.source==nil || site.t==nil:
			r.unresolved=true
		default:
			t:=types.Default(site.t)
			if t==nil {
				r.unresolved=true
			} else if _,iface:=types.Unalias(t).Underlying().(*types.Interface);!iface {
				// Keep even an unsupported concrete type in the
				// candidate set. The actual carrier must decide it.
				r.concrete=t
			} else if site.component<0 {
				switch x:=ast.Unparen(site.source).(type) {
				case *ast.IndexExpr:
					if h,yes:=q.headers[x.X];yes && h.kind!=nativeRecursiveFixed {
						r.transfer=x.X
					}
				case *ast.Ident:
					if v,_:=site.p.Info.ObjectOf(x).(*types.Var);v!=nil && !q.mutated[v] {
						r.transfer=q.ranges[v]
					}
				case *ast.CallExpr:
					if site.p.Info.Types[x.Fun].IsType() && len(x.Args)==1 && !x.Ellipsis.IsValid() &&
						exactRecursiveEmptyInterface(site.p.Info.TypeOf(x)) {
						t:=site.p.Info.TypeOf(x.Args[0])
						if t==types.Typ[types.UntypedNil] {
							r.nilValue=true
						} else if t!=nil {
							if _,iface:=types.Unalias(t).Underlying().(*types.Interface);!iface {
								r.concrete=types.Default(t)
							}
						}
					}
				}
				r.unresolved=r.transfer==nil && r.concrete==nil && !r.nilValue
			} else {
				r.unresolved=true
			}
		}
		out=append(out,r)
	}
	return out
}
