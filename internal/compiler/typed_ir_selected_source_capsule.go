package compiler

// The explicit fixed capsule reuses the ordinary selected source
// declaration fence with the same actual outer manifest/canonical
// checker. Its broader, still unentered, assembly text scope permits
// closed local integer-control bodies. It neither interprets a native
// instruction nor adds an assembly ABI, native task, or startup grant.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/types"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Source metadata only: literal TEXT definitions and local branch,
// register/frame operand census. It is not an execution trace or a
// claim that an assembly function implements its declared Go ABI.
type typedIRSelectedCapsuleAssemblyText struct {
	GoPackage string `json:"go_package"`
	AssemblyFile string `json:"assembly_file"`
	Symbol string `json:"symbol"`
	ArgumentAreaBytes int `json:"argument_area_bytes"`
	InstructionCount int `json:"instruction_count"`
	ReturnStatements int `json:"return_statements"`
	Labels []string `json:"labels"`
	BranchTargets []string `json:"branch_targets"`
	FrameReferences []string `json:"frame_references"`
	FrameDestinations []string `json:"frame_destinations"`
}

var typedIRSelectedCapsuleTextRE=regexp.MustCompile("^TEXT[ \\t]+(·[A-Za-z_][A-Za-z0-9_]*\\(SB\\)),[ \\t]*(NOSPLIT|4),[ \\t]*\\$0-([0-9]+)$")
var typedIRSelectedCapsuleLabelRE=regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]*$")
var typedIRSelectedCapsuleRegisterRE=regexp.MustCompile("^(AX|BX|CX|DX|DI|SI|R(8|9|10|11|12|13|14|15))$")
var typedIRSelectedCapsuleImmediateRE=regexp.MustCompile("^\\$-?(0x[0-9a-fA-F]+|[0-9]+)$")
var typedIRSelectedCapsuleFrameRE=regexp.MustCompile("^([A-Za-z_][A-Za-z0-9_]*)\\+([0-9]+)\\(FP\\)$")
const typedIRSelectedCapsuleRegisterPattern="(?:AX|BX|CX|DX|DI|SI|R(?:8|9|10|11|12|13|14|15))"
var typedIRSelectedCapsuleAddressRE=regexp.MustCompile("^(?:-?[0-9]+)?\\("+typedIRSelectedCapsuleRegisterPattern+
	"(?:\\*[1248])?\\)(?:\\("+typedIRSelectedCapsuleRegisterPattern+"\\*[1248]\\))?$")

type typedIRSelectedCapsuleOperandKind uint8
const(
	typedIRSelectedCapsuleBadOperand typedIRSelectedCapsuleOperandKind=iota
	typedIRSelectedCapsuleRegister
	typedIRSelectedCapsuleImmediate
	typedIRSelectedCapsuleMemory
	typedIRSelectedCapsuleFrame
)
type typedIRSelectedCapsuleOperand struct {
	kind typedIRSelectedCapsuleOperandKind
	frame string
}
func typedIRSelectedCapsuleOperandFor(text string,frameBytes int)(typedIRSelectedCapsuleOperand,error){
	if typedIRSelectedCapsuleRegisterRE.MatchString(text){
		return typedIRSelectedCapsuleOperand{kind:typedIRSelectedCapsuleRegister},nil
	}
	if typedIRSelectedCapsuleImmediateRE.MatchString(text){
		return typedIRSelectedCapsuleOperand{kind:typedIRSelectedCapsuleImmediate},nil
	}
	if typedIRSelectedCapsuleAddressRE.MatchString(text){
		return typedIRSelectedCapsuleOperand{kind:typedIRSelectedCapsuleMemory},nil
	}
	m:=typedIRSelectedCapsuleFrameRE.FindStringSubmatch(text)
	if len(m)==3 {
		off,err:=strconv.ParseUint(m[2],10,32)
		if err==nil&&frameBytes>0&&off<uint64(frameBytes){
			return typedIRSelectedCapsuleOperand{kind:typedIRSelectedCapsuleFrame,frame:m[1]},nil
		}
	}
	return typedIRSelectedCapsuleOperand{},fmt.Errorf("unclassified selected local assembly operand")
}
func typedIRSelectedCapsuleLocalBranch(op string)bool{
	switch op {
	case "JMP","JE","JZ","JNE","JNZ","JB","JC","JNAE","JAE","JNB","JNC","JBE","JNA","JA","JNBE",
		"JL","JNGE","JGE","JNL","JLE","JNG","JG","JNLE","JO","JNO","JS","JNS","JP","JPE","JNP","JPO":
		return true
	}
	return false
}

