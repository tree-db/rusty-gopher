package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// The ordinary command reads the original runtime-selected query and
// consumes the exact same live argv header. No query literal is selected
// by translation; only the Go source's own no-argument default stays a
// literal. The later input_filename closure reads the original args slot.
type nativeCLIQuerySelection struct {
	c *Compiler
	flags *preparedNativeCLIFlagSelection
	home *preparedNativeCommandIO
	status *nativeCLIExitStatus
	p *Package
	run *ast.FuncDecl
	args,arg,fname *types.Var
	choice *ast.IfStmt
	read *preparedTextFileRead
	missing,trim,parse *ast.CallExpr
	missingFn,trimFn,parseFn *types.Func
	text *ast.CallExpr
	assign [2]*ast.AssignStmt
	parseBirth *ast.UnaryExpr
}

func nativeCLIQueryInt(p *Package,x ast.Expr,want int64) bool {
	if x==nil {return false}
	v:=p.Info.Types[ast.Unparen(x)].Value
	return v!=nil && v.Kind()==constant.Int && constant.Compare(v,token.EQL,constant.MakeInt64(want))
}

func nativeCLIQueryIndex(p *Package,x ast.Expr,args *types.Var)bool {
	n,_:=ast.Unparen(x).(*ast.IndexExpr)
	return n!=nil && nativeInputUse(p,n.X)==args && nativeCLIQueryInt(p,n.Index,0)
}
func nativeCLIQueryTail(p *Package,x ast.Expr,args *types.Var)bool {
	n,_:=ast.Unparen(x).(*ast.SliceExpr)
	return n!=nil && !n.Slice3 && n.High==nil && n.Max==nil &&
		nativeInputUse(p,n.X)==args && nativeCLIQueryInt(p,n.Low,1)
}
func nativeCLIQueryZeroArgs(p *Package,x ast.Expr,args *types.Var)bool {
	b:=terminalBinary(x,token.EQL)
	if b==nil || !nativeCLIQueryInt(p,b.Y,0) {return false}
	n,_:=ast.Unparen(b.X).(*ast.CallExpr)
	return n!=nil && !n.Ellipsis.IsValid() && len(n.Args)==1 &&
		nativeCLIProcessBuiltin(p,n.Fun,"len") && nativeInputUse(p,n.Args[0])==args
}

