package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
)

// A capacity traversal owns these facts for its current file. Build them
// lazily for conversions that reach the decoder proof. A later traversal
// builds fresh facts from the checked AST.
type byteDecoderViewPass map[ast.Node]*byteDecoderViewBounds

// Prove that copying exactly len(s) bytes preserves all observations of a
// local conversion. Use the current checked tree, without a source-line cache,
// and leave the existing conversion, slice bounds checks and decoders intact.
func (c *Compiler) byteCapacityDecoderViews(p *Package, conversion *ast.CallExpr, parents []ast.Node, pass *byteDecoderViewPass) bool {
	stock := c.pkgs["unicode/utf8"]
	if (!c.hasStandardAuditUTF8 && stock == nil) || len(conversion.Args) != 1 || !goBytes(p.Info.TypeOf(conversion)) {
		return false
	}
	source := decoderViewVar(p.Info, conversion.Args[0])
	if source == nil || source.Pkg() != p.Type || source.Parent() == p.Type.Scope() {
		return false
	}
	var binding *ast.AssignStmt
	for i := len(parents) - 1; i >= 0; i-- {
		if _, ok := parents[i].(*ast.ParenExpr); !ok {
			binding, _ = parents[i].(*ast.AssignStmt)
			break
		}
	}
	header := decoderViewDefinition(p.Info, binding, conversion)
	if header == nil {
		return false
	}
	for i := len(parents) - 1; i >= 0; i-- {
		switch fn := parents[i].(type) {
		case *ast.FuncDecl:
			return pass.prove(c, p, fn, fn.Body, source, header)
		case *ast.FuncLit:
			return pass.prove(c, p, fn, fn.Body, source, header)
		}
	}
	return false
}

type byteDecoderViewBounds struct {
	function     ast.Node
	info         *types.Info
	parent       map[ast.Node]ast.Node
	copies       map[*types.Var]*ast.AssignStmt
	writes       map[*types.Var][]ast.Node
	origins      map[*types.Var]*types.Var
	usesByOrigin map[*types.Var][]*ast.Ident
	valid        bool
}

func (pass *byteDecoderViewPass) prove(c *Compiler, p *Package, function ast.Node, body *ast.BlockStmt, source, header *types.Var) bool {
	if !decoderViewLocal(function, source) {
		return false
	}
	bounds := (*pass)[function]
	if bounds == nil {
		bounds = collectByteDecoderViewBounds(p.Info, function, body)
		if *pass == nil {
			*pass = make(byteDecoderViewPass)
		}
		(*pass)[function] = bounds
	}
	return bounds.proves(c, p, source, header)
}

func collectByteDecoderViewBounds(info *types.Info, function ast.Node, body *ast.BlockStmt) *byteDecoderViewBounds {
	bounds := &byteDecoderViewBounds{
		function: function,
		info:     info,
		parent:   parentNodes(body),
		copies:   make(map[*types.Var]*ast.AssignStmt),
		writes:   make(map[*types.Var][]ast.Node),
		valid:    true,
	}
	var uses []*ast.Ident
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BranchStmt:
			bounds.valid = bounds.valid && n.Tok != token.GOTO
		case *ast.AssignStmt:
			if len(n.Rhs) == 1 && decoderViewVar(info, n.Rhs[0]) != nil {
				if dst := decoderViewDefinition(info, n, ast.Unparen(n.Rhs[0])); dst != nil {
					bounds.copies[dst] = n
				}
			}
		case *ast.Ident:
			if v, ok := info.Uses[n].(*types.Var); ok {
				if write := bounds.write(n); write != nil {
					bounds.writes[v] = append(bounds.writes[v], write)
				}
				if goBytes(v.Type()) {
					uses = append(uses, n)
				}
			}
		}
		return true
	})
	if !bounds.valid {
		return bounds
	}

	// A write anywhere in the function can cut an alias edge. Resolve
	// copies only after that scan, including the scalar bound copies.
	bounds.origins = make(map[*types.Var]*types.Var, len(bounds.copies))
	for v := range bounds.copies {
		if bounds.resolveOrigin(v) == nil {
			bounds.valid = false
			return bounds
		}
	}
	bounds.usesByOrigin = make(map[*types.Var][]*ast.Ident)
	for _, id := range uses {
		root := bounds.origin(id)
		bounds.usesByOrigin[root] = append(bounds.usesByOrigin[root], id)
	}
	return bounds
}

func (bounds byteDecoderViewBounds) proves(c *Compiler, p *Package, source, header *types.Var) bool {
	if !bounds.valid || len(bounds.writes[source]) != 0 {
		return false
	}
	sawDecoder := false
	for _, id := range bounds.usesByOrigin[header] {
		if bounds.inClosure(id) {
			return false
		}
		x := outerRuneRowExpr(id, bounds.parent)
		switch use := bounds.parent[x].(type) {
		case *ast.AssignStmt:
			dst := decoderViewDefinition(p.Info, use, id)
			// A new header copy is safe only if no path rebinds it. In
			// particular an assignment at a join has no known origin.
			if dst == nil || len(bounds.writes[dst]) != 0 {
				return false
			}
		case *ast.CallExpr:
			if !decoderViewLength(p.Info, x, use) {
				return false
			}
		case *ast.SliceExpr:
			if use.X != x || use.Slice3 || !bounds.view(c, p, use, source) {
				return false
			}
			sawDecoder = true
		default:
			return false
		}
	}
	return sawDecoder
}