func typedIRSelectedCapsuleSortedNames(m map[string]bool)[]string{
	out:=make([]string,0,len(m))
	for k:=range m {out=append(out,k)}
	sort.Strings(out)
	return out
}

// A strict local structural census, not a general assembler parser.
// TEXT only, numeric flag header only, no CALL/indirect branch, no
// global/static symbols or data, no unknown macros/directives. Conditional
// and unconditional branch targets must be explicit labels in this same
// TEXT. The finite integer instruction family accepts register writes and
// named FP frame destinations only; actual source-checker result-name
// binding follows below. Do not infer memory or functional safety.
func typedIRSelectedCapsuleAssembly(raw []byte)([]typedIRSelectedCapsuleAssemblyText,bool,error){
	fail:=func()([]typedIRSelectedCapsuleAssemblyText,bool,error){
		return nil,false,fmt.Errorf("unclassified selected capsule local assembly source")
	}
	if !utf8.Valid(raw)||bytes.ContainsAny(raw,"\x00\r\\"){return fail()}
	out:=[]typedIRSelectedCapsuleAssemblyText{}
	symbols:=map[string]bool{}
	header:=false
	var current *typedIRSelectedCapsuleAssemblyText
	var labels,refs,destinations map[string]bool
	finish:=func()bool{
		if current==nil{return true}
		if current.InstructionCount==0||current.ReturnStatements==0{return false}
		for _,label:=range current.BranchTargets{if !labels[label]{return false}}
		current.FrameReferences=typedIRSelectedCapsuleSortedNames(refs)
		current.FrameDestinations=typedIRSelectedCapsuleSortedNames(destinations)
		out=append(out,*current);current=nil
		return true
	}
	for _,source:=range strings.Split(string(raw),"\n"){
		line:=typedIRSelectedSourceLine(source)
		if line==""{continue}
		if line=="#include \"textflag.h\""{
			if header||current!=nil||len(out)!=0{return fail()}
			header=true;continue
		}
		if strings.HasPrefix(line,"TEXT"){
			if !finish(){return fail()}
			m:=typedIRSelectedCapsuleTextRE.FindStringSubmatch(line)
			if len(m)!=4||symbols[m[1]]||m[2]=="NOSPLIT"&&!header{return fail()}
			frame,err:=strconv.ParseUint(m[3],10,32)
			if err!=nil||frame>uint64(1<<20){return fail()}
			symbols[m[1]]=true
			current=&typedIRSelectedCapsuleAssemblyText{Symbol:m[1],ArgumentAreaBytes:int(frame),
				Labels:[]string{},BranchTargets:[]string{},FrameReferences:[]string{},FrameDestinations:[]string{}}
			labels,refs,destinations=map[string]bool{},map[string]bool{},map[string]bool{}
			continue
		}
		if current==nil{return fail()}
		if strings.HasSuffix(line,":"){
			label:=strings.TrimSuffix(line,":")
			if !typedIRSelectedCapsuleLabelRE.MatchString(label)||labels[label]{return fail()}
			labels[label]=true
			current.Labels=append(current.Labels,label);continue
		}
		if strings.ContainsAny(line,"#;:\"'<>")||strings.Contains(line,"/*")||
			strings.Contains(line,"·")||typedIRSelectedSourceStaticBaseRE.MatchString(line){return fail()}
		fields:=strings.Fields(line)
		if len(fields)==0{return fail()}
		op:=fields[0]
		operands:=strings.TrimSpace(line[len(op):])
		current.InstructionCount++
		if op=="RET"{
			if operands!=""{return fail()}
			current.ReturnStatements++;continue
		}
		if typedIRSelectedCapsuleLocalBranch(op){
			if !typedIRSelectedCapsuleLabelRE.MatchString(operands){return fail()}
			current.BranchTargets=append(current.BranchTargets,operands)
			continue
		}
		// This finite lexical integer family has no implicit full
		// foreign operation authority. Unknown opcodes, directives,
		// call/transfer forms or operand kinds refuse.
		count:=2
		switch op{
		case "BSWAPQ","INCQ","DECQ","NEGQ","NOTQ":
			count=1
		case "MOVQ","MOVL","MOVW","MOVB","MOVWLZX","MOVBLZX","MOVBLSX","MOVWLSX","LEAQ",
			"CMPQ","CMPL","CMPW","CMPB","TESTQ","TESTL","TESTW","TESTB",
			"ADDQ","ADDL","SUBQ","SUBL","XORQ","XORL","ORQ","ORL","ANDQ","ANDL",
			"SHRQ","SHRL","SHLQ","SHLL","SARQ","SARL","SBBQ","ADCQ",
			"CMOVQEQ","CMOVQNE","CMOVQCS","CMOVQCC","CMOVQLT","CMOVQLE","CMOVQGT","CMOVQGE":
		default:return fail()
		}
		if operands==""{return fail()}
		rawOperands:=strings.Split(operands,",")
		if len(rawOperands)!=count{return fail()}
		parsed:=make([]typedIRSelectedCapsuleOperand,0,count)
		for _,rawOperand:=range rawOperands{
			operand:=strings.TrimSpace(rawOperand)
			o,err:=typedIRSelectedCapsuleOperandFor(operand,current.ArgumentAreaBytes)
			if err!=nil{return fail()}
			if o.kind==typedIRSelectedCapsuleFrame{refs[o.frame]=true}
			parsed=append(parsed,o)
		}
		last:=parsed[len(parsed)-1]
		switch op{
		case "CMPQ","CMPL","CMPW","CMPB","TESTQ","TESTL","TESTW","TESTB":
			// Read-like operand census only. No data write claim.
		case "MOVQ","MOVL","MOVW","MOVB":
			if last.kind==typedIRSelectedCapsuleFrame{destinations[last.frame]=true
			}else if last.kind!=typedIRSelectedCapsuleRegister{return fail()}
		default:
			if last.kind!=typedIRSelectedCapsuleRegister{return fail()}
			if op=="LEAQ"&&parsed[0].kind!=typedIRSelectedCapsuleMemory{return fail()}
		}
	}
	if !finish()||len(out)==0{return fail()}
	return out,header,nil
}

