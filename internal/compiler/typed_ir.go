package compiler

// Issue #802: one semantic, typed representation shared by the generic
// Go front end and the Rust back end. Source identity is retained for
// diagnostics and deterministic symbol names, never for admission.

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
	"sort"
)

// Zero is invalid for every ID. IDs index an owning table.
type IRPackageID uint32
type IRFileID uint32
type IRTypeID uint32
type IRSymbolID uint32
type IRValueID uint32
type IRPlaceID uint32
type IRBlockID uint32
type IRInstanceID uint32
type IRClosureID uint32

type IRSpan struct {
	File IRFileID
	Start, End int // zero-based byte offsets in the original source
}

type IRTypeKind uint8
const (
	IRTypeInvalid IRTypeKind = iota
	IRTypeBasic
	IRTypeNamed
	IRTypePointer
	IRTypeSlice
	IRTypeArray
	IRTypeMap
	IRTypeStruct
	IRTypeTuple
	IRTypeSignature
	IRTypeInterface
	IRTypeChan
	IRTypeParam
	IRTypeUnion
	IRTypeRangeState // synthetic language iterator state; no Go type alias
)
type IRField struct {
	Name string
	Go *types.Var
	Type IRTypeID
	Embedded bool
	Tag string
}
type IRType struct {
	ID IRTypeID
	Go types.Type
	Kind IRTypeKind
	Basic types.BasicKind
	Underlying, Elem, Key IRTypeID
	Len int64
	Fields []IRField
	Params, Results []IRTypeID
	Receiver IRTypeID // always zero for canonical signatures; receiver lives in function/method binding
	RangeSource, RangeKey, RangeValue IRTypeID
	Variadic bool
}

type IRSymbolKind uint8
const (
	IRSymbolInvalid IRSymbolKind = iota
	IRSymbolVar
	IRSymbolFunc
	IRSymbolConst
	IRSymbolType
	IRSymbolBuiltin
	IRSymbolLabel
	IRSymbolPackage
	IRSymbolNil
	IRSymbolOther
)
type IRSymbol struct {
	ID IRSymbolID
	Name string
	Object types.Object // nil for compiler temporaries
	Type IRTypeID
	Package IRPackageID
	Kind IRSymbolKind
	Span IRSpan
	Global bool
	External bool
}

type IRPlaceKind uint8
const (
	IRPlaceInvalid IRPlaceKind = iota
	IRPlaceSymbol
	IRPlaceBlank
	IRPlaceIndex
	IRPlaceField
	IRPlaceDeref
)
// A Place denotes storage, not the current value stored there. Base and
// Index are already evaluated SSA-like temporary values. A backend must
// not evaluate the Go operand again when a Load, Store or Address uses it.
type IRPlace struct {
	ID IRPlaceID
	Kind IRPlaceKind
	Type IRTypeID
	Symbol IRSymbolID
	Parent IRPlaceID // addressable aggregate slot; distinct from a loaded value
	Base, Index IRValueID
	Field []int
	Span IRSpan
}

type IRValue struct {
	ID IRValueID
	Type IRTypeID
	Span IRSpan
}

type IROp uint8
const (
	IRInvalid IROp = iota
	IRConst
	IRDeclare
	IRZero
	IRLoad
	IRStore
	IRFuncRef
	IRUnary
	IRBinary
	IRConvert
	IRCall
	IRTuple
	IRExtract
	IRAddress
	IRDefer
	IRSliceView
	IRAppend
	IRCopy
	IRLen
	IRCap
	IRMake
	IRNew
	IRBox
	IRTypeAssert
	IRMethodRef
	IRCallInterface
	IRRangeInit
	IRRangeNext
	IRComposite
	IRMakeClosure
	IRMapLookup
	IRDelete
	IRClear
	IRIsNil // typed nil test; Token is EQL or NEQ
	IRRangeFuncCall // sampled synchronous iterator plus actual synthetic yield body
	IRManualInvoke // explicit verified local manually owned body; typed sampled inputs/results
	IRManualInit // explicit verified local value initializer; Index is its manual initializer ID
	IRNativeReceiverGuard // effect-only checked opaque receiver formation before deferred operands
	IRManualLocalResourceInvoke // explicit ordinary checked local resource sole wrapper call
	IRChanSend // sampled actual checked channel and Go element
	IRChanRecv // sampled channel, zero/one/two results with optional status
	IRSelectReady // sole-source-thread readiness of already sampled channel; Index send=1/recv=0
	IRSelectChoose // choose uniformly among ready checked communication cases
	IRSelectDeadlock // no ready operation and no default in sole-source-thread select
	IRGo // actual direct checked generated function with sampled thread-safe arguments
	IRGoMethod // actual direct checked value receiver sampled before thread invocation
	IRGoClosure // actual literal with proved immutable sampled Send captures and actual args
	IRSelectCommit // one broker-owned sampled choice and atomic communication
	IRGoIndirect // sampled callable from a certified finite direct function parameter family
)
type IRReceiverMode uint8
const (
	IRReceiverNone IRReceiverMode = iota
	IRReceiverCopy
	IRReceiverPointer
	IRReceiverInterface
	IRReceiverExplicit
	IRReceiverConstraint // bound actual T value; checked declaring projection runs at invocation
	IRReceiverConstraintInterface // bound actual T value; checked embedded interface dispatch at invocation
)

