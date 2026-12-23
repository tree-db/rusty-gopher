package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// This is only a startup binding proof. It neither installs a Writer nor
// changes the ordinary Builder lowering. Any Builder used in an Encoder
// must still obtain the same final Writer ticket from the joint transaction.
type preparedNativeStartupBuilder struct {
	compiler *Compiler
	root     string
	pkg      *Package
	file     *ast.File
	spec     *ast.ImportSpec
	binding  *types.PkgName
	writer   *closedEncoderWriterPlan
	locals   int
	formals  int
	sinks    int
}

func (q *preparedNativeStartupBuilder) owns(c *Compiler, p *Package, f *ast.File, im *ast.ImportSpec) bool {
	return q != nil && c != nil && p != nil && p.Info != nil && f != nil && im != nil &&
		q.compiler == c && q.root == c.heapGoRoot && c.heapProfileName == heapMode && c.heapClasses != "" &&
		c.stockStringByte && c.pkgs["strings"] == nil && q.pkg == p && q.file == f &&
		q.spec == im && q.binding == checkedInitImport(p, im) && q.locals != 0
}

func (q *preparedNativeStartupBuilder) matchesWriter(ready *closedEncoderWriterEmission) bool {
	return q != nil && (q.writer == nil || ready != nil && ready.p == q.pkg &&
		ready.owners == q.writer && ready.preview != nil && ready.panics.complete() &&
		ready.panics.owners == ready.owners && ready.panics.preview == ready.preview)
}

func (c *Compiler) prepareNativeStartupBuilder(p *Package, file *ast.File, spec *ast.ImportSpec,
	writer *closedEncoderWriterPlan) *preparedNativeStartupBuilder {
	if c == nil || p == nil || p.Info == nil || p.Type == nil || spec == nil || !c.stockStringByte ||
		c.pkgs["strings"] != nil || c.closedPackageInit != nil || c.rustLayout != nil || c.stdlibCallAudit != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || !filepath.IsAbs(c.heapGoRoot) ||
		c.testOnly[p.ImportPath] || len(p.GoFiles) == 0 || len(p.GoFiles) != len(p.Files) {
		return nil
	}
	for i, f := range p.Files {
		if !c.explicitInitSelectedFile(p, i, f) {
			return nil
		}
	}
	q := proveNativeStartupBuilder(p, file, spec, writer)
	if q == nil || !pinnedNativeStartupBuilderSources(c.heapGoRoot) {
		return nil
	}
	q.compiler, q.root = c, c.heapGoRoot
	return q
}

type startupBuilderCell struct {
	variable *types.Var
	decl     *ast.FuncDecl
	formal   *types.Func // nil for an addressable zero local
	index    int         // actual parameter index, not an AST field index
	binding  *types.PkgName
}

type startupBuilderUse struct {
	id      *ast.Ident
	parents map[ast.Node]ast.Node
}

type startupBuilderGraph struct {
	p          *Package
	stock      *types.Named
	ptr        *types.Pointer
	writer     *closedEncoderWriterPlan
	cells      map[*types.Var]*startupBuilderCell
	formals    map[*types.Func]*startupBuilderCell
	multiple   map[*types.Func]bool
	bindings   map[*types.PkgName][]*startupBuilderCell
	bad        map[*types.PkgName]bool
	uses       map[types.Object][]startupBuilderUse
	open       map[types.Object]bool
	interfaces map[string]bool
}

func startupBuilderBinding(p *Package, im *ast.ImportSpec) *types.PkgName {
	if im == nil || im.Path == nil || im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
		return nil
	}
	path, err := strconv.Unquote(im.Path.Value)
	b := checkedInitImport(p, im)
	if err != nil || path != "strings" || b == nil || b.Pkg() != p.Type || b.Imported() == nil ||
		b.Imported().Path() != path || b.Imported().Name() != path {
		return nil
	}
	return b
}

// No calls or arguments involving the shared Builder may be deferred,
// spawned, or captured by a function literal.
func startupBuilderFrame(node ast.Node, parents map[ast.Node]ast.Node) *ast.FuncDecl {
	for up := parents[node]; up != nil; up = parents[up] {
		switch x := up.(type) {
		case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
			return nil
		case *ast.FuncDecl:
			if x.Body != nil && x.Name.Name != "init" && x.Type.TypeParams == nil &&
				x.Body.Lbrace < node.Pos() && node.End() <= x.Body.Rbrace {
				return x
			}
			return nil
		}
	}
	return nil
}

