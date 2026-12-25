package compiler

// Candidate-only checked ABI for persistent owned local resources. This is
// deliberately separate from v1 resource admission and all v1-v6 manual
// function contracts. A successful shape proof does not authorize omission,
// a dynamic method root, an external provider, or Rust emission.
import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type typedIROwnedLifecycleContract struct {
	Declaration typedIRDiagnosticDeclaration
	Mode string
	ABI string
	Origin *types.Func
	Owner *types.Named
	Derived *types.Named
	Interface *types.Interface
}

func typedIROwnedLifecycleNominal(n *types.Named) (string, bool) {
	if n==nil || n.Origin()!=n || n.Obj()==nil || n.Obj().IsAlias() ||
		n.Obj().Pkg()==nil || n.Obj().Pkg().Path()=="" || n.Obj().Parent()!=n.Obj().Pkg().Scope() ||
		n.Obj().Pkg().Scope().Lookup(n.Obj().Name())!=n.Obj() ||
		typedIRParamLen(n.TypeParams())!=0 || n.TypeArgs().Len()!=0 { return "",false }
	return n.Obj().Pkg().Path()+"#"+n.Obj().Name(),true
}

func typedIROwnedLifecycleSource(p *IRProgram, origin *types.Func)(*Package,IRFileID,*ast.FuncDecl,error){
	fail:=func()(*Package,IRFileID,*ast.FuncDecl,error){return nil,0,nil,fmt.Errorf("missing exact checked owned-resource declaration")}
	if p==nil||p.Compiler==nil||origin==nil||origin.Pkg()==nil||origin.Origin()!=origin||
		!token.IsIdentifier(origin.Name())||origin.Name()=="_"||origin.Name()=="init"||origin.Name()=="main"{return fail()}
	id:=p.packageIDs[origin.Pkg()]
	if id==0||int(id)>=len(p.Packages){return fail()}
	pkg:=p.SourcePackage(id)
	if pkg==nil||pkg.Type!=origin.Pkg()||pkg.Info==nil{return fail()}
	var found *ast.FuncDecl
	var fileID IRFileID
	for _,f:=range pkg.Files{
		if f==nil{return fail()}
		fid:=p.fileIDs[f]
		if fid==0||int(fid)>=len(p.Files)||p.Files[fid].AST!=f||p.Files[fid].Package!=id{return fail()}
		for _,node:=range f.Decls{
			d,ok:=node.(*ast.FuncDecl)
			if !ok||d.Name==nil||pkg.Info.Defs[d.Name]!=origin{continue}
			if found!=nil||d.Body==nil{return fail()}
			found,fileID=d,fid
		}
	}
	if found==nil{return fail()}
	return pkg,fileID,found,nil
}

// Canonical interface member signature shape, independent of parameter
// names and Go printer display. This shape is still not an operation
// grant; each member must separately join its selected concrete ABI.
func typedIROwnedLifecycleInterfaceMethodShape(fn *types.Func)([]any,error){
	if fn==nil{return nil,fmt.Errorf("missing checked derived interface method")}
	sig,ok:=fn.Type().(*types.Signature)
	if !ok||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return nil,fmt.Errorf("unsupported checked derived interface method signature")}
	shape:=[]any{}
	errType:=types.Universe.Lookup("error").Type()
	for _,tuple:=range []*types.Tuple{sig.Params(),sig.Results()}{
		parts:=[]any{}
		for i:=0;i<tuple.Len();i++{
			t:=tuple.At(i).Type()
			switch{
			case types.Identical(t,errType):parts=append(parts,[]any{"checked_error"})
			case types.Identical(t,types.NewSlice(types.Typ[types.Uint8])):parts=append(parts,[]any{"byte_slice"})
			default:
				row,err:=typedIRManualMaintenanceType(t,false,map[types.Type]bool{})
				if err!=nil{return nil,err}
				parts=append(parts,row)
			}
		}
		shape=append(shape,parts)
	}
	return shape,nil
}

