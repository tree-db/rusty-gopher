package compiler

// Explicit source contract for a local private opaque nominal resource in
// an otherwise generated package. Canonical original checked source and
// direct dependency edges only. This does not grant a body implementation,
// provider/effect, native ABI, graph root, or ordinary resource use.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"reflect"
	"strings"
)

const typedIRManualLocalResourceKind = "local_nominal_resource_v1"

type typedIRManualLocalResourceSpec struct {
	Kind string `json:"kind"`
	Package string `json:"package"`
	Type string `json:"type"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	TypeSHA256 string `json:"type_sha256"`
	Operations []typedIRManualLocalResourceOperationSpec `json:"operations"`
	OwnedBodies []typedIRManualLocalResourceSourceMemberSpec `json:"owned_bodies"`
	Callbacks []typedIRManualLocalResourceSourceMemberSpec `json:"callbacks"`
	CallbackCalls []typedIRManualLocalResourceCallbackCallSpec `json:"callback_calls"`
	OwnedTypes []typedIRManualOrdinaryOwnedTypeSpec `json:"owned_types,omitempty"` // explicit nested layout only in actual capsule v5
}

type typedIRManualLocalResourceOperationSpec struct {
	Role string `json:"role"`
	Mode string `json:"mode"`
	Function string `json:"function"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	DeclarationSHA256 string `json:"declaration_sha256"`
	BodySHA256 string `json:"body_sha256"`
	RustFile string `json:"rust_file"`
	RustSHA256 string `json:"rust_sha256"`
}

type typedIRManualLocalResourceSourceMemberSpec struct {
	Role string `json:"role"`
	Function string `json:"function"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	DeclarationSHA256 string `json:"declaration_sha256"`
	BodySHA256 string `json:"body_sha256"`
}

type typedIRManualLocalResourceCallbackCallSpec struct {
	CallerRole string `json:"caller_role"`
	CallbackRole string `json:"callback_role"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	Start int `json:"start"`
	End int `json:"end"`
	CallSHA256 string `json:"call_sha256"`
	SignatureSHA256 string `json:"signature_sha256"`
}

type typedIRManualLocalResourceMember struct {
	Source typedIRManualLocalResourceSourceMemberSpec
	Operation typedIRManualLocalResourceOperationSpec
	Role,Mode,ID,ABI string
	Origin *types.Func
	Signature *types.Signature
	Decl *ast.FuncDecl
	Package *Package
	GoFile string
	DeclarationStart,DeclarationEnd int
	BodyStart,BodyEnd int
}

type typedIRManualLocalResourceSourceEdge struct {
	Caller,Target *typedIRManualLocalResourceMember
	Expression *ast.CallExpr
	GoFile string
	Start,End int
	SHA256,Kind string
}

type typedIRManualLocalResourceSource struct {
	program *IRProgram
	disposition *typedIRDependencyCapsuleLocalDisposition
	ordinaryInput *typedIRManualOrdinaryResourceInput
	capsuleOwnedTypes *typedIRManualCapsuleLocalOwnedTypes
	readonly *typedIRManualLocalReadonlySource
	compiler *Compiler
	owner *Package
	spec typedIRManualLocalResourceSpec
	files map[*ast.File]typedIRManualResourceSourceFile
	named *types.Named
	typeDecl *ast.GenDecl
	typeSpec *ast.TypeSpec
	typeFile string
	typeStart,typeEnd int
	members,ownedBodies,callbacks map[*types.Func]*typedIRManualLocalResourceMember
	byRole map[string]*typedIRManualLocalResourceMember
	construct,retire *typedIRManualLocalResourceMember
	edges []typedIRManualLocalResourceSourceEdge
}

func typedIRManualLocalResourceRole(s string)bool{
	if len(s)==0||s[0]<'a'||s[0]>'z'{return false}
	for _,r:=range s{
		if !(r>='a'&&r<='z'||r>='0'&&r<='9'||r=='_'){return false}
	}
	return true
}

// Canonical primitive values and the raw Go string carrier only. Named
// scalar types, pointer-derived uintptr and aggregate ABI are not
// silently treated as these first modes.
func typedIRManualLocalResourceScalar(t types.Type)(string,bool){
	if t==nil{return "",false}
	for _,kind:=range []types.BasicKind{types.Bool,types.String,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,
		types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64}{
		if types.Identical(t,types.Typ[kind]){return types.Typ[kind].Name(),true}
	}
	return "",false
}

func typedIRManualLocalResourceABI(domain,mode,owner string,args,results []string)(string,error){
	raw,err:=json.Marshal(struct{
		Domain string `json:"domain"`
		Mode string `json:"mode"`
		Owner string `json:"owner"`
		Args []string `json:"args"`
		Results []string `json:"results"`
	}{domain,mode,owner,args,results})
	if err!=nil{return "",err}
	return typedIRManualDigest(raw),nil
}

