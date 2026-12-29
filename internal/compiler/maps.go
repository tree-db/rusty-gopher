package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

func (e Emitter) mapType(t types.Type, n ast.Node) *types.Map {
	m := e.loweredMapShape(t)
	if m == nil {
		return nil
	}
	if plainBinary64Map(t) == m {
		if e.genericName != "" {
			e.reject(n, "binary64 map keys require ordinary nongeneric code")
		}
		e.basic(m.Key(), n)
		e.basic(m.Elem(), n)
		e.c.usesMap, e.c.usesBinary64Map, e.c.otherReservedMapKey = true, true, true
		return m
	}
	e.validateMapKey(m.Key(), n)
	if e.retainedCallbackMap(m) {
		e.c.usesMap = true
		return m
	}
	if e.ordinaryAnyCollections() && ordinaryAnyCollectionTag(m) == "Object" {
		e.c.usesMap = true
		return m
	}
	if goFloat32(m.Elem()) {
		e.reject(n, "binary32 map values are not lowered")
	}
	if child, ok := m.Elem().(*types.Map); ok {
		if _, recursive := child.Elem().(*types.Map); recursive {
			e.reject(n, "only two map layers are lowered")
		}
		e.validateMapKey(child.Key(), n)
		if goFloat32(child.Elem()) {
			e.reject(n, "binary32 map values are not lowered")
		}
		e.basic(child.Elem(), n)
	} else if q := e.sliceMapValue(m); q != nil {
		if !e.c.sliceMapValueOrder || e.genericName != "" {
			e.reject(n, "slice-valued map requires prechecked nongeneric typed storage")
		}
		e.sliceType(q, n)
	} else if !emptyMapValue(m.Elem()) {
		e.basic(m.Elem(), n)
	}
	e.c.usesMap = true
	return m
}
func (e Emitter) validateMapKey(k types.Type, n ast.Node) {
	if !types.Identical(k, types.Typ[types.String]) {
		e.c.otherReservedMapKey = true
	}
	if goFloat32(k) {
		e.reject(n, "binary32 map keys are not lowered")
	}
	if goFloat64(k) {
		e.reject(n, "binary64 map keys are not lowered")
	}
	e.basic(k, n)
}

// This lookup reads the existing immutable Vec-of-pairs representation.
// The ordinary global emitter still requires a literal and rejects writes.
func (e Emitter) privateStaticStringMap(v *types.Var, m *types.Map) bool {
	return v != nil && m != nil && v.Pkg() == e.p.Type && !ast.IsExported(v.Name()) &&
		types.Identical(m.Key(), types.Typ[types.String]) && types.Identical(m.Elem(), types.Typ[types.String])
}

func (c *Compiler) collectStaticStringLookupOrder() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.staticStringMapLookupOrder {
					return false
				}
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				if s, ok := n.(*ast.ValueSpec); ok && e.staticRecordCollectionDecl(s) {
					c.staticStringMapLookupOrder = true
					return false
				}
				if ix, ok := n.(*ast.IndexExpr); ok {
					m, _ := p.Info.TypeOf(ix.X).(*types.Map)
					c.staticStringMapLookupOrder = e.privateStaticStringMap(e.globalVar(ix.X), m) || e.privateStaticRecordMap(e.globalVar(ix.X), m)
				}
				return !c.staticStringMapLookupOrder
			})
			if c.staticStringMapLookupOrder {
				return
			}
		}
	}
}

