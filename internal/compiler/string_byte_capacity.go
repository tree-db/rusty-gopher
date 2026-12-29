package compiler

import (
	"go/ast"
	"go/token"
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
	var planned *plannedFrontendFeature
	var ordinaryLocalUse bool
	switch {
	case c.localSwitchClock != nil:
		feature = localSwitchClockFeature
	case len(c.recursiveRecords) != 0:
		feature = "same-type recursive record pointers"
	case len(c.sliceDirectRanges) != 0:
		feature = c.sliceDirectRangeFeature()
	case c.scopedIntYieldGraph():
		feature = scopedIntYieldFeature
	case c.linkedIntList != nil:
		feature = linkedIntListFeature
	case c.statefulCounterGraph():
		feature = statefulCounterFeature
	case c.lexicalPaths != nil:
		feature = lexicalPathFeature
	case len(c.freshBufferFormats) != 0:
		feature = freshBufferFormatFeature
	case len(c.privateIntSnapshotCalls) != 0:
		feature = privateIntSnapshotFeature
	case len(c.indexedReadonlyPointers) != 0:
		feature = indexedReadonlyPointerFeature
	case c.usesIndexedSortSlices:
		feature = indexedSortSliceFeature
	case len(c.lexicalTestByteRecords) != 0:
		feature = lexicalTestByteRecordFeature
	case c.testRecordVectorGraph:
		feature = testRecordVectorFeature
	case len(c.inlineTestBoolCalls) != 0:
		feature = "inline test bool callbacks"
	case c.mutableRecordOrder:
		feature = "generic mutable records"
	case c.branchGenericOrder:
		feature = "parametric selectors"
	case c.fixedIntArrayOrder:
		feature = fixedIntArrayFeature
	case c.closedSliceIndexOrder:
		feature = closedSliceIndexFeature
	case c.usesFixedStableUnique:
		feature = "bounded fixed-capacity stable slice scan"
	case c.openLiveSliceOrder:
		feature = openLiveSliceFeature
	case c.sliceEndpointOrder:
		feature = openSliceEndpointFeature
	case c.pushSeqGraph():
		feature = pushSeqFeature
	case c.nativeBufioGraph:
		feature = "typed native bufio"
	case c.unsignedPointerCompoundOrder:
		feature = unsignedPointerCompoundFeature
	case c.namedStockTestMode:
		feature = namedStockUnitFeature
	case c.returnedFormatBytes:
		feature = returnedFormatBytesFeature
	case c.usesCopyBuffer || c.usesPlainCopy || c.usesShortWrite:
		feature = c.copyDispatchGraphLabel()
	case len(c.readerAtRecords) != 0:
		feature = "exact ReaderAt fields"
	case c.usesByteBufferViews:
		feature = "bytes.Buffer.Bytes"
	case c.stockDurationGraph():
		feature = stockDurationFeature
	case len(c.staticStringInt64Maps) != 0:
		feature = staticStringInt64MapFeature
	case c.usesSlicesGrow:
		feature = "slices.Grow"
	case c.callbackLiteralRangeOrder:
		feature = "literal test callback range"
	case c.sliceMapValueOrder:
		feature = "slice-valued maps"
	case c.namedMapOrder:
		feature = "plain named maps"
	case c.typedNilByteAppendOrder:
		feature = "typed nil byte append"
	case c.benchmarkFixtureSelection:
		feature = "benchmark fixture selection"
	case c.firstOrderFunctionValues:
		feature = "first-order function values"
	case c.usesOrderedSliceFieldStore:
		feature = "ordered slice field store"
	case c.usesFixedByteArrayStore:
		feature = "staged fixed byte-array stores"
	case c.usesFloatScalarStep || len(c.projectedPointerTables) != 0:
		feature = "read-only projected pointer fixtures or scalar binary64 steps"
	case c.usesByteSliceDeepEqual:
		feature = "concrete byte slice test DeepEqual"
	case c.usesSortInterface:
		feature = "sort.Sort and sort.IsSorted concrete callbacks"
	case c.usesOrderedSort:
		feature = "slices.Sort"
	case c.usesSortedSliceCheck || c.usesOrderedSliceSearch || c.usesOrderedSliceCompare:
		feature = "ordered slice reads"
	case c.usesArrayPtr:
		feature = "an addressable array pointer"
	case c.usesArrayRecvSlot:
		feature = "an addressable copy of an array-bearing value receiver"
	case c.usesConcreteIntDeepEqual:
		feature = "concrete integer slice DeepEqual"
	case c.concreteIntDeepEqual != nil && c.concreteIntDeepEqual.stringEmitted:
		feature = "concrete string slice DeepEqual"
	case c.usesIntSliceTestEqual || c.usesIntSliceTestDisplay:
		feature = "integer slice equality or diagnostics in original tests"
	case c.usesIntSliceHeaderPointer:
		feature = "unnamed integer-slice pointers"
	case c.usesScalarPointers:
		feature = "builtin scalar pointers"
	// Fresh scalar addresses can be immediately dereferenced without
	// appearing in valueType, and a diagnostic can format an inline
	// address. Both expose new graphs even if the old flag stays false.
	case c.usesGenericScalarAddress:
		feature = "exported generic fresh scalar addresses"
	case c.usesScalarPointerDiagnostic:
		feature = "native scalar pointer test diagnostics"
	case c.scopedChecksum != 0:
		feature = "scoped checksum adapters"
	case len(c.recordErrorCalls) != 0:
		feature = closedRecordErrorFeature
	case c.closedValueIfaceOrder:
		feature = closedValueInterfaceFeature
	case c.usesScalarIfaces:
		feature = "closed scalar interfaces"
	case c.usesValueRecordPaths || c.exactFloatMath["Hypot"] || c.exactFloatMath["Sqrt"]:
		feature = "value-record operations or binary64 norms"
	case c.usesFloatFieldUpdate:
		feature = "binary64 pointer field updates"
	case c.byteEdits&(byteTrimRightFunc|byteTrimLeft) != 0:
		feature = nativeByteTrimFeature
	case c.byteEdits&byteTrimSuffix != 0:
		feature = "bytes.TrimSuffix"
	case c.byteEdits&(byteReplace|byteSplit|byteJoin|byteTrimSpace) != 0:
		feature = "byte sequence adapters"
	case c.byteEdits != 0:
		feature = "bytes.ReplaceAll"
	case c.byteSliceHeaders:
		feature = "nested byte-slice headers"
	case len(c.storedStringBytes) != 0:
		feature = "checked stored string-to-byte conversions"
	case c.usesPlainTestControl:
		feature = "new plain test diagnostics or failure control"
	case c.usesStaticDefers || c.usesBuiltinPrintln:
		feature = "static defer or builtin println"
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
	case len(c.privateByteAppends) != 0:
		feature = "contents-only private byte append"
	case len(c.privateStringAppends) != 0:
		feature = privateStringAppendFeature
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
	case c.usesRangeSafeScalarCalls:
		feature = "total scalar calls over proved slice reads"
	case len(c.countedIntSliceReads) != 0:
		feature = "proved counted int slice reads"
	case len(c.localRuneSlices) != 0:
		feature = "local string-to-rune slices"
	case c.stringBuilderOrder:
		feature = "addressable strings.Builder locals or Grow"
	case c.usesSharpUnicode:
		feature = "typed Unicode code-point formatting"
	case c.usesUnsignedHexTestDiagnostics:
		feature = "unsigned hex test diagnostics"
	case len(c.projectedTestBytes) != 0:
		feature = "an escaped projected test byte fixture"
	case c.usesExternalBenchmarks:
		feature = "an external benchmark workload"
	// Keep opt-in mode strict. Ordinary facts are handled below after
	// independent feature guards and explicit cap diagnostics.
	case len(c.testByteCapFacts) != 0 && !c.ordinaryTestByteCapacity:
		feature = "checked native test byte conversions"
	case c.stringScans&stringUnicodeIsSpace != 0:
		feature = "unicode.IsSpace"
	case c.usesStringCopy:
		feature = "copy from a string to a byte slice"
	case c.usesUnsignedNegation:
		feature = "unsigned unary negation"
	case c.stringCursors != 0:
		feature = "byte-string cursor adapters"
	case c.bytealgOps != 0 || c.usesStringliteMaxLen:
		feature = "stock bytealg search adapters"
	case c.usedStockFloatCasts != 0:
		feature = "stock dynamic binary64 casts"
	case c.utf8RuneOps != 0:
		feature = "UTF-8 rune codec adapters"
	case c.usesPaddedDecimal:
		feature = "zero-padded decimal formatting"
	case c.usesPaddedHex:
		feature = "zero-padded hex formatting"
	case c.usesByteCountOne:
		feature = "singleton bytes.Count"
	case c.usesSlicedUnsignedUpdate:
		feature = "proved fixed unsigned update through an array view"
	case c.usesGuardedEndianOrder:
		feature = "proved bounded endian reads"
	case c.usesBitsTrailingZeros8:
		feature = "math/bits.TrailingZeros8"
	case c.usesAnonScalarTestTable:
		feature = "flat anonymous scalar test table"
	case c.usesUnusedZeroTestBytes:
		feature = "bounded unobserved test byte make"
	case c.usesFixedFieldBitwise:
		feature = "proved direct numeric field bitwise compound writes"
	case c.usesRotate32:
		feature = "math/bits.RotateLeft32"
	case c.usesNativeBitCounts != 0:
		feature = "native bit counts"
	case c.exactFloatMath["NaN"]:
		feature = "canonical math.NaN"
	case c.exactFloatMath["IsInf"] || c.exactFloatMath["IsNaN"]:
		feature = "math.IsNaN or math.IsInf"
	case c.usedLegacyRand:
		feature = "seeded local math/rand"
	case c.usedPCG:
		feature = "native math/rand/v2 PCG"
	case c.sharpDiagnosticOrder || c.sharpStringSliceOrder:
		feature = "sharp test diagnostics"
	case c.wrappedErrorOrder:
		feature = "scoped wrapped errors"
	case len(c.defaultFloatPrintSites) != 0:
		feature = "native default floating stdout formatting"
	case c.base64Graph():
		feature = base64Feature
	case c.usesSliceClear:
		feature = "slice clear"
	case c.scalarGlobalRangeOrder:
		feature = "read-only global scalar slice range"
	case c.numericTestDiagOrder:
		feature = "native numeric test diagnostics"
	case len(c.pointerZeroTailMakes) != 0:
		feature = "pointer byte zero extension"
	case c.usesGroupedZeroGlobals:
		feature = "grouped zero scalar globals"
	case c.staticStringMapLookup:
		feature = "private string map lookup"
	case c.usesStaticRecordCollection:
		feature = "constant record map or table"
	case c.closedTestTBOrder:
		feature = "closed testing.TB forwarding"
	case c.usesSliceHeaderCast:
		feature = "explicitly converted named slice headers"
	case c.usesNumericWordRecord:
		feature = "flat records with numeric uintptr fields"
	case c.usesSliceCompound:
		feature = "compound slice update"
	case c.usesItoa:
		feature = "strconv.Itoa decimal formatting"
	case c.usesParseUintDecimal64:
		feature = "decimal ParseUint"
	case c.constStringArrayRowsOrder:
		feature = "constant string array test rows"
	case c.stringsCompareOrder:
		feature = "strings.Compare"
	case c.sortFuncExtensionGraph():
		feature = localSortCallbackFeature
	case c.usesNamedSortFunc:
		feature = "named slices.SortFunc callbacks"
	case len(c.privateReadOnlyTestBytes) != 0:
		feature = "private contents-only test byte conversions"
	case c.pointerValueMethodOrderGraph:
		feature = "implicit record value receivers"
	case c.testOnlyCommand != nil:
		feature = "test-only Go commands"
	case len(c.plainSlicePrints) != 0:
		feature = plainSlicePrintGraph
	case len(c.closedPrintlnCalls) != 0:
		feature = closedPrintlnAliasFeature
	case len(c.stringSplitSeqSites) != 0:
		feature = stringSplitSeqFeature
	case len(c.stringTransformCalls) != 0:
		feature = stringTransformFeature
	case len(c.variadicIntStdout) != 0:
		feature = variadicIntStdoutFeature
	case len(c.recursiveIntRecurrences) != 0:
		feature = recursiveIntFeature
	case c.advancedStdoutGraph():
		feature = advancedStdoutFeature
	case len(c.nativePrintfs) != 0:
		feature = nativePrintfFeature
	case len(c.errorPrints) != 0:
		feature = errorStdoutFeature
	case len(c.scalarPointerPrintSites) != 0:
		feature = scalarPointerStdoutFeature
	case len(c.recordPrints) != 0:
		feature = recordStdoutFeature
	case c.mapConsumerGraph():
		feature = mapConsumersFeature
	case len(c.nominalStringerPrints) != 0:
		feature = nominalStringerStdoutFeature
	case len(c.nominalTextErrors) != 0:
		feature = nominalTextErrorFeature
	case c.processInputGraph():
		feature = processInputFeature
	case c.literalRegexpGraph():
		feature = literalRegexpFeature
	case c.regexpASCIIRuns != nil:
		feature = regexpASCIIRunFeature
	case len(c.literalNumericCalls) != 0:
		feature = literalNumericFeature
	default:
		planned = c.plannedFrontendFeatureFor(plannedByteCapacity, nil)
		if planned == nil {
			c.checkExplicitByteCapacity()
			if !c.ordinaryTestByteCapacity {
				return
			}
			// A reslice can expose capacity even if no conversion in the
			// selected graph supplied a native fact through an explicit cap.
			// A scalar index read, like len, cannot observe spare capacity.
			feature = "checked native test byte conversions"
			ordinaryLocalUse = true
		} else {
			feature = planned.diagnostic(plannedByteCapacity)
		}
	}
	allowLocal := ordinaryLocalUse || c.callbackLiteralRangeOrder || planned != nil && planned.allowLocalByteLengthOnly
	for _, path := range c.keys() {
		p := c.pkgs[path]
		for _, f := range p.Files {
			var decoderViews byteDecoderViewPass
			var parents []ast.Node
			ast.Inspect(f, func(n ast.Node) bool {
				if n == nil {
					parents = parents[:len(parents)-1]
					return true
				}
				if call, ok := n.(*ast.CallExpr); ok &&
					c.unmodeledStringByteCapacity(p, call) && !c.byteCapacityHidden(p, call, parents, &decoderViews) &&
					!(allowLocal && localStringByteUse(p, call, parents, ordinaryLocalUse)) {
					c.bad(call.Pos(), "unsupported", "dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using "+feature+"; use make([]byte, len(s)) and copy(dst, []byte(s)) for explicit capacity")
				}
				parents = append(parents, n)
				return true
			})
		}
	}
}

