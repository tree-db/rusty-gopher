package compiler

import (
	"go/ast"
	"go/types"
)

// The actual CLI package's original fmt binding contains three ordinary
// prefixed error prints, the separately checked help/version output and
// the two numeric option Errorf calls. Do not use a general fmt permission
// merely because the input has already been typed.
type nativeCLIFormatBindingSource struct {
	c *Compiler
	p *Package
	home *preparedNativeCommandIO
	exit *nativeCLIExitSource
	process *nativeCLIProcessSource
	header *nativeCLIHeaderPlan
	modes *nativeCLIInputModes
	file *ast.File
	spec *ast.ImportSpec
	binding *types.PkgName
	prefix map[*ast.CallExpr]*ast.FuncDecl
}

func prepareNativeCLIFormatBindingSource(c *Compiler, exit *nativeCLIExitSource,
	header *nativeCLIHeaderPlan,modes *nativeCLIInputModes) *nativeCLIFormatBindingSource {
	if c == nil || exit == nil || exit.home == nil || exit.home.compiler != c ||
		exit.process == nil || exit.process.pkg == nil || exit.process.pkg.Info == nil ||
		header == nil || header.c != c || header.flag == nil || modes == nil ||
		modes.flags != header.flag || modes.run != header.body ||
		header.flag.position == nil || header.flag.position.source != exit.flags ||
		c.pkgs["fmt"] != nil {
		return nil
	}
	p, process := exit.process.pkg, exit.process
	if p.Type == nil || c.pkgs[p.ImportPath] != p || p.ForTest != "" ||
		process.ops.format == nil || process.ops.stderr == nil {
		return nil
	}
	type site struct {
		call *ast.CallExpr
		fn *types.Func
		decl *ast.FuncDecl
	}
	rows := []site{
		{exit.format,process.ops.format,exit.run},
		{process.formats[0],process.ops.format,process.decl},
		{process.formats[1],process.ops.format,process.decl},
		{header.help.call,header.help.fn,header.body},
		{header.version.call,header.version.fn,header.body},
		{header.display,header.displayFn,header.body},
		{modes.fault[0],modes.faultFn[0],modes.run},
		{modes.fault[1],modes.faultFn[1],modes.run},
	}
	q := &nativeCLIFormatBindingSource{c:c,p:p,home:exit.home,exit:exit,process:process,
		header:header,modes:modes,prefix:make(map[*ast.CallExpr]*ast.FuncDecl)}
	stock := process.ops.format.Pkg()
	if stock == nil || stock.Path() != "fmt" ||
		!pinnedProcessStockSource(c.heapGoRoot,"src/fmt/print.go",32546,"57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1") ||
		!pinnedProcessStockSource(c.heapGoRoot,"src/fmt/format.go",14069,"a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335") ||
		!pinnedProcessStockSource(c.heapGoRoot,"src/fmt/errors.go",2299,"01fd304868493a3aa1198cc79a56274930f687353e9405211ca063c1b8195ea6") {
		return nil
	}
	calls := make(map[*ast.CallExpr]bool,len(rows))
	qualifiers := make(map[*ast.Ident]bool,len(rows))
	for idx, row := range rows {
		if row.call == nil || row.fn == nil || row.decl == nil || row.fn.Pkg()!=stock ||
			stock.Scope().Lookup(row.fn.Name())!=row.fn || row.call.Ellipsis.IsValid() ||
			c.standardImportedFunc(p,row.call)!=row.fn || calls[row.call] {
			return nil
		}
		sel,_ := ast.Unparen(row.call.Fun).(*ast.SelectorExpr)
		if sel==nil {
			return nil
		}
		qual:=nativeInputIdent(sel.X)
		if qual==nil || qualifiers[qual] {return nil}
		b,_:=p.Info.Uses[qual].(*types.PkgName)
		if b==nil || b.Pkg()!=p.Type || b.Imported()!=stock ||
			q.binding!=nil && q.binding!=b || p.Info.Uses[sel.Sel]!=row.fn {
			return nil
		}
		q.binding=b
		qualifiers[qual],calls[row.call]=true,true
		if idx<3 {
			_,recv:=nativeInputOwner(p,row.decl)
			if len(row.call.Args)!=4 || recv==nil ||
				!nativeCLIProcessField(p,row.call.Args[0],recv,process.ops.stderr) ||
				!nativeCLIProcessError(p.Info.TypeOf(row.call.Args[3])) {
				return nil
			}
			q.prefix[row.call]=row.decl
		}
	}
	for idx,file:=range p.Files {
		for _,im:=range file.Imports {
			if checkedInitImport(p,im)!=q.binding {continue}
			if q.file!=nil || q.spec!=nil || !c.explicitInitSelectedFile(p,idx,file) ||
				im.Name!=nil && (im.Name.Name=="_"||im.Name.Name==".") {return nil}
			q.file,q.spec=file,im
		}
	}
	if q.file==nil || q.spec==nil {return nil}
	parents:=parentNodes(q.file)
	for _,row:=range rows {
		found:=false
		for n:=ast.Node(row.call);n!=nil;n=parents[n] {
			if _,literal:=n.(*ast.FuncLit);literal {return nil}
			if d,decl:=n.(*ast.FuncDecl);decl {
				found=d==row.decl
				break
			}
		}
		if !found {return nil}
	}
	seen:=0
	for id,obj:=range p.Info.Uses {
		if obj!=q.binding {continue}
		if !qualifiers[id] {return nil}
		seen++
	}
	if seen!=len(rows) {return nil}
	return q
}

