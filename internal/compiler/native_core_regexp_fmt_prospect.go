package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// This is a diagnostic-only physical fmt binding. It neither implements
// regexp.Compile nor formats a native error, and cannot authorize actual
// startup/emission while its regexp provider remains prospective.
type nativeCoreRegexpFmtProspect struct {
	compiler *Compiler
	root string
	plan *startupQuotedErrorPairs
}

func (q *nativeCoreRegexpFmtProspect) owns(c *Compiler,p *Package,f *ast.File,im *ast.ImportSpec) bool {
	return q!=nil && c!=nil && c==q.compiler && c.heapProfileName==heapMode && c.heapGoRoot==q.root &&
		q.plan!=nil && p==q.plan.pkg && f==q.plan.file && im==q.plan.spec &&
		q.plan.binding==checkedInitImport(p,im) && len(q.plan.pairs)==1
}

func (c *Compiler) prepareNativeCoreRegexpFmtProspect(p *Package) *nativeCoreRegexpFmtProspect {
	if c==nil || p==nil || p.Info==nil || !c.eligibleOrdinaryAnyDataPackage(p) ||
		!c.standardFmtErrors || c.pkgs["fmt"]!=nil || c.pkgs["regexp"]!=nil ||
		c.rustLayout!=nil || c.stdlibCallAudit!=nil || c.closedPackageInit!=nil ||
		c.heapProfileName!=heapMode || c.heapClasses=="" || !filepath.IsAbs(c.heapGoRoot) {
		return nil
	}
	var found *startupQuotedErrorPairs
	for i,f:=range p.Files {
		if !c.explicitInitSelectedFile(p,i,f) { return nil }
		for _,spec:=range f.Imports {
			if q:=c.checkStartupRegexpErrorfBinding(p,f,spec); q!=nil {
				if found!=nil { return nil }
				found=q
			}
		}
	}
	if found==nil || !pinnedNativeEncoderFallbackFmtSources(c.heapGoRoot) ||
		!pinnedProspectiveRegexpErrors(c.heapGoRoot) {
		return nil
	}
	return &nativeCoreRegexpFmtProspect{c,c.heapGoRoot,found}
}
type startupQuotedErrorPair struct {
	pkg *Package
	format *ast.CallExpr
	producer *ast.CallExpr
	value *types.Var
	leading,middle,trailing string
}

type startupQuotedErrorPairs struct {
	file *ast.File
	spec *ast.ImportSpec
	pkg *Package
	binding *types.PkgName
	pairs map[*ast.CallExpr]*startupQuotedErrorPair
}

func startupErrorPairIdent(p *Package,x ast.Expr,decl bool) (*ast.Ident,*types.Var) {
	id,_:=ast.Unparen(x).(*ast.Ident)
	if id==nil { return nil,nil }
	if decl {
		v,_:=p.Info.Defs[id].(*types.Var)
		return id,v
	}
	v,_:=p.Info.Uses[id].(*types.Var)
	return id,v
}

func splitStartupQuotedErrorFormat(f string) ([3]string,bool) {
	var out [3]string
	var part strings.Builder
	next:=0
	for i:=0;i<len(f);i++ {
		if f[i]!='%' {
			part.WriteByte(f[i])
			continue
		}
		i++
		if i>=len(f) {
			return out,false
		}
		if f[i]=='%' {
			part.WriteByte('%')
			continue
		}
		if next>1 || f[i]!="qs"[next] {
			return out,false
		}
		out[next]=part.String()
		part.Reset()
		next++
	}
	if next!=2 { return out,false }
	out[2]=part.String()
	return out,true
}

func (c *Compiler) checkedRegexpCompileProducer(p *Package, call *ast.CallExpr) bool {
	if call==nil || len(call.Args)!=1 || call.Ellipsis.IsValid() {
		return false
	}
	f:=c.standardImportedFunc(p,call)
	if f==nil || f.Pkg().Path()!="regexp" || f.Name()!="Compile" || f.Pkg().Scope().Lookup("Compile")!=f {
		return false
	}
	r,_:=f.Pkg().Scope().Lookup("Regexp").(*types.TypeName)
	if r==nil || r.IsAlias() { return false }
	s:=f.Type().(*types.Signature)
	return s.Recv()==nil && exactCallSignatureTypes(s,[]types.Type{types.Typ[types.String]},
		[]types.Type{types.NewPointer(r.Type()),types.Universe.Lookup("error").Type()})
}