func prepareNativeCLIQuerySelection(c *Compiler,flags *preparedNativeCLIFlagSelection,
	home *preparedNativeCommandIO,status *nativeCLIExitStatus)*nativeCLIQuerySelection{
	if c==nil || flags==nil || flags.compiler!=c || flags.position==nil ||
		flags.position.source==nil || home==nil || home.compiler!=c || home.aux==nil ||
		status==nil || status.input==nil || status.enable==nil {
		return nil
	}
	src:=flags.position.source
	p:=src.pkg
	if p==nil || p.Info==nil || p!=home.aux.pkg || src.run==nil {return nil}
	d:=logicalDecl(p,src.run)
	if d==nil || d.Body==nil{return nil}
	sig,recv:=nativeInputOwner(p,d)
	if sig==nil || recv==nil ||
		status.input.pkg!=p || status.input.owner!=d || sig.Params().Len()!=1 ||
		sig.Results().Len()!=1 || status.named!=sig.Results().At(0) ||
		!types.Identical(sig.Params().At(0).Type(),types.NewSlice(types.Typ[types.String])) {
		return nil
	}
	q:=&nativeCLIQuerySelection{c:c,flags:flags,home:home,status:status,p:p,run:d,args:sig.Params().At(0)}
	h:=-1
	for i,n:=range d.Body.List {if n==status.enable {if h!=-1{return nil};h=i}}
	if h<2 || h+2>=len(d.Body.List){return nil}
	decl,_:=d.Body.List[h-2].(*ast.DeclStmt)
	if decl==nil{return nil}
	g,_:=decl.Decl.(*ast.GenDecl)
	if g==nil || g.Tok!=token.VAR || len(g.Specs)!=1 {return nil}
	v,_:=g.Specs[0].(*ast.ValueSpec)
	if v==nil || v.Type==nil || len(v.Names)!=2 || len(v.Values)!=0 ||
		!types.Identical(p.Info.TypeOf(v.Type),types.Typ[types.String]) {return nil}
	q.arg,_=p.Info.Defs[v.Names[0]].(*types.Var)
	q.fname,_=p.Info.Defs[v.Names[1]].(*types.Var)
	if q.arg==nil || q.fname==nil || q.arg==q.fname {return nil}
	q.choice,_=d.Body.List[h-1].(*ast.IfStmt)
	if q.choice==nil || q.choice.Init!=nil || q.choice.Body==nil ||
		len(q.choice.Body.List)!=4 || !nativeCLIColorFlag(p,q.choice.Cond,src.options,"from-file","f") {
		return nil
	}
	fileRows:=q.choice.Body.List
	missing,_:=fileRows[0].(*ast.IfStmt)
	if missing==nil || missing.Init!=nil || missing.Else!=nil || missing.Body==nil ||
		len(missing.Body.List)!=1 || !nativeCLIQueryZeroArgs(p,missing.Cond,q.args){return nil}
	q.missing,q.missingFn=nativeModulePathCall(p,nativeCLIProcessPlainReturn(missing.Body.List[0]),"errors","New",1)
	if q.missing==nil || !nativeEnvironStringConstant(p,q.missing.Args[0],"expected a query file for flag `-f'"){
		return nil
	}
	bind,_:=fileRows[1].(*ast.AssignStmt)
	q.read=home.aux.read[bind]
	if bind==nil || q.read==nil || q.read.binding!=bind || q.read.guard!=fileRows[2] ||
		q.read.call==nil || !nativeCLIQueryIndex(p,q.read.path,q.args) || len(q.read.text)!=1 {return nil}
	q.assign[0],_=fileRows[3].(*ast.AssignStmt)
	if q.assign[0]==nil || !q.assignmentShape(q.assign[0]) ||
		!nativeCLIQueryIndex(p,q.assign[0].Rhs[2],q.args) {return nil}
	q.text,_=ast.Unparen(q.assign[0].Rhs[0]).(*ast.CallExpr)
	if q.text==nil || !q.read.text[q.text] ||
		nativeInputUse(p,q.text.Args[0])!=q.read.contents {return nil}

	noArgs,_:=q.choice.Else.(*ast.IfStmt)
	if noArgs==nil || noArgs.Init!=nil || noArgs.Body==nil || len(noArgs.Body.List)!=1 ||
		!nativeCLIQueryZeroArgs(p,noArgs.Cond,q.args) {return nil}
	zero,_:=noArgs.Body.List[0].(*ast.AssignStmt)
	if zero==nil || zero.Tok!=token.ASSIGN || len(zero.Lhs)!=1 || len(zero.Rhs)!=1 ||
		nativeInputUse(p,zero.Lhs[0])!=q.arg || !nativeEnvironStringConstant(p,zero.Rhs[0],"."){return nil}
	other,_:=noArgs.Else.(*ast.BlockStmt)
	if other==nil || len(other.List)!=1{return nil}
	q.assign[1],_=other.List[0].(*ast.AssignStmt)
	if q.assign[1]==nil || !q.assignmentShape(q.assign[1]) ||
		!nativeEnvironStringConstant(p,q.assign[1].Rhs[2],"<arg>"){return nil}
	q.trim,q.trimFn=nativeModulePathCall(p,q.assign[1].Rhs[0],"strings","TrimSpace",1)
	if q.trim==nil || !nativeCLIQueryIndex(p,q.trim.Args[0],q.args) {return nil}

	// The same live query/fname feeds the actual Parse call and the
	// original error wrapper. The named ExitStatus defer occurs between
	// the selection and Parse, not at an earlier phase or at function exit.
	pa:=nativeCLIProcessShort(d.Body.List[h+1],2)
	if pa==nil || nativeInputDef(p,pa.Lhs[0])==nil ||
		nativeInputUse(p,pa.Lhs[1])!=status.named {return nil}
	q.parse,_=ast.Unparen(pa.Rhs[0]).(*ast.CallExpr)
	if q.parse==nil || q.parse.Ellipsis.IsValid() || len(q.parse.Args)!=1 ||
		nativeInputUse(p,q.parse.Args[0])!=q.arg{return nil}
	sel,_:=ast.Unparen(q.parse.Fun).(*ast.SelectorExpr)
	if sel==nil{return nil}
	q.parseFn,_=p.Info.Uses[sel.Sel].(*types.Func)
	if q.parseFn==nil || !nativeCLIProcessImportFunction(p,q.parse,q.parseFn,1){return nil}
	guard,_:=d.Body.List[h+2].(*ast.IfStmt)
	if guard==nil || guard.Init!=nil || guard.Else!=nil || guard.Body==nil || len(guard.Body.List)!=1 ||
		!nativeCLIProcessNotNil(p,guard.Cond,status.named){return nil}
	q.parseBirth,_=ast.Unparen(nativeCLIProcessPlainReturn(guard.Body.List[0])).(*ast.UnaryExpr)
	if q.parseBirth==nil || q.parseBirth.Op!=token.AND{return nil}
	lit,_:=ast.Unparen(q.parseBirth.X).(*ast.CompositeLit)
	if lit==nil || len(lit.Elts)!=3 || nativeInputUse(p,lit.Elts[0])!=q.fname ||
		nativeInputUse(p,lit.Elts[1])!=q.arg || nativeInputUse(p,lit.Elts[2])!=status.named{return nil}
	return q
}