// Callback capabilities contain only ordered canonical primitive/raw
// string inputs and outputs. No resource header, private record,
// callable or dynamic value crosses this ABI.
func typedIRManualLocalResourceCallbackSignatureSHA(sig *types.Signature)(string,error){
	fail:=func()(string,error){return "",fmt.Errorf("unsupported actual local resource callback ABI")}
	if sig==nil||sig.Recv()!=nil||sig.Variadic()||
		typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return fail()}
	args,results:=[]string{},[]string{}
	for _,row:=range []struct{tuple *types.Tuple;dst *[]string}{{sig.Params(),&args},{sig.Results(),&results}}{
		for j:=0;j<row.tuple.Len();j++{
			mode,ok:=typedIRManualLocalResourceScalar(row.tuple.At(j).Type())
			if !ok{return fail()}
			*row.dst=append(*row.dst,mode)
		}
	}
	return typedIRManualLocalResourceABI("go.local-resource-callback-abi/v1","callback","",args,results)
}

func typedIRManualLocalResourceSignature(named *types.Named,origin *types.Func,mode string)(*types.Signature,string,error){
	fail:=func()(*types.Signature,string,error){return nil,"",fmt.Errorf("unsupported actual local resource operation ABI: %s",mode)}
	if named==nil||named.Obj()==nil||origin==nil||origin.Origin()!=origin||origin.Pkg()!=named.Obj().Pkg(){return fail()}
	sig,_:=origin.Type().(*types.Signature)
	if sig==nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return fail()}
	owner:=named.Obj().Pkg().Path()+"#"+named.Obj().Name()
	ptr:=types.NewPointer(named)
	if typedIRManualLocalResourceConstructMode(mode)||mode=="callback"{
		if sig.Recv()!=nil||origin.Parent()!=origin.Pkg().Scope()||origin.Pkg().Scope().Lookup(origin.Name())!=origin{return fail()}
	}else{
		if sig.Recv()==nil||!types.Identical(sig.Recv().Type(),ptr){return fail()}
		sel:=types.NewMethodSet(ptr).Lookup(origin.Pkg(),origin.Name())
		if sel==nil||sel.Kind()!=types.MethodVal||sel.Obj()!=origin||len(sel.Index())!=1||
			!types.Identical(sel.Recv(),ptr){return fail()}
	}
	if mode=="owned_body"{
		// Internal original body belongs to the hand operation. It
		// has no caller ABI, and must never become an ordinary entry.
		return sig,"",nil
	}
	if mode=="callback"{
		digest,err:=typedIRManualLocalResourceCallbackSignatureSHA(sig)
		return sig,digest,err
	}
	args,results:=[]string{},[]string{}
	for j:=0;j<sig.Params().Len();j++{
		tag,ok:=typedIRManualLocalResourceScalar(sig.Params().At(j).Type())
		if !ok{return fail()}
		args=append(args,tag)
	}
	errType:=types.Universe.Lookup("error").Type()
	switch mode{
	case "construct":
		if sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),ptr){return fail()}
		results=append(results,"fresh_resource_pointer")
	case "construct_checked":
		if len(args)!=2||args[0]!="string"||args[1]!="int64"||sig.Results().Len()!=2||
			!types.Identical(sig.Results().At(0).Type(),ptr)||!types.Identical(sig.Results().At(1).Type(),errType){
			return fail()
		}
		results=append(results,"fresh_resource_pointer","checked_error")
	case "operation_void":
		if len(args)!=1||args[0]!="bool"||sig.Results().Len()!=0{return fail()}
	case "read_view":
		if len(args)!=1||args[0]!="uint64"||sig.Results().Len()!=2||
			!types.Identical(sig.Results().At(0).Type(),types.NewSlice(types.Typ[types.Uint8]))||
			!types.Identical(sig.Results().At(1).Type(),errType){return fail()}
		results=append(results,"borrowed_readonly_bytes","checked_error")
	case "retire":
		if len(args)!=0||sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),errType){return fail()}
		results=append(results,"checked_error")
	case "operation":
		if sig.Results().Len()!=1{return fail()}
		result:=sig.Results().At(0).Type()
		if types.Identical(result,errType){results=append(results,"checked_error")}else{
			tag,ok:=typedIRManualLocalResourceScalar(result)
			if !ok{return fail()}
			results=append(results,tag)
		}
	default:return fail()
	}
	digest,err:=typedIRManualLocalResourceABI("go.local-resource-operation-abi/v1",mode,owner,args,results)
	return sig,digest,err
}

