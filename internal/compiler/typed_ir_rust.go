package compiler

// Issue #802: the first generic CFG -> Rust lowering. All decisions use
// semantic IR operations and Go types, not a source package's spelling
// or an AST shape. Unsupported operations report a diagnostic; no
// legacy emitter fallback exists on this route.

import (
	"crypto/sha256"
	"example.invalid/go2rust/licenses"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"sort"
	"strings"
)

type irRustEmitter struct {
	p *IRProgram
	fn *IRFunction
	immediateSliceReads *typedIRImmediateSliceReadPlan // one actual ordinary emission; nil preserves old runtime
	immediateFieldReads *typedIRImmediateFieldReadPlan // actual serial direct pointer-field value rows only
	immediateFieldStores *typedIRImmediateFieldStorePlan // actual serial immediate discarded pointer-field Stores
	identityPaths *typedIRIdentityPathPlan // exact surviving ordinary projected-place asset demand
	projectedArrayReads *typedIRProjectedArrayEmission // one actual terminal array-field value transaction
	byteRegion *typedIRByteRegionEmission // one optional checked ordinary source/IR region transaction
	byteSkip *typedIRByteSkipEmission // one optional checked ordinary natural-loop transaction
	byteCapture *typedIRByteCaptureEmission // bounded later checked immutable capture regions
	freshGrowth *typedIRFreshGrowthPlan // exact used-only explicit heap integer append transaction
	readableLocals bool
	readableStatics *typedIRReadableStaticNames // one immutable actual package census per emission
	localTemplate *typedIRReadableLocalTemplate // one actual ordinary function only
	readableSSA *typedIRReadableSSAPlan // optional exact actual function SSA declarations
	readableSlots *typedIRReadableLocalSlotPlan // optional actual source-local declarations
	interfaces *typedIRInterfacePlanner
	sprintPhase *typedIRDirectSprintPhase // immutable direct Sprint emission census
	sharedPointers *typedIRSharedPointerPlan // exact ordinary whole-entered typed pointer carrier
	parentHeader bool // exact SSA temporary, slot, or instruction has ordinary Go interface representation
	ordinaryRegion bool // exact entry site uses ordinary Place storage, within a mixed shared frame
	regionProof *typedIRParentRegion // exact independently ordinary component/frame retained for aggregate boxes
	compoundChannelBox bool // current proved ordinary aggregate channel BoxBuilder only
	complexScalars bool // checked ordinary scalar/finite complex profile
	complexFmtBoxes typedIRComplexFmtBoxes // exact direct ordinary complex fmt boxes only
	complexPlainFmtBoxes typedIRComplexFmtBoxes // exact ordinary default print boxes only
	complexDefaultBox bool // selected only on a copy of the actual IRBox emitter
	frozenArrays *typedIRFrozenArrayPlan // exact same-command by-value worker snapshots
	sharedScalarArrays *typedIRSharedScalarArrayPlan // exact checked per-element handoff ownership
	recursiveSlices *typedIRRecursiveSlicePlan // exact checked nominal recursive slice SCC
 recursiveCallables *typedIRRecursiveCallablePlan // bounded checked direct named callable SCC
	panicDeferContext *typedIRPanicDeferContextTransaction // immutable graph proof, one emission only
	negativeShift *typedIRNegativeShiftPlan // exact active-defer signed-shift language marker scope only
	recoverPlan *typedIRRecoverPlan // exact bounded void recover observation and direct defer ownership
	fmtRecovery *typedIRFmtRecoveryPlan // exact implicit fmt method marker scope, separate from direct recover
	recoverInterfaceEmission *typedIRRecoverInterfaceEmission // fresh private function body transaction only
	recoverInterfaceBuilds *int // optional count of actual whole-frame proof joins, no authority
	defaultGlobalAppend *typedIRDefaultGlobalAppendTransaction // exact default SDK profile, one emission only
 archiveLibrary *typedIROwnedArchiveLibraryBinding // explicit private compile-only per-function renderer only
 archiveLibraryClasses []byte // exact stock default table, never global append profile
 archiveRunnable *typedIROwnedArchivedRunnableBinding // distinct exact final bounded original runtime proof only
 archiveRunnableClasses []byte // exact stock default nil-Copy classes for actual final selected sites
	typePath map[IRTypeID]bool // active recursive type-rendering path
	boundedAppendBlock IRBlockID // exact current ordinary instruction owner, never a supplied textual location
	boundedAppendIndex int
	boundedAppendSite bool
	privateAppend *typedIRPrivateBoundedValueAppendPhysical
	ordinaryResource *typedIRManualOrdinaryResourceEmission
	ordinaryResourceFile string
	ordinaryResourceStart int
	privateAppendPhases *typedIRPrivateBoundedValueAppendPhasesPhysical
	privateAppendFile string
	privateAppendStart int
	focusedLocalFragment *typedIRFocusedLocalFragment // explicit one-root fragment capability only
	focusedMethodBinarySearch *typedIRFocusedMethodBinarySearch // exact private method direct call only
	focusedEndianAppend *typedIRFocusedLocalEndianAppend // exact private stock load/method only
	focusedEndianRead *typedIRFocusedLocalEndianRead // exact private stock read and caller-owned error sites only
	focusedScalarStock *typedIRFocusedLocalScalarStock // exact private scalar read-only stock operations only
	focusedFunctionClosure *typedIRFocusedLocalFunctionClosure // exact private two-owner stock preparation sites only
	focusedClosureNilPredicate *typedIRFocusedClosureNilPredicate // exact private root canonical error nil site only
	focusedRootCutFragment *typedIRFocusedRootCutFragment // explicit disposable root and independently typed cut trait only
	ownedStringLastUseEnabled bool // exact ordinary native returned-string move transaction only
	callerStringRelayStage typedIRCallerStringRelayStage // private ordinary owned string source-call row transaction
	directUnsignedPrintf *typedIRDirectUnsignedPrintfEmission // actual private scalar formatting row and asset transaction
	plainScalarEnabled bool // actual serial ordinary whole-command scope
	plainScalarSlots *typedIRPlainScalarSlots // one checked function frame only
	plainByteHeaderSlots *typedIRPlainByteHeaderSlots // separately checked private by-value byte header formals
	readonlyPointerFormals *typedIRReadonlyPointerFormalPlan // actual ordinary readonly by-value pointer carriers only
	privatePointerLocals *typedIRPrivatePointerLocalPlan // actual ordinary private sampled local pointer carriers only
	privateCallableLocals *typedIRPrivateCallableLocalPlan // actual ordinary private sampled local callable carriers only
	plainScalarBoolTemps *typedIRPlainScalarBoolTemps // exact private source/physical untyped boolean certificate
	block IRBlockID
	instructionIndex int
}
type irRustError struct{span IRSpan; message string}
func (e *irRustError) Error()string{return e.message}
func irUnsupported(span IRSpan,format string,args ...any)error{
	return &irRustError{span,fmt.Sprintf(format,args...)}
}
func(e irRustEmitter) typ(id IRTypeID) (IRType,error){
	if id==0||int(id)>=len(e.p.Types){return IRType{},fmt.Errorf("invalid IR type %d",id)}
	return e.p.Types[id],nil
}
func(e irRustEmitter) base(id IRTypeID)(IRType,error){
	t,err:=e.typ(id);if err!=nil{return t,err}
	for t.Kind==IRTypeNamed {t,err=e.typ(t.Underlying);if err!=nil{return t,err}}
	return t,nil
}
func(e irRustEmitter) symbolRow(id IRSymbolID)(IRSymbol,error){
	if id==0||int(id)>=len(e.p.Symbols){return IRSymbol{},fmt.Errorf("invalid IR symbol %d",id)}
	return e.p.Symbols[id],nil
}
func(e irRustEmitter) valueType(id IRValueID)(IRTypeID,error){
	if e.fn==nil||id==0||int(id)>=len(e.fn.Values){return 0,fmt.Errorf("invalid IR value %d",id)}
	return e.fn.Values[id].Type,nil
}
func (e irRustEmitter) rustType(id IRTypeID)(string,error){
	if e.interfaces!=nil&&e.interfaces.inheritedFile!=nil{if err:=e.interfaces.inheritedFile.checkEmitter(&e);err!=nil{return "",err}}
	if e.focusedRootCutFragment!=nil&&e.focusedRootCutFragment.errorType(e,id){
		if e.focusedRootCutFragment.selectedMap!=nil{
			if !e.focusedRootCutFragment.selectedMap.matches(e){return "",fmt.Errorf("different selected map canonical error frame")}
			return "crate::go_interface::InterfaceValue",nil
		}
		return "crate::go_root_cut_abi::RootCutError",nil
	}
	if e.typePath==nil{e.typePath=map[IRTypeID]bool{}}
	if e.typePath[id]{return "",fmt.Errorf("recursive typed-ir Rust type expansion: %d",id)}
	e.typePath[id]=true
	defer delete(e.typePath,id)
	if code,handled,err:=e.manualResourceType(id);handled||err!=nil{return code,err}
	if code,handled,err:=e.manualLocalResourceType(id);handled||err!=nil{return code,err}
	if code,handled,err:=e.ownedV7Type(id);handled||err!=nil{return code,err}
 if code,handled,err:=typedIROwnedArchiveLibraryNominalType(e.archivedOwnedCarrierBinding(),e.p,id);handled||err!=nil{return code,err}
	if code,handled,err:=e.testingType(id);handled||err!=nil{return code,err}
	if e.recoverPlan.observation(e,id){return "crate::go_recover::RecoveryObservation",nil}
	if e.recoverPlan.recoveryErrorType(e,id){return "crate::go_recover::RecoveryError",nil}
	if code,handled,err:=e.interfaceType(id);handled||err!=nil{return code,err}
	if code,handled,err:=e.callableType(id);handled||err!=nil{return code,err}
	if code,handled,err:=e.seededRandType(id);handled||err!=nil{return code,err}
	if e.interfaces!=nil&&e.interfaces.inheritedFile.ownsFileRecord(e.p,id){
		if e.sharedPointers!=nil{return "",fmt.Errorf("unowned shared inherited File representation")}
		return "crate::go_inherited_file::InheritedFile",nil
	}
	if code,handled,err:=e.memoryType(id);handled||err!=nil{return code,err}
	if code,ok:=e.complexRustType(id);ok{return code,nil}
	t,err:=e.base(id);if err!=nil{return "",err}
	switch t.Kind{
	case IRTypeBasic:
		switch t.Basic {
		case types.Bool,types.UntypedBool:return "bool",nil
		case types.Int,types.UntypedInt:return fmt.Sprintf("i%d",e.p.IntBits),nil
		case types.Uint,types.Uintptr:return fmt.Sprintf("u%d",e.p.IntBits),nil
		case types.Int8:return "i8",nil
		case types.Int16:return "i16",nil
		case types.Int32,types.UntypedRune:return "i32",nil
		case types.Int64:return "i64",nil
		case types.Uint8:return "u8",nil
		case types.Uint16:return "u16",nil
		case types.Uint32:return "u32",nil
		case types.Uint64:return "u64",nil
		case types.Float32:return "f32",nil
		case types.Float64,types.UntypedFloat:return "f64",nil
		case types.String,types.UntypedString:return "Vec<u8>",nil
		}
	case IRTypeTuple:
		parts:=[]string{}
		for _,field:=range t.Fields {x,err:=e.rustType(field.Type);if err!=nil{return "",err};parts=append(parts,x)}
		return irTuple(parts),nil
	}
	return "",fmt.Errorf("typed-ir type not yet lowered: %s",t.Go)
}
func irTuple(parts []string)string{
	if len(parts)==0{return "()"}
	if len(parts)==1{return "("+parts[0]+",)"}
	return "("+strings.Join(parts,", ")+")"
}
func irResultType(parts []string)string{
	if len(parts)==1{return parts[0]}
	return irTuple(parts)
}
func(e irRustEmitter) zero(id IRTypeID)(string,error){
	if e.focusedRootCutFragment!=nil&&e.focusedRootCutFragment.errorType(e,id){
		if e.focusedRootCutFragment.selectedMap!=nil{
			if !e.focusedRootCutFragment.selectedMap.matches(e){return "",fmt.Errorf("different selected map canonical error frame")}
			return "crate::go_interface::InterfaceValue::nil()",nil
		}
		return "crate::go_root_cut_abi::RootCutError::Nil",nil
	}
	if code,handled,err:=e.testingZero(id);handled||err!=nil{return code,err}
	if e.recoverPlan.observation(e,id){return "crate::go_recover::RecoveryObservation::default()",nil}
	if e.recoverPlan.recoveryErrorType(e,id){return "crate::go_recover::RecoveryError::default()",nil}
	if code,handled,err:=e.interfaceZero(id);handled||err!=nil{return code,err}
	if code,handled,err:=e.callableZero(id);handled||err!=nil{return code,err}
	if code,handled,err:=e.seededRandZero(id);handled||err!=nil{return code,err}
	if code,handled,err:=e.memoryZero(id);handled||err!=nil{return code,err}
	if code,ok:=e.complexRustType(id);ok{return code+"::default()",nil}
	t,err:=e.base(id);if err!=nil{return "",err}
	switch t.Kind{
	case IRTypeBasic:
		switch t.Basic {
		case types.Bool,types.UntypedBool:return "false",nil
		case types.String,types.UntypedString:return "Vec::new()",nil
		case types.Float32,types.Float64,types.UntypedFloat:return "0.0",nil
		}
		if b,ok:=t.Go.(*types.Basic);ok&&b.Info()&types.IsInteger!=0{return "0",nil}
	case IRTypeTuple:
		parts:=[]string{}
		for _,x:=range t.Fields{s,err:=e.zero(x.Type);if err!=nil{return "",err};parts=append(parts,s)}
		return irTuple(parts),nil
	}
	return "",fmt.Errorf("typed-ir zero value not yet lowered: %s",t.Go)
}
func (e irRustEmitter) value(id IRValueID)string{return fmt.Sprintf("t_%d",id)}
func (e irRustEmitter) local(id IRSymbolID)string{
	if e.localTemplate!=nil{return e.localTemplate.issue(e.fn,id)}
	if id==0||int(id)>=len(e.p.Symbols){return fmt.Sprintf("v_invalid_%d",id)}
	return fmt.Sprintf("v_%d_%s",id,name(e.p.Symbols[id].Name))
}
func (e irRustEmitter) packageName(id IRPackageID)string{
	if id==0||int(id)>=len(e.p.Packages){return fmt.Sprintf("ir_pkg_invalid_%d",id)}
	if plan:=e.p.readableModulePlan;plan!=nil{
		if n:=plan.packages[id];n!=""{return n}
		return fmt.Sprintf("ir_pkg_invalid_readable_%d",id)
	}
	return fmt.Sprintf("ir_pkg_%d_%s",id,name(e.p.Packages[id].Name))
}
func (e irRustEmitter) unqualified(id IRSymbolID)string{
	if id==0||int(id)>=len(e.p.Symbols){return fmt.Sprintf("g_invalid_%d",id)}
	s:=e.p.Symbols[id]
	return fmt.Sprintf("s_%d_%s",id,name(s.Name))
}
func(e irRustEmitter) symbol(id IRSymbolID)string{
	if id==0||int(id)>=len(e.p.Symbols){return fmt.Sprintf("g_invalid_%d",id)}
	s:=e.p.Symbols[id]
	return "crate::"+e.packageName(s.Package)+"::"+e.unqualified(id)
}

