package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// The lazy buffer and its Clean caller are in the same stock file. Pin
// the parser's input, so a valid read of the SDK cannot vouch for a different
// AST later used by the emitter.
const pathAllocationSourceSHA = "0a5024c364387eeea9ab5fe0b285f0d62355e8cd181cdbddfdfa227f6916d94c"

func (c *Compiler) pathAllocationSource() string {
	return filepath.Join(c.heapGoRoot, "src", "path", "path.go")
}

type rangeAllocationSources struct {
	parsed  map[*ast.File][32]byte
	checked map[string][32]byte
}

func (c *Compiler) parseRangeAllocationInput(path string, raw []byte) (*ast.File, error) {
	file, err := parser.ParseFile(c.fs, path, raw, parser.ParseComments|parser.SkipObjectResolution)
	if err == nil && c.rangeAllocationSources != nil {
		c.rangeAllocationSources.parsed[file] = sha256.Sum256(raw)
	}
	return file, err
}

func (c *Compiler) sealRangeAllocationSources(files []*ast.File, stock *ast.File) bool {
	s := c.rangeAllocationSources
	checked := make(map[string][32]byte, len(files)+1)
	for _, file := range files {
		path := c.fs.File(file.Pos()).Name()
		digest, ok := s.parsed[file]
		if old, seen := s.checked[path]; !ok || (seen && old != digest) {
			return false
		}
		if old, seen := checked[path]; seen && old != digest {
			return false
		}
		checked[path] = digest
	}
	if stock != nil {
		checked[c.pathAllocationSource()] = s.parsed[stock]
	}
	if s.checked == nil {
		s.checked = make(map[string][32]byte)
	}
	for path, digest := range checked {
		s.checked[path] = digest
	}
	return true
}

func (c *Compiler) checkRangeAllocationSources() error {
	checked := c.rangeAllocationSources.checked
	paths := make([]string, 0, len(checked))
	for path := range checked {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil || sha256.Sum256(raw) != checked[path] {
			return fmt.Errorf("allocation callback source no longer matches its parsed input: %s", path)
		}
	}
	if !pinnedNativeStockMathFiles(filepath.Join(c.heapGoRoot, "src", "testing"),
		map[string]nativeStockMathSourcePin{"allocs.go": {1521, allocsPerRunSourceSHA}}) {
		return fmt.Errorf("stock testing.AllocsPerRun source no longer matches the pinned profile")
	}
	return nil
}

func (c *Compiler) checkedRangeAllocationCallback(p *Package, root *ast.FuncDecl, observation *ast.CallExpr, plan *allocationTestCall) bool {
	body := plan.callback.Body.List
	if len(body) != 1 || c.rangeAllocationSources == nil {
		return false
	}
	stmt, ok := body[0].(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := ast.Unparen(stmt.X).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return false
	}
	fn := allocationFunction(p, call.Fun)
	if !allocationStringFunction(fn) {
		return false
	}
	stock := c.checkedAllocationClean(p, fn)
	if stock == nil && !allocationStringIdentity(p, fn) {
		return false
	}
	field, ok := ast.Unparen(call.Args[0]).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	sel := p.Info.Selections[field]
	if sel == nil || sel.Kind() != types.FieldVal || sel.Indirect() || len(sel.Index()) != 1 ||
		!types.Identical(sel.Type(), types.Typ[types.String]) {
		return false
	}
	id, ok := ast.Unparen(field.X).(*ast.Ident)
	if !ok {
		return false
	}
	row, _ := p.Info.Uses[id].(*types.Var)
	if row == nil {
		return false
	}
	parents := parentNodes(root.Body)
	loop := allocationRange(p, plan.callback, observation, row, parents)
	if loop == nil || !allocationRowReads(p, loop, row, plan.callback, parents) {
		return false
	}

	tableID, ok := ast.Unparen(loop.X).(*ast.Ident)
	if !ok {
		return false
	}
	table, _ := p.Info.Uses[tableID].(*types.Var)
	if table == nil || table.Pkg() != p.Type || table.Exported() {
		return false
	}
	rows, ok := types.Unalias(table.Type()).(*types.Slice)
	if !ok || !types.Identical(rows.Elem(), row.Type()) {
		return false
	}
	record, ok := rows.Elem().Underlying().(*types.Struct)
	if !ok || record.Field(sel.Index()[0]) != sel.Obj() {
		return false
	}
	for i := range record.NumFields() {
		f := record.Field(i)
		if f.Embedded() || f.Name() == "_" || !types.Identical(f.Type(), types.Typ[types.String]) {
			return false
		}
	}

	init := c.allocationRangeSource(p, table)
	if init == nil || !allocationConstantRows(p, init, record, sel.Index()[0], stock != nil) ||
		!c.sealRangeAllocationSources(p.Files, stock) {
		return false
	}
	plan.sites[call] = fn
	plan.captures[row] = field
	return true
}

