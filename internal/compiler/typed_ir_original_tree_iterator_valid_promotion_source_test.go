package compiler

import (
	"bytes"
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
	"reflect"
	"strings"
	"testing"
)

// Fresh source-only original promotion composition. The prior isolated
// source-check workflow is deliberately not reused or changed. The same
// low-level Go metadata/cache and ordinary source checker are used, but no
// original application or Rust is built or executed by this gate.
func TestTypedIRActualOriginalIteratorValidPromotionSource(t *testing.T){
	input:=os.Getenv("RUSTY_GOPHER_ORIGINAL_VALID_PROMOTION_SOURCE")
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
	if len(compiled)!=16||len(compiled)!=len(sourceFiles)||!compiled[filepath.Join(root,sourcePath)]{t.Fatal("different selected GoFiles/CompiledGoFiles roster")}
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

	// Prior tracked intent and installed library descriptor are source
	// custody only: the old generated authored adapters.json is not
	// materialized by this dedicated checked-source composition.
	repo,err:=filepath.Abs("../..");if err!=nil{t.Fatal(err)}
	if actual,err:=filepath.EvalSymlinks(repo);err!=nil||actual!=repo{t.Fatal("different candidate source checkout")}
	pinned:=func(name,digest string)[]byte{
		t.Helper()
		file:=filepath.Join(repo,name)
		actual,err:=filepath.EvalSymlinks(file);if err!=nil||actual!=file{t.Fatalf("noncanonical candidate asset %s",name)}
		info,err:=os.Lstat(file);if err!=nil||!info.Mode().IsRegular(){t.Fatalf("nonregular candidate asset %s",name)}
		content,err:=os.ReadFile(file);if err!=nil{t.Fatalf("read exact prior asset %s: %v",name,err)}
		if got:=typedIRManualDigest(content);got!=digest{t.Fatalf("different exact prior asset %s: expected SHA256 %s got %s (%d bytes)",name,digest,got,len(content))}
		return content
	}
	const owned="testdata/typed_ir/treedb_readonly_original_owned_hybrid/"
	const projected="testdata/typed_ir/treedb_readonly_original_projected_get/"
	const live="testdata/typed_ir/treedb_original_iterator_valid_component/"
	var intent typedIROwnedV11Manifest
	if err=json.Unmarshal(pinned(owned+"intent.json","b793e8d54d9d0a61a6616c9d947b20446ac0edbdf52c842d845da176ea62f946"),&intent);err!=nil{t.Fatal(err)}
	if intent.Schema!="go2rust-manual-adapters/v11"||intent.SourcePolicy!="ordinary-archived-owned-cut-v1"||
		intent.Resource.Package!="treedb.dev/readonly"||intent.Resource.Type!="DB"||
		intent.Child.Package!=path||intent.Child.Type!="Iterator"||intent.Child.GoFile!=sourcePath||intent.Child.GoSHA256!=candidate.FileSHA256{t.Fatal("different prior original intent custody")}
	var library struct {
		Schema string `json:"schema"`
		SourcePolicy string `json:"source_policy"`
		ResourceManifestFile string `json:"resource_manifest_file"`
		ResourceManifestSHA256 string `json:"resource_manifest_sha256"`
		Operations []typedIROwnedArchiveLibraryOperation `json:"operations"`
	}
	if err=json.Unmarshal(pinned(owned+"library-adapters.json","f8c90c3d76c2c91a54883c245f549c1285aba2baf1dc3c1a1c22fa7562aefc23"),&library);err!=nil{t.Fatal(err)}
	if library.Schema!="go2rust-archived-owned-library/v1"||library.SourcePolicy!="compile-only-private-entry-no-startup-authority/v1"||
		library.ResourceManifestFile!="adapters.json"||library.ResourceManifestSHA256!="8a42bf8f6b0f618e31ce8d55f83a2aa4ed0ed7236080c8c46e3d2a11df7ffecb"||
		len(library.Operations)!=13{t.Fatal("different exact prior library descriptor custody")}
	var prior typedIROwnedV11AdapterSpec
	var priorCount int
	for _,r:=range intent.Adapters{if r.ID==candidate.Declaration{prior=r;priorCount++}}
	if priorCount!=1||prior.ABISHA256!=""{t.Fatal("different exact un-authored intent declaration row")}
	oldHand:=pinned(projected+"hand_operations.rs","22a770a77627e465972dad0c1081af3fceb28c5d18220d7a1ad78a949d361de8")
	handExt:=pinned(live+"hand_observer.rs","f00655d831d3554adad0b5021eec4ff90c9cea89a5bd303627c6b9d9af2f0845")
	oldReader:=pinned(projected+"reader.rs","21feb000745679441b40b4b2079f81f06248ff82f9f4f9173641a932f7138d16")
	readerExt:=pinned(live+"reader_observer.rs","4df2130e2b27b603481d0ef023e8e1c106267d2b2168c5b6cab8e6eab2f65601")
	removed:=[]byte("pub(crate) fn valid(_:&Database,c:&Cursor)->Outcome<bool,RootRole>{\n    Outcome::Success(c.core.valid())\n}\n")
	lower:=typedIROwnedBoolObserverLowerInput{
		QualifiedHand:append(append([]byte(nil),oldHand...),handExt...),QualifiedReader:append(append([]byte(nil),oldReader...),readerExt...),RemovedHand:removed,
		ExpectedQualifiedHandSHA256:"2acd892fd30eeb9e6e30933e4b1e916b405b4243dc64b1e07e2f47e8148cbc4c",
		ExpectedReaderSHA256:"95b03f2ce25c453dfb27e84231ad77c0a91e823b02ef03e48e6b6cf7aae615a7",
		ExpectedRemovedHandSHA256:"d5cf82d3717a95f2285c05e694c6ab482d238a85482b7e35482a9401404ef6af",
		ExpectedGeneratedABI:"4069f6678f503993263aeb346fffca804d63dfad5a1c87b2ff2662b978839f05",
		ExpectedSnapshotABI:"77f2184ac7c62693e1796e71d47c5cb00e906f8fdbe1092ef0cdbda1e9a2b238",
	}
	promotion,err:=typedIROwnedBoolObserverPromotionFor(p,c.fs,l.captured,root,fn,prior,library.Operations,"generated_iterator_valid","Child","crate::hand_operations::valid_observations",lower)
	if err!=nil{t.Fatalf("actual original source-only ownership composition: %v",err)}
	if promotion.PriorSource.ABISHA256!="16a8c9fff26d13865e341647dc24549660047c15ba9ba875f63639374685180f"||
		promotion.PriorDescriptor.ABISHA256!=promotion.PriorSource.ABISHA256||promotion.PriorNominal.TypeSHA256!="4a38e96cfb890c62aec72b8588b48f1a208900130284484b990ea19f76bb4435"||
		promotion.PriorAuthoredIntent||promotion.OldOriginalHandExecutable||!promotion.OriginalGeneratedCandidate||!promotion.NeedsIndependentAuthoredOwnerAdmission||
		promotion.Generated.Declaration!=candidate.Declaration||promotion.Generated.Rust!=candidate.Rust||
		typedIRManualDigest([]byte(candidate.Rust))!="a16f54163bcefb7782514c5bc5d1948e13f185acd54ec04ffa0937f5c31ca412"||
		promotion.SnapshotProvider.CandidateHandSHA256!="3d9b8255f50a5ea18aa3b2c1017b217ab6cc8cc12ab49847c5174640b738dc9d"||
		promotion.SnapshotProvider.HasOriginalGoDeclaration||!promotion.SnapshotProvider.NeedsIndependentLiveOwnerSnapshot{t.Fatalf("different actual ownership or ABI receipt: %+v",promotion)}
	remaining:=[]typedIROwnedArchiveLibraryOperation{}
	for _,row:=range library.Operations{if row.Declaration!=prior.ID{remaining=append(remaining,row)}}
	if len(remaining)!=12||!reflect.DeepEqual(remaining,promotion.UnchangedPriorDescriptorCustody){t.Fatal("different nonselected descriptor custody")}
	if !bytes.Equal(promotion.handSource,append(bytes.Replace(oldHand,removed,nil,1),handExt...))||
		bytes.Contains(promotion.handSource,[]byte("pub(crate) fn valid("))||
		bytes.Count(promotion.handSource,[]byte("c.core.valid()"))!=bytes.Count(oldHand,[]byte("c.core.valid()"))-1||
		!bytes.Equal(promotion.readerSource,lower.QualifiedReader){t.Fatal("different exact candidate hand removal or internal cursor guards")}
	output:=os.Getenv("RUSTY_GOPHER_ORIGINAL_VALID_PROMOTION_PROOF")
	if !filepath.IsAbs(output)||filepath.Clean(output)!=output{t.Fatal("missing canonical candidate-only source output")}
	if actual,err:=filepath.EvalSymlinks(filepath.Dir(output));err!=nil||actual!=filepath.Dir(output){t.Fatal("different candidate output parent")}
	if err:=os.Mkdir(output,0700);err!=nil{t.Fatal(err)}
	receipt,err:=json.MarshalIndent(promotion,"","  ");if err!=nil{t.Fatal(err)}
	files:=map[string][]byte{"promotion.json":append(receipt,'\n'),"generated_valid.rs":[]byte(promotion.Generated.Rust+promotion.CallerRust),
		"hand_operations.rs":promotion.handSource,"reader.rs":promotion.readerSource}
	for name,data:=range files{
		file,err:=os.OpenFile(filepath.Join(output,name),os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if err!=nil{t.Fatal(err)}
		if _,err=file.Write(data);err!=nil{file.Close();t.Fatal(err)}
		if err=file.Close();err!=nil{t.Fatal(err)}
	}
	t.Logf("actual original candidate-only prior v11 descriptor=%s generated ABI=%s independent snapshot ABI=%s generated source=%s caller boundary=%s hand source=%s reader source=%s unchanged prior descriptor custody=%d; no authored owner admission, no live execution",promotion.PriorSource.ABISHA256,promotion.Generated.GeneratedABI,promotion.SnapshotProvider.SnapshotABI,promotion.GeneratedSourceSHA256,promotion.CallerRustSHA256,promotion.SnapshotProvider.CandidateHandSHA256,promotion.SnapshotProvider.ReaderSHA256,len(remaining))
}
