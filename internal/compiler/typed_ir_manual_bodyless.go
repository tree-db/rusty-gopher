package compiler

// Explicit, separately opted-in originally bodyless manual adapter.
// The selected native assembly is source custody only. This binder
// does not emit or enter it, prove its semantics, or grant any other
// foreign definition. The hand Rust replaces one actual Go callable
// at normal checked caller sites, including original InitOrder.
import (
	"go/types"
)

func typedIRManualBodylessProfile(p *IRProgram) bool {
	if typedIRManualArchivedStartupProfile(p){return true}
	if !typedIRManualProgramProfile(p)||p.Entry==0||len(p.TestRoots)!=0||
		p.archiveSource!=nil||p.externalPlan!=nil||p.externalValueStartup!=nil||
		p.dependencyCapsuleInput!=nil||p.localSourceDisposition!=nil||
		p.manualResourcePlan!=nil||p.manualLocalResourcePlan!=nil||p.manualLocalResourceSource!=nil||
		p.manualOrdinaryResources!=nil||p.privateInitializerPartition!=nil||p.ownedV7!=nil||
		p.selectedSourceDispositions==nil||p.selectedSourceModules==nil{return false}
	source:=p.selectedSourceDispositions
	return source.capsule==nil&&source.localDisposition==nil&&source.matchesCompiler(p.Compiler)
}

func (m *typedIRManualPlan) validBodyless(d *typedIRManualDecl) bool {
	if m==nil||!m.bodylessOnly||m.ownedV7!=nil||d==nil||d.program!=m.program||!typedIRManualBodylessProfile(m.program)||
		d.foreignBodyless==nil||d.pkg==nil||d.pkg.Type==nil||d.pkg.Info==nil||d.origin==nil||
		d.decl==nil||d.decl.Body!=nil||d.decl.Recv!=nil||d.decl.Name==nil||
		d.receiver!=nil||d.freshResult!=nil||d.lifecycle!=nil||d.spec.ReceiverType!=""||d.spec.ReceiverMode!=""||
		d.spec.Args==nil||len(d.spec.Args)!=0||d.spec.Results!=nil||d.signature==nil{return false}
	p:=m.program
	row:=d.foreignBodyless
	var validSource bool
	if typedIRManualArchivedStartupProfile(p){
		a:=p.archiveSource.graph.resourceForeign
		validSource=a.bodylessOrigins[d.origin]==row&&a.bodyless(d.pkg,d.decl,d.origin)
		if validSource{_,err:=typedIRManualArchivedStartupSourceFor(m,d);validSource=err==nil}
	}else{source:=p.selectedSourceDispositions;validSource=source.bodylessOrigins[d.origin]==row&&source.bodyless(d.pkg,d.decl,d.origin)}
	if !validSource||
		row.origin!=d.origin||row.pkg!=d.pkg||row.decl!=d.decl||row.id!="go.func/v1:"+d.pkg.Type.Path()+"#"+d.origin.Name()||
		d.spec.Package!=d.pkg.Type.Path()||d.spec.Function!=d.origin.Name()||d.spec.GoFile!=row.goFile||
		d.spec.GoSHA256!=row.goSHA256||d.origin.Origin()!=d.origin||d.origin.Pkg()!=d.pkg.Type||
		d.origin.Parent()!=d.pkg.Type.Scope()||d.pkg.Type.Scope().Lookup(d.origin.Name())!=d.origin||
		d.pkg.Info.Defs[d.decl.Name]!=d.origin||d.origin.Type()!=d.signature||
		d.file==0||int(d.file)>=len(p.Files){return false}
	file:=p.Files[d.file]
	span:=p.Span(d.file,d.decl)
	if file.AST!=row.file||file.Path!=row.goFile||file.Package!=p.packageIDs[d.pkg.Type]||
		typedIRManualDigest(file.Source)!=row.goSHA256||span.File!=d.file||
		span.Start!=row.declarationStart||span.End!=row.declarationEnd||
		span.Start<0||span.End<=span.Start||span.End>len(file.Source)||
		typedIRManualDigest(file.Source[span.Start:span.End])!=row.declarationSHA256{return false}
	sig:=d.signature
	return sig.Recv()==nil&&!sig.Variadic()&&typedIRParamLen(sig.TypeParams())==0&&
		typedIRParamLen(sig.RecvTypeParams())==0&&sig.Params().Len()==0&&sig.Results().Len()==1&&
		sig.Results().At(0).Name()==""&&types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool])
}
