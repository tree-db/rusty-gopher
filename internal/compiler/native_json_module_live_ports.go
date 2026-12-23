package compiler

import (
	_ "embed"
	"go/ast"
	"go/types"
	"slices"
)

//go:embed runtime/json_module_loading.rs
var nativeJSONModuleRuntime []byte

// A separately opened core module file is NOT the CLI's InputHolder or
// borrowed stdin. Its sole Reader owns a distinct real file, and the
// original numbered Decode uses the same live incremental scanner as the
// plain CLI route but on that File, not on a recreated input.
type nativeJSONModuleLivePorts struct {
	compiler *Compiler
	before *preparedNativeCommandIO
	source *nativeJSONModuleSource
	plain *logicalDecoderProducer
	children [5]types.Type
}

func moduleJSONMethodReceiver(c *ast.CallExpr) ast.Expr {
	if c==nil { return nil }
	s,_:=ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if s==nil { return nil }
	return s.X
}

func moduleJSONExactUses(p *Package, v *types.Var, sites ...ast.Expr) bool {
	if p==nil || p.Info==nil || v==nil { return false }
	want:=map[*ast.Ident]bool{}
	for _,s:=range sites {
		id:=nativeInputIdent(s)
		if id==nil || p.Info.Uses[id]!=v || want[id] { return false }
		want[id]=true
	}
	for id,obj:=range p.Info.Uses {
		if obj!=v { continue }
		if !want[id] { return false }
		delete(want,id)
	}
	return len(want)==0
}

// This is a pure preparation against the exact already authenticated
// process/decoder transaction. It does not install imports, emit method
// bodies or select a loader implementation. The original File is fresh,
// only used by the four recorded physical operations, and its close is
// registered before the first decoder operation.
func prepareNativeJSONModuleLivePorts(c *Compiler, before *preparedNativeCommandIO,
	q *nativeJSONModuleSource,
) *nativeJSONModuleLivePorts {
	if c==nil || before==nil || before.compiler!=c || before.argv==nil ||
		before.files==nil || before.decoder==nil || before.decoder.files!=before.files || before.decoder.argv!=before.argv ||
		before.decoder.init!=nil || c.liveLogicalInput!=nil ||
		q==nil || q.pkg==nil || q.pkg.Info==nil || q.pkg.Type==nil || c.pkgs[q.pkg.ImportPath]!=q.pkg ||
		q.pkg==before.decoder.pkg || q.body==nil || q.body.Body==nil || len(q.body.Body.List)!=10 || q.method==nil || q.ops.open==nil ||
		q.ops.decoder==nil || q.ops.useNumber==nil || q.ops.decode==nil ||
		q.file==nil || q.decoder==nil || q.value==nil || q.vals==nil ||
		q.deferClose==nil || q.deferClose.Call==nil || q.newDecoder==nil || q.useNumber==nil ||
		q.decode==nil || len(q.decode.Args)!=1 || q.reset==nil || len(q.reset.Args)!=2 || q.readAll==nil || q.eofCompare==nil || q.root==nil || q.append==nil {
		return nil
	}
	ingress:=before.decoder.ingress
	if ingress==nil || !ingress.matches(before.decoder) || ingress.plain==nil || ingress.number==nil {
		return nil
	}
	plain:=ingress.plain
	info:=ingress.pkg.Info
	_,mode:=jsonV1NumberedMethod(info,plain.useNumber,plain.decoder)
	_,decode:=jsonV1NumberedMethod(info,plain.decode,plain.decoder)
	if mode==nil || decode==nil || mode!=q.ops.useNumber || decode!=q.ops.decode ||
		jsonV1NumberedPackageCall(info,plain.newDecoder,"encoding/json","NewDecoder")!=q.ops.decoder ||
		!types.Identical(plain.decoder.Type(),q.decoder.Type()) ||
		jsonV1NumberedPackageCall(q.pkg.Info,q.newDecoder,"encoding/json","NewDecoder")!=q.ops.decoder ||
		!exactOrdinaryJSONNumber(ingress.number) || ingress.number.Obj().Pkg()!=q.ops.decoder.Pkg() {
		return nil
	}
	// Only the real newly owned file is consumed by the decoder. No
	// reassign, alternate interface conversion, captured external alias
	// or post-close observable access can occur in these source bodies.
	addr,_:=ast.Unparen(q.decode.Args[0]).(*ast.UnaryExpr)
	last,_:=q.body.Body.List[len(q.body.Body.List)-1].(*ast.ReturnStmt)
	loop,_:=q.body.Body.List[len(q.body.Body.List)-2].(*ast.ForStmt)
	if addr==nil || last==nil || len(last.Results)!=2 || loop==nil || loop.Body==nil || len(loop.Body.List)!=3 {
		return nil
	}
	push,_:=loop.Body.List[2].(*ast.AssignStmt)
	if push==nil || len(push.Lhs)!=1 || len(q.newDecoder.Args)!=1 || len(q.readAll.Args)!=1 || len(q.append.Args)!=2 ||
		!moduleJSONExactUses(q.pkg,q.file,moduleJSONMethodReceiver(q.deferClose.Call),q.newDecoder.Args[0],
			moduleJSONMethodReceiver(q.reset),q.readAll.Args[0]) ||
		!moduleJSONExactUses(q.pkg,q.decoder,moduleJSONMethodReceiver(q.useNumber),moduleJSONMethodReceiver(q.decode)) ||
		!moduleJSONExactUses(q.pkg,q.value,addr.X,q.append.Args[1]) ||
		!moduleJSONExactUses(q.pkg,q.vals,push.Lhs[0],q.append.Args[0],last.Results[0]) {
		return nil
	}
	return &nativeJSONModuleLivePorts{compiler:c,before:before,source:q,plain:plain,children:ingress.dynamic}
}

