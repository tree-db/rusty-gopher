package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"sort"
	"strings"
)

type genericSpec struct {
	open       *openScalarGeneric
	openType   types.Type
	mappedCallback *mappedCallbackCall
	sliceReduction  *typedSliceReductionCall
	mapKeysChild *genericSpec
	branch     *branchGeneric
	sliceIndex bool
	liveSlice  bool
	sliceEndpoint bool
	eagerPush *eagerPushCall
	scalarPointer bool
	finiteRecordCopy bool
	Package    string   `json:"package"`
	Function   string   `json:"function"`
	TypeArgs   []string `json:"go_type_args"`
	Symbol     string   `json:"rust_symbol"`
	TestOnly   bool     `json:"test_only,omitempty"`
	GoABISizes []int64  `json:"go_abi_sizes_bytes,omitempty"`
	GoABIAlignments []int64 `json:"go_abi_alignments_bytes,omitempty"`
	actual     map[*types.TypeParam]types.Type
	signature  *types.Signature
	helper     *testHelper

	totalByteIndexPrefix int64
}
type genericDecl struct {
	mapKeys *closedGenericMapKeysDecl
	mappedCallback bool
	sliceReduction *typedSliceReduction
	callableFactory *scalarCallableFactory
	fixedStableUnique *fixedStableUnique
	closedScalarPointerIdentity bool
	boundedSelf *ast.CallExpr
	open          *openScalarGeneric
	mutable       *mutableRecordPlan
	branch        *branchGeneric
	sliceIndex    bool
	liveSlice     *openLiveSliceGeneric
	push          pushOp
	node          *ast.FuncDecl
	pkg           *Package
	origin        *types.Signature
	specs         map[string]*genericSpec
	layout        *abiSizePlan
	scalarAddress bool
	sliceEndpoint *openSliceEndpoint
	eagerPush pushOp
	scalarPointer scalarPointerHelper
	byteIndexed   bool

	totalByteIndexPrefix int64
}

func genericCallee(x ast.Expr) *ast.Ident {
	switch n := ast.Unparen(x).(type) {
	case *ast.Ident:
		return n
	case *ast.IndexExpr:
		id, _ := ast.Unparen(n.X).(*ast.Ident)
		return id
	case *ast.IndexListExpr:
		id, _ := ast.Unparen(n.X).(*ast.Ident)
		return id
	}
	return nil
}

func genericScalar(t types.Type) bool {
	b, _ := t.(*types.Basic)
	if b == nil {
		return false
	}
	switch b.Kind() {
	case types.Bool, types.String, types.Int, types.Int8, types.Int16, types.Int32, types.Int64, types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64, types.Float64:
		return true
	}
	return false
}

// A byte-indexed helper is the one compound exception to the first-order scalar
// subset. Check exact type identity, not aliases' spellings or path names. A
// named underlying string/slice, a tilde term, or an additional interface
// bound is not this profile.
func genericByteIndexType(t types.Type) string {
	if b, ok := t.(*types.Basic); ok && b.Kind() == types.String {
		return "string"
	}
	if s, ok := t.(*types.Slice); ok && types.Identical(s.Elem(), types.Typ[types.Uint8]) {
		return "[]uint8"
	}
	return ""
}

func genericByteIndexScalar(t types.Type) bool {
	if b, ok := t.(*types.Basic); ok && b.Kind() == types.Uintptr {
		return true // checked amd64 word width; this is not a pointer value
	}
	return genericScalar(t)
}

func genericByteIndexParameter(p *Package, f *ast.FuncDecl, sig *types.Signature) (*types.Var, *types.TypeParam) {
	if sig.TypeParams().Len() != 1 || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!genericByteIndexScalar(sig.Results().At(0).Type()) {
		return nil, nil
	}
	tp := sig.TypeParams().At(0)
	v := sig.Params().At(0)
	if v.Type() != tp || v.Name() == "_" || v.Name() == "" {
		return nil, nil
	}
	iface, ok := tp.Constraint().Underlying().(*types.Interface)
	if !ok || iface.NumMethods() != 0 || iface.NumEmbeddeds() != 1 {
		return nil, nil
	}
	u, ok := iface.EmbeddedType(0).(*types.Union)
	if !ok || u.Len() != 2 || u.Term(0).Tilde() || u.Term(1).Tilde() {
		return nil, nil
	}
	a, b := genericByteIndexType(types.Unalias(u.Term(0).Type())), genericByteIndexType(types.Unalias(u.Term(1).Type()))
	if !((a == "string" && b == "[]uint8") || (a == "[]uint8" && b == "string")) {
		return nil, nil
	}
	// Don't narrow the preexisting scalar-only profile for declarations
	// using the same constraint that never actually index this formal.
	used := false
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if x, ok := n.(*ast.IndexExpr); ok {
			if id, ok := ast.Unparen(x.X).(*ast.Ident); ok && p.Info.Uses[id] == v {
				used = true
			}
		}
		return !used
	})
	if !used {
		return nil, nil
	}
	return v, tp
}

// Keep first-order bodies. Only the certified byte-indexed formal may have
// compound value types after specialization. No generic call graph is inferred
// inside a body and no escaping reference may cross a specialization.
func (c *Compiler) officialEmptyGeneric(f *ast.FuncDecl, sig *types.Signature) bool {
	if !c.officialRundir || f == nil || f.Body == nil || len(f.Body.List) != 0 ||
		sig.Recv() != nil || sig.Params().Len() != 0 || sig.Results().Len() != 0 || sig.TypeParams().Len() != 1 {
		return false
	}
	any, _ := types.Universe.Lookup("any").(*types.TypeName)
	return any != nil && types.Identical(sig.TypeParams().At(0).Constraint(), any.Type())
}