func (g *startupBuilderGraph) declaration(id *ast.Ident, b *types.PkgName, parents map[ast.Node]ast.Node) *startupBuilderCell {
	host := fixtureOuter(id, parents)
	sel, _ := parents[host].(*ast.SelectorExpr)
	if sel == nil || sel.X != host || g.p.Info.Selections[sel] != nil ||
		g.p.Info.Uses[sel.Sel] != g.stock.Obj() {
		return nil
	}
	t := fixtureOuter(sel, parents)
	switch node := parents[t].(type) {
	case *ast.ValueSpec:
		group, _ := parents[node].(*ast.GenDecl)
		statement, _ := parents[group].(*ast.DeclStmt)
		block, _ := parents[statement].(*ast.BlockStmt)
		d := startupBuilderFrame(node, parents)
		if d == nil || block != d.Body || group == nil || group.Tok != token.VAR || node.Type != t ||
			len(node.Names) != 1 || len(node.Values) != 0 || node.Names[0].Name == "_" {
			return nil
		}
		v, _ := g.p.Info.Defs[node.Names[0]].(*types.Var)
		if v != nil && types.Identical(v.Type(), g.stock) {
			return &startupBuilderCell{variable: v, decl: d, binding: b}
		}
	case *ast.StarExpr:
		if node.X != t {
			return nil
		}
		ptr := fixtureOuter(node, parents)
		field, _ := parents[ptr].(*ast.Field)
		fields, _ := parents[field].(*ast.FieldList)
		fn, _ := parents[fields].(*ast.FuncType)
		decl, _ := parents[fn].(*ast.FuncDecl)
		if field == nil || field.Type != ptr || fields == nil || fn == nil || fn.Params != fields ||
			decl == nil || decl.Type != fn || decl.Body == nil || len(field.Names) != 1 || field.Names[0].Name == "_" {
			return nil
		}
		f, _ := g.p.Info.Defs[decl.Name].(*types.Func)
		v, _ := g.p.Info.Defs[field.Names[0]].(*types.Var)
		if f == nil || v == nil || f.Exported() || f.Pkg() != g.p.Type || f.Origin() != f ||
			!types.Identical(v.Type(), g.ptr) {
			return nil
		}
		sig := f.Type().(*types.Signature)
		if sig.Variadic() || sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 {
			return nil
		}
		for i := 0; i < sig.Params().Len(); i++ {
			if sig.Params().At(i) == v {
				return &startupBuilderCell{variable: v, decl: decl, formal: f, index: i, binding: b}
			}
		}
	}
	return nil
}

func (g *startupBuilderGraph) collect() {
	walked := map[*ast.Ident]bool{}
	for _, file := range g.p.Files {
		parents := parentNodes(file)
		named := map[*types.PkgName]bool{}
		for _, im := range file.Imports {
			if b := startupBuilderBinding(g.p, im); b != nil && b.Imported() == g.stock.Obj().Pkg() {
				named[b] = true
			}
		}
		for n := range ast.Preorder(file) {
			switch x := n.(type) {
			case *ast.InterfaceType:
				base := g.p.Info.TypeOf(x)
				if base == nil {
					continue
				}
				if t, _ := base.Underlying().(*types.Interface); t != nil {
					for i := 0; i < t.NumMethods(); i++ {
						f := t.Method(i)
						if f.Pkg() == g.p.Type {
							g.interfaces[f.Name()] = true
						}
					}
				}
			case *ast.Ident:
				obj := g.p.Info.Uses[x]
				if obj == nil {
					continue
				}
				walked[x] = true
				g.uses[obj] = append(g.uses[obj], startupBuilderUse{x, parents})
				b, _ := obj.(*types.PkgName)
				if !named[b] {
					continue
				}
				cell := g.declaration(x, b, parents)
				if cell == nil || g.cells[cell.variable] != nil {
					g.bad[b] = true
					continue
				}
				g.cells[cell.variable] = cell
				g.bindings[b] = append(g.bindings[b], cell)
				if cell.formal != nil {
					if g.formals[cell.formal] != nil {
						g.multiple[cell.formal] = true
					}
					g.formals[cell.formal] = cell
				}
			}
		}
	}
	for id, obj := range g.p.Info.Uses {
		if !walked[id] {
			g.open[obj] = true
		}
	}
}

