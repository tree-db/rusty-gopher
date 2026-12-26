package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Use real checked multi-package source and ordinary typed IR preparation. No
// fresh fixture is executed or built as a Rust program by these planner tests.
type readableModulePlannerChecked struct{
	*IRProgram
	bindings *typedIRInstanceBindings
}
func(p *readableModulePlannerChecked) plan(reservedRoots,generatedPaths []string)(*typedIRReadableModulePlan,error){
	return planTypedIRReadableModules(p.IRProgram,p.bindings,reservedRoots,generatedPaths)
}
func readableModulePlannerSource(t *testing.T, files map[string]string)*readableModulePlannerChecked{
	t.Helper()
	dir:=t.TempDir()
	for rel,source:=range files{
		name:=filepath.Join(dir,filepath.FromSlash(rel))
		if err:=os.MkdirAll(filepath.Dir(name),0700);err!=nil{t.Fatal(err)}
		if err:=os.WriteFile(name,[]byte(source),0600);err!=nil{t.Fatal(err)}
	}
	p,err:=loadTypedIR(dir,".","omit")
	if err!=nil||p==nil||p.Compiler==nil||p.Entry==0||p.archiveSource!=nil{
		t.Fatalf("actual ordinary checked module source: %v",err)
	}
	b,_:=typedIRLocalReusablePrepare(t,p)
	return &readableModulePlannerChecked{p,b}
}

func readableModulePlannerFixture(withUnrelated bool)map[string]string{
	main:=`package main
import (
	left "example.test/tiling/left/util"
	right "example.test/tiling/right/util"
	keep "example.test/tiling/keeper"
	mem "example.test/tiling/runtimecollision"
	future "example.test/tiling/future"
)
func main(){ println(left.Value(),right.Value(),keep.Value(),mem.Value(),future.Value()) }
`
	files:=map[string]string{
		"go.mod":"module example.test/tiling\n\ngo 1.26.0\n",
		"main.go":main,
		"left/util/fooBar.go":`package util
func Value()int{return privateHelper()+extra()}
`,
		"left/util/foo_bar.go":`package util
func privateHelper()int{return 2}
`,
		"left/util/foo_bar_2.go":`package util
func extra()int{return 1}
`,
		"right/util/value.go":`package util
func Value()int{return 5}
`,
		"keeper/value.go":`package left_util
func Value()int{return 7}
`,
		"runtimecollision/value.go":`package go_memory
func Value()int{return 11}
`,
		"future/value.go":`package unannounced_runtime
func Value()int{return 13}
`,
	}
	if withUnrelated{
		files["main.go"]=strings.Replace(main,"import (","import (\n before \"example.test/tiling/aaa\"",1)
		files["main.go"]=strings.Replace(files["main.go"],"future.Value())","future.Value(),before.Value())",1)
		files["aaa/value.go"]=`package before
func Value()int{return 17}
`
	}
	return files
}

func readableModulePlannerByPath(p *readableModulePlannerChecked,plan *typedIRReadableModulePlan)(map[string]string,map[string]string){
	packages:=make(map[string]string)
	files:=make(map[string]string)
	for id,n:=range plan.packages{packages[p.Packages[id].Path]=n}
	for id,n:=range plan.files{files[p.Files[id].Path]=n}
	return packages,files
}

