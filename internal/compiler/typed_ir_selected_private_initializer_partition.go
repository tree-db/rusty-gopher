package compiler

// Explicit source partition for a generated-subset local package.
// Retain the entire checked original package, global declarations and
// Info.InitOrder (including its original ordinal identities). Only an
// explicitly selected private, inert closure-record construction may
// become an omission candidate. This source proof is not a no-observer
// proof, not a native task omission, and not permission to emit Rust.

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"reflect"
	"sort"
)

const typedIRSelectedPrivateInitializerDisposition = typedIRDependencyCapsulePrivateClosureRecord
const typedIRSelectedPrivateInitializerRepresented = "represented"
const typedIRSelectedPrivateInitializerReceiptSchema = "go2rust-selected-private-initializer-partition/source-receipt-v1"

// The actual v4 outer capsule owns the one typed manifest format.
type typedIRSelectedPrivateInitializerSpec = typedIRDependencyCapsulePrivateInitializerSpec

type typedIRSelectedPrivateSourceRegion struct {
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	Start int `json:"start"`
	End int `json:"end"`
	SHA256 string `json:"sha256"`
}
type typedIRSelectedPrivateGlobalRowReceipt struct {
	Name string `json:"name"`
	ID string `json:"id,omitempty"`
	NameSource typedIRSelectedPrivateSourceRegion `json:"name_source"`
	ValueSpec typedIRSelectedPrivateSourceRegion `json:"value_spec"`
	Disposition string `json:"disposition"`
}
type typedIRSelectedPrivateInitRowReceipt struct {
	Ordinal int `json:"ordinal"`
	LHS []string `json:"lhs"`
	RHS typedIRSelectedPrivateSourceRegion `json:"rhs"`
	Disposition string `json:"disposition"`
	OmittedID string `json:"omitted_id,omitempty"`
}
type typedIRSelectedPrivateOmissionSourceReceipt struct {
	Spec typedIRSelectedPrivateInitializerSpec `json:"spec"`
	Ordinal int `json:"ordinal"`
	FieldName string `json:"field_name"`
	FieldOrdinal int `json:"field_ordinal"`
	Callback typedIRSelectedPrivateSourceRegion `json:"callback"`
}
type typedIRSelectedPrivateInitializerOwnerReceipt struct {
	GoPackage string `json:"go_package"`
	Globals []typedIRSelectedPrivateGlobalRowReceipt `json:"globals"`
	Initializers []typedIRSelectedPrivateInitRowReceipt `json:"initializers"`
	ExplicitInits []typedIRSelectedPrivateSourceRegion `json:"explicit_inits"`
	Omitted []typedIRSelectedPrivateOmissionSourceReceipt `json:"omitted"`
	RepresentedInitializerCount int `json:"represented_initializer_count"`
	OmittedInitializerCount int `json:"omitted_initializer_count"`
}
type typedIRSelectedPrivateInitializerSourceReceipt struct {
	Schema string `json:"schema"`
	ManifestSHA256 string `json:"manifest_sha256"`
	SelectionSHA256 string `json:"selection_sha256"`
	RoleSHA256 string `json:"role_sha256"`
	CheckedSourcePurityOnly bool `json:"checked_source_purity_only"`
	ObserverGrant bool `json:"observer_grant"`
	Owners []typedIRSelectedPrivateInitializerOwnerReceipt `json:"owners"`
}

