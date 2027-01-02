// go2rust translates an explicitly supported, type-checked Go subset to Rust.
package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

type GoPackage struct {
	DefaultGODEBUG string
	ImportPath, Name, Dir, Export, ForTest string
	Match                                  []string
	Imports, TestImports, XTestImports     []string
	ImportMap                              map[string]string
	Module                                 *struct {
		Main bool
		Dir  string
		Path string
		Version string
		Sum string
		GoModSum string
		Replace *json.RawMessage
		GoVersion string
	}
	DepOnly, Standard, Goroot                                            bool
	GoFiles, TestGoFiles, XTestGoFiles, IgnoredGoFiles, CgoFiles, SFiles []string
	CFiles, CXXFiles, MFiles, HFiles, FFiles, SwigFiles, SwigCXXFiles    []string
	IgnoredOtherFiles, SysoFiles, EmbedFiles, EmbedPatterns              []string
}
type Package struct {
	GoPackage
	Type              *types.Package
	Info              *types.Info
	Files             []*ast.File
	State             int
	typedIRLocalGenericRHS map[*ast.TypeSpec]typedIRLocalGenericRHSSource
	typedIRProcessOriginal *typedIRProcessOriginalSources // exact checker-time process occurrences; custody only
	typedIRStockOriginalCalls *typedIRStockOriginalCalls // exact checker-time common stock occurrences; provenance only
	rebuiltFmt        *rebuiltFmtEdge
	externalOwner     *Package
	externalTables    map[*types.Var]*externalTableInit
	externalStringInits map[*types.Var][]byte
	externalInitDecls map[*ast.FuncDecl]bool
}
type Compiler struct {
	selectedLibrary *Package
	libraryExports  map[string]*token.File
	libraryBindings map[types.Object][]string

	markerSource *markerModuleSource
	markerExample *markerMapExample
	closedEncoderWriterEmission *closedEncoderWriterEmission
	liveLogicalInput *liveLogicalInputRuntime
	externalSource *externalSourcePlan
	stockExternalUnit *stockExternalReadWriterPlan
	stockExternalMath *stockExternalMathPlan
	stockExternalStrings *nativeOriginalStringsBindings
	closedProjectedMethods *closedMethodSites
	usesFixedStableUnique bool
	concreteIntDeepEqual *concreteIntDeepEqual
	stringSliceSprintfCalls map[*ast.CallExpr]bool
	usesStringSliceSprintf bool
	intSliceSprintfCalls map[*ast.CallExpr]bool
	usesIntSliceSprintf bool
	parallelIntSliceRows map[*ast.AssignStmt]bool
	zeroFieldWordMethods map[*types.Func]*zeroFieldWordMethod
	zeroFieldWordGlobals map[*types.Var]*ast.CompositeLit
	officialRundir bool
	officialRundirCase string
	closedBinaryNamed *closedBinaryNamedPlan
	officialRundirInputs map[string][]byte
	closedPackageInit *closedPackageInitPlan
	nativeBigInt      *nativeBigIntProgram
	nativeBigIntShapes *nativeBigIntShapes
	nativeBigIntGoRoot string
	usesNativeBigInt, usesNativeBigIntScratch bool
	eagerScalarPrintlnSites map[*ast.CallExpr]bool
	defaultIntPackageSlots map[*types.Var]bool
	defaultIntPackagePanics map[*ast.CallExpr]string
	orderedScalarCommand *orderedScalarCommand
	privatePackageStrings map[*types.Var]bool
	closedCommandBools map[*types.Var]bool
	entryFile *entryFileSelection
	borrowedByteLeaves *borrowedByteLeaves
	defaultByteSpread map[*ast.CallExpr]bool
	defaultByteSpreadClasses string
	defaultBytePrefixHasRecover bool
	usesCheckedDefaultBytePrefix bool
	rustLayout *rustLayout
	typedIRReadableLocals bool // explicit ordinary typed-IR local naming only
	typedIRReadableModules bool // explicit ordinary typed-IR package/source module naming only
	recursiveZeroLocals map[*types.Var]*recursiveRecordShape
	nativeLogging *nativeLoggingPlan
	nativeSignalContext *nativeSignalContextPlan
	stockSignalContext, stockSignalOS, stockSignalSyscall bool
	localContext                                           *localContextPlan
	nativeCommandContext *nativeCommandContextPlan
	stockClassicLog, stockJSONLog bool
	stockBigInt, usesStockBigInt bool
	stockSHA256, usesNativeSHA256 bool
	nativeSHA256 *nativeSHA256Plan
	stockBigIntExample *stockBigIntExample
	stockBigIntRoot *types.Func
	nativeRegularRead *nativeRegularReadPlan
	nativeTestTemp *nativeTestTempPlan
	stockRegularReadIO bool
	stockDirectoryFS bool
	utcClock bool
	nativeEpoch *nativeEpochPlan
	wallCalendarFixtures wallFixturePlan
	wallCalendarUTCProfile bool
	wallStockFlow *wallStockFlowPlan
	closedEmbeddedBuilders []*closedEmbeddedBuilder
	usesPlainByteRuneQuote bool
	usesWallCalendarFixtures, usesScopedLocalControl bool
	closedUTCCalendar *utcCalendarPlan
	localSwitchClock *localSwitchClockPlan
	nativeRandom *nativeRandomPlan
	testRecordVectorGraph bool
	sharedValueUnitGoList map[string]GoPackage
	closedSharedValueUnit *closedSharedValueUnitKernel
	lexicalTestByteRecords map[*types.Named]*types.Struct
	keyedTestRecordVectors map[*ast.CompositeLit]*testRecordVectorLiteral
	indexedReadonlyPointers map[*ast.CallExpr]indexedReadonlyPointerSite
	indexedRecordSliceFields map[*ast.AssignStmt]*indexedRecordSliceField
	privateIntSnapshotDecls map[ast.Stmt]bool
	privateIntSnapshotCalls map[*ast.ExprStmt]privateIntSnapshot
	stockFreshFormatBytes bool
	freshBufferFormats map[*ast.ExprStmt]freshBufferFormat
	localBuilderFormats map[*ast.ExprStmt]localBuilderFormat
	stockPathReturnReuse bool
	usesPathDotReturnReuse bool
	usesModernTimerDemo bool
	nativeTicker bool
	usesModernTimeoutDemo bool
	stockScannerBufio bool
	nativeStdinLines *nativeStdinLinesPlan
	stockTextTemplate bool
	stockURL, stockURLNet bool
	nativeURL *nativeURLPlan
	stockNativeXML bool
	nativeXML *closedXMLPlan
	nativeEnv *closedEnvPlan
	localEnvDormant *localEnvDormantOrigins
	nativeTCPLine *tcpLinePlan
	http1Profile, http1Package string
	stockHTTP1 bool
	http1Static *http1StaticPlan
	nativeExecReplace *execReplacePlan
	nativeSpawn *spawnPlan
	stockExecPath bool
	nativeMutex *closedMutexPlan
	nativeTextTemplates *nativeTemplatePlan
	terminalExit *terminalExitPlan
	terminalStringPanic *terminalStringPanicPlan
	usesSleepingSelect bool
	stockNativeFlag bool
	nativeFlag *nativeFlagPlan
	stockEmbed bool
	staticEmbed *staticEmbedPlan
	timedWorker *timedWorkerPlan
	fixedCPUPool *fixedCPUPoolEmission
	usesWorkerPoolQueue bool
	nativeStatefulTypes map[*ast.TypeSpec]bool
	stockWorkerTime, stockWorkerSync bool
	stockDurationImports map[*ast.ImportSpec]bool
	usesStockDurationText bool
	boundedAtomicGroupCode map[*ast.FuncDecl]string
	boundedAtomicImports map[*ast.ImportSpec]bool
	stockSync, stockAtomic bool
	plainStringRecover *plainStringRecoverPlan
	usesStringSplitSeq bool
	stringSplitSeqSites map[*ast.RangeStmt]*ast.CallExpr
	boundedChannelCode map[*ast.FuncDecl]string
	boundedSignalFieldPlan *boundedSignalField
	intPipeline *boundedIntPipeline
	usesScalarPointerStdout bool
	scalarPointerPrintSites map[*ast.CallExpr]bool
	recursiveIntRecurrences map[*ast.FuncLit]*recursiveIntRecurrence
	stockIterSeq   bool
	scopedIntYield *scopedIntYieldPlan
	linkedIntList *linkedIntListPlan
	pointerValueMethodOrderGraph bool
	counterFactories *counterPlans
	stockBase64 bool
	base64Calls map[*ast.CallExpr]base64Site
	base64StdPadding bool
	base64Error *taggedErrorPlan
	scopedRecordSlots *scopedRecordSlots
	copyBufferCalls map[*ast.CallExpr]*copyBufferPlan
	copyBufferDecls map[*ast.AssignStmt]*copyBufferProjection
	usesCopyBuffer, usesPlainCopy, usesShortWrite bool
	hasExplicitCopyBuffer bool

	sliceDirectRanges map[*ast.RangeStmt]*sliceDirectRange
	sliceBackwardRange, sliceForwardRange bool

	inlineTestBoolCalls map[*ast.CallExpr]ast.Expr
	mutableRecordOrder   bool
	mutableRecordNodes   map[*ast.TypeSpec]*mutableRecordPlan
	mutableRecordNames   map[*types.Named]*mutableRecordPlan
	mutableRecordMethods map[*ast.FuncDecl]*mutableRecordPlan
	mutableRecordCtors   map[*types.Func]*mutableRecordPlan
	branchGenericOrder bool
	openScalarAPI map[*types.Func]*openScalarGeneric
	openLiveSliceOrder bool
	externalStringInitRows []GoPackage
	dormantSamePackageRepeats map[*types.Var][]byte
	pushSequences *pushSeqPlan
	pushSeqListedPackages map[string][]GoPackage
	openScalarUnstable map[*types.Var]bool
	recursiveRecords map[*types.Named]*recursiveRecordShape
	recursiveIntExample *recursiveIntExample
	recursiveScalarAny bool
	sealedNominal *sealedNominalPlan
	ordinaryAnyPackages map[*types.Package]bool
	ordinaryAnyCollectionPackages map[*types.Package]bool
	ordinaryRetainedOptions map[*types.Package]*ordinaryRetainedOptionGraph
	ordinaryRetainedEnvOptions map[*types.Package]*ordinaryRetainedEnvOption
	ordinaryBinaryAnyPlans map[*types.Package]*ordinaryBinaryAnyPlan
	ordinaryAnyBigIntPayloads map[*types.Package]types.Type
	ordinaryAnyBinary32Payloads map[*types.Package]bool
	ordinaryJSONInt64Calls map[*ast.CallExpr]bool
	ordinaryJSONFloat64Calls map[*ast.CallExpr]bool
	usesOrdinaryAnyNilComparison bool
	ordinaryIteratorErrors map[*types.Package]*ordinaryIteratorErrorPlan
	usesOrdinaryIteratorErrors bool
	ordinaryOwnedPull *ordinaryOwnedPullProtocol
	ordinaryWordRecords map[*types.Package]*ordinaryWordRecordPlan
	ordinaryWordRecordWidths uint8
	ordinaryAnyScratch map[*types.Package]*ordinaryAnyScratchPlan
	ordinaryVMCalls map[*types.Package]*ordinaryVMCallEmission
	usesOrdinaryVMCalls bool
	recursiveAnyCallbacks map[*types.Func]*types.Var
	recursiveAnyCallbackParams map[*types.Var]bool
	usesBorrowedParseHex bool

	localPrivateRecordTypes map[*types.Named]bool
	lexicalOwnedRecords map[*ast.FuncDecl]*lexicalOwnedRecordPlan
	localTestBufferReads  map[*ast.CallExpr]bool
	localTestBufferEquals map[*ast.CallExpr]bool

	namedMapOrder      bool
	sliceMapValueOrder bool

	closedLiteralCallables *closedLiteralCallables
	firstOrderFunctionValues bool
	callbackLiteralRangeOrder bool
	privateReadOnlyTestBytes map[*ast.CallExpr]bool
	privateTestBytesEqual    map[*ast.CallExpr]bool
	emptyMapValueOrder      bool
	omittedBenchmarkImports map[*ast.ImportSpec]bool

	testAggregateSliceOrder                   bool
	usesFlatRecordSliceDeepEqual              bool
	usesByteSliceDeepEqual                    bool
	usesConcreteIntDeepEqual                 bool
	usesIntSliceTestEqual                     bool
	localIntMatrixTestEqual                   map[*ast.CallExpr]bool
	usesLocalIntMatrixTestEqual               bool
	usesIntSliceTestDisplay                   bool
	projectedPointerTables                    map[*types.Var]*projectedPointerTable
	projectedPointerBindings                  map[*types.Var]bool
	floatScalarStepOrder, usesFloatScalarStep bool

	byteIndexedGenericOrder  bool
	numericUintptrOrder      bool
	pointerZeroTailMakes     map[*ast.CallExpr]bool
	usesPointerZeroTail      bool
	usesBoundedByteArrayAppend bool
	usesStringAppend bool
	stackAppendSites         map[*ast.CallExpr]bool
	usesTerminalByteAppend  bool
	usesTerminalWordAppend  bool
	usesLegacyStackAppend    bool
	usesNumericWordRecord    bool
	usesSliceHeaderCast      bool
	namedSliceCastOrder      bool
	namedTextElementSnapshots map[*ast.CallExpr]types.BasicKind
	usesGroupedZeroGlobals   bool
	numericWordRecordOrder   bool
	groupedZeroGlobalOrder   bool
	integerExtremumOrder     bool
	floatExtremumOrder       bool
	bitsRotateOrder          bool
	hasNativeRotate32Graph   bool
	proveClosedByteWindows   bool
	fixedFieldBitwiseOrder   bool
	anonScalarTestOrder      bool
	anonScalarTestTableLen   map[*types.Var]bool
	staticUnsignedTestTables map[*types.Var]bool
	closedEndianEntryBounds  map[*ast.BlockStmt]endianPrefixesExperimental
	bitsRotate64Order        bool
	bitsTrailingZeros8Order  bool
	nativeBitCountOrder      bool
	floatPredicateOrder      bool
	nativeStockIEEE          *preparedNativeStockIEEE
	nativeStockExpExample    *nativeStockExpExamplePlan
	canonicalNaNOrder        bool
	standardPCG              bool
	pcgLocals                map[*types.Var]*pcgLocal
	usedPCG                  bool
	standardLegacyRand       bool
	stockTestShuffle         *stockTestShufflePlan
	legacyRandLocals         map[*types.Var]*legacyRandLocal
	usedLegacyRand           bool
	usedLegacyRandIntn       bool
	legacyRandReadOrder     bool
	legacyRandUint64Order   bool
	usedLegacyRandUint64    bool
	legacyRandInt31Order    bool
	usedLegacyRandInt31       bool
	usedLegacyRandSource      bool
	legacyRandSourceFunctions map[*types.Func]*legacyRandSourceFormal
	legacyRandSourceDecls     map[*ast.AssignStmt]*legacyRandSourceFormal
	legacyRandSourceCalls     map[*ast.CallExpr]legacyRandSourceCall
	legacyRandBorrowFunctions map[*types.Func]*legacyRandBorrowFormal
	legacyRandBorrowFormals   map[*types.Var]*legacyRandBorrowFormal
	legacyRandBorrowCalls     map[*ast.CallExpr]legacyRandBorrowCall
	usedLegacyRandBorrow      bool
	sharpDiagnosticOrder     bool
	literalTestByteOrder     bool
	standardMathPredicates   bool
	nativeStockTrig          *preparedNativeStockTrig
	wrappedErrorOrder        bool
	usesWrappedFloat32, usesWrappedFloat64 bool
	recordErrorCalls map[*ast.CallExpr]*types.Named
	recordErrorVariants map[*types.Named]string
	sliceClearOrder          bool
	usesSliceClear           bool
	scalarGlobalRangeOrder   bool
	numericTestDiagOrder     bool
	sliceCompoundOrder       bool
	usesSliceCompound        bool
	standardFmtErrors        bool
	standardLiteralStrconv  bool
	stockAdvancedStderr     bool
	advancedStdout          map[*ast.CallExpr]advancedStdoutPlan
	advancedStderrIDs       map[*ast.Ident]bool
	usesAdvancedStdout      bool
	usesAdvancedWidth       bool
	usesAdvancedAddress     bool
	stockLiteralRegexp      bool
	stockProcessOS bool
	processInput *processInputPlan
	stockOSExpand *stockOSExpandPlan
	usesStockOSExpand bool
	borrowedProcessIO *borrowedProcessIOPlan
	literalRegexp *literalRegexpPlan
	regexpASCIIRuns *regexpASCIIRunPlan
	regexpQuoteMeta *regexpQuoteMetaPlan
	standardLiteralMath     bool
	literalNumericCalls     map[*ast.CallExpr]literalNumericPlan
	dynamicDecimalAtoiCalls  map[*ast.CallExpr]bool
	usesDynamicDecimalAtoi   bool
	nativeObservedAtoi *preparedNativeObservedAtoi
	usesNativeObservedAtoi bool
	standardErrorQueries     bool
	usesLegacyParseError     bool
	usesParseUintDecimal64    bool
	decimalUint64Order        bool
	constStringArrayRowsOrder bool
	wrappedErrorSites        [wrapUnwrap + 1]token.Pos
	byteCompareOrder         bool
	benchmarkFixtureSelection      bool
	testByteTableAppends            map[*ast.CallExpr]*types.Var
	typedNilByteAppendOrder          bool
	defaultFreshByteSpreadOrder     bool
	sharpStringSliceOrder           bool
	bytesLexCompareOrder     bool
	byteSliceSortOrder       bool
	byteSliceSortCallees     map[*types.Func]bool
	wholeStaticByteAppends map[*ast.SliceExpr]bool
	freshLiteralTestAppends map[*ast.CallExpr]bool
	plainAliasOrder          bool
	countedIntSliceReads     map[*ast.IndexExpr]bool
	localRuneSlices          map[*ast.CallExpr]ast.Expr
	localRuneIndexReads      map[*ast.IndexExpr]bool
	usesOwnedRuneVectors    bool
	localUnsignedUpdates     map[*ast.AssignStmt]localUnsignedArrayUpdate
	localUnsignedOwners      map[*types.Var]bool
	slicedUnsignedUpdates    map[*ast.AssignStmt]localUnsignedArrayUpdate
	usesSlicedUnsignedUpdate bool

	staticStringMapLookup      bool
	usesStaticRecordCollection bool
	staticStringMapLookupOrder bool
	staticStringInt64Maps      map[*types.Var]bool
	closedSuffixScanSlots      map[*types.Var]bool
	staticNominalStringReads    map[*ast.IndexExpr]staticNominalStringMapRead
	staticNominalStringTables   map[*types.Var]bool
	closedLiteralStringTables  map[*Package]*closedLiteralStringTables
	closedLiteralTableOrder    *closedLiteralTableOrder
	closedTestTBOrder          bool

	standardOrderedSlices  bool
	orderedSliceReadOrder  bool
	orderedSliceCompareOrder bool
	orderedSliceContainsOrder bool
	orderedSliceCallees    map[*types.Func]bool
	usesSortedSliceCheck   bool
	usesSortedSliceComparator bool
	usesRecordBinarySearch bool
	usesRecordSliceExtrema bool
	usesOrderedSliceSearch bool
	usesOrderedSliceCompare bool
	usesOrderedSliceContains bool

	closedGenericMapKeys      map[*types.Func]*closedGenericMapKeysDecl
	closedGenericMapKeysOrder bool
	usesClosedGenericMapKeys  bool

	orderedIntSliceIndexCalls map[*ast.CallExpr]*types.Slice
	usesOrderedIntSliceIndex  bool

	orderedIntSliceExtremeCalls map[*ast.CallExpr]*orderedIntSliceExtremePlan
	usesOrderedIntSliceExtreme  bool

	usesRuneScalarText, usesRuneSliceText bool
	usesReturnedRuneBytes                 bool
	heapNoInline                          bool
	heapProfileName                       string
	returnedRuneBytes                     map[*ast.CallExpr]ast.Expr
	returnedFormatBytes                   bool
	usesStaticIntTables                   bool
	usesLoopLabels                        bool
	usesRuneTestValues                    bool
	usesRuneTestDiagnostics               bool
	usesUnsignedHexTestDiagnostics        bool
	hexDecodeString *hexDecodeStringPlan
	hexDecodeListedPackages []GoPackage
	jsonV2Buffer *jsonV2BufferPlan
	jsonV2BufferPackages []GoPackage
	usesSharpUnicode                      bool
	fixedIntArrayOrder                    bool
	usesFixedIntArrayPrint                bool
	closedSliceIndexOrder                 bool
	opaqueStandardUnicode                 *GoPackage
	runeUnicodeOrder                      bool
	runeUnicodeOps                        unicodeRuneOperation

	searchPrimitives       searchPrimitives
	asciiIndexRuneGraph    bool
	emittedByteWindowIndex bool
	stringPartitionOrder   bool
	usesTypedPanic         bool
	stockArithmetic        *stockArithmeticPlan
	typedPanicProduction   bool
	typedPanicTests        bool

	usesBuiltinPrintln    bool
	usesStaticDefers      bool
	staticDeferProduction bool
	staticDeferFrames     map[*ast.FuncDecl]staticDeferFrame
	builtinPrintlnOrder   bool
	lexicalIntegerOrder bool
	lexicalIntegerPlans map[*ast.FuncDecl]map[*types.Named]bool
	localEmptyRecordArrayOrder bool
	immediateScalarVoidOrder bool
	immediateScalarStringPanics map[*ast.CallExpr]string

	usesIntSliceHeaderPointer   bool
	usesScalarPointers          bool
	usesScalarPointerIdentity   bool
	usesScalarPointerDiagnostic bool
	sliceEndpointOrder         bool
	scalarCallableFactoryOrder bool
	mappedCallbackOrder        bool
	typedSliceReductionOrder   bool
	scalarPointerHelperOrder    bool
	scalarPointerTestRows       map[*types.Struct]bool
	scalarPointerTestRowFields  map[*ast.SelectorExpr]*types.Var
	usesGenericScalarAddress    bool
	scalarPointerOrder          bool

	usesStringBuilderGrow    bool
	usesStringBuilderByte    bool
	usesStringBuilderText    bool
	localStringBuilders      map[*types.Var]bool
	builderFanoutDecls       map[*ast.AssignStmt]*builderFanoutPlan
	builderFanoutCopies      map[*ast.CallExpr]*builderFanoutPlan
	exampleMultiReaderDecls  map[*ast.AssignStmt]*exampleMultiReaderPlan
	exampleMultiReaderCopies map[*ast.CallExpr]bool
	usesExampleMultiReader  bool
	usesBuilderFanout       bool
	stringBuilderOrder       bool
	usesRangeSafeScalarCalls bool

	stdlibCallAudit        *stdlibCallSiteAudit
	hasStandardAuditBits   bool
	hasStandardAuditUTF8   bool
	hasStandardAuditBinary bool
	hasStandardBytealg     bool
	bytealgOrder           bool
	stockStringByte        bool
	stringSingletonOrder  bool
	bytealgOps             bytealgOperation
	usesStringliteMaxLen   bool
	stockStringliteBytes   []byte

	root                 string
	workspaceOff         bool
	genericDecls         map[*ast.FuncDecl]*genericDecl
	genericCalls         map[*ast.CallExpr]*genericSpec
	recordByNode         map[*ast.TypeSpec]*recordTemplate
	recordByOrigin       map[*types.Named]*recordTemplate
	plainValueRecords    map[*types.Named]bool
	fixedRecordTables    map[*types.Var]bool
	staticStringers      map[staticStringerKey]staticStringerProof
	rangeOnly            map[*types.Func]map[int]bool
	testHelpers          map[*types.Func]*testHelper
	testRoots            map[*types.Func]bool
	unitExamplesSelection bool
	liveUnitStringFixtures *liveUnitStringFixtures
	testOnlyCommand      *Package
	genericContext       *types.Context
	fs                   *token.FileSet
	pkgs                 map[string]*Package
	ext                  types.Importer
	files                map[string][]byte
	manifest             []Entry
	taggedErrors         map[*types.Named]*taggedErrorPlan
	taggedErrorPlans     []*taggedErrorPlan
	taggedByteErrorOrder bool
	indexedByteReads     map[*ast.CallExpr]bool
	usesReadAll          bool
	usesStringLimitReader bool
	usesDirectBufferedReadAll bool
	usesStringRepeat     bool
	usesUnicodeLower     bool
	usesStringCut        bool
	usesStringPrefix     bool
	usesConstStringSplit bool
	usesPrivateStringSplit bool
	usesByteBuffer       bool
	usesByteBufferViews  bool
	usesByteBufferLen    bool
	bufferMutation       bufferMutation
	privateByteBufferFields map[*types.Var]*privateByteBufferFieldPlan
	privateByteBufferWrites map[*ast.CallExpr]*types.Func
	privateByteBufferOrderReads map[*ast.CallExpr]bool
	localByteBuffers     map[*types.Var]bool
	initialByteBufferGrowCalls map[*ast.CallExpr]initialByteBufferGrow
	initialByteBufferGrowQuotes map[*ast.CallExpr]bool
	usesInitialByteBufferGrow bool
	newBufferHandleOrder bool
	ownedBufferSeeds     map[*ast.AssignStmt]ownedBufferSeed
	ownedBufferConsumes  map[*ast.CallExpr]*types.Var
	usesOwnedBufferSeed  bool
	usesOwnedBuffers     bool
	usesFixtureRead      bool
	usesStringBuilder    bool
	usesStringIndexRange bool
	usesStringReader     bool
	usesStringReaderSeek bool
	stringReaderSeekCallees map[*types.Func]bool
	usesWriterIO         bool
	mutableIOField       token.Pos
	localIOBoxes         map[*types.Named]token.Pos
	usesReaderIO         bool
	usesReadAtLeast      bool
	readAtLeastCallees   map[*types.Func]bool
	usesNativeBufio      bool
	usesBufferedReadRune bool
	usesBufferedReadString bool
	usesBufferedAvailableBuffer bool
	usesBufferedScanner  bool
	scannerExampleStderr map[*ast.CallExpr]bool
	usesScannerFinalDelimiter bool
	usesScannerDelimiterStop bool
	nativeBufioGraph     bool
	bufioReadFrom        *bufioReadFromPlan
	byteReaderCapability bool
	unsignedPointerCompoundOrder bool
	readerAtRecords      map[*types.Named]bool
	usesSubtests         bool
	traceSubtestCompletions bool
	observeExamplePretrim bool
	usesTestPackets      bool
	usesSlice            bool
	usesSlicesSort       bool
	usesInlineScalarSortFunc bool
	usesByteSliceSortFunc    bool
	usesNamedSortFunc    bool
	namedSortFuncOrder   bool
	sortClosureRefs      map[*ast.Ident]*ast.CallExpr
	sortRecordCalls      map[*ast.CallExpr]*types.Named
	sortLocalRecords     map[*types.Named]bool
	usesLocalSortExtension bool
	stringsCompareOrder bool
	usesOrderedSort      bool
	usesSliceReverse     bool
	stockReverseSites    map[*ast.ExprStmt]types.Type
	stockStringPrints    map[*ast.ExprStmt]bool
	usesStockSortInts bool
	usesSlicesEqual      bool
	usesSlicesPredicate  bool
	slicesDeleteFuncCalls map[*ast.CallExpr]*types.Slice
	usesSlicesDeleteFunc bool
	usesSlicesGrow       bool
	usesSlicesRepeat     bool
	slicesRepeatSites    map[*Package]map[*ast.CallExpr]bool
	usesStringCopy       bool
	usesUnsignedNegation bool
	usesExampleIntSlice  bool
	usesExampleByteSlice bool
	usesExampleSignedWidthSlice bool
	exampleStreamCloses map[*types.Func]*exampleStreamClosePlan
	exampleBufferedStdout *exampleBufferedStdoutPlan
	exampleStdoutUses map[*ast.Ident]bool
	exampleWriteStrings map[*ast.CallExpr]bool
	exampleCopyStringReaders map[*ast.CallExpr]bool
	exampleLimitedReaderCopies map[*ast.CallExpr]bool
	exampleTeeReaders map[*ast.CallExpr]bool
	usesExampleTeeReader bool
	exampleSectionReaderCopies map[*ast.CallExpr]bool
	exampleSectionReaderSeeks map[*ast.CallExpr]int64
	usesExampleSectionReaderCopy bool
	usesExamplePipe bool
	usesExampleSectionReaderSeek bool
	usesArrayFields      bool
	fixedFloatRowFuncs   map[*types.Func]*fixedFloatRowFormal
	fixedFloatRowParams  map[*types.Var]*fixedFloatRowFormal
	fixedFloatRowSites   map[*ast.CallExpr]fixedFloatRowSite
	usesFixedFloatRows   bool
	usesByteSliceRecords bool
	usesFormatInt10      bool
	usesDecimalAppendInt bool
	nativeAppendFloatCalls map[*ast.CallExpr]*nativeAppendFloatSite
	nativeAppendFloatDormantLog *ast.ImportSpec
	nativeAppendIntegerExample *nativeAppendIntegerExample
	stockByteReplacerExample *stockByteReplacerExample
	usesNativeAppendFloat, usesNativeAppendFloat32 bool
	usesItoa, itoaOrder  bool
	usesStd              bool
	usesByteIndexByte    bool
	usesReceiverIndexByte bool
	usesStable           bool
	usesSortInterface    bool
	sortInterfaceOrder   bool
	indexedSortSlices map[*ast.CallExpr]*indexedSortSliceSite
	usesIndexedSortSlices bool
	usesFloat32          bool
	binary32Order        bool
	usesFloat, usesFloor bool
	usesFloatExtrema     bool
	floatProduction      bool
	nativeStockRound     *preparedNativeStockRounding
	nativeStockModFMA     *preparedNativeStockModFMA
	nativeRetainedStockUnaryMath *preparedNativeRetainedStockUnaryMath

	liveRecordTables       map[*types.Var]bool
	closedRecordFieldTables map[*types.Var]bool
	closedRecordFieldReads  map[*ast.SelectorExpr]closedRecordFieldRead
	usesRecordTableAddress bool

	stockFloatCastSites             map[*ast.CallExpr]stockFloatCast
	usedStockFloatCasts             stockFloatCast
	testOnly                        map[string]bool
	anonRecords                     map[string]string
	finiteValueTestRows             map[*types.Struct]bool
	anonProduction                  map[string]bool
	usesJSON                        bool
	usesJSONV1Records               bool
	jsonV1NumberedSites              map[*ast.CallExpr]jsonV1NumberedSite
	jsonV1StdinImports               map[*ast.ImportSpec]bool
	jsonV1PullNodes                  map[*ast.FuncLit]*jsonV1OwnedPull
	jsonV1PullVars                   map[*types.Var]bool
	jsonV1PullFields                 map[*types.Var]bool
	usesLiveBufferTee                bool
	jsonV1RecordExamples            map[*types.Func]*jsonV1RecordExample
	usesSearch, usesJoin            bool
	usesStockSearchInts             bool
	standardSortFind                bool
	sortFindCalls                   map[*ast.CallExpr]*ast.FuncLit
	usesSortFind                    bool
	usesContains                    bool
	stringScans                     stringScans
	usesBorrowedRuneCount           bool
	stringCursors                   stringCursorKind
	stringCursorOrder               bool
	rawTextPrimitiveOrder           bool
	boundedRunePrefixOrder          bool
	utf8RuneOps                     utf8RuneOperation
	utf8RuneCodecOrder              bool
	paddedDecimalOrder              bool
	decimalMismatchOrder            bool
	paddedHexErrorOrder             bool
	fnv64Order                      bool
	usesPaddedDecimal               bool
	usesPaddedHex                   bool
	usesMap                         bool
	usesBinary64Map bool
	usesMapRange, usesSortedMapKeys bool
	usesSliceLenMapHint, otherReservedMapKey bool
	sortedMapOrder                  bool
	usesMapClone, mapsCloneOrder    bool
	usesMapEqual, usesMapDisplay    bool
	mapsEqualCalls, mapPrints       map[*ast.CallExpr]*plainSlicePrintScope
	exampleMapsEqualCalls           map[*ast.CallExpr]*plainSlicePrintScope
	mapsDeleteFuncCalls            map[*ast.CallExpr]*mapDeleteFuncPlan
	mapsDeleteExamplePrints        map[*ast.CallExpr]bool
	usesMapsDeleteFunc             bool
	mapsInsertAllCalls            map[*ast.CallExpr]*mapInsertAllPlan
	mapsInsertAllExamplePrints    map[*ast.CallExpr]bool
	exampleIntCollectBindings     map[*ast.AssignStmt]*exampleIntCollectPlan
	exampleIntCollectCalls        map[*ast.CallExpr]*ast.Ident
	exampleIntAppendSeqBindings   map[*ast.AssignStmt]*exampleIntAppendSeqPlan
	exampleIntAppendSeqCalls      map[*ast.CallExpr]*ast.Ident
	usesExampleIntAppendSeq       bool
	usesMapsInsertAll             bool
	readOnlyCallMemo                map[readOnlyCallKey]readOnlyEffect
	usesPtr                         bool
	usesArrayPtr                    bool
	usesArrayRecvSlot               bool
	usesBytesCompare                bool
	usesBytesLexCompare             bool
	standardChecksumIEEE            bool
	usesChecksumIEEE                bool
	usesAdler32Checksum             bool
	scopedChecksum                  scopedHash
	usesBytesRepeat                 bool
	byteEdits                       byteEdits
	nativeByteTrimOrder            bool
	nativeByteTrimCutsets    map[*types.Var]bool
	namedStockTestMode bool
	stockTestingImportsSlices bool
	byteCountOrder                  bool
	usesByteCountOne                bool
	usesByteFill                    bool
	byteSliceHeaders                bool
	usesValueRecordPaths            bool
	storedStringBytes               map[*ast.CallExpr]bool
	byteWindowFieldHeapArgs         map[*ast.CallExpr]string
	usesPlainTestControl            bool
	usesEndian                      bool
	heapClasses                     string
	heapGoRoot                      string
	testFixtureDir                  string
	testFixtures                    []testFixture
	usedPathBase                    bool
	usedFixtureGlob                 bool
	standardLexicalFilepath         bool
	lexicalPaths                    *lexicalPathPlan

	privateByteAppends map[*ast.CallExpr]bool
	privateStringAppends map[*ast.CallExpr]bool

	usesByteReader, usesSeededByteBuffer    bool
	usesBinaryReadUvarint, usesBinaryVarint bool
	usesSignedBinaryVarint bool
	usesBitsLen64                           bool
	usesRotate64                            bool
	usesRotate32                            bool
	usesGuardedEndianOrder                  bool
	usesFixedFieldBitwise                   bool
	usesUnusedZeroTestBytes                 bool
	usesAnonScalarTestTable                 bool
	usesBitsTrailingZeros8                  bool
	usesNativeBitCounts                     nativeBitCount
	usesBytesReaderSeek                     bool
	usesBytesReaderLen                      bool
	bufferWritePos                          token.Pos

	scalarIfaces         map[*types.Named]*scalarInterfacePlan
	closedValueIfaceOrder bool
	closedValueRecordProof map[*types.Named]bool
	usesScalarIfaces     bool
	usesFloatFieldUpdate bool
	floatFieldOrder      bool

	addressedArrayMethods map[*types.Func]bool
	testByteCapFacts      map[*ast.CallExpr]testByteCapMode
	parsedByteCapInputs   map[string][]byte
	parsedOriginalInputs  map[string][]byte
	// In ordinary known-donor root selection, only canonical producer
	// seeds require strict capture. Other files retain ordinary read
	// semantics while recording the exact bytes used by the parser.
	parsedOrdinaryOriginalInputs map[string][]byte
	// With no canonical donor seeds, capture only the listed potential
	// producer paths using ordinary read semantics; no sibling changes mode.
	parsedOrdinaryOriginalCandidates map[string]bool
	usesTestByteCapTmp, usesTestByteCapHeap bool

	benchmarkN             int64
	benchmarkHandles       map[*types.Func]*types.Var
	benchmarkLoops         map[*ast.CallExpr]*types.Var
	usesExternalBenchmarks bool
	testExamples           map[*types.Func]testExample
	exampleOncePlans       map[*types.Func]*exampleOncePlan
	examplePipes           map[*types.Func]*examplePipePlan
	exampleOnceFiles       map[*ast.File]bool
	stdoutExampleSelection bool
	omittedUnitHarness     map[string]bool
	omittedUnitHarnessBindings map[*types.PkgName]bool
	dormantExampleBase64Imports map[*ast.ImportSpec]bool
	exampleFatalCalls      map[*ast.CallExpr]bool
	exampleFmtImportsOS    bool
	testRuneTables         map[*types.Var]bool
	runeCtorTables         map[*types.Var]bool
	runeCtorCallbackSigs   map[*types.Signature]bool
	runeCtorDiagnostics    map[ast.Expr]bool
	usesRuneCtorQuote      bool
	usesScalarRuneQuote    bool
	testFixtureReadOrder   bool
	testErrorRows          map[*types.Struct]bool
	localIntMatrixTestRows     map[*types.Struct]bool
	localIntMatrixRowSinks     map[*ast.CallExpr]localIntMatrixRowSink
	localIntMatrixInputRecords map[*types.Named]*types.Struct
	mixedLocalByteOrder    bool
	mixedTestByteAppends   map[*ast.CallExpr]bool
	immutableTestByteViews map[*ast.SliceExpr]bool
	readonlyPackageBytes   map[*types.Var]bool
	floatTestRows          bool

	exactFloatMath       map[string]bool
	floatFixedFormat     bool
	advancedFloatFormats uint8
	usesFixedFloatString bool
	usesShortFloatDiag   bool

	usesShortestFixedFloatString bool

	usesSprintfFloat64DecimalMismatch bool

	allowHostTrig        bool

	defaultFloatPrintSites  map[*ast.CallExpr]bool
	usesGoShortestFloat     bool
	usesDefaultFloatPrint32  bool
	usesDefaultFloatPrint64  bool
	plainSlicePrints         map[*ast.CallExpr]*plainSlicePrintScope
	usesPlainSlicePrint      bool
	usesPlainRaggedIntPrint  bool
	closedPrintlnDecls      map[*ast.ValueSpec]bool
	closedPrintlnCalls      map[*ast.CallExpr]*plainSlicePrintScope
	stringTransformCalls    map[*ast.CallExpr]stringTransform
	stringTransforms        stringTransform

	variadicIntStdout     map[*ast.CallExpr]*plainSlicePrintScope
	usesVariadicIntStdout bool
	nativePrintfs         map[*ast.CallExpr]*plainSlicePrintScope
	errorPrints           map[*ast.CallExpr]*plainSlicePrintScope
	recordPrints          map[*ast.CallExpr]*plainSlicePrintScope
	nominalStringerPrints map[*ast.CallExpr]*nominalStringerPrintSite
	nominalTextErrors map[*ast.CallExpr]*types.Func
	terminalTextPanicSites map[*ast.CallExpr]*ast.CallExpr
	terminalIntegerPanicSites map[*ast.CallExpr]string
	unprovedTextPanicSites map[*ast.CallExpr]bool
	usesTerminalTextPanic bool
	usesStartupFmtNominalPanic bool

	usesOverlapByteCopy       bool
	usesIndexedStringAppend   bool
	fixedByteArrayStores      map[*ast.AssignStmt]*fixedByteStore
	usesFixedByteArrayStore   bool
	orderedSliceFieldStoreGraph bool
	usesOrderedSliceFieldStore bool
	usesPrivateConstBytes     bool
	projectedTestBytes        map[*types.Var]*projectedTestBytes
	testFixtureReadArgs       map[*ast.CallExpr]map[int]bool
	usesByteStringDiagnostics bool
	usesStaticArraySizing     bool
	usesBytePipelineSiblings  bool
	byteContentsArguments     map[*ast.CallExpr]bool
}
type Entry struct {
	Go      string `json:"go"`
	Rust    string `json:"rust"`
	Package string `json:"package"`
	Role    string `json:"role"`
	SHA256  string `json:"sha256"`
}
type Reject struct {
	Code   string `json:"code"`
	Path   string `json:"path"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Detail string `json:"detail"`
}

// Run executes the CLI and returns its process exit status.
func Run() (exit int) {
	defer func() {
		if r := recover(); r != nil {
			switch e := r.(type) {
			case Reject:
				json.NewEncoder(os.Stderr).Encode(e)
				exit = 2
			default:
				fmt.Fprintln(os.Stderr, "internal compiler error:", r)
				exit = 3
			}
		}
	}()
	if len(os.Args)>1&&os.Args[1]=="diagnose-rust"{return runTypedIRDiagnoseRust(os.Args[2:])}
	if len(os.Args) < 2 || os.Args[1] != "translate" {
		fmt.Fprintln(os.Stderr, "usage: go2rust translate --source GO_MODULE --out NEW_DIRECTORY [--backend legacy|typed-ir] [--crate-name auto|NAME] [--package ./relative/package | --entry-file ./relative/command.go] [--tests include|omit|unit|named-unit|unit-examples|examples|stock-external-unit] [--test-file NAME_test.go] [--example-root ExampleName] [--stock-external-root TestName] [--omit-unit-root TestName] [--omit-example-root ExampleName] [--test-fixtures DIR] [--bench-replay N] [--stdlib-calls] [--manual-adapters MANIFEST] [--manual-maintain [--manual-previous DIR] [--manual-previous-ledger-sha256 SHA] [--manual-candidate ID] [--manual-dependency-review]] [--diagnostics NEW_JSON [--diagnostic-scope reachable|selected] [--diagnostic-startup-obligations] [--archive-source-module-limit 24|32 [--archive-admission-census-only [--archive-admission-focus DECLARATION_ID [--archive-admission-local-body [--archive-admission-local-fragment [--archive-admission-local-fragment-append-profile go1.26.3-linux-amd64-v1-heap]] | --archive-admission-focus-cuts-only [--archive-admission-focus-closure BYTE_OFFSET [--archive-admission-focus-closure-local-ir [--archive-admission-focus-closure-fragment-profile go1.26.3-linux-amd64-v1-heap]]] | --archive-admission-focus-cut-local-ir [--archive-admission-focus-cut-fragment]]]]]] [--rust-source-map] [--sdk-source-spec VERSIONED_CORPUS] [--source-dispositions MANIFEST] [--manual-local-resources MANIFEST] [--external-manual-adapters MANIFEST] [--manual-dependency-capsules MANIFEST --native-init-evidence RECEIPT] [--initialized-library-export NAME | --initialized-library-byte-snapshot-export NAME | --initialized-library-byte-input-export NAME | --initialized-library-byte-error-export NAME (repeat; typed-ir ordinary library) | --initialized-library-int8-input-export NAME (repeat distinct; typed-ir ordinary stock-free signed copy-in library) | --initialized-library-resource-factory NAME --initialized-library-resource-method NAME | --initialized-library-resource-byte-input-method NAME | --initialized-library-resource-byte-error-method NAME (repeat method selections)] [--postprocess fix|check|fmt|none]")
		fmt.Fprintln(os.Stderr,"       go2rust diagnose-rust --generated PROJECT --report NEW_JSON [--expected-source-map-sha256 SHA256]")
		return 2
	}
	f := flag.NewFlagSet("translate", flag.ContinueOnError)
	src := f.String("source", ".", "Go module root")
	backend := f.String("backend", "legacy", "legacy compiler or experimental generic typed-ir compiler")
	var crateNames []string
	f.Func("crate-name", "auto or one explicit Cargo package name for a selected legacy library", func(name string) error {
		crateNames = append(crateNames, name)
		return nil
	})
	markerPackagePin := f.String("closed-marker-map-source", "", "authenticate one cached external marker-map package for a selected original Example and optional closed unit")
	tests := f.String("tests", "include", "include all selected tests (default), omit, explicitly select unit test files, named-unit, unit-examples, examples, or one stock external unit")
	stockExternalRoot := f.String("stock-external-root", "", "one original external test root under --tests stock-external-unit")
	traceSubtestCompletions := f.Bool("test-subtest-completion-trace", false, "enable opt-in successful-subtest receipts with --tests unit-examples or selected closed shared-slice unit tests")
	observeExamplePretrim := f.Bool("observe-example-pretrim", false, "enable opt-in raw stdout receipt for one selected local runnable Example")
	var testFiles, exampleNames, omittedUnits, omittedExamples []string
	f.Func("example-root", "select a registered stdout Example, repeat with --tests examples (default: all)", func(s string) error {
		exampleNames = append(exampleNames, s)
		return nil
	})
	f.Func("omit-unit-root", "exclude a named original unit with --tests unit-examples or named-unit; repeat (default: admit all units)", func(s string) error {
		omittedUnits = append(omittedUnits, s)
		return nil
	})
	f.Func("omit-example-root", "exclude a named original runnable Example with --tests unit-examples; repeat (retains all non-root declarations)", func(s string) error {
		omittedExamples = append(omittedExamples, s)
		return nil
	})
	f.Func("test-file", "active same-package _test.go basename, repeat with --tests unit or named-unit", func(s string) error { testFiles = append(testFiles, s); return nil })
	selector := f.String("package", "", "one package directory relative to the module root, e.g. ./internal/foo")
	var initializedLibraryExports,initializedLibraryByteSnapshots,initializedLibraryByteInputs,initializedLibraryByteErrors []string
	var initializedLibraryInt8Inputs []string
	var initializedLibraryResourceFactory string
	var initializedLibraryResourceMethods, initializedLibraryResourceByteInputs, initializedLibraryResourceByteErrors []string
	f.Func("initialized-library-export", "select one exported scalar Go function for an explicit initialized ordinary typed-ir library (repeat as needed)", func(name string) error {
		if name==""{return fmt.Errorf("empty initialized library export")}
		initializedLibraryExports=append(initializedLibraryExports,name)
		return nil
	})
	f.Func("initialized-library-byte-snapshot-export", "select one Go scalar-parameter []byte result as an explicitly Rust-owned optional byte copy (repeat as needed)", func(name string) error {
		if name==""{return fmt.Errorf("empty initialized library byte snapshot export")}
		initializedLibraryByteSnapshots=append(initializedLibraryByteSnapshots,name)
		return nil
	})
	f.Func("initialized-library-byte-input-export", "select one or more independently copied []byte inputs with scalar parameters and scalar or owned byte snapshot result (repeat as needed)", func(name string) error {
		if name==""{return fmt.Errorf("empty initialized library byte input export")}
		initializedLibraryByteInputs=append(initializedLibraryByteInputs,name)
		return nil
	})
	f.Func("initialized-library-byte-error-export", "select an explicit owned []byte,error result pair with checked initialized singleton identity and scalar or copied byte inputs (repeat as needed)", func(name string) error {
		if name==""{return fmt.Errorf("empty initialized library byte error export")}
		initializedLibraryByteErrors=append(initializedLibraryByteErrors,name)
		return nil
	})
	f.Func("initialized-library-int8-input-export", "select independently copied []int8 inputs with scalar parameters and one scalar result (distinct stock-free initialized library mode)", func(name string) error {
		if name==""{return fmt.Errorf("empty initialized library signed int8 input export")}
		initializedLibraryInt8Inputs=append(initializedLibraryInt8Inputs,name)
		return nil
	})
	f.Func("initialized-library-resource-factory", "select one actual local pointer-returning Go factory for a session-borrowed Rust handle", func(name string) error {
		if name==""||initializedLibraryResourceFactory!=""{return fmt.Errorf("one explicit initialized library resource factory required")}
		initializedLibraryResourceFactory=name
		return nil
	})
	f.Func("initialized-library-resource-method", "select an actual direct exported pointer receiver method (repeat as needed)", func(name string) error {
		if name==""{return fmt.Errorf("empty initialized library resource method")}
		initializedLibraryResourceMethods=append(initializedLibraryResourceMethods,name)
		return nil
	})
	f.Func("initialized-library-resource-byte-input-method", "select a pointer receiver method with copied byte inputs", func(name string) error {
		if name==""{return fmt.Errorf("empty initialized library resource byte input method")}
		initializedLibraryResourceByteInputs=append(initializedLibraryResourceByteInputs,name)
		return nil
	})
	f.Func("initialized-library-resource-byte-error-method", "select a pointer receiver method with owned byte and checked error pair result", func(name string) error {
		if name==""{return fmt.Errorf("empty initialized library resource byte/error method")}
		initializedLibraryResourceByteErrors=append(initializedLibraryResourceByteErrors,name)
		return nil
	})
	officialRundir := f.String("official-rundir", "", "translate a pinned Go 1.26.3 test/typeparam rundir case")
	var entryFile string
	f.Func("entry-file", "one explicit command Go file relative to the module root; tests omitted", func(path string) error {
		if path == "" || entryFile != "" {
			fail("entry-file", "select exactly one nonempty command file")
		}
		entryFile = path
		return nil
	})
	testByteCap := f.Bool("test-byte-capacity", false, "qualify direct original test byte conversions with exact pinned Go compiler facts")
	closedInit := f.Bool("closed-package-init", false, "eager globals in a selected single-thread command graph; one original unit only in a single package")
	closedWindows := f.Bool("prove-closed-byte-windows", false, "prove scoped fixed-length byte windows across checked local loops and closed direct calls")
	bench := f.Int64("bench-replay", 0, "explicit fixed positive B.N for original benchmark workload replays")
	stockStdlib := f.Bool("stock-stdlib", false, "translate an explicit package graph from the current Go toolchain")
	var stockDependencies []string
	f.Func("stdlib-dependency", "one original standard import path, repeat with --stock-stdlib", func(s string) error {
		stockDependencies = append(stockDependencies, s)
		return nil
	})
	testFixtures := f.String("test-fixtures", "", "snapshot one flat fixture directory under the selected test package")
	closedSharedValueUnits := f.Bool("closed-shared-scalar-slice-tests", false, "qualify selected unit files for a closed shared scalar slice record")
	closedSharedExternal := f.Bool("closed-shared-scalar-slice-external-example", false, "also select the complete closed external Example of the same value-record family")
	out := f.String("out", "", "new output directory")
	appendProfile := f.String("append-profile", "", "explicit Go heap-capacity profile (go1.26.3-linux-amd64-v1-heap; -noinline opts into returned rune-byte capacities; -purego selects original pure-Go build variants), or typed-ir-only private-bounded-value-append-v1 (proved unobserved capacity) or private-bounded-value-append-phases-v1 (proved grouped bounded growth and same-slot min prefix)")
	mode := f.String("postprocess", "fix", "fix (default), check, fmt, or none")
	manualAdapters := f.String("manual-adapters", "", "explicit typed-ir local manual body manifest, ordinary command with --postprocess none")
	manualMaintain := f.Bool("manual-maintain", false, "report manual/generated ownership and stable source contracts for a fresh typed-ir command output")
	manualDependencyReview := f.Bool("manual-dependency-review", false, "report exact checked direct original source dependency changes for ordinary active v1 manual bodies; no transitive or promotion claim")
	manualPrevious := f.String("manual-previous", "", "verify an earlier maintenance output and compare a fresh generation without replacing it")
	manualPreviousLedgerSHA := f.String("manual-previous-ledger-sha256", "", "explicit trusted earlier V10-derived ownership ledger SHA256, required with derived previous output")
	manualCandidate := f.String("manual-candidate", "", "try generating one explicit maintained declaration ID in a separate new output; not promotion")
	diagnosticReport := f.String("diagnostics", "", "on typed-ir command rejection, write a fresh isolated checked-function diagnostic JSON report")
	diagnosticScope := f.String("diagnostic-scope", "reachable", "probe known reachable bodies or all selected ordinary checked declarations")
	diagnosticStartupObligations:=f.Bool("diagnostic-startup-obligations",false,"add observed checked startup source obligations to an explicit ordinary selected failure report; no provider or emission authority")
	archiveSourceModuleLimit := f.Int("archive-source-module-limit",0,"explicit bounded ordinary selected archive source profile: 24 or 32 modules, default remains 8")
	archiveAdmissionCensusOnly := f.Bool("archive-admission-census-only",false,"omit optional checked-source call, reference and startup graphs in expanded selected archive diagnostics")
	archiveAdmissionFocus := f.String("archive-admission-focus","","bounded checked-source direct call census rooted at an exact stable declaration ID")
	archiveAdmissionFocusCutsOnly := f.Bool("archive-admission-focus-cuts-only",false,"check only the actual root source body and immediate call-cut signatures")
	archiveAdmissionFocusClosure := f.String("archive-admission-focus-closure","","exact checked lexical FuncLit source byte offset, only with source cuts-only reporting")
	archiveAdmissionFocusClosureLocalIR := f.Bool("archive-admission-focus-closure-local-ir",false,"verify only the actual selected leaf literal ordinary closure frame; no startup or ancestor body")
	archiveAdmissionFocusClosureFragmentProfile := f.String("archive-admission-focus-closure-fragment-profile","","explicit selected leaf private fragment with authentic bounded heap profile; no application")
	archiveAdmissionFocusCutFragment := f.Bool("archive-admission-focus-cut-fragment",false,"render a verified private root using a checked cut trait and projected records; no application or cut implementation")
	archiveAdmissionFocusCutLocalIR := f.Bool("archive-admission-focus-cut-local-ir",false,"lower and verify only the actual root with explicit unexpanded checked cut signatures; no startup or emission")
	archiveAdmissionLocalBody := f.Bool("archive-admission-local-body",false,"verify one focused ordinary checked source body in disposable local typed IR without startup or emission")
	archiveAdmissionLocalFragment := f.Bool("archive-admission-local-fragment",false,"report a separately proved private local function fragment only, never ordinary project or startup emission")
	archiveAdmissionLocalFragmentAppendProfile:=f.String("archive-admission-local-fragment-append-profile","","explicit authenticated heap profile for a private verified byte/endian append fragment only")
	rustSourceMap := f.Bool("rust-source-map",false,"record exact final ordinary Rust body/hand/bridge ownership for downstream diagnostics")
	selectedSourceDispositions := f.String("source-dispositions","","explicit checked ordinary selected assembly source disposition; no foreign callable grant")
	ordinaryLocalResources:=f.String("manual-local-resources","","explicit ordinary checked local resource manifest with separate user Rust operation bodies")
	externalManualAdapters := f.String("external-manual-adapters", "", "explicit typed-ir closed external source and manual callable manifest, ordinary command with --postprocess none")
	dependencyCapsules := f.String("manual-dependency-capsules", "", "explicit fixed ordinary typed-ir selected dependency source/effect capsule manifest")
	nativeInitEvidence := f.String("native-init-evidence", "", "actual separate native command build/process/source and linked init artifact receipt")
	hostTrig := f.Bool("allow-host-trig", false, "opt into Rust host transcendental math (not Go bit-identical)")
	utcClock := f.Bool("utc-clock", false, "opt into the checked real-clock profile with a Go TZ=UTC reference")
	wallCalendarUTC := f.Bool("closed-wall-calendar-utc", false, "opt into ordinary wall dates and immutable fixed locations under pinned Linux/amd64 Go and TZ=UTC")
	wholeExternalPin := f.String("whole-external-source-pin", "", "authenticated whole dependency root for one offline selected command")
	layout := f.String("rust-layout", "legacy", "legacy (default); readable for legacy scalar packages or combined ordinary typed-ir locals and modules; readable-locals or readable-modules for isolated ordinary typed-ir naming")
	http1Profile := f.String("http1-profile", "", "opt into http1-static-hyper-v1 for bounded static net/http commands (pinned native Rust crates)")
	stdlibCalls := f.Bool("stdlib-calls", false, "record the emitted source sites for audited standard library adapters")
	var sdkSpecName string
	var sdkSpecCount int
	f.Func("sdk-source-spec", "explicit authenticated Go SDK source corpus (go1.26.3-linux-amd64-v1/cmp, go1.26.3-linux-amd64-v1/unicode/utf16, or go1.26.3-linux-amd64-v1/container/list); container/list is experimental: unreachable cycles are not collected; avoid unbounded repeated list allocation",func(value string)error{
		sdkSpecCount++
		sdkSpecName=value
		return nil
	})
	if f.Parse(os.Args[2:]) != nil || *out == "" || f.NArg() != 0 {
		return 2
	}
	if sdkSpecCount!=0{
		if sdkSpecCount!=1||typedIRSDKSourceSelectionKey(sdkSpecName)==""{fail("typed-ir-sdk-source-spec","exactly one known nonempty versioned SDK source spec required")}
		if *backend!="typed-ir"||*selector==""||*tests!="omit"||*mode!="none"{fail("typed-ir-sdk-source-spec","explicit selected ordinary typed-ir command requires --package, --tests omit and --postprocess none")}
		f.Visit(func(option *flag.Flag){
			switch option.Name{
			case "source","out","backend","package","tests","postprocess","sdk-source-spec":
			case "rust-layout":if *layout!="readable"{fail("typed-ir-sdk-source-spec","explicit SDK source spec supports default or combined readable layout")}
			default:fail("typed-ir-sdk-source-spec","incompatible explicit option --"+option.Name)
			}
		})
		return runTypedIRWithSDKSourceSpec(*src,*selector,*out,sdkSpecName,*layout=="readable")
	}
	if len(initializedLibraryInt8Inputs)!=0{
		if len(initializedLibraryExports)+len(initializedLibraryByteSnapshots)+len(initializedLibraryByteInputs)+len(initializedLibraryByteErrors)+len(initializedLibraryResourceMethods)+len(initializedLibraryResourceByteInputs)+len(initializedLibraryResourceByteErrors)!=0||initializedLibraryResourceFactory!=""{
			fail("typed-ir-initialized-library","signed int8 input copy selection is separate from other library exports and resources")
		}
		if *backend!="typed-ir"||*tests!="omit"||*mode!="none"||*selector==""{
			fail("typed-ir-initialized-library","explicit signed int8 input copy requires typed-ir, --package, --tests omit and --postprocess none")
		}
		f.Visit(func(option *flag.Flag){
			switch option.Name{
			case "source","out","backend","package","tests","postprocess","initialized-library-int8-input-export":
			default:fail("typed-ir-initialized-library","incompatible explicit option --"+option.Name)
			}
		})
		return runTypedIRInitializedLibraryInt8Inputs(*src,*selector,*out,initializedLibraryInt8Inputs)
	}
	if initializedLibraryResourceFactory!=""||len(initializedLibraryResourceMethods)+len(initializedLibraryResourceByteInputs)+len(initializedLibraryResourceByteErrors)!=0{
		if len(initializedLibraryExports)+len(initializedLibraryByteSnapshots)+len(initializedLibraryByteInputs)+len(initializedLibraryByteErrors)!=0{
			fail("typed-ir-initialized-library","resource handle selection is separate from scalar or copied-result library exports")
		}
		if *backend!="typed-ir"||*tests!="omit"||*mode!="none"||*selector==""{
			fail("typed-ir-initialized-library","explicit resource handle requires typed-ir, --package, --tests omit and --postprocess none")
		}
		f.Visit(func(option *flag.Flag){
			switch option.Name{
			case "source","out","backend","package","tests","postprocess","initialized-library-resource-factory","initialized-library-resource-method","initialized-library-resource-byte-input-method","initialized-library-resource-byte-error-method":
			default:fail("typed-ir-initialized-library","incompatible explicit option --"+option.Name)
			}
		})
		return runTypedIRInitializedLibraryResource(*src,*selector,*out,initializedLibraryResourceFactory,initializedLibraryResourceMethods,initializedLibraryResourceByteInputs,initializedLibraryResourceByteErrors)
	}
	if len(initializedLibraryExports)+len(initializedLibraryByteSnapshots)+len(initializedLibraryByteInputs)+len(initializedLibraryByteErrors)!=0{
		if *backend!="typed-ir"||*tests!="omit"||*mode!="none"||*selector==""{
			fail("typed-ir-initialized-library","explicit library exports require typed-ir, --package, --tests omit and --postprocess none")
		}
		libraryDiagnostic,libraryDiagnosticScope:=false,false
		f.Visit(func(option *flag.Flag){
			switch option.Name{
			case "source","out","backend","package","tests","postprocess","initialized-library-export","initialized-library-byte-snapshot-export","initialized-library-byte-input-export","initialized-library-byte-error-export":
			case "diagnostics":libraryDiagnostic=true
			case "diagnostic-scope":libraryDiagnosticScope=true
			default: fail("typed-ir-initialized-library","incompatible explicit option --"+option.Name)
			}
		})
		if libraryDiagnostic||libraryDiagnosticScope{
			if !libraryDiagnostic||*diagnosticReport==""||libraryDiagnosticScope&&*diagnosticScope!="selected"||
				len(initializedLibraryExports)==0||len(initializedLibraryByteSnapshots)+len(initializedLibraryByteInputs)+len(initializedLibraryByteErrors)!=0{
				fail("typed-ir-initialized-library","diagnostics require explicit receiverless scalar initialized-library exports, a fresh JSON report and selected scope")
			}
			return runTypedIRInitializedLibraryDiagnostics(*src,*selector,*out,*diagnosticReport,initializedLibraryExports)
		}
		return runTypedIRInitializedLibrary(*src,*selector,*out,initializedLibraryExports,initializedLibraryByteSnapshots,initializedLibraryByteInputs,initializedLibraryByteErrors)
	}
	manualSpecified,externalManualSpecified := false,false
	maintenanceSpecified,previousSpecified,previousLedgerSpecified,candidateSpecified := false,false,false,false
	dependencyReviewSpecified:=false
	capsulesSpecified,nativeEvidenceSpecified := false,false
	diagnosticSpecified,diagnosticScopeSpecified,startupDiagnosticSpecified := false,false,false
	archiveSourceLimitSpecified,archiveFocusSpecified,archiveFragmentAppendSpecified,archiveFocusClosureSpecified,archiveClosureFragmentSpecified:=false,false,false,false,false
	selectedSourceSpecified,ordinaryResourceSpecified:=false,false
	f.Visit(func(option *flag.Flag){
		if option.Name=="manual-adapters"{manualSpecified=true}
		if option.Name=="manual-maintain"{maintenanceSpecified=true}
		if option.Name=="manual-dependency-review"{dependencyReviewSpecified=true}
		if option.Name=="manual-previous"{previousSpecified=true}
		if option.Name=="manual-previous-ledger-sha256"{previousLedgerSpecified=true}
		if option.Name=="manual-candidate"{candidateSpecified=true}
		if option.Name=="diagnostics"{diagnosticSpecified=true}
		if option.Name=="diagnostic-scope"{diagnosticScopeSpecified=true}
		if option.Name=="diagnostic-startup-obligations"{startupDiagnosticSpecified=true}
		if option.Name=="archive-source-module-limit"{archiveSourceLimitSpecified=true}
		if option.Name=="archive-admission-focus"{archiveFocusSpecified=true}
		if option.Name=="archive-admission-focus-closure"{archiveFocusClosureSpecified=true}
		if option.Name=="archive-admission-focus-closure-fragment-profile"{archiveClosureFragmentSpecified=true}
		if option.Name=="archive-admission-local-fragment-append-profile"{archiveFragmentAppendSpecified=true}
		if option.Name=="source-dispositions"{selectedSourceSpecified=true}
		if option.Name=="manual-local-resources"{ordinaryResourceSpecified=true}
		if option.Name=="external-manual-adapters"{externalManualSpecified=true}
		if option.Name=="manual-dependency-capsules"{capsulesSpecified=true}
		if option.Name=="native-init-evidence"{nativeEvidenceSpecified=true}
	})
	if *archiveAdmissionFocusClosureLocalIR&&!archiveFocusClosureSpecified{fail("typed-ir-source","archive selected literal local IR requires explicit selected literal source")}
	if archiveClosureFragmentSpecified&&(!*archiveAdmissionFocusClosureLocalIR||!archiveFocusClosureSpecified||*archiveAdmissionFocusClosureFragmentProfile!=heapMode){fail("typed-ir-source","archive selected literal fragment requires verified leaf IR and "+heapMode)}
	if archiveFocusClosureSpecified{if _,ok:=typedIRArchiveLiteralOffset(*archiveAdmissionFocusClosure);!ok||!*archiveAdmissionFocusCutsOnly||*archiveAdmissionFocusCutLocalIR||*archiveAdmissionFocusCutFragment{fail("typed-ir-source","archive focused literal requires exact nonnegative source offset and cuts-only reporting")}}
	if *archiveAdmissionFocusCutFragment&&!*archiveAdmissionFocusCutLocalIR{fail("typed-ir-source","archive root cut fragment requires exact private root IR")}
	if (*archiveAdmissionFocusCutsOnly||*archiveAdmissionFocusCutLocalIR)&&(!archiveFocusSpecified||*archiveAdmissionLocalBody||*archiveAdmissionLocalFragment||(*archiveAdmissionFocusCutsOnly&&*archiveAdmissionFocusCutLocalIR)){fail("typed-ir-source","archive root cuts require an exact focus without local body diagnostics and one cut mode")}
	if *archiveAdmissionLocalBody&&!archiveFocusSpecified{fail("typed-ir-source","archive-admission-local-body requires an exact focused declaration ID")}
	if *archiveAdmissionLocalFragment&&!*archiveAdmissionLocalBody{fail("typed-ir-source","archive-admission-local-fragment requires exact focused local body verification")}
	if archiveFragmentAppendSpecified&&(!*archiveAdmissionLocalFragment||*archiveAdmissionLocalFragmentAppendProfile!=heapMode||!strings.HasPrefix(*archiveAdmissionFocus,"go.func/v1:")){fail("typed-ir-source","archive-admission-local-fragment-append-profile requires exact receiverless focused local fragment and "+heapMode)}
	if archiveFocusSpecified&&(!*archiveAdmissionCensusOnly||!typedIRArchiveDiagnosticFocusID(*archiveAdmissionFocus)){fail("typed-ir-source","archive-admission-focus requires census-only reporting and an exact checked declaration ID")}
	if *archiveAdmissionCensusOnly&&!archiveSourceLimitSpecified{fail("typed-ir-source","archive-admission-census-only requires explicit archive-source-module-limit 24 or 32")}
	if archiveSourceLimitSpecified&&((*archiveSourceModuleLimit!=24&&*archiveSourceModuleLimit!=32)||*backend!="typed-ir"||*selector==""||*tests!="omit"||*mode!="none"||!diagnosticSpecified||*diagnosticReport==""||*diagnosticScope!="selected"||*appendProfile!=""||*layout!="legacy"||manualSpecified||maintenanceSpecified||previousSpecified||previousLedgerSpecified||candidateSpecified||dependencyReviewSpecified||selectedSourceSpecified||ordinaryResourceSpecified||externalManualSpecified||capsulesSpecified||nativeEvidenceSpecified){
		fail("typed-ir-source","explicit archive-source-module-limit must be 24 or 32 with ordinary typed-ir selected diagnostics, a package, tests omit, postprocess none and no other source/manual/resource/append/layout profile")
	}
	if manualSpecified && (*backend!="typed-ir"||*manualAdapters==""){fail("typed-ir-manual", "explicit nonempty --manual-adapters requires typed-ir")}
	if maintenanceSpecified||previousSpecified||previousLedgerSpecified||candidateSpecified{
		if *backend!="typed-ir"||!*manualMaintain||previousSpecified&&*manualPrevious==""||
			previousLedgerSpecified&&(*manualPrevious==""||!typedIRManualCanonicalDigest(*manualPreviousLedgerSHA))||
			candidateSpecified&&(*manualCandidate==""||*manualPrevious==""||*manualAdapters==""){
			fail("typed-ir-manual-maintenance","explicit --manual-maintain requires typed-ir; candidate requires nonempty manual manifest, previous active generation and ID")
		}
	}
	if dependencyReviewSpecified&&(!*manualDependencyReview||*backend!="typed-ir"||!*manualMaintain||!manualSpecified||*manualAdapters==""||
		*tests!="omit"||*mode!="none"||*appendProfile!=""||candidateSpecified||previousLedgerSpecified||diagnosticSpecified||diagnosticScopeSpecified||
		*rustSourceMap||selectedSourceSpecified||ordinaryResourceSpecified||externalManualSpecified||capsulesSpecified||nativeEvidenceSpecified){
		fail("typed-ir-manual-maintenance","direct dependency review requires explicit ordinary active v1 manual maintenance and manifest, tests omit, postprocess none, no candidate, source-map or other manual/provider profile")
	}
	if startupDiagnosticSpecified&&(!*diagnosticStartupObligations||!diagnosticSpecified||*diagnosticReport==""||!diagnosticScopeSpecified||*diagnosticScope!="selected"||*backend!="typed-ir"||*selector==""||*tests!="omit"||*mode!="none"||*appendProfile!=""||*layout!="legacy"||*rustSourceMap||archiveSourceLimitSpecified||manualSpecified||maintenanceSpecified||previousSpecified||previousLedgerSpecified||candidateSpecified||dependencyReviewSpecified||selectedSourceSpecified||ordinaryResourceSpecified||externalManualSpecified||capsulesSpecified||nativeEvidenceSpecified){
		fail("typed-ir-diagnostics","startup obligations require explicit ordinary selected diagnostic report, --package, tests omit, postprocess none, and no other source/manual/provider/profile flag")
	}
	if diagnosticSpecified||diagnosticScopeSpecified{
		if !diagnosticSpecified||*diagnosticReport==""||*backend!="typed-ir"||(*diagnosticScope!="reachable"&&*diagnosticScope!="selected")||
			*tests!="omit"||*mode!="none"||*appendProfile!=""||*manualCandidate!=""||*externalManualAdapters!=""||*dependencyCapsules!=""||*nativeInitEvidence!=""{
			fail("typed-ir-diagnostics","diagnostics require a fresh explicit JSON path, ordinary typed-ir command, --tests omit, --postprocess none, no candidate/external/capsule/append profile (maintenance is ordinary active v1 only), and scope reachable or selected")
		}
	}
	if *rustSourceMap&&(*backend!="typed-ir"||*tests!="omit"||*mode!="none"||*appendProfile!=""||*externalManualAdapters!=""||*dependencyCapsules!=""||*nativeInitEvidence!=""){fail("typed-ir-rust-source-map","source mapping requires an ordinary typed-ir command with --tests omit --postprocess none and no external/capsule/append profile; maintenance is ordinary v1 only")}
	if selectedSourceSpecified&&(*selectedSourceDispositions==""||*backend!="typed-ir"||*tests!="omit"||*mode!="none"||*appendProfile!=""||*manualMaintain||*rustSourceMap||*externalManualAdapters!=""||*dependencyCapsules!=""||*nativeInitEvidence!=""){
		fail("typed-ir-source-dispositions","explicit nonempty --source-dispositions requires ordinary typed-ir, --tests omit --postprocess none, no maintenance/external/capsule/append/source-map profile")
	}
	startupResourcePair:=false
	if ordinaryResourceSpecified&&manualSpecified&&*ordinaryLocalResources!=""&&*manualAdapters!=""&&*backend=="typed-ir"{
		// Only a positively parsed, explicitly versioned startup row
		// may request the separate bodyless manifest. Inner source and
		// actual checked root/ABI proofs remain the authorities.
		schema,_,err:=typedIRManualOrdinaryArchiveSchemaIntent(*src,*ordinaryLocalResources)
		startupResourcePair=err==nil&&schema==typedIRManualArchivedStartupResourceSchema
	}
	if ordinaryResourceSpecified&&(*ordinaryLocalResources==""||*backend!="typed-ir"||*tests!="omit"||*mode!="none"||
		*appendProfile!=""||(manualSpecified&&!startupResourcePair)||maintenanceSpecified||previousSpecified||candidateSpecified||
		diagnosticSpecified||diagnosticScopeSpecified||*rustSourceMap||selectedSourceSpecified||externalManualSpecified||
		capsulesSpecified||nativeEvidenceSpecified){
		fail("typed-ir-manual-local-resources","explicit nonempty --manual-local-resources requires fresh ordinary typed-ir, tests omit, postprocess none and no other manual/source/diagnostic/append profile")
	}
	if externalManualSpecified && (*backend!="typed-ir"||*externalManualAdapters==""){fail("typed-ir-external-manual", "explicit nonempty --external-manual-adapters requires typed-ir")}
	if capsulesSpecified||nativeEvidenceSpecified{
		if *backend!="typed-ir"||!capsulesSpecified||!nativeEvidenceSpecified||*dependencyCapsules==""||*nativeInitEvidence==""{
			fail("typed-ir-dependency-capsule", "explicit nonempty --manual-dependency-capsules and --native-init-evidence require typed-ir")
		}
	}
	if *backend == "typed-ir" {
		if *tests != "omit" && *tests != "unit" { fail("typed-ir", "expected --tests omit or --tests unit for the generic backend") }
		readableLocals := *layout == "readable-locals" || *layout == "readable"
		readableModules := *layout == "readable-modules" || *layout == "readable"
		f.Visit(func(option *flag.Flag) {
			switch option.Name {
			case "source", "out", "package", "tests", "postprocess", "backend", "append-profile", "manual-adapters", "manual-maintain", "manual-previous", "manual-previous-ledger-sha256", "manual-candidate", "manual-dependency-review", "diagnostics", "diagnostic-scope", "diagnostic-startup-obligations", "archive-source-module-limit", "archive-admission-census-only", "archive-admission-focus", "archive-admission-local-body", "archive-admission-local-fragment", "archive-admission-local-fragment-append-profile", "archive-admission-focus-cuts-only", "archive-admission-focus-closure", "archive-admission-focus-closure-local-ir", "archive-admission-focus-closure-fragment-profile", "archive-admission-focus-cut-local-ir", "archive-admission-focus-cut-fragment", "rust-source-map", "source-dispositions", "manual-local-resources", "external-manual-adapters", "manual-dependency-capsules", "native-init-evidence":
			case "rust-layout":
				if !readableLocals&&!readableModules { fail("typed-ir", "typed-ir --rust-layout must be readable (combined), readable-locals or readable-modules when explicitly supplied") }
			default: fail("typed-ir", "legacy-only option --"+option.Name+" is not available on this backend")
			}
		})
		return runTypedIRWithOrdinaryResourcesLayout(*src,*selector,*out,*mode,*appendProfile,*tests,*externalManualAdapters,*dependencyCapsules,*nativeInitEvidence,
			typedIRMaintenanceOptions{Enabled:*manualMaintain,Previous:*manualPrevious,Candidate:*manualCandidate,PreviousLedgerSHA256:*manualPreviousLedgerSHA,DependencyReview:*manualDependencyReview},
			typedIRDiagnosticOptions{Path:*diagnosticReport,Scope:*diagnosticScope,StartupObligations:*diagnosticStartupObligations,ArchiveModuleLimit:typedIRArchiveModuleLimit(*archiveSourceModuleLimit),ArchiveCensusOnly:*archiveAdmissionCensusOnly,ArchiveFocus:*archiveAdmissionFocus,ArchiveLocalBody:*archiveAdmissionLocalBody,ArchiveLocalFragment:*archiveAdmissionLocalFragment,ArchiveLocalFragmentAppendProfile:*archiveAdmissionLocalFragmentAppendProfile,ArchiveFocusCutsOnly:*archiveAdmissionFocusCutsOnly,ArchiveFocusClosure:*archiveAdmissionFocusClosure,ArchiveFocusClosureLocalIR:*archiveAdmissionFocusClosureLocalIR,ArchiveFocusClosureFragmentProfile:*archiveAdmissionFocusClosureFragmentProfile,ArchiveFocusCutLocalIR:*archiveAdmissionFocusCutLocalIR,ArchiveFocusCutFragment:*archiveAdmissionFocusCutFragment},*rustSourceMap,*selectedSourceDispositions,*ordinaryLocalResources,readableLocals,readableModules,*manualAdapters)
	}
	if *backend != "legacy" { fail("backend", "expected legacy or typed-ir") }
	if entryFile != "" {
		testsSpecified, packageSpecified := false, false
		f.Visit(func(option *flag.Flag) {
			testsSpecified = testsSpecified || option.Name == "tests"
			packageSpecified = packageSpecified || option.Name == "package"
		})
		if !testsSpecified {
			*tests = "omit"
		}
		if packageSpecified || *tests != "omit" || *stockStdlib || len(stockDependencies) != 0 || *appendProfile != "" || *bench != 0 {
			fail("entry-file", "requires one local production command without package, tests, stock-stdlib, or heap-profile selection")
		}
	}
	if *layout != "legacy" && *layout != "readable" { fail("rust-layout","expected legacy or readable") }
	markerExampleOnly := *tests == stdoutExamplesMode && len(exampleNames) == 1
	markerExampleAndUnit := *tests == unitExamplesMode && len(exampleNames) == 0 &&
		len(omittedUnits) != 0 && len(omittedExamples) == 0
	if *markerPackagePin != "" && (*selector == "" || !(markerExampleOnly || markerExampleAndUnit) ||
		*layout != "legacy" || *mode != "none" || *stockStdlib || *appendProfile != "" || entryFile != "" ||
		*closedInit || *closedWindows || *testByteCap || *testFixtures != "" || *hostTrig || *utcClock || *wallCalendarUTC || *stdlibCalls ||
		*http1Profile != "" || *officialRundir != "" || *bench != 0) {
		fail("closed-marker-map-source", "requires an explicit legacy package stdout Example or a selected Example and one closed unit, offline pinned Go, no postprocess or other profiles")
	}
	if *wallCalendarUTC && (*selector == "" || *stockStdlib || *layout != "legacy" ||
		entryFile != "" || *utcClock || *stdlibCalls || *bench != 0 ||
		(*tests != "omit" && *tests != unitExamplesMode) ||
		len(omittedUnits)+len(omittedExamples) != 0) {
		fail("closed-wall-calendar-utc", "requires a closed local package in the legacy layout with --tests omit or the full unit-examples graph")
	}
	if *http1Profile != "" && (*http1Profile != staticHTTP1Profile || *selector == "" || *tests != "omit" || *layout != "legacy" || *appendProfile != "" || *stockStdlib) {
		fail("http1-profile", "http1-static-hyper-v1 requires an explicit command package, --tests omit, legacy layout and no append or stock-stdlib profile")
	}
	switch *mode {
	case "fix", "check", "fmt", "none":
	default:
		fail("postprocess-mode", "expected fix, check, fmt or none")
	}
	if *appendProfile != "" && *appendProfile != heapMode && *appendProfile != heapNoInlineMode && *appendProfile != heapPureGoMode {
		fail("append-profile", "unrecognized profile")
	}
	if *appendProfile == heapPureGoMode && (*selector == "" || *stockStdlib) {
		fail("append-profile", "purego heap profile requires an explicit package in a Go module")
	}
	if *appendProfile == heapNoInlineMode && *selector == "" {
		fail("append-profile", "no-inline heap profile requires an explicit --package")
	}
	switch *tests {
	case "include":
		if len(testFiles) > 0 {
			fail("tests-mode", "--test-file requires --tests unit")
		}
	case "omit":
		if (*selector == "" && entryFile == "") || len(testFiles) > 0 {
			fail("tests-mode", "omit requires --package or --entry-file and no --test-file")
		}
	case stockExternalUnitMode:
		streamProfile := (*selector == "./io" || *selector == "./bufio") && *appendProfile == ""
		mathProfile := *selector == "./math" && *appendProfile == heapMode
		stringsProfile := *selector == "./strings" && *appendProfile == heapMode
		if !*stockStdlib || !streamProfile && !mathProfile && !stringsProfile || !looksLikeGoTest(*stockExternalRoot, "Test") ||
			len(testFiles)+len(exampleNames)+len(omittedUnits)+len(omittedExamples)+len(stockDependencies) != 0 ||
			*layout != "legacy" || *testFixtures != "" || *closedInit || *testByteCap ||
			*closedWindows || *hostTrig || *utcClock || *wallCalendarUTC || *http1Profile != "" ||
			*traceSubtestCompletions || *stdlibCalls || *officialRundir != "" || *bench != 0 {
			fail(stockExternalUnitMode, "select one original external unit with --stock-stdlib --stock-external-root TestName and --package ./io, ./bufio, ./math, or ./strings (stock heap profile required for math or strings)")
		}
		exampleNames = []string{*stockExternalRoot}
	case namedStockUnitMode:
		if !*stockStdlib || *selector == "" || len(testFiles) == 0 || len(stockDependencies) != 0 {
			fail("tests-mode", "named-unit requires --stock-stdlib, --package, and selected --test-file basenames without --stdlib-dependency")
		}
	case "unit":
		if *selector == "" || len(testFiles) == 0 {
			fail("tests-mode", "unit requires --package and at least one --test-file")
		}
	case unitExamplesMode, stdoutExamplesMode:
		if *selector == "" || len(testFiles) > 0 {
			fail("tests-mode", *tests+" requires --package and no --test-file")
		}
	default:
		fail("tests-mode", "expected include, omit, unit, named-unit, unit-examples, examples, or stock-external-unit")
	}
	if *observeExamplePretrim && (*selector=="" || (*tests!=unitExamplesMode && *tests!=stdoutExamplesMode) || *stockStdlib || *officialRundir!="" || entryFile!="") {
		fail("example","raw Example observation requires one explicit local selected runnable Example graph")
	}
	if *traceSubtestCompletions && *tests != unitExamplesMode && !(*closedSharedValueUnits && *tests == "unit") {
		fail("test-subtest-completion-trace", "requires --tests unit-examples or the explicit closed shared-slice unit profile")
	}
	if len(omittedUnits) != 0 && *tests != unitExamplesMode && *tests != namedStockUnitMode {
		fail("test-selection", "--omit-unit-root requires --tests unit-examples or named-unit")
	}
	if len(omittedExamples) != 0 && *tests != unitExamplesMode {
		fail("test-selection", "--omit-example-root requires --tests unit-examples")
	}
	if *stockExternalRoot != "" && *tests != stockExternalUnitMode {
		fail(stockExternalUnitMode, "--stock-external-root requires --tests stock-external-unit")
	}
	if len(exampleNames) != 0 && *tests != stdoutExamplesMode && *tests != stockExternalUnitMode {
		fail("test-selection", "--example-root requires --tests examples")
	}
	if *testFixtures != "" && (*selector == "" || *tests == "omit") {
		fail("test-fixtures", "requires one --package and included tests")
	}
	f.Visit(func(option *flag.Flag) {
		if option.Name == "bench-replay" && (*bench <= 0 || *selector == "" || *tests != "include") {
			fail("benchmark-replay", "--bench-replay requires a positive iteration count, explicit --package and --tests include")
		}
	})
	if !*stockStdlib && len(stockDependencies) != 0 {
		fail("stdlib-graph", "--stdlib-dependency requires --stock-stdlib")
	}
	stockCapacity := *stockStdlib && *tests == unitExamplesMode && *appendProfile == heapMode && len(stockDependencies) == 0 && len(omittedExamples) == 0
	if *testByteCap && !stockCapacity && (*selector == "" || *stockStdlib ||
		!(*tests == "include" && *appendProfile == heapMode ||
			*tests == unitExamplesMode && len(omittedUnits)+len(omittedExamples) == 0 && *appendProfile == heapPureGoMode)) {
		fail("test-byte-capacity", "requires an explicit module package and either the pinned included-test heap profile or all original purego semantic tests")
	}
	if *closedWindows && (*selector == "" || *stockStdlib || *appendProfile != heapPureGoMode) {
		fail("closed-byte-windows", "requires an explicit module package and the pinned purego heap profile")
	}
	if *wholeExternalPin != "" && (*selector == "" || *tests != "omit" || *layout != "legacy" ||
		*officialRundir != "" || entryFile != "" || *stockStdlib || *appendProfile != heapMode ||
		!*wallCalendarUTC || *bench != 0 || *testByteCap || *closedWindows || *testFixtures != "" ||
		*http1Profile != "" || *hostTrig || *utcClock || *stdlibCalls) {
		fail(externalSourceFeature, "whole dependency root requires one selected offline legacy command with pinned heap and wall calendar")
	}
	var c *Compiler
	loadTests := *tests
	if *closedSharedExternal&&!*closedSharedValueUnits {
		fail(closedSharedValueUnitLoadMode,"external Example selection requires the explicit shared scalar slice unit profile")
	}
	if *closedSharedValueUnits {
		if *tests != "unit" || *selector == "" || len(testFiles) == 0 || *layout != "legacy" ||
			len(stockDependencies)+len(exampleNames)+len(omittedUnits)+len(omittedExamples) != 0 || entryFile != "" || *stockStdlib || *appendProfile != "" || *testFixtures != "" ||
			*testByteCap || *closedInit || *closedWindows || *hostTrig || *utcClock || *wallCalendarUTC ||
			*http1Profile != "" || *markerPackagePin != "" || *wholeExternalPin != "" || *stdlibCalls || *officialRundir != "" || *bench != 0 {
			fail(closedSharedValueUnitLoadMode, "requires explicit local legacy unit-file selection without another compiler profile")
		}
		checkSharedValueUnitOfflineGo()
		loadTests = closedSharedValueUnitLoadMode
	}
	if *officialRundir != "" {
		if *selector != "" || entryFile != "" || *tests != "include" || len(testFiles)+len(exampleNames)+len(omittedUnits)+len(omittedExamples) != 0 || *stockStdlib || len(stockDependencies) != 0 || *appendProfile != "" || *bench > 0 || *testFixtures != "" || *testByteCap || *closedWindows || *layout != "legacy" || *hostTrig || *utcClock || *closedInit {
			fail("official-rundir", "select only the pinned source, case, output, and postprocessing")
		}
		c = loadOfficialRundir(*src, *officialRundir)
	} else {
		pin := *wholeExternalPin
		if *markerPackagePin != "" {
			if pin != "" {
				fail(externalSourceFeature, "external source pins are mutually exclusive")
			}
			pin = *markerPackagePin
		}
		c = load(*src, *appendProfile, *selector, entryFile, loadTests, *stockStdlib, stockDependencies, *bench > 0, *testByteCap, exampleNames, omittedUnits, omittedExamples, testFiles, pin)
	}
	c.traceSubtestCompletions = *traceSubtestCompletions
	c.observeExamplePretrim = *observeExamplePretrim
	c.http1Profile = *http1Profile
	c.proveClosedByteWindows = *closedWindows
	c.allowHostTrig = *hostTrig
	c.utcClock = *utcClock
	c.wallCalendarUTCProfile = *wallCalendarUTC
	if *testByteCap {
		if stockCapacity {
			c.collectStockTestByteCapacity(*selector)
		} else {
			c.collectTestByteCapacity(*selector)
		}
	}
	if *stdlibCalls {
		c.stdlibCallAudit = &stdlibCallSiteAudit{candidates: map[token.Pos]stdlibCallSite{}}
	}
	c.benchmarkN = *bench
	if *closedSharedValueUnits {
		c.selectClosedSharedValueUnitFiles(*selector, testFiles, *closedSharedExternal)
	} else if *tests == "unit" {
		c.selectUnitFiles(*selector, testFiles)
	}
	if *testFixtures != "" {
		c.loadTestFixtures(*selector, *testFixtures)
	}
	if *layout == "readable" {
		// A closed flag plan certifies its complete command before any
		// readable-only admission; ordinary layouts keep their old path.
		c.collectNativeFlagCommand()
		c.checkReadableSurface()
		c.planReadableLayout()
	}
	if *closedInit {
		stockUnit := *stockStdlib && *tests == namedStockUnitMode
		if *selector == "" || *layout != "legacy" ||
			!stockUnit && (*stockStdlib || (*tests != "omit" && *tests != unitExamplesMode) || len(omittedUnits)+len(omittedExamples) != 0) {
			fail(closedPackageInitFeature, "requires an explicit local legacy-layout command or one original named stock unit")
		}
		c.planClosedPackageInitialization(*tests)
	} else if *layout == "legacy" && !*stockStdlib {
		c.planClosedCommandBools(*tests)
		if *tests == "omit" && *selector != "" && entryFile == "" && len(c.closedCommandBools) == 0 {
			c.planDefaultIntPackageSwaps()
			c.planOrderedScalarCommand()
			c.planPrivatePackageStrings()
			c.planClosedProjectedMethods()
			c.planEagerScalarPointerAliases()
		}
	}
	if len(crateNames) != 0 {
		c.libraryExports = make(map[string]*token.File)
		c.libraryBindings = make(map[types.Object][]string)
	}
	c.emit()
	c.checkWrappedErrorGraph()
	c.checkClosedRecordErrorGraph()
	c.checkSeededBufferWrites()
	c.checkMutableIOFields()
	if c.usesAdvancedAddress && c.usesRecordTableAddress {
		fail("unsupported", advancedStdoutFeature+" address scope excludes live record-table pointers")
	}
	c.checkDynamicByteCapacity()
	c.checkProjectedTestBytes()
	c.finishStdlibCallSites()
	if c.entryFile != nil {
		c.entryFile.checkUnchanged()
	}
	if len(crateNames) != 0 {
		c.nameLibraryCrate(crateNames)
	}
	if e := c.publish(*out, *mode); e != nil {
		fmt.Fprintln(os.Stderr, e)
		return 2
	}
	fmt.Printf("generated %d Rust counterparts\n", len(c.manifest))
	return 0
}
func (c *Compiler) bad(pos token.Pos, code, detail string) {
	p := c.fs.Position(pos)
	name := p.Filename
	if x, e := filepath.Rel(c.root, name); e == nil {
		name = filepath.ToSlash(x)
	}
	panic(Reject{code, name, p.Line, p.Column, detail})
}
func fail(code, details string) { panic(Reject{code, "", 0, 0, details}) }
func in(root, p string) bool {
	r, e := filepath.Rel(root, p)
	return e == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}
func load(src, appendProfile, selector, namedEntry, tests string, stockStdlib bool, stockDependencies []string, externalBenchmarks, pinTestByteInputs bool, exampleNames, omittedUnits, omittedExamples, testFiles []string, sourcePins ...string) *Compiler {
	includeTests := tests != "omit"
	root, e := filepath.Abs(src)
	if e != nil {
		fail("source", e.Error())
	}
	if _, e = os.Stat(filepath.Join(root, "go.mod")); e != nil {
		fail("module", "expected go.mod at source root")
	}
	pattern := "./..."
	selectedDir := ""
	if selector != "" {
		if selector != "." && (!strings.HasPrefix(selector, "./") || strings.Contains(selector, "...") || "./"+filepath.ToSlash(filepath.Clean(selector)) != selector) {
			fail("package-selector", "expected one clean module-relative directory, e.g. ./internal/foo")
		}
		var err error
		root, err = filepath.EvalSymlinks(root)
		if err != nil {
			fail("package-selector", err.Error())
		}
		selectedDir, err = filepath.EvalSymlinks(filepath.Join(root, selector))
		if err != nil || !in(root, selectedDir) {
			fail("package-selector", "selected directory must exist inside the source module")
		}
		pattern = selector
	}
	var entry *entryFileSelection
	if namedEntry != "" {
		var err error
		root, err = filepath.EvalSymlinks(root)
		if err != nil {
			fail("entry-file", err.Error())
		}
		entry = newEntryFileSelection(root, namedEntry)
		pattern, selectedDir = entry.arg, filepath.Dir(entry.path)
	}
	explicit := selector != "" || entry != nil
	c := &Compiler{root: root, entryFile: entry, workspaceOff: explicit, fs: token.NewFileSet(), pkgs: map[string]*Package{}, files: map[string][]byte{}}
	if len(sourcePins) > 1 {
		fail(externalSourceFeature, "at most one explicitly selected external source pin")
	}
	// These two checked source graphs have disjoint existing translation
	// modes. Do not infer the provider from the pin filename or content.
	if len(sourcePins) == 1 && sourcePins[0] != "" && tests == stdoutExamplesMode {
		var err error
		c.markerSource, err = prepareMarkerModuleSource(root, sourcePins[0])
		if err != nil {
			fail("closed-marker-map-source", err.Error())
		}
	}
	var externalCache string
	var opaqueExternalInput map[string][]byte
	if tests == stockExternalUnitMode {
		externalCache = c.prepareStockExternalIOUnit()
		if selector == "./bufio" {
			// Freeze original Bufio and adapter inputs before any export build.
			opaqueExternalInput = c.checkedOpaqueStockBytes(stockOpaqueBufioCorpus)
		}
	}
	var standard *stockSelection
	if stockStdlib {
		if tests == stockExternalUnitMode {
			standard = newStockSelectionWithDriver(root, selector, stockDependencies, c.stockExternalUnitDriver)
		} else {
			standard = newStockSelection(root, selector, stockDependencies)
		}
	}
	if len(sourcePins) == 1 && sourcePins[0] != "" && tests != stdoutExamplesMode {
		if tests != "omit" {
			fail(externalSourceFeature, "whole dependency pin requires omitted tests")
		}
		c.externalSource = newWholeExternalSourcePlan(root, sourcePins[0])
	}
	if standard != nil {
		c.stockArithmetic = standard.arithmetic()
		c.stockPathReturnReuse = standard.want["path"]
		if standard.want["internal/stringslite"] {
			c.stockStringliteBytes = readBytealgPinnedSource(root, stockStringlitePath, stockStringliteSHA)
		}
	}
	if c.markerSource != nil {
		c.parsedOriginalInputs = map[string][]byte{}
	}
	if pinTestByteInputs {
		c.parsedByteCapInputs = map[string][]byte{}
		for _, name := range []string{"go.mod", "go.sum"} {
			path := filepath.Join(root, name)
			raw, err := readTestByteCapInput(path)
			if err != nil {
				fail("test-byte-capacity", "could not pin "+name)
			}
			c.parsedByteCapInputs[path] = raw
		}
	}
	// The stock external and marker-source profiles already checked amd64
	// with their pinned offline Go drivers.
	if tests != stockExternalUnitMode && c.markerSource == nil {
		// One explicit supported semantics: Go machine ints are 64-bit.
		arch := exec.Command("go", "env", "GOARCH")
		arch.Dir = root
		if c.externalSource != nil {
			arch.Env = c.externalSource.env
		}
		aa, e := arch.Output()
		if e != nil || strings.TrimSpace(string(aa)) != "amd64" {
			fail("platform", "initial target requires Go amd64")
		}
	}
	args := []string{"list", "-buildvcs=false", "-deps", "-export", "-json"}
	if c.markerSource != nil {
		args = append(args, "-mod=readonly")
	}
	if appendProfile != "" {
		var receipt []byte
		var goFlag string
		c.heapClasses, receipt, goFlag, c.heapGoRoot = loadHeapProfile(root, appendProfile)
		c.heapNoInline = appendProfile == heapNoInlineMode
		c.heapProfileName = appendProfile
		c.files["go2rust-append-profile.json"] = receipt
		args = append(args, goFlag)
	}
	if selector != "" && includeTests {
		args = append(args, "-test")
	}
	if tests == stockExternalUnitMode {
		args = append(args, "-pgo=off")
	}
	var named *namedStockTests
	if tests == namedStockUnitMode {
		named = planNamedStockTests(c, standard, selectedDir, pattern, testFiles)
		c.namedStockTestMode = true
		args = append(args, named.files...)
	} else {
		args = append(args, pattern)
	}
	if !explicit {
		// Whole-module mode still loads its own test files but does
		// not ask go list for the test dependency graph. Preserve its
		// existing fallback exports. With an explicit selection, the
		// production graph (or -test graph) already contains all
		// required exports. Adding stdlib roots to -test would build
		// those packages' own unrelated tests.
		args = append(args, "fmt", "testing", "errors", "bytes", "unicode/utf8", "encoding/json", "strconv", "sort", "strings")
	}
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	if named != nil { cmd.Dir = selectedDir }
	if c.markerSource != nil {
		cmd.Env = markerModuleOfflineEnv()
	} else if c.externalSource != nil {
		cmd.Env = c.externalSource.env
	} else if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	if tests == stockExternalUnitMode {
		cmd = c.stockExternalUnitDriver(args...)
	}
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	data, e := cmd.Output()
	if e != nil {
		fail("go-build", strings.TrimSpace(errBuf.String()))
	}
	if c.parsedOriginalInputs == nil && explicit && rootSelectionMode(tests) {
		c.preparePinnedZyedidiaCapture(selectedDir, data)
	}
	if tests == closedSharedValueUnitLoadMode {
		c.parsedOriginalInputs = map[string][]byte{}
	}
	exports := map[string]string{}
	matches := 0
	variants := map[string][]GoPackage{}
	ordinary := map[string]bool{}
	listed := map[string]GoPackage{}
	var primary *Package
	dec := json.NewDecoder(bytes.NewReader(data))
	for {
		var p GoPackage
		e := dec.Decode(&p)
		if e == io.EOF {
			break
		}
		if e != nil {
			fail("go-list", e.Error())
		}
		if c.externalSource != nil {
			c.externalSource.note(p)
		}
		c.notePushSeqStockPackage(p)
		if isHexDecodeListRow(p) {
			c.hexDecodeListedPackages = append(c.hexDecodeListedPackages, p)
		}
		if isJSONV2BufferListRow(p) {
			c.jsonV2BufferPackages = append(c.jsonV2BufferPackages, p)
		}
		if p.ImportPath == "strings" || strings.HasPrefix(p.ImportPath, "strings [") || p.ForTest == "strings" {
			c.externalStringInitRows = append(c.externalStringInitRows, p)
		}
		inside := p.Dir != "" && in(root, p.Dir)
		matchesEntry := entry != nil && entry.matches(p)
		if entry != nil && !matchesEntry && (!p.DepOnly || !p.Standard || !p.Goroot || inside) {
			fail("entry-file", "only one selected main file and standard-library dependencies are supported: "+p.ImportPath)
		}
		if standard != nil && p.ForTest == "" {
			if named == nil {
				inside = standard.includes(p)
			} else {
				if p.ImportPath == named.canonical.ImportPath {
					fail("named-test-build", "named files cannot resolve themselves through the ordinary stock package import path")
				}
				inside = named.match(p)
				if inside { named.check(p, false) }
			}
		}
		if explicit {
			if includeTests {
				if _, duplicate := listed[p.ImportPath]; duplicate {
					fail("go-list", "duplicate package id: "+p.ImportPath)
				}
				listed[p.ImportPath] = p
			}
			if p.ForTest != "" {
				variants[p.ForTest] = append(variants[p.ForTest], p)
				continue
			}
			if strings.HasSuffix(p.ImportPath, ".test") && len(p.Match) == 0 && !p.DepOnly {
				continue
			}
			primaryModule := p.Module != nil && p.Module.Main && p.Module.Dir == root
			if (primaryModule || standard != nil && inside || matchesEntry) && p.Dir == selectedDir && !p.DepOnly {
				if named != nil || matchesEntry {
					matches++
				} else {
					for _, m := range p.Match {
						if m == pattern {
							matches++
						}
					}
				}
			}
			if standard == nil && inside && !primaryModule && !matchesEntry {
				fail("package-selector", "not in source module: "+p.ImportPath)
			}
		}
		if pinTestByteInputs && !inside && !p.Goroot {
			fail("test-byte-capacity", "requires a self-contained local module package graph: "+p.ImportPath)
		}
		ordinary[p.ImportPath] = true
		c.noteAuditedStdlibOrigin(&p)
		if named != nil && p.ForTest == "" && p.Standard && p.Goroot &&
			p.ImportPath == "testing" && p.Dir == filepath.Join(root, "testing") {
			for _, dependency := range p.Imports {
				c.stockTestingImportsSlices = c.stockTestingImportsSlices || dependency == "slices"
			}
		}
		if p.ImportPath == "slices" && p.ForTest == "" && p.Standard && p.Goroot {
			c.standardOrderedSlices = true
		}
		if p.ImportPath == goPCGPath && p.ForTest == "" && p.Standard && p.Goroot {
			c.standardPCG = true
		}
		if p.ImportPath == goLegacyRandPath && p.ForTest == "" && p.Standard && p.Goroot {
			c.standardLegacyRand = true
		}
		if p.ImportPath == "math" && p.ForTest == "" && p.Standard && p.Goroot {
			c.standardMathPredicates = true
		}
		if p.ForTest == "" && p.Standard && p.Goroot {
			switch p.ImportPath {
			case "time":
				c.stockWorkerTime = true
			case "log":
				c.stockClassicLog = true
			case stockBigIntPath:
				c.stockBigInt = true
			case "context":
				c.stockSignalContext = true
			case "os/signal":
				c.stockSignalOS = true
			case "os/exec":
				c.stockExecPath = true
			case "syscall":
				c.stockSignalSyscall = true
			case "log/slog":
				c.stockJSONLog = true
			case "sync":
				c.stockWorkerSync = true
				c.stockSync = true
			case "sync/atomic":
				c.stockAtomic = true
			case "embed":
				c.stockEmbed = true
			case "flag":
				c.stockNativeFlag = true
			case "bytes":
				c.stockFreshFormatBytes = true
			case "crypto/sha256":
				c.stockSHA256 = true
			case "hash/crc32":
				c.standardChecksumIEEE = true
			case "sort":
				c.standardSortFind = true
			case "fmt":
				c.standardFmtErrors = true
			case "bufio":
				c.stockScannerBufio = true
			case "io":
				c.stockRegularReadIO = true
			case "io/fs":
				c.stockDirectoryFS = true
			case "text/template":
				c.stockTextTemplate = true
			case "net/http":
				c.stockHTTP1 = true
			case "net":
				c.stockURLNet = true
			case "net/url":
				c.stockURL = true
			case "encoding/xml":
				c.stockNativeXML = true
			case "os":
				c.stockAdvancedStderr = true
				c.stockProcessOS = true
			case "iter":
				c.stockIterSeq = true
			case "regexp":
				c.stockLiteralRegexp = true
			case "strconv":
				c.standardLiteralStrconv = true
			case "math":
				c.standardLiteralMath = true
			case "path/filepath":
				c.standardLexicalFilepath = true
			case "strings":
				c.stockStringByte = true
			case "errors":
				c.standardErrorQueries = true
			case base64Path:
				c.stockBase64 = true
			}
		}
		if p.ImportPath == "unicode" && p.ForTest == "" && p.Standard && p.Goroot {
			c.opaqueStandardUnicode = &p
		}
		if p.Export != "" {
			exports[p.ImportPath] = p.Export
		}
		if m := c.markerSource; m != nil && p.ImportPath == m.pin.Package {
			q, err := m.materialize(c.fs, p)
			if inside || err != nil {
				fail("closed-marker-map-source", fmt.Sprintf("external package not authentically materialized: %v", err))
			}
			c.pkgs[p.ImportPath] = q
			continue
		}
		if inside {
			// In selected-package mode Go loads only the selected package's
			// tests. A dependency's own test imports aren't in that graph.
			if explicit && (p.Dir != selectedDir || !includeTests) {
				p.IgnoredGoFiles = append(p.IgnoredGoFiles, p.TestGoFiles...)
				p.IgnoredGoFiles = append(p.IgnoredGoFiles, p.XTestGoFiles...)
				p.TestGoFiles, p.XTestGoFiles = nil, nil
			}
			if tests == stockExternalUnitMode && selector == "./math" && p.ImportPath == "math" {
				// The checked opaque archive owns original math assembly.
				// Do not parse or admit assembly into source translation.
				if p.Dir != selectedDir || p.DepOnly || !p.Standard || !p.Goroot {
					fail(stockExternalUnitMode, "expected the original stock math archive owner")
				}
				primary = &Package{GoPackage: p}
				c.pkgs[p.ImportPath] = primary
				continue
			}
			if tests == stockExternalUnitMode && selector == "./strings" && p.ImportPath == "strings" {
				if p.Dir != selectedDir || p.DepOnly || !p.Standard || !p.Goroot {
					fail(stockExternalUnitMode, "expected the original stock strings archive owner")
				}
				primary = &Package{GoPackage: p}
				c.pkgs[p.ImportPath] = primary
				continue
			}
			if len(p.CgoFiles)+len(p.SFiles) > 0 {
				fail("package-surface", p.ImportPath+": cgo and assembly are outside this slice")
			}
			if len(p.XTestGoFiles) > 0 && (selector == "" || (tests != "include" && tests != stockExternalUnitMode && tests != closedSharedValueUnitLoadMode && !rootSelectionMode(tests)) || p.Dir != selectedDir || p.Name == "main") {
				fail("package-surface", p.ImportPath+": external tests require an explicitly selected library in --tests include mode or --tests unit-examples mode or --tests examples mode")
			}
			c.stockArithmetic.checkProductionFiles(p)
			q := &Package{GoPackage: p}
			for _, name := range append(append([]string{}, p.GoFiles...), p.TestGoFiles...) {
				a, e := c.parseGoFile(filepath.Join(p.Dir, name))
				if e != nil {
					fail("go-source", e.Error())
				}
				q.Files = append(q.Files, a)
			}
			c.pkgs[p.ImportPath] = q
			if explicit && p.Dir == selectedDir && !p.DepOnly {
				primary = q
			}
		}
	}
	if entry != nil {
		if matches != 1 || len(c.pkgs) != 1 || primary == nil {
			fail("entry-file", "Go metadata does not match the selected command file")
		}
		entry.checkUnchanged()
	}
	if selector != "" && matches != 1 {
		fail("package-selector", "expected exactly one package in source module")
	}
	if len(c.pkgs) == 0 {
		fail("module", "no Go packages selected")
	}
	if tests == stockExternalUnitMode {
		if selector == "./math" {
			return c.loadStockExternalMathUnit(primary, listed, exampleNames[0], externalCache)
		}
		if selector == "./strings" {
			return c.loadStockExternalStringsUnit(primary, listed, exampleNames[0], externalCache)
		}
		if selector == "./bufio" {
			return c.loadStockExternalBufioUnit(primary, listed, exampleNames[0], externalCache, opaqueExternalInput)
		}
		return c.loadStockExternalIOUnit(primary, listed, exampleNames[0], externalCache)
	}
	if primary != nil && primary.Name != "main" && len(primary.GoFiles) > 0 && standard == nil && entry == nil {
		c.selectedLibrary = primary
	}
	external := c.addExternalTests(primary, variants, ordinary, listed, standard != nil)
	if c.markerSource != nil && (c.markerSource.owned == nil || external == nil) {
		fail("closed-marker-map-source", "expected one authentic ordinary dependency and external Example package")
	}
	if c.externalSource != nil {
		c.externalSource.materialize(c, primary)
	}
	c.requireMaterializedAliases()
	c.ext = importer.ForCompiler(c.fs, "gc", func(path string) (io.ReadCloser, error) {
		if c.externalSource != nil && c.pkgs[path] != nil {
			return nil, fmt.Errorf("selected source package cannot use Go export data")
		}
		if f := exports[path]; f != "" {
			return os.Open(f)
		}
		return nil, fmt.Errorf("missing compiler export for %s", path)
	})
	for _, k := range c.keys() {
		if _, e := c.Import(k); e != nil {
			fail("go-types", e.Error())
		}
	}
	if c.externalSource != nil {
		c.externalSource.retain(c)
	}
	if entry != nil {
		if _, ok := primary.Type.Scope().Lookup("main").(*types.Func); !ok {
			fail("entry-file", "selected command must define func main")
		}
	}
	if named != nil {
		named.finish(c, primary, variants)
	} else if standard != nil {
		standard.finish(c, primary)
	}
	c.bindStockArithmetic()
	if tests == closedSharedValueUnitLoadMode {
		c.sharedValueUnitGoList = listed
	}
	if rootSelectionMode(tests) {
		c.selectTestRoots(primary, external, tests, exampleNames, omittedUnits, omittedExamples, listed)
		c.planStockTestShuffle(primary, tests, listed)
	}
	if tests == stdoutExamplesMode {
		c.stdoutExampleSelection = true
		c.localEnvDormant = collectLocalEnvDormantOrigins(primary, listed)
		// Verify the actual opaque standard dependency. Keeping the
		// original import metadata is what preserves the Go graph.
		if f := listed["fmt"]; f.Standard && f.Goroot {
			for _, dep := range f.Imports {
				if dep == "os" {
					c.exampleFmtImportsOS = true
				}
			}
		}
	}
	if external != nil {
		c.checkExternalTests(external, externalBenchmarks, rootSelectionMode(tests))
		c.checkRebuiltFmtCalls(external)
	}
	if external != nil || rootSelectionMode(tests) || tests == closedSharedValueUnitLoadMode || externalBenchmarks && primary != nil && primary.Name == "main" && len(primary.GoFiles) == 0 {
		if (tests == unitExamplesMode || externalBenchmarks) && external == nil && primary != nil && primary.Name == "main" &&
			len(primary.GoFiles) == 0 && len(primary.TestGoFiles) > 0 && primary.Type.Scope().Lookup("main") == nil {
			// Root selection or explicit fixed-count replay retained the
			// real tests. This package has no ordinary command source, so emit
			// only Rust's library test harness, not a fabricated entry point.
			c.testOnlyCommand = primary
			c.markTestOnly(nil)
		} else {
			c.markTestOnly(primary)
		}
	}
	return c
}
func (c *Compiler) parseGoFile(path string) (*ast.File, error) {
	if e := c.entryFile; e != nil && path == e.path {
		return parser.ParseFile(c.fs, path, e.raw, parser.ParseComments|parser.SkipObjectResolution)
	}
	if raw := c.stockStringliteSource(path); raw != nil {
		return parser.ParseFile(c.fs, path, raw, parser.ParseComments|parser.SkipObjectResolution)
	}
	if c.stockArithmetic != nil {
		if raw, ok := c.stockArithmetic.packageSource[path]; ok {
			return parser.ParseFile(c.fs, path, raw, parser.ParseComments|parser.SkipObjectResolution)
		}
	}
	if c.requiresStrictOriginalInput(path) {
		raw, err := c.captureParsedOriginalSource(path)
		if err != nil {
			return nil, err
		}
		// A selected donor's strict parser input can also belong to the
		// explicit byte-capacity proof. Both receipts name these very
		// same bytes; do not read the physical file again.
		if err := c.recordParsedByteCapInput(path,raw); err != nil {
			return nil,err
		}
		return parser.ParseFile(c.fs, path, raw, parser.ParseComments|parser.SkipObjectResolution)
	}
	if c.wantsOrdinaryOriginalCapture(path) && c.parsedByteCapInputs == nil {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		c.parsedOrdinaryOriginalInputs[path] = raw
		return parser.ParseFile(c.fs, path, raw, parser.ParseComments|parser.SkipObjectResolution)
	}
	if c.parsedByteCapInputs == nil {
		return parser.ParseFile(c.fs, path, nil, parser.ParseComments|parser.SkipObjectResolution)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if err := c.recordParsedByteCapInput(path,raw); err != nil {
		return nil,err
	}
	return parser.ParseFile(c.fs, path, raw, parser.ParseComments|parser.SkipObjectResolution)
}

func (c *Compiler) recordParsedByteCapInput(path string, raw []byte) error {
	if c.parsedByteCapInputs == nil {
		return nil
	}
	if old, exists := c.parsedByteCapInputs[path]; exists && !bytes.Equal(old, raw) {
		return fmt.Errorf("pinned file changed between Go parses: %s", path)
	}
	c.parsedByteCapInputs[path] = raw
	return nil
}

func (c *Compiler) Import(path string) (*types.Package, error) {
	p := c.pkgs[path]
	if p == nil {
		return c.ext.Import(path)
	}
	if p.State == 2 {
		return p.Type, nil
	}
	if p.State != 0 {
		return nil, fmt.Errorf("import cycle: %s", path)
	}
	p.State = 1
	p.Info = &types.Info{Instances: map[*ast.Ident]types.Instance{}, Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}, Implicits: map[ast.Node]types.Object{}}
	cfg := types.Config{Importer: c.sourceImporter(p), Sizes: types.SizesFor("gc", "amd64")}
	if c.markerSource != nil {
		lang := p.Module
		if (lang == nil || lang.GoVersion == "") && p.externalOwner != nil {
			lang = p.externalOwner.Module
		}
		if lang != nil && lang.GoVersion != "" {
			cfg.GoVersion = "go" + lang.GoVersion
		}
	} else if s := c.externalSource; s != nil && s.whole != nil {
		cfg.GoVersion = s.wholeSourceLanguage(p)
		p.Info.FileVersions = map[*ast.File]string{}
	}
	t, e := cfg.Check(path, c.fs, p.Files, p.Info)
	if e != nil {
		return nil, e
	}
	p.Type = t
	p.State = 2
	return t, nil
}
func (c *Compiler) keys() []string {
	ks := make([]string, 0, len(c.pkgs))
	for k := range c.pkgs {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
func rnd(s string) string         { d := sha256.Sum256([]byte(s)); return hex.EncodeToString(d[:8]) }
func packageName(s string) string { return "p_" + rnd(s) }
func name(s string) string {
	ascii := true
	for _, b := range []byte(s) {
		if !(b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_') {
			ascii = false
			break
		}
	}
	if ascii {
		return "g_" + s
	}
	return "u_" + hex.EncodeToString([]byte(s))
}
func quote(s string) string {
	if !utf8.ValidString(s) {
		panic("unexpected invalid UTF-8")
	}
	var b strings.Builder
	b.WriteString("\"")
	for _, r := range s {
		switch r {
		case '\n':
			b.WriteString("\\n")
		case '\r':
			b.WriteString("\\r")
		case '\t':
			b.WriteString("\\t")
		case '\\':
			b.WriteString("\\\\")
		case '"':
			b.WriteString("\\\"")
		default:
			if r < 32 || r == 127 {
				fmt.Fprintf(&b, "\\u{%x}", r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteString("\"")
	return b.String()
}

type Emitter struct {
	closedEncoderPreviewWriter *types.Var
	scannerDelimiters *scannerDelimiterPlan
	valueArrayNewHandles map[*types.Var]bool
	valueArrayNewSites map[*ast.CallExpr]bool
	boundedSelfCall *ast.CallExpr
	boundedSelfSpec *genericSpec
	rustSource *token.File
	shortCalls *readableShortCalls
	recursiveAnyClosureBody bool
	closedScalarSwitches *closedScalarSwitchPlan
	ordinaryAnyGuardedAssertion *ast.TypeAssertExpr
	namedSliceLengthBuiltin *ast.CallExpr
	pathDotReturn *ast.ReturnStmt
	pathDotParam *types.Var
	checkedPointerValueMethods bool
	mutableRecordEmission bool
	mutableScalarFieldEmission bool
	pureCursor *pureByteCursor
	borrowedByteLeaf *borrowedByteLeafRange

	byteFillLoop *ast.RangeStmt
	byteRangeCounts map[*ast.RangeStmt]byteRangeCount
	stringMismatchRanges map[*ast.RangeStmt]stringMismatchRange
	byteLoopMoves map[*ast.CallExpr]*types.Var
	terminalByteAppend *terminalByteAppendPlan
	terminalByteForward *terminalByteForward
	terminalWordAppend map[*ast.CallExpr]*types.Var
	receiverEndianReads map[*ast.CallExpr]receiverEndianWindow
	receiverRemainingReads map[*ast.BinaryExpr]receiverEndianWindow
	receiverByteIndexReads map[*ast.IndexExpr]receiverEndianWindow
	localRuneHeaderMoves map[*ast.CallExpr]*types.Var
	endianTemps *endianTempPlan
	localMarks *localBoolMarks
	localRows *privateIntRows
	privateAdjacentRows map[*ast.ForStmt]*privateAdjacentRow
	privateAdjacentReads map[*ast.IndexExpr]string
	localRuneVectors *privateRuneVectors
	localStringSplits *privateStringSplits
	borrowedByteRead *borrowedByteLeaf
	stringRangeIndex *types.Var
	stableStringIndexes map[*ast.IndexExpr]*types.Var
	shadowedWordGlobals  map[*types.Var]bool
	externalFixtureIndex *types.Var
	externalFixtureEmpty map[ast.Expr]bool

	typedRecover     *typedRecoverPlan
	staticDefers     bool
	exampleStreamClosePlan *exampleStreamClosePlan
	benchmark        *types.Var
	example          bool
	recursiveLocal   *recursiveLocal
	recursiveBorrow  map[types.Object]string
	recursiveResume  string
	skipPanicOrder   bool
	ownedBuffers     map[*types.Var]bool
	ownedBufferCalls map[*ast.CallExpr]ownedBufferCall
	arraySlots                map[*types.Var]bool
	fixedFloatMatrixBody       *ast.BlockStmt
	fixedFloatMatrixSignature  *types.Signature
	fixedFloatMatrixIndices    map[*types.Var]bool
	localEmptyRecords *localEmptyRecordArrays
	ownedLexicalRecords *lexicalOwnedRecordPlan
	lexicalIntegerTypes map[*types.Named]bool
	recordArrayReads map[*ast.IndexExpr]*types.Var
	closures         map[*types.Var]*ast.FuncLit
	closedLocalCallableSlots *closedLocalCallableSlots
	liveStoredClosureInputs map[*types.Var][]*types.Var
	immediateFreshInterfaceCalls map[*ast.CallExpr]*freshInterfaceIIFECall
	effectfulByteCase *effectfulByteCaseIIFE
	formatReporters  map[*types.Var]formatReporter
	scopedHashes     *scopedHashPlan
	slots            map[*types.Var]bool
	c                *Compiler
	p                *Package
	test             bool
	emissionTestOnly bool
	callbackRangeUnit bool
	localConstStringRows bool
	testHandles      map[*types.Var]bool
	rectangularOrder *preparedRectangularSharedChecker // local ordered-root preflight only
	testContext      string
	useTestCell      bool
	readableTestRoot *readableTestRoot
	testCallbacks    map[*types.Var]int
	testPacket       *testPacket
	loopExit         string
	loopNext         string
	loopLabels       *loopLabelTarget
	localSwitchRestart *localSwitchRestart
	activeSwitchRestart bool
	forwardLocalLabels *forwardLocalLabels
	activeForwardLocalLabels bool
	namedErrorDefer *namedErrorDeferPlan
	namedErrorResultSlots map[*types.Var]string
	lexicalGoto      *lexicalGotoBinding
	forLabelUses     *forLabelUse
	naked            string
	genericActual    map[*types.TypeParam]types.Type
	genericName      string
	mapKeysDecl      *closedGenericMapKeysDecl
	mapKeysChild     *genericSpec
	abiPlan          *abiSizePlan

	safeByteRangeReads    map[*ast.IndexExpr]bool
	guardedByteSuffixes   map[*ast.SliceExpr]bool
	guardedEndianSlices   map[*ast.SliceExpr]bool
	guardedEndianIndexes  map[*ast.IndexExpr]bool
	guardedEndianCalls    map[*ast.CallExpr]bool
	countedIntScalarCalls map[*ast.CallExpr]bool
	reflectMetadataBody   *readOnlyReflectFunction
}

func (e Emitter) production() bool {
	return !e.test && !e.emissionTestOnly && !e.c.testOnly[e.p.ImportPath]
}

func (e Emitter) reject(n ast.Node, detail string) { e.c.bad(n.Pos(), "unsupported", detail) }
func (e Emitter) nominalScalar(t types.Type) *types.Named {
	if e.c.stockDurationGraph() {
		if v := stockDurationType(t); v != nil { return v }
	}
	v, ok := t.(*types.Named)
	if !ok || v.TypeParams().Len() != 0 {
		return nil
	}
	if e.lexicalIntegerTypes[v] {
		return v
	}
	o := v.Obj()
	if o.Pkg() == nil || o.Parent() != o.Pkg().Scope() || e.c.pkgs[o.Pkg().Path()] == nil {
		return nil
	}
	if _, ok := v.Underlying().(*types.Basic); !ok {
		return nil
	}
	return v
}
func scalarMethodName(v *types.Named, s string) string {
	return "_g_scalar_" + hex.EncodeToString([]byte(v.Obj().Name())) + "_" + hex.EncodeToString([]byte(s))
}
func (e Emitter) basic(t types.Type, n ast.Node) string {
	t = e.wallStockInteger(e.actualType(t))
	// The joined ordinary binary32 payload accepts exact aliases, not
	// defined numeric types. Keep native reads on its existing f32 path.
	if alias, ok := t.(*types.Alias); ok && e.c != nil && e.p != nil && e.ordinaryAnyCollections() &&
		e.c.ordinaryAnyPayloadRoles(e.p.Type).tag(alias) == "Float32" {
		t = types.Unalias(alias)
	}
	if b := e.directFixedIntegerAlias(t); b != nil {
		t = b
	}
	if v := e.nominalScalar(t); v != nil {
		t = v.Underlying()
	}

	b, ok := t.(*types.Basic)
	if !ok {
		e.reject(n, "non-scalar or named type: "+types.TypeString(t, nil))
	}
	switch b.Kind() {
	case types.Int, types.Int64, types.UntypedInt:
		return "i64"
	case types.Int32, types.UntypedRune:
		return "i32"
	case types.Int16:
		return "i16"
	case types.Int8:
		return "i8"
	case types.Uint, types.Uint64:
		return "u64"
	case types.Uintptr:
		// The loader checks GOARCH=amd64. Numeric uintptr is a 64-bit
		// integer, not a Rust pointer or an unsafe conversion. Do not
		// let a type discovered only in emission bypass the order guard.
		if !e.c.numericUintptrOrder && !e.c.byteIndexedGenericOrder {
			e.reject(n, "numeric uintptr requires prechecked operand order")
		}
		return "u64"
	case types.Uint32:
		return "u32"
	case types.Uint16:
		return "u16"
	case types.Uint8:
		return "u8"
	case types.Float32:
		if e.genericName != "" {
			e.reject(n, "generic binary32 specialization is not lowered")
		}
		e.markFloat()
		e.c.usesFloat32 = true
		return "f32"
	case types.Float64, types.UntypedFloat:
		e.markFloat()
		return "f64"
	case types.Bool, types.UntypedBool:
		return "bool"
	case types.String, types.UntypedString:
		return "crate::go_string::Str"
	}
	e.reject(n, "unsupported scalar type: "+b.Name())
	return ""
}
func (e Emitter) object(o types.Object, s string) string {
	if v, ok := o.(*types.Var); ok {
		if slot := e.namedErrorResultSlots[v]; slot != "" {
			return slot
		}
	}
	if e.pureCursor != nil && e.pureCursor.v == o {
		return "_g_byte_cursor"
	}
	if e.externalFixtureIndex != nil && o == e.externalFixtureIndex {
		return externalFixtureIndexName
	}
	if capture := e.recursiveBorrow[o]; capture != "" {
		return "(*" + capture + ")"
	}
	if e.typedRecover != nil {
		if v, ok := o.(*types.Var); ok {
			if slot := e.typedRecover.slots[v]; slot != "" {
				return slot
			}
		}
	}
	if o != nil && o.Pkg() != nil && o.Parent() == o.Pkg().Scope() {
		if _, ok := e.c.pkgs[o.Pkg().Path()]; !ok {
			panic("unexpected external object")
		}
		if e.c.rustLayout != nil && e.rustSource != nil && e.c.fs.File(o.Pos()) == e.rustSource {
			return e.c.readableName(o,s)
		}
		return "crate::" + e.c.layoutPackageMember(o.Pkg().Path(),o,s)
	}
	return e.c.readableName(o,s)
}
func (e Emitter) sliceType(t types.Type, n ast.Node) *types.Slice {
	if t == nil {
		return nil
	}
	if v := e.nominalSlice(t); v != nil {
		t = v.Underlying()
	}
	q, ok := t.(*types.Slice)
	if !ok {
		return nil
	}
	if _, nested := q.Elem().(*types.Slice); nested {
		e.sliceType(q.Elem(), n)
	} else if e.eagerStartupSlice(q) {
		// Each element is an existing Ptr handle of a checked startup
		// record. The ordinary Slice header still owns the visible view.
	} else if e.localConstStringRows && constStringArrayRows(q) != nil {
		// Preflight restricts these value arrays to unaliased literal test tables.
	} else if e.ordinaryAnyCollections() && ordinaryAnyCollectionTag(q) == "Array" {
		// The element is the checked recursive value, not a Go basic.
	} else if e.retainedOption(q.Elem()) != nil {
		// A slice copy retains the existing option handles; it does not invoke them.
	} else if record := e.sliceRecord(q.Elem(), n); record != nil {
		for i := 0; i < record.NumFields() && !e.c.usesByteSliceRecords; i++ {
			e.c.usesByteSliceRecords = goBytes(types.Unalias(record.Field(i).Type()))
		}
	} else {
		e.basic(q.Elem(), n)
	}
	e.c.usesSlice = true
	return q
}
func (e Emitter) index(x ast.Expr) string {
	t := e.basic(e.p.Info.TypeOf(x), x)
	if t[0] != 'i' && t[0] != 'u' {
		e.reject(x, "non-integer index")
	}
	return "usize::try_from(" + e.eval(x, nil) + ").expect(\"slice bound out of range\")"
}
func (e Emitter) bound(x ast.Expr) string {
	if x == nil {
		return "None"
	}
	return "Some(" + e.index(x) + ")"
}
func (e Emitter) arrayType(t types.Type, n ast.Node) *types.Array {
	if a, ok := t.(*types.Array); ok {
		if e.localEmptyRecords != nil && e.localEmptyRecords.shape[n] && emptyRecordArray(t) != nil {
			return a
		}
		if fixedIntArrayRank(a) > 1 {
			return a
		}
		if _, row := fixedFloatMatrix(a); row != nil {
			e.markFloat()
			return a
		}
		if e.plainNamedValueRecord(a.Elem()) {
			e.c.usesValueRecordPaths = true
		} else {
			e.basic(a.Elem(), n)
		}
		return a
	}
	return nil
}
func (e Emitter) zero(t types.Type, n ast.Node) string {
	if e.linkedIntListType(t) {
		return linkedIntListRustType + "::default()"
	}
	if a := e.arrayType(t, n); a != nil {
		if e.localEmptyRecords != nil && e.localEmptyRecords.shape[n] && emptyRecordArray(t) != nil {
			return fmt.Sprintf("[(); %d]", a.Len())
		}
		if fixedIntArrayRank(a) > 1 {
			return "std::array::from_fn(|_| " + e.zero(a.Elem(), n) + ")"
		}
		if _, row := fixedFloatMatrix(a); row != nil {
			return "std::array::from_fn(|_| " + e.zero(row, n) + ")"
		}
		return "std::array::from_fn(|_| Default::default())"
	}
	return "Default::default()"
}
func (e Emitter) shift(op token.Token, a string, count ast.Expr, valueType types.Type, n ast.Node) string {
	t := e.basic(valueType, n)
	if !strings.HasPrefix(t, "i") && !strings.HasPrefix(t, "u") {
		e.reject(n, "unsupported shift value")
	}
	return scalarShiftWithCount(op, t, a, e.shiftCountOperand(count))
}
func (e Emitter) shiftCountOperand(count ast.Expr) string {
	typ := e.p.Info.TypeOf(count)
	if b, ok := typ.(*types.Basic); ok && b.Info()&types.IsUntyped != 0 {
		typ = types.Typ[types.Uint64]
	}
	return e.eval(count, typ)
}
func scalarShiftWithCount(op token.Token, t, a, rhs string) string {
	m, over := "wrapping_shl", "0"+t
	if op == token.SHR || op == token.SHR_ASSIGN {
		m = "wrapping_shr"
		if t[0] == 'i' {
			over = "_gsval >> (" + t + "::BITS - 1)"
		}
	}
	return "{ let _gsval: " + t + " = " + a + "; let _gscount = u64::try_from(" + rhs + ").expect(\"negative shift\"); if _gscount >= " + t + "::BITS as u64 { " + over + " } else { _gsval." + m + "(_gscount as u32) } }"
}

const rustError = "Option<std::rc::Rc<crate::go_string::Str>>"

func goError(t types.Type) bool {
	return t != nil && types.Identical(types.Unalias(t), types.Universe.Lookup("error").Type())
}
func (e Emitter) nilLiteral(x ast.Expr) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	_, ok = e.p.Info.ObjectOf(id).(*types.Nil)
	return ok
}
func goStr(t types.Type) bool {
	if t == nil {
		return false
	}
	if b, ok := t.Underlying().(*types.Basic); ok {
		return b.Info()&types.IsString != 0
	}
	return false
}
func goBytes(t types.Type) bool {
	if x, ok := t.(*types.Slice); ok {
		return types.Identical(x.Elem(), types.Typ[types.Byte])
	}
	return false
}
func (e Emitter) valueType(t types.Type, n ast.Node) string {
	t = e.actualType(t)
	if code := e.stockBufioLineFixtureType(t); code != "" {
		return code
	}
	if code := e.sharedSliceRecordType(t); code != "" {
		return code
	}
	if code := e.c.stockExternalStrings.rustValueType(e, t); code != "" {
		return code
	}
	if metadata := e.readOnlyReflectValueType(t); metadata != "" {
		return metadata
	}
	if native := e.liveLogicalValueType(t); native != "" {
		return native
	}
	if value := e.closedUTCValueType(t); value != "" {
		return value
	}
	if code := e.wallStockValueType(t); code != "" {
		return code
	}
	if code := e.wallFixtureValueType(t); code != "" {
		return code
	}
	if t := e.closedEncoderWriterRustType(t); t != "" {
		return t
	}
	if e.c != nil {
		if !e.test && e.c.closedPackageInit != nil {
			if native := e.c.nativeBigInt.rustPointer(e.p, t); native != "" {
				e.c.usesPtr, e.c.usesNativeBigInt = true, true
				return native
			}
		}
		if e.c.nativeCommandContext.kind(t) {
			return "crate::go_native_context::Context"
		}
		if k := e.c.localContext.kind(t); k != "" {
			return "crate::go_context::" + k
		}
	}
	if e.recursiveAnyType(t) {
		return recursiveScalarAnyRustType
	}
	if e.ordinaryAnyType(t) {
		return ordinaryAnyRustType
	}
	if e.ownedPullType(t) {
		return ordinaryOwnedPullRustType
	}
	if e.ordinaryJSONNumber(t) {
		return ordinaryJSONNumberRustType
	}
	if e.linkedIntListType(t) {
		return linkedIntListRustType
	}
	if r := e.concreteMutableRecord(t, n); r != nil {
		return "crate::" + packageName(r.Package) + "::" + r.Symbol
	}
	if q := e.retainedOption(t); q != nil {
		return e.object(q.option.Obj(), q.option.Obj().Name())
	}
	if e.retainedCallback(t) {
		return ordinaryRetainedCallbackRustType
	}
	if rt := e.retainedNumericType(t); rt != "" {
		return rt
	}
	if rt := e.retainedArityType(t); rt != "" {
		return rt
	}
	if e.ownedEnvCallbackType(t) {
		return ordinaryRetainedStringsRustType
	}
	if f, _ := e.functionHandle(t); f != nil {
		path := e.object(f.Obj(), f.Obj().Name())
		if f.TypeArgs().Len() == 1 {
			return path + "<" + e.valueType(f.TypeArgs().At(0), n) + ">"
		}
		return path
	}
	if r := e.plainRecordAlias(t); r != nil {
		t = r
	}
	if r := e.concreteRecord(t, n); r != nil {
		return "crate::" + packageName(r.Package) + "::" + r.Symbol
	}
	if kind := e.readerKind(t); kind != noReader {
		e.markStreamIO(kind)
		return "crate::go_io::" + string(kind)
	}
	if a := fixedArrayPointer(t); a != nil {
		return e.arrayPointerType(a, n)
	}
	if p := e.scalarIface(t); p != nil {
		return p.rustType()
	}
	if r:=e.recursivePointer(t);r!=nil{return "crate::go_recursive_record::RecursivePtr<"+e.object(r.named.Obj(),r.named.Obj().Name())+">"}
	if e.recursiveRecord(t)!=nil{e.reject(n,"recursive records require pointer storage (not by-value escape)")}
	if el := e.slotPointerElem(t); el != nil {
		e.c.usesPtr = true
		e.c.usesScalarPointers = e.c.usesScalarPointers || scalarPointerElem(t) != nil
		e.c.usesIntSliceHeaderPointer = e.c.usesIntSliceHeaderPointer || intSlicePointerElem(t) != nil
		return "crate::go_ptr::Ptr<" + e.valueType(el, n) + ">"
	}
	if m := e.mapType(t, n); m != nil {
		if plainBinary64Map(m) != nil {
			return "crate::go_map::Binary64Map<" + e.valueType(m.Elem(), n) + ">"
		}
		return "crate::go_map::Map<" + e.basic(m.Key(), n) + ", " + e.valueType(m.Elem(), n) + ">"
	}
	if goError(t) {
		return e.errorType()
	}
	if a := e.arrayType(t, n); a != nil {
		if e.localEmptyRecords != nil && e.localEmptyRecords.shape[n] && emptyRecordArray(t) != nil {
			return fmt.Sprintf("[(); %d]", a.Len())
		}
		return fmt.Sprintf("[%s; %d]", e.valueType(a.Elem(), n), a.Len())
	}
	if r, ok := t.(*types.Struct); ok {
		return e.anonRecord(r, n)
	}
	if q := e.lexicalOwnedRecord(t); q != nil {
		return q.name
	}
	if local, _ := e.localTestRecord(t); local != nil {
		return localTestRecordName(local)
	}
	if v := e.nominalSlice(t); v != nil {
		e.sliceType(t, n)
		return e.object(v.Obj(), v.Obj().Name())
	}
	if q := e.sliceType(t, n); q != nil {
		return "crate::go_slice::Slice<" + e.valueType(q.Elem(), n) + ">"
	}

	if v, ok := t.(*types.Named); ok {
		o := v.Obj()
		if _, ok := v.Underlying().(*types.Struct); ok && o.Pkg() != nil &&
			e.c.pkgs[o.Pkg().Path()] != nil && o.Parent() == o.Pkg().Scope() && v.TypeParams().Len() == 0 {
			return e.object(o, o.Name())
		}
	}
	return e.basic(t, n)
}
func (e Emitter) readValue(t types.Type, n ast.Node, v string) string {
	r := e.valueType(t, n)
	local, _ := e.localTestRecord(t)
	if local != nil || e.lexicalOwnedRecord(t) != nil || r == "String" || r == e.errorType() || strings.HasPrefix(r, "crate::") || strings.HasPrefix(r, "[") {
		return "(" + v + ").clone()"
	}
	return v
}
func (e Emitter) field(n *ast.SelectorExpr) {
	sel := e.p.Info.Selections[n]
	if sel == nil || sel.Kind() != types.FieldVal || sel.Indirect() || len(sel.Index()) != 1 {
		e.reject(n, "only direct value struct fields")
	}
	if _, ok := e.p.Info.TypeOf(n.X).Underlying().(*types.Struct); !ok {
		e.reject(n, "only direct value struct fields")
	}
}
func (e Emitter) structDecl(a *ast.TypeSpec) string {
	if code := e.embeddedBuilderDecl(a); code != "" {
		return code
	}
	if out := e.ownedPullDecl(a); out != "" {
		return out
	}
	if n := e.c.eagerStartupRecordDecl(e.p.Info.Defs[a.Name]); n != nil {
		if e.recursiveRecord(n) != nil {
			e.reject(a, "checked eager record conflicts with an existing recursive representation")
		}
		return e.emitEagerLiteralRecordType(n, a)
	}
	if decl := e.closedBinaryNamedDecl(a); decl != "" {
		return decl
	}
	if decl := e.closedBoxDecl(a); decl != "" {
		return decl
	}
	if body := e.closedMethodRecordDecl(a); body!="" {return body}
	if a.Assign.IsValid() {
		t := e.p.Info.Defs[a.Name].Type()
		if e.recursiveRecord(t) != nil || e.recursivePointer(t) != nil {
			e.reject(a, "aliases into same-type recursive record graphs are not lowered")
		}
	}
	if r:=e.recursiveRecord(e.p.Info.Defs[a.Name].Type());r!=nil{return e.recursiveRecordRust(a,r)}
	if decl := e.retainedOptionTypeDecl(e.p.Info.Defs[a.Name].Type(), a); decl != "" {
		return decl
	}
	if f, sig := e.functionHandle(e.p.Info.Defs[a.Name].Type()); f != nil {
		return fmt.Sprintf("#[allow(non_camel_case_types)]\npub type %s = Option<fn(%s) -> %s>;\n", name(a.Name.Name), e.valueType(sig.Params().At(0).Type(), a), e.valueType(sig.Results().At(0).Type(), a))
	}

	if a.TypeParams != nil {
		e.reject(a, "type alias or generic type")
	}
	if a.Assign.IsValid() {
		if e.stringBuilderAlias(e.p.Info.Defs[a.Name].Type()) {
			return e.stringBuilderAliasDecl(a)
		}
		return e.plainRecordAliasDecl(a)
	}
	if v := e.nominalMap(e.p.Info.Defs[a.Name].Type()); v != nil {
		return "#[allow(non_camel_case_types)]\npub type " + name(a.Name.Name) + " = " + e.valueType(v.Underlying(), a) + ";\n"
	}
	if p := e.scalarIface(e.p.Info.Defs[a.Name].Type()); p != nil {
		return "#[allow(non_camel_case_types)]\npub type " + name(a.Name.Name) + " = " + p.rustType() + ";\n"
	}
	if t := e.p.Info.Defs[a.Name].Type(); e.nominalScalar(t) != nil {
		return "#[allow(non_camel_case_types)]\npub type " + name(a.Name.Name) + " = " + e.basic(t, a) + ";\n"
	}
	vis := "pub"
	if e.c.privateRecordType(e.p.Info.Defs[a.Name].Type()) {
		vis = "pub(crate)"
	}
	if v := e.nominalSlice(e.p.Info.Defs[a.Name].Type()); v != nil {
		return "#[allow(non_camel_case_types)]\n" + vis + " type " + name(a.Name.Name) + " = " + e.valueType(v.Underlying(), a) + ";\n"
	}
	node, ok := a.Type.(*ast.StructType)
	if !ok {
		e.reject(a, "type declaration is not a struct")
	}
	var b strings.Builder
	de := "Clone, Debug, Default"
	record := e.p.Info.Defs[a.Name].Type()
	if e.c.numericWordRecord(record) {
		// Only declarations actually emitted tighten the capacity guard.
		e.c.usesNumericWordRecord = true
	}
	hasIO := e.recordHasIO(record)
	if hasIO || e.retainedCallbackRecord(record) {
		de = "Clone, Default"
	}
	if types.Comparable(record) && !containsErrorField(record) && !hasIO &&
		!e.ordinaryWordRecordOwner(record) && !e.ownedPullPlan().recordCarriesPull(record) {
		de += ", PartialEq"
		if !hasFloatField(e.p.Info.Defs[a.Name].Type()) {
			de += ", Eq"
		}
	}
	fmt.Fprintf(&b, "#[derive(%s)]\n%s struct %s {\n", de, vis, name(a.Name.Name))
	for _, f := range node.Fields.List {
		if e.liveLogicalLineField(f) {
			fmt.Fprintf(&b, "%s %s: crate::go_ptr::Ptr<i64>,\n", e.c.libraryMemberVisibility(f.Names[0].Name), name(f.Names[0].Name))
			continue
		}
		if e.jsonV1OwnedPullField(f) {
			fmt.Fprintf(&b, "%s %s: %s,\n", e.c.libraryMemberVisibility(f.Names[0].Name), name(f.Names[0].Name), jsonV1AnyErrorPullRust)
			continue
		}
		if len(f.Names) == 0 && f.Tag == nil && e.c.closedValueIfaceOrder && e.production() &&
			e.genericName == "" && e.closedValueRecord(record) != nil {
			if id, ok := f.Type.(*ast.Ident); ok {
				if n := e.closedValueRecord(e.p.Info.TypeOf(id)); n != nil && id.Name == n.Obj().Name() {
					fmt.Fprintf(&b, "%s %s: %s,\n", e.c.libraryMemberVisibility(id.Name), name(id.Name), e.valueType(n, f))
					continue
				}
			}
		}
		if len(f.Names) == 0 && f.Tag == nil {
			if id, ok := f.Type.(*ast.Ident); ok {
				if builtin := types.Universe.Lookup(id.Name); builtin != nil && e.p.Info.Uses[id] == builtin && genericScalar(types.Unalias(builtin.Type())) {
					fmt.Fprintf(&b, "%s %s: %s,\n", e.c.libraryMemberVisibility(id.Name), name(id.Name), e.valueType(builtin.Type(), f))
					continue
				}
			}
		}
		if len(f.Names) == 0 || f.Tag != nil && !e.c.jsonV2CertifiedRecord(record) {
			e.reject(f, "embedded or tagged field")
		}
		allBlank := true
		for _, id := range f.Names {
			allBlank = allBlank && id.Name == "_"
		}
		if allBlank {
			if !integerPadding(e.p.Info.TypeOf(f.Type)) {
				e.reject(f, "blank field needs scalar or fixed-array integer padding")
			}
			continue
		}
		kind := e.readerKind(e.p.Info.TypeOf(f.Type))
		buffered := kind == bufferedReader || kind == bufferedWriter
		ownedBuffer := kind == byteBuffer && e.privateByteBufferField(f)
		if !buffered && !ownedBuffer && !(e.c.byteReaderCapability && kind == streamByteReader) && kind != noReader && kind != streamReader && kind != offsetReader && kind != streamWriter && kind != streamWriteCloser {
			e.reject(f, "only exact Stream Reader, ReaderAt, Writer and WriteCloser fields are lowered")
		}
		if _, ok := e.p.Info.TypeOf(f.Type).(*types.Pointer); ok && !buffered && !ownedBuffer {
			e.reject(f.Type, "pointer fields are not lowered")
		}
		ft := e.p.Info.TypeOf(f.Type)
		if e.ordinaryAnyType(ft) && !e.ordinaryWordRecordField(f) {
			e.reject(f.Type, "retaining ordinary closed any in a record field is not lowered")
		}
		if e.scalarIface(ft) != nil {
			e.reject(f.Type, "retaining a scalar interface in a record field is not lowered")
		}
		if hasArrayFields(ft) {
			e.reject(f.Type, "embedding records with array fields is not lowered")
		}
		t := e.ordinaryAnyScratchField(f)
		if t == "" {
			if a := e.arrayType(ft, f.Type); a != nil {
				e.c.usesSlice, e.c.usesArrayFields = true, true
				var elem string
				if _, row := fixedFloatMatrix(a); row != nil {
					elem = e.valueType(row, f.Type)
				} else {
					elem = e.basic(a.Elem(), f.Type)
				}
				t = fmt.Sprintf("crate::go_slice::ArrayField<%s, %d>", elem, a.Len())
			} else {
				t = e.valueType(ft, f.Type)
			}
		}
		for _, id := range f.Names {
			if id.Name == "_" {
				if !integerPadding(ft) {
					e.reject(id, "blank field needs scalar or fixed-array integer padding")
				}
				continue
			}
			fmt.Fprintf(&b, "%s %s: %s,\n", e.c.libraryMemberVisibility(id.Name), name(id.Name), t)
		}
	}
	b.WriteString("}\n")
	b.WriteString(e.retainedCallbackRecordDebug(a))
	return b.String()
}
func (e Emitter) constant(tv types.TypeAndValue, n ast.Node, want types.Type) string {
	return e.constantAt(tv, n, want, rustConditionStyle{})
}
func (e Emitter) constantAt(tv types.TypeAndValue, n ast.Node, want types.Type, style rustConditionStyle) string {
	t := tv.Type
	if want != nil {
		t = want
	}
	if untypedIntegerOutsideDefault(t, tv.Value) {
		e.reject(n, "wide untyped integer constant requires a representable typed use")
	}
	s := e.basic(t, n)
	if s == "f32" {
		if tv.Value.Kind() != constant.Int && tv.Value.Kind() != constant.Float {
			e.reject(n, "expected numeric binary32 constant")
		}
		f, _ := constant.Float32Val(tv.Value)
		if math.IsInf(float64(f), 0) || math.IsNaN(float64(f)) {
			e.reject(n, "nonfinite binary32 constant")
		}
		if f == 0 {
			f = 0 // Go has no negative constant zero.
		}
		return fmt.Sprintf("f32::from_bits(0x%08x_u32)", math.Float32bits(f))
	}
	if s == "f64" {
		if tv.Value.Kind() != constant.Int && tv.Value.Kind() != constant.Float {
			e.reject(n, "expected numeric binary64 constant")
		}
		f, _ := constant.Float64Val(tv.Value)
		if math.IsInf(f, 0) || math.IsNaN(f) {
			e.reject(n, "nonfinite binary64 constant")
		}
		if f == 0 {
			f = 0
		} // Go has no negative constant zero.
		return fmt.Sprintf("f64::from_bits(0x%016x_u64)", math.Float64bits(f))
	}
	// Go's typed symbolic pass can retain the exact constant as Float
	// until a type parameter receives an integer instantiation.
	if e.genericName != "" && (s[0] == 'i' || s[0] == 'u') && tv.Value.Kind() == constant.Float {
		v := constant.ToInt(tv.Value)
		if v.Kind() != constant.Int {
			e.reject(n, "integer specialization requires an exact integer constant")
		}
		tv.Value = v
	}
	switch tv.Value.Kind() {
	case constant.Bool:
		return tv.Value.String()
	case constant.String:
		return "crate::go_string::Str::new(" + e.c.sourceByteLiteral(constant.StringVal(tv.Value)) + ")"
	case constant.Int:
		text := tv.Value.ExactString()
		if style.minimum != 0 {
			if style.inferInt && types.Default(t) == types.Typ[types.Int] {
				if constant.Sign(tv.Value) < 0 {
					return style.enclose(text, rustPrefix)
				}
				return text
			}
			if constant.Sign(tv.Value) >= 0 {
				return text + s
			}
		}
		return "(" + text + s + ")"
	}
	e.reject(n, "non-integer constant")
	return ""
}
func (e Emitter) eval(x ast.Expr, want types.Type) string {
	return e.evalAt(x, want, rustConditionStyle{})
}
func (e Emitter) evalAt(x ast.Expr, want types.Type, style rustConditionStyle) string {
	if out := e.stockExternalUnitSentinel(x); out != "" {
		return out
	}
	if code := e.liveLogicalInputExpr(x, want); code != "" { return code }
	if code := e.localClockExpr(x); code != "" { return code }
	if code := e.processInputExpr(x, want); code != "" { return code }
	if code := e.jsonV1OwnedPullValue(x); code != "" { return code }
	if code := e.borrowedProcessIOExpr(x, want); code != "" { return code }
	if leaf, ok := x.(*ast.IndexExpr); ok {
		if read := e.privateAdjacentReads[leaf]; read != "" {
			return read
		}
	}
	if e.pureCursor != nil {
		if cursor := e.pureCursor.expr[x]; cursor != "" {
			return cursor
		}
	}
	if code := e.retainedNumericValue(x, want); code != "" {
		return code
	}
	if code := e.retainedArityValue(x, want); code != "" {
		return code
	}
	if code := e.emitRetainedCallbackValue(x, want); code != "" {
		return code
	}
	if out, ok := e.staticFunctionHandle(x, want); ok {
		return out
	}
	if e.nilLiteral(x) {
		if _, sig := e.functionHandle(want); sig != nil {
			return "None"
		}
	}

	if e.externalFixtureEmpty != nil && e.externalFixtureEmpty[ast.Unparen(x)] {
		return "crate::go_string::Str::default()"
	}
	if e.benchmark != nil {
		if code := e.benchmarkExpr(x); code != "" {
			return code
		}
	}
	if code := e.testPacketExpr(x); code != "" {
		return code
	}
	if e.abiPlan != nil {
		if call, ok := ast.Unparen(x).(*ast.CallExpr); ok {
			if tp := e.abiPlan.casts[call]; tp != nil {
				return fmt.Sprintf("%du64", e.abiPlan.value(e.genericActual[tp]))
			}
		}
	}
	want = e.actualType(want)
	if code := e.ownedPullValue(x, want); code != "" {
		return code
	}
	if code := e.ordinaryAnyBox(x, want); code != "" {
		return code
	}
	if code := e.constantOrdinaryJSONNumber(x, want); code != "" {
		return code
	}
	if code := e.recursiveAnyBox(x, want); code != "" {
		return code
	}
	if code := e.emitReadOnlyReflectMetadata(x); code != "" {
		return code
	}
	if e.testHandle(x) {
		e.reject(x, "testing.T is only usable as a verified test handle")
	}
	info := e.p.Info
	if e.byteBufferValue(info.TypeOf(x)) {
		e.reject(x, "bytes.Buffer cannot be copied by value; use an addressable zero local or supported pointer")
	}
	if e.stringBuilderValue(info.TypeOf(x)) {
		e.reject(x, "strings.Builder cannot be copied by value; use an addressable zero local or supported pointer")
	}
	if mixedRecordTypes(info.TypeOf(x), want) {
		e.reject(x, "mixed named and anonymous record types are not lowered")
	}
	if goError(want) && !goError(info.TypeOf(x)) && !e.nilLiteral(x) {
		if code := e.boxRecordError(x, want); code != "" {
			return code
		}
		if plan := e.taggedBoxPlan(x, want); plan != nil {
			e.checkSiblingTrapOrder([]ast.Expr{x}, "tagged error boxing mixes calls with potentially trapping operands")
			return fmt.Sprintf("crate::go_error::%s(%d, %s)", plan.constructor(), plan.id, e.eval(x, nil))
		}
		e.reject(x, "conversion from unsupported concrete value to Go error")
	}
	if code, ok := e.scalarInterfaceCoercion(x, want); ok {
		return code
	}
	if code, ok := e.exampleStdoutValue(x, want); ok {
		return code
	}
	if code, ok := e.readerConversion(x, want); ok {
		return code
	}
	if code, ok := e.zeroStreamPointer(x); ok {
		return code
	}
	if code := e.closedLiteralStringArgument(x); code != "" {
		return code
	}
	if g := e.globalVar(x); g != nil {
		if e.c.projectedTestBytes[g] != nil {
			return e.globalRead(g)
		}
		if globalTableType(g.Type()) {
			e.reject(x, "global table must be used in a read-only operation")
		}
		return e.globalRead(g)
	}
	if v := info.Types[x]; v.Value != nil {
		return e.constantAt(v, x, want, style)
	}
	if e.arraySlotVar(x) != nil {
		e.reject(x, "sliced array slot requires an index or slice view")
	}
	if s := e.arrayFieldSelector(x); s != nil {
		a := e.arrayFieldPlace(s)
		return "{ " + a.prepare + a.using(".value()") + " }"
	}
	if s, ok := ast.Unparen(x).(*ast.SelectorExpr); ok {
		if code := e.stockWriterToObserverRead(s); code != "" {
			return code
		}
		if id, ok := ast.Unparen(s.X).(*ast.Ident); ok {
			if v, ok := info.ObjectOf(id).(*types.Var); ok && e.c.projectedPointerBindings[v] {
				return e.readValue(info.TypeOf(x), x, e.object(v, v.Name())+"."+name(s.Sel.Name))
			}
		}
	}
	if base, f := e.recursiveEdgeSelector(x); f != nil { return "(" + e.eval(base, nil) + ").load_edge(|p| &p." + name(f.Name()) + ")" }
	if s,ok:=ast.Unparen(x).(*ast.StarExpr);ok&&e.recursivePointer(info.TypeOf(s.X))!=nil{e.reject(s,"recursive pointee cannot be copied by value")}
	if out := e.snapshotValueArrayNew(x); out != "" {
		return out
	}
	if p, path, ok := e.pointerPlace(x); ok {
		return "(" + e.borrowPrivateRecordField(x, p) + ").with(|_g_ptr| _g_ptr" + path + ".clone())"
	}
	switch n := x.(type) {
	case *ast.Ident:
		o := info.ObjectOf(n)
		if v, ok := o.(*types.Var); ok {
			if _, ok := e.testCallbacks[v]; ok {
				e.reject(n, "test callback may only be invoked")
			}
		}
		if fn, ok := o.(*types.Func); ok && (e.c.testHelpers[fn] != nil || e.c.testRoots[fn]) {
			e.reject(n, "test helper may only be invoked directly")
		}
		if _, isNil := o.(*types.Nil); isNil {
			if goError(want) {
				return "<" + e.errorType() + ">::default()"
			}
			if !e.test && e.c.closedPackageInit != nil && e.c.nativeBigInt.rustPointer(e.p, want) != "" {
				return "<" + e.valueType(want, n) + ">::default()"
			}
			if e.slotPointerElem(want) != nil || fixedArrayPointer(want) != nil {
				return "<" + e.valueType(want, n) + ">::default()"
			}
			if m := e.mapType(want, n); m != nil {
				return "<" + e.valueType(want, n) + ">::default()"
			}
			if q := e.sliceType(want, n); q != nil {
				return "<" + e.valueType(want, n) + ">::default()"
			}
			e.reject(n, "nil requires a supported target type")
		}
		if o == nil {
			e.reject(n, "unresolved identifier")
		}
		s := e.object(o, n.Name)
		if _, ok := o.(*types.Var); ok {
			return e.readValue(o.Type(), n, s)
		}
		return s
	case *ast.ParenExpr:
		return "(" + e.eval(n.X, want) + ")"
	case *ast.TypeAssertExpr:
		if code := e.ordinaryVMCallPacketAccess(n); code != "" {
			return code
		}
		if code := e.emitJSONV2DynamicAssert(n); code != "" {
			return code
		}
		if code := e.ordinaryCollectionAssertion(n); code != "" {
			return code
		}
		if code := e.ordinaryBinaryAnyAssert(n); code != "" {
			return code
		}
		if code := e.ordinaryWordRecordAssert(n); code != "" {
			return code
		}
		if e.ordinaryAnyType(e.p.Info.TypeOf(n.X)) {
			if e.ordinaryAnyGuardedAssertion != n {
				e.reject(n, "ordinary closed any assertion requires an unchanged singleton type-switch witness")
			}
			return "(*_g_case_value).clone()"
		}
		if code := e.readerByteAssertion(n); code != "" {
			return code
		}
		if code := e.recursiveAnyAssertion(n); code != "" {
			return code
		}
		if code := e.closedRecordAssertion(n); code != "" {
			return code
		}
		return e.errorAssertion(n)
	case *ast.IndexExpr:
		if code := e.externalMathTableIndex(n); code != "" {
			return code
		}
		if p := e.c.checkedEagerRegistryStartup(); p != nil {
			if code := e.emitEagerRegistryLookup(p.lookups[n], n); code != "" {
				return code
			}
		}
		if b := e.borrowedByteRead; b != nil && b.index == n {
			return "(" + e.object(b.view, b.view.Name()) + ").get(" + e.index(n.Index) + ")"
		}
		if e.localStringSplits != nil {
			if v := e.localStringSplits.reads[n]; v != nil {
				e.checkNamedPanicOperands([]ast.Expr{n.X, n.Index}, "indexed read mixes calls with potentially trapping operands")
				return e.object(v, v.Name()) + ".get(" + e.index(n.Index) + ").expect(\"slice index out of range\").clone()"
			}
		}
		if code := e.emitReceiverByteIndexRead(n); code != "" {
			return code
		}
		if code := e.nestedIntArrayRead(n); code != "" {
			return code
		}
		if e.localRuneVectors != nil {
			if v := e.localRuneVectors.reads[n]; v != nil {
				return "*" + e.object(v, v.Name()) + ".get(" + e.index(n.Index) + ").expect(\"slice index out of range\")"
			}
		}
		if e.localRows != nil {
			if v := e.localRows.reads[n]; v != nil {
				return e.object(v, v.Name()) + "[" + e.index(n.Index) + "]"
			}
		}
		if e.localMarks != nil {
			if v := e.localMarks.reads[n]; v != nil {
				return e.object(v, v.Name()) + "[" + e.index(n.Index) + "]"
			}
		}
		if v := e.globalVar(n.X); e.c.staticUnsignedTestTables[v] {
			return "{ let _g_static_word_index = " + e.index(n.Index) + "; " + e.object(v, v.Name()) + ".with(|rows| rows.get(_g_static_word_index)) }"
		}
		if code, ok := e.staticIntTableRead(n); ok {
			return code
		}
		if value, pos, ok := e.floatRowIndex(n); ok {
			return fmt.Sprintf("%s.get(%d)", value, pos)
		}
		if s := e.arrayFieldSelector(n.X); s != nil {
			return e.arrayFieldIndex(s, n.Index, nil)
		}
		if fixedArrayPointer(info.TypeOf(n.X)) != nil {
			return e.arrayPointerIndex(n, nil)
		}
		if star, ok := ast.Unparen(n.X).(*ast.StarExpr); ok && e.provedValueArrayNewHandle(star.X) {
			return e.arrayPointerIndexFrom(n, star.X, nil)
		}
		e.checkNamedPanicOperands([]ast.Expr{n.X, n.Index}, "indexed read mixes calls with potentially trapping operands")
		if code := e.closedLiteralStringIndex(n); code != "" {
			return code
		}
		if v := e.arraySlotVar(n.X); v != nil {
			return e.object(v, v.Name()) + ".get(" + e.index(n.Index) + ")"
		}
		if code, ok := e.liveRecordTableIndex(n, false); ok {
			return code
		}
		if code, ok := e.staticRecordMapRead(n); ok {
			return code
		}
		if code, ok := e.staticNominalStringMapRead(n); ok {
			return code
		}
		if m := e.mapType(info.TypeOf(n.X), n); m != nil {
			return e.mapGet(n, m)
		}
		if goStr(info.TypeOf(n.X)) {
			host := e.eval(n.X, nil)
			if e.ordinaryJSONNumber(info.TypeOf(n.X)) {
				return "(" + host + ").into_text().get(" + e.index(n.Index) + ")"
			}
			if e.p.Info.Types[n.Index].Value != nil {
				if borrowed, ok := e.suffixScanBorrow(n.X, host); ok {
					return borrowed + ".get(" + e.index(n.Index) + ")"
				}
			}
			if borrowed, ok := e.borrowStringAtRangeIndex(n, host); ok {
				return borrowed + ".get(" + e.index(n.Index) + ")"
			}
			if borrowed, ok := e.borrowStableLocalStringIndex(n, host); ok {
				return borrowed + ".get(" + e.index(n.Index) + ")"
			}
			return "(" + host + ").get(" + e.index(n.Index) + ")"
		}
		if e.arrayType(info.TypeOf(n.X), n) != nil {
			if v := e.globalVar(n.X); e.c.fixedRecordTables[v] {
				return e.fixedRecordTableRead(n, v)
			}
			if v := e.recordArrayReads[n]; v != nil {
				// An owned plain array cannot change during index evaluation.
				// Stage any call/bounds conversion before borrowing its element.
				return "{ let _g_record_index = " + e.index(n.Index) + "; " + e.object(v, v.Name()) + "[_g_record_index].clone() }"
			}
			return "(" + e.eval(n.X, nil) + ")[" + e.index(n.Index) + "].clone()"
		}
		if e.sliceType(info.TypeOf(n.X), n) == nil {
			e.reject(n, "indexing requires supported slice")
		}
		host := e.eval(n.X, nil)
		if e.c.countedIntSliceReads[n] || e.c.localRuneIndexReads[n] {
			if id, ok := ast.Unparen(n.X).(*ast.Ident); ok {
				if v, ok := info.ObjectOf(id).(*types.Var); ok && !e.slots[v] && v.Pkg() != nil && v.Parent() != v.Pkg().Scope() {
					place := e.object(v, v.Name())
					if host == "("+place+").clone()" {
						host = place
					}
				}
			}
		}
		return "(" + host + ").get(" + e.index(n.Index) + ")"
	case *ast.SliceExpr:
		if code := e.liveUnitStringFixtureRead(n); code != "" {
			return code
		}
		if (e.test && e.c.immutableTestByteViews[n]) || e.provedReadonlyArrayView(n) {
			return e.immutableFixtureSnapshot(n)
		}
		if s := e.arrayFieldSelector(n.X); s != nil {
			return e.arrayFieldView(s, n)
		}
		if v := e.arraySlotVar(n.X); v != nil {
			return e.arrayView(e.object(v, v.Name()), n)
		}
		if fixedArrayPointer(info.TypeOf(n.X)) != nil {
			return e.arrayView(e.eval(n.X, nil), n)
		}
		if e.ordinaryJSONNumber(info.TypeOf(n.X)) {
			base := "(" + e.eval(n.X, nil) + ").into_text()"
			view := e.viewWithBounds(base, n, true)
			if e.ordinaryJSONNumber(info.TypeOf(n)) {
				return ordinaryJSONNumberRustType + "(" + view + ")"
			}
			return view
		}
		if goStr(info.TypeOf(n.X)) {
			return e.viewWithBounds(e.eval(n.X, nil), n, true)
		}
		if e.sliceType(info.TypeOf(n.X), n) == nil {
			e.reject(n, "reslicing requires supported slice")
		}
		return e.viewWithBounds(e.eval(n.X, nil), n, false)
	case *ast.CompositeLit:
		if p := e.c.wallStockFlow; p != nil && p.zeroes[n] {
			return "crate::go_wall_calendar::Wall::default()"
		}
		if e.localEmptyRecords != nil && e.localEmptyRecords.units[n] {
			return "()"
		}
		if e.linkedIntListType(info.TypeOf(n)) {
			return linkedIntListRustType + "::default()"
		}
		t := info.TypeOf(n)
		if m := e.mapType(t, n); m != nil {
			return e.mapLit(n, m)
		}
		if q := e.arrayType(t, n); q != nil {
			if e.plainNamedValueRecord(q.Elem()) {
				// The outer literal has array type, but its evaluated
				// siblings are records, not arrays. The enclosing operand
				// walk therefore need not find the newly admitted array.
				e.checkSiblingTrapOrder(n.Elts, "record array literal mixes calls with potentially trapping operands")
			} else {
				e.checkNamedPanicOperands(n.Elts, "composite literal mixes calls with potentially trapping operands")
			}
			var body strings.Builder
			fmt.Fprintf(&body, "{let mut _ga: %s = %s; ", e.valueType(t, n), e.zero(t, n))
			index := int64(0)
			for _, x := range n.Elts {
				if p, ok := x.(*ast.KeyValueExpr); ok {
					k, ok := constant.Int64Val(info.Types[p.Key].Value)
					if !ok {
						e.reject(p, "array key is not an integer index")
					}
					index = k
					x = p.Value
				}
				fmt.Fprintf(&body, "_ga[%d]=%s; ", index, e.eval(x, q.Elem()))
				index++
			}
			body.WriteString("_ga}")
			return body.String()
		}
		if out := e.emitKeyedTestRecordVector(n); out != "" {
			return out
		}
		if q := e.sliceType(t, n); q != nil {
			e.checkNamedPanicOperands(n.Elts, "composite literal mixes calls with potentially trapping operands")
			var a []string
			for _, x := range n.Elts {
				if _, ok := x.(*ast.KeyValueExpr); ok {
					e.reject(x, "keyed slice literal")
				}
				a = append(a, e.eval(x, q.Elem()))
			}
			return "<" + e.valueType(t, n) + ">::literal(vec![" + strings.Join(a, ", ") + "])"
		}
		st, ok := t.Underlying().(*types.Struct)
		if !ok {
			e.reject(n, "non-struct composite literal")
		}
		if hasArrayFields(t) {
			e.checkSiblingTrapOrder(n.Elts, "addressable array record literal mixes calls with potentially trapping operands")
		} else if named, _ := t.(*types.Named); e.c.lexicalTestByteRecords[named] != nil {
			e.checkSiblingTrapOrder(n.Elts, lexicalTestByteRecordFeature+" literal mixes calls with potentially trapping operands")
		} else if e.nestedAnonTestRecord(t) {
			// The outer row is the new representation. Its field
			// operands may have entirely ordinary named record types.
			e.checkSiblingTrapOrder(n.Elts, nestedAnonRecordOrder)
		} else {
			e.checkNamedPanicOperands(n.Elts, "composite literal mixes calls with potentially trapping operands")
		}
		typ := e.valueType(t, n)
		if _, anonymous := t.(*types.Struct); anonymous && strings.HasPrefix(typ, "crate::go_records::") {
			// A specialized row has a type argument list in type
			// position, and a turbofish in constructor position.
			typ = strings.Replace(typ, "<", "::<", 1)
		}
		var fields []string
		for ix, el := range n.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				id := kv.Key.(*ast.Ident)
				f := info.Uses[id].(*types.Var)
				if box := e.closedEncoderWriterLiteral(n, f, kv.Value); box != "" {
					fields = append(fields, name(id.Name)+": "+box)
				} else {
					fields = append(fields, name(id.Name)+": "+e.arrayLiteralField(kv.Value, f.Type()))
				}
			} else {
				f := st.Field(ix)
				if f.Name() == "_" {
					e.reject(el, "unkeyed Go literal with blank padding is not lowered")
				}
				fields = append(fields, name(f.Name())+": "+e.arrayLiteralField(el, f.Type()))
			}
		}
		if len(fields) < st.NumFields() {
			line := e.liveLogicalLineOnLiteral(n)
			if line != nil {
				fields = append(fields, name(line.Name())+": crate::go_ptr::Ptr::new(0i64)")
			}
			var missing []*types.Var
			if rec, ok := t.(*types.Named); ok && !e.test && e.genericName == "" {
				// Prove the direct local type first. Asking object to name an
				// excluded external type would change fallback admission.
				if fields := directKeyedRecordOmissions(e.p, n, rec); len(fields) != 0 &&
					typ == e.object(rec.Obj(), rec.Obj().Name()) {
					missing = fields
				}
			}
			if len(missing) == 0 {
				fields = append(fields, "..Default::default()")
			} else {
				for _, f := range missing {
					if f != line {
						fields = append(fields, name(f.Name())+": Default::default()")
					}
				}
			}
		}
		return typ + " { " + strings.Join(fields, ", ") + " }"
	case *ast.SelectorExpr:
		if code := e.emitWallStockSelector(n); code != "" {
			return code
		}
		if out := e.emitClosedRecordFieldRead(n); out != "" {
			return out
		}
		if e.stockStringliteMaxLen(n) {
			return "31i64"
		}
		if out := e.ioSentinel(n); out != "" {
			return out
		}
		if sel := info.Selections[n]; sel != nil {
			if sel.Kind() != types.FieldVal {
				e.reject(n, "method values and method expressions are not lowered")
			}
			if path, ok := e.closedPromotedField(n); ok {
				return e.readValue(info.TypeOf(n), n, "("+e.eval(n.X, nil)+")"+path)
			}
			e.field(n)
			return e.readValue(info.TypeOf(n), n, "("+e.eval(n.X, nil)+")."+name(n.Sel.Name))
		}
		if id, ok := n.X.(*ast.Ident); ok {
			if p, ok := info.Uses[id].(*types.PkgName); ok {
				if e.c.pkgs[p.Imported().Path()] != nil {
					return e.object(info.Uses[n.Sel], n.Sel.Name)
				}
			}
		}
		e.reject(n, "nonlocal selector or field/method")
	case *ast.UnaryExpr:
		if n.Op == token.AND {
			if ix, ok := ast.Unparen(n.X).(*ast.IndexExpr); ok {
				if code, ok := e.liveRecordTableIndex(ix, true); ok {
					return code
				}
			}
			if a := fixedArrayPointer(info.TypeOf(n)); a != nil {
				return e.addressArrayField(n, a)
			}
		}
		if r:=e.recursivePointer(info.TypeOf(n));r!=nil&&n.Op==token.AND{
			if v := e.recursiveZeroLocal(n.X); v != nil { return e.object(v, v.Name()) + ".clone()" }
			return e.recursiveRecordPointerLiteral(n,r)
		}
		if n.Op == token.AND && e.slotPointerElem(info.TypeOf(n)) != nil {
			if v := e.slotVar(n.X); v != nil {
				return e.object(v, v.Name()) + ".clone()"
			}
			if scalarPointerElem(info.TypeOf(n)) != nil {
				e.reject(n, "scalar address requires an admitted local variable or parameter")
			}
			if a, ok := ast.Unparen(n.X).(*ast.CompositeLit); ok {
				return "<" + e.valueType(info.TypeOf(n), n) + ">::new(" + e.eval(a, nil) + ")"
			}
			e.reject(n, "address requires a local struct slot or struct literal")
		}
		t := info.TypeOf(n)
		var a string
		if style.minimum != 0 {
			if n.Op == token.ADD {
				e.basic(t, n)
				return e.readableConditionOperand(n.X, t, style)
			}
			power := rustPrefix
			if n.Op == token.SUB {
				power = rustPostfix // receiver of wrapping_neg
			}
			a = e.readableConditionOperand(n.X, t, rustConditionStyle{minimum: power})
		} else {
			a = e.eval(n.X, t)
		}
		switch n.Op {
		case token.NOT:
			if style.minimum != 0 {
				return style.enclose("!"+a, rustPrefix)
			}
			return "(!" + a + ")"
		case token.ADD:
			e.basic(t, n)
			return a
		case token.SUB:
			if goFloat64(t) {
				e.markFloat()
				return "(-(" + a + "))"
			}
			// Go defines -x for both signed and unsigned integers at the
			// operand's width. Rust's explicit wrapping negation also
			// preserves the minimum signed value and never traps.
			switch e.basic(t, n)[0] {
			case 'u':
				e.c.usesUnsignedNegation = true
				fallthrough
			case 'i':
				if style.minimum != 0 {
					return style.enclose(a+".wrapping_neg()", rustPostfix)
				}
				return "(" + a + ").wrapping_neg()"
			}
			e.reject(n, "unary minus requires an integer or binary64")
		case token.XOR:
			e.basic(t, n)
			if style.minimum != 0 {
				return style.enclose("!"+a, rustPrefix)
			}
			return "(!" + a + ")"
		}
		e.reject(n, "unsupported unary "+n.Op.String())
	case *ast.BinaryExpr:
		if code := e.c.nativeCommandContext.emitComparison(e, n); code != "" { return code }
		if code := e.emitOwnedEnvNilTest(n); code != "" {
			return code
		}
		if code := e.emitStockSectionIdentity(n); code != "" {
			return code
		}
		if code := e.retainedCallbackNilTest(n); code != "" {
			return code
		}
		if code := e.emitReceiverRemainingRead(n); code != "" {
			return code
		}
		lt, rt := info.TypeOf(n.X), info.TypeOf(n.Y)
		if e.recursiveCallComparison(n) {
			return "{ let _g_called_edge = " + e.eval(n.X, lt) + "; let _g_loaded_edge = " + e.eval(n.Y, rt) + "; _g_called_edge " + n.Op.String() + " _g_loaded_edge }"
		}
		if code := e.emitWallStockComparison(n); code != "" {
			return code
		}
		// Error comparisons already have their exact boxed-error guard;
		// && and || explicitly sequence the first operand.
		if (n.Op == token.EQL || n.Op == token.NEQ) && (e.wallFixtureValueType(lt) != "" || e.wallFixtureValueType(rt) != "") {
			e.reject(n, "wall time value equality requires location identity; use the supported Time.Equal shape")
		}
		if n.Op != token.LAND && n.Op != token.LOR && !goError(lt) && !goError(rt) {
			e.checkNamedPanicOperands([]ast.Expr{n.X, n.Y}, "binary operands mix calls with potentially trapping operands")
		}
		if code := e.ownedPullNilComparison(n); code != "" {
			return code
		}
		if code := e.ordinaryJSONNumberBinary(n); code != "" {
			return code
		}
		if n.Op == token.SHL || n.Op == token.SHR {
			typ := info.TypeOf(n)
			return e.shift(n.Op, e.eval(n.X, typ), n.Y, typ, n)
		}
		if mixedRecordTypes(lt, rt) {
			e.reject(n, "mixed named and anonymous record comparison is not lowered")
		}
		if code := e.ordinaryCollectionBoolComparison(n); code != "" {
			return code
		}
		if e.ordinaryAnyType(lt) || e.ordinaryAnyType(rt) {
			side, nilSide := n.X, n.Y
			if e.nilLiteral(side) {
				side, nilSide = nilSide, side
			}
			if !e.ordinaryAnyType(info.TypeOf(side)) || !e.nilLiteral(nilSide) ||
				(n.Op != token.EQL && n.Op != token.NEQ) {
				e.reject(n, "ordinary closed any comparison supports only == nil or != nil")
			}
			e.c.usesOrdinaryAnyNilComparison = true
			code := "(" + e.eval(side, nil) + ").is_nil()"
			if n.Op == token.NEQ {
				return "!" + code
			}
			return code
		}
		if e.recursiveAnyType(lt) || e.recursiveAnyType(rt) {
			return e.recursiveAnyNilComparison(n)
		}
		if goError(lt) || goError(rt) {
			if n.Op != token.EQL && n.Op != token.NEQ {
				e.reject(n, "unsupported Go error comparison")
			}
			side := n.X
			if e.nilLiteral(n.X) {
				side = n.Y
			} else if !e.nilLiteral(n.Y) {
				if e.c.usesErrorValues() {
					// Boxing operands as tagged values cannot move a possible
					// trap ahead of a sibling Go call.
					e.checkSiblingTrapOrder([]ast.Expr{n.X, n.Y}, "tagged error comparison mixes calls with potentially trapping operands")
					err := types.Universe.Lookup("error").Type()
					equal := "crate::go_error::error_eq(&(" + e.eval(n.X, err) + "), &(" + e.eval(n.Y, err) + "))"
					if n.Op == token.NEQ {
						return "!" + equal
					}
					return equal
				}
				if !goError(lt) || !goError(rt) {
					e.reject(n, "error identity requires two supported Go errors")
				}
				equal := "{ let _g_err_l = " + e.eval(n.X, lt) + "; let _g_err_r = " + e.eval(n.Y, rt) + "; match (&_g_err_l,&_g_err_r) { (None,None)=>true, (Some(l),Some(r))=>std::rc::Rc::ptr_eq(l,r), _=>false } }"
				if n.Op == token.NEQ {
					return "!" + equal
				}
				return equal
			}
			method := "is_none"
			if n.Op == token.NEQ {
				method = "is_some"
			}
			return "(" + e.eval(side, nil) + ")." + method + "()"
		}
		if out, ok := e.ordinaryByteWindowNilTest(n); ok {
			return out
		}
		if e.readerKind(lt) != noReader || e.readerKind(rt) != noReader {
			return e.readerCompare(n)
		}
		if e.scalarIface(lt) != nil || e.scalarIface(rt) != nil {
			if n.Op != token.EQL && n.Op != token.NEQ {
				e.reject(n, "scalar interface comparison is only with nil")
			}
			x := n.X
			if e.nilLiteral(x) {
				x = n.Y
			} else if !e.nilLiteral(n.Y) {
				e.reject(n, "scalar interface comparison is only with nil")
			}
			out := "(" + e.eval(x, nil) + ").is_nil()"
			if n.Op == token.NEQ {
				out = "!" + out
			}
			return out
		}
		if identity := e.closedInitPointerIdentity(n, lt, rt); identity != "" { return identity }
		scalarIdentity := scalarPointerElem(lt) != nil && scalarPointerElem(rt) != nil
		if (scalarIdentity && types.Identical(lt, rt)) || e.plainRecordPointerIdentity(lt, rt) {
			if n.Op != token.EQL && n.Op != token.NEQ {
				e.reject(n, "unsupported scalar pointer comparison")
			}
			e.checkSiblingTrapOrder([]ast.Expr{n.X, n.Y}, "scalar pointer comparison mixes calls with potentially trapping operands")
			e.c.usesScalarPointerIdentity = true
			e.c.usesScalarPointers = e.c.usesScalarPointers || scalarIdentity
			e.c.usesPtr = true
			test := "_g_ptr_a.same_scalar_slot(&_g_ptr_b)"
			if n.Op == token.NEQ {
				test = "!" + test
			}
			return "{ let _g_ptr_a = " + e.eval(n.X, lt) + "; let _g_ptr_b = " + e.eval(n.Y, rt) + "; " + test + " }"
		}
		if l,r:=e.recursivePointer(lt),e.recursivePointer(rt);l!=nil||r!=nil{
            e.checkSiblingTrapOrder([]ast.Expr{n.X,n.Y},"recursive pointer identity mixes calls with potentially trapping operands")
            if n.Op!=token.EQL&&n.Op!=token.NEQ{e.reject(n,"recursive pointer identity supports == and !=")}
            t:=lt;if l==nil{t=rt}
            return "("+e.eval(n.X,t)+" "+n.Op.String()+" "+e.eval(n.Y,t)+")"
        }
        if e.slotPointerElem(lt) != nil || e.slotPointerElem(rt) != nil || fixedArrayPointer(lt) != nil || fixedArrayPointer(rt) != nil {
			if n.Op != token.EQL && n.Op != token.NEQ {
				e.reject(n, "unsupported pointer comparison")
			}
			side := n.X
			if e.nilLiteral(n.X) {
				side = n.Y
			} else if !e.nilLiteral(n.Y) {
				e.reject(n, "pointer comparison is only with nil")
			}
			result := "(" + e.eval(side, nil) + ").is_nil()"
			if n.Op == token.NEQ {
				return "!" + result
			}
			return result
		}
		if e.mapType(lt, n) != nil || e.mapType(rt, n) != nil {
			if n.Op != token.EQL && n.Op != token.NEQ {
				e.reject(n, "map comparison is only with nil")
			}
			side := n.X
			if e.nilLiteral(n.X) {
				side = n.Y
			} else if !e.nilLiteral(n.Y) {
				e.reject(n, "map comparison is only with nil")
			}
			result := "(" + e.eval(side, nil) + ").is_nil()"
			if n.Op == token.NEQ {
				return "!" + result
			}
			return result
		}
		if e.sliceType(lt, n) != nil || e.sliceType(rt, n) != nil {
			isNil := func(x ast.Expr) bool {
				for {
					p, ok := x.(*ast.ParenExpr)
					if !ok {
						break
					}
					x = p.X
				}
				id, ok := x.(*ast.Ident)
				if !ok {
					return false
				}
				_, nilID := info.ObjectOf(id).(*types.Nil)
				return nilID
			}
			side := n.X
			if isNil(n.X) {
				side = n.Y
			} else if !isNil(n.Y) {
				e.reject(n, "slice comparisons are only with nil")
			}
			if n.Op != token.EQL && n.Op != token.NEQ {
				e.reject(n, "unsupported slice comparison")
			}
			f := "(" + e.eval(side, nil) + ").is_nil()"
			if n.Op == token.NEQ {
				return "(!" + f + ")"
			}
			return f
		}
		if b, ok := lt.(*types.Basic); ok && b.Info()&types.IsUntyped != 0 {
			lt = rt
		}
		if b, ok := rt.(*types.Basic); ok && b.Info()&types.IsUntyped != 0 {
			rt = lt
		}
		if e.recordHasIO(lt) || e.recordHasIO(rt) {
			e.reject(n, "record comparison with reader/writer fields is not lowered")
		}
		if containsErrorField(lt) || containsErrorField(rt) {
			e.reject(n, "record comparison with error fields is not lowered")
		}
		if !e.test && e.genericName == "" {
			if source, literal, ok := literalStringEquality(info, n); ok {
				value := e.eval(source, types.Typ[types.String])
				host := "(" + value + ").bytes()"
				if borrowed, ok := e.suffixScanBorrow(source, value); ok {
					host = borrowed + ".bytes()"
					if literal == "" {
						return "(" + borrowed + ".len() " + n.Op.String() + " 0)"
					}
				}
				if literal == "" {
					result := host + ".is_empty()"
					if n.Op == token.NEQ {
						result = "!" + result
					}
					return "(" + result + ")"
				}
				return "(" + host + " " + n.Op.String() + " " + rustByteLiteral(literal) + ")"
			}
		}
		rhs := e
		if (n.Op == token.LAND || n.Op == token.LOR) && e.unevaluatedOrderExpr(n) {
			// Emit the already supported RHS, but don't treat its
			// source operands as live on a known short-circuit path.
			rhs.skipPanicOrder = true
		}
		var a, b string
		var power rustConditionPower
		if style.minimum != 0 {
			power = e.readableConditionPower(n)
		}
		if power != 0 {
			left, right := rustConditionStyle{minimum: power}, rustConditionStyle{minimum: power + 1}
			if power == rustComparison {
				// Rust comparisons do not chain and a cast before
				// < can parse as type arguments. Keep both grouped.
				left.minimum, right.minimum = rustPrefix, rustPrefix
				left.inferInt = e.readableConditionIntAnchor(n.Y)
				right.inferInt = e.readableConditionIntAnchor(n.X)
			}
			if power == rustPostfix {
				right.minimum = rustWholeCondition // method argument
				right.inferInt = e.readableConditionIntAnchor(n.X)
			}
			a = e.readableConditionOperand(n.X, lt, left)
			b = rhs.readableConditionOperand(n.Y, rt, right)
		} else {
			a, b = e.eval(n.X, lt), rhs.eval(n.Y, rt)
		}
		if (n.Op == token.EQL || n.Op == token.NEQ) && !e.test && e.genericName == "" {
			if left, ok := e.borrowComparedStringByte(n.X, a); ok {
				if right, ok := e.borrowComparedStringByte(n.Y, b); ok {
					a, b = left, right
				}
			}
		}
		typ := e.basic(info.TypeOf(n), n)
		if typ == "f32" {
			e.reject(n, "binary32 arithmetic not lowered")
		}
		if typ == "f64" {
			switch n.Op {
			case token.ADD, token.SUB, token.MUL, token.QUO:
				return "((" + a + ") " + n.Op.String() + " (" + b + "))"
			}
			e.reject(n, "unsupported binary64 arithmetic")
		}
		if goStr(info.TypeOf(n)) && n.Op == token.ADD {
			return "(" + a + " + &(" + b + "))"
		}
		if m, ok := map[token.Token]string{token.ADD: "wrapping_add", token.SUB: "wrapping_sub", token.MUL: "wrapping_mul", token.QUO: "wrapping_div", token.REM: "wrapping_rem"}[n.Op]; ok && (typ[0] == 'i' || typ[0] == 'u') {
			if code := e.runtimeArithmeticBinary(n, a, b, m); code != "" {
				return code
			}
			if power != 0 {
				return style.enclose(a+"."+m+"("+b+")", rustPostfix)
			}
			return "(" + a + ")." + m + "(" + b + ")"
		}
		if n.Op == token.QUO || n.Op == token.REM {
			e.reject(n, "runtime division/remainder require Go edge-case semantics")
		}
		if n.Op == token.AND_NOT {
			return "(" + a + " & !" + b + ")"
		}
		switch n.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR, token.AND, token.OR, token.XOR:
			if power != 0 {
				return style.enclose(a+" "+n.Op.String()+" "+b, power)
			}
			if (n.Op == token.LSS || n.Op == token.LEQ) && strings.HasSuffix(a, " as i64") {
				a = "(" + a + ")"
			}
			return "(" + a + " " + n.Op.String() + " " + b + ")"
		}
		e.reject(n, "unsupported binary "+n.Op.String())
	case *ast.CallExpr:
		if q := e.c.nativeBigInt; !e.test && q != nil && q.calls[n].pkg == e.p {
			shapes := e.c.nativeBigIntShapes
			code := e.renderNativeBigIntProgramCall(q, shapes, n)
			if code == "" {
				e.reject(n, "admitted native Int operation has no lowering in this production profile")
			}
			e.c.usesPtr, e.c.usesNativeBigInt = true, true
			if shapes.scratch[n] != nil {
				e.c.usesSlice, e.c.usesNativeBigIntScratch = true, true
			}
			return code
		}
		if code := e.ordinaryVMCallPacketInvoke(n); code != "" {
			return code
		}
		if code := e.sharedSliceCtor(n); code != "" {
			return code
		}
		if q:=e.c.markerExample;q!=nil&&q.unit!=nil {
			if code:=q.unit.emitRead(e,n);code!="" {return code}
		}
		if code := e.liveRecursiveOuterReadPair(n); code != "" {
			return code
		}
		if code := e.emitJSONV1OwnedPullCall(n); code != "" { return code }
		if code := e.emitStockOSExpand(n); code != "" {
			return code
		}
		if code := e.emitJSONV1NumberedCall(n); code != "" { return code }
		if out := e.emitBorrowedProcessSprintf(n); out != "" {
			return out
		}
		if out := e.closedUTCCalendarCall(n); out != "" {
			return out
		}
		if code := e.embeddedBuilderCall(n); code != "" {
			return code
		}
		if code := e.emitWallStockValueCall(n); code != "" {
			return code
		}
		if code := e.wallFixtureCall(n); code != "" {
			return code
		}
		if code := e.emitClosedEncoderFallbackPanic(n); code != "" { return code }
		if code := e.emitNativeBigIntScratchConsumer(n); code != "" { return code }
		if code := e.emitClosedEncoderWriterCall(n); code != "" { return code }
		if code := e.c.nativeCommandContext.emitCall(e, n); code != "" { return code }
		if code := e.localContextCall(n); code != "" {
			return code
		}
		if out:=e.closedProjectedMethodCall(n);out!="" {return out}
		if p := e.closedLocalCallableSlots; p != nil && p.calls[n] != nil {
			return e.emitLocalCallableInvoke(p.calls[n])
		}
		if code := e.immediateScalarResult(n); code != "" {
			return code
		}
		if code := e.ordinaryAnyFmt(n, "Sprint"); code != "" {
			return code
		}
		if code := e.emitBorrowedRuneCount(n); code != "" {
			return code
		}
		if p := e.c.plainStringRecover; p != nil && p.panics[n] {
			return "crate::go_typed_panic::panic_builtin_str(" + e.eval(n.Args[0], nil) + ")"
		}
		if code := e.scopedIntYieldCollect(n); code != "" {
			return code
		}
		if code := e.linkedIntListCall(n); code != "" {
			return code
		}
		if e.c.statefulCounterGraph() {
			if v := e.c.counterFactories.calls[n]; v != nil {
				return e.object(v, v.Name()) + "()"
			}
		}
		if p := e.c.lexicalPaths; p != nil && p.relGuardPanics[n] {
			return "unreachable!(\"proved nil error after constant Linux filepath.Rel\")"
		}
		if plan, ok := e.c.base64Calls[n]; ok {
			if !e.production() || e.genericName != "" {
				e.reject(n, "stock padded base64 requires ordinary production code")
			}
			return e.emitBase64Call(n, plan)
		}
		if code := e.recursiveAnyCallbackCall(n); code != "" {
			return code
		}
		if code := e.ordinaryBinaryAnyCall(n); code != "" {
			return code
		}
		if p := e.c.closedLiteralCallables; p != nil {
			if q := p.calls[n]; q != nil {
				return e.object(q.binding, q.binding.Name()) + "()"
			}
		}
		if code := e.emitOwnedEnvInvocation(n); code != "" {
			return code
		}
		if code := e.invokeRetainedNumeric(n); code != "" {
			return code
		}
		if code := e.invokeRetainedArity(n); code != "" {
			return code
		}
		if code := e.invokeRetainedCallback(n); code != "" {
			return code
		}
		if out, ok := e.callFunctionHandle(n); ok {
			return out
		}
		if dst := stringCopyDestination(e.p, n); dst != nil {
			return e.stringCopy(n, dst)
		}
		if !e.skipPanicOrder {
			if kind := e.diffOperandAdapter(n); kind != "" {
				e.checkSiblingTrapOrder(n.Args, string(kind)+" adapter arguments mix calls with potentially trapping operands")
			}
		}
		e.checkNamedPanicCall(n)
		if out := e.emitClosedEncoderSnapshot(n); out != "" {
			return out
		}
		if site := e.c.indexedSortSlices[n]; site != nil {
			return e.emitIndexedSortSlice(n, site)
		}
		if e.c.exactIndexedSortSlice(e.p, n) {
			e.reject(n, "sort.Slice requires a plain local receiver and a bounded read-only comparator over its live indexed elements")
		}
		if e.exactStringsCompare(n) {
			return e.emitStringsCompare(n)
		}
		if p := e.c.hexDecodeString; p != nil && p.calls[n] {
			return "crate::go_hex_decode::decode_string(" + e.eval(n.Args[0], types.Typ[types.String]) + ")"
		}
		if e.exactBytesLexCompare(n) {
			return e.emitBytesLexCompare(n)
		}
		if width := e.exactBitsRotateWidth(n); width != 0 {
			return e.emitBitsRotate(n, width)
		}
		if e.exactBitsTrailingZeros8(n) {
			return e.emitBitsTrailingZeros8(n)
		}
		if op := e.nativeBitCountCall(n); op != 0 {
			return e.emitNativeBitCount(n, op)
		}
		if out := e.emitLegacyRandMethod(n); out != "" {
			return out
		}
		if out := e.emitPCGMethod(n); out != "" {
			return out
		}
		if name := e.floatPredicate(n); name != "" {
			return e.emitFloatPredicate(n, name)
		}
		if code := e.emitNativeStockRounding(n); code != "" {
			return code
		}
		if code := e.emitNativeStockModFMA(n); code != "" {
			return code
		}
		if code := e.emitClosedRecordAsType(n); code != "" {
			return code
		}
		if op := e.exactWrappedErrorOp(n); op != 0 {
			return e.emitWrappedErrorOp(n, op)
		}
		if sliceClearCall(e.p, n) {
			return e.emitSliceClear(n)
		}
		if code := e.externalMathUnitCall(n); code != "" {
			return code
		}
		if code := e.c.stockExternalStrings.renderCall(e, n); code != "" {
			return code
		}
		if code := e.emitStockByteReplacerExample(n); code != "" {
			return code
		}
		if code := e.emitNativeStockExpExample(n); code != "" {
			return code
		}
		if code := e.c.nativeStockTrig.renderDirect(e, n); code != "" {
			return code
		}
		if code := e.c.nativeAppendIntegerExample.render(e, n); code != "" {
			return code
		}
		if code := e.c.nativeStockIEEE.renderDirect(e, n); code != "" {
			return code
		}
		if bits := e.stockFloat64BitCast(n); bits != "" {
			return e.emitStockFloat64BitCast(n, bits)
		}
		if builtin := extremumBuiltin(e.p, n); builtin != "" {
			if t := floatExtremumType(e.p, n); t != nil {
				return e.floatExtremum(n, builtin, t)
			}
			return e.integerExtremum(n, builtin)
		}
		if code := e.emitBytealgCall(n); code != "" {
			return code
		}
		if code := e.runeUnicodeCall(n); code != "" {
			return code
		}
		if code := e.stringCursorCall(n); code != "" {
			return code
		}
		if code, ok := e.literalExampleTrimSpace(n); ok {
			return code
		}
		if op := e.c.stringTransformCalls[n]; op != 0 {
			return e.emitStringTransform(n, op)
		}
		if s := e.emitClosedStockReplaceAll(n); s != "" {
			return s
		}
		if code := e.stringPartitionCall(n); code != "" {
			return code
		}
		if code := e.utf8RuneCodecCall(n); code != "" {
			return code
		}
		if code := e.nativeSHA256Call(n); code != "" {
			return code
		}
		if code := e.scopedChecksumCall(n); code != "" {
			return code
		}
		if b, ok := e.ownedBufferCalls[n]; ok {
			return e.emitOwnedBufferCall(n, b)
		}
		if code := e.lexicalPathCall(n); code != "" {
			return code
		}
		if code, ok := e.filepathCall(n); ok {
			return code
		}
		if code, ok := e.byteEditCall(n); ok {
			return code
		}
		if b, _ := borrowedByteString(e.p, n); b != nil {
			return e.emitBorrowedByteString(b)
		}
		if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok {
			if v, ok := info.Uses[id].(*types.Var); ok {
				if _, ok := e.testCallbacks[v]; ok {
					sig, ok := info.TypeOf(n.Fun).(*types.Signature)
					if !ok || n.Ellipsis.IsValid() || len(n.Args) != sig.Params().Len() {
						e.reject(n, "invalid direct test callback arguments")
					}
					if e.c.runeCtorCallbackSigs[sig] {
						e.checkSiblingTrapOrder(n.Args, "rune fixture callback arguments mix calls with potentially trapping operands")
					}
					var args []string
					for i, a := range n.Args {
						args = append(args, e.eval(a, sig.Params().At(i).Type()))
					}
					return "(" + name(v.Name()) + ")(" + strings.Join(args, ", ") + ")"
				}
			}
		}
		if out := e.exampleWriteStringCall(n); out != "" {
			return out
		}
		if out := e.exampleCopyStringReaderCall(n); out != "" {
			return out
		}
		if out := e.exampleLimitedReaderCopyCall(n); out != "" {
			return out
		}
		if out, ok := e.readerCall(n); ok {
			return out
		}
		if id := e.c.standardOrderedSliceRead(e.p, n); id != nil {
			return e.emitOrderedSliceRead(n, id)
		}
		if indexed := e.orderedIntSliceIndexCall(n); indexed != "" {
			return indexed
		}
		if extreme := e.orderedIntSliceExtremeCall(n); extreme != "" {
			return extreme
		}
		if compare := e.c.sortFindCalls[n]; compare != nil {
			return e.emitSortFindCall(n, compare)
		}
		if code := e.mapsCloneCall(n); code != "" {
			return code
		}
		if code := e.regexpQuoteMetaCall(n); code != "" {
			return code
		}
		if code := e.emitRegexpASCIIRunCall(n); code != "" {
			return code
		}
		if code := e.emitLiteralRegexCall(n); code != "" {
			return code
		}
		if code := e.literalNumericCall(n); code != "" {
			return code
		}
		if code := e.mapsEqualCall(n); code != "" {
			return code
		}
		if code := e.emitClosedStartupUTF8(n); code != "" {
			return code
		}
		if code := e.emitClosedStartupTrimPrefix(n); code != "" {
			return code
		}
		if code := e.emitNativeObservedAtoiCall(n); code != "" { return code }
		if code := e.emitDynamicDecimalAtoiCall(n); code != "" {
			return code
		}
		if code, ok := e.emitClosedGenericMapKeysCall(n); ok {
			return code
		}
		if code, ok := e.exactSlicesCall(n); ok {
			return code
		}
		if cmp := standardCompare(e.p, n); cmp != nil && e.c.pkgs["cmp"] == nil {
			return e.compareExactOrdered(n, cmp)
		}
		if n == e.boundedSelfCall && e.boundedSelfSpec != nil {
			return e.emitGenericCall(n, e.boundedSelfSpec)
		}
		if g := e.c.genericCalls[n]; g != nil {
			return e.emitGenericCall(n, g)
		}
		if id := genericCallee(n.Fun); id != nil {
			if fn, ok := info.Uses[id].(*types.Func); ok {
				sig := fn.Type().(*types.Signature)
				if sig.TypeParams().Len() != 0 {
					e.reject(id, "generic call has no collected specialization")
				}
				if h := e.c.testHelpers[fn]; h != nil {
					return e.object(fn, fn.Name()) + "(" + strings.Join(e.emitTestHelperArgs(n, sig, h), ", ") + ")"
				}
			}
		}
		if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok {
			if e.recursiveLocal != nil && info.ObjectOf(id) == e.recursiveLocal.v {
				return e.recursiveLocalCall(n, e.recursiveLocal)
			}
			if v, ok := info.ObjectOf(id).(*types.Var); ok {
				if p, tracked := e.formatReporters[v]; tracked {
					return e.emitFormatReporter(n, p)
				}
			}
			if v, ok := info.ObjectOf(id).(*types.Var); ok && e.closures[v] != nil {
				sig := v.Type().(*types.Signature)
				if sig.Params().Len() != len(n.Args) || n.Ellipsis.IsValid() {
					e.reject(n, "unsupported local closure call arity")
				}
				var args []string
				for i, a := range n.Args {
					p := sig.Params().At(i)
					if standardTestT(p.Type()) {
						if !e.testHandle(a) {
							e.reject(a, "test helper requires the current testing.T handle")
						}
						continue
					}
					args = append(args, e.eval(a, p.Type()))
				}
				for _, input := range e.liveStoredClosureInputs[v] {
					args = append(args, e.object(input, input.Name()))
				}
				return name(v.Name()) + "(" + strings.Join(args, ", ") + ")"
			}
		}
		if code := e.emitTerminalByteForward(n); code != "" {
			return code
		}
		if e.c.privateByteAppends[n] {
			return e.privateByteAppend(n)
		}
		if e.c.privateStringAppends[n] {
			return e.privateStringAppend(n)
		}
		if table := e.c.testByteTableAppends[n]; table != nil {
			return e.appendExtendedTestRows(n, table)
		}
		if e.c.defaultByteSpread[n] {
			e.checkNamedPanicOperands(n.Args, "default byte spread operands mix calls with potentially trapping operands")
			var host string
			if typedNilByteAppend(e.p, n) {
				host = "crate::go_slice::Slice::<u8>::default()"
			} else {
				host = e.eval(n.Args[0], info.TypeOf(n))
			}
			tail := e.checkedDefaultBytePrefix(n)
			if tail == "" {
				tail = e.evalReadOnlySlice(n.Args[1], info.TypeOf(n))
			}
			return "(" + host + ").append_slice(" + tail + ", 1, false)"
		}
		if id, ok := n.Fun.(*ast.Ident); ok {
			if obj, ok := info.Uses[id].(*types.Builtin); ok && obj.Name() == "append" &&
				e.ordinaryAnyCollections() && ordinaryAnyCollectionTag(info.TypeOf(n)) == "Array" && e.c.heapClasses == "" {
				e.reject(n, "closed recursive data append requires "+heapMode)
			}
			if obj, ok := info.Uses[id].(*types.Builtin); ok && obj.Name() == "append" && e.c.heapClasses != "" {
				q := e.sliceType(info.TypeOf(n), n)
				if q == nil {
					e.reject(n, "append result must be a supported slice")
				}
				w := int64(0)
				scan := false
				if e.ordinaryAnyCollections() && ordinaryAnyCollectionTag(q) == "Array" {
					// A Go interface is a two-word pointer-scanned element.
					w = types.SizesFor("gc", "amd64").Sizeof(q.Elem())
					scan = true
					e.checkSiblingTrapOrder(n.Args, "closed recursive data append operands mix calls with potentially trapping operands")
				} else if testRuneSlice(q.Elem()) {
					e.c.usesRuneTestValues = true
					// A copied []rune element is a three-word, scanning Go
					// header. The shared Rust handle keeps its live backing.
					w = types.SizesFor("gc", "amd64").Sizeof(q.Elem())
					scan = true
					e.checkSiblingTrapOrder(n.Args, "nested rune append operands mix calls with potentially trapping operands")
				} else if nestedByteSliceHeader(q.Elem()) {
					e.c.byteSliceHeaders = true
					w = types.SizesFor("gc", "amd64").Sizeof(q.Elem())
					scan = true
					e.checkSiblingTrapOrder(n.Args, "nested byte-slice append operands mix calls with potentially trapping operands")
				} else if st := e.sliceRecord(q.Elem(), n); st != nil {
					w = types.SizesFor("gc", "amd64").Sizeof(q.Elem())
					scan = recordContainsString(st)
				} else {
					g := e.basic(q.Elem(), n)
					w = map[string]int64{"bool": 1, "i8": 1, "u8": 1, "i16": 2, "u16": 2, "i32": 4, "u32": 4, "i64": 8, "u64": 8, "crate::go_string::Str": 16}[g]
					scan = g == "crate::go_string::Str"
				}
				if w <= 0 {
					e.reject(n, "missing element allocation policy")
				}
				e.checkNamedPanicOperands(n.Args, "append operands mix calls with potentially trapping operands")
				var host string
				if typedNilByteAppend(e.p, n) {
					if !e.c.typedNilByteAppendOrder {
						e.reject(n, "typed nil byte append requires the checked source graph")
					}
					// Use the same nil header and growth path as ordinary
					// append to a zero []byte. Do not manufacture an empty
					// allocated backing when the spread is empty.
					host = "crate::go_slice::Slice::<u8>::default()"
				} else {
					host = e.eval(n.Args[0], info.TypeOf(n))
					if v := e.byteLoopMoves[n]; v != nil {
						place := e.object(v, v.Name())
						if host == "("+place+").clone()" {
							host = place
						}
					}
				}
				params := fmt.Sprintf(", %d, %t", w, scan)
				if n.Ellipsis.IsValid() {
					if tail, ok := ast.Unparen(n.Args[1]).(*ast.CallExpr); ok && e.c.pointerZeroTailMakes[tail] {
						e.c.usesPointerZeroTail = true
						return "(" + host + ").append_zero_tail((" + e.eval(tail.Args[1], nil) + ") as i64)"
					}
					if types.Identical(q.Elem(), types.Typ[types.Byte]) && goStr(info.TypeOf(n.Args[1])) {
						// An emitted Go string owns immutable bytes. Keep its evaluated
						// header alive for the duration of the copy, after evaluating
						// the destination once and before mutating its backing.
						e.c.usesStringAppend = true
						tail := e.eval(n.Args[1], nil)
						if e.ordinaryJSONNumber(info.TypeOf(n.Args[1])) {
							tail = "(" + tail + ").into_text()"
						}
						return "(" + host + ").append_borrowed_values((" + tail + ").bytes()" + params + ")"
					}
					tail := e.sliceType(info.TypeOf(n.Args[1]), n)
					if tail == nil || !types.Identical(q.Elem(), tail.Elem()) {
						e.reject(n, "append spread requires matching slice element types")
					}
					if e.endianTemps != nil {
						if v := e.endianTemps.spread[n]; v != nil {
							e.c.usesBoundedByteArrayAppend = true
							return "(" + host + ").append_borrowed_values(&" + e.object(v, v.Name()) + ".get()" + params + ")"
						}
					}
					// Read a bounded, whole package-level byte array by value. The
					// Rust array is the Go snapshot, including if the destination
					// expression had effects. No slice header or heap array is needed.
					if view, global := e.readOnlyStaticArrayView(n.Args[1]); global != nil && view.Low == nil && view.High == nil && view.Max == nil && types.Identical(q.Elem(), types.Typ[types.Byte]) {
						arr, ok := global.Type().(*types.Array)
						if ok && arr.Len() <= 64 {
							e.c.usesBoundedByteArrayAppend = true
							return "(" + host + ").append_borrowed_values(&(" + e.globalRead(global) + ")" + params + ")"
						}
					}
					return "(" + host + ").append_slice(" + e.evalReadOnlySlice(n.Args[1], info.TypeOf(n)) + params + ")"
				}
				var v []string
				for _, a := range n.Args[1:] {
					v = append(v, e.eval(a, q.Elem()))
				}
				if donor := e.terminalWordAppend[n]; donor != nil {
					place := e.object(donor, donor.Name())
					if host == "("+place+").clone()" {
						e.c.usesTerminalWordAppend = true
						return place + ".append_terminal_words(&[" + strings.Join(v, ", ") + "])"
					}
				}
				// The receiver is evaluated first; the stack array then materializes
				// every operand exactly once before any destination backing is borrowed.
				// Bound the temporary so very large append lists keep heap staging.
				shortBytes := len(v) > 0 && len(v) <= 16 && types.Identical(q.Elem(), types.Typ[types.Byte])
				singleInt := len(v) == 1 && types.Identical(q.Elem(), types.Typ[types.Int])
				// A plain []int32 (also []rune) has the same scalar staging
				// proof. Keep defined slice and element types on their old path.
				singleInt32 := false
				if len(v) == 1 && types.Identical(q.Elem(), types.Typ[types.Int32]) {
					_, singleInt32 = types.Unalias(info.TypeOf(n)).(*types.Slice)
				}
				if shortBytes || singleInt || singleInt32 {
					if shortBytes || singleInt {
						e.c.usesLegacyStackAppend = true
					}
					if e.c.stackAppendSites == nil {
						e.c.stackAppendSites = make(map[*ast.CallExpr]bool)
					}
					e.c.stackAppendSites[n] = true
					receiver := "(" + host + ")"
					if plan := e.terminalByteAppend; shortBytes && plan != nil && plan.call == n {
						place := e.object(plan.buf, plan.buf.Name())
						if host == "("+place+").clone()" {
							e.c.usesTerminalByteAppend = true
							return place + ".append_terminal_bytes(&[" + strings.Join(v, ", ") + "])"
						}
					}
					if donor := e.localRuneHeaderMoves[n]; singleInt32 && donor != nil {
						place := e.object(donor, donor.Name())
						if host == "(" + place + ").clone()" {
							receiver = place
						}
					}
					return receiver + ".append_borrowed_values(&[" + strings.Join(v, ", ") + "]" + params + ")"
				}
				return "(" + host + ").append_values(vec![" + strings.Join(v, ", ") + "]" + params + ")"
			}
		}
		if n.Ellipsis.IsValid() {
			var target types.Object
			switch f := ast.Unparen(n.Fun).(type) {
			case *ast.Ident:
				target = info.ObjectOf(f)
			case *ast.SelectorExpr:
				target = info.ObjectOf(f.Sel)
			}
			if f, ok := target.(*types.Func); !ok || f.Pkg() == nil || e.c.pkgs[f.Pkg().Path()] == nil {
				e.reject(n, "variadic spread requires a translated direct function or method")
			}
		}
		if info.Types[n.Fun].IsType() {
			if code := e.lexicalTestNilRecordSlice(n); code != "" {
				return code
			}
			if code := e.emitStockFloatCast(n); code != "" {
				return code
			}
			dst, src := info.TypeOf(n), info.TypeOf(n.Args[0])
			if code := e.ordinaryJSONNumberCast(dst, src, n.Args[0]); code != "" {
				return code
			}
			if e.recursiveAnyType(dst) || e.ordinaryAnyType(dst) {
				return e.eval(n.Args[0], dst)
			}
			if e.plainAliasConversion(n, dst, src) {
				return e.eval(n.Args[0], nil)
			}
			if e.identicalNamedMapCast(src, dst, n) {
				return e.eval(n.Args[0], nil)
			}
			if e.identicalSliceHeaderCast(src, dst, n) {
				e.c.usesSliceHeaderCast = true
				return e.eval(n.Args[0], nil)
			}
			if p := e.scalarIface(dst); e.c.closedValueIfaceOrder && p != nil && p.recordValues != nil {
				return e.eval(n.Args[0], dst)
			}
			if goError(dst) {
				return e.eval(n.Args[0], dst)
			}
			if e.genericName != "" {
				tv := info.Types[n.Args[0]]
				if tv.Value != nil && (tv.Value.Kind() == constant.Int || tv.Value.Kind() == constant.Float) {
					if b, ok := dst.(*types.Basic); ok && b.Info()&types.IsInteger != 0 {
						tv.Value = constant.ToInt(tv.Value)
						if tv.Value.Kind() != constant.Int {
							e.reject(n, "generic integer constant conversion is not exact")
						}
						return e.constant(tv, n, dst)
					}
					if goFloat64(dst) {
						return e.constant(tv, n, dst)
					}
				}
			}

			if input := localRuneSliceInput(e.p, n); input != nil {
				if e.c.localRuneSlices[n] != input {
					e.reject(n, "string to []rune requires local contents-only uses")
				}
				e.c.usesSlice = true
				return "crate::go_string::local_runes_from_string(" + e.eval(input, types.Typ[types.String]) + ")"
			}
			if code, ok := e.runeTextConversion(n); ok {
				return code
			}
			if code := e.emitNamedTextElementSnapshot(n); code != "" {
				return code
			}
			if input := e.c.returnedRuneBytes[n]; input != nil {
				e.c.usesSlice, e.c.usesReturnedRuneBytes = true, true
				e.checkSiblingTrapOrder([]ast.Expr{input}, "returned rune bytes mix calls with potentially trapping operands")
				return "crate::go_slice::returned_rune_bytes(" + e.eval(input, nil) + ")"
			}
			if goBytes(dst) && goStr(src) {
				e.c.usesSlice = true
				if e.c.testByteCapFacts[n] == testByteStackTemp {
					e.c.usesTestByteCapTmp = true
					return "crate::go_slice::Slice::from_go_test_tmp32(&(" + e.eval(n.Args[0], nil) + "))"
				}
				if e.c.testByteCapFacts[n] == testByteHeapCopy {
					e.c.usesTestByteCapHeap = true
					return "crate::go_slice::stored_string_bytes(" + e.eval(n.Args[0], nil) + ")"
				}
				if e.c.storedStringBytes[n] {
					return "crate::go_slice::stored_string_bytes(" + e.eval(n.Args[0], nil) + ")"
				}
				return "crate::go_slice::Slice::literal((" + e.eval(n.Args[0], nil) + ").bytes().to_vec())"
			}
			if input := e.ownedByteSnapshotInput(n); input != nil {
				e.c.usesSliceHeaderCast = e.c.usesSliceHeaderCast || e.namedByteSnapshot(src, dst)
				// Str::new owns a fresh byte snapshot. The slice borrow lives
				// only through that constructor, after the input was evaluated.
				return "(" + e.eval(input, nil) + ").with_values(crate::go_string::Str::new)"
			}
			to := e.basic(info.TypeOf(n), n)
			from := e.basic(info.TypeOf(n.Args[0]), n)
			if to == "f32" || from == "f32" {
				d, dok := types.Unalias(dst).(*types.Basic)
				f, fok := types.Unalias(src).(*types.Basic)
				if !dok || !fok || d.Info()&types.IsFloat == 0 || f.Info()&types.IsFloat == 0 {
					e.reject(n, "binary32 dynamic conversion requires exact floating-point operands")
				}
				if to == from {
					return e.eval(n.Args[0], nil)
				}
				return "(" + e.eval(n.Args[0], nil) + " as " + to + ")"
			}
			if to == from && (to == "bool" || to == "f64" || goStr(dst) && goStr(src)) {
				return e.eval(n.Args[0], nil)
			}
			if (to[0] == 'i' || to[0] == 'u') && (from[0] == 'i' || from[0] == 'u') {
				if style.minimum != 0 {
					arg := e.readableConditionOperand(n.Args[0], nil, rustConditionStyle{minimum: rustCast})
					return style.enclose(arg+" as "+to, rustCast)
				}
				return "(" + e.eval(n.Args[0], nil) + " as " + to + ")"
			}
			e.reject(n, "unsupported conversion")
		}
		if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok {
			if recv, ok := ast.Unparen(sel.X).(*ast.SelectorExpr); ok {
				if id, ok := ast.Unparen(recv.X).(*ast.Ident); ok {
					if pkg, ok := info.Uses[id].(*types.PkgName); ok && pkg.Imported().Path() == "encoding/binary" && info.Selections[sel] != nil {
						var endian string
						switch recv.Sel.Name {
						case "BigEndian":
							endian = "be"
						case "LittleEndian":
							endian = "le"
						}
						sig := info.TypeOf(n.Fun).(*types.Signature)
						method := sel.Sel.Name
						width := strings.TrimPrefix(strings.TrimPrefix(method, "Put"), "Uint")
						if endian != "" && (width == "16" || width == "32" || width == "64") &&
							(method == "Uint"+width || method == "PutUint"+width) && len(n.Args) == sig.Params().Len() {
							e.c.usesEndian, e.c.usesStd, e.c.usesSlice = true, true, true
							if code := e.emitReceiverEndianRead(n, endian); code != "" {
								return code
							}
							args := make([]string, len(n.Args))
							for i, a := range n.Args {
								args[i] = e.eval(a, sig.Params().At(i).Type())
							}
							verb := "read"
							if len(args) == 2 {
								verb = "put"
							}
							if e.endianTemps != nil {
								if v := e.endianTemps.store[n]; v != nil {
									return e.object(v, v.Name()) + ".set((" + args[1] + ").to_" + endian + "_bytes())"
								}
							}
							adapter := verb + "_" + endian + width
							return "crate::go_std::" + adapter + "(" + e.lowerEndianReadOperand(n, recv, info.Selections[sel], pkg.Imported(), adapter) + strings.Join(args, ", ") + ")"
						}
					}
				}
			}
			if m := info.Selections[sel]; goError(info.TypeOf(sel.X)) && m != nil && m.Kind() == types.MethodVal && m.Obj().Name() == "Error" && len(n.Args) == 0 {
				value := "(" + e.eval(sel.X, nil) + ").as_ref().expect(" + quote("nil Go error") + ")"
				if e.c.usesErrorValues() {
					return value + ".text()"
				}
				return value + ".as_ref().clone()"
			}
			if f, ok := info.Uses[sel.Sel].(*types.Func); ok && f.Pkg() != nil && f.Pkg().Path() == "errors" && f.Name() == "New" && len(n.Args) == 1 && goError(info.TypeOf(n)) {
				if pkg, ok := ast.Unparen(sel.X).(*ast.Ident); ok {
					if pn, ok := info.Uses[pkg].(*types.PkgName); ok && pn.Imported() == f.Pkg() && e.c.pkgs["errors"] == nil {
						return e.newTextError(e.eval(n.Args[0], types.Typ[types.String]))
					}
				}
			}
			if id, ok := sel.X.(*ast.Ident); ok {
				if pkg, ok := info.Uses[id].(*types.PkgName); ok && e.c.pkgs[pkg.Imported().Path()] == nil {
					var adapter string
					switch pkg.Imported().Path() + "." + sel.Sel.Name {
					case "encoding/binary.Read":
						return e.fixedScalarBinaryRead(n, sel, pkg.Imported())
					case "encoding/binary.Write":
						return e.fixedScalarBinaryWrite(n, sel, pkg.Imported())
					case "math.Abs", "math.Inf", "math.Min", "math.Max", "math.Hypot", "math.Sqrt", "math.Remainder", "math.Nextafter", "math.Sin", "math.Cos", "math.Tan", "math.Asin", "math.Atan":
						fn, ok := info.Uses[sel.Sel].(*types.Func)
						if !ok || fn.Pkg() != pkg.Imported() {
							e.reject(n, "wrong typed origin for math adapter")
						}
						if e.c.exactFloatMath == nil {
							e.c.exactFloatMath = map[string]bool{}
						}
						return e.exactFloatMath(n, fn)
					case "math.Floor":
						if len(n.Args) != 1 {
							e.reject(n, "invalid math.Floor call")
						}
						e.checkSiblingTrapOrder(n.Args, "math.Floor arguments mix calls with potentially trapping operands")
						e.markFloat()
						e.c.usesFloor = true
						return exactStockUnaryFloatValue("Floor", e.eval(n.Args[0], types.Typ[types.Float64]))
					case "strconv.FormatFloat":
						return e.emitFixedFloatString(n)
					case "reflect.DeepEqual":
						if out := e.emitConcreteIntDeepEqual(n); out != "" {
							return out
						}
						if out := e.emitLocalIntMatrixTestEqual(n); out != "" {
							return out
						}
						return e.equalTestValues(n)
					case "fmt.Sprintf":
						return "crate::go_string::Str::new(&" + e.formatBytes(n, false) + ")"
					case "sort.Stable":
						return e.sortStable(n)
					case "sort.Sort", "sort.IsSorted":
						return e.sortInterface(n, sel.Sel.Name)
					case "sort.Ints":
						return e.emitStockSortInts(n, pkg.Imported())
					case "sort.SearchInts":
						return e.emitStockSearchInts(n, pkg.Imported())
					case "sort.Search":
						if len(n.Args) != 2 {
							e.reject(n, "sort.Search requires length and inline predicate")
						}
						fn, ok := ast.Unparen(n.Args[1]).(*ast.FuncLit)
						if !ok {
							e.reject(n.Args[1], "sort.Search requires inline predicate")
						}
						sig, ok := info.TypeOf(fn).(*types.Signature)
						if !ok || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 || !types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int]) || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool]) || sig.Results().At(0).Name() != "" {
							e.reject(fn, "sort.Search requires func(int) bool with unnamed result")
						}
						index := sig.Params().At(0)
						// The inline predicate binds its parameter directly as an i64.
						// A slot-backed binding would need its own per-call lowering.
						if e.slots[index] {
							e.reject(fn, "sort.Search requires a non-addressed inline predicate parameter")
						}
						param := "_g_search_index"
						if arg := index.Name(); arg != "" && arg != "_" {
							param = name(arg)
						}
						child := e
						child.naked, child.loopExit, child.loopNext = "", "", ""
						child.loopLabels = nil
						e.checkSearchCaptures(fn)
						e.c.usesStd, e.c.usesSlice, e.c.usesSearch = true, true, true
						return "crate::go_std::search(" + e.eval(n.Args[0], types.Typ[types.Int]) + ", |mut " + param + ": i64| -> bool {\n" + child.seq(fn.Body.List, types.Typ[types.Bool]) + "})"
					case "strings.ToLower":
						adapter = "strings_to_lower"
						e.c.usesUnicodeLower = true
					case "strings.Cut":
						adapter = "strings_cut"
						e.c.usesStringCut = true
					case "strings.HasPrefix":
						adapter = "strings_has_prefix"
						e.c.usesStringPrefix = true
					case "math/bits.Len64":
						fn, _ := info.Uses[sel.Sel].(*types.Func)
						if !e.exactBitsLen64Call(n, fn) {
							e.reject(n, "wrong typed origin or call form for bits.Len64 adapter")
						}
						adapter = "bits_len64"
						e.c.usesBitsLen64 = true
					case "hash/adler32.Checksum":
						if !e.stockAdler32ChecksumCall(n) {
							e.reject(n, "wrong typed origin or call form for Adler-32 checksum adapter")
						}
						adapter = "adler32_checksum"
						e.c.usesAdler32Checksum = true
					case "hash/crc32.ChecksumIEEE":
						fn, ok := info.Uses[sel.Sel].(*types.Func)
						if !ok || fn.Pkg() != pkg.Imported() {
							e.reject(n, "wrong typed origin for ChecksumIEEE adapter")
						}
						e.checkSiblingTrapOrder(n.Args, "ChecksumIEEE argument mixes calls with potentially trapping operands")
						adapter = "checksum_ieee"
						e.c.usesChecksumIEEE = true
					case "encoding/binary.PutVarint", "encoding/binary.Varint":
						fn, ok := info.Uses[sel.Sel].(*types.Func)
						if !ok || fn.Pkg() != pkg.Imported() || pkg.Imported().Scope().Lookup(fn.Name()) != fn {
							e.reject(n, "wrong typed origin for signed binary varint adapter")
						}
						adapter = "varint"
						if fn.Name() == "PutVarint" {
							e.checkSiblingTrapOrder(n.Args, "PutVarint arguments mix calls with potentially trapping operands")
							adapter = "put_varint"
						}
						e.c.usesBinaryVarint, e.c.usesSignedBinaryVarint = true, true
					case "encoding/binary.PutUvarint":
						adapter = "put_uvarint"
						e.c.usesBinaryVarint = true
					case "encoding/binary.Uvarint":
						adapter = "uvarint"
						e.c.usesBinaryVarint = true
					case "strings.Contains":
						adapter = "strings_contains"
						e.c.usesContains = true
					case "unicode.IsSpace":
						e.checkSiblingTrapOrder(n.Args, "unicode.IsSpace argument mixes calls with potentially trapping operands")
						adapter = "unicode_is_space"
						e.c.stringScans |= stringUnicodeIsSpace
					case "strings.Fields":
						adapter = "strings_fields"
						e.c.stringScans |= stringFields
					case "strings.Index":
						adapter = "strings_index"
						e.c.stringScans |= stringIndex
					case "strings.IndexRune":
						return e.emitASCIIIndexRune(n, sel, pkg.Imported())
					case "strings.IndexAny":
						adapter = "strings_index_any"
						e.c.stringScans |= stringIndexAny
					case "os.ReadFile":
						return e.fixtureReadFile(n, sel, pkg.Imported())
					case "strings.SplitAfter":
						adapter = "strings_split_after"
						e.c.searchPrimitives |= stringSplitAfter
					case "strings.TrimSpace":
						adapter = "strings_trim_space"
						e.c.searchPrimitives |= stringTrimSpace
					case "bytes.Index":
						adapter = "bytes_index"
						e.c.searchPrimitives |= byteIndex
					case "bytes.HasSuffix":
						adapter = "bytes_has_suffix"
						e.c.searchPrimitives |= byteHasSuffix
					case "strings.Join":
						adapter = "strings_join"
						e.c.usesJoin = true
					case "bytes.HasPrefix":
						adapter = "has_prefix"
						e.c.usesBytesCompare = true
					case "bytes.Equal":
						adapter = "equal_bytes"
						e.c.usesBytesCompare = true
						if e.c.privateTestBytesEqual[n] || e.c.localTestBufferEquals[n] {
							// Exact test contents proof certified a fresh conversion
							// or immediate live-view operand. Also allow its
							// direct frozen literal operand, never a dynamically
							// projected legacy benchmark fixture.
							for i, arg := range n.Args {
								if fixture := e.c.projectedTestBytes[e.globalVar(arg)]; fixture != nil && fixture.literal {
									e.noteTestFixtureReadArg(n, i)
								}
							}
						}
					case "bytes.Repeat":
						adapter = "repeat_bytes"
						e.c.usesBytesRepeat = true
					case "bytes.IndexByte":
						if code := e.emitReceiverIndexByte(n); code != "" {
							return code
						}
						adapter = "index_byte"
						e.c.usesByteIndexByte = true
					case "unicode/utf8.RuneCountInString":
						fn, ok := info.Uses[sel.Sel].(*types.Func)
						if !ok || fn.Pkg() != pkg.Imported() {
							e.reject(n, "wrong typed origin for RuneCountInString")
						}
						adapter = "string_rune_count"
						e.c.stringScans |= stringRuneCount
					case "unicode/utf8.Valid":
						adapter = "valid_utf8"
					case "encoding/json.Valid":
						adapter = "valid_json"
						e.c.usesJSON = true
					case "strconv.AppendInt":
						return e.emitDecimalAppendInt(n)
					case "strconv.AppendFloat":
						return e.emitNativeAppendFloat(n)
					case "strconv.FormatInt":
						return e.formatInt10(n, sel, pkg.Imported())
					case "strconv.Itoa":
						return e.emitDecimalItoa(n)
					case "strconv.ParseUint":
						val := func(a ast.Expr, w string) bool { v := info.Types[a].Value; return v != nil && v.ExactString() == w }
						switch {
						case e.isDecimalUint64Call(n):
							adapter = "parse_uint64_decimal"
							e.c.usesParseUintDecimal64 = true
						case len(n.Args) == 3 && val(n.Args[1], "16") && val(n.Args[2], "16"):
							adapter = "parse_uint16_hex"
						default:
							e.reject(n, "ParseUint requires constant base 16 and bit size 16 or constant base 10 and bit size 64")
						}
						e.c.usesLegacyParseError = true
					}
					if adapter != "" {
						e.c.usesStd = true
						e.c.usesSlice = true
						if adapter == "strings_cut" || adapter == "strings_has_prefix" {
							e.checkSiblingTrapOrder(n.Args, "string adapter arguments mix calls with potentially trapping operands")
						}
						sig := info.TypeOf(n.Fun).(*types.Signature)
						if len(n.Args) != sig.Params().Len() {
							e.reject(n, "unsupported standard library call form")
						}
						// The other two ParseUint operands were proved constant. With a
						// direct builtin string([]byte) conversion, there are no later
						// operand effects and no parser callback that could mutate the
						// window. Preserve ordinary evaluation of the complete slice
						// expression (including bounds and side effects) before borrowing.
						if adapter == "parse_uint16_hex" && e.genericName == "" && !e.test {
							if cv, ok := ast.Unparen(n.Args[0]).(*ast.CallExpr); ok {
								if b := byteSnapshotInput(e.p, cv); b != nil &&
									types.Identical(info.TypeOf(cv), types.Typ[types.String]) &&
									types.Identical(info.TypeOf(b), types.NewSlice(types.Typ[types.Byte])) {
									e.c.usesBorrowedParseHex = true
									return "(" + e.eval(b, nil) + ").with_values(crate::go_std::parse_uint16_hex_bytes)"
								}
							}
						}
						var args []string
						for i, a := range n.Args {
							if (adapter == "parse_uint16_hex" || adapter == "parse_uint64_decimal") && i > 0 {
								break
							}
							if adapter == "bytes_index" || adapter == "bytes_has_suffix" ||
								i == 1 && adapter == "has_prefix" {
								args = append(args, e.evalReadOnlySlice(a, sig.Params().At(i).Type()))
								continue
							}
							if adapter == "strings_join" && i == 0 {
								args = append(args, e.evalTableRead(a))
								continue
							}
							args = append(args, e.eval(a, sig.Params().At(i).Type()))
						}
						if adapter == "strings_has_prefix" {
							if literal, ok := e.constantStringBytes(n.Args[1]); ok {
								return "(" + args[0] + ").bytes().starts_with(" + literal + ")"
							}
						}
						return "crate::go_std::" + adapter + "(" + e.lowerStdlibCallOperand(n, adapter) + strings.Join(args, ", ") + ")"
					}
				}
			}
			if id, ok := sel.X.(*ast.Ident); ok {
				if obj, ok := info.Uses[id].(*types.PkgName); ok && obj.Imported().Path() == "fmt" && sel.Sel.Name == "Errorf" && e.c.pkgs["fmt"] == nil {
					return e.newTextError("crate::go_string::Str::new(&" + e.formatBytes(n, false) + ")")
				}
				if obj, ok := info.Uses[id].(*types.PkgName); ok && obj.Imported().Path() == "fmt" && sel.Sel.Name == "Println" {
					if e.example && !e.skipPanicOrder {
						e.checkSiblingTrapOrder(n.Args, "Example stdout arguments mix calls with potentially trapping operands")
					}
					e.checkNamedPanicOperands(n.Args, "fmt.Println mixes calls with potentially trapping operands")
					var args []string
					for _, arg := range n.Args {
						t := info.TypeOf(arg)
						if e.example && e.c.pkgs["fmt"] == nil && types.Identical(t, types.NewSlice(types.Typ[types.Int])) {
							if len(n.Args) != 1 {
								e.reject(arg, "Example stdout integer slice requires a single fmt.Println argument")
							}
							e.c.usesExampleIntSlice = true
							args = append(args, "crate::go_example::render_ints(&("+e.eval(arg, nil)+"))")
							continue
						}
						if e.example && e.c.pkgs["fmt"] == nil && goBytes(t) && len(n.Args) == 1 {
							e.c.usesExampleByteSlice = true
							e.c.noteByteContentsArgument(arg)
							args = append(args, "crate::go_example::render_bytes(&("+e.eval(arg, nil)+"))")
							continue
						}
						if goFloat32(t) {
							e.reject(arg, "Go binary32 formatting not lowered")
						}
						if goFloat64(t) {
							if e.example && e.c.pkgs["fmt"] == nil {
								if fn := e.staticFixedFloatStringer(t); fn != nil {
									args = append(args, e.emitStaticTestStringer(arg, t, fn, e.eval(arg, nil)))
									continue
								}
							}
							e.reject(arg, "Go binary64 formatting not lowered")
						}
						if e.nominalScalar(t) != nil {
							e.reject(arg, "formatting named scalars requires Go fmt method dispatch")
						}
						e.basic(t, arg)
						argCode := e.eval(arg, nil)
						if !goStr(t) {
							argCode = "crate::go_string::display(" + argCode + ")"
						}
						args = append(args, argCode)
					}
					return "crate::go_string::line(&[" + strings.Join(args, ", ") + "])"
				} else if e.testHandle(sel.X) {
					m := info.Selections[sel]
					if m == nil || m.Kind() != types.MethodVal || m.Obj().Pkg() == nil || m.Obj().Pkg().Path() != "testing" {
						e.reject(sel, "not a standard testing.T method")
					}
					switch sel.Sel.Name {
					case "Run":
						return e.runSubtest(n)
					case "Helper":
						if len(n.Args) != 0 {
							e.reject(n, "Helper requires no arguments")
						}
						return "()"
					case "Logf":
						return e.testLogf(n)
					case "Log":
						e.c.usesPlainTestControl = true
						e.checkTestPrintOrder(n)
						return e.testLogLine(e.plainTestLine(n))
					case "Fail":
						e.c.usesPlainTestControl = true
						if len(n.Args) != 0 {
							e.reject(n, "Fail requires no arguments")
						}
						return "{ " + e.markTestFailure() + " }"
					case "Fatalf":
						return e.testFormatted(n, true)
					case "Error":
						e.checkTestPrintOrder(n)
						if code := e.readableLiteralTestFailure(n, false); code != "" {
							return code
						}
						return e.testPlainError(n)
					case "Fatal":
						e.checkTestPrintOrder(n)
						if code := e.readableLiteralTestFailure(n, true); code != "" {
							return code
						}
						if len(n.Args) == 1 && goError(info.TypeOf(n.Args[0])) && !e.explicitNilError(n.Args[0]) {
							return e.testFatalError(n.Args[0])
						}
						if e.extendedPlainTestArgs(n) {
							return e.testPrintln(n, true)
						}
					case "Errorf":
					default:
						e.reject(sel, "unsupported operation on forwarded testing.T")
					}
					if sel.Sel.Name == "Errorf" {
						if len(n.Args) != 2 || !goStr(info.TypeOf(n.Args[1])) || e.nominalScalar(info.TypeOf(n.Args[1])) != nil {
							return e.testErrorf(n)
						}
						v := info.Types[n.Args[0]].Value
						if v == nil || v.Kind() != constant.String {
							e.reject(n, "Errorf requires a constant format")
						}
						f := constant.StringVal(v)
						if !utf8.ValidString(f) || strings.Count(f, "%") != 1 || !strings.HasSuffix(f, "%q") {
							return e.testErrorf(n)
						}
						e.checkTestPrintOrder(n)
						return "{ let _msg = crate::go_string::go_quote(&" + e.eval(n.Args[1], nil) + "); " + e.markTestFailure() + " eprintln!(\"{}{}\", " + quote(strings.TrimSuffix(f, "%q")) + ", String::from_utf8_lossy(&_msg)); }"
					}
					var args []string
					for _, arg := range n.Args {
						if goFloat32(info.TypeOf(arg)) {
							e.reject(arg, "Go binary32 formatting not lowered")
						}
						if goFloat64(info.TypeOf(arg)) {
							e.reject(arg, "Go binary64 formatting not lowered")
						}
						if e.nominalScalar(info.TypeOf(arg)) != nil {
							e.reject(arg, "formatting named scalars requires Go fmt method dispatch")
						}
						e.basic(info.TypeOf(arg), arg)
						args = append(args, e.eval(arg, nil))
					}
					if e.c.usesSubtests {
						return "{ eprintln!(" + quote(strings.TrimSpace(strings.Repeat("{} ", len(args)))) + joinArgs(args) + "); " + e.markTestFailure() + " std::panic::resume_unwind(Box::new(crate::go_subtest::Fatal)); }"
					}
					return "panic!(" + quote(strings.TrimSpace(strings.Repeat("{} ", len(args)))) + joinArgs(args) + ")"
				}
			}
		}
		if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok {
			if m := info.Selections[sel]; m != nil && m.Kind() != types.FieldVal {
				if out := e.zeroFieldWordCall(n, sel, m); out != "" {
					return out
				}
				return e.methodCall(n, sel, m)
			}
		}

		// Go permits parentheses around builtin print. Resolve the underlying
		// name by object identity without changing other callee dispatch.
		if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok && info.Uses[id] == types.Universe.Lookup("print") {
			return e.builtinDebugPrint(n, false)
		}
		// Accept a parenthesized spelling only where the typed planning and
		// normal builtin emitter agree. Preserve original typed AST nodes.
		builtinFun := n.Fun
		if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok {
			obj := info.Uses[id]
			switch {
			case obj == types.Universe.Lookup("new") && len(n.Args) == 1 && !n.Ellipsis.IsValid():
				// Both zero-value new(T) and value new(v) use the existing
				// typed constructors and their own shape/budget checks.
				arg := info.Types[ast.Unparen(n.Args[0])]
				if arg.IsType() || arg.IsValue() {
					builtinFun = id
				}
			case obj == types.Universe.Lookup("len") && e.namedSliceLengthBuiltin == n:
				builtinFun = id
			case obj == types.Universe.Lookup("println") && e.c.eagerScalarPrintlnSites[n]:
				builtinFun = id
			}
		}
		if id, ok := builtinFun.(*ast.Ident); ok {
			if b, ok := info.Uses[id].(*types.Builtin); ok {
				switch b.Name() {
				case "make":
					if m := e.mapType(info.TypeOf(n), n); m != nil {
						value := "<" + e.valueType(m, n) + ">::literal(vec![])"
						if len(n.Args) == 2 {
							hint := e.eval(n.Args[1], nil)
							if e.canReserveStringMap(m, n.Args[1]) {
								e.c.usesSliceLenMapHint = true
								return "<" + e.valueType(m, n) + ">::with_slice_len_hint(" + hint + ")"
							}
							return "{let _ = " + hint + "; " + value + "}"
						}
						return value
					}
					if len(n.Args) >= 2 && len(n.Args) <= 3 && e.sliceType(info.TypeOf(n), n) != nil {
						target := "<" + e.valueType(info.TypeOf(n), n) + ">"
						if len(n.Args) == 3 {
							e.checkNamedPanicOperands(n.Args[1:], "slice make mixes calls with potentially trapping operands")
							return "{ let _g_mk_len = " + e.eval(n.Args[1], nil) + "; let _g_mk_cap = " + e.eval(n.Args[2], nil) + "; " + target + "::make(usize::try_from(_g_mk_len).expect(\"slice length out of range\"), Some(usize::try_from(_g_mk_cap).expect(\"slice capacity out of range\"))) }"
						}
						return target + "::make(" + e.index(n.Args[1]) + ", None)"
					}
				case "new":
					if a := valueArrayNew(info, n); a != nil && e.production() && e.genericName == "" {
						if !e.valueArrayNewSites[n] {
							e.reject(n, "array new(value) requires a checked function array value budget")
						}
						e.arrayPointerType(a, n)
						return "crate::go_slice::ArrayField::from_array(" + e.eval(n.Args[0], a) + ").address()"
					}
                    if r:=e.recursivePointer(info.TypeOf(n));r!=nil&&len(n.Args)==1{
                        if !info.Types[n.Args[0]].IsType(){e.reject(n,"recursive new requires a zero record constructor")}
                        return "<"+e.valueType(info.TypeOf(n),n)+">::new_with(Default::default)"
                    }
					if el := e.slotPointerElem(info.TypeOf(n)); el != nil && len(n.Args) == 1 {
						initializer := e.zero(el, n)
						if !info.Types[n.Args[0]].IsType() {
							initializer = e.eval(n.Args[0], el)
						}
						return "<" + e.valueType(info.TypeOf(n), n) + ">::new(" + initializer + ")"
					}
				case "panic":
					if out := e.startupFmtNominalPanic(n); out != "" {
						return out
					}
					if len(n.Args) == 1 && e.ordinaryJSONNumber(info.TypeOf(n.Args[0])) {
						e.reject(n, "panic with a nominal json.Number payload is not lowered")
					}
					if out := e.immediateScalarStringPanic(n); out != "" {
						return out
					}
					if out := e.terminalIntegerPanic(n); out != "" {
						return out
					}
					if out := e.terminalTextPanic(n); out != "" {
						return out
					}
					if payload, ok := e.c.defaultIntPackagePanics[n]; ok {
						e.c.usesTerminalTextPanic = true
						return "crate::go_terminal_text_panic::raise(" + rustByteLiteral(payload) + ")"
					}
					if e.c.closedPackageInit != nil && e.c.closedPackageInit.terminalStringPanic &&
						ordinaryPackageInitStringPanic(info, n) {
						e.c.usesTerminalTextPanic = true
						return "crate::go_terminal_text_panic::raise((" + e.eval(n.Args[0], nil) + ").bytes())"
					}
					if len(n.Args) == 1 {
						if kind := e.runtimeArithmeticArgument(n.Args[0]); kind != "" {
							return "crate::go_arithmetic::raise(crate::go_arithmetic::ArithmeticPanic::" + kind + ")"
						}
						if p := e.taggedErrorPlan(info.TypeOf(n.Args[0])); p != nil && p.stringValue {
							e.markTypedPanic()
							return fmt.Sprintf("crate::go_typed_panic::panic_named_str(%d, %s, %s)", p.id, quote(p.name), e.eval(n.Args[0], nil))
						}
					}
					if len(n.Args) == 1 && goStr(info.TypeOf(n.Args[0])) && e.nominalScalar(info.TypeOf(n.Args[0])) == nil {
						return "panic!(\"{}\", " + e.eval(n.Args[0], nil) + ")"
					}
					if e.c.lexicalPaths != nil && len(n.Args) == 1 && goError(info.TypeOf(n.Args[0])) {
						e.reject(n, lexicalPathFeature+" does not lower reachable or unproved panic(error)")
					}
				case "println":
					return e.builtinPrintln(n)
				case "delete", "clear":
					if len(n.Args) > 0 {
						if m := e.mapType(info.TypeOf(n.Args[0]), n); m != nil {
							code := "(" + e.eval(n.Args[0], nil) + ")." + b.Name() + "("
							if b.Name() == "delete" {
								code += "&(" + e.eval(n.Args[1], m.Key()) + ")"
							}
							return code + ")"
						}
					}
				case "copy":
					if len(n.Args) == 2 && e.sliceType(info.TypeOf(n.Args[0]), n) != nil && e.sliceType(info.TypeOf(n.Args[1]), n) != nil {
						e.checkNamedPanicOperands(n.Args, "copy operands mix calls with potentially trapping operands")
						method := "copy_from"
						if e.byteFieldCopyDestination(n.Args[0]) && types.Identical(e.sliceType(info.TypeOf(n.Args[0]), n).Elem(), types.Typ[types.Uint8]) &&
							types.Identical(e.sliceType(info.TypeOf(n.Args[1]), n).Elem(), types.Typ[types.Uint8]) {
							method = "copy_bytes_from"
							e.c.usesOverlapByteCopy = true
						}
						return "(" + e.eval(n.Args[0], nil) + ")." + method + "(" + e.eval(n.Args[1], nil) + ")"
					}
				case "cap", "len":
					if b.Name() == "len" && len(n.Args) == 1 {
						if conv, ok := ast.Unparen(n.Args[0]).(*ast.CallExpr); ok {
							if input := localRuneSliceInput(e.p, conv); input != nil {
								return "(" + e.eval(input, types.Typ[types.String]) + ").char_indices().count() as i64"
							}
						}
					}
					if e.localStringSplits != nil {
						if v := e.localStringSplits.lengths[n]; v != nil {
							return "(" + e.object(v, v.Name()) + ".len() as i64)"
						}
					}
					if e.localRuneVectors != nil {
						if v := e.localRuneVectors.lengths[n]; v != nil {
							return "(" + e.object(v, v.Name()) + ".len() as i64)"
						}
					}
					if e.localRows != nil {
						if v := e.localRows.lengths[n]; v != nil {
							return "(" + e.object(v, v.Name()) + ".len() as i64)"
						}
					}
					if b.Name() == "len" && len(n.Args) == 1 {
						if v := e.globalVar(n.Args[0]); e.p.externalTables[v] != nil {
							return e.object(v, v.Name()) + ".with(|_g_fixture| _g_fixture.len())"
						}
					}
					if len(n.Args) == 1 {
						if v := e.globalVar(n.Args[0]); e.c.liveRecordTables[v] {
							return e.object(v, v.Name()) + ".with(|table| table." + b.Name() + "())"
						}
						if v := e.globalVar(n.Args[0]); staticIntRows(v) != nil {
							// A dense slice literal has no spare capacity.
							return e.object(v, v.Name()) + ".len() as i64"
						}
					}
					if b.Name() == "len" && len(n.Args) == 1 {
						if out := e.anonymousScalarTestTableLength(n); out != "" {
							return out
						}
					}
					if b.Name() == "len" && len(n.Args) == 1 && e.mapType(info.TypeOf(n.Args[0]), n) != nil {
						return "(" + e.eval(n.Args[0], nil) + ").len()"
					}
					if len(n.Args) == 1 {
						if a := fixedArrayPointer(info.TypeOf(n.Args[0])); a != nil {
							// Non-constant len/cap evaluates the operand but
							// does not dereference a pointer to an array.
							return fmt.Sprintf("{let _ = %s; %di64}", e.eval(n.Args[0], nil), a.Len())
						}
					}
					if len(n.Args) == 1 && e.arrayType(info.TypeOf(n.Args[0]), n) != nil {
						// Constant forms were handled by go/types before dispatch. When
						// nonconstant, evaluate the array expression once for side effects.
						return "(" + e.eval(n.Args[0], nil) + ").len() as i64"
					}
					if len(n.Args) == 1 && e.sliceType(info.TypeOf(n.Args[0]), n) != nil {
						x := n.Args[0]
						if _, v := e.readOnlyStaticArrayView(x); v != nil {
							e.c.usesStaticArraySizing = true
						}
						return "(" + e.evalReadOnlySlice(x, nil) + ")." + b.Name() + "()"
					}
				}
				if b.Name() == "len" && len(n.Args) == 1 && goStr(info.TypeOf(n.Args[0])) {
					host := e.eval(n.Args[0], nil)
					if e.ordinaryJSONNumber(info.TypeOf(n.Args[0])) {
						return "(" + host + ").into_text().len() as i64"
					}
					if borrowed, ok := e.suffixScanBorrow(n.Args[0], host); ok {
						return "(" + borrowed + ".len() as i64)"
					}
					return "(" + host + ").len() as i64"
				}
				e.reject(n, "unsupported builtin "+b.Name())
			}
		}
		// Builtins reaching ordinary dispatch do not have a Rust function
		// binding. Keep newly admitted graphs fail-closed without rejecting
		// genuine shadowed functions or changing folded builtin expressions.
		guardedBuiltinGraph := ""
		stockByteBuiltinGraph := e.c.stockByteBuiltinGraph()
		switch {
		case e.c.canonicalNaNOrder:
			guardedBuiltinGraph = "canonical math.NaN"
		case e.c.localSwitchClock != nil:
			guardedBuiltinGraph = localSwitchClockFeature
		case len(e.c.recursiveRecords) != 0:
			guardedBuiltinGraph = "same-type recursive record pointers"
		case len(e.c.sliceDirectRanges) != 0:
			guardedBuiltinGraph = e.c.sliceDirectRangeFeature()
		case e.c.scopedIntYieldGraph():
			guardedBuiltinGraph = scopedIntYieldFeature
		case e.c.linkedIntList != nil:
			guardedBuiltinGraph = linkedIntListFeature
		case e.c.statefulCounterGraph():
			guardedBuiltinGraph = statefulCounterFeature
		case e.c.lexicalPaths != nil:
			guardedBuiltinGraph = lexicalPathFeature
		case len(e.c.inlineTestBoolCalls) != 0:
			guardedBuiltinGraph = "inline test bool callbacks"
		case e.c.mutableRecordOrder:
			guardedBuiltinGraph = "generic mutable records"
		case e.c.legacyRandReadOrder || e.c.legacyRandUint64Order:
			guardedBuiltinGraph = legacyRandWideFeature
		case e.c.legacyRandInt31Order:
			guardedBuiltinGraph = legacyRandInt31Feature
		case len(e.c.legacyRandSourceCalls) != 0:
			guardedBuiltinGraph = legacyRandOwnedSourceFeature
		case len(e.c.legacyRandBorrowCalls) != 0:
			guardedBuiltinGraph = legacyRandBorrowFeature
		case e.c.branchGenericOrder:
			guardedBuiltinGraph = "parametric selectors"
		case e.c.nativeByteTrimOrder:
			guardedBuiltinGraph = nativeByteTrimFeature
		case e.c.nativeBufioGraph:
			guardedBuiltinGraph = "typed native bufio"
		case e.c.unsignedPointerCompoundOrder:
			guardedBuiltinGraph = unsignedPointerCompoundFeature
		case e.c.namedStockTestMode:
			guardedBuiltinGraph = namedStockUnitFeature
		case e.c.returnedFormatBytes:
			guardedBuiltinGraph = returnedFormatBytesFeature
		case len(e.c.openScalarAPI) != 0:
			guardedBuiltinGraph = "open scalar generic API"
		case e.c.fixedIntArrayOrder:
			guardedBuiltinGraph = fixedIntArrayFeature
		case e.c.closedSliceIndexOrder:
			guardedBuiltinGraph = closedSliceIndexFeature
		case e.c.usesFixedStableUnique:
			guardedBuiltinGraph = "bounded fixed-capacity stable slice scan"
		case e.c.openLiveSliceOrder:
			guardedBuiltinGraph = openLiveSliceFeature
		case e.c.typedSliceReductionOrder:
			guardedBuiltinGraph = "typed slice reductions"
		case e.c.scalarPointerHelperOrder:
			guardedBuiltinGraph = scalarPointerHelperFeature
		case e.c.sliceEndpointOrder:
			guardedBuiltinGraph = openSliceEndpointFeature
		case e.c.pushSeqGraph():
			guardedBuiltinGraph = pushSeqFeature
		case e.c.sliceMapValueOrder:
			guardedBuiltinGraph = "slice-valued maps"
		case e.c.namedMapOrder:
			guardedBuiltinGraph = "plain named maps"
		case e.c.sharpStringSliceOrder:
			guardedBuiltinGraph = "sharp string-slice diagnostics"
		case e.c.mixedLocalByteOrder:
			guardedBuiltinGraph = mixedLocalByteBuiltinGraph
		case e.c.typedNilByteAppendOrder:
			guardedBuiltinGraph = "typed nil byte append"
		case len(e.c.testByteTableAppends) != 0:
			guardedBuiltinGraph = "extended byte test fixtures"
		case e.c.benchmarkFixtureSelection:
			guardedBuiltinGraph = "benchmark fixture selection"
		case len(e.c.readerAtRecords) != 0:
			guardedBuiltinGraph = "ReaderAt fields"
		case e.c.decimalUint64Order:
			guardedBuiltinGraph = "decimal ParseUint"
		case e.c.constStringArrayRowsOrder:
			guardedBuiltinGraph = "constant string array test rows"
		case e.c.bytealgOrder:
			guardedBuiltinGraph = "native stock byte algorithms"
		case e.c.stringsCompareOrder:
			guardedBuiltinGraph = "strings.Compare"
		case e.c.stringSingletonOrder:
			guardedBuiltinGraph = "single-byte string operations"
		case e.c.rawTextPrimitiveOrder || e.c.boundedRunePrefixOrder:
			guardedBuiltinGraph = "guarded text snapshots or raw text primitives"
		case e.c.sortFuncExtensionGraph():
			guardedBuiltinGraph = localSortCallbackFeature
		case e.c.namedSortFuncOrder:
			guardedBuiltinGraph = "named slices.SortFunc callbacks"
		case len(e.c.copyBufferCalls) != 0:
			guardedBuiltinGraph = e.c.copyDispatchGraphLabel()
		case len(e.c.exampleStreamCloses) != 0:
			guardedBuiltinGraph = "captured Example writer"
		case len(e.c.localTestBufferReads) != 0:
			guardedBuiltinGraph = "local test buffer byte reads"
		case len(e.c.privateReadOnlyTestBytes) != 0:
			guardedBuiltinGraph = "private contents-only test byte conversions"
		case e.c.pointerValueMethodOrderGraph:
			guardedBuiltinGraph = "implicit record value receivers"
		case len(e.c.defaultFloatPrintSites) != 0:
			guardedBuiltinGraph = "native default floating stdout formatting"
		case e.c.testOnlyCommand != nil:
			guardedBuiltinGraph = "test-only Go commands"
		case stockByteBuiltinGraph != "":
			guardedBuiltinGraph = stockByteBuiltinGraph
		case len(e.c.plainSlicePrints) != 0:
			guardedBuiltinGraph = plainSlicePrintGraph
		case len(e.c.closedPrintlnCalls) != 0:
			guardedBuiltinGraph = closedPrintlnAliasFeature
		case len(e.c.stringSplitSeqSites) != 0:
			guardedBuiltinGraph = stringSplitSeqFeature
		case len(e.c.stringTransformCalls) != 0:
			guardedBuiltinGraph = stringTransformFeature
		case len(e.c.variadicIntStdout) != 0:
			guardedBuiltinGraph = variadicIntStdoutFeature
		case len(e.c.recursiveIntRecurrences) != 0:
			guardedBuiltinGraph = recursiveIntFeature
		case len(e.c.nativePrintfs) != 0:
			guardedBuiltinGraph = nativePrintfFeature
		case len(e.c.errorPrints) != 0:
			guardedBuiltinGraph = errorStdoutFeature
		case len(e.c.scalarPointerPrintSites) != 0:
			guardedBuiltinGraph = scalarPointerStdoutFeature
		case len(e.c.recordPrints) != 0:
			guardedBuiltinGraph = recordStdoutFeature
		case e.c.closedValueIfaceOrder:
			guardedBuiltinGraph = closedValueInterfaceFeature
		case len(e.c.recordErrorCalls) != 0:
			guardedBuiltinGraph = closedRecordErrorFeature
		case e.c.mapConsumerGraph():
			guardedBuiltinGraph = mapConsumersFeature
		case e.c.advancedStdoutGraph():
			guardedBuiltinGraph = advancedStdoutFeature
		case len(e.c.freshBufferFormats) != 0:
			guardedBuiltinGraph = freshBufferFormatFeature
		case len(e.c.privateIntSnapshotCalls) != 0:
			guardedBuiltinGraph = privateIntSnapshotFeature
		case len(e.c.indexedRecordSliceFields) != 0:
			guardedBuiltinGraph = indexedRecordSliceFieldFeature
		case len(e.c.indexedReadonlyPointers) != 0:
			guardedBuiltinGraph = indexedReadonlyPointerFeature
		case e.c.hexDecodeString != nil:
			guardedBuiltinGraph = "encoding/hex.DecodeString"
		case e.c.jsonV2Buffer != nil:
			guardedBuiltinGraph = jsonV2BufferFeature
		case len(e.c.indexedSortSlices) != 0:
			guardedBuiltinGraph = indexedSortSliceFeature
		case len(e.c.lexicalTestByteRecords) != 0:
			guardedBuiltinGraph = lexicalTestByteRecordFeature
		case e.c.testRecordVectorGraph:
			guardedBuiltinGraph = testRecordVectorFeature
		case e.c.processInputGraph():
			guardedBuiltinGraph = processInputFeature
		case e.c.literalRegexpGraph():
			guardedBuiltinGraph = literalRegexpFeature
		case e.c.regexpASCIIRuns != nil:
			guardedBuiltinGraph = regexpASCIIRunFeature
		case e.c.stockDurationGraph():
			guardedBuiltinGraph = stockDurationFeature
		case len(e.c.staticStringInt64Maps) != 0:
			guardedBuiltinGraph = staticStringInt64MapFeature
		case len(e.c.literalNumericCalls) != 0:
			guardedBuiltinGraph = literalNumericFeature
		case len(e.c.privateStringAppends) != 0:
			guardedBuiltinGraph = privateStringAppendFeature
		case len(e.c.staticNominalStringReads) != 0:
			guardedBuiltinGraph = staticNominalStringMapFeature
		case len(e.c.nominalStringerPrints) != 0:
			guardedBuiltinGraph = nominalStringerStdoutFeature
		case len(e.c.nominalTextErrors) != 0:
			guardedBuiltinGraph = nominalTextErrorFeature
		default:
			if f := e.c.plannedFrontendFeatureFor(plannedBuiltinFallback, e.p); f != nil {
				guardedBuiltinGraph = f.diagnostic(plannedBuiltinFallback)
			}
		}
		if guardedBuiltinGraph != "" {
			if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok {
				if b, ok := info.Uses[id].(*types.Builtin); ok {
					e.reject(n, "parenthesized builtin is not lowered with "+guardedBuiltinGraph+": "+b.Name())
				}
			}
		}
		sig, ok := info.TypeOf(n.Fun).(*types.Signature)
		if !ok || sig.TypeParams().Len() > 0 {
			e.reject(n, "unsupported call signature")
		}
		var args []string
		if sig.Variadic() {
			return e.eval(n.Fun, nil) + "(" + strings.Join(e.variadicArgs(n, sig), ", ") + ")"
		}
		if len(n.Args) == 1 && sig.Params().Len() > 1 {
			expected := make([]types.Type, sig.Params().Len())
			for i := range expected {
				expected[i] = sig.Params().At(i).Type()
				args = append(args, fmt.Sprintf("_garg%d", i))
			}
			return "{ let (" + strings.Join(args, ", ") + ") = " + e.tupleValues(n.Args, expected, n) + "; " + e.ordinaryDirectCallee(n) + "(" + strings.Join(args, ", ") + ") }"
		}
		if sig.Params().Len() != len(n.Args) {
			e.reject(n, "unsupported call arity")
		}
		readableCall := style.minimum != 0 && e.readableConditionCall(n)
		if code := e.borrowedByteLeafCall(n, sig); code != "" {
			if readableCall {
				return style.enclose(code, rustPostfix)
			}
			return code
		}
		for i, operand := range n.Args {
			want := sig.Params().At(i).Type()
			if readableCall && want == types.Typ[types.Int] {
				if v := info.Types[operand].Value; v != nil && v.Kind() == constant.Int {
					args = append(args, e.readableConditionOperand(operand, want, rustConditionStyle{minimum: rustWholeCondition, inferInt: true}))
					continue
				}
			}
			if source := e.emitLegacyRandSourceArgument(n, i); source != "" {
				args = append(args, source)
				continue
			}
			if borrow := e.emitLegacyRandBorrowArgument(n, i); borrow != "" {
				args = append(args, borrow)
				continue
			}
			if i == 0 {
				if row := e.emitFixedFloatRowArgument(n); row != "" {
					args = append(args, row)
					continue
				}
			}
			args = append(args, e.evalDirectTableArg(n, i, want))
		}
		result := e.ordinaryDirectCallee(n) + "(" + strings.Join(args, ", ") + ")"
		if readableCall {
			return style.enclose(result, rustPostfix)
		}
		return result
	}
	e.reject(x, fmt.Sprintf("expression %T", x))
	return ""
}
func joinArgs(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return ", " + strings.Join(s, ", ")
}
func (e Emitter) lhs(a ast.Expr) string {
	if e.byteBufferValue(e.p.Info.TypeOf(a)) {
		e.reject(a, "bytes.Buffer cannot be assigned by value")
	}
	if e.testHandle(a) {
		e.reject(a, "cannot assign the current testing.T handle")
	}
	if e.arraySlotVar(a) != nil {
		e.reject(a, "cannot rebind a sliced array slot")
	}
	if e.arrayFieldSelector(a) != nil {
		e.reject(a, "array field destination requires a direct staged assignment")
	}
	if _, _, ok := e.pointerPlace(a); ok {
		e.reject(a, "pointer-backed destination requires a simple assignment")
	}
	if e.globalVar(a) != nil {
		e.reject(a, "global writes are not lowered")
	}
	if s, ok := a.(*ast.SelectorExpr); ok {
		if path, ok := e.closedPromotedField(s); ok {
			return e.lhs(s.X) + path
		}
		e.field(s)
		return e.lhs(s.X) + "." + name(s.Sel.Name)
	}
	if p, ok := a.(*ast.ParenExpr); ok {
		return e.lhs(p.X)
	}
	n, ok := a.(*ast.Ident)
	if !ok || n.Name == "_" {
		e.reject(a, "only named scalar assignment")
	}
	return e.object(e.p.Info.ObjectOf(n), n.Name)
}

// A temporary per right-hand value prevents overwriting an input while
// another RHS still depends on it. Ordinary Go writes then run left to right.
func (e Emitter) tupleValues(list []ast.Expr, want []types.Type, n ast.Node) string {
	if len(list) == 1 && len(want) > 1 {
		t, ok := e.p.Info.TypeOf(list[0]).(*types.Tuple)
		if !ok || t.Len() != len(want) {
			e.reject(n, "tuple expression arity")
		}
		for i, target := range want {
			if mixedRecordTypes(t.At(i).Type(), target) {
				e.reject(n, "mixed named and anonymous record tuple is not lowered")
			}
			if to := e.readerKind(target); to != noReader && e.readerKind(t.At(i).Type()) != to {
				e.reject(n, "tuple reader conversion requires separate assignments")
			}
			if e.scalarIface(target) != nil && !types.Identical(types.Unalias(t.At(i).Type()), types.Unalias(target)) {
				e.reject(n, "tuple conversion to a scalar interface requires separate assignments")
			}
			if e.recursiveAnyType(target) && !e.recursiveAnyType(t.At(i).Type()) {
				e.reject(n, "tuple conversion to a scalar recursive payload requires separate assignments")
			}
			if e.ordinaryAnyType(target) && !e.ordinaryAnyType(t.At(i).Type()) {
				e.reject(n, "tuple conversion to ordinary closed any requires separate assignments")
			}
			if goError(target) && !goError(t.At(i).Type()) {
				e.reject(n, "tuple conversion to Go error is not lowered")
			}
		}
		return e.eval(list[0], nil)
	}
	if len(list) != len(want) {
		e.reject(n, "value list arity")
	}
	if e.c.hasTaggedErrors() {
		for i, x := range list {
			if e.taggedTupleOperand(x, want[i]) {
				e.checkSiblingTrapOrder(list, "tagged error tuple mixes calls with potentially trapping operands")
				break
			}
		}
	}
	if len(list) > 1 {
		if e.c.recursiveScalarAny {
			e.checkSiblingTrapOrder(list, recursiveAnyOrderDiagnostic)
			e.checkStableScalarSnapshots(list, recursiveAnySnapshotDiagnostic)
		}
		e.checkNamedPanicOperands(list, "tuple operands mix calls with potentially trapping operands")
	}
	out := make([]string, len(list))
	for i, x := range list {
		out[i] = e.eval(x, want[i])
	}
	return "(" + strings.Join(out, ", ") + ")"
}
func (e Emitter) parallel(n *ast.AssignStmt) string {
	if code := e.parallelFixedFloatRowCells(n); code != "" {
		return code
	}
	if code := e.parallelFixedMatrixOwnerFields(n); code != "" {
		return code
	}
	if out, ok := e.parallelPointerFields(n); ok {
		return out
	}
	if n.Tok != token.ASSIGN && n.Tok != token.DEFINE {
		e.reject(n, "parallel compound assignment")
	}
	for _, x := range n.Lhs {
		if _, ok := ast.Unparen(x).(*ast.IndexExpr); ok {
			return e.parallelSliceStores(n)
		}
	}
	ii := e.p.Info
	targets := make([]types.Type, len(n.Lhs))
	names := make([]string, len(n.Lhs))
	fresh := make([]bool, len(n.Lhs))
	temp := make([]string, len(n.Lhs))
	for i, x := range n.Lhs {
		if id, ok := x.(*ast.Ident); ok && id.Name == "_" {
			temp[i] = fmt.Sprintf("_gr%d", i)
			continue
		}
		targets[i] = ii.TypeOf(x)
		if id, ok := x.(*ast.Ident); ok && n.Tok == token.DEFINE {
			if o := ii.Defs[id]; o != nil {
				fresh[i] = true
				targets[i] = o.Type()
			}
		}
		names[i] = e.lhs(x)
		temp[i] = fmt.Sprintf("_gr%d", i)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "let (%s) = %s;\n", strings.Join(temp, ", "), e.tupleValues(n.Rhs, targets, n))
	for i, name := range names {
		if name == "" {
			continue
		}
		if fresh[i] {
			fmt.Fprintf(&b, "let mut %s: %s = %s;\n", name, e.valueType(targets[i], n.Lhs[i]), temp[i])
		} else {
			fmt.Fprintf(&b, "%s = %s;\n", name, temp[i])
		}
	}
	return b.String()
}

// A bare loop-local integer read cannot rebind the string while .get()
// is borrowing it. Retain the value-copy lowering for computed indexes and
// special storage (globals, pointer slots, captured cells, fixture adapters).
func (e Emitter) borrowStringAtRangeIndex(n *ast.IndexExpr, emittedHost string) (string, bool) {
	if e.stringRangeIndex == nil {
		return "", false
	}
	index, iok := n.Index.(*ast.Ident)
	host, hok := n.X.(*ast.Ident)
	if !iok || !hok || e.p.Info.ObjectOf(index) != e.stringRangeIndex {
		return "", false
	}
	v, ok := e.p.Info.ObjectOf(host).(*types.Var)
	if !ok || v.Pkg() == nil || v.Parent() == v.Pkg().Scope() {
		return "", false
	}
	place := e.object(v, host.Name)
	// Match the actual selected storage, not merely the Go spelling.
	if !strings.HasPrefix(place, "g_") || emittedHost != "("+place+").clone()" || e.eval(index, nil) != e.object(e.stringRangeIndex, index.Name) {
		return "", false
	}
	return place, true
}

// Go ranges over a copy of a slice header, not a copy of its elements.
func (e Emitter) rangeStmt(n *ast.RangeStmt, ret types.Type, binding *types.Label) string {
	if code := e.stringMapRangeDestination(n, ret, binding); code != "" {
		return code
	}
	indexed := e.planEffectfulArrayRangeDestination(n)
	var b strings.Builder
	var indexOnly *types.Var
	for _, x := range []ast.Expr{n.Key, n.Value} {
		if x == nil || indexed != nil && x == n.Key {
			continue
		}
		if _, ok := x.(*ast.Ident); !ok {
			e.reject(x, "range bindings must be local identifiers")
		}
		if n.Tok == token.ASSIGN && hasArrayFields(e.p.Info.TypeOf(x)) {
			e.reject(x, "whole-record overwrite with addressable array fields is not lowered")
		}
	}
	bind := func(x ast.Expr, from types.Type, rhs string) {
		if indexed != nil && x == n.Key {
			fmt.Fprintf(&b, "let _rg_range_dst = (%s) as usize;\n%s[_rg_range_dst] = %s;\n",
				e.emitBoundedScalarEffectIIFE(indexed.index), e.object(indexed.array, indexed.array.Name()), rhs)
			return
		}
		if x == nil || x.(*ast.Ident).Name == "_" {
			return
		}
		dst := e.lhs(x)
		if n.Tok == token.DEFINE {
			fmt.Fprintf(&b, "let mut %s = %s;\n", dst, rhs)
		} else {
			if mixedRecordTypes(e.actualType(from), e.actualType(e.p.Info.TypeOf(x))) {
				e.reject(x, "mixed named and anonymous record range assignment is not lowered")
			}
			fmt.Fprintf(&b, "%s = %s;\n", dst, e.rangeAssignmentRHS(x, from, rhs))
		}
	}
	t := e.p.Info.TypeOf(n.X)
	label := fmt.Sprintf("'go_loop_%d", n.Pos())
	var cb *callbackLiteralRange
	if e.callbackRangeUnit {
		cb = callbackLiteralRangeAt(e.p, n)
	}
	b.WriteString("{\n")
	if cb != nil {
		b.WriteString(e.callbackLiteralRangeRows(n, cb))
		fmt.Fprintf(&b, "%s: for (_gri,_grvalue) in _g_callback_rows {\n", label)
		bind(n.Key, types.Typ[types.String], "_gri")
		bind(n.Value, cb.sig, "_grvalue")
	} else if q := e.stockBufioLineFixture(); q != nil && (n == q.outer || n == q.inner) {
		from := q.wants
		var data string
		if n == q.outer {
			data, from = e.globalRead(q.binding), q.table
		} else {
			data = e.eval(n.X, nil)
		}
		// Retain a copy of the same original header; no borrow of
		// the fixture backing is held over the row observation.
		fmt.Fprintf(&b, "let _grange = %s;\n%s: for _gri in 0.._grange.len() {\nlet _grvalue = _grange.get(_gri as usize);\n", data, label)
		bind(n.Key, types.Typ[types.Int], "_gri")
		bind(n.Value, from.Elem(), "_grvalue")
	} else if tab := e.externalMathRangeTable(n); tab != nil {
		table := e.object(tab.variable, tab.variable.Name())
		copyRow := "rows[_gri as usize]"
		if _, record := tab.elem.(*types.Struct); record {
			copyRow += ".clone()" // only the selected full-row proof can reach this range
		}
		fmt.Fprintf(&b, "let _g_table_len = %s.with(|rows| rows.len()) as i64;\n%s: for _gri in 0i64.._g_table_len {\nlet _grvalue = %s.with(|rows| %s);\n", table, label, table, copyRow)
		bind(n.Key, types.Typ[types.Int], "_gri")
		bind(n.Value, tab.elem, "_grvalue")
	} else if q := e.c.projectedPointerTables[e.globalVar(n.X)]; q != nil {
		v := e.globalVar(n.X)
		table := e.object(v, v.Name())
		// No clone of the complete table, and never hold the TLS borrow
		// across the original loop body.
		fmt.Fprintf(&b, "let _g_table_len = %s.with(|rows| rows.len()) as i64;\n%s: for _gri in 0i64.._g_table_len {\nlet _grvalue = %s.with(|rows| rows[_gri as usize].clone());\n", table, label, table)
		bind(n.Key, types.Typ[types.Int], "_gri")
		bind(n.Value, q.row, "_grvalue")
	} else if from := e.scopedIntYieldRange(n); from != "" {
		if n.Value != nil {
			e.reject(n, scopedIntYieldFeature+" has one binding")
		}
		fmt.Fprintf(&b, "%s: for _grvalue in %s {\n", label, from)
		bind(n.Key, types.Typ[types.Int], "_grvalue")
	} else if call := e.stringSplitSeqRange(n); call != nil {
		if n.Value != nil {
			e.reject(n, "strings.SplitSeq ranges have one binding")
		}
		e.checkSiblingTrapOrder(call.Args, "strings.SplitSeq mixes calls with potentially trapping operands")
		e.c.usesStringSplitSeq = true
		str := types.Typ[types.String]
		fmt.Fprintf(&b, "let _g_seq_src = %s;\nlet _g_seq_sep = %s;\n%s: for _grvalue in crate::go_split_seq::SplitSeq::new(_g_seq_src, _g_seq_sep) {\n", e.eval(call.Args[0], str), e.eval(call.Args[1], str), label)
		bind(n.Key, str, "_grvalue")
	} else if direct := e.c.sliceDirectRanges[n]; direct != nil {
		// Capture one Go slice header before any binding or body effect.
		// Each get clones one value and ends its borrow before the body.
		arg := direct.call.Args[0]
		if e.sliceType(direct.slice, arg) == nil {
			e.reject(arg, "slices."+direct.producer.name+" requires an admitted slice")
		}
		if e.c.stdlibCallAudit != nil {
			b.WriteString(e.markStdlibCallSite(direct.call, direct.producer.symbol))
		}
		indices := "0i64.._grange.len()"
		if direct.producer.reverse {
			// These are the original descending indices, not enumerate's
			// ascending ordinals after a reversal.
			indices = "(" + indices + ").rev()"
		}
		fmt.Fprintf(&b, "let _grange = %s;\n%s: for _gri in %s {\n", e.eval(arg, direct.slice), label, indices)
		at := n.Value
		if direct.producer.valuesOnly {
			at = n.Key
		}
		if at != nil && at.(*ast.Ident).Name != "_" {
			b.WriteString("let _grvalue = _grange.get(_gri as usize);\n")
		}
		if !direct.producer.valuesOnly {
			bind(n.Key, types.Typ[types.Int], "_gri")
		}
		bind(at, direct.slice.Elem(), "_grvalue")
	} else if p := e.c.checkedEagerRegistryStartup(); p != nil && p.ranges[n] != nil {
		r := p.ranges[n]
		m := types.Unalias(r.binding.Type()).(*types.Map)
		b.WriteString(e.emitEagerRegistryRangeHead(r, n, label))
		bind(n.Key, m.Key(), "_gri")
		bind(n.Value, m.Elem(), "_grvalue")
	} else if m, ordered := e.c.sortedMapKeyRange(e.p, n.X); ordered {
		key, builtin := m.Key().(*types.Basic)
		if !builtin || !genericScalar(key) || key.Info()&(types.IsInteger|types.IsString) == 0 {
			e.reject(n.X, "sorted map key range requires builtin integer or string keys")
		}
		arg := sortedMapKeysArg(n.X)
		e.mapType(m, arg)
		e.c.usesSortedMapKeys = true
		fmt.Fprintf(&b, "let _gkeys = (%s).keys_at_range_start();\n%s: for (_gri,_grvalue) in _gkeys.into_iter().enumerate() {\nlet _gri = _gri as i64;\n", e.eval(arg, m), label)
		bind(n.Key, types.Typ[types.Int], "_gri")
		bind(n.Value, m.Key(), "_grvalue")
	} else if m := e.loweredMapShape(t); m != nil {
		if plainBinary64Map(m) != nil {
			e.reject(n.X, "binary64 map keys are not lowered for range")
		}
		if e.globalVar(n.X) != nil {
			fmt.Fprintf(&b, "let _grange = %s;\n%s: for (_gri,_grvalue) in _grange {\n", e.evalTableRead(n.X), label)
		} else {
			e.mapType(t, n.X)
			e.c.usesMapRange = true
			fmt.Fprintf(&b, "let _grange = %s;\n%s: for _gri in _grange.keys_at_range_start() {\n", e.eval(n.X, nil), label)
			b.WriteString("let (_grvalue, _g_present) = _grange.get_ok(&_gri);\nif !_g_present { continue; }\n")
		}
		bind(n.Key, m.Key(), "_gri")
		bind(n.Value, m.Elem(), "_grvalue")
	} else if plan := e.borrowedByteLeaf; plan != nil && plan.loop == n {
		fmt.Fprintf(&b, "%s: for (_g_offset, _grvalue) in _g_leaf_bytes.iter().copied().enumerate() {\nlet _gri = _g_offset as i64;\n", label)
		bind(n.Key, types.Typ[types.Int], "_gri")
		bind(n.Value, types.Typ[types.Byte], "_grvalue")
	} else if source := e.immutableByteRangeSource(n.X); source != nil {
		// Preserve normal conversion validation and adapter accounting.
		_ = e.eval(n.X, nil)
		fmt.Fprintf(&b, "let _grange = %s;\n%s: for (_g_offset, _grvalue) in _grange.bytes().iter().copied().enumerate() {\nlet _gri = _g_offset as i64;\n", e.eval(source, nil), label)
		bind(n.Key, types.Typ[types.Int], "_gri")
		bind(n.Value, types.Typ[types.Byte], "_grvalue")
	} else if slice := e.sliceType(t, n.X); slice != nil {
		if binding == nil {
			if code := e.emitByteRangeCount(n); code != "" {
				return code
			}
		}
		if n == e.byteFillLoop && binding == nil {
			if code, ok := e.emitPlannedByteFill(n); ok {
				return code
			}
		}
		value := ""
		if e.scalarGlobalSliceRange(n.X) || e.globalVar(n.X) != nil && e.recordTable(t, n.X) {
			value = e.evalTableRead(n.X)
		} else {
			value = e.eval(n.X, nil)
		}
		fmt.Fprintf(&b, "let _grange = %s;\n%s: for _gri in 0.._grange.len() {\n", value, label)
		// Capture the iteration value before assigning either target.
		if n.Value != nil && n.Value.(*ast.Ident).Name != "_" {
			b.WriteString("let _grvalue = _grange.get(_gri as usize);\n")
		}
		bind(n.Key, types.Typ[types.Int], "_gri")
		bind(n.Value, slice.Elem(), "_grvalue")
	} else if arr := e.arrayType(t, n.X); arr != nil {
		value := n.Value != nil && n.Value.(*ast.Ident).Name != "_"
		table := e.globalVar(n.X)
		directTable := value && e.c.fixedRecordTables[table]
		if value && !directTable {
			fmt.Fprintf(&b, "let _grange = %s;\n", e.arrayRangeInput(n.X, arr))
		} else if !value && e.evaluateArrayIndexRange(n) {
			fmt.Fprintf(&b, "let _ = %s;\n", e.arrayRangeInput(n.X, arr))
		}
		fmt.Fprintf(&b, "%s: for _gri in 0i64..%di64 {\n", label, arr.Len())
		if directTable {
			// The certified package array cannot change and has value-only
			// rows. A fresh row is equivalent to reading the array snapshot,
			// without putting the whole array in every caller's stack frame.
			// The TLS borrow ends before bindings, body effects or recursion.
			fmt.Fprintf(&b, "let _grvalue = %s;\n", e.fixedRecordTableRow(table, "_gri as usize"))
		} else if value {
			b.WriteString("let _grvalue = _grange[_gri as usize].clone();\n")
		}
		bind(n.Key, types.Typ[types.Int], "_gri")
		bind(n.Value, arr.Elem(), "_grvalue")
	} else {
		x, ok := t.(*types.Basic)
		if v, named := t.(*types.Named); named && e.lexicalIntegerTypes[v] {
			x, ok = lexicalBuiltinInteger(v.Underlying()), true
		}
		if !ok {
			e.reject(n.X, "range supports fixed scalar arrays, slices, strings and integer scalars")
		}
		switch {
		case x.Info()&types.IsString != 0:
			// An index-only range needs the original string's UTF-8 boundaries,
			// not the value of each rune. Keep the evaluated snapshot alive:
			// the Go loop may reassign its input inside the body.
			if n.Key != nil && n.Key.(*ast.Ident).Name != "_" && (n.Value == nil || n.Value.(*ast.Ident).Name == "_") {
				indexOnly, _ = e.p.Info.ObjectOf(n.Key.(*ast.Ident)).(*types.Var)
				e.c.usesStringIndexRange = true
				fmt.Fprintf(&b, "let _grange = %s;\n%s: for _gri in crate::go_string::rune_offsets(_grange.bytes()) {\n", e.eval(n.X, nil), label)
			} else {
				fmt.Fprintf(&b, "let _grange = %s;\n%s: for (_gri, _grvalue) in _grange.char_indices() {\n", e.eval(n.X, nil), label)
			}
			bind(n.Key, types.Typ[types.Int], "_gri as i64")
			bind(n.Value, types.Typ[types.Rune], "_grvalue as i32")
		case x.Info()&types.IsInteger != 0:
			if n.Value != nil {
				e.reject(n, "integer range only has one iteration value")
			}
			wt := t
			if n.Key != nil && n.Key.(*ast.Ident).Name != "_" && x.Info()&types.IsUntyped != 0 {
				wt = e.p.Info.TypeOf(n.Key)
			}
			typ := e.basic(wt, n.X)
			if readable, ok := e.readableIntegerRange(n, ret, binding, wt, typ, label); ok {
				return readable
			}
			fmt.Fprintf(&b, "let _grange: %s = %s;\n%s: for _gri in 0%s.._grange {\n", typ, e.eval(n.X, wt), label, typ)
			bind(n.Key, wt, "_gri")
		default:
			e.reject(n.X, "range supports fixed scalar arrays, slices, strings and integer scalars")
		}
	}
	child := e.loopChild(binding, "break "+label, "continue "+label)
	child.stringRangeIndex = indexOnly
	if cb != nil {
		child.testCallbacks = map[*types.Var]int{}
		for v, m := range e.testCallbacks {
			child.testCallbacks[v] = m
		}
		child.testCallbacks[cb.fn] = 0
	}
	b.WriteString(child.seq(n.Body.List, ret))
	b.WriteString("}\n}\n")
	if binding == nil && indexOnly != nil {
		return e.emitStringMismatchRange(n, b.String())
	}
	return b.String()
}

func (e Emitter) stmt(s ast.Stmt, ret types.Type) string {
	if n, ok := s.(*ast.SelectStmt); ok {
		if code := e.c.nativeCommandContext.emitSelect(e, n, ret); code != "" { return code }
	}
	if code := e.emitClosedScalarSwitch(s); code != "" {
		return code
	}
	if s, ok := s.(*ast.AssignStmt); ok {
		if code := e.emitNativeCLIFileBinding(s); code != "" { return code }
		if clock := e.c.localSwitchClock; clock != nil {
			if stamp := clock.decls[s]; stamp != nil { return "let " + e.object(stamp, stamp.Name()) + " = crate::go_local_switch_clock::Stamp::now();\n" }
		}
		if e.c.statefulCounterGraph() {
			if binding, ok := e.c.counterFactories.bindings[s]; ok {
				return binding.emit(e)
			}
		}
		if p := e.c.copyBufferDecls[s]; p != nil {
			return "let " + e.object(p.local, p.local.Name()) + " = " + e.eval(p.value, p.target) + ";\n"
		}
		if code := e.nativeSHA256Declaration(s); code != "" {
			return code
		}
		if code := e.scopedHashDecl(s); code != "" {
			return code
		}
		if seed, ok := e.c.ownedBufferSeeds[s]; ok {
			return e.ownedBufferSeedDecl(seed)
		}
	}
	if p := e.c.plainStringRecover; p != nil && s == p.entry {
		return ""
	}
	if p := e.typedRecover; p != nil && s == p.entry {
		return ""
	}
	if p := e.recursiveLocal; p != nil {
		if s == p.declaration {
			return ""
		}
		if s == p.init {
			return e.recursiveLocalFn(p)
		}
	}
	if e.abiPlan != nil && e.abiPlan.skip[s] {
		return ""
	}
	switch n := s.(type) {
	case *ast.DeferStmt:
		if code, ok := e.emitExampleStreamDefer(n); ok {
			return code
		}
		if !e.staticDefers {
			e.reject(n, "defer requires a certified cleanup or typed recover")
		}
		return e.emitStaticDefer(n)
	case *ast.BlockStmt:
		return "{\n" + e.seq(n.List, ret) + "}\n"
	case *ast.ReturnStmt:
		if e.namedErrorDefer != nil {
			return e.emitNamedErrorDeferReturn(n)
		}
		if e.recursiveResume != "" {
			return "continue " + e.recursiveResume + ";\n"
		}
		if e.typedRecover != nil {
			return e.typedRecoverReturn(n)
		}
		if len(n.Results) == 0 {
			if e.naked != "" {
				return "return " + e.naked + ";\n"
			}
			return "return;\n"
		}
		if tuple, ok := ret.(*types.Tuple); ok {
			targets := make([]types.Type, tuple.Len())
			for i := range targets {
				targets[i] = tuple.At(i).Type()
			}
			return "return " + e.tupleValues(n.Results, targets, n) + ";\n"
		}
		if len(n.Results) != 1 {
			e.reject(n, "return arity")
		}
		if e.pathDotReturn == n && e.pathDotParam != nil {
			e.c.usesPathDotReturnReuse = true
			id := name(e.pathDotParam.Name())
			return "if "+id+".go_path_dot_reusable() { return "+id+"; }\nreturn "+e.eval(n.Results[0], ret)+";\n"
		}
		return "return " + e.eval(n.Results[0], ret) + ";\n"
	case *ast.ExprStmt:
		if out := e.emitBorrowedProcessPrintf(n); out != "" {
			return out
		}
		if code := e.emitStockTestShuffleStatement(n); code != "" {
			return code
		}
		if code := e.stockReverseStatement(n); code != "" {
			return code
		}
		if code := e.emitJSONV2DynamicPrint(n); code != "" {
			return code
		}
		if code := e.immediateScalarVoidStatement(n); code != "" {
			return code
		}
		if out := e.emitPushPrint(n); out != "" {
			return out
		}
		if out := e.emitEagerPushExampleStrings(n); out != "" {
			return out
		}
		if call, ok := ast.Unparen(n.X).(*ast.CallExpr); ok {
			if out := e.ordinaryAnyFmt(call, "Println"); out != "" {
				return out
			}
		}
		if out := e.recursiveAnyAssertPrintln(n); out != "" {
			return out
		}
		if out := e.linkedIntListPrint(n); out != "" {
			return out
		}
		if out := e.emitFixedIntArrayPrint(n); out != "" {
			return out
		}
		if out := e.emitDefaultFloatPrint(n); out != "" {
			return out
		}
		if out := e.emitLiteralRegexPrint(n); out != "" {
			return out
		}
		if out := e.emitPrivateIntSnapshot(n); out != "" {
			return out
		}
		if out := e.emitFreshBufferFormat(n); out != "" {
			return out
		}
		if out := e.emitLocalBuilderFormat(n); out != "" {
			return out
		}
		if out := e.emitPlainSlicePrint(n); out != "" {
			return out
		}
		if out := e.emitScannerExampleStderr(n); out != "" {
			return out
		}
		if out := e.emitAdvancedStdout(n); out != "" {
			return out
		}
		if out := e.emitNativePrintf(n); out != "" {
			return out
		}
		if out := e.emitErrorPrintln(n); out != "" {
			return out
		}
		if out := e.emitScalarPointerStdout(n); out != "" {
			return out
		}
		if out := e.emitClosedIfacePrintln(n); out != "" {
			return out
		}
		if out := e.emitSortRecordPrint(n); out != "" {
			return out
		}
		if out := e.emitRecordPrintln(n); out != "" {
			return out
		}
		if out := e.emitMapDeleteFuncStatement(n); out != "" {
			return out
		}
		if out := e.emitMapInsertAllStatement(n); out != "" {
			return out
		}
		if out := e.emitMapPrintln(n); out != "" {
			return out
		}
		if out := e.emitNominalStringerPrintln(n); out != "" {
			return out
		}
		if out := e.emitVariadicIntStdout(n); out != "" {
			return out
		}
		if out := e.emitIntSliceTestPrintln(n); out != "" {
			return out
		}
		if out := e.exampleFatal(n); out != "" {
			return out
		}
		if out := e.exampleSignedWidthSlicePrintln(n); out != "" {
			return out
		}
		if out := e.exampleTuplePrintln(n); out != "" {
			return out
		}
		if out := e.exampleFloatPrintln(n); out != "" {
			return out
		}
		if out := e.recursiveAnyPrintln(n); out != "" {
			return out
		}
		if code := e.emitWallStockExamplePrint(n); code != "" {
			return code
		}
		if out := e.examplePrintOneString(n); out != "" {
			return out
		}
		if out := e.examplePrintf(n); out != "" {
			return out
		}
		return e.eval(n.X, nil) + ";\n"
	case *ast.AssignStmt:
		if q:=e.c.markerExample;q!=nil&&q.unit!=nil {
			if code:=q.unit.emitBinding(e,n);code!="" {return code}
		}
		if out := e.liveLogicalInputBind(n); out != "" { return out }
		if code := e.c.stockExternalStrings.emitStringAssign(e, n); code != "" {
			return code
		}
		if code := e.defineStockSectionOuter(n); code != "" {
			return code
		}
		if out := e.emitJSONV1OwnedPullInit(n); out != "" { return out }
		if out := e.emitJSONV1NumberedInit(n); out != "" { return out }
		if p := e.closedLocalCallableSlots; p != nil {
			if q := p.stores[n]; q.slot != nil {
				return e.emitLocalCallableStore(n, q)
			}
		}
		if out := e.ordinaryJSONNumberCompound(n); out != "" {
			return out
		}
		if out := e.emitJSONV2DynamicBinding(n); out != "" {
			return out
		}
		if p:=e.c.closedProjectedMethods;p!=nil&&p.bindings[n]&&e.production()&&e.genericName=="" {return "// checked unbound method expression\n"}
		if out := e.privatePackageStringAssignment(n); out != "" {
			return out
		}
		if out := e.orderedScalarAppend(n); out != "" {
			return out
		}
		if out := e.defaultIntPackageAssignment(n); out != "" { return out }
		if out := e.closedInitAssignment(n); out != "" { return out }
		if out := e.closedCommandBoolAssignment(n); out != "" {
			return out
		}
		if out := e.emitExampleIntCollect(n); out != "" {
			return out
		}
		if out := e.emitExampleIntAppendSeq(n); out != "" {
			return out
		}
		if out := e.emitPushBinding(n); out != "" {
			return out
		}
		if out := e.emitJSONV2BufferAssignment(n); out != "" { return out }
		if out := e.recursiveAnyAssertAdd(n); out != "" { return out }
        for _,lhs:=range n.Lhs {
            if s,f:=e.recursiveEdgeSelector(lhs);f!=nil{return e.recursiveEdgeStore(n,s,f)}
            if s,ok:=ast.Unparen(lhs).(*ast.StarExpr);ok&&e.recursivePointer(e.p.Info.TypeOf(s.X))!=nil{e.reject(s,"whole recursive pointee assignment is not lowered")}
        }
		if code := e.defineStockByteReplacerExample(n); code != "" {
			return code
		}
		if code := e.emitLiteralRegexBind(n); code != "" {
			return code
		}
		if code := e.nestedIntArrayStore(n); code != "" {
			return code
		}
		if code := e.emitPrivateStringSplit(n); code != "" {
			return code
		}
		if code := e.privateRuneVectorAssignment(n); code != "" {
			return code
		}
		if code := e.privateIntRowAssignment(n); code != "" {
			return code
		}
		if code := e.localMarkAssignment(n); code != "" {
			return code
		}
		if plan:=e.orderedSliceAppendPlan(n);plan!=nil{return e.emitOrderedSliceAppend(plan)}
		if plan:=e.orderedSliceFieldPlan(n);plan!=nil{return e.emitOrderedSliceFieldStore(n,plan)}
		if out := e.emitIndexedRecordSliceField(n); out != "" {
			return out
		}
		if store := e.c.fixedByteArrayStores[n]; store != nil {
			return e.fixedByteArrayStore(n, store)
		}
		if out := e.emitLegacyRandDecl(n); out != "" {
			return out
		}
		if out := e.emitPCGDecl(n); out != "" {
			return out
		}
		if n.Tok == token.ASSIGN || n.Tok == token.DEFINE {
			for _, lhs := range n.Lhs {
				// A short declaration may assign to bindings from the same
				// scope, not just introduce new ones.
				if id, ok := ast.Unparen(lhs).(*ast.Ident); ok && n.Tok == token.DEFINE && e.p.Info.Defs[id] != nil {
					continue
				}
				if hasArrayFields(e.p.Info.TypeOf(lhs)) {
					e.reject(lhs, "whole-record overwrite with addressable array fields is not lowered")
				}
			}
		}
		if e.c.privateIntSnapshotDecls[n] || e.scannerDelimiters != nil && e.scannerDelimiters.declarations[n] {
			return ""
		}
		if code := e.defineStockExternalCopyBuffer(n); code != "" {
			return code
		}
		if code, ok := e.defineLocalStringBuilder(n); ok {
			return code
		}
		if code := e.defineExampleMultiReader(n); code != "" {
			return code
		}
		if code := e.defineBuilderFanout(n); code != "" {
			return code
		}
		if len(n.Lhs) == 1 && len(n.Rhs) == 1 && n.Tok == token.DEFINE {
			if id, ok := n.Lhs[0].(*ast.Ident); ok {
				if v, ok := e.p.Info.Defs[id].(*types.Var); ok {
					if _, tracked := e.formatReporters[v]; tracked {
						return ""
					}
				}
				if v, ok := e.p.Info.Defs[id].(*types.Var); ok && e.closures[v] != nil {
					return e.closureDecl(v, e.closures[v])
				}
			}
		}
		if len(n.Lhs) != 1 || len(n.Rhs) != 1 {
			return e.parallel(n)
		}
		if id, ok := n.Lhs[0].(*ast.Ident); ok && id.Name == "_" {
			if n.Tok != token.ASSIGN {
				e.reject(n, "blank target with compound operator")
			}
			return "let _ = " + e.eval(n.Rhs[0], nil) + ";\n"
		}
		if v := e.arraySlotVar(n.Lhs[0]); v != nil && n.Tok == token.DEFINE {
			return "let " + e.object(v, v.Name()) + " = " + e.arraySlotInit(v, n, e.eval(n.Rhs[0], v.Type())) + ";\n"
		}
		if v := e.slotVar(n.Lhs[0]); v != nil && n.Tok == token.DEFINE {
			if scoped := e.c.scopedRecordSlots; !e.test && e.genericName == "" && scoped != nil && scoped.decls[n] == v {
				e.c.usesPtr = true
				local := e.object(v, v.Name())
				storage := "_go2rust_record_slot_" + local
				return "let " + storage + " = std::cell::RefCell::new(" + e.eval(n.Rhs[0], v.Type()) + ");\n" +
					"let " + local + " = crate::go_ptr::ScopedRecordSlot::new(&" + storage + ");\n"
			}
			return "let " + e.object(v, v.Name()) + " = <" + e.valueType(types.NewPointer(v.Type()), n) + ">::new(" + e.eval(n.Rhs[0], v.Type()) + ");\n"
		}
		if s := e.arrayFieldSelector(n.Lhs[0]); s != nil {
			if n.Tok != token.ASSIGN {
				e.reject(n, "array field requires simple assignment")
			}
			return e.arrayFieldReplace(s, n.Rhs[0])
		}
		if p, path, ok := e.pointerPlace(n.Lhs[0]); ok {
			return e.pointerAssign(n, p, path)
		}
		if ix, ok := ast.Unparen(n.Lhs[0]).(*ast.IndexExpr); ok {
			if name, pos, row := e.floatRowIndex(ix); row {
				if n.Tok != token.ASSIGN || e.goOperandOrder(n.Rhs[0]).call {
					e.reject(n, "fixed float row cells require simple call-free stores")
				}
				return fmt.Sprintf("%s.set(%d, %s);\n", name, pos, e.eval(n.Rhs[0], types.Typ[types.Float64]))
			}
		}
		if matrix := e.fixedFloatMatrixStoreSite(n); matrix != nil {
			return e.emitFixedFloatMatrixStore(n, matrix)
		}
		if f, ix, owner := e.localFixedMatrixFieldElement(n.Lhs[0]); owner != nil && n.Tok == token.ASSIGN {
			return e.arrayFieldIndex(f, ix.Index, n.Rhs[0])
		}
		if x, ok := ast.Unparen(n.Lhs[0]).(*ast.IndexExpr); ok {
			// Evaluate the target operands and RHS before committing the
			// store; the final bounds check is not an evaluated sibling.
			host := x.X
			if s := e.arrayFieldSelector(host); s != nil {
				host = e.pointerFieldBase(s)
			}
			rhs := n.Rhs[0]
			if c, ok := ast.Unparen(rhs).(*ast.CallExpr); ok && len(c.Args) == 1 {
				if id, ok := ast.Unparen(c.Fun).(*ast.Ident); ok && e.p.Info.ObjectOf(id) == types.Universe.Lookup("make") {
					// make(map[K]V) has no evaluated size or operand.
					if _, ok := types.Unalias(e.p.Info.TypeOf(c)).Underlying().(*types.Map); ok {
						rhs = nil
					}
				}
			}
			operands := []ast.Expr{host, x.Index, rhs}
			if stable := e.mapSliceSelfAppend(n); stable != nil {
				operands = stable
			}
			e.checkNamedPanicOperands(operands, "indexed store mixes calls with potentially trapping operands")
			if m := e.mapType(e.p.Info.TypeOf(x.X), x); m != nil {
				if n.Tok != token.ASSIGN {
					e.reject(n, "only simple map assignment")
				}
				return "{ let _gm_host = " + e.eval(x.X, nil) + "; let _gm_key = " + e.eval(x.Index, m.Key()) + "; let _gm_rhs = " + e.eval(n.Rhs[0], m.Elem()) + "; _gm_host.put(_gm_key,_gm_rhs); }\n"
			}
		}
		if x, ok := ast.Unparen(n.Lhs[0]).(*ast.IndexExpr); ok {
			if s := e.arrayFieldSelector(x.X); s != nil {
				if n.Tok != token.ASSIGN {
					return e.arrayFieldCompound(s, x.Index, n)
				}
				return e.arrayFieldIndex(s, x.Index, n.Rhs[0])
			}
			if fixedArrayPointer(e.p.Info.TypeOf(x.X)) != nil {
				if n.Tok != token.ASSIGN {
					e.reject(n, "array pointer indexed store requires ordinary assignment")
				}
				return e.arrayPointerIndex(x, n.Rhs[0])
			}
			if v := e.arraySlotVar(x.X); v != nil {
				if n.Tok != token.ASSIGN {
					if s := e.slicedUnsignedArrayUpdate(v, n); s != "" {
						return s
					}
					e.reject(n, "sliced array slot requires a simple indexed store or a proved fixed unsigned update")
				}
				return "{let _gai=" + e.eval(x.Index, nil) + "; let _gav=" + e.eval(n.Rhs[0], e.p.Info.TypeOf(x)) + "; " + e.object(v, v.Name()) + ".set(usize::try_from(_gai).expect(\"array index out of range\"),_gav); }\n"
			}
			e0 := e.p.Info
			if e.arrayType(e0.TypeOf(x.X), x) != nil {
				if n.Tok != token.ASSIGN {
					if code := e.constantFloatArrayCompound(n, x); code != "" {
						return code
					}
					if plan, ok := e.c.localUnsignedUpdates[n]; ok {
						return e.localUnsignedArrayUpdate(n, plan)
					}
					e.reject(n, "only simple array-index assignment")
				}
				return "{ let _gai = " + e.eval(x.Index, nil) + "; let _gav = " + e.eval(n.Rhs[0], e0.TypeOf(x)) + "; " + e.lhs(x.X) + "[usize::try_from(_gai).expect(\"array index out of range\")] = _gav; }\n"
			}
			if n.Tok == token.ADD_ASSIGN && goStr(e0.TypeOf(x)) && e.sliceType(e0.TypeOf(x.X), x) != nil {
				e.checkSliceTrapOrder(n)
				e.c.usesIndexedStringAppend = true
				// Go 1.26.3 stages the slice header and raw index, then
				// evaluates the RHS before checking bounds or loading the
				// current string. The RHS may write through an alias.
				return "{ let _g_append_host = " + e.eval(x.X, nil) + "; let _g_append_raw = " + e.eval(x.Index, nil) + "; let _g_append_rhs = " + e.eval(n.Rhs[0], e0.TypeOf(x)) + "; let _g_append_pos = usize::try_from(_g_append_raw).expect(\"slice index out of range\"); let _g_append_left = _g_append_host.get(_g_append_pos); _g_append_host.set(_g_append_pos, _g_append_left + &_g_append_rhs); }\n"
			}
			if target := scalarSliceCompound(e.p, n); target != nil {
				return e.emitSliceCompound(target, n)
			}
			if n.Tok != token.ASSIGN || e.sliceType(e0.TypeOf(x.X), x) == nil {
				e.reject(n, "only simple slice-index assignment")
			}
			e.checkSliceTrapOrder(n)
			host := e.borrowStoreHeader(x, n.Rhs[0])
			if host == "" {
				host = e.eval(x.X, nil)
			}
			return "{ let _g_slice_target = " + host + "; let _g_slice_ix = " + e.eval(x.Index, nil) + "; let _g_slice_rhs = " + e.eval(n.Rhs[0], e0.TypeOf(x)) + "; _g_slice_target.set(usize::try_from(_g_slice_ix).expect(\"slice index out of range\"),_g_slice_rhs); }\n"
		}
		a := e.lhs(n.Lhs[0])
		t := e.p.Info.TypeOf(n.Lhs[0])
		if n.Tok == token.SHL_ASSIGN || n.Tok == token.SHR_ASSIGN {
			return a + " = " + e.shift(n.Tok, a, n.Rhs[0], t, n) + ";\n"
		}
		b := e.eval(n.Rhs[0], t)
		switch n.Tok {
		case token.DEFINE:
			return "let mut " + a + ": " + e.valueType(t, n) + " = " + b + ";\n"
		case token.ASSIGN:
			return a + " = " + b + ";\n"
		}
		if goFloat64(t) {
			id, ok := ast.Unparen(n.Lhs[0]).(*ast.Ident)
			if !ok || e.globalVar(id) != nil {
				e.reject(n, "binary64 compound assignment requires plain local binding")
			}
			switch n.Tok {
			case token.ADD_ASSIGN, token.SUB_ASSIGN, token.MUL_ASSIGN, token.QUO_ASSIGN:
				return a + " = " + a + " " + strings.TrimSuffix(n.Tok.String(), "=") + " (" + b + ");\n"
			}
			e.reject(n, "unsupported binary64 compound assignment")
		}
		if n.Tok == token.ADD_ASSIGN && goStr(t) {
			return a + " = crate::go_string::Str::new(&[" + a + ".bytes(), (" + b + ").bytes()].concat());\n"
		}
		if n.Tok == token.OR_ASSIGN || n.Tok == token.AND_ASSIGN || n.Tok == token.XOR_ASSIGN || n.Tok == token.AND_NOT_ASSIGN {
			id, ok := ast.Unparen(n.Lhs[0]).(*ast.Ident)
			if (!ok || e.globalVar(id) != nil) && !e.acceptsFixedFieldBitwise(n) {
				e.reject(n, "integer bitwise compound assignment requires a local binding or proved direct value field")
			}
			ty := e.basic(t, n)
			if ty[0] != 'i' && ty[0] != 'u' {
				e.reject(n, "bitwise compound assignment requires an integer")
			}
			op := strings.TrimSuffix(n.Tok.String(), "=")
			if n.Tok == token.AND_NOT_ASSIGN {
				op = "& !"
			}
			return a + " = " + a + " " + op + " (" + b + ");\n"
		}
		if m, ok := map[token.Token]string{token.ADD_ASSIGN: "wrapping_add", token.SUB_ASSIGN: "wrapping_sub", token.MUL_ASSIGN: "wrapping_mul", token.QUO_ASSIGN: "wrapping_div", token.REM_ASSIGN: "wrapping_rem"}[n.Tok]; ok {
			typ := e.basic(t, n)
			if typ[0] == 'i' || typ[0] == 'u' {
				return a + " = " + a + "." + m + "(" + b + ");\n"
			}
		}
		e.reject(n, "unsupported assignment "+n.Tok.String())
	case *ast.DeclStmt:
		if code := e.c.stockExternalStrings.emitStringDecl(e, n); code != "" {
			return code
		}
		if out := e.emitJSONV2DynamicDecl(n); out != "" {
			return out
		}
		g, ok := n.Decl.(*ast.GenDecl)
		if ok && g.Tok == token.CONST {
			return ""
		}
		if ok && g.Tok == token.TYPE {
			if code := e.lexicalOwnedDecl(g); code != "" {
				return code
			}
		}
		if ok && g.Tok == token.TYPE && (e.closedLocalTypeDefs(g) || e.lexicalIntegerTypeDecl(g)) {
			return ""
		}
		if ok && g.Tok == token.TYPE && (e.test || e.sortLocalTypeDecl(g) || e.closedEncoderSnapshotDecl(g)) {
			return e.localTestRecords(g)
		}
		if !ok || g.Tok != token.VAR {
			e.reject(n, "only local var declarations")
		}
		if decl, ok := e.emitOwnedBufferDecl(g); ok {
			return decl
		}
		var b strings.Builder
		for _, raw := range g.Specs {
			v := raw.(*ast.ValueSpec)
			if p := e.closedLocalCallableSlots; p != nil && p.decls[v] != nil {
				b.WriteString(e.emitLocalCallableDecl(p.decls[v]))
				continue
			}
			if decl := e.localZeroArrayViewDecl(v); decl != "" {
				b.WriteString(decl)
				continue
			}
			if e.discardedIntegerAddress(v) {
				continue
			}
			if code := e.recursiveZeroLocalDecl(v); code != "" {
				b.WriteString(code)
				continue
			}
			if code, ok := e.declareLocalByteBuffers(v); ok {
				b.WriteString(code)
				continue
			}
			if code := e.embeddedBuilderLocals(v); code != "" {
				b.WriteString(code)
				continue
			}
			if code, ok := e.declareLocalStringBuilders(v); ok {
				b.WriteString(code)
				continue
			}
			typs := make([]types.Type, len(v.Names))
			rust := make([]string, len(v.Names))
			for i, id := range v.Names {
				o := e.p.Info.Defs[id]
				if o == nil {
					e.reject(id, "unresolved local declaration")
				}
				typs[i] = o.Type()
				rust[i] = e.valueType(typs[i], id)
			}
			temps := make([]string, len(v.Names))
			if len(v.Values) > 0 && len(v.Names) > 1 {
				for i := range temps {
					temps[i] = fmt.Sprintf("_gvar%d", i)
				}
				fmt.Fprintf(&b, "let (%s) = %s;\n", strings.Join(temps, ", "), e.tupleValues(v.Values, typs, v))
			} else {
				for i := range temps {
					temps[i] = e.zero(typs[i], v)
				}
				if len(v.Values) == 1 {
					temps[0] = e.eval(v.Values[0], typs[0])
				}
			}
			for i, id := range v.Names {
				if id.Name == "_" {
					if len(v.Values) > 0 {
						fmt.Fprintf(&b, "let _: %s = %s;\n", rust[i], temps[i])
					}
				} else {
					if a := e.arraySlotVar(id); a != nil {
						fmt.Fprintf(&b, "let %s = %s;\n", name(id.Name), e.arraySlotInit(a, id, temps[i]))
					} else if obj := e.slotVar(id); obj != nil {
						fmt.Fprintf(&b, "let %s = <%s>::new(%s);\n", name(id.Name), e.valueType(types.NewPointer(obj.Type()), id), temps[i])
					} else {
						fmt.Fprintf(&b, "let mut %s: %s = %s;\n", e.c.readableName(e.p.Info.Defs[id],id.Name), rust[i], temps[i])
					}
				}
			}
		}
		return b.String()
	case *ast.IfStmt:
		if code := e.emitNativeCLIFileClose(n); code != "" { return code }
		if out := e.emitJSONV2DynamicIf(n); out != "" {
			return out
		}
		a := ""
		if n.Init != nil {
			a = e.stmt(n.Init, ret)
		}
		s := "if " + e.evalReadableCondition(n.Cond) + " " + e.stmt(n.Body, ret)
		if n.Else != nil {
			arm := e.stmt(n.Else, ret)
			direct := false
			if e.c.rustLayout != nil {
				// Use one real branch scope. A Go else-if initializer
				// still needs its own block around the nested condition.
				switch child := n.Else.(type) {
				case *ast.BlockStmt:
					direct = strings.HasPrefix(arm, "{\n")
				case *ast.IfStmt:
					direct = child.Init == nil && strings.HasPrefix(arm, "if ")
				}
			}
			if direct {
				s += "else " + arm
			} else {
				s += "else {\n" + arm + "}\n"
			}
		}
		if e.c.rustLayout != nil && n.Init == nil {
			// The wrapper would hold only this if statement: any
			// condition temporaries are in its expression, and the
			// actual branch scopes (including else/else-if) stay intact.
			return s
		}
		return "{\n" + a + s + "}\n"
	case *ast.SwitchStmt:
		if switchHasFallthrough(n) {
			return e.switchFallthrough(n, ret)
		}
		label := fmt.Sprintf("'go_switch_%d", n.Pos())
		child := e
		child.loopExit = "break " + label
		var b strings.Builder
		b.WriteString(label + ": {\n")
		if n.Init != nil {
			b.WriteString(e.stmt(n.Init, ret))
		}
		var tag types.Type
		if n.Tag != nil {
			tag = types.Default(e.p.Info.TypeOf(n.Tag))
			if clock := e.c.localSwitchClock; clock != nil && clock.switches[n] { tag = types.Typ[types.Int] }
			ty := e.basic(tag, n.Tag)
			fmt.Fprintf(&b, "let _g_switch_tag: %s = %s;\n", ty, e.eval(n.Tag, tag))
		}
		var fallback *ast.CaseClause
		for _, stmt := range n.Body.List {
			item := stmt.(*ast.CaseClause)
			if len(item.List) == 0 {
				fallback = item
				continue
			}
			b.WriteString("if " + e.switchCaseCondition(item, tag) + " {\n" + child.seq(item.Body, ret) + "break " + label + ";\n}\n")
		}
		if fallback != nil {
			b.WriteString("{\n" + child.seq(fallback.Body, ret) + "}\n")
		}
		b.WriteString("}\n")
		return b.String()
	case *ast.TypeSwitchStmt:
		if code := e.ordinaryAnyTypeSwitch(n, ret); code != "" {
			return code
		}
		return e.errorTypeSwitch(n, ret)
	case *ast.LabeledStmt:
		return e.labeledLoop(n, ret)
	case *ast.RangeStmt:
		return e.rangeStmt(n, ret, nil)
	case *ast.ForStmt:
		return e.forStmt(n, ret, nil)
	case *ast.IncDecStmt:
		if out := e.emitIntegerMapStep(n); out != "" {
			return out
		}
		if out := e.orderedScalarInc(n); out != "" {
			return out
		}
		t := e.basic(e.p.Info.TypeOf(n.X), n)
		if t == "f64" {
			// A specialized body can present already-substituted float64
			// operands even though the raw typed-AST preflight did not see
			// a concrete binary64 mutation. Keep this admission non-generic.
			if e.genericName != "" {
				e.reject(n, "binary64 increment is not admitted inside generic specializations")
			}
			b, _ := types.Unalias(e.p.Info.TypeOf(n.X)).(*types.Basic)
			id, ok := ast.Unparen(n.X).(*ast.Ident)
			if !e.c.floatScalarStepOrder || b == nil || b.Kind() != types.Float64 || !ok || e.globalVar(id) != nil || e.slotVar(id) != nil {
				e.reject(n, "binary64 increment requires a plain builtin float64 local")
			}
			e.c.usesFloatScalarStep = true
			op := "+"
			if n.Tok == token.DEC {
				op = "-"
			}
			a := e.lhs(id)
			return a + " = " + a + " " + op + " 1.0f64;\n"
		}
		if t[0] != 'i' && t[0] != 'u' {
			e.reject(n, "indexed increment supports integer values only")
		}
		m := "wrapping_add"
		if n.Tok == token.DEC {
			m = "wrapping_sub"
		}
		if p, path, ok := e.pointerPlace(n.X); ok {
			place := "_g_inc_place" + path
			dst := place
			if path == "" {
				dst = "*" + dst
			}
			return "{ let _g_inc_ptr = " + p + "; _g_inc_ptr.with_mut(|_g_inc_place| { " + dst + " = (" + dst + ")." + m + "(1" + t + "); }); }\n"
		}
		if x, ok := ast.Unparen(n.X).(*ast.IndexExpr); ok {
			host, ok := ast.Unparen(x.X).(*ast.Ident)
			if !ok {
				e.reject(x, "indexed increment requires a single local array or slice")
			}
			if _, ok := e.p.Info.ObjectOf(host).(*types.Var); !ok || e.globalVar(host) != nil {
				e.reject(x, "indexed increment requires a single local array or slice")
			}
			i := e.index(x.Index)
			if v := e.arraySlotVar(host); v != nil {
				a := e.object(v, v.Name())
				return "{let _g_inc_index = " + i + "; let _g_inc_value=" + a + ".get(_g_inc_index)." + m + "(1" + t + "); " + a + ".set(_g_inc_index,_g_inc_value); }\n"
			}
			if e.arrayType(e.p.Info.TypeOf(host), x) != nil {
				a := e.lhs(host)
				return "{let _g_inc_index = " + i + "; " + a + "[_g_inc_index] = " + a + "[_g_inc_index]." + m + "(1" + t + "); }\n"
			}
			if e.sliceType(e.p.Info.TypeOf(host), x) != nil {
				a := e.eval(host, nil)
				return "{let _g_inc_slice = " + a + "; let _g_inc_index = " + i + "; let _g_inc_value = _g_inc_slice.get(_g_inc_index)." + m + "(1" + t + "); _g_inc_slice.set(_g_inc_index,_g_inc_value); }\n"
			}
			e.reject(n, "indexed increment requires a single local array or slice")
		}
		a := e.lhs(n.X)
		return a + " = " + a + "." + m + "(1" + t + ");\n"
	case *ast.BranchStmt:
		if n.Tok == token.GOTO {
			if code := e.lexicalGotoBranch(n); code != "" {
				return code
			}
		}
		return e.loopBranch(n)
	case *ast.EmptyStmt:
		return ""
	}
	e.reject(s, fmt.Sprintf("statement %T", s))
	return ""
}
func (e Emitter) seq(stmts []ast.Stmt, ret types.Type) string {
	if p := e.forwardLocalLabels; p != nil && p.matchesBody(stmts) {
		return e.emitForwardLocalLabels(p, ret)
	}
	if code, ok := e.lexicalGotoSequence(stmts, ret); ok {
		return code
	}
	var b strings.Builder
	for i, s := range stmts {
		if plan := e.localSwitchRestart; plan != nil && plan.starts(stmts[i:]) {
			b.WriteString(e.emitLocalSwitchRestart(plan, ret))
			break
		}
		if branch, ok := s.(*ast.SwitchStmt); ok && i != 0 {
			if plan := e.planEffectfulByteCase(stmts[i-1], branch); plan != nil {
				child := e
				child.effectfulByteCase = plan
				b.WriteString(child.stmt(s, ret))
				continue
			}
		}
		b.WriteString(e.stmt(s, ret))
	}
	return b.String()
}

// Value receivers can be supported local nominal scalars, slices, maps, or structs.
func (e Emitter) receiverType(t types.Type, where ast.Node) string {
	if r:=e.recursiveRecord(t);r!=nil{return e.object(r.named.Obj(),r.named.Obj().Name())}
	if m := e.concreteMutableRecord(e.actualType(t), where); m != nil {
		return e.valueType(t, where)
	}
	if v := e.plainRecordAlias(t); v != nil {
		t = v
	}
	if e.nominalSlice(t) != nil || e.nominalMap(t) != nil {
		return e.valueType(t, where)
	}
	if e.nominalScalar(t) != nil {
		return e.basic(t, where)
	}
	v, ok := t.(*types.Named)
	if !ok || v.TypeParams().Len() != 0 {
		e.reject(where, "method requires a non-generic named struct value receiver")
	}
	if _, ok := v.Underlying().(*types.Struct); !ok || v.Obj().Pkg() == nil ||
		v.Obj().Parent() != v.Obj().Pkg().Scope() || e.c.pkgs[v.Obj().Pkg().Path()] == nil {
		e.reject(where, "method requires a local package named struct value receiver")
	}
	return e.valueType(t, where)
}
func (e Emitter) methodCall(n *ast.CallExpr, sel *ast.SelectorExpr, m *types.Selection) string {
	if code := e.sharedSliceMethod(n, sel); code != "" {
		return code
	}
	if code := e.ownedPullCall(n, sel); code != "" {
		return code
	}
	if code := e.ordinaryJSONNumberMethod(n, sel, m); code != "" {
		return code
	}
	if e.stockDurationString(n, m) {
		return e.durationText(e.eval(sel.X, nil))
	}
	if out := e.stockDurationUnitCall(n, sel, m); out != "" {
		return out
	}
	if f, ok := m.Obj().(*types.Func); ok && e.c.stockDurationGraph() {
		if sig := f.Type().(*types.Signature); sig.Recv() != nil && stockDurationType(sig.Recv().Type()) != nil {
			e.reject(n, "only direct stock Duration.String, Seconds, Minutes and Hours methods are lowered")
		}
	}
	if out := e.namedSliceLengthMethodExpr(n, m); out != "" {
		return out
	}
	if m.Kind() != types.MethodVal {
		e.reject(n, "method expressions are not lowered")
	}
	f := m.Obj().(*types.Func)
	sig := f.Type().(*types.Signature)
	promotedPath, promoted := e.closedPromotedMethod(m)
	if len(m.Index()) != 1 && !promoted {
		e.reject(n, "promoted method not lowered")
	}
	if p := e.scalarIface(m.Recv()); p != nil {
		return e.scalarInterfaceCall(n, sel, m, p)
	}
	var rt, host string
	method := name(f.Name())
	if el := e.ptrElem(sig.Recv().Type()); el != nil {
		rt = e.receiverType(el, n)
		if types.Identical(m.Recv(), sig.Recv().Type()) {
			host = e.eval(sel.X, nil)
		} else if site, ok := e.c.indexedReadonlyPointers[n]; ok {
			host = e.indexedReadonlyPointerHost(n, site)
		} else if v := e.recursiveZeroLocal(sel.X); v != nil && types.Identical(v.Type(), el) {
			host = e.object(v, v.Name()) + ".clone()"
		} else if e.recursiveRecord(el)!=nil {
            e.reject(n,"recursive methods require an explicit retained pointer receiver")
        } else if v := e.slotVar(sel.X); v != nil && types.Identical(m.Recv(), el) {
			host = e.object(v, v.Name()) + ".clone()"
			if scoped := e.c.scopedRecordSlots; !e.test && e.genericName == "" && scoped != nil && scoped.calls[n] == v {
				method = scopedRecordMethodName(f)
			}
		} else {
			e.reject(n, "implicit pointer receiver requires a named local record or slice slot")
		}
	} else if promoted {
		e.checkSiblingTrapOrder(append([]ast.Expr{sel.X}, n.Args...), "promoted value receiver mixes calls with potentially trapping operands")
		rt = e.receiverType(sig.Recv().Type(), n)
		host = "(" + e.eval(sel.X, nil) + ")" + promotedPath + ".clone()"
	} else if r := e.pointerValueMethodRecord(m); r != nil {
		rt = e.receiverType(r, n)
		host = e.pointerValueMethodSnapshot(n, sel)
	} else {
		if m.Indirect() || !types.Identical(m.Recv(), sig.Recv().Type()) {
			e.reject(n, "promoted, interface or pointer calls are not direct value-receiver calls")
		}
		rt = e.receiverType(sig.Recv().Type(), n)
		host = e.eval(sel.X, nil)
	}
	decl := "{ let _g_receiver = " + host + "; "
	call := rt + "::" + method + "(_g_receiver"
	if v := e.flatReceiver(sig.Recv().Type()); v != nil {
		call = "crate::" + packageName(v.Obj().Pkg().Path()) + "::" + flatMethodName(v, f.Name()) + "(_g_receiver"
	}
	if e.c.recursiveAnyCallbacks[f] != nil {
		if len(n.Args) != 1 || n.Ellipsis.IsValid() {
			e.reject(n, "borrowed recursive payload callback requires one direct argument")
		}
		return decl + call + ", " + e.recursiveAnyCallbackArg(n.Args[0]) + ") }"
	}
	if sig.Variadic() {
		return decl + call + joinArgs(e.variadicArgs(n, sig)) + ") }"
	}
	if len(n.Args) == 1 && sig.Params().Len() > 1 {
		expected := make([]types.Type, sig.Params().Len())
		args := make([]string, len(expected))
		for i := range args {
			expected[i] = sig.Params().At(i).Type()
			args[i] = fmt.Sprintf("_g_method%d", i)
		}
		return decl + "let (" + strings.Join(args, ", ") + ") = " + e.tupleValues(n.Args, expected, n) + "; " + call + joinArgs(args) + ") }"
	}
	if sig.Params().Len() != len(n.Args) {
		e.reject(n, "unsupported method arity")
	}
	var args []string
	for i, a := range n.Args {
		args = append(args, e.eval(a, sig.Params().At(i).Type()))
	}
	return decl + call + joinArgs(args) + ") }"
}
func (e Emitter) fun(f *ast.FuncDecl) (string, bool) {
	if code := e.embeddedBuilderMethod(f); code != "" {
		return code, false
	}
	if ready := e.liveLogicalFrontend(); ready != nil {
		if code := ready.renderHolderFactory(e, f); code != "" {
			return code, true
		}
		if f == ready.contents {
			return "", false
		}
	}
	if code := e.emitOrdinaryVMFactory(f); code != "" {
		return code, true
	}
	if code, ok := e.closedEncoderPreviewBody(f); ok {
		return code, f.Recv == nil
	}
	if code,ok:=e.renderHTTP1Function(f);ok { return code,true }
	if p := e.c.fixedCPUPool; p != nil {
		if f == p.runDecl { return p.render(e.c), true }
		if f == p.workerDecl { return "", false }
	}
	if p := e.c.nativeExecReplace; p != nil && f == p.main { return p.render(e.c.readableName(e.p.Info.Defs[f.Name], f.Name.Name)), true }
	if p := e.c.nativeSpawn; p != nil && f == p.main { return p.body, true }
	if p := e.c.nativeEnv; p != nil && f == p.main { return p.body, true }
	if p := e.c.nativeTCPLine; p != nil && f == p.main { return p.render(), true }
	if p := e.c.nativeTCPLine; p != nil && f == p.worker { return "", false }
	if p := e.c.nativeStdinLines; p != nil && f == p.main { return p.body, true }
	if p := e.c.nativeTextTemplates; p != nil && f == p.main { return p.body, true }
	if p := e.c.nativeURL; p != nil && f == p.main { return p.body, true }
	if p := e.c.nativeMutex; p != nil {
		if f == p.main { return p.body, true }
		if f == p.inc { return "", false }
	}
	if p := e.c.nativeXML; p != nil {
		if f == p.main { return p.body, true }
		if p.methods[f] { return "", false }
	}
	if p := e.c.terminalExit; p != nil && f == p.main { return p.body, true }
	if p := e.c.terminalStringPanic; p != nil && f == p.main { return p.body, true }
	if p := e.c.nativeEpoch; p != nil && f == p.main { return p.body, true }
	if p := e.c.nativeLogging; p != nil && f == p.main { return p.body, true }
	if p := e.c.nativeSignalContext; p != nil && f == p.main { return p.body, true }
	if p := e.c.nativeRegularRead; p != nil {
		if f == p.main { return p.body, true }
		if f == p.check || p.deferred[f] { return "", false }
	}
	if p := e.c.nativeRandom; p != nil && f == p.main { return p.body, true }
	if p := e.c.nativeFlag; p != nil && f == p.main { return e.renderNativeFlagCommand(p), true }
	if p := e.c.staticEmbed; p != nil && f == p.main { return p.mainRust, true }
	if w := e.c.timedWorker; w != nil {
		if f == w.main { return w.code, true }
		if f == w.worker { return "", false }
	}
	if code:=e.c.boundedAtomicGroupCode[f]; code!="" {return code,true}
	if code := e.c.boundedChannelCode[f]; code != "" { return code, true }
	if p := e.c.intPipeline; p != nil { if code := p.code[f]; code != "" { return code, true } }
	if e.c.counterFactories != nil {
		if factory := e.c.counterFactories.factories[f]; factory != nil {
			return factory.emit(f), true
		}
	}
	if (f.Type.TypeParams != nil && e.genericName == "") || f.Body == nil || (f.Recv == nil && f.Name.Name == "init") {
		e.reject(f, "generic functions, external bodies and package init not emitted")
	}
	fn := e.p.Info.Defs[f.Name].(*types.Func)
	if q := e.c.markerExample; e.test && q != nil && q.external == e.p && q.root == f {
		return "#[test]\nfn " + e.c.readableName(fn, f.Name.Name) + "() {\n" +
			q.render(e, e.c.testExamples[fn]) + "}\n", false
	}
	e.reflectMetadataBody = nil
	if q := e.readOnlyReflectPackage(); q != nil {
		e.reflectMetadataBody = q.bodies[f]
	}
	if code := e.emitStockBigIntExample(f, fn); code != "" {
		return code, false
	}
	if q := e.c.jsonV1RecordExamples[fn]; e.test && q != nil {
		name := e.c.readableName(fn, f.Name.Name)
		return "#[test]\nfn " + name + "() {\n" + e.wallFixturePrelude() + e.emitJSONV1RecordExample(q, e.c.testExamples[fn]) + "}\n", false
	}
	if q := e.c.exampleOncePlans[fn]; e.test && q != nil {
		name := e.c.readableName(fn, f.Name.Name)
		return "#[test]\nfn " + name + "() {\n" + e.wallFixturePrelude() + wrapGoExampleBody(q.rust(), e.c.testExamples[fn]) + "}\n", false
	}
	if q := e.c.recursiveIntExample; e.test && q.ownsRoot(e.p, f) {
		return "#[test]\nfn " + e.c.readableName(fn, f.Name.Name) + "() {\n" +
			q.emitRoot(e, f, e.c.testExamples[fn]) + "}\n", false
	}
	if q := e.c.examplePipes[fn]; e.test && q != nil {
		name := e.c.readableName(fn, f.Name.Name)
		return "#[test]\nfn " + name + "() {\n" + e.wallFixturePrelude() + e.emitExamplePipe(q, e.c.testExamples[fn]) + "}\n", false
	}
	sig := fn.Type().(*types.Signature)
	if e.production() && e.genericName == "" && sig.Recv() != nil {
		if n := e.nominalSlice(types.Unalias(sig.Recv().Type())); n != nil &&
			types.Identical(n.Underlying().(*types.Slice).Elem(), types.Typ[types.Int]) {
			e.namedSliceLengthBuiltin = typedNamedSliceLengthCall(e.p.Info, f, n, sig)
		}
	}
	helper := e.c.testHelpers[fn]
	if helper != nil {
		e.testContext = "_g_test_ctx"
		e.testHandles = map[*types.Var]bool{helper.handle: true}
		e.testCallbacks = helper.callbacks
		e.testPacket = helper.packet
	}
	e.slots = e.findSlots(f, sig)
	e.closedScalarSwitches = e.planClosedScalarSwitches(f)
	e.receiverEndianReads = e.planReceiverEndianReads(f, sig)
	e.receiverRemainingReads = e.planReceiverRemainingReads(f, sig)
	e.receiverByteIndexReads = e.planReceiverByteIndexReads(f, sig)
	e.byteFillLoop = e.planByteFill(f, sig)
	e.byteRangeCounts = e.planByteRangeCounts(f, sig)
	e.stringMismatchRanges = e.planStringMismatchRanges(f, sig)
	e.pureCursor = e.planPureByteCursor(f, sig)
	e.borrowedByteLeaf = e.planBorrowedByteLeafRange(f, sig)
	e.byteLoopMoves = e.planByteLoopMoves(f, sig)
	e.terminalByteAppend, e.terminalWordAppend = nil, nil
	e.terminalByteForward = e.planTerminalByteForward(f, sig)
	if e.production() && e.genericName == "" && e.c.heapClasses != "" {
		e.terminalByteAppend = planTerminalByteAppend(e.p, f, sig, e.slots)
		e.terminalWordAppend = planTerminalWordAppends(e.p, f, sig, e.slots)
	}
	e.localRuneHeaderMoves = nil
	if !e.test && e.genericName == "" && e.c.heapClasses != "" {
		e.localRuneHeaderMoves = planLocalRuneHeaderMoves(e.p, f, sig, e.slots)
	}
	e.localMarks = e.planLocalBoolMarks(f)
	e.localRows = e.planPrivateIntRows(f)
	e.localRuneVectors = e.planPrivateRuneVectors(f)
	e.localStringSplits = e.planPrivateStringSplits(f)
	e.countedIntScalarCalls = e.planCountedIntScalarCalls(f.Body)
	e.privateAdjacentRows = e.planPrivateAdjacentRows(f)
	if e.production() && e.genericName == "" {
		e.lexicalIntegerTypes = e.c.lexicalIntegerPlans[f]
	}
	e.arraySlots = e.findArraySlots(f, sig)
	e.localEmptyRecords = e.planLocalEmptyRecordArrays(f.Body)
	e.ownedLexicalRecords = nil
	if e.production() && e.genericName == "" {
		e.ownedLexicalRecords = e.c.lexicalOwnedRecords[f]
	}
	e.stableStringIndexes = e.planStableLocalStringIndexes(f.Body)
	e.endianTemps = nil
	if len(e.arraySlots) != 0 && e.c.pkgs["encoding/binary"] == nil {
		e.endianTemps = planEndianTemps(f, e.p.Info)
	}
	isTest := f.Recv == nil && e.test && looksLikeGoTest(f.Name.Name, "Test")
	e.callbackRangeUnit = isTest
	e.benchmark = e.c.benchmarkHandles[fn]
	ex, hasExample := e.c.testExamples[fn]
	e.example = hasExample
	isHarness := isTest || e.benchmark != nil || hasExample
	if isTest {
		if !testingParam(e.p, f, "T") || !goTestSyntax(f, "T") {
			e.reject(f, "only standard TestX(*testing.T) supported")
		}
		e.testHandles = map[*types.Var]bool{sig.Params().At(0): true}
	}
	e.formatReporters = e.findFormatReporters(f)
	e.scopedHashes = e.planScopedHashes(f)
	e.ownedBuffers, e.ownedBufferCalls = e.planOwnedBuffers(f)
	e.exampleStreamClosePlan = e.c.exampleStreamCloses[fn]
	namedResultDefer := e.planNamedResultDefer(f, sig)
	e.namedErrorResultSlots = nil
	if e.c.wallCalendarUTCProfile {
		e.namedErrorDefer = e.planNamedErrorDefer(f, sig)
		if e.namedErrorDefer != nil && e.c.rustLayout == nil {
			// A return can commit into a named result while an ordinary
			// local of the same Go spelling is in scope. Keep the live
			// slots keyed by object, including in the prefix and cleanup.
			// Readable layout already assigns unique names by object.
			e.namedErrorResultSlots = make(map[*types.Var]string, len(e.namedErrorDefer.results))
			for i, result := range e.namedErrorDefer.results {
				e.namedErrorResultSlots[result] = fmt.Sprintf("_rg_named_error_slot_%d", i)
			}
		}
	}
	liveReceiverDefer := e.liveReceiverDeferPlan(f)
	if namedResultDefer == nil && e.namedErrorDefer == nil && liveReceiverDefer == nil && e.exampleStreamClosePlan == nil && (e.c.plainStringRecover == nil || e.c.plainStringRecover.main != f) {
		e.staticDefers = e.planStaticDefers(f, sig)
		if !e.staticDefers {
			e.typedRecover = e.planTypedRecover(f, sig)
		}
	}
	if at := e.closedLiteralStringRecoveryRead(f); at != nil {
		e.reject(at, "closed literal string table reads are not lowered in a recovering function")
	}
	e.recordArrayReads = e.planDirectRecordArrayReads(f.Body, sig)
	e.safeByteRangeReads = e.planSafeByteRangeReads(f.Body, sig)
	e.guardedByteSuffixes = e.planGuardedByteSuffixes(f.Body)
	e.planEndianPrefixProof(f.Body)
	e.planEndianProof(f.Body)
	e.recursiveLocal = e.planRecursiveLocal(f)
	if e.c.wallStockFlow != nil && e.typedRecover == nil && !e.staticDefers && namedResultDefer == nil && e.namedErrorDefer == nil &&
		(e.c.plainStringRecover == nil || e.c.plainStringRecover.main != f) {
		e.localSwitchRestart = planLocalSwitchRestart(e.p.Info, f)
		e.forwardLocalLabels = planForwardLocalLabels(e.p.Info, f)
	}
	e.scannerDelimiters = e.planScannerDelimiters(f.Body)
	e.closedLocalCallableSlots = nil
	if namedResultDefer == nil {
		e.closedLocalCallableSlots = e.planClosedLocalCallableSlots(f)
	}
	e.closures = e.findClosures(f)
	e.useTestCell = isTest && (e.rootUsesHelper(f) || e.c.branchGenericOrder)
	if isTest {
		e.readableTestRoot = e.planReadableTestRoot(f)
	}
	var args []string
	receiverSlot := ""
	receiverType := ""
	scopedReceiver := ""
	emittedName := e.c.readableName(fn,f.Name.Name)
	if e.genericName != "" {
		emittedName = e.genericName
	}
	if recv := sig.Recv(); recv != nil {
		if f.Name.Name == "_" {
			e.reject(f, "blank method name")
		}
		param := "_g_unused_receiver"
		if recv.Name() != "" && recv.Name() != "_" {
			param = "mut " + name(recv.Name())
		}
		if ptr, ok := recv.Type().(*types.Pointer); ok && e.nominalSlice(ptr.Elem()) != nil {
			// Named slices are aliases, not distinct nominal Rust structs.
			// Qualify their pointer methods like their value methods.
			emittedName = flatMethodName(e.nominalSlice(ptr.Elem()), f.Name.Name)
			args = append(args, param+": "+e.valueType(recv.Type(), f))
		} else if r:=e.recursivePointer(recv.Type());r!=nil {
            receiverType=e.receiverType(r.named,f)
            args=append(args,param+": crate::go_recursive_record::RecursivePtr<Self>")
		} else if el := e.ptrElem(recv.Type()); el != nil {
			receiverType = e.receiverType(el, f)
			e.c.usesPtr = true
			args = append(args, param+": crate::go_ptr::Ptr<Self>")
			if scoped := e.c.scopedRecordSlots; !e.test && e.genericName == "" && scoped != nil && scoped.methods[fn] {
				scopedReceiver = param
			}
		} else if v := e.flatReceiver(recv.Type()); v != nil {
			receiverType = e.receiverType(recv.Type(), f)
			emittedName = flatMethodName(v, f.Name.Name)
			args = append(args, param+": "+receiverType)
			receiverType = ""
		} else {
            if e.recursiveRecord(recv.Type())!=nil{e.reject(f,"recursive records require pointer receiver methods")}
			receiverType = e.receiverType(recv.Type(), f)
			args = append(args, param+": Self")
			if e.slots[recv] {
				e.c.usesArrayRecvSlot = true
				e.c.usesPtr = true
				id := name(recv.Name())
				receiverSlot = "let " + id + " = crate::go_ptr::Ptr::new(" + id + ");\n"
			}
		}
	}
	result := ""
	var resultDecls, scalarParamSlots strings.Builder
	var rt types.Type
	if !isHarness {
		if sig.Variadic() && e.testPacket == nil {
			e.variadicSlice(sig, f)
		}
		for i := 0; i < sig.Params().Len(); i++ {
			v := sig.Params().At(i)
			if v.Name() == "" || v.Name() == "_" {
				if arg := e.retainedArityDiscardedParameter(fn, v, f); arg != "" {
					args = append(args, arg)
					continue
				}
				if arg := e.ordinaryVMCallDeclaration(fn, v, f); arg != "" {
					args = append(args, arg)
					continue
				}
				if e.stockCopyValueUnusedParameter(f, v) {
					args = append(args, fmt.Sprintf("_g_copy_unused_arg_%d: %s", i, e.valueType(v.Type(), f)))
					continue
				}
				e.reject(f, "named scalar parameters required")
			}
			if helper != nil && v == helper.handle {
				args = append(args, "_g_test_ctx: &std::cell::Cell<bool>")
				continue
			}
			if e.testPacket != nil {
				var rust string
				switch v {
				case e.testPacket.format:
					rust = "&[crate::go_test_packet::Part]"
				case e.testPacket.values:
					rust = "Vec<crate::go_test_packet::Value>"
				}
				if rust != "" {
					args = append(args, name(v.Name())+": "+rust)
					continue
				}
			}
			if q := e.reflectMetadataBody; q != nil && q.param == v {
				args = append(args, e.object(v, v.Name())+": crate::go_reflect_metadata::Record")
				continue
			}
			if rust := e.ordinaryBinaryAnyParam(v, f); rust != "" {
				args = append(args, e.object(v, v.Name())+": "+rust)
				continue
			}
			if e.c.recursiveAnyCallbackParams[v] {
				args = append(args, "mut "+name(v.Name())+": "+recursiveAnyCallbackRustType)
				continue
			}
			if _, ok := e.testCallbacks[v]; ok {
				cb, ok := e.actualType(v.Type()).(*types.Signature)
				if !ok {
					e.reject(f, "invalid test callback signature")
				}
				rust := e.callbackRust(cb, f)
				if helper != nil && helper.inlineBool == v {
					rust = "impl FnOnce() -> bool"
				}
				args = append(args, name(v.Name())+": "+rust)
				continue
			}
			if q := e.c.legacyRandSourceFunctions[fn]; q != nil && q.formal == v {
				args = append(args, e.c.readableName(v,v.Name())+": crate::go_legacy_rand::Seeded")
				continue
			}
			if formal := e.emitLegacyRandBorrowFormal(fn, v, f); formal != "" {
				args = append(args, formal)
				continue
			}
			if q := e.c.fixedFloatRowFuncs[fn]; q != nil && q.param == v {
				e.c.usesSlice, e.c.usesArrayFields, e.c.usesFixedFloatRows = true, true, true
				args = append(args, fmt.Sprintf("%s: crate::go_slice::FloatArrayRow<%d>", e.c.readableName(v,v.Name()), q.width))
				continue
			}
			paramType := v.Type()
			if plan := e.c.stockExternalUnit; plan != nil && plan.pkg == e.p && plan.formal == v {
				paramType = plan.concrete
			}
			args = append(args, "mut "+e.c.readableName(v,v.Name())+": "+e.valueType(paramType, f))
			if e.slots[v] && scalarPointerElem(types.NewPointer(v.Type())) != nil {
				id := name(v.Name())
				fmt.Fprintf(&scalarParamSlots, "let %s = <%s>::new(%s);\n", id, e.valueType(types.NewPointer(v.Type()), f), id)
			}
		}
		if count := sig.Results().Len(); count > 0 {
			results := make([]string, count)
			var bindings []string
			for i := range results {
				v := sig.Results().At(i)
				results[i] = e.valueType(v.Type(), f)
				if v.Name() != "" {
					local := e.object(v, v.Name())
					if v.Name() == "_" {
						local = fmt.Sprintf("_g_blank_result_%d", i)
					}
					fmt.Fprintf(&resultDecls, "let mut %s: %s = %s;\n", local, results[i], e.zero(v.Type(), f))
					// Returning the record is a value copy. Moving it would
					// expose the caller's returned array through older views
					// of this function's named result slot.
					if v.Name() != "_" && hasArrayFields(e.actualType(v.Type())) {
						local = e.readValue(v.Type(), f, local)
					}
					bindings = append(bindings, local)
				}
			}
			if len(bindings) > 0 {
				e.naked = bindings[0]
				if count > 1 {
					e.naked = "(" + strings.Join(bindings, ", ") + ")"
				}
			}
			if count == 1 {
				rt = e.actualType(sig.Results().At(0).Type())
				result = " -> " + results[0]
			} else {
				rt = sig.Results()
				result = " -> (" + strings.Join(results, ", ") + ")"
			}
		}
	}
	prefix := "pub fn "
	if receiverType != "" {
		prefix = e.c.libraryMemberVisibility(f.Name.Name) + " fn "
	}
	if e.mutableRecordEmission && !f.Name.IsExported() || !e.mutableRecordEmission && (e.genericName != "" || helper != nil || e.c.privateRecordSignature(sig)) {
		prefix = "pub(crate) fn "
	}
	if e.c.rustLayout != nil && !fn.Exported() && !(e.p.Name == "main" && f.Name.Name == "main") { prefix = "pub(super) fn " }
	if e.c.legacyRandSourceFunctions[fn] != nil || e.c.legacyRandBorrowFunctions[fn] != nil || e.c.fixedFloatRowFuncs[fn] != nil {
		prefix = "pub(crate) fn "
	}
	if e.mutableScalarFieldEmission && f.Doc != nil {
		for _, comment := range f.Doc.List {
			if comment.Text == "//go:noinline" {
				prefix = "#[inline(never)]\n" + prefix
				break
			}
		}
	}
	if isHarness {
		prefix = "#[test]\nfn "
		if e.benchmark != nil {
			prefix = "#[test]\n#[ignore = \"fixed-count Go benchmark workload replay\"]\nfn "
		}
	}
	if isTest {
		e.localConstStringRows = e.checkLocalConstStringRows(f.Body, true)
	}
	e.checkNamedArrayReturns(f.Body, sig.Results())
	e.checkIOOwnershipStores(f.Body)
	e.checkedPointerValueMethods = e.c.pointerValueMethodOrderGraph && (!e.test || e.c.closedStockTestOnly()) && e.genericName == ""
	e.collectValueArrayNewHandles(f.Body, sig)
	e.fixedFloatMatrixBody, e.fixedFloatMatrixSignature = f.Body, sig
	e.checkMapOrder(f.Body)
	e.checkDefaultIntPackageOperands(f.Body)
	e.pathDotReturn, e.pathDotParam = e.planPathDotReturn(f, fn, sig)
	var code string
	if namedResultDefer != nil {
		code = e.emitNamedResultDefer(namedResultDefer)
	} else if e.namedErrorDefer != nil {
		code = e.emitNamedErrorDefer(f, e.namedErrorDefer, rt)
	} else if liveReceiverDefer != nil {
		code = e.emitLiveReceiverDefer(f.Body, liveReceiverDefer, rt)
	} else if p := e.c.nativeTestTemp; isTest && p != nil && p.bodies[f] != "" {
		code = p.bodies[f]
	} else if q := e.c.recursiveIntExample; isTest && q != nil && q.eachUnit != nil && q.eachUnit.root == f {
		// The original diagnostic remains in the normal root harness
		// and the live synchronous closure uses its same failure cell.
		e.useTestCell = true
		code = q.eachUnit.render(e)
		if code == "" {
			e.reject(f, "prepared recursive callback root lacks its exact active source ticket")
		}
	} else if q := e.c.recursiveIntExample; isTest && q != nil && q.tableUnits[f] != nil {
		// Eager rows retain original owner pointers; each synchronous
		// child failure feeds the ordinary selected root's failure cell.
		e.useTestCell = true
		code = q.tableUnits[f].render(e)
		if code == "" {
			e.reject(f, "prepared recursive pointer table lacks its exact active source ticket")
		}
	} else {
		code = e.emitLexicalLoopRestart(f.Body, rt)
		if code == "" {
			code = e.seq(f.Body.List, rt) + terminalSwitchTail(f.Body, rt != nil)
		}
	}
	if p := e.c.plainStringRecover; p != nil && p.main == f {
		code = e.plainStringRecoverBody(code, p)
	} else if e.typedRecover != nil {
		code = e.typedRecoverBody(code)
	} else if e.staticDefers {
		code = "let mut _g_defers = crate::go_defer::Defers::default();\n" + code
	}
	if !isHarness && e.isSmallReceiverEndianLeaf(f, sig) {
		prefix = "#[inline]\n" + prefix
	}
	// Permit cross-crate inlining of a thin fixed-width serializer, without
	// marking enclosing loops or unrelated functions for inline expansion.
	if !isHarness && len(f.Body.List) == 1 {
		if ret, ok := f.Body.List[0].(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
			if call, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr); ok && (e.c.stackAppendSites[call] || e.terminalByteForward != nil && e.terminalByteForward.call == call) {
				prefix = "#[inline]\n" + prefix
			}
		}
	}
	code = receiverSlot + scalarParamSlots.String() + resultDecls.String() + code
	if e.pureCursor != nil {
		code = name(e.pureCursor.v.Name()) + ".with_values(|mut _g_byte_cursor| {\n" + code + "})\n"
	} else if e.borrowedByteLeaf != nil {
		v := e.borrowedByteLeaf.source
		code = e.object(v, v.Name()) + ".with_values(|_g_leaf_bytes| {\n" + code + "})\n"
	}
	if hasExample {
		if e.exampleStreamClosePlan != nil {
			code = "crate::go_example::run_with_close(|_g_example_registered_close| {\n" + code + "}, " + rustByteLiteral(ex.wanted) + ");\n"
		} else {
			code = wrapGoExampleBody(code, ex)
		}
		code = e.nativeStockExpExamplePrelude(fn) + code
	} else if e.readableTestRoot != nil {
		code = e.readableTestRoot.render(code)
	} else if isHarness {
		if e.benchmark != nil {
			code = e.benchmarkPrelude() + code
		}
		state, failed := "let mut _g_failed = false;", "_g_failed"
		if e.useTestCell || len(e.closures) > 0 {
			state, failed = "let _g_failed = std::cell::Cell::new(false);", "_g_failed.get()"
		}
		run := "(|| {\n" + code + "})();"
		// The payload may come from a helper or package emitted after this
		// root. The precollected named-string tags cover both orders.
		if e.c.hasNamedStringPanicType() {
			e.c.typedPanicTests = true
			run = "crate::go_typed_panic::run_test(|| {\n" + code + "});"
		}
		code = state + "\n" + run + "\nassert!(!" + failed + ", \"Go test reported one or more errors\");\n"
	}
	if isHarness {
		if !hasExample {
			code = e.nativeStockExpExamplePrelude(fn) + e.externalMathTablePrelude(fn) +
				e.c.stockExternalStrings.emitPrelude(e, fn) + code
		}
		code = e.wallFixturePrelude() + code
	}
	if isTest && e.c.closedPackageInit != nil {
		code = "crate::__rg_init_closed_package();\n" + code
	}
	body := prefix + emittedName + "(" + strings.Join(args, ", ") + ")" + result + " {\n" + code + "}\n"
	if receiverType != "" {
		if scopedReceiver != "" {
			// Reuse the exact existing method body, including sequencing and
			// RefCell borrow timing, not a second pointer lowering.
			args[0] = scopedReceiver + ": crate::go_ptr::ScopedRecordSlot<'_,Self>"
			body += "pub(crate) fn " + scopedRecordMethodName(fn) + "(" + strings.Join(args, ", ") + ")" + result + " {\n" + code + "}\n"
		}
		return "impl " + receiverType + " {\n" + body + "}\n", false
	}
	return body + e.borrowedByteLeafBody(f, fn, result, rt), !isHarness
}
func allowedImport(v string) bool {
	switch v {
	case "fmt", "testing", "errors", "bytes", "unicode/utf8", "encoding/json", "strconv", "encoding/binary", "hash/crc32", "hash/adler32", "hash/fnv", "math", "math/bits", "sort", "slices", "maps", "strings", "io", "cmp", "flag", "unicode", "path/filepath", "bufio":
		return true
	}
	return false
}
func (c *Compiler) emit() {
	c.collectNativeStockIEEE()
	c.collectASCIIIndexRuneGraph()
	c.collectLocalContext()
	// JSON record Marshal admits only the ordinary Ptr ABI, not RecursivePtr.
	c.collectRecursiveRecords()
	c.sealedNominal = c.planSealedNominalSwitches()
	c.collectOrdinaryAnyPackages()
	c.collectOrdinaryRetainedOptions()
	c.collectJSONV1NumberedClosedSources()
	c.collectOrdinaryJSONInt64Calls()
	c.collectOrdinaryJSONFloat64Calls()
	c.collectJSONV2Buffers()
	c.collectNativeBufioGraph()
	c.collectNativeBufioReadFrom()
	c.collectByteReaderCapability()
	c.collectUnsignedPointerCompounds()
	c.collectRecursiveZeroLocals()
	c.checkRecursiveRecordCaptures()
	c.collectRecursiveAnyCallbacks()
	c.collectNativeStdinLines()
	c.collectNativeTextTemplates()
	c.collectNativeURL()
	c.collectNativeXML()
	c.collectNativeEnvCommand()
	c.collectTCPLine()
	c.collectHTTP1Static()
	c.collectExecReplacement()
	c.collectSpawnProcesses()
	c.collectNativeMutexCounters()
	c.collectTerminalExit()
	c.collectTerminalStringPanic()
	c.collectNativeFlagCommand()
	c.collectStockLocalSwitchClock()
	if c.localSwitchClock == nil { c.collectNativeEpoch() }
	c.collectClosedUTCCalendar()
	c.collectWallCalendarFixtures()
	c.collectNativeLogging()
	c.collectNativeSignalContext()
	c.collectNativeRegularRead()
	c.collectNativeTestTemp()
	c.collectNativeRandom()
	c.collectStaticEmbedCommand()
	c.collectTimedWorker()
	c.collectNativeWorkerPool()
	c.collectFixedCPUPool()
	c.collectDetachedPrintWorkers()
	c.collectModernTimerDemo()
	c.collectNativeTicker()
	c.collectSleepingSelect()
	c.collectNativeStatefulOwner()
	c.collectBoundedAtomicGroup()
	c.collectPlainStringRecover()
	if c.timedWorker == nil {
		c.collectBoundedIntPipeline()
		if c.intPipeline == nil { c.collectBoundedChannels() }
	}
	c.collectRecursiveIntRecurrences()
	c.collectIntYieldRecurrences()
	c.collectLinkedIntList()
	c.collectCounterFactories()
	c.collectLexicalPaths()
	c.collectDecimalUint64Order()
	c.collectPrivateReadOnlyTestBytes()
	c.collectNewStringOrdering()
	c.collectLocalSortCallbacks()
	c.collectConstStringArrayRowsOrder()
	c.collectReaderAtFields()
	c.collectEmptyMapValueOrder()
	c.collectStockFloatCasts()
	c.collectNamedSliceCastOrder()
	c.collectNamedTextElementSnapshots()
	c.collectItoaOrder()
	c.collectBinary32Order()
	c.collectIntegerExtremumOrder()
	c.collectFloatExtremumOrder()
	c.collectBitsRotateOrder()
	c.collectNativeRotate32Source()
	c.collectFixedFieldBitwiseOrder()
	c.collectClosedEndianEntryBounds()
	c.collectNativeStockTrig()
	c.prepareStockExternalBessel()
	c.prepareStockExternalLgamma()
	c.collectAnonymousTestScalarTableOrder()
	c.collectBitsTrailingZeros8Order()
	c.collectNativeBitCountOrder()
	c.collectFloatPredicateOrder()
	if c.nativeRandom == nil { c.collectNativePCG() }
	c.collectNativeLegacyRand()
	c.collectFixedFloatRows()
	c.collectWrappedErrorOrder()
	c.collectDefaultFloatPrints()
	c.collectPlainSlicePrints()
	c.collectPrivateStringAppends()
	c.collectClosedPrintlnAliases()
	c.collectStringTransformCalls()
	c.collectVariadicIntStdout()
	c.collectNativeSHA256()
	c.collectAdvancedStdout()
	c.collectFreshBufferFormats()
	c.collectPrivateIntSnapshots()
	c.collectNativePrintfs()
	c.collectErrorPrints()
	c.collectLiteralNumericCalls()
	c.collectLiteralRegexpCalls()
	c.collectRegexpASCIIRuns()
	c.collectRegexpQuoteMeta()
	c.collectProcessInput()
	c.collectDynamicDecimalAtoi()
	c.collectRecordPrints()
	c.collectScalarPointerStdout()
	c.collectMapValueConsumers()
	c.collectSliceClearOrder()
	c.collectGlobalScalarRangeOrder()
	c.collectNumericTestDiagnosticOrder()
	c.collectSliceCompoundOrder()
	c.collectParallelIntSliceRows()
	c.collectByteCompareOrder()
	c.collectByteSliceSortCallees()
	c.collectWholeStaticByteAppends()
	c.collectFreshLiteralTestAppends()
	c.collectMixedLocalByteErrorRows()
	c.collectCountedIntSliceReads()
	c.collectLocalRuneSlices()
	c.collectLocalRuneSwapSnapshots()
	c.collectOrderedSliceReadOrder()
	c.collectSortFindCalls()
	c.collectSlicesDeleteFunc()
	c.collectByteCountOrder()
	c.collectLocalUnsignedArrays()
	c.collectNumericUintptrOrder()
	c.collectPointerZeroTailMakes()
	c.collectWordRecordsAndGroupedGlobals()
	c.collectStringCursorOrder()
	c.collectBytealgOrder()
	c.collectStringPartitionOrder()
	c.collectSplitSeqRanges()
	c.collectUTF8RuneCodecOrder()
	c.collectNativeByteTrimOrder()
	c.collectPaddedDecimalOrder()
	c.collectDecimalMismatchOrder()
	c.collectSharpDiagnosticOrder()
	c.collectSharpStringSliceOrder()
	c.collectFNV64Order()
	c.collectSortedMapOrder()
	c.collectRuneUnicodeOrder()
	c.collectStaticDeferOrder()
	c.collectLexicalIntegerTypes()
	c.collectReturnedRuneBytes()
	c.collectAddressedArrayReceivers()
	c.collectScalarInterfaces()
	c.collectClosedValueInterfaces()
	c.collectScalarPointerOrder()
	c.collectFloatFieldOrder()
	c.collectNativeStockRounding()
	c.collectNativeStockModFMA()
	c.collectStoredStringBytes()
	c.collectReturnedFormatBytes()
	c.collectByteBufferViews()
	c.collectPrivateByteBufferFields()
	c.collectLocalTestBufferContents()
	c.collectInitialByteBufferGrow(false)
	c.collectCopyBuffer()
	c.collectOwnedBufferSeeds()
	c.collectReadAtLeastOrder()
	c.collectNewBufferHandleOrder()
	c.collectStringReaderSeekOrder()
	c.collectLocalPrivateRecordTypes()
	c.collectStringBuilderOrder()
	c.collectLocalBuilderFormats()
	c.collectStaticStringLookupOrder()
	c.collectStaticStringInt64Maps()
	c.collectClosedSuffixScanner()
	c.collectStaticNominalStringMaps()
	c.collectNominalStringerPrints()
	c.collectNominalTextErrors()
	c.collectOrdinarySliceSprintf()
	c.collectTerminalIntegerPanics()
	c.collectImmediateScalarStringPanics()
	c.collectLexicalOwnedRecords()
	c.collectImmediateScalarVoidOrder()
	c.collectLocalEmptyRecordArrayOrder()
	c.collectHexDecodeStrings()
	c.qualifyHexDecodeString()
	c.collectTaggedErrors()
	c.collectClosedRecordErrors()
	c.collectBase64Calls()
	c.collectClosedLiteralStringTables()
	c.verifyWholeExternalLiteralStartup()
	c.collectIndexedByteReads()
	c.collectPrivateByteAppends()
	c.collectDefaultByteSpreads()
	c.genericContext = types.NewContext()
	c.collectStockDurations()
	c.collectTestHelpers()
	c.collectLocalIntMatrixTestTables()
	c.collectLocalIntMatrixTestEqual()
	c.collectLexicalTestByteRecords()
	c.collectBenchmarks()
	c.collectTestExamples()
	if c.observeExamplePretrim && ((!c.unitExamplesSelection && !c.stdoutExampleSelection) || len(c.testExamples)!=1) {
		fail("example","raw Example observation requires exactly one selected runnable Example")
	}
	c.collectRecursiveIntExamples()
	c.collectMarkerMapExample()
	c.collectNativeStockExpExample()
	c.collectWallStockFlow()
	c.collectClosedEmbeddedBuilders()
	c.collectInitialByteBufferGrow(true)
	c.collectStockBigIntExample()
	c.collectNativeAppendFloat()
	c.collectNativeAppendIntegerExample()
	c.collectStockByteReplacerExample()
	c.collectStockOSExpand()
	c.collectExampleMapsEqual()
	c.collectScalarPointerTestRows()
	c.collectOrderedIntSliceIndexCalls()
	c.collectOrderedIntSliceExtremeCalls()
	c.collectExampleMultiReaders()
	c.collectBuilderFanouts()
	c.collectExampleStreamCloses()
	c.collectExampleBufferedStdout()
	c.collectExampleWriteStrings()
	c.collectExampleSectionReaderCopies()
	c.collectExampleCopyStringReaders()
	c.collectExampleLimitedReaderCopies()
	c.collectExampleTeeReaders()
	c.collectScopedRecordSlots()
	c.collectExampleFatalCalls()
	c.collectJSONV1RecordExamples()
	c.collectScannerExampleStderr()
	c.collectTestRuneRows()
	c.collectRuneConstructorTables()
	c.collectProjectedTestBytes()
	c.collectLiteralTestBytes()
	c.collectMutableRecords()
	c.collectFiniteValueTestRows()
	c.collectInlineTestBoolCallbacks()
	c.collectSliceDirectRanges()
	c.collectBorrowedByteLeaves()
	c.collectMapsDeleteFunc()
	c.collectMapsInsertAll()
	c.collectPushSequences()
	c.collectExampleIntCollect()
	c.collectExampleIntAppendSeq()
	c.collectGenericCalls()
	c.collectZeroFieldWordMethods()
	c.collectRecords()
	c.collectZeroFieldWordGlobals()
	c.collectPointerValueMethodOrder()
	c.collectTestAggregateSliceOrder()
	c.collectConcreteIntDeepEqual()
	c.collectLiveUnitStringFixtures()
	c.collectTestRecordVectors()
	c.collectPlainAliasOrder()
	c.collectSortInterfaceOrder()
	c.collectIndexedSortSlices()
	c.collectFixedRecordTables()
	c.collectLiveRecordTables()
	c.collectClosedRecordFieldReads()
	c.collectProjectedPointerTables()
	c.collectFloatScalarSteps()
	c.collectFixedByteArrayStores()
	c.collectFixedIntArrayOrder()
	c.collectOrderedSliceFieldStores()
	c.collectIndexedRecordSliceFields()
	c.collectIndexedReadonlyPointers()
	c.collectClosedLiteralCallables()
	c.collectFirstOrderFunctionValues()
	c.collectNamedMapOrder()
	c.collectSliceMapValueOrder()
	c.collectTypedNilByteAppendOrder()
	c.collectCallbackLiteralRanges()
	c.recordRangeOnlyFormals()
	var specLedger []*genericSpec
	var recordLedger []*recordInstance
	var commandEntry string
	var top strings.Builder
	if c.closedPackageInit != nil && c.closedPackageInit.stockTestOnly {
		top.WriteString("#![cfg(test)]\n")
	}
	top.WriteString("#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]\npub mod go_string;\n")
	c.files["src/go_string.rs"] = []byte(goStringRuntime + goQuoteRuntime + printTable())
	top.WriteString(c.emitLocalContext())
	top.WriteString(c.nativeCommandContext.emitRuntime(c))
	c.emitStaticEmbed(&top)
	c.emitNativeFlagCommand(&top)
	if c.pushSeqGraph() {
		c.usesSlice = true
		top.WriteString("pub mod go_push_seq;\n")
		runtime := pushSequenceRust
		if c.pushSeqCollects() {
			runtime += pushSequenceCollectRust
		}
		if c.eagerPushGraph() {
			runtime += eagerPushMapRust
		}
		if c.pushSequences.runeFormat {
			runtime += eagerRuneFormatRust
		}
		c.files["src/go_push_seq.rs"] = []byte(runtime)
	}
	if len(c.openScalarAPI) > 0 {
		top.WriteString("pub mod go_public_generic;\n")
		c.files["src/go_public_generic.rs"] = []byte(goOpenScalarGenericRuntime)
	}
	if len(c.recursiveRecords) != 0 || c.recursiveIntExample != nil {
		top.WriteString("pub mod go_recursive_record;\n")
		c.files["src/go_recursive_record.rs"] = recursiveRecordRuntime
		if c.recursiveScalarAny {
			top.WriteString("pub mod go_recursive_any;\n")
			c.files["src/go_recursive_any.rs"] = recursiveScalarAnyRuntime()
		}
	}
	if len(c.ordinaryAnyPackages) > 0 && !c.recursiveScalarAny {
		top.WriteString("pub mod go_closed_any;\n")
		c.files["src/go_closed_any.rs"] = c.ordinaryAnyRuntime()
	}
	c.emitOrdinaryOwnedPull(&top)
	c.emitNativeEpoch(&top)
	c.emitClosedUTCCalendar(&top)
	c.emitWallCalendarFixtures(&top)
	c.emitLocalSwitchClock(&top)
	c.emitNativeLogging(&top)
	c.emitTCPLine(&top)
	c.emitHTTP1Static(&top)
	c.emitNativeSignalContext(&top)
	c.emitNativeRegularRead(&top)
	c.emitNativeTestTemp(&top)
	c.emitNativeRandom(&top)
	if c.usesModernTimerDemo || c.nativeTicker {
		top.WriteString("mod go_modern_timer;\n")
		runtime := modernTimerRuntime
		if c.usesModernTimeoutDemo { runtime += modernTimeoutRuntime }
		c.files["src/go_modern_timer.rs"] = []byte(runtime)
	}
	if c.nativeTicker {
		top.WriteString("mod go_native_ticker;\n")
		c.files["src/go_native_ticker.rs"] = c.tickerRuntimeBytes()
	}
	c.emitNativeStdinLines(&top)
	c.emitNativeTextTemplates(&top)
	c.emitNativeURL(&top)
	c.emitNativeXML(&top)
	c.emitExecReplacement(&top)
	c.emitSpawnProcesses(&top)
	if c.nativeEnv != nil {
		top.WriteString("mod go_env_command;\n")
		c.files["src/go_env_command.rs"] = []byte(nativeEnvRuntime)
	}
	if c.intPipeline != nil {
		top.WriteString("pub mod go_int_pipeline;\n")
		c.files["src/go_int_pipeline.rs"] = []byte(boundedIntPipelineRuntime)
	}
	if len(c.boundedChannelCode) != 0 || c.usesSleepingSelect {
		top.WriteString("pub mod go_channel;\n")
		c.files["src/go_channel.rs"] = []byte(boundedChannelRuntime)
	}

	for _, k := range c.keys() {
		p := c.pkgs[k]
		pn := c.layoutPackage(k)
		if p.Name == "main" && p != c.testOnlyCommand {
			if commandEntry != "" {
				fail("commands", "multiple command packages need multiple Cargo targets")
			}
			entry := p.Type.Scope().Lookup("main")
			if entry == nil {
				fail("commands", "main not found")
			}
			commandEntry = "crate::" + c.layoutPackageMember(k, entry, entry.Name())
		}
		attr := ""
		if c.testOnly[k] {
			attr = "#[cfg(test)] "
		}
		groupPath, leafPrefix := c.layoutModuleFile(pn)
		fmt.Fprintf(&top, "%s#[path=%s] pub mod %s;\n", attr, quote(groupPath), pn)
		var group strings.Builder
		jsonOnlyFloats := c.jsonV2OnlyPackageFloatConstants(p)
		for _, f := range p.Files {
			physical := c.fs.File(f.Pos())
			if physical == nil {
				c.bad(f.Pos(), "path", "missing physical Go source file")
			}
			abs := physical.Name()
			rel, err := filepath.Rel(c.root, abs)
			if err != nil || !in(c.root, abs) {
				c.bad(f.Pos(), "path", "source outside module")
			}
			rel = filepath.ToSlash(rel)
			dst := "src/ported/" + strings.TrimSuffix(rel, ".go") + ".rs"
			test := strings.HasSuffix(rel, "_test.go")
			e := Emitter{c: c, p: p, test: test, rustSource: physical, shortCalls: c.readableCallsFor(p, f), shadowedWordGlobals: c.leafShadowedWordGlobals(p, f)}
			shadowedConstants := leafShadowedConstants(p, f)
			var body strings.Builder
			var names, internalNames, testInternalNames, privateNames []string
			for _, decl := range f.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if q := c.closedSharedValueUnit; q != nil {
						if ready := q.leaves[d]; ready.code != "" {
							if d==q.externalRoot {
								fn,_:=p.Info.Defs[d.Name].(*types.Func)
								ex,ok:=c.testExamples[fn]
								if !ok {c.bad(d.Pos(),closedSharedValueUnitLoadMode,"selected external source lost its ordinary runnable Example expectation")}
								body.WriteString("#[test]\nfn "+name(d.Name.Name)+"() {\n"+wrapGoExampleBody(ready.code,ex)+"}\n")
							} else {
								body.WriteString(ready.code)
							}
							if ready.privateSymbol != "" {
								internalNames = append(internalNames, ready.privateSymbol)
							}
							if ready.extraPrivateSymbol!="" {
								internalNames = append(internalNames,ready.extraPrivateSymbol)
							}
							continue
						}
					}
					if code := e.stockWriterToObserverMethod(d); code != "" {
						body.WriteString(code)
						continue
					}
					if code := e.literalInitBody(d); code != "" {
						body.WriteString(code)
						internalNames = append(internalNames, "__rg_literal_init")
						continue
					}
					if code, symbol := e.explicitScalarInitBody(d); code != "" {
						body.WriteString(code)
						internalNames = append(internalNames, symbol)
						continue
					}
					if plan := c.boundedSignalFieldPlan; plan != nil && d == plan.method {
						body.WriteString(plan.methodRust(e))
						continue
					}
					if fn, ok := p.Info.Defs[d.Name].(*types.Func); ok {
						if plan := c.zeroFieldWordMethods[fn.Origin()]; plan != nil {
							body.WriteString(e.emitZeroFieldWordMethod(d, plan))
							continue
						}
					}
					if c.scopedIntYield != nil && c.scopedIntYield.declarations[d] != nil {
						continue
					}
					if q := c.recursiveIntExample; q != nil && q.p == p && q.outer != nil {
						if code := q.unitFactory(p, f, d); code != "" {
							// These exact checked helpers and their calls belong
							// to this physical test leaf, not the package facade.
							body.WriteString("#[cfg(test)]\n" + code)
							if q.sliceAssert != nil && d == q.sliceAssert.decl {
								specLedger = append(specLedger, &genericSpec{Package: p.ImportPath, Function: d.Name.Name,
									TypeArgs: []string{"int"}, Symbol: name(d.Name.Name) + "_int", TestOnly: true})
							}
							continue
						}
						if doc := q.unitDocs[d]; doc != nil {
							body.WriteString("#[cfg(test)] #[allow(dead_code)]\nfn " +
								name(d.Name.Name) + "() {\n" + doc.render(e) + "}\n")
							continue
						}
						if code := q.outer.producer.bodies[d]; code != "" {
							body.WriteString("#[cfg(test)]\n" + code)
							var args []string
							if d == q.outer.roles.ctor {
								args = []string{"int"}
							} else if d == q.outer.roles.of {
								args = []string{"[]int", "int"}
							}
							if len(args) != 0 {
								symbol := name(d.Name.Name) + "_int"
								testInternalNames = append(testInternalNames, symbol)
								specLedger = append(specLedger, &genericSpec{Package: p.ImportPath, Function: d.Name.Name,
									TypeArgs: args, Symbol: symbol, TestOnly: true})
							}
							continue
						}
					}
					if q := c.recursiveIntExample; q != nil && q.impl == p {
						if code := q.bodies[d]; code != "" {
							body.WriteString("#[cfg(test)]\n" + code)
							if d == q.ctor {
								testInternalNames = append(testInternalNames, q.ctorSymbol)
								specLedger = append(specLedger, &genericSpec{Package: p.ImportPath, Function: d.Name.Name,
									TypeArgs: []string{"int"}, Symbol: q.ctorSymbol, TestOnly: true})
							}
							continue
						}
					}
					if q := c.markerExample; q != nil {
						if q.dep == p && q.depFns[d] {
							if d == q.deleteRange.decl {
								body.WriteString("#[cfg(test)]\n" + q.deleteRange.rust())
								testInternalNames = append(testInternalNames, q.deleteRange.rustName)
								m := q.deleteRange.mapType
								specLedger = append(specLedger, &genericSpec{Package: p.ImportPath, Function: d.Name.Name,
									TypeArgs: []string{types.TypeString(m, nil), m.Key().String(), m.Elem().String()},
									Symbol: q.deleteRange.rustName, TestOnly: true})
							}
							continue // Go-checked generic, not instantiated by the admitted consumer
						}
						if q.owner == p && q.bodies[d] != "" {
							body.WriteString("#[cfg(test)]\n" + q.bodies[d])
							if d == q.ctor || d == q.of {
								symbol := name(d.Name.Name) + "_closed"
								testInternalNames = append(testInternalNames, symbol)
								specLedger = append(specLedger, &genericSpec{Package: p.ImportPath, Function: d.Name.Name,
									TypeArgs: []string{q.layout.key.Name()}, Symbol: symbol, TestOnly: true})
							}
							continue
						}
					}
					if c.linkedIntList != nil && c.linkedIntList.methods[d] {
						continue
					}
					if p.externalInitDecls[d] {
						body.WriteString("// Original Go init lowered as a certified immutable fixture.\n")
						continue
					}
					if m := c.mutableRecordMethods[d]; m != nil {
						for _, kind := range mutableRecordABI {
							source, _ := e.mutableFunctionRust(d, m, types.Typ[kind])
							body.WriteString(source)
						}
						continue
					}
					if gd := c.genericDecls[d]; gd != nil {
						if gd.push != 0 {
							body.WriteString(openPushRust(d, gd.push))
							names = append(names, name(d.Name.Name))
							continue
						}
						if gd.sliceEndpoint != nil {
							c.usesSlice = true
							body.WriteString(sliceEndpointRust(d, gd.sliceEndpoint))
							names = append(names, name(d.Name.Name))
							continue
						}
						if gd.eagerPush != 0 {
							c.usesSlice = true
							body.WriteString(eagerPushRust(d, gd.eagerPush))
							names = append(names, name(d.Name.Name))
							continue
						}
						if gd.mappedCallback || gd.sliceReduction != nil {
							c.usesSlice = true
							symbol := name(d.Name.Name)
							if gd.sliceReduction != nil {
								body.WriteString(typedSliceReductionRust(symbol, gd.sliceReduction))
							} else {
								body.WriteString(mappedCallbackRust(symbol, gd.origin))
							}
							if d.Name.IsExported() {
								names = append(names, symbol)
							} else {
								internalNames = append(internalNames, symbol)
							}
							continue
						}
						if gd.liveSlice != nil {
							c.usesSlice = true
							body.WriteString(openLiveSliceRust(d))
							names = append(names, name(d.Name.Name))
							continue
						}
						if gd.open != nil {
							code, ok := gd.open.render(c.openScalarAPI)
							if !ok { e.reject(d, "open scalar generic body lost validation") }
							body.WriteString(code)
							if d.Name.IsExported() {
								names = append(names, name(d.Name.Name))
							} else {
								internalNames = append(internalNames, name(d.Name.Name))
							}
							continue
						}
						if gd.mutable != nil {
							for _, kind := range mutableRecordABI {
								source, export := e.mutableFunctionRust(d, gd.mutable, types.Typ[kind])
								body.WriteString(source)
								names = append(names, export)
								c.recordLibraryBinding(p, test, d.Name, export)
								specLedger = append(specLedger, &genericSpec{Package: p.ImportPath, Function: d.Name.Name, TypeArgs: []string{types.Typ[kind].Name()}, Symbol: export})
							}
							continue
						}
						if gd.branch != nil {
							body.WriteString(gd.branch.rust(d))
							names = append(names, name(d.Name.Name))
							continue
						}
						if gd.scalarPointer != 0 {
							c.usesPtr = true
							body.WriteString(scalarPointerHelperRust(d, gd.scalarPointer))
							names = append(names, name(d.Name.Name))
							continue
						}
						if gd.scalarAddress {
							c.usesPtr = true
							body.WriteString(scalarAddressRust(d))
							names = append(names, name(d.Name.Name))
							continue
						}
						for _, spec := range sortedSpecs(gd) {
							code, _ := e.loweringGeneric(gd, spec)
							if spec.TestOnly && !test {
								body.WriteString("#[cfg(test)]\n")
								testInternalNames = append(testInternalNames, spec.Symbol)
							} else {
								internalNames = append(internalNames, spec.Symbol)
							}
							body.WriteString(code)
							specLedger = append(specLedger, spec)
						}
						continue
					}
					s, export := e.fun(d)
					body.WriteString(s)
					if export {
						symbol := c.readableName(p.Info.Defs[d.Name],d.Name.Name)
						if recv := e.p.Info.Defs[d.Name].Type().(*types.Signature).Recv(); recv != nil {
							if v := e.flatReceiver(recv.Type()); v != nil {
								symbol = flatMethodName(v, d.Name.Name)
								c.recordLibraryBinding(p, test, d.Name, symbol)
							}
						}
						if c.rustLayout != nil && !d.Name.IsExported() && !(p.Name == "main" && d.Name.Name == "main") {
							privateNames = append(privateNames, symbol)
						} else if c.testHelpers[p.Info.Defs[d.Name].(*types.Func)] != nil || e.c.privateRecordSignature(p.Info.Defs[d.Name].Type().(*types.Signature)) ||
						c.statefulCounterGraph() && c.counterFactories.factories[d] != nil ||
							c.legacyRandSourceFunctions[p.Info.Defs[d.Name].(*types.Func)] != nil ||
							c.legacyRandBorrowFunctions[p.Info.Defs[d.Name].(*types.Func)] != nil ||
							c.fixedFloatRowFuncs[p.Info.Defs[d.Name].(*types.Func)] != nil {
							internalNames = append(internalNames, symbol)
						} else {
							names = append(names, symbol)
						}
					}
				case *ast.GenDecl:
					if p := c.staticEmbed; p != nil && p.decls[d] { continue }
					if d.Tok == token.IMPORT {
						for _, a := range d.Specs {
							im := a.(*ast.ImportSpec)
							if q := c.markerExample; q != nil && q.external == p && q.dormant[im] {
								continue
							}
							if p := c.fixedCPUPool; p != nil && im == p.importSpec { continue }
							if p := c.intPipeline; p != nil && p.imports[im] { continue }
							if p := c.staticEmbed; p != nil && p.imports[im] { continue }
							if p := c.nativeFlag; p != nil && p.imports[im] { continue }
							if p := c.nativeEpoch; p != nil && p.imports[im] { continue }
							if e.wallFixtureImport(im) || c.wallStockFlow != nil && c.wallStockFlow.imports[im] { continue }
							if p := c.closedUTCCalendar; p != nil && p.imports[im] {
								continue
							}
							if p := c.nativeLogging; p != nil && p.imports[im] { continue }
							if p := c.nativeSignalContext; p != nil && p.imports[im] { continue }
							if p := c.localContext; p != nil && p.imports[im] { continue }
							if p := c.nativeRegularRead; p != nil && p.imports[im] { continue }
						if p := c.nativeTestTemp; p != nil && p.imports[im] { continue }
							if p := c.nativeRandom; p != nil && p.imports[im] { continue }
							if p := c.nativeStdinLines; p != nil && p.imports[im] { continue }
							if p := c.nativeTextTemplates; p != nil && p.imports[im] { continue }
							if p := c.nativeURL; p != nil && p.imports[im] { continue }
							if p := c.nativeXML; p != nil && p.imports[im] { continue }
							if p := c.nativeExecReplace; p != nil && p.imports[im] { continue }
							if p := c.nativeSpawn; p != nil && p.imports[im] { continue }
							if p := c.nativeEnv; p != nil && p.imports[im] { continue }
							if p := c.nativeTCPLine; p != nil && p.imports[im] { continue }
							if p := c.http1Static; p != nil && p.imports[im] { continue }
							if p := c.nativeMutex; p != nil && p.imports[im] { continue }
							if p := c.terminalExit; p != nil && p.imports[im] { continue }
							if c.jsonV1StdinImports[im] || c.borrowedProcessImport(im) { continue }
							if !test && (c.nativeCommandContext.ownsImport(c, p, f, im) ||
								c.liveLogicalInput.ownsJSONBinding(p, f, im) || c.liveLogicalInput.ownsRawBufioBinding(p, f, im)) { continue }
							if p := c.stockOSExpand; p != nil && p.imports[im] { continue }
							if p := c.terminalStringPanic; p != nil && p.imports[im] { continue }
							if c.stockDurationImports[im] { continue }
							if p := c.stockBigIntExample; p != nil && p.imports[im] { continue }
							if metadata := e.readOnlyReflectPackage(); metadata != nil && metadata.imports[im] == f {
								continue
							}
							if !test && c.closedPackageInit != nil && c.nativeBigInt.checkedImport(p, f, im) {
								continue
							}
							if p := c.hexDecodeString; p != nil && p.imports[im] { continue }
							if p := c.regexpQuoteMeta; p != nil && p.imports[im] { continue }
							if p := c.jsonV2Buffer; p != nil && p.imports[im] { continue }
							if clock := c.localSwitchClock; clock != nil && clock.imports[im] { continue }
							if p := c.stockTestShuffle; p != nil && p.imports[im] {
								continue
							}
							if c.stockArithmetic.aliasImport(f, im) {
								continue
							}
							v := strings.Trim(im.Path.Value, "\"")
							if c.rustLayout != nil { v = c.readableImportPath(im) } else if c.officialRundir && p.ImportMap[v] != "" { v = p.ImportMap[v] }
							// No Rust import statement is needed, but this
							// exact typed blank-import edge has eager work
							// in the checked command's package order.
							if c.closedPackageInit != nil && im.Name != nil && im.Name.Name == "_" &&
							    c.closedInitLocalImport(p, im) {
							    continue
							}
							if im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
								if init := c.closedPackageInit; init != nil && init.scalarInitTasks != nil && init.scalarInitTasks.dotImports[im] {
									continue
								}
								if test && p.externalSelfDotImport(im) {
									continue
								}
								e.reject(im, "dot and side-effect imports")
							}
							if c.pkgs[v] == nil && !allowedImport(v) && !(c.timedWorker != nil && c.timedWorker.imports[im]) && !c.boundedAtomicImports[im] && !(c.processInputGraph() && c.processInput.imports[im]) && !(v == "regexp" && (c.literalRegexpGraph() || c.regexpASCIIRuns != nil && c.regexpASCIIRuns.imports[im])) && !(v == base64Path && c.base64Graph()) && !c.scopedIterImport(p, im, v) && !c.pushIterImport(p, im, v) && !stringBytealgImport(p, v) && !(test && v == "reflect") && !(c.concreteIntDeepEqual != nil && c.concreteIntDeepEqual.imports[im]) && !(v == "unsafe" && c.allowCertifiedUnsafe(p, f)) && !(v == "os" && c.testFixtureDir != "") && !c.onlyAdvancedStderrImport(p, im) && !e.stdoutExampleImport(f, im, v) && !e.omittedUnitHarnessImport(im, v) && !c.omittedBenchmarkImports[im] && !e.compileOnlyHashImport(f, im, v) && !(c.nativeSHA256 != nil && c.nativeSHA256.imports[im]) && !(v == goPCGPath && c.standardPCG && len(c.pcgLocals) != 0) && !e.importLegacyRand(f, v) {
								e.reject(im, "unsupported import "+v)
							}
						}
						continue
					}
					if d.Tok == token.TYPE {
						if c.isNativeXMLFile(f) || c.isNativeMutexFile(f) { continue }
						for _, raw := range d.Specs {
							a := raw.(*ast.TypeSpec)
							if q := c.closedSharedValueUnit; q != nil {
								if q.decl == a {
									body.WriteString(q.layout.rustDecl(q.symbol))
									internalNames = append(internalNames, q.symbol)
									if q.byteLayout!=nil {
										body.WriteString(q.byteLayout.rustDecl(q.byteSymbol))
										internalNames=append(internalNames,q.byteSymbol)
									}
									continue
								}
								if q.externalRecordSpec==a {
									body.WriteString(q.externalRecordCode)
									continue
								}
							}
							if p := c.fixedCPUPool; p != nil && a == p.recordSpec { continue }
							if code := e.stockWriterToObserverDeclaration(a); code != "" {
								body.WriteString(code)
								continue
							}
							if c.nativeStatefulTypes[a] || c.stockExternalCopyProjection(p, a) { continue }
							if plan := c.boundedSignalFieldPlan; plan != nil && a == plan.record {
								body.WriteString(plan.recordRust())
								continue
							}
							if q := c.recursiveIntExample; q != nil && q.p == p && q.outer != nil && q.outer.producer.decl == a {
								owner := q.outer.producer.layout
								body.WriteString("#[cfg(test)]\n" + q.outer.producer.rustRecord)
								testInternalNames = append(testInternalNames, owner.symbol)
								recordLedger = append(recordLedger, &recordInstance{p.ImportPath, a.Name.Name, []string{"int"},
									owner.symbol, true, owner.named.Underlying().(*types.Struct)})
								continue
							}
							if q := c.recursiveIntExample; q != nil && q.impl == p {
								if node, owned := q.records[a]; owned {
									family := q.family
									symbol, record := family.ownerSymbol, family.owner.named
									var code string
									if node {
										symbol, record = family.nodeSymbol, family.node.runtime.named
										code = e.recursiveRecordRustSymbol(a, family.node.runtime, symbol)
									} else {
										code = e.recursiveScalarOwnerDecl(a, family.owner, symbol, family.nodeSymbol)
									}
									body.WriteString("#[cfg(test)]\n" + code)
									testInternalNames = append(testInternalNames, symbol)
									recordLedger = append(recordLedger, &recordInstance{p.ImportPath, a.Name.Name, []string{"int"}, symbol, true, record.Underlying().(*types.Struct)})
									continue
								}
							}
							if q := c.markerExample; q != nil && q.owner == p && q.record == a {
								r := q.layout
								body.WriteString("#[cfg(test)]\n" + r.rustDecl())
								testInternalNames = append(testInternalNames, r.symbol)
								recordLedger = append(recordLedger, &recordInstance{p.ImportPath, a.Name.Name, []string{r.key.Name()},
									r.symbol, true, r.record.Underlying().(*types.Struct)})
								continue
							}
							if c.linkedIntList != nil && c.linkedIntList.decls[a] {
								continue
							}
							if a.Name.Name == "_" {
								continue
							}
							if m := c.mutableRecordNodes[a]; m != nil {
								for _, kind := range mutableRecordABI {
									decl, spec := e.mutableRecordRust(m, types.Typ[kind])
									body.WriteString(decl)
									names = append(names, spec.Symbol)
									c.recordLibraryBinding(p, test, a.Name, spec.Symbol)
									recordLedger = append(recordLedger, spec)
								}
								continue
							}
							if template := c.recordByNode[a]; template != nil {
								for _, spec := range sortedRecordSpecs(template) {
									if spec.TestOnly && !test {
										body.WriteString("#[cfg(test)]\n")
										testInternalNames = append(testInternalNames, spec.Symbol)
									} else {
										internalNames = append(internalNames, spec.Symbol)
									}
									body.WriteString(e.genericRecordDecl(spec, a))
									recordLedger = append(recordLedger, spec)
								}
								continue
							}

							if c.officialScalarConstraintDecl(p.Info.Defs[a.Name]) || c.zeroFieldWordConstraint(p.Info.Defs[a.Name]) ||
								c.closedEntryAddConstraintDecl(p.Info.Defs[a.Name]) {
								// The original typing checked every constraint; there is no runtime value.
								continue
							}
							if c.openOrderedDeclaration(p.Info.Defs[a.Name]) {
								if a.Name.IsExported() {
									body.WriteString("pub use crate::go_public_generic::Ordered as "+name(a.Name.Name)+";\n")
									names = append(names, name(a.Name.Name))
								} else {
									body.WriteString("pub(crate) use crate::go_public_generic::Ordered as "+name(a.Name.Name)+";\n")
									internalNames = append(internalNames, name(a.Name.Name))
								}
								continue
							}
							if e.hasClosedEncoderPreviewType(p.Info.Defs[a.Name].Type()) {
								body.WriteString("// Closed original Preview writer is represented by the checked native adapter.\n")
								continue
							}
							body.WriteString(e.structDecl(a))
							t := p.Info.Defs[a.Name].Type()
							switch {
							case !a.Name.IsExported() && e.stringBuilderAlias(t):
								privateNames = append(privateNames, name(a.Name.Name))
							case c.privateRecordType(t) || !a.Name.IsExported() && c.eagerStartupRecordDecl(p.Info.Defs[a.Name]) != nil:
								internalNames = append(internalNames, name(a.Name.Name))
							default:
								names = append(names, name(a.Name.Name))
							}
						}
						continue
					}
					if d.Tok == token.VAR {
						for _, raw := range d.Specs {
							vs := raw.(*ast.ValueSpec)
							if decl := e.dormantExampleNilIntChannel(vs); decl != "" {
								body.WriteString(decl)
								continue
							}
							if c.regexpASCIIRuns != nil && c.regexpASCIIRuns.decls[vs] {
								body.WriteString("// Private Go regexp consumed by its checked FindAllString uses.\n")
								continue
							}
							if c.closedPrintlnDecls[vs] {
								body.WriteString("// Closed standard Println alias lowered at every checked direct use.\n")
								continue
							}
							if c.stockArithmetic != nil && c.stockArithmetic.declarations[vs] {
								body.WriteString("// Original pinned Go runtime error alias lowered at its typed panic use.\n")
								continue
							}
							if e.blankHashInterfaceWitness(vs) != nil {
								body.WriteString("// Go type checker verified a compile-only hash interface witness.\n")
								continue
							}
							if e.flagValueWitness(vs) {
								body.WriteString("// Go type checker verified a compile-only flag.Value witness.\n")
								continue
							}
							if p := c.closedLiteralCallables; p != nil {
								if q := p.decls[vs]; q != nil {
									decl, symbol := e.closedLiteralCallableDecl(q)
									body.WriteString(decl)
									internalNames = append(internalNames, symbol)
									continue
								}
							}
							items := e.globalVarSpecs(vs)
							for _, item := range items {
								decl, symbol, private := e.globalDecl(item, len(items) > 1)
								body.WriteString(decl)
								if private {
									internalNames = append(internalNames, symbol)
								} else {
									names = append(names, symbol)
								}
							}
						}
						continue
					}
					if d.Tok != token.CONST {
						e.reject(d, "package variables and type declarations not lowered")
					}
					for _, a := range d.Specs {
						consts := a.(*ast.ValueSpec)
						for _, id := range consts.Names {
							if id.Name == "_" {
								e.reject(id, "blank constant")
							}
							o := p.Info.Defs[id].(*types.Const)
							if jsonOnlyFloats[o] {
								continue
							}
							if untypedIntegerOutsideDefault(o.Type(), o.Val()) {
								if o.Exported() {
									e.reject(id, "exported untyped integer constant exceeds its Go default width; no Rust scalar export")
								}
								// Checked uses already carry the exact Go constant
								// with the type required by that expression. A
								// private declaration needs no runtime Rust object.
								continue
							}
							if b, ok := types.Unalias(o.Type()).(*types.Basic); ok && goStr(b) {
								// Go references use the type checker's exact constant bytes.
								if o.Exported() {
									// Rust cannot shadow a constant in a parameter or pattern.
									// Reserve its leaf name and expose the normal Go name only
									// at the package re-export, which has no local bindings.
									public := c.readableName(o,id.Name)
									symbol := "_g_exported_string_" + public
									fmt.Fprintf(&body, "pub const %s: &'static [u8] = %s;\n", symbol, c.sourceByteLiteral(constant.StringVal(o.Val())))
									names = append(names, symbol+" as "+public)
								}
								continue
							}
							t := e.basic(o.Type(), id)
							if goStr(o.Type()) {
								e.reject(id, "named package string constant has no Rust ABI")
							}
							public := c.readableName(o,id.Name)
							symbol, reexport := public, public
							if shadowedConstants[o] {
								symbol = "_g_shadowed_const_" + public
								reexport = symbol + " as " + public
							}
							vis := "pub"
							if c.rustLayout != nil && !o.Exported() {
								vis = "pub(super)"
								privateNames = append(privateNames, reexport)
							} else {
								names = append(names, reexport)
							}
							fmt.Fprintf(&body, "%s const %s: %s = %s;\n", vis, symbol, t, e.constant(types.TypeAndValue{Type: o.Type(), Value: o.Val()}, id, nil))
						}
					}
				default:
					e.reject(d, "unsupported declaration")
				}
			}
			leaf := c.layoutLeaf(physical, rel)
			attr := ""
			role := "production"
			if test {
				attr = "#[cfg(test)] "
				role = "test"
			}
			fmt.Fprintf(&group, "%s#[path=%s] mod %s;\n", attr, quote(leafPrefix+strings.TrimPrefix(dst, "src/")), leaf)
			if len(names) > 0 {
				if c.libraryExports != nil && p == c.selectedLibrary && !test {
					c.recordLibraryExports(physical, names)
				}
				fmt.Fprintf(&group, "%spub use %s::{%s};\n", attr, leaf, strings.Join(names, ","))
			}
			if len(internalNames) > 0 {
				fmt.Fprintf(&group, "%spub(crate) use %s::{%s};\n", attr, leaf, strings.Join(internalNames, ","))
			}
			if len(privateNames) > 0 {
				// A Go package-private name may be used only by a sibling test file.
				// Keep cargo fix on the non-test target from deleting the shared import.
				fmt.Fprintf(&group, "%s#[allow(unused_imports)] use %s::{%s};\n", attr, leaf, strings.Join(privateNames, ","))
			}
			if len(testInternalNames) > 0 {
				fmt.Fprintf(&group, "#[cfg(test)] pub(crate) use %s::{%s};\n", leaf, strings.Join(testInternalNames, ","))
			}
			if _, exists := c.files[dst]; exists {
				c.bad(f.Pos(), "output-collision", "multiple Go files map to "+dst)
			}
			c.files[dst] = []byte("// Generated by go2rust. Do not edit.\n" + e.shortCalls.rust() + body.String())
			raw, captured := c.parsedByteCapInputs[abs]
			if !captured {
				raw, captured = c.capturedOriginalSource(abs)
			}
			if c.officialRundir {
				raw, captured = c.officialRundirInputs[abs]
			}
			if e := c.entryFile; e != nil && abs == e.path {
				raw, captured = e.raw, true
			}
			if st := c.stockStringliteSource(abs); st != nil {
				raw, captured = st, true
			}
			if plan := c.stockExternalUnit; plan != nil && plan.pkg == p {
				raw, captured = plan.inputs[abs]
				if !captured {
					c.bad(f.Pos(), stockExternalUnitMode, "selected output lacks its original frozen source")
				}
			}
			if plan := c.stockExternalMath; plan != nil && plan.pkg == p {
				raw, captured = plan.inputs[abs]
				if !captured {
					c.bad(f.Pos(), stockExternalUnitMode, "selected math output lacks its original frozen source")
				}
			}
			if original := c.stockExternalStrings.stockOriginal(); original != nil && original.pkg == p {
				raw, captured = original.frozen[abs]
				if !captured {
					c.bad(f.Pos(), stockExternalUnitMode, "selected strings output lacks its original frozen source")
				}
			}
			if !captured && c.stockArithmetic != nil {
				raw, captured = c.stockArithmetic.packageSource[abs]
			}
			if !captured && c.markerSource != nil {
				raw, captured = c.markerSource.logical[abs]
			}
			if s := c.externalSource; s != nil {
				if bytes, present := s.raw[abs]; present {
					raw, captured = bytes, true
				}
			}
			if !captured && c.requiresStrictOriginalInput(abs) {
				fail("original-source", "missing captured Go input: "+abs)
			}
			if !captured {
				var err error
				raw, err = os.ReadFile(abs)
				if err != nil {
					fail("source", err.Error())
				}
			}
			sum := sha256.Sum256(raw)
			c.manifest = append(c.manifest, Entry{rel, dst, k, role, hex.EncodeToString(sum[:])})
		}
		c.files["src/"+groupPath] = []byte(group.String())
	}
	c.emitFormatInt10()
	c.emitScalarInterfaces(&top)
	if len(specLedger) > 0 {
		data, err := json.MarshalIndent(specLedger, "", "  ")
		if err != nil {
			fail("generic-manifest", err.Error())
		}
		c.files["go2rust-specializations.json"] = append(data, '\n')
	}
	if len(recordLedger) > 0 {
		data, err := json.MarshalIndent(recordLedger, "", "  ")
		if err != nil {
			fail("generic-record-manifest", err.Error())
		}
		c.files["go2rust-generic-records.json"] = append(data, '\n')
	}
	file := "src/lib.rs"
	if c.usesCheckedDefaultBytePrefix {
		top.WriteString("pub mod go_byte_prefix_bounds;\n")
		runtime := defaultBytePrefixRuntime
		if commandEntry != "" {
			runtime += defaultBytePrefixCommandRuntime
			c.usesTerminalTextPanic = true
		}
		c.files["src/go_byte_prefix_bounds.rs"] = []byte(runtime)
	}
	if c.closedPackageInit != nil && c.closedPackageInit.stockTestOnly {
		c.emitClosedPackageInitialization(&top)
	}
	if commandEntry != "" {
		file = "src/main.rs"
		if c.closedPackageInit != nil {
			c.emitClosedPackageInitialization(&top)
			if c.usesTerminalTextPanic {
				commandEntry = "|| { __rg_init_closed_package(); " + commandEntry + "(); }"
			} else {
				fmt.Fprintf(&top, "fn main() { __rg_init_closed_package(); %s(); }\n", commandEntry)
				commandEntry = ""
			}
		}
		if c.usesCheckedDefaultBytePrefix {
			commandEntry = "|| crate::go_byte_prefix_bounds::run(" + commandEntry + ")"
		}
		if c.usesTerminalTextPanic {
			top.WriteString("mod go_terminal_text_panic;\n")
			fmt.Fprintf(&top, "fn main() { crate::go_terminal_text_panic::run(%s); }\n", commandEntry)
			c.files["src/go_terminal_text_panic.rs"] = c.terminalTextPanicForProgram()
		} else if commandEntry != "" {
			fmt.Fprintf(&top, "fn main() { %s(); }\n", commandEntry)
		}
	}
	if len(c.nativeStatefulTypes) != 0 {
		top.WriteString("mod go_stateful_owner;\n")
		c.files["src/go_stateful_owner.rs"] = nativeStatefulOwnerRuntime
	}
	if c.usesWorkerPoolQueue {
		top.WriteString("mod go_worker_queue;\n")
		c.files["src/go_worker_queue.rs"] = c.selectedWorkerPoolQueueRuntime()
	}
	if c.usesJSON {
		cmd := exec.Command("go", "env", "GOEXPERIMENT")
		cmd.Dir = c.root
		out, err := cmd.Output()
		if err != nil || strings.Contains(strings.TrimSpace(string(out)), "jsonv2") {
			fail("stdlib-profile", "encoding/json.Valid requires stock Go JSON v1")
		}
	}
	if c.usesStd {
		c.files["go2rust-stdlib-adapters.json"] = []byte("{\"provided\":[\"bytes.IndexByte\",\"unicode/utf8.Valid\",\"encoding/json.Valid (JSON v1 syntax)\",\"strconv.ParseUint (base 16, bit size 16)\"]}\n")
		top.WriteString("pub mod go_std;\n")
		coreStd := stdRuntime
		if c.usesByteIndexByte {
			indexRuntime := wordIndexByteRuntime
			if c.usesReceiverIndexByte { indexRuntime = receiverIndexByteRuntime() }
			coreStd = strings.Replace(coreStd, scalarIndexByteRuntime, indexRuntime, 1)
		}
		if c.usesBorrowedParseHex {
			coreStd += parseUintHexBytesRuntime
		}
		if c.usesParseUintDecimal64 {
			coreStd += parseUintDecimal64Runtime
			stamp := c.files["go2rust-stdlib-adapters.json"]
			c.files["go2rust-stdlib-adapters.json"] = append(stamp[:len(stamp)-3], []byte(",\"strconv.ParseUint (base 10, bit size 64)\"]}\n")...)
		}
		if c.usesErrorValues() {
			// Apply the existing text-error ABI to both ParseUint adapters.
			coreStd = strings.ReplaceAll(coreStd, "Option<Rc<Str>>", "crate::go_error::GoError")
			coreStd = strings.ReplaceAll(coreStd, "Some(Rc::new(Str::new(&out)))", "crate::go_error::new_text(Str::new(&out))")
		}
		c.files["src/go_std.rs"] = []byte(coreStd)
		if c.usesEndian {
			c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(endianRuntime)...)
			stamp := c.files["go2rust-stdlib-adapters.json"]
			c.files["go2rust-stdlib-adapters.json"] = append(stamp[:len(stamp)-3], []byte(",\"encoding/binary.BigEndian/LittleEndian Uint and PutUint (16/32/64)\"]}\n")...)
		}
	}
	if c.usesSearch || c.usesStockSearchInts || c.usesJoin || c.usesContains || c.usesBytesCompare || c.usesBytesLexCompare || c.usesBytesRepeat || c.usesStable || c.stringScans != 0 || c.usesBorrowedRuneCount || c.searchPrimitives != 0 || c.usesUnicodeLower || c.usesStringCut || c.usesStringPrefix || c.stringTransforms != 0 {
		var features []string
		if c.usesStable {
			c.sortCallbackProfile("sort.Stable")
			features = append(features, quote("sort.Stable (Go 1.26.3 concrete callbacks)"))
			c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(sortStableRuntime)...)
		}
		if c.usesBytesCompare {
			features = append(features, quote("bytes.HasPrefix"), quote("bytes.Equal"))
			c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(bytesCompareRuntime)...)
		}
		if c.usesBytesLexCompare {
			features = append(features, quote("bytes.Compare (read-only, lexicographic)"))
			c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(bytesLexCompareRuntime)...)
		}
		if c.usesBytesRepeat {
			features = append(features, quote("bytes.Repeat"))
			c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(bytesRepeatRuntime)...)
		}
		if c.usesSearch || c.usesStockSearchInts {
			c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(searchRuntime)...)
		}
		if c.usesSearch {
			features = append(features, quote("sort.Search (inline func(int) bool)"))
		}
		if c.usesStockSearchInts {
			features = append(features, quote(stockSearchIntsAdapter))
		}
		if c.usesContains {
			features = append(features, quote("strings.Contains"))
			c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(containsRuntime)...)
		}
		if c.usesJoin {
			features = append(features, quote("strings.Join"))
			c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(joinRuntime)...)
		}
		features = c.addStringScans(features)
		if c.usesBorrowedRuneCount {
			features = append(features, quote("borrowed byte rune count"))
			c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(borrowedRuneCountRuntime)...)
		}
		if c.searchPrimitives&(byteIndex|stringSplitAfter|stringSplit) != 0 {
			c.appendByteWindowIndex()
		}
		features = c.addSearchPrimitives(features)
		if c.usesUnicodeLower {
			features = append(features, quote("strings.ToLower (Go simple Unicode casing)"))
			c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(stringLowerRuntime)...)
			c.emitUnicodeLower()
		}
		features = c.emitStringTransforms(features)
		if c.usesStringCut {
			features = append(features, quote("strings.Cut"))
			c.appendByteWindowIndex()
			c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(stringCutRuntime)...)
		}
		if c.usesStringPrefix {
			features = append(features, quote("strings.HasPrefix"))
			c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(stringHasPrefixRuntime)...)
		}
		stamp := c.files["go2rust-stdlib-adapters.json"]
		c.files["go2rust-stdlib-adapters.json"] = append(stamp[:len(stamp)-3], []byte(","+strings.Join(features, ",")+"]}\n")...)
	}
	c.appendByteEdits()
	c.emitHexDecodeString(&top)
	c.emitJSONV2Buffer(&top)
	c.emitJSONV1RecordRuntime(&top)
	c.emitStockOSExpand(&top)
	c.emitBorrowedProcessModule(&top)
	c.emitClosedEncoderRuntime(&top)
	c.emitReadOnlyReflectMetadataRuntime(&top)
	c.emitTaggedErrorRuntime(&top)
	c.emitRetainedCallbackModule(&top)
	c.emitBase64Runtime(&top)
	c.nativeStockTrig.emitRuntime(c, &top)
	c.emitStockArithmetic(&top)
	if c.usesTypedPanic || c.typedPanicTests {
		if !c.typedPanicProduction {
			top.WriteString("#[cfg(test)]\n")
		}
		top.WriteString("pub mod go_typed_panic;\n")
		runtime := typedPanicRuntime
		if c.plainStringRecover != nil || c.recursiveIntExample != nil && c.recursiveIntExample.outer != nil || c.closedSharedValueUnit != nil && c.closedSharedValueUnit.panicsText {
			runtime += plainStringRecoverRuntime
		}
		if c.typedPanicTests {
			runtime += typedPanicTestRuntime
		}
		c.files["src/go_typed_panic.rs"] = []byte(runtime)
	}
	if c.usesStaticDefers {
		if !c.staticDeferProduction {
			top.WriteString("#[cfg(test)]\n")
		}
		top.WriteString("mod go_defer;\n")
		c.files["src/go_defer.rs"] = []byte(staticDeferRuntime)
	}
	c.emitVarintAndBits()
	c.emitChecksumIEEE()
	c.emitAdler32Checksum()
	c.emitScopedChecksums()
	c.emitIOAndStringAdapters(&top)
	sharedStringStorage := c.stringScans&(stringFields|stringIndex|stringIndexAny) != 0 || c.usesUnicodeLower || c.usesStringCut || c.searchPrimitives&(stringSplitAfter|stringTrimSpace|stringSplit) != 0 || c.usesRuneSliceText || c.stringCursors&decodeRuneFromString != 0 || c.utf8RuneOps&utf8SuffixDecode != 0 || len(c.localRuneSlices) != 0 || c.stringTransforms != 0
	sharedStringStorage = sharedStringStorage || c.stockExternalStrings != nil && c.stockExternalStrings.trim != nil
	if sharedStringStorage || len(c.closedSuffixScanSlots) != 0 {
		c.useSharedStringStorage()
		if !sharedStringStorage {
			c.preserveLegacyScannerStringDebug()
		}
		sharedStringStorage = true
	} else if c.usesJoin || c.stringCursors&stringToValidUTF8 != 0 || c.usesShortestFixedFloatString ||
		c.usedRegexpQuoteMeta() || c.usedStockASCIIRuneMap() || c.stockExternalStrings != nil {
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], ownedStringBytesRuntime...)
	}
	c.emitRegexpQuoteMeta()
	if c.usesPathDotReturnReuse {
		c.emitPathDotReuseRuntime(sharedStringStorage)
	}
	if c.usesStringIndexRange || c.usesAdvancedWidth {
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], runeOffsetRuntime...)
	}
	c.emitRuneText()
	if c.usesStockDurationText {
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], stockDurationRuntime...)
	}
	if len(c.localRuneSlices) != 0 {
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], localRuneSliceRuntime...)
	}
	if c.usesRuneCtorQuote {
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], runeCtorQuoteRuntime...)
	}
	if c.usesScalarRuneQuote {
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], scalarRuneQuoteRuntime()...)
	}
	if c.usesPlainByteRuneQuote {
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], plainByteRuneQuoteRuntime()...)
	}
	if c.usesOwnedRuneVectors {
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], ownedLocalRuneRuntime()...)
	}
	c.emitExamples(&top)
	c.emitNativeStockRounding(&top)
	c.recordNativeBits()
	c.emitNativeStockModFMA(&top)
	c.emitStockExternalPortableFMA(&top)
	c.emitNativePCG()
	c.emitNativeLegacyRand(&top)
	c.emitStockTestShuffle(&top)
	if c.usedPCG {
		top.WriteString("pub(crate) mod go_pcg;\n")
	}
	c.emitExactSlices(&top)
	c.emitSortInterface(&top)
	c.emitSortFind(&top)
	c.emitDynamicDecimalAtoi(&top)
	c.emitStringCursors(&top)
	c.emitRegexpASCIIRunRuntime(&top)
	c.emitBytealg(&top)
	c.emitUTF8RuneCodecs(&top)
	c.emitRuneUnicode(&top)
	c.emitRegexpRuneDelete(&top)
	if c.usesShortFloatDiag {
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], shortFloatTestRuntime...)
	}
	c.emitGoShortestFloatRuntime()
	c.nativeAppendIntegerExample.emitRuntime(c, &top)
	c.nativeStockIEEE.emitRuntime(c, &top)
	c.emitNativeStockExpRuntime(&top)
	c.emitStockByteReplacerRuntime(&top)
	if plan := c.stockExternalStrings; plan != nil {
		if trim := plan.trim; trim != nil {
			trim.provider.emitRuntime(c, &top, true, sharedStringStorage)
		} else {
			plan.effects.init.values.emitRuntime(c, &top)
		}
	}
	c.emitExternalMathGammaRuntime(&top)
	c.emitExternalMathBesselRuntime(&top)
	c.emitExternalMathLgammaRuntime(&top)
	if c.usesDefaultFloatPrint32 || c.usesDefaultFloatPrint64 {
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], defaultFloatPrintRuntime...)
	}
	if c.usesSharpUnicode {
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], sharpUnicodeRuntime...)
	}
	if c.usesFixedIntArrayPrint {
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], fixedIntArrayPrintRuntime...)
	}
	c.emitTestFixtures(&top)
	c.emitLinkedIntList(&top)
	c.emitLexicalPaths(&top)
	if c.usesTestPackets {
		top.WriteString("#[cfg(test)] mod go_test_packet;\n")
		c.files["src/go_test_packet.rs"] = []byte(testPacketRuntimeFor(c.usesErrorValues()))
	}
	if c.usesSubtests {
		top.WriteString("#[cfg(test)] mod go_subtest;\n")
		runtime := subtestRuntime
		if c.traceSubtestCompletions {
			runtime = subtestCompletionTraceRuntime
		}
		c.files["src/go_subtest.rs"] = []byte(runtime)
	}
	if c.usesStringSplitSeq {
		top.WriteString("mod go_split_seq;\n")
		c.files["src/go_split_seq.rs"] = []byte(stringSplitSeqRuntime)
	}
	c.emitNativeSHA256(&top)
	if c.usesAdvancedStdout {
		top.WriteString("mod go_fixed_output;\n")
		c.files["src/go_fixed_output.rs"] = []byte(advancedNativeFormatRuntime)
	}
	if c.usesNativeBigInt {
		if c.nativeBigIntGoRoot == "" {
			fail("native-big-int", "production Int provider has no authenticated Go source root")
		}
		c.sealWriterSpareProfile("native ordinary math/big.Int", c.nativeBigIntGoRoot,
			"go2rust-native-big-int.json", nativeBigIntGoSources)
		top.WriteString("mod go_big_int;\n")
		c.files["src/go_big_int.rs"] = []byte(nativeBigIntProductionRuntime(c.usesNativeBigIntScratch))
	} else if c.usesStockBigInt {
		top.WriteString("#[cfg(test)] mod go_big_int;\n")
		c.files["src/go_big_int.rs"] = []byte(stockBigIntRuntime)
	}
	if c.usesPtr {
		top.WriteString("pub mod go_ptr;\n")
		rt := goPtrRuntime
		if c.usesRecordTableAddress {
			rt = liveRecordTablePtrRuntime
		}
		if c.usesGenericScalarAddress {
			rt += genericScalarAddressRuntime
		}
		if c.usesScalarPointerDiagnostic {
			rt += scalarPointerDiagnosticRuntime
		}
		if c.usesAdvancedAddress {
			rt += advancedAddressFormatRuntime
		}
		if c.usesScalarPointerStdout {
			rt += scalarPointerStdoutRuntime
		}
		if c.usesScalarPointerIdentity {
			if c.usesRecordTableAddress {
				rt += liveRecordTablePointerIdentity
			} else {
				rt += scalarPointerIdentity
			}
		}
		if c.bufferMutation&bufferTransfer != 0 && !c.usesByteBufferViews {
			rt += goPtrBufferIdentity
		}
		if c.scopedRecordSlots != nil && len(c.scopedRecordSlots.methods) != 0 {
			rt += scopedRecordSlotRuntime
		}
		c.files["src/go_ptr.rs"] = []byte(rt)
	}
	if c.usesMap {
		top.WriteString("pub mod go_map;\n")
		rt := goMapRuntime
		if c.usesSliceLenMapHint {
			if !c.otherReservedMapKey && !c.usesMapRange && !c.usesSortedMapKeys && !c.usesMapClone && !c.usesMapEqual && !c.usesMapDisplay && !c.usesMapsDeleteFunc && !c.usesMapsInsertAll {
				rt = goHintedStringMapRuntime
				c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], goVisibleBytesHash...)
			} else {
				rt += goMapIgnoredHint
			}
		}
		if c.usesBinary64Map {
			rt += goBinary64MapRuntime
		}
		if c.usesMapClone {
			rt += goMapCloneRuntime
		}
		if c.usesMapsDeleteFunc {
			rt += mapsDeleteFuncRuntime
		}
		if c.usesMapsInsertAll {
			c.recordMapsInsertAllProfile()
			rt += mapsInsertAllRuntime
		}
		if c.usesMapEqual {
			rt += mapEqualRuntime
		}
		if c.usesMapDisplay {
			rt += mapPrintRuntime
		}
		if c.usesMapRange || c.usesSortedMapKeys {
			rt += goMapRangeRuntime
		}
		if c.usesMapRange {
			c.files["go2rust-map-range.json"] = []byte(goMapRangeProfile)
		}
		c.files["src/go_map.rs"] = []byte(rt)
	}
	if c.processInputGraph() {
		c.usesSlice = true
		top.WriteString("mod go_process_input;\n")
		c.files["src/go_process_input.rs"] = []byte(c.processInput.runtime())
	}
	if c.usesSlice {
		top.WriteString("pub mod go_slice;\n")
		ts := sliceRuntime
		if c.usesLocalIntMatrixTestEqual {
			ts += localIntMatrixTestEqualRuntime
		}
		if len(c.indexedRecordSliceFields) != 0 {
			ts += indexedRecordSliceFieldRust
		}
		if len(c.privateIntSnapshotCalls) != 0 {
			ts += privateIntSnapshotRust
		}
		if c.usesByteFill {
			ts += byteFillRuntime
		}
		if c.usesOverlapByteCopy {
			ts += overlapByteCopyRuntime
		}
		if c.usesRecordTableAddress {
			ts += liveRecordTableSliceRuntime
		}
		if c.usesIntSliceTestDisplay {
			ts += intSliceTestDisplayRuntime
		}
		if c.usesPlainSlicePrint {
			ts += plainSlicePrintRuntime
		}
		if c.usesPlainRaggedIntPrint {
			ts += plainRaggedIntPrintRuntime
		}
		if c.usesVariadicIntStdout {
			ts += variadicIntStdoutRuntime
		}
		if c.usesFixedByteArrayStore {
			ts += fixedByteArrayStoreRuntime
		}
		if c.usesFlatRecordSliceDeepEqual {
			ts += flatRecordTestSliceRuntime
		}
		if c.usesSliceClear {
			ts += sliceClearRuntime
		}
		if c.usesSliceCompound {
			ts += sliceCompoundRuntime
		}
		if c.usesSlicesSort || c.usesIndexedSortSlices || c.openLiveSliceOrder {
			ts += sortSwapRuntime
		}
		if c.usesSliceReverse {
			ts += sliceReverseRuntime
		}
		if c.usesOrderedSort {
			ts += orderedSliceSortRuntime
		}
		if c.usesByteBuffer || c.usesStringBuilder || c.usesStringReader || c.usesReadAll || c.utf8RuneOps&utf8EncodeRune != 0 {
			ts += sliceByteWindowRuntime
		}
		if c.heapClasses != "" {
			legacyBorrowed := c.usesLegacyStackAppend || c.usesBoundedByteArrayAppend || c.usesStringAppend
			borrowed := len(c.stackAppendSites) != 0 || legacyBorrowed || c.usesTerminalWordAppend || c.pushSeqCollects() || c.usesExampleIntAppendSeq
			ts += "\nconst GO_CLASSES: &[usize] = &[" + c.heapClasses + "];\n" + appendRuntimeFor(borrowed, !legacyBorrowed)
		} else if c.defaultByteSpreadClasses != "" {
			ts += "\nconst GO_CLASSES: &[usize] = &[" + c.defaultByteSpreadClasses + "];\n" + appendRuntimePrefix + appendRuntimeHeapCap
		}
		if c.usesTerminalByteAppend {
			ts += terminalByteAppendRuntime
		}
		if c.usesTerminalWordAppend {
			ts += terminalWordAppendRuntime
		}
		if c.usesPointerZeroTail {
			ts += pointerZeroTailRuntime
		}
		if len(c.privateByteAppends) != 0 {
			ts += privateByteAppendRuntime
		}
		if len(c.privateStringAppends) != 0 {
			ts += privateStringAppendRuntime
		}
		if c.usesSlicesGrow {
			ts += slicesGrowRuntime
		}
		if c.usesStringCopy {
			ts += stringCopyRuntime
		}
		if c.usesReturnedRuneBytes {
			ts += returnedRuneBytesRuntime
			c.files["go2rust-returned-rune-byte-profile.json"] = []byte("{\"scope\":\"direct returned []byte(string([]rune))\",\"profile\":\"" + heapNoInlineMode + "\"}\n")
		}
		if len(c.storedStringBytes) > 0 {
			c.emitStoredStringByteProof()
		}
		if len(c.byteWindowFieldHeapArgs) > 0 {
			c.emitByteWindowFieldHeapProof()
		}
		if len(c.storedStringBytes) > 0 || c.usesTestByteCapHeap || len(c.byteWindowFieldHeapArgs) > 0 {
			ts += storedStringByteRuntime
		}
		if c.usesOwnedBuffers {
			c.stampOwnedBuffers()
			ts += ownedBufferRuntime
		}
		if c.usesFixtureRead {
			c.stampFixtureRead()
			ts += fixtureReadRuntime
		}
		if c.usesArrayFields {
			ts += arrayFieldRuntime
		}
		if c.usesFixedFloatRows {
			ts += fixedFloatRowRustRuntime
		}
		if c.usesArrayPtr {
			ts += arrayPointerRuntime
		}
		if c.usesTestByteCapTmp {
			ts += testByteCapacityRuntime
		}
		if c.usesReadAll {
			ts += readAllSliceRuntime
		}
		if c.usesByteBufferViews && c.usesByteBuffer {
			ts += bufferViewSliceRuntime
		}
		for _, fixture := range c.projectedTestBytes {
			if !fixture.literal {
				ts += projectedTestBytesRuntime
				break
			}
		}
		if c.usesDecimalAppendInt {
			c.checkDecimalAppendIntSource()
			ts += decimalAppendIntRuntime
		}
		c.files["src/go_slice.rs"] = []byte(ts)
	}
	if c.usesFloat {
		c.recordFloatProfile()
		if !c.floatProduction {
			top.WriteString("#[cfg(test)]\n")
		}
		diagnostic := "Go binary64 profile requires x86_64 Linux"
		if c.usesFloat32 {
			diagnostic = "Go floating-point profile requires x86_64 Linux"
		}
		top.WriteString("#[cfg(not(all(target_arch=\"x86_64\",target_os=\"linux\")))] compile_error!(" + quote(diagnostic) + ");\n")
	}
	if len(c.anonRecords) > 0 {
		top.WriteString("pub mod go_records;\n")
		c.files["src/go_records.rs"] = []byte(c.emitAnonRecords())
	}
	c.files[file] = []byte(top.String())
	c.files["Cargo.toml"], c.files["Cargo.lock"] = ordinaryCargoPair("go2rust-output")
	if c.http1Static != nil {
		c.files["Cargo.toml"],c.files["Cargo.lock"]=http1StaticCargo,http1StaticLock
	}
	if c.usesNativeBigInt {
		manifest, lock, ok := nativeBigIntProductionCargo(c.files["Cargo.toml"])
		if !ok {
			fail("native-big-int", "production Int dependencies require the ordinary locked package manifest")
		}
		c.files["Cargo.toml"], c.files["Cargo.lock"] = manifest, lock
	} else if c.usesStockBigInt {
		c.files["Cargo.toml"], c.files["Cargo.lock"] = []byte(stockBigIntCargo), []byte(stockBigIntLock)
	}
	if c.usesNativeSHA256 && c.usesNativeBigInt {
		fail("unsupported", "the selected SHA-256 provider cannot replace the pinned native Int Cargo provider")
	}
	c.emitNativeSHA256Cargo()
	c.emitStockCopyFastPathWitnessCargo()
	sort.Slice(c.manifest, func(i, j int) bool { return c.manifest[i].Go < c.manifest[j].Go })
	var ignored, testOnly []string
	for _, k := range c.keys() {
		if c.testOnly[k] {
			testOnly = append(testOnly, k)
		}
		p := c.pkgs[k]
		for _, x := range p.IgnoredGoFiles {
			r, _ := filepath.Rel(c.root, filepath.Join(p.Dir, x))
			ignored = append(ignored, filepath.ToSlash(r))
		}
	}
	sort.Strings(ignored)
	data, err := json.MarshalIndent(struct {
		Schema      string   `json:"schema"`
		Files       []Entry  `json:"files"`
		NotSelected []string `json:"not_selected"`
		TestOnly    []string `json:"test_only_packages,omitempty"`
	}{"go2rust-manifest/v1", c.manifest, ignored, testOnly}, "", "  ")
	if err != nil {
		fail("manifest", err.Error())
	}
	c.files["go2rust-manifest.json"] = append(data, '\n')
	if s := c.externalSource; s != nil {
		s.checkExtracted()
		externalCheckApp(c.root, s.pin)
		c.files["go2rust-external-source.json"] = s.receipt
	}
	c.writeReadableLayout()
}
func (c *Compiler) publish(out, mode string) error {
	if err := c.checkParsedOriginalSources(); err != nil {
		return err
	}
	if q := c.recursiveIntExample; q != nil {
		owner := q.impl
		if q.outer != nil {
			owner = q.p
		}
		if err := c.carryPinnedZyedidiaNotice(owner); err != nil {
			return err
		}
	}
	if q := c.closedSharedValueUnit; q != nil {
		if err := c.carryPinnedZyedidiaNotice(q.owner); err != nil {
			return err
		}
	}
	if m := c.markerSource; m != nil {
		if err := m.recheck(); err != nil {
			return err
		}
		for name, raw := range m.notices {
			prefix := "licenses/external/" + m.pin.Module + "@" + m.pin.Version + "/"
			c.files[prefix+name] = raw
		}
		if c.markerExample != nil {
			if err := c.carryPinnedZyedidiaNotice(c.markerExample.owner); err != nil {
				return err
			}
		}
	}
	if err := c.carryPinnedOrdinaryZyedidiaNotice(); err != nil {
		return err
	}
	return c.publishFiles(out,mode)
}

// A shared output transaction; each compiler backend verifies its own
// source snapshot before entering this publication step.
func (c *Compiler) publishFiles(out, mode string) error {
	return c.publishFilesChecked(out,mode,nil)
}

// publishFilesChecked stages complete output before the optional
// transaction-owned validation callback and before the final rename.
// A failed validation returns with the destination still absent and the
// deferred staging cleanup intact. Ordinary publishers use the same
// path with no callback; this is not atomic protection against an
// unrelated external mutation after validation.
func (c *Compiler) publishFilesChecked(out, mode string, beforeRename func() error) error {
	dst, e := filepath.Abs(out)
	if e != nil {
		return e
	}
	if _, e = os.Lstat(dst); !os.IsNotExist(e) {
		return fmt.Errorf("output must not already exist")
	}
	tmp, e := os.MkdirTemp(filepath.Dir(dst), ".go2rust-stage-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	for path, b := range c.files {
		f := filepath.Join(tmp, path)
		if e = os.MkdirAll(filepath.Dir(f), 0755); e != nil {
			return e
		}
		if e = os.WriteFile(f, b, 0644); e != nil {
			return e
		}
	}
	if mode != "none" {
		if e = c.postprocess(tmp, mode); e != nil {
			return e
		}
	}
	if beforeRename != nil {
		if e = beforeRename(); e != nil {
			return e
		}
	}
	if _, e = os.Lstat(dst); !os.IsNotExist(e) {
		return fmt.Errorf("output must not already exist")
	}
	return os.Rename(tmp, dst)
}

func printTable() string {
	var b strings.Builder
	b.WriteString("fn is_go_print(r: u32) -> bool { matches!(r, ")
	sep := ""
	for low := rune(0); low <= 0x10ffff; low++ {
		if !strconv.IsPrint(low) {
			continue
		}
		hi := low
		for hi < 0x10ffff && strconv.IsPrint(hi+1) {
			hi++
		}
		if hi == low {
			fmt.Fprintf(&b, "%s%d", sep, low)
		} else {
			fmt.Fprintf(&b, "%s%d..=%d", sep, low, hi)
		}
		low = hi
		sep = "|"
	}
	b.WriteString(") }\n")
	return b.String()
}