func TestTypedIRReadableModulePlannerActualPackagesAndFiles(t *testing.T){
	p:=readableModulePlannerSource(t,readableModulePlannerFixture(false))
	plan,err:=p.plan([]string{"unannounced_runtime","another_runtime"},nil)
	if err!=nil{t.Fatal(err)}
	packages,files:=readableModulePlannerByPath(p,plan)
	want:=map[string]string{
		"example.test/tiling":"tiling",
		"example.test/tiling/left/util":"tiling_left_util",
		"example.test/tiling/right/util":"right_util",
		"example.test/tiling/keeper":"left_util",
		"example.test/tiling/runtimecollision":"pkg_go_memory",
		"example.test/tiling/future":"pkg_unannounced_runtime",
	}
	if !reflect.DeepEqual(packages,want){t.Fatalf("actual package alias plan: got %v want %v",packages,want)}
	if files["left/util/fooBar.go"]!="foo_bar"||files["left/util/foo_bar.go"]!="foo_bar_3"||
		files["left/util/foo_bar_2.go"]!="foo_bar_2"||files["main.go"]!="main"{
		t.Fatalf("actual physical leaf collision plan: %v",files)
	}
	// These are real typed calls in the checked module, not fabricated
	// package/file rows: both distinct util functions and the private
	// cross-file helper must have actual selected bodies.
	seen:=map[string]bool{}
	edges:=map[string]bool{}
	for _,fn:=range p.Functions{
		if plan.program!=p.IRProgram||fn.Decl!=nil&&plan.declarations[fn.Decl]!=fn.File{
			t.Fatal("actual checked declaration ownership was not retained in the plan",fn.Symbol)
		}
		s:=p.Symbols[fn.Symbol]
		owner:=p.Packages[fn.Package].Path+"."+s.Name
		seen[owner]=true
		for _,block:=range fn.Blocks{
			for _,ins:=range block.Instrs{
				if ins.Op!=IRCall||ins.Symbol==0||int(ins.Symbol)>=len(p.Symbols){continue}
				callee:=p.Symbols[ins.Symbol]
				if callee.Package==0||int(callee.Package)>=len(p.Packages){continue}
				edges[owner+"->"+p.Packages[callee.Package].Path+"."+callee.Name]=true
			}
		}
	}
	for _,want:=range []string{"example.test/tiling/left/util.Value","example.test/tiling/left/util.privateHelper","example.test/tiling/right/util.Value"}{
		if !seen[want]{t.Fatalf("missing actual selected function %s",want)}
	}
	for _,want:=range []string{
		"example.test/tiling.main->example.test/tiling/left/util.Value",
		"example.test/tiling.main->example.test/tiling/right/util.Value",
		"example.test/tiling/left/util.Value->example.test/tiling/left/util.privateHelper",
	}{if !edges[want]{t.Fatalf("missing actual checked cross-module call %s",want)}}
	renameAliases:=readableModulePlannerFixture(false)
	renameAliases["main.go"]=strings.ReplaceAll(strings.ReplaceAll(renameAliases["main.go"],"left \"","lateral \""),"left.Value()","lateral.Value()")
	renameAliases["main.go"]=strings.ReplaceAll(strings.ReplaceAll(renameAliases["main.go"],"right \"","otherSide \""),"right.Value()","otherSide.Value()")
	aliasInput:=readableModulePlannerSource(t,renameAliases)
	aliasPlan,err:=aliasInput.plan([]string{"unannounced_runtime","another_runtime"},nil)
	if err!=nil{t.Fatal(err)}
	aliasPackages,aliasFiles:=readableModulePlannerByPath(aliasInput,aliasPlan)
	if !reflect.DeepEqual(packages,aliasPackages)||!reflect.DeepEqual(files,aliasFiles){
		t.Fatalf("import aliases must not rename checked canonical package modules: %v / %v",aliasPackages,aliasFiles)
	}
	again,err:=p.plan([]string{"another_runtime","unannounced_runtime"},nil)
	if err!=nil||!reflect.DeepEqual(again,plan){t.Fatalf("reservation ordering changed plan: %v",err)}

	other:=readableModulePlannerSource(t,readableModulePlannerFixture(true))
	otherPlan,err:=other.plan([]string{"unannounced_runtime","another_runtime"},nil)
	if err!=nil{t.Fatal(err)}
	otherPackages,otherFiles:=readableModulePlannerByPath(other,otherPlan)
	for k,n:=range packages{if otherPackages[k]!=n{t.Fatalf("unrelated actual package renamed %s to %q, want %q",k,otherPackages[k],n)}}
	for k,n:=range files{if otherFiles[k]!=n{t.Fatalf("unrelated actual package renamed file %s to %q, want %q",k,otherFiles[k],n)}}
	renumbered:=false
	for id,n:=range plan.packages{
		oldPath:=p.Packages[id].Path
		for next,nextName:=range otherPlan.packages{
			if other.Packages[next].Path==oldPath&&id!=next&&n==nextName{renumbered=true}
		}
	}
	if !renumbered{t.Fatal("unrelated package variant did not actually perturb transient package IDs")}
}