func typedIROwnedLifecycleContractFor(p *IRProgram, owner *types.Named, origin *types.Func,
	mode string, derived *types.Named)(*typedIROwnedLifecycleContract,error){
	fail:=func()(*typedIROwnedLifecycleContract,error) { return nil,fmt.Errorf("unsupported checked owned-resource lifecycle ABI: %s",mode) }
	ownerID,ok:=typedIROwnedLifecycleNominal(owner)
	if !ok || origin==nil || origin.Origin()!=origin || origin.Pkg()!=owner.Obj().Pkg(){return fail()}
	if _,ok:=owner.Underlying().(*types.Struct);!ok{return fail()}
	pkg,file,decl,err:=typedIROwnedLifecycleSource(p,origin)
	if err!=nil{return nil,err}
	row,err:=typedIRDiagnosticDeclarationFor(p,file,decl)
	if err!=nil{return nil,err}
	if row.origin!=origin || pkg.Type!=origin.Pkg() || row.BodySHA256=="" || row.Generic{return fail()}
	sig,_:=origin.Type().(*types.Signature)
	if sig==nil || sig.Variadic() || typedIRParamLen(sig.TypeParams())!=0 || typedIRParamLen(sig.RecvTypeParams())!=0{return fail()}
	ptr:=types.NewPointer(owner)
	if mode=="construct_owned" {
		if sig.Recv()!=nil || row.Role!="function" || origin.Parent()!=origin.Pkg().Scope() ||
			origin.Pkg().Scope().Lookup(origin.Name())!=origin{return fail()}
	}else{
		if sig.Recv()==nil || row.Role!="method" || !row.Pointer || !types.Identical(sig.Recv().Type(),ptr){return fail()}
		sel:=types.NewMethodSet(ptr).Lookup(origin.Pkg(),origin.Name())
		if sel==nil || sel.Obj()!=origin || len(sel.Index())!=1 || !types.Identical(sel.Recv(),ptr){return fail()}
	}
	args:=[]any{}
	for j:=0;j<sig.Params().Len();j++{
		t:=sig.Params().At(j).Type()
		if types.Identical(t,types.NewSlice(types.Typ[types.Uint8])){
			args=append(args,[]any{"visible_bytes"})
			continue
		}
		// Reuse the canonical byte-preserving deep value encoding;
		// arbitrary pointers, interfaces, maps and callbacks are not
		// substituted by a string description or silently ignored.
		shape,err:=typedIRManualMaintenanceType(t,false,map[types.Type]bool{})
		if err!=nil{return nil,err}
		args=append(args,[]any{"value",shape})
	}
	errorType:=types.Universe.Lookup("error").Type()
	result:=sig.Results()
	results:=[]any{}
	var iface *types.Interface
	switch mode{
	case "construct_owned":
		if derived!=nil || result.Len()!=2 || !types.Identical(result.At(0).Type(),ptr) || !types.Identical(result.At(1).Type(),errorType){return fail()}
		results=append(results,[]any{"fresh_owned_pointer",ownerID},"checked_error")
	case "read_owned","write_owned","read_view":
		// read_view selects a proposed source-observed borrow policy.
		// Go []byte is mutable and can expose nil/cap/backing identity;
		// this signature shape proves neither readonly nor lifetime.
		if derived!=nil || result.Len()!=2 || !types.Identical(result.At(1).Type(),errorType){return fail()}
		t:=result.At(0).Type()
		if types.Identical(t,types.NewSlice(types.Typ[types.Uint8])){
			if mode=="read_view"{results=append(results,"borrowed_readonly_bytes","checked_error")}else{results=append(results,"fresh_owned_bytes","checked_error")}
		}else if s,ok:=typedIRManualLocalResourceScalar(t);ok&&mode!="read_view"{
			results=append(results,[]any{"value",s},"checked_error")
		}else{return fail()}
	case "observe_scalar":
		if derived!=nil || result.Len()!=1{return fail()}
		s,ok:=typedIRManualLocalResourceScalar(result.At(0).Type());if !ok{return fail()}
		results=append(results,[]any{"value",s})
	case "operate_void":
		if derived!=nil || result.Len()!=0{return fail()}
	case "retire_idempotent","observe_error","write_error":
		if derived!=nil || (mode=="retire_idempotent"&&len(args)!=0) || result.Len()!=1 || !types.Identical(result.At(0).Type(),errorType){return fail()}
		results=append(results,"checked_error")
	case "generated_method":
		// Candidate shape of a genuinely generated member; no hand
		// body or result ownership is authorized by this mode.
		if derived!=nil{return fail()}
		shape,err:=typedIROwnedLifecycleInterfaceMethodShape(origin);if err!=nil{return nil,err}
		results=append(results,[]any{"ordinary_generated_checked_signature",shape})
	case "derive_owned_interface":
		derivedID,ok:=typedIROwnedLifecycleNominal(derived)
		if !ok || derived==owner || result.Len()!=2 || !types.Identical(result.At(1).Type(),errorType){return fail()}
		if _,ok:=derived.Underlying().(*types.Struct);!ok{return fail()}
		target,ok:=types.Unalias(result.At(0).Type()).(*types.Named)
		if !ok{return fail()}
		targetID,ok:=typedIROwnedLifecycleNominal(target);if !ok{return fail()}
		iface,ok=target.Underlying().(*types.Interface)
		if !ok||!iface.IsMethodSet()||iface.NumMethods()==0||!types.Implements(types.NewPointer(derived),iface){return fail()}
		methods:=[]any{}
		for j:=0;j<iface.NumMethods();j++{
			m:=iface.Method(j)
			if m.Pkg()==nil || !m.Exported(){return fail()}
			sel:=types.NewMethodSet(types.NewPointer(derived)).Lookup(m.Pkg(),m.Name())
			if sel==nil || len(sel.Index())!=1{return fail()}
			f,ok:=sel.Obj().(*types.Func);if !ok{return fail()}
			ms,ok:=f.Type().(*types.Signature)
			if !ok||ms.Recv()==nil||!types.Identical(ms.Recv().Type(),types.NewPointer(derived)){return fail()}
			memberShape,err:=typedIROwnedLifecycleInterfaceMethodShape(m)
			if err!=nil{return nil,err}
			// Full method shapes are pinned here and joined to their
			// separately selected concrete ABI before a derived bind.
			methods=append(methods,[]any{m.Pkg().Path(),m.Name(),f.Pkg().Path(),f.Name(),memberShape})
		}
		results=append(results,[]any{"derived_interface",targetID,derivedID,methods},"checked_error")
	default:return fail()
	}
	raw,err:=json.Marshal([]any{"go2rust.owned-resource-lifecycle-abi/v2",ownerID,row.ID,mode,args,results})
	if err!=nil{return nil,err}
	return &typedIROwnedLifecycleContract{Declaration:row,Mode:mode,ABI:typedIRManualDigest(raw),
		Origin:origin,Owner:owner,Derived:derived,Interface:iface},nil
}

