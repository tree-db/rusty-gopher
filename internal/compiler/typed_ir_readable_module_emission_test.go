package compiler

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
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
	if _,exists:=now.Compiler.files["go2rust-rust-layout.json"];exists{t.Fatal("ordinary module-only naming changed its historical output roster")}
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
	program,q:=readableModuleProductSource(t,true)
	program.Compiler.typedIRReadableLocals=true
	program.Compiler.typedIRReadableLayoutReceipt=true
	if err:=emitTypedIR(program,q);err!=nil{t.Fatal(err)}
	p:=&readableModulePlannerChecked{program,q.familyBindings}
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

// Exercise the actual CLI without building or running the generated Rust.
// The helper subprocess avoids changing os.Args/streams in the test process.
func TestTypedIRReadableModuleProductLayoutReceiptCLIChild(t *testing.T){
    if os.Getenv("RUSTY_GOPHER_LAYOUT_RECEIPT_CLI_CHILD")!="1"{return}
    if len(os.Args)<4||os.Args[2]!="--"{os.Exit(9)}
    os.Args=append([]string{"go2rust"},os.Args[3:]...)
    os.Exit(Run())
}

func TestTypedIRReadableModuleProductExplicitLayoutReceiptCLI(t *testing.T){
    work:=t.TempDir()
    input:=filepath.Join(work,"source")
    for rel,source:=range readableModuleProductFixture(){
        file:=filepath.Join(input,filepath.FromSlash(rel))
        if err:=os.MkdirAll(filepath.Dir(file),0700);err!=nil{t.Fatal(err)}
        if err:=os.WriteFile(file,[]byte(source),0600);err!=nil{t.Fatal(err)}
    }
    exe,err:=os.Executable();if err!=nil{t.Fatal(err)}
    run:=func(name,backend string,flags []string,want int)string{
        t.Helper()
        out:=filepath.Join(work,name)
        args:=[]string{"-test.run=^TestTypedIRReadableModuleProductLayoutReceiptCLIChild$","--","translate","--source",input,"--package",".","--backend",backend,"--tests","omit","--postprocess","none","--out",out}
        cmd:=exec.Command(exe,append(args,flags...)...)
        cmd.Env=append(os.Environ(),"RUSTY_GOPHER_LAYOUT_RECEIPT_CLI_CHILD=1")
        var stdout,stderr bytes.Buffer
        cmd.Stdout=&stdout;cmd.Stderr=&stderr
        err:=cmd.Run()
        status:=0
        if err!=nil{if exit,ok:=err.(*exec.ExitError);ok{status=exit.ExitCode()}else{t.Fatal(err)}}
        if status!=want{t.Fatalf("actual %s CLI status %d want %d: %s %s",name,status,want,stdout.String(),stderr.String())}
        if want==0{
            if stderr.Len()!=0{t.Fatal("unexpected successful stderr",name,stderr.String())}
        }else{
            var refusal Reject
            if stdout.Len()!=0||json.Unmarshal(stderr.Bytes(),&refusal)!=nil||refusal.Code!="typed-ir-rust-layout-receipt"{t.Fatal("different actual invalid receipt profile refusal",name,stderr.String())}
            if _,err:=os.Lstat(out);!os.IsNotExist(err){t.Fatal("refused receipt option created output",name,err)}
        }
        return out
    }
    defaultOut:=run("default","typed-ir",nil,0)
    readableOut:=run("ordinary-readable","typed-ir",[]string{"--rust-layout","readable"},0)
    explicitOut:=run("explicit-readable","typed-ir",[]string{"--rust-layout","readable","--rust-layout-receipt"},0)
    run("wrong-default","typed-ir",[]string{"--rust-layout-receipt"},2)
    run("wrong-module-only","typed-ir",[]string{"--rust-layout","readable-modules","--rust-layout-receipt"},2)
    run("wrong-locals-only","typed-ir",[]string{"--rust-layout","readable-locals","--rust-layout-receipt"},2)
    run("wrong-legacy","legacy",[]string{"--rust-layout","readable","--rust-layout-receipt"},2)
    census:=func(root string)map[string][]byte{
        t.Helper()
        rows:=map[string][]byte{}
        if err:=filepath.WalkDir(root,func(path string,entry os.DirEntry,err error)error{
            if err!=nil{return err}
            if entry.IsDir(){return nil}
            info,err:=entry.Info();if err!=nil{return err}
            if !info.Mode().IsRegular(){t.Fatalf("nonregular actual output %q",path)}
            rel,err:=filepath.Rel(root,path);if err!=nil{return err}
            data,err:=os.ReadFile(path);if err!=nil{return err}
            rows[filepath.ToSlash(rel)]=data
            return nil
        });err!=nil{t.Fatal(err)}
        return rows
    }
    const receipt="go2rust-rust-layout.json"
    plain,readable,explicit:=census(defaultOut),census(readableOut),census(explicitOut)
    if _,ok:=plain[receipt];ok{t.Fatal("default output roster changed")}
    if _,ok:=readable[receipt];ok{t.Fatal("ordinary readable output roster changed")}
    raw,ok:=explicit[receipt];if !ok{t.Fatal("explicit receipt absent")}
    delete(explicit,receipt)
    if !reflect.DeepEqual(readable,explicit){t.Fatal("explicit receipt changed actual emitted code or other output bytes")}
    if !bytes.Equal(plain["go2rust-manifest.json"],readable["go2rust-manifest.json"]){t.Fatal("readable mode changed actual source manifest")}
    var layout rustLayout
    if err:=json.Unmarshal(raw,&layout);err!=nil||layout.Schema!="go2rust-rust-layout/v1"||layout.Layout!="readable"||len(layout.Symbols)!=0||len(layout.Packages)!=4||len(layout.Files)!=6{t.Fatal("different actual explicit layout receipt",err)}
    packages:=map[string]string{}
    wantPackages:=map[string]string{readableModuleProductPath:"readable_module_product",readableModuleProductPath+"/a/shared/client":"a_shared_client_util",readableModuleProductPath+"/b/shared/client":"b_shared_client_util",readableModuleProductPath+"/foo":"foo"}
    for _,row:=range layout.Packages{
        if _,ok:=packages[row.GoPackage];ok||wantPackages[row.GoPackage]!=row.RustModule||len(explicit["src/"+row.RustModule+".rs"])==0{t.Fatal("duplicate/missing actual receipt wrapper",row)}
        packages[row.GoPackage]=row.RustModule
    }
    if !reflect.DeepEqual(packages,wantPackages){t.Fatal("different complete explicit receipt packages")}
    wantModules:=map[string]string{"main.go":"readable_module_product::main","foo.go":"readable_module_product::foo","foo/mod.go":"foo::mod_","a/shared/client/value.go":"a_shared_client_util::value","a/shared/client/private.go":"a_shared_client_util::private","b/shared/client/make.go":"b_shared_client_util::make"}
    seen:=map[string]bool{}
    for _,row:=range layout.Files{
        module:=packages[row.GoPackage]
        if module==""||seen[row.Go]||row.Rust!="src/go/"+strings.TrimSuffix(row.Go,".go")+".rs"||len(explicit[row.Rust])==0||row.RustModule!=wantModules[row.Go]||!strings.HasPrefix(row.RustModule,module+"::"){t.Fatal("different actual explicit receipt file",row)}
        seen[row.Go]=true
    }
    for rel,want:=range readableModuleProductFixture(){
        raw,err:=os.ReadFile(filepath.Join(input,filepath.FromSlash(rel)))
        if err!=nil||string(raw)!=want{t.Fatal("actual input changed",rel,err)}
    }
}