func (c *Compiler) unmodeledStringByteCapacity(p *Package, call *ast.CallExpr) bool {
	return dynamicStringBytes(p.Info, call) && c.returnedRuneBytes[call] == nil &&
		!c.storedStringBytes[call] && c.byteWindowFieldHeapArgs[call] == "" && c.testByteCapFacts[call] == "" &&
		!c.exactProjectedTestByteConversion(call) && !c.privateReadOnlyTestBytes[call]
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
func (c *Compiler) byteCapacityHidden(p *Package, conversion *ast.CallExpr, parents []ast.Node, decoderViews *byteDecoderViewPass) bool {
	return c.usesRangeSafeScalarCalls && c.indexedByteReads[conversion] ||
		c.byteContentsOnly(p, conversion, parents, make(map[*types.Var]bool), true) ||
		c.byteCapacityReadOnlyConversion(p, conversion, parents) ||
		c.byteCapacityClampedAtEntry(p, conversion, parents) ||
		c.ordinaryTestByteCapacity && c.ordinaryIndexedByteArgument(p, conversion, parents) ||
		c.namedUnitHiddenByteCapacity(p, conversion, parents) ||
		c.byteCapacityDecoderViews(p, conversion, parents, decoderViews)
}

// Follow one value along the exact operand that consumes it. In local
// pure-content proofs, do not use global noteByteContentsArgument marks:
// those attest only concrete checked expressions in the currently emitted
// body, not arbitrary parameters or calls hidden behind them.
func (c *Compiler) byteContentsOnly(p *Package, expr ast.Expr, parents []ast.Node, open map[*types.Var]bool, noted bool) bool {
	input := ast.Unparen(expr)
	for i := len(parents) - 1; i >= 0; i-- {
		if a, ok := input.(*ast.CallExpr); noted && ok && c.byteContentsArguments[a] {
			return true
		}
		if _, ok := parents[i].(*ast.ParenExpr); ok {
			continue
		}
		if r, ok := parents[i].(*ast.RangeStmt); ok {
			return ast.Unparen(r.X) == input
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
			case "Compare", "Equal", "HasPrefix", "HasSuffix", "Index", "IndexByte", "ReplaceAll", "Replace", "Join":
				return true
			case "Split":
				// The separator cannot escape; source capacity remains
				// visible in the last returned view.
				return pos == 1
			case "TrimSuffix", "TrimSpace":
				if pos == 1 {
					return true
				}
				// The view is still the same backing; carry the proof to
				// the next consumer, which must not expose that capacity.
				input = call
				continue
			}
		}
		// The checked bytealg operations consume bytes up to len and
		// return only scalars. No spare capacity or mutable header escapes.
		if _, op, input := (Emitter{c: c, p: p}).exactBytealgCall(call); op != 0 && goBytes(input) {
			return true
		}
		// The independently qualified checksum consumes only the bytes.
		if f := c.standardImportedFunc(p, call); f != nil && f.Pkg().Path() == "hash/crc32" && f.Name() == "ChecksumIEEE" {
			return true
		}
		if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
			if builtin, ok := p.Info.ObjectOf(id).(*types.Builtin); ok {
				return builtin.Name() == "len" || builtin.Name() == "copy" && pos == 1 ||
					builtin.Name() == "append" && pos == 1 && call.Ellipsis.IsValid()
			}
		}
		if noted && !call.Ellipsis.IsValid() {
			if c.usesSliceHeaderCast {
				if member, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
					if sel := p.Info.Selections[member]; sel != nil && sel.Kind() == types.MethodVal && len(sel.Index()) == 1 && !sel.Indirect() {
						if fn, ok := sel.Obj().(*types.Func); ok && fn.Pkg() == p.Type {
							emitter := Emitter{c: c, p: p}
							if emitter.nominalSlice(sel.Recv()) != nil && c.guardedByteFormal(p, fn, pos) {
								return true
							}
						}
					}
				}
			}
			if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
				if fn, ok := p.Info.ObjectOf(id).(*types.Func); ok && fn.Pkg() == p.Type &&
					c.guardedByteFormal(p, fn, pos) {
					return true
				}
			}
		}
		// Converting these bytes back to a string consumes only len bytes.
		if p.Info.Types[call.Fun].IsType() {
			return goStr(p.Info.TypeOf(call))
		}
		if c.byteEdits&(byteReplace|byteSplit|byteJoin|byteTrimSpace) != 0 || c.byteSliceHeaders {
			if pos == 0 && !call.Ellipsis.IsValid() {
				if method := c.knownByteWriter(p, call, parents[:i]); method != nil {
					return c.byteFormalContentsOnly(p, method, 0, open)
				}
			}
			if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
				if fn, ok := p.Info.ObjectOf(id).(*types.Func); ok && !call.Ellipsis.IsValid() {
					return c.byteFormalContentsOnly(p, fn, pos, open)
				}
			}
		}
		return false
	}
	return false
}