// Explicitly rejoin every original interface method to its selected
// exact concrete pointer-method operation. No omitted/unused method,
// promoted method, fallback dynamic identity, or synthetic declaration.
func typedIROwnedLifecycleDerivedMethods(derive *typedIROwnedLifecycleContract, methods []*typedIROwnedLifecycleContract) error {
	fail:=func()error{return fmt.Errorf("incomplete checked derived-resource interface method set")}
	if derive==nil||derive.Mode!="derive_owned_interface"||derive.Derived==nil||derive.Interface==nil||len(methods)!=derive.Interface.NumMethods(){return fail()}
	set:=types.NewMethodSet(types.NewPointer(derive.Derived))
	seen:=map[*types.Func]bool{}
	for j:=0;j<derive.Interface.NumMethods();j++{
		im:=derive.Interface.Method(j)
		sel:=set.Lookup(im.Pkg(),im.Name())
		if sel==nil||len(sel.Index())!=1{return fail()}
		fn,ok:=sel.Obj().(*types.Func);if !ok||seen[fn]{return fail()}
		var selected *typedIROwnedLifecycleContract
		for _,m:=range methods{
			if m!=nil&&m.Origin==fn{
				if selected!=nil{return fail()};selected=m
			}
		}
		if selected==nil||selected.Owner!=derive.Derived||selected.ABI==""||selected.Declaration.origin!=fn||
			selected.Mode=="construct_owned"||selected.Mode=="derive_owned_interface"{return fail()}
		seen[fn]=true
	}
	return nil
}