func typedIRManualLocalResourceFreshConstructor(pkg *Package,named *types.Named,d *ast.FuncDecl)bool{
	if pkg==nil||pkg.Info==nil||named==nil||d==nil||d.Recv!=nil||d.Body==nil||len(d.Body.List)!=1{return false}
	ret,ok:=d.Body.List[0].(*ast.ReturnStmt)
	if !ok||len(ret.Results)!=1{return false}
	addr,ok:=ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
	if !ok||addr.Op!=token.AND||!typedIRMethodSiteIdentical(pkg.Info.TypeOf(addr),types.NewPointer(named)){return false}
	lit,ok:=ast.Unparen(addr.X).(*ast.CompositeLit)
	if !ok||!typedIRMethodSiteIdentical(pkg.Info.TypeOf(lit),named)||lit.Type==nil{return false}
	id,ok:=ast.Unparen(lit.Type).(*ast.Ident)
	return ok&&pkg.Info.Uses[id]==named.Obj()
}

func typedIRManualLocalResourceOperationSource(op typedIRManualLocalResourceOperationSpec)typedIRManualLocalResourceSourceMemberSpec{
	return typedIRManualLocalResourceSourceMemberSpec{Role:op.Role,Function:op.Function,GoFile:op.GoFile,
		GoSHA256:op.GoSHA256,DeclarationSHA256:op.DeclarationSHA256,BodySHA256:op.BodySHA256}
}