// The source binding has actual original object, AST, initializer and
// field pointers. No numeric IR ID, textual type spelling or supplied
// ordinal is treated as semantic identity.
type typedIRSelectedPrivateInitializerReceipt struct {
	pkg *Package
	variable *types.Var
	initializer *types.Initializer
	ordinal int
	file *ast.File
	valueSpec *ast.ValueSpec
	literal *ast.CompositeLit
	callback *ast.FuncLit
	recordType types.Type
	field *types.Var
	fieldOrdinal int
	signature *types.Signature
	id,goFile,goSHA256 string
	spec typedIRSelectedPrivateInitializerSpec
	callbackRegion typedIRSelectedPrivateSourceRegion
}
type typedIRSelectedPrivateGlobalRow struct {
	variable *types.Var
	name *ast.Ident
	valueSpec *ast.ValueSpec
	file *ast.File
	receipt typedIRSelectedPrivateGlobalRowReceipt
}
type typedIRSelectedPrivateInitializerRow struct {
	initializer *types.Initializer
	ordinal int
	lhs []*types.Var
	rhs ast.Expr
	file *ast.File
	omitted *typedIRSelectedPrivateInitializerReceipt
	receipt typedIRSelectedPrivateInitRowReceipt
}
type typedIRSelectedPrivateExplicitInit struct {
	origin *types.Func
	decl *ast.FuncDecl
	file *ast.File
	region typedIRSelectedPrivateSourceRegion
}
type typedIRSelectedPrivateInitializerOwner struct {
	pkg *Package
	info *types.Info
	checked *types.Package
	outer *typedIRDependencyCapsuleLocalSpec
	globals []typedIRSelectedPrivateGlobalRow
	initializers []typedIRSelectedPrivateInitializerRow
	explicitInits []typedIRSelectedPrivateExplicitInit
	receipt typedIRSelectedPrivateInitializerOwnerReceipt
}
type typedIRSelectedPrivateInitializerPartition struct {
	disposition *typedIRDependencyCapsuleLocalDisposition
	capsule *typedIRDependencyCapsulePlan
	compiler *Compiler
	fset *token.FileSet
	specs map[string][]typedIRSelectedPrivateInitializerSpec
	outerSpecs map[string]*typedIRDependencyCapsuleLocalSpec
	owners map[string]*typedIRSelectedPrivateInitializerOwner
	byVar map[*types.Var]*typedIRSelectedPrivateInitializerReceipt
	byInitializer map[*types.Initializer]*typedIRSelectedPrivateInitializerReceipt
	source typedIRSelectedPrivateInitializerSourceReceipt
	sourceSHA string
}

func typedIRSelectedPrivateInitializerID(pkg *Package,v *types.Var)string{
	if pkg==nil||v==nil||v.Name()=="_"||v.Name()==""{return ""}
	return "go.init-value/v1:"+pkg.ImportPath+"#"+v.Name()
}

func typedIRSelectedPrivateInitializerInputValid(s typedIRSelectedPrivateInitializerSpec)bool{
	return s.ID!=""&&typedIRSelectedSourceRelative(s.GoFile)&&filepath.Ext(s.GoFile)==".go"&&
		typedIRManualCanonicalDigest(s.GoSHA256)&&typedIRManualCanonicalDigest(s.ValueSpecSHA256)&&
		typedIRManualCanonicalDigest(s.RHSSHA256)&&s.ValueSpecStart>=0&&s.ValueSpecEnd>s.ValueSpecStart&&
		s.RHSStart>s.ValueSpecStart&&s.RHSEnd>s.RHSStart&&s.RHSEnd==s.ValueSpecEnd&&
		s.Disposition==typedIRSelectedPrivateInitializerDisposition
}

// The region belongs to the exact canonical local source binding. Use
// physical token offsets, not logical line directives or a second AST.
func typedIRSelectedPrivateRegion(d *typedIRDependencyCapsuleLocalDisposition,
	owner *typedIRDependencyCapsuleLocalOwner,file *ast.File,n ast.Node)(typedIRSelectedPrivateSourceRegion,error){
	var out typedIRSelectedPrivateSourceRegion
	if d==nil||owner==nil||file==nil||n==nil||d.fset==nil||!n.Pos().IsValid()||n.End()<=n.Pos(){
		return out,fmt.Errorf("missing actual selected private initializer source region")
	}
	tf:=d.fset.File(file.Pos())
	if tf==nil||d.fset.File(n.Pos())!=tf||n.Pos()<tf.Pos(0)||n.End()>tf.Pos(tf.Size()){
		return out,fmt.Errorf("different actual selected private initializer physical source region")
	}
	found:=false
	for _,f:=range owner.files{
		if f.ast!=file{continue}
		if found||tf.Name()!=f.path||tf.Size()!=len(f.raw){return out,fmt.Errorf("different actual selected original private initializer file")}
		found=true
		rel,err:=filepath.Rel(d.selection.root,f.path);if err!=nil{return out,err}
		rel=filepath.ToSlash(rel)
		if !typedIRSelectedSourceRelative(rel){return out,fmt.Errorf("different selected private initializer module-relative source")}
		start,end:=tf.Offset(n.Pos()),tf.Offset(n.End())
		if start<0||end<=start||end>len(f.raw){return out,fmt.Errorf("invalid actual selected private initializer source span")}
		out=typedIRSelectedPrivateSourceRegion{GoFile:rel,GoSHA256:typedIRManualDigest(f.raw),
			Start:start,End:end,SHA256:typedIRManualDigest(f.raw[start:end])}
	}
	if !found{return out,fmt.Errorf("unowned actual selected private initializer source region")}
	return out,nil
}
func typedIRSelectedPrivateRegionFile(owner *typedIRDependencyCapsuleLocalOwner,n ast.Node)(*ast.File,error){
	if owner==nil||n==nil||!n.Pos().IsValid()||n.End()<=n.Pos(){return nil,fmt.Errorf("missing selected private initializer source")}
	var file *ast.File
	for _,f:=range owner.files{
		if f.ast!=nil&&f.ast.Pos()<=n.Pos()&&n.End()<=f.ast.End(){
			if file!=nil{return nil,fmt.Errorf("ambiguous actual selected private initializer file")}
			file=f.ast
		}
	}
	if file==nil{return nil,fmt.Errorf("missing canonical selected private initializer file")}
	return file,nil
}

