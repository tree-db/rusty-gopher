package compiler

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const readableModuleProductPath="example.test/readable_module_product"

func readableModuleProductFixture()map[string]string{
	return map[string]string{
		"go.mod":"module "+readableModuleProductPath+"\n\ngo 1.26.0\n",
		"main.go":`package main
import (
 left "example.test/readable_module_product/a/shared/client"
 right "example.test/readable_module_product/b/shared/client"
 child "example.test/readable_module_product/foo"
)
var starting=left.Value(3)
func main(){ f:=right.Make(starting); println(helper(starting),f(child.Value())) }
`,
		"foo.go":"package main\nfunc helper(n int)int{return n+1}\n",
		"foo/mod.go":"package foo\nfunc Value()int{return 7}\n",
		"a/shared/client/value.go":"package util\nfunc Value(n int)int{return privateHelper(n)+2}\n",
		"a/shared/client/private.go":"package util\nfunc privateHelper(n int)int{return n*2}\n",
		"b/shared/client/make.go":"package util\nfunc Make(seed int)func(int)int{return func(delta int)int{return seed+delta}}\n",
	}
}

func readableModuleProductSource(t *testing.T,readable bool)(*IRProgram,*typedIRInterfacePlanner){
	t.Helper()
	dir:=t.TempDir()
	for rel,source:=range readableModuleProductFixture(){
		file:=filepath.Join(dir,filepath.FromSlash(rel))
		if err:=os.MkdirAll(filepath.Dir(file),0700);err!=nil{t.Fatal(err)}
		if err:=os.WriteFile(file,[]byte(source),0600);err!=nil{t.Fatal(err)}
	}
	p,err:=loadTypedIR(dir,".","omit")
	if err!=nil||p==nil||p.Compiler==nil||p.Entry==0||p.archiveSource!=nil{t.Fatalf("actual ordinary module emission source: %v",err)}
	_,q:=typedIRLocalReusablePrepare(t,p)
	p.Compiler.typedIRReadableModules=readable
	return p,q
}

func readableModuleProductEmit(t *testing.T,readable bool)*readableModulePlannerChecked{
	t.Helper()
	p,q:=readableModuleProductSource(t,readable)
	if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
	if p.readableModulePlan!=nil{t.Fatal("program-scoped module plan leaked after ordinary emission")}
	return &readableModulePlannerChecked{p,q.familyBindings}
}