// boundedScalarRecurrence proves one closed scalar recurrence. The declaration
// shape ensures immutable n, no early effects, and a same-type self call.
// Every concrete entry is separately checked by boundedScalarEntry.
func boundedScalarRecurrence(p *Package, f *ast.FuncDecl, fn *types.Func, sig *types.Signature) *ast.CallExpr {
	if sig.TypeParams().Len() != 1 || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		sig.Recv() != nil || f.Body == nil || len(f.Body.List) != 2 {
		return nil
	}
	t := sig.TypeParams().At(0)
	n := sig.Params().At(0)
	if !types.Identical(n.Type(), t) || !types.Identical(sig.Results().At(0).Type(), t) {
		return nil
	}
	isN := func(x ast.Expr) bool {
		id, ok := ast.Unparen(x).(*ast.Ident)
		return ok && p.Info.Uses[id] == n
	}
	isOne := func(x ast.Expr) bool {
		if _, ok := x.(*ast.BasicLit); !ok {
			return false
		}
		v := p.Info.Types[x].Value
		if v == nil {
			return false
		}
		i, ok := constant.Int64Val(constant.ToInt(v))
		return ok && i == 1
	}
	ret := func(s ast.Stmt) ast.Expr {
		r, ok := s.(*ast.ReturnStmt)
		if !ok || len(r.Results) != 1 {
			return nil
		}
		return ast.Unparen(r.Results[0])
	}
	ifs, ok := f.Body.List[0].(*ast.IfStmt)
	if !ok || ifs.Init != nil || ifs.Else != nil || len(ifs.Body.List) != 1 || !isOne(ret(ifs.Body.List[0])) {
		return nil
	}
	eq, ok := ast.Unparen(ifs.Cond).(*ast.BinaryExpr)
	if !ok || eq.Op != token.EQL || !isN(eq.X) || !isOne(eq.Y) {
		return nil
	}
	mul, ok := ret(f.Body.List[1]).(*ast.BinaryExpr)
	if !ok || mul.Op != token.MUL || !isN(mul.X) {
		return nil
	}
	call, ok := ast.Unparen(mul.Y).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return nil
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || p.Info.Uses[id] != fn {
		return nil
	}
	inst, ok := p.Info.Instances[id]
	if !ok || inst.TypeArgs.Len() != 1 || !types.Identical(inst.TypeArgs.At(0), t) {
		return nil
	}
	sub, ok := ast.Unparen(call.Args[0]).(*ast.BinaryExpr)
	if !ok || sub.Op != token.SUB || !isN(sub.X) || !isOne(sub.Y) {
		return nil
	}
	return call
}

func boundedScalarEntry(p *Package, call *ast.CallExpr, inst types.Instance) bool {
	if call.Ellipsis.IsValid() || len(call.Args) != 1 || inst.TypeArgs.Len() != 1 {
		return false
	}
	t := types.Unalias(inst.TypeArgs.At(0))
	if !types.Identical(t, types.Typ[types.Int]) && !types.Identical(t, types.Typ[types.Int64]) &&
		!types.Identical(t, types.Typ[types.Float64]) {
		return false
	}
	v := p.Info.Types[call.Args[0]].Value
	if v == nil {
		return false
	}
	i, ok := constant.Int64Val(constant.ToInt(v))
	// A concrete float64 integer in this range represents every decrement
	// exactly; a maximum of 64 frames also bounds Rust stack use.
	return ok && 1 <= i && i <= 64
}

// closedScalarPointerIdentity proves the whole Go body is a comparison
// of its two immutable formal identities, and not a payload read.
func closedScalarPointerIdentity(p *Package, f *ast.FuncDecl, sig *types.Signature) bool {
	if sig.TypeParams().Len() != 1 || sig.Variadic() || sig.Params().Len() != 2 ||
		sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool]) ||
		f.Body == nil || len(f.Body.List) != 1 {
		return false
	}
	t := sig.TypeParams().At(0)
	if !types.Identical(t.Constraint(), types.Universe.Lookup("comparable").Type()) {
		return false
	}
	x, y := sig.Params().At(0), sig.Params().At(1)
	if !types.Identical(x.Type(), t) || !types.Identical(y.Type(), t) {
		return false
	}
	b, ok := pointerHelperReturn(f.Body.List[0]).(*ast.BinaryExpr)
	return ok && b.Op == token.EQL && pointerHelperObject(p, b.X, x) && pointerHelperObject(p, b.Y, y)
}

// closedEntryAddConstraint recognizes a directly selected command's closed
// scalar addition, not an externally callable generic Rust ABI. The original
// Go checker proves the named type set and call-site instantiations.
func (c *Compiler) closedEntryAddConstraint(p *Package, f *ast.FuncDecl, sig *types.Signature) *types.TypeName {
	if c.entryFile == nil || p.Name != "main" || f.Body == nil || len(f.Body.List) != 1 ||
		sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 1 ||
		sig.Params().Len() != 2 || sig.Results().Len() != 1 {
		return nil
	}
	t := sig.TypeParams().At(0)
	n, ok := t.Constraint().(*types.Named)
	if !ok || n.Obj().Pkg() != p.Type || n.Obj().Parent() != p.Type.Scope() {
		return nil
	}
	constraint, ok := n.Underlying().(*types.Interface)
	if !ok || constraint.NumMethods() != 0 || constraint.NumEmbeddeds() != 1 {
		return nil
	}
	union, ok := constraint.EmbeddedType(0).(*types.Union)
	if !ok || union.Len() < 2 {
		return nil
	}
	for i := 0; i < union.Len(); i++ {
		term := union.Term(i)
		basic, ok := term.Type().(*types.Basic)
		if !ok || term.Tilde() {
			return nil
		}
		switch basic.Kind() {
		case types.Int, types.Int64, types.String:
		default:
			return nil
		}
	}
	x, y := sig.Params().At(0), sig.Params().At(1)
	result := sig.Results().At(0)
	if !types.Identical(x.Type(), t) || !types.Identical(y.Type(), t) ||
		result.Name() != "" || !types.Identical(result.Type(), t) {
		return nil
	}
	ret, ok := f.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	add, ok := ast.Unparen(ret.Results[0]).(*ast.BinaryExpr)
	if !ok || add.Op != token.ADD || !types.Identical(p.Info.TypeOf(add), t) {
		return nil
	}
	lhs, lok := ast.Unparen(add.X).(*ast.Ident)
	rhs, rok := ast.Unparen(add.Y).(*ast.Ident)
	if !lok || !rok || p.Info.Uses[lhs] != x || p.Info.Uses[rhs] != y {
		return nil
	}
	return n.Obj()
}