func typedIRManualLocalResourceCheckedOwner(c *Compiler,owner *Package,spec typedIRManualLocalResourceSpec,
	files map[*ast.File]typedIRManualResourceSourceFile)(*typedIRManualLocalResourceSource,error){
	return typedIRManualLocalResourceCheckedOwnerMode(c,owner,spec,files,false)
}
func typedIRManualLocalResourceCheckedOwnerMode(c *Compiler,owner *Package,spec typedIRManualLocalResourceSpec,
	files map[*ast.File]typedIRManualResourceSourceFile,ordinary bool)(*typedIRManualLocalResourceSource,error){
	fail:=func()(*typedIRManualLocalResourceSource,error){return nil,fmt.Errorf("unproved actual selected local opaque resource source: %s.%s",spec.Package,spec.Type)}
	readonly:=ordinary&&spec.Kind==typedIRManualLocalReadonlySnapshotKind
	if ordinary&&spec.OwnedTypes!=nil{return fail()} // ordinary owns its separate explicit outer roster
	if c==nil||c.fs==nil||owner==nil||owner.Type==nil||owner.Info==nil||owner.Info.Selections==nil||
		owner.State!=2||!owner.Type.Complete()||c.pkgs[spec.Package]!=owner||owner.ImportPath!=spec.Package||
		owner.Type.Path()!=spec.Package||spec.Package==""||strings.Contains(spec.Package,"#")||
		(spec.Kind!=typedIRManualLocalResourceKind&&!readonly)||!token.IsIdentifier(spec.Type)||spec.Type=="_"||
		!typedIRManualRelative(spec.GoFile,".go")||!typedIRManualCanonicalDigest(spec.GoSHA256)||
		!typedIRManualCanonicalDigest(spec.TypeSHA256)||len(spec.Operations)<3||len(files)!=len(owner.Files){return fail()}
	obj,_:=owner.Type.Scope().Lookup(spec.Type).(*types.TypeName)
	if obj==nil||obj.Exported()&&!readonly||obj.IsAlias()||obj.Pkg()!=owner.Type||obj.Parent()!=owner.Type.Scope(){return fail()}
	named,_:=obj.Type().(*types.Named)
	if named==nil||named.Origin()!=named||named.Obj()!=obj||typedIRParamLen(named.TypeParams())!=0||named.TypeArgs().Len()!=0{return fail()}
	if _,ok:=named.Underlying().(*types.Struct);!ok{return fail()}
	s:=&typedIRManualLocalResourceSource{compiler:c,owner:owner,spec:spec,named:named,
		files:map[*ast.File]typedIRManualResourceSourceFile{},
		members:map[*types.Func]*typedIRManualLocalResourceMember{},ownedBodies:map[*types.Func]*typedIRManualLocalResourceMember{},
		callbacks:map[*types.Func]*typedIRManualLocalResourceMember{},byRole:map[string]*typedIRManualLocalResourceMember{}}
	s.spec.Operations=append([]typedIRManualLocalResourceOperationSpec{},spec.Operations...)
	// The explicit wire contract distinguishes a present empty roster
	// from a missing one. Preserve that spelling while taking custody.
	if spec.OwnedBodies!=nil{s.spec.OwnedBodies=append([]typedIRManualLocalResourceSourceMemberSpec{},spec.OwnedBodies...)}
	if spec.Callbacks!=nil{s.spec.Callbacks=append([]typedIRManualLocalResourceSourceMemberSpec{},spec.Callbacks...)}
	if spec.CallbackCalls!=nil{s.spec.CallbackCalls=append([]typedIRManualLocalResourceCallbackCallSpec{},spec.CallbackCalls...)}
	if spec.OwnedTypes!=nil{s.spec.OwnedTypes=append([]typedIRManualOrdinaryOwnedTypeSpec{},spec.OwnedTypes...)}
	sourceByPath:=map[string]*ast.File{}
	for _,f:=range owner.Files{
		row,ok:=files[f]
		if !ok||f==nil||row.Source==nil||!typedIRManualRelative(row.Path,".go")||
			strings.HasSuffix(row.Path,"_test.go")||sourceByPath[row.Path]!=nil{return fail()}
		tf:=c.fs.File(f.Pos())
		if tf==nil||tf.Size()!=len(row.Source){return fail()}
		rel,err:=filepath.Rel(c.root,tf.Name())
		if err!=nil||filepath.ToSlash(rel)!=row.Path{return fail()}
		sourceByPath[row.Path]=f
		s.files[f]=typedIRManualResourceSourceFile{Path:row.Path,Source:append([]byte(nil),row.Source...)}
	}
	typeFile:=sourceByPath[spec.GoFile]
	typeRow:=s.files[typeFile]
	if typeFile==nil||typedIRManualDigest(typeRow.Source)!=spec.GoSHA256{return fail()}
	for _,node:=range typeFile.Decls{
		g,ok:=node.(*ast.GenDecl)
		if !ok||g.Tok!=token.TYPE{continue}
		for _,entry:=range g.Specs{
			ts,ok:=entry.(*ast.TypeSpec)
			if !ok||ts.Name==nil||owner.Info.Defs[ts.Name]!=obj{continue}
			if s.typeDecl!=nil||len(g.Specs)!=1||ts.Assign.IsValid()||ts.Name.Pos()!=obj.Pos(){return fail()}
			start,end,digest,err:=typedIRManualResourceRegion(c,typeFile,typeRow.Source,ts)
			if err!=nil||digest!=spec.TypeSHA256{return fail()}
			s.typeDecl,s.typeSpec,s.typeFile,s.typeStart,s.typeEnd=g,ts,typeRow.Path,start,end
		}
	}
	if s.typeDecl==nil{return fail()}
	allOrigins:=map[*types.Func]bool{}
	add:=func(row typedIRManualLocalResourceSourceMemberSpec,op typedIRManualLocalResourceOperationSpec,mode string)(*typedIRManualLocalResourceMember,error){
		bad:=func()(*typedIRManualLocalResourceMember,error){return nil,fmt.Errorf("different actual local resource source member: %s",row.Role)}
		if !typedIRManualLocalResourceRole(row.Role)||s.byRole[row.Role]!=nil||!token.IsIdentifier(row.Function)||
			row.Function=="_"||row.Function=="main"||row.Function=="init"||!typedIRManualRelative(row.GoFile,".go")||
			!typedIRManualCanonicalDigest(row.GoSHA256)||!typedIRManualCanonicalDigest(row.DeclarationSHA256)||
			!typedIRManualCanonicalDigest(row.BodySHA256){return bad()}
		free:=typedIRManualLocalResourceConstructMode(mode)||mode=="callback"
		var origin *types.Func
		id:="go.method/v1:"+spec.Package+"#"+spec.Type+"."+row.Function
		if free{
			origin,_=owner.Type.Scope().Lookup(row.Function).(*types.Func)
			id="go.func/v1:"+spec.Package+"#"+row.Function
		}else if sel:=types.NewMethodSet(types.NewPointer(named)).Lookup(owner.Type,row.Function);sel!=nil{
			origin,_=sel.Obj().(*types.Func)
		}
		if origin==nil||allOrigins[origin]{return bad()}
		sig,abi,err:=typedIRManualLocalResourceSignature(named,origin,mode)
		if err!=nil{return nil,err}
		file:=sourceByPath[row.GoFile]
		raw:=s.files[file].Source
		if file==nil||typedIRManualDigest(raw)!=row.GoSHA256{return bad()}
		var decl *ast.FuncDecl
		for _,n:=range file.Decls{
			x,ok:=n.(*ast.FuncDecl)
			if !ok||x.Name==nil||owner.Info.Defs[x.Name]!=origin{continue}
			if decl!=nil||x.Body==nil||x.Name.Name!=row.Function||x.Name.Pos()!=origin.Pos(){return bad()}
			if free{
				if x.Recv!=nil{return bad()}
			}else{
				if x.Recv==nil||len(x.Recv.List)!=1{return bad()}
				field:=x.Recv.List[0]
				ptr,ok:=ast.Unparen(field.Type).(*ast.StarExpr)
				if !ok||len(field.Names)!=1||field.Names[0].Name=="_"||
					sig.Recv().Name()!=field.Names[0].Name||owner.Info.Defs[field.Names[0]]!=sig.Recv(){return bad()}
				name,ok:=ast.Unparen(ptr.X).(*ast.Ident)
				if !ok||owner.Info.Uses[name]!=obj{return bad()}
			}
			decl=x
		}
		if decl==nil{return bad()}
		ds,de,digest,err:=typedIRManualResourceRegion(c,file,raw,decl)
		if err!=nil||digest!=row.DeclarationSHA256{return bad()}
		bs,be,digest,err:=typedIRManualResourceRegion(c,file,raw,decl.Body)
		if err!=nil||digest!=row.BodySHA256{return bad()}
		if mode=="construct"&&!typedIRManualLocalResourceFreshConstructor(owner,named,decl){return bad()}
		m:=&typedIRManualLocalResourceMember{Source:row,Operation:op,Role:row.Role,Mode:mode,ID:id,ABI:abi,
			Origin:origin,Signature:sig,Decl:decl,Package:owner,GoFile:row.GoFile,
			DeclarationStart:ds,DeclarationEnd:de,BodyStart:bs,BodyEnd:be}
		allOrigins[origin]=true
		s.byRole[row.Role]=m
		return m,nil
	}
	order:=[]*typedIRManualLocalResourceMember{}
	assets:=map[string]bool{}
	for _,op:=range spec.Operations{
		selected:=op.Mode=="operation"||op.Mode=="retire"
		if readonly{selected=selected||op.Mode=="construct_checked"||op.Mode=="operation_void"||op.Mode=="read_view"
		}else{selected=selected||op.Mode=="construct"}
		if !selected||!typedIRManualRelative(op.RustFile,".rs")||!typedIRManualCanonicalDigest(op.RustSHA256)||assets[op.RustFile]{return fail()}
		assets[op.RustFile]=true
		m,err:=add(typedIRManualLocalResourceOperationSource(op),op,op.Mode)
		if err!=nil{return nil,err}
		switch m.Mode{
		case "construct","construct_checked":if s.construct!=nil{return fail()};s.construct=m
		case "retire":if s.retire!=nil{return fail()};s.retire=m
		}
		s.members[m.Origin]=m
		order=append(order,m)
	}
	if s.construct==nil||s.retire==nil{return fail()}
	for _,row:=range spec.OwnedBodies{
		m,err:=add(row,typedIRManualLocalResourceOperationSpec{},"owned_body")
		if err!=nil{return nil,err}
		s.ownedBodies[m.Origin]=m
		order=append(order,m)
	}
	for _,row:=range spec.Callbacks{
		m,err:=add(row,typedIRManualLocalResourceOperationSpec{},"callback")
		if err!=nil{return nil,err}
		s.callbacks[m.Origin]=m
	}
	if err:=s.checkedEdges(order,sourceByPath);err!=nil{return nil,err}
	if readonly{
		proof,err:=prepareTypedIRManualLocalReadonlySnapshotSource(s)
		if err!=nil{return nil,err};s.readonly=proof
	}
	return s,nil
}