type IRSelectionCase struct {
	Channel IRValueID
	ChannelType IRTypeID
	Send IRValueID // zero for a receive case
}

type IRInstr struct {
	SelectCases []IRSelectionCase // source-order actual communication operands
	SelectDefault bool // only IRSelectCommit

	Op IROp
	Results []IRValueID
	Inputs []IRValueID
	Places []IRPlaceID
	Type IRTypeID
	Symbol IRSymbolID  // direct function, builtin, or named operation
	Callee IRValueID   // evaluated callable for an indirect call
	Instance IRInstanceID
	Closure IRClosureID
	Receiver IRReceiverMode
	DeclaringReceiver IRTypeID // only constraint modes: actual checked declaring receiver type
	FieldPath []int // typed selection, promoted embedding path
	Spread, Ellipsis bool
	BoundMask uint8 // bit 0 low, bit 1 high, bit 2 max supplied
	CompositeKeys [][]int // typed field/index positions in input evaluation order
	Token token.Token  // language operator, never source spelling dispatch
	Constant constant.Value
	Index int         // tuple extraction or fixed field index
	Span IRSpan
}

type IRTermKind uint8
const (
	IRTermInvalid IRTermKind = iota
	IRJump
	IRBranch
	IRReturn
	IRUnreachable
)
type IRTerminator struct {
	Kind IRTermKind
	UseResultSlots bool // named Go return values are read only after actual deferred LIFO
	Inputs []IRValueID
	Targets []IRBlockID
	Span IRSpan
}
type IRBlock struct {
	ID IRBlockID
	Instrs []IRInstr
	Term IRTerminator
}

type IRFunction struct {
	Symbol IRSymbolID
	Instance IRInstanceID
	Closure IRClosureID
	Package IRPackageID
	File IRFileID
	Decl *ast.FuncDecl // frontend source only; original declaration, when present
	Body *ast.BlockStmt // actual body of an original declaration or function literal
	InitOwner bool // synthetic function for the original checked package InitOrder
	ManualAdapter int // exact opted-in local declaration ID, zero for ordinary generated bodies
	localResource *typedIRManualLocalResourceMember // exact selected ordinary local resource source operation
	RangeDeferOwner IRSymbolID // lexical function owns this queue; self on owner, same owner on synthetic range callbacks only
	Captures []IRSymbolID // ordered hidden capture-place parameters
	CapturedCells []IRSymbolID // owner slots shared with a nested function
	Signature IRTypeID
	Receiver IRSymbolID
	Params, Results, Locals []IRSymbolID
	Values []IRValue
	Places []IRPlace
	Blocks []IRBlock
	Entry IRBlockID
	readableGlobalOrigin *typedIRReadableGlobalOrigin // optional original checked physical body for readable global presentation
}

func (f *IRFunction) NewValue(t IRTypeID, span IRSpan) IRValueID {
	id := IRValueID(len(f.Values))
	f.Values = append(f.Values, IRValue{ID: id, Type: t, Span: span})
	return id
}
func (f *IRFunction) NewPlace(p IRPlace) IRPlaceID {
	p.ID = IRPlaceID(len(f.Places))
	f.Places = append(f.Places, p)
	return p.ID
}
func (f *IRFunction) NewBlock() IRBlockID {
	id := IRBlockID(len(f.Blocks))
	f.Blocks = append(f.Blocks, IRBlock{ID:id})
	return id
}
func (f *IRFunction) Emit(b IRBlockID, i IRInstr) {
	if b==0||int(b)>=len(f.Blocks)||f.Blocks[b].Term.Kind!=IRTermInvalid {
		panic("typed IR: instruction after terminator or in invalid block")
	}
	f.Blocks[b].Instrs=append(f.Blocks[b].Instrs,i)
}
func (f *IRFunction) Terminate(b IRBlockID,t IRTerminator) {
	if b==0||int(b)>=len(f.Blocks)||f.Blocks[b].Term.Kind!=IRTermInvalid||t.Kind==IRTermInvalid {
		panic("typed IR: invalid or duplicate terminator")
	}
	f.Blocks[b].Term=t
}