func TestTypedIRReadableModuleProductActualOrdinaryMultiPackageSource(t *testing.T){
	old:=readableModuleProductEmit(t,false)
	now:=readableModuleProductEmit(t,true)
	plan,err:=now.plan(nil,nil)
	if err!=nil{t.Fatal(err)}
	packages,files:=readableModulePlannerByPath(now,plan)
	want:=map[string]string{
		readableModuleProductPath:"readable_module_product",
		readableModuleProductPath+"/a/shared/client":"a_shared_client_util",
		readableModuleProductPath+"/b/shared/client":"b_shared_client_util",
		readableModuleProductPath+"/foo":"foo",
	}
	if !reflect.DeepEqual(packages,want)||files["foo.go"]!="foo"||files["foo/mod.go"]!="mod_"{
		t.Fatalf("different actual readable root/leaf aliases: %v %v",packages,files)
	}
	if !bytes.Equal(old.Compiler.files["go2rust-manifest.json"],now.Compiler.files["go2rust-manifest.json"]){
		t.Fatal("ordinary file/source manifest changed under module alias opt-in")
	}
	if _,exists:=old.Compiler.files["go2rust-rust-layout.json"];exists{t.Fatal("default output claims readable layout")}
	var layout rustLayout
	if err:=json.Unmarshal(now.Compiler.files["go2rust-rust-layout.json"],&layout);err!=nil||layout.Schema!="go2rust-rust-layout/v1"||layout.Layout!="readable"||len(layout.Symbols)!=0||len(layout.Packages)!=len(packages)||len(layout.Files)!=len(files){t.Fatalf("different actual readable layout receipt: %v",err)}
	for _,row:=range layout.Packages{if packages[row.GoPackage]!=row.RustModule{t.Fatal("different actual readable package mapping",row)}}
	for _,row:=range layout.Files{
		if row.Rust!="src/go/"+strings.TrimSuffix(row.Go,".go")+".rs"||row.RustModule!=packages[row.GoPackage]+"::"+files[row.Go]||len(now.Compiler.files[row.Rust])==0{t.Fatal("different actual readable file receipt",row)}
	}
	legacyEmitter:=irRustEmitter{p:old.IRProgram}
	nowEmitter:=irRustEmitter{p:now.IRProgram}
	root:=string(now.Compiler.files["src/main.rs"])
	for id,alias:=range plan.packages{
		pkg:=now.Packages[id]
		if !strings.Contains(root,"pub mod "+alias+";\n"){
			t.Fatalf("actual emitted root missing readable package alias %s",alias)
		}
		wrapper:=string(now.Compiler.files["src/"+alias+".rs"])
		if wrapper==""||len(now.Compiler.files["src/"+legacyEmitter.packageName(id)+".rs"])!=0||
			len(old.Compiler.files["src/"+legacyEmitter.packageName(id)+".rs"])==0{
			t.Fatal("actual package wrapper path not selected by explicit opt-in")
		}
		for _,fid:=range pkg.Files{
			file:=now.Files[fid]
			rel:=strings.TrimSuffix(file.Path,".go")+".rs"
			leaf:=plan.files[fid]
			if !strings.Contains(wrapper,"#[path = "+quote("go/"+rel)+"]\nmod "+leaf+";\n")||
				len(now.Compiler.files["src/go/"+rel])==0||len(old.Compiler.files["src/go/"+rel])==0{
				t.Fatalf("actual wrapper lost explicit source-file counterpart %s: %s",file.Path,wrapper)
			}
		}
		for _,fn:=range now.Functions{
			if fn.Package!=pkg.ID{continue}
			if old.Function(fn.Symbol)==nil||legacyEmitter.unqualified(fn.Symbol)!=nowEmitter.unqualified(fn.Symbol){
				t.Fatal("ordinary unqualified callable ABI changed")
			}
			if !strings.Contains(wrapper,"pub use self::"+plan.files[fn.File]+"::"+nowEmitter.unqualified(fn.Symbol)+";\n"){
				t.Fatal("actual readable wrapper lost unqualified function re-export")
			}
		}
		for _,symbol:=range pkg.Globals{
			s:=now.Symbols[symbol]
			if s.Name=="_"{continue}
			if legacyEmitter.unqualified(symbol)!=nowEmitter.unqualified(symbol)||
				!strings.Contains(wrapper,"pub use self::"+plan.files[s.Span.File]+"::"+nowEmitter.unqualified(symbol)+";\n"){
				t.Fatal("actual readable wrapper lost unqualified static re-export")
			}
		}
	}
	// Real source-defined callees in the generated counterpart must use
	// canonical readable root aliases, including startup, a private
	// helper in a different Go file and a closure-producing package.
	fnSymbol:=func(pkgPath,name string)string{
		t.Helper()
		for _,fn:=range now.Functions{
			if now.Packages[fn.Package].Path==pkgPath&&fn.Decl!=nil&&fn.Decl.Name.Name==name{return nowEmitter.unqualified(fn.Symbol)}
		}
		t.Fatalf("missing actual checked function %s.%s",pkgPath,name)
		return ""
	}
	main:=string(now.Compiler.files["src/go/main.rs"])
	for _,target:=range []struct{pkg,name string}{
		{readableModuleProductPath+"/a/shared/client","Value"},
		{readableModuleProductPath+"/b/shared/client","Make"},
		{readableModuleProductPath+"/foo","Value"},
		{readableModuleProductPath,"helper"},
	}{
		if !strings.Contains(main,"crate::"+packages[target.pkg]+"::"+fnSymbol(target.pkg,target.name)){
			t.Fatalf("actual qualified readable call missing %s.%s: %s",target.pkg,target.name,main)
		}
	}
	left:=string(now.Compiler.files["src/go/a/shared/client/value.rs"])
	if !strings.Contains(left,"crate::a_shared_client_util::"+fnSymbol(readableModuleProductPath+"/a/shared/client","privateHelper")){
		t.Fatal("actual same-package cross-file private call lost readable root qualification")
	}
	if !strings.Contains(root,"crate::readable_module_product::"+fnSymbol(readableModuleProductPath,"main")){
		t.Fatal("actual command entry lost readable root qualification")
	}
	// The temporary plan cleared after emission, so newly constructed
	// emitters for the same program still see the existing ordinary ABI.
	for id:=range plan.packages{if nowEmitter.packageName(id)!=legacyEmitter.packageName(id){t.Fatal("ordinary package naming unexpectedly remained overridden")}}
}

