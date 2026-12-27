package compiler

import (
	"bytes"
	"crypto/sha1"
	"fmt"
	"encoding/json"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func typedIROwnedBoolObserverNeutral(t *testing.T, body string)(*typedIROwnedBoolObserverCandidate,error){
	t.Helper()
	content:=[]byte("package neutral\ntype Cursor struct { marker int; visible bool; trouble error; alternate bool }\nfunc (c *Cursor) Healthy() bool { "+body+" }\n")
	fs:=token.NewFileSet()
	f,err:=parser.ParseFile(fs,"neutral.go",content,parser.SkipObjectResolution);if err!=nil{t.Fatal(err)}
	p:=&Package{}
	p.Files=[]*ast.File{f}
	p.Info=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},FileVersions:map[*ast.File]string{}}
	cfg:=types.Config{GoVersion:"go1.26",Sizes:types.SizesFor("gc","amd64")}
	p.Type,err=cfg.Check("example.test/neutral",fs,p.Files,p.Info);if err!=nil{t.Fatal(err)}
	p.State=2
	owner:=p.Type.Scope().Lookup("Cursor").Type().(*types.Named)
	fn:=types.NewMethodSet(types.NewPointer(owner)).Lookup(p.Type,"Healthy").Obj().(*types.Func)
	return typedIROwnedBoolObserverCandidateFor(p,fs,map[*ast.File][]byte{f:content},fn,"generated_healthy","Child","crate::hand_operations::observations")
}

func TestTypedIROwnedBoolObserverCandidateSource(t *testing.T){
	proof,err:=typedIROwnedBoolObserverNeutral(t,"return c.visible && c.trouble == nil")
	if err!=nil{t.Fatal(err)}
	if proof.Declaration!="go.method/v1:example.test/neutral#Cursor.Healthy"||proof.BoolOrdinal!=1||proof.ErrorOrdinal!=2||proof.BoolField!="visible"||proof.ErrorField!="trouble"||
		!proof.NeedsIndependentLiveOwnerSnapshot||proof.GeneratedABI==proof.RetainedABI||proof.SnapshotABI==proof.GeneratedABI||
		!strings.Contains(proof.Rust,"crate::hand_operations::observations(parent, state)")||
		!strings.Contains(proof.Rust,"Outcome::Success((observer_snapshot.0 && observer_snapshot.1))"){t.Fatalf("different checked source candidate: %+v",proof)}
	alternate,err:=typedIROwnedBoolObserverNeutral(t,"return c.alternate && c.trouble == nil")
	if err!=nil||alternate.BoolOrdinal!=3||alternate.SnapshotABI==proof.SnapshotABI||alternate.GeneratedABI!=proof.GeneratedABI{t.Fatalf("independent field ABI binding: %+v %v",alternate,err)}
	for _,body:=range []string{"return c.visible || c.trouble == nil","return c.visible && c.trouble != nil","return c.trouble == nil && c.visible","c.visible=false; return c.visible && c.trouble == nil","return c.visible && nil == c.trouble"}{
		if candidate,err:=typedIROwnedBoolObserverNeutral(t,body);err==nil||candidate!=nil{t.Fatalf("unproved source accepted %q",body)}
	}
}

