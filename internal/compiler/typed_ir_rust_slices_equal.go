package compiler

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

// Semantic providers for two canonical stock generic functions. Source
// bodies of user packages are not recognized by their names/shapes.
// Both direct calls and actual first-class instantiated function values
// consume the same validated native expression.
//
//go:embed runtime/typed_ir_slices_equal.rs
var typedIRSlicesEqualRuntime []byte

//go:embed runtime/typed_ir_slices_equal_license.txt
var typedIRSlicesEqualLicense []byte

type typedIRSlicesEqualKind uint8
const (
	typedIRSlicesEqual typedIRSlicesEqualKind=iota+1
	typedIRSlicesEqualFunc
)
type typedIRSlicesCall struct {
	kind typedIRSlicesEqualKind
	symbol IRSymbolID
	instance IRInstanceID // actual checked instance from concrete IR uses
	signature IRTypeID
	params []IRTypeID
	elem1,elem2 IRTypeID
}
type preparedTypedIRSlicesEqual struct {
	program *IRProgram
	calls map[IRSymbolID]*typedIRSlicesCall
	usedBy map[*IRFunction]map[IRSymbolID]bool
}
func(p *preparedTypedIRSlicesEqual) used()bool {
	return p!=nil&&len(p.calls)!=0
}

// The actual loader supplies GoRoot and version, not a guessed host
// toolchain path. Pin the selected stock package's whole regular Go
// source inventory (the five non-test files have no own init bodies or
// variable initializers) and its corresponding notice. Other stock
// initialization obligations remain the shared import owner's contract.
func typedIRPinSlicesEqualSource(goRoot,goVersion string)error {
	if goVersion!="go1.26.3"||!filepath.IsAbs(goRoot) {
		return fmt.Errorf("native slices equality requires checked Go1.26.3 stock root")
	}
	pins:=map[string]string{
		"slices.go":"8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf",
		"iter.go":"986cce7d58c65e6f87987544908ec138ae664c4bf5c8868d2177a425f6fa2bbc",
		"sort.go":"e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df",
		"zsortanyfunc.go":"50398783e085ac9cc1d7c6249ebe75a5cc4425dcdc6a4cc448ea6e7179126492",
		"zsortordered.go":"f6d8d5df558075ca8299a89f9b5beda3ca7d1ddc7858dc2e52eee44e4dfdd7a9",
	}
	dir:=filepath.Join(goRoot,"src","slices")
	entries,err:=os.ReadDir(dir);if err!=nil{return err}
	seen:=map[string]bool{}
	for _,entry:=range entries {
		name:=entry.Name()
		if entry.IsDir()||!strings.HasSuffix(name,".go")||strings.HasSuffix(name,"_test.go"){continue}
		want,ok:=pins[name]
		if !ok||!entry.Type().IsRegular(){
			return fmt.Errorf("unexpected checked stock slices source file %s",name)
		}
		raw,err:=os.ReadFile(filepath.Join(dir,name));if err!=nil{return err}
		if fmt.Sprintf("%x",sha256.Sum256(raw))!=want {
			return fmt.Errorf("checked stock slices source digest mismatch: %s",name)
		}
		seen[name]=true
	}
	if len(seen)!=len(pins){return fmt.Errorf("checked stock slices source inventory incomplete")}
	license,err:=os.ReadFile(filepath.Join(goRoot,"LICENSE"));if err!=nil{return err}
	const wantLicense="911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
	if fmt.Sprintf("%x",sha256.Sum256(license))!=wantLicense||
		fmt.Sprintf("%x",sha256.Sum256(typedIRSlicesEqualLicense))!=wantLicense{
		return fmt.Errorf("checked stock slices notice mismatch")
	}
	return nil
}