func (r *nativeJSONModuleLivePorts) matchesSource() bool {
	if r==nil || r.compiler==nil || r.before==nil || r.before.compiler!=r.compiler ||
		r.before.files==nil || r.before.argv==nil || r.before.decoder==nil ||
		r.before.decoder.files!=r.before.files || r.source==nil || r.source.pkg==nil ||
		r.compiler.pkgs[r.source.pkg.ImportPath]!=r.source.pkg ||
		r.before.decoder.ingress==nil || !r.before.decoder.ingress.matches(r.before.decoder) ||
		r.before.decoder.ingress.plain!=r.plain { return false }
	live:=r.compiler.liveLogicalInput
	return live==nil || (live.ingress==r.before.decoder.ingress &&
		live.producer==r.before.decoder.producer && live.files==r.before.files &&
		live.argv==r.before.argv && live.field==r.before.decoder.field && live.inputs==r.before.decoder.inputs)
}

type nativeJSONModuleLivePortsReady struct {
	*nativeJSONModuleLivePorts
	init *closedPackageInitPlan
	io *preparedNativeCommandIOCommit
}

// The data proof can precede startup. Only the final exact IO transaction
// may attach this runtime offer; immutable enrichment of the IO wrapper
// does not replace its physical source, file owner or decoder origin.
func (r *nativeJSONModuleLivePorts) withIO(c *Compiler,init *closedPackageInitPlan,io *preparedNativeCommandIOCommit) *nativeJSONModuleLivePortsReady {
	if r==nil||!r.matchesSource()||c!=r.compiler||init==nil||init.stockTestOnly||
		io==nil||io.init!=init||io.prepare==nil||io.prepare.compiler!=c||io.process==nil||
		io.prepare.argv!=r.before.argv||io.prepare.files!=r.before.files||
		io.decoder==nil||io.decoder.ingress!=r.before.decoder.ingress||
		io.decoder.producer!=r.before.decoder.producer||io.decoder.field!=r.before.decoder.field||
		io.decoder.inputs!=r.before.decoder.inputs||
		!io.decoder.matchesStartup(c,init,r.before.files)||
		(c.closedPackageInit!=nil&&c.closedPackageInit!=init)||
		(c.liveLogicalInput!=nil&&c.liveLogicalInput!=io.decoder) { return nil }
	return &nativeJSONModuleLivePortsReady{r,init,io}
}