func decoderViewVar(info *types.Info, x ast.Expr) *types.Var {
	id, _ := ast.Unparen(x).(*ast.Ident)
	v, _ := info.Uses[id].(*types.Var)
	return v
}

func decoderViewDefinition(info *types.Info, stmt *ast.AssignStmt, rhs ast.Expr) *types.Var {
	if stmt == nil || stmt.Tok != token.DEFINE || len(stmt.Lhs) != 1 ||
		len(stmt.Rhs) != 1 || ast.Unparen(stmt.Rhs[0]) != rhs {
		return nil
	}
	id, _ := stmt.Lhs[0].(*ast.Ident)
	if id == nil || id.Name == "_" {
		return nil
	}
	v, _ := info.Defs[id].(*types.Var)
	return v
}

func decoderViewLength(info *types.Info, input ast.Expr, n *ast.CallExpr) bool {
	if n == nil || len(n.Args) != 1 || n.Args[0] != input || n.Ellipsis.IsValid() {
		return false
	}
	id, _ := ast.Unparen(n.Fun).(*ast.Ident)
	return info.Uses[id] == types.Universe.Lookup("len")
}

func (b byteDecoderViewBounds) write(id *ast.Ident) ast.Node {
	x := outerRuneRowExpr(id, b.parent)
	switch n := b.parent[x].(type) {
	case *ast.AssignStmt:
		if slices.Contains(n.Lhs, x) {
			return n
		}
	case *ast.RangeStmt:
		if n.Key == x || n.Value == x {
			return n
		}
	case *ast.IncDecStmt:
		return n
	case *ast.SelectorExpr:
		// Selecting a pointer method on a value implicitly takes &x.
		// A method value retains that address even before it is called.
		if sel := b.info.Selections[n]; n.X == x && sel != nil && sel.Kind() == types.MethodVal {
			sig := sel.Obj().Type().(*types.Signature)
			if _, pointer := types.Unalias(sig.Recv().Type()).(*types.Pointer); pointer {
				return n
			}
		}
	case *ast.UnaryExpr:
		if n.Op == token.AND {
			return n
		}
	}
	return nil
}

func (b byteDecoderViewBounds) origin(x ast.Expr) *types.Var {
	v := decoderViewVar(b.info, x)
	if root, ok := b.origins[v]; ok {
		return root
	}
	return v
}

func (b byteDecoderViewBounds) resolveOrigin(v *types.Var) *types.Var {
	if root, ok := b.origins[v]; ok {
		return root
	}
	copy := b.copies[v]
	if copy == nil || len(b.writes[v]) != 0 {
		return v
	}
	// A checked short declaration can only read an earlier binding. A
	// cycle in a changed tree invalidates these facts.
	b.origins[v] = nil
	root := b.resolveOrigin(decoderViewVar(b.info, copy.Rhs[0]))
	b.origins[v] = root
	return root
}

func (b byteDecoderViewBounds) view(c *Compiler, p *Package, view *ast.SliceExpr, source *types.Var) bool {
	x := outerRuneRowExpr(view, b.parent)
	call, _ := b.parent[x].(*ast.CallExpr)
	if call == nil || len(call.Args) != 1 || call.Args[0] != x {
		return false
	}
	op := c.checkedByteViewDecoder(p, call)
	var direction ast.Node
	for n := b.parent[call]; n != nil; n = b.parent[n] {
		switch n := n.(type) {
		case *ast.RangeStmt:
			if op == utf8DecodeFirstSlice && direction == nil {
				direction = n
			}
		case *ast.ForStmt:
			if op == utf8DecodeLastSlice && direction == nil {
				direction = n
			}
		}
	}
	switch loop := direction.(type) {
	case *ast.RangeStmt:
		index := b.origin(view.Low)
		key, _ := loop.Key.(*ast.Ident)
		return view.High == nil && index != nil && b.info.Defs[key] == index &&
			loop.Tok == token.DEFINE && len(b.writes[index]) == 0 &&
			decoderViewVar(b.info, loop.X) == source
	case *ast.ForStmt:
		return (view.Low == nil || b.zero(view.Low)) && b.reverse(loop, call, view.High, source)
	}
	return false
}

// Writes outside this function are not in the checked body. In
// particular a captured or package variable is not a local bound.
func decoderViewLocal(function ast.Node, v *types.Var) bool {
	return v != nil && v.Pos() >= function.Pos() && v.Pos() < function.End()
}

func (b byteDecoderViewBounds) zero(x ast.Expr) bool {
	v := b.info.Types[x].Value
	return v != nil && v.Kind() == constant.Int && constant.Sign(v) == 0
}