// Initial source provenance proof: every explicit return has either a
// genuine fresh concrete allocation in result position zero, or an
// original nil value. This narrow theorem deliberately refuses local
// aliases, delegated factories and hidden returns; later checked graph
// proof can handle them without changing the signature contract.
// This proves only a fresh outer allocation: referenced initializer
// fields may still alias, effects may run, and the error result has
// no relationship to ownership proven here. It is never an admission.
func typedIROwnedLifecycleDirectFreshReturns(p *IRProgram, contract *typedIROwnedLifecycleContract) error {
	fail:=func()error{return fmt.Errorf("unproved direct fresh original resource return")}
	if p==nil||contract==nil||contract.Origin==nil{return fail()}
	named:=contract.Owner
	if contract.Mode=="derive_owned_interface"{named=contract.Derived}else if contract.Mode!="construct_owned"{return fail()}
	if named==nil{return fail()}
	pkg,_,decl,err:=typedIROwnedLifecycleSource(p,contract.Origin)
	if err!=nil{return err}
	if pkg.Info==nil||decl!=contract.Declaration.decl||decl.Body==nil{return fail()}
	good:=true;fresh:=0
	ast.Inspect(decl.Body,func(n ast.Node)bool{
		if !good||n==nil{return false}
		if _,ok:=n.(*ast.FuncLit);ok{return false}
		ret,ok:=n.(*ast.ReturnStmt);if !ok{return true}
		if len(ret.Results)!=2{good=false;return false}
		expr:=ast.Unparen(ret.Results[0])
		if id,ok:=expr.(*ast.Ident);ok&&pkg.Info.Uses[id]==types.Universe.Lookup("nil"){
			return false
		}
		addr,ok:=expr.(*ast.UnaryExpr)
		if !ok||addr.Op!=token.AND||!types.Identical(pkg.Info.TypeOf(addr),types.NewPointer(named)){good=false;return false}
		lit,ok:=ast.Unparen(addr.X).(*ast.CompositeLit)
		if !ok||!types.Identical(pkg.Info.TypeOf(lit),named){good=false;return false}
		fresh++
		return false
	})
	if !good||fresh==0{return fail()}
	return nil
}

// Exact parent capture under the direct derived-allocation theorem.
// The selected concrete Go type must have one canonical parent-pointer
// field and every nonnil return must initialize that very field from
// the actual receiver object. This proves the checked source parent
// relation only; other nested alias fields, later mutations, lifetime,
// use and effect proof remain independently required.
func typedIROwnedLifecycleDirectParentCapture(p *IRProgram, derive *typedIROwnedLifecycleContract)(*types.Var,error){
	fail:=func()(*types.Var,error){return nil,fmt.Errorf("unproved exact direct derived parent capture")}
	if derive==nil||derive.Mode!="derive_owned_interface"||derive.Owner==nil||derive.Derived==nil{return fail()}
	if err:=typedIROwnedLifecycleDirectFreshReturns(p,derive);err!=nil{return nil,err}
	layout,ok:=derive.Derived.Underlying().(*types.Struct);if !ok{return fail()}
	var parent *types.Var
	for j:=0;j<layout.NumFields();j++{
		f:=layout.Field(j)
		if !types.Identical(f.Type(),types.NewPointer(derive.Owner)){continue}
		if parent!=nil||f.Embedded(){return fail()}
		parent=f
	}
	if parent==nil{return fail()}
	pkg,_,decl,err:=typedIROwnedLifecycleSource(p,derive.Origin)
	if err!=nil{return nil,err}
	sig:=derive.Origin.Type().(*types.Signature)
	if decl.Recv==nil||len(decl.Recv.List)!=1||len(decl.Recv.List[0].Names)!=1||
		pkg.Info.Defs[decl.Recv.List[0].Names[0]]!=sig.Recv(){return fail()}
	good:=true;count:=0
	ast.Inspect(decl.Body,func(n ast.Node)bool{
		if !good||n==nil{return false}
		if _,ok:=n.(*ast.FuncLit);ok{return false}
		ret,ok:=n.(*ast.ReturnStmt);if !ok{return true}
		expr:=ast.Unparen(ret.Results[0])
		if id,ok:=expr.(*ast.Ident);ok&&pkg.Info.Uses[id]==types.Universe.Lookup("nil"){return false}
		addr,ok:=expr.(*ast.UnaryExpr);if !ok{good=false;return false}
		lit,ok:=ast.Unparen(addr.X).(*ast.CompositeLit);if !ok{good=false;return false}
		found:=false
		for _,elt:=range lit.Elts{
			kv,ok:=elt.(*ast.KeyValueExpr);if !ok{good=false;return false}
			key,ok:=kv.Key.(*ast.Ident);if !ok{good=false;return false}
			if pkg.Info.Uses[key]!=parent{continue}
			id,ok:=ast.Unparen(kv.Value).(*ast.Ident)
			if found||!ok||pkg.Info.Uses[id]!=sig.Recv(){good=false;return false}
			found=true
		}
		if !found{good=false;return false}
		count++;return false
	})
	if !good||count==0{return fail()}
	return parent,nil
}
