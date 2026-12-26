package compiler

import (
	"fmt"
	"strings"
	"go/ast"
	"go/token"
	"go/types"
	"sort"
)

// The remaining ordinary record family is selected from the same core
// type scope, excluding exact already-owned mixed, index and parser
// errors. The resulting partition is not a dynamic external-error proof.
type nativeCoreErrorDomainSource struct {
	p *Package
	records *ordinaryLocalErrorRecords
	index *nativeVMIndexErrorSource
	mixed *nativeVMTryErrorSource
	parse *nativeCoreParserError
	moduleQuery *nativeModuleQueryParseError
	moduleJSON *nativeCoreModuleJSONError
	special map[*types.Named]bool
	preview, typePreview, newIter *types.Func
	iter *types.Named
	missingFunc *types.Named
	missingArity *ast.CallExpr
	empty []*types.Named
}

func nativeCoreErrorScopeNamed(p *Package, name string) *types.Named {
	if p == nil || p.Type == nil {
		return nil
	}
	o, _ := p.Type.Scope().Lookup(name).(*types.TypeName)
	if o == nil {
		return nil
	}
	n, _ := types.Unalias(o.Type()).(*types.Named)
	if n == nil || n.Obj() != o {
		return nil
	}
	return n
}

func nativeCoreErrorScopeFunc(p *Package, name string) *types.Func {
	if p == nil || p.Type == nil {
		return nil
	}
	f, _ := p.Type.Scope().Lookup(name).(*types.Func)
	return f
}

func nativeCoreErrorField(p *Package, x ast.Expr, field *types.Var, receiverType types.Type) *ast.SelectorExpr {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil || field == nil || !types.Identical(p.Info.TypeOf(s.X), receiverType) {
		return nil
	}
	m := p.Info.Selections[s]
	if m == nil || m.Kind() != types.FieldVal || len(m.Index()) != 1 ||
		m.Obj() != field || !types.Identical(m.Recv(), receiverType) || !m.Indirect() {
		return nil
	}
	return s
}

func nativeCoreErrorTerms(p *Package, x ast.Expr, out *[]ast.Expr) bool {
	if x == nil || p.Info.TypeOf(x) == nil || !types.Identical(types.Default(p.Info.TypeOf(x)), types.Typ[types.String]) {
		return false
	}
	x = ast.Unparen(x)
	if b, ok := x.(*ast.BinaryExpr); ok {
		return b.Op == token.ADD && nativeCoreErrorTerms(p, b.X, out) && nativeCoreErrorTerms(p, b.Y, out)
	}
	*out = append(*out, x)
	return true
}

