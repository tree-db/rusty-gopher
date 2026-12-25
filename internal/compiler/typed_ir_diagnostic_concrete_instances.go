package compiler

// Capture concrete original method/generic instances actually observed
// in the current checked demand graph. An original declaration may have
// several distinct concrete bodies; each gets its own fresh diagnostic
// transaction. Display names never identify a replacement or a type.
import (
	"fmt"
	"go/types"
)

type typedIRDiagnosticConcreteRoot struct {
	program *IRProgram
	decl typedIRDiagnosticDeclaration
	row typedIRDiagnosticInstance
	args []types.Type
	signature *types.Signature
	reason string
}

type typedIRDiagnosticConcreteResult struct {
	Instance typedIRDiagnosticInstance `json:"instance"`
	Status string `json:"status"`
	Failure *typedIRDiagnosticFailure `json:"failure,omitempty"`
	Reason string `json:"reason,omitempty"`
	Dependencies *typedIRDiagnosticDependencies `json:"dependencies,omitempty"`
}

// A fresh graph may retain checker-owned package/global nominal
// identities and structurally concrete arguments. A type argument that
// contains a function-local nominal identity could have been allocated
// by the old graph's generic substitution memo. Never reuse that
// instantiated identity as an independent root. Explicitly report it
// as unprobed instead.
func typedIRDiagnosticPortableConcreteType(t types.Type, seen map[types.Type]bool) bool {
	if t==nil{return false}
	t=types.Unalias(t)
	if seen[t]{return true}
	seen[t]=true
	check:=func(x types.Type)bool{return typedIRDiagnosticPortableConcreteType(x,seen)}
	switch x:=t.(type){
	case *types.Basic:
		return x.Kind()!=types.Invalid&&x.Info()&types.IsUntyped==0
	case *types.Named:
		origin:=x.Origin()
		if origin==nil||origin.Obj()==nil{return false}
		obj:=origin.Obj()
		if obj.Pkg()==nil{
			if obj.Parent()!=types.Universe||types.Universe.Lookup(obj.Name())!=obj{return false}
		}else if obj.Parent()!=obj.Pkg().Scope()||obj.Pkg().Scope().Lookup(obj.Name())!=obj{return false}
		args:=typedIRCopyTypeArgs(x.TypeArgs())
		if len(args)!=typedIRParamLen(origin.TypeParams()){return false}
		for _,arg:=range args{if !check(arg){return false}}
		return true
	case *types.Array:return check(x.Elem())
	case *types.Slice:return check(x.Elem())
	case *types.Pointer:return check(x.Elem())
	case *types.Chan:return check(x.Elem())
	case *types.Map:return check(x.Key())&&check(x.Elem())
	case *types.Struct:
		for i:=0;i<x.NumFields();i++{if !check(x.Field(i).Type()){return false}}
		return true
	case *types.Tuple:
		for i:=0;i<x.Len();i++{if !check(x.At(i).Type()){return false}}
		return true
	case *types.Signature:
		return typedIRParamLen(x.TypeParams())==0&&typedIRParamLen(x.RecvTypeParams())==0&&
			(x.Recv()==nil||check(x.Recv().Type()))&&(x.Params()==nil||check(x.Params()))&&(x.Results()==nil||check(x.Results()))
	case *types.Interface:
		for i:=0;i<x.NumEmbeddeds();i++{if !check(x.EmbeddedType(i)){return false}}
		for i:=0;i<x.NumExplicitMethods();i++{if !check(x.ExplicitMethod(i).Type()){return false}}
		return true
	default:
		return false
	}
}

func typedIRDiagnosticSameConcreteSignature(a,b *types.Signature)bool{
	if a==nil||b==nil||!types.Identical(a,b)||(a.Recv()==nil)!=(b.Recv()==nil)||
		typedIRParamLen(a.TypeParams())!=0||typedIRParamLen(a.RecvTypeParams())!=0||
		typedIRParamLen(b.TypeParams())!=0||typedIRParamLen(b.RecvTypeParams())!=0{
		return false
	}
	return a.Recv()==nil||types.Identical(a.Recv().Type(),b.Recv().Type())
}