// A literal immediately in a package-level composite is not a call.
// Verify that the checked function literal has no captured local outside
// itself. Package objects/fields referenced inside its unentered body do
// not get evaluated here; the final actual graph must prove that body
// and its destination are unobserved. Never inspect body syntax to
// manufacture a special initializer or to assert callback equivalence.
func typedIRSelectedPrivateCaptureFree(info *types.Info,lit *ast.FuncLit)bool{
	if info==nil||lit==nil||lit.Type==nil||lit.Body==nil{return false}
	defined:=map[*types.Var]bool{}
	for n:=range ast.Preorder(lit){
		if id,ok:=n.(*ast.Ident);ok{
			if v,ok:=info.Defs[id].(*types.Var);ok&&v!=nil{defined[v]=true}
		}
	}
	for n:=range ast.Preorder(lit.Body){
		id,ok:=n.(*ast.Ident);if !ok{continue}
		v,ok:=info.Uses[id].(*types.Var);if !ok||v==nil{continue}
		if defined[v]||v.IsField(){continue}
		if v.Pkg()!=nil&&v.Parent()==v.Pkg().Scope()&&v.Pkg().Scope().Lookup(v.Name())==v{continue}
		return false
	}
	return true
}

// Deliberately narrow generic source purity: exactly a checked struct
// value with one keyed, unevaluated function literal; the other fields
// take ordinary Go zero values. Nothing in this rule names a type,
// package, particular field, callback return type or application.
func typedIRSelectedPrivateClosureRecord(pkg *Package,v *types.Var,init *types.Initializer,
	spec *ast.ValueSpec)(*ast.CompositeLit,*ast.FuncLit,types.Type,*types.Var,int,*types.Signature,error){
	fail:=func()(*ast.CompositeLit,*ast.FuncLit,types.Type,*types.Var,int,*types.Signature,error){
		return nil,nil,nil,nil,-1,nil,fmt.Errorf("selected source-only private initializer is not an inert checked closure-record construction")
	}
	if pkg==nil||pkg.Type==nil||pkg.Info==nil||v==nil||init==nil||spec==nil||
		v.Pkg()!=pkg.Type||v.Parent()!=pkg.Type.Scope()||v.Exported()||v.Name()=="_"||
		pkg.Type.Scope().Lookup(v.Name())!=v||len(spec.Names)!=1||len(spec.Values)!=1||
		spec.Names[0]==nil||pkg.Info.Defs[spec.Names[0]]!=v||len(init.Lhs)!=1||init.Lhs[0]!=v||
		init.Rhs!=spec.Values[0]||v.Pos()!=spec.Names[0].Pos(){
		return fail()
	}
	literal,ok:=init.Rhs.(*ast.CompositeLit)
	if !ok||literal.Type==nil||len(literal.Elts)!=1||literal.Incomplete{return fail()}
	t,declared:=pkg.Info.TypeOf(literal),pkg.Info.TypeOf(literal.Type)
	if t==nil||declared==nil||!types.Identical(t,v.Type())||!types.Identical(t,declared){return fail()}
	st,ok:=t.Underlying().(*types.Struct)
	if !ok||st==nil{return fail()}
	kv,ok:=literal.Elts[0].(*ast.KeyValueExpr)
	if !ok{return fail()}
	key,ok:=kv.Key.(*ast.Ident);if !ok||key==nil{return fail()}
	field,ok:=pkg.Info.Uses[key].(*types.Var)
	if !ok||field==nil||!field.IsField(){return fail()}
	ordinal:=-1
	for i:=0;i<st.NumFields();i++{
		actual:=st.Field(i)
		if actual==field{
			if ordinal!=-1{return fail()}
			ordinal=i
		}
	}
	if ordinal<0||st.Field(ordinal).Name()!=key.Name||st.Field(ordinal).Embedded(){return fail()}
	callback,ok:=kv.Value.(*ast.FuncLit)
	if !ok||callback==nil||callback.Type==nil||callback.Body==nil{return fail()}
	sig,ok:=pkg.Info.TypeOf(callback).(*types.Signature)
	if !ok||sig==nil||sig.Recv()!=nil||sig.TypeParams().Len()!=0||
		!types.Identical(field.Type(),sig)||!typedIRSelectedPrivateCaptureFree(pkg.Info,callback){
		return fail()
	}
	return literal,callback,t,field,ordinal,sig,nil
}

