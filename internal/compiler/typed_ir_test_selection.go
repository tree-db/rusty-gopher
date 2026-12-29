package compiler

// Issue #802: actual Go test-package variant selection. The Go tool emits
// ordinary, augmented same-package, external-test and synthetic test-main
// metadata. Retain the real selected source variants (including original
// _test.go); never translate Go's generated _testmain or identify a test
// body by a known application/package/fixture name.

import (
	"fmt"
	"go/ast"
	"go/types"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

type typedIRTestSelection struct {
	base string
	roots []string // actual go list package IDs, ordinary first, external second
	testFiles map[string][]string // actual Go tool TestGoFiles/XTestGoFiles order
	source map[string]GoPackage // selected ordinary source graph only
	logical map[string]string // augmented ID -> canonical Go package path
	stock map[string]bool
	exports map[string]string
}

func typedIRFileSetEqual(a,b []string)bool{
	if len(a)!=len(b){return false}
	count:=map[string]int{}
	for _,x:=range a{count[x]++}
	for _,x:=range b{count[x]--;if count[x]<0{return false}}
	for _,n:=range count{if n!=0{return false}}
	return true
}

func prepareTypedIRTestSelection(list []GoPackage,dir string)(*typedIRTestSelection,error){
	all:=map[string]GoPackage{}
	q:=&typedIRTestSelection{source:map[string]GoPackage{},logical:map[string]string{},stock:map[string]bool{},exports:map[string]string{},testFiles:map[string][]string{}}
	var base *GoPackage
	for i:=range list{
		m:=list[i]
		if m.ImportPath==""{return nil,fmt.Errorf("go list test variant has no package identity")}
		if _,ok:=all[m.ImportPath];ok{return nil,fmt.Errorf("duplicate go list package identity: %s",m.ImportPath)}
		all[m.ImportPath]=m
		if m.Export!=""{q.exports[m.ImportPath]=m.Export}
		if m.Standard&&m.Goroot{q.stock[m.ImportPath]=true;continue}
		if m.ForTest!=""||m.DepOnly||filepath.Clean(m.Dir)!=filepath.Clean(dir)||len(m.Match)==0{continue}
		if base!=nil{return nil,fmt.Errorf("test selection has multiple ordinary matched packages")}
		base=&list[i]
	}
	if base==nil{return nil,fmt.Errorf("no matched ordinary package for Go test selection")}
	q.base=base.ImportPath
	if len(base.TestGoFiles)+len(base.XTestGoFiles)==0{return nil,fmt.Errorf("selected Go package has no original test source files")}
	// A test-only package has real ordinary metadata but may have no
	// production GoFiles. Its original same-package _test.go files
	// belong to the actual augmented Go test variant, not to a fake
	// production source package or the generated test-main.
	if len(base.GoFiles)==0&&len(base.TestGoFiles)==0{
		return nil,fmt.Errorf("test-only Go package requires original same-package test source")
	}
	sameFiles:=append(append([]string(nil),base.GoFiles...),base.TestGoFiles...)
	var same,external string
	for i:=range list{
		m:=list[i]
		if m.ForTest!=q.base||filepath.Clean(m.Dir)!=filepath.Clean(dir)||m.Standard||m.Goroot{continue}
		if m.Name==base.Name&&typedIRFileSetEqual(m.GoFiles,sameFiles){
			if same!=""{return nil,fmt.Errorf("multiple actual same-package test variants")}
			same=m.ImportPath
		}
		if len(base.XTestGoFiles)!=0&&m.Name==base.Name+"_test"&&typedIRFileSetEqual(m.GoFiles,base.XTestGoFiles){
			if external!=""{return nil,fmt.Errorf("multiple actual external test variants")}
			external=m.ImportPath
		}
	}
	if same==""{
		if len(base.TestGoFiles)!=0{return nil,fmt.Errorf("go list omitted the actual augmented same-package test source")}
		same=q.base
	}
	if len(base.GoFiles)==0&&same!=q.base+" ["+q.base+".test]"{
		return nil,fmt.Errorf("test-only Go package lacks the actual canonical augmented source owner")
	}
	q.roots=append(q.roots,same)
	q.testFiles[same]=append([]string(nil),base.TestGoFiles...)
	if len(base.XTestGoFiles)!=0{
		if external==""{return nil,fmt.Errorf("go list omitted the actual external test source")}
		q.roots=append(q.roots,external)
		q.testFiles[external]=append([]string(nil),base.XTestGoFiles...)
	}
	// Walk only actual source imports from both test variants. The tagged
	// package IDs are for dependency selection, not Go nominal type names.
	// In particular the synthetic test-main root is never a source edge.
	seen:=map[string]bool{}
	byLogical:=map[string]string{}
	var visit func(string)error
	visit=func(path string)error{
		if seen[path]{return nil}
		seen[path]=true
		m,ok:=all[path];if !ok{return fmt.Errorf("missing actual selected dependency metadata: %s",path)}
		if m.Standard&&m.Goroot{return nil}
		if path==q.base+".test"{return fmt.Errorf("synthetic test main cannot be an ordinary source dependency")}
		logical:=path
		if m.ForTest!=""{
			tag:=" ["+m.ForTest+".test]"
			if !strings.HasSuffix(path,tag){return fmt.Errorf("unknown Go test variant identity: %s",path)}
			logical=strings.TrimSuffix(path,tag)
			if logical==""{return fmt.Errorf("empty canonical test variant package path")}
		}
		if previous:=byLogical[logical];previous!=""&&previous!=path{
			return fmt.Errorf("two incompatible concrete test variants of %s",logical)
		}
		byLogical[logical]=path
		q.logical[path]=logical
		q.source[path]=m
		for _,dep:=range m.Imports{
			if mapped:=m.ImportMap[dep];mapped!=""{dep=mapped}
			if err:=visit(dep);err!=nil{return err}
		}
		return nil
	}
	for _,path:=range q.roots{if err:=visit(path);err!=nil{return nil,err}}
	if !q.stock["testing"]||q.exports["testing"]==""{return nil,fmt.Errorf("selected test graph has no actual stock testing export")}
	return q,nil
}

// IRTestRoot identifies an original typed Go Test declaration. It retains
// the actual object across concrete instance-table rebuilding. Names alone
// are not a unique identity (same/external packages may repeat one name).
type IRTestRoot struct {
	Object *types.Func
	Symbol IRSymbolID
	Package IRPackageID
	File IRFileID
	Name string
}

func typedIRTestName(name string)bool{
	if !strings.HasPrefix(name,"Test"){return false}
	if name=="Test"{return true}
	r,_:=utf8.DecodeRuneInString(name[len("Test"):])
	return !unicode.IsLower(r)
}

// Tests replace the command entry. Never make its body an executable
// root just to prove startup. An import used exclusively in direct calls
// from that checked main can still have its own startup evidence.
func (q *typedIRInterfacePlanner) ownsDormantCommandImport(source, dep *types.Package) bool {
	p := q.program
	if p.Entry != 0 || p.TestingPackage == nil || len(p.TestRoots) == 0 ||
		source.Name() != "main" || (dep.Path() != "fmt" && dep.Path() != "os") ||
		q.stock == nil || !q.stock.matches(p, q) || !dep.Complete() {
		return false
	}
	actual, err := q.actualStockPackage(dep.Path())
	if err != nil || actual != dep {
		return false
	}
	src := p.SourcePackage(p.packageIDs[source])
	if src == nil || src.Info == nil || src.Type != source {
		return false
	}
	main, _ := source.Scope().Lookup("main").(*types.Func)
	if main == nil || main.Pkg() != source {
		return false
	}
	var body *ast.BlockStmt
	for _, id := range p.Packages[p.packageIDs[source]].Files {
		file := p.Files[id]
		// The augmented roster was proved to be the union of GoFiles
		// and TestGoFiles. A test helper need not contain a Test root.
		if strings.HasSuffix(file.Physical, "_test.go") {
			continue
		}
		for _, raw := range file.AST.Decls {
			if fn, ok := raw.(*ast.FuncDecl); ok && src.Info.Defs[fn.Name] == main {
				for _, name := range src.GoFiles {
					if filepath.Join(src.Dir, name) == file.Physical {
						body = fn.Body
						break
					}
				}
			}
		}
	}
	if body == nil {
		return false
	}
	direct := make(map[*ast.Ident]bool)
	ast.Inspect(body, func(n ast.Node) bool {
		if _, nested := n.(*ast.FuncLit); nested {
			return false
		}
		if call, ok := n.(*ast.CallExpr); ok {
			switch callee := ast.Unparen(call.Fun).(type) {
			case *ast.Ident:
				direct[callee] = true
			case *ast.SelectorExpr:
				direct[callee.Sel] = true
			}
		}
		return true
	})
	used := false
	for id, obj := range src.Info.Uses {
		if obj.Pkg() != dep {
			continue
		}
		fn, ok := obj.(*types.Func)
		if !ok || !direct[id] || fn.Origin() != fn || dep.Scope().Lookup(fn.Name()) != fn {
			return false
		}
		if dep.Path() == "fmt" {
			plan, err := q.standardInterfaceDeclaration(fn)
			if err != nil || plan == nil {
				return false
			}
		} else {
			sig, _ := fn.Type().(*types.Signature)
			if fn.Name() != "Exit" || !irStdSignature(sig, false, []types.Type{types.Typ[types.Int]}, nil) {
				return false
			}
		}
		used = true
	}
	if !used || dep.Path() == "fmt" {
		return used
	}
	// fmt already brings os into this binary. Only authorize a redundant
	// direct edge from the same importer, never an executable exit.
	console, err := q.actualStockPackage("fmt")
	if err != nil || console == nil || !q.ownsStandardImport(source, console) {
		return false
	}
	meta, err := typedIRPrivateInitActualStockMetadata(q.stock.profile, "fmt", "fmt")
	if err != nil || !typedIRProcessExitContainsOnce(meta.Imports, "os") || len(meta.ImportMap) != 0 {
		return false
	}
	for _, pin := range typedIRProcessExitPins {
		if pin.pkg == "fmt" || pin.pkg == "os" {
			if _, err := typedIRProcessExitPinned(q.stock.profile, pin); err != nil {
				return false
			}
		}
	}
	return true
}

func prepareTypedIRTestRoots(p *IRProgram,selection *typedIRTestSelection,stockTesting *types.Package)([]typedIRRoot,error){
	if p==nil||selection==nil||stockTesting==nil||stockTesting.Path()!="testing"||!p.StockPaths[stockTesting.Path()]{return nil,fmt.Errorf("missing actual canonical stock testing package")}
	tObj,ok:=stockTesting.Scope().Lookup("T").(*types.TypeName)
	if !ok{return nil,fmt.Errorf("missing canonical testing.T")}
	tNamed,ok:=types.Unalias(tObj.Type()).(*types.Named)
	if !ok||tNamed.Obj()!=tObj{return nil,fmt.Errorf("unsupported canonical testing.T type")}
	mObj,ok:=stockTesting.Scope().Lookup("M").(*types.TypeName)
	if !ok{return nil,fmt.Errorf("missing canonical testing.M")}
	tPtr,mPtr:=types.NewPointer(tNamed),types.NewPointer(mObj.Type())
	p.TestingPackage,p.TestingType=stockTesting,tNamed
	p.TestRoots=nil
	p.Entry=0 // actual Go command main is never the test entry
	var graphRoots []typedIRRoot
	for _,metadataID:=range selection.roots{
		logical:=selection.logical[metadataID]
		var chosen *IRPackage
		for i:=1;i<len(p.Packages);i++{
			x:=&p.Packages[i]
			if x.Path==logical{
				if chosen!=nil{return nil,fmt.Errorf("duplicate canonical selected test package")}
				chosen=x
			}
		}
		if chosen==nil||chosen.Source==nil||chosen.Source.Info==nil{return nil,fmt.Errorf("missing actual checked selected test variant")}
		for _,name:=range selection.testFiles[metadataID]{
			physical:=filepath.Clean(filepath.Join(chosen.Source.Dir,name))
			var fileID IRFileID
			for _,id:=range chosen.Files{if filepath.Clean(p.Files[id].Physical)==physical{if fileID!=0{return nil,fmt.Errorf("duplicate physical original test source")};fileID=id}}
			if fileID==0{return nil,fmt.Errorf("missing Go tool selected original Test file: %s",name)}
			f:=p.Files[fileID]
			if !strings.HasSuffix(f.Path,"_test.go"){return nil,fmt.Errorf("Go test root source must be an original _test.go file")}
			for _,raw:=range f.AST.Decls{
				d,ok:=raw.(*ast.FuncDecl)
				if !ok||d.Recv!=nil||!typedIRTestName(d.Name.Name){continue}
				obj,ok:=chosen.Source.Info.Defs[d.Name].(*types.Func)
				if !ok{return nil,fmt.Errorf("original Go test lacks a checked declaration")}
				sig,ok:=obj.Type().(*types.Signature)
				if !ok||sig.Recv()!=nil||sig.Params().Len()!=1||sig.Results().Len()!=0||sig.Variadic()||sig.TypeParams()!=nil&&sig.TypeParams().Len()!=0{
					return nil,fmt.Errorf("unsupported Go test signature: %s",obj.Name())
				}
				formal:=sig.Params().At(0).Type()
				if obj.Name()=="TestMain"&&types.Identical(formal,mPtr){
					return nil,fmt.Errorf("custom original TestMain is not yet lowered")
				}
				if !types.Identical(formal,tPtr){return nil,fmt.Errorf("original Test root lacks canonical *testing.T: %s",obj.Name())}
				p.TestRoots=append(p.TestRoots,IRTestRoot{Object:obj,Symbol:p.SymbolID(obj),Package:chosen.ID,File:fileID,Name:obj.Name()})
				graphRoots=append(graphRoots,typedIRRoot{Func:obj})
			}
		}
	}
	if len(graphRoots)==0{return nil,fmt.Errorf("selected original source has no Test roots (Examples, benchmarks and fuzz are separate modes)")}
	return graphRoots,nil
}

func bindTypedIRTestRoots(p *IRProgram,b *typedIRInstanceBindings)error{
	if p==nil||b==nil||b.Program!=p||len(p.TestRoots)==0{return fmt.Errorf("missing typed original test root graph")}
	for i:=range p.TestRoots{
		r:=&p.TestRoots[i]
		sym, err := r.concreteSymbol(p, b)
		if err != nil {
			return err
		}
		r.Symbol=sym
	}
	return nil
}

// concreteSymbol can also check a bound root without mutating the harness plan.
func (r IRTestRoot) concreteSymbol(p *IRProgram, b *typedIRInstanceBindings) (IRSymbolID, error) {
	if r.Object == nil || r.Object.Name() != r.Name || b == nil || b.Program != p || b.Graph == nil {
		return 0, fmt.Errorf("missing original Test declaration: %s", r.Name)
	}
	id, ok := b.Graph.concreteOrigin(r.Object, nil)
	if !ok {
		return 0, fmt.Errorf("original Test root lost in concrete graph: %s", r.Name)
	}
	sym, err := b.FunctionSymbol(id)
	if err != nil {
		return 0, err
	}
	fn := p.Function(sym)
	if fn == nil || fn.Package != r.Package || fn.File != r.File || len(fn.Params) != 1 || len(fn.Results) != 0 {
		return 0, fmt.Errorf("original Test root has different concrete body: %s", r.Name)
	}
	return sym, nil
}