// Bind only an exact conversion supplied directly to an ordinary local
// function's checked read-only formal. Do this before emission so enclosing
// calls are guarded even when they precede the reader or call it indirectly.
func (c *Compiler) collectIndexedByteReads() {
	type readKey struct {
		callee *types.Func
		formal int
	}
	proved := make(map[readKey]bool)
	for _, path := range c.keys() {
		p := c.pkgs[path]
		for _, file := range p.Files {
			ast.Inspect(file, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok || call.Ellipsis.IsValid() {
					return true
				}
				id, ok := ast.Unparen(call.Fun).(*ast.Ident)
				if !ok {
					return true
				}
				fn, ok := p.Info.ObjectOf(id).(*types.Func)
				if !ok || fn.Pkg() != p.Type {
					return true
				}
				for pos, arg := range call.Args {
					value, ok := ast.Unparen(arg).(*ast.CallExpr)
					if !ok || !dynamicStringBytes(p.Info, value) {
						continue
					}
					key := readKey{fn, pos}
					yes, checked := proved[key]
					if !checked {
						yes = c.indexedByteFormal(p, fn, pos, false)
						proved[key] = yes
					}
					if yes {
						if c.indexedByteReads == nil {
							c.indexedByteReads = make(map[*ast.CallExpr]bool)
						}
						c.indexedByteReads[value] = true
					}
				}
				return true
			})
		}
	}
}