// All uses must be bounds of certified functions in the selected command.
// A second use (embedding, alias, or different generic form) fails closed.
func (c *Compiler) closedEntryAddOnlyBounds(p *Package, obj *types.TypeName) bool {
	if obj == nil {
		return false
	}
	approved := map[*ast.Ident]bool{}
	for _, file := range p.Files {
		for _, decl := range file.Decls {
			f, ok := decl.(*ast.FuncDecl)
			if !ok || f.Type.TypeParams == nil || len(f.Type.TypeParams.List) != 1 {
				continue
			}
			fn, ok := p.Info.Defs[f.Name].(*types.Func)
			if !ok || c.closedEntryAddConstraint(p, f, fn.Type().(*types.Signature)) != obj {
				continue
			}
			id, ok := ast.Unparen(f.Type.TypeParams.List[0].Type).(*ast.Ident)
			if ok && p.Info.Uses[id] == obj {
				approved[id] = true
			}
		}
	}
	if len(approved) == 0 {
		return false
	}
	for id, use := range p.Info.Uses {
		if use == obj && !approved[id] {
			return false
		}
	}
	return true
}

func (c *Compiler) closedEntryAddConstraintDecl(obj types.Object) bool {
	if c.entryFile == nil || obj == nil {
		return false
	}
	for _, d := range c.genericDecls {
		constraint := c.closedEntryAddConstraint(d.pkg, d.node, d.origin)
		if constraint == obj && c.closedEntryAddOnlyBounds(d.pkg, constraint) {
			return true
		}
	}
	return false
}

