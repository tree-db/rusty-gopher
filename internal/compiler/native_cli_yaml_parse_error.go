package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
)

// The real YAML parse error observes only whether its exact stock
// Sscanf line-number prefix matched. The assigned line is local and is
// never observed if Sscanf fails, including a partial scan. This is not
// a general fmt.Scanner or a fabricated Go error.
type nativeCLIYAMLParseErrorSource struct {
	next *nativeYAMLNextSource
	pkg *Package
	record *types.Named
	method *types.Func
	decl *ast.FuncDecl
	recv,line,msg *types.Var
	guard *ast.IfStmt
	scanf *ast.CallExpr
	address *ast.UnaryExpr
	rawCause *ast.CallExpr
	trim [2]*ast.CallExpr
	cuts [2]*ast.CallExpr
	lineBy,outline,format *ast.CallExpr
	lineByFn,outlineFn *types.Func
}

func nativeYAMLText(info *types.Info,x ast.Expr,s string) bool {
	if x==nil { return false }
	v:=info.Types[x].Value
	return v!=nil && v.Kind()==constant.String && constant.StringVal(v)==s
}
func nativeYAMLBlank(x ast.Expr) bool { id,_:=ast.Unparen(x).(*ast.Ident);return id!=nil && id.Name=="_" }

func prepareNativeCLIYAMLParseErrorSource(next *nativeYAMLNextSource) *nativeCLIYAMLParseErrorSource {
	if next==nil || next.pkg==nil || next.errorBirth==nil { return nil }
	p,info:=next.pkg,next.pkg.Info
	record:=privateMarshalDirectPtr(info.TypeOf(next.errorBirth),p.Type)
	if record==nil { return nil }
	fields,_:=record.Underlying().(*types.Struct)
	if fields==nil || fields.NumFields()!=3 { return nil }
	fname,contents,rawCause:=fields.Field(0),fields.Field(1),fields.Field(2)
	if !types.Identical(fname.Type(),types.Typ[types.String]) || !types.Identical(contents.Type(),types.Typ[types.String]) ||
		!goError(rawCause.Type()) { return nil }
	m:=types.NewMethodSet(types.NewPointer(record)).Lookup(nil,"Error")
	if m==nil { return nil }
	method,_:=m.Obj().(*types.Func)
	if method==nil || method.Pkg()!=p.Type { return nil }
	sig:=method.Type().(*types.Signature)
	decl:=logicalDecl(p,method)
	if sig.Recv()==nil || !encoderOwnedPtr(sig.Recv().Type(),record) || sig.Variadic() ||
		sig.Params().Len()!=0 || sig.Results().Len()!=1 ||
		!types.Identical(sig.Results().At(0).Type(),types.Typ[types.String]) ||
		decl==nil || decl.Body==nil || len(decl.Body.List)!=7 { return nil }
	recv,b:=sig.Recv(),decl.Body.List
	d,_:=b[0].(*ast.DeclStmt)
	if d==nil { return nil }
	g,_:=d.Decl.(*ast.GenDecl)
	if g==nil || g.Tok!=token.VAR || len(g.Specs)!=1 { return nil }
	v,_:=g.Specs[0].(*ast.ValueSpec)
	if v==nil || len(v.Names)!=1 || len(v.Values)!=0 || v.Type==nil { return nil }
	line,_:=info.Defs[v.Names[0]].(*types.Var)
	if line==nil || !types.Identical(line.Type(),types.Typ[types.Int]) { return nil }
	msg,trim2:=logicalInitCall(info,b[1])
	if msg==nil || !types.Identical(msg.Type(),types.Typ[types.String]) || trim2==nil ||
		exactEncoderForeignFunc(info,trim2,"strings","TrimPrefix")==nil || len(trim2.Args)!=2 ||
		!nativeYAMLText(info,trim2.Args[1],"unmarshal errors:\n  ") { return nil }
	trim1:=logicalCall(trim2.Args[0])
	if trim1==nil || exactEncoderForeignFunc(info,trim1,"strings","TrimPrefix")==nil || len(trim1.Args)!=2 ||
		!nativeYAMLText(info,trim1.Args[1],"yaml: ") { return nil }
	cause:=logicalCall(trim1.Args[0])
	if cause==nil || cause.Ellipsis.IsValid() || len(cause.Args)!=0 { return nil }
	cs,_:=ast.Unparen(cause.Fun).(*ast.SelectorExpr)
	if cs==nil || nativeYAMLField(info,recv,cs.X)!=rawCause { return nil }
	got,want:=info.Selections[cs],types.NewMethodSet(rawCause.Type()).Lookup(nil,"Error")
	if got==nil || want==nil || got.Kind()!=types.MethodVal || got.Obj()!=want.Obj() ||
		!types.Identical(got.Recv(),rawCause.Type()) || !slices.Equal(got.Index(),want.Index()) { return nil }

	guard,_:=b[2].(*ast.IfStmt)
	if guard==nil || guard.Else!=nil || guard.Body==nil || len(guard.Body.List)!=1 { return nil }
	as,_:=guard.Init.(*ast.AssignStmt)
	if as==nil || as.Tok!=token.DEFINE || len(as.Lhs)!=2 || len(as.Rhs)!=1 || !nativeYAMLBlank(as.Lhs[0]) { return nil }
	status,_:=logicalID(info,as.Lhs[1],true).(*types.Var)
	scan:=logicalCall(as.Rhs[0])
	fn:=exactEncoderForeignFunc(info,scan,"fmt","Sscanf")
	if status==nil || !goError(status.Type()) || fn==nil || scan==nil || scan.Ellipsis.IsValid() || len(scan.Args)!=3 ||
		logicalID(info,scan.Args[0],false)!=msg || !nativeYAMLText(info,scan.Args[1],"line %d: ") ||
		!nativeYAMLNil(info,cliDrainNE(info,guard.Cond,status)) { return nil }
	ss:=fn.Type().(*types.Signature)
	if ss.Recv()!=nil || !ss.Variadic() || ss.Params().Len()!=3 || ss.Results().Len()!=2 ||
		!types.Identical(ss.Params().At(0).Type(),types.Typ[types.String]) ||
		!types.Identical(ss.Params().At(1).Type(),types.Typ[types.String]) ||
		!types.Identical(ss.Results().At(0).Type(),types.Typ[types.Int]) || !goError(ss.Results().At(1).Type()) { return nil }
	args,_:=ss.Params().At(2).Type().(*types.Slice)
	address,_:=ast.Unparen(scan.Args[2]).(*ast.UnaryExpr)
	if args==nil || !exactRecursiveEmptyInterface(args.Elem()) || address==nil || address.Op!=token.AND ||
		logicalID(info,address.X,false)!=line { return nil }
	ret,_:=guard.Body.List[0].(*ast.ReturnStmt)
	if ret==nil || len(ret.Results)!=1 { return nil }
	fallback,_:=ast.Unparen(ret.Results[0]).(*ast.BinaryExpr)
	if fallback==nil || fallback.Op!=token.ADD || !nativeYAMLText(info,fallback.X,"invalid yaml: ") ||
		nativeYAMLField(info,recv,fallback.Y)!=fname { return nil }
	q:=&nativeCLIYAMLParseErrorSource{next:next,pkg:p,record:record,method:method,decl:decl,recv:recv,line:line,msg:msg,
		guard:guard,scanf:scan,address:address,rawCause:cause,trim:[2]*ast.CallExpr{trim1,trim2}}
	for i,sep:=range []string{": ","\n"} {
		a,_:=b[3+i].(*ast.AssignStmt)
		if a==nil || a.Tok!=token.ASSIGN || len(a.Lhs)!=3 || len(a.Rhs)!=1 { return nil }
		for j,x:=range a.Lhs {
			if i+j==1 { if logicalID(info,x,false)!=msg { return nil } } else if !nativeYAMLBlank(x) { return nil }
		}
		call:=logicalCall(a.Rhs[0])
		if call==nil || exactEncoderForeignFunc(info,call,"strings","Cut")==nil || len(call.Args)!=2 ||
			logicalID(info,call.Args[0],false)!=msg || !nativeYAMLText(info,call.Args[1],sep) { return nil }
		q.cuts[i]=call
	}
	linestr,lineBy:=logicalInitCall(info,b[5])
	if linestr==nil || !types.Identical(linestr.Type(),types.Typ[types.String]) || lineBy==nil || len(lineBy.Args)!=2 ||
		lineBy.Ellipsis.IsValid() || nativeYAMLField(info,recv,lineBy.Args[0])!=contents ||
		logicalID(info,lineBy.Args[1],false)!=line { return nil }
	q.lineByFn,_=logicalID(info,lineBy.Fun,false).(*types.Func)
	if q.lineByFn==nil || q.lineByFn.Pkg()!=p.Type || logicalDecl(p,q.lineByFn)==nil { return nil }
	q.lineBy=lineBy
	ret,_=b[6].(*ast.ReturnStmt)
	if ret==nil || len(ret.Results)!=1 { return nil }
	format:=logicalCall(ret.Results[0])
	if format==nil || exactEncoderForeignFunc(info,format,"fmt","Sprintf")==nil || len(format.Args)!=5 ||
		!nativeYAMLText(info,format.Args[0],"invalid yaml: %s:%d\n%s  %s") ||
		nativeYAMLField(info,recv,format.Args[1])!=fname || logicalID(info,format.Args[2],false)!=line ||
		logicalID(info,format.Args[4],false)!=msg { return nil }
	outline:=logicalCall(format.Args[3])
	if outline==nil || outline.Ellipsis.IsValid() || len(outline.Args)!=3 || logicalID(info,outline.Args[0],false)!=linestr ||
		logicalID(info,outline.Args[1],false)!=line || !cliIndentInt(info,outline.Args[2],0) { return nil }
	q.outlineFn,_=logicalID(info,outline.Fun,false).(*types.Func)
	if q.outlineFn==nil || q.outlineFn.Pkg()!=p.Type || logicalDecl(p,q.outlineFn)==nil { return nil }
	q.outline,q.format=outline,format

	// Scanner may assign line before a later format mismatch. The original
	// failure branch returns without reading that value. No other escape
	// or use exists, so projecting only the real success value is sound.
	lineUses,statusUses:=0,0
	for id,obj:=range info.Uses {
		switch obj {
		case line:
			if id!=cliMarshalWriterIdent(address.X) && id!=cliMarshalWriterIdent(lineBy.Args[1]) &&
				id!=cliMarshalWriterIdent(format.Args[2]) && id!=cliMarshalWriterIdent(outline.Args[1]) { return nil }
			lineUses++
		case status:
			guardExpr,_:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
			if guardExpr==nil || id!=cliMarshalWriterIdent(guardExpr.X) { return nil }
			statusUses++
		}
	}
	if lineUses!=4 || statusUses!=1 { return nil }
	return q
}