func typedIRSlicesExistingType(p *IRProgram,t types.Type)(IRTypeID,error) {
	if p==nil||t==nil{return 0,fmt.Errorf("missing concrete slices type")}
	for j:=1;j<len(p.Types);j++ {
		v:=p.Types[j]
		if v.Go!=nil&&types.Identical(v.Go,t){return IRTypeID(j),nil}
	}
	return 0,fmt.Errorf("actual slices type is not in the typed IR table: %s",t)
}
func typedIRSlicesSameType(p *IRProgram,a,b IRTypeID)bool {
	return p!=nil&&a!=0&&b!=0&&int(a)<len(p.Types)&&int(b)<len(p.Types)&&
		p.Types[a].Go!=nil&&p.Types[b].Go!=nil&&types.Identical(p.Types[a].Go,p.Types[b].Go)
}

// Reconstruct actual type arguments from the checked concrete function
// symbol's signature and validate them against the original canonical
// Go declaration using go/types.Instantiate, including comparable/any
// bounds. No representation-only type guessing.
func(q *typedIRInterfacePlanner) standardSlicesCall(id IRSymbolID)(*typedIRSlicesCall,error) {
	if q==nil||q.program==nil||id==0||int(id)>=len(q.program.Symbols){return nil,nil}
	p:=q.program
	s:=p.Symbols[id]
	fn,_:=s.Object.(*types.Func)
	if fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="slices"||
		fn.Pkg().Scope().Lookup(fn.Name())!=fn||fn.Origin()!=fn||
		!p.StockPaths[fn.Pkg().Path()]||p.packageIDs[fn.Pkg()]!=0 {
		return nil,nil // translated/user packages retain their original bodies
	}
	kind:=typedIRSlicesEqualKind(0)
	switch fn.Name(){
	case "Equal":kind=typedIRSlicesEqual
	case "EqualFunc":kind=typedIRSlicesEqualFunc
	default:return nil,nil
	}
	if s.Kind!=IRSymbolFunc||!s.External||s.Type==0||int(s.Type)>=len(p.Types){
		return nil,fmt.Errorf("stock slices equality lacks concrete callable symbol")
	}
	origin,_:=fn.Type().(*types.Signature)
	sig,_:=p.Types[s.Type].Go.(*types.Signature)
	if origin==nil||sig==nil||origin.Recv()!=nil||sig.Recv()!=nil||origin.Variadic()||sig.Variadic()||
		typedIRParamLen(sig.TypeParams())!=0||sig.Results().Len()!=1||
		!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool]){
		return nil,fmt.Errorf("unexpected concrete stock slices equality signature")
	}
	wantParams,wantArgs:=2,2
	if kind==typedIRSlicesEqualFunc{wantParams,wantArgs=3,4}
	if sig.Params().Len()!=wantParams||typedIRParamLen(origin.TypeParams())!=wantArgs{
		return nil,fmt.Errorf("stock slices equality signature/type argument arity differs")
	}
	s1,s2:=sig.Params().At(0).Type(),sig.Params().At(1).Type()
	a,ok1:=s1.Underlying().(*types.Slice)
	b,ok2:=s2.Underlying().(*types.Slice)
	if !ok1||!ok2{return nil,fmt.Errorf("stock slices equality requires actual slice parameters")}
	e1,e2:=a.Elem(),b.Elem()
	var args []types.Type
	if kind==typedIRSlicesEqual{
		if !types.Identical(s1,s2)||!types.Identical(e1,e2)||!types.Comparable(e1){
			return nil,fmt.Errorf("stock Equal element/slice identity or comparability differs")
		}
		args=[]types.Type{s1,e1}
	}else{
		eq,ok:=sig.Params().At(2).Type().Underlying().(*types.Signature)
		if !ok||eq.Recv()!=nil||eq.Variadic()||typedIRParamLen(eq.TypeParams())!=0||
			eq.Params().Len()!=2||eq.Results().Len()!=1||
			!types.Identical(eq.Params().At(0).Type(),e1)||!types.Identical(eq.Params().At(1).Type(),e2)||
			!types.Identical(eq.Results().At(0).Type(),types.Typ[types.Bool]){
			return nil,fmt.Errorf("stock EqualFunc lacks actual typed equality callable")
		}
		args=[]types.Type{s1,s2,e1,e2}
	}
	// Already specialized by the common graph: refuse a live free
	// parameter rather than allowing a generic stock template through.
	dict:=newTypedIRSubstitution(types.NewContext(),nil)
	for _,arg:=range args{if _,err:=dict.Type(arg);err!=nil{return nil,err}}
	actual,err:=types.Instantiate(types.NewContext(),origin,args,true)
	if err!=nil{return nil,err}
	if !types.Identical(actual,sig){
		return nil,fmt.Errorf("actual stock slices instantiation differs from callable signature")
	}
	out:=&typedIRSlicesCall{kind:kind,symbol:id,signature:s.Type}
	for j:=0;j<sig.Params().Len();j++ {
		t,err:=typedIRSlicesExistingType(p,sig.Params().At(j).Type());if err!=nil{return nil,err}
		out.params=append(out.params,t)
	}
	out.elem1,err=typedIRSlicesExistingType(p,e1);if err!=nil{return nil,err}
	out.elem2,err=typedIRSlicesExistingType(p,e2);if err!=nil{return nil,err}
	return out,nil
}