func typedIRSelectedPrivateSourceInputs(d *typedIRDependencyCapsuleLocalDisposition,
	specs map[string][]typedIRSelectedPrivateInitializerSpec)(*typedIRDependencyCapsulePlan,map[string]*typedIRDependencyCapsuleLocalSpec,error){
	if d==nil||d.loader==nil||d.loader.capsulePlan==nil||d.selection==nil||d.compiler==nil||len(specs)==0{
		return nil,nil,fmt.Errorf("missing actual selected private initializer partition source input")
	}
	if err:=d.revalidate();err!=nil{return nil,nil,err}
	plan:=d.loader.capsulePlan
	if !plan.localV4()||plan.selection!=d.selection||plan.localDisposition!=d||d.loader.capsuleSelection!=d.selection||
		!typedIRManualCanonicalDigest(plan.digest)||!typedIRManualCanonicalDigest(d.roleSHA){
		return nil,nil,fmt.Errorf("different actual selected local subset capsule")
	}
	if err:=plan.recheckManifest();err!=nil{return nil,nil,err}
	actual:=map[string]*typedIRDependencyCapsuleLocalSpec{}
	for path,outer:=range plan.localSubsetSpecs(){
		if outer==nil||outer.Path!=path||outer.Disposition!="generated_subset"||d.roles[path]!="generated_subset"{
			return nil,nil,fmt.Errorf("different actual generated-subset local source owner")
		}
		pkg:=d.checked(path)
		if pkg==nil||pkg.Name!=outer.Name||!d.generated(pkg){
			return nil,nil,fmt.Errorf("different actual checked generated-subset source owner")
		}
		if len(outer.PrivateInitializers)==0{continue}
		if !reflect.DeepEqual(outer.PrivateInitializers,specs[path]){
			return nil,nil,fmt.Errorf("different explicit selected private initializer source roster: %s",path)
		}
		actual[path]=outer
	}
	if len(actual)!=len(specs){return nil,nil,fmt.Errorf("incomplete exact selected private initializer subset owners")}
	return plan,actual,nil
}