func readableModulePlannerLeafFixture(leaf string)map[string]string{
	return map[string]string{
		"go.mod":"module example.test/leafcollision\n\ngo 1.26.0\n",
		"a.go":`package main
var counter int
func main(){println(helper())}
`,
		leaf:`package main
func helper()int{return 3}
`,
	}
}

func readableModulePlannerGlobal(t *testing.T,p *readableModulePlannerChecked)(IRSymbolID,string){
	t.Helper()
	for _,id:=range p.Packages[1].Globals{
		s:=p.Symbols[id]
		if s.Name=="counter"{return id,(irRustEmitter{p:p.IRProgram}).unqualified(id)}
	}
	t.Fatal("missing actual checked counter declaration")
	return 0,""
}

func TestTypedIRReadableModulePlannerValueNamesDoNotRenameSourceModule(t *testing.T){
	probe:=readableModulePlannerSource(t,readableModulePlannerLeafFixture("z.go"))
	id,name:=readableModulePlannerGlobal(t,probe)
	actual:=readableModulePlannerSource(t,readableModulePlannerLeafFixture(name+".go"))
	gotID,gotName:=readableModulePlannerGlobal(t,actual)
	if gotID!=id||gotName!=name{t.Fatal("actual global identity changed when unrelated physical file was renamed")}
	plan,err:=actual.plan(nil,nil)
	if err!=nil{t.Fatal(err)}
	_,files:=readableModulePlannerByPath(actual,plan)
	if files[name+".go"]!=name||files["a.go"]!="a"{
		t.Fatalf("Rust value namespace unnecessarily renamed source module: %v",files)
	}
	variant:=readableModulePlannerLeafFixture(name+".go")
	variant["a.go"]=strings.Replace(variant["a.go"],"var counter int","var earlier int\nvar counter int",1)
	other:=readableModulePlannerSource(t,variant)
	otherID,otherName:=readableModulePlannerGlobal(t,other)
	if otherID==id||otherName==name{t.Fatal("unrelated declaration did not actually renumber the wrapper value")}
	otherPlan,err:=other.plan(nil,nil)
	if err!=nil{t.Fatal(err)}
	_,otherFiles:=readableModulePlannerByPath(other,otherPlan)
	if !reflect.DeepEqual(files,otherFiles){t.Fatalf("actual unrelated symbol renumbering changed source aliases: %v / %v",files,otherFiles)}
}

func TestTypedIRReadableModulePlannerRejectsMismatchedCheckedIdentities(t *testing.T){
	p:=readableModulePlannerSource(t,readableModulePlannerFixture(false))
	pkg:=&p.Packages[2]
	old:=pkg.Path
	pkg.Path="example.test/not-actual-checked-path"
	if _,err:=p.plan(nil,nil);err==nil{t.Fatal("counterfeit package path accepted")}
	pkg.Path=old
	fid:=pkg.Files[0]
	p.Files[fid].Package=0
	if _,err:=p.plan(nil,nil);err==nil{t.Fatal("counterfeit file owner accepted")}
	p.Files[fid].Package=pkg.ID
	originalPath:=p.Files[fid].Path
	p.Files[fid].Path="unrelated.go"
	if _,err:=p.plan(nil,nil);err==nil{t.Fatal("counterfeit parser physical path accepted")}
	p.Files[fid].Path=originalPath
}