// Every named frame operand refers to an actual named parameter/result
// in the same checked unentered declaration. Only result names may be
// destinations in the supported text subset. Do not validate ABI size,
// offsets or effects of running the unentered code.
func typedIRSelectedCapsuleAssemblySignature(text typedIRSelectedCapsuleAssemblyText,sig *types.Signature)bool{
	if sig==nil||sig.Recv()!=nil||sig.TypeParams().Len()!=0{return false}
	names:=map[string]bool{}
	results:=map[string]bool{}
	for _,tuple:=range []*types.Tuple{sig.Params(),sig.Results()}{
		for i:=0;i<tuple.Len();i++{
			v:=tuple.At(i)
			if v==nil{return false}
			name:=v.Name()
			if name==""||name=="_"{continue}
			if names[name]{return false}
			names[name]=true
			if tuple==sig.Results(){results[name]=true}
		}
	}
	for _,name:=range text.FrameReferences{if !names[name]{return false}}
	for _,name:=range text.FrameDestinations{if !results[name]{return false}}
	return true
}

func typedIRSelectedCapsuleAsmKey(pkg,symbol string)string{return pkg+"\x00"+symbol}

// Same actual nested v4 declaration policy; there is no second user
// manifest. The exact outer capsule raw/physical/selection/source
// owner remains the authoritative object.
func(d *typedIRSelectedSourceDispositions) capsuleSpec()(typedIRSelectedSourceDispositionsSpec,error){
	var empty typedIRSelectedSourceDispositionsSpec
	if d==nil||d.capsule==nil||d.localDisposition==nil||d.selection==nil||
		!d.capsule.localV4()||d.capsule.selection!=d.selection||
		d.capsule.localDisposition!=d.localDisposition||d.localDisposition.selection!=d.selection||
		d.localDisposition.loader==nil||d.localDisposition.loader.capsulePlan!=d.capsule||
		d.localDisposition.loader.capsuleSelection!=d.selection||d.manifestSHA!=d.capsule.digest||
		d.manifestPath!=d.capsule.path||!bytes.Equal(d.manifestRaw,d.capsule.raw){
		return empty,fmt.Errorf("different actual selected capsule foreign source transaction")
	}
	if err:=d.capsule.recheckManifest();err!=nil{return empty,err}
	if err:=d.localDisposition.revalidate();err!=nil{return empty,err}
	nested:=d.capsule.localSubsetForeignSpecs()
	if len(nested)==0{return empty,fmt.Errorf("missing explicit generated subset foreign source declarations")}
	for _,pkg:=range nested{
		owner:=d.localDisposition.checked(pkg.GoPackage)
		if owner==nil||d.localDisposition.roles[pkg.GoPackage]!=typedIRDependencyCapsuleGeneratedSubset||
			!d.localDisposition.generated(owner){
			return empty,fmt.Errorf("different actual generated subset foreign source checker")
		}
	}
	// Reuse the exact typed ordinary declaration grammar, now projected
	// from the one authoritative outer capsule manifest.
	raw,err:=json.Marshal(typedIRSelectedSourceDispositionsSpec{
		Schema:typedIRSelectedSourceDispositionsSchema,Packages:nested})
	if err!=nil{return empty,err}
	return typedIRReadSelectedSourceDispositions(raw)
}