// Build the entire actual original global/initializer/explicit-init
// source census, with only the entered manifest rows marked candidates.
// The original Info.InitOrder remains intact and is never compacted.
// This operation neither registers nor lowers any selected initializer.
func(p *typedIRSelectedPrivateInitializerPartition) captureOwner(path string,
	outer *typedIRDependencyCapsuleLocalSpec,specs []typedIRSelectedPrivateInitializerSpec)(*typedIRSelectedPrivateInitializerOwner,error){
	d:=p.disposition
	bound:=d.owners[path]
	pkg:=d.checked(path)
	if bound==nil||pkg==nil||bound.pkg!=pkg||bound.info!=pkg.Info||bound.checked!=pkg.Type||
		outer==nil||outer.Path!=path||d.roles[path]!="generated_subset"||!d.generated(pkg){
		return nil,fmt.Errorf("different canonical checked selected private initializer owner: %s",path)
	}
	owner:=&typedIRSelectedPrivateInitializerOwner{pkg:pkg,info:pkg.Info,checked:pkg.Type,outer:outer}
	owner.receipt=typedIRSelectedPrivateInitializerOwnerReceipt{
		GoPackage:path,Globals:[]typedIRSelectedPrivateGlobalRowReceipt{},Initializers:[]typedIRSelectedPrivateInitRowReceipt{},
		ExplicitInits:[]typedIRSelectedPrivateSourceRegion{},Omitted:[]typedIRSelectedPrivateOmissionSourceReceipt{},
	}
	pending:=map[string]typedIRSelectedPrivateInitializerSpec{}
	for _,s:=range specs{
		if !typedIRSelectedPrivateInitializerInputValid(s)||pending[s.ID].ID!=""{
			return nil,fmt.Errorf("invalid or duplicate explicit private initializer source row: %s",path)
		}
		pending[s.ID]=s
	}
	byGlobal:=map[*types.Var]int{}
	// Lexical original source variable and explicit-init declarations,
	// not the selected IR storage roster. Blank declarations, if
	// checked, retain their original effects and are never candidates.
	for _,physical:=range bound.files{
		file:=physical.ast
		if file==nil{return nil,fmt.Errorf("missing actual original selected initializer source file")}
		for _,decl:=range file.Decls{
			if g,ok:=decl.(*ast.GenDecl);ok&&g.Tok==token.VAR{
				for _,src:=range g.Specs{
					vs,ok:=src.(*ast.ValueSpec)
					if !ok||vs==nil{return nil,fmt.Errorf("unproved original global declaration")}
					vsRegion,err:=typedIRSelectedPrivateRegion(d,bound,file,vs);if err!=nil{return nil,err}
					for _,name:=range vs.Names{
						if name==nil{return nil,fmt.Errorf("missing actual original global declaration name")}
						v,ok:=pkg.Info.Defs[name].(*types.Var)
						if !ok||v==nil||v.Pkg()!=pkg.Type||v.Pos()!=name.Pos()||v.Name()!=name.Name||
							v.Name()!="_"&&(v.Parent()!=pkg.Type.Scope()||pkg.Type.Scope().Lookup(v.Name())!=v){
							return nil,fmt.Errorf("different actual checked global declaration: %s",path)
						}
						if _,exists:=byGlobal[v];exists{return nil,fmt.Errorf("duplicate actual original package global")}
						nameRegion,err:=typedIRSelectedPrivateRegion(d,bound,file,name);if err!=nil{return nil,err}
						row:=typedIRSelectedPrivateGlobalRow{variable:v,name:name,valueSpec:vs,file:file,
							receipt:typedIRSelectedPrivateGlobalRowReceipt{Name:v.Name(),ID:typedIRSelectedPrivateInitializerID(pkg,v),
								NameSource:nameRegion,ValueSpec:vsRegion,Disposition:typedIRSelectedPrivateInitializerRepresented}}
						byGlobal[v]=len(owner.globals)
						owner.globals=append(owner.globals,row)
					}
				}
			}
			if fn,ok:=decl.(*ast.FuncDecl);ok&&fn.Name!=nil&&fn.Name.Name=="init"&&fn.Recv==nil{
				origin,ok:=pkg.Info.Defs[fn.Name].(*types.Func)
				if !ok||origin==nil||origin.Origin()!=origin||origin.Pkg()!=pkg.Type||fn.Body==nil||
					origin.Pos()!=fn.Name.Pos(){return nil,fmt.Errorf("different actual original explicit init declaration")}
				region,err:=typedIRSelectedPrivateRegion(d,bound,file,fn);if err!=nil{return nil,err}
				owner.explicitInits=append(owner.explicitInits,typedIRSelectedPrivateExplicitInit{origin,fn,file,region})
				owner.receipt.ExplicitInits=append(owner.receipt.ExplicitInits,region)
			}
		}
	}
	for _,name:=range pkg.Type.Scope().Names(){
		if v,ok:=pkg.Type.Scope().Lookup(name).(*types.Var);ok{
			if _,exists:=byGlobal[v];!exists{return nil,fmt.Errorf("unclassified checked original package global: %s",name)}
		}
	}
	seenInit:=map[*types.Initializer]bool{}
	initialized:=map[*types.Var]bool{}
	for ordinal,init:=range pkg.Info.InitOrder{
		if init==nil||init.Rhs==nil||len(init.Lhs)==0||seenInit[init]{
			return nil,fmt.Errorf("invalid actual checked original initializer order: %s",path)
		}
		seenInit[init]=true
		file,err:=typedIRSelectedPrivateRegionFile(bound,init.Rhs);if err!=nil{return nil,err}
		rhs,err:=typedIRSelectedPrivateRegion(d,bound,file,init.Rhs);if err!=nil{return nil,err}
		row:=typedIRSelectedPrivateInitializerRow{initializer:init,ordinal:ordinal,
			lhs:append([]*types.Var(nil),init.Lhs...),rhs:init.Rhs,file:file,
			receipt:typedIRSelectedPrivateInitRowReceipt{Ordinal:ordinal,LHS:[]string{},RHS:rhs,
				Disposition:typedIRSelectedPrivateInitializerRepresented}}
		var selected *typedIRSelectedPrivateInitializerSpec
		var selectedGlobal *typedIRSelectedPrivateGlobalRow
		for _,v:=range init.Lhs{
			idx,ok:=byGlobal[v]
			if v==nil||!ok||initialized[v]||v.Pkg()!=pkg.Type{return nil,fmt.Errorf("different actual original initializer destination identity: %s",path)}
			initialized[v]=true
			row.receipt.LHS=append(row.receipt.LHS,v.Name())
			if want,ok:=pending[typedIRSelectedPrivateInitializerID(pkg,v)];ok{
				if selected!=nil||len(init.Lhs)!=1{return nil,fmt.Errorf("selected private initializer must have one actual destination: %s",want.ID)}
				s:=want;selected=&s;selectedGlobal=&owner.globals[idx]
			}
		}
		if selected!=nil{
			want:=*selected
			global:=selectedGlobal
			if global==nil||global.file!=file||global.receipt.ValueSpec.GoFile!=want.GoFile||
				global.receipt.ValueSpec.GoSHA256!=want.GoSHA256||
				global.receipt.ValueSpec.Start!=want.ValueSpecStart||global.receipt.ValueSpec.End!=want.ValueSpecEnd||
				global.receipt.ValueSpec.SHA256!=want.ValueSpecSHA256||rhs.GoFile!=want.GoFile||
				rhs.GoSHA256!=want.GoSHA256||rhs.Start!=want.RHSStart||rhs.End!=want.RHSEnd||rhs.SHA256!=want.RHSSHA256{
				return nil,fmt.Errorf("different exact original selected private initializer source region: %s",want.ID)
			}
			v:=global.variable
			literal,callback,t,field,fieldOrdinal,sig,err:=typedIRSelectedPrivateClosureRecord(pkg,v,init,global.valueSpec)
			if err!=nil{return nil,fmt.Errorf("%s: %w",want.ID,err)}
			callbackRegion,err:=typedIRSelectedPrivateRegion(d,bound,file,callback);if err!=nil{return nil,err}
			receipt:=&typedIRSelectedPrivateInitializerReceipt{pkg:pkg,variable:v,initializer:init,ordinal:ordinal,
				file:file,valueSpec:global.valueSpec,literal:literal,callback:callback,recordType:t,
				field:field,fieldOrdinal:fieldOrdinal,signature:sig,id:want.ID,goFile:want.GoFile,
				goSHA256:want.GoSHA256,spec:want,callbackRegion:callbackRegion}
			if p.byVar[v]!=nil||p.byInitializer[init]!=nil{return nil,fmt.Errorf("duplicate actual selected private initializer")}
			p.byVar[v],p.byInitializer[init]=receipt,receipt
			row.omitted=receipt
			row.receipt.Disposition=typedIRSelectedPrivateInitializerDisposition
			row.receipt.OmittedID=want.ID
			global.receipt.Disposition=typedIRSelectedPrivateInitializerDisposition
			owner.receipt.Omitted=append(owner.receipt.Omitted,typedIRSelectedPrivateOmissionSourceReceipt{
				Spec:want,Ordinal:ordinal,FieldName:field.Name(),FieldOrdinal:fieldOrdinal,Callback:callbackRegion})
			owner.receipt.OmittedInitializerCount++
			delete(pending,want.ID)
		}else{owner.receipt.RepresentedInitializerCount++}
		owner.initializers=append(owner.initializers,row)
		owner.receipt.Initializers=append(owner.receipt.Initializers,row.receipt)
	}
	if len(pending)!=0||owner.receipt.OmittedInitializerCount!=len(specs)||
		owner.receipt.RepresentedInitializerCount<=0||
		len(owner.initializers)!=owner.receipt.RepresentedInitializerCount+owner.receipt.OmittedInitializerCount{
		return nil,fmt.Errorf("incomplete actual selected private initializer partition or no represented initializer: %s",path)
	}
	for _,global:=range owner.globals{owner.receipt.Globals=append(owner.receipt.Globals,global.receipt)}
	return owner,nil
}

