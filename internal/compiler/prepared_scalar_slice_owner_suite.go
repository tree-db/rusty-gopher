package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"sort"
	"strings"
)

const closedScalarSliceOwnerTestMode="closed-scalar-slice-owner-tests"
func checkScalarSliceOwnerOfflineGo(){
	env:=[][2]string{
		{"GOENV","off"},{"GOWORK","off"},{"GOTOOLCHAIN","local"},{"GOOS","linux"},{"GOARCH","amd64"},{"GOAMD64","v1"},
		{"CGO_ENABLED","0"},{"GOFLAGS",""},{"GOEXPERIMENT",""},{"GOPROXY","off"},{"GOSUMDB","off"},
		{"GONOPROXY","none"},{"GOPRIVATE",""},{"GOVCS","*:off"},{"GOTELEMETRY","off"},
	}
	for _,pair:=range env{if os.Getenv(pair[0])!=pair[1]{fail(closedScalarSliceOwnerTestMode,"requires pinned offline Go environment: "+pair[0])}}
	out,err:=exec.Command("go","env","GOVERSION").Output()
	if err!=nil||strings.TrimSpace(string(out))!="go1.26.3"{fail(closedScalarSliceOwnerTestMode,"requires Go 1.26.3 linux/amd64 v1")}
}

type preparedScalarSliceOwnerVariant struct{
	layout *preparedScalarSliceOwnerLayout
	producer *preparedScalarSliceOwnerModule
	symbol string
	bodies map[*ast.FuncDecl]string
}
type preparedScalarSliceOwnerSuite struct{
	p *Package
	record *ast.TypeSpec
	variants []*preparedScalarSliceOwnerVariant
	roots map[*ast.FuncDecl]string
	methods map[*ast.FuncDecl]string
}
func scalarSliceOwnerRootNamed(p *Package,f *ast.FuncDecl)*types.Named{
	if f==nil||f.Body==nil||len(f.Body.List)==0{return nil}
	var v *types.Var
	switch n:=f.Body.List[0].(type){
	case *ast.DeclStmt:
		d,_:=n.Decl.(*ast.GenDecl)
		if d==nil||d.Tok!=token.VAR||len(d.Specs)!=1{return nil}
		s,_:=d.Specs[0].(*ast.ValueSpec)
		if s==nil||len(s.Names)!=1||len(s.Values)!=0{return nil}
		v,_=p.Info.Defs[s.Names[0]].(*types.Var)
	case *ast.AssignStmt:
		if n.Tok!=token.DEFINE||len(n.Lhs)!=1||len(n.Rhs)!=1{return nil}
		id,_:=n.Lhs[0].(*ast.Ident)
		v,_=p.Info.Defs[id].(*types.Var)
	}
	if v==nil{return nil}
	n,_:=mutableNamedRecord(v.Type())
	return n
}