func (g *startupBuilderGraph) directCallee(n *ast.CallExpr) *types.Func {
	if n == nil || n.Ellipsis.IsValid() {
		return nil
	}
	var f *types.Func
	switch x := ast.Unparen(n.Fun).(type) {
	case *ast.Ident:
		f, _ = g.p.Info.Uses[x].(*types.Func)
	case *ast.SelectorExpr:
		s := g.p.Info.Selections[x]
		if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 {
			return nil
		}
		if _, dynamic := s.Recv().Underlying().(*types.Interface); dynamic {
			return nil
		}
		f, _ = s.Obj().(*types.Func)
	}
	if f != nil && f.Pkg() == g.p.Type && f.Origin() == f && !g.multiple[f] {
		return f
	}
	return nil
}

func (g *startupBuilderGraph) nativeMethod(cell *startupBuilderCell, base ast.Node, parents map[ast.Node]ast.Node) bool {
	sel, _ := parents[base].(*ast.SelectorExpr)
	if sel == nil || sel.X != base {
		return false
	}
	s := g.p.Info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 ||
		!types.Identical(s.Recv(), cell.variable.Type()) {
		return false
	}
	method, _ := s.Obj().(*types.Func)
	if method == nil || method.Pkg() != g.stock.Obj().Pkg() {
		return false
	}
	obj, _, _ := types.LookupFieldOrMethod(g.ptr, false, method.Pkg(), method.Name())
	if obj != method {
		return false
	}
	fun := fixtureOuter(sel, parents)
	n, _ := parents[fun].(*ast.CallExpr)
	if n == nil || n.Fun != fun || n.Ellipsis.IsValid() {
		return false
	}
	sig := method.Type().(*types.Signature)
	if sig.Variadic() || !types.Identical(sig.Recv().Type(), g.ptr) || sig.Params().Len() != len(n.Args) {
		return false
	}
	out := sig.Results()
	switch method.Name() {
	case "String":
		return len(n.Args) == 0 && out.Len() == 1 && types.Identical(out.At(0).Type(), types.Typ[types.String])
	case "Len":
		return len(n.Args) == 0 && out.Len() == 1 && types.Identical(out.At(0).Type(), types.Typ[types.Int])
	case "WriteByte":
		_, statement := parents[fixtureOuter(n, parents)].(*ast.ExprStmt)
		return statement && len(n.Args) == 1 && types.Identical(sig.Params().At(0).Type(), types.Typ[types.Byte]) &&
			out.Len() == 1 && goError(out.At(0).Type())
	case "WriteString":
		_, statement := parents[fixtureOuter(n, parents)].(*ast.ExprStmt)
		return statement && len(n.Args) == 1 && types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) &&
			out.Len() == 2 && types.Identical(out.At(0).Type(), types.Typ[types.Int]) && goError(out.At(1).Type())
	}
	return false
}

func (g *startupBuilderGraph) encoderSink(x ast.Node, parents map[ast.Node]ast.Node) *ast.CompositeLit {
	if g.writer == nil || g.writer.owner == nil || g.writer.owner.Obj().Pkg() != g.p.Type {
		return nil
	}
	key, _ := parents[x].(*ast.KeyValueExpr)
	literal, _ := parents[key].(*ast.CompositeLit)
	box := g.writer.boxes[literal]
	if key != nil && key.Value == x && box.expression == x &&
		box.family == encoderWriterBuilder && box.concrete == g.stock {
		return literal
	}
	return nil
}

func (g *startupBuilderGraph) originAt(n *ast.CallExpr, index int, parents map[ast.Node]ast.Node) *startupBuilderCell {
	if n == nil || index >= len(n.Args) {
		return nil
	}
	x := ast.Unparen(n.Args[index])
	addr, byAddress := x.(*ast.UnaryExpr)
	if byAddress {
		if addr.Op != token.AND {
			return nil
		}
		x = ast.Unparen(addr.X)
	}
	id, _ := x.(*ast.Ident)
	v, _ := g.p.Info.Uses[id].(*types.Var)
	cell := g.cells[v]
	if cell != nil && byAddress == (cell.formal == nil) && startupBuilderFrame(n, parents) == cell.decl {
		return cell
	}
	return nil
}