type typedIRManualLocalResourceCallKey struct{
	caller,goFile string
	start,end int
}

// The original owned bodies are not lowered. Enumerate actual canonical
// same-owner function/method references in them, accepting only exact
// ordinary direct source calls to explicitly owned suboperations or
// explicit generated callbacks. Stock/foreign/effect ownership is a
// separate proof, not permission conveyed by this census.
func(s *typedIRManualLocalResourceSource) checkedEdges(order []*typedIRManualLocalResourceMember,files map[string]*ast.File)error{
	fail:=func(m *typedIRManualLocalResourceMember,detail string)error{
		return fmt.Errorf("unproved actual local resource source dependency %s: %s",m.Role,detail)
	}
	info:=s.owner.Info
	expected:=map[typedIRManualLocalResourceCallKey]typedIRManualLocalResourceCallbackCallSpec{}
	for _,row:=range s.spec.CallbackCalls{
		caller,target:=s.byRole[row.CallerRole],s.byRole[row.CallbackRole]
		key:=typedIRManualLocalResourceCallKey{row.CallerRole,row.GoFile,row.Start,row.End}
		if caller==nil||target==nil||caller.Mode=="callback"||target.Mode!="callback"||
			row.GoFile!=caller.GoFile||row.GoSHA256!=caller.Source.GoSHA256||row.Start<caller.BodyStart||row.End>caller.BodyEnd||
			row.End<=row.Start||!typedIRManualCanonicalDigest(row.CallSHA256)||row.SignatureSHA256!=target.ABI{
			return fmt.Errorf("different actual explicit local resource callback call")
		}
		if _,dup:=expected[key];dup{return fmt.Errorf("duplicate explicit local resource callback call")}
		expected[key]=row
	}
	seenCallbacks:=map[*typedIRManualLocalResourceMember]bool{}
	for _,caller:=range order{
		file:=files[caller.GoFile]
		raw:=s.files[file].Source
		forbidden:=map[*ast.CallExpr]bool{}
		ast.Inspect(caller.Decl.Body,func(n ast.Node)bool{
			switch n.(type){
			case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:
				ast.Inspect(n,func(x ast.Node)bool{if a,ok:=x.(*ast.CallExpr);ok{forbidden[a]=true};return true})
			}
			return true
		})
		refs:=map[*ast.Ident]*types.Func{}
		var problem error
		ast.Inspect(caller.Decl.Body,func(n ast.Node)bool{
			if problem!=nil{return false}
			call,ok:=n.(*ast.CallExpr)
			if !ok{return true}
			var id *ast.Ident
			var receiver *ast.SelectorExpr
			switch fn:=ast.Unparen(call.Fun).(type){
			case *ast.Ident:id=fn
			case *ast.SelectorExpr:id,receiver=fn.Sel,fn
			default:return true
			}
			origin,_:=info.Uses[id].(*types.Func)
			if origin==nil||origin.Pkg()!=s.owner.Type{return true}
			member:=s.ownedBodies[origin]
			kind:="owned_body"
			if member==nil{member=s.callbacks[origin];kind="callback"}
			if member==nil||forbidden[call]||refs[id]!=nil||call.Ellipsis.IsValid()||
				len(call.Args)!=member.Signature.Params().Len(){
				problem=fail(caller,"unknown, asynchronous, retained or different local call");return false
			}
			if kind=="callback"{
				if receiver!=nil||!typedIRMethodSiteIdentical(info.TypeOf(call.Fun),member.Signature){
					problem=fail(caller,"not an actual direct checked callback");return false
				}
			}else{
				// First internal suboperation is a direct original
				// method on this same actual source receiver formal.
				if receiver==nil||caller.Signature.Recv()==nil{
					problem=fail(caller,"not a same-owner direct internal call");return false
				}
				name,_:=ast.Unparen(receiver.X).(*ast.Ident)
				sel:=info.Selections[receiver]
				if name==nil||info.Uses[name]!=caller.Signature.Recv()||sel==nil||sel.Kind()!=types.MethodVal||
					sel.Obj()!=origin||len(sel.Index())!=1||!types.Identical(sel.Recv(),types.NewPointer(s.named))||
					!typedIRMethodSiteIdentical(info.TypeOf(call.Fun),typedIRSignatureWithoutReceiver(member.Signature)){
					problem=fail(caller,"different actual internal receiver");return false
				}
			}
			start,end,digest,err:=typedIRManualResourceRegion(s.compiler,file,raw,call)
			if err!=nil{problem=err;return false}
			if kind=="callback"{
				key:=typedIRManualLocalResourceCallKey{caller.Role,caller.GoFile,start,end}
				row,ok:=expected[key]
				if !ok||row.CallbackRole!=member.Role||row.CallSHA256!=digest{
					problem=fail(caller,"unlisted original callback source call");return false
				}
				delete(expected,key)
				seenCallbacks[member]=true
			}
			refs[id]=origin
			s.edges=append(s.edges,typedIRManualLocalResourceSourceEdge{Caller:caller,Target:member,
				Expression:call,GoFile:caller.GoFile,Start:start,End:end,SHA256:digest,Kind:kind})
			return true
		})
		if problem!=nil{return problem}
		ast.Inspect(caller.Decl.Body,func(n ast.Node)bool{
			if problem!=nil{return false}
			id,ok:=n.(*ast.Ident)
			if !ok{return true}
			origin,_:=info.Uses[id].(*types.Func)
			if origin!=nil&&origin.Pkg()==s.owner.Type{
				if refs[id]!=origin{problem=fail(caller,"unentered or retained local callable reference");return false}
				delete(refs,id)
			}
			return true
		})
		if problem!=nil{return problem}
		if len(refs)!=0{return fail(caller,"incomplete original checked local call census")}
	}
	if len(expected)!=0||len(seenCallbacks)!=len(s.callbacks){
		return fmt.Errorf("incomplete actual explicit local resource callback roster")
	}
	// Each original owned suboperation must be reachable only through
	// the declared source-owned dependency DAG; no cyclic/implicit
	// retained entry is inferred from a matching name.
	edges:=map[*typedIRManualLocalResourceMember][]*typedIRManualLocalResourceMember{}
	for _,edge:=range s.edges{if edge.Kind=="owned_body"{edges[edge.Caller]=append(edges[edge.Caller],edge.Target)}}
	state:=map[*typedIRManualLocalResourceMember]uint8{}
	var visit func(*typedIRManualLocalResourceMember)bool
	visit=func(m *typedIRManualLocalResourceMember)bool{
		if state[m]==1{return false}
		if state[m]==2{return true}
		state[m]=1
		for _,target:=range edges[m]{if !visit(target){return false}}
		state[m]=2
		return true
	}
	for _,m:=range s.members{if !visit(m){return fmt.Errorf("cyclic original local resource owned-body dependency")}}
	for _,m:=range s.ownedBodies{if state[m]!=2{return fmt.Errorf("unbound original local resource owned body")}}
	return nil
}