func typedIRSlicesValueType(fn *IRFunction,v IRValueID)(IRTypeID,error) {
	if fn==nil||v==0||int(v)>=len(fn.Values)||fn.Values[v].ID!=v{
		return 0,fmt.Errorf("invalid checked slices operand value")
	}
	return fn.Values[v].Type,nil
}
func(p *preparedTypedIRSlicesEqual) validate(fn *IRFunction,i IRInstr,c *typedIRSlicesCall)error {
	if p==nil||c==nil||fn==nil||i.Symbol!=c.symbol||i.Instance==0||i.Instance!=c.instance||i.Callee!=0||i.Closure!=0||
		i.Receiver!=IRReceiverNone||len(i.Places)!=0||i.Ellipsis||i.Spread||
		!typedIRSlicesSameType(p.program,i.Type,c.signature){
		return fmt.Errorf("stock slices equality callable lacks actual instance/call signature")
	}
	switch i.Op{
	case IRFuncRef:
		if len(i.Inputs)!=0||len(i.Results)!=1{return fmt.Errorf("invalid stock slices function reference")}
		t,err:=typedIRSlicesValueType(fn,i.Results[0]);if err!=nil{return err}
		if !typedIRSlicesSameType(p.program,t,c.signature){return fmt.Errorf("stock slices function reference has different actual signature")}
	case IRCall:
		if len(i.Inputs)!=len(c.params)||len(i.Results)>1{return fmt.Errorf("invalid stock slices equality invocation arity")}
		for j,v:=range i.Inputs{
			t,err:=typedIRSlicesValueType(fn,v);if err!=nil{return err}
			if !typedIRSlicesSameType(p.program,t,c.params[j]){return fmt.Errorf("stock slices equality operand differs from checked formal")}
		}
		if len(i.Results)==1{
			t,err:=typedIRSlicesValueType(fn,i.Results[0]);if err!=nil{return err}
			if t==0||int(t)>=len(p.program.Types)||p.program.Types[t].Go==nil||!types.Identical(p.program.Types[t].Go,types.Typ[types.Bool]){
				return fmt.Errorf("stock slices equality result is not bool")
			}
		}
	default:return fmt.Errorf("stock slices equality requires an actual call or function reference")
	}
	return nil
}