// The one nonprimitive remaining record retains the live original *Func
// pointer. The original Error method reads Name and len(Args) on
// observation, not on the two actual constructor sites. The exact
// original typed Itoa call still belongs to its independent provider.
func prepareNativeCoreMissingFuncError(p *Package, n, fnType, query *types.Named) (*ordinaryLocalErrorRecord, *ast.CallExpr) {
	if !nativeVMTryNamed(p, n) || !nativeVMTryNamed(p, fnType) || !nativeVMTryNamed(p, query) ||
		n.Obj().Exported() || !fnType.Obj().Exported() {
		return nil, nil
	}
	layout := nativeVMTryPrivateFields(n, []types.Type{types.NewPointer(fnType)})
	fLayout, _ := fnType.Underlying().(*types.Struct)
	if layout == nil || fLayout == nil || fLayout.NumFields() != 2 {
		return nil, nil
	}
	name, args := fLayout.Field(0), fLayout.Field(1)
	if name.Name() != "Name" || args.Name() != "Args" || name.Embedded() || args.Embedded() ||
		!types.Identical(name.Type(), types.Typ[types.String]) ||
		!types.Identical(args.Type(), types.NewSlice(types.NewPointer(query))) {
		return nil, nil
	}
	ownerType, funcPtr := types.NewPointer(n), types.NewPointer(fnType)
	set := types.NewMethodSet(ownerType)
	s := set.Lookup(nil, "Error")
	if set.Len() != 1 || s == nil || len(s.Index()) != 1 {
		return nil, nil
	}
	method, _ := s.Obj().(*types.Func)
	if !nativeVMTrySignature(method, nil, []types.Type{types.Typ[types.String]}) {
		return nil, nil
	}
	d := nativeCallAddressDecl(p, method)
	recv := nativeCallAddressReceiver(p, d)
	if d == nil || recv == nil || !types.Identical(recv.Type(), ownerType) || len(d.Body.List) != 1 {
		return nil, nil
	}
	id := nativeVMBreakPointerSyntax(p, d.Recv.List[0].Type, n)
	if id == nil {
		return nil, nil
	}
	var terms []ast.Expr
	if !nativeCoreErrorTerms(p, nativeVMTryOneReturn(d.Body.List[0]), &terms) || len(terms) != 4 {
		return nil, nil
	}
	prefix, ok := nativeVMTryConstString(p, terms[0])
	separator, ok2 := nativeVMTryConstString(p, terms[2])
	if !ok || !ok2 || prefix != "function not defined: " || separator != "/" {
		return nil, nil
	}
	reads := map[*ast.Ident]*types.Var{}
	readField := func(e ast.Expr, f *types.Var) bool {
		outer := nativeCoreErrorField(p, e, f, funcPtr)
		if outer == nil {
			return false
		}
		inner := nativeCoreErrorField(p, outer.X, layout.Field(0), ownerType)
		if inner == nil || !nativeCallAddressRef(p, inner.X, recv) || reads[inner.Sel] != nil {
			return false
		}
		reads[inner.Sel] = layout.Field(0)
		return true
	}
	if !readField(terms[1], name) {
		return nil, nil
	}
	call, _ := ast.Unparen(terms[3]).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return nil, nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return nil, nil
	}
	ns, _ := ast.Unparen(sel.X).(*ast.Ident)
	if ns == nil {
		return nil, nil
	}
	bind, _ := p.Info.Uses[ns].(*types.PkgName)
	itoa, _ := p.Info.Uses[sel.Sel].(*types.Func)
	if bind == nil || bind.Imported().Path() != "strconv" ||
		itoa == nil || itoa.Pkg() != bind.Imported() || itoa != bind.Imported().Scope().Lookup("Itoa") ||
		!nativeVMTrySignature(itoa, []types.Type{types.Typ[types.Int]}, []types.Type{types.Typ[types.String]}) {
		return nil, nil
	}
	length := nativeCallAddressBuiltin(p, call.Args[0], "len", 1)
	if length == nil || !readField(length.Args[0], args) {
		return nil, nil
	}
	r := &ordinaryLocalErrorRecord{named:n, method:method, decl:d, layout:layout,
		variant:"OwnedError_"+rnd(p.Type.Path()+"."+n.Obj().Name()), receiver:id, reads:reads,
		observers:[]ordinaryLocalErrorObserver{{call,itoa,ordinaryErrorObserverFuncArity}}}
	return r, call
}