type nativeCLIYAMLParseErrorAuthorities struct {
	ownsRecord func(*nativeYAMLNextSource,*types.Named,*types.Func) bool
	ownsCause func(*nativeCLIYAMLParseErrorSource,*ast.CallExpr) bool
	ownsStrings func(*Package,*ast.CallExpr,*types.Func) bool
	ownsLine func(*Package,*ast.CallExpr,*types.Func) bool
	ownsFormat func(*Package,*ast.CallExpr,*types.Func) bool
}
type preparedNativeCLIYAMLParseError struct {
	source *nativeCLIYAMLParseErrorSource
	compiler *Compiler
	init *closedPackageInitPlan
}

func (q *nativeCLIYAMLParseErrorSource) prepare(c *Compiler,init *closedPackageInitPlan,a nativeCLIYAMLParseErrorAuthorities) *preparedNativeCLIYAMLParseError {
	if q==nil || q.pkg==nil || c==nil || init==nil || init.stockTestOnly ||
		c.selectedInitPackage(q.pkg.Type)!=q.pkg || c.heapProfileName!=heapMode ||
		!filepath.IsAbs(c.heapGoRoot) || a.ownsRecord==nil || a.ownsCause==nil ||
		a.ownsStrings==nil || a.ownsLine==nil || a.ownsFormat==nil ||
		!a.ownsRecord(q.next,q.record,q.method) || !a.ownsCause(q,q.rawCause) ||
		!a.ownsLine(q.pkg,q.lineBy,q.lineByFn) || !a.ownsLine(q.pkg,q.outline,q.outlineFn) ||
		!a.ownsFormat(q.pkg,q.format,exactEncoderForeignFunc(q.pkg.Info,q.format,"fmt","Sprintf")) { return nil }
	for _,call:=range q.trim {
		if !a.ownsStrings(q.pkg,call,exactEncoderForeignFunc(q.pkg.Info,call,"strings","TrimPrefix")) { return nil }
	}
	for _,call:=range q.cuts {
		if !a.ownsStrings(q.pkg,call,exactEncoderForeignFunc(q.pkg.Info,call,"strings","Cut")) { return nil }
	}
	// These exact sources define the format-space scanner, decimal int64
	// grammar and overflow. No ambient Go or host sscanf is consulted.
	for path,sha:=range map[string]string{
		"fmt/scan.go":"ac416ad4fba7f9901c737a203950d5d57220d1401e4bc7f0a2420389b88a86cd",
		"strconv/number.go":"dda43e8c91d95f9dea0c46b2fec6637e5520cae099e40c5965dca0e41bbaab9e",
		"internal/strconv/atoi.go":"eb5ad640903abe9e8c8b7fbce8dd3487176dbeb43e8b8b4efa6e73ecb5207ddc",
	} {
		raw,err:=os.ReadFile(filepath.Join(c.heapGoRoot,"src",filepath.FromSlash(path)))
		if err!=nil || fmt.Sprintf("%x",sha256.Sum256(raw))!=sha { return nil }
	}
	return &preparedNativeCLIYAMLParseError{q,c,init}
}