func(q *nativeCLIQuerySelection) assignmentShape(a *ast.AssignStmt)bool{
	return a!=nil && a.Tok==token.ASSIGN && len(a.Lhs)==3 && len(a.Rhs)==3 &&
		nativeInputUse(q.p,a.Lhs[0])==q.arg && nativeInputUse(q.p,a.Lhs[1])==q.args &&
		nativeInputUse(q.p,a.Lhs[2])==q.fname && nativeCLIQueryTail(q.p,a.Rhs[1],q.args)
}

// The ready source uses the exact same successful ReadFile conversion,
// parsed flag storage, and actual Parse wrapper. The selected ordinary
// TrimSpace provider remains a distinct physical typed import receipt.
type preparedNativeCLIQuerySelection struct {
	source *nativeCLIQuerySelection
	io *preparedNativeCommandIOCommit
	flags *nativeCLIFlagSelectionRender
	parse *nativeCLIQueryParseErrorReady
	ownsTrim func(*Compiler,*Package,*ast.CallExpr,*types.Func)bool
}

func(q *nativeCLIQuerySelection) finish(c *Compiler,io *preparedNativeCommandIOCommit,
	flags *nativeCLIFlagSelectionRender,parse *nativeCLIQueryParseErrorReady,
	ownsTrim func(*Compiler,*Package,*ast.CallExpr,*types.Func)bool)*preparedNativeCLIQuerySelection{
	if q==nil || c==nil || c!=q.c || io==nil || io.prepare!=q.home ||
		flags==nil || flags.source!=q.flags || flags.io!=io || flags.start!=io.init ||
		parse==nil || parse.source==nil || parse.c!=c || parse.init!=io.init ||
		parse.source.p!=q.p || parse.source.parse!=q.parse || parse.source.birth!=q.parseBirth || parse.source.core==nil ||
		!parse.source.core.ownsParseFailure(q.p,q.parse,q.parseFn) ||
		ownsTrim==nil || !ownsTrim(c,q.p,q.trim,q.trimFn){return nil}
	return &preparedNativeCLIQuerySelection{q,io,flags,parse,ownsTrim}
}