// The common coordinator invokes this over the actual concrete functions
// after typed preparation (and any added dynamic-body fixed point).
// A stock import is recorded only for a proven actual typed use and
// authenticated source authority. The emitter consumes the same plan.
func(q *typedIRInterfacePlanner) prepareStandardSlices(goRoot,goVersion string)(*preparedTypedIRSlicesEqual,error) {
	if q==nil||q.program==nil{return nil,fmt.Errorf("missing checked slices provider source")}
	p:=&preparedTypedIRSlicesEqual{program:q.program,calls:map[IRSymbolID]*typedIRSlicesCall{},
		usedBy:map[*IRFunction]map[IRSymbolID]bool{}}
	var imports []struct{pk IRPackageID;symbol IRSymbolID}
	for _,fn:=range q.program.Functions{
		if fn==nil||len(fn.Blocks)==0{return nil,fmt.Errorf("missing concrete function block table during slices preparation")}
		for _,block:=range fn.Blocks[1:]{
			for _,i:=range block.Instrs{
				if i.Op!=IRCall&&i.Op!=IRFuncRef{continue}
				c:=p.calls[i.Symbol]
				if c==nil{
					var err error
					c,err=q.standardSlicesCall(i.Symbol);if err!=nil{return nil,err}
					if c==nil{continue}
					c.instance=i.Instance
				}
				if err:=p.validate(fn,i,c);err!=nil{return nil,irUnsupported(i.Span,"%s",err)}
				p.calls[i.Symbol]=c
				if p.usedBy[fn]==nil{p.usedBy[fn]=map[IRSymbolID]bool{}}
				if !p.usedBy[fn][i.Symbol]{
					p.usedBy[fn][i.Symbol]=true
					imports=append(imports,struct{pk IRPackageID;symbol IRSymbolID}{fn.Package,i.Symbol})
				}
			}
		}
	}
	if p.used(){
		if err:=typedIRPinSlicesEqualSource(goRoot,goVersion);err!=nil{return nil,err}
		for _,u:=range imports{if err:=q.recordStandardUse(u.pk,u.symbol);err!=nil{return nil,err}}
	}
	return p,nil
}

// Both call routes use the same sampled typed operands and the same
// Rust loop. Equal delegates its per-element comparison to the common
// Go equality expression, not a Rust blanket PartialEq or map-key check.
func(p *preparedTypedIRSlicesEqual) callExpr(e irRustEmitter,c *typedIRSlicesCall,args []string)(string,error) {
	if len(args)!=len(c.params){return "",fmt.Errorf("stock slices native argument arity differs")}
	switch c.kind{
	case typedIRSlicesEqual:
		rt,err:=e.rustType(c.elem1);if err!=nil{return "",err}
		eq,err:=e.memoryComparableExpr(c.elem1,"&_g_equal_a","&_g_equal_b")
		if err!=nil{return "",err}
		return fmt.Sprintf("crate::go_slices_equal::equal_by(%s, %s, |_g_equal_a: %s, _g_equal_b: %s| %s)",args[0],args[1],rt,rt,eq),nil
	case typedIRSlicesEqualFunc:
		return "crate::go_slices_equal::equal_func("+strings.Join(args,", ")+")",nil
	}
	return "",fmt.Errorf("invalid stock slices equality plan")
}
func(p *preparedTypedIRSlicesEqual) instruction(e irRustEmitter,i IRInstr)(string,bool,error) {
	if p==nil{return "",false,nil}
	c:=p.calls[i.Symbol]
	if c==nil{return "",false,nil}
	if p.program!=e.p||!p.usedBy[e.fn][i.Symbol]{
		return "",true,irUnsupported(i.Span,"stock slices equality lacks same prepared typed owner")
	}
	if err:=p.validate(e.fn,i,c);err!=nil{return "",true,irUnsupported(i.Span,"%s",err)}
	switch i.Op{
	case IRCall:
		args:=make([]string,len(i.Inputs))
		for j,v:=range i.Inputs{args[j]=e.value(v)+".clone()"}
		expr,err:=p.callExpr(e,c,args);if err!=nil{return "",true,err}
		out,err:=e.callableAssign(i,expr);return out,true,err
	case IRFuncRef:
		t,ok,err:=e.callableSignature(c.signature)
		if err!=nil{return "",true,err}
		if !ok{return "",true,irUnsupported(i.Span,"stock slices reference missing actual callable signature")}
		args,pattern,err:=e.callableClosureArgs(t);if err!=nil{return "",true,err}
		expr,err:=p.callExpr(e,c,args);if err!=nil{return "",true,err}
		out,err:=e.callableAssign(i,"crate::go_callable::Func::new(move |"+pattern+"| "+expr+")")
		return out,true,err
	}
	return "",true,irUnsupported(i.Span,"unsupported prepared stock slices operation")
}
