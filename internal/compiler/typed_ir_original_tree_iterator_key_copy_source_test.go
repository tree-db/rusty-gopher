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

func typedIROwnedByteCopyNeutral(t *testing.T, copyBody, viewBody string)(*typedIROwnedByteCopyCandidate,error){
    t.Helper()
    content:=[]byte("package neutral\ntype Cursor struct { other []byte; key []byte }\nfunc(c *Cursor) KeyCopy(dst []byte) []byte { "+copyBody+" }\nfunc(c *Cursor) UnsafeKey() []byte { "+viewBody+" }\n")
    fs:=token.NewFileSet()
    f,err:=parser.ParseFile(fs,"neutral.go",content,parser.SkipObjectResolution);if err!=nil{t.Fatal(err)}
    p:=&Package{}
    p.Files=[]*ast.File{f}
    p.Info=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},FileVersions:map[*ast.File]string{}}
    cfg:=types.Config{GoVersion:"go1.26",Sizes:types.SizesFor("gc","amd64")}
    p.Type,err=cfg.Check("example.test/neutral",fs,p.Files,p.Info);if err!=nil{t.Fatal(err)}
    p.State=2
    owner:=p.Type.Scope().Lookup("Cursor").Type().(*types.Named)
    fn:=types.NewMethodSet(types.NewPointer(owner)).Lookup(p.Type,"KeyCopy").Obj().(*types.Func)
    return typedIROwnedByteCopyCandidateFor(p,fs,map[*ast.File][]byte{f:content},fn,"generated_copy","Child","crate::hand_operations::snapshot")
}
func TestTypedIROwnedByteCopyCandidateSource(t *testing.T){
    const body="k:=c.UnsafeKey(); if k==nil {return nil}; return append(dst[:0],k...)"
    const view="if c.key==nil {return nil}; return c.key"
    p,err:=typedIROwnedByteCopyNeutral(t,body,view)
    if err!=nil{t.Fatal(err)}
    if p.Declaration!="go.method/v1:example.test/neutral#Cursor.KeyCopy"||p.ViewDeclaration!="go.method/v1:example.test/neutral#Cursor.UnsafeKey"||p.ViewOrdinal!=1||p.ViewField!="key"||p.GeneratedABI==p.SnapshotABI||!p.NeedsIndependentLiveOwnerSnapshot||!p.NeedsQualifiedByteGrowth||p.ByteGrowthProfile!="independent-go1.26.3-linux-amd64-v1-stock-byte-heap-classes"||
       !strings.Contains(p.Rust,"crate::hand_operations::snapshot(parent, state)")||
       !strings.Contains(p.Rust,"let sampled: Outcome<Option<Vec<u8>>, RootRole> = checked_derived_read(")||
       !strings.Contains(p.Rust,"Outcome::Success(None) => Outcome::Success(Slice::default())")||
       !strings.Contains(p.Rust,"dst.view(None, Some(0), None).append_values(values")||
       !strings.Contains(p.Rust,"qualified_heap_capacity(old, new_len, 1, false, classes)"){t.Fatalf("different byte-copy source receipt: %+v",p)}
    alt,err:=typedIROwnedByteCopyNeutral(t,body,"if c.other==nil {return nil}; return c.other")
    if err!=nil||alt.ViewOrdinal!=0||alt.SnapshotABI==p.SnapshotABI||alt.GeneratedABI!=p.GeneratedABI{t.Fatalf("different checked snapshot field and ABI receipt: %+v %v",alt,err)}
    for _,b:=range []string{
        "k:=c.UnsafeKey(); if k==nil {return dst}; return append(dst[:0],k...)",
        "k:=c.UnsafeKey(); if k==nil {return nil}; return append(dst[:1],k...)",
        "k:=c.UnsafeKey(); if k==nil {return nil}; return append(dst,k...)",
        "k:=c.UnsafeKey(); if k==nil {return nil}; return append(dst[:0:0],k...)",
        "k:=c.UnsafeKey(); if k==nil {return nil}; return append(dst[:0],dst...)",
        "k:=c.UnsafeKey(); if k==nil {return nil}; return k",
        "k:=c.UnsafeKey(); if k==nil {return nil}; k=dst; return append(dst[:0],k...)",
    }{
        if got,err:=typedIROwnedByteCopyNeutral(t,b,view);err==nil||got!=nil{t.Fatalf("unproved copy source admitted %q",b)}
    }
    for _,b:=range []string{"if c.other==nil {return nil}; return c.key","if c.key==nil {return c.other}; return c.key","return c.key"}{
        if got,err:=typedIROwnedByteCopyNeutral(t,body,b);err==nil||got!=nil{t.Fatalf("unproved snapshot source admitted %q",b)}
    }
}