func TestTypedIRReadableModuleProductRejectsFinalInventoryDrift(t *testing.T){
	p:=readableModuleProductEmit(t,true)
	m,err:=newTypedIRReadableModuleEmission(p.IRProgram,p.bindings)
	if err!=nil{t.Fatal(err)}
	p.readableModulePlan=m.plan
	defer func(){p.readableModulePlan=nil}()
	owned:=make(map[string]bool)
	for _,alias:=range m.plan.packages{owned["src/"+alias+".rs"]=true}
	for id:=range m.plan.files{owned["src/go/"+strings.TrimSuffix(p.Files[id].Path,".go")+".rs"]=true}
	out:=make(map[string][]byte)
	for path,raw:=range p.Compiler.files{
		if owned[path]{if err:=m.put(out,path,raw);err!=nil{t.Fatal(err)}}else{out[path]=raw}
	}
	root:=string(out["src/main.rs"])
	if err:=m.finish("src/main.rs",root,out);err!=nil{t.Fatalf("actual final emitted inventory refused: %v",err)}
	actual,err:=m.layoutReceipt(p.Compiler.manifest,out);if err!=nil||!bytes.Equal(actual,out["go2rust-rust-layout.json"]){t.Fatalf("different actual readable receipt bytes: %v",err)}
	copied:=append([]Entry(nil),p.Compiler.manifest...)
	copied[0].Rust="src/go/other.rs"
	if got,err:=m.layoutReceipt(copied,out);err==nil||got!=nil{t.Fatal("copied counterpart mapping retarget admitted")}
	copied=append([]Entry(nil),p.Compiler.manifest...);copied[0].Package="wrong.owner"
	if got,err:=m.layoutReceipt(copied,out);err==nil||got!=nil{t.Fatal("copied package mapping retarget admitted")}
	if got,err:=m.layoutReceipt(p.Compiler.manifest,out);err!=nil||!bytes.Equal(got,actual){t.Fatal("restored actual receipt refused",err)}
	const alias="readable_module_product"
	wrapper:="src/"+alias+".rs"
	raw:=out[wrapper]
	out[wrapper]=[]byte("different late module bytes")
	if err:=m.finish("src/main.rs",root,out);err==nil||!strings.Contains(err.Error(),"output changed or missing"){
		t.Fatalf("late generated wrapper overwrite accepted: %v",err)
	}
	out[wrapper]=raw
	out[wrapper+"/late_asset"] = []byte("generated asset")
	if err:=m.finish("src/main.rs",root,out);err==nil{t.Fatal("late generated directory collision accepted")}
	delete(out,wrapper+"/late_asset")
	dup:=root+"mod "+alias+";\n"
	out["src/main.rs"]=[]byte(dup)
	if err:=m.finish("src/main.rs",dup,out);err==nil||!strings.Contains(err.Error(),"root declaration count"){
		t.Fatalf("duplicate actual generated root alias accepted: %v",err)
	}
	// An equal number of declarations and intact planned wrapper bytes
	// do not prove the root actually loads that wrapper.
	declaration:="pub mod "+alias+";"
	for _,replacement:=range []string{
		"pub mod "+alias+" {}",
		"#[path = \"go_exit.rs\"]\n"+declaration,
		"#[cfg_attr(any(), path = \"go_exit.rs\")]\n"+declaration,
		"#[path = r#\"go_exit.rs\"#] /* attachment */\n"+declaration,
		"pub(crate) mod "+alias+";",
	}{
		drift:=strings.Replace(root,declaration,replacement,1)
		if drift==root{t.Fatal("missing actual planned root declaration")}
		out["src/main.rs"]=[]byte(drift)
		if err:=m.finish("src/main.rs",drift,out);err==nil||!strings.Contains(err.Error(),"planned conventional wrapper"){
			t.Fatalf("root no longer loads its intact planned wrapper but was accepted: %q: %v",replacement,err)
		}
	}
	// Macro token groups can contain the full item spelling but
	// expansion need not declare it. Neither group can own the alias.
	const discard="macro_rules! discard { ($($tt:tt)*) => {} }\n"
	for _,macroCall:=range []string{"discard!(pub mod "+alias+";);","discard![pub mod "+alias+";];"}{
		missing:=strings.Replace(root,declaration,discard+macroCall,1)
		out["src/main.rs"]=[]byte(missing)
		if err:=m.finish("src/main.rs",missing,out);err==nil||!strings.Contains(err.Error(),"root declaration count"){
			t.Fatalf("macro token input substituted for actual planned root: %s: %v",macroCall,err)
		}
		present:=strings.Replace(root,declaration,discard+macroCall+"\n"+declaration,1)
		out["src/main.rs"]=[]byte(present)
		if err:=m.finish("src/main.rs",present,out);err!=nil{t.Fatalf("actual root plus ignored macro input refused: %s: %v",macroCall,err)}
	}
	for _,replacement:=range []string{"pub /* visibility trivia */ mod "+alias+";","// previous line comment\n"+declaration}{
		trivia:=strings.Replace(root,declaration,replacement,1)
		out["src/main.rs"]=[]byte(trivia)
		if err:=m.finish("src/main.rs",trivia,out);err!=nil{t.Fatalf("actual conventional wrapper with trivia refused: %v",err)}
	}
	out["src/main.rs"]=[]byte(root)
	if err:=m.finish("src/main.rs",root,out);err!=nil{t.Fatalf("restored output inventory refused: %v",err)}
}