// Only the explicit bounded ordinary selected-test profile is offered
// this closed same-package representation. Every complete original
// production method and every retained root must prepare before one
// source declaration can acquire a Rust owner. The ordinary loader's
// selected/omitted source semantics and stock harness import proof stay
// authoritative; the producer never prunes files, declares its own stock
// imports, or grants a generic-public ABI.
func (c *Compiler) prepareScalarSliceOwnerSuite() *preparedScalarSliceOwnerSuite {
	if c==nil||!c.preparedScalarSliceOwnerRequested||!c.unitExamplesSelection||!c.standardFmtErrors||c.rustLayout!=nil||
		len(c.pkgs)!=1||len(c.testExamples)!=0||len(c.testRoots)<1||len(c.testRoots)>8||
		c.pkgs["fmt"]!=nil||c.pkgs["testing"]!=nil{return nil}
	for _,key:=range c.keys(){
		p:=c.pkgs[key]
		if p==nil||p.Info==nil||p.Type==nil||p.ForTest!=""||p.externalOwner!=nil||p.rebuiltFmt!=nil||
			p.Standard||p.Goroot||p.Name=="main"||p.Module==nil||!p.Module.Main||p.Module.Dir!=c.root||
			len(p.TestGoFiles)!=1||len(p.XTestGoFiles)!=0||len(p.GoFiles)<1||len(p.GoFiles)>4{return nil}
		var production []*ast.File
		var test *ast.File
		for _,file:=range p.Files{
			physical:=c.fs.File(file.Pos())
			if physical==nil||!directRecursivePlanSource(file){return nil}
			if strings.HasSuffix(physical.Name(),"_test.go"){
				if test!=nil{return nil}
				test=file
			}else{production=append(production,file)}
		}
		if len(production)!=len(p.GoFiles)||test==nil{return nil}
		prod:=*p
		prod.Files=production // retain the same typed package and Info, not another importer/load
		q:=&preparedScalarSliceOwnerSuite{p:p,roots:map[*ast.FuncDecl]string{},methods:map[*ast.FuncDecl]string{}}
		variants:=map[string]*preparedScalarSliceOwnerVariant{}
		var ownerOrigin *types.Named
		var testRoots []*ast.FuncDecl
		for _,raw:=range test.Decls {
			switch d:=raw.(type){
			case *ast.GenDecl:
				if d.Tok!=token.IMPORT{return nil}
				for _,item:=range d.Specs{
					im,_:=item.(*ast.ImportSpec)
					if im==nil{return nil}
					b:=testImportObject(p,im)
					if b==nil||b.Name()=="_"||b.Name()=="."||b.Imported()==nil||c.pkgs[b.Imported().Path()]!=nil{return nil}
					switch b.Imported().Path(){
					case "testing","fmt": // checked by the actual ordinary test and producer source plans
					default:
						if !c.omittedUnitHarness[b.Imported().Path()]{return nil}
						for _,use:=range p.Info.Uses{if use==b{return nil}}
					}
				}
			case *ast.FuncDecl:
				fn,_:=p.Info.Defs[d.Name].(*types.Func)
				if fn==nil||!c.testRoots[fn]||!looksLikeGoTest(d.Name.Name,"Test"){return nil}
				n:=scalarSliceOwnerRootNamed(p,d)
				layout:=checkedPreparedScalarSliceOwner(n)
				if layout==nil||layout.origin.Obj().Pkg()!=p.Type{return nil}
				if ownerOrigin!=nil&&layout.origin!=ownerOrigin{return nil}
				ownerOrigin=layout.origin
				id:=recordConcreteKey(layout.named)
				if variants[id]==nil {
					if len(variants)==3{return nil}
					producer:=prepareScalarSliceOwnerModule(&prod,layout)
					if producer==nil||q.record!=nil&&q.record!=producer.decl{return nil}
					q.record=producer.decl
					kind,_:=types.Unalias(layout.element).(*types.Basic)
					if kind==nil{return nil}
					symbol:="__rg_slice_owner_"+name(layout.origin.Obj().Name())+"_"+types.Typ[kind.Kind()].Name()
					bodies:=producer.renderMethods(symbol)
					if len(bodies)!=len(producer.methods){return nil}
					variants[id]=&preparedScalarSliceOwnerVariant{layout:layout,producer:producer,symbol:symbol,bodies:bodies}
				}
				testRoots=append(testRoots,d)
			default:return nil
			}
		}
		if len(testRoots)!=len(c.testRoots)||q.record==nil||len(variants)==0{return nil}
		var keys []string
		for k:=range variants{keys=append(keys,k)}
		sort.Strings(keys)
		ns:="crate::"+packageName(p.ImportPath)+"::"
		for _,k:=range keys{
			v:=variants[k]
			if v.layout.rustDecl(v.symbol)==""{return nil}
			q.variants=append(q.variants,v)
			for d,body:=range v.bodies{
				if body==""{return nil}
				q.methods[d]+="#[cfg(test)]\n"+body
			}
		}
		if len(q.methods)!=ownerOrigin.NumMethods(){return nil}
		for _,d:=range testRoots{
			n:=scalarSliceOwnerRootNamed(p,d)
			v:=variants[recordConcreteKey(n)]
			if v==nil{return nil}
			bind,body:=prepareScalarSliceOwnerRoot(v.producer,test,d,ns+v.symbol)
			if bind==nil||body==""{return nil}
			q.roots[d]=body
		}
		return q
	}
	return nil
}
func(q *preparedScalarSliceOwnerSuite) ownsFunction(p *Package,d *ast.FuncDecl)bool{
	return q!=nil&&q.p==p&&(q.methods[d]!=""||q.roots[d]!="")
}
func(q *preparedScalarSliceOwnerSuite) ownsRecord(p *Package,d *ast.TypeSpec)bool{
	return q!=nil&&q.p==p&&q.record==d
}
func(q *preparedScalarSliceOwnerSuite) function(p *Package,d *ast.FuncDecl)string{
	if q==nil||q.p!=p{return ""}
	if code:=q.roots[d];code!=""{return code}
	return q.methods[d]
}

func(c *Compiler) collectPreparedScalarSliceOwnerSuite(){
	if !c.preparedScalarSliceOwnerRequested{return}
	q:=c.prepareScalarSliceOwnerSuite()
	if q==nil{fail(closedScalarSliceOwnerTestMode,"the complete selected mutable slice owner or finite original caller proof is not admitted")}
	c.preparedScalarSliceOwner=q
	c.usesPtr,c.usesSlice,c.usesTypedPanic=true,true,true
}
