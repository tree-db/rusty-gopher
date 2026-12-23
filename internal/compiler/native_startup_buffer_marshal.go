package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// One physical stock bytes binding. The zero Buffer is lent only as the
// prechecked immediate encoder's writer, then its real slice is returned.
type nativeStartupBufferMarshal struct {
	compiler *Compiler
	p        *Package
	file     *ast.File
	spec     *ast.ImportSpec
	binding  *types.PkgName
	owners   *closedEncoderWriterPlan
	decl     *ast.FuncDecl
	local    *types.Var
	read     *ast.CallExpr
}

func planStartupBufferMarshal(p *Package, f *ast.File, spec *ast.ImportSpec,
	owners *closedEncoderWriterPlan,
) *nativeStartupBufferMarshal {
	if p == nil || p.Type == nil || p.Info == nil || f == nil || spec == nil ||
		owners == nil || owners.owner == nil || owners.owner.Obj().Pkg() != p.Type ||
		!slices.Contains(p.Files, f) || spec.Name != nil && (spec.Name.Name == "_" || spec.Name.Name == ".") {
		return nil
	}
	var physical bool
	for _, im := range f.Imports {
		physical = physical || im == spec
	}
	binding := checkedInitImport(p, spec)
	if !physical || binding == nil || binding.Imported() == nil || binding.Imported().Path() != "bytes" {
		return nil
	}
	stock := binding.Imported()
	obj, _ := stock.Scope().Lookup("Buffer").(*types.TypeName)
	if obj == nil || obj.IsAlias() {
		return nil
	}
	buf, _ := obj.Type().(*types.Named)
	if buf == nil {
		return nil
	}

	parents := parentNodes(f)
	info := p.Info
	var owned *nativeStartupBufferMarshal
	for node := range ast.Preorder(f) {
		id, ok := node.(*ast.Ident)
		if !ok || info.Uses[id] != binding {
			continue
		}
		// The qualifier can occur only at the direct named type of
		// the zero owner. No other use of this physical import is admitted.
		sel, _ := parents[id].(*ast.SelectorExpr)
		if sel == nil || sel.X != id || info.Selections[sel] != nil || info.Uses[sel.Sel] != obj || owned != nil {
			return nil
		}
		site := planStartupBufferMarshalAt(p, f, spec, binding, owners, sel, buf, parents)
		if site == nil {
			return nil
		}
		owned = site
	}
	return owned
}