func(e irRustEmitter) place(id IRPlaceID)(IRPlace,error){
	if e.fn==nil||id==0||int(id)>=len(e.fn.Places){return IRPlace{},fmt.Errorf("invalid IR place %d",id)}
	return e.fn.Places[id],nil
}
func(e irRustEmitter) load(id IRPlaceID)(string,error){
	if code,handled,err:=e.memoryPlaceLoad(id);handled||err!=nil{return code,err}
	p,err:=e.place(id);if err!=nil{return "",err}
	if p.Kind!=IRPlaceSymbol{return "",irUnsupported(p.Span,"place kind %d is not yet lowered",p.Kind)}
	s,err:=e.symbolRow(p.Symbol);if err!=nil{return "",err}
	if s.Kind!=IRSymbolVar{return "",irUnsupported(p.Span,"load requires a variable place")}
	if s.Global{return "",irUnsupported(p.Span,"global load has no stable memory root")}
	return e.local(p.Symbol)+".clone()",nil
}
func(e irRustEmitter) store(id IRPlaceID,value string)(string,error){
	if code,handled,err:=e.memoryPlaceStore(id,value);handled||err!=nil{return code,err}
	p,err:=e.place(id);if err!=nil{return "",err}
	if p.Kind==IRPlaceBlank{return "",nil}
	if p.Kind!=IRPlaceSymbol{return "",irUnsupported(p.Span,"assignment place kind %d is not yet lowered",p.Kind)}
	s,err:=e.symbolRow(p.Symbol);if err!=nil{return "",err}
	if s.Kind!=IRSymbolVar{return "",irUnsupported(p.Span,"store requires a variable place")}
	if s.Global{return "",irUnsupported(p.Span,"global store has no stable memory root")}
	return e.local(p.Symbol)+" = "+value+";\n",nil
}

func irByteString(raw string)string{
	var b strings.Builder
	b.WriteString("b\"")
	for i:=0;i<len(raw);i++{
		x:=raw[i]
		switch x{
		case '"','\\':b.WriteByte('\\');b.WriteByte(x)
		case '\n':b.WriteString("\\n")
		case '\r':b.WriteString("\\r")
		case '\t':b.WriteString("\\t")
		default:
			if x>=32&&x<=126{b.WriteByte(x)}else{fmt.Fprintf(&b,"\\x%02x",x)}
		}
	}
	b.WriteString("\".to_vec()")
	return b.String()
}
// Go constants have no negative zero. Canonicalize at the constant's
// actual checked source width, before any separate runtime conversion.
func irGoConstantFloat32Bits(v constant.Value) uint32 {
    n, _ := constant.Float32Val(v)
    if n == 0 {
        return 0
    }
    return math.Float32bits(n)
}

func irGoConstantFloat64Bits(v constant.Value) uint64 {
    n, _ := constant.Float64Val(v)
    if n == 0 {
        return 0
    }
    return math.Float64bits(n)
}