func (r *nativeJSONModuleLivePortsReady) matches(c *Compiler,init *closedPackageInitPlan,io *preparedNativeCommandIOCommit) bool {
	return r!=nil&&r.nativeJSONModuleLivePorts!=nil&&r.init==init&&r.io==io&&r.nativeJSONModuleLivePorts.withIO(c,init,io)!=nil
}

// These are the only physical package-qualified sites added by the
// module JSON body. The enclosing import union still has to account for
// every independent module lookup/read/parse/metadata site.
func (r *nativeJSONModuleLivePorts) ownsSourceQualifier(p *Package, sel *ast.SelectorExpr, obj types.Object) bool {
	if r==nil||!r.matchesSource()||p!=r.source.pkg||sel==nil||obj==nil { return false }
	q:=r.source
	for _,row:=range []struct {expr ast.Expr; obj types.Object; path,name string}{
		{q.open.Fun,q.ops.open,"os","Open"},
		{q.newDecoder.Fun,q.ops.decoder,"encoding/json","NewDecoder"},
		{q.readAll.Fun,q.ops.readAll,"io","ReadAll"},
		{q.eofCompare.Y,q.ops.eof,"io","EOF"},
		{q.reset.Args[1],q.ops.seekStart,"io","SeekStart"},
	} {
		if ast.Unparen(row.expr)==sel&&row.obj==obj&&nativeJSONModuleStockPkg(p,sel,obj,row.path,row.name) { return true }
	}
	return false
}

// Each success child is recursively made by the canonical live numbered
// scanner, after UseNumber. A nil value is separately possible. This does
// not admit Token/More, arbitrary ModuleLoader methods, or error returns.
func (r *nativeJSONModuleLivePorts) successfulChildFamily(p *Package, decode, appendSite *ast.CallExpr,
	slot *types.Var,
) ([]types.Type,bool) {
	if r==nil || !r.matchesSource() || p!=r.source.pkg ||
		decode!=r.source.decode || slot!=r.source.value || appendSite!=r.source.append { return nil,false }
	return slices.Clone(r.children[:]),true
}

func (r *nativeJSONModuleLivePortsReady) ownsFile(p *Package,v *types.Var,open *ast.CallExpr,close *ast.DeferStmt,
	seek,all *ast.CallExpr,
) bool {
	if r==nil || r.nativeJSONModuleLivePorts==nil || !r.matches(r.compiler,r.init,r.io) { return false }
	q:=r.source
	return p==q.pkg && v==q.file && open==q.open && close==q.deferClose && seek==q.reset && all==q.readAll
}

func (r *nativeJSONModuleLivePortsReady) ownsNumbered(p *Package,file,dec,value *types.Var,
	fresh,mode,read *ast.CallExpr,
) bool {
	if r==nil || r.nativeJSONModuleLivePorts==nil || !r.matches(r.compiler,r.init,r.io) { return false }
	q:=r.source
	return p==q.pkg && file==q.file && dec==q.decoder && value==q.value &&
		fresh==q.newDecoder && mode==q.useNumber && read==q.decode
}

func (r *nativeJSONModuleLivePortsReady) ownsEOF(p *Package,x *ast.BinaryExpr,v *types.Var) bool {
	return r!=nil && r.nativeJSONModuleLivePorts!=nil && r.matches(r.compiler,r.init,r.io) && p==r.source.pkg &&
		x==r.source.eofCompare && v==r.source.ops.eof
}