// Close both directions. A recursive group may forward its original
// borrowed pointer but may not acquire a second entry from nil, an opaque
// function value, a different record, or an untracked interface method.
func proveNativeStartupBuilder(p *Package, file *ast.File, im *ast.ImportSpec,
	writer *closedEncoderWriterPlan) *preparedNativeStartupBuilder {
	if p == nil || p.Info == nil || p.Type == nil || file == nil {
		return nil
	}
	binding := startupBuilderBinding(p, im)
	found := false
	for _, f := range p.Files {
		if f == nil {
			return nil
		}
		for _, spec := range f.Imports {
			found = found || f == file && spec == im
		}
	}
	if binding == nil || !found {
		return nil
	}
	tn, _ := binding.Imported().Scope().Lookup("Builder").(*types.TypeName)
	if tn == nil || tn.IsAlias() {
		return nil
	}
	stock, _ := tn.Type().(*types.Named)
	if stock == nil || stock.Obj() != tn || stock.TypeParams().Len() != 0 {
		return nil
	}
	g := &startupBuilderGraph{
		p: p, stock: stock, ptr: types.NewPointer(stock), writer: writer,
		cells: map[*types.Var]*startupBuilderCell{}, formals: map[*types.Func]*startupBuilderCell{},
		multiple: map[*types.Func]bool{}, bindings: map[*types.PkgName][]*startupBuilderCell{},
		bad: map[*types.PkgName]bool{}, uses: map[types.Object][]startupBuilderUse{},
		open: map[types.Object]bool{}, interfaces: map[string]bool{},
	}
	g.collect()
	if g.bad[binding] || g.open[binding] || len(g.bindings[binding]) == 0 {
		return nil
	}
	q := &preparedNativeStartupBuilder{pkg: p, file: file, spec: im, binding: binding}
	pending := append([]*startupBuilderCell(nil), g.bindings[binding]...)
	seen := map[*startupBuilderCell]bool{}
	edges := map[*startupBuilderCell][]*startupBuilderCell{}
	sinks := map[*ast.CompositeLit]bool{}
	var roots []*startupBuilderCell
	for cursor := 0; cursor < len(pending); cursor++ {
		cell := pending[cursor]
		if seen[cell] {
			continue
		}
		seen[cell] = true
		if g.bad[cell.binding] || g.open[cell.binding] || g.open[cell.variable] || len(g.uses[cell.variable]) == 0 {
			return nil
		}
		if cell.formal == nil {
			roots = append(roots, cell)
		} else {
			formal := cell.formal
			q.formals++
			if g.multiple[formal] || g.open[formal] || len(g.uses[formal]) == 0 ||
				formal.Type().(*types.Signature).Recv() != nil && g.interfaces[formal.Name()] {
				return nil
			}
			for _, use := range g.uses[formal] {
				callee := fixtureOuter(use.id, use.parents)
				if selector, _ := use.parents[callee].(*ast.SelectorExpr); selector != nil && selector.Sel == use.id {
					callee = fixtureOuter(selector, use.parents)
				}
				call, _ := use.parents[callee].(*ast.CallExpr)
				if call == nil || call.Fun != callee || g.directCallee(call) != formal {
					return nil
				}
				from := g.originAt(call, cell.index, use.parents)
				if from == nil {
					return nil
				}
				edges[from] = append(edges[from], cell)
				pending = append(pending, from)
			}
		}
		for _, use := range g.uses[cell.variable] {
			if startupBuilderFrame(use.id, use.parents) != cell.decl {
				return nil
			}
			x := fixtureOuter(use.id, use.parents)
			if g.nativeMethod(cell, x, use.parents) {
				continue
			}
			if cell.formal == nil {
				addr, _ := use.parents[x].(*ast.UnaryExpr)
				if addr == nil || addr.Op != token.AND || addr.X != x {
					return nil // no value copies of even a zero Builder
				}
				x = fixtureOuter(addr, use.parents)
			}
			if literal := g.encoderSink(x, use.parents); literal != nil {
				sinks[literal] = true
				continue
			}
			call, _ := use.parents[x].(*ast.CallExpr)
			to := g.formals[g.directCallee(call)]
			if to == nil || to.index >= len(call.Args) || call.Args[to.index] != x ||
				g.originAt(call, to.index, use.parents) != cell {
				return nil
			}
			pending = append(pending, to)
		}
	}
	reached := map[*startupBuilderCell]bool{}
	q.locals = len(roots)
	for cursor := 0; cursor < len(roots); cursor++ {
		cell := roots[cursor]
		if !reached[cell] {
			reached[cell] = true
			roots = append(roots, edges[cell]...)
		}
	}
	if q.locals == 0 || len(reached) != len(seen) {
		return nil
	}
	if len(sinks) != 0 {
		q.writer, q.sinks = writer, len(sinks)
	}
	return q
}

