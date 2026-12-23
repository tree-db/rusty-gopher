package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/constant"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// This contains no ABI installation. The caller must still retain the
// existing startup/evaluation-order owners for the whole program.
type nativeStartupUTF8Binding struct {
	compiler *Compiler
	goRoot   string
	pkg      *Package
	file     *ast.File
	spec     *ast.ImportSpec
	binding  *types.PkgName
	calls    map[*ast.CallExpr]*types.Func
}

func (q *nativeStartupUTF8Binding) owns(c *Compiler, p *Package, file *ast.File, im *ast.ImportSpec) bool {
	return q != nil && c != nil && p != nil && p.Info != nil && im != nil && q.compiler == c &&
		q.goRoot == c.heapGoRoot && c.heapProfileName == heapMode && c.hasStandardAuditUTF8 &&
		q.pkg == p && q.file == file && q.spec == im && q.binding == checkedInitImport(p, im)
}

func (c *Compiler) prepareNativeStartupUTF8(p *Package, f *ast.File, index int, spec *ast.ImportSpec) *nativeStartupUTF8Binding {
	if c == nil || p == nil || p.Info == nil || spec == nil || spec.Path == nil ||
		!c.hasStandardAuditUTF8 || c.pkgs["unicode/utf8"] != nil || c.rustLayout != nil || c.stdlibCallAudit != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || !filepath.IsAbs(c.heapGoRoot) {
		return nil
	}
	path, err := strconv.Unquote(spec.Path.Value)
	if err != nil || path != "unicode/utf8" || !c.explicitInitSelectedFile(p, index, f) {
		return nil
	}
	q := nativeStartupUTF8Uses(p, f, spec)
	if q == nil || !pinnedNativeStartupUTF8Sources(c.heapGoRoot) {
		return nil
	}
	for n, fn := range q.calls {
		if c.standardImportedFunc(p, n) != fn {
			return nil
		}
	}
	q.compiler, q.goRoot = c, c.heapGoRoot
	return q
}

func checkedStartupUTF8Constant(provider *types.Package, obj types.Object) bool {
	v, _ := obj.(*types.Const)
	if v == nil || v.Pkg() != provider || provider.Scope().Lookup(v.Name()) != v || v.Val().Kind() != constant.Int {
		return false
	}
	x, exact := constant.Int64Val(v.Val())
	switch v.Name() {
	case "RuneSelf":
		return exact && x == 0x80 && v.Type() == types.Typ[types.UntypedInt]
	case "RuneError":
		return exact && x == 0xfffd && v.Type() == types.Typ[types.UntypedRune]
	}
	return false
}

func checkedStartupUTF8Call(n *ast.CallExpr, fn *types.Func) bool {
	if n == nil || fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "unicode/utf8" || fn.Origin() != fn ||
		fn.Pkg().Scope().Lookup("DecodeRuneInString") != fn || len(n.Args) != 1 || n.Ellipsis.IsValid() {
		return false
	}
	sig := fn.Type().(*types.Signature)
	out := sig.Results()
	return sig.Recv() == nil && sig.TypeParams().Len() == 0 && !sig.Variadic() && sig.Params().Len() == 1 &&
		types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) &&
		out.Len() == 2 && types.Identical(out.At(0).Type(), types.Typ[types.Rune]) &&
		types.Identical(out.At(1).Type(), types.Typ[types.Int])
}