func(r *preparedNativeCLIQuerySelection) installed(e Emitter)bool{
	if r==nil || r.source==nil || r.io==nil || r.flags==nil || r.parse==nil ||
		r.ownsTrim==nil || !r.flags.matches(e) || e.p!=r.source.p || r.source.c!=e.c ||
		!r.parse.active(e.c) || e.c.processInput==nil || r.io.prepare!=r.source.home {
		return false
	}
	q:=r.source
	return e.c.processInput.readFileText[q.read.binding]==q.read &&
		e.c.processInput.readFileCasts[q.text]==q.read && r.ownsTrim(e.c,e.p,q.trim,q.trimFn)
}

// Both source branches dominate by the actual nonzero args header: the
// file branch returns when empty, the direct branch is the else of the
// actual len==0 test. The authenticated TrimSpace and unescaped byte
// conversion cannot rebind this header. Stage each actual RHS once before
// committing the three original assignments, including an addressable
// args slot if the later filename callback captures it.
func(r *preparedNativeCLIQuerySelection) renderAssignment(e Emitter,d *ast.FuncDecl,a *ast.AssignStmt)string{
	if !r.installed(e) || d!=r.source.run || a==nil ||
		a!=r.source.assign[0] && a!=r.source.assign[1] || !r.source.assignmentShape(a){return ""}
	var b strings.Builder
	b.WriteString("{\n")
	places:=make([]bool,3)
	for i,lhs:=range a.Lhs{
		if base,path,ok:=e.pointerPlace(lhs);ok{
			if path!="" || base=="" {e.reject(lhs,"query selection requires its actual local destination")}
			places[i]=true
			fmt.Fprintf(&b,"let _g_query_place%d = %s;\n",i,base)
		}
	}
	for i,x:=range a.Rhs {
		fmt.Fprintf(&b,"let _g_query_rhs%d = %s;\n",i,e.eval(x,e.p.Info.TypeOf(a.Lhs[i])))
	}
	for i,lhs:=range a.Lhs{
		if places[i]{
			fmt.Fprintf(&b,"_g_query_place%d.with_mut(|v| { *v = _g_query_rhs%d; });\n",i,i)
		}else{
			fmt.Fprintf(&b,"%s = _g_query_rhs%d;\n",e.lhs(lhs),i)
		}
	}
	b.WriteString("}\n")
	return b.String()
}

// The actual strings import in the same CLI source file is the original
// query TrimSpace together with both numbered argument Reader constructors.
// The two latter rows must be the actual live JSON argument sources; no
// other constructor or broad strings import inherits their permission.
type nativeCLIQueryStrings struct {
	c *Compiler
	query *nativeCLIQuerySelection
	ingress *liveJSONNumberedIngress
	file *ast.File
	im *ast.ImportSpec
	binding *types.PkgName
}