// Only the ordinary capacity check may allow writes into a fresh slice.
// A read-only proof for another optimization must still reject those writes.
func (c *Compiler) indexedByteFormal(p *Package, fn *types.Func, pos int, allowElementWrite bool) bool {
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 || pos >= sig.Params().Len() {
		return false
	}
	formal := sig.Params().At(pos)
	if !goBytes(formal.Type()) {
		return false
	}
	e := Emitter{c: c, p: p}
	decl := e.localBody(fn)
	if decl == nil {
		return false
	}
	parents := parentNodes(decl.Body)
	valid := true
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		if _, closure := n.(*ast.FuncLit); closure {
			valid = false
			return false
		}
		id, ok := n.(*ast.Ident)
		if !ok || p.Info.Uses[id] != formal {
			return true
		}
		x := outerRuneRowExpr(id, parents)
		switch use := parents[x].(type) {
		case *ast.RangeStmt:
			valid = use.X == x
		case *ast.IndexExpr:
			valid = use.X == x && byteFormalIndexUse(use, parents, allowElementWrite)
		case *ast.CallExpr:
			var builtin *types.Builtin
			if f, ok := ast.Unparen(use.Fun).(*ast.Ident); ok {
				builtin, _ = p.Info.ObjectOf(f).(*types.Builtin)
			}
			valid = builtin != nil && builtin.Name() == "len" && len(use.Args) == 1 && use.Args[0] == x
		default:
			valid = false
		}
		return valid
	})
	return valid
}

