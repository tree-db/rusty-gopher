package compiler

// Explicit source-owned fixed-unit readonly resource boundary. This only
// authenticates canonical checked local source and exact selected operation
// signatures. Independent source/export, startup/effect, final retained use
// and actual hand Rust proofs remain required.
import (
	"bytes"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
)

type typedIRManualResourceSourceFile struct {
	Path string
	Source []byte
}

type typedIRManualResourceMember struct {
	Spec typedIRManualResourceOperationSpec
	ID string
	Origin *types.Func
	Signature *types.Signature
	Decl *ast.FuncDecl
	Package *Package
	GoFile string
	DeclarationStart,DeclarationEnd int
	BodyStart,BodyEnd int
}

type typedIRManualResourceSource struct {
	compiler *Compiler
	owner *Package
	spec typedIRManualResourceSpec
	files map[*ast.File]typedIRManualResourceSourceFile
	named *types.Named
	typeDecl *ast.GenDecl
	typeSpec *ast.TypeSpec
	typeFile string
	typeStart,typeEnd int
	members map[*types.Func]*typedIRManualResourceMember
	byRole map[string]*typedIRManualResourceMember
}

func typedIRManualResourceRegion(c *Compiler,f *ast.File,raw []byte,n ast.Node) (int,int,string,error) {
	if c==nil||c.fs==nil||f==nil||n==nil||!n.Pos().IsValid()||!n.End().IsValid(){
		return 0,0,"",fmt.Errorf("missing actual opaque resource source region")
	}
	tf:=c.fs.File(f.Pos())
	if tf==nil||c.fs.File(n.Pos())!=tf||c.fs.File(n.End())!=tf||tf.Size()!=len(raw){
		return 0,0,"",fmt.Errorf("different actual opaque resource physical file")
	}
	start,end:=int(n.Pos())-tf.Base(),int(n.End())-tf.Base()
	if start<0||end<=start||end>len(raw){return 0,0,"",fmt.Errorf("different actual opaque resource source extent")}
	return start,end,typedIRManualDigest(raw[start:end]),nil
}

func typedIRManualResourceSignature(role string,fn *types.Func,named *types.Named)error{
	_,err:=typedIRManualResourceCheckedSignature(named,fn,role)
	return err
}

func typedIRManualResourceCheckedSignature(named *types.Named,origin *types.Func,role string) (*types.Signature,error) {
	fail:=func()(*types.Signature,error){return nil,fmt.Errorf("different actual opaque resource operation signature: %s",role)}
	if named==nil||named.Obj()==nil||origin==nil||origin.Origin()!=origin||origin.Pkg()!=named.Obj().Pkg(){return fail()}
	sig,_:=origin.Type().(*types.Signature)
	if sig==nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return fail()}
	ptr:=types.NewPointer(named)
	errType:=types.Universe.Lookup("error").Type()
	var params,results []types.Type
	switch role {
	case "open":
		if sig.Recv()!=nil||origin.Parent()!=origin.Pkg().Scope()||origin.Pkg().Scope().Lookup(origin.Name())!=origin{return fail()}
		params=[]types.Type{types.Typ[types.String],types.Typ[types.Int64]}
		results=[]types.Type{ptr,errType}
	case "set_verify":
		params=[]types.Type{types.Typ[types.Bool]}
	case "count":
		results=[]types.Type{types.Typ[types.Uint64]}
	case "get":
		params=[]types.Type{types.Typ[types.Uint64]}
		results=[]types.Type{types.NewSlice(types.Typ[types.Uint8]),errType}
	case "close":
		results=[]types.Type{errType}
	default:return fail()
	}
	if role!="open"{
		if sig.Recv()==nil||!types.Identical(sig.Recv().Type(),ptr){return fail()}
		selection:=types.NewMethodSet(ptr).Lookup(origin.Pkg(),origin.Name())
		if selection==nil||selection.Kind()!=types.MethodVal||selection.Obj()!=origin||len(selection.Index())!=1||
			!types.Identical(selection.Recv(),ptr){return fail()}
	}
	if sig.Params().Len()!=len(params)||sig.Results().Len()!=len(results){return fail()}
	for j,t:=range params{if !types.Identical(sig.Params().At(j).Type(),t){return fail()}}
	for j,t:=range results{if !types.Identical(sig.Results().At(j).Type(),t){return fail()}}
	return sig,nil
}