func allocationStringFunction(fn *types.Func) bool {
	if fn == nil || fn.Pkg() == nil || fn.Parent() != fn.Pkg().Scope() {
		return false
	}
	sig := fn.Signature()
	return sig.Recv() == nil && sig.TypeParams().Len() == 0 && !sig.Variadic() &&
		sig.Params().Len() == 1 && sig.Results().Len() == 1 &&
		types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.String])
}

func allocationFunctionDecl(p *Package, file *ast.File, fn *types.Func) *ast.FuncDecl {
	for _, decl := range file.Decls {
		if f, ok := decl.(*ast.FuncDecl); ok && p.Info.Defs[f.Name] == fn {
			return f
		}
	}
	return nil
}

func (c *Compiler) checkedAllocationClean(p *Package, fn *types.Func) *ast.File {
	owner := c.pkgs["path"]
	if !c.stockPathReturnReuse || owner == nil || !owner.Standard || !owner.Goroot || owner.ForTest != "" ||
		p.externalOwner != owner || fn.Pkg() != owner.Type || fn != owner.Type.Scope().Lookup("Clean") {
		return nil
	}
	for _, f := range owner.Files {
		if c.fs.File(f.Pos()).Name() != c.pathAllocationSource() {
			continue
		}
		digest, ok := c.rangeAllocationSources.parsed[f]
		if ok && fmt.Sprintf("%x", digest) == pathAllocationSourceSHA && allocationFunctionDecl(owner, f, fn) != nil {
			return f
		}
	}
	return nil
}

// A checked source identity only transports the immutable string carrier.
// In particular, a body that slices even one possible input needs its own
// proof of the ordinary string representation.
func allocationStringIdentity(p *Package, fn *types.Func) bool {
	if fn.Pkg() != p.Type {
		return false
	}
	for _, file := range p.Files {
		f := allocationFunctionDecl(p, file, fn)
		if f == nil || f.Body == nil || len(f.Body.List) != 1 {
			continue
		}
		ret, ok := f.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			return false
		}
		id, ok := ast.Unparen(ret.Results[0]).(*ast.Ident)
		return ok && p.Info.Uses[id] == fn.Signature().Params().At(0)
	}
	return false
}

func allocationRange(p *Package, callback *ast.FuncLit, call *ast.CallExpr, row *types.Var, parents map[ast.Node]ast.Node) *ast.RangeStmt {
	for n := parents[call]; n != nil; n = parents[n] {
		switch s := n.(type) {
		case *ast.GoStmt, *ast.DeferStmt, *ast.FuncLit:
			return nil
		case *ast.RangeStmt:
			id, ok := s.Value.(*ast.Ident)
			if s.Tok == token.DEFINE && ok && p.Info.Defs[id] == row && callback.Pos() >= s.Body.Pos() && callback.End() <= s.Body.End() {
				return s
			}
		}
	}
	return nil
}