// A physical source reservation, not final fmt admission. The actual
// completed receiver, error text and flag/header renderers must be retained.
func(q *nativeCLIFormatBindingSource) ownsSource(c *Compiler,p *Package,f *ast.File,im *ast.ImportSpec)bool {
	return q!=nil && c!=nil && q.c==c && p!=nil && p.Info!=nil && q.p==p &&
		q.file==f && q.spec==im && im!=nil && checkedInitImport(p,im)==q.binding
}

// Only the final E nominal error-domain owner may implement this. The exact
// fmt %s observer needs the actual argument, Error method dispatch, nonnil
// interface and actual typed-nil/formatter precedence. It may not be inferred
// merely from Go error assignability or from an unrelated error source.
type nativeCLIErrorStringAuthority interface {
	ownsPrepared(*Compiler,*closedPackageInitPlan,*Package,*ast.CallExpr,ast.Expr) bool
	ownsCLIErrorString(*Compiler,*Package,*ast.CallExpr,ast.Expr) bool
}

type preparedNativeCLIFormatBinding struct {
	source *nativeCLIFormatBindingSource
	io *preparedNativeCommandIOCommit
	output *preparedNativeProcessOutputFields
	text nativeCLIErrorStringAuthority
}

func(q *nativeCLIFormatBindingSource) finish(c *Compiler,io *preparedNativeCommandIOCommit,
	output *preparedNativeProcessOutputFields,text nativeCLIErrorStringAuthority)*preparedNativeCLIFormatBinding{
	if q==nil || c==nil || q.c!=c || io==nil || io.prepare!=q.home ||
		io.init==nil || output==nil || text==nil ||
		!output.samePrepared(c,io.init,io) || output.pkg!=q.p ||
		!q.ownsSource(c,q.p,q.file,q.spec) {
		return nil
	}
	for call,d:=range q.prefix {
		_,recv:=nativeInputOwner(q.p,d)
		if recv==nil || !output.ownsOutputRead(q.p,call.Args[0],recv,borrowedProcessStderr) ||
			!text.ownsPrepared(c,io.init,q.p,call,call.Args[3]) {return nil}
	}
	_,recv:=nativeInputOwner(q.p,q.header.body)
	if recv==nil {return nil}
	for _,call:=range []*ast.CallExpr{q.header.help.call,q.header.version.call,q.header.display}{
		if !output.ownsOutputRead(q.p,call.Args[0],recv,borrowedProcessStdout){return nil}
	}
	return &preparedNativeCLIFormatBinding{source:q,io:io,output:output,text:text}
}