func(e irRustEmitter) constantExpr(t IRTypeID,v constant.Value)(string,error){
	if v==nil{return "",fmt.Errorf("IR constant without typed value")}
	if code,handled,err:=e.complexConstant(t,v);handled||err!=nil{return code,err}
	x,err:=e.base(t);if err!=nil{return "",err}
	if x.Kind!=IRTypeBasic{return "",fmt.Errorf("nonbasic constant")}
	rt,err:=e.rustType(t);if err!=nil{return "",err}
	if v.Kind()==constant.Float&&e.isInteger(t){v=constant.ToInt(v)}
	switch v.Kind(){
	case constant.Bool:
		if constant.BoolVal(v){return "true",nil};return "false",nil
	case constant.String:return irByteString(constant.StringVal(v)),nil
	case constant.Int:
		if strings.HasPrefix(rt,"i"){
			n,ok:=constant.Int64Val(v);if !ok{return "",fmt.Errorf("constant does not fit selected signed int")}
			return fmt.Sprintf("(%d%s)",n,rt),nil
		}
		if strings.HasPrefix(rt,"u"){
			n,ok:=constant.Uint64Val(v);if !ok{return "",fmt.Errorf("constant does not fit selected unsigned int")}
			return fmt.Sprintf("(%d%s)",n,rt),nil
		}
		if rt=="f32"{return fmt.Sprintf("f32::from_bits(0x%08xu32)",irGoConstantFloat32Bits(v)),nil}
		if rt=="f64"{return fmt.Sprintf("f64::from_bits(0x%016xu64)",irGoConstantFloat64Bits(v)),nil}
	case constant.Float:
		if rt=="f32"{return fmt.Sprintf("f32::from_bits(0x%08xu32)",irGoConstantFloat32Bits(v)),nil}
		if rt=="f64"{return fmt.Sprintf("f64::from_bits(0x%016xu64)",irGoConstantFloat64Bits(v)),nil}
	}
	return "",fmt.Errorf("typed-ir constant kind %s with type %s not yet lowered",v.Kind(),x.Go)
}
func(e irRustEmitter) isInteger(id IRTypeID)bool{
	t,err:=e.base(id);if err!=nil{return false}
	b,ok:=t.Go.(*types.Basic);return ok&&b.Info()&types.IsInteger!=0
}
func(e irRustEmitter) isSigned(id IRTypeID)bool{
	t,err:=e.base(id);if err!=nil{return false}
	b,ok:=t.Go.(*types.Basic);return ok&&b.Info()&types.IsInteger!=0&&b.Info()&types.IsUnsigned==0
}
func(e irRustEmitter) isFloat(id IRTypeID)bool{
	t,err:=e.base(id);if err!=nil{return false}
	b,ok:=t.Go.(*types.Basic);return ok&&b.Info()&types.IsFloat!=0
}
func(e irRustEmitter) isString(id IRTypeID)bool{
	t,err:=e.base(id);if err!=nil{return false}
	b,ok:=t.Go.(*types.Basic);return ok&&b.Info()&types.IsString!=0
}
func(e irRustEmitter) unary(op token.Token,t IRTypeID,x string)(string,error){
	if code,handled,err:=e.complexUnary(op,t,x);handled||err!=nil{return code,err}
	switch op{
	case token.ADD:return x+".clone()",nil
	case token.SUB:if e.isInteger(t){return x+".wrapping_neg()",nil};if e.isFloat(t){return "-"+x,nil}
	case token.NOT,token.XOR:return "!"+x,nil
	}
	return "",fmt.Errorf("typed-ir unary operator %s not yet lowered",op)
}
func(e irRustEmitter) binary(op token.Token,left,right IRValueID)(string,error){
	lt,err:=e.valueType(left);if err!=nil{return "",err}
	rt,err:=e.valueType(right);if err!=nil{return "",err}
	a,b:=e.value(left),e.value(right)
	if code,handled,err:=e.complexBinary(op,lt,rt,a,b);handled||err!=nil{return code,err}
	switch op{
	case token.LSS,token.LEQ,token.GTR,token.GEQ,token.EQL,token.NEQ:
		if lt!=rt && !types.Identical(e.p.Types[lt].Go,e.p.Types[rt].Go) { return "",fmt.Errorf("comparison operands were not converted to a common Go type") }
		return "("+a+" "+op.String()+" "+b+")",nil
	case token.LAND,token.LOR:return "("+a+" "+op.String()+" "+b+")",nil
	}
	if e.isString(lt)&&op==token.ADD{
		return "{ let mut s = "+a+".clone(); s.extend_from_slice(&"+b+"); s }",nil
	}
	if e.isInteger(lt){
		method:=map[token.Token]string{token.ADD:"wrapping_add",token.SUB:"wrapping_sub",token.MUL:"wrapping_mul",token.QUO:"wrapping_div",token.REM:"wrapping_rem"}[op]
		if method!=""{return a+"."+method+"("+b+")",nil}
		switch op{
		case token.AND,token.OR,token.XOR:return "("+a+" "+op.String()+" "+b+")",nil
		case token.AND_NOT:return "("+a+" & !"+b+")",nil
		case token.SHL,token.SHR:
			nonnegative,err:=e.integerShiftNonnegative(op,lt,a,b);if err!=nil{return "",err}
			check:=""
			if e.isSigned(rt){
				marker,err:=e.negativeShift.marker(e.p,e.fn,e.block,e.instructionIndex,op,left,right)
				if err!=nil{return "",err}
				if marker{check="if "+b+" < 0 { crate::typed_ir_goexit::negative_shift(); } "}else{
					check="if "+b+" < 0 { panic!(\"negative Go shift count\"); } "
				}
			}
			return "{ "+check+nonnegative+" }",nil
		}
	}
	if e.isFloat(lt){
		switch op{case token.ADD,token.SUB,token.MUL,token.QUO:return "("+a+" "+op.String()+" "+b+")",nil}
	}
	return "",fmt.Errorf("typed-ir binary operator %s on this type not yet lowered",op)
}
// The ordinary shift result for a nonnegative count, shared with the
// separately checked recovery guard. The existing ordinary negative-count
// marker/panic still prefixes this exact expression at its original site.
func(e irRustEmitter) integerShiftNonnegative(op token.Token,lt IRTypeID,a,b string)(string,error){
	if op!=token.SHL&&op!=token.SHR{return "",fmt.Errorf("different ordinary nonnegative shift operator")}
	rtName,err:=e.rustType(lt);if err!=nil{return "",err}
	large:="0"
	if op==token.SHR&&e.isSigned(lt){large="if "+a+" < 0 { -1 } else { 0 }"}
	return "if ("+b+" as u128) >= ("+rtName+"::BITS as u128) { "+large+" } else { "+
		a+" "+op.String()+" ("+b+" as u32) }",nil
}
func(e irRustEmitter) convert(from,to IRTypeID,x string)(string,error){
	a,err:=e.rustType(from);if err!=nil{return "",err}
	b,err:=e.rustType(to);if err!=nil{return "",err}
	if a==b{return x+".clone()",nil}
	if e.isInteger(from)&&(e.isInteger(to)||e.isFloat(to))||e.isFloat(from)&&e.isFloat(to){
		return "("+x+" as "+b+")",nil
	}
	if e.isInteger(from)&&e.isString(to){
		return "{ let n = "+x+" as i128; let ch = if n < 0 || n > 0x10ffff { '\\u{fffd}' } else { char::from_u32(n as u32).unwrap_or('\\u{fffd}') }; ch.to_string().into_bytes() }",nil
	}
	if code,handled,err:=e.checkedSignedFloatConvert(from,to,a,b,x);handled||err!=nil{return code,err}
	if code,handled,err:=e.checkedUnsignedFloatConvert(from,to,a,b,x);handled||err!=nil{return code,err}
	// Other float->integer conversions remain target dependent in Go.
	// Do not silently use Rust's saturating cast.
	return "",fmt.Errorf("typed-ir conversion %s -> %s not yet lowered",a,b)
}
// A checked nil-able value's sole actual IRZero producer proves the
// canonical Go zero reference, not a runtime object's address. In the
// pinned Go runtime, builtin print maps chan/map/func to printpointer;
// for nil that is exactly 0x0. Loaded values and nonzero producers
// remain unsupported until a physical diagnostic identity is proved.
func(e irRustEmitter) knownNilReferencePrint(id IRValueID,ty IRTypeID)bool{
	if e.p==nil||e.fn==nil||e.p.archiveSource!=nil||e.p.manualPlan!=nil||
		e.archiveLibrary!=nil||e.archiveRunnable!=nil||e.ordinaryResource!=nil||
		e.sharedPointers!=nil||e.recoverPlan!=nil||e.p.StockProfile==nil||
		e.p.StockProfile.GoVersion!="go1.26.3"||e.p.StockProfile.GoOS!="linux"||
		e.p.StockProfile.GoArch!="amd64"||e.p.StockProfile.GoAMD64!="v1"{return false}
	actual,err:=e.valueType(id);if err!=nil||actual!=ty{return false}
	row,err:=e.typ(ty);if err!=nil||row.Go==nil||!types.AssignableTo(types.Typ[types.UntypedNil],row.Go){return false}
	base,err:=e.base(ty);if err!=nil||
		(base.Kind!=IRTypeChan&&base.Kind!=IRTypeMap&&base.Kind!=IRTypeSignature){return false}
	found:=false
	for _,block:=range e.fn.Blocks[1:]{
		for _,i:=range block.Instrs{
			for _,result:=range i.Results{
				if result!=id{continue}
				if found||i.Op!=IRZero||i.Type!=ty||len(i.Results)!=1||
					len(i.Inputs)!=0||len(i.Places)!=0||i.Symbol!=0||i.Callee!=0||
					i.Instance!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
					len(i.FieldPath)!=0||i.Spread||i.Ellipsis||i.BoundMask!=0||
					len(i.CompositeKeys)!=0||len(i.SelectCases)!=0||i.SelectDefault||
					i.Token!=token.ILLEGAL||i.Constant!=nil||i.Index!=0{return false}
				found=true
			}
		}
	}
	return found
}
func(e irRustEmitter) printOperand(id IRValueID)(string,error){
	ty,err:=e.valueType(id);if err!=nil{return "",err}
	v:=e.value(id)
	if e.isString(ty){return v+".as_slice()",nil}
	if _,ok:=e.complexRustType(ty);ok{return v+".print_bytes().as_slice()",nil}
	base,err:=e.base(ty);if err!=nil{return "",err}
	if e.isInteger(ty)||base.Kind==IRTypeBasic&&(base.Basic==types.Bool||base.Basic==types.UntypedBool){
		return v+".to_string().as_bytes()",nil
	}
	if base.Kind==IRTypeBasic&&(base.Basic==types.Float32||base.Basic==types.Float64||base.Basic==types.UntypedFloat){
		// The pinned Go 1.26.3 runtime.printfloat32/64 uses
		// strconv.AppendFloat('g', -1, bits), not Rust Display
		// or older Go versions' fixed scientific diagnostic.
		if e.p==nil||e.p.StockProfile==nil||e.p.StockProfile.GoVersion!="go1.26.3"||
			e.p.StockProfile.GoOS!="linux"||e.p.StockProfile.GoArch!="amd64"{
			return "",fmt.Errorf("builtin float print requires Go 1.26.3 Linux/amd64 shortest diagnostic profile")
		}
		want,helper:="f64","shortest_f64"
		if base.Basic==types.Float32{want,helper="f32","shortest_f32"}
		actual,err:=e.rustType(ty)
		if err!=nil||actual!=want{return "",fmt.Errorf("builtin float print has unsupported checked scalar representation")}
		return "crate::go_fmt_scalar::"+helper+"(&"+v+").as_slice()",nil
	}
	if (base.Kind==IRTypeChan||base.Kind==IRTypeMap||base.Kind==IRTypeSignature)&&e.knownNilReferencePrint(id,ty){
		// Reference the actual already sampled argument even though the
		// output is statically known. Deferred print uses its cloned value.
		return "{ let _ = &"+v+"; b\"0x0\" }",nil
	}
	if base.Kind==IRTypeSlice && base.Elem!=0 && int(base.Elem)<len(e.p.Types) {
		// Go's pinned runtime.printslice prints [len/cap] and the
		// sampled data address; it does not visit the elements. Only
		// ordinary local physical scalar slices participate initially.
		if e.p.StockProfile==nil||e.p.StockProfile.GoVersion!="go1.26.3"||
			e.p.StockProfile.GoOS!="linux"||e.p.StockProfile.GoArch!="amd64"||e.p.StockProfile.GoAMD64!="v1"||
			e.sharedPointers!=nil{return "",fmt.Errorf("builtin slice print requires the checked ordinary local scalar slice diagnostic profile")}
		element:=e.p.Types[base.Elem].Go
		if element==nil{return "",fmt.Errorf("missing checked slice diagnostic element")}
		basic,ok:=types.Unalias(element).Underlying().(*types.Basic)
		if !ok{return "",fmt.Errorf("scalar print formatting not yet lowered for %s",base.Go)}
		var want string
		var width int64
		switch basic.Kind(){
		case types.Bool:want,width="bool",1
		case types.Int8:want,width="i8",1
		case types.Uint8:want,width="u8",1
		case types.Int16:want,width="i16",2
		case types.Uint16:want,width="u16",2
		case types.Int32:want,width="i32",4
		case types.Uint32:want,width="u32",4
		case types.Int,types.Int64:want,width="i64",8
		case types.Uint,types.Uint64:want,width="u64",8
		case types.Float32:want,width="f32",4
		case types.Float64:want,width="f64",8
		default:return "",fmt.Errorf("scalar print formatting not yet lowered for %s",base.Go)
		}
		layout,concrete:=concreteGoMemoryLayout(element,e.p.GoSizes)
		elemRust,elemErr:=e.rustType(base.Elem)
		rt,typeErr:=e.rustType(ty)
		memory,handled,memoryErr:=e.memoryType(ty)
		if !concrete||layout.Width!=width||elemErr!=nil||elemRust!=want||typeErr!=nil||
			memoryErr!=nil||!handled||rt!=memory||rt!="crate::go_memory::Slice<"+want+">"{
			return "",fmt.Errorf("builtin slice print has unsupported checked scalar representation")
		}
		if !e.sliceDiagnosticCapacity(id){return "",fmt.Errorf("builtin slice print requires proved equivalent descriptor capacity")}
		return v+".diagnostic_header_bytes().as_slice()",nil
	}
	if base.Kind==IRTypePointer && base.Elem!=0 && int(base.Elem)<len(e.p.Types) {
		layout,concrete:=concreteGoMemoryLayout(e.p.Types[base.Elem].Go,e.p.GoSizes)
		rt,typeErr:=e.rustType(ty)
		memory,handled,memoryErr:=e.memoryType(ty)
		// Only the actual generic owned Ptr location has a proved address.
		// Native/manual resources and zero-size Go pointees remain outside.
		if concrete&&layout.Width>0&&typeErr==nil&&memoryErr==nil&&handled&&rt==memory&&strings.HasPrefix(rt,e.pointerCarrier()+"<"){
			return v+".diagnostic_address_bytes().as_slice()",nil
		}
	}
	return "",fmt.Errorf("scalar print formatting not yet lowered for %s",base.Go)
}
func(e irRustEmitter) printCall(i IRInstr,newline bool)(string,error){
	if len(i.Results)!=0{return "",irUnsupported(i.Span,"invalid builtin print result")}
	var b strings.Builder
	b.WriteString("{ let mut output = Vec::<u8>::new();\n")
	for j,arg:=range i.Inputs{
		expr,err:=e.printOperand(arg);if err!=nil{return "",irUnsupported(i.Span,"%s",err)}
		if j!=0&&newline{b.WriteString("output.push(b' ');\n")}
		b.WriteString("output.extend_from_slice("+expr+");\n")
	}
	if newline{b.WriteString("output.push(b'\\n');\n")}
	b.WriteString("crate::typed_ir_runtime::write_bytes(&output);\n}\n")
	return b.String(),nil
}
func(e irRustEmitter) call(i IRInstr)(string,error){
	s,err:=e.symbolRow(i.Symbol)
	if i.Symbol!=0&&err!=nil{return "",err}
	if i.Symbol!=0&&s.Kind==IRSymbolBuiltin {
		switch s.Name {
		case "print","println":return e.printCall(i,s.Name=="println")
		case "panic":return e.plainStringPanicCall(i,s)
		case "min","max":return e.minMaxCall(i)
		case "complex","real","imag":return e.complexBuiltin(i,s)
		case "len":
			if len(i.Inputs)!=1||len(i.Results)!=1{return "",irUnsupported(i.Span,"invalid len call")}
			t,_:=e.valueType(i.Inputs[0]);if !e.isString(t){return "",irUnsupported(i.Span,"len of this value needs generic memory")}
			rt,err:=e.rustType(e.fn.Values[i.Results[0]].Type);if err!=nil{return "",err}
			return e.value(i.Results[0])+" = ("+e.value(i.Inputs[0])+".len() as "+rt+");\n",nil
		}
		return "",irUnsupported(i.Span,"builtin %s not yet lowered",s.Name)
	}
	if i.Symbol!=0&&s.External {
		return "",irUnsupported(i.Span,"external call %s needs a generic standard-library adapter",s.Name)
	}
	var callee string
	if i.Symbol!=0 {
		if e.p.Function(i.Symbol)==nil{return "",irUnsupported(i.Span,"call has no source IR function")}
		callee=e.symbol(i.Symbol)
	} else {
		return "",irUnsupported(i.Span,"indirect call lacks generic callable lowering")
	}
	args:=[]string{}
	for _,v:=range i.Inputs{args=append(args,e.value(v)+".clone()")}
	call:=callee+"("+strings.Join(args,", ")+")"
	switch len(i.Results){
	case 0:return "let _ = "+call+";\n",nil
	case 1:return e.value(i.Results[0])+" = "+call+";\n",nil
	default:
		var b strings.Builder
		names:=[]string{}
		for j:=range i.Results{names=append(names,fmt.Sprintf("call_result_%d",j))}
		b.WriteString("{ let "+irTuple(names)+" = "+call+";\n")
		for j,v:=range i.Results{b.WriteString(e.value(v)+" = "+names[j]+";\n")}
		return b.String()+"}\n",nil
	}
}