// IR type interning deliberately ignores signature receiver identity.
// Bind the actual original receiver variable and concrete receiver type
// separately, rather than treating a matching signature as a method proof.
func typedIRDiagnosticConcreteReceiver(p *IRProgram,f *IRFunction,inst *typedIRInstance)bool{
	if p==nil||f==nil||inst==nil||inst.Origin==nil||inst.Signature==nil{return false}
	original,_:=inst.Origin.Type().(*types.Signature)
	if original==nil||(original.Recv()==nil)!=(inst.Signature.Recv()==nil){return false}
	if original.Recv()==nil{return f.Receiver==0}
	if f.Receiver==0||int(f.Receiver)>=len(p.Symbols){return false}
	symbol:=p.Symbols[f.Receiver]
	return symbol.ID==f.Receiver&&symbol.Object==original.Recv()&&symbol.Kind==IRSymbolVar&&
		!symbol.Global&&symbol.Type!=0&&int(symbol.Type)<len(p.Types)&&p.Types[symbol.Type].Go!=nil&&
		types.Identical(p.Types[symbol.Type].Go,inst.Signature.Recv().Type())
}

func typedIRDiagnosticConcreteRoots(b *typedIRInstanceBindings) map[string][]typedIRDiagnosticConcreteRoot {
	out:=map[string][]typedIRDiagnosticConcreteRoot{}
	if b==nil||b.Program==nil||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances){return out}
	p:=b.Program
	// Program function roster is demand/source ordered, not a map
	// iteration. Keep the actual original graph's distinct instances.
	for _,f:=range p.Functions{
		if f==nil||f.Closure!=0||f.ManualAdapter!=0{continue}
		row,err:=typedIRDiagnosticInstanceForFunction(b,f)
		if err!=nil||row.origin==nil||(row.Role!="method"&&row.Role!="generic_template"){continue}
		inst:=b.Graph.Instance(f.Instance)
		if inst==nil||inst.External||inst.Manual!=nil||inst.Decl==nil{
			continue
		}
		decl,err:=typedIRDiagnosticDeclarationFor(p,f.File,inst.Decl)
		if err!=nil||decl.origin!=row.origin||decl.ID!=row.DeclarationID{continue}
		// The canonical IR signature type may retain another equivalent
		// signature's parameter names, or omit this receiver. Display the
		// actual checked concrete instance, not that canonical spelling.
		row.Signature=typedIRDiagnosticTypeDisplay(inst.Signature)
		root:=typedIRDiagnosticConcreteRoot{program:p,decl:decl,row:row,args:append([]types.Type(nil),inst.Args...),signature:inst.Signature}
		if !typedIRDiagnosticConcreteReceiver(p,f,inst){
			root.reason="unproved actual concrete receiver source/type identity"
		}else if err=root.validate(p);err!=nil{root.reason=err.Error()}
		out[row.DeclarationID]=append(out[row.DeclarationID],root)
	}
	return out
}

func(root typedIRDiagnosticConcreteRoot) validate(p *IRProgram)error{
	fail:=func()error{return fmt.Errorf("concrete diagnostic root lacks exact independent original source/type identity")}
	if p==nil||root.program!=p||root.decl.origin==nil||root.decl.decl==nil||
		root.decl.origin!=root.row.origin||root.row.Closure!=0||root.row.ManualOwned||
		root.row.DeclarationID!=root.decl.ID||root.row.Role!=root.decl.Role||
		root.row.Role!="method"&&root.row.Role!="generic_template"||
		root.decl.decl.Body==nil||root.row.Span.File==0||root.signature==nil{
		return fail()
	}
	actual,err:=typedIRDiagnosticDeclarationFor(p,root.row.Span.File,root.decl.decl)
	if err!=nil||actual.origin!=root.decl.origin||actual.ID!=root.decl.ID||
		actual.GoSHA256!=root.decl.GoSHA256||actual.DeclarationSHA256!=root.decl.DeclarationSHA256||
		actual.BodySHA256!=root.decl.BodySHA256||actual.GoFile!=root.decl.GoFile||
		p.Span(root.row.Span.File,actual.decl)!=root.row.Span||len(root.row.TypeArguments)!=len(root.args)||
		root.row.Signature!=typedIRDiagnosticTypeDisplay(root.signature){return fail()}
	originSig,_:=actual.origin.Type().(*types.Signature)
	if originSig==nil||
		len(root.args)!=typedIRParamLen(originSig.TypeParams())+typedIRParamLen(originSig.RecvTypeParams())||
		(root.signature.Recv()==nil)!=(originSig.Recv()==nil)||!typedIRDiagnosticSameConcreteSignature(root.signature,root.signature){
		return fail()
	}
	for i,arg:=range root.args{
		if root.row.TypeArguments[i]!=typedIRDiagnosticTypeDisplay(arg){return fail()}
		if !typedIRDiagnosticPortableConcreteType(arg,map[types.Type]bool{}){
			return fmt.Errorf("concrete diagnostic argument includes an unproved local nominal or nonconcrete type; fresh instance not attempted")
		}
	}
	return nil
}