// The pinned strings package has no explicit init, and the literal
// internal table is not sampled by this Builder subset. No other API
// or dependency startup observation is licensed by these file pins.
func pinnedNativeStartupBuilderSources(root string) bool {
	dir := filepath.Join(root, "src", "strings")
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	seen := 0
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), "_test.go") && entry.Type().IsRegular() {
			continue
		}
		pin, ok := nativeStartupBuilderSources[entry.Name()]
		meta, err := entry.Info()
		if !ok || !entry.Type().IsRegular() || err != nil || !meta.Mode().IsRegular() || meta.Size() != pin.size {
			return false
		}
		fd, err := os.Open(filepath.Join(dir, entry.Name()))
		if err != nil {
			return false
		}
		opened, err := fd.Stat()
		if err != nil || !os.SameFile(meta, opened) || !opened.Mode().IsRegular() || opened.Size() != pin.size {
			fd.Close()
			return false
		}
		raw, readErr := io.ReadAll(io.LimitReader(fd, pin.size+1))
		closeErr := fd.Close()
		hash := sha256.Sum256(raw)
		if readErr != nil || closeErr != nil || int64(len(raw)) != pin.size || hex.EncodeToString(hash[:]) != pin.sha {
			return false
		}
		seen++
	}
	return seen == len(nativeStartupBuilderSources)
}

var nativeStartupBuilderSources = map[string]struct {
	size int64
	sha  string
}{
	"builder.go": {3577, "02370c56ffbd50bbe8e8ab02f8cc0a0ecf934f02981aeb9a85b025daffdb428b"},
	"clone.go": {809, "5c18eb3b45b7d9ae63d0cc43f9e337c077de05dd47fd5a1ea49dafeb7e1b862b"},
	"compare.go": {630, "af4e0fa7dfe63018d9808f89a4c511eeb8d773bd6f3b030f1c9592a1e0de7a85"},
	"iter.go": {3456, "067603fe06f2cec8ec607f9c9d469493901820f76af7f9e3e51136824fe8b04a"},
	"reader.go": {3940, "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d"},
	"replace.go": {14875, "fbe8467c532ea7e5cdb848577423c4f218cbe2776907fb5c8c091006c786cdba"},
	"search.go": {4227, "4fdef1f79f6e854789d9140b17ce2c2bbdbf0d4067a801e42607cf7877698cd1"},
	"strings.go": {33374, "ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
}

type nativeStartupBuilderProspect struct {
	imports map[*ast.ImportSpec]*preparedNativeStartupBuilder
}

func (q *nativeStartupBuilderProspect) owns(c *Compiler, p *Package, f *ast.File, im *ast.ImportSpec) bool {
	return q != nil && q.imports[im].owns(c, p, f, im)
}

// Offer only the actual closed recursive Builder path that reaches the
// same pending D Writer. A standalone Builder, the dynamic builders in
// other file bindings, and a disconnected Writer do not get this ticket.
func (c *Compiler) prepareNativeStartupBuilderProspect(order []*Package, writer *closedEncoderWriterPlan) *nativeStartupBuilderProspect {
	if c == nil || writer == nil || writer.owner == nil || writer.owner.Obj().Pkg() == nil {
		return nil
	}
	p := c.selectedInitPackage(writer.owner.Obj().Pkg())
	if p == nil {
		return nil
	}
	member := false
	for _, selected := range order {
		member = member || selected == p
	}
	if !member {
		return nil
	}
	out := &nativeStartupBuilderProspect{imports: map[*ast.ImportSpec]*preparedNativeStartupBuilder{}}
	for _, f := range p.Files {
		if f == nil {
			return nil
		}
		for _, im := range f.Imports {
			if ready := c.prepareNativeStartupBuilder(p, f, im, writer); ready != nil && ready.writer == writer {
				out.imports[im] = ready
			}
		}
	}
	if len(out.imports) == 0 {
		return nil
	}
	return out
}