func prepareTypedIRSelectedPrivateInitializerPartition(d *typedIRDependencyCapsuleLocalDisposition,
	specs map[string][]typedIRSelectedPrivateInitializerSpec)(*typedIRSelectedPrivateInitializerPartition,error){
	plan,outer,err:=typedIRSelectedPrivateSourceInputs(d,specs)
	if err!=nil{return nil,err}
	p:=&typedIRSelectedPrivateInitializerPartition{disposition:d,capsule:plan,compiler:d.compiler,fset:d.fset,
		specs:map[string][]typedIRSelectedPrivateInitializerSpec{},outerSpecs:outer,
		owners:map[string]*typedIRSelectedPrivateInitializerOwner{},byVar:map[*types.Var]*typedIRSelectedPrivateInitializerReceipt{},
		byInitializer:map[*types.Initializer]*typedIRSelectedPrivateInitializerReceipt{}}
	p.source=typedIRSelectedPrivateInitializerSourceReceipt{Schema:typedIRSelectedPrivateInitializerReceiptSchema,
		ManifestSHA256:plan.digest,SelectionSHA256:d.selection.receiptSHA,RoleSHA256:d.roleSHA,
		CheckedSourcePurityOnly:true,ObserverGrant:false,Owners:[]typedIRSelectedPrivateInitializerOwnerReceipt{}}
	// All owner and row ordering is derived from the original checked
	// sources and actual checker initialization order. User manifest
	// submission order cannot determine a represented initializer ordinal.
	paths:=make([]string,0,len(specs))
	for path,rows:=range specs{
		p.specs[path]=append([]typedIRSelectedPrivateInitializerSpec(nil),rows...)
		paths=append(paths,path)
	}
	sort.Strings(paths)
	for _,path:=range paths{
		owner,err:=p.captureOwner(path,outer[path],p.specs[path]);if err!=nil{return nil,err}
		p.owners[path]=owner
		p.source.Owners=append(p.source.Owners,owner.receipt)
	}
	if len(p.owners)!=len(specs)||len(p.byVar)==0||len(p.byVar)!=len(p.byInitializer){
		return nil,fmt.Errorf("incomplete actual selected private initializer partition source binding")
	}
	raw,err:=json.Marshal(p.source);if err!=nil{return nil,err}
	p.sourceSHA=typedIRManualDigest(raw)
	return p,nil
}