func(r *preparedNativeCLIFormatBinding) installed(c *Compiler)bool {
	return r!=nil && r.source!=nil && c!=nil && r.source.c==c && r.io!=nil &&
		r.io.prepare==r.source.home && c.closedPackageInit==r.io.init &&
		c.nativeCommandMathIO==r.io && c.usesErrorValues() &&
		r.output!=nil && r.output.sameInstalled(c,r.io.init) && r.text!=nil
}

// Only the three actual expression statements discard the result tuple.
// Arguments are sampled in the original order. Error formatting runs
// once on the same live error after all call arguments are evaluated,
// and the one stdlib Fprintf write goes to the same borrowed Writer.
func(r *preparedNativeCLIFormatBinding) renderPrefix(e Emitter,d *ast.FuncDecl,call *ast.CallExpr,fn *types.Func)string {
	if !r.installed(e.c) || e.p!=r.source.p || !e.production() || e.genericName!="" ||
		call==nil || fn!=r.source.process.ops.format || r.source.prefix[call]!=d || d==nil ||
		!r.text.ownsCLIErrorString(e.c,e.p,call,call.Args[3]) {return ""}
	_,recv:=nativeInputOwner(e.p,d)
	if recv==nil || !r.output.ownsOutputRead(e.p,call.Args[0],recv,borrowedProcessStderr) {return ""}
	e.c.usesSlice,e.c.usesWriterIO=true,true
	return "{ let _g_error_writer = "+e.eval(call.Args[0],nil)+"; "+
		"let _g_error_label = "+e.eval(call.Args[2],types.Typ[types.String])+"; "+
		"let _g_error_value = "+e.eval(call.Args[3],types.Universe.Lookup("error").Type())+"; "+
		"let _g_error_text = crate::go_error::error_text(&_g_error_value); "+
		"let mut _g_error_bytes = _g_error_label.bytes().to_vec(); "+
		"_g_error_bytes.extend_from_slice(b\": \"); "+
		"_g_error_bytes.extend_from_slice(_g_error_text.bytes()); "+
		"_g_error_bytes.push(b'\\n'); "+
		"let _ = _g_error_writer.write(crate::go_slice::Slice::literal(_g_error_bytes)); }"
}

// Same exact stdout lender for the three already checked header call
// expressions. Their real renderer stages all original operands.
func(r *preparedNativeCLIFormatBinding) writeHeader(e Emitter,call *ast.CallExpr,fn *types.Func,
	field *types.Var,writer,bytes string)string{
	if !r.installed(e.c) || e.p!=r.source.p || !e.production() || e.genericName!="" ||
		call==nil || field!=r.source.header.output || writer=="" || bytes=="" {return ""}
	h:=r.source.header
	if !((call==h.help.call&&fn==h.help.fn)||(call==h.version.call&&fn==h.version.fn)||
		(call==h.display&&fn==h.displayFn)) {return ""}
	_,recv:=nativeInputOwner(e.p,h.body)
	if !r.output.ownsOutputRead(e.p,call.Args[0],recv,borrowedProcessStdout){return ""}
	e.c.usesSlice,e.c.usesWriterIO=true,true
	return "let _ = "+writer+".write(crate::go_slice::Slice::literal(("+bytes+").to_vec()));"
}

// Final physical admission is reached only together with the actual
// installed flag/header/option-error owner. No separate fmt flag is set.
func(r *preparedNativeCLIFormatBinding) ownsInstalled(c *Compiler,p *Package,f *ast.File,im *ast.ImportSpec,
	flags *nativeCLIFlagSelectionRender,modes *nativeCLIInputModesReady)bool {
	if !r.installed(c) || !r.source.ownsSource(c,p,f,im) ||
		flags==nil || modes==nil || flags.source!=r.source.header.flag ||
		flags.io!=r.io || flags.start!=r.io.init || modes.flags!=flags || modes.source!=r.source.modes {
		return false
	}
	e:=Emitter{c:c,p:p}
	if !flags.matches(e) {return false}
	for i:=0;i<2;i++ {
		if !modes.ownsFault(e,r.source.modes.run,r.source.modes.fault[i],r.source.modes.faultFn[i]) {return false}
	}
	for call:=range r.source.prefix {
		if !r.text.ownsCLIErrorString(c,p,call,call.Args[3]) {return false}
	}
	return true
}