// The final E/F installed nominal record owner invokes this hook for
// precisely the actual if-initializer, preserving the original body.
// All other fmt scanning calls remain unchanged/refused.
func (r *preparedNativeCLIYAMLParseError) emitGuard(e Emitter,n *ast.IfStmt,ret types.Type) string {
	if r==nil || r.source==nil || n!=r.source.guard || !e.production() || e.genericName!="" ||
		e.p!=r.source.pkg || e.c!=r.compiler || e.c.closedPackageInit!=r.init { return "" }
	q:=r.source
	place,path,ok:=e.pointerPlace(q.address.X)
	if !ok || path!="" || e.slotVar(q.address.X)!=q.line {
		e.reject(n,"YAML scan must retain the original local line slot")
	}
	text:=e.eval(q.scanf.Args[0],types.Typ[types.String])
	return "{ "+nativeYAMLLineScanRust+" let _g_yaml_scan_msg = "+text+"; "+
		"if let Some(_g_yaml_scan_line_value) = _g_yaml_scan_line(_g_yaml_scan_msg.bytes()) { ("+place+
		").with_mut(|line| *line = _g_yaml_scan_line_value); } else "+e.stmt(n.Body,ret)+" }\n"
}

// Go fmt's finite scan.go Unicode-space table, not a host locale or
// generic UTF-8 replacement decoder. Non-space bytes remain in the
// input. The only selected format is literal "line %d: "; its final
// space accepts EOF or an initial non-newline Go space. Remaining
// input is unobserved by the original Sscanf call.
const nativeYAMLLineScanRust = `
fn _g_yaml_scan_space(raw:&[u8])->usize {
    match raw {
        [0x09..=0x0d,..] | [0x20,..] => 1,
        [0xc2,0x85,..] | [0xc2,0xa0,..] => 2,
        [0xe1,0x9a,0x80,..] | [0xe2,0x80,0x80..=0x8a,..] |
        [0xe2,0x80,0xa8..=0xa9,..] | [0xe2,0x80,0xaf,..] |
        [0xe2,0x81,0x9f,..] | [0xe3,0x80,0x80,..] => 3,
        _=>0
    }
}
fn _g_yaml_scan_line(raw:&[u8])->Option<i64> {
    let rest=raw.strip_prefix(b"line")?;
    if rest.first()==Some(&b'\n') || _g_yaml_scan_space(rest)==0 {return None;}
    let mut at=0usize;
    // fmt.newScanState sets the input-character ceiling to hugeWid
    // (1<<30). Count the four consumed literal ASCII runes, and count
    // each Unicode space as one rune, not its UTF-8 byte width.
    const SCAN_LIMIT:usize=1<<30;
    let mut consumed=4usize;
    // A format space consumes one or more Unicode spaces except
    // newline. The following decimal verb cannot begin at newline.
    while at<rest.len() && consumed<SCAN_LIMIT && rest[at]!=b'\n' {
        let width=_g_yaml_scan_space(&rest[at..]);
        if width==0 {break;}
        at+=width;
        consumed+=1;
    }
    if consumed==SCAN_LIMIT {return None;}
    let neg=rest.get(at)==Some(&b'-');
    if neg || rest.get(at)==Some(&b'+') {at+=1;consumed+=1;}
    let start=at;
    let limit=(i64::MAX as u64)+(if neg {1u64} else {0u64});
    let mut value=0u64;
    while consumed<SCAN_LIMIT {
        let Some(&digit)=rest.get(at) else {break;};
        if !digit.is_ascii_digit(){break;}
        value=value.checked_mul(10)?.checked_add(u64::from(digit-b'0'))?;
        if value>limit {return None;}
        at+=1;
        consumed+=1;
    }
    if at==start || consumed==SCAN_LIMIT || rest.get(at)!=Some(&b':'){return None;}
    at+=1;
    consumed+=1;
    let trailing=&rest[at..];
    // The trailing format space accepts actual EOF or the scanner's
    // logical EOF after its original rune limit.
    if consumed<SCAN_LIMIT && !trailing.is_empty() && (trailing[0]==b'\n'||_g_yaml_scan_space(trailing)==0){return None;}
    if neg {
        if value==(1u64<<63) {Some(i64::MIN)} else {Some(-(value as i64))}
    } else { Some(value as i64) }
}
`