func prepareTypedIRSelectedSourceDispositionsForCapsule(local *typedIRDependencyCapsuleLocalDisposition,
	specs []typedIRSelectedSourceDispositionPackageSpec)(*typedIRSelectedSourceDispositions,error){
	if local==nil||local.loader==nil||local.loader.capsulePlan==nil||local.selection==nil||
		local.compiler==nil||len(specs)==0{return nil,fmt.Errorf("missing actual selected subset foreign source owner")}
	plan:=local.loader.capsulePlan
	if !plan.localV4()||plan.selection!=local.selection||plan.localDisposition!=local||
		!reflect.DeepEqual(plan.localSubsetForeignSpecs(),specs){
		return nil,fmt.Errorf("different actual nested generated subset foreign source declarations")
	}
	rel,err:=filepath.Rel(local.selection.root,plan.path);if err!=nil{return nil,err};rel=filepath.ToSlash(rel)
	path,err:=typedIRSelectedSourcePath(local.selection.root,rel)
	if err!=nil||path!=plan.path{return nil,fmt.Errorf("different actual original capsule manifest path")}
	d:=&typedIRSelectedSourceDispositions{selection:local.selection,capsule:plan,localDisposition:local,
		root:local.selection.root,selector:local.selection.selector,manifestPath:path,manifestRel:rel,
		manifestRaw:append([]byte(nil),plan.raw...),manifestSHA:plan.digest}
	d.spec,err=d.capsuleSpec();if err!=nil{return nil,err}
	d.physical,err=d.collectPhysical();if err!=nil{return nil,err}
	raw,err:=json.Marshal(d.physical.receipt);if err!=nil{return nil,err}
	d.sourceSHA=typedIRManualDigest(raw)
	if err:=d.bindChecked(local.loader);err!=nil{return nil,err}
	return d,nil
}