// Partition every concrete core Error declaration. The exact six index
// records and existing specialized mixed/parser/module owners are not
// rediscovered or given a second runtime variant. All other pointer-only
// record methods undergo the original positive method/birth census.
func prepareNativeCoreErrorDomain(index *nativeVMIndexErrorSource, mixed *nativeVMTryErrorSource,
	parse *nativeCoreParserError, moduleQuery *nativeModuleQueryParseError,
	moduleJSON *nativeCoreModuleJSONError) *nativeCoreErrorDomainSource {
	if index == nil || index.index == nil || index.index.words == nil ||
		mixed == nil || mixed.p == nil || mixed.breakRole == nil ||
		parse == nil || parse.parser == nil || moduleQuery == nil || moduleQuery.core == nil || moduleJSON == nil {
		return nil
	}
	p := mixed.p
	if p.Type == nil || p.Info == nil || index.index.words.pkg != p ||
		parse.parser.p != p || moduleQuery.p != p || moduleQuery.core.source != parse || moduleJSON.p != p {
		return nil
	}
	q := &nativeCoreErrorDomainSource{p:p,index:index,mixed:mixed,parse:parse,moduleQuery:moduleQuery,
		moduleJSON:moduleJSON,special:map[*types.Named]bool{}}
	add := func(n *types.Named) bool {
		if !nativeVMTryNamed(p,n) || q.special[n] {
			return false
		}
		q.special[n] = true
		return true
	}
	for _, x := range index.kinds {
		if x == nil || !add(x.named) {
			return nil
		}
	}
	for _, n := range []*types.Named{mixed.breakRole.nominal, mixed.b.exit, mixed.b.halt, mixed.b.end,
		parse.named, moduleQuery.named, moduleJSON.named} {
		if !add(n) {
			return nil
		}
	}
	q.preview, q.typePreview = nativeCoreErrorScopeFunc(p,"Preview"), nativeCoreErrorScopeFunc(p,"typeErrorPreview")
	q.newIter, q.iter = nativeCoreErrorScopeFunc(p,"NewIter"), nativeCoreErrorScopeNamed(p,"Iter")
	a := types.Universe.Lookup("any").Type()
	str := types.Typ[types.String]
	if nativeVMTryFunc(p,q.preview,[]types.Type{a},[]types.Type{str}) == nil ||
		nativeVMTryFunc(p,q.typePreview,[]types.Type{a},[]types.Type{str}) == nil ||
		q.typePreview != index.preview || q.newIter == nil || q.iter == nil {
		return nil
	}
	q.missingFunc = nativeCoreErrorScopeNamed(p,"funcNotFoundError")
	fnType, query := nativeCoreErrorScopeNamed(p,"Func"), nativeCoreErrorScopeNamed(p,"Query")
	missing, arity := prepareNativeCoreMissingFuncError(p,q.missingFunc,fnType,query)
	if missing == nil || q.special[q.missingFunc] {
		return nil
	}
	q.missingArity = arity

	errorIface := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	seen := map[*types.Named]bool{}
	var methods []*ast.FuncDecl
	for _, spelling := range p.Type.Scope().Names() {
		n := nativeCoreErrorScopeNamed(p, spelling)
		if n == nil {
			continue
		}
		if _, iface := n.Underlying().(*types.Interface); iface {
			continue // only concrete dynamic error types belong here
		}
		if types.Implements(n,errorIface) {
			return nil // no unchecked value receiver or scalar-name shortcut
		}
		if !types.Implements(types.NewPointer(n), errorIface) {
			continue
		}
		if seen[n] {
			return nil
		}
		seen[n] = true
		if q.special[n] || n == q.missingFunc {
			continue
		}
		sel := types.NewMethodSet(types.NewPointer(n)).Lookup(nil,"Error")
		if sel == nil {
			return nil
		}
		f, _ := sel.Obj().(*types.Func)
		d := nativeCallAddressDecl(p,f)
		if d == nil {
			return nil
		}
		methods = append(methods,d)
	}
	if !seen[q.missingFunc] {
		return nil
	}
	for n := range q.special {
		if !seen[n] {
			return nil
		}
	}
	preview := func(p0 *Package, d *ast.FuncDecl, c *ast.CallExpr) bool {
		if p0 != p || c == nil {
			return false
		}
		id, _ := ast.Unparen(c.Fun).(*ast.Ident)
		return id != nil && (p.Info.Uses[id] == q.preview || p.Info.Uses[id] == q.typePreview)
	}
	q.records = prepareOrdinaryLocalErrorSource(p,methods,missing,q.newIter,q.iter,preview)
	if q.records == nil || len(q.special)+len(q.records.records) != len(seen) ||
		!q.records.ownsReturn(p,mixed.badReturn,mixed.badAddress,mixed.b.badError,mixed.b.badType) {
		return nil
	}
	for n, r := range q.records.records {
		if q.special[n] {
			return nil
		}
		if r.zero {
			q.empty = append(q.empty,n)
		}
	}
	sort.Slice(q.empty,func(i,j int) bool {return q.empty[i].Obj().Name()<q.empty[j].Obj().Name()})
	return q
}

// Physical comparison and call boundaries where a zero-size Go error
// identity or an externally supplied dynamic error could become
// observable. This is a to-be-discharged owner ledger, not a finding
// that these operations are harmless or a package-wide error grant.
type nativeCoreErrorCompareUse struct {
	p *Package
	site ast.Node
	left, right ast.Expr
}

type nativeCoreErrorCallUse struct {
	p *Package
	call *ast.CallExpr
	fn *types.Func
	dynamic bool
	resultSlots []int
	observerArgs []ast.Expr
}

type nativeCoreErrorBoundarySource struct {
	core *nativeCoreErrorDomainSource
	order []*Package
	comparisons []nativeCoreErrorCompareUse
	calls []nativeCoreErrorCallUse
}

func nativeCoreDynamicType(t types.Type) bool {
	if t == nil {
		return false
	}
	t = types.Unalias(t)
	if _, ok := t.(*types.TypeParam); ok {
		return true
	}
	_, ok := t.Underlying().(*types.Interface)
	return ok
}