func(p *typedIRSelectedPrivateInitializerPartition) matchesCompiler(c *Compiler)bool{
	return p!=nil&&c!=nil&&p.compiler==c&&p.disposition!=nil&&p.disposition.compiler==c&&
		p.disposition.loader!=nil&&p.disposition.loader.c==c&&p.capsule!=nil&&p.capsule.localDisposition==p.disposition&&p.disposition.loader.capsulePlan==p.capsule&&
		p.fset==c.fs&&p.disposition.fset==p.fset&&len(p.owners)!=0&&len(p.byVar)!=0&&len(p.byVar)==len(p.byInitializer)
}

// Only the exact original bound object may be excluded from the
// provisional generated storage roster. Unknown or unproved objects
// are never implicitly omitted. Final graph/observer proof is mandatory.
func(p *typedIRSelectedPrivateInitializerPartition) omitsVar(pkg *Package,v *types.Var)bool{
	if p==nil||pkg==nil||v==nil||!p.matchesCompiler(p.compiler){return false}
	r:=p.byVar[v]
	if r==nil||r.pkg!=pkg||r.variable!=v||r.initializer==nil||p.byInitializer[r.initializer]!=r{
		return false
	}
	owner:=p.owners[pkg.ImportPath]
	return owner!=nil&&owner.pkg==pkg&&owner.info==pkg.Info&&owner.checked==pkg.Type&&
		p.disposition.checked(pkg.ImportPath)==pkg&&p.disposition.roles[pkg.ImportPath]=="generated_subset"&&
		r.ordinal>=0&&r.ordinal<len(pkg.Info.InitOrder)&&pkg.Info.InitOrder[r.ordinal]==r.initializer&&
		len(r.initializer.Lhs)==1&&r.initializer.Lhs[0]==v&&r.initializer.Rhs==r.literal
}