// A range over a slice of strings-only records copies the record. The
// selected local cannot be assigned, aliased by address or captured in any
// other closure. Direct field reads never expose the record's address.
func allocationRowReads(p *Package, loop *ast.RangeStmt, row *types.Var, callback *ast.FuncLit, parents map[ast.Node]ast.Node) bool {
	for n := range ast.Preorder(loop.Body) {
		id, ok := n.(*ast.Ident)
		if !ok || p.Info.Uses[id] != row {
			continue
		}
		receiver := outerRuneRowExpr(id, parents)
		field, ok := parents[receiver].(*ast.SelectorExpr)
		if !ok || field.X != receiver || p.Info.Selections[field] == nil ||
			p.Info.Selections[field].Kind() != types.FieldVal {
			return false
		}
		expr := outerRuneRowExpr(field, parents)
		switch s := parents[expr].(type) {
		case *ast.UnaryExpr:
			if s.Op == token.AND {
				return false
			}
		case *ast.IncDecStmt:
			return false
		case *ast.AssignStmt:
			for _, lhs := range s.Lhs {
				if lhs == expr {
					return false
				}
			}
		case *ast.RangeStmt:
			if expr != s.X {
				return false
			}
		}
		for ancestor := parents[expr]; ancestor != nil && ancestor != loop; ancestor = parents[ancestor] {
			switch s := ancestor.(type) {
			case *ast.GoStmt, *ast.DeferStmt:
				return false
			case *ast.FuncLit:
				if s != callback {
					return false
				}
			}
		}
	}
	return true
}

// All uses must consume the table by value range only. Its sole initializer
// must be a fresh literal and its scope must be free of unchecked aliases.
func (c *Compiler) allocationRangeSource(p *Package, table *types.Var) *ast.CompositeLit {
	for _, pkg := range c.pkgs {
		for _, file := range pkg.Files {
			for _, comments := range file.Comments {
				for _, comment := range comments.List {
					if strings.HasPrefix(comment.Text, "//go:linkname") {
						return nil
					}
				}
			}
		}
	}
	if len(p.CgoFiles)+len(p.SFiles)+len(p.SysoFiles) != 0 {
		return nil
	}
	var initializer ast.Expr
	for _, file := range p.Files {
		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil || path == "unsafe" {
				return nil
			}
		}
		parents := parentNodes(file)
		for n := range ast.Preorder(file) {
			switch x := n.(type) {
			case *ast.Ident:
				if p.Info.Uses[x] == table {
					expr := outerRuneRowExpr(x, parents)
					loop, ok := parents[expr].(*ast.RangeStmt)
					if !ok || expr != loop.X {
						return nil
					}
				}
			case *ast.ValueSpec:
				if len(x.Names) == 1 && len(x.Values) == 1 && p.Info.Defs[x.Names[0]] == table {
					initializer = x.Values[0]
				}
			case *ast.AssignStmt:
				if x.Tok == token.DEFINE && len(x.Lhs) == 1 && len(x.Rhs) == 1 {
					if id, ok := x.Lhs[0].(*ast.Ident); ok && p.Info.Defs[id] == table {
						initializer = x.Rhs[0]
					}
				}
			}
		}
	}
	init, _ := ast.Unparen(initializer).(*ast.CompositeLit)
	return init
}

func allocationConstantRows(p *Package, table *ast.CompositeLit, record *types.Struct, selected int, stock bool) bool {
	if len(table.Elts) == 0 {
		return false
	}
	for _, item := range table.Elts {
		row, ok := ast.Unparen(item).(*ast.CompositeLit)
		if !ok || !types.Identical(p.Info.TypeOf(row).Underlying(), record) {
			return false
		}
		found := false
		for i, elt := range row.Elts {
			var field *types.Var
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				id, _ := kv.Key.(*ast.Ident)
				field, _ = p.Info.Uses[id].(*types.Var)
				elt = kv.Value
			} else if i < record.NumFields() {
				field = record.Field(i)
			}
			value := p.Info.Types[ast.Unparen(elt)].Value
			if field == nil || value == nil || value.Kind() != constant.String {
				return false
			}
			if field == record.Field(selected) {
				if stock && !allocationCleanFixedPoint(constant.StringVal(value)) {
					return false
				}
				found = true
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// For a nonempty canonical path the pinned lazy buffer never appends a
// byte beyond or different from the corresponding input byte. The result
// uses the whole input view (and the existing exact "." backing reuse).
func allocationCleanFixedPoint(s string) bool {
	if s == "." || s == "/" {
		return true
	}
	rest, rooted := strings.CutPrefix(s, "/")
	leadingParents := !rooted
	for {
		part, next, more := strings.Cut(rest, "/")
		switch part {
		case "", ".":
			return false
		case "..":
			if !leadingParents {
				return false
			}
		default:
			leadingParents = false
		}
		if !more {
			return true
		}
		rest = next
	}
}
