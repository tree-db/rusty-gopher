package main

import (
	"go/ast"
	"go/types"
)

// Dynamic Go conversions can get either a stack buffer or a rounded heap
// allocation. Recheck the selected graph when one of these guarded frontend
// features admits code or a native test root that was previously outside the
// subset. The conversion may be in another helper or selected dependency.
// Constants have cap == len; proved contents-only consumers cannot observe
// the allocation.
func (c *Compiler) checkDynamicByteCapacity() {
	var feature string
	switch {
	case c.usesByteBufferViews:
		feature = "bytes.Buffer.Bytes"
	case c.usesArrayPtr:
		feature = "an addressable array pointer"
	case c.usesArrayRecvSlot:
		feature = "an addressable copy of an array-bearing value receiver"
	case c.scopedChecksum != 0:
		feature = "scoped checksum adapters"
	case c.usesScalarIfaces:
		feature = "closed scalar interfaces"
	case c.usesFloatFieldUpdate:
		feature = "binary64 pointer field updates"
	case c.byteEdits&byteTrimSuffix != 0:
		feature = "bytes.TrimSuffix"
	case c.byteEdits != 0:
		feature = "bytes.ReplaceAll"
	case c.searchPrimitives != 0:
		feature = "byte search or string view adapters"
	case c.usesByteSliceRecords:
		feature = "records with byte-slice fields"
	case c.usedPathBase:
		feature = "path/filepath.Base"
	case c.usedFixtureGlob:
		feature = "path/filepath.Glob"
	case c.usesFixtureRead:
		feature = "captured os.ReadFile"
	case c.usesOwnedBuffers:
		feature = "owned local bytes.Buffer"
	case c.usesIndexedStringAppend:
		feature = "indexed string concatenation"
	case c.usesPrivateConstBytes:
		feature = "private constant byte data"
	case c.usesByteStringDiagnostics:
		feature = "byte slice test formatting"
	case c.usesStaticArraySizing:
		feature = "len or cap of a static array view"
	case c.usesBytePipelineSiblings:
		feature = "a read-only byte pipeline beside storage reads"
	case len(c.localByteBuffers) != 0 || c.usesOwnedBufferSeed || c.bufferMutation != 0 || c.usesByteBufferLen:
		feature = "new shared bytes.Buffer operations"
	case c.usesRuneScalarText || c.usesRuneSliceText || c.usesReturnedRuneBytes:
		feature = "rune-to-string conversion"
	case c.stringScans&stringRuneCount != 0:
		feature = "unicode/utf8.RuneCountInString"
	case c.usesStaticIntTables:
		feature = "static integer tables"
	case c.usesLoopLabels:
		feature = "lexically labeled loops"
	case len(c.testExamples) != 0:
		feature = "runnable Go examples"
	case c.usesRuneTestValues || len(c.testRuneTables) != 0:
		feature = "nested rune test values"
	case c.usesRuneTestDiagnostics:
		feature = "rune test diagnostics"
	case c.usesUnsignedHexTestDiagnostics:
		feature = "unsigned hex test diagnostics"
	case len(c.projectedTestBytes) != 0:
		feature = "an escaped projected test byte fixture"
	case c.usesExternalBenchmarks:
		feature = "an external benchmark workload"
	case len(c.testByteCapFacts) != 0:
		feature = "checked native test byte conversions"
	case c.stringScans&stringUnicodeIsSpace != 0:
		feature = "unicode.IsSpace"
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
					dynamicStringBytes(p.Info, call) && c.returnedRuneBytes[call] == nil && c.testByteCapFacts[call] == "" && !c.exactProjectedTestByteConversion(call) && !c.byteCapacityHidden(p, call, parents) {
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

// Record exact checked consumers whose call syntax alone is not enough
// to establish that they read len bytes only (owned writes and formats).
// A slice expression is deliberately not registered: it can itself
// observe capacity before the consumer sees its argument.
func (c *Compiler) noteByteContentsArgument(x ast.Expr) {
	if a, ok := ast.Unparen(x).(*ast.CallExpr); ok {
		if c.byteContentsArguments == nil {
			c.byteContentsArguments = map[*ast.CallExpr]bool{}
		}
		c.byteContentsArguments[a] = true
	}
}

// Follow only direct operands, through parentheses or a shortening view.
// Copies, comparison, and length never expose the operand's spare capacity.
func (c *Compiler) byteCapacityHidden(p *Package, conversion *ast.CallExpr, parents []ast.Node) bool {
	input := conversion
	for i := len(parents) - 1; i >= 0; i-- {
		if c.byteContentsArguments[input] {
			return true
		}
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
			case "Compare", "Equal", "HasPrefix", "HasSuffix", "Index", "IndexByte", "ReplaceAll":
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
		// The independently qualified checksum consumes only the bytes.
		if f := c.standardImportedFunc(p, call); f != nil && f.Pkg().Path() == "hash/crc32" && f.Name() == "ChecksumIEEE" {
			return true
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