func TestTypedIRReadableModulePlannerReservesActualGeneratedPaths(t *testing.T){
	p:=readableModulePlannerSource(t,readableModulePlannerFixture(false))
	assets:=[]string{"src/tiling.rs","src/right_util/mod.rs","src/go_memory.rs","Cargo.toml"}
	plan,err:=p.plan(nil,assets)
	if err!=nil{t.Fatal(err)}
	packages,_:=readableModulePlannerByPath(p,plan)
	if packages["example.test/tiling"]!="pkg_tiling"||
		packages["example.test/tiling/right/util"]!="tiling_right_util"||
		packages["example.test/tiling/keeper"]!="left_util"{
		t.Fatalf("actual generated root path collisions: %v",packages)
	}
	for _,bad:=range [][]string{
		{"src/go/main.rs"}, // existing physical source counterpart
		{"src/go"}, // existing physical source counterpart parent
		{"src"}, // every possible physical root filename has a file ancestor
		{"src/go/main.rs/foreign.rs"}, // existing counterpart becomes a directory
		{"src/other.rs","src/other.rs/child.rs"}, // malformed generated assets
		{"src/other.rs","src/other/mod.rs"}, // ambiguous root module assets
		{"src/../main.rs"}, // noncanonical path
	}{
		if _,err:=p.plan(nil,bad);err==nil{
			t.Fatalf("actual generated file collision accepted: %v",bad)
		}
	}
}

func TestTypedIRReadableModulePlannerBoundsEveryPhysicalRootAlias(t *testing.T){
	const module="example.test/long_module_names"
	longShared:=strings.Repeat("a",253)
	longUnique:=strings.Repeat("z",253)
	files:=map[string]string{
		"go.mod":"module "+module+"\n\ngo 1.26.0\n",
		"main.go":`package main
import (
 one "example.test/long_module_names/one"
 two "example.test/long_module_names/two"
 unique "example.test/long_module_names/unique"
)
func main(){println(one.Value(),two.Value(),unique.Value())}
`,
		"one/a.go":"package "+longShared+"\nfunc Value()int{return 1}\n",
		"two/a.go":"package "+longShared+"\nfunc Value()int{return 2}\n",
		"unique/a.go":"package "+longUnique+"\nfunc Value()int{return 3}\n",
	}
	p:=readableModulePlannerSource(t,files)
	plan,err:=p.plan(nil,nil)
	if err!=nil{t.Fatal(err)}
	packages,_:=readableModulePlannerByPath(p,plan)
	seen:=map[string]bool{}
	for key,name:=range packages{
		if len(name+".rs")>255||name==""||seen[name]{t.Fatalf("invalid fitted root %s %q",key,name)}
		seen[name]=true
	}
	uniqueRoot:=packages[module+"/unique"]
	if len(uniqueRoot)!=typedIRReadableRootBudget||!strings.HasPrefix(uniqueRoot,strings.Repeat("z",100)){t.Fatal("unique oversized root was not fitted with a readable prefix")}
	for _,suffix:=range []string{"/one","/two"}{
		wantHead:=strings.TrimPrefix(suffix,"/")+"_"
		if n:=packages[module+suffix];len(n)!=typedIRReadableRootBudget||!strings.HasPrefix(n,wantHead){
			t.Fatalf("disambiguated oversized root %s not fitted after path suffix: %q",suffix,n)
		}
	}
	again,err:=p.plan(nil,nil)
	if err!=nil||!reflect.DeepEqual(plan,again){t.Fatal("oversized aliases not deterministic")}
	reserved,err:=p.plan(nil,[]string{"src/"+uniqueRoot+".rs"})
	if err!=nil{t.Fatal(err)}
	reservedPackages,_:=readableModulePlannerByPath(p,reserved)
	if n:=reservedPackages[module+"/unique"];n==uniqueRoot||len(n)!=typedIRReadableRootBudget||!strings.HasPrefix(n,"pkg_"){
		t.Fatalf("fitted alias collision was not checked after shortening: %q",n)
	}
	if _,err:=p.plan(nil,[]string{"src/"+strings.Repeat("x",253)+".rs"});err==nil{
		t.Fatal("unwritable generated path component accepted")
	}
}