func (c *Compiler) initGenericDecl(p *Package, f *ast.FuncDecl) *genericDecl {
	fn, ok := p.Info.Defs[f.Name].(*types.Func)
	if !ok || f.Recv != nil || f.Body == nil || f.Name.Name == "_" {
		c.bad(f.Pos(), "unsupported", "generic function must be a local function with a body")
	}
	sig := fn.Type().(*types.Signature)
	if c.rustLayout == nil {
		if plan := sliceEndpointDecl(p, f, sig); plan != nil {
			c.sliceEndpointOrder = true
			return &genericDecl{node: f, pkg: p, origin: sig, sliceEndpoint: plan}
		}
	}
	if c.eagerPushGraph() {
		if op := c.pushSequences.eager[fn.Origin()]; op != 0 {
			return &genericDecl{node: f, pkg: p, origin: sig, eagerPush: op}
		}
	}
	if op := c.pushTransform(fn); op != 0 {
		return &genericDecl{node: f, pkg: p, origin: sig, push: op}
	}
	if q := proveFixedStableUnique(p, f); q != nil {
		return &genericDecl{node: f, pkg: p, origin: sig, fixedStableUnique: q, specs: map[string]*genericSpec{}}
	}
	if q := c.openScalarAPI[fn]; q != nil {
		return &genericDecl{open: q, node: f, pkg: p, origin: sig}
	}
	if plan := c.closedGenericMapKeys[fn.Origin()]; plan != nil {
		return &genericDecl{node: f, pkg: p, origin: sig, mapKeys: plan, specs: map[string]*genericSpec{}}
	}
	if c.rustLayout == nil && mappedCallbackDecl(p, f, sig) {
		return &genericDecl{node: f, pkg: p, origin: sig, mappedCallback: true}
	}
	if c.rustLayout == nil {
		if reduction := typedSliceReductionDecl(p, f, sig); reduction != nil &&
			(reduction.kind != sliceFilterFresh || c.heapProfileName == heapMode && c.heapClasses != "") {
			return &genericDecl{node: f, pkg: p, origin: sig, sliceReduction: reduction}
		}
	}
	if q := openLiveSliceDecl(p, f, sig); q != nil {
		c.openLiveSliceOrder = true
		return &genericDecl{node: f, pkg: p, origin: sig, liveSlice: q}
	}
	if m := c.mutableRecordCtors[fn.Origin()]; m != nil {
		return &genericDecl{node: f, pkg: p, origin: sig, mutable: m}
	}
	if b := branchGenericDecl(p, f, sig); b != nil {
		c.branchGenericOrder = true
		return &genericDecl{node: f, pkg: p, origin: sig, branch: b}
	}
	if closedSliceIndexDecl(p, f, sig) {
		return &genericDecl{node: f, pkg: p, origin: sig, specs: map[string]*genericSpec{}, sliceIndex: true}
	}
	if factory := scalarCallableFactoryDecl(p, f, sig); factory != nil {
		return &genericDecl{node: f, pkg: p, origin: sig, specs: map[string]*genericSpec{}, callableFactory: factory}
	}
	if op := scalarPointerHelperDecl(p, f, sig); op != 0 {
		c.usesGenericScalarAddress = true
		c.scalarPointerHelperOrder = true
		return &genericDecl{node: f, pkg: p, origin: sig, scalarPointer: op}
	}
	if scalarAddressGeneric(p, f, sig) {
		c.usesGenericScalarAddress = true
		return &genericDecl{node: f, pkg: p, origin: sig, scalarAddress: true}
	}
	closedIdentity := c.officialRundir && closedScalarPointerIdentity(p, f, sig)
	layout := c.planABISize(p, f, sig)
	if ast.IsExported(f.Name.Name) && layout == nil && !closedIdentity && !c.officialClosedScalar(sig) &&
		!c.officialEmptyGeneric(f, sig) && !c.closedEntryAddOnlyBounds(p, c.closedEntryAddConstraint(p, f, sig)) {
		c.bad(f.Pos(), "unsupported", "generic function must be a private local function with a body unless it has a certified Go ABI Sizeof body")
	}
	if c.testHelpers[fn] != nil {
		if layout != nil {
			c.bad(f.Pos(), "unsupported", "Go ABI Sizeof helpers require scalar runtime parameters")
		}
		return &genericDecl{node: f, pkg: p, origin: sig, specs: map[string]*genericSpec{}}
	}
	if sig.Variadic() || sig.Results().Len() > 1 {
		c.bad(f.Pos(), "unsupported", "generic scalar functions cannot be variadic or return a tuple")
	}
	var seq *types.Var
	var seqType *types.TypeParam
	if layout == nil {
		seq, seqType = genericByteIndexParameter(p, f, sig)
	}
	scalar := genericScalar
	if seq != nil {
		scalar = genericByteIndexScalar
	}
	check := func(t types.Type) {
		if layout != nil && layout.direct && types.Identical(t, types.Typ[types.Uintptr]) {
			return
		}
		if layout != nil && !genericScalar(t) {
			c.bad(f.Pos(), "unsupported", "Go ABI Sizeof runtime signature must use exact scalars")
		}
		if _, ok := t.(*types.TypeParam); !ok && !scalar(t) {
			c.bad(f.Pos(), "unsupported", "generic function parameter and result must be a type parameter or exact scalar")
		}
	}
	for i := 0; i < sig.Params().Len(); i++ {
		check(sig.Params().At(i).Type())
	}
	for i := 0; i < sig.Results().Len(); i++ {
		check(sig.Results().At(i).Type())
	}
	var boundedSelf *ast.CallExpr
	if c.officialClosedScalar(sig) {
		boundedSelf = boundedScalarRecurrence(p, f, fn, sig)
	}
	var fixedArray *closedGenericArrayRead
	if layout == nil && seq == nil && boundedSelf == nil {
		fixedArray = planClosedGenericArrayRead(p, f, sig)
	}
	ordinaryCalls := map[*ast.Ident]bool{}
	checkedSeq := map[*ast.Ident]bool{}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if n == nil {
			return true
		}
		if fixedArray != nil && (n == fixedArray.declaration || n == fixedArray.read) {
			// The proof owns these exact typed subtrees, not all
			// array values or general indexing in generic bodies.
			return false
		}
		if layout != nil {
			if s, ok := n.(ast.Stmt); ok && layout.skip[s] {
				return false
			}
			if call, ok := n.(*ast.CallExpr); ok && layout.casts[call] != nil {
				return false
			}
		}
		switch q := n.(type) {
		case *ast.CallExpr:
			if q == boundedSelf {
				ordinaryCalls[ast.Unparen(q.Fun).(*ast.Ident)] = true
				// The shape proof already checks the sole pure argument.
				return false
			}
			if layout != nil {
				if id := abiScalarCall(p, q); id != nil {
					ordinaryCalls[id] = true
					break
				}
			}
			if value, _ := immediateScalarValue(p, q, nil, immediateScalarResultDepth); value != nil {
				// The nested body has the same read-only proof as the emitter.
				return false
			}
			if !p.Info.Types[q.Fun].IsType() {
				c.bad(q.Pos(), "unsupported", "calls inside generic function bodies are not lowered")
			}
			if _, ok := ast.Unparen(q.Fun).(*ast.Ident); !ok {
				c.bad(q.Pos(), "unsupported", "only scalar type conversions in generic function bodies")
			}
		case *ast.IndexExpr:
			id, _ := ast.Unparen(q.X).(*ast.Ident)
			at := p.Info.Types[q.Index].Value
			// The result and all operand types still come from Go's
			// check of the original declaration. Only an immutable formal
			// reference through a constant byte index reaches the emitter.
			if seq == nil || id == nil || p.Info.Uses[id] != seq || at == nil ||
				at.Kind() != constant.Int || !types.Identical(p.Info.TypeOf(q), types.Typ[types.Uint8]) {
				c.bad(q.Pos(), "unsupported", "generic byte indexing requires the exact sequence formal and a constant index")
			}
			i, ok := constant.Int64Val(at)
			if !ok || i < 0 {
				c.bad(q.Index.Pos(), "unsupported", "generic byte index must be a nonnegative amd64 int")
			}
			checkedSeq[id] = true
		case *ast.Ident:
			if seq != nil && p.Info.ObjectOf(q) == seq && !checkedSeq[q] {
				c.bad(q.Pos(), "unsupported", "generic byte sequence can only be used as the indexed formal")
			}
		case *ast.AssignStmt:
			if seq != nil {
				for _, x := range q.Lhs {
					if ix, ok := ast.Unparen(x).(*ast.IndexExpr); ok {
						c.bad(ix.Pos(), "unsupported", "generic byte indexing is read-only")
					}
				}
			}
		case *ast.IncDecStmt:
			if seq != nil {
				if ix, ok := ast.Unparen(q.X).(*ast.IndexExpr); ok {
					c.bad(ix.Pos(), "unsupported", "generic byte indexing is read-only")
				}
			}
		case *ast.UnaryExpr:
			if seq != nil && q.Op == token.AND {
				c.bad(q.Pos(), "unsupported", "taking addresses in a generic byte-indexed helper is not supported")
			}
		case *ast.BlockStmt, *ast.IfStmt, *ast.ReturnStmt, *ast.DeclStmt, *ast.GenDecl, *ast.ValueSpec, *ast.BasicLit, *ast.BinaryExpr, *ast.ParenExpr:
		default:
			c.bad(n.Pos(), "unsupported", fmt.Sprintf("generic scalar body does not lower %T", n))
		}
		if e, ok := n.(ast.Expr); ok {
			tv := p.Info.Types[e]
			if tv.Type != nil {
				switch x := tv.Type.(type) {
				case *types.TypeParam:
					if layout != nil {
						c.bad(e.Pos(), "unsupported", "Go ABI layout type cannot appear in a runtime expression")
					}
					if seq != nil && x == seqType {
						id, _ := ast.Unparen(e).(*ast.Ident)
						if !checkedSeq[id] {
							c.bad(e.Pos(), "unsupported", "generic byte sequence can only be used as the indexed formal")
						}
					}
				case *types.Signature:
					id, _ := e.(*ast.Ident)
					if !ordinaryCalls[id] {
						c.bad(e.Pos(), "unsupported", "generic scalar body contains a compound type")
					}
				case *types.Basic:
					if !scalar(x) && x.Info()&types.IsUntyped == 0 {
						c.bad(e.Pos(), "unsupported", "generic scalar body contains a nonscalar expression")
					}
				default:
					c.bad(e.Pos(), "unsupported", "generic scalar body contains a compound type")
				}
			}
		}
		return true
	})
	decl := &genericDecl{node: f, pkg: p, origin: sig, specs: map[string]*genericSpec{}, boundedSelf: boundedSelf, closedScalarPointerIdentity: closedIdentity, layout: layout, byteIndexed: seq != nil}
	if decl.byteIndexed {
		decl.totalByteIndexPrefix = totalByteIndexPrefix(p, f.Body, seq)
	}
	return decl
}