// Bind to the one actual original generated-local checker and the
// captured selected files before a resource terminal can enter the
// program type registry. No independent archive export is invented
// for the actual private source type or its operations.
func prepareTypedIRManualLocalResourceCheckedSource(c *Compiler,d *typedIRDependencyCapsuleLocalDisposition,
	spec typedIRManualLocalResourceSpec)(*typedIRManualLocalResourceSource,error){
	if c==nil||d==nil||d.compiler!=c||spec.Kind!=typedIRManualLocalResourceKind||spec.OwnedTypes==nil{
		return nil,fmt.Errorf("missing actual generated-local resource source owner")
	}
	if err:=d.revalidate();err!=nil{return nil,err}
	owner:=d.checked(spec.Package)
	if owner==nil||!d.generated(owner){return nil,fmt.Errorf("local resource owner is not the actual generated-local package")}
	row:=d.owners[spec.Package]
	if row==nil||row.pkg!=owner{return nil,fmt.Errorf("missing actual selected local resource files")}
	files:=map[*ast.File]typedIRManualResourceSourceFile{}
	for _,f:=range row.files{
		rel,err:=filepath.Rel(c.root,f.path)
		if err!=nil{return nil,err}
		files[f.ast]=typedIRManualResourceSourceFile{Path:filepath.ToSlash(rel),Source:f.raw}
	}
	s,err:=typedIRManualLocalResourceCheckedOwner(c,owner,spec,files)
	if err!=nil{return nil,err}
	s.disposition=d
	s.capsuleOwnedTypes,err=prepareTypedIRManualCapsuleLocalOwnedTypesSource(c,d,s,s.spec.OwnedTypes)
	if err!=nil{return nil,err}
	return s,nil
}

