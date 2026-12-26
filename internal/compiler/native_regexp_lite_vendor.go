package compiler

import (
    "archive/tar"
    "bytes"
    "compress/gzip"
    "crypto/sha256"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "strings"
)

// The optional regexp engine is supplied as a previously obtained, exact
// offline crate archive. This never retrieves a package or invokes Cargo.
// No file is extracted to the host, and no generated build dependency is
// emitted before the same prepared immutable vendor packet is committed.
type preparedNativeRegexpLiteVendor struct {
    compiler *Compiler
    archiveSHA string
    files map[string][]byte
}

const nativeRegexpLiteCrateSHA="8d942b98df5e658f56f20d592c7f868833fe38115e65c33003d8cd224b0155da"
const nativeRegexpLiteVendorRoot="vendor/regex-lite-0.1.8/"
const nativeRegexpLiteCargoDependency="regex-lite = { path = \"vendor/regex-lite-0.1.8\", version = \"=0.1.8\", default-features = false, features = [\"std\", \"string\"] }\n"

var nativeRegexpLiteProductionPins=map[string]nativeStockMathSourcePin{
    "src/error.rs": {904,"ecaa257603c21bbbd81f7053228f0854682c525351f51641a0455fe904dad072"},
    "src/int.rs": {2039,"9edcc6cb977d9af2618cf2ad4af6883b05f94ec1537aec7c36f26bb2630bc7fa"},
    "src/interpolate.rs": {16446,"2a11581b6a8a5dfeae48994ae3e72c266754fa3f9a44dda541294abc086a91a4"},
    "src/lib.rs": {36169,"aa3521f75006a9addeddbe570412ef671fd7f4f05d796c55fc3815069a5329ba"},
    "src/nfa.rs": {26605,"1b97b603edccc841ac3806141aa308cc5a892adbdbd3fa7ba0fd7cc1d9040c85"},
    "src/pikevm.rs": {37826,"ea5288950a38fd3ca7d4587f268831fa08695f0e9d9d9533268ee2b6f67a06b0"},
    "src/pool.rs": {4213,"cc601179f15af327e82e3314e60635610b86af742aa57f1edd11e2f9f690fb27"},
    "src/string.rs": {107555,"c5d126c2d6fde8c00c5f0e9fbfe762ec042cef440081e79372b270e1110da90e"},
    "src/utf8.rs": {7964,"82779d49cd7135e7f43a3e2cfe55b8718acf29e62b3aab4d4499114199dae2de"},
    "src/hir/mod.rs": {31158,"62b1d6a41482e67da835c68b34caf6a21f35f874b45bd80ab4923167db7d72d2"},
    "src/hir/parse.rs": {82581,"a53435d9f11672a7cc7507ac4d62d52816761afd9a5804d1996a450546c82c42"},
}

