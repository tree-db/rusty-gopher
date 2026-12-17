package main

import (
	"go/ast"
	"go/types"
)

// TrimSuffix can expose its input's spare capacity even when its argument got
// there through a local, helper, or another selected package. Until dynamic
// string-to-byte slice allocation has an exact Go escape model, fail closed
// across the selected graph when using this view adapter. Constant conversions
// have cap == len; direct contents-only uses cannot observe the allocation.
func (c *Compiler) checkTrimSuffixCapacity() {
	if c.pkgs["bytes"] != nil {
		return // The standard view adapter is not used in this graph.
	}
	paths := c.keys()
	if !c.usesTrimSuffix(paths) {
		return
	}
	for _, path := range paths {
		p := c.pkgs[path]
		for _, f := range p.Files {
			var parents []ast.Node
			ast.Inspect(f, func(n ast.Node) bool {
				if n == nil {
					parents = parents[:len(parents)-1]
					return true
				}
				if call, ok := n.(*ast.CallExpr); ok &&
					dynamicStringBytes(p.Info, call) && !c.byteCapacityHidden(p, call, parents) {
					c.bad(call.Pos(), "unsupported", "dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using bytes.TrimSuffix; use make([]byte, len(s)) and copy(dst, []byte(s)) for explicit capacity")
				}
				parents = append(parents, n)
				return true
			})
		}
	}
}

func (c *Compiler) usesTrimSuffix(paths []string) bool {
	for _, path := range paths {
		p := c.pkgs[path]
		for _, f := range p.Files {
			for _, imp := range f.Imports {
				pkg := p.Info.PkgNameOf(imp)
				if pkg == nil || pkg.Imported().Path() != "bytes" {
					continue
				}
				trim := false
				ast.Inspect(f, func(n ast.Node) bool {
					if call, ok := n.(*ast.CallExpr); ok && !trim {
						fn := c.standardBytesFunc(p, call)
						trim = fn != nil && fn.Name() == "TrimSuffix"
					}
					return !trim
				})
				if trim {
					return true
				}
				break
			}
		}
	}
	return false
}

func dynamicStringBytes(info *types.Info, call *ast.CallExpr) bool {
	if len(call.Args) != 1 || !info.Types[call.Fun].IsType() {
		return false
	}
	src := info.Types[call.Args[0]]
	dst := info.TypeOf(call)
	if dst == nil || src.Value != nil || !goStr(src.Type) {
		return false
	}
	slice, ok := dst.Underlying().(*types.Slice)
	return ok && types.Identical(slice.Elem(), types.Typ[types.Byte])
}

// Follow only direct operands, through parentheses or a shortening view.
// Copies, comparison, and length never expose the operand's spare capacity.
func (c *Compiler) byteCapacityHidden(p *Package, conversion *ast.CallExpr, parents []ast.Node) bool {
	var input ast.Expr = conversion
	for i := len(parents) - 1; i >= 0; i-- {
		if _, ok := parents[i].(*ast.ParenExpr); ok {
			continue
		}
		call, ok := parents[i].(*ast.CallExpr)
		if !ok {
			return false
		}
		pos := -1
		for j, arg := range call.Args {
			if ast.Unparen(arg) == input {
				pos = j
				break
			}
		}
		if pos < 0 {
			return false
		}
		if fn := c.standardBytesFunc(p, call); fn != nil {
			switch fn.Name() {
			case "Compare", "Equal", "HasSuffix", "Index", "IndexByte", "ReplaceAll":
				return true
			case "TrimSuffix":
				if pos == 1 {
					return true
				}
				// The view is still the same backing; carry the proof to
				// the next consumer, which must not expose that capacity.
				input = call
				continue
			}
		}
		if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
			if builtin, ok := p.Info.ObjectOf(id).(*types.Builtin); ok {
				return builtin.Name() == "len" || builtin.Name() == "copy" && pos == 1
			}
		}
		// Converting these bytes back to a string consumes only len bytes.
		return p.Info.Types[call.Fun].IsType() && goStr(p.Info.TypeOf(call))
	}
	return false
}