func(e irRustEmitter) instruction(i IRInstr)(string,error){
 if e.archiveRunnable!=nil{if code,handled,err:=e.renderArchivedRunnableStartupCall(i);handled||err!=nil{return code,err}}
	if i.Op==IRManualLocalResourceInvoke{return renderTypedIRManualLocalResourceInvoke(e,i)}
	if i.Op==IRManualInvoke{return renderTypedIRManualInvoke(e,i)}
	if i.Op==IRManualInit{return renderTypedIRManualInit(e,i)}
	if i.Op==IRDefer{return e.normalDeferredCall(i)}
	if code,handled,err:=e.fmtRecovery.instruction(e,i);handled||err!=nil{return code,err}
	if code,handled,err:=e.recoverInstruction(i);handled||err!=nil{return code,err}
	if e.focusedLocalFragment!=nil{
		code,handled,err:=e.focusedLocalFragment.instruction(e,i);if err!=nil{return "",irUnsupported(i.Span,"%s",err)};if handled{return code+"\n",nil}
	}
	if e.focusedEndianAppend!=nil{
		code,handled,err:=e.focusedEndianAppend.instruction(e,i);if err!=nil{return "",irUnsupported(i.Span,"%s",err)};if handled{return code+"\n",nil}
	}
	if e.focusedEndianRead!=nil{
		code,handled,err:=e.focusedEndianRead.instruction(e,i);if err!=nil{return "",irUnsupported(i.Span,"%s",err)};if handled{return code+"\n",nil}
	}
	if e.focusedScalarStock!=nil{
		code,handled,err:=e.focusedScalarStock.instruction(e,i);if err!=nil{return "",irUnsupported(i.Span,"%s",err)};if handled{return code+"\n",nil}
	}
	if e.focusedFunctionClosure!=nil{
		code,handled,err:=e.focusedFunctionClosure.instruction(e,i);if err!=nil{return "",irUnsupported(i.Span,"%s",err)};if handled{return code+"\n",nil}
	}
	if e.focusedMethodBinarySearch!=nil{
		code,handled,err:=e.focusedMethodBinarySearch.instruction(e,i);if err!=nil{return "",irUnsupported(i.Span,"%s",err)};if handled{return code+"\n",nil}
	}
	if e.focusedRootCutFragment!=nil{
		code,handled,err:=e.focusedRootCutFragment.instruction(e,i);if err!=nil{return "",irUnsupported(i.Span,"%s",err)};if handled{return code+"\n",nil}
	}
	for _,lower:=range []func(IRInstr)(string,bool,error){e.dependencyCapsuleInstruction,e.externalManualInstruction,e.stockInstruction,e.testingInstruction,e.interfaceInstruction,e.callableInstruction,e.memoryInstruction}{
		code,handled,err:=lower(i);if err!=nil{return "",irUnsupported(i.Span,"%s",err)};if handled{return code+"\n",nil}
	}
	value:=func(n int)string{return e.value(i.Inputs[n])}
	result:=func(n int)string{return e.value(i.Results[n])}
	single:=func(expr string)(string,error){
		if len(i.Results)!=1{return "",irUnsupported(i.Span,"operation %d requires one result",i.Op)}
		name:=result(0)
		baseline:=name+" = "+expr+";\n"
		if e.readableSSA!=nil{e.readableSSA.observeSingle(e.fn,e.block,e.instructionIndex,i,name,expr,baseline)}
		return baseline,nil
	}
	switch i.Op{
	case IRConst:
		if len(i.Results)!=1{return "",irUnsupported(i.Span,"constant result count")}
		t,err:=e.valueType(i.Results[0]);if err!=nil{return "",err}
		x,err:=e.constantExpr(t,i.Constant);if err!=nil{return "",irUnsupported(i.Span,"%s",err)}
		return single(x)
	case IRDeclare,IRZero:
		if len(i.Places)==1{
			place,err:=e.place(i.Places[0]);if err!=nil{return "",err}
			z,err:=e.zero(place.Type);if err!=nil{return "",irUnsupported(i.Span,"%s",err)}
			return e.store(i.Places[0],z)
		}
		if i.Symbol!=0{
			s,err:=e.symbolRow(i.Symbol);if err!=nil{return "",err}
			z,err:=e.zero(s.Type);if err!=nil{return "",irUnsupported(i.Span,"%s",err)}
			if s.Global{return e.symbol(s.ID)+".with(|v| v.store("+z+"));\n",nil}
			name:=e.local(s.ID)
			baseline:=name+" = "+z+";\n"
			if i.Op==IRDeclare&&e.readableSlots!=nil{e.readableSlots.observe(e.fn,e.block,e.instructionIndex,i,name,z,baseline)}
			return baseline,nil
		}
		if len(i.Results)==1{t,_:=e.valueType(i.Results[0]);z,err:=e.zero(t);if err!=nil{return "",err};return single(z)}
		return "",irUnsupported(i.Span,"zero/declare requires typed storage or value")
	case IRLoad:
		if len(i.Places)!=1{return "",irUnsupported(i.Span,"load place count")}
		x,err:=e.load(i.Places[0]);if err!=nil{return "",err}
		return single(x)
	case IRStore:
		if len(i.Places)!=len(i.Inputs){return "",irUnsupported(i.Span,"store places/values mismatch")}
		var b strings.Builder
		for j,p:=range i.Places{x,err:=e.store(p,value(j)+".clone()");if err!=nil{return "",err};b.WriteString(x)}
		return b.String(),nil
	case IRUnary:
		if len(i.Inputs)!=1{return "",irUnsupported(i.Span,"unary operand count")}
		t,err:=e.valueType(i.Inputs[0]);if err!=nil{return "",err};x,err:=e.unary(i.Token,t,value(0));if err!=nil{return "",irUnsupported(i.Span,"%s",err)};return single(x)
	case IRBinary:
		if len(i.Inputs)!=2{return "",irUnsupported(i.Span,"binary operand count")}
		x,err:=e.binary(i.Token,i.Inputs[0],i.Inputs[1]);if err!=nil{return "",irUnsupported(i.Span,"%s",err)};return single(x)
	case IRConvert:
		if len(i.Inputs)!=1||len(i.Results)!=1{return "",irUnsupported(i.Span,"conversion operands/results")}
		from,err:=e.valueType(i.Inputs[0]);if err!=nil{return "",err};to,err:=e.valueType(i.Results[0]);if err!=nil{return "",err}
		if code,handled,err:=e.complexConvert(i,from,to,value(0));handled||err!=nil{if err!=nil{return "",irUnsupported(i.Span,"%s",err)};return single(code)}
		x,err:=e.convert(from,to,value(0));if err!=nil{return "",irUnsupported(i.Span,"%s",err)};return single(x)
	case IRFuncRef:
		return "",irUnsupported(i.Span,"function source lacks generic callable lowering")
	case IRCall:return e.call(i)
	case IRTuple:
		v:=[]string{};for _,x:=range i.Inputs{v=append(v,e.value(x)+".clone()")}
		return single(irTuple(v))
	case IRExtract:
		if len(i.Inputs)!=1||i.Index<0{return "",irUnsupported(i.Span,"tuple extraction")}
		return single(fmt.Sprintf("%s.%d.clone()",value(0),i.Index))
	case IRLen:
		if len(i.Inputs)!=1||len(i.Results)!=1{return "",irUnsupported(i.Span,"len arguments")}
		ty,_:=e.valueType(i.Inputs[0]);if !e.isString(ty){return "",irUnsupported(i.Span,"len needs aggregate memory")}
		rt,err:=e.rustType(e.fn.Values[i.Results[0]].Type);if err!=nil{return "",err}
		return single("("+value(0)+".len() as "+rt+")")
	}
	return "",irUnsupported(i.Span,"semantic IR operation %d not yet lowered",i.Op)
}

func(e irRustEmitter) terminator(t IRTerminator)(string,error){
	valid:=func(id IRBlockID)bool{return id!=0&&int(id)<len(e.fn.Blocks)}
	switch t.Kind{
	case IRJump:
		if len(t.Targets)!=1||!valid(t.Targets[0]){return "",irUnsupported(t.Span,"invalid jump")}
		return fmt.Sprintf("pc = %d;\n",t.Targets[0]),nil
	case IRBranch:
		if len(t.Inputs)!=1||len(t.Targets)!=2||!valid(t.Targets[0])||!valid(t.Targets[1]){return "",irUnsupported(t.Span,"invalid branch")}
		return fmt.Sprintf("pc = if %s { %d } else { %d };\n",e.value(t.Inputs[0]),t.Targets[0],t.Targets[1]),nil
	case IRReturn:
		var values []string
		if t.UseResultSlots {
			if len(t.Inputs)!=0||len(e.fn.Results)==0||!e.functionNamedResults(){return "",irUnsupported(t.Span,"invalid named result return")}
			// with_defers returns normally only after actual sampled LIFO.
			// The enclosing function then reads its original result places.
			if e.functionHasDefer(){return "return ();\n",nil}
			return "return "+e.namedResultExpression()+";\n",nil
		}
		if len(t.Inputs)!=len(e.fn.Results){return "",irUnsupported(t.Span,"return/result arity mismatch")}
		for _,x:=range t.Inputs{values=append(values,e.value(x)+".clone()")}
		// When wrapped, this returns the staged tuple to with_defers;
		// that owner executes actual LIFO before exposing the value.
		return "return "+irResultType(values)+";\n",nil
	case IRUnreachable:return "unreachable!(\"unreachable Go IR block\");\n",nil
	}
	return "",irUnsupported(t.Span,"missing block terminator")
}

func(e irRustEmitter) function(fn *IRFunction)(string,error){
	return e.functionWithManualInitEmission(fn,nil)
}

func(e irRustEmitter) functionWithManualInitEmission(fn *IRFunction,capture *typedIRManualInitEmission)(string,error){
	return e.functionWithEmissions(fn,capture,nil)
}

func(e irRustEmitter) functionWithEmissions(fn *IRFunction,capture *typedIRManualInitEmission,external *typedIRExternalCallEmission)(string,error){
	return e.functionWithCapsuleEmissions(fn,capture,external,nil)
}