func directStartupErrorfFunction(c *Compiler,p *Package,n *ast.CallExpr,provider *types.Package) bool {
	f:=c.standardImportedFunc(p,n)
	if f==nil || f.Pkg()!=provider || provider.Path()!="fmt" || f.Name()!="Errorf" ||
		provider.Scope().Lookup("Errorf")!=f {
		return false
	}
	s,_:=f.Type().(*types.Signature)
	return s!=nil && s.Recv()==nil && s.TypeParams().Len()==0 && s.Variadic() &&
		s.Params().Len()==2 && s.Results().Len()==1 && goError(s.Results().At(0).Type()) &&
		types.Identical(s.Params().At(0).Type(),types.Typ[types.String]) &&
		types.Identical(s.Params().At(1).Type(),types.NewSlice(types.Universe.Lookup("any").Type()))
}

func (c *Compiler) proveStartupQuotedErrorPair(p *Package,n *ast.CallExpr,provider *types.Package,
	parents map[ast.Node]ast.Node) *startupQuotedErrorPair {
	if p==nil || n==nil || n.Ellipsis.IsValid() || len(n.Args)!=3 || !directStartupErrorfFunction(c,p,n,provider) ||
		!types.Identical(types.Default(p.Info.TypeOf(n.Args[1])),types.Typ[types.String]) || !goError(p.Info.TypeOf(n.Args[2])) {
		return nil
	}
	v:=p.Info.Types[n.Args[0]].Value
	if v==nil || v.Kind()!=constant.String { return nil }
	parts,ok:=splitStartupQuotedErrorFormat(constant.StringVal(v))
	if !ok { return nil }
	errID,errVar:=startupErrorPairIdent(p,n.Args[2],false)
	if errVar==nil { return nil }
	r,_:=parents[fixtureOuter(n,parents)].(*ast.ReturnStmt)
	if r==nil || len(r.Results)!=2 || ast.Unparen(r.Results[1])!=n { return nil }
	body,_:=parents[r].(*ast.BlockStmt)
	s,_:=parents[body].(*ast.IfStmt)
	if s==nil || s.Body!=body || len(body.List)!=1 || s.Init!=nil || s.Else!=nil { return nil }
	cond,_:=ast.Unparen(s.Cond).(*ast.BinaryExpr)
	if cond==nil || cond.Op!=token.NEQ { return nil }
	var checkedID *ast.Ident
	for i,x:=range []ast.Expr{cond.X,cond.Y} {
		a,_:=ast.Unparen(x).(*ast.Ident)
		b,_:=ast.Unparen([]ast.Expr{cond.Y,cond.X}[i]).(*ast.Ident)
		if a!=nil && b!=nil && p.Info.Uses[a]==errVar && p.Info.Uses[b]==types.Universe.Lookup("nil") {
			checkedID=a
		}
	}
	if checkedID==nil { return nil }
	list,_:=parents[s].(*ast.BlockStmt)
	if list==nil { return nil }
	for i,stmt:=range list.List {
		if stmt!=s || i==0 { continue }
		a,_:=list.List[i-1].(*ast.AssignStmt)
		if a==nil || a.Tok!=token.DEFINE || len(a.Lhs)!=2 || len(a.Rhs)!=1 {
			return nil
		}
		_,assigned:=startupErrorPairIdent(p,a.Lhs[1],true)
		call,_:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		if assigned!=errVar || !c.checkedRegexpCompileProducer(p,call) {
			return nil
		}
		for id,use:=range p.Info.Uses {
			if use==errVar && id!=checkedID && id!=errID { return nil }
		}
		return &startupQuotedErrorPair{p,n,call,errVar,parts[0],parts[1],parts[2]}
	}
	return nil
}