func TestTypedIRReadableModuleProductRootRoster(t *testing.T){
	const root=`#![allow(dead_code)]
#[path = "go_runtime.rs"]
mod runtime;
pub mod main_pkg;
mod r#type;
fn main(){
 let _="mod forged;";
 let _=br#"mod forged_raw; " { }"#;
 let _=r#"mod forged_text; " } {"#;
 /* mod commented; */
 mod nested {}
}
`
	got,err:=readableModuleRootRoster(root)
	want:=map[string]readableModuleRootDeclaration{
		"runtime":{count:1,outOfLine:true,outerAttribute:true},
		"main_pkg":{count:1,outOfLine:true,plainPub:true},
		"type":{count:1,outOfLine:true},
	}
	if err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("actual root declaration roster: %v %v",got,err)}
	for _,bad:=range []string{"mod \"unknown\";","mod x","fn main(){","discard!([);","mod x; )","#[cfg_attr(any(], path = \"wrong.rs\")] mod x;"}{
		if _,err:=readableModuleRootRoster(bad);err==nil{t.Fatalf("unknown generated root boundary accepted: %q",bad)}
	}
}

func TestTypedIRReadableModuleProductRefusesCombinedUnsupportedProfileAndClearsPlan(t *testing.T){
	p,q:=readableModuleProductSource(t,true)
	p.Compiler.typedIRReadableLocals=true
	p.Compiler.heapClasses="unsupported"
	if err:=emitTypedIR(p,q);err==nil||!strings.Contains(err.Error(),"append or diagnostic emission"){
		t.Fatalf("combined readable emission accepted an unsupported append profile: %v",err)
	}
	if p.readableModulePlan!=nil{t.Fatal("refused combined readable emission leaked naming plan")}
}