func(e irRustEmitter) functionWithCapsuleEmissions(fn *IRFunction,capture *typedIRManualInitEmission,external *typedIRExternalCallEmission,capsule *typedIRDependencyCapsuleCallEmission)(string,error){
	if e.recoverInterfaceEmission!=nil{return "",fmt.Errorf("different nested finite interface recovery emission")}
	e.fn=fn
	e.plainScalarSlots=prepareTypedIRPlainScalarSlots(e)
	e.plainByteHeaderSlots=prepareTypedIRPlainByteHeaderSlots(e)
	if e.privateCallableLocals!=nil&&len(e.privateCallableLocals.frames[fn])!=0{
		if capture!=nil||external!=nil||capsule!=nil{return "",fmt.Errorf("private callable local with another function emission owner")}
		if err:=e.privateCallableLocals.recheckFrame(e);err!=nil{return "",err}
	}
	var err error
	e.recoverInterfaceEmission,err=beginTypedIRRecoverInterfaceEmission(e.p,e.interfaces,e.recoverPlan,fn,e.recoverInterfaceBuilds)
	if err!=nil{return "",err}
	e.readableSSA=nil
	e.readableSlots=nil
	if e.readableLocals {
		if e.localTemplate!=nil||capture!=nil||external!=nil||capsule!=nil||e.archiveLibrary!=nil||e.archiveRunnable!=nil||
			e.privateAppend!=nil||e.privateAppendPhases!=nil||e.ordinaryResource!=nil{
			return "",fmt.Errorf("readable local template cannot own a physical or manual emission")
		}
		set,err:=e.readableStatics.forFunction(e.p,fn);if err!=nil{return "",err}
		e.localTemplate=&typedIRReadableLocalTemplate{owner:fn,staticNames:set.names}
	}
	if external!=nil&&(external.function!=fn||external.provider==nil||e.p.externalManualProvider!=external.provider||
		external.file!=fn.File||external.rustSymbol!=e.unqualified(fn.Symbol)||external.functionStart<0){
		return "",fmt.Errorf("different actual external manual caller emission")
	}
	if capture!=nil{
		if capture.owner==nil||capture.owner.function!=fn||
			e.p.manualInitializerOwners[fn.Symbol]!=capture.owner||!fn.InitOwner||fn.Entry!=1||len(fn.Blocks)!=2||
			len(capture.boundaries)!=0||capture.functionStart<0{return "",fmt.Errorf("different actual initializer emission owner")}
	}
	if capture!=nil&&external!=nil{
		if e.p.manualPlan==nil||e.p.externalValueStartup==nil||capture.file!=external.file||
			capture.file!=fn.File||capture.functionStart!=external.functionStart||
			capture.owner.bindings!=external.provider.bindings{
			return "",fmt.Errorf("different actual combined initializer/caller emission")
		}
	}
	if capsule!=nil{
		if external!=nil||capsule.program==nil||capsule.program!=e.p.dependencyCapsuleProgram||capsule.function!=fn||
			capsule.file!=fn.File||capsule.rustSymbol!=e.unqualified(fn.Symbol)||capsule.functionStart<0||
			(capture!=nil&&(capture.file!=capsule.file||capture.functionStart!=capsule.functionStart||
				capture.owner.bindings!=capsule.program.bindings)){
			return "",fmt.Errorf("different actual fixed dependency capsule caller emission")
		}
	}
	if capture==nil&&external==nil&&capsule==nil {
		if actions:=planTypedIRInitializerActions(e,fn);actions!=nil {
			if e.privateCallableLocals!=nil&&len(e.privateCallableLocals.frames[fn])!=0{return "",fmt.Errorf("private callable local with initializer action owner")}
			raw,err:=renderTypedIRInitializerActions(e,actions)
			if err!=nil{return "",err}
			return e.finishOrdinaryFunctionEmission(fn,raw)
		}
	}
	var ownedString *typedIRLastUseStringEmission
	if capture==nil&&external==nil&&capsule==nil{ownedString=prepareTypedIRLastUseStringEmission(e)}
	var scalarPrintf *typedIRDirectUnsignedPrintfFrame
	if capture==nil&&external==nil&&capsule==nil{scalarPrintf,err=e.directUnsignedPrintf.prepareFrame(e,ownedString);if err!=nil{return "",err}}
	var callerRelay *typedIRCallerStringRelayEmission
	if capture==nil&&external==nil&&capsule==nil{callerRelay=prepareTypedIRCallerStringRelayEmission(e,ownedString);if !callerRelay.disjointPrintf(scalarPrintf){callerRelay=nil}}
	var nativeIndexedString *typedIRNativeIndexedStringEmission
	if capture==nil&&external==nil&&capsule==nil{nativeIndexedString=prepareTypedIRNativeIndexedStringEmission(e,ownedString,callerRelay,scalarPrintf)}
	var b strings.Builder
	params,seen,err:=e.callableCaptureParams(fn)
	if err!=nil{return "",err}
	if seen==nil{seen=map[IRSymbolID]bool{}}
	args:=append([]IRSymbolID(nil),fn.Params...)
	if fn.Receiver!=0{args=append([]IRSymbolID{fn.Receiver},args...)}
	for _,id:=range args{
		s,err:=e.symbolRow(id);if err!=nil{return "",err}
		rt,err:=e.rustType(s.Type);if err!=nil{return "",irUnsupported(s.Span,"%s",err)}
		params=append(params,"mut "+e.local(id)+": "+rt);seen[id]=true
	}
	if e.focusedEndianRead!=nil{
		param,err:=e.focusedEndianRead.parameter(e.p,fn);if err!=nil{return "",err};params=append(params,param)
	}
	if e.recoverPlan.directContext(fn){params=append(params,"go_recovery: &mut crate::go_recover::RecoverySlot")}
	rets:=[]string{}
	for _,id:=range fn.Results{
		s,err:=e.symbolRow(id);if err!=nil{return "",err}
		rt,err:=e.rustType(s.Type);if err!=nil{return "",irUnsupported(s.Span,"%s",err)};rets=append(rets,rt)
	}
	generic:=""
	if e.focusedRootCutFragment!=nil{
		if !e.focusedRootCutFragment.matches(e){return "",fmt.Errorf("different actual private root-cut rendering signature")}
		generic="<Cut: crate::go_root_cut_abi::RootCuts>"
	}
	fmt.Fprintf(&b,"pub fn %s%s(%s) -> %s {\n",e.unqualified(fn.Symbol),generic,strings.Join(params,", "),irResultType(rets))
	if capture==nil&&external==nil&&capsule==nil{b.WriteString(e.byteRegion.dispatch(e,fn,params,rets,generic))}
	for _,id:=range args{
		// The ordinary non-Place branch would discard the argument text.
		// Do not issue a symbolic occurrence for a non-emitted expression.
		if e.localTemplate!=nil&&!e.memoryUsesPlaces(){continue}
		if e.readonlyPointerFormals.raw(e,id)!=nil{
			if e.readonlyPointerFormals.formal(e,id)==nil{return "",fmt.Errorf("different sealed readonly pointer formal identity")}
			fmt.Fprintf(&b,"let mut %s = %s;\n",e.local(id),e.local(id));continue
		}
		init,handled,err:=e.memorySlotInit(id,e.local(id));if err!=nil{return "",err}
		if handled{fmt.Fprintf(&b,"let mut %s = %s;\n",e.local(id),init)}
	}
	// Checked structured admission changes presentation only, using
	// the actual ordinary body and return renderer below. The proved
	// region stream is exclusive to the combined readable layout.
	structured:=!e.atomicInt32Owner().ownsFrame(fn)&&e.readableLocals&&e.p.readableModulePlan!=nil&&e.sharedPointers==nil&&e.recoverPlan==nil&&e.fmtRecovery==nil&&
		e.negativeShift==nil&&!e.functionHasDefer()&&capture==nil&&external==nil&&capsule==nil&&e.archiveLibrary==nil&&
		e.archiveRunnable==nil&&e.privateAppend==nil&&e.privateAppendPhases==nil&&e.ordinaryResource==nil
	var regions *typedIRReadableRegionPlan
	if structured{
		if !e.memoryUsesPlaces(){
			regions=typedIRReadableRegions(e.p,fn,e.p.readableModulePlan)
			e.readableSSA=planTypedIRReadableSSA(e.p,fn,regions)
			e.readableSlots=planTypedIRReadableLocalSlots(e.p,fn,e.p.readableModulePlan,regions)
		}else if origin:=fn.readableGlobalOrigin;origin!=nil&&origin.pointer{
			// Only the exact validated fresh local pointer region
			// may change memory control presentation. Keep the entire
			// ordinary memory prelude and every value/local slot;
			// no lexical SSA or local declaration relocation here.
			candidate:=typedIRReadableRegions(e.p,fn,e.p.readableModulePlan)
			if candidate!=nil&&candidate.program==e.p&&candidate.owner==fn&&candidate.moduleOwner==e.p.readableModulePlan&&
				candidate.pointer!=nil&&candidate.pointer.identityValid(e.p,fn,e.p.readableModulePlan){
				regions=candidate
			}
		}
	}
	localPreludeStart:=b.Len()
	var localPrelude []typedIRReadableLocalPreludeRow
	for _,id:=range append(append([]IRSymbolID(nil),fn.Results...),fn.Locals...){
		if seen[id]{continue};seen[id]=true
		s,err:=e.symbolRow(id);if err!=nil{return "",err}
		if s.Global{return "",irUnsupported(s.Span,"global in local declaration table")}
		local:=e;local.parentHeader=e.sharedPointers.headers().slot(id)
        if e.sharedPointers!=nil&&e.sharedPointers.region.slot(fn,id){local=local.parentOrdinaryRegion()}
		rt,err:=local.rustType(s.Type);if err!=nil{return "",irUnsupported(s.Span,"%s",err)}
		z,err:=local.zero(s.Type);if err!=nil{return "",irUnsupported(s.Span,"%s",err)}
		init,handled,err:=local.memorySlotInit(id,z);if err!=nil{return "",err}
		if e.readableSlots!=nil&&!handled&&e.readableSlots.prepare(id,rt,z){
			// Do not issue a template occurrence for a potentially removed row.
			localPrelude=append(localPrelude,typedIRReadableLocalPreludeRow{id:id})
			continue
		}
		var row string
		if handled{row=fmt.Sprintf("let mut %s: %s<%s> = %s;\n",e.local(id),local.slotCarrier(id),rt,init)}else{row=fmt.Sprintf("let mut %s: %s = %s;\n",e.local(id),rt,z)}
		if e.readableSlots!=nil{localPrelude=append(localPrelude,typedIRReadableLocalPreludeRow{id:id,text:row})}else{b.WriteString(row)}
	}
	preludeStart:=b.Len()
	var valuePrelude []string
	if e.readableSSA!=nil{valuePrelude=make([]string,len(fn.Values))}
	for _,v:=range fn.Values[1:]{
		if e.interfaces!=nil&&e.interfaces.processStreams.ownsValue(fn,v.ID){fmt.Fprintf(&b,"let mut %s: Option<crate::go_process_stream::InheritedStream> = None;\n",e.value(v.ID));continue}
		if e.atomicInt32Owner().globalValue(fn,v.ID){fmt.Fprintf(&b,"let mut %s: Option<&'static std::sync::atomic::AtomicI32> = None;\n",e.value(v.ID));continue}
        if e.recoverPlan.literalValue(fn,v.ID){fmt.Fprintf(&b,"let mut %s: crate::go_recover::RecoveryLiteral = crate::go_recover::RecoveryLiteral::default();\n",e.value(v.ID));continue}
		local:=e;local.parentHeader=e.sharedPointers.headers().value(fn,v.ID)
        if e.sharedPointers!=nil&&e.sharedPointers.region.value(fn,v.ID){local=local.parentOrdinaryRegion()}
		rt,err:=local.rustType(v.Type);if err!=nil{return "",irUnsupported(v.Span,"%s",err)}
		z,err:=local.zero(v.Type);if err!=nil{return "",irUnsupported(v.Span,"%s",err)}
		if e.readableSSA!=nil{
			e.readableSSA.prepare(v.ID,rt)
			valuePrelude[v.ID]=fmt.Sprintf("let mut %s: %s = %s;\n",e.value(v.ID),rt,z)
		}else{row:=fmt.Sprintf("let mut %s: %s = %s;\n",e.value(v.ID),rt,z);if err:=scalarPrintf.recordPrelude(local,v.ID,b.Len(),row);err!=nil{return "",err};b.WriteString(row)}
	}
	if fn.Entry==0||int(fn.Entry)>=len(fn.Blocks){return "",fmt.Errorf("invalid IR entry")}
	dispatch:=regions==nil
	if e.functionHasDefer(){
		if !e.functionNamedResults(){b.WriteString("return ")}
		if e.recoverPlan!=nil{
			b.WriteString("crate::go_recover::with_recover_defers(|go_deferred| {\n")
		}else if fn.RangeDeferOwner==fn.Symbol{
			b.WriteString("crate::typed_ir_goexit::with_owned_defers(|go_deferred| {\n")
		}else{
			b.WriteString("crate::typed_ir_goexit::with_defers(|go_deferred| {\n")
		}
	}
	if dispatch{fmt.Fprintf(&b,"let mut pc: u32 = %d;\nloop {\nmatch pc {\n",fn.Entry)}
	count:=len(fn.Blocks)-1
	if regions!=nil{count=len(regions.events)}
	for position:=0;position<count;position++{
		var block IRBlock
		if regions==nil{
			block=fn.Blocks[position+1]
			fmt.Fprintf(&b,"%d => {\n",block.ID)
		}else{
			event:=regions.events[position]
			switch event.kind{
			case typedIRReadableRegionBlock:block=fn.Blocks[event.block]
			case typedIRReadableRegionIf:
				fmt.Fprintf(&b,"if %s {\n",e.value(fn.Blocks[event.block].Term.Inputs[0]));continue
			case typedIRReadableRegionElse:b.WriteString("} else {\n");continue
			case typedIRReadableRegionEnd:b.WriteString("}\n");continue
			case typedIRReadableRegionLoop:
				if event.label!=0{fmt.Fprintf(&b,"'rg_loop_%d: loop {\n",event.label)}else{b.WriteString("loop {\n")};continue
			case typedIRReadableRegionLoopEnd:b.WriteString("}\n");continue
			case typedIRReadableRegionContinue:b.WriteString("continue;\n");continue
			case typedIRReadableRegionBreak:
				if event.label!=0{fmt.Fprintf(&b,"break 'rg_loop_%d;\n",event.label)}else{b.WriteString("break;\n")};continue
			case typedIRReadableRegionBody:fmt.Fprintf(&b,"'rg_body_%d: {\n",event.block);continue
			case typedIRReadableRegionBodyEnd:b.WriteString("}\n");continue
			case typedIRReadableRegionBodyExit:fmt.Fprintf(&b,"break 'rg_body_%d;\n",event.label);continue
			default:return "",fmt.Errorf("invalid checked readable region event")
			}
		}
		if capture!=nil{
			if block.ID!=fn.Entry||len(capture.boundaries)!=0{return "",fmt.Errorf("different actual initializer emitted entry block")}
			capture.boundaries=append(capture.boundaries,capture.functionStart+b.Len())
		}
		for index,i:=range block.Instrs{
			start:=b.Len()
			e.block,e.instructionIndex=block.ID,index
			if e.readableSSA!=nil{e.readableSSA.begin(fn,block.ID,index,i)}
			if e.readableSlots!=nil{e.readableSlots.begin(fn,block.ID,index,i)}
			local:=e;local.parentHeader=e.sharedPointers.headers().site(fn,block.ID,index,i.Op)
            if e.sharedPointers!=nil&&e.sharedPointers.region.at(fn,block.ID,index,i){local=local.parentOrdinaryRegion()}
			if e.p.boundedSpreadAppend!=nil{local.boundedAppendBlock,local.boundedAppendIndex,local.boundedAppendSite=block.ID,index,true}
			x,err:=local.instruction(i);if err!=nil{
                if e.archiveLibrary!=nil{
                    path:="";if i.Span.File!=0&&int(i.Span.File)<len(e.p.Files){path=e.p.Files[i.Span.File].Path}
                    return "",fmt.Errorf("actual private library instruction %s:%d..%d instance %d block %d instruction %d op %d: %w",path,i.Span.Start,i.Span.End,fn.Instance,block.ID,index,i.Op,err)
                }
                return "",err
            }
			if e.readableSSA!=nil{x=e.readableSSA.finish(fn,block.ID,index,i,x)}
			if e.readableSlots!=nil{x=e.readableSlots.finish(fn,block.ID,index,i,x)}
			x,err=e.freshGrowth.row(local,i,start,x,capture!=nil||external!=nil||capsule!=nil||ownedString!=nil||callerRelay!=nil||scalarPrintf!=nil||nativeIndexedString!=nil);if err!=nil{return "",err}
			if err:=ownedString.record(local,i,start,x);err!=nil{return "",err}
			if err:=callerRelay.record(local,i,start,x);err!=nil{return "",err}
			if err:=scalarPrintf.record(local,i,start,x);err!=nil{return "",err}
			if err:=nativeIndexedString.record(local,i,start,x);err!=nil{return "",err}
			if err:=e.projectedArrayReads.record(local,block.ID,index,i,start,x);err!=nil{return "",err}
			if err:=e.identityPaths.record(local,block.ID,index,i,start,x);err!=nil{return "",err}
			b.WriteString(x)
			if e.privateAppend!=nil{
				if err:=e.privateAppend.record(e,block.ID,index,i,start,x);err!=nil{return "",err}
			}
			if e.ordinaryResource!=nil{if err:=e.ordinaryResource.record(e,block.ID,index,i,start,x);err!=nil{return "",err}}
			if e.privateAppendPhases!=nil{
				if err:=e.privateAppendPhases.record(e,block.ID,index,i,start,x);err!=nil{return "",err}
			}
			if capture!=nil{capture.boundaries=append(capture.boundaries,capture.functionStart+b.Len())}
			if external!=nil{if err:=external.record(e,block.ID,index,i,start,x);err!=nil{return "",err}}
			if capsule!=nil{if err:=capsule.record(e,block.ID,index,i,start,x);err!=nil{return "",err}}
		}
		// The exact proved branch/jump become the surrounding structured
		// Rust syntax. Every return still uses the original terminator.
		if regions!=nil&&block.Term.Kind!=IRReturn{continue}
		termStart:=b.Len()
		x,err:=e.terminator(block.Term);if err!=nil{
            if e.archiveLibrary!=nil{
                span:=block.Term.Span;path:="";if span.File!=0&&int(span.File)<len(e.p.Files){path=e.p.Files[span.File].Path}
                return "",fmt.Errorf("actual private library terminator %s:%d..%d instance %d block %d: %w",path,span.Start,span.End,fn.Instance,block.ID,err)
            }
            return "",err
        }
		if dispatch&&regions==nil&&capture==nil&&external==nil&&capsule==nil{
			local:=e;local.block,local.instructionIndex=block.ID,len(block.Instrs)
			x,err=e.byteSkip.term(local,fn,block.ID,block.Term,x);if err!=nil{return "",err}
			x,err=e.byteCapture.term(local,fn,block.ID,block.Term,x);if err!=nil{return "",err}
		}
		b.WriteString(x)
		if capsule!=nil&&capsule.program.carrierPhysical!=nil{
			if err:=capsule.program.carrierPhysical.record(capsule,e,block.ID,len(block.Instrs),block.Term.Span,true,termStart,x);err!=nil{return "",err}
		}
		if dispatch{b.WriteString("}\n")}
	}
	if dispatch{b.WriteString("_ => unreachable!(\"invalid Go IR program counter\"),\n}\n}\n")}
	if e.functionHasDefer(){
		b.WriteString("});\n")
		if e.functionNamedResults(){b.WriteString("return "+e.namedResultExpression()+";\n")}
	}
	b.WriteString("}\n")
	if capture!=nil{
		if len(capture.boundaries)!=len(fn.Blocks[fn.Entry].Instrs)+1{return "",fmt.Errorf("incomplete actual initializer instruction emission")}
		capture.functionEnd=capture.functionStart+b.Len()
	}
	raw:=b.String()
	if e.readableSSA!=nil{
		var err error
		raw,err=e.readableSSA.assemble(raw,preludeStart,valuePrelude)
		if err!=nil{return "",err}
	}
	if e.readableSlots!=nil{
		var err error
		raw,err=e.readableSlots.assemble(raw,localPreludeStart,localPrelude,e.local)
		if err!=nil{return "",err}
	}
	raw,err=ownedString.finish(e,raw);if err!=nil{return "",err}
	raw,err=callerRelay.finishWithPrintf(e,scalarPrintf,raw);if err!=nil{return "",err}
	raw,err=nativeIndexedString.finish(e,raw);if err!=nil{return "",err}
	return e.finishOrdinaryFunctionEmission(fn,raw)
}