func TestTypedIRReadableModulePlannerRejectsSameNamedPackageFileSwap(t *testing.T){
	files:=readableModulePlannerFixture(false)
	files["left/util/declarations.go"]="package util\nconst UnusedMarker = 1\n"
	files["right/util/declarations.go"]="package util\nconst UnusedMarker = 2\n"
	p:=readableModulePlannerSource(t,files)
	if _,err:=p.plan(nil,nil);err!=nil{t.Fatal(err)}
	var left,right IRPackageID
	var movedLeft,movedRight IRFileID
	for _,pkg:=range p.Packages[1:]{
		switch pkg.Path{
		case "example.test/tiling/left/util":left=pkg.ID
		case "example.test/tiling/right/util":right=pkg.ID
		}
	}
	for _,file:=range p.Files[1:]{
		switch file.Path{
		case "left/util/declarations.go":movedLeft=file.ID
		case "right/util/declarations.go":movedRight=file.ID
		}
	}
	if left==0||right==0||movedLeft==0||movedRight==0||p.Packages[left].Name!=p.Packages[right].Name{t.Fatal("missing actual distinct same-named package source")}
	// Preserve both roster lengths and file IDs: count/owner/name/path
	// checks alone still cannot prove the actual checked AST membership.
	for i,id:=range p.Packages[left].Files{if id==movedLeft{p.Packages[left].Files[i]=movedRight}}
	for i,id:=range p.Packages[right].Files{if id==movedRight{p.Packages[right].Files[i]=movedLeft}}
	p.Files[movedLeft].Package=right
	p.Files[movedRight].Package=left
	if _,err:=p.plan(nil,nil);err==nil||!strings.Contains(err.Error(),"checked package file roster"){
		t.Fatalf("actual declarations-only AST lost checked package membership: %v",err)
	}
}

func TestTypedIRReadableModulePlannerRejectsRootAssetCounterpartAmbiguity(t *testing.T){
	files:=readableModulePlannerFixture(false)
	files["mod.go"]="package main\nconst UnusedMarker = 1\n"
	p:=readableModulePlannerSource(t,files)
	if _,err:=p.plan(nil,nil);err!=nil{t.Fatal(err)}
	if _,err:=p.plan(nil,[]string{"src/go.rs"});err==nil||!strings.Contains(err.Error(),"ambiguous generated module paths"){
		t.Fatalf("generated implicit go.rs conflicts with actual src/go/mod.rs counterpart: %v",err)
	}
}

func TestTypedIRReadableModulePlannerRejectsReassignedWrapperSourceFiles(t *testing.T){
	files:=map[string]string{
		"go.mod":"module example.test/wrapper_source_custody\n\ngo 1.26.0\n",
		"a.go":`package main
var counter=seed()
func main(){f:=makeAdder(counter);println(f())}
`,
		"z.go":`package main
func seed() int{return 3}
func makeAdder(x int) func() int{return func() int{return x+1}}
`,
	}
	p:=readableModulePlannerSource(t,files)
	if _,err:=p.plan(nil,nil);err!=nil{t.Fatal(err)}
	var a,z IRFileID
	for _,file:=range p.Files[1:]{
		switch file.Path{case "a.go":a=file.ID;case "z.go":z=file.ID}
	}
	if a==0||z==0||p.Files[a].Package!=p.Files[z].Package{t.Fatal("missing actual same-package separate source files")}
	var native,initializer,closure *IRFunction
	for _,fn:=range p.Functions{
		if fn.InitOwner{initializer=fn}
		if fn.Closure!=0{closure=fn}
		if fn.Decl!=nil&&fn.Decl.Name.Name=="seed"{native=fn}
	}
	if native==nil||initializer==nil||closure==nil||native.File!=z||initializer.File!=a||closure.File!=z{
		t.Fatal("missing actual direct, initializer and closure source anchors")
	}
	for _,fn:=range []*IRFunction{native,initializer,closure}{
		old:=fn.File
		if old==a{fn.File=z}else{fn.File=a}
		_,err:=p.plan(nil,nil)
		fn.File=old
		if err==nil||!strings.Contains(err.Error(),"actual function source file differs"){
			t.Fatalf("actual same-package definition moved to wrong counterpart: %v",err)
		}
	}
	id,_:=readableModulePlannerGlobal(t,p)
	s:=&p.Symbols[id]
	if s.Span.File!=a{t.Fatal("missing actual checked global source anchor")}
	old:=s.Span
	s.Span.File=z
	_,err:=p.plan(nil,nil)
	s.Span=old
	if err==nil||!strings.Contains(err.Error(),"actual checked global declaration differs"){
		t.Fatalf("actual global moved to wrong same-package counterpart: %v",err)
	}
	if _,err:=p.plan(nil,nil);err!=nil{t.Fatalf("restored actual source identity no longer accepted: %v",err)}
}

