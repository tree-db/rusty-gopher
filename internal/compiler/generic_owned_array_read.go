package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type closedGenericArrayRead struct {
	declaration *ast.DeclStmt
	read        *ast.IndexExpr
}

const closedGenericArrayMaxExtent = 64

// A zero-initialized fixed int value is owned by this scalar specialization
// if its only use in the body is the exact final scalar load. The rest of the
// function still goes through the ordinary generic body checker.
func planClosedGenericArrayRead(p *Package, f *ast.FuncDecl, sig *types.Signature) *closedGenericArrayRead {
	if f.Recv != nil || f.Body == nil || len(f.Body.List) < 2 || sig.Variadic() ||
		sig.TypeParams().Len() == 0 || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
		return nil
	}
	decl, _ := f.Body.List[0].(*ast.DeclStmt)
	last, _ := f.Body.List[len(f.Body.List)-1].(*ast.ReturnStmt)
	if decl == nil || last == nil || len(last.Results) != 1 {
		return nil
	}
	d, _ := decl.Decl.(*ast.GenDecl)
	if d == nil || d.Tok != token.VAR || len(d.Specs) != 1 {
		return nil
	}
	spec, _ := d.Specs[0].(*ast.ValueSpec)
	if spec == nil || len(spec.Names) != 1 || len(spec.Values) != 0 || spec.Type == nil {
		return nil
	}
	template, _ := ast.Unparen(spec.Type).(*ast.ArrayType)
	if template == nil || template.Len == nil {
		return nil
	}
	info := p.Info
	owner, _ := info.Defs[spec.Names[0]].(*types.Var)
	if owner == nil || owner.Pkg() != p.Type || owner.Parent() == nil || owner.Parent() == p.Type.Scope() {
		return nil
	}
	typ, _ := owner.Type().(*types.Array)
	if typ == nil || !types.Identical(info.TypeOf(spec.Type), typ) ||
		!types.Identical(typ.Elem(), types.Typ[types.Int]) || typ.Len() <= 0 || typ.Len() > closedGenericArrayMaxExtent {
		return nil
	}
	declared := info.Types[template.Len].Value
	if declared == nil || declared.Kind() != constant.Int {
		return nil
	}
	n, exact := constant.Int64Val(declared)
	if !exact || n != typ.Len() {
		return nil
	}
	read, _ := ast.Unparen(last.Results[0]).(*ast.IndexExpr)
	if read == nil || !types.Identical(info.TypeOf(read), types.Typ[types.Int]) {
		return nil
	}
	base, _ := ast.Unparen(read.X).(*ast.Ident)
	if base == nil || info.Uses[base] != owner {
		return nil
	}
	index, ok := closedGenericArrayConstantIndex(p, read.Index)
	if !ok || index < 0 || index >= n {
		return nil
	}
	// No whole-array copies, address formation, writes, other indexing,
	// or capture of this owner in intermediate statements.
	uses := 0
	valid := true
	ast.Inspect(f.Body, func(node ast.Node) bool {
		if !valid {
			return false
		}
		if id, ok := node.(*ast.Ident); ok && info.Uses[id] == owner {
			uses++
			valid = id == base
		}
		return valid
	})
	if !valid || uses != 1 {
		return nil
	}
	return &closedGenericArrayRead{declaration: decl, read: read}
}

// Prove a static in-bounds index without replacing the original expression
// in the emitter. Existing pure IIFE typing remains responsible for the
// nested result, its conversion and its actual evaluation.
func closedGenericArrayConstantIndex(p *Package, x ast.Expr) (int64, bool) {
	for depth := immediateScalarResultDepth; depth > 0; depth-- {
		x = ast.Unparen(x)
		if value := p.Info.Types[x].Value; value != nil {
			if value.Kind() != constant.Int {
				return 0, false
			}
			return constant.Int64Val(value)
		}
		call, _ := x.(*ast.CallExpr)
		if call == nil {
			return 0, false
		}
		tail, result := immediateScalarValue(p, call, nil, depth)
		if tail == nil || !types.Identical(result, types.Typ[types.Int]) {
			return 0, false
		}
		x = tail
	}
	return 0, false
}