func(e irRustEmitter) finishOrdinaryFunctionEmission(fn *IRFunction,raw string)(string,error){
	if e.localTemplate!=nil{
		var err error
		raw,err=e.localTemplate.finish(e.p,fn,raw);if err!=nil{return raw,err}
	}
	if !e.recoverInterfaceEmission.finish(e.p,e.interfaces,e.recoverPlan,fn){return "",fmt.Errorf("different completed finite interface recovery emission snapshot")}
	return raw,nil
}

const typedIRRustRuntime = `
// Generic baseline output operations. Go strings are raw bytes; no
// lossy Unicode conversion is permitted.
pub(crate) fn write_bytes(bytes: &[u8]) {
    use std::io::{self, Write};
    let mut w = io::stderr().lock();
    let _ = w.write_all(bytes);
    let _ = w.flush();
}
`

func emitTypedIR(p *IRProgram,interfaces *typedIRInterfacePlanner,maps ...*typedIRRustSourceMapCapture)error{
	return emitTypedIRWithDiagnostics(p,interfaces,nil,maps...)
}

func emitTypedIRWithDiagnostics(p *IRProgram,interfaces *typedIRInterfacePlanner,diagnostics *typedIRDiagnosticTxn,maps ...*typedIRRustSourceMapCapture)error{
    return emitTypedIRWithInitializedLibrary(p,interfaces,diagnostics,nil,maps...)
}

func emitTypedIRInitializedLibrary(p *IRProgram,interfaces *typedIRInterfacePlanner,library *typedIRInitializedLibraryPlan)error{
    if library==nil{return fmt.Errorf("missing explicit initialized library selection")}
    return emitTypedIRWithInitializedLibrary(p,interfaces,nil,library)
}