func (c *Compiler) collectGenericCalls() {
	c.collectClosedGenericMapKeys()
	c.collectOpenScalarCandidates()
	if len(c.openScalarAPI) != 0 || c.paddedHexErrorOrder || c.recursiveScalarAny || c.orderedSliceCompareOrder {
		c.collectOpenScalarUnstable()
	}
	c.genericDecls = map[*ast.FuncDecl]*genericDecl{}
	decls := map[*types.Func]*genericDecl{}
	c.genericCalls = map[*ast.CallExpr]*genericSpec{}
	hasCallableFactory := false
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, file := range p.Files {
			for _, d := range file.Decls {
				f, ok := d.(*ast.FuncDecl)
				if !ok || f.Type.TypeParams == nil {
					continue
				}
				if c.recursiveIntExample.ownsFunction(p, f) {
					continue // an exact selected original generic factory already lowered
				}
				if c.markerExample.ownsFunction(p, f) {
					continue
				}
				if q := c.closedSharedValueUnit; q != nil && q.leaves[f].code != "" {
					continue
				}
				def := c.initGenericDecl(p, f)
				hasCallableFactory = hasCallableFactory || def.callableFactory != nil
				c.genericDecls[f] = def
				decls[p.Info.Defs[f.Name].(*types.Func)] = def
			}
		}
	}
	c.collectClosedBinaryNamedReturns(decls)
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, file := range p.Files {
			testFile := strings.HasSuffix(c.fs.File(file.Pos()).Name(), "_test.go") || c.testOnly[k]
			for _, d := range file.Decls {
				if f, ok := d.(*ast.FuncDecl); ok {
					if c.recursiveIntExample.ownsFunction(p, f) {
						// The closed plan validated every original body and
						// use, including the direct generic factory selector.
						continue
					}
					if c.markerExample.ownsFunction(p, f) {
						continue
					}
					if c.genericDecls[f] != nil {
						continue
					}
					if q := c.closedSharedValueUnit; q != nil && q.leaves[f].code != "" {
						continue
					}
					if m := c.mutableRecordMethods[f]; m != nil && m.value != nil {
						// Its complete method body was already checked, including
						// any constructor with the receiver's still-formal T.
						continue
					}
				}
				direct := map[*ast.Ident]bool{}
				c.planStockReverse(p, d, direct)
				var callableUses *scalarCallableUses
				if hasCallableFactory {
					callableUses = &scalarCallableUses{next: map[*ast.CallExpr]*ast.CallExpr{}, scheduled: map[*ast.CallExpr]bool{}}
				}
				ast.Inspect(d, func(n ast.Node) bool {
					if callableUses != nil {
						callableUses.observe(n)
					}
					if r, ok := n.(*ast.RangeStmt); ok {
						if slice := c.sliceDirectRanges[r]; slice != nil {
							direct[slice.ident] = true
						}
						if _, yes := c.sortedMapKeyRange(p, r.X); yes {
							for _, id := range c.sortedMapKeyIdents(p, r.X) {
								direct[id] = true
							}
						}
					}
					if call, ok := n.(*ast.CallExpr); ok {
						if q := c.closedSharedValueUnit; q != nil && q.constructors[call].id != nil {
							direct[q.constructors[call].id] = true
							return true
						}
						if q := c.pushSequences; q != nil && q.ids[call] != nil {
							direct[q.ids[call]] = true
							return true
						}
						if id := c.exampleIntCollectCalls[call]; id != nil {
							direct[id] = true
							return true
						}
						if id := c.exampleIntAppendSeqCalls[call]; id != nil {
							direct[id] = true
							return true
						}
						if q := c.scopedIntYield; q != nil && q.collectIDs[call] != nil {
							direct[q.collectIDs[call]] = true
							return true
						}
						if id, _, _ := (Emitter{c: c, p: p}).exactBytealgCall(call); id != nil {
							direct[id] = true
							return true
						}
						if cmp := standardCompare(p, call); cmp != nil && c.pkgs["cmp"] == nil {
							direct[cmp] = true
							return true
						}
						if id := c.standardOrderedSliceRead(p, call); id != nil {
							direct[id] = true
							return true
						}
						if c.orderedIntSliceIndexCalls[call] != nil {
							// Exempt only the selector backed by the typed direct call plan.
							id := c.exactImportedGenericArity(p, call, "slices", "Index", 2)
							if id == nil {
								c.bad(call.Pos(), "unsupported", "missing authenticated direct slices.Index selector")
							}
							direct[id] = true
							return true // Continue through the call's arguments.
						}
						if plan := c.orderedIntSliceExtremeCalls[call]; plan != nil {
							direct[plan.selector] = true
							return true
						}
						if c.nativeSpawn != nil {
							if id := c.nativeSpawn.asType[call]; id != nil {
								direct[id] = true
								return true
							}
						}
						if c.recordErrorCalls[call] != nil {
							// Only the earlier typed record-error proof can
							// exempt this exact direct selector from the
							// generic function-value rejection below.
							id := c.exactImportedGenericArity(p, call, "errors", "AsType", 1)
							if id == nil {
								c.bad(call.Pos(), "unsupported", "missing authenticated direct errors.AsType selector")
							}
							direct[id] = true
							return true
						}
						if c.mapsEqualCalls[call] != nil {
							id := c.exactImportedGenericArity(p, call, "maps", "Equal", 2)
							direct[id] = true
							return true
						}
						if q := c.exampleSortedMapSequences[call]; q != nil {
							fn, _ := d.(*ast.FuncDecl)
							if !testFile || !c.stdoutExampleSelection || q.p != p || q.fn != fn || fn == nil {
								c.bad(call.Pos(), "unsupported", "sorted map sequence escaped its selected Example")
								return true
							}
							root, _ := p.Info.Defs[fn.Name].(*types.Func)
							if _, selected := c.testExamples[root]; !selected {
								c.bad(call.Pos(), "unsupported", "sorted map sequence escaped its selected Example")
								return true
							}
							direct[q.sortedID], direct[q.seqID] = true, true
							return true
						}
						if scope := c.exampleMapsEqualCalls[call]; scope != nil {
							// The Example planner admits this call, not all uses of
							// maps.Equal. The call visit precedes the callee identifier;
							// keep walking so every argument is still checked.
							fn, _ := d.(*ast.FuncDecl)
							if !testFile || !c.stdoutExampleSelection || fn == nil || scope.fn != fn {
								c.bad(call.Pos(), "unsupported", "maps.Equal Example call escaped its selected test root")
								return true
							}
							root, _ := p.Info.Defs[fn.Name].(*types.Func)
							_, selected := c.testExamples[root]
							id := c.exactImportedGenericArity(p, call, "maps", "Equal", 2)
							inst, found := p.Info.Instances[id]
							if !selected || id == nil || !found || inst.TypeArgs.Len() != 4 {
								c.bad(call.Pos(), "unsupported", "missing authenticated direct maps.Equal Example selector")
								return true
							}
							direct[id] = true
							return true
						}
						if plan := c.mapsDeleteFuncCalls[call]; plan != nil {
							direct[plan.id] = true
							return true
						}
						if plan := c.mapsInsertAllCalls[call]; plan != nil {
							direct[plan.insert], direct[plan.all] = true, true
							return true // Keep walking the checked operands.
						}
						if id := c.standardMapsClone(p, call); id != nil {
							direct[id] = true
							c.mapsCloneOrder = true
							return true
						}
						if id := standardExactSlices(p, call); id != nil && c.pkgs["slices"] == nil {
							direct[id] = true
							return true
						}
						id := genericCallee(call.Fun)
						if id == nil {
							q := qualifiedGenericCallee(p.Info, call.Fun)
							if q != nil {
								fn, _ := p.Info.Uses[q].(*types.Func)
								if gd := decls[fn]; gd != nil && (gd.fixedStableUnique != nil || gd.closedScalarPointerIdentity || c.officialRundir && gd.layout != nil && gd.layout.direct || gd.sliceEndpoint != nil || gd.eagerPush != 0 || gd.scalarPointer != 0 || gd.scalarAddress || gd.branch != nil || gd.mutable != nil || gd.open != nil || gd.mappedCallback || gd.sliceReduction != nil || gd.liveSlice != nil || gd.mapKeys != nil || c.officialClosedScalar(gd.origin) || c.officialEmptyGeneric(gd.node, gd.origin)) {
									id = q
								}
							}
						}
						if id == nil {
							return true
						}
						fn, _ := p.Info.Uses[id].(*types.Func)
						instance, ok := p.Info.Instances[id]
						if fn == nil || !ok {
							return true
						}
						gd := decls[fn]
						if gd != nil && gd.mapKeys != nil {
							c.bindClosedGenericMapKeys(p, call, gd, decls, instance, testFile)
							direct[id] = true
							return true
						}
						if gd != nil && gd.push != 0 {
							c.bad(id.Pos(), "unsupported", pushSeqFeature+" requires a certified example pipeline")
						}
						if gd != nil && gd.sliceEndpoint != nil {
							c.bindSliceEndpoint(p, call, id, gd, instance)
							direct[id] = true
							return true
						}
						if gd != nil && gd.eagerPush != 0 {
							c.bindEagerPush(p, call, id, gd, instance)
							direct[id] = true
							return true
						}
						if gd != nil && gd.open != nil {
							c.bindOpenScalar(p, call, id, gd, instance)
							direct[id] = true
							return true
						}
						if gd != nil && gd.mappedCallback {
							c.bindMappedCallback(p, call, id, gd, instance)
							direct[id] = true
							return true
						}
						if gd != nil && gd.sliceReduction != nil {
							c.bindSliceReduction(p, call, gd, instance)
							direct[id] = true
							return true
						}
						if gd != nil && gd.liveSlice != nil {
							c.bindOpenLiveSlice(p, call, id, gd, instance)
							direct[id] = true
							return true
						}
						if gd != nil && gd.mutable != nil {
							c.bindMutableCtor(call, id, gd, instance)
							direct[id] = true
							return true
						}
						if gd != nil && gd.branch != nil {
							c.bindBranch(call, id, gd, instance)
							direct[id] = true
							return true
						}
						if gd != nil && gd.scalarPointer != 0 {
							c.bindScalarPointerHelper(p, call, id, gd, instance)
							direct[id] = true
							return true
						}
						if gd != nil && gd.scalarAddress {
							c.bindScalarAddressCall(call, id, gd, instance)
							direct[id] = true
							return true
						}
						if gd == nil || (gd.pkg != p && gd.fixedStableUnique == nil && !gd.closedScalarPointerIdentity && !(c.officialRundir && gd.layout != nil && gd.layout.direct) && !c.officialClosedScalar(gd.origin) && !c.officialEmptyGeneric(gd.node, gd.origin)) {
							c.bad(id.Pos(), "unsupported", "generic calls require a selected private function in the same Go package")
						}
						direct[id] = true
						if g := gd.callableFactory; g != nil && !callableUses.complete(p.Info, call, g) {
							c.bad(call.Pos(), "unsupported", "private scalar callable factory requires a complete immediate zero-argument call chain")
						}
						if plan := gd.fixedStableUnique; plan != nil {
							caller, ok := d.(*ast.FuncDecl)
							if !ok || len(call.Args) != 1 || instance.TypeArgs.Len() != 1 ||
								!types.Identical(instance.TypeArgs.At(0), types.Typ[types.Int]) ||
								!plan.bound(p, caller, call.Args[0]) {
								c.bad(call.Pos(), "unsupported", "bounded stable slice scan requires exact []int and a proved initial capacity covering input")
							}
							// The caller's module may emit before the specialization.
							c.usesFixedStableUnique = true
						}
						if gd.boundedSelf != nil && !boundedScalarEntry(p, call, instance) {
							c.bad(call.Pos(), "unsupported", "bounded scalar recursion requires an exact builtin integer-valued starting constant from 1 through 64")
						}
						s, ok := instance.Type.(*types.Signature)
						if !ok || call.Ellipsis.IsValid() || len(call.Args) != s.Params().Len() {
							c.bad(call.Pos(), "unsupported", "generic calls require direct scalar arguments; variadic and tuple forwarding are not lowered")
						}
						actual := map[*types.TypeParam]types.Type{}
						args := make([]string, instance.TypeArgs.Len())
						if gd.sliceIndex {
							args = closedSliceIndexArgs(p, call, instance, s)
							if args == nil {
								c.bad(id.Pos(), "unsupported", "closed generic slice index requires exact []int or []string and matching builtin elements")
							}
							c.closedSliceIndexOrder = true
						}
						var abiSizes, abiAlignments []int64
						for i := range args {
							t := instance.TypeArgs.At(i)
							if gd.sliceIndex {
								actual[gd.origin.TypeParams().At(i)] = t
								continue
							}
							if gd.layout != nil {
								key, ok := abiSizeKey(t)
								if !ok || gd.layout.direct && !genericScalar(t) {
									c.bad(id.Pos(), "unsupported", "Go ABI Sizeof type argument lacks a supported concrete identity")
								}
								size := gd.layout.value(t)
								if size < 0 {
									c.bad(id.Pos(), "unsupported", "Go ABI Sizeof overflows the selected layout")
								}
								args[i] = key
								if gd.layout.align {
									abiAlignments = append(abiAlignments, size)
								} else {
									abiSizes = append(abiSizes, size)
								}
								actual[gd.origin.TypeParams().At(i)] = t
								continue
							}
							if gd.closedScalarPointerIdentity {
								if scalarPointerElem(t) == nil {
									c.bad(id.Pos(), "unsupported", "closed scalar pointer identity requires an exact builtin scalar pointee")
								}
								actual[gd.origin.TypeParams().At(i)] = t
								args[i] = types.TypeString(t, nil)
								continue
							}
							if gd.byteIndexed {
								key := genericByteIndexType(t)
								if key == "" {
									c.bad(id.Pos(), "unsupported", "generic byte-indexed calls require builtin string or []byte")
								}
								actual[gd.origin.TypeParams().At(i)] = t
								args[i] = key
								c.byteIndexedGenericOrder = true
								continue
							}
							helper := c.testHelpers[fn]
							if !genericScalar(t) && (helper == nil || !c.checkPlainRecord(t, false)) {
								c.bad(id.Pos(), "unsupported", "generic type arguments require scalars or concrete test-helper flat records")
							}
							actual[gd.origin.TypeParams().At(i)] = t
							if b, ok := t.(*types.Basic); ok {
								args[i] = types.Typ[b.Kind()].Name()
							} else {
								args[i] = types.TypeString(t, func(p *types.Package) string { return p.Path() })
							}
						}
						encoded, _ := json.Marshal([]any{gd.pkg.ImportPath, fn.Name(), args})
						key := string(encoded)
						spec := gd.specs[key]
						if spec == nil {
							spec = &genericSpec{Package: gd.pkg.ImportPath, Function: fn.Name(), TypeArgs: args, Symbol: fmt.Sprintf("_g_spec_%x", sha256.Sum256(encoded)), TestOnly: testFile, GoABISizes: abiSizes, GoABIAlignments: abiAlignments, actual: actual, signature: s, helper: c.testHelpers[fn], sliceIndex: gd.sliceIndex}
							spec.totalByteIndexPrefix = gd.totalByteIndexPrefix
							gd.specs[key] = spec
						}
						if !testFile {
							spec.TestOnly = false
						}
						c.genericCalls[call] = spec
						if gd.callableFactory != nil {
							// Do not turn on the order guard for an unused
							// template, or before the direct call is proved.
							c.scalarCallableFactoryOrder = true
						}
					}
					if id, ok := n.(*ast.Ident); ok {
						if _, ok := p.Info.Instances[id]; ok && !direct[id] &&
							(c.closedBinaryNamed == nil || !c.closedBinaryNamed.referenceIDs[id]) {
							if _, ok := p.Info.Uses[id].(*types.Func); ok {
								c.bad(id.Pos(), "unsupported", "generic function values are not lowered")
							}
						}
					}
					return true
				})
			}
		}
	}
	// A matched declaration with no retained concrete call used to be
	// rejected by generic admission. Do not silently erase it and publish
	// a graph that never activated the slice-index guards. Walk source
	// order, not the declaration map, when reporting multiple misses.
	for _, key := range c.keys() {
		for _, file := range c.pkgs[key].Files {
			for _, d := range file.Decls {
				if f, ok := d.(*ast.FuncDecl); ok {
					if gd := c.genericDecls[f]; gd != nil && gd.fixedStableUnique != nil && len(gd.specs) == 0 {
						c.bad(f.Pos(), "unsupported", "bounded stable slice scan requires at least one proved concrete call")
					}
					if gd := c.genericDecls[f]; gd != nil && gd.sliceIndex && len(gd.specs) == 0 {
						c.bad(f.Pos(), "unsupported", "closed generic slice index requires at least one selected concrete direct call")
					}
					if gd := c.genericDecls[f]; gd != nil && gd.mapKeys != nil && len(gd.specs) == 0 {
						c.bad(f.Pos(), "unsupported", closedGenericMapKeysFeature+" requires a reached concrete specialization")
					}
				}
			}
		}
	}
	c.emitABISizeReceipt()
}
func (e Emitter) actualType(t types.Type) types.Type {
	if len(e.genericActual) == 0 || t == nil {
		return t
	}
	switch v := t.(type) {
	case *types.TypeParam:
		if a := e.genericActual[v]; a != nil {
			return a
		}
	case *types.Pointer:
		if e.mutableRecordEmission {
			if a := e.actualType(v.Elem()); a != v.Elem() {
				return types.NewPointer(a)
			}
		}
	case *types.Slice:
		if a := e.actualType(v.Elem()); a != v.Elem() {
			return types.NewSlice(a)
		}
	case *types.Named:
		a := make([]types.Type, v.TypeArgs().Len())
		changed := false
		for i := range a {
			old := v.TypeArgs().At(i)
			a[i] = e.actualType(old)
			changed = changed || a[i] != old
		}
		if changed {
			n, err := types.Instantiate(e.c.genericContext, v.Origin(), a, true)
			if err != nil {
				fail("generic-substitution", err.Error())
			}
			return n
		}
	case *types.Signature:
		sub := func(t *types.Tuple) (*types.Tuple, bool) {
			rows := make([]*types.Var, t.Len())
			changed := false
			for i := range rows {
				old := t.At(i)
				a := e.actualType(old.Type())
				changed = changed || a != old.Type()
				rows[i] = types.NewVar(old.Pos(), old.Pkg(), old.Name(), a)
			}
			if !changed {
				return t, false
			}
			return types.NewTuple(rows...), true
		}
		if v.Recv() == nil && v.TypeParams().Len() == 0 {
			p, a := sub(v.Params())
			r, b := sub(v.Results())
			if a || b {
				return types.NewSignatureType(nil, nil, nil, p, r, v.Variadic())
			}
		}
	}
	return t
}

