package compiler

import (
	"go/ast"
	"go/types"
)

// Resolve the real qualified function, including aliased imports, not an
// identically spelled field/method or a package this module defines itself.
func (c *Compiler) standardImportedFunc(p *Package, n *ast.CallExpr) *types.Func {
	if q := c.stockExternalMath; q != nil && q.pkg == p {
		if f := q.mathCalls[n]; f != nil && externalCanonicalMathCall(p, q.stock, n) == f {
			return f
		}
	}
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	pkg, ok := p.Info.ObjectOf(id).(*types.PkgName)
	if !ok || c.pkgs[pkg.Imported().Path()] != nil {
		return nil
	}
	f, ok := p.Info.ObjectOf(sel.Sel).(*types.Func)
	if !ok || f.Pkg() != pkg.Imported() {
		return nil
	}
	return f
}

type diffOperandKind string

const (
	byteOperandAdapter    diffOperandKind = "byte"
	stringOperandAdapter  diffOperandKind = "string"
	fixtureOperandAdapter diffOperandKind = "path or fixture"
	bufferOperandAdapter  diffOperandKind = "owned buffer"
	slicesGrowOrder       diffOperandKind = "slices.Grow"
	slicesSortOrder       diffOperandKind = "slices.Sort"
)

// Only the exact Diff/Txtar additions activate this check in enclosing
// operands. Even an adapter with no side effects of its own may take a
// side-effectful argument, or share an expression with another Go call.
func (e Emitter) diffOperandAdapter(n *ast.CallExpr) diffOperandKind {
	if p := e.c.stockOSExpand; p != nil && p.calls[n] != nil {
		return diffOperandKind("os.Expand")
	}
	if e.c.exampleWriteStrings[n] {
		return diffOperandKind(exampleWriteStringFeature)
	}
	if p := e.c.regexpQuoteMeta; p != nil && p.calls[n] {
		return diffOperandKind(regexpQuoteMetaFeature)
	}
	if p := e.c.hexDecodeString; p != nil && p.calls[n] {
		return diffOperandKind("encoding/hex.DecodeString")
	}
	if e.exactBitsRotateWidth(n) != 0 {
		return diffOperandKind("bit rotation")
	}
	// This plan covers only the new unaliased local buffer methods and
	// Fprintf. Terminal Bytes cannot be nested in an operand.
	if b, ok := e.ownedBufferCalls[n]; ok && b.kind != "Bytes" {
		return bufferOperandAdapter
	}
	if sig, ok := e.p.Info.TypeOf(n.Fun).(*types.Signature); ok && sig.Variadic() {
		if s, ok := sig.Params().At(sig.Params().Len() - 1).Type().(*types.Slice); ok &&
			goBytes(types.Unalias(s.Elem())) {
			return byteOperandAdapter
		}
	}
	if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok && e.p.Info.ObjectOf(id) == types.Universe.Lookup("append") {
		if t := e.p.Info.TypeOf(n); t != nil {
			if s, ok := t.Underlying().(*types.Slice); ok && nestedByteSliceHeader(s.Elem()) {
				return byteOperandAdapter
			}
		}
	}
	if id := standardExactSlices(e.p, n); id != nil && e.c.pkgs["slices"] == nil {
		switch id.Name {
		case "Grow":
			return slicesGrowOrder
		case "Sort":
			return slicesSortOrder
		case "DeleteFunc":
			if e.c.slicesDeleteFuncCalls[n] != nil {
				return diffOperandKind(slicesDeleteFuncFeature)
			}
		}
	}
	if id, _, _ := e.exactBytealgCall(n); id != nil {
		return stringOperandAdapter
	}
	if p := e.c.lexicalPaths; p != nil && p.calls[n] != "" {
		return fixtureOperandAdapter
	}
	if f := e.c.standardImportedFunc(e.p, n); f != nil {
		if k, _ := e.stringSingletonCursorFor(f, n); k != 0 || e.stringCursorFor(f) != 0 || stringPartitionFor(f) != 0 {
			return stringOperandAdapter
		}
		switch f.Pkg().Path() + "." + f.Name() {
		case "bytes.Index", "bytes.HasSuffix", "bytes.TrimSuffix", "bytes.ReplaceAll", "bytes.Replace", "bytes.Split", "bytes.Join", "bytes.TrimSpace":
			return byteOperandAdapter
		case "strings.SplitAfter", "strings.TrimSpace", "unicode/utf8.RuneCountInString":
			return stringOperandAdapter
		case "path/filepath.Base", "path/filepath.Glob", "os.ReadFile":
			return fixtureOperandAdapter
		}
	}
	return ""
}