// This is an explicitly selected source-only diagnostic, not the ordinary
// admission path. It checks the actual selected package using its checked
// export-import graph without lowering or emitting the original application.
func TestTypedIRActualOriginalIteratorKeyCopySource(t *testing.T){
	input:=os.Getenv("RUSTY_GOPHER_ORIGINAL_KEY_COPY_SOURCE")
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
		if command("rev-parse","HEAD")!=commit||command("rev-parse","HEAD^{tree}")!=tree||command("status","--porcelain","--untracked-files=all")!=""||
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
	if q.ImportPath!=path||q.DepOnly||q.Dir!=filepath.Join(root,"internal/tree")||q.Module==nil||q.Module.Path!="treedb.dev"||!q.Module.Main||q.Module.GoVersion!="1.26.0"{t.Fatalf("different actual selected package metadata: %+v",q)}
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
        blobBytes:=append([]byte(fmt.Sprintf("blob %d\x00",len(content))),content...)
        if fmt.Sprintf("%x",sha1.Sum(blobBytes))!=command("rev-parse","HEAD:"+filepath.ToSlash(rel)){t.Fatalf("different actual captured parser source bytes %s",physical)}
		f,err:=parser.ParseFile(c.fs,physical,content,parser.ParseComments|parser.SkipObjectResolution);if err!=nil{t.Fatal(err)}
		p.Files=append(p.Files,f);l.captured[f]=content;sourceFiles[physical]=true
	}
	compiled:=map[string]bool{}
	for _,name:=range selected.CompiledGoFiles{
		physical:=name;if !filepath.IsAbs(physical){physical=filepath.Join(q.Dir,name)}
		if !sourceFiles[physical]||compiled[physical]{t.Fatalf("unproved actual compiled file %s",physical)}
		compiled[physical]=true
	}
	if len(compiled)!=16||len(compiled)!=len(sourceFiles)||!compiled[filepath.Join(root,sourcePath)]{t.Fatal("different selected GoFiles/CompiledGoFiles roster")}
	c.pkgs[path]=p
	checked,err:=l.check(path);if err!=nil{t.Fatalf("actual original checked source: %v",err)}
	o:=checked.Scope().Lookup("Iterator");if o==nil{t.Fatal("missing checked Iterator type")}
	owner,ok:=o.Type().(*types.Named);if !ok{t.Fatal("different checked Iterator nominal identity")}
	sel:=types.NewMethodSet(types.NewPointer(owner)).Lookup(checked,"KeyCopy")
	if sel==nil{t.Fatal("missing checked original KeyCopy method")}
	fn,ok:=sel.Obj().(*types.Func);if !ok||c.fs.PositionFor(fn.Pos(),false).Filename!=filepath.Join(root,sourcePath){t.Fatal("different checked original declaration source")}
	candidate,err:=typedIROwnedByteCopyCandidateFor(p,c.fs,l.captured,fn,"generated_iterator_key_copy","Child","crate::hand_operations::unsafe_key")
	if err!=nil{t.Fatalf("actual original method source: %v",err)}
	if candidate.Declaration!="go.method/v1:treedb.dev/internal/tree#Iterator.KeyCopy"||candidate.ViewDeclaration!="go.method/v1:treedb.dev/internal/tree#Iterator.UnsafeKey"||candidate.ViewField!="currKey"||candidate.ViewOrdinal!=13||candidate.DeclarationSHA256!="384c4a585b8480f92a58601c4c52593d8a22821c9d4308d3983badfecdbd03cd"||candidate.BodySHA256!="405a6118a9caeeb055090e6e42950d1090ad8a1c3bfab6a3e9acf21919be0ac4"||candidate.ViewDeclarationSHA256!="e8d68c619c1755de4ebb55dc2c8b36789a67072c7449cb0129db58fb678e8b71"||candidate.ViewBodySHA256!="65660e2a5c6ba70c2d6197c4e552e27826f78941b4aba3f73c297445a4ce43fa"||!candidate.NeedsIndependentLiveOwnerSnapshot||!candidate.NeedsQualifiedByteGrowth{t.Fatalf("different actual Iterator.KeyCopy source: %+v",candidate)}
	for f,content:=range l.captured{
		current,err:=os.ReadFile(c.fs.PositionFor(f.Pos(),false).Filename);if err!=nil||!bytes.Equal(current,content){t.Fatal("actual source changed during checked selection")}
	}
	checkPin()
	receipt,err:=json.Marshal(candidate);if err!=nil{t.Fatal(err)}
	t.Logf("checked source-only (Go export-data compilation, not original application execution) original method package=%s selected_files=%d commit=%s tree=%s source_blob=%s receipt=%s",path,len(compiled),commit,tree,sourceBlob,receipt)
}