func planStartupBufferMarshalAt(p *Package, f *ast.File, spec *ast.ImportSpec, binding *types.PkgName,
	owners *closedEncoderWriterPlan, typ *ast.SelectorExpr, buf *types.Named, parents map[ast.Node]ast.Node,
) *nativeStartupBufferMarshal {
	info := p.Info
	v, _ := parents[typ].(*ast.ValueSpec)
	if v == nil || v.Type != typ || len(v.Names) != 1 || len(v.Values) != 0 {
		return nil
	}
	local, _ := info.Defs[v.Names[0]].(*types.Var)
	if local == nil || local.Name() == "_" || local.Pkg() != p.Type ||
		local.Parent() == nil || local.Parent() == p.Type.Scope() || !types.Identical(local.Type(), buf) {
		return nil
	}
	gen, _ := parents[v].(*ast.GenDecl)
	if gen == nil || gen.Tok != token.VAR || len(gen.Specs) != 1 {
		return nil
	}
	stmt, _ := parents[gen].(*ast.DeclStmt)
	if stmt == nil {
		return nil
	}
	body, _ := parents[stmt].(*ast.BlockStmt)
	if body == nil || len(body.List) != 3 || body.List[0] != stmt {
		return nil
	}
	decl, _ := parents[body].(*ast.FuncDecl)
	if decl == nil || decl.Body != body || decl.Recv != nil {
		return nil
	}
	fn, _ := info.Defs[decl.Name].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() {
		return nil
	}
	sig, _ := fn.Type().(*types.Signature)
	anyType := types.Universe.Lookup("any").Type()
	errType := types.Universe.Lookup("error").Type()
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 1 || !types.Identical(sig.Params().At(0).Type(), anyType) ||
		sig.Results().Len() != 2 || sig.Results().At(0).Name() != "" || sig.Results().At(1).Name() != "" ||
		!goBytes(sig.Results().At(0).Type()) || !types.Identical(sig.Results().At(1).Type(), errType) {
		return nil
	}
	encodeStmt, _ := body.List[1].(*ast.ExprStmt)
	if encodeStmt == nil {
		return nil
	}
	encode, _ := ast.Unparen(encodeStmt.X).(*ast.CallExpr)
	if encode == nil || encode.Ellipsis.IsValid() || len(encode.Args) != 1 {
		return nil
	}
	value, _ := ast.Unparen(encode.Args[0]).(*ast.Ident)
	if value == nil || info.Uses[value] != sig.Params().At(0) {
		return nil
	}
	selector, _ := ast.Unparen(encode.Fun).(*ast.SelectorExpr)
	if selector == nil || !encoderWriterCallThroughOwner(info, selector, parents, owners.owner) {
		return nil
	}
	s := info.Selections[selector]
	if s == nil || !encoderOwnedPtr(s.Recv(), owners.owner) {
		return nil
	}
	msig, _ := s.Obj().Type().(*types.Signature)
	if msig == nil || msig.Params().Len() != 1 || !types.Identical(msig.Params().At(0).Type(), anyType) ||
		msig.Results().Len() != 0 || msig.Variadic() {
		return nil
	}
	addr, _ := ast.Unparen(selector.X).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return nil
	}
	box, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
	if box == nil {
		return nil
	}
	choice := owners.boxes[box]
	if choice.expression == nil || choice.family != encoderWriterBuffer || choice.concrete != buf {
		return nil
	}
	view, _ := ast.Unparen(choice.expression).(*ast.UnaryExpr)
	if view == nil || view.Op != token.AND {
		return nil
	}
	seedUse, _ := ast.Unparen(view.X).(*ast.Ident)
	if seedUse == nil || info.Uses[seedUse] != local {
		return nil
	}

	ret, _ := body.List[2].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 2 {
		return nil
	}
	nilID, _ := ast.Unparen(ret.Results[1]).(*ast.Ident)
	if nilID == nil || info.Uses[nilID] != types.Universe.Lookup("nil") {
		return nil
	}
	read, _ := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if read == nil || len(read.Args) != 0 || read.Ellipsis.IsValid() {
		return nil
	}
	method, _ := ast.Unparen(read.Fun).(*ast.SelectorExpr)
	if method == nil {
		return nil
	}
	recv, _ := ast.Unparen(method.X).(*ast.Ident)
	bs := info.Selections[method]
	if recv == nil || info.Uses[recv] != local || bs == nil || bs.Kind() != types.MethodVal ||
		len(bs.Index()) != 1 || !info.Types[recv].Addressable() ||
		!types.Identical(bs.Recv(), buf) {
		return nil
	}
	bytesFn, _ := bs.Obj().(*types.Func)
	canonical := types.NewMethodSet(types.NewPointer(buf)).Lookup(binding.Imported(), "Bytes")
	if bytesFn == nil || bytesFn.Name() != "Bytes" || bytesFn.Pkg() != binding.Imported() ||
		canonical == nil || bytesFn != canonical.Obj() {
		return nil
	}
	bsig, _ := bytesFn.Type().(*types.Signature)
	if bsig == nil || bsig.Recv() == nil || !types.Identical(bsig.Recv().Type(), types.NewPointer(buf)) ||
		bsig.Variadic() || bsig.Params().Len() != 0 || bsig.Results().Len() != 1 ||
		!goBytes(bsig.Results().At(0).Type()) {
		return nil
	}
	for node := range ast.Preorder(body) {
		if id, ok := node.(*ast.Ident); ok && info.Uses[id] == local && id != seedUse && id != recv {
			return nil
		}
	}
	return &nativeStartupBufferMarshal{
		p: p, file: f, spec: spec, binding: binding, owners: owners, decl: decl, local: local, read: read,
	}
}

