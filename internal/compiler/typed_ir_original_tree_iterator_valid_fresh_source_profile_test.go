package compiler

import (
    "bytes"
    "crypto/sha1"
    "encoding/json"
    "fmt"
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
    gitResult:=func(args ...string)(string,error){
        cmd:=exec.Command("git",append([]string{"--no-replace-objects"},args...)...);cmd.Dir=root
        out,err:=cmd.CombinedOutput();if err!=nil{return "",fmt.Errorf("actual original source git %v: %s %w",args,out,err)}
        return strings.TrimSpace(string(out)),nil
    }
    const sourceCommand="cmd/rustygopher_source_author_valid/main.go"
    const selector="./cmd/rustygopher_source_author_valid"
    commandSource:="package main\n\nimport \"treedb.dev/readonly\"\n\nvar _ = readonly.Open\n\nfunc main() {}\n"
    publicCaller:=os.Getenv("RUSTY_GOPHER_ORIGINAL_DB_FACTORY_PUBLIC_CALLER")=="1"
    domainCaller:=os.Getenv("RUSTY_GOPHER_ORIGINAL_DOMAIN_SOURCE")=="1"
    if publicCaller&&domainCaller{t.Fatal("distinct source caller scope required")}
    if publicCaller{
        data,e:=os.ReadFile(filepath.Join("..","..","testdata/typed_ir/treedb_original_db_public_pair_component/native_public_probe.go"))
        if e!=nil||typedIRManualDigest(data)!=typedIRActualPublicCallerNativeSHA{t.Fatal("different exact tracked fresh source caller selector",e)}
        commandSource=string(data)
    }
    if domainCaller{
        data,e:=os.ReadFile(filepath.Join("..","..","testdata/typed_ir/treedb_original_domain_observer_component/native_domain_probe.go"))
        if e!=nil||typedIRManualDigest(data)!=typedIRActualOriginalDomainNativeSHA{t.Fatal("different exact tracked selected concrete Domain caller",e)}
        commandSource=string(data)
    }
    check:=func()error{
        for _,row:=range []struct{args []string;want string}{
            {[]string{"rev-parse","HEAD"},"2981ed978647a4c197912596e2581eec663cd9fd"},
            {[]string{"rev-parse","HEAD^{tree}"},"71db458e2a0bdf346cfcc62423a7fa4d40a7d608"},
            {[]string{"diff","--name-only","HEAD","--"},""},
            {[]string{"status","--porcelain","--untracked-files=all"},"?? "+sourceCommand},
            {[]string{"hash-object","readonly/readonly.go"},"8d2b6110f98e4edb55a2738f88da854d61927257"},
            {[]string{"hash-object","internal/tree/iterator.go"},"0daf56a8bc0835e5df32a244012a0c8a42bc054b"},
            {[]string{"hash-object","go.mod"},"01d10380cb96f256d108836a4a5dce102752068d"},
            {[]string{"hash-object","go.sum"},"fe7fef4db2959524b6e3cd89c721a31c540924ea"},
        }{
            got,err:=gitResult(row.args...);if err!=nil{return err}
            if got!=row.want{return fmt.Errorf("different pinned original source or unique neutral selector: git %v got %q want %q",row.args,got,row.want)}
        }
        if domainCaller{
            got,err:=gitResult("hash-object","internal/node/node.go")
            if err!=nil||got!="19d2e66ed14bf807759a152419c17c4abf7fd0e1"{return fmt.Errorf("different pinned original root class accessor: %v",err)}
        }
        file:=filepath.Join(root,sourceCommand)
        actual,err:=filepath.EvalSymlinks(file);if err!=nil||actual!=file{return fmt.Errorf("different exact neutral source selector: %v",err)}
        info,err:=os.Lstat(file);if err!=nil||!info.Mode().IsRegular(){return fmt.Errorf("nonregular neutral source selector: %v",err)}
        raw,err:=os.ReadFile(file);if err!=nil||string(raw)!=commandSource{return fmt.Errorf("different exact neutral source selector bytes: %v",err)}
        return nil
    }
    if err:=check();err!=nil{t.Fatal(err)}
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
    // Candidate files remain outside the always-uploaded output until
    // both final source custody checks succeed. This is an exclusive
    // sibling directory on the same filesystem as the final output.
    stage,err:=os.MkdirTemp(filepath.Dir(output),".original-valid-overlay-stage-");if err!=nil{t.Fatal(err)}
    defer os.RemoveAll(stage)
    if actual,err:=filepath.EvalSymlinks(stage);err!=nil||actual!=stage{t.Fatal("different canonical candidate staging directory",err)}
    write:=func(name string,data []byte){
        t.Helper();file,err:=os.OpenFile(filepath.Join(stage,name),os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if err!=nil{t.Fatal(err)}
        n,err:=file.Write(data);closeErr:=file.Close();if n!=len(data)||err!=nil||closeErr!=nil{t.Fatal("incomplete actual source proof",err,closeErr)}
    }
    emitJSON:=func(name string,value any){t.Helper();raw,err:=json.MarshalIndent(value,"","  ");if err!=nil{t.Fatal(err)};write(name,append(raw,'\n'))}
    type sourceRefusalReceipt struct{Stage,Detail string;Report *typedIROwnedV11AuthorReport}
    writeRefusal:=func(directory,stage string,report *typedIROwnedV11AuthorReport,cause error)error{
        raw,err:=json.MarshalIndent(sourceRefusalReceipt{stage,cause.Error(),report},"","  ");if err!=nil{return err}
        raw=append(raw,'\n')
        file,err:=os.OpenFile(filepath.Join(directory,"source-refusal.json"),os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if err!=nil{return err}
        count,err:=file.Write(raw);closeErr:=file.Close()
        if err!=nil||closeErr!=nil||count!=len(raw){return fmt.Errorf("incomplete source refusal metadata: %v %v",err,closeErr)}
        return nil
    }
    sourceFailure:=func(stage string,report *typedIROwnedV11AuthorReport,err error){
        t.Helper()
        if writeErr:=writeRefusal(output,stage,report,err);writeErr!=nil{t.Fatalf("retain actual source refusal %s: %v (original: %v)",stage,writeErr,err)}
        if stage!="final_checkout_custody"{if checkErr:=check();checkErr!=nil{t.Logf("additional original checkout custody refusal: %v",checkErr)}}
        t.Fatalf("actual fresh original source-only author refused at %s: %v",stage,err)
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
    if err!=nil{sourceFailure("checked_source_acquisition",nil,err)}
    if p==nil||p.Compiler==nil||p.archiveSource==nil||!p.archiveSource.ownedAuthor{t.Fatal("different actual source-author graph")}
    // Bind every actual selected local original parser byte slice to
    // the pinned Git tree, independently of index worktree flags.
    gitBlob:=func(raw []byte)string{
        h:=sha1.New()
        fmt.Fprintf(h,"blob %d%c",len(raw),byte(0));h.Write(raw)
        return fmt.Sprintf("%x",h.Sum(nil))
    }
    selectedFailure:=func(format string,args ...any){t.Helper();sourceFailure("selected_local_git_blob_custody",nil,fmt.Errorf(format,args...))}
    selectedSource,selectedLocal,mutatedControl:=0,0,0;seen:=map[string]bool{}
    for _,f:=range p.Files[1:]{
        if f.AST==nil||f.Source==nil||seen[f.Physical]{selectedFailure("different actual unique checked source file %s",f.Path)}
        seen[f.Physical]=true
        if f.Physical==filepath.Join(root,sourceCommand){
            if f.Path!=sourceCommand||string(f.Source)!=commandSource{selectedFailure("different actual checked neutral selector %s",f.Path)}
            selectedSource++;continue
        }
        if in(root,f.Physical){
            rel,err:=filepath.Rel(root,f.Physical)
            if err!=nil||f.Path!=filepath.ToSlash(rel){selectedFailure("different relative selected original source %s: %v",f.Physical,err)}
            tracked,err:=gitResult("ls-files","--error-unmatch","--",rel)
            if err!=nil||tracked!=rel{selectedFailure("untracked selected original source %s: %v",f.Physical,err)}
            actual,err:=filepath.EvalSymlinks(f.Physical);if err!=nil||actual!=f.Physical{selectedFailure("different physical selected original source %s: %v",f.Path,err)}
            info,err:=os.Lstat(f.Physical);if err!=nil||!info.Mode().IsRegular(){selectedFailure("nonregular selected original source %s: %v",f.Path,err)}
            expected,err:=gitResult("rev-parse","HEAD:"+filepath.ToSlash(rel))
            if err!=nil{selectedFailure("missing pinned original selected Git blob %s: %v",f.Path,err)}
            if got:=gitBlob(f.Source);got!=expected{selectedFailure("different pinned original selected parser bytes %s: got blob %s expected %s",f.Path,got,expected)}
            live,err:=os.ReadFile(f.Physical);if err!=nil||!bytes.Equal(live,f.Source){selectedFailure("different live selected original parser source %s: %v",f.Path,err)}
            selectedLocal++
            if f.Path=="internal/tree/iterator.go"{
                if len(f.Source)==0{t.Fatal("missing actual selected source byte mutation control")}
                altered:=append([]byte(nil),f.Source...);altered[0]^=1
                if gitBlob(altered)==expected{t.Fatal("accepted mutated captured source against pinned original tree")}
                mutatedControl++
            }
        }
    }
    if selectedSource!=1||selectedLocal==0||mutatedControl!=1{selectedFailure("different complete selected original parser custody: %d neutral, %d local, %d adjacent control",selectedSource,selectedLocal,mutatedControl)}
    if publicCaller{t.Logf("actual original selected local parser Git blobs matched %d; one exact fresh public caller source selector; authenticated archive external source policy unchanged",selectedLocal)}else if domainCaller{t.Logf("actual original selected local parser Git blobs matched %d; one exact selected concrete Domain observer selector; authenticated archive external source policy unchanged",selectedLocal)}else{t.Logf("actual original selected local parser Git blobs matched %d; one neutral source selector exact; authenticated archive external source policy unchanged",selectedLocal)}
    const selectedID="go.method/v1:treedb.dev/internal/tree#Iterator.Valid"
    profile,report,err:=typedIROwnedBoolObserverFreshProfileFor(p,intentRaw,library.Operations,selectedID,
        "generated_iterator_valid","Child","crate::hand_operations::valid_observations",lower)
    if err!=nil{sourceFailure("checked_source_author",report,err)}
    if profile==nil||profile.Candidate==nil||profile.AuthoredSourceSHA256!=library.ResourceManifestSHA256||len(profile.Rows)!=17||len(report.Operations)!=17||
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
    var priorKeyCopyReceipt,valueCopyReceipt []byte
    if os.Getenv("RUSTY_GOPHER_ORIGINAL_VALUE_COPY_CHECKED_SOURCE")=="1"{
        priorKeyCopyReceipt,valueCopyReceipt=typedIRCheckActualOriginalValueCopyMutableSource(t,p,intentRaw,profile,pinned(owned+"library-adapters.json","f8c90c3d76c2c91a54883c245f549c1285aba2baf1dc3c1a1c22fa7562aefc23"))
    }
    var factoryReceipt []byte
    var factorySummary []typedIRActualOriginalDBFactoryEvidence
    if os.Getenv("RUSTY_GOPHER_ORIGINAL_DB_FACTORY_PUBLIC_PROJECTION")=="1"&&os.Getenv("RUSTY_GOPHER_ORIGINAL_DB_FACTORY_CHECKED_SOURCE")!="1"{sourceFailure("checked_factory_projection_scope",report,fmt.Errorf("public projection requires exact checked factory source"))}
    if os.Getenv("RUSTY_GOPHER_ORIGINAL_DB_FACTORY_CHECKED_SOURCE")=="1"{
        factoryReceipt,err=typedIRActualOriginalDBFactorySource(p,profile,pinned(owned+"library-adapters.json","f8c90c3d76c2c91a54883c245f549c1285aba2baf1dc3c1a1c22fa7562aefc23"))
        if err!=nil{sourceFailure("checked_forwarded_factory_source",report,err)}
        factoryReceipt=append(append([]byte(nil),factoryReceipt...),'\n')
        if err=json.Unmarshal(factoryReceipt,&factorySummary);err!=nil||len(factorySummary)!=2{sourceFailure("checked_factory_receipt_framing",report,fmt.Errorf("different exact two factory receipt rows: %v",err))}
        for _,row:=range factorySummary{if row.Candidate==nil||row.Candidate.Factory==nil||row.Candidate.Factory.Inventory==nil||(os.Getenv("RUSTY_GOPHER_ORIGINAL_DB_FACTORY_PUBLIC_PROJECTION")=="1"&&row.Projection==nil){sourceFailure("checked_factory_receipt_framing",report,fmt.Errorf("missing actual framed factory source evidence"))}}
    }
    var publicCallerReceipt []byte
    if publicCaller{
        if os.Getenv("RUSTY_GOPHER_ORIGINAL_DB_FACTORY_CHECKED_SOURCE")!="1"||
            os.Getenv("RUSTY_GOPHER_ORIGINAL_DB_FACTORY_GENERATED_SOURCE")!="1"||
            os.Getenv("RUSTY_GOPHER_ORIGINAL_DB_FACTORY_PUBLIC_PROJECTION")!="1"||len(factorySummary)!=2{
            sourceFailure("checked_public_caller_scope",report,fmt.Errorf("exact checked factory, projection and generated private bodies required"))
        }
        publicCallerReceipt,err=typedIRActualOriginalPublicCallerSource(p,profile,pinned(owned+"library-adapters.json","f8c90c3d76c2c91a54883c245f549c1285aba2baf1dc3c1a1c22fa7562aefc23"),factorySummary)
        if err!=nil{sourceFailure("checked_public_caller",report,err)}
        publicCallerReceipt=append(append([]byte(nil),publicCallerReceipt...),'\n')
    }
    var domainReceipt []byte
    if domainCaller{
        if os.Getenv("RUSTY_GOPHER_ORIGINAL_DB_FACTORY_CHECKED_SOURCE")!="1"||
            os.Getenv("RUSTY_GOPHER_ORIGINAL_DB_FACTORY_GENERATED_SOURCE")!="1"||
            os.Getenv("RUSTY_GOPHER_ORIGINAL_DB_FACTORY_PUBLIC_PROJECTION")!="1"||len(factorySummary)!=2{
            sourceFailure("checked_domain_caller_scope",report,fmt.Errorf("exact checked factory, projection and generated private source required"))
        }
        domainReceipt,err=typedIRActualOriginalRetainedBoundsSource(p,profile,factorySummary)
        if err!=nil{sourceFailure("checked_domain_caller",report,err)}
        domainReceipt=append(append([]byte(nil),domainReceipt...),'\n')
    }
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
    // Independently recover the complete original eight hand-source
    // bytes from current tracked source, not historical archive members.
    const fixture="testdata/typed_ir/"
    const runtime="internal/compiler/runtime/"
    originalHand:=pinned(owned+"hand_operations.rs","729bd6142e1ecec4cc9585ea4e91781746cb0507735678facc14bed060e7e7ac")
    originalReader:=pinned(owned+"reader.rs","34927b9670b71e191c08cae96063860dba4e9d13ce9b55dc7dc7f73bb488b8a9")
    originalVlog:=pinned(fixture+"treedb_readonly_vlog_owned_read/vlog_read.rs","56b27e3092dc5bfd0d8f06824c185c1db39de71c1ba2ffea1f564368f2af3f71")
    currentVlog:=pinned(projected+"vlog_read.rs","05fd498359d174cd3f2d2fba3f45d5d6dceb1bf20288f6d0f3b3898157340a9b")
    inventory:=append(pinned(runtime+"go_native_local_inventory.rs","f7b22ba1119296fa431b136c628b93dca1662a9cda1411b2e8b6abdd2654b3b6"),
        pinned(runtime+"go_native_local_inventory_read.rs","7ca24a5c9ee6fafff5f4526b14eb94c82fe8d5e823e22458fc80a9255fc043d9")...)
    assets:=[]typedIROwnedObserverOverlayAsset{
        {Module:"hand_operations",Original:originalHand,Candidate:promotion.handSource,CandidateSHA256:"3d9b8255f50a5ea18aa3b2c1017b217ab6cc8cc12ab49847c5174640b738dc9d"},
        {Module:"reader",Original:originalReader,Candidate:promotion.readerSource,CandidateSHA256:"95b03f2ce25c453dfb27e84231ad77c0a91e823b02ef03e48e6b6cf7aae615a7"},
        {Module:"vlog_read",Original:originalVlog,Candidate:currentVlog,CandidateSHA256:"05fd498359d174cd3f2d2fba3f45d5d6dceb1bf20288f6d0f3b3898157340a9b"},
        {Module:"go_native_local_inventory",Original:inventory,Candidate:inventory,CandidateSHA256:"ddce459b8edfb6ee41828bed2c9c48b370a6cc86524d46bb90f6891d4156c40f"},
    }
    for _,row:=range []struct{module,file,sha string}{
        {"codec",fixture+"treedb_readonly_codec_dict0/codec.rs","15a2277e8537a34915a109bec97e27c6ab3991b9bd92aa014e2f771cf1c1c527"},
        {"leaf_read",fixture+"treedb_readonly_stored_leaf_read/leaf_read.rs","9f8456d00e5cf54c23610f31387c527fe74d52ca78f79136b71cb53c50271120"},
        {"root_read",fixture+"treedb_readonly_selected_root/root_read.rs","4c0e22db5c70b71a33d25033cf083a1cf36ae6091ca14d84382f440f4ef3fc9e"},
        {"root_v1",fixture+"treedb_readonly_public_bounded/root_v1.rs","874f0d340a9a60aa23e560934755a3cdd720866f644f0cf8fbb864e3184633c1"},
    }{
        data:=pinned(row.file,row.sha)
        assets=append(assets,typedIROwnedObserverOverlayAsset{Module:row.module,Original:data,Candidate:data,CandidateSHA256:row.sha})
    }
    cargoSHA:="9623497bc846da1b210925a985c812d76ff01dacf92a2b5750889652d5410e2d"
    cargoTemplate:=pinned(owned+"Cargo.library.toml",cargoSHA)
    replacement:=typedIROwnedObserverOverlayReplacement{Module:"vlog_read",OriginalSHA256:"56b27e3092dc5bfd0d8f06824c185c1db39de71c1ba2ffea1f564368f2af3f71",CandidateSHA256:"05fd498359d174cd3f2d2fba3f45d5d6dceb1bf20288f6d0f3b3898157340a9b"}
    overlay,err:=typedIROwnedObserverPhysicalOverlayFor(p,intentRaw,profile,assets,"reader",replacement,cargoTemplate,cargoSHA)
    if err!=nil{sourceFailure("physical_source_overlay",report,err)}
    const rustPath="src/go/internal/tree/iterator.rs"
    if overlay==nil||overlay.Declaration!=selectedID||overlay.GeneratedBody.Path!=rustPath||overlay.CallerBoundary.Path!=rustPath||
        overlay.OriginalDeclaration.Path!="internal/tree/iterator.go"||overlay.OriginalBody.Path!="internal/tree/iterator.go"||
        !reflect.DeepEqual(overlay.AuthorizedReplacement,replacement)||overlay.AuthoredSourceSHA256!=profile.AuthoredSourceSHA256||overlay.OriginalABI!=promotion.PriorSource.ABISHA256||overlay.GeneratedABI!=lower.ExpectedGeneratedABI||
        overlay.SnapshotABI!=lower.ExpectedSnapshotABI||!overlay.OriginalHandSourceBytesVerified||overlay.ExecutableOwnerAdmission||overlay.CargoLockAuthored||
        len(overlay.ActivationBlockers)!=4||len(overlay.Rows)!=17||len(overlay.Files)!=10||len(overlay.files)!=10{
        t.Fatal("different complete candidate-only source ownership/physical output")
    }
    generatedBytes:=overlay.files[rustPath]
    if overlay.GeneratedBody.Start<0||overlay.GeneratedBody.End>len(generatedBytes)||overlay.CallerBoundary.Start!=overlay.GeneratedBody.End||
        overlay.CallerBoundary.End!=len(generatedBytes)||
        string(generatedBytes[overlay.GeneratedBody.Start:overlay.GeneratedBody.End])!=promotion.Generated.Rust||
        string(generatedBytes[overlay.CallerBoundary.Start:overlay.CallerBoundary.End])!=promotion.CallerRust||
        !bytes.Equal(overlay.files["src/hand_operations.rs"],promotion.handSource)||
        !bytes.Equal(overlay.files["src/reader.rs"],promotion.readerSource)||
        !bytes.Equal(overlay.files["src/vlog_read.rs"],currentVlog)||!bytes.Equal(overlay.files["Cargo.library.template.toml"],cargoTemplate){
        t.Fatal("different exact generated original source/caller/hand source bytes")
    }
    for _,f:=range overlay.Files{if data:=overlay.files[f.Path];len(data)!=f.Bytes||typedIRManualDigest(data)!=f.SHA256{t.Fatal("different actual candidate output source custody")}}
    for _,row:=range []struct{label string;mutate func([]typedIROwnedObserverOverlayAsset)[]typedIROwnedObserverOverlayAsset}{
        {"missing hand asset",func(a []typedIROwnedObserverOverlayAsset)[]typedIROwnedObserverOverlayAsset{return a[:len(a)-1]}},
        {"duplicate hand asset",func(a []typedIROwnedObserverOverlayAsset)[]typedIROwnedObserverOverlayAsset{a[1]=a[0];return a}},
        {"altered original bytes",func(a []typedIROwnedObserverOverlayAsset)[]typedIROwnedObserverOverlayAsset{a[0].Original=append(append([]byte(nil),a[0].Original...),byte(' '));return a}},
        {"changed unchanged retained source and recomputed candidate digest",func(a []typedIROwnedObserverOverlayAsset)[]typedIROwnedObserverOverlayAsset{a[3].Candidate=append(append([]byte(nil),a[3].Candidate...),byte(' '));a[3].CandidateSHA256=typedIRManualDigest(a[3].Candidate);return a}},
        {"changed explicit replacement and recomputed candidate digest",func(a []typedIROwnedObserverOverlayAsset)[]typedIROwnedObserverOverlayAsset{a[2].Candidate=append(append([]byte(nil),a[2].Candidate...),byte(' '));a[2].CandidateSHA256=typedIRManualDigest(a[2].Candidate);return a}},
        {"candidate restores old hand bytes",func(a []typedIROwnedObserverOverlayAsset)[]typedIROwnedObserverOverlayAsset{a[0].Candidate=a[0].Original;a[0].CandidateSHA256=typedIRManualDigest(a[0].Candidate);return a}},
    }{
        if _,err:=typedIROwnedObserverPhysicalOverlayFor(p,intentRaw,profile,row.mutate(append([]typedIROwnedObserverOverlayAsset(nil),assets...)),"reader",replacement,cargoTemplate,cargoSHA);err==nil{
            t.Fatalf("accepted altered physical source ownership %s",row.label)
        }
    }
    emitJSON("physical-source-overlay.json",overlay)
    stagedReceipt,err:=os.ReadFile(filepath.Join(stage,"physical-source-overlay.json"));if err!=nil{sourceFailure("staged_candidate_receipt",report,err)}
    var receiptControl struct{AuthorizedReplacement typedIROwnedObserverOverlayReplacement}
    if err=json.Unmarshal(stagedReceipt,&receiptControl);err!=nil||!reflect.DeepEqual(receiptControl.AuthorizedReplacement,replacement){
        sourceFailure("staged_candidate_receipt",report,fmt.Errorf("different exact authorized replacement provenance in staged receipt: %v",err))
    }
    for _,f:=range overlay.Files{
        parent:=filepath.Dir(filepath.Join(stage,filepath.FromSlash(f.Path)))
        if err:=os.MkdirAll(parent,0700);err!=nil{t.Fatal(err)}
        if actual,err:=filepath.EvalSymlinks(parent);err!=nil||actual!=parent{t.Fatal("noncanonical physical source overlay output parent",err)}
        write(filepath.FromSlash(f.Path),overlay.files[f.Path])
        actual,err:=os.ReadFile(filepath.Join(stage,filepath.FromSlash(f.Path)))
        if err!=nil||!bytes.Equal(actual,overlay.files[f.Path]){t.Fatal("different physically written candidate source",f.Path,err)}
    }

    // Exercise exactly the refusal writer for both final custody stages
    // in isolated output directories, without changing the pinned source.
    for _,stage:=range []string{"final_source_snapshot","final_checkout_custody"}{
        folder:=t.TempDir();cause:=fmt.Errorf("synthetic refusal writer control for %s",stage)
        if err:=writeRefusal(folder,stage,report,cause);err!=nil{t.Fatal(err)}
        raw,err:=os.ReadFile(filepath.Join(folder,"source-refusal.json"));if err!=nil{t.Fatal(err)}
        entries,err:=os.ReadDir(folder);if err!=nil||len(entries)!=1||entries[0].Name()!="source-refusal.json"{t.Fatal("refusal output includes nonrefusal files",stage,err)}
        var refusal sourceRefusalReceipt
        if err=json.Unmarshal(raw,&refusal);err!=nil||refusal.Stage!=stage||refusal.Detail!=cause.Error()||
            refusal.Report==nil||refusal.Report.ManifestSHA256!=report.ManifestSHA256||len(refusal.Report.Operations)!=len(report.Operations){
            t.Fatal("different retained final custody source refusal writer control",stage,err)
        }
    }
    emitJSON("source-authored-candidate-profile.json",profile)
    // Preserve the exact independently hashed source-author bytes, not
    // a second caller-supplied digest string. Stage with the candidate and
    // publish only after both final source custody checks.
    authoredRaw,err:=json.MarshalIndent(profile.AuthoredSource,"","  ")
    if err!=nil{sourceFailure("staged_authored_manifest",report,err)}
    authoredRaw=append(authoredRaw,'\n')
    if typedIRManualDigest(authoredRaw)!=profile.AuthoredSourceSHA256||profile.AuthoredSourceSHA256!=library.ResourceManifestSHA256{
        sourceFailure("staged_authored_manifest",report,fmt.Errorf("different actual authored manifest bytes"))
    }
    write("source-authored-manifest.json",authoredRaw)
    stagedAuthored,err:=os.ReadFile(filepath.Join(stage,"source-authored-manifest.json"));if err!=nil{sourceFailure("staged_authored_manifest",report,err)}
    if !bytes.Equal(stagedAuthored,authoredRaw){sourceFailure("staged_authored_manifest",report,fmt.Errorf("different physical staged authored manifest bytes"))}
    if len(factoryReceipt)!=0{
        write("forwarded-factory-source.json",factoryReceipt)
        stagedFactory,stageErr:=os.ReadFile(filepath.Join(stage,"forwarded-factory-source.json"))
        if stageErr!=nil||!bytes.Equal(stagedFactory,factoryReceipt){sourceFailure("staged_forwarded_factory_receipt",report,fmt.Errorf("different exact physical factory receipt: %v",stageErr))}
    }
    if len(publicCallerReceipt)!=0{
        write("selected-public-caller-source.json",publicCallerReceipt)
        actual,e:=os.ReadFile(filepath.Join(stage,"selected-public-caller-source.json"))
        if e!=nil||!bytes.Equal(actual,publicCallerReceipt){sourceFailure("staged_public_caller_receipt",report,fmt.Errorf("different exact physical caller receipt: %v",e))}
    }
    if len(domainReceipt)!=0{
        write("selected-domain-observer-source.json",domainReceipt)
        actual,e:=os.ReadFile(filepath.Join(stage,"selected-domain-observer-source.json"))
        if e!=nil||!bytes.Equal(actual,domainReceipt){sourceFailure("staged_domain_observer_receipt",report,fmt.Errorf("different exact physical Domain source receipt: %v",e))}
    }
    if err=p.checkSourceSnapshot();err!=nil{sourceFailure("final_source_snapshot",report,err)}
    if err:=check();err!=nil{sourceFailure("final_checkout_custody",report,err)}
    // The output is still the initially empty exclusive refusal
    // directory, so removing it cannot discard any candidate file.
    // Atomic rename on the same parent publishes the fully checked set.
    if err:=os.Remove(output);err!=nil{sourceFailure("publish_candidate",report,err)}
    if err:=os.Rename(stage,output);err!=nil{
        if mkdirErr:=os.Mkdir(output,0700);mkdirErr!=nil{t.Fatalf("restore refusal output after candidate publication failed: %v %v",err,mkdirErr)}
        sourceFailure("publish_candidate",report,err)
    }
    if len(factoryReceipt)!=0{
        t.Logf("ACTUAL checked original DB forward/reverse exact published factory receipt SHA256=%s bytes=%d; independent guard/class/owner/error obligations remain; no active hand or app",typedIRManualDigest(factoryReceipt),len(factoryReceipt))
        for _,row:=range factorySummary{
            c:=row.Candidate
            t.Logf("ACTUAL checked original factory source=%s lower=%s public=%s selected=%s alternatives=%v",c.Declaration,c.ForwardedDeclaration,c.PublicInterface,c.Factory.SelectedConcrete,c.Factory.Inventory.ConcreteAlternatives)
            if row.Rendered!=nil{t.Logf("ACTUAL private generated factory source ABI=%s closed observation ABI=%s class observation ABI=%s selected hand lower ABI=%s candidate body SHA256=%s; no executable owner/interface/error admission",row.Rendered.GeneratedABI,row.Rendered.ClosedObservationABI,row.Rendered.ClassObservationABI,row.Rendered.SelectedLowerABI,typedIRManualDigest([]byte(row.Rendered.Rust)))}
            if row.Projection!=nil{r:=row.Projection;t.Logf("ACTUAL checked factory public projection source=%s ABI=%s public=%s methods=%d lower=%s methods=%d classes=%d; source-only, live class/public box/member effects/error/lifetime independently required",c.Declaration,r.ProjectionABI,r.Public.Nominal,len(r.Public.Members),r.Lower.Nominal,len(r.Lower.Members),len(r.Classes))}
        }
    }
    if len(publicCallerReceipt)!=0{
        t.Logf("ACTUAL checked selected public caller published receipt SHA256=%s bytes=%d; private selected only, no general public box or owner admission",typedIRManualDigest(publicCallerReceipt),len(publicCallerReceipt))
    }
    if len(domainReceipt)!=0{
        t.Logf("ACTUAL checked selected concrete wider-only Domain observer published receipt SHA256=%s bytes=%d; no original slice return, public member, owner or runtime authority",typedIRManualDigest(domainReceipt),len(domainReceipt))
    }
    if len(priorKeyCopyReceipt)!=0&&len(valueCopyReceipt)!=0{
        t.Logf("ACTUAL preserved original KeyCopy source-only receipt=%s (no original app or lower behavior executed)",priorKeyCopyReceipt)
        t.Logf("ACTUAL checked original ValueCopy source-only mutable lower receipt=%s (no original app or lower behavior executed)",valueCopyReceipt)
    }
    t.Logf("fresh actual original source author manifest=%s operations=17 historical hand descriptor ABI matches=13 retained nonactivated=16 selected Valid generated ABI=%s independent non-Go snapshot ABI=%s source-only; complete 8 original hand source bytes, physical generated original counterpart %s, 10 base output files; no active owner/Cargo.lock/ordinary archive/application",
        profile.AuthoredSourceSHA256,promotion.Generated.GeneratedABI,promotion.SnapshotProvider.SnapshotABI,rustPath)
}
