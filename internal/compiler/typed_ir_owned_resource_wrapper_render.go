package compiler

// Candidate-only automatic Rust bridge rendering for the first checked
// persistent resource subset. This is not normal IR or Go interface
// emission. The caller supplies exact checked Rust preview carrier paths;
// a final emitter must join those to actual generated Go representation.
// The bridge itself owns receiver/parent lifecycle and source error-role
// selection, not the hand body or a package-specific source recognizer.
import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strings"
)

type typedIROwnedLifecycleWrapperSpec struct {
	Contract *typedIROwnedLifecycleContract
	Role string // explicit Rust function stem
	Hand string // exact named function in the separate hand module
}
type typedIROwnedLifecycleWrapperInput struct {
	Owner,Child *types.Named
	Contracts []*typedIROwnedLifecycleContract // complete checked interface roster
	Wrappers []typedIROwnedLifecycleWrapperSpec // selected actual preview bridge subset
	HandModule,OwnerState,ChildState string
	RecordCarriers map[*types.Named]string // preview only, explicit source checked nominal
}
type typedIROwnedLifecycleWrapperArtifact struct {
	Rust []byte
	Roots []string // stable checked package#global source identities
	DeclarationIDs []string
}

func typedIROwnedLifecycleRustIdent(s string)bool{
	if s==""{return false}
	switch s {
	case "as","break","const","continue","crate","else","enum","extern","false","fn","for","if","impl","in","let","loop","match","mod","move","mut","pub","ref","return","self","Self","static","struct","super","trait","true","type","unsafe","use","where","while","async","await","dyn","abstract","become","box","do","final","macro","override","priv","typeof","unsized","virtual","yield","try","gen":return false
	}
	for j,r:=range s{
		if !(r>='a'&&r<='z'||r>='A'&&r<='Z'||r=='_'||j>0&&r>='0'&&r<='9'){return false}
	}
	return s!="_"
}
// These concrete names are the existing generated module's imported
// runtime helpers or declarations. Keep this exact roster in sync
// with the emitted expressions/imports so a user-selected function
// cannot shadow its own bridge. Valid existing roles emit identical
// bytes; the renderer does not silently rename them.
func typedIROwnedLifecycleWrapperRole(s string)bool{
 if !typedIRManualLocalResourceRole(s)||!typedIROwnedLifecycleRustIdent(s){return false}
 switch s{
 case "new_local_resource","checked_resource_read","checked_resource_write","checked_idempotent_retire",
  "construct_derived_resource","checked_derived_read","checked_derived_write","checked_derived_retire",
  "materialize_owned_bytes","Outcome","ReceiverErrorPolicy","RetireAction","RetirePolicy","DerivedState","DerivedHandle","OwnedBytes",
  "LocalResourceHandle","LocalResourceOperationFault","Slice","Owner","Child","RootRole":
  return false
 }
 return true
}
func typedIROwnedLifecycleRustPath(s string)bool{
	parts:=strings.Split(s,"::")
	if len(parts)<2||parts[0]!="crate"{return false}
	for _,part:=range parts[1:]{if !typedIROwnedLifecycleRustIdent(part){return false}}
	return true
}
func typedIROwnedLifecycleRustScalar(t types.Type)(string,bool){
	s,ok:=typedIRManualLocalResourceScalar(t)
	if !ok{return "",false}
	switch s{
	case "bool":return "bool",true
	case "int","int64":return "i64",true
	case "int8":return "i8",true
	case "int16":return "i16",true
	case "int32":return "i32",true
	case "uint","uint64":return "u64",true
	case "uint8":return "u8",true
	case "uint16":return "u16",true
	case "uint32":return "u32",true
	}
	// Raw strings, visible byte arguments and nested generated values
	// need their actual ordinary Go carrier bridge, not a Rust guess.
	return "",false
}