// Explicit standalone source role, bound to the same original checked
// compiler owner and immutable full physical source custody. It is not
// a synthetic capsule disposition and does not grant a foreign body.
func prepareTypedIRManualLocalResourceOrdinaryCheckedSource(c *Compiler,owner *Package,spec typedIRManualLocalResourceSpec,
	files map[*ast.File]typedIRManualResourceSourceFile,ordinary *typedIRManualOrdinaryResourceInput)(*typedIRManualLocalResourceSource,error){
	if c==nil||ordinary==nil||ordinary.compiler!=c||owner==nil||c.pkgs[spec.Package]!=owner{
		return nil,fmt.Errorf("missing actual ordinary selected local resource source owner")
	}
	s,err:=typedIRManualLocalResourceCheckedOwnerMode(c,owner,spec,files,true)
	if err!=nil{return nil,err}
	s.ordinaryInput=ordinary
	return s,nil
}
func(s *typedIRManualLocalResourceSource) ownerInProgram(p *IRProgram)bool{
	if s==nil||p==nil||s.compiler==nil||p.Compiler!=s.compiler||s.owner==nil||s.owner.Type==nil||
		p.packageIDs[s.owner.Type]==0||p.SourcePackage(p.packageIDs[s.owner.Type])!=s.owner{return false}
	if s.ordinaryInput!=nil{
		if s.disposition!=nil||s.ordinaryInput.compiler!=s.compiler||s.ordinaryInput.program!=p||
			p.manualOrdinaryResources!=s.ordinaryInput||p.dependencyCapsuleInput!=nil||
			!s.ordinaryInput.containsSource(s){return false}
		for file,row:=range s.files{
			id:=p.fileIDs[file]
			if id==0||int(id)>=len(p.Files){return false}
			actual:=p.Files[id]
			if actual.ID!=id||actual.AST!=file||actual.Package!=p.packageIDs[s.owner.Type]||
				actual.Path!=row.Path||!bytes.Equal(actual.Source,row.Source){return false}
		}
		return true
	}
	return s.disposition!=nil&&s.disposition.compiler==s.compiler&&s.disposition.generated(s.owner)
}
func(s *typedIRManualLocalResourceSource) bindProgram(p *IRProgram)error{
	if s==nil||s.program!=nil||!s.ownerInProgram(p){return fmt.Errorf("different actual generated-local resource program")}
	s.program=p
	return nil
}
func(s *typedIRManualLocalResourceSource) matchesProgram(p *IRProgram)bool{
	return s!=nil&&s.program==p&&s.ownerInProgram(p)
}

func prepareTypedIRManualLocalResourceSource(p *IRProgram,d *typedIRDependencyCapsuleLocalDisposition,
	spec typedIRManualLocalResourceSpec)(*typedIRManualLocalResourceSource,error){
	if p==nil{return nil,fmt.Errorf("missing actual generated-local resource program")}
	s,err:=prepareTypedIRManualLocalResourceCheckedSource(p.Compiler,d,spec)
	if err!=nil{return nil,err}
	if err:=s.bindProgram(p);err!=nil{return nil,err}
	return s,nil
}

