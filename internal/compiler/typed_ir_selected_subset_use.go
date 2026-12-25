package compiler

// Final source-only subset observer. The actual private-initializer
// source partition and foreign declaration receipt alone confer no
// emission authority. Reuse the ordinary selected-source observer
// with the exact original row partition, then bind it to one actual
// completed demand graph and interface planner.
import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
)

type typedIRSelectedSubsetUseProof struct {
	program *IRProgram
	bindings *typedIRInstanceBindings
	planner *typedIRInterfacePlanner
	partition *typedIRSelectedPrivateInitializerPartition
	foreign *typedIRSelectedSourceDispositions
	checked typedIRSelectedSourceUseReceipt
}

func prepareTypedIRSelectedSubsetUse(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(*typedIRSelectedSubsetUseProof,error){
	if p==nil{return nil,fmt.Errorf("missing actual selected subset program")}
	if p.privateInitializerPartition==nil&&p.selectedSourceDispositions==nil{return nil,nil}
	if p.selectedSourceDispositions==nil||p.selectedSubsetUse!=nil||p.dependencyCapsuleInput==nil||
		p.dependencyCapsuleInput.plan==nil||p.dependencyCapsuleInput.plan.manifest.Schema!="go2rust-dependency-capsules/v4"{
		return nil,fmt.Errorf("missing or repeated actual combined selected subset proof")
	}
	r:=&typedIRSelectedSubsetUseProof{program:p,bindings:b,planner:q,partition:p.privateInitializerPartition,
		foreign:p.selectedSourceDispositions}
	checked,err:=r.collect()
	if err!=nil{return nil,err}
	r.checked=checked
	return r,nil
}

func(r *typedIRSelectedSubsetUseProof)collect()(typedIRSelectedSourceUseReceipt,error){
	if r==nil||r.program==nil||r.bindings==nil||r.planner==nil||r.foreign==nil||
		r.program.privateInitializerPartition!=r.partition||r.program.selectedSourceDispositions!=r.foreign||
		r.program.dependencyCapsuleInput==nil||r.program.dependencyCapsuleInput.plan==nil||
		r.program.dependencyCapsuleInput.plan.manifest.Schema!="go2rust-dependency-capsules/v4"{
		return typedIRSelectedSourceUseReceipt{},fmt.Errorf("different actual selected subset source ownership")
	}
	// The shared collector retains the original source/graph/IR/q
	// checks. Only the exact checked private row partition changes
	// the expected represented storage census and original RHS use.
	base:=&typedIRSelectedSourceUseProof{program:r.program,bindings:r.bindings,planner:r.planner,
		source:r.foreign,partition:r.partition}
	return base.collect()
}
func(r *typedIRSelectedSubsetUseProof)revalidate()error{
	if r==nil||r.program==nil||r.program.selectedSubsetUse!=r{
		return fmt.Errorf("missing actual final selected subset use receipt")
	}
	now,err:=r.collect();if err!=nil{return err}
	if !reflect.DeepEqual(now,r.checked){return fmt.Errorf("different final selected subset use census")}
	return nil
}
func(r *typedIRSelectedSubsetUseProof)receipt()(any,error){
	if r==nil||r.program==nil||r.program.selectedSubsetUse!=r{
		return nil,fmt.Errorf("missing actual final selected subset use receipt")
	}
	now,err:=r.collect();if err!=nil{return nil,err}
	if !reflect.DeepEqual(now,r.checked){return nil,fmt.Errorf("different final selected subset use census")}
	return now,nil
}

// The source/effect and native group binders must revalidate this same
// completed proof before using these exact canonical-object predicates.
// A path/name or a provisional source partition is not final authority.
func(r *typedIRSelectedSubsetUseProof)coversOwner(pkg *Package)bool{
	if r==nil||r.program==nil||r.program.selectedSubsetUse!=r||pkg==nil||pkg.Type==nil||
		r.foreign==nil||r.program.privateInitializerPartition!=r.partition||
		r.program.selectedSourceDispositions!=r.foreign||!r.foreign.matchesCompiler(r.program.Compiler){return false}
	id:=r.program.packageIDs[pkg.Type]
	if id==0||r.program.SourcePackage(id)!=pkg{return false}
	if r.partition!=nil&&r.partition.matchesCompiler(r.program.Compiler){
		owner:=r.partition.owners[pkg.ImportPath]
		if owner!=nil&&owner.pkg==pkg&&owner.info==pkg.Info&&owner.checked==pkg.Type{return true}
	}
	for origin,row:=range r.foreign.bodylessOrigins{
		if row!=nil&&row.pkg==pkg&&r.foreign.bodyless(pkg,row.decl,origin){return true}
	}
	return false
}
func(r *typedIRSelectedSubsetUseProof)omitsVar(pkg *Package,v *types.Var)bool{
	return r!=nil&&r.partition!=nil&&r.coversOwner(pkg)&&r.partition.omitsVar(pkg,v)&&r.program.symbolIDs[v]==0
}
func(r *typedIRSelectedSubsetUseProof)omitsInitializer(pkg *Package,init *types.Initializer,ordinal int)bool{
	if r==nil||r.partition==nil||!r.coversOwner(pkg)||!r.partition.omitsInitializer(pkg,init,ordinal){return false}
	row:=r.partition.byInitializer[init]
	return row!=nil&&r.omitsVar(pkg,row.variable)
}

// One exact original //go:noescape comment belonging to a proved
// unentered bodyless local declaration is only foreign source
// metadata. This does not admit any other compiler directive or raw
// unsafe source/ABI. The unsafe source scanner joins the same final
// p/b/q and revalidates the entire receipt before calling this.
func(r *typedIRSelectedSubsetUseProof)sourceOnlyNoescape(pkg *Package,file IRFile,comment *ast.Comment)bool{
	if !r.coversOwner(pkg)||comment==nil||comment.Text!="//go:noescape"||file.AST==nil||file.Source==nil||
		file.ID==0||int(file.ID)>=len(r.program.Files)||r.program.Files[file.ID].AST!=file.AST||
		r.program.fileIDs[file.AST]!=file.ID||r.program.SourcePackage(file.Package)!=pkg{return false}
	physical,span,sha,err:=typedIRSelectedSourceUseRegion(r.program,pkg,comment)
	if err!=nil||physical.ID!=file.ID||physical.AST!=file.AST{return false}
	found:=0
	for origin,row:=range r.foreign.bodylessOrigins{
		if row==nil||row.pkg!=pkg||row.file!=file.AST||row.decl==nil||row.decl.Doc==nil||
			row.goFile!=file.Path||row.goSHA256!=typedIRManualDigest(file.Source)||
			row.directiveStart!=span.Start||row.directiveEnd!=span.End||row.directiveSHA256!=sha||
			!r.foreign.bodyless(pkg,row.decl,origin){continue}
		for _,actual:=range row.decl.Doc.List{if actual==comment{found++}}
	}
	return found==1
}