func TestTypedIRReadableModulePlannerNestedExplicitCounterparts(t *testing.T){
	const module="example.test/nested_explicit_counterparts"
	both:=map[string]string{
		"go.mod":"module "+module+"\n\ngo 1.26.0\n",
		"main.go":`package main
import child "example.test/nested_explicit_counterparts/foo"
func main(){println(helper(),child.Value())}
`,
		"foo.go":"package main\nfunc helper() int {return 3}\n",
		"foo/mod.go":"package foo\nfunc Value() int {return 5}\n",
	}
	p:=readableModulePlannerSource(t,both)
	plan,err:=p.plan(nil,nil)
	if err!=nil{t.Fatalf("two actual explicitly named source counterparts are not implicit module ambiguity: %v",err)}
	_,files:=readableModulePlannerByPath(p,plan)
	if files["foo.go"]!="foo"||files["foo/mod.go"]!="mod_"{t.Fatalf("actual nested source aliases differ: %v",files)}

	rootOnly:=map[string]string{
		"go.mod":both["go.mod"],"foo.go":both["foo.go"],
		"main.go":"package main\nfunc main(){println(helper())}\n",
	}
	childOnly:=map[string]string{
		"go.mod":both["go.mod"],"foo/mod.go":both["foo/mod.go"],
		"main.go":`package main
import child "example.test/nested_explicit_counterparts/foo"
func main(){println(child.Value())}
`,
	}
	// Conventional implicit path pairs must reject in either direction
	// if an actual counterpart is paired with an unproved generated asset.
	for _,tc:=range []struct{files map[string]string;asset string}{
		{rootOnly,"src/go/foo/mod.rs"},
		{childOnly,"src/go/foo.rs"},
	}{
		p:=readableModulePlannerSource(t,tc.files)
		if _,err:=p.plan(nil,nil);err!=nil{t.Fatal(err)}
		if _,err:=p.plan(nil,[]string{tc.asset});err==nil||!strings.Contains(err.Error(),"ambiguous generated module paths"){
			t.Fatalf("actual nested asset/counterpart ambiguity accepted %s: %v",tc.asset,err)
		}
	}
	// Two generated files have no proof of independent explicit owners,
	// even at deeper levels. Exercise both insertion orders directly.
	for _,paths:=range [][]string{
		{"src/runtime/deep/foo.rs","src/runtime/deep/foo/mod.rs"},
		{"src/runtime/deep/foo/mod.rs","src/runtime/deep/foo.rs"},
	}{
		ledger:=typedIRReadableModulePaths{files:map[string]bool{},dirs:map[string]bool{},explicitCounterparts:map[string]bool{}}
		if err:=ledger.claim(paths[0],false);err!=nil{t.Fatal(err)}
		if err:=ledger.claim(paths[1],false);err==nil||!strings.Contains(err.Error(),"ambiguous generated module paths"){
			t.Fatalf("nested generated implicit ambiguity accepted: %v",err)
		}
	}
}