func (e Emitter) mapGet(n *ast.IndexExpr, m *types.Map) string {
	if v := e.globalVar(n.X); v != nil {
		if !e.privateStaticStringMap(v, m) && !e.c.staticStringInt64Maps[v] {
			e.reject(n, "static global maps support range only")
		}
		e.c.staticStringMapLookup = true
		body := e.object(v, v.Name()) + ".with(|rows| rows.iter().find(|(key, _)| key == &_g_map_key).map(|(_, value)| value.clone()))"
		if t, ok := e.p.Info.TypeOf(n).(*types.Tuple); ok && t.Len() == 2 && e.p.Info.Types[n].HasOk() {
			body = "match " + body + " { Some(value) => (value,true), None => (Default::default(),false) }"
		} else {
			body += ".unwrap_or_default()"
		}
		return "{ let _g_map_key = " + e.eval(n.Index, m.Key()) + "; " + body + " }"
	}
	method := "get"
	if t, ok := e.p.Info.TypeOf(n).(*types.Tuple); ok && t.Len() == 2 && e.p.Info.Types[n].HasOk() {
		method = "get_ok"
	}
	return "(" + e.eval(n.X, nil) + ")." + method + "(&(" + e.eval(n.Index, m.Key()) + "))"
}
func (e Emitter) mapLit(n *ast.CompositeLit, m *types.Map) string {
	var ps []string
	for _, x := range n.Elts {
		p, ok := x.(*ast.KeyValueExpr)
		if inner, nested := m.Elem().(*types.Map); nested {
			if !ok || e.p.Info.Types[p.Key].Value == nil || !e.constantMapRow(p.Value, inner) {
				e.reject(x, "nested map literals require constant keys and a nil or constant inner map literal")
			}
		} else if e.sliceMapValue(m) != nil {
			if !ok || e.p.Info.Types[p.Key].Value == nil || !e.constantMapSliceRow(p.Value) {
				e.reject(x, "slice-valued map literals require constant keys and nil or constant slice values")
			}
		} else if emptyMapValue(m.Elem()) {
			if !ok || e.p.Info.Types[p.Key].Value == nil {
				e.reject(x, "empty-struct map literals require constant keys and empty struct literals")
			}
			lit, ok := ast.Unparen(p.Value).(*ast.CompositeLit)
			if !ok || len(lit.Elts) != 0 || !types.Identical(e.p.Info.TypeOf(lit), m.Elem()) {
				e.reject(x, "empty-struct map literals require constant keys and empty struct literals")
			}
		} else if !ok || e.p.Info.Types[p.Key].Value == nil || e.p.Info.Types[p.Value].Value == nil {
			e.reject(x, "map literals support constant keys and values only")
		}
		ps = append(ps, "("+e.eval(p.Key, m.Key())+", "+e.eval(p.Value, m.Elem())+")")
	}
	return "<" + e.valueType(m, n) + ">::literal(vec![" + strings.Join(ps, ", ") + "])"
}
func (e Emitter) constantMapRow(x ast.Expr, want *types.Map) bool {
	if e.nilLiteral(x) {
		return true
	}
	lit, ok := ast.Unparen(x).(*ast.CompositeLit)
	return ok && types.Identical(e.p.Info.TypeOf(lit), want)
}
func (e Emitter) checkMapOrder(root ast.Node) {
	externalFixedTableOrder := false
	for _, plan := range e.p.externalTables {
		if plan.fixed != nil {
			externalFixedTableOrder = true
			break
		}
	}
	type flags struct {
		lookup, call       bool
		bytePlanCall       bool            // uses the newly admitted read-only byte pipeline
		snapshot           bool            // any backing snapshot during the operand
		freeSnapshot       bool            // not required before an ordinary call inside this operand
		adapter            diffOperandKind // a checked adapter in this operand's evaluated expression
		mathCall           bool            // operand contains an admitted exact binary64 math adapter
		nativeIEEE         bool            // operand reaches a checked native IEEE operation
		stringCopy         bool            // operand mutates byte backing from a string
		format             formatOrder     // operand contains a newly admitted typed format adapter
		paddedFormat       bool            // the new direct formatter needs the padded diagnostic
		featureGraphEffect bool            // an evaluated call can matter to a feature graph guard
		newIOOrder         bool            // operand contains a newly admitted buffered or Unicode operation
		runeText           bool            // operand contains a newly admitted exact rune conversion
		arrayPtr           bool            // operand contains an admitted pointer-to-array access
		scalarPtr          bool            // operand contains a newly admitted builtin scalar pointer
		checksum           bool            // operand contains a typed scoped checksum call
		scalarIface        bool            // an evaluated scalar interface call or value
		recordArray        bool            // a new plain-record array value or element read
		recordVararg       bool            // a typed variadic call with plain record elements
		nestedAnon         bool            // an anonymous test row in the extended nested-record subset
		pointerValueMethod bool            // a checked implicit record dereference
		recordPtrIdentity  bool            // an evaluated comparison of plain record pointer identities
	}
	memo := map[ast.Expr]flags{}
	var readerAtOrder *readerAtSiblingOrder
	if len(e.c.readerAtRecords) != 0 {
		readerAtOrder = &readerAtSiblingOrder{
			e: e, pairs: map[[2]ast.Expr]bool{}, operands: map[ast.Expr]operandOrder{}, visited: map[ast.Expr]bool{},
		}
	}
	var featureOrder map[ast.Expr]operandOrder
	checkFeatureOrder := func(group []ast.Expr, detail string) {
		// walkMapOrderGroups already visits nested sibling groups.
		// Reuse the same typed operand summaries for these graph guards.
		if featureOrder == nil {
			featureOrder = make(map[ast.Expr]operandOrder)
		}
		e.checkImmediateSiblingTrapOrder(group, detail, featureOrder)
	}
	var callEffects map[*ast.CallExpr]bool
	stringSliceSprintfOrder := len(e.c.stringSliceSprintfCalls) != 0
	intSliceSprintfOrder := len(e.c.intSliceSprintfCalls) != 0
	stockByteGraph := e.c.stockByteBuiltinGraph()
	featureGraphOrder := len(e.c.recursiveRecords)!=0 || e.c.nativeBufioGraph || e.c.returnedFormatBytes || e.c.unsignedPointerCompoundOrder || len(e.c.openScalarAPI) != 0 || e.c.testRecordVectorGraph || len(e.c.indexedReadonlyPointers) != 0 || len(e.c.indexedRecordSliceFields) != 0 || len(e.c.privateIntSnapshotCalls) != 0 || len(e.c.freshBufferFormats) != 0 || len(e.c.recordErrorCalls) != 0 || len(e.c.literalNumericCalls) != 0 || e.c.mapConsumerGraph() || len(e.c.scalarPointerPrintSites) != 0 || len(e.c.recordPrints) != 0 || len(e.c.errorPrints) != 0 || len(e.c.recursiveIntRecurrences) != 0 || len(e.c.closedPrintlnCalls) != 0 || len(e.c.stringTransformCalls) != 0 || len(e.c.plainSlicePrints) != 0 || len(e.c.variadicIntStdout) != 0 || len(e.c.nativePrintfs) != 0 || e.c.linkedIntList != nil || e.c.statefulCounterGraph() || e.c.lexicalPaths != nil || len(e.c.defaultFloatPrintSites) != 0 || stockByteGraph != "" || len(e.c.privateReadOnlyTestBytes) != 0 || e.c.stringsCompareOrder || e.c.namedSortFuncOrder || e.c.constStringArrayRowsOrder || e.c.decimalUint64Order || e.c.utf8RuneCodecOrder || e.c.paddedDecimalOrder || e.c.itoaOrder || e.c.fnv64Order || e.c.mapsCloneOrder || e.c.binary32Order || e.c.sortedMapOrder || e.c.bitsTrailingZeros8Order || e.c.nativeBitCountOrder || e.c.floatPredicateOrder || len(e.c.pcgLocals) != 0 || len(e.c.legacyRandLocals) != 0 || e.c.floatTestRows || e.c.sharpDiagnosticOrder || e.c.sharpStringSliceOrder || e.c.benchmarkFixtureSelection || e.c.fixedIntArrayOrder || e.c.closedSliceIndexOrder || e.c.closedGenericMapKeysOrder || e.c.literalTestByteOrder || e.c.wrappedErrorOrder || e.c.scalarGlobalRangeOrder || e.c.numericTestDiagOrder || e.c.sliceClearOrder || e.c.sliceCompoundOrder || e.c.groupedZeroGlobalOrder || e.c.numericWordRecordOrder || len(e.c.pointerZeroTailMakes) != 0 || len(e.c.staticNominalStringReads) != 0 || len(e.c.nominalStringerPrints) != 0 || len(e.c.nominalTextErrors) != 0 || e.c.scopedIntYieldGraph()
	featureGraphOrder = featureGraphOrder || len(e.c.indexedSortSlices) != 0 || len(e.c.lexicalTestByteRecords) != 0 || e.c.sortFuncExtensionGraph() || e.c.nativeByteTrimOrder || e.c.namedStockTestMode
	featureGraphOrder = featureGraphOrder || e.c.openLiveSliceOrder || e.c.pushSeqGraph() || e.c.literalRegexpGraph() || e.c.advancedStdoutGraph() || e.c.processInputGraph() || e.c.regexpASCIIRuns != nil
	featureGraphOrder = featureGraphOrder || e.c.scalarPointerHelperOrder || e.c.sliceEndpointOrder || e.c.scalarCallableFactoryOrder || e.c.mappedCallbackOrder || stringSliceSprintfOrder || intSliceSprintfOrder
	featureGraphOrder = featureGraphOrder || len(e.c.dynamicDecimalAtoiCalls) != 0
	featureGraphOrder = featureGraphOrder || e.c.liveUnitStringFixtures != nil
	featureGraphOrder = featureGraphOrder || len(e.c.ordinaryAnyCollectionPackages) != 0
	featureGraphOrder = featureGraphOrder || len(e.c.nativeAppendFloatCalls) != 0
	featureGraphOrder = featureGraphOrder || e.c.nativeStockRound != nil
	featureGraphOrder = featureGraphOrder || e.c.nativeStockModFMA != nil
	get := func(x ast.Expr) flags {
		if f, ok := memo[x]; ok {
			return f
		}
		var f flags
		var callDepth int
		var visit func(ast.Node) bool
		visitPlace := func(owner ast.Expr) {
			if id, ok := ast.Unparen(owner).(*ast.Ident); ok {
				// Naming the owner of a field is not a load of the
				// whole record. Keep the existing pointer-slot guard.
				f.lookup = f.lookup || e.slotVar(id) != nil
				return
			}
			ast.Inspect(owner, visit)
		}
		visit = func(n ast.Node) bool {
			if x, ok := n.(ast.Expr); ok {
				if e.unevaluatedOrderExpr(x) {
					return false
				}
				// Evaluated pointer results reach enclosing arithmetic
				// through len/cap/nil tests as well as via indexing.
				f.arrayPtr = f.arrayPtr || fixedArrayPointer(e.p.Info.TypeOf(x)) != nil
				t := e.p.Info.TypeOf(x)
				f.nestedAnon = f.nestedAnon || e.nestedAnonTestRecord(t)
				f.scalarPtr = f.scalarPtr || scalarPointerElem(t) != nil
				f.scalarIface = f.scalarIface || e.scalarIface(t) != nil
				if a, ok := types.Unalias(t).(*types.Array); ok && e.plainNamedValueRecord(a.Elem()) {
					f.recordArray = true
				}
			}
			switch p := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.BinaryExpr:
				if (p.Op == token.EQL || p.Op == token.NEQ) && e.plainRecordPointerIdentity(e.p.Info.TypeOf(p.X), e.p.Info.TypeOf(p.Y)) {
					f.recordPtrIdentity = true
				}
			case *ast.UnaryExpr:
				if p.Op == token.AND && e.slotVar(p.X) != nil {
					return false
				}
				if p.Op == token.AND && fixedArrayPointer(e.p.Info.TypeOf(p)) != nil {
					if field := e.arrayFieldSelector(p.X); field != nil {
						indirect := e.p.Info.Selections[field].Indirect()
						f.arrayPtr = f.arrayPtr || indirect
						f.lookup = f.lookup || indirect
						visitPlace(field.X)
						return false
					}
				}
			case *ast.StarExpr:
				if e.slotPointerElem(e.p.Info.TypeOf(p.X)) != nil {
					f.lookup = true
				}
			case *ast.Ident:
				if e.slotVar(p) != nil {
					f.lookup = true
				}
				if v, ok := e.p.Info.ObjectOf(p).(*types.Var); ok && hasArrayFields(v.Type()) {
					// A whole record is copied by value, including
					// data another operand can change through a view.
					f.lookup = true
				}
			case *ast.SelectorExpr:
				sel := e.p.Info.Selections[p]
				if sel != nil && sel.Kind() == types.FieldVal {
					if sel.Indirect() || e.arrayFieldSelector(p) != nil {
						f.lookup = true
					}
					visitPlace(p.X)
					return false
				}
				if e.pointerValueMethodRecord(sel) != nil {
					f.pointerValueMethod = true
					f.snapshot = true
					f.freeSnapshot = f.freeSnapshot || callDepth == 0
				}
				if sel != nil && sel.Kind() == types.MethodVal && e.slotVar(p.X) != nil && e.ptrElem(sel.Obj().Type().(*types.Signature).Recv().Type()) != nil {
					return false
				}
			case *ast.SliceExpr:
				if fixedArrayPointer(e.p.Info.TypeOf(p.X)) != nil {
					f.arrayPtr = true
					f.lookup = true
				}
				if field := e.arrayFieldSelector(p.X); field != nil {
					// Creating an array field view clones its header,
					// not its contents. Still inspect the real owner
					// and bounds and preserve the indirect nil guard.
					f.lookup = f.lookup || e.p.Info.Selections[field].Indirect()
					visitPlace(field.X)
					for _, bound := range []ast.Expr{p.Low, p.High, p.Max} {
						if bound != nil {
							ast.Inspect(bound, visit)
						}
					}
					return false
				}
			case *ast.IndexExpr:
				if f.adapter == "" && e.staticIntTableOperand(p) {
					f.adapter = diffOperandKind("static integer table")
				}
				if fixedArrayPointer(e.p.Info.TypeOf(p.X)) != nil {
					f.arrayPtr = true
					f.lookup = true
				}
				if e.arraySlotVar(p.X) != nil || e.arrayFieldSelector(p.X) != nil {
					f.lookup = true
				}
				if v := e.p.Info.TypeOf(p.X); v != nil {
					if _, ok := v.Underlying().(*types.Slice); ok {
						f.lookup = true
					}
				}
				if e.loweredMapShape(e.p.Info.TypeOf(p.X)) != nil && e.globalVar(p.X) == nil {
					f.lookup = true
				}
			case *ast.CallExpr:
				// A proved endian window cannot trap or write. It still
				// reads backing bytes: do not move it across an ordinary
				// sibling call that could change those bytes.
				f.lookup = f.lookup || e.guardedEndianCalls[p]
				if f.adapter == "" {
					f.adapter = e.diffOperandAdapter(p)
				}
				f.mathCall = f.mathCall || e.exactMathOrderCall(p)
				f.nativeIEEE = f.nativeIEEE || e.c.nativeStockIEEE.orders(p)
				if q := e.c.nativeStockExpExample; q != nil && q.calls[p] != "" {
					f.nativeIEEE = true
				}
				f.stringCopy = f.stringCopy || stringCopyDestination(e.p, p) != nil
				sig, _ := e.p.Info.TypeOf(p.Fun).(*types.Signature)
				f.recordVararg = f.recordVararg || e.recordVariadicSignature(sig)
				if order := e.formatOrderCall(p); order == paddedDecimalFormat {
					f.paddedFormat = true
				} else {
					f.format = max(f.format, order)
				}
				if (featureGraphOrder || e.c.emptyMapValueOrder || f.paddedFormat) && !f.featureGraphEffect {
					effect, known := callEffects[p]
					if !known {
						// Use the same typed effect classification as the
						// trap proof, not the narrower storage-call flag.
						_, effect = e.orderCallKind(p)
						if callEffects == nil {
							callEffects = make(map[*ast.CallExpr]bool)
						}
						callEffects[p] = effect
					}
					f.featureGraphEffect = effect
				}
				f.newIOOrder = f.newIOOrder || e.needsBufferOrder(p)
				f.checksum = f.checksum || e.scopedChecksumOrder(p)
				f.arrayPtr = f.arrayPtr || e.addressedArrayReceiverCall(p)
				f.scalarIface = f.scalarIface || e.exactScalarInterfaceCall(p)
				runeSnapshot := runeSnapshotInput(e.p, p) != nil
				namedTextSnapshot := e.c.namedTextElementSnapshots[p]
				f.runeText = f.runeText || runeSnapshot || namedTextSnapshot == types.Int32 || runeScalarTextInput(e.p, p) != nil
				if e.ownedByteSnapshotInput(p) != nil || runeSnapshot || namedTextSnapshot != types.Invalid {
					f.snapshot = true
					f.freeSnapshot = f.freeSnapshot || callDepth == 0
				}
				if !e.p.Info.Types[p.Fun].IsType() {
					id, _ := ast.Unparen(p.Fun).(*ast.Ident)
					b, _ := e.p.Info.Uses[id].(*types.Builtin)
					if b != nil && (b.Name() == "len" || b.Name() == "cap") {
						if e.p.Info.Types[p].Value != nil {
							// Constant len/cap does not evaluate its argument.
							return false
						}
						if len(p.Args) == 1 {
							if e.loweredMapShape(e.p.Info.TypeOf(p.Args[0])) != nil {
								f.lookup = true
							}
						}
					} else if (b == nil || b.Name() != "make") && integerExtremumType(e.p, p) == nil && e.decimalItoaArg(p) == nil {
						effect := e.readOnlyCallEffect(p)
						if effect == provedTotalScalar {
							if e.rangeTotalScalarInputs(p) {
								e.c.usesRangeSafeScalarCalls = true
							} else if !e.countedIntScalarCalls[p] {
								effect = unknownReadEffect
							}
						}
						f.call = f.call || effect == unknownReadEffect
						f.bytePlanCall = f.bytePlanCall || effect == provedBytePlan
					}
					if b == nil {
						// A call must consume its own inputs before it
						// executes. A snapshot obtained then cannot be
						// moved past a later lexical sibling call.
						callDepth++
						ast.Inspect(p.Fun, visit)
						for _, arg := range p.Args {
							ast.Inspect(arg, visit)
						}
						callDepth--
						return false
					}
				}
			}
			return true
		}
		ast.Inspect(x, visit)
		memo[x] = f
		return f
	}
	test := func(n ast.Node, group []ast.Expr) {
		if b, ok := n.(*ast.BinaryExpr); ok && len(group)==2 && group[0]==b.X && group[1]==b.Y && e.recursiveCallComparison(b) { return }
		readerAtPair := readerAtOrder.provedPair(group)
		var old flags
		for _, a := range group {
			if a == nil {
				continue
			}
			f := get(a)
			if !readerAtPair && ((old.lookup || old.freeSnapshot) && f.call || old.call && (f.lookup || f.snapshot)) && !e.closedScalarStringerMapGroup(n, group) {
				e.reject(n, "separate a map, pointer or slice read from sibling calls into separate statements")
			}
			// Only record a new byte proof when it was needed to avoid
			// the existing storage-read/sibling-call refusal.
			if (old.lookup || old.freeSnapshot) && f.bytePlanCall || old.bytePlanCall && (f.lookup || f.snapshot) {
				e.c.usesBytePipelineSiblings = true
			}
			old.lookup = old.lookup || f.lookup
			old.call = old.call || f.call
			old.bytePlanCall = old.bytePlanCall || f.bytePlanCall
			old.freeSnapshot = old.freeSnapshot || f.freeSnapshot
			old.newIOOrder = old.newIOOrder || f.newIOOrder
			old.runeText = old.runeText || f.runeText
			old.arrayPtr = old.arrayPtr || f.arrayPtr
			old.scalarPtr = old.scalarPtr || f.scalarPtr
			old.checksum = old.checksum || f.checksum
			old.scalarIface = old.scalarIface || f.scalarIface
			old.recordArray = old.recordArray || f.recordArray
			old.recordVararg = old.recordVararg || f.recordVararg
			old.nestedAnon = old.nestedAnon || f.nestedAnon
			old.pointerValueMethod = old.pointerValueMethod || f.pointerValueMethod
			old.recordPtrIdentity = old.recordPtrIdentity || f.recordPtrIdentity
			if old.adapter == "" {
				old.adapter = f.adapter
			}
			old.mathCall = old.mathCall || f.mathCall
			old.nativeIEEE = old.nativeIEEE || f.nativeIEEE
			old.stringCopy = old.stringCopy || f.stringCopy
			old.format = max(old.format, f.format)
			old.paddedFormat = old.paddedFormat || f.paddedFormat
			old.featureGraphEffect = old.featureGraphEffect || f.featureGraphEffect
		}
		if len(group) > 1 && old.nativeIEEE {
			checkFeatureOrder(group, nativeStockIEEEOrder)
		}
		if len(group) > 1 && old.recordPtrIdentity {
			checkFeatureOrder(group, "record pointer identity in enclosing operands mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && (old.pointerValueMethod || e.c.pointerValueMethodOrderGraph) {
			checkFeatureOrder(group, pointerValueMethodOrder)
		}
		if len(group) > 1 && len(e.c.sliceDirectRanges) != 0 {
			e.checkSiblingTrapOrder(group, e.c.sliceDirectRangeFeature()+" graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.inlineTestBoolCalls) != 0 {
			e.checkSiblingTrapOrder(group, "inline test bool callback graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.mutableRecordOrder {
			e.checkSiblingTrapOrder(group, "generic mutable record graph mixes calls with potentially trapping operands")
		}
		if len(group)>1 && e.c.nativeBufioGraph && old.featureGraphEffect {
			e.checkSiblingTrapOrder(group,"typed native bufio graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.unsignedPointerCompoundOrder && old.featureGraphEffect {
			e.checkSiblingTrapOrder(group, unsignedPointerCompoundFeature+" graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.returnedFormatBytes && old.featureGraphEffect {
			e.checkSiblingTrapOrder(group, returnedFormatBytesFeature+" graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.namedStockTestMode && old.featureGraphEffect {
			e.checkSiblingTrapOrder(group, namedStockUnitFeature+" graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.recursiveScalarAny && old.featureGraphEffect {
			e.checkSiblingTrapOrder(group, recursiveAnyOrderDiagnostic)
			call, _ := n.(*ast.CallExpr)
			if !e.recursiveTestHelperSnapshots(call, group) {
				e.checkStableScalarSnapshots(group, recursiveAnySnapshotDiagnostic)
			}
		}
		if len(group)>1 && len(e.c.recursiveRecords)!=0 && old.featureGraphEffect {
            e.checkSiblingTrapOrder(group,"recursive record graph mixes calls with potentially trapping operands")
        }
		if len(group) > 1 && e.c.usesFixedStableUnique {
			checkFeatureOrder(group, "bounded stable slice scan graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.branchGenericOrder {
			e.checkSiblingTrapOrder(group, "generic selector graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.openScalarAPI) != 0 && old.featureGraphEffect {
			e.checkSiblingTrapOrder(group, "open scalar generic graph mixes calls with potentially trapping operands")
			e.checkOpenScalarSnapshots(group)
		}
		if len(group) > 1 && len(e.c.copyBufferCalls) != 0 {
			e.checkSiblingTrapOrder(group, e.c.copyDispatchGraphLabel()+" graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.exampleStreamCloses) != 0 {
			e.checkSiblingTrapOrder(group, "captured Example writer graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 {
			// Evaluating an adapter's own arguments safely does not order a
			// trap in another expression against the adapter or its arguments.
			call, isCall := n.(*ast.CallExpr)
			// A conversion has one evaluated operand, not a callable receiver.
			// Its nested rune expression receives its own check.
			conversionCall := isCall && e.p.Info.Types[call.Fun].IsType()
			switch {
			case e.staticDefers:
				e.checkSiblingTrapOrder(group, "static defer frame mixes calls with potentially trapping operands")
			case old.format != legacyFormat:
				e.checkSiblingTrapOrder(group, old.format.diagnostic())
			case old.mathCall:
				e.checkSiblingTrapOrder(group, "math adapter sibling expressions mix calls with potentially trapping operands")
			case old.stringCopy:
				e.checkSiblingTrapOrder(group, "string copy in enclosing operands mixes calls with potentially trapping operands")
			case old.adapter != "":
				e.checkSiblingTrapOrder(group, string(old.adapter)+" adapter in enclosing operands mixes calls with potentially trapping operands")
			case old.runeText && !conversionCall:
				e.checkSiblingTrapOrder(group, "rune text conversion in enclosing operands mixes calls with potentially trapping operands")
			case old.checksum:
				e.checkSiblingTrapOrder(group, "scoped checksum sibling expressions mix calls with potentially trapping operands")
			case old.newIOOrder || e.stringReaderSeekOrderOperands(group):
				e.checkSiblingTrapOrder(group, "separate buffered I/O or Unicode adapter operands that mix calls with a possible trap")
			case old.arrayPtr:
				e.checkSiblingTrapOrder(group, "array pointer sibling expressions mix calls with potentially trapping operands")
			case old.recordArray:
				e.checkSiblingTrapOrder(group, "record array sibling expressions mix calls with potentially trapping operands")
			case old.recordVararg:
				e.checkSiblingTrapOrder(group, "record variadic call in enclosing operands mixes calls with potentially trapping operands")
			case old.scalarPtr:
				e.checkSiblingTrapOrder(group, "scalar pointer sibling expressions mix calls with potentially trapping operands")
			case old.scalarIface:
				e.checkSiblingTrapOrder(group, "scalar interface sibling expressions mix calls with potentially trapping operands")
			case old.nestedAnon:
				e.checkSiblingTrapOrder(group, nestedAnonRecordOrder)
			case len(e.c.staticDeferFrames) != 0:
				// A later call can enter a static cleanup even when
				// this function has no defer, including through an
				// adapter or a callback. Keep all earlier checks and
				// reject the still-unsequenced ordinary sibling group.
				e.checkSiblingTrapOrder(group, "static defer graph mixes calls with potentially trapping operands")
			case e.c.builtinPrintlnOrder:
				e.checkSiblingTrapOrder(group, "builtin println graph mixes calls with potentially trapping operands")
			case e.c.immediateScalarVoidOrder:
				e.checkSiblingTrapOrder(group, "immediate scalar closure graph mixes calls with potentially trapping operands")
			case len(e.c.closedCommandBools) != 0:
				e.checkSiblingTrapOrder(group, "mutable bool command mixes calls with potentially trapping operands")
			case len(e.c.defaultIntPackageSlots) != 0:
				e.checkSiblingTrapOrder(group, "plain int package slots mix calls with potentially trapping operands")
			case e.c.localEmptyRecordArrayOrder:
				e.checkSiblingTrapOrder(group, "local empty-record array graph mixes calls with potentially trapping operands")
			case len(e.c.terminalIntegerPanicSites) != 0:
				e.checkSiblingTrapOrder(group, "terminal integer panic graph mixes calls with potentially trapping operands")
			case e.c.decimalMismatchOrder:
				e.checkSiblingTrapOrder(group, decimalMismatchFormat.diagnostic())
			case e.c.lexicalIntegerOrder:
				e.checkSiblingTrapOrder(group, "lexical integer graph mixes calls with potentially trapping operands")
			case e.c.stringCursorOrder:
				// An ordinary helper/callback can reach an adapter even when
				// this operand contains no imported call at all.
				e.checkSiblingTrapOrder(group, "byte-string cursor graph mixes calls with potentially trapping operands")
			case e.c.runeUnicodeOrder:
				// A surrounding Go call may hide a new Unicode adapter and
				// ordinary effects not visible among its rune operands.
				e.checkSiblingTrapOrder(group, "Unicode rune graph mixes calls with potentially trapping operands")
			case e.c.scalarPointerOrder:
				// The call may reach a scalar pointer through an ordinary
				// helper even when no pointer appears in these operands.
				e.checkSiblingTrapOrder(group, "scalar-pointer graph mixes calls with potentially trapping operands")
			case e.c.stringBuilderOrder:
				e.checkSiblingTrapOrder(group, "strings.Builder graph mixes calls with potentially trapping operands")
			case e.c.taggedByteErrorOrder:
				// Ordinary and method arguments can box a named byte without
				// explicit conversion syntax. A sibling can also reach that
				// operation through a helper whose signature does not mention it.
				e.checkSiblingTrapOrder(group, "named byte error graph mixes calls with potentially trapping operands")
			case len(e.c.liveRecordTables) != 0:
				e.checkSiblingTrapOrder(group, "live record table graph mixes calls with potentially trapping operands")
			case len(e.c.fixedRecordTables) != 0 || externalFixedTableOrder:
				// An ordinary helper may read a fixed table, with
				// calls or traps in its body invisible in its signature.
				e.checkSiblingTrapOrder(group, "fixed record table graph mixes calls with potentially trapping operands")
			case len(e.c.indexedByteReads) != 0:
				// Constant-length and nonescaping reads are not an order
				// guarantee: the reader's ordinary call may have effects.
				e.checkSiblingTrapOrder(group, "direct byte read graph mixes calls with potentially trapping operands")
			case e.c.byteIndexedGenericOrder:
				// The reached specialization can contain a checked byte
				// access even when neither operand mentions the template.
				e.checkSiblingTrapOrder(group, "generic byte-indexed graph mixes calls with potentially trapping operands")
			case e.c.numericUintptrOrder:
				// A new numeric word value can enable a helper even
				// when its caller does not mention the type.
				e.checkSiblingTrapOrder(group, "numeric uintptr graph mixes calls with potentially trapping operands")
			case e.c.integerExtremumOrder:
				e.checkSiblingTrapOrder(group, "integer min/max graph mixes calls with potentially trapping operands")
			case e.c.floatExtremumOrder:
				e.checkSiblingTrapOrder(group, "floating min/max or binary64 bits graph mixes calls with potentially trapping operands")
			case len(e.c.localUnsignedUpdates) != 0 || len(e.c.slicedUnsignedUpdates) != 0:
				e.checkSiblingTrapOrder(group, "local unsigned array update graph mixes calls with potentially trapping operands")
			case e.c.bitsRotateOrder:
				e.checkSiblingTrapOrder(group, "bit rotation graph mixes calls with potentially trapping operands")
			case e.c.byteCompareOrder:
				e.checkSiblingTrapOrder(group, "byte cmp.Compare graph mixes calls with potentially trapping operands")
			case e.c.bytesLexCompareOrder:
				e.checkSiblingTrapOrder(group, "bytes.Compare graph mixes calls with potentially trapping operands")
			case e.byteSliceSortOrderOperands(group):
				e.checkSiblingTrapOrder(group, "byte-slice SortFunc graph mixes calls with potentially trapping operands")
			case len(e.c.countedIntSliceReads) != 0:
				e.checkSiblingTrapOrder(group, "counted int slice read graph mixes calls with potentially trapping operands")
			case len(e.c.localRuneSlices) != 0:
				e.checkSiblingTrapOrder(group, "local string-to-rune graph mixes calls with potentially trapping operands")
			case e.c.orderedSliceReadOrder && e.orderedSliceOrderOperands(group):
				e.checkSiblingTrapOrder(group, "ordered slice graph mixes calls with potentially trapping operands")
			case e.c.typedNilByteAppendOrder || e.c.defaultFreshByteSpreadOrder:
				e.checkSiblingTrapOrder(group, "typed nil byte append graph mixes calls with potentially trapping operands")
			case len(e.c.privateByteAppends) != 0:
				e.checkSiblingTrapOrder(group, "private byte append graph mixes calls with potentially trapping operands")
			case len(e.c.privateStringAppends) != 0:
				e.checkSiblingTrapOrder(group, privateStringAppendFeature+" graph mixes calls with potentially trapping operands")
			case e.c.callbackLiteralRangeOrder:
				e.checkSiblingTrapOrder(group, "literal test callback range graph mixes calls with potentially trapping operands")
			case e.c.sliceMapValueOrder:
				e.checkSiblingTrapOrder(group, "slice-valued map graph mixes calls with potentially trapping operands")
			case e.c.namedMapOrder:
				e.checkSiblingTrapOrder(group, "named map graph mixes calls with potentially trapping operands")
			case e.c.stockDurationGraph():
				e.checkSiblingTrapOrder(group, stockDurationFeature+" graph mixes calls with potentially trapping operands")
			case e.c.firstOrderFunctionValues:
				e.checkSiblingTrapOrder(group, "first-order function value graph mixes calls with potentially trapping operands")
			case e.c.orderedSliceFieldStoreGraph:
				e.checkSiblingTrapOrder(group, "ordered slice field graph mixes calls with potentially trapping operands")
			case len(e.c.fixedByteArrayStores) != 0:
				e.checkSiblingTrapOrder(group, "fixed byte-array store graph mixes calls with potentially trapping operands")
			case len(e.c.projectedPointerTables) != 0 || e.c.floatScalarStepOrder:
				e.checkSiblingTrapOrder(group, "fixture projection or binary64 step graph mixes calls with potentially trapping operands")
			case e.c.namedSliceCastOrder:
				e.checkSiblingTrapOrder(group, "named slice cast graph mixes calls with potentially trapping operands")
			case len(e.c.stockFloatCastSites) != 0:
				e.checkSiblingTrapOrder(group, "numeric binary64 cast graph mixes calls with potentially trapping operands")
			case e.c.utf8RuneCodecOrder || (e.c.itoaOrder && !e.c.paddedDecimalOrder && !old.paddedFormat && !(e.c.byteCountOrder && e.orderedSliceOrderOperands(group))):
				if old.featureGraphEffect {
					detail := "strconv.Itoa graph mixes calls with potentially trapping operands"
					if e.c.utf8RuneCodecOrder {
						detail = "UTF-8 rune codec graph mixes calls with potentially trapping operands"
					}
					checkFeatureOrder(group, detail)
				}
			}
		}
		if len(group) > 1 && e.readAtLeastOrderOperands(group) {
			checkFeatureOrder(group, readAtLeastOrderDiagnostic)
		}
		if readerAtOrder != nil && len(group) > 1 && !readerAtPair {
			readerAtOrder.check(group)
		}
		// Enabling a shared byte view also enables operations through
		// ordinary compiled helpers and boxed Readers/Writers that are
		// not direct Bytes calls. Use the typed operand guard for this
		// entire mode; names and the static interface do not prove the
		// absence of a buffer at runtime.
		scalarGraphOrder := len(e.c.scalarIfaces) != 0 || e.c.floatFieldOrder
		if len(group) > 1 && (e.c.usesByteBufferViews || scalarGraphOrder && !old.scalarIface) {
			detail := "separate buffered I/O or Unicode adapter operands that mix calls with a possible trap"
			if !e.c.usesByteBufferViews {
				detail = "scalar-interface or binary64 field-update graph mixes calls with potentially trapping operands"
			}
			e.checkSiblingTrapOrder(group, detail)
		}
		if len(group) > 1 && e.c.nativeByteTrimOrder && old.featureGraphEffect {
			checkFeatureOrder(group, nativeByteTrimFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.paddedHexErrorOrder && old.featureGraphEffect {
			e.checkStableScalarSnapshots(group, paddedHexErrorSnapshotDiagnostic)
		}
		if len(group) > 1 && (old.paddedFormat || e.c.paddedDecimalOrder && old.featureGraphEffect) {
			detail := "zero-padded decimal format graph mixes calls with potentially trapping operands"
			if old.paddedFormat {
				detail = paddedDecimalFormat.diagnostic()
			}
			checkFeatureOrder(group, detail)
		}
		if len(group) > 1 && e.c.byteCountOrder && e.orderedSliceOrderOperands(group) {
			checkFeatureOrder(group, "singleton bytes.Count graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.fnv64Order && old.featureGraphEffect {
			checkFeatureOrder(group, "FNV-1a graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.emptyMapValueOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "empty-struct map graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.mapsCloneOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "maps.Clone graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.binary32Order && old.featureGraphEffect {
			checkFeatureOrder(group, "binary32 graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.sortedMapOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "sorted map key graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.bitsTrailingZeros8Order && old.featureGraphEffect {
			checkFeatureOrder(group, "bit trailing-zero graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.decimalUint64Order && old.featureGraphEffect {
			checkFeatureOrder(group, "decimal ParseUint graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.dynamicDecimalAtoiCalls) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, dynamicDecimalAtoiFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.liveUnitStringFixtures != nil && old.featureGraphEffect {
			checkFeatureOrder(group, liveUnitStringFixtureFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.ordinaryAnyCollectionPackages) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, "closed recursive data mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.nativeAppendFloatCalls) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, nativeAppendFloatFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.constStringArrayRowsOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "constant string array row graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.stringsCompareOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "strings.Compare graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.sortFuncExtensionGraph() && old.featureGraphEffect {
			checkFeatureOrder(group, localSortCallbackFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.namedSortFuncOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "named slices.SortFunc graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.privateReadOnlyTestBytes) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, "private contents-only test byte conversion graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.nativeBitCountOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "native bit count graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.floatPredicateOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "math classification graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.nativeStockRound != nil && old.featureGraphEffect {
			checkFeatureOrder(group, nativeStockRoundOrder)
		}
		if len(group) > 1 && old.featureGraphEffect && e.nativeStockModFMAOrderOperands(group) {
			checkFeatureOrder(group, nativeStockModFMAOrder)
		}
		if len(group) > 1 && e.c.floatTestRows && old.featureGraphEffect {
			checkFeatureOrder(group, "flat binary64 test table graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.legacyRandLocals) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, "seeded legacy rand graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.pcgLocals) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, "native PCG graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.benchmarkFixtureSelection && old.featureGraphEffect {
			checkFeatureOrder(group, "benchmark fixture selection mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.fixedIntArrayOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "fixed int array graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.mappedCallbackOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "typed slice transform graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.scalarCallableFactoryOrder && old.featureGraphEffect {
			// An ordinary helper may reach the factory even when the
			// enclosing operand does not contain a visible callable chain.
			checkFeatureOrder(group, "closed scalar callable factory graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.scalarPointerHelperOrder && old.featureGraphEffect {
			checkFeatureOrder(group, scalarPointerHelperFeature+" mix calls with potentially trapping operands")
			e.checkStableScalarSnapshots(group, scalarPointerHelperFeature+" mix calls with unstable scalar reads")
		}
		if len(group) > 1 && e.c.sliceEndpointOrder && old.featureGraphEffect {
			checkFeatureOrder(group, openSliceEndpointFeature+" mixes calls with potentially trapping operands")
			e.checkStableScalarSnapshots(group, openSliceEndpointFeature+" mixes calls with unstable scalar reads")
		}
		if len(group) > 1 && e.c.pushSeqGraph() && old.featureGraphEffect {
			checkFeatureOrder(group, pushSeqFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.openLiveSliceOrder && old.featureGraphEffect {
			checkFeatureOrder(group, openLiveSliceFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.closedSliceIndexOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "closed generic slice index graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.closedGenericMapKeysOrder && old.featureGraphEffect {
			checkFeatureOrder(group, closedGenericMapKeysFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && (e.c.sharpDiagnosticOrder || e.c.sharpStringSliceOrder || e.c.literalTestByteOrder) && old.featureGraphEffect {
			checkFeatureOrder(group, "native test byte fixture or sharp diagnostic graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.defaultFloatPrintSites) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, "native default floating stdout formatting mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.scopedIntYieldGraph() && old.featureGraphEffect {
			checkFeatureOrder(group, scopedIntYieldFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.linkedIntList != nil && old.featureGraphEffect {
			checkFeatureOrder(group, linkedIntListFeature+" graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.statefulCounterGraph() && old.featureGraphEffect {
			checkFeatureOrder(group, statefulCounterFeature+" graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.lexicalPaths != nil && old.featureGraphEffect {
			checkFeatureOrder(group, lexicalPathFeature+" graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && stockByteGraph != "" && old.featureGraphEffect {
			checkFeatureOrder(group, stockByteGraph+" graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.plainSlicePrints) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, plainSlicePrintGraph+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.closedPrintlnCalls) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, closedPrintlnAliasFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.stringTransformCalls) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, stringTransformFeature+" mixes calls with potentially trapping operands")
	}
		if len(group) > 1 && len(e.c.nativePrintfs) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, nativePrintfFeature+" graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && stringSliceSprintfOrder && old.featureGraphEffect {
			checkFeatureOrder(group, stringSliceSprintfFeature+" graph mixes calls with potentially trapping operands")
		} else if len(group) > 1 && intSliceSprintfOrder && old.featureGraphEffect {
			checkFeatureOrder(group, intSliceSprintfFeature+" graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.errorPrints) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, errorStdoutFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.recordPrints) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, recordStdoutFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.indexedSortSlices) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, indexedSortSliceFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.lexicalTestByteRecords) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, lexicalTestByteRecordFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.testRecordVectorGraph && old.featureGraphEffect {
			checkFeatureOrder(group, testRecordVectorFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.indexedReadonlyPointers) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, indexedReadonlyPointerFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.indexedRecordSliceFields) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, indexedRecordSliceFieldFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.privateIntSnapshotCalls) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, privateIntSnapshotFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.freshBufferFormats) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, freshBufferFormatFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.advancedStdoutGraph() && old.featureGraphEffect {
			e.reject(group[0], advancedStdoutFeature+" mixes calls, mutable reads, or potential traps across evaluated operands")
		}
		if len(group) > 1 && e.c.processInputGraph() && old.featureGraphEffect {
			checkFeatureOrder(group, processInputFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.literalRegexpGraph() && old.featureGraphEffect {
			checkFeatureOrder(group, literalRegexpFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.regexpASCIIRuns != nil && old.featureGraphEffect {
			checkFeatureOrder(group, regexpASCIIRunFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.literalNumericCalls) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, literalNumericFeature+" graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.mapConsumerGraph() && old.featureGraphEffect {
			checkFeatureOrder(group, mapConsumersFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.variadicIntStdout) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, variadicIntStdoutFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.recursiveIntRecurrences) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, recursiveIntFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.recordErrorCalls) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, closedRecordErrorFeature+" mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.wrappedErrorOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "wrapped error graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.sliceClearOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "slice clear graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.scalarGlobalRangeOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "global scalar slice range graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.numericTestDiagOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "numeric test diagnostic graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.groupedZeroGlobalOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "grouped zero globals graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.pointerZeroTailMakes) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, "pointer byte zero extension graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.numericWordRecordOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "numeric uintptr record graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && e.c.sliceCompoundOrder && old.featureGraphEffect {
			checkFeatureOrder(group, "compound slice graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.staticNominalStringReads) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, staticNominalStringMapFeature+" graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.nominalStringerPrints) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, nominalStringerStdoutFeature+" graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.nominalTextErrors) != 0 && old.featureGraphEffect {
			checkFeatureOrder(group, nominalTextErrorFeature+" graph mixes calls with potentially trapping operands")
		}
		if len(group) > 1 && len(e.c.namedTextElementSnapshots) != 0 {
			checkFeatureOrder(group, namedTextElementSnapshotFeature+" graph mixes calls with potentially trapping operands")
		}
	}
	// A fixed array field's address uses the owner expression. The
	// actual nil/bounds checks and storage access are staged after the
	// supplied operands; keep guards for actual nested receiver reads.
	arrayHost := func(x ast.Expr) ast.Expr {
		if s := e.arrayFieldSelector(x); s != nil {
			if id, ok := ast.Unparen(s.X).(*ast.Ident); ok && e.slotVar(id) == nil {
				// Selecting a plain local's stable backing isn't a
				// value read, even when the owner has array fields.
				return nil
			}
			return s.X
		}
		return x
	}
	e.walkMapOrderGroups(root, arrayHost, test)
}

// Keep proof activation and storage validation on the same sibling
// groups. A call and its own argument reads are not separate siblings.
func (e Emitter) walkMapOrderGroups(root ast.Node, arrayHost func(ast.Expr) ast.Expr, test func(ast.Node, []ast.Expr)) {
	lateAppend := map[*ast.CallExpr]bool{}
	// The order scan walks closure bodies before their emitters exist.
	// Remember only bindings the checked closure/Run paths synthesize.
	// Keep this map local to the proof; it cannot authorize another use
	// of the handle or bypass the emitter's forwarding/capture checks.
	orderCtx := e
	copiedHandles := false
	rememberHandle := func(v *types.Var) {
		if !copiedHandles {
			orderCtx.testHandles = make(map[*types.Var]bool, len(e.testHandles)+1)
			for original := range e.testHandles {
				orderCtx.testHandles[original] = true
			}
			copiedHandles = true
		}
		orderCtx.testHandles[v] = true
	}
	if len(e.testHandles) != 0 {
		for _, fn := range e.closures {
			params := e.p.Info.TypeOf(fn).(*types.Signature).Params()
			for i := 0; i < params.Len(); i++ {
				if p := params.At(i); standardTestT(p.Type()) {
					// findClosures checked this local closure; its
					// direct calls must forward a current handle.
					rememberHandle(p)
				}
			}
		}
	}
	ast.Inspect(root, func(n ast.Node) bool {
		if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
			return false
		}
		switch p := n.(type) {
		case *ast.BinaryExpr:
			if p.Op != token.LAND && p.Op != token.LOR {
				test(p, []ast.Expr{p.X, p.Y})
			}
		case *ast.CallExpr:
			if sel, ok := ast.Unparen(p.Fun).(*ast.SelectorExpr); ok && orderCtx.testHandle(sel.X) {
				m := e.p.Info.Selections[sel]
				if m != nil && m.Kind() == types.MethodVal && m.Obj().Pkg() != nil && m.Obj().Pkg().Path() == "testing" {
					if sel.Sel.Name == "Run" && e.test && e.c.usesSubtests && len(p.Args) == 2 && !p.Ellipsis.IsValid() {
						if fn, ok := ast.Unparen(p.Args[1]).(*ast.FuncLit); ok {
							if sig := e.subtestCallbackSignature(fn); sig != nil {
								// The call is visited before the child body.
								rememberHandle(sig.Params().At(0))
							}
						}
					}
					// A verified harness handle is not a Go object in
					// the generated function. Every checker still sees
					// the evaluated arguments, but no receiver load.
					test(p, p.Args)
					break
				}
			}
			if lateAppend[p] {
				test(p, []ast.Expr{p.Fun, p.Args[1]})
			} else {
				test(p, append([]ast.Expr{p.Fun}, p.Args...))
			}
		case *ast.IndexExpr:
			test(p, []ast.Expr{arrayHost(p.X), p.Index})
		case *ast.SliceExpr:
			test(p, []ast.Expr{arrayHost(p.X), p.Low, p.High, p.Max})
		case *ast.CompositeLit:
			test(p, p.Elts)
		case *ast.KeyValueExpr:
			test(p, []ast.Expr{p.Key, p.Value})
		case *ast.ReturnStmt:
			test(p, p.Results)
		case *ast.ValueSpec:
			test(p, p.Values)
		case *ast.AssignStmt:
			if matrix := e.fixedFloatMatrixStoreSite(p); matrix != nil {
				// This is the address of a direct local value field. The
				// coordinate checks and backing read occur only at commit.
				test(p, []ast.Expr{matrix.row, matrix.col, p.Rhs[0]})
				return true
			}
			if p.Tok == token.ASSIGN && len(p.Lhs) == 1 && len(p.Rhs) == 1 {
				if _, ix, local := e.localFixedMatrixFieldElement(p.Lhs[0]); local != nil {
					test(p, []ast.Expr{ix.Index, p.Rhs[0]})
					return true
				}
			}
			if stable := e.mapSliceSelfAppend(p); stable != nil {
				test(p, stable)
				return true
			}
			if appendPlan:=e.orderedSliceAppendPlan(p);appendPlan!=nil{lateAppend[appendPlan.operation]=true}
			if plan := e.c.indexedRecordSliceFields[p]; plan != nil {
				test(p, []ast.Expr{plan.target.X, plan.target.Index, plan.source})
				return true
			}
			if plan:=e.orderedSliceFieldPlan(p);plan!=nil{
				test(p, append([]ast.Expr{plan.base, plan.index},p.Rhs...))
				return true
			}
			var all []ast.Expr
			for _, lhs := range p.Lhs {
				if idx, ok := ast.Unparen(lhs).(*ast.IndexExpr); ok {
					all = append(all, arrayHost(idx.X), idx.Index)
				}
			}
			all = append(all, p.Rhs...)
			test(p, all)
		}
		return true
	})
}
func (e Emitter) checkSearchCaptures(fn *ast.FuncLit) {
	var check func(ast.Expr, bool)
	check = func(x ast.Expr, contentsOK bool) {
		if x == nil {
			return
		}
		x = ast.Unparen(x)
		if e.globalVar(x) != nil {
			e.reject(x, "inline Search cannot write a package binding")
		}
		switch a := x.(type) {
		case *ast.Ident:
			if a.Name == "_" {
				return
			}
			v, ok := e.p.Info.ObjectOf(a).(*types.Var)
			if ok && (v.Pos() < fn.Pos() || v.Pos() >= fn.End()) {
				e.reject(x, "inline Search cannot rebind a captured variable")
			}
		case *ast.SelectorExpr:
			if e.ptrElem(e.p.Info.TypeOf(a.X)) != nil {
				e.reject(a, "inline Search cannot write through a pointer")
			}
			check(a.X, contentsOK)
		case *ast.StarExpr:
			e.reject(x, "inline Search cannot write through a pointer")
		case *ast.IndexExpr:
			if !contentsOK {
				check(a.X, false)
				return
			}
			switch e.p.Info.TypeOf(a.X).Underlying().(type) {
			case *types.Map, *types.Slice:
				return
			}
			check(a.X, contentsOK)
		}
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch a := n.(type) {
		case *ast.Ident:
			if v := e.arraySlotVar(a); v != nil && (v.Pos() < fn.Pos() || v.Pos() >= fn.End()) {
				e.reject(a, "inline Search cannot capture a sliced array slot")
			}
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			for _, x := range a.Lhs {
				check(x, true)
			}
		case *ast.IncDecStmt:
			check(a.X, true)
		case *ast.RangeStmt:
			if a.Tok == token.ASSIGN {
				check(a.Key, true)
				check(a.Value, true)
			}
		case *ast.UnaryExpr:
			if a.Op == token.AND {
				check(a.X, false)
			}
		}
		return true
	})
}

const goMapRuntime = `
use std::cell::RefCell;
use std::collections::BTreeMap;
use std::rc::Rc;
#[derive(Clone, Debug)]
pub struct Map<K,V>(Option<Rc<RefCell<BTreeMap<K,V>>>>);
impl<K,V> Default for Map<K,V> { fn default()->Self { Self(None) } }
impl<K:Ord,V:Clone+Default> Map<K,V> {
 pub fn literal(items:Vec<(K,V)>)->Self { Self(Some(Rc::new(RefCell::new(items.into_iter().collect())))) }
 pub fn is_nil(&self)->bool{self.0.is_none()}
 pub fn len(&self)->i64{self.0.as_ref().map_or(0,|m|m.borrow().len() as i64)}
 pub fn get_ok(&self,k:&K)->(V,bool){if let Some(m)=&self.0{if let Some(v)=m.borrow().get(k){return(v.clone(),true)}} (V::default(),false)}
 pub fn get(&self,k:&K)->V{self.get_ok(k).0}
 pub fn put(&self,k:K,v:V){self.0.as_ref().expect("assignment to entry in nil map").borrow_mut().insert(k,v);}
 pub fn delete(&self,k:&K){if let Some(m)=&self.0{m.borrow_mut().remove(k);}}
 pub fn clear(&self){if let Some(m)=&self.0{m.borrow_mut().clear();}}
}
`

// Match one order permitted by Go: capture the input map and its initial
// keys, not the values. A value lookup on every step observes replacements
// and removals and releases the borrow before execution enters the body.
const goMapRangeRuntime = `
impl<K:Ord+Clone,V:Clone+Default> Map<K,V> {
 pub fn keys_at_range_start(&self)->Vec<K> {
  self.0.as_ref().map_or_else(Vec::new, |m|m.borrow().keys().cloned().collect())
 }
}
`

const goMapRangeProfile = `{
  "key_schedule": "ascending initial keys",
  "values": "read immediately before each visit",
  "deletion": "skip keys absent at their turn",
  "insertion": "new keys omitted; reinsertion of an initial key may be visited",
  "compatibility": "one permitted Go order, not the stock runtime random ordering"
}
`

type readOnlyCallKey struct {
	fn       *types.Func
	indirect bool
}

type readOnlyEffect uint8

const (
	unknownReadEffect readOnlyEffect = iota
	provedLegacyRead
	provedBytePlan
	provedTotalScalar
)

// Read-only calls permit sibling storage reads when the callee cannot
// change their backing. Continue visiting the arguments independently.
func (e Emitter) readOnlyCallEffect(call *ast.CallExpr) readOnlyEffect {
	// Continue traversing operands, but the real native intrinsic cannot
	// change storage or trap when its scalar input has this scoped proof.
	if e.guardedEndianCalls[call] {
		return provedLegacyRead
	}
	if e.totalBitsTrailingZeros8(call) || e.totalBitsRotate(call) {
		return provedLegacyRead
	}
	var obj types.Object
	indirect := false
	switch fn := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		obj = e.p.Info.ObjectOf(fn)
	case *ast.SelectorExpr:
		if sel := e.p.Info.Selections[fn]; sel != nil {
			indirect = sel.Indirect()
		}
		obj = e.p.Info.ObjectOf(fn.Sel)
	}
	f, ok := obj.(*types.Func)
	if !ok || f.Pkg() == nil {
		return unknownReadEffect
	}
	// Scalar switches are certified only through direct receivers. Do
	// not allow a cached direct-call proof to qualify an indirect call.
	key := readOnlyCallKey{f, indirect}
	if result, done := e.c.readOnlyCallMemo[key]; done {
		return result
	}
	p := e.c.pkgs[f.Pkg().Path()]
	if p == nil {
		return unknownReadEffect
	}
	result := e.readOnlyDefinition(p, f, indirect)
	if e.c.readOnlyCallMemo == nil {
		e.c.readOnlyCallMemo = map[readOnlyCallKey]readOnlyEffect{}
	}
	e.c.readOnlyCallMemo[key] = result
	return result
}

func (e Emitter) readOnlyDefinition(p *Package, f *types.Func, indirect bool) readOnlyEffect {
	for _, file := range p.Files {
		for _, raw := range file.Decls {
			decl, ok := raw.(*ast.FuncDecl)
			if !ok || p.Info.Defs[decl.Name] != f || decl.Body == nil || len(decl.Body.List) == 0 {
				continue
			}
			if len(decl.Body.List) == 1 {
				if ret, ok := decl.Body.List[0].(*ast.ReturnStmt); ok {
					pure := true
					ast.Inspect(ret, func(n ast.Node) bool {
						if x, ok := n.(*ast.CallExpr); ok && !p.Info.Types[x.Fun].IsType() {
							id, _ := ast.Unparen(x.Fun).(*ast.Ident)
							b, _ := p.Info.Uses[id].(*types.Builtin)
							if b == nil || b.Name() != "len" && b.Name() != "cap" {
								pure = false
								return false
							}
						}
						return pure
					})
					if pure {
						return provedLegacyRead
					}
				}
			}
			if !indirect && totalScalarBranch(p, decl, f) {
				return provedTotalScalar
			}
			if !indirect && readOnlyScalarSwitch(p, decl, f) {
				return provedLegacyRead
			}
			if e.readOnlyBytePipeline(p, decl, f) {
				return provedBytePlan
			}
			return unknownReadEffect
		}
	}
	return unknownReadEffect
}