type IRFile struct {
	ID IRFileID
	Package IRPackageID
	Path string // local relative path or checked module-qualified archive identity
	Physical string
	Source []byte // exact parser input; nil only for in-memory IR unit tests
	AST *ast.File
}
type IRPackage struct {
	ID IRPackageID
	Path,Name string
	Source *Package
	Files []IRFileID
	Globals []IRSymbolID
	InitOrder []*types.Initializer
	InitFuncs []IRSymbolID
	InitFunction IRSymbolID // generated generic package initializer, when lowered
}
type IRProgram struct {
	pureSDKDiagnostic *typedIRPureSDKDiagnosticSource // private checked physical selected-source origin only
	Compiler *Compiler
	readableModulePlan *typedIRReadableModulePlan // temporary ordinary opt-in emission transaction only
	archiveSource *typedIROrdinaryArchivedSource // authenticated original module archive/parser origin, ordinary only
	Packages []IRPackage
	Files []IRFile
	recoverSourceOwners *typedIRRecoverSourceOwners // private actual parser-source ownership receipt, no lowering authority
	Types []IRType
	Symbols []IRSymbol
	Functions []*IRFunction
	Entry IRSymbolID
	IntBits int // effective Go target int width
	GoSizes types.Sizes // exact target Sizes used by the actual source checker
	constantEarlyReturnExplicitAppend bool // actual configured append route before demand expansion, never an ordinary reduction grant
	privateBoundedValueAppend *typedIRPrivateBoundedValueAppendProof // explicit ordinary unobserved-capacity profile only
	privateBoundedValueAppendPhases *typedIRPrivateBoundedValueAppendPhasesProof // separate grouped bounded growth/prefix profile only
	InitPackages []IRPackageID // dependency-first source initialization order
	StockPaths map[string]bool // authoritative go list Standard/Goroot export identities
	StockProfile *typedIRStockProfile // same frozen loader environment and stock metadata
	TestingPackage *types.Package // actual selected canonical stock testing package, tests route only
	TestingType *types.Named // exact canonical testing.T
	TestRoots []IRTestRoot // actual original typed Test roots, not compiler admission names
	exampleSourceProofMode bool // private original Example source/IR observation; never emission authority
	exampleSourceRoot *typedIRExampleSourceRoot
	exampleCapture *typedIRExampleCapturePlan // only the explicit private one-shot actual checked capture renderer
	TestingGoVersion,TestingGoRoot string
	TestingProfile []byte // exact stock testing provider source custody
	manualPlan *typedIRManualPlan // explicit source-only manifest, nil on the ordinary route
	localSourceDisposition *typedIRDependencyCapsuleLocalDisposition // exact checked local source-only ownership, no IR body grant
	selectedSourceDispositions *typedIRSelectedSourceDispositions // actual explicitly unentered assembly source, no callable grant
	selectedSourceModules *typedIRMaintenanceModuleSnapshot // exact module inputs for ordinary selected source disposition
	selectedSourceUse *typedIRSelectedSourceUseProof // ordinary final actual graph proof, no omission of live uses
	privateInitializerPartition *typedIRSelectedPrivateInitializerPartition // actual original private closure-record source omission candidates
	selectedSubsetUse *typedIRSelectedSubsetUseProof // actual v4 final whole source/graph/effect observer proof
	selectedSubsetEndian *typedIRSelectedSubsetEndianProof // exact checked safe hand result in actual represented subset initializers
	boundedSpreadAppend *typedIRBoundedSpreadAppendProof // future explicit checked no-growth source proof only, nil on existing profiles
	manualResourcePlan *typedIRManualResourcePlan // explicit checked opaque source-owned operations, before demand expansion
	manualOrdinaryResources *typedIRManualOrdinaryResourceInput // exact ordinary user-selected resources
	ownedV7 *typedIROwnedV7Input // explicit source-bound first v7 owned-resource plan
 archiveDisposableTerminal *typedIROwnedV12DisposableTerminal // private diagnostic scratch only; never emission authority
 archiveStartupPreview *typedIROwnedArchivedRetainedStartupSelection // private retained-root CFG observation only
	manualLocalResourceSource *typedIRManualLocalResourceSource // reserved distinct capsule local source, nil in ordinary profile
	manualLocalResourcePlan *typedIRManualLocalResourcePlan // reserved distinct capsule local plan, nil in ordinary profile
	manualManifestPath string // same canonical physical manifest, re-read before publication
	manualBodies map[IRSymbolID]*typedIRManualBinding // actual bound concrete local shells
	manualInitializers map[int]*typedIRManualInitializerBinding // selected actual global value initialization sites
	manualInitializerOwners map[IRSymbolID]*typedIRManualInitOwner // actual ordered source row intervals
	manualUnsafeRegions *typedIRManualUnsafeRegionProof // explicit v3 final source disposition, never a reachability grant
	externalPlan *typedIRExternalPlan // explicit selected source-check-only dependency, never local/stock
	externalValueStartup *typedIRExternalValueStartupProof // actual distinct explicit private initialized value, never v1 no-work
	externalValueEmission *typedIRExternalValueEmission // actual separate emitted root action and receipt
	externalManualProvider *typedIRExternalProvider // actual complete final direct call and startup proof
	externalManualEmissions map[typedIRExternalEmissionKey]typedIRExternalEmittedSite // actual physical caller emission custody
	dependencyCapsuleInput *typedIRDependencyCapsuleInput // explicit actual selected/native source inputs only
	dependencyCapsuleProgram *preparedTypedIRDependencyCapsules // same final graph, concrete operation/effect projection
	capsuleProgress *typedIRCapsulePhaseProgress // optional exact process stderr timing, no provider/source authority
	packageIDs map[*types.Package]IRPackageID
	fileIDs map[*ast.File]IRFileID
	symbolIDs map[types.Object]IRSymbolID
	funcBySymbol map[IRSymbolID]*IRFunction
}