// Capture checked source-only local owner identity without creating generated
// IR file/type/symbol rows for the owner's private original implementation.
func prepareTypedIRManualResourceSource(c *Compiler,owner *Package,spec typedIRManualResourceSpec,
	files map[*ast.File]typedIRManualResourceSourceFile)(*typedIRManualResourceSource,error){
	fail:=func()(*typedIRManualResourceSource,error){return nil,fmt.Errorf("unproved actual selected opaque resource source: %s.%s",spec.Package,spec.Type)}
	if c==nil||c.fs==nil||owner==nil||owner.Type==nil||owner.Info==nil||
		owner.State!=2||!owner.Type.Complete()||owner.ImportPath!=spec.Package||c.pkgs[spec.Package]!=owner||
		owner.Type.Path()!=spec.Package||spec.Package==""||strings.Contains(spec.Package,"#")||
		!token.IsIdentifier(spec.Type)||spec.Type=="_"||!typedIRManualRelative(spec.GoFile,".go")||
		!typedIRManualCanonicalDigest(spec.GoSHA256)||!typedIRManualCanonicalDigest(spec.TypeSHA256)||
		len(spec.Operations)!=5||len(files)!=len(owner.Files){return fail()}
	obj,_:=owner.Type.Scope().Lookup(spec.Type).(*types.TypeName)
	if obj==nil||obj.IsAlias()||obj.Pkg()!=owner.Type||obj.Parent()!=owner.Type.Scope(){return fail()}
	named,_:=obj.Type().(*types.Named)
	if named==nil||named.Obj()!=obj||named.Origin()!=named||typedIRParamLen(named.TypeParams())!=0||named.TypeArgs().Len()!=0{return fail()}
	if _,ok:=named.Underlying().(*types.Struct);!ok{return fail()}
	s:=&typedIRManualResourceSource{compiler:c,owner:owner,spec:spec,
		files:map[*ast.File]typedIRManualResourceSourceFile{},named:named,
		members:map[*types.Func]*typedIRManualResourceMember{},byRole:map[string]*typedIRManualResourceMember{}}
	s.spec.Operations=append([]typedIRManualResourceOperationSpec(nil),spec.Operations...)
	s.spec.ErrorRoots=append([]typedIRManualResourceErrorRootSpec(nil),spec.ErrorRoots...)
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
	for _,n:=range typeFile.Decls{
		g,ok:=n.(*ast.GenDecl)
		if !ok||g.Tok!=token.TYPE{continue}
		for _,entry:=range g.Specs{
			ts,ok:=entry.(*ast.TypeSpec)
			if !ok||ts.Name==nil||owner.Info.Defs[ts.Name]!=obj{continue}
			if s.typeDecl!=nil||len(g.Specs)!=1||ts.Assign.IsValid()||ts.Name.Name!=spec.Type||ts.Name.Pos()!=obj.Pos(){return fail()}
			start,end,digest,err:=typedIRManualResourceRegion(c,typeFile,typeRow.Source,ts)
			if err!=nil||digest!=spec.TypeSHA256{return fail()}
			s.typeDecl,s.typeSpec,s.typeFile,s.typeStart,s.typeEnd=g,ts,typeRow.Path,start,end
		}
	}
	if s.typeDecl==nil{return fail()}
	for _,op:=range spec.Operations{
		if s.byRole[op.Role]!=nil||!token.IsIdentifier(op.Function)||op.Function=="_"||op.Function=="init"||op.Function=="main"||
			!typedIRManualRelative(op.GoFile,".go")||!typedIRManualCanonicalDigest(op.GoSHA256)||
			!typedIRManualCanonicalDigest(op.DeclarationSHA256)||!typedIRManualCanonicalDigest(op.BodySHA256){return fail()}
		var origin *types.Func
		id:="go.method/v1:"+spec.Package+"#"+spec.Type+"."+op.Function
		if op.Role=="open"{
			origin,_=owner.Type.Scope().Lookup(op.Function).(*types.Func)
			id="go.func/v1:"+spec.Package+"#"+op.Function
		}else if sel:=types.NewMethodSet(types.NewPointer(named)).Lookup(owner.Type,op.Function);sel!=nil{
			origin,_=sel.Obj().(*types.Func)
		}
		if origin==nil||s.members[origin]!=nil{return fail()}
		sig,err:=typedIRManualResourceCheckedSignature(named,origin,op.Role)
		if err!=nil{return nil,err}
		f:=sourceByPath[op.GoFile]
		row:=s.files[f]
		if f==nil||typedIRManualDigest(row.Source)!=op.GoSHA256{return fail()}
		var d *ast.FuncDecl
		for _,n:=range f.Decls{
			decl,ok:=n.(*ast.FuncDecl)
			if !ok||decl.Name==nil||owner.Info.Defs[decl.Name]!=origin{continue}
			if d!=nil||decl.Body==nil||decl.Name.Name!=op.Function||decl.Name.Pos()!=origin.Pos(){return fail()}
			if op.Role=="open"{
				if decl.Recv!=nil{return fail()}
			}else{
				if decl.Recv==nil||len(decl.Recv.List)!=1{return fail()}
				field:=decl.Recv.List[0]
				ptr,ok:=ast.Unparen(field.Type).(*ast.StarExpr)
				if !ok||len(field.Names)!=1||field.Names[0].Name==""||field.Names[0].Name=="_"||
					sig.Recv().Name()!=field.Names[0].Name||owner.Info.Defs[field.Names[0]]!=sig.Recv(){return fail()}
				name,ok:=ast.Unparen(ptr.X).(*ast.Ident)
				if !ok||owner.Info.Uses[name]!=obj{return fail()}
			}
			d=decl
		}
		if d==nil{return fail()}
		ds,de,digest,err:=typedIRManualResourceRegion(c,f,row.Source,d)
		if err!=nil||digest!=op.DeclarationSHA256{return fail()}
		bs,be,digest,err:=typedIRManualResourceRegion(c,f,row.Source,d.Body)
		if err!=nil||digest!=op.BodySHA256{return fail()}
		member:=&typedIRManualResourceMember{Spec:op,ID:id,Origin:origin,Signature:sig,Decl:d,
			Package:owner,GoFile:row.Path,DeclarationStart:ds,DeclarationEnd:de,BodyStart:bs,BodyEnd:be}
		s.members[origin]=member
		s.byRole[op.Role]=member
	}
	for _,role:=range []string{"open","set_verify","count","get","close"}{if s.byRole[role]==nil{return fail()}}
	return s,nil
}