// A nonempty prefix decoded by DecodeLastRune yields width in [1, end].
// Keep the decoded width, captured bound and update in the same iteration,
// with every assignment to the cursor accounted for, including in branches.
func (b byteDecoderViewBounds) reverse(loop *ast.ForStmt, call *ast.CallExpr, high ast.Expr, source *types.Var) bool {
	cursor := b.origin(high)
	test, _ := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	init, _ := loop.Init.(*ast.AssignStmt)
	if !decoderViewLocal(b.function, cursor) || loop.Post != nil || test == nil || test.Op != token.GTR ||
		decoderViewVar(b.info, test.X) != cursor || !b.zero(test.Y) ||
		init == nil || (init.Tok != token.DEFINE && init.Tok != token.ASSIGN) || len(init.Lhs) != len(init.Rhs) {
		return false
	}
	var length *ast.CallExpr
	for i, x := range init.Lhs {
		// Assignment stores run left to right, including repeated targets.
		if id, ok := ast.Unparen(x).(*ast.Ident); ok && b.info.ObjectOf(id) == cursor {
			length, _ = ast.Unparen(init.Rhs[i]).(*ast.CallExpr)
		}
	}
	if length == nil || len(length.Args) != 1 || !decoderViewLength(b.info, length.Args[0], length) ||
		decoderViewVar(b.info, length.Args[0]) != source {
		return false
	}
	decode, _ := b.parent[outerRuneRowExpr(call, b.parent)].(*ast.AssignStmt)
	decodeAt := slices.Index(loop.Body.List, ast.Stmt(decode))
	if decodeAt < 0 || decode.Tok != token.DEFINE || len(decode.Lhs) != 2 ||
		len(decode.Rhs) != 1 || ast.Unparen(decode.Rhs[0]) != call {
		return false
	}
	id, _ := decode.Lhs[1].(*ast.Ident)
	width, _ := b.info.Defs[id].(*types.Var)
	if width == nil || id.Name == "_" || len(b.writes[width]) != 0 {
		return false
	}
	before := decodeAt
	for v := decoderViewVar(b.info, high); v != cursor; {
		copy := b.copies[v]
		at := slices.Index(loop.Body.List[:before], ast.Stmt(copy))
		if at < 0 {
			return false
		}
		before = at
		v = decoderViewVar(b.info, copy.Rhs[0])
	}
	var step *ast.AssignStmt
	for _, write := range b.writes[cursor] {
		// Taking its address or rebinding it through a closure can
		// change the cursor from within the loop at another AST site.
		switch write.(type) {
		case *ast.UnaryExpr, *ast.SelectorExpr:
			return false
		}
		if b.inClosure(write) {
			return false
		}
		if !b.inside(write, loop.Body) {
			continue // The loop initializer overwrites earlier values.
		}
		update, ok := write.(*ast.AssignStmt)
		if step != nil || !ok || update.Tok != token.SUB_ASSIGN ||
			len(update.Lhs) != 1 || len(update.Rhs) != 1 || decoderViewVar(b.info, update.Rhs[0]) != width ||
			!slices.Contains(loop.Body.List[decodeAt+1:], ast.Stmt(update)) {
			return false
		}
		step = update
	}
	return step != nil
}

func (b byteDecoderViewBounds) inside(n, ancestor ast.Node) bool {
	for n = b.parent[n]; n != nil; n = b.parent[n] {
		if n == ancestor {
			return true
		}
	}
	return false
}

func (b byteDecoderViewBounds) inClosure(n ast.Node) bool {
	for n = b.parent[n]; n != nil; n = b.parent[n] {
		if _, ok := n.(*ast.FuncLit); ok {
			return true
		}
	}
	return false
}

func (c *Compiler) checkedByteViewDecoder(p *Package, call *ast.CallExpr) utf8RuneOperation {
	if op := c.exactUTF8RuneOperation(p, call); op != 0 {
		return op
	}
	// A selected stock suite can call the translated decoder directly
	// through a dot import or from the same package. Bind the checked
	// function from the sole, exact stock parser input so another file
	// cannot change the declarations available in the decoder body.
	const pkg = "unicode/utf8"
	stock := c.pkgs[pkg]
	if stock == nil || !stock.Standard || !stock.Goroot || len(stock.Files) != 1 ||
		(p != stock && p.externalOwner != stock) || call.Ellipsis.IsValid() {
		return 0
	}
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	fn, _ := p.Info.Uses[id].(*types.Func)
	if fn == nil || fn.Pkg() != stock.Type || stock.Type.Scope().Lookup(fn.Name()) != fn {
		return 0
	}
	var op utf8RuneOperation
	switch fn.Name() {
	case "DecodeRune":
		op = utf8DecodeFirstSlice
	case "DecodeLastRune":
		op = utf8DecodeLastSlice
	default:
		return 0
	}
	const file = "utf8.go"
	path := filepath.Join(stock.Dir, file)
	if c.fs.PositionFor(fn.Pos(), false).Filename == path &&
		fmt.Sprintf("%x", sha256.Sum256(c.parsedByteCapInputs[path])) == stockTestByteCapacitySources[pkg][file] {
		return op
	}
	return 0
}