func(t *typedIRDiagnosticTxn) probeConcreteDiagnosticRows(d typedIRDiagnosticDeclaration) []typedIRDiagnosticConcreteResult{
	roots:=t.concreteProbeRoots[d.ID]
	out:=make([]typedIRDiagnosticConcreteResult,0,len(roots))
	for _,root:=range roots{
		row:=typedIRDiagnosticConcreteResult{Instance:root.row,Status:"unprobed",Reason:root.reason}
		if row.Reason==""{
			if root.decl.origin!=d.origin||root.decl.ID!=d.ID{
				row.Reason="different observed concrete declaration"
			}else if scratch,err:=typedIRNewConcreteBodyDiagnosticScratch(t.program,root);err!=nil{
				row.Reason="independent concrete graph not formed: "+err.Error()
			}else if result,err:=scratch.probeConcrete(root);err!=nil{
				row.Reason="independent concrete body not proved: "+err.Error()
			}else if result.failure!=nil{
				if failure:=t.probeFailure(d,result);failure!=nil{
					row.Status="direct_failure"
					row.Failure=failure
				}else{row.Reason="concrete refusal has no exact original source-region receipt"}
			}else if result.stage=="local_ir_checked"&&result.function!=nil&&result.bindings!=nil{
				deps:=typedIRDiagnosticDependencies{Known:[]typedIRDiagnosticDependency{},Unresolved:[]typedIRDiagnosticUnresolved{}}
				valid:=true
				for _,frame:=range result.frames{
					facts,err:=typedIRDiagnosticDirectDependencies(result.bindings,frame)
					if err!=nil{valid=false;break}
					deps.Known=append(deps.Known,facts.Known...)
					deps.Unresolved=append(deps.Unresolved,facts.Unresolved...)
				}
				if valid{
					row.Status="local_ir_checked"
					row.Dependencies=&deps
				}else{row.Reason="locally verified concrete body lacks exact dependency identity"}
			}else{row.Reason="independent concrete body returned no supported diagnostic result"}
		}
		out=append(out,row)
	}
	return out
}

func typedIRDiagnosticGroupConcrete(row *typedIRDiagnosticFunctionRow,instances []typedIRDiagnosticConcreteResult,normal Reject,stage string)bool{
	row.InstanceDiagnostics=instances
	allChecked:=len(instances)!=0
	matched:=false
	for _,instance:=range instances{
		if instance.Status!="local_ir_checked"{allChecked=false}
		if instance.Failure!=nil{
			if row.Failure==nil{row.Failure=instance.Failure}
			if instance.Failure.Reject==normal&&(stage=="lower"||stage=="verify"){matched=true}
		}
	}
	if row.Failure!=nil{
		row.Status="direct_failure";row.Reason=""
		// Never project this onto another specialization or a
		// declaration-level transitive dependency path.
	}else if allChecked{
		row.Status="local_ir_checked";row.Reason="all observed concrete instances locally checked; unobserved instances not claimed"
	}else if len(instances)!=0{
		row.Reason="one or more observed concrete instances remain unprobed"
	}
	return matched
}