func TestTypedIRReadableModulePlannerSkipsOccupiedRootFilenameDirectories(t *testing.T){
	p:=readableModulePlannerSource(t,readableModulePlannerFixture(false))
	assets:=[]string{"src/tiling.rs/data","src/right_util.rs/data","src/tiling_right_util.rs/data"}
	plan,err:=p.plan(nil,assets)
	if err!=nil{t.Fatalf("physical asset directories have available readable root alternatives: %v",err)}
	packages,_:=readableModulePlannerByPath(p,plan)
	if packages["example.test/tiling"]!="pkg_tiling"||
		packages["example.test/tiling/right/util"]!="example_test_tiling_right_util"||
		packages["example.test/tiling/keeper"]!="left_util"{
		t.Fatalf("physical root availability did not guide plain/path fallback names: %v",packages)
	}
	// Checking a candidate is non-mutating; failed and successful probes
	// must not take a filename away from subsequent allocation.
	ledger:=typedIRReadableModulePaths{files:map[string]bool{},dirs:map[string]bool{},explicitCounterparts:map[string]bool{}}
	if err:=ledger.claim("src/occupied.rs/data",false);err!=nil{t.Fatal(err)}
	if err:=ledger.check("src/occupied.rs",false);err==nil{t.Fatal("physical directory accepted as root file candidate")}
	if err:=ledger.check("src/available.rs",false);err!=nil{t.Fatal(err)}
	if err:=ledger.claim("src/available.rs",false);err!=nil{t.Fatalf("availability probe mutated actual path ownership: %v",err)}
}

func TestTypedIRReadableModulePlannerSkipsSharedCanonicalSuffixes(t *testing.T){
	const module="example.test/suffix_stage"
	files:=map[string]string{
		"go.mod":"module "+module+"\n\ngo 1.26.0\n",
		"main.go":`package main
import (
 a "example.test/suffix_stage/a/shared/client"
 b "example.test/suffix_stage/b/shared/client"
 left "example.test/suffix_stage/left/name-part"
 right "example.test/suffix_stage/right/name_part"
 dashed "example.test/suffix_stage/path-part/client"
 underscored "example.test/suffix_stage/path_part/client"
)
func main(){println(a.Value(),b.Value(),left.Value(),right.Value(),dashed.Value(),underscored.Value())}
`,
		"a/shared/client/value.go":"package util\nfunc Value()int{return 1}\n",
		"b/shared/client/value.go":"package util\nfunc Value()int{return 2}\n",
		"left/name-part/value.go":"package stage\nfunc Value()int{return 3}\n",
		"right/name_part/value.go":"package stage\nfunc Value()int{return 4}\n",
		"path-part/client/value.go":"package corepkg\nfunc Value()int{return 5}\n",
		"path_part/client/value.go":"package corepkg\nfunc Value()int{return 6}\n",
	}
	p:=readableModulePlannerSource(t,files)
	plan,err:=p.plan(nil,nil)
	if err!=nil{t.Fatal(err)}
	packages,_:=readableModulePlannerByPath(p,plan)
	want:=map[string]string{
		module+"/a/shared/client":"a_shared_client_util",
		module+"/b/shared/client":"b_shared_client_util",
		module+"/left/name-part":"left_name_part_stage",
		module+"/right/name_part":"right_name_part_stage",
	}
	for path,alias:=range want{if packages[path]!=alias{t.Fatalf("shared suffix was not skipped for %s: got %q want %q",path,packages[path],alias)}}
	// All readable suffixes normalize to the same strings for these actual
	// distinct canonical paths. The actual path digest, never a transient
	// symbol or package ID, is therefore the distinguishing fallback.
	for _,rel:=range []string{"/path-part/client","/path_part/client"}{
		path:=module+rel
		digest:=fmt.Sprintf("%x",sha256.Sum256([]byte(path)))
		stem:="example_test_suffix_stage_path_part_client_corepkg_"
		if !strings.HasPrefix(packages[path],stem+digest[:8]){
			t.Fatalf("fully shared normalized suffix missing exact canonical path digest: %s -> %q",path,packages[path])
		}
	}
	if packages[module+"/path-part/client"]==packages[module+"/path_part/client"]{t.Fatal("canonical digest fallback did not distinguish actual packages")}
	// An unrelated same-base peer with a different suffix cannot force
	// existing genuinely distinguishing aliases to change.
	files["main.go"]=strings.Replace(files["main.go"],"import (","import (\n extra \""+module+"/extra\"",1)
	files["main.go"]=strings.Replace(files["main.go"],"underscored.Value())","underscored.Value(),extra.Value())",1)
	files["extra/value.go"]="package util\nfunc Value()int{return 7}\n"
	other:=readableModulePlannerSource(t,files)
	otherPlan,err:=other.plan(nil,nil)
	if err!=nil{t.Fatal(err)}
	otherPackages,_:=readableModulePlannerByPath(other,otherPlan)
	for path,alias:=range packages{if otherPackages[path]!=alias{t.Fatalf("unrelated same-base peer changed %s from %q to %q",path,alias,otherPackages[path])}}
}

