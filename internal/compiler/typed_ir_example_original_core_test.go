package compiler

// Ordinary Core-discovered end-to-end qualification of one actual
// complete upstream source tree. No new public compiler profile.
import (
    "bufio"
    "bytes"
    "crypto/sha1"
    "crypto/sha256"
    "encoding/base64"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "reflect"
    "runtime"
    "sort"
    "strings"
    "testing"
)

const typedIRCacheOriginalPackage="github.com/zyedidia/generic/cache"
const typedIRCacheOriginalTape="each 0\neach 42\nsize 2\ncapacity 3\nevict 42\nevict 0\nevict 1\neach 2\n"

func typedIRExampleCoreSHA(raw []byte)string{return fmt.Sprintf("%x",sha256.Sum256(raw))}
func typedIRExampleCoreRead(t *testing.T,path string)[]byte{
    t.Helper()
    st,err:=os.Lstat(path)
    if err!=nil||!st.Mode().IsRegular(){t.Fatal("missing exact regular private original fixture/output",path,err)}
    raw,err:=os.ReadFile(path);if err!=nil||int64(len(raw))!=st.Size(){t.Fatal("different actual file",path,err)}
    return raw
}
func typedIRExampleCoreTree(t *testing.T,root string)map[string][]byte{
    t.Helper()
    physical,err:=filepath.EvalSymlinks(root)
    if err!=nil||physical!=root{t.Fatal("different canonical source/output root",root,err)}
    out:=map[string][]byte{}
    err=filepath.WalkDir(root,func(path string,d os.DirEntry,err error)error{
        if err!=nil{return err}
        if d.Type()&os.ModeSymlink!=0{return fmt.Errorf("symlink in private original Example tree")}
        if d.IsDir(){return nil}
        rel,err:=filepath.Rel(root,path);if err!=nil||!filepath.IsLocal(rel){return fmt.Errorf("different actual tree path")}
        out[filepath.ToSlash(rel)]=typedIRExampleCoreRead(t,path)
        return nil
    });if err!=nil{t.Fatal(err)}
    return out
}
func typedIRExampleCoreGitObject(kind string,raw []byte)[]byte{
    h:=sha1.New()
    fmt.Fprintf(h,"%s %d\x00",kind,len(raw))
    h.Write(raw)
    return h.Sum(nil)
}
type typedIRExampleCoreGitTree struct{
    leaves map[string][]byte
    children map[string]*typedIRExampleCoreGitTree
}
func typedIRExampleCoreTreeNode()*typedIRExampleCoreGitTree{
    return &typedIRExampleCoreGitTree{map[string][]byte{},map[string]*typedIRExampleCoreGitTree{}}
}
func(n *typedIRExampleCoreGitTree) hash()[]byte{
    // Git sorts directory names with a trailing slash for comparison,
    // serializes their mode 40000 and writes the exact binary SHA.
    type row struct{sort,mode,name string; hash []byte}
    var rows []row
    for name,raw:=range n.leaves{rows=append(rows,row{name,"100644",name,typedIRExampleCoreGitObject("blob",raw)})}
    for name,child:=range n.children{rows=append(rows,row{name+"/","40000",name,child.hash()})}
    sort.Slice(rows,func(i,j int)bool{return rows[i].sort<rows[j].sort})
    var raw bytes.Buffer
    for _,r:=range rows{fmt.Fprintf(&raw,"%s %s\x00",r.mode,r.name);raw.Write(r.hash)}
    return typedIRExampleCoreGitObject("tree",raw.Bytes())
}
func typedIRExampleCoreOriginal(t *testing.T)(string,map[string][]byte){
    t.Helper()
    path,err:=filepath.Abs(filepath.Join("..","..","upstream","zyedidia-generic-fa8e326"))
    if err!=nil{t.Fatal(err)}
    ledger:=typedIRExampleCoreRead(t,filepath.Join("testdata","zyedidia-cache-list-fa8e326-tree.json"))
    if len(ledger)!=6659||typedIRExampleCoreSHA(ledger)!="912abd7d0a200c74730132b6e9a5f188de9c45df2806801050760835aa9776e0"{
        t.Fatal("different exact original upstream tree ledger")
    }
    var record struct{Commit,Tree string;Members map[string][]json.RawMessage}
    if err:=json.Unmarshal(ledger,&record);err!=nil{t.Fatal(err)}
    if record.Commit!="fa8e3265198be8ef21f42badd2a087cb042f82f9"||record.Tree!="ed26913c3cedf3869c0bc92ba3e4ac9ee5fe1590"||len(record.Members)!=76{
        t.Fatal("different exact original upstream revision/tree roster")
    }
    raw:=typedIRExampleCoreTree(t,path)
    if len(raw)!=76{t.Fatal("different complete original upstream files")}
    all:=typedIRExampleCoreTreeNode()
    var names []string
    total:=0
    for name,member:=range record.Members{
        if !filepath.IsLocal(name)||filepath.ToSlash(filepath.Clean(name))!=name||len(member)!=3{t.Fatal("invalid pinned source path",name)}
        var mode,oid string;var size int
        if err:=json.Unmarshal(member[0],&mode);err!=nil{t.Fatal(err)}
        if err:=json.Unmarshal(member[1],&size);err!=nil{t.Fatal(err)}
        if err:=json.Unmarshal(member[2],&oid);err!=nil{t.Fatal(err)}
        data,ok:=raw[name]
        if !ok||mode!="100644"||size!=len(data)||hex.EncodeToString(typedIRExampleCoreGitObject("blob",data))!=oid{
            t.Fatal("different exact original source member",name)
        }
        total+=len(data);names=append(names,name)
        parts:=strings.Split(name,"/");n:=all
        for _,part:=range parts[:len(parts)-1]{
            if n.children[part]==nil{n.children[part]=typedIRExampleCoreTreeNode()}
            n=n.children[part]
        }
        n.leaves[parts[len(parts)-1]]=data
    }
    if total!=239797||hex.EncodeToString(all.hash())!=record.Tree{t.Fatal("different independently reconstructed full Git source tree")}
    // Hash1-style hash of all relative Git leaves. It is not an
    // authenticated module zip/checksum-db claim for this main module.
    sort.Strings(names);h:=sha256.New()
    for _,name:=range names{fmt.Fprintf(h,"%s  %s\n",typedIRExampleCoreSHA(raw[name]),name)}
    if "h1:"+base64.StdEncoding.EncodeToString(h.Sum(nil))!="h1:SZkFWftwpW+/y2QivX0Uf31he8i6/ht8tq5DnM7UNOg="{
        t.Fatal("different complete relative source tree content hash")
    }
    donor:=raw["cache/cache_test.go"]
    if len(donor)!=679||typedIRExampleCoreSHA(donor)!="c560ef2972806b3c663f7706c6d3d8ffafbd8cea0bf687dcda4b584842f13101"||
        len(typedIRCacheOriginalTape)!=65||typedIRExampleCoreSHA([]byte(typedIRCacheOriginalTape))!="7c375bf18cb6bd50926164c430940513d21b49597aa5c8a096e5d904710efa6b"{
        t.Fatal("different actual original Example source/expected bytes")
    }
    marker:=[]byte("\t// Output:\n")
    if bytes.Count(donor,marker)!=1{t.Fatal("different original Example output comment")}
    lines:=bytes.Split(bytes.SplitN(donor,marker,2)[1],[]byte("\n"))
    if len(lines)!=10||string(lines[8])!="}"||len(lines[9])!=0{t.Fatal("different actual original Example output rows")}
    var output bytes.Buffer
    for _,line:=range lines[:8]{
        if !bytes.HasPrefix(line,[]byte("\t// ")){t.Fatal("different original output prefix")}
        output.Write(bytes.TrimPrefix(line,[]byte("\t// ")));output.WriteByte('\n')
    }
    if output.String()!=typedIRCacheOriginalTape{t.Fatal("different extracted original output")}
    return path,raw
}
func typedIRExampleCoreRequireTree(t *testing.T,root string,expected map[string][]byte){
    t.Helper()
    if got:=typedIRExampleCoreTree(t,root);!reflect.DeepEqual(got,expected){t.Fatal("changed complete source/output custody",root)}
}
func typedIRExampleCoreRun(t *testing.T,dir string,env []string,want int,args ...string)([]byte,[]byte){
    t.Helper()
    stdout,stderr,err:=typedIRNeutralFragmentTool(t,dir,env,args...)
    actual:=0
    if e,ok:=err.(*exec.ExitError);ok{actual=e.ExitCode()}else if err!=nil{actual=-1}
    if actual!=want{t.Fatalf("actual private Example command %q exit %d wanted %d: %v\nstdout=%s\nstderr=%s",args,actual,want,err,stdout,stderr)}
    return stdout,stderr
}
func typedIRExampleCoreNativeRoot(t *testing.T,raw []byte,pkg,root string,success bool){
    t.Helper()
    type event struct{Action,Test string}
    var seen []event
    scanner:=bufio.NewScanner(bytes.NewReader(raw))
    for scanner.Scan(){
        var row struct{Action,Package,Test string}
        if err:=json.Unmarshal(scanner.Bytes(),&row);err!=nil{t.Fatal(err)}
        if row.Package!=pkg||(row.Test!=""&&row.Test!=root){t.Fatal("unexpected actual native Package/root",row)}
        switch row.Action{
        case "start","output":
        case "run","pass","fail":
            seen=append(seen,event{row.Action,row.Test})
        default:t.Fatal("unexpected native original Example event",row)
        }
    }
    if err:=scanner.Err();err!=nil{t.Fatal(err)}
    terminal:="pass";if !success{terminal="fail"}
    want:=[]event{{"run",root},{terminal,root},{terminal,""}}
    if !reflect.DeepEqual(seen,want){t.Fatal("different actual native Example event timeline",seen,want)}
}
const typedIRCacheOriginalNativeObserver=`package cache_test
import ("os"; "testing")
// Authored observer on a separate native-only full copy. The real
// original Example declaration/body is never edited or substituted.
func TestRustyGopherObserveOriginalCacheExample(t *testing.T){
    path:=os.Getenv("RG_CACHE_NATIVE_PRETRIM")
    if path==""{t.Fatal("missing fresh private capture")}
    f,e:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
    if e!=nil{t.Fatal(e)}
    old:=os.Stdout;os.Stdout=f
    defer func(){os.Stdout=old;if e:=f.Close();e!=nil{t.Error(e)}}()
    Example()
}
`