func (p *IRProgram) SourcePackage(id IRPackageID) *Package {
	if id==0||int(id)>=len(p.Packages){return nil}
	return p.Packages[id].Source
}
func (p *IRProgram) Span(file IRFileID,n ast.Node) IRSpan {
	if n==nil||!n.Pos().IsValid(){return IRSpan{File:file}}
	t:=p.Compiler.fs.File(n.Pos())
	if t==nil{return IRSpan{File:file}}
	return IRSpan{File:file,Start:t.Offset(n.Pos()),End:t.Offset(n.End())}
}
// SpanNode resolves the physical source of an initializer or literal that
// may be in a different file from its synthetic owning function.
func(p *IRProgram) SpanNode(n ast.Node) IRSpan {
	if p==nil||n==nil||!n.Pos().IsValid(){return IRSpan{}}
	t:=p.Compiler.fs.File(n.Pos());if t==nil{return IRSpan{}}
	for i:=1;i<len(p.Files);i++{
		f:=p.Files[i]
		if p.Compiler.fs.File(f.AST.Pos())==t{return p.Span(f.ID,n)}
	}
	return IRSpan{}
}
func(p *IRProgram) objectSpan(o types.Object)IRSpan {
	if o==nil||!o.Pos().IsValid(){return IRSpan{}}
	t:=p.Compiler.fs.File(o.Pos())
	if t==nil{return IRSpan{}}
	for i:=1;i<len(p.Files);i++{
		f:=p.Files[i]
		if p.Compiler.fs.File(f.AST.Pos())==t{
			start:=t.Offset(o.Pos())
			return IRSpan{File:f.ID,Start:start,End:start+len(o.Name())}
		}
	}
	return IRSpan{}
}
func (p *IRProgram) TypeID(t types.Type) IRTypeID {
	if t==nil{return 0}
	t=types.Unalias(t)
	// Go identity (including nominal types and type arguments) is the
	// contract, not fmt's textual type spelling or source file name.
	for i:=1;i<len(p.Types);i++{if p.Types[i].Go!=nil&&types.Identical(p.Types[i].Go,t){return IRTypeID(i)}}
	id:=IRTypeID(len(p.Types))
	p.Types=append(p.Types,IRType{ID:id,Go:t}) // intern before recursion
	r:=IRType{ID:id,Go:t}
	switch v:=t.(type){
	case *types.Basic:r.Kind=IRTypeBasic;r.Basic=v.Kind()
	case *types.Named:
		r.Kind=IRTypeNamed
		// The explicitly checked source-owned resource is a nominal
		// terminal in the demanded runtime type graph, not a generated
		// Go-by-value record. Its actual go/types source layout remains
		// intact for source/effect custody and final use verification.
		// Independently demanded private types still intern normally.
		if !p.manualResourceNominalTerminal(v)&&!p.manualLocalResourceNominalTerminal(v)&&!p.ownedV7.terminal(p,v)&&!p.archiveDisposableTerminal.terminal(p,v){r.Underlying=p.TypeID(v.Underlying())}
	case *types.Pointer:r.Kind=IRTypePointer;r.Elem=p.TypeID(v.Elem())
	case *types.Slice:r.Kind=IRTypeSlice;r.Elem=p.TypeID(v.Elem())
	case *types.Array:r.Kind=IRTypeArray;r.Elem=p.TypeID(v.Elem());r.Len=v.Len()
	case *types.Map:r.Kind=IRTypeMap;r.Key=p.TypeID(v.Key());r.Elem=p.TypeID(v.Elem())
	case *types.Struct:r.Kind=IRTypeStruct
		for i:=0;i<v.NumFields();i++{x:=v.Field(i);r.Fields=append(r.Fields,IRField{x.Name(),x,p.TypeID(x.Type()),x.Embedded(),v.Tag(i)})}
	case *types.Tuple:r.Kind=IRTypeTuple
		for i:=0;i<v.Len();i++{r.Fields=append(r.Fields,IRField{v.At(i).Name(),v.At(i),p.TypeID(v.At(i).Type()),false,""})}
	case *types.Signature:r.Kind=IRTypeSignature;r.Variadic=v.Variadic()
		// Go signature identity ignores receivers. Preserve them on the
		// actual IRFunction and method selection, not this canonical type.
		for i:=0;i<v.Params().Len();i++{r.Params=append(r.Params,p.TypeID(v.Params().At(i).Type()))}
		for i:=0;i<v.Results().Len();i++{r.Results=append(r.Results,p.TypeID(v.Results().At(i).Type()))}
	case *types.Interface:r.Kind=IRTypeInterface
	case *types.Chan:r.Kind=IRTypeChan;r.Elem=p.TypeID(v.Elem())
	case *types.TypeParam:r.Kind=IRTypeParam
	case *types.Union:r.Kind=IRTypeUnion
	default:panic(fmt.Sprintf("typed IR: unexpected Go type %T",t))
	}
	p.Types[id]=r
	return id
}
func(p *IRProgram) RangeStateType(source,key,value IRTypeID)IRTypeID{
	if source==0||int(source)>=len(p.Types)||key==0||int(key)>=len(p.Types)||int(value)>=len(p.Types){return 0}
	for i:=1;i<len(p.Types);i++{t:=p.Types[i];if t.Kind==IRTypeRangeState&&t.RangeSource==source&&t.RangeKey==key&&t.RangeValue==value{return t.ID}}
	id:=IRTypeID(len(p.Types));p.Types=append(p.Types,IRType{ID:id,Kind:IRTypeRangeState,RangeSource:source,RangeKey:key,RangeValue:value});return id
}
func(p *IRProgram) SymbolID(o types.Object)IRSymbolID {
	if o==nil{return 0}
	if id:=p.symbolIDs[o];id!=0{return id}
	id:=IRSymbolID(len(p.Symbols))
	p.symbolIDs[o]=id
	pkg:=p.packageIDs[o.Pkg()]
	r:=IRSymbol{ID:id,Name:o.Name(),Object:o,Type:p.TypeID(o.Type()),Package:pkg,
		Span:p.objectSpan(o),External:o.Pkg()!=nil&&pkg==0}
	switch o.(type){
	case *types.Var:r.Kind=IRSymbolVar
	case *types.Func:r.Kind=IRSymbolFunc
	case *types.Const:r.Kind=IRSymbolConst
	case *types.TypeName:r.Kind=IRSymbolType
	case *types.Builtin:r.Kind=IRSymbolBuiltin
	case *types.Label:r.Kind=IRSymbolLabel
	case *types.PkgName:r.Kind=IRSymbolPackage
	case *types.Nil:r.Kind=IRSymbolNil
	default:r.Kind=IRSymbolOther
	}
	r.Global=o.Pkg()!=nil&&o.Parent()==o.Pkg().Scope()
	p.Symbols=append(p.Symbols,r)
	return id
}
func(p *IRProgram) NewTemp(f *IRFunction,t IRTypeID,span IRSpan)IRSymbolID {
	id:=IRSymbolID(len(p.Symbols))
	p.Symbols=append(p.Symbols,IRSymbol{ID:id,Name:fmt.Sprintf("tmp_%d",id),Type:t,
		Package:f.Package,Kind:IRSymbolVar,Span:span})
	f.Locals=append(f.Locals,id)
	return id
}
func(p *IRProgram) Function(id IRSymbolID)*IRFunction{return p.funcBySymbol[id]}

