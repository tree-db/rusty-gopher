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

// Independently author the exact tracked source intent on the real checked
// original Go graph, not a prior generated archive or application. This
// uses the existing author-only source registry and stops if it refuses.
func TestTypedIRActualOriginalIteratorValidFreshSourceProfile(t *testing.T){
    input:=os.Getenv("RUSTY_GOPHER_ORIGINAL_VALID_FRESH_SOURCE")
    if input==""{return}
    root,err:=filepath.Abs(input);if err!=nil{t.Fatal(err)}
    if actual,err:=filepath.EvalSymlinks(root);err!=nil||actual!=root{t.Fatalf("noncanonical original source checkout %s: %v",root,err)}
    git:=func(args ...string)string{
        t.Helper();cmd:=exec.Command("git",append([]string{"--no-replace-objects"},args...)...);cmd.Dir=root
        out,err:=cmd.CombinedOutput();if err!=nil{t.Fatalf("actual original source git %v: %s %v",args,out,err)}
        return strings.TrimSpace(string(out))
    }
    const sourceCommand="cmd/rustygopher_source_author_valid/main.go"
    const selector="./cmd/rustygopher_source_author_valid"
    const commandSource="package main\n\nimport \"treedb.dev/readonly\"\n\nvar _ = readonly.Open\n\nfunc main() {}\n"
    check:=func(){
        t.Helper()
        if git("rev-parse","HEAD")!="2981ed978647a4c197912596e2581eec663cd9fd"||
            git("rev-parse","HEAD^{tree}")!="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"||
            git("diff","--name-only","HEAD","--")!=""||
            git("status","--porcelain","--untracked-files=all")!="?? "+sourceCommand||
            git("hash-object","readonly/readonly.go")!="8d2b6110f98e4edb55a2738f88da854d61927257"||
            git("hash-object","internal/tree/iterator.go")!="0daf56a8bc0835e5df32a244012a0c8a42bc054b"||
            git("hash-object","go.mod")!="01d10380cb96f256d108836a4a5dce102752068d"||
            git("hash-object","go.sum")!="fe7fef4db2959524b6e3cd89c721a31c540924ea"{t.Fatal("different pinned original source or unique neutral selector")}
        file:=filepath.Join(root,sourceCommand)
        actual,err:=filepath.EvalSymlinks(file);if err!=nil||actual!=file{t.Fatal("different exact neutral source selector",err)}
        info,err:=os.Lstat(file);if err!=nil||!info.Mode().IsRegular(){t.Fatal("nonregular neutral source selector",err)}
        raw,err:=os.ReadFile(file);if err!=nil||string(raw)!=commandSource{t.Fatal("different exact neutral source selector bytes",err)}
    }
    check()
    envRaw,err:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOAMD64","CGO_ENABLED","GOFLAGS","GOEXPERIMENT","GOMOD","GOWORK","GOENV","GOPROXY","GONOPROXY","GOSUMDB","GOVCS","GOCACHE")
    if err!=nil{t.Fatal(err)}
    var env map[string]string
    if err=json.Unmarshal(envRaw,&env);err!=nil{t.Fatal(err)}
    want:=map[string]string{"GOVERSION":"go1.26.3","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOFLAGS":"","GOEXPERIMENT":"","GOMOD":filepath.Join(root,"go.mod"),"GOWORK":"off","GOENV":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off"}
    for k,v:=range want{if env[k]!=v{t.Fatalf("different actual Go selection %s=%q expected %q",k,env[k],v)}}
    cache:=env["GOCACHE"]
    if actual,err:=filepath.EvalSymlinks(cache);err!=nil||actual!=cache||!filepath.IsAbs(cache){t.Fatal("different actual canonical Go export cache",err)}

    output:=os.Getenv("RUSTY_GOPHER_ORIGINAL_VALID_FRESH_PROOF")
    if !filepath.IsAbs(output)||filepath.Clean(output)!=output{t.Fatal("missing canonical fresh source-only output")}
    if actual,err:=filepath.EvalSymlinks(filepath.Dir(output));err!=nil||actual!=filepath.Dir(output){t.Fatal("different fresh output parent")}
    if err:=os.Mkdir(output,0700);err!=nil{t.Fatal(err)}
    write:=func(name string,data []byte){
        t.Helper();file,err:=os.OpenFile(filepath.Join(output,name),os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if err!=nil{t.Fatal(err)}
        n,err:=file.Write(data);closeErr:=file.Close();if n!=len(data)||err!=nil||closeErr!=nil{t.Fatal("incomplete actual source proof",err,closeErr)}
    }
    emitJSON:=func(name string,value any){t.Helper();raw,err:=json.MarshalIndent(value,"","  ");if err!=nil{t.Fatal(err)};write(name,append(raw,'\n'))}
    sourceFailure:=func(report *typedIROwnedV11AuthorReport,err error){
        t.Helper()
        emitJSON("source-refusal.json",struct{Stage,Detail string;Report *typedIROwnedV11AuthorReport}{"fresh_checked_source_author",err.Error(),report})
        check()
        t.Fatalf("actual fresh original source-only author refused: %v",err)
    }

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

    intentRaw:=pinned(owned+"intent.json","b793e8d54d9d0a61a6616c9d947b20446ac0edbdf52c842d845da176ea62f946")
    var intent typedIROwnedV11Manifest
    if err=json.Unmarshal(intentRaw,&intent);err!=nil{t.Fatal(err)}
    if intent.Schema!=typedIROwnedV11Schema||intent.SourcePolicy!=typedIROwnedV11SourcePolicy||
        intent.Resource.Package!="treedb.dev/readonly"||intent.Resource.Type!="DB"||
        intent.Child.Package!="treedb.dev/internal/tree"||intent.Child.Type!="Iterator"||
        len(intent.Adapters)!=17||len(intent.HandAssets)!=8||len(intent.ErrorRoots)!=1{t.Fatal("different exact tracked unauthored source intent")}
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

    p,err:=loadTypedIROwnedArchiveAuthor(root,selector)
    if err!=nil{sourceFailure(nil,err)}
    if p==nil||p.Compiler==nil||p.archiveSource==nil||!p.archiveSource.ownedAuthor{t.Fatal("different actual source-author graph")}
    selectedSource:=0;seen:=map[string]bool{}
    for _,f:=range p.Files[1:]{
        if f.AST==nil||f.Source==nil||seen[f.Physical]{t.Fatal("different actual unique checked source file",f.Path)}
        seen[f.Physical]=true
        if f.Physical==filepath.Join(root,sourceCommand){
            if f.Path!=sourceCommand||string(f.Source)!=commandSource{t.Fatal("different actual checked neutral selector")}
            selectedSource++;continue
        }
        if in(root,f.Physical){
            rel,err:=filepath.Rel(root,f.Physical);if err!=nil||git("ls-files","--error-unmatch","--",rel)!=rel{t.Fatal("untracked selected original source",f.Physical,err)}
        }
    }
    if selectedSource!=1{t.Fatal("missing unique actual checked neutral selector")}
    const selectedID="go.method/v1:treedb.dev/internal/tree#Iterator.Valid"
    profile,report,err:=typedIROwnedBoolObserverFreshProfileFor(p,intentRaw,library.Operations,selectedID,
        "generated_iterator_valid","Child","crate::hand_operations::valid_observations",lower)
    if err!=nil{sourceFailure(report,err)}
    if profile==nil||profile.Candidate==nil||len(profile.Rows)!=17||len(report.Operations)!=17||
        profile.CompleteHandAssetVerification||profile.ExecutableOwnerAdmission{t.Fatal("different actual fresh source-only ownership profile")}
    promotion:=profile.Candidate
    if !promotion.PriorAuthoredIntent||promotion.PriorSource.ABISHA256!="16a8c9fff26d13865e341647dc24549660047c15ba9ba875f63639374685180f"||
        promotion.PriorNominal.TypeSHA256!="4a38e96cfb890c62aec72b8588b48f1a208900130284484b990ea19f76bb4435"||
        promotion.Generated.Declaration!=selectedID||promotion.Generated.BoolField!="valid"||promotion.Generated.ErrorField!="err"||
        promotion.Generated.BoolOrdinal!=11||promotion.Generated.ErrorOrdinal!=12||!promotion.Generated.NeedsIndependentLiveOwnerSnapshot||
        typedIRManualDigest([]byte(promotion.Generated.Rust))!="a16f54163bcefb7782514c5bc5d1948e13f185acd54ec04ffa0937f5c31ca412"||
        promotion.SnapshotProvider.CandidateHandSHA256!="3d9b8255f50a5ea18aa3b2c1017b217ab6cc8cc12ab49847c5174640b738dc9d"||
        promotion.SnapshotProvider.HasOriginalGoDeclaration||!promotion.SnapshotProvider.NeedsIndependentLiveOwnerSnapshot||
        !bytes.Equal(promotion.handSource,append(bytes.Replace(oldHand,removed,nil,1),handExt...))||
        bytes.Contains(promotion.handSource,[]byte("pub(crate) fn valid("))||
        bytes.Count(promotion.handSource,[]byte("c.core.valid()"))!=bytes.Count(oldHand,[]byte("c.core.valid()"))-1||
        !bytes.Equal(promotion.readerSource,lower.QualifiedReader){t.Fatal("different source-authored selected generated original/hand snapshot custody")}

    retained,generated,priorHand,priorGenerated:=0,0,0,0
    for j,row:=range profile.Rows{
        if row.Active||!reflect.DeepEqual(row.Source,profile.AuthoredSource.Adapters[j]){t.Fatal("different retained source/activation profile")}
        if row.Source.Hand==""{priorGenerated++}else{priorHand++}
        if row.Source.ID==selectedID{
            generated++;if row.Disposition!="generated_candidate_nonactivated"||row.CandidateGeneratedABI!=lower.ExpectedGeneratedABI||
                row.IndependentSnapshotABI!=lower.ExpectedSnapshotABI{t.Fatal("different selected generated candidate ownership")}
        }else{
            retained++;if row.Disposition!="retained_source_only_nonactivated"||row.CandidateGeneratedABI!=""||row.IndependentSnapshotABI!=""{t.Fatal("different unchanged retained source row")}
        }
    }
    if retained!=16||generated!=1||priorHand!=13||priorGenerated!=4{t.Fatal("different exact checked 17-row profile")}
    // Same source transaction, altered receipts cannot silently drop or
    // reclassify retained rows or claim an active hand/generated dual role.
    validate:=func(label string,mutate func(*typedIROwnedV11Manifest,*typedIROwnedV11AuthorReport,*typedIROwnedBoolObserverPromotion)){
        t.Helper()
        var authored typedIROwnedV11Manifest
        raw,err:=json.Marshal(profile.AuthoredSource);if err!=nil{t.Fatal(err)}
        if err=json.Unmarshal(raw,&authored);err!=nil{t.Fatal(err)}
        observation:=*report
        observation.Operations=append([]typedIROwnedV11OperationObservation(nil),report.Operations...)
        candidate:=*promotion
        candidate.UnchangedPriorDescriptorCustody=append([]typedIROwnedArchiveLibraryOperation(nil),promotion.UnchangedPriorDescriptorCustody...)
        mutate(&authored,&observation,&candidate)
        raw,err=json.MarshalIndent(authored,"","  ");if err!=nil{t.Fatal(err)}
        observation.ManifestSHA256=typedIRManualDigest(append(raw,'\n'))
        if _,err=typedIROwnedBoolObserverFreshProfileRows(intent,authored,&observation,&candidate);err==nil{t.Fatalf("accepted altered source-only profile %s",label)}
    }
    validate("missing retained row",func(a *typedIROwnedV11Manifest,r *typedIROwnedV11AuthorReport,_ *typedIROwnedBoolObserverPromotion){
        a.Adapters=a.Adapters[:len(a.Adapters)-1];r.Operations=r.Operations[:len(r.Operations)-1]
    })
    validate("duplicate retained row",func(a *typedIROwnedV11Manifest,r *typedIROwnedV11AuthorReport,_ *typedIROwnedBoolObserverPromotion){
        a.Adapters[1]=a.Adapters[0];r.Operations[1]=r.Operations[0]
    })
    validate("changed retained source ABI",func(a *typedIROwnedV11Manifest,r *typedIROwnedV11AuthorReport,_ *typedIROwnedBoolObserverPromotion){
        a.Adapters[1].ABISHA256=strings.Repeat("a",64);r.Operations[1].ABISHA256=a.Adapters[1].ABISHA256
    })
    validate("conflicting original hand and generated ownership",func(_ *typedIROwnedV11Manifest,_ *typedIROwnedV11AuthorReport,c *typedIROwnedBoolObserverPromotion){c.OldOriginalHandExecutable=true})
    validate("conflated original generated and snapshot ABI",func(_ *typedIROwnedV11Manifest,_ *typedIROwnedV11AuthorReport,c *typedIROwnedBoolObserverPromotion){c.SnapshotProvider.SnapshotABI=c.Generated.GeneratedABI})
    if err=p.checkSourceSnapshot();err!=nil{t.Fatalf("changed actual fresh checked source author snapshot: %v",err)}
    check()
    emitJSON("source-authored-candidate-profile.json",profile)
    write("generated_valid.rs",[]byte(promotion.Generated.Rust+promotion.CallerRust))
    write("hand_operations.rs",promotion.handSource)
    write("reader.rs",promotion.readerSource)
    t.Logf("fresh actual original source author manifest=%s operations=17 historical hand descriptor ABI matches=13 retained nonactivated=16 selected Valid generated ABI=%s independent non-Go snapshot ABI=%s source-only; no full asset check, no owner/ordinary archive activation or application execution",
        profile.AuthoredSourceSHA256,promotion.Generated.GeneratedABI,promotion.SnapshotProvider.SnapshotABI)
}