func TestTypedIRReadableModulePlannerRejectsCrossClosureBodyAndOwnerSwap(t *testing.T){
	files:=map[string]string{
		"go.mod":"module example.test/closure_source_custody\n\ngo 1.26.0\n",
		"a.go":`package main
func first(seed int)func()int{return func()int{return seed+1}}
func sequence(yield func(int)bool){for i:=2;i<4;i++{if !yield(i){return}}}
func main(){
 f:=first(1)
 g:=second(2)
 println(f(),g())
 for n:=range sequence{println(n)}
 for _,n:=range []int{5,6}{println(n)}
}
`,
		"z.go":"package main\nfunc second(seed int)func()int{return func()int{return seed+3}}\n",
	}
	p:=readableModulePlannerSource(t,files)
	if _,err:=p.plan(nil,nil);err!=nil{t.Fatal(err)}
	var first,second,rangeCallback *IRFunction
	for _,fn:=range p.Functions{
		if fn.Closure==0{continue}
		closure:=p.bindings.Graph.Closure(fn.Closure)
		if closure==nil{t.Fatal("missing actual closure graph")}
		if closure.Range!=nil{rangeCallback=fn;continue}
		switch p.Files[fn.File].Path{case "a.go":first=fn;case "z.go":second=fn}
	}
	if first==nil||second==nil||rangeCallback==nil||first.File==second.File{t.Fatal("missing actual distinct literal closures and range callback")}
	originalBody,originalFile:=first.Body,first.File
	// Both body and file agree with another actual same-package checked
	// closure, but not with the original graph Closure/Instance/Symbol.
	first.Body,first.File=second.Body,second.File
	_,err:=p.plan(nil,nil)
	first.Body,first.File=originalBody,originalFile
	if err==nil||!strings.Contains(err.Error(),"actual checked closure body differs"){
		t.Fatalf("actual other closure's body and file accepted: %v",err)
	}
	originalClosure:=first.Closure
	first.Closure=second.Closure
	_,err=p.plan(nil,nil)
	first.Closure=originalClosure
	if err==nil||!strings.Contains(err.Error(),"actual checked closure graph identity differs"){
		t.Fatalf("different actual closure ID accepted: %v",err)
	}
	// An ordinary slice range is an actual AST owner, but never the bound
	// graph callback of this range-function closure.
	var ordinaryRange *ast.RangeStmt
	ast.Inspect(p.Files[rangeCallback.File].AST,func(node ast.Node)bool{
		r,ok:=node.(*ast.RangeStmt)
		if !ok{return true}
		if _,ok:=r.X.(*ast.CompositeLit);ok{ordinaryRange=r}
		return true
	})
	if ordinaryRange==nil{t.Fatal("missing ordinary slice range fixture")}
	originalBody=rangeCallback.Body
	rangeCallback.Body=ordinaryRange.Body
	_,err=p.plan(nil,nil)
	rangeCallback.Body=originalBody
	if err==nil||!strings.Contains(err.Error(),"actual checked closure body differs"){
		t.Fatalf("ordinary range body substituted for actual checked callback: %v",err)
	}
	other:=readableModulePlannerSource(t,files)
	if _,err:=planTypedIRReadableModules(p.IRProgram,other.bindings,nil,nil);err==nil{
		t.Fatal("different independently checked instance bindings accepted")
	}
	if _,err:=p.plan(nil,nil);err!=nil{t.Fatalf("restored exact actual graph no longer accepted: %v",err)}
}