func byteFormalIndexRead(x *ast.IndexExpr, parents map[ast.Node]ast.Node) bool {
	return byteFormalIndexUse(x, parents, false)
}

// Reads and writes both check length. Taking an address creates an alias.
func byteFormalIndexUse(x *ast.IndexExpr, parents map[ast.Node]ast.Node, allowElementWrite bool) bool {
	at := outerRuneRowExpr(x, parents)
	switch n := parents[at].(type) {
	case *ast.UnaryExpr:
		return n.Op != token.AND
	case *ast.AssignStmt:
		for _, lhs := range n.Lhs {
			if lhs == at {
				return allowElementWrite
			}
		}
	case *ast.RangeStmt:
		return n.Key != at && n.Value != at
	case *ast.IncDecStmt:
		return allowElementWrite
	}
	return true
}

// Only exact ordinary same-package functions participate. Every reference
// to the formal must be consumed by a verified content operation. In
// particular, assignment, returned/stored aliases, cap and enclosing slice
// bounds do not satisfy this leaf proof. Reject cycles rather than assume
// a recursive summary, and do not reason about interface/callback calls.
func (c *Compiler) byteFormalContentsOnly(p *Package, fn *types.Func, pos int, open map[*types.Var]bool) bool {
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.TypeParams().Len() != 0 || pos >= sig.Params().Len() {
		return false
	}
	formal := sig.Params().At(pos)
	if !goBytes(formal.Type()) || open[formal] {
		return false
	}
	e := Emitter{c: c, p: p}
	decl := e.localBody(fn)
	if decl == nil {
		return false
	}
	open[formal] = true
	defer delete(open, formal)
	var parents []ast.Node
	valid := true
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		if n == nil {
			parents = parents[:len(parents)-1]
			return true
		}
		if !valid {
			return false
		}
		if id, ok := n.(*ast.Ident); ok && p.Info.Uses[id] == formal {
			if !c.byteContentsOnly(p, id, parents, open, false) {
				valid = false
				return false
			}
		}
		parents = append(parents, n)
		return true
	})
	return valid
}