func nativeCoreErrorResult(t types.Type) bool {
	if t == nil {
		return false
	}
	if nativeCoreDynamicType(t) {
		return true // actual external interface may retain a dynamic error
	}
	t = types.Unalias(t)
	if _, tuple := t.(*types.Tuple); tuple {
		return false
	}
	return types.Implements(t,types.Universe.Lookup("error").Type().Underlying().(*types.Interface))
}

func nativeCoreErrorCompare(p *Package, left,right ast.Expr) bool {
	if left == nil || right == nil || p.Info.Types[ast.Unparen(left)].IsNil() ||
		p.Info.Types[ast.Unparen(right)].IsNil() {
		return false // a real nil-interface check cannot compare two allocations
	}
	l,r := p.Info.TypeOf(left),p.Info.TypeOf(right)
	ld,rd := nativeCoreDynamicType(l),nativeCoreDynamicType(r)
	if ld && rd {
		return true
	}
	// Comparing a dynamic value with a non-error scalar/record cannot
	// compare same-type error pointer identities. No generic equality
	// permission follows from that distinction.
	return ld && nativeCoreErrorResult(r) || rd && nativeCoreErrorResult(l)
}

func nativeCoreErrorCallTarget(p *Package, call *ast.CallExpr) (*types.Func,bool) {
	x := ast.Unparen(call.Fun)
	switch a := x.(type) {
	case *ast.IndexExpr:
		x = ast.Unparen(a.X)
	case *ast.IndexListExpr:
		x = ast.Unparen(a.X)
	}
	switch a := x.(type) {
	case *ast.Ident:
		f, _ := p.Info.Uses[a].(*types.Func)
		if _, builtin := p.Info.Uses[a].(*types.Builtin); builtin {
			return nil,false
		}
		return f,f == nil
	case *ast.SelectorExpr:
		if s := p.Info.Selections[a]; s != nil {
			f, _ := s.Obj().(*types.Func)
			return f,f == nil || nativeCoreDynamicType(s.Recv())
		}
		f, _ := p.Info.Uses[a.Sel].(*types.Func)
		return f,f == nil
	}
	return nil,true
}

func nativeCoreErrorResultSlots(t types.Type) []int {
	if tuple, _ := t.(*types.Tuple); tuple != nil {
		var out []int
		for i:=0;i<tuple.Len();i++ {
			if nativeCoreErrorResult(tuple.At(i).Type()) {
				out=append(out,i)
			}
		}
		return out
	}
	if nativeCoreErrorResult(t) {
		return []int{0}
	}
	return nil
}

func nativeCoreErrorArgument(t types.Type) bool {
	if nativeCoreErrorResult(t) {
		return true
	}
	if t == nil {
		return false
	}
	switch x:=types.Unalias(t).Underlying().(type) {
	case *types.Slice:
		return nativeCoreErrorResult(x.Elem())
	case *types.Array:
		return nativeCoreErrorResult(x.Elem())
	case *types.Map:
		return nativeCoreErrorResult(x.Key()) || nativeCoreErrorResult(x.Elem())
	}
	return false
}

func nativeCoreErrorFormal(p *Package, call *ast.CallExpr, i int) types.Type {
	t:=p.Info.TypeOf(call.Fun)
	if t==nil {
		return nil
	}
	s,_:=t.Underlying().(*types.Signature)
	if s==nil || s.Params().Len()==0 {
		return nil
	}
	n:=s.Params().Len()
	if s.Variadic() && i>=n-1 {
		t:=s.Params().At(n-1).Type()
		if call.Ellipsis.IsValid() && i==n-1 {
			return t
		}
		if slice,_:=t.Underlying().(*types.Slice); slice!=nil {
			return slice.Elem()
		}
		return nil
	}
	if i>=n {
		return nil
	}
	return s.Params().At(i).Type()
}