// The original sibling with one bare string formatter remains its existing
// scalar kind. Do not license other fmt operations in this physical file.
func (c *Compiler) checkStartupRegexpErrorfBinding(p *Package,file *ast.File,im *ast.ImportSpec) *startupQuotedErrorPairs {
	if c==nil || p==nil || file==nil || im==nil || !c.standardFmtErrors || c.pkgs["fmt"]!=nil ||
		c.rustLayout!=nil || c.stdlibCallAudit!=nil || im.Name!=nil && (im.Name.Name=="_" || im.Name.Name==".") {
		return nil
	}
	b:=checkedInitImport(p,im)
	if b==nil || b.Pkg()!=p.Type || b.Imported().Path()!="fmt" {
		return nil
	}
	member,found:=false,false
	for _,f:=range p.Files { member=member || f==file }
	for _,x:=range file.Imports { found=found || x==im }
	if !member || !found { return nil }
	q:=&startupQuotedErrorPairs{pkg:p,file:file,spec:im,binding:b,pairs:map[*ast.CallExpr]*startupQuotedErrorPair{}}
	parents:=parentNodes(file)
	discharged,plain:=0,0
	for node:=range ast.Preorder(file) {
		id,_:=node.(*ast.Ident)
		if id==nil || p.Info.Uses[id]!=b { continue }
		s,_:=parents[fixtureOuter(id,parents)].(*ast.SelectorExpr)
		if s==nil || ast.Unparen(s.X)!=id || p.Info.Selections[s]!=nil { return nil }
		n,_:=parents[fixtureOuter(s,parents)].(*ast.CallExpr)
		if n==nil || ast.Unparen(n.Fun)!=s || startupBuilderFrame(n,parents)==nil { return nil }
		if c.startupErrorfStringVerb(p,n,b.Imported())=='q' &&
			types.Identical(types.Default(p.Info.TypeOf(n.Args[1])),types.Typ[types.String]) {
			discharged++
			plain++
			continue
		}
		site:=c.proveStartupQuotedErrorPair(p,n,b.Imported(),parents)
		if site==nil { return nil }
		q.pairs[n]=site
		discharged++
	}
	for _,obj:=range p.Info.Uses { if obj==b { discharged-- } }
	if discharged!=0 || plain!=1 || len(q.pairs)!=1 { return nil }
	return q
}

// Pin the code which produces the diagnostic's opaque Go regexp error.
// This is not a whole regexp-package import or effect certificate. An
// actual provider must separately prove its complete native semantics.
func pinnedProspectiveRegexpErrors(root string) bool {
	for name, want:=range map[string]struct{ bytes int64; sha string }{
		"regexp/regexp.go":{39378,"addd07fbda0b622c063e0f5516b55c684d48ab9cc5d3a4a9f90d82b19c527772"},
		"regexp/syntax/compile.go":{6991,"2e1f753be77bf1fa54aed2a7f98932394324b82c91109e19d93283f482f7ee01"},
		"regexp/syntax/parse.go":{55927,"d0f657113901da39d6118e4172206a0358b71c96ef43051cc0a741a0a4d04820"},
	}{
		path:=filepath.Join(root,"src",filepath.FromSlash(name))
		before,err:=os.Lstat(path)
		if err!=nil || !before.Mode().IsRegular() || before.Size()!=want.bytes { return false }
		file,err:=os.Open(path)
		if err!=nil { return false }
		info,err:=file.Stat()
		if err!=nil || !info.Mode().IsRegular() || !os.SameFile(before,info) || info.Size()!=want.bytes {
			file.Close()
			return false
		}
		raw,err:=io.ReadAll(io.LimitReader(file,want.bytes+1))
		closeErr:=file.Close()
		hash:=sha256.Sum256(raw)
		if err!=nil || closeErr!=nil || int64(len(raw))!=want.bytes || hex.EncodeToString(hash[:])!=want.sha {
			return false
		}
	}
	return true
}