func emitTypedIRWithInitializedLibrary(p *IRProgram,interfaces *typedIRInterfacePlanner,diagnostics *typedIRDiagnosticTxn,library *typedIRInitializedLibraryPlan,maps ...*typedIRRustSourceMapCapture)error{
	if p==nil||p.Compiler==nil{return fmt.Errorf("missing typed IR source")}
	if p.exampleSourceProofMode||p.exampleSourceRoot!=nil{
		if p.exampleCapture==nil||diagnostics!=nil||library!=nil||len(maps)!=0{return fmt.Errorf("private Example source proof cannot emit ordinary Rust")}
		if err:=p.exampleCapture.start(p,interfaces);err!=nil{return err}
	}else if p.exampleCapture!=nil{return fmt.Errorf("unexpected private Example capture")}

	if p.Compiler.typedIRReadableLocals && (diagnostics!=nil||library!=nil||len(maps)!=0||p.Entry==0||len(p.TestRoots)!=0||p.archiveSource!=nil||
		p.manualPlan!=nil||p.manualOrdinaryResources!=nil||p.ownedV7!=nil||p.externalPlan!=nil||p.dependencyCapsuleInput!=nil||
		p.selectedSourceDispositions!=nil||p.privateBoundedValueAppend!=nil||p.privateBoundedValueAppendPhases!=nil||p.boundedSpreadAppend!=nil||p.Compiler.heapClasses!=""){
		return fmt.Errorf("readable-locals cannot own a manual, archived, library, test, append or diagnostic emission")
	}
	if p.readableModulePlan!=nil{return fmt.Errorf("unexpected active readable module emission")}
	var readableModules *typedIRReadableModuleEmission
	if p.Compiler.typedIRReadableModules{
		if diagnostics!=nil||library!=nil||len(maps)!=0||p.Entry==0||len(p.TestRoots)!=0||p.archiveSource!=nil||
			p.manualPlan!=nil||p.manualOrdinaryResources!=nil||p.ownedV7!=nil||p.externalPlan!=nil||p.dependencyCapsuleInput!=nil||
			p.selectedSourceDispositions!=nil||p.privateBoundedValueAppend!=nil||p.privateBoundedValueAppendPhases!=nil||p.boundedSpreadAppend!=nil||p.Compiler.heapClasses!=""{
			return fmt.Errorf("readable-modules cannot own a manual, archived, library, test, append or diagnostic emission")
		}
		if interfaces==nil||interfaces.familyBindings==nil{return fmt.Errorf("missing actual bound readable module instance graph")}
		var err error
		readableModules,err=newTypedIRReadableModuleEmission(p,interfaces.familyBindings);if err!=nil{return err}
		// Stock/startup emitters may construct fresh irRustEmitter values
		// sharing this program. Install one plan for the entire actual
		// ordinary emission, and never leak it to another emission.
		p.readableModulePlan=readableModules.plan
		defer func(){p.readableModulePlan=nil}()
	}
 if p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil{return fmt.Errorf("disposable archived source/terminal/startup observation cannot emit ordinary Rust")}
	if interfaces==nil{return fmt.Errorf("missing bound typed interface graph")}
    if library!=nil{
        if diagnostics!=nil||len(maps)!=0{return fmt.Errorf("initialized library has a separate explicit ordinary emission route")}
        if err:=library.recheck(p,interfaces);err!=nil{return err}
    }
	var sourceMap *typedIRRustSourceMapCapture
	if len(maps)>1{return fmt.Errorf("multiple Rust source-map captures")}
	if len(maps)==1{
		sourceMap=maps[0]
		if sourceMap!=nil&&(sourceMap.p!=p||sourceMap.finished){return fmt.Errorf("different actual Rust source-map program")}
	}
	if p.manualPlan!=nil&&len(p.manualPlan.omissions)!=0{
		if p.manualUnsafeRegions==nil||p.manualUnsafeRegions.program!=p||p.manualUnsafeRegions.planner!=interfaces{return fmt.Errorf("missing final explicit manual unsafe source disposition")}
		if err:=p.manualUnsafeRegions.revalidate();err!=nil{return err}
	}else if p.manualUnsafeRegions!=nil{return fmt.Errorf("unexpected manual unsafe source disposition")}
	for _,owner:=range p.manualInitializerOwners{
		if owner==nil{return fmt.Errorf("missing actual manual initializer emission owner")}
		owner.emission=nil
	}
	if p.externalPlan!=nil{
		if err:=p.verifyExternalManualProgram();err!=nil{return err}
		p.externalManualEmissions=make(map[typedIRExternalEmissionKey]typedIRExternalEmittedSite)
	}
	if p.StockProfile!=nil&&(interfaces.stock==nil||!interfaces.stock.matches(p,interfaces)){
		return fmt.Errorf("missing bound typed stock provider transaction")
	}
	if interfaces.stock!=nil&&len(interfaces.stock.initializationActions())!=0&&p.Entry==0&&len(p.TestRoots)==0&&library==nil{
		// The only additional entry is the explicit sealed private
		// Example harness, with its actual validated registered iter action.
		if !p.exampleSourceProofMode||p.exampleCapture==nil||p.exampleCapture.iter==nil||
			!p.exampleCapture.started||p.exampleCapture.finished{
			return fmt.Errorf("prepared stock initialization requires an actual command or test entry")
		}
		if err:=p.exampleCapture.recheck(p,interfaces);err!=nil{return err}
	}
	if p.boundedSpreadAppend!=nil{
		if p.boundedSpreadAppend.program!=p||p.boundedSpreadAppend.planner!=interfaces||p.Compiler.heapClasses!=""||len(p.boundedSpreadAppend.sites)==0{return fmt.Errorf("missing exact explicit bounded append emission owner")}
		if err:=p.boundedSpreadAppend.revalidate();err!=nil{return err}
	}
	if err:=p.beginDependencyCapsuleEmission(interfaces);err!=nil{return err}
	privateAppend,err:=newTypedIRPrivateBoundedValueAppendPhysical(p,interfaces)
	if err!=nil{return err}
	privateAppendPhases,err:=newTypedIRPrivateBoundedValueAppendPhasesPhysical(p,interfaces)
	if err!=nil{return err}
	sharedPointers,err:=prepareTypedIRSharedPointers(p,interfaces);if err!=nil{return err}
	frozenArrays:=prepareTypedIRFrozenArrays(p,interfaces,sharedPointers)
	sharedScalarArrays:=prepareTypedIRSharedScalarArrays(p,interfaces,sharedPointers,frozenArrays)
	var complexFmtBoxes,complexPlainFmtBoxes typedIRComplexFmtBoxes
	complexScalars,err:=prepareTypedIRComplexScalarsWithFmtBoxes(p,sharedPointers,frozenArrays,interfaces,&complexFmtBoxes,&complexPlainFmtBoxes);if err!=nil{return err}
	recursiveSlices,err:=prepareTypedIRRecursiveSlicesWithInterfaces(p,sharedPointers,interfaces,interfaces.familyBindings);if err!=nil{return err}
	if sharedScalarArrays!=nil&&(complexScalars||recursiveSlices!=nil){return fmt.Errorf("conflicting shared scalar array ownership")}
 recursiveCallables,err:=prepareTypedIRRecursiveCallables(p,interfaces.familyBindings);if err!=nil{return err}
 if recursiveCallables!=nil&&(library!=nil||sharedPointers!=nil||frozenArrays!=nil||sharedScalarArrays!=nil||complexScalars||recursiveSlices!=nil||privateAppend!=nil||privateAppendPhases!=nil){return fmt.Errorf("conflicting recursive named callable storage ownership")}
	panicContext:=&typedIRPanicDeferContextTransaction{program:p,bindings:interfaces.familyBindings,planner:interfaces}
	var negativeShift *typedIRNegativeShiftPlan
	var recoverPlan *typedIRRecoverPlan
	if sharedPointers==nil&&!complexScalars&&recursiveSlices==nil&&recursiveCallables==nil{
		recoverPlan=prepareTypedIRRecover(p,interfaces)
		if recoverPlan==nil{negativeShift=prepareTypedIRNegativeShift(p,interfaces,panicContext)}
	}
	fmtRecovery,err:=prepareTypedIRFmtRecovery(p,interfaces)
	if err!=nil{return err}
	if fmtRecovery!=nil&&(library!=nil||sharedPointers!=nil||complexScalars||recursiveSlices!=nil||recursiveCallables!=nil||recoverPlan!=nil||negativeShift!=nil){
		return fmt.Errorf("implicit fmt recovery cannot compose with another unwind or storage proof")
	}
	var readableStatics *typedIRReadableStaticNames
	if p.Compiler.typedIRReadableLocals{
		readableStatics,err=prepareTypedIRReadableStaticNames(p);if err!=nil{return err}
	}
	e:=irRustEmitter{p:p,interfaces:interfaces,sprintPhase:newTypedIRDirectSprintPhase(interfaces),readableLocals:p.Compiler.typedIRReadableLocals,readableStatics:readableStatics,privateAppend:privateAppend,privateAppendPhases:privateAppendPhases,sharedPointers:sharedPointers,complexScalars:complexScalars,complexFmtBoxes:complexFmtBoxes,complexPlainFmtBoxes:complexPlainFmtBoxes,frozenArrays:frozenArrays,sharedScalarArrays:sharedScalarArrays,recursiveSlices:recursiveSlices,recursiveCallables:recursiveCallables,panicDeferContext:panicContext,negativeShift:negativeShift,recoverPlan:recoverPlan,fmtRecovery:fmtRecovery,defaultGlobalAppend:&typedIRDefaultGlobalAppendTransaction{program:p}}
	e.ownedStringLastUseEnabled=library==nil&&diagnostics==nil
	if library==nil&&diagnostics==nil{e.callerStringRelayStage=typedIRCallerStringRelayBoth}
	ordinaryResource,err:=newTypedIRManualOrdinaryResourceEmission(e)
	if err!=nil{return err}
	e.ordinaryResource=ordinaryResource
	if library==nil{e.immediateSliceReads=newTypedIRImmediateSliceReadPlan(e)}
	if library==nil{e.immediateFieldReads=newTypedIRImmediateFieldReadPlan(e)}
	if library==nil{e.immediateFieldStores=newTypedIRImmediateFieldStorePlan(e)}
	c:=p.Compiler
	out:=map[string][]byte{}
	var root strings.Builder
	root.WriteString("#![allow(non_snake_case, non_camel_case_types, unused_mut, unused_variables, unused_assignments, dead_code, unused_imports)]\nmod typed_ir_runtime;\nmod go_memory;\nmod go_map;\nmod go_callable;\nmod go_interface;\nmod go_interface_std;\nmod go_fmt_scalar;\nmod go_string_range;\n#[path = \"go_exit.rs\"]\nmod typed_ir_goexit;\n")
    if library==nil{root.WriteString("pub mod go_memory_types;\n")}else{root.WriteString("mod go_memory_types;\n")}
	out["src/typed_ir_runtime.rs"]=[]byte(typedIRRustRuntime)
	out["src/go_memory.rs"]=[]byte(genericMemoryRuntime)
	out["src/go_map.rs"]=[]byte(genericMapRuntime)
	out["src/go_callable.rs"]=typedIRCallableRuntime()
	out["src/go_interface.rs"]=typedIRInterfaceRuntime
	out["src/go_interface_std.rs"]=typedIRInterfaceStdRuntime
	fmtAsset,err:=typedIRFmtRuntimeAssets(c);if err!=nil{return err}
	out["src/go_fmt_scalar.rs"]=fmtAsset
	if library==nil&&diagnostics==nil{e.directUnsignedPrintf=prepareTypedIRDirectUnsignedPrintfEmission(e,typedIRDirectUnsignedPrintfDirect,fmtAsset)}
	if complexScalars{root.WriteString("mod go_complex_scalar;\n");out["src/go_complex_scalar.rs"]=[]byte(typedIRComplexScalarRuntime)}
	license,patents:=licenses.Go1263();out["LICENSE-Go"],out["PATENTS-Go"]=license,patents
	if interfaces.stock!=nil{if err:=interfaces.stock.appendAssets(p,interfaces,&root,out);err!=nil{return err}}
	if p.archiveSource!=nil{
		if err:=p.archiveSource.verifyPreparedStartupScope(p,interfaces);err!=nil{return err}
	}
	if err:=appendTypedIRDependencyCapsuleAssets(e,&root,out);err!=nil{return err}
	if err:=appendTypedIRManualResourceAssets(e,&root,out);err!=nil{return err}
	if err:=appendTypedIRManualLocalResourceAssets(e,&root,out);err!=nil{return err}
	if ordinaryResource!=nil{if err:=ordinaryResource.appendEarly(e,&root,out);err!=nil{return err}}
	out["src/go_string_range.rs"]=[]byte(genericStringRangeRuntime())
	out["src/go_exit.rs"]=typedIRGoexitRuntime
	if library==nil{
		e.plainScalarEnabled=typedIRPlainScalarCommand(e)
		e.plainScalarBoolTemps=prepareTypedIRPlainScalarBoolTemps(e)
		if diagnostics==nil{e.byteRegion=prepareTypedIRByteRegionEmission(e)}
		e.readonlyPointerFormals=prepareTypedIRReadonlyPointerFormals(e)
		e.privatePointerLocals=prepareTypedIRPrivatePointerLocals(e)
		if diagnostics==nil{e.privateCallableLocals=prepareTypedIRPrivateCallableLocals(e)}
		// Region owns first refusal; pointer carriers retain their prior independent plan.
		// Optional source-map capture is only a receipt, not an asset-selection condition.
		if diagnostics==nil&&e.byteRegion==nil{e.identityPaths=newTypedIRIdentityPathPlan(e)}
		if diagnostics==nil&&e.byteRegion==nil{e.projectedArrayReads=prepareTypedIRProjectedArrayEmission(e)}
		if diagnostics==nil&&e.byteRegion==nil{e.byteSkip=prepareTypedIRByteSkipEmission(e)}
		if diagnostics==nil&&e.byteRegion==nil{e.byteCapture=prepareTypedIRByteCaptureEmission(e)}
		if diagnostics==nil{e.freshGrowth=newTypedIRFreshGrowthPlan(e)}
	}
	if e.recoverPlan!=nil||e.fmtRecovery!=nil{root.WriteString("mod go_recover;\n");out["src/go_recover.rs"]=[]byte(typedIRRecoverRuntime)}
	testMode:=len(p.TestRoots)!=0
	var relativeTestingFmt *typedIRTestingFmtRelativeStartupReceipt
	exampleMode:=p.exampleCapture!=nil
	if exampleMode{root.WriteString("mod go_typed_example;\n");out["src/go_typed_example.rs"]=[]byte(typedIRExampleCaptureRuntime)}
	if testMode{
		root.WriteString("mod go_testing;\nmod go_test_report;\n")
		out["src/go_testing.rs"]=[]byte(genericTestingRuntime())
		out["src/go_test_report.rs"]=[]byte(typedIRTestReportRuntime)
	}
	roots:=[]IRTypeID{}
	// A real native producer may return the exported pointer only through
	// error. Include its exact checked ordinary record layout, even if no
	// explicit source assertion/composite otherwise names it in the IR.
	if n:=interfaces.nativeNumError;n!=nil&&n.box!=nil{roots=append(roots,n.recordID,n.pointerID)}
	if r:=interfaces.inheritedFile;r!=nil{roots=append(roots,r.pathID,r.pathPointerID,r.errnoID)}
	for _,fn:=range p.Functions{
		roots=append(roots,fn.Signature)
		groups:=[][]IRSymbolID{fn.Params,fn.Results,fn.Locals,fn.Captures,fn.CapturedCells}
		if fn.Receiver!=0{groups=append(groups,[]IRSymbolID{fn.Receiver})}
		for _,group:=range groups{for _,s:=range group{roots=append(roots,p.Symbols[s].Type)}}
		for _,v:=range fn.Values[1:]{if !interfaces.processStreams.ownsValue(fn,v.ID){roots=append(roots,v.Type)}}
		for _,v:=range fn.Places[1:]{if !interfaces.processStreams.ownsPlace(fn,v.ID){roots=append(roots,v.Type)}}
	}
	for _,pkg:=range p.Packages[1:]{
		// Even a type-only/blank import initializes the imported package.
		// Until the generic stock-provider registry owns that initialization,
		// do not silently omit it merely because no IR call references it.
		for _,dep:=range pkg.Source.Type.Imports(){
			if p.packageIDs[dep]!=0{continue}
			if p.dependencyCapsuleInput!=nil{
				// A selected capsule owns the complete independent source
				// and effect receipt, not just a directly used operation.
				if !p.ownsDependencyCapsuleImport(pkg.Source.Type,dep)||
					(dep==types.Unsafe&&!p.manualUnsafeRegions.owns(pkg.Source.Type,dep)){
					return fmt.Errorf("unowned actual fixed dependency capsule import: %s",dep.Path())
				}
			}else if !p.archiveSource.ownsArchivedPointerImport(pkg.Source,dep)&&!interfaces.ownsStandardImport(pkg.Source.Type,dep)&&!p.testingOwnsStandardImport(pkg.Source.Type,dep)&&!p.manualUnsafeRegions.owns(pkg.Source.Type,dep)&&!p.ownsExternalManualImport(pkg.Source.Type,dep)&&!(p.manualOrdinaryResources!=nil&&p.manualOrdinaryResources.host.owns(pkg.Source.Type,dep)){
				// The existing final guard remains unchanged for all other
				// packages and modes. Only one elected ordinary original Test
				// source can consume its actual relative testing baseline.
				if relativeTestingFmt==nil&&testMode&&!exampleMode&&library==nil&&diagnostics==nil&&sourceMap==nil&&dep.Path()=="fmt"{
					if candidate,proofErr:=prepareTypedIRTestingFmtRelativeStartup(e,pkg.Source,dep);proofErr==nil&&candidate!=nil{
						if consumeErr:=candidate.consume(e,pkg.Source,dep);consumeErr==nil{relativeTestingFmt=candidate;continue}
					}
				}
				return fmt.Errorf("typed-ir external package initialization not yet lowered: %s",dep.Path())
			}
		}
		if len(pkg.InitOrder)!=0&&pkg.InitFunction==0{return fmt.Errorf("typed-ir package initializer missing: %s",pkg.Path)}
		if p.Entry==0&&!testMode&&library==nil&&(pkg.InitFunction!=0||len(pkg.InitFuncs)!=0){return fmt.Errorf("typed-ir library initialization entry is not yet exposed: %s",pkg.Path)}
		for _,id:=range pkg.Globals{
            // A certified package blank declaration owns no Rust storage.
            // Actual evaluated initializer values, places and function
            // signatures have their own roots above and remain unchanged.
            if e.sharedPointers.blankGlobal(id){continue}
            roots=append(roots,p.Symbols[id].Type)
        }
		pn:=e.packageName(pkg.ID)
		if library==nil{fmt.Fprintf(&root,"pub mod %s;\n",pn)}else{fmt.Fprintf(&root,"mod %s;\n",pn)}
		var module strings.Builder
		for _,fid:=range pkg.Files{
			file:=p.Files[fid]
			rel:=strings.TrimSuffix(file.Path,".go")+".rs"
			rustPath:="src/go/"+rel
			if _,exists:=out[rustPath];exists{return fmt.Errorf("duplicate Rust source counterpart: %s",rustPath)}
			moduleName:=fmt.Sprintf("source_%d",fid)
			if readableModules!=nil{
				moduleName=readableModules.plan.files[fid]
				if moduleName==""{return fmt.Errorf("missing readable source module for actual file %d",fid)}
			}
			fmt.Fprintf(&module,"#[path = %s]\nmod %s;\n",quote("go/"+rel),moduleName)
			var code strings.Builder
			code.WriteString("// Typed Go source counterpart: "+file.Path+"\n")
			for _,id:=range pkg.Globals{
				s:=p.Symbols[id];if s.Name=="_"||s.Span.File!=fid{continue}
				globalEmitter:=e;globalEmitter.parentHeader=e.sharedPointers.headers().globalSlot(id)
                if e.sharedPointers!=nil&&e.sharedPointers.parentCalls.ordinaryGlobal(id){globalEmitter.sharedPointers=nil;globalEmitter.frozenArrays=nil}
                if e.sharedPointers!=nil&&e.sharedPointers.region.globalSlot(id){globalEmitter=globalEmitter.parentOrdinaryRegion()}
                rt,err:=globalEmitter.rustType(s.Type);if err!=nil{return irUnsupported(s.Span,"%s",err)}
				z,err:=globalEmitter.zero(s.Type);if err!=nil{return irUnsupported(s.Span,"%s",err)}
				rootStart:=code.Len()
				if e.atomicInt32Owner().root(id){
                    fmt.Fprintf(&code,"pub static %s: std::sync::atomic::AtomicI32 = std::sync::atomic::AtomicI32::new(0);\n",e.unqualified(id))
                }else if e.waitGroupOwner().rootID(id){
                    fmt.Fprintf(&code,"pub static %s: (std::sync::Mutex<i64>,std::sync::Condvar) = (std::sync::Mutex::new(0),std::sync::Condvar::new());\n",e.unqualified(id))
                }else if sharedScalarArrays.root(id){
					fmt.Fprintf(&code,"pub static %s: [std::sync::atomic::AtomicI64; %d] = [const { std::sync::atomic::AtomicI64::new(0) }; %d];\n",e.unqualified(id),sharedScalarArrays.globals[id],sharedScalarArrays.globals[id])
				}else if _,shared:=typedIRProveSharedChannelGlobal(p,id);shared{
					fmt.Fprintf(&code,"pub static %s: std::sync::OnceLock<%s> = std::sync::OnceLock::new();\n",e.unqualified(id),rt)
				}else{
                    carrier:="crate::go_memory::Place"
                    if e.sharedPointers!=nil&&e.sharedPointers.workerGlobals.allows(id){carrier=e.placeCarrier()}
                    fmt.Fprintf(&code,"thread_local! { pub static %s: %s<%s> = %s::new(%s); }\n",e.unqualified(id),carrier,rt,carrier,z)
				}
				if ordinaryResource!=nil{if err:=ordinaryResource.recordRoot(id,rustPath,rootStart,code.String()[rootStart:]);err!=nil{return err}}
				fmt.Fprintf(&module,"pub use self::%s::%s;\n",moduleName,e.unqualified(id))
			}
			for _,fn:=range p.Functions{
				if fn.File!=fid{continue}
				var capture *typedIRManualInitEmission
				var external *typedIRExternalCallEmission
				if owner:=p.manualInitializerOwners[fn.Symbol];owner!=nil{
					if owner.emission!=nil{return fmt.Errorf("duplicate actual initializer counterpart emission")}
					capture=&typedIRManualInitEmission{owner:owner,file:fid,functionStart:code.Len()}
				}
				if provider:=p.externalManualProvider;provider!=nil&&len(provider.byCaller[fn])!=0{
					external=&typedIRExternalCallEmission{provider:provider,function:fn,file:fid,functionStart:code.Len(),rustSymbol:e.unqualified(fn.Symbol)}
				}
				capsule,err:=p.dependencyCapsuleCapture(fn,fid,code.Len(),e.unqualified(fn.Symbol))
				if err!=nil{return err}
				bodyEmitter:=e
				if e.sharedPointers!=nil&&(e.sharedPointers.parentCalls.owns(fn)||e.sharedPointers.region.owns(fn)){
                    if e.sharedPointers.region.owns(fn){bodyEmitter.regionProof=e.sharedPointers.region}
                    bodyEmitter.sharedPointers=nil;bodyEmitter.frozenArrays=nil
                } // ordinary code generation, proven by-value entry boundary
				if privateAppend!=nil||privateAppendPhases!=nil{bodyEmitter.privateAppendFile,bodyEmitter.privateAppendStart=rustPath,code.Len()}
				if ordinaryResource!=nil{bodyEmitter.ordinaryResourceFile,bodyEmitter.ordinaryResourceStart=rustPath,code.Len()}
				x,err:=bodyEmitter.functionWithCapsuleEmissions(fn,capture,external,capsule)
				if err!=nil{
					if diagnostics!=nil{diagnostics.noteEmissionFailure(bodyEmitter,fn,err)}
					return err
				}
				if capture!=nil{
					if capture.functionEnd!=code.Len()+len(x){return fmt.Errorf("different actual initializer emitted function range")}
					capture.owner.emission=capture
				}
				if sourceMap!=nil{
					if err:=sourceMap.record(rustPath,fid,fn,code.Len(),x);err!=nil{return err}
				}
				if ordinaryResource!=nil{if err:=ordinaryResource.recordBody(fn,rustPath,code.Len(),x);err!=nil{return err}}
				if err:=e.projectedArrayReads.recordBody(fn,rustPath,code.Len(),x);err!=nil{return err}
				if err:=e.directUnsignedPrintf.recordBody(fn,rustPath,code.Len(),x);err!=nil{return err}
				if err:=e.identityPaths.recordBody(fn,rustPath,code.Len(),x);err!=nil{return err}
				if err:=e.byteSkip.recordBody(fn,rustPath,code.Len(),x);err!=nil{return err}
				if err:=e.byteCapture.recordBody(fn,rustPath,code.Len(),x);err!=nil{return err}
				if err:=e.freshGrowth.recordBody(fn,rustPath,code.Len(),x);err!=nil{return err}
				code.WriteString(x)
				fmt.Fprintf(&module,"pub use self::%s::%s;\n",moduleName,e.unqualified(fn.Symbol))
			}
			if readableModules!=nil{
				if err:=readableModules.put(out,rustPath,[]byte(code.String()));err!=nil{return err}
			}else{out[rustPath]=[]byte(code.String())}
			if file.Source==nil{return fmt.Errorf("missing source bytes for %s",file.Path)}
			role:="production";if (testMode||exampleMode)&&strings.HasSuffix(file.Path,"_test.go"){role="test"}
			c.manifest=append(c.manifest,Entry{Go:file.Path,Rust:rustPath,Package:pkg.Path,Role:role,
				SHA256:fmt.Sprintf("%x",sha256.Sum256(file.Source))})
		}
		if readableModules!=nil{
			if err:=readableModules.put(out,"src/"+pn+".rs",[]byte(module.String()));err!=nil{return err}
		}else{out["src/"+pn+".rs"]=[]byte(module.String())}
	}
	if err:=p.verifyDependencyCapsulePhysicalSites(out);err!=nil{return err}
	if p.manualPlan!=nil&&p.externalValueStartup!=nil{
		source:=p.SourcePackage(1)
		if source==nil||source.Type==nil||p.manualUnsafeRegions==nil||!p.manualUnsafeRegions.owns(source.Type,types.Unsafe){
			return fmt.Errorf("missing actual combined canonical unsafe source disposition")
		}
		if err:=verifyTypedIRManualExternalInitializerEmissions(p);err!=nil{return err}
	}
	if p.manualPlan!=nil{if err:=appendTypedIRManualAssets(e,&root,out);err!=nil{return err}}
	if p.manualUnsafeRegions!=nil{
		ledger,err:=p.manualUnsafeRegions.ledger();if err!=nil{return err}
		if _,exists:=out["go2rust-manual-unsafe-regions.json"];exists{return fmt.Errorf("duplicate actual manual unsafe source disposition receipt")}
		out["go2rust-manual-unsafe-regions.json"]=ledger
	}
	if err:=appendTypedIRExternalManualAssets(e,&root,out);err!=nil{return err}
	layouts,err:=e.memoryRecordModule(roots);if err!=nil{return err}
 callableLayouts,err:=e.recursiveCallableModule();if err!=nil{return err}
	out["src/go_memory_types.rs"]=[]byte(layouts+callableLayouts)
	usesChannel:=typedIRUsesChannel(p,roots)
	if usesChannel{
		root.WriteString("mod go_channel;\n")
		out["src/go_channel.rs"]=[]byte(genericTypedChannelRuntime)
	}
	if sharedPointers!=nil{
		root.WriteString("mod go_shared_memory;\nmod go_shared_memory_compat;\n")
		out["src/go_shared_memory.rs"]=[]byte(typedIRSharedMemoryRuntime)
		out["src/go_shared_memory_compat.rs"]=[]byte(typedIRSharedMemoryCompatRuntime)
		if usesChannel{
			root.WriteString("mod go_shared_memory_channel_compat;\n")
			out["src/go_shared_memory_channel_compat.rs"]=[]byte(typedIRSharedMemoryChannelCompatRuntime)
		}
		if sharedPointers.emptyInterface{
			root.WriteString("mod go_shared_empty_interface;\n")
			out["src/go_shared_empty_interface.rs"]=[]byte(typedIRSharedEmptyInterfaceRuntime)
		}
	}
	rootPath:="src/lib.rs"
	var archivedStartup *typedIRArchivedStartupCapture
	if exampleMode{
		if err:=p.exampleCapture.writeMain(e,&root);err!=nil{return err}
		rootPath="src/go_example_main.rs"
	}else if testMode{
		testMainStart:=root.Len()
		if err:=e.writeOriginalTestMain(&root);err!=nil{return err}
		if relativeTestingFmt!=nil{if err:=relativeTestingFmt.observeMain(e,root.String()[testMainStart:]);err!=nil{return err}}
		rootPath="src/go_test_main.rs"
	}else if p.Entry!=0{
		fn:=p.Function(p.Entry);if fn==nil||len(fn.Params)!=0||len(fn.Results)!=0||fn.Receiver!=0{return fmt.Errorf("invalid command entry signature")}
		mainStart:=root.Len()
		root.WriteString("fn main() {\n")
		if e.recoverPlan!=nil{root.WriteString("    crate::go_recover::run_recover_command(|| {\n")}else if e.negativeShift!=nil&&e.negativeShift.enabled{root.WriteString("    crate::typed_ir_goexit::run_negative_shift_command(|| {\n")}
		if p.archiveSource!=nil{
			archivedStartup=&typedIRArchivedStartupCapture{}
			if err:=e.writePackageInitializers(&root,archivedStartup);err!=nil{return err}
		}else if err:=e.writePackageInitializers(&root);err!=nil{return err}
		if e.recoverPlan!=nil||e.negativeShift!=nil&&e.negativeShift.enabled{fmt.Fprintf(&root,"    %s();\n    });\n}\n",e.symbol(p.Entry))}else{
			fmt.Fprintf(&root,"    %s();\n}\n",e.symbol(p.Entry))
		}
		rootPath="src/main.rs"
		if ordinaryResource!=nil{if err:=ordinaryResource.recordMain(rootPath,mainStart,root.String()[mainStart:]);err!=nil{return err}}
	}else if library!=nil{
        if err:=library.write(e,&root,out);err!=nil{return err}
    }
	out[rootPath]=[]byte(root.String())
	if archivedStartup!=nil{
		if err:=archivedStartup.appendReceipt(e,rootPath,out);err!=nil{return err}
	}
	if err:=e.fmtRecovery.finish();err!=nil{return err}
	if err:=finishTypedIRExternalValueEmission(e,rootPath,out);err!=nil{return err}
	cargoManifest:="[package]\nname = \"go2rust-output\"\nversion = \"0.0.0\"\nedition = \"2021\"\npublish = false\n"
	if testMode{cargoManifest+="autotests = false\n\n[[test]]\nname = \"original_go\"\npath = \"src/go_test_main.rs\"\nharness = false\n"}
	if exampleMode{cargoManifest+="autotests = false\n\n[[test]]\nname = \"original_go_example\"\npath = \"src/go_example_main.rs\"\nharness = false\n"}
	out["Cargo.toml"]=[]byte(cargoManifest)
	out["Cargo.lock"]=[]byte("# Generated by go2rust.\nversion = 4\n\n[[package]]\nname = \"go2rust-output\"\nversion = \"0.0.0\"\n")
	if r:=p.dependencyCapsuleProgram;r!=nil&&r.values!=nil{
		if testMode||p.Entry==0||r.planner!=interfaces{return fmt.Errorf("different actual selected value Cargo owner")}
		manifest,lock,err:=r.values.cargo();if err!=nil{return err}
		if len(manifest)==0||len(lock)==0{return fmt.Errorf("missing actual selected value Cargo pair")}
		out["Cargo.toml"],out["Cargo.lock"]=append([]byte(nil),manifest...),append([]byte(nil),lock...)
	}
	if err:=finishTypedIRDependencyCapsuleEmission(e,rootPath,out);err!=nil{return err}
	if privateAppend!=nil{
		if err:=privateAppend.finish(out);err!=nil{return err}
	}
	if ordinaryResource!=nil{if err:=ordinaryResource.finish(e,out);err!=nil{return err}}
	if privateAppendPhases!=nil{
		if err:=privateAppendPhases.finish(out);err!=nil{return err}
	}
	sort.Slice(c.manifest,func(i,j int)bool{return c.manifest[i].Go<c.manifest[j].Go})
	notSelected,err:=p.manualResourceNotSelected();if err!=nil{return err}
	manifest,err:=json.MarshalIndent(struct{
		Schema string `json:"schema"`
		Backend string `json:"backend"`
		Files []Entry `json:"files"`
		NotSelected []string `json:"not_selected"`
	}{"go2rust-manifest/v1","typed-ir",c.manifest,notSelected},"","  ")
	if err!=nil{return err}
	out["go2rust-manifest.json"]=append(manifest,'\n')
	blocks,ops,instances,closures,initializers,declared:=0,0,0,0,0,0
	for _,file:=range p.Files[1:]{for _,d:=range file.AST.Decls{if _,ok:=d.(*ast.FuncDecl);ok{declared++}}}
	for _,fn:=range p.Functions{blocks+=len(fn.Blocks)-1;for _,b:=range fn.Blocks[1:]{ops+=len(b.Instrs)};switch{case fn.InitOwner:initializers++;case fn.Closure!=0:closures++;case fn.Instance!=0&&fn.ManualAdapter==0:instances++}}
	receipt,err:=json.MarshalIndent(struct{
		Schema string `json:"schema"`
		Backend string `json:"backend"`
		Packages int `json:"packages"`
		Files int `json:"files"`
		Functions int `json:"functions"`
		Blocks int `json:"blocks"`
		Operations int `json:"operations"`
		DeclaredFunctions int `json:"declared_functions"`
		ConcreteInstances int `json:"concrete_instances"`
		ClosureBodies int `json:"closure_bodies"`
		PackageInitializers int `json:"package_initializers"`
		OriginalTestRoots int `json:"original_test_roots"`
		LegacyFallback bool `json:"legacy_fallback"`
	}{"go2rust-typed-ir/v1","typed-ir",len(p.Packages)-1,len(p.Files)-1,len(p.Functions),blocks,ops,declared,instances,closures,initializers,len(p.TestRoots),false},"","  ")
	if err!=nil{return err}
	out["go2rust-typed-ir.json"]=append(receipt,'\n')
	if testMode{
		type testRow struct{Name string `json:"name"`;Package string `json:"package"`;Go string `json:"go"`;Symbol IRSymbolID `json:"symbol"`}
		originals:=[]testRow{}
		for _,test:=range p.TestRoots{originals=append(originals,testRow{test.Name,p.Packages[test.Package].Path,p.Files[test.File].Path,test.Symbol})}
		data,err:=json.MarshalIndent(struct{Schema string `json:"schema"`;Roots []testRow `json:"roots"`}{"go2rust-original-test-roots/v1",originals},"","  ")
		if err!=nil{return err};out["go2rust-original-test-roots.json"]=append(data,'\n')
	}
	if err:=e.immediateSliceReads.finish(out);err!=nil{return err}
	if err:=e.immediateFieldReads.finish(out);err!=nil{return err}
	if err:=e.immediateFieldStores.finish(out);err!=nil{return err}
	if err:=e.byteRegion.finish(e,out);err!=nil{return err}
	if err:=e.identityPaths.finish(e,out);err!=nil{return err}
	if err:=e.projectedArrayReads.finish(e,out);err!=nil{return err}
	if err:=e.byteSkip.finish(e,out);err!=nil{return err}
	if err:=e.byteCapture.finish(e,out);err!=nil{return err}
	if err:=e.directUnsignedPrintf.finish(e,out);err!=nil{return err}
	if err:=e.freshGrowth.finish(e,out);err!=nil{return err}
	if sourceMap!=nil{
		// Maintenance and authenticated archive source append their
		// exact ownership receipts after ordinary emission. Finish the
		// complete map only once those final bytes are available.
		if sourceMap.maintenance==nil&&p.archiveSource==nil{
			if err:=sourceMap.finish(out,c.manifest);err!=nil{return err}
		}else if sourceMap.p!=p||sourceMap.finished||sourceMap.maintenance!=nil&&
			(sourceMap.maintenance.p!=p||p.archiveSource!=nil&&p.archiveSource.compatibility!=nil){
			return fmt.Errorf("different deferred Rust source-map owner")
		}
	}
	if readableModules!=nil{
		if err:=readableModules.finish(rootPath,root.String(),out);err!=nil{return err}
	}
	if exampleMode{if err:=p.exampleCapture.finish(out);err!=nil{return err}}
	if err:=relativeTestingFmt.finish(e,out);err!=nil{return err}
	c.files=out
	return nil
}