// Independently cross-check the checked declaration ID and both candidate
// ABI hashes against the existing ordinary contract constructor.
func TestTypedIROwnedBoolObserverCandidateContractAgreement(t *testing.T){
	dir:=t.TempDir()
	source:=[]byte("package main\ntype Cursor struct { visible bool; trouble error }\nfunc (c *Cursor) Healthy() bool { return c.visible && c.trouble == nil }\nfunc main(){ c:=Cursor{visible:true};println(c.Healthy()) }\n")
	if err:=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte("module example.test/observer-contract\n\ngo 1.26.0\n"),0600);err!=nil{t.Fatal(err)}
	if err:=os.WriteFile(filepath.Join(dir,"main.go"),source,0600);err!=nil{t.Fatal(err)}
	p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatal(err)}
	pkg:=p.SourcePackage(p.Function(p.Entry).Package)
	owner:=pkg.Type.Scope().Lookup("Cursor").Type().(*types.Named)
	fn:=types.NewMethodSet(types.NewPointer(owner)).Lookup(pkg.Type,"Healthy").Obj().(*types.Func)
	captured:=map[*ast.File][]byte{}
	for _,f:=range pkg.Files{captured[f]=source}
	candidate,err:=typedIROwnedBoolObserverCandidateFor(pkg,p.Compiler.fs,captured,fn,"generated_healthy","Child","crate::hand_operations::observations")
	if err!=nil{t.Fatal(err)}
	for mode,want:=range map[string]string{"generated_method":candidate.GeneratedABI,"observe_scalar":candidate.RetainedABI}{
		original,err:=typedIROwnedLifecycleContractFor(p,owner,fn,mode,nil)
		if err!=nil||original.Declaration.ID!=candidate.Declaration||original.ABI!=want||original.Declaration.BodySHA256!=candidate.BodySHA256{t.Fatalf("different existing %s contract: %+v %v",mode,original,err)}
	}
}