func (r *nativeJSONModuleLivePortsReady) authorities(a nativeJSONModuleAuthorities) (nativeJSONModuleAuthorities,bool) {
	if r==nil || r.nativeJSONModuleLivePorts==nil || !r.matches(r.compiler,r.init,r.io) || a.lease!=nil || a.numbered!=nil || a.eof!=nil {
		return nativeJSONModuleAuthorities{},false
	}
	a.lease,a.numbered,a.eof=r.ownsFile,r.ownsNumbered,r.ownsEOF
	return a,true
}

// No provider or module is emitted during preparation. Once the actual
// combined startup and independent lookup/array/error owners finish the
// original method, these specific renderers become available.
func (r *nativeJSONModuleLivePortsReady) renderers(e Emitter, ready *preparedNativeJSONModule,
	a nativeJSONModuleRenderers,
) (nativeJSONModuleRenderers,bool) {
	if r==nil || ready==nil || !r.matches(e.c,ready.start,ready.io) || ready.source!=r.source ||
		ready.compiler!=e.c || e.p!=r.source.pkg || !e.production() || e.genericName!="" ||
		e.c.closedPackageInit!=r.init || e.c.liveLogicalInput!=r.io.decoder ||
		a.open!=nil || a.close!=nil || a.decoder!=nil || a.useNumber!=nil || a.decode!=nil ||
		a.eof!=nil || a.seek!=nil || a.load!=nil {
		return nativeJSONModuleRenderers{},false
	}
	q:=r.source
	a.open=func(c *ast.CallExpr,path string) string {
		if c!=q.open || path=="" { return "" }
		return "match crate::go_live_input_file::LiveInputFile::open_prepared_read_only("+path+") { Ok(file) => (crate::go_io::Reader::from_live_input(file), None), Err(err) => (crate::go_io::Reader::default(), crate::go_error::new_os_path(err)) }"
	}
	a.close=func(s *ast.DeferStmt,file string) string {
		if s!=q.deferClose || file=="" { return "" }
		return "{ let _ = ("+file+").checked_os_file().expect(\"proved owned module file\").close_after_proved_discard(None); }"
	}
	a.decoder=func(c *ast.CallExpr,file string) string {
		if c!=q.newDecoder || file=="" { return "" }
		return liveLogicalDecoderRustType+"::new((*"+file+").clone())"
	}
	a.useNumber=func(c *ast.CallExpr,dec string) string {
		if c!=q.useNumber || dec=="" { return "" }
		return "("+dec+").set_use_number()"
	}
	a.decode=func(c *ast.CallExpr,dec string) string {
		if c!=q.decode || dec=="" { return "" }
		return "("+dec+").decode_owned_module_value()"
	}
	a.eof=func(x *ast.BinaryExpr,err string) string {
		if x!=q.eofCompare || err=="" { return "" }
		return "crate::go_io::is_eof("+err+")"
	}
	a.seek=func(c *ast.CallExpr,file string) string {
		if c!=q.reset || file=="" { return "" }
		return "match ("+file+").checked_os_file().expect(\"proved owned module file\").seek(0, 0) { Ok(_) => None, Err(err) => crate::go_error::new_os_path(err) }"
	}
	a.load=func(c *ast.CallExpr,file string) string {
		if c!=q.readAll || file=="" { return "" }
		e.c.usesReaderIO,e.c.usesReadAll=true,true
		return "crate::go_io::read_all((*"+file+").clone())"
	}
	return a,true
}

func (r *nativeJSONModuleLivePortsReady) runtimeLeaf(c *Compiler, ready *preparedNativeJSONModule) []byte {
	if r==nil || ready==nil || ready.compiler!=c || !r.matches(c,ready.start,ready.io) || ready.source!=r.source ||
		c.closedPackageInit!=r.init || c.liveLogicalInput!=r.io.decoder { return nil }
	return slices.Clone(nativeJSONModuleRuntime)
}