func prepareNativeCoreErrorBoundarySource(core *nativeCoreErrorDomainSource, order []*Package) *nativeCoreErrorBoundarySource {
	if core == nil || core.mixed == nil || !core.mixed.matchesOrder(order) {
		return nil
	}
	q:=&nativeCoreErrorBoundarySource{core:core,order:append([]*Package(nil),order...)}
	for _,p:=range order {
		if p==nil || p.Info==nil || p.Type==nil {
			return nil
		}
		for _,file:=range p.Files {
			for node:=range ast.Preorder(file) {
				switch x:=node.(type) {
				case *ast.BinaryExpr:
					if (x.Op==token.EQL || x.Op==token.NEQ) && nativeCoreErrorCompare(p,x.X,x.Y) {
						q.comparisons=append(q.comparisons,nativeCoreErrorCompareUse{p,x,x.X,x.Y})
					}
				case *ast.SwitchStmt:
					if x.Tag==nil {
						continue
					}
					for _,raw:=range x.Body.List {
						cc,_:=raw.(*ast.CaseClause)
						if cc==nil {
							return nil
						}
						for _,other:=range cc.List {
							if nativeCoreErrorCompare(p,x.Tag,other) {
								q.comparisons=append(q.comparisons,nativeCoreErrorCompareUse{p,cc,x.Tag,other})
							}
						}
					}
				case *ast.IndexExpr:
					t:=p.Info.TypeOf(x.X)
					if t==nil {
						continue
					}
					m,_:=t.Underlying().(*types.Map)
					if m!=nil && nativeCoreDynamicType(m.Key()) && nativeCoreErrorResult(p.Info.TypeOf(x.Index)) {
						q.comparisons=append(q.comparisons,nativeCoreErrorCompareUse{p,x,x.X,x.Index})
					}
				case *ast.CompositeLit:
					t:=p.Info.TypeOf(x)
					if t==nil {
						continue
					}
					m,_:=t.Underlying().(*types.Map)
					if m==nil || !nativeCoreDynamicType(m.Key()) {
						continue
					}
					for _,el:=range x.Elts {
						kv,_:=el.(*ast.KeyValueExpr)
						if kv!=nil && nativeCoreErrorResult(p.Info.TypeOf(kv.Key)) {
							q.comparisons=append(q.comparisons,nativeCoreErrorCompareUse{p,kv,x,kv.Key})
						}
					}
				case *ast.CallExpr:
					if p.Info.Types[x.Fun].IsType() {
						continue
					}
					fn,dynamic:=nativeCoreErrorCallTarget(p,x)
					if fn==nil && !dynamic || fn!=nil && fn.Pkg()==p.Type && !dynamic {
						continue // fixed internal declaration or Go builtin
					}
					// Imported/native and genuinely indirect calls are
					// physical provider obligations. No unknown external
					// function is deemed to produce only Text errors.
					row:=nativeCoreErrorCallUse{p:p,call:x,fn:fn,dynamic:dynamic,
						resultSlots:nativeCoreErrorResultSlots(p.Info.TypeOf(x))}
					for i,arg:=range x.Args {
						if nativeCoreErrorArgument(p.Info.TypeOf(arg)) || nativeCoreErrorArgument(nativeCoreErrorFormal(p,x,i)) {
							row.observerArgs=append(row.observerArgs,arg)
						}
					}
					if len(row.resultSlots)!=0 || len(row.observerArgs)!=0 {
						q.calls=append(q.calls,row)
					}
				}
			}
		}
	}
	return q
}

// Descriptor for one record in the shared GoError enum. Final assembly
// must use one combined record variant generator with a typed real
// Error method symbol; the old fixed g_Error spelling is not presumed.
type nativeCoreErrorVariantRow struct {
	named *types.Named
	method *types.Func
	variant, recordRust, pointerRust, methodRust string
	zeroIdentityPending bool
}

func (q *nativeCoreErrorDomainSource) variantNames() map[*types.Named]string {
	if q==nil || q.records==nil {
		return nil
	}
	out:=make(map[*types.Named]string,len(q.records.records))
	for n,r:=range q.records.records {
		out[n]=r.variant
	}
	return out
}

// Candidate renderers below are deliberately uninstalled. A future
// coordinator must first close the exact boundary ledger, all original
// observer/operand sites, specialized record roles, zero-sized error
// identity observations and the actual shared Any/Error/Iterator owner.
// An installed package-data map by itself can never grant this family.
// While the original four zero-sized Error records are present, this
// held renderer deliberately declines the whole family pending a real
// no-identity-observer receipt. It cannot silently install a partial set.
func (q *nativeCoreErrorDomainSource) candidateContext(e Emitter) bool {
	if q==nil || q.records==nil || len(q.empty)!=0 || e.c==nil || e.p!=q.p || e.test || !e.production() || e.genericName!="" ||
		!e.c.hasOrdinaryAnyDataRole(q.p) || !e.c.usesErrorValues() || !e.c.usesOrdinaryIteratorErrors || !e.c.usesPtr {
		return false
	}
	current:=e.c.nativeOriginalAppCore
	if current==nil || !current.installed(e.c) || current.core!=q.p ||
		current.parts.cells.br.source!=q.mixed.breakRole || current.parts.cells.index.index!=q.index.index ||
		current.parts.parseError.source!=q.parse || current.parts.moduleQuery.source!=q.moduleQuery ||
		current.parts.moduleJSON.source!=q.moduleJSON {
		return false
	}
	for n,r:=range q.records.records {
		if e.c.recordErrorVariants[n]!=r.variant {
			return false
		}
	}
	return true
}