func (s *typedIRManualResourceSource) revalidate()error{
	if s==nil{return fmt.Errorf("missing actual opaque resource source receipt")}
	now,err:=prepareTypedIRManualResourceSource(s.compiler,s.owner,s.spec,s.files)
	if err!=nil{return err}
	if now.named!=s.named||now.typeDecl!=s.typeDecl||now.typeSpec!=s.typeSpec||now.typeFile!=s.typeFile||now.typeStart!=s.typeStart||now.typeEnd!=s.typeEnd||
		len(now.members)!=len(s.members)||len(now.files)!=len(s.files){return fmt.Errorf("different opaque resource source receipt")}
	for f,row:=range s.files{
		other,ok:=now.files[f]
		if !ok||row.Path!=other.Path||!bytes.Equal(row.Source,other.Source){return fmt.Errorf("different selected opaque resource file")}
	}
	for origin,m:=range s.members{
		other:=now.members[origin]
		if m==nil||other==nil||*m!=*other||s.byRole[m.Spec.Role]!=m{return fmt.Errorf("different opaque resource member receipt")}
	}
	return nil
}

// This is only the early typed receiver selection for the explicit source
// owner. It cannot admit ordinary/native code or a retained method value.
func (s *typedIRManualResourceSource) receiver(ref typedIRCallableRef)(types.Type,bool,error){
	if s==nil||ref.Origin==nil{return nil,false,nil}
	member:=s.members[ref.Origin]
	if member==nil{
		if sig,ok:=ref.Origin.Type().(*types.Signature);ok&&sig.Recv()!=nil&&ref.Origin.Pkg()==s.owner.Type&&
			(types.Identical(sig.Recv().Type(),s.named)||types.Identical(sig.Recv().Type(),types.NewPointer(s.named))){
			return nil,false,fmt.Errorf("unsupported actual opaque resource method")
		}
		return nil,false,nil
	}
	fail:=func()(types.Type,bool,error){return nil,false,fmt.Errorf("unproved actual direct opaque resource pointer receiver")}
	if member.Spec.Role=="open"||member.Signature==nil||member.Signature.Recv()==nil||member.Origin!=ref.Origin{return fail()}
	ptr:=member.Signature.Recv().Type()
	sel:=ref.Selection
	if ref.Kind!=typedIRBoundMethod||ref.Instance==0||ref.Closure!=0||ref.DynamicInterface||
		ref.ReceiverMode!=typedIRPointerReceiver||ref.ReceiverBase==nil||len(ref.ReceiverPath)!=0||
		sel==nil||sel.Kind()!=types.MethodVal||sel.Obj()!=member.Origin||len(sel.Index())!=1||
		ref.Indirect!=sel.Indirect()||!types.Identical(sel.Recv(),ptr)||!types.Identical(ref.ReceiverType,ptr)||
		!types.Identical(ref.DeclaredReceiver,ptr)||ref.Signature==nil||ref.Signature.Recv()!=nil||
		!types.Identical(ref.Signature,typedIRSignatureWithoutReceiver(member.Signature)){return fail()}
	return ptr,true,nil
}