func (e Emitter) loweringGeneric(d *genericDecl, s *genericSpec) (string, bool) {
	if plan := d.fixedStableUnique; plan != nil {
		e.c.usesSlice = true
		return "pub(crate) fn " + s.Symbol + "(input: crate::go_slice::Slice<i64>) -> crate::go_slice::Slice<i64> {\n" + plan.rustBody() + "}\n", true
	}
	q := *e.p
	info := *q.Info
	info.Types = make(map[ast.Expr]types.TypeAndValue)
	e.genericActual = s.actual
	e.mapKeysDecl, e.mapKeysChild = d.mapKeys, s.mapKeysChild
	if d.boundedSelf != nil {
		e.boundedSelfCall, e.boundedSelfSpec = d.boundedSelf, s
	}
	e.abiPlan = d.layout
	e.genericName = s.Symbol
	e.emissionTestOnly = e.emissionTestOnly || s.TestOnly
	// Preserve original Defs, Uses and variables; alter only the visible types
	// for expressions in this one specialization.
	ast.Inspect(d.node.Body, func(n ast.Node) bool {
		if x, ok := n.(ast.Expr); ok {
			if tv, ok := q.Info.Types[x]; ok {
				tv.Type = e.actualType(tv.Type)
				info.Types[x] = tv
			}
		}
		return true
	})
	q.Info = &info
	e.p = &q
	if plan := d.callableFactory; plan != nil {
		return e.emitScalarCallableFactory(plan, s.Symbol), true
	}
	return e.fun(d.node)
}
func (e Emitter) emitGenericCall(n *ast.CallExpr, s *genericSpec) string {
	if s.sliceEndpoint {
		return e.emitSliceEndpoint(n, s)
	}
	if s.eagerPush != nil {
		return e.emitEagerPush(n, s)
	}
	if s.mappedCallback != nil {
		return e.emitMappedCallback(n, s)
	}
	if s.sliceReduction != nil {
		return e.emitSliceReduction(n, s)
	}
	if s.liveSlice {
		return e.emitOpenLiveSliceCall(n, s)
	}
	if s.open != nil {
		return e.emitOpenScalarCall(n, s)
	}
	if s.branch != nil {
		return e.emitBranchCall(n, s)
	}
	if s.helper != nil {
		return "crate::" + packageName(s.Package) + "::" + s.Symbol + "(" + strings.Join(e.emitTestHelperArgs(n, s.signature, s.helper), ", ") + ")"
	}
	if s.sliceIndex {
		e.checkSiblingTrapOrder(n.Args, "closed generic slice index mixes calls with potentially trapping operands")
	}
	args := make([]string, len(n.Args))
	for i, a := range n.Args {
		args[i] = e.eval(a, s.signature.Params().At(i).Type())
	}
	symbol := s.Symbol
	if s.scalarPointer {
		symbol += "::<" + e.valueType(s.openType, n) + ">"
	}
	return "crate::" + packageName(s.Package) + "::" + symbol + "(" + strings.Join(args, ", ") + ")"
}
func sortedSpecs(d *genericDecl) []*genericSpec {
	keys := make([]string, 0, len(d.specs))
	for k := range d.specs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]*genericSpec, 0, len(keys))
	for _, k := range keys {
		out = append(out, d.specs[k])
	}
	return out
}