// Direct checked returned error roots in the original body. Earlier
// source-only guard proof identifies the nil/retired mapping; this
// separate check prevents other hand errors being silently accepted.
// Delegated tuple returns, nonzero error values and implicit named
// returns deliberately need a later checked proof.
func typedIROwnedLifecycleReturnRoots(p *IRProgram,c *typedIROwnedLifecycleContract)([]*types.Var,error){
	fail:=func()([]*types.Var,error){return nil,fmt.Errorf("unproved exact direct returned source error roles")}
	if p==nil||c==nil||c.Origin==nil{return fail()}
	pkg,_,d,err:=typedIROwnedLifecycleSource(p,c.Origin)
	if err!=nil{return nil,err}
	if d!=c.Declaration.decl||pkg.Info==nil{return fail()}
	sig:=c.Origin.Type().(*types.Signature)
	num:=sig.Results().Len()
	if num==0||!types.Identical(sig.Results().At(num-1).Type(),types.Universe.Lookup("error").Type()){return fail()}
	if c.Mode=="construct_owned"||c.Mode=="derive_owned_interface"{
		if err:=typedIROwnedLifecycleDirectFreshReturns(p,c);err!=nil{return nil,err}
	}
	roots:=map[*types.Var]bool{}
	ok:=true;success:=false
	ast.Inspect(d.Body,func(n ast.Node)bool{
		if !ok||n==nil{return false}
		if _,nested:=n.(*ast.FuncLit);nested{return false}
		ret,isReturn:=n.(*ast.ReturnStmt);if !isReturn{return true}
		if len(ret.Results)!=num{ok=false;return false}
		if typedIROwnedLifecycleNil(pkg.Info,ret.Results[num-1]){
			if (c.Mode=="construct_owned"||c.Mode=="derive_owned_interface")&&typedIROwnedLifecycleNil(pkg.Info,ret.Results[0]){ok=false;return false}
			success=true;return false
		}
		id,yes:=ast.Unparen(ret.Results[num-1]).(*ast.Ident)
		if !yes{ok=false;return false}
		root,yes:=pkg.Info.Uses[id].(*types.Var)
		if !yes||root.Pkg()!=pkg.Type||root.Parent()!=pkg.Type.Scope()||pkg.Type.Scope().Lookup(root.Name())!=root||
			!types.Identical(root.Type(),types.Universe.Lookup("error").Type()){ok=false;return false}
		for j:=0;j<num-1;j++{if !typedIROwnedLifecycleZero(pkg.Info,ret.Results[j],sig.Results().At(j).Type()){ok=false;return false}}
		roots[root]=true
		return false
	})
	if !ok||!success{return fail()}
	var out []*types.Var
	for root:=range roots{out=append(out,root)}
	sort.Slice(out,func(i,j int)bool{return out[i].Name()<out[j].Name()})
	return out,nil
}

// The owned byte materializer deliberately chooses a fresh backing with
// Go capacity == length. A []byte signature or policy label alone cannot
// justify that choice. Prove the direct original successful return paths:
// nil, exact fresh slice literal, or one fresh make(len) followed by the
// exact original copy and return of that otherwise unobserved local.
func typedIROwnedLifecycleFreshByteReturns(p *IRProgram,c *typedIROwnedLifecycleContract)error{
	fail:=func()error{return fmt.Errorf("unproved original owned bytes fresh backing and exact capacity")}
	if p==nil||c==nil||c.Origin==nil{return fail()}
	sig:=c.Origin.Type().(*types.Signature)
	bytesType:=types.NewSlice(types.Typ[types.Uint8])
	if sig.Results().Len()!=2||!types.Identical(sig.Results().At(0).Type(),bytesType)||!types.Identical(sig.Results().At(1).Type(),types.Universe.Lookup("error").Type()){return fail()}
	pkg,_,d,err:=typedIROwnedLifecycleSource(p,c.Origin)
	if err!=nil||pkg.Info==nil||d!=c.Declaration.decl{return fail()}
	info:=pkg.Info
	parents:=typedIRManualLocalReadonlyParents(d.Body)
	builtin:=func(expr ast.Expr,name string)(*ast.CallExpr,bool){
		call,ok:=ast.Unparen(expr).(*ast.CallExpr);if !ok{return nil,false}
		id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
		return call,ok&&info.Uses[id]==types.Universe.Lookup(name)
	}
	good:=true;found:=false
	ast.Inspect(d.Body,func(n ast.Node)bool{
		if !good||n==nil{return false}
		if _,ok:=n.(*ast.FuncLit);ok{return false}
		ret,ok:=n.(*ast.ReturnStmt);if !ok{return true}
		if len(ret.Results)!=2{good=false;return false}
		if !typedIROwnedLifecycleNil(info,ret.Results[1]){return false}
		found=true
		expr:=ast.Unparen(ret.Results[0])
		if typedIROwnedLifecycleNil(info,expr){return false}
		if lit,ok:=expr.(*ast.CompositeLit);ok&&types.Identical(info.TypeOf(lit),bytesType){return false}
		id,ok:=expr.(*ast.Ident)
		if !ok{good=false;return false}
		v,ok:=info.Uses[id].(*types.Var)
		block,bok:=parents[ret].(*ast.BlockStmt)
		if !ok||!bok||!types.Identical(v.Type(),bytesType){good=false;return false}
		at:=-1
		for j,stmt:=range block.List{if stmt==ret{at=j;break}}
		if at<2{good=false;return false}
		decl,ok:=block.List[at-2].(*ast.AssignStmt)
		if !ok||decl.Tok!=token.DEFINE||len(decl.Lhs)!=1||len(decl.Rhs)!=1{good=false;return false}
		bind,ok:=ast.Unparen(decl.Lhs[0]).(*ast.Ident)
		if !ok||info.Defs[bind]!=v{good=false;return false}
		makeCall,ok:=builtin(decl.Rhs[0],"make")
		if !ok||len(makeCall.Args)!=2||!types.Identical(info.TypeOf(makeCall),bytesType){good=false;return false}
		copyStmt,ok:=block.List[at-1].(*ast.ExprStmt)
		if !ok{good=false;return false}
		copyCall,ok:=builtin(copyStmt.X,"copy")
		if !ok||len(copyCall.Args)!=2{good=false;return false}
		copyDst,ok:=ast.Unparen(copyCall.Args[0]).(*ast.Ident)
		if !ok||info.Uses[copyDst]!=v{good=false;return false}
		uses:=0
		for use,obj:=range info.Uses{
			if obj==v{
				if use!=copyDst&&use!=id{good=false;return false}
				uses++
			}
		}
		if uses!=2{good=false}
		return false
	})
	if !good||!found{return fail()}
	return nil
}