func prepareNativeCLIQueryStrings(c *Compiler,q *nativeCLIQuerySelection,ingress *liveJSONNumberedIngress)*nativeCLIQueryStrings{
	if c==nil || q==nil || q.c!=c || q.p==nil || q.p.Info==nil || q.home==nil ||
		ingress==nil || ingress.pkg!=q.p || !ingress.matches(q.home.decoder) ||
		q.trim==nil || q.trimFn==nil || q.trimFn.Pkg()==nil ||
		q.trimFn.Pkg().Path()!="strings" || c.pkgs["strings"]!=nil ||
		len(ingress.arguments)!=2 ||
		!pinnedProcessStockSource(c.heapGoRoot,"src/strings/strings.go",33374,"ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef") ||
		!pinnedProcessStockSource(c.heapGoRoot,"src/strings/reader.go",3940,"cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d") ||
		!pinnedProcessStockSource(c.heapGoRoot,"src/unicode/graphic.go",4503,"46a43107a87c88cf17a05a557e00dbf6b0f4bb53ebcd7d3035e02f1e67c428be") ||
		!pinnedProcessStockSource(c.heapGoRoot,"src/unicode/tables.go",243953,"6a88d48746c4b2c471cc04ae40559694b734770212e6f5ea5f1962adb0c0bdb1") ||
		!pinnedProcessStockSource(c.heapGoRoot,"src/unicode/utf8/utf8.go",17440,"3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54") {
		return nil
	}
	p,stock:=q.p,q.trimFn.Pkg()
	if stock.Scope().Lookup("TrimSpace")!=q.trimFn || c.standardImportedFunc(p,q.trim)!=q.trimFn{return nil}
	newReader,_:=stock.Scope().Lookup("NewReader").(*types.Func)
	if newReader==nil||newReader.Pkg()!=stock{return nil}
	out:=&nativeCLIQueryStrings{c:c,query:q,ingress:ingress}
	qualifiers:=make(map[*ast.Ident]bool,3)
	calls:=map[*ast.CallExpr]*types.Func{q.trim:q.trimFn}
	for call,row:=range ingress.arguments {
		if !ingress.checkedArgument(call,row.guard,row.value) || row.reader==nil ||
			calls[row.reader]!=nil || c.standardImportedFunc(p,row.reader)!=newReader {
			return nil
		}
		calls[row.reader]=newReader
	}
	for call,fn:=range calls {
		if call==nil||call.Ellipsis.IsValid()||len(call.Args)!=1{return nil}
		sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel==nil||p.Info.Uses[sel.Sel]!=fn{return nil}
		id:=nativeInputIdent(sel.X)
		if id==nil||qualifiers[id]{return nil}
		b,_:=p.Info.Uses[id].(*types.PkgName)
		if b==nil||b.Pkg()!=p.Type||b.Imported()!=stock||out.binding!=nil&&out.binding!=b{return nil}
		out.binding=b
		qualifiers[id]=true
	}
	for idx,file:=range p.Files {
		for _,im:=range file.Imports {
			if checkedInitImport(p,im)!=out.binding{continue}
			if out.file!=nil||out.im!=nil||!c.explicitInitSelectedFile(p,idx,file)||
				im.Name!=nil&&(im.Name.Name=="_"||im.Name.Name=="."){return nil}
			out.file,out.im=file,im
		}
	}
	if out.file==nil||out.im==nil{return nil}
	parents:=parentNodes(out.file)
	for call:=range calls {
		found:=false
		for n:=ast.Node(call);n!=nil;n=parents[n]{
			if _,lit:=n.(*ast.FuncLit);lit{return nil}
			if d,decl:=n.(*ast.FuncDecl);decl{found=d==q.run;break}
		}
		if !found{return nil}
	}
	seen:=0
	for id,obj:=range p.Info.Uses{
		if obj!=out.binding{continue}
		if !qualifiers[id]{return nil}
		seen++
	}
	if seen!=3{return nil}
	return out
}

func(q *nativeCLIQueryStrings) ownsSource(c *Compiler,p *Package,f *ast.File,im *ast.ImportSpec)bool{
	return q!=nil&&c!=nil&&q.c==c&&q.query!=nil&&q.query.p==p&&p!=nil&&p.Info!=nil&&
		q.file==f&&q.im==im&&im!=nil&&checkedInitImport(p,im)==q.binding&&
		q.ingress!=nil&&q.query.home!=nil&&q.ingress.matches(q.query.home.decoder)
}

func(q *nativeCLIQueryStrings) ownsTrim(c *Compiler,p *Package,call *ast.CallExpr,fn *types.Func)bool{
	return q!=nil&&q.ownsSource(c,p,q.file,q.im)&&call==q.query.trim&&fn==q.query.trimFn
}

func(q *nativeCLIQueryStrings) ownsInstalled(c *Compiler,io *preparedNativeCommandIOCommit,p *Package,f *ast.File,im *ast.ImportSpec)bool{
	return q!=nil&&q.ownsSource(c,p,f,im)&&io!=nil&&io.prepare==q.query.home&&
		c.closedPackageInit==io.init&&c.liveLogicalInput==io.decoder&&q.ingress.matches(io.decoder)&&
		c.nativeCommandMathIO==io
}