func (q *nativeCoreErrorDomainSource) candidateVariants(e Emitter) []nativeCoreErrorVariantRow {
	if !q.candidateContext(e) {
		return nil
	}
	names:=q.variantNames()
	var rows []nativeCoreErrorVariantRow
	for _,n:=range closedValueNames(names) {
		r:=q.records.records[n]
		record:=e.object(n.Obj(),n.Obj().Name())
		rows=append(rows,nativeCoreErrorVariantRow{named:n,method:r.method,
			variant:r.variant,recordRust:record,pointerRust:"crate::go_ptr::Ptr<"+record+">",
			methodRust:e.c.readableName(r.method,r.method.Name()),zeroIdentityPending:r.zero})
	}
	return rows
}

// The record's actual Go layout survives: one owned primitive/Any/
// error/Func pointer field for each original physical field. These
// concrete types have no by-value observer by the type-use census;
// Go error-interface equality remains a separate tagged identity path.
func (q *nativeCoreErrorDomainSource) candidateRecordDecl(e Emitter, s *ast.TypeSpec) string {
	if !q.candidateContext(e) || s==nil || s.Assign.IsValid() || s.TypeParams!=nil {
		return ""
	}
	obj,_:=e.p.Info.Defs[s.Name].(*types.TypeName)
	if obj==nil {
		return ""
	}
	n,_:=obj.Type().(*types.Named)
	r:=q.records.records[n]
	body,_:=s.Type.(*ast.StructType)
	if r==nil || body==nil {
		return ""
	}
	var lines []string
	field:=0
	for _,decl:=range body.Fields.List {
		if len(decl.Names)==0 || decl.Tag!=nil {
			return ""
		}
		for _,id:=range decl.Names {
			f,_:=e.p.Info.Defs[id].(*types.Var)
			if field>=r.layout.NumFields() || f!=r.layout.Field(field) {
				return ""
			}
			lines=append(lines,"pub "+name(f.Name())+": "+e.valueType(f.Type(),decl)+",\n")
			field++
		}
	}
	if field!=r.layout.NumFields() {
		return ""
	}
	vis:="pub"
	if e.c.privateRecordType(n) {
		vis="pub(crate)"
	}
	return "#[derive(Clone, Debug, Default)]\n"+vis+" struct "+name(s.Name.Name)+" {\n"+
		strings.Join(lines,"")+"}\n"
}

// A nonzero original record birth is represented by one fresh typed
// pointer. Operands are evaluated in the original physical order and
// their own real Go types; the formatter and retained nested cause are
// not invoked at birth. Zero-size identities are still explicitly
// held until the actual full observer-domain proof.
func (q *nativeCoreErrorDomainSource) candidateBox(e Emitter, x ast.Expr, want types.Type) string {
	if !q.candidateContext(e) || want==nil {
		return ""
	}
	a,_:=ast.Unparen(x).(*ast.UnaryExpr)
	site:=q.records.sites[a]
	if site==nil || site.owner.zero || !types.Identical(want,site.target) ||
		!goError(want) && !e.ordinaryAnyType(want) {
		return ""
	}
	e.checkSiblingTrapOrder(site.value.Elts,"original nominal error record fields mix calls with potentially trapping operands")
	var values, fields []string
	for i,arg:=range site.value.Elts {
		f:=site.owner.layout.Field(i)
		slot:=fmt.Sprintf("_g_error_field_%d",i)
		values=append(values,"let "+slot+" = "+e.eval(arg,f.Type())+"; ")
		fields=append(fields,name(f.Name())+": "+slot)
	}
	n:=site.owner.named
	record:=e.object(n.Obj(),n.Obj().Name())+" { "+strings.Join(fields,", ")+" }"
	ptr:="crate::go_ptr::Ptr::new("+record+")"
	tag:="crate::go_error::Value::"+site.owner.variant+"("+ptr+")"
	tail:="Some("+tag+")"
	if !goError(want) {
		tail=ordinaryAnyRustType+"::Error("+tag+")"
	}
	return "{ "+strings.Join(values,"")+tail+" }"
}