// Check every use of this short declaration. Plans that require len alone
// keep that restriction even when ordinary tests also allow scalar indexing.
func localStringByteUse(p *Package, call *ast.CallExpr, parents []ast.Node, allowIndex bool) bool {
	for i := len(parents) - 1; i >= 0; i-- {
		switch n := parents[i].(type) {
		case *ast.ParenExpr:
			continue
		case *ast.IndexExpr:
			if !allowIndex || ast.Unparen(n.X) != call {
				return false
			}
			// Only the index and its enclosing parentheses are needed
			// to distinguish a scalar read from a write or address.
			uses := make(map[ast.Node]ast.Node)
			for j := i; j > 0; j-- {
				uses[parents[j]] = parents[j-1]
				if _, paren := parents[j-1].(*ast.ParenExpr); !paren {
					return byteFormalIndexRead(n, uses)
				}
			}
			return false
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE || len(n.Lhs) != 1 || len(n.Rhs) != 1 || ast.Unparen(n.Rhs[0]) != call {
				return false
			}
			id, ok := n.Lhs[0].(*ast.Ident)
			if !ok {
				return false
			}
			v, ok := p.Info.Defs[id].(*types.Var)
			if !ok || !goBytes(v.Type()) {
				return false
			}
			var owner ast.Node
			for j := i - 1; j >= 0 && owner == nil; j-- {
				switch f := parents[j].(type) {
				case *ast.FuncDecl:
					owner = f.Body
				case *ast.FuncLit:
					owner = f.Body
				}
			}
			if owner == nil {
				return false
			}
			uses := parentNodes(owner)
			valid, saw := true, false
			ast.Inspect(owner, func(raw ast.Node) bool {
				if !valid {
					return false
				}
				ref, ok := raw.(*ast.Ident)
				if !ok || p.Info.Uses[ref] != v {
					return true
				}
				saw = true
				x := outerRuneRowExpr(ref, uses)
				if index, ok := uses[x].(*ast.IndexExpr); ok && allowIndex {
					for node := uses[index]; node != nil; node = uses[node] {
						if _, capture := node.(*ast.FuncLit); capture {
							valid = false
							return false
						}
					}
					valid = index.X == x && byteFormalIndexUse(index, uses, true)
					return valid
				}
				consumer, ok := uses[x].(*ast.CallExpr)
				if !ok || len(consumer.Args) != 1 || consumer.Args[0] != x {
					valid = false
					return false
				}
				f, ok := ast.Unparen(consumer.Fun).(*ast.Ident)
				valid = ok && p.Info.ObjectOf(f) == types.Universe.Lookup("len")
				return valid
			})
			return valid && saw
		default:
			return false
		}
	}
	return false
}