func typedIROwnedLifecycleRenderCandidate(p *IRProgram,in typedIROwnedLifecycleWrapperInput)(*typedIROwnedLifecycleWrapperArtifact,error){
	fail:=func(reason string)(*typedIROwnedLifecycleWrapperArtifact,error){return nil,fmt.Errorf("unproved owned lifecycle wrapper candidate: %s",reason)}
	if p==nil||p.IntBits!=64||in.Owner==nil||in.Child==nil||in.Child==in.Owner||len(in.Wrappers)==0||
		!typedIROwnedLifecycleRustPath(in.HandModule)||!typedIROwnedLifecycleRustPath(in.OwnerState)||!typedIROwnedLifecycleRustPath(in.ChildState){return fail("actual 64-bit selected resource and explicit Rust preview paths")}
	if err:=typedIROwnedLifecycleLayoutFence(p,in.Owner,in.Child,in.Contracts);err!=nil{return nil,err}
	all:=map[*typedIROwnedLifecycleContract]bool{}
	var derive,ownerClose,childClose *typedIROwnedLifecycleContract
	childMethods:=[]*typedIROwnedLifecycleContract{}
	for _,c:=range in.Contracts{
		if all[c]{return fail("distinct complete checked contract objects")};all[c]=true
		if c.Owner==in.Child{childMethods=append(childMethods,c)}
		switch c.Mode{
		case "derive_owned_interface":if derive!=nil||c.Owner!=in.Owner||c.Derived!=in.Child{return fail("one exact derived interface relation")};derive=c
		case "retire_idempotent":
			if c.Owner==in.Owner{if ownerClose!=nil{return fail("one exact owner retirement")};ownerClose=c}else if c.Owner==in.Child{if childClose!=nil{return fail("one exact child retirement")};childClose=c}
		}
	}
	if derive==nil||ownerClose==nil||childClose==nil{return fail("complete derived owner and retire contract")}
	if err:=typedIROwnedLifecycleDerivedMethods(derive,childMethods);err!=nil{return nil,err}
	parent,err:=typedIROwnedLifecycleDirectParentCapture(p,derive);if err!=nil{return nil,err}
	oc,err:=typedIROwnedLifecycleGuardFor(p,ownerClose,nil,nil);if err!=nil{return nil,err}
	cc,err:=typedIROwnedLifecycleGuardFor(p,childClose,nil,nil);if err!=nil{return nil,err}
	if err:=typedIROwnedLifecycleDirectBoolRetire(p,oc);err!=nil{return nil,err}
	if err:=typedIROwnedLifecycleDirectBoolRetire(p,cc);err!=nil{return nil,err}
	if err:=typedIROwnedLifecycleStableFields(p,in.Owner,in.Child,in.Contracts,parent,oc,cc);err!=nil{return nil,err}
	names:=map[string]bool{}
	seen:=map[*typedIROwnedLifecycleContract]bool{}
	rootByName:=map[string]*types.Var{}
	rootFor:=map[*typedIROwnedLifecycleContract][]*types.Var{}
	guardFor:=map[*typedIROwnedLifecycleContract]*typedIROwnedLifecycleGuard{}
	for _,spec:=range in.Wrappers{
		c:=spec.Contract
		if !all[c]||seen[c]||!typedIROwnedLifecycleWrapperRole(spec.Role)||!typedIRManualLocalResourceRole(spec.Hand)||!typedIROwnedLifecycleRustIdent(spec.Hand)||names[spec.Role]{return fail("exact distinct selected wrapper role and hand operation")}
		seen[c]=true;names[spec.Role]=true
		switch c.Mode{
		case "construct_owned":
			if c.Owner!=in.Owner{return fail("constructor must own original parent")}
		case "retire_idempotent":
			if c!=ownerClose&&c!=childClose{return fail("checked exact retirement")}
		case "read_owned","write_owned","write_error","derive_owned_interface":
			var g *typedIROwnedLifecycleGuard
			if c.Owner==in.Child{g,err=typedIROwnedLifecycleGuardFor(p,c,parent,oc.Closed)}else{g,err=typedIROwnedLifecycleGuardFor(p,c,nil,nil)}
			if err!=nil{return nil,err}
			if g.SourceError==nil||c.Owner==in.Owner&&g.Closed!=oc.Closed||c.Owner==in.Child&&g.Closed!=cc.Closed{return fail("exact checked resource closed-state identity")}
			guardFor[c]=g
		default:return fail("wrapper mode requires additional actual source/IR proof")
		}
		roots,err:=typedIROwnedLifecycleReturnRoots(p,c);if err!=nil{return nil,err}
		if c.Mode=="read_owned"||c.Mode=="write_owned"{
			sig:=c.Origin.Type().(*types.Signature)
			if types.Identical(sig.Results().At(0).Type(),types.NewSlice(types.Typ[types.Uint8])){
				if err:=typedIROwnedLifecycleFreshByteReturns(p,c);err!=nil{return nil,err}
			}
		}
		if g:=guardFor[c];g!=nil{
			have:=false;for _,root:=range roots{if root==g.SourceError{have=true}};if !have{return fail("guard source root missing from exact returned roots")}
		}
		for _,root:=range roots{
			if !typedIROwnedLifecycleRustIdent(root.Name())||rootByName[root.Name()]!=nil&&rootByName[root.Name()]!=root{return fail("distinct readable exact root role names")}
			rootByName[root.Name()]=root
		}
		rootFor[c]=roots
	}
	rootNames:=make([]string,0,len(rootByName));for n:=range rootByName{rootNames=append(rootNames,n)};sort.Strings(rootNames)
	artifact:=&typedIROwnedLifecycleWrapperArtifact{Roots:[]string{},DeclarationIDs:[]string{}}
	var out strings.Builder
	out.WriteString("// Candidate generated checked owned-resource bridges. No ordinary interface emission.\n")
	out.WriteString("use crate::go_native_owned_resource_lifecycle::*;\nuse crate::go_native_local_resource::{LocalResourceHandle,new_local_resource};\nuse crate::go_native_readonly_snapshot::LocalResourceOperationFault;\nuse crate::go_memory::Slice;\n")
	fmt.Fprintf(&out,"pub(crate) type Owner = LocalResourceHandle<%s>;\npub(crate) type Child = DerivedHandle<%s,%s>;\n",in.OwnerState,in.OwnerState,in.ChildState)
	out.WriteString("#[derive(Clone,Copy,Debug,PartialEq,Eq)]\npub(crate) enum RootRole {\n")
	for _,n:=range rootNames{root:=rootByName[n];artifact.Roots=append(artifact.Roots,root.Pkg().Path()+"#"+root.Name());fmt.Fprintf(&out,"    %s,\n",n)}
	out.WriteString("}\n")
	receiverPolicy:=func(g *typedIROwnedLifecycleGuard)string{
		x:="RootRole::"+g.SourceError.Name()
		return "ReceiverErrorPolicy { nil: Some("+x+"), retired: Some("+x+") }"
	}
	retirePolicy:="RetirePolicy { nil: RetireAction::Success, retired: RetireAction::Success }"
	for _,spec:=range in.Wrappers{
		c:=spec.Contract;artifact.DeclarationIDs=append(artifact.DeclarationIDs,c.Declaration.ID)
		sig:=c.Origin.Type().(*types.Signature)
		args,params:=[]string{},[]string{}
		if sig.Recv()!=nil{
			t:="Owner";if c.Owner==in.Child{t="Child"};params=append(params,"receiver: &"+t)
		}
		for j:=0;j<sig.Params().Len();j++{
			t:=sig.Params().At(j).Type()
			rust,ok:=typedIROwnedLifecycleRustScalar(t)
			if !ok{
				n,ok:=types.Unalias(t).(*types.Named)
				if !ok{return fail("actual argument needs ordinary carrier bridge")}
				if _,ok:=n.Underlying().(*types.Struct);!ok{return fail("actual named preview record carrier")}
				rust=in.RecordCarriers[n]
				if !typedIROwnedLifecycleRustPath(rust){return fail("missing explicit checked preview record carrier")}
			}
			arg:=fmt.Sprintf("a%d",j);args=append(args,arg);params=append(params,arg+": "+rust)
		}
		hand:=in.HandModule+"::"+spec.Hand
		joined:=func(prefix ...string)string{return strings.Join(append(append([]string{},prefix...),args...),", ")}
		var expression,result,success string
		switch c.Mode{
		case "construct_owned":
			result="Owner";expression=hand+"("+joined()+")";success="Outcome::Success(new_local_resource(value))"
		case "derive_owned_interface":
			result="Child";expression="construct_derived_resource(receiver, "+receiverPolicy(guardFor[c])+", |state| "+hand+"("+joined("state")+"))";success="Outcome::Success(value)"
		case "retire_idempotent":
			result="()";helper:="checked_idempotent_retire";if c.Owner==in.Child{helper="checked_derived_retire"}
			expression=helper+"(receiver, "+retirePolicy+", |state| "+hand+"(state))";success="Outcome::Success(value)"
		case "read_owned","write_owned","write_error":
			if c.Mode=="write_error"{result="()";success="Outcome::Success(value)"}else{
				t:=sig.Results().At(0).Type()
				if types.Identical(t,types.NewSlice(types.Typ[types.Uint8])){
					result="Slice<u8>";success="match materialize_owned_bytes(value) { Ok(bytes) => Outcome::Success(bytes), Err(fault) => Outcome::Unsupported(fault) }"
				}else{
					var ok bool;result,ok=typedIROwnedLifecycleRustScalar(t);if !ok{return fail("actual result needs ordinary carrier bridge")};success="Outcome::Success(value)"
				}
			}
			g:=guardFor[c];write:=c.Mode!="read_owned"
			if c.Owner==in.Child{
				helper:="checked_derived_read";if write{helper="checked_derived_write"}
				// The direct original source guard verifies the same
				// sentinel for both the child and its checked parent.
				expression=helper+"(receiver, "+receiverPolicy(g)+", "+receiverPolicy(g)+", |parent, state| "+hand+"("+joined("parent","state")+"))"
			}else{
				helper:="checked_resource_read";if write{helper="checked_resource_write"}
				expression=helper+"(receiver, "+receiverPolicy(g)+", |state| "+hand+"("+joined("state")+"))"
			}
		default:return fail("unsupported exact preview wrapper")
		}
		fmt.Fprintf(&out,"\n// %s\npub(crate) fn %s(%s) -> Outcome<%s,RootRole> {\n    match %s {\n        Outcome::Success(value) => %s,\n",
			c.Declaration.ID,spec.Role,strings.Join(params,", "),result,expression,success)
		for _,root:=range rootFor[c]{
			fmt.Fprintf(&out,"        Outcome::SourceError(role @ RootRole::%s) => Outcome::SourceError(role),\n",root.Name())
		}
		out.WriteString("        Outcome::SourceError(_) => Outcome::Unsupported(LocalResourceOperationFault::Unsupported(\"unselected source error role\")),\n        Outcome::Unsupported(fault) => Outcome::Unsupported(fault),\n    }\n}\n")
	}
	artifact.Rust=[]byte(out.String());return artifact,nil
}