type typedIRExampleCoreRustTools struct{
    cargo string
    compileEnv,exitEnv []string
}
func typedIRExampleCoreRust(t *testing.T,work string)typedIRExampleCoreRustTools{
    t.Helper()
    need:=func(name string)string{
        path,err:=exec.LookPath(name);if err!=nil{t.Fatalf("missing required hosted Rust tool %s: %v",name,err)}
        actual,err:=filepath.EvalSymlinks(path);if err!=nil||!filepath.IsAbs(actual){t.Fatal("different actual required tool",name,err)}
        return actual
    }
    rustup:=need("rustup")
    const pinned="1.93.1-x86_64-unknown-linux-gnu"
    list,_:=typedIRExampleCoreRun(t,work,os.Environ(),0,rustup,"toolchain","list")
    found:=false
    for _,line:=range strings.Split(string(list),"\n"){fields:=strings.Fields(line);if len(fields)>0&&fields[0]==pinned{found=true}}
    if !found{t.Fatal("required actual hosted pinned Rust toolchain absent")}
    selectTool:=func(name string)string{
        raw,_:=typedIRExampleCoreRun(t,work,os.Environ(),0,rustup,"which","--toolchain",pinned,name)
        path,err:=filepath.EvalSymlinks(strings.TrimSpace(string(raw)))
        if err!=nil||!filepath.IsAbs(path){t.Fatal("different actual pinned Rust tool",name,err)}
        return path
    }
    rustc,cargo:=selectTool("rustc"),selectTool("cargo")
    links,empty,home,cargoHome,tmp:=filepath.Join(work,"linkers"),filepath.Join(work,"empty-path"),
        filepath.Join(work,"home"),filepath.Join(work,"cargo-home"),filepath.Join(work,"tmp")
    for _,path:=range []string{links,empty,home,cargoHome,tmp}{if err:=os.Mkdir(path,0700);err!=nil{t.Fatal(err)}}
    for _,name:=range []string{"cc","gcc","ld","as","ar","ranlib","strip","objcopy"}{if err:=os.Symlink(need(name),filepath.Join(links,name));err!=nil{t.Fatal(err)}}
    path:=filepath.Dir(cargo)+string(os.PathListSeparator)+links
    for _,dir:=range append(filepath.SplitList(path),empty){if _,err:=os.Lstat(filepath.Join(dir,"go"));!os.IsNotExist(err){t.Fatal("Go in isolated Rust PATH",dir,err)}}
    compileEnv:=[]string{"PATH="+path,"HOME="+home,"CARGO_HOME="+cargoHome,"TMPDIR="+tmp,"RUSTC="+rustc,
        "CARGO_NET_OFFLINE=true","CARGO_INCREMENTAL=0","CARGO_BUILD_JOBS=1","LC_ALL=C","LANG=C"}
    version,_:=typedIRExampleCoreRun(t,work,compileEnv,0,rustc,"-vV")
    if !bytes.Contains(version,[]byte("release: 1.93.1\n"))||!bytes.Contains(version,[]byte("host: x86_64-unknown-linux-gnu\n")){
        t.Fatal("different actual pinned Rust profile",string(version))
    }
    return typedIRExampleCoreRustTools{cargo,compileEnv,[]string{"PATH="+empty,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","LANG=C"}}
}
type typedIRExampleCoreReceipt struct{
    Schema,Package,Go,Name string
    ExpectedSHA256 string `json:"expected_output_sha256"`
    Symbol IRSymbolID
    PrintSites int `json:"print_sites"`
}
func typedIRExampleCoreCargoScope(t *testing.T,generated string){
    t.Helper()
    // Exact dependency-free private manifest and lock emitted by the
    // authorized Example branch, not Cargo metadata inferred afterwards.
    const manifest = "[package]\nname = \"go2rust-output\"\nversion = \"0.0.0\"\nedition = \"2021\"\npublish = false\nautotests = false\n\n[[test]]\nname = \"original_go_example\"\npath = \"src/go_example_main.rs\"\nharness = false\n"
    const lock = "# Generated by go2rust.\nversion = 4\n\n[[package]]\nname = \"go2rust-output\"\nversion = \"0.0.0\"\n"
    if !bytes.Equal(typedIRExampleCoreRead(t,filepath.Join(generated,"Cargo.toml")),[]byte(manifest))||
        !bytes.Equal(typedIRExampleCoreRead(t,filepath.Join(generated,"Cargo.lock")),[]byte(lock)){
        t.Fatal("different exact dependency-free original Example manifest or lock")
    }
    for dir:=generated;;dir=filepath.Dir(dir){
        if dir!=generated{
            if _,err:=os.Lstat(filepath.Join(dir,"Cargo.toml"));!os.IsNotExist(err){t.Fatal("unexpected ancestor Cargo manifest",dir,err)}
        }
        for _,name:=range []string{"config","config.toml"}{if _,err:=os.Lstat(filepath.Join(dir,".cargo",name));!os.IsNotExist(err){t.Fatal("unexpected ancestor Cargo config",dir,err)}}
        if filepath.Dir(dir)==dir{break}
    }
}
func typedIRExampleCoreBuildRun(t *testing.T,tools typedIRExampleCoreRustTools,work,generated,source,mode string,root typedIRExampleCoreReceipt,rawWant []byte,success bool){
    t.Helper()
    typedIRExampleCoreCargoScope(t,generated)
    snapshot:=typedIRExampleCoreTree(t,generated)
    target:=filepath.Join(work,"target-"+mode)
    args:=[]string{tools.cargo,"test","--no-run","--locked","--offline","--test","original_go_example","--message-format=json","--target-dir",target}
    if mode=="release"{args=append(args,"--release")}
    stdout,buildErr:=typedIRExampleCoreRun(t,generated,tools.compileEnv,0,args...)
    t.Logf("actual private %s Cargo stderr SHA=%s",mode,typedIRExampleCoreSHA(buildErr))
    harness:=filepath.Join(generated,"src","go_example_main.rs")
    executable:="";finished:=0
    scanner:=bufio.NewScanner(bytes.NewReader(stdout));scanner.Buffer(make([]byte,4096),2<<20)
    for scanner.Scan(){
        var row struct{
            Reason string;Manifest string `json:"manifest_path"`;Executable string;Success *bool
            Target struct{Name string;Kind []string;Source string `json:"src_path"`}
        }
        if err:=json.Unmarshal(scanner.Bytes(),&row);err!=nil{t.Fatal(err)}
        if row.Reason=="build-finished"{if row.Success==nil||!*row.Success{t.Fatal("actual Cargo did not finish")};finished++;continue}
        if row.Reason!="compiler-artifact"||row.Target.Name!="original_go_example"||row.Executable==""{continue}
        if len(row.Target.Kind)!=1||row.Target.Kind[0]!="test"||row.Target.Source!=harness||
            row.Manifest!=filepath.Join(generated,"Cargo.toml")||!filepath.IsAbs(row.Executable)||
            filepath.Dir(row.Executable)!=filepath.Join(target,mode,"deps")||executable!=""{t.Fatal("different actual original Example executable",row)}
        executable=row.Executable
    }
    if err:=scanner.Err();err!=nil{t.Fatal(err)}
    if executable==""||finished!=1{t.Fatal("missing actual original Example Cargo artifact",mode)}
    if actual,err:=filepath.EvalSymlinks(executable);err!=nil||actual!=executable{t.Fatal("different actual physical original Example executable",err)}
    binarySHA:=typedIRNeutralFragmentBinary(t,executable)
    dep:=typedIRExampleCoreRead(t,executable+".d")
    paths,err:=typedIRBitsDepInfoSelectedPrerequisites(dep,generated,executable)
    if err!=nil{t.Fatal(err)}
    // All AND only the generated Rust source files in the selected
    // binary's own dep-info rule, including no external or duplicate leaf.
    expected:=map[string]bool{}
    for name:=range snapshot{
        if strings.HasSuffix(name,".rs"){
            if !strings.HasPrefix(name,"src/"){t.Fatal("unexpected generated Rust source location",mode,name)}
            expected[filepath.Join(generated,filepath.FromSlash(name))]=true
        }
    }
    if len(expected)==0{t.Fatal("missing actual generated Rust source files",mode)}
    for _,path:=range paths{
        if !expected[path]{t.Fatal("unexpected or duplicate actual generated source dependency",mode,path)}
        delete(expected,path)
    }
    if len(expected)!=0{t.Fatal("missing exact actual generated source dependencies",mode,expected)}
    rawPath,completion:=filepath.Join(work,mode+".raw"),filepath.Join(work,mode+".completion.json")
    env:=append(append([]string(nil),tools.exitEnv...),"GO2RUST_PRIVATE_EXAMPLE_PRETRIM="+rawPath,"GO2RUST_PRIVATE_EXAMPLE_COMPLETION="+completion)
    status:=0;if !success{status=101}
    got,errout:=typedIRExampleCoreRun(t,source,env,status,executable)
    raw:=typedIRExampleCoreRead(t,rawPath)
    if len(got)!=0||!bytes.Equal(raw,rawWant){t.Fatal("actual raw Example stdout capture differs",mode,string(raw))}
    if success{
        if len(errout)!=0{t.Fatal("unexpected actual successful Example stderr",string(errout))}
        var result struct{
            Schema string
            Package string `json:"package_hex"`
            Source string `json:"source_hex"`
            Name string `json:"name_hex"`
            Symbol IRSymbolID
            RawBytes int `json:"raw_bytes"`
            Completed *bool
        }
        got:=typedIRExampleCoreRead(t,completion)
        if err:=json.Unmarshal(got,&result);err!=nil{t.Fatal(err)}
        if result.Schema!="go2rust-private-original-example-runtime/v1"||
            result.Package!=hex.EncodeToString([]byte(root.Package))||result.Source!=hex.EncodeToString([]byte(root.Go))||
            result.Name!=hex.EncodeToString([]byte(root.Name))||result.Symbol!=root.Symbol||result.RawBytes!=len(raw)||
            result.Completed==nil||!*result.Completed{t.Fatal("different actual original Example completion",result)}
        t.Logf("actual private %s binary=%s dep=%s raw=%x completion=%s",mode,binarySHA,typedIRExampleCoreSHA(dep),raw,got)
    }else{
        if !bytes.Contains(errout,[]byte("Go Example stdout differs")){t.Fatal("different actual authored mismatch failure",string(errout))}
        if _,err:=os.Lstat(completion);!os.IsNotExist(err){t.Fatal("mismatched authored Example issued success receipt",err)}
        t.Logf("actual authored mismatch: %s raw=%x status=%d no completion",mode,raw,status)
    }
    typedIRExampleCoreCargoScope(t,generated)
    typedIRExampleCoreRequireTree(t,generated,snapshot)
    if !bytes.Equal(typedIRExampleCoreRead(t,executable+".d"),dep){t.Fatal("actual Example dep-info changed")}
    if typedIRNeutralFragmentBinary(t,executable)!=binarySHA{t.Fatal("actual Example binary changed")}
}
func typedIRExampleCoreCheckOutput(t *testing.T,generated string,source map[string][]byte,original bool)typedIRExampleCoreReceipt{
    t.Helper()
    var root typedIRExampleCoreReceipt
    if err:=json.Unmarshal(typedIRExampleCoreRead(t,filepath.Join(generated,"go2rust-private-original-example.json")),&root);err!=nil{t.Fatal(err)}
    if root.Schema!="go2rust-private-original-example/v1"||root.Name!="Example"||root.Symbol==0||root.PrintSites==0{t.Fatal("different original Example root receipt",root)}
    typedIRExampleRequireIterStartup(t,generated,root.Package)
    if original&&(root.Package!=typedIRCacheOriginalPackage+"_test"||root.Go!="cache/cache_test.go"||root.PrintSites!=5||
        root.ExpectedSHA256!=typedIRExampleCoreSHA([]byte(typedIRCacheOriginalTape))){t.Fatal("different actual original cache Example root receipt",root)}
    var manifest struct{Schema,Backend string;Files []Entry}
    if err:=json.Unmarshal(typedIRExampleCoreRead(t,filepath.Join(generated,"go2rust-manifest.json")),&manifest);err!=nil{t.Fatal(err)}
    if manifest.Schema!="go2rust-manifest/v1"||manifest.Backend!="typed-ir"{t.Fatal("different actual typed manifest")}
    expected:=map[string]string{}
    if original{
        expected=map[string]string{"cache/cache.go":typedIRCacheOriginalPackage,"list/list.go":"github.com/zyedidia/generic/list","cache/cache_test.go":root.Package}
    }else{
        expected=map[string]string{"library/library.go":"example.invalid/example-proof/library","library/library_test.go":"example.invalid/example-proof/library_test"}
    }
    if len(manifest.Files)!=len(expected){t.Fatal("different exact selected source counterpart count")}
    for _,row:=range manifest.Files{
        pkg,ok:=expected[row.Go];raw,exists:=source[row.Go]
        role:="production";if strings.HasSuffix(row.Go,"_test.go"){role="test"}
        if !ok||!exists||row.Package!=pkg||row.Role!=role||row.SHA256!=typedIRExampleCoreSHA(raw)||
            !filepath.IsLocal(row.Rust)||!strings.HasPrefix(row.Rust,"src/"){t.Fatal("different exact original source counterpart",row)}
        typedIRExampleCoreRead(t,filepath.Join(generated,filepath.FromSlash(row.Rust)));delete(expected,row.Go)
    }
    if len(expected)!=0{t.Fatal("missing actual original source map")}
    if _,err:=os.Lstat(filepath.Join(generated,"go2rust-original-test-roots.json"));!os.IsNotExist(err){t.Fatal("private Example created fake Test roots")}
    var ir struct{Backend string;LegacyFallback *bool `json:"legacy_fallback"`;Roots int `json:"original_test_roots"`;Files int}
    if err:=json.Unmarshal(typedIRExampleCoreRead(t,filepath.Join(generated,"go2rust-typed-ir.json")),&ir);err!=nil||
        ir.Backend!="typed-ir"||ir.LegacyFallback==nil||*ir.LegacyFallback||ir.Roots!=0||ir.Files!=len(manifest.Files){t.Fatal("different actual typed Example IR",ir,err)}
    return root
}

func TestTypedIRExamplePrivateOriginalHostedParity(t *testing.T){
    if os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1"&&(runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"){
        t.Fatal("mandatory hosted original Example requires exact Go1.26.3 linux/amd64")
    }
    typedIRExampleProofProfile(t)
    donor,original:=typedIRExampleCoreOriginal(t)
    work,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(work){t.Fatal("different actual private work root",err)}
    tools:=typedIRExampleCoreRust(t,work)
    source,nativeObserver:=filepath.Join(work,"source"),filepath.Join(work,"native-observer")
    for _,path:=range []string{source,nativeObserver}{if err:=os.Mkdir(path,0700);err!=nil{t.Fatal(err)};typedIRNeutralFragmentWrite(t,path,original)}
    typedIRExampleCoreRequireTree(t,source,original)
    goBin:=filepath.Join(runtime.GOROOT(),"bin","go")
    goEnv:=typedIRGoCommand(source,"env").Env
    testArgs:=func(name,target string)[]string{return []string{goBin,"test","-mod=readonly","-trimpath","-buildvcs=false","-count=1","-parallel=1","-run",name,"-json",target}}
    stock,stderr:=typedIRExampleCoreRun(t,source,goEnv,0,testArgs("^Example$","./cache")...)
    if len(stderr)!=0{t.Fatal("unexpected native original Example stderr",string(stderr))}
    typedIRExampleCoreNativeRoot(t,stock,typedIRCacheOriginalPackage,"Example",true)
    typedIRExampleCoreRequireTree(t,source,original)

    observed:=map[string][]byte{}
    for name,raw:=range original{observed[name]=raw}
    const observerFile="cache/rg_native_example_observer_test.go"
    observed[observerFile]=[]byte(typedIRCacheOriginalNativeObserver)
    typedIRNeutralFragmentWrite(t,nativeObserver,map[string][]byte{observerFile:observed[observerFile]})
    typedIRExampleCoreRequireTree(t,nativeObserver,observed)
    nativeRaw:=filepath.Join(work,"native.raw")
    observerEnv:=[]string{}
    for _,v:=range goEnv{if !strings.HasPrefix(v,"RG_CACHE_NATIVE_PRETRIM="){observerEnv=append(observerEnv,v)}}
    observerEnv=append(observerEnv,"RG_CACHE_NATIVE_PRETRIM="+nativeRaw)
    observedStdout,stderr:=typedIRExampleCoreRun(t,nativeObserver,observerEnv,0,testArgs("^TestRustyGopherObserveOriginalCacheExample$","./cache")...)
    if len(stderr)!=0{t.Fatal("unexpected actual native raw observer stderr",string(stderr))}
    typedIRExampleCoreNativeRoot(t,observedStdout,typedIRCacheOriginalPackage,"TestRustyGopherObserveOriginalCacheExample",true)
    nativeBytes:=typedIRExampleCoreRead(t,nativeRaw)
    if !bytes.Equal(nativeBytes,[]byte(typedIRCacheOriginalTape)){t.Fatal("different actual native original Example raw bytes",string(nativeBytes))}
    typedIRExampleCoreRequireTree(t,nativeObserver,observed)
    t.Logf("actual unchanged native Example event SHA=%s separate native observer event SHA=%s raw=%x",typedIRExampleCoreSHA(stock),typedIRExampleCoreSHA(observedStdout),nativeBytes)

    p,err:=loadTypedIR(source,"./cache",typedIRExampleSourceProofMode)
    if err!=nil{t.Fatal("actual original Example source",err)}
    generated:=filepath.Join(work,"generated")
    if err=typedIRPrivateExampleEmitForTest(p,generated);err!=nil{t.Fatal("actual original Example translation",err)}
    root:=typedIRExampleCoreCheckOutput(t,generated,original,true)
    typedIRExampleCoreRequireTree(t,source,original)
    for _,mode:=range []string{"debug","release"}{
        typedIRExampleCoreBuildRun(t,tools,work,generated,source,mode,root,nativeBytes,true)
        typedIRExampleCoreRequireTree(t,source,original)
        typedIRExampleCoreRequireTree(t,nativeObserver,observed)
    }
    typedIRExampleCoreRequireTree(t,donor,original)

    // Separate authored negative, not a change to the original module.
    badWork:=filepath.Join(work,"authored-bad")
    if err:=os.Mkdir(badWork,0700);err!=nil{t.Fatal(err)}
    badSource:=typedIRExampleProofFixture(t,strings.Replace(typedIRExampleProofExternal,"// value 8","// wrong",1))
    noInit:=[]byte("package library\nfunc Value[T ~int](v T) T {return v+T(2)}\n")
    if err:=os.WriteFile(filepath.Join(badSource,"library","library.go"),noInit,0600);err!=nil{t.Fatal(err)}
    badTree:=typedIRExampleCoreTree(t,badSource)
    badNative,_:=typedIRExampleCoreRun(t,badSource,goEnv,1,testArgs("^Example$","./library")...)
    typedIRExampleCoreNativeRoot(t,badNative,"example.invalid/example-proof/library","Example",false)
    p,err=loadTypedIR(badSource,"./library",typedIRExampleSourceProofMode)
    if err!=nil{t.Fatal(err)}
    badGenerated:=filepath.Join(badWork,"generated")
    if err=typedIRPrivateExampleEmitForTest(p,badGenerated);err!=nil{t.Fatal(err)}
    badRoot:=typedIRExampleCoreCheckOutput(t,badGenerated,badTree,false)
    if badRoot.ExpectedSHA256!=typedIRExampleCoreSHA([]byte("wrong\n")){t.Fatal("different actual authored wrong expectation source")}
    typedIRExampleCoreBuildRun(t,tools,badWork,badGenerated,badSource,"debug",badRoot,[]byte("value 8\n"),false)
    typedIRExampleCoreRequireTree(t,badSource,badTree)
    typedIRExampleCoreRequireTree(t,source,original)
    typedIRExampleCoreRequireTree(t,donor,original)
}
