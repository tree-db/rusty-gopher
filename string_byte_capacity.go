package main

import (
	"go/ast"
	"go/types"
)

// Dynamic Go conversions can get either a stack buffer or a rounded heap
// allocation. Check the typed selected graph when a newly supported view
// adapter or byte-slice record enables that capacity to survive conversion,
// including through a local, helper, or another package. Constants have
// cap == len; proven contents-only consumers cannot observe the allocation.
func (c *Compiler) checkDynamicByteCapacity() {
	var feature string
	switch {
	case c.byteEdits&byteTrimSuffix != 0:
		feature = "bytes.TrimSuffix"
	case c.searchPrimitives&(stringTrimSpace|stringSplitAfter) != 0:
		feature = "string view adapters"
	case c.usesByteSliceRecords:
		feature = "records with byte-slice fields"
	case c.usedPathBase:
		feature = "path/filepath.Base"
	case c.usedFixtureGlob:
		feature = "path/filepath.Glob"
	default:
		return
	}
	for _, path := range c.keys() {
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
					c.bad(call.Pos(), "unsupported", "dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using "+feature+"; use make([]byte, len(s)) and copy(dst, []byte(s)) for explicit capacity")
				}
				parents = append(parents, n)
				return true
			})
		}
	}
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