// This is an explicitly selected source-only diagnostic, not the ordinary
// admission path. It checks the actual selected package using its checked
// export-import graph without lowering or emitting the original application.
func TestTypedIRActualOriginalIteratorValidSource(t *testing.T){
	input:=os.Getenv("RUSTY_GOPHER_ORIGINAL_VALID_SOURCE")
	if input==""{return}
	root,err:=filepath.Abs(input);if err!=nil{t.Fatal(err)}
	if actual,err:=filepath.EvalSymlinks(root);err!=nil||actual!=root{t.Fatalf("noncanonical selected module %s: %v",root,err)}
	command:=func(args ...string)string{
		t.Helper()
		cmd:=exec.Command("git",append([]string{"--no-replace-objects"},args...)...);cmd.Dir=root
		out,err:=cmd.CombinedOutput();if err!=nil{t.Fatalf("selected source git %v: %s %v",args,out,err)}
		return strings.TrimSpace(string(out))
	}
	const commit="2981ed978647a4c197912596e2581eec663cd9fd"
	const tree="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
	const path="treedb.dev/internal/tree"
	const sourcePath="internal/tree/iterator.go"
	const sourceBlob="0daf56a8bc0835e5df32a244012a0c8a42bc054b"
	checkPin:=func(){
		t.Helper()
		if command("rev-parse","HEAD")!=commit||command("rev-parse","HEAD^{tree}")!=tree||command("status","--porcelain","--untracked-files=normal")!=""||
			command("hash-object",sourcePath)!=sourceBlob||command("hash-object","go.mod")!="01d10380cb96f256d108836a4a5dce102752068d"||command("hash-object","go.sum")!="fe7fef4db2959524b6e3cd89c721a31c540924ea"{t.Fatal("different original source checkout or module receipt")}
	}
	checkPin()
	envRaw,err:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOAMD64","CGO_ENABLED","GOFLAGS","GOEXPERIMENT","GOMOD","GOWORK","GOENV","GOPROXY","GONOPROXY","GOSUMDB","GOVCS","GOCACHE")
	if err!=nil{t.Fatal(err)}
	var env map[string]string
	if err=json.Unmarshal(envRaw,&env);err!=nil{t.Fatal(err)}
	want:=map[string]string{"GOVERSION":"go1.26.3","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOFLAGS":"","GOEXPERIMENT":"","GOMOD":filepath.Join(root,"go.mod"),"GOWORK":"off","GOENV":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off"}
	for k,v:=range want{if env[k]!=v{t.Fatalf("different actual Go selection %s=%q expected %q",k,env[k],v)}}
	cache:=env["GOCACHE"]
	if actual,err:=filepath.EvalSymlinks(cache);err!=nil||actual!=cache||!filepath.IsAbs(cache){t.Fatalf("noncanonical actual Go export cache %s: %v",cache,err)}
	raw,err:=typedIRGoOutput(root,"list","-mod=readonly","-deps","-export","-compiled","-json","./internal/tree")
	if err!=nil{t.Fatalf("actual original source selection: %v",err)}
	exports:=map[string]string{};seen:=map[string]bool{}
	var selected typedIRSelectedListPackage
	dec:=json.NewDecoder(bytes.NewReader(raw))
	for {
		var row typedIRSelectedListPackage
		if err=dec.Decode(&row);err==io.EOF{break}else if err!=nil{t.Fatal(err)}
		q:=row.GoPackage
		if q.ImportPath==""||seen[q.ImportPath]{t.Fatalf("duplicate/invalid actual selected package %q",q.ImportPath)}
		seen[q.ImportPath]=true
		if q.Export!=""{exports[q.ImportPath]=q.Export}
		if q.ImportPath==path{selected=row}
	}
	q:=selected.GoPackage
	if q.ImportPath!=path||q.DepOnly||q.Dir!=filepath.Join(root,"internal/tree")||q.Module==nil||!q.Module.Main||q.Module.GoVersion!="1.26.0"{t.Fatalf("different actual selected package metadata: %+v",q)}
	c:=&Compiler{root:root,workspaceOff:true,fs:token.NewFileSet(),pkgs:map[string]*Package{},files:map[string][]byte{}}
	l:=&typedIRLoader{c:c,sizes:types.SizesFor("gc","amd64"),captured:map[*ast.File][]byte{}}
	l.external=importer.ForCompiler(c.fs,"gc",func(importPath string)(io.ReadCloser,error){
		file:=exports[importPath]
		if !filepath.IsAbs(file){return nil,os.ErrNotExist}
		rel,err:=filepath.Rel(cache,file);if err!=nil||rel=="."||rel==".."||strings.HasPrefix(rel,".."+string(filepath.Separator)){return nil,os.ErrInvalid}
		actual,err:=filepath.EvalSymlinks(file);if err!=nil||actual!=file{return nil,os.ErrInvalid}
		info,err:=os.Lstat(file);if err!=nil{return nil,err}
		if !info.Mode().IsRegular(){return nil,os.ErrInvalid}
		return os.Open(file)
	})
	c.ext=l.external
	p:=&Package{GoPackage:q}
	sourceFiles:=map[string]bool{}
	for _,name:=range q.GoFiles{
		if filepath.IsAbs(name)||filepath.Base(name)!=name{t.Fatalf("invalid selected source filename %q",name)}
		physical:=filepath.Join(q.Dir,name)
		rel,err:=filepath.Rel(root,physical);if err!=nil||command("ls-files","--error-unmatch","--",rel)!=rel{t.Fatalf("untracked actual selected Go source %s: %v",physical,err)}
		actual,err:=filepath.EvalSymlinks(physical);if err!=nil||actual!=physical||sourceFiles[physical]{t.Fatalf("different selected source %s: %v",physical,err)}
		info,err:=os.Lstat(physical);if err!=nil||!info.Mode().IsRegular(){t.Fatalf("nonregular actual source %s: %v",physical,err)}
		content,err:=os.ReadFile(physical);if err!=nil{t.Fatal(err)}
		if !typedIRActualCapturedGitBlobMatches(content,command("rev-parse","HEAD:"+filepath.ToSlash(rel))){t.Fatalf("different actual captured parser source bytes %s",physical)}
		f,err:=parser.ParseFile(c.fs,physical,content,parser.ParseComments|parser.SkipObjectResolution);if err!=nil{t.Fatal(err)}
		p.Files=append(p.Files,f);l.captured[f]=content;sourceFiles[physical]=true
	}
	compiled:=map[string]bool{}
	for _,name:=range selected.CompiledGoFiles{
		physical:=name;if !filepath.IsAbs(physical){physical=filepath.Join(q.Dir,name)}
		if !sourceFiles[physical]||compiled[physical]{t.Fatalf("unproved actual compiled file %s",physical)}
		compiled[physical]=true
	}
	if len(compiled)!=len(sourceFiles)||!compiled[filepath.Join(root,sourcePath)]{t.Fatal("different selected GoFiles/CompiledGoFiles roster")}
	c.pkgs[path]=p
	checked,err:=l.check(path);if err!=nil{t.Fatalf("actual original checked source: %v",err)}
	o:=checked.Scope().Lookup("Iterator");if o==nil{t.Fatal("missing checked Iterator type")}
	owner,ok:=o.Type().(*types.Named);if !ok{t.Fatal("different checked Iterator nominal identity")}
	sel:=types.NewMethodSet(types.NewPointer(owner)).Lookup(checked,"Valid")
	if sel==nil{t.Fatal("missing checked original Valid method")}
	fn,ok:=sel.Obj().(*types.Func);if !ok||c.fs.PositionFor(fn.Pos(),false).Filename!=filepath.Join(root,sourcePath){t.Fatal("different checked original declaration source")}
	candidate,err:=typedIROwnedBoolObserverCandidateFor(p,c.fs,l.captured,fn,"generated_iterator_valid","Child","crate::hand_operations::valid_observations")
	if err!=nil{t.Fatalf("actual original method source: %v",err)}
	if candidate.Declaration!="go.method/v1:treedb.dev/internal/tree#Iterator.Valid"||candidate.BoolField!="valid"||candidate.ErrorField!="err"||candidate.BoolOrdinal!=11||candidate.ErrorOrdinal!=12||!candidate.NeedsIndependentLiveOwnerSnapshot{t.Fatalf("different actual Iterator.Valid observations: %+v",candidate)}
	for f,content:=range l.captured{
		current,err:=os.ReadFile(c.fs.PositionFor(f.Pos(),false).Filename);if err!=nil||!bytes.Equal(current,content){t.Fatal("actual source changed during checked selection")}
	}
	checkPin()
	receipt,err:=json.Marshal(candidate);if err!=nil{t.Fatal(err)}
	t.Logf("checked source-only (Go export-data compilation, not original application execution) original method package=%s selected_files=%d commit=%s tree=%s source_blob=%s receipt=%s",path,len(compiled),commit,tree,sourceBlob,receipt)
}

// Bind the byte slice already captured for the parser, not a second read
 // of the working-tree file or the index's possibly hidden change status.
func typedIRActualCapturedGitBlobMatches(content []byte,expected string) bool {
    blob:=append([]byte(fmt.Sprintf("blob %d\x00",len(content))),content...)
    return fmt.Sprintf("%x",sha1.Sum(blob))==expected
}

func TestTypedIRActualCapturedGitBlobCustody(t *testing.T){
    root:=t.TempDir()
    command:=func(args ...string)string{
        t.Helper()
        cmd:=exec.Command("git",append([]string{"--no-replace-objects","-c","core.autocrlf=false","-c","commit.gpgsign=false"},args...)...)
        cmd.Dir=root
        out,err:=cmd.CombinedOutput();if err!=nil{t.Fatalf("neutral selected source git %v: %s %v",args,out,err)}
        return strings.TrimSpace(string(out))
    }
    command("init","--quiet","--object-format=sha1")
    filename:=filepath.Join(root,"selected.go")
    original:=[]byte("package neutral\nvar value = 1\n")
    altered:=[]byte("package neutral\nvar value = 2\n")
    if err:=os.WriteFile(filename,original,0600);err!=nil{t.Fatal(err)}
    command("add","--","selected.go")
    command("-c","user.name=Source Custody","-c","user.email=source-custody@example.invalid","commit","--quiet","-m","neutral selected file")
    expected:=command("rev-parse","HEAD:selected.go")
    captured,err:=os.ReadFile(filename)
    if err!=nil||!typedIRActualCapturedGitBlobMatches(captured,expected)||typedIRActualCapturedGitBlobMatches(altered,expected){t.Fatal("different neutral captured-byte pin control",err)}
    command("update-index","--assume-unchanged","--","selected.go")
    if err:=os.WriteFile(filename,altered,0600);err!=nil{t.Fatal(err)}
    if command("status","--porcelain","--untracked-files=all")!=""{t.Fatal("neutral adjacent assume-unchanged control did not hide source edit")}
    captured,err=os.ReadFile(filename)
    if err!=nil||!bytes.Equal(captured,altered)||typedIRActualCapturedGitBlobMatches(captured,expected){
        t.Fatal("accepted different captured parser source hidden by assume-unchanged",err)
    }
}