func nativeStartupUTF8Uses(p *Package, f *ast.File, im *ast.ImportSpec) *nativeStartupUTF8Binding {
	if p == nil || p.Info == nil || p.Type == nil || f == nil || im == nil ||
		im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
		return nil
	}
	bind := checkedInitImport(p, im)
	if bind == nil || bind.Pkg() != p.Type || bind.Imported() == nil || bind.Imported().Path() != "unicode/utf8" {
		return nil
	}
	member := false
	for _, spec := range f.Imports {
		member = member || spec == im
	}
	if !member {
		return nil
	}
	out := &nativeStartupUTF8Binding{pkg: p, file: f, spec: im, binding: bind, calls: map[*ast.CallExpr]*types.Func{}}
	parents := parentNodes(f)
	uses := 0
	for raw := range ast.Preorder(f) {
		id, _ := raw.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != bind {
			continue
		}
		sel, _ := parents[id].(*ast.SelectorExpr)
		if sel == nil || sel.X != id || p.Info.Selections[sel] != nil {
			return nil
		}
		object := p.Info.Uses[sel.Sel]
		if checkedStartupUTF8Constant(bind.Imported(), object) {
			uses++ // the existing checked constant emitter supplies the value
			continue
		}
		call, _ := parents[sel].(*ast.CallExpr)
		fn, _ := object.(*types.Func)
		if call == nil || call.Fun != sel || fn == nil || fn.Pkg() != bind.Imported() ||
			!checkedStartupUTF8Call(call, fn) || !startupScalarStringOrdinaryBody(p, call, parents) {
			return nil
		}
		out.calls[call] = fn
		uses++
	}
	if uses == 0 {
		return nil
	}
	for _, obj := range p.Info.Uses {
		if obj == bind {
			uses--
		}
	}
	if uses != 0 {
		return nil
	}
	return out
}

func (e Emitter) emitClosedStartupUTF8(n *ast.CallExpr) string {
	init := e.c.closedPackageInit
	if init == nil || init.stockTestOnly || init.scalarInitTasks == nil {
		return ""
	}
	return e.renderNativeStartupUTF8(init.scalarInitTasks.utf8Calls[n], n)
}

// Reuse the existing byte-preserving raw rune decoder. It requires a
// nonempty input, so guard the actual evaluated string header first.
func (e Emitter) renderNativeStartupUTF8(q *nativeStartupUTF8Binding, n *ast.CallExpr) string {
	if q == nil || q.compiler != e.c || q.pkg != e.p || e.c.closedPackageInit == nil ||
		e.c.closedPackageInit.scalarInitTasks == nil || !e.production() || e.genericName != "" {
		return ""
	}
	fn := q.calls[n]
	if fn == nil {
		return ""
	}
	if e.c.standardImportedFunc(e.p, n) != fn || !checkedStartupUTF8Call(n, fn) {
		e.reject(n, "closed startup UTF-8 operation lost its exact typed origin")
	}
	return "{ let _g_utf8_input = " + e.eval(n.Args[0], types.Typ[types.String]) +
		"; let _g_utf8_bytes = _g_utf8_input.bytes(); if _g_utf8_bytes.is_empty() { (65533i32, 0i64) } else { " +
		"let (_g_rune, _g_width) = crate::go_string::raw_rune(_g_utf8_bytes); (_g_rune, _g_width as i64) } }"
}

func pinnedNativeStartupUTF8Sources(root string) bool {
	const size int64 = 17440
	const sha = "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"
	dir := filepath.Join(root, "src", "unicode", "utf8")
	meta, err := os.Lstat(dir)
	if err != nil || !meta.IsDir() {
		return false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	found := false
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), "_test.go") && entry.Type().IsRegular() {
			continue
		}
		if found || entry.Name() != "utf8.go" || !entry.Type().IsRegular() {
			return false
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() || info.Size() != size {
			return false
		}
		fd, err := os.Open(filepath.Join(dir, entry.Name()))
		if err != nil {
			return false
		}
		opened, err := fd.Stat()
		if err != nil || !os.SameFile(info, opened) || !opened.Mode().IsRegular() || opened.Size() != size {
			fd.Close()
			return false
		}
		raw, readErr := io.ReadAll(io.LimitReader(fd, size+1))
		closeErr := fd.Close()
		sum := sha256.Sum256(raw)
		if readErr != nil || closeErr != nil || int64(len(raw)) != size || hex.EncodeToString(sum[:]) != sha {
			return false
		}
		found = true
	}
	return found
}