func(s *typedIRManualLocalResourceSource) revalidate()error{
	if s==nil||s.program==nil||!s.matchesProgram(s.program){return fmt.Errorf("missing actual selected local resource source")}
	var now *typedIRManualLocalResourceSource
	var err error
	if s.ordinaryInput!=nil{
		files,e:=s.ordinaryInput.checkedFiles(s.owner)
		if e!=nil{return e}
		now,err=prepareTypedIRManualLocalResourceOrdinaryCheckedSource(s.compiler,s.owner,s.spec,files,s.ordinaryInput)
	}else{
		now,err=prepareTypedIRManualLocalResourceSource(s.program,s.disposition,s.spec)
	}
	if err!=nil{return err}
	if now.owner!=s.owner||now.named!=s.named||now.typeDecl!=s.typeDecl||now.typeSpec!=s.typeSpec||
		now.typeFile!=s.typeFile||now.typeStart!=s.typeStart||now.typeEnd!=s.typeEnd||
		len(now.files)!=len(s.files)||len(now.byRole)!=len(s.byRole)||len(now.edges)!=len(s.edges)||
		s.construct==nil||s.retire==nil||s.members[s.construct.Origin]!=s.construct||s.members[s.retire.Origin]!=s.retire||
		s.byRole[s.construct.Role]!=s.construct||s.byRole[s.retire.Role]!=s.retire||
		now.construct.Role!=s.construct.Role||now.retire.Role!=s.retire.Role||
		now.ordinaryInput!=s.ordinaryInput||!reflect.DeepEqual(now.readonly,s.readonly)||
		!s.capsuleOwnedTypes.sameSource(now.capsuleOwnedTypes){
		return fmt.Errorf("different actual local resource source receipt")
	}
	for f,row:=range s.files{
		other,ok:=now.files[f]
		if !ok||other.Path!=row.Path||!bytes.Equal(other.Source,row.Source){return fmt.Errorf("different actual local resource source file")}
	}
	for _,group:=range []struct{old,next map[*types.Func]*typedIRManualLocalResourceMember}{
		{s.members,now.members},{s.ownedBodies,now.ownedBodies},{s.callbacks,now.callbacks},
	}{
		if len(group.old)!=len(group.next){return fmt.Errorf("different actual local resource member roster")}
		for origin,m:=range group.old{
			next:=group.next[origin]
			if m==nil||next==nil||*m!=*next||s.byRole[m.Role]!=m{return fmt.Errorf("different actual local resource member")}
		}
	}
	for j,e:=range s.edges{
		n:=now.edges[j]
		if e.Caller==nil||e.Target==nil||s.byRole[e.Caller.Role]!=e.Caller||s.byRole[e.Target.Role]!=e.Target||
			n.Caller.Role!=e.Caller.Role||n.Target.Role!=e.Target.Role||n.Expression!=e.Expression||
			n.GoFile!=e.GoFile||n.Start!=e.Start||n.End!=e.End||n.SHA256!=e.SHA256||n.Kind!=e.Kind{
			return fmt.Errorf("different actual local resource source dependency")
		}
	}
	return nil
}

// Selection only: the ordinary generated caller may sample the same
// actual concrete pointer. No retained/promoted/dynamic/implicit address
// method or private source-owned body receives a native grant.
func(s *typedIRManualLocalResourceSource) receiver(ref typedIRCallableRef)(types.Type,bool,error){
	if s==nil||ref.Origin==nil{return nil,false,nil}
	m:=s.members[ref.Origin]
	if m==nil{
		if sig,ok:=ref.Origin.Type().(*types.Signature);ok&&sig.Recv()!=nil&&
			(types.Identical(sig.Recv().Type(),s.named)||types.Identical(sig.Recv().Type(),types.NewPointer(s.named))){
			return nil,false,fmt.Errorf("unsupported actual local opaque resource method")
		}
		return nil,false,nil
	}
	fail:=func()(types.Type,bool,error){return nil,false,fmt.Errorf("unproved actual direct local opaque resource pointer receiver")}
	if typedIRManualLocalResourceConstructMode(m.Mode)||m.Signature==nil||m.Signature.Recv()==nil||m.Origin!=ref.Origin{return fail()}
	ptr:=m.Signature.Recv().Type()
	sel:=ref.Selection
	if ref.Kind!=typedIRBoundMethod||ref.Instance==0||ref.Closure!=0||ref.DynamicInterface||
		ref.ReceiverMode!=typedIRPointerReceiver||ref.ReceiverBase==nil||len(ref.ReceiverPath)!=0||
		sel==nil||sel.Kind()!=types.MethodVal||sel.Obj()!=m.Origin||len(sel.Index())!=1||
		ref.Indirect!=sel.Indirect()||!types.Identical(sel.Recv(),ptr)||!types.Identical(ref.ReceiverType,ptr)||
		!types.Identical(ref.DeclaredReceiver,ptr)||ref.Signature==nil||ref.Signature.Recv()!=nil||
		!types.Identical(ref.Signature,typedIRSignatureWithoutReceiver(m.Signature)){return fail()}
	return ptr,true,nil
}