func (c *Compiler) prepareNativeStartupBufferMarshal(p *Package, owners *closedEncoderWriterPlan) *nativeStartupBufferMarshal {
	if c == nil || p == nil || !c.stockFreshFormatBytes || c.pkgs["bytes"] != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || c.heapGoRoot == "" {
		return nil
	}
	var chosen *nativeStartupBufferMarshal
	for _, f := range p.Files {
		for _, spec := range f.Imports {
			if candidate := planStartupBufferMarshal(p, f, spec, owners); candidate != nil {
				if chosen != nil {
					return nil
				}
				chosen = candidate
			}
		}
	}
	if chosen == nil || !pinnedNativeStartupBufferMarshal(c.heapGoRoot) {
		return nil
	}
	chosen.compiler = c
	return chosen
}

func (q *nativeStartupBufferMarshal) owns(c *Compiler, p *Package, f *ast.File, spec *ast.ImportSpec) bool {
	return q != nil && c != nil && q.compiler == c && q.p == p && q.file == f && q.spec == spec &&
		checkedInitImport(p, spec) == q.binding
}

// This is not an installer. Final activation still requires the exact
// completed Writer/Preview/panic ticket and a checked production init.
func (q *nativeStartupBufferMarshal) withWriter(c *Compiler, init *closedPackageInitPlan,
	w *closedEncoderWriterEmission,
) *closedEncoderWriterEmission {
	if q == nil || c == nil || q.compiler != c || init == nil || init.stockTestOnly ||
		w == nil || w.p != q.p || w.owners != q.owners || w.init != init || !w.panics.complete() ||
		w.marshalBuffer != nil || !q.owns(c, q.p, q.file, q.spec) ||
		c.pkgs["bytes"] != nil || c.heapProfileName != heapMode || c.heapClasses == "" {
		return nil
	}
	copy := *w
	copy.marshalBuffer = q
	return &copy
}

func (e Emitter) nativeStartupMarshalLocal(f *ast.FuncDecl, v *types.Var) bool {
	w := e.closedEncoderWriterPlan()
	return w != nil && w.marshalBuffer != nil && w.marshalBuffer.decl == f && w.marshalBuffer.local == v
}

func (e Emitter) nativeStartupMarshalRead(n *ast.CallExpr, receiver ast.Expr) bool {
	w := e.closedEncoderWriterPlan()
	return w != nil && w.marshalBuffer != nil && w.marshalBuffer.read == n &&
		e.localByteBuffer(receiver) == w.marshalBuffer.local
}

func pinnedNativeStartupBufferMarshal(goRoot string) bool {
	if !filepath.IsAbs(goRoot) {
		return false
	}
	pins := map[string]struct {
		size int64
		hash string
	}{
		"buffer.go": {16922, ownedBufferHash},
		"bytes.go":  {36356, "2228844174e0f9b5e751bade463cb9ad5f0cd8ef209f5cabcb3cc18d8844438c"},
		"iter.go":   {3642, "628f8dc51af2c70325050c0125340ec01c6a7da84c53f2f5ae3ec040c7e5fc6f"},
		"reader.go": {3977, "5b42a3100971836c10b1e0d3699b46cffd41c8be23d09e1642ee42ff795dc6ab"},
	}
	dir := filepath.Join(goRoot, "src", "bytes")
	files, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	seen := 0
	for _, entry := range files {
		if strings.HasSuffix(entry.Name(), "_test.go") && entry.Type().IsRegular() {
			continue
		}
		pin, ok := pins[entry.Name()]
		if !ok || !entry.Type().IsRegular() {
			return false
		}
		info, err := entry.Info()
		if err != nil || info.Size() != pin.size || !info.Mode().IsRegular() {
			return false
		}
		opened, err := os.Open(filepath.Join(dir, entry.Name()))
		if err != nil {
			return false
		}
		actual, err := opened.Stat()
		if err != nil || !os.SameFile(info, actual) {
			opened.Close()
			return false
		}
		data, err := io.ReadAll(io.LimitReader(opened, pin.size+1))
		closeErr := opened.Close()
		if err != nil || closeErr != nil || int64(len(data)) != pin.size ||
			fmt.Sprintf("%x", sha256.Sum256(data)) != pin.hash {
			return false
		}
		seen++
	}
	return seen == len(pins)
}