func(c *Compiler) prepareNativeRegexpLiteVendor(archive string)(*preparedNativeRegexpLiteVendor,error){
    if c==nil||!filepath.IsAbs(archive)||filepath.Clean(archive)!=archive||filepath.Base(archive)!="regex-lite-0.1.8.crate"{
        return nil,fmt.Errorf("requires an explicitly supplied pinned offline regex-lite archive")
    }
    real,err:=filepath.EvalSymlinks(archive)
    before,stErr:=os.Lstat(archive)
    if err!=nil||stErr!=nil||real!=archive||!before.Mode().IsRegular()||before.Size()<1||before.Size()>1<<20{
        return nil,fmt.Errorf("invalid private physical regex-lite archive")
    }
    f,err:=os.Open(archive)
    if err!=nil{return nil,err}
    info,err:=f.Stat()
    if err!=nil||!os.SameFile(info,before)||info.Size()!=before.Size(){
        f.Close();return nil,fmt.Errorf("changed private regex-lite archive")
    }
    raw,err:=io.ReadAll(io.LimitReader(f,before.Size()+1))
    closeErr:=f.Close()
    if err!=nil||closeErr!=nil||int64(len(raw))!=before.Size()||fmt.Sprintf("%x",sha256.Sum256(raw))!=nativeRegexpLiteCrateSHA{
        return nil,fmt.Errorf("regex-lite archive differs from the pinned registry SHA256")
    }
    compressed,err:=gzip.NewReader(bytes.NewReader(raw))
    if err!=nil{return nil,err}
    defer compressed.Close()
    reader:=tar.NewReader(io.LimitReader(compressed,(2<<20)+1))
    files:=map[string][]byte{}
    seen:=map[string]bool{}
    total:=int64(0)
    for {
        h,err:=reader.Next()
        if err==io.EOF{break}
        if err!=nil{return nil,err}
        if h==nil||!strings.HasPrefix(h.Name,"regex-lite-0.1.8/")||h.Size<0||h.Size>1<<20{
            return nil,fmt.Errorf("invalid regex-lite archive member")
        }
        name:=strings.TrimPrefix(h.Name,"regex-lite-0.1.8/")
        // The archive's root/directory entries do not become generated
        // files. Every actual regular member uses a normalized relative
        // path, never a link, special file, Cargo config or build script.
        if h.Typeflag==tar.TypeDir{
            name=strings.TrimSuffix(name,"/")
            if name==""{continue}
            if !filepath.IsLocal(name)||filepath.ToSlash(filepath.Clean(name))!=name||strings.Contains(name,"\\"){return nil,fmt.Errorf("invalid regex-lite archive directory")}
            continue
        }
        if h.Typeflag!=tar.TypeReg&&h.Typeflag!=tar.TypeRegA||!filepath.IsLocal(name)||filepath.ToSlash(filepath.Clean(name))!=name||
            name==""||strings.Contains(name,"\\")||seen[name]||name=="build.rs"||strings.HasPrefix(name,".cargo/"){
            return nil,fmt.Errorf("unproved regex-lite archive regular file")
        }
        seen[name]=true
        total+=h.Size
        if len(seen)>2048||total>2<<20{return nil,fmt.Errorf("regex-lite archive exceeds the selected finite intake")}
        data,err:=io.ReadAll(io.LimitReader(reader,h.Size+1))
        if err!=nil||int64(len(data))!=h.Size{return nil,fmt.Errorf("incomplete regex-lite archive member")}
        files[name]=data
    }
    // Registry archive authenticity alone does not silently change our
    // actual matched upstream provider source. Compare all production
    // Rust source leaves with the independent official Git tag inventory.
    for path,want:=range nativeRegexpLiteProductionPins{
        data,ok:=files[path]
        if !ok||int64(len(data))!=want.size||fmt.Sprintf("%x",sha256.Sum256(data))!=want.sha{
            return nil,fmt.Errorf("regex-lite packaged source differs from official selected source: %s",path)
        }
    }
    for path:=range files{
        if strings.HasPrefix(path,"src/")&&strings.HasSuffix(path,".rs"){
            if _,ok:=nativeRegexpLiteProductionPins[path];!ok{return nil,fmt.Errorf("unproved additional regex-lite production source")}
        }
    }
    manifest,mit,apache:=files["Cargo.toml"],files["LICENSE-MIT"],files["LICENSE-APACHE"]
    if len(manifest)==0||len(mit)==0||len(apache)==0||
        fmt.Sprintf("%x",sha256.Sum256(mit))!="6485b8ed310d3f0340bf1ad1f47645069ce4069dcc6bb46c7d5c6faf41de1fdb"||
        fmt.Sprintf("%x",sha256.Sum256(apache))!="a60eea817514531668d7e00765731449fe14d059d3249e0bc93b36de45f759f2"{
        return nil,fmt.Errorf("regex-lite package lacks exact required manifest/licenses")
    }
    return &preparedNativeRegexpLiteVendor{c,nativeRegexpLiteCrateSHA,files},nil
}

// Called only from the finally installed single native regex provider.
// The ordinary generated command remains dependency-free otherwise.
func(q *preparedNativeRegexpLiteVendor) emitFiles(c *Compiler)error{
    if q==nil||q.compiler!=c||q.archiveSHA!=nativeRegexpLiteCrateSHA||len(q.files)==0{return fmt.Errorf("missing same exact offline regex-lite packet")}
    for name:=range q.files{
        if _,exists:=c.files[nativeRegexpLiteVendorRoot+name];exists{return fmt.Errorf("regex-lite generated source path already owned")}
    }
    for name,raw:=range q.files{c.files[nativeRegexpLiteVendorRoot+name]=append([]byte(nil),raw...)}
    return nil
}