// The caller must enumerate the full original Info.InitOrder with its
// actual ordinal. Never calculate ordinals from only represented rows.
func(p *typedIRSelectedPrivateInitializerPartition) omitsInitializer(pkg *Package,init *types.Initializer,ordinal int)bool{
	if p==nil||init==nil||ordinal<0{return false}
	r:=p.byInitializer[init]
	return r!=nil&&r.ordinal==ordinal&&r.initializer==init&&p.omitsVar(pkg,r.variable)
}

func typedIRSelectedPrivateSameGlobal(a,b typedIRSelectedPrivateGlobalRow)bool{
	return a.variable==b.variable&&a.name==b.name&&a.valueSpec==b.valueSpec&&a.file==b.file&&a.receipt==b.receipt
}
func typedIRSelectedPrivateSameInitializer(a,b typedIRSelectedPrivateInitializerRow)bool{
	if a.initializer!=b.initializer||a.ordinal!=b.ordinal||a.rhs!=b.rhs||a.file!=b.file||
		len(a.lhs)!=len(b.lhs)||!reflect.DeepEqual(a.receipt,b.receipt)||(a.omitted==nil)!=(b.omitted==nil){return false}
	for i,v:=range a.lhs{if b.lhs[i]!=v{return false}}
	if a.omitted!=nil&&*a.omitted!=*b.omitted{return false}
	return true
}
func(p *typedIRSelectedPrivateInitializerPartition) revalidate()error{
	if p==nil||!p.matchesCompiler(p.compiler)||!typedIRManualCanonicalDigest(p.sourceSHA){
		return fmt.Errorf("missing actual selected private initializer partition")
	}
	now,err:=prepareTypedIRSelectedPrivateInitializerPartition(p.disposition,p.specs)
	if err!=nil{return err}
	if now.capsule!=p.capsule||now.compiler!=p.compiler||now.fset!=p.fset||now.sourceSHA!=p.sourceSHA||
		!reflect.DeepEqual(now.source,p.source)||len(now.owners)!=len(p.owners)||len(now.outerSpecs)!=len(p.outerSpecs)||
		len(now.byVar)!=len(p.byVar)||len(now.byInitializer)!=len(p.byInitializer){
		return fmt.Errorf("different actual selected private initializer source partition")
	}
	for path,owner:=range now.owners{
		prior:=p.owners[path]
		if prior==nil||prior.pkg!=owner.pkg||prior.info!=owner.info||prior.checked!=owner.checked||
			prior.outer!=owner.outer||p.outerSpecs[path]!=now.outerSpecs[path]||
			len(prior.globals)!=len(owner.globals)||len(prior.initializers)!=len(owner.initializers)||
			len(prior.explicitInits)!=len(owner.explicitInits)||!reflect.DeepEqual(prior.receipt,owner.receipt){
			return fmt.Errorf("different retained actual selected private initializer owner")
		}
		for i,row:=range owner.globals{
			if !typedIRSelectedPrivateSameGlobal(prior.globals[i],row){return fmt.Errorf("different retained actual selected original global declaration")}
		}
		for i,row:=range owner.initializers{
			old:=prior.initializers[i]
			if !typedIRSelectedPrivateSameInitializer(old,row){return fmt.Errorf("different retained actual original initializer ordinal")}
			if old.omitted!=nil&&(p.byInitializer[old.initializer]!=old.omitted||p.byVar[old.omitted.variable]!=old.omitted){
				return fmt.Errorf("different retained actual omitted initializer identity")
			}
		}
		for i,row:=range owner.explicitInits{
			if prior.explicitInits[i]!=row{return fmt.Errorf("different retained actual original explicit init declaration")}
		}
	}
	for v,row:=range now.byVar{
		old:=p.byVar[v]
		if old==nil||*old!=*row||p.byInitializer[old.initializer]!=old||
			!p.omitsVar(old.pkg,v)||!p.omitsInitializer(old.pkg,old.initializer,old.ordinal){
			return fmt.Errorf("different retained actual selected private closure-record source proof")
		}
	}
	return nil
}
func(p *typedIRSelectedPrivateInitializerPartition) receipt()(any,error){
	if err:=p.revalidate();err!=nil{return nil,err}
	raw,err:=json.Marshal(p.source);if err!=nil{return nil,err}
	var out typedIRSelectedPrivateInitializerSourceReceipt
	if err=json.Unmarshal(raw,&out);err!=nil{return nil,err}
	return out,nil
}