func newTypedIRProgram(c *Compiler,captured ...map[*ast.File][]byte)(*IRProgram,error) {
	return newTypedIRProgramWithLocalDisposition(c,nil,captured...)
}

func newTypedIRProgramWithLocalDisposition(c *Compiler,d *typedIRDependencyCapsuleLocalDisposition,captured ...map[*ast.File][]byte)(*IRProgram,error) {
	return newTypedIRProgramWithSourcePolicies(c,d,nil,nil,captured...)
}

func newTypedIRProgramWithSelectedSourceDispositions(c *Compiler,dispositions *typedIRSelectedSourceDispositions,captured ...map[*ast.File][]byte)(*IRProgram,error) {
	return newTypedIRProgramWithSourcePolicies(c,nil,dispositions,nil,captured...)
}

func newTypedIRProgramWithSourcePolicies(c *Compiler,d *typedIRDependencyCapsuleLocalDisposition,
	dispositions *typedIRSelectedSourceDispositions,partition *typedIRSelectedPrivateInitializerPartition,
	captured ...map[*ast.File][]byte)(*IRProgram,error) {
	return newTypedIRProgramWithOrdinaryResources(c,d,dispositions,partition,nil,captured...)
}

func newTypedIRProgramWithOrdinaryResources(c *Compiler,d *typedIRDependencyCapsuleLocalDisposition,
	dispositions *typedIRSelectedSourceDispositions,partition *typedIRSelectedPrivateInitializerPartition,
	ordinary *typedIRManualOrdinaryResourceInput,captured ...map[*ast.File][]byte)(*IRProgram,error) {
	return newTypedIRProgramWithSourceCustody(c,d,dispositions,partition,ordinary,nil,captured...)
}
func newTypedIRProgramWithSourceCustody(c *Compiler,d *typedIRDependencyCapsuleLocalDisposition,
	dispositions *typedIRSelectedSourceDispositions,partition *typedIRSelectedPrivateInitializerPartition,
	ordinary *typedIRManualOrdinaryResourceInput,archive *typedIROrdinaryArchivedSource,captured ...map[*ast.File][]byte)(*IRProgram,error) {
	return newTypedIRProgramWithSourceCustodyAndResources(c,d,dispositions,partition,ordinary,archive,nil,captured...)
}
func newTypedIRProgramWithResourceSources(c *Compiler,d *typedIRDependencyCapsuleLocalDisposition,
	dispositions *typedIRSelectedSourceDispositions,partition *typedIRSelectedPrivateInitializerPartition,
	ordinary *typedIRManualOrdinaryResourceInput,localResource *typedIRManualLocalResourceSource,captured ...map[*ast.File][]byte)(*IRProgram,error) {
	return newTypedIRProgramWithSourceCustodyAndResources(c,d,dispositions,partition,ordinary,nil,localResource,captured...)
}
func newTypedIRProgramWithSourceCustodyAndResources(c *Compiler,d *typedIRDependencyCapsuleLocalDisposition,
	dispositions *typedIRSelectedSourceDispositions,partition *typedIRSelectedPrivateInitializerPartition,
	ordinary *typedIRManualOrdinaryResourceInput,archive *typedIROrdinaryArchivedSource,localResource *typedIRManualLocalResourceSource,
	captured ...map[*ast.File][]byte)(*IRProgram,error) {
	return newTypedIRProgramWithOwnedLifecycle(c,d,dispositions,partition,ordinary,archive,localResource,nil,captured...)
}
func newTypedIRProgramWithOwnedLifecycle(c *Compiler,d *typedIRDependencyCapsuleLocalDisposition,
	dispositions *typedIRSelectedSourceDispositions,partition *typedIRSelectedPrivateInitializerPartition,
	ordinary *typedIRManualOrdinaryResourceInput,archive *typedIROrdinaryArchivedSource,localResource *typedIRManualLocalResourceSource,
	owned *typedIROwnedV7Input,captured ...map[*ast.File][]byte)(*IRProgram,error) {
    return newTypedIRProgramWithOwnedLifecycleAndPureSDKDiagnostic(c,d,dispositions,partition,ordinary,archive,localResource,owned,nil,captured...)
}
func newTypedIRProgramWithOwnedLifecycleAndPureSDKDiagnostic(c *Compiler,d *typedIRDependencyCapsuleLocalDisposition,
    dispositions *typedIRSelectedSourceDispositions,partition *typedIRSelectedPrivateInitializerPartition,
    ordinary *typedIRManualOrdinaryResourceInput,archive *typedIROrdinaryArchivedSource,localResource *typedIRManualLocalResourceSource,
    owned *typedIROwnedV7Input,pureSDK *typedIRPureSDKDiagnosticSource,captured ...map[*ast.File][]byte)(*IRProgram,error) {
    if pureSDK!=nil&&(d!=nil||dispositions!=nil||partition!=nil||ordinary!=nil||archive!=nil||localResource!=nil||owned!=nil||len(captured)!=1||pureSDK.compiler!=c){return nil,fmt.Errorf("different exact private SDK program source registry")}

	ownedArchive:=archive!=nil&&archive.graph!=nil&&archive.graph.ownedSource!=nil
	if ownedArchive!=(owned!=nil&&owned.archiveSourceIntent()||archive!=nil&&archive.ownedAuthor&&owned==nil){return nil,fmt.Errorf("different explicit archived owned source registry")}
	if owned!=nil&&(archive!=nil&&!ownedArchive||localResource!=nil||d!=nil||dispositions!=nil||partition!=nil||ordinary!=nil||len(captured)!=1){
		return nil,fmt.Errorf("different explicit v7 ordinary source registry")
	}
	if archive!=nil&&(localResource!=nil||d!=nil||dispositions!=nil||partition!=nil||archive.graph==nil||
        (ordinary!=nil)!=(archive.graph.resourceForeign!=nil)||
        ordinary!=nil&&(!typedIRManualArchiveResourceSchema(ordinary.manifest.Schema)||archive.compatibility!=nil)||
		archive.graph.checker==nil||archive.graph.checker.c!=c||len(captured)!=1){return nil,fmt.Errorf("different actual archived ordinary source registry")}
	if c==nil||c.fs==nil{return nil,fmt.Errorf("missing typed Go source")}
	if ordinary!=nil&&(localResource!=nil||d!=nil||dispositions!=nil||partition!=nil||ordinary.compiler!=c||ordinary.program!=nil||len(captured)!=1){
		return nil,fmt.Errorf("different explicit standalone ordinary resource source registry")
	}
	if d!=nil&&d.subsetSchema!=(dispositions!=nil){return nil,fmt.Errorf("different explicit generated local subset source policies")}
	if dispositions!=nil{
		if !dispositions.matchesCompiler(c){return nil,fmt.Errorf("different actual checked selected source disposition compiler")}
		if err:=dispositions.revalidate();err!=nil{return nil,err}
	}
	if partition!=nil{
		if d==nil||!d.subsetSchema||partition.disposition!=d||!partition.matchesCompiler(c){
			return nil,fmt.Errorf("different actual checked selected private initializer partition compiler")
		}
		if err:=partition.revalidate();err!=nil{return nil,err}
	}
	if d!=nil{
		if d.compiler!=c||d.fset!=c.fs||len(captured)!=1{return nil,fmt.Errorf("different checked local source disposition registry")}
		if err:=d.revalidate();err!=nil{return nil,err}
	}
	if localResource!=nil{
		if ordinary!=nil||d==nil||d.subsetSchema||dispositions!=nil||partition!=nil||localResource.compiler!=c||
			localResource.disposition!=d||localResource.owner==nil||!d.generated(localResource.owner)||
			d.checked(localResource.spec.Package)!=localResource.owner||localResource.program!=nil||localResource.capsuleOwnedTypes==nil{
			return nil,fmt.Errorf("different explicit local nominal resource original source registry")
		}
	}
	p:=&IRProgram{Compiler:c,pureSDKDiagnostic:pureSDK,Packages:make([]IRPackage,1),Files:make([]IRFile,1),Types:make([]IRType,1),
		Symbols:make([]IRSymbol,1),IntBits:64,packageIDs:map[*types.Package]IRPackageID{},fileIDs:map[*ast.File]IRFileID{},
		symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{},localSourceDisposition:d,
		selectedSourceDispositions:dispositions,privateInitializerPartition:partition,manualOrdinaryResources:ordinary,archiveSource:archive,manualLocalResourceSource:localResource,ownedV7:owned}
	// Pass one: register all typed packages and physical files in stable
	// metadata order, before interning any object that crosses imports.
	for _,key:=range c.keys(){
		q:=c.pkgs[key]
		if q==nil||q.Info==nil||q.Type==nil{return nil,fmt.Errorf("package %s was not type checked",key)}
		if d!=nil{
			if d.checked(key)!=q{return nil,fmt.Errorf("different checked local source owner: %s",key)}
			if !d.generated(q){if !d.sourceOnly(key){return nil,fmt.Errorf("unowned local source disposition: %s",key)};continue}
		}
		id:=IRPackageID(len(p.Packages))
		p.packageIDs[q.Type]=id
		p.Packages=append(p.Packages,IRPackage{ID:id,Path:q.ImportPath,Name:q.Name,Source:q,InitOrder:q.Info.InitOrder})
		for _,a:=range q.Files{
			name:=c.fs.PositionFor(a.Pos(),false).Filename
			rel,err:=filepath.Rel(c.root,name)
			if err!=nil{return nil,err}
			if !in(c.root,name){return nil,fmt.Errorf("typed IR source file outside selected module: %s",name)}
			if filepath.IsAbs(rel)||!in(".",rel){return nil,fmt.Errorf("invalid module source path: %s",name)}
			var source []byte
			if len(captured)!=0 {raw,ok:=captured[0][a];if !ok{return nil,fmt.Errorf("missing exact parser source for %s",name)};source=append([]byte(nil),raw...)}
			physical:=name
			if pureSDK!=nil&&a==pureSDK.file{if q!=pureSDK.owner||name!=pureSDK.virtual||filepath.ToSlash(rel)!=pureSDK.logical||!bytes.Equal(source,pureSDK.raw){return nil,fmt.Errorf("different exact private SDK parser origin")};physical=pureSDK.physical}
			if archive!=nil{
				origin,archived:=archive.origins[a]
				if q.Module==nil||q.Module.Main==archived{return nil,fmt.Errorf("missing or unexpected archive file origin: %s",rel)}
				if archived {
					if origin.logical!=filepath.ToSlash(rel)||origin.owner!=key||!bytes.Equal(source,archive.graph.checker.captured[a]){
						return nil,fmt.Errorf("different archived ordinary parser file: %s",rel)
					}
					physical=origin.physical
				}
			}
			fid:=IRFileID(len(p.Files))
			p.fileIDs[a]=fid
			p.Files=append(p.Files,IRFile{ID:fid,Package:id,Path:filepath.ToSlash(rel),Physical:physical,Source:source,AST:a})
			p.Packages[id].Files=append(p.Packages[id].Files,fid)
		}
	}
	// Recovery source identity is captured while original checked file rows
	// are still private to program construction; independent parsing is lazy.
	typedIRRecoverCaptureOriginalSourceOwners(p)
	if ownedArchive{
        // The actual archive source checker has already verified the
        // complete selected stock-only closure. Expose this census before
        // provisional owned source binding, not a stock provider grant.
        p.StockPaths=map[string]bool{}
        for _,name:=range archive.graph.opaque{p.StockPaths[name]=true}
        p.GoSizes=archive.graph.checker.sizes
        var err error
        p.InitPackages,err=archive.projectedStartupOrder(p)
        if err!=nil{return nil,err}
        if archive.ownedAuthor{return p,nil}
        if owned!=nil&&owned.archiveCombined!=nil{
            if err:=owned.archiveCombined.recheckOwned(owned);err!=nil{return nil,err}
            // Distinct exact preintern combined candidate route; no ordinary
            // terminal, emitter or startup/provider grant.
            return p,nil
        }
        if owned!=nil&&owned.archiveLibrary!=nil{
            input:=owned.archiveLibrary
            if owned.manifest.Schema!=typedIROwnedV11Schema||owned.path!=input.sourcePath||owned.root!=input.root||
                !bytes.Equal(owned.raw,input.sourceManifest)||owned.archiveCut!=&input.source||owned.program!=nil||
                owned.archiveStartup!=nil||owned.archiveRegistration!=nil{return nil,fmt.Errorf("different explicit private compile-only archive source transaction")}
            if err:=input.recheck();err!=nil{return nil,err}
            // Keep the original full checked source and InitOrder registry.
            // The separate sealed library route later consumes only actual
            // private entry CFGs; never expose an ordinary executable p.
            return p,nil
        }
    }
	if ordinary!=nil{if err:=ordinary.bindProgram(p);err!=nil{return nil,err}}
	if owned!=nil{if err:=owned.bindSource(p);err!=nil{return nil,err}}
	if localResource!=nil{if err:=localResource.bindProgram(p);err!=nil{return nil,err}}
	// Pass two: intern original declarations and function signatures;
	// bodies belong to the common CFG front end, not this registry.
	for i:=1;i<len(p.Files);i++{
		file:=p.Files[i];pkg:=p.Packages[file.Package].Source
		for _,decl:=range file.AST.Decls{
			switch d:=decl.(type){
			case *ast.FuncDecl:
				obj,_:=pkg.Info.Defs[d.Name].(*types.Func)
				if obj==nil{return nil,fmt.Errorf("untyped or external body in %s",file.Path)}
				if d.Body==nil{
					// Keep the actual original checker declaration and
					// graph provenance, not an emitted body or callable.
					if dispositions!=nil&&dispositions.bodyless(pkg,d,obj){continue}
                    if archive!=nil&&archive.graph.resourceForeign!=nil&&archive.graph.resourceForeign.bodyless(pkg,d,obj){continue}
                    if ownedArchive&&archive.graph.ownedSource.bodyless(pkg,d,obj){continue}
					return nil,fmt.Errorf("untyped or external body in %s",file.Path)
				}
				if ordinary!=nil&&ordinary.ownedBody(obj.Origin())!=nil{continue}
				if localResource!=nil&&localResource.ownedBodies[obj.Origin()]!=nil{continue}
				id:=p.SymbolID(obj);sig:=obj.Type().(*types.Signature)
				fn:=&IRFunction{Symbol:id,Package:file.Package,File:file.ID,Decl:d,Body:d.Body,Signature:p.TypeID(sig),
					Values:make([]IRValue,1),Places:make([]IRPlace,1),Blocks:make([]IRBlock,1)}
				if sig.Recv()!=nil{fn.Receiver=p.SymbolID(sig.Recv())}
				for j:=0;j<sig.Params().Len();j++{fn.Params=append(fn.Params,p.SymbolID(sig.Params().At(j)))}
				for j:=0;j<sig.Results().Len();j++{fn.Results=append(fn.Results,p.SymbolID(sig.Results().At(j)))}
				fn.Entry=fn.NewBlock()
				p.Functions=append(p.Functions,fn);p.funcBySymbol[id]=fn
				if d.Recv==nil&&obj.Name()=="init"{p.Packages[file.Package].InitFuncs=append(p.Packages[file.Package].InitFuncs,id)}
				if d.Recv==nil&&pkg.Name=="main"&&!pkg.DepOnly&&obj.Name()=="main"{
					if p.Entry!=0{return nil,fmt.Errorf("multiple entry commands")}
					p.Entry=id
				}
			case *ast.GenDecl:
				for _,spec:=range d.Specs{
					switch v:=spec.(type){
					case *ast.ValueSpec:
						for _,n:=range v.Names{
							o:=pkg.Info.Defs[n];if o==nil{if n.Name=="_"{continue};return nil,fmt.Errorf("missing object %s",n.Name)}
							if v,ok:=o.(*types.Var);ok&&partition!=nil&&partition.omitsVar(pkg,v){
								// Preserve the original source and Info.InitOrder.
								// Only this proven private source candidate has no
								// generated global storage; any actual demand must
								// refuse before publication.
								continue
							}
							id:=p.SymbolID(o)
							if _,ok:=o.(*types.Var);ok{p.Packages[file.Package].Globals=append(p.Packages[file.Package].Globals,id)}
						}
					case *ast.TypeSpec:
						if ordinary!=nil&&ordinary.ownedTypeSpec(v){continue}
						if localResource!=nil&&localResource.ownedTypeSpec(v){continue}
						p.SymbolID(pkg.Info.Defs[v.Name])
					}
				}
			}
		}
	}
	if archive!=nil{
		var err error
		p.InitPackages,err=archive.projectedStartupOrder(p)
		if err!=nil{return nil,err}
		return p,nil
	}
	// Go's package initialization order is dependency first, with source
	// package import-path ordering independent of the Rust output layout.
	seen:=map[IRPackageID]bool{}
	order:=make([]IRPackageID,0,len(p.Packages)-1)
	for i:=1;i<len(p.Packages);i++{order=append(order,IRPackageID(i))}
	sort.Slice(order,func(i,j int)bool{return p.Packages[order[i]].Path<p.Packages[order[j]].Path})
	for len(p.InitPackages)<len(order){
		found:=false
		for _,id:=range order {
			if seen[id]{continue}
			ready:=true
			for _,dep:=range p.Packages[id].Source.Type.Imports(){
				if x:=p.packageIDs[dep];x!=0&&!seen[x]{ready=false;break}
			}
			if !ready{continue}
			seen[id]=true;p.InitPackages=append(p.InitPackages,id);found=true;break
		}
		if !found{return nil,fmt.Errorf("typed source package initialization cycle")}
	}
	return p,nil
}

// Standard method providers may expose an opaque receiver representation.
// Each provider proves the actual canonical checker selection and projected
// source receiver. Ordinary user methods continue their typed projection.
func(p *IRProgram) nativeMethodReceiver(ref typedIRCallableRef)(types.Type,bool,error){
	if p!=nil&&p.manualResourcePlan!=nil{
		if t,handled,err:=p.manualResourcePlan.source.receiver(ref);handled||err!=nil{return t,handled,err}
	}
	if p!=nil&&p.manualOrdinaryResources!=nil{
		for _,source:=range p.manualOrdinaryResources.sources{if t,handled,err:=source.receiver(ref);handled||err!=nil{return t,handled,err}}
	}
	if p!=nil&&p.manualLocalResourcePlan!=nil{
		if t,handled,err:=p.manualLocalResourcePlan.source.receiver(ref);handled||err!=nil{return t,handled,err}
	}
	if t,handled,err:=testingNativeReceiver(p,ref);handled||err!=nil{return t,handled,err}
	return seededRandNativeReceiver(p,ref)
}
