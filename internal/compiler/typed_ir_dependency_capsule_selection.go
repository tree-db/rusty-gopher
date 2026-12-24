package compiler

// Explicit fixed-artifact dependency capsule source-selection custody.
// This is an actual common loader input, not a stock/provider admission
// rule. Complete canonical source and effect ownership is checked by
// the separate selected capsule transaction, using these same rows.

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "strings"
)

type typedIRDependencyCapsuleSelection struct {
    root, selector string
    environment typedIRGoEnvironment
    rows []typedIRSelectedListPackage
    byPath map[string]*typedIRSelectedListPackage
    main string
    receiptSHA string
}

func typedIRDependencyCapsuleProfile(e typedIRGoEnvironment) bool {
    return e.GOVERSION=="go1.26.3" && e.GOOS=="linux" && e.GOARCH=="amd64" &&
        e.GOAMD64=="v1" && e.CGO_ENABLED=="0" && e.GOEXPERIMENT=="" &&
        e.GOFLAGS=="" && e.GODEBUG=="" && e.GOFIPS140=="off" && e.GOCACHEPROG=="" &&
        e.GOPROXY=="off" && e.GONOPROXY=="none" && e.GOSUMDB=="off" && e.GOVCS=="*:off" &&
        e.GOROOT!="" && e.GOMODCACHE!="" && e.GOCACHE!=""
}

func typedIRDependencyCapsuleSelectionDigest(root,selector string,e typedIRGoEnvironment,rows []typedIRSelectedListPackage)(string,error){
    raw,err:=json.Marshal(struct {
        Root,Selector string
        Environment typedIRGoEnvironment
        Rows []typedIRSelectedListPackage
    }{root,selector,e,rows})
    if err!=nil{return "",err}
    // Only the digest leaves this selection object, never private user
    // cache/config contents. The independent normal verification retains
    // the actual same selected metadata separately.
    return typedIRManualDigest(raw),nil
}

// Call on the complete, real ordered go-list decoder rows from the
// common frozen external/profile subprocess. Do not reconstruct
// dependencies from export package imports or only actually called APIs.
func prepareTypedIRDependencyCapsuleSelection(root,selector string,e typedIRGoEnvironment,
    rows []typedIRSelectedListPackage)(*typedIRDependencyCapsuleSelection,error){
    if !filepath.IsAbs(root)||!typedIRDependencyCapsuleProfile(e)||len(rows)==0||
        selector!="."&&(!strings.HasPrefix(selector,"./")||"./"+filepath.ToSlash(filepath.Clean(selector))!=selector){
        return nil,fmt.Errorf("missing actual fixed ordinary dependency capsule selection")
    }
    actual,err:=filepath.EvalSymlinks(root)
    if err!=nil||actual!=root{return nil,fmt.Errorf("different actual dependency capsule source root")}
    selectedDir,err:=filepath.EvalSymlinks(filepath.Join(root,selector))
    if err!=nil||!in(root,selectedDir){return nil,fmt.Errorf("different actual dependency capsule entry directory")}
    // Keep an exact deep copy of actual driver data. Source/checker
    // identity is checked separately and is never invented by copying.
    raw,err:=json.Marshal(rows)
    if err!=nil{return nil,err}
    var copied []typedIRSelectedListPackage
    if err=json.Unmarshal(raw,&copied);err!=nil{return nil,err}
    out:=&typedIRDependencyCapsuleSelection{root:root,selector:selector,environment:e,rows:copied,
        byPath:map[string]*typedIRSelectedListPackage{}}
    for j:=range out.rows{
        row:=&out.rows[j]
        if row.ImportPath==""||row.Name==""||row.ForTest!=""||out.byPath[row.ImportPath]!=nil||
            row.Standard!=row.Goroot{
            return nil,fmt.Errorf("different actual ordinary selected dependency package row")
        }
        if !row.Standard{
            if row.Module==nil||row.Module.Path==""||row.Module.Replace!=nil{
                return nil,fmt.Errorf("missing original module identity in fixed dependency capsule selection")
            }
            if row.Module.Main{
                moduleDir,err:=filepath.EvalSymlinks(row.Module.Dir)
                if err!=nil||moduleDir!=root||!filepath.IsAbs(row.Dir)||!in(root,row.Dir){
                    return nil,fmt.Errorf("different actual local source module in fixed dependency capsule")
                }
            }else if row.Module.Version==""||row.Module.Sum==""||row.Module.GoModSum==""{
                return nil,fmt.Errorf("missing actual selected external module checksum identity")
            }
        }
        if !row.DepOnly{
            if out.main!=""||row.Standard||row.Name!="main"||row.Module==nil||!row.Module.Main||
                row.DefaultGODEBUG!=""||filepath.Clean(row.Dir)!=selectedDir{
                return nil,fmt.Errorf("different actual single ordinary dependency capsule command")
            }
            out.main=row.ImportPath
        }
        out.byPath[row.ImportPath]=row
    }
    if out.main==""||out.byPath["runtime"]==nil{return nil,fmt.Errorf("missing actual command or runtime selected owner")}
    for j:=range out.rows{
        row:=&out.rows[j]
        seen:=map[string]bool{}
        for _,path:=range row.Imports{
            canonical:=path
            if mapped:=row.ImportMap[path];mapped!=""{canonical=mapped}
            if path==""||canonical==row.ImportPath||out.byPath[canonical]==nil||seen[canonical]{
                return nil,fmt.Errorf("incomplete actual dependency capsule direct import graph")
            }
            seen[canonical]=true
        }
        for source,canonical:=range row.ImportMap{
            if source==""||canonical==""||out.byPath[canonical]==nil{
                return nil,fmt.Errorf("unknown actual dependency capsule import-map owner")
            }
        }
    }
    out.receiptSHA,err=typedIRDependencyCapsuleSelectionDigest(root,selector,e,out.rows)
    if err!=nil{return nil,err}
    return out,nil
}

func(s *typedIRDependencyCapsuleSelection) revalidate()error{
    if s==nil||s.main==""||s.byPath==nil||len(s.byPath)!=len(s.rows)||
        !typedIRManualCanonicalDigest(s.receiptSHA)||!typedIRDependencyCapsuleProfile(s.environment){
        return fmt.Errorf("missing actual dependency capsule selected source rows")
    }
    mainCount:=0
    for j:=range s.rows{
        row:=&s.rows[j]
        if s.byPath[row.ImportPath]!=row{return fmt.Errorf("different actual selected dependency row identity")}
        if !row.DepOnly{
            mainCount++
            if row.ImportPath!=s.main||row.DefaultGODEBUG!=""{return fmt.Errorf("different actual fixed-profile main source row")}
        }
    }
    if mainCount!=1{return fmt.Errorf("different actual fixed-profile main source census")}
    digest,err:=typedIRDependencyCapsuleSelectionDigest(s.root,s.selector,s.environment,s.rows)
    if err!=nil{return err}
    if digest!=s.receiptSHA{return fmt.Errorf("actual dependency capsule selected metadata changed")}
    return nil
}

type typedIRDependencyCapsuleNativeSpec struct {
    Schema string `json:"schema"`
    MainPackage string `json:"main_package"`
    SelectionFile string `json:"selection_file"`
    SelectionSHA256 string `json:"selection_sha256"`
    SourceFile string `json:"source_file"`
    SourceSHA256 string `json:"source_sha256"`
    BinaryFile string `json:"binary_file"`
    BinarySHA256 string `json:"binary_sha256"`
    BuildReceiptFile string `json:"build_receipt_file"`
    BuildReceiptSHA256 string `json:"build_receipt_sha256"`
    ProcessReceiptFile string `json:"process_receipt_file"`
    ProcessReceiptSHA256 string `json:"process_receipt_sha256"`
}

type typedIRDependencyCapsuleNativeInput struct {
    selection *typedIRDependencyCapsuleSelection
    spec typedIRDependencyCapsuleNativeSpec
    path,selectionPath,sourcePath,binaryPath,buildPath,processPath string
    manifest,sourceSnapshot []byte
    receiptSHA,linkedSHA string
    linked *typedIRNativeELFInitEvidence
}

func typedIRDependencyCapsuleRegular(path string)([]byte,error){
    actual,err:=filepath.EvalSymlinks(path)
    if err!=nil||actual!=path||!filepath.IsAbs(path){
        return nil,fmt.Errorf("dependency capsule artifact is not a canonical physical file")
    }
    info,err:=os.Lstat(path)
    if err!=nil||!info.Mode().IsRegular(){return nil,fmt.Errorf("dependency capsule artifact is not a regular file")}
    raw,err:=os.ReadFile(path)
    if err!=nil{return nil,err}
    if len(raw)==0||int64(len(raw))!=info.Size(){return nil,fmt.Errorf("missing or changed dependency capsule artifact bytes")}
    return raw,nil
}

func typedIRDependencyCapsuleEvidenceFile(dir,name,want string)(string,[]byte,error){
    if name==""||name=="."||name==".."||filepath.Base(name)!=name||
        strings.ContainsAny(name,"/\\\\\r\n\x00")||!typedIRManualCanonicalDigest(want){
        return "",nil,fmt.Errorf("different dependency capsule evidence file identity")
    }
    path:=filepath.Join(dir,name)
    raw,err:=typedIRDependencyCapsuleRegular(path)
    if err!=nil{return "",nil,err}
    if typedIRManualDigest(raw)!=want{return "",nil,fmt.Errorf("different captured dependency capsule evidence bytes")}
    return path,raw,nil
}

func typedIRReadDependencyCapsuleNativeSpec(raw []byte)(typedIRDependencyCapsuleNativeSpec,error){
    var spec typedIRDependencyCapsuleNativeSpec
    check:=json.NewDecoder(bytes.NewReader(raw))
    if err:=typedIRManualJSONValue(check);err!=nil{return spec,err}
    if _,err:=check.Token();err!=io.EOF{return spec,fmt.Errorf("trailing fixed native artifact receipt data")}
    var fields map[string]json.RawMessage
    if err:=json.Unmarshal(raw,&fields);err!=nil{return spec,err}
    names:=[]string{"schema","main_package","selection_file","selection_sha256","source_file","source_sha256",
        "binary_file","binary_sha256","build_receipt_file","build_receipt_sha256","process_receipt_file","process_receipt_sha256"}
    if len(fields)!=len(names){return spec,fmt.Errorf("different exact native artifact receipt field set")}
    for _,name:=range names{
        encoded,ok:=fields[name]
        var value string
        if !ok||json.Unmarshal(encoded,&value)!=nil||value==""{
            return spec,fmt.Errorf("missing exact native artifact receipt field")
        }
    }
    decoder:=json.NewDecoder(bytes.NewReader(raw))
    decoder.DisallowUnknownFields()
    if err:=decoder.Decode(&spec);err!=nil{return spec,err}
    if spec.Schema!="go2rust-fixed-native-artifact/v1"||
        !typedIRManualCanonicalDigest(spec.SelectionSHA256)||!typedIRManualCanonicalDigest(spec.SourceSHA256)||
        !typedIRManualCanonicalDigest(spec.BinarySHA256)||!typedIRManualCanonicalDigest(spec.BuildReceiptSHA256)||
        !typedIRManualCanonicalDigest(spec.ProcessReceiptSHA256){
        return spec,fmt.Errorf("different fixed native artifact receipt schema or digests")
    }
    return spec,nil
}

// The normal author gate must authenticate these actual build and
// process receipt bytes and the same native executable. Reading their
// hashes alone is not a claim that a native process was executed. The
// actual binary is independently parsed for real linked init lists;
// source/effect ownership remains the actual selected transaction.
func prepareTypedIRDependencyCapsuleNativeInput(s *typedIRDependencyCapsuleSelection,
    name string)(*typedIRDependencyCapsuleNativeInput,error){
    if err:=s.revalidate();err!=nil{return nil,err}
    if !filepath.IsAbs(name)||filepath.Ext(name)!=".json"||in(s.root,name){
        return nil,fmt.Errorf("fixed native artifact receipt must be separate from the source snapshot")
    }
    raw,err:=typedIRDependencyCapsuleRegular(name)
    if err!=nil{return nil,err}
    spec,err:=typedIRReadDependencyCapsuleNativeSpec(raw)
    if err!=nil{return nil,err}
    if spec.MainPackage!=s.main{
        return nil,fmt.Errorf("different actual selected source/native artifact transaction")
    }
    dir:=filepath.Dir(name)
    listPath,listBytes,err:=typedIRDependencyCapsuleEvidenceFile(dir,spec.SelectionFile,spec.SelectionSHA256)
    if err!=nil{return nil,err}
    var rows []typedIRSelectedListPackage
    decoder:=json.NewDecoder(bytes.NewReader(listBytes))
    for{
        var row typedIRSelectedListPackage
        if err=decoder.Decode(&row);err==io.EOF{break}else if err!=nil{return nil,err}
        rows=append(rows,row)
    }
    // Compare the independently retained native build's actual decoded
    // selected rows to this actual compiler selection. Its normal
    // source/profile/build/process authority remains independently
    // authenticated; do not require a Python reimplementation of this
    // internal Go struct digest or accept a supplied order list.
    nativeSelection,err:=prepareTypedIRDependencyCapsuleSelection(s.root,s.selector,s.environment,rows)
    if err!=nil{return nil,err}
    if nativeSelection.receiptSHA!=s.receiptSHA{return nil,fmt.Errorf("different actual selected native dependency rows")}
    sourcePath,sourceRaw,err:=typedIRDependencyCapsuleEvidenceFile(dir,spec.SourceFile,spec.SourceSHA256)
    if err!=nil{return nil,err}
    binary,body,err:=typedIRDependencyCapsuleEvidenceFile(dir,spec.BinaryFile,spec.BinarySHA256)
    if err!=nil{return nil,err}
    build,_,err:=typedIRDependencyCapsuleEvidenceFile(dir,spec.BuildReceiptFile,spec.BuildReceiptSHA256)
    if err!=nil{return nil,err}
    process,_,err:=typedIRDependencyCapsuleEvidenceFile(dir,spec.ProcessReceiptFile,spec.ProcessReceiptSHA256)
    if err!=nil{return nil,err}
    seenFiles:=map[string]bool{}
    for _,path:=range []string{name,listPath,sourcePath,binary,build,process}{
        if seenFiles[path]{return nil,fmt.Errorf("overlapping fixed native artifact receipt files")}
        seenFiles[path]=true
    }
    linked,err:=typedIRInspectNativeLinkedInitELF(body,s.main)
    if err!=nil{return nil,err}
    if linked==nil||linked.BinarySHA256!=spec.BinarySHA256||linked.BinaryBytes!=len(body)||linked.BuildPath!=s.main{
        return nil,fmt.Errorf("different actual fixed linked native artifact")
    }
    linkedRaw,err:=json.Marshal(linked)
    if err!=nil{return nil,err}
    return &typedIRDependencyCapsuleNativeInput{selection:s,spec:spec,path:name,selectionPath:listPath,sourcePath:sourcePath,
        binaryPath:binary,buildPath:build,processPath:process,manifest:raw,sourceSnapshot:sourceRaw,
        receiptSHA:typedIRManualDigest(raw),linkedSHA:typedIRManualDigest(linkedRaw),linked:linked},nil
}

func(n *typedIRDependencyCapsuleNativeInput) revalidate(s *typedIRDependencyCapsuleSelection,sourceSHA string)error{
    if n==nil||s==nil||n.selection!=s||n.linked==nil||n.spec.SourceSHA256!=sourceSHA||
        typedIRManualDigest(n.sourceSnapshot)!=sourceSHA||n.linked.BinarySHA256!=n.spec.BinarySHA256||
        n.spec.MainPackage!=s.main||typedIRManualDigest(n.manifest)!=n.receiptSHA{
        return fmt.Errorf("different actual fixed native artifact transaction")
    }
    if err:=s.revalidate();err!=nil{return err}
    linkedRaw,err:=json.Marshal(n.linked)
    if err!=nil{return err}
    if typedIRManualDigest(linkedRaw)!=n.linkedSHA{return fmt.Errorf("actual linked native init evidence changed")}
    raw,err:=typedIRDependencyCapsuleRegular(n.path)
    if err!=nil{return err}
    if !bytes.Equal(raw,n.manifest){return fmt.Errorf("fixed native artifact receipt changed")}
    dir:=filepath.Dir(n.path)
    for _,row:=range [][3]string{
        {n.spec.SelectionFile,n.spec.SelectionSHA256,n.selectionPath},
        {n.spec.SourceFile,n.spec.SourceSHA256,n.sourcePath},
        {n.spec.BinaryFile,n.spec.BinarySHA256,n.binaryPath},
        {n.spec.BuildReceiptFile,n.spec.BuildReceiptSHA256,n.buildPath},
        {n.spec.ProcessReceiptFile,n.spec.ProcessReceiptSHA256,n.processPath},
    }{
        path,_,err:=typedIRDependencyCapsuleEvidenceFile(dir,row[0],row[1])
        if err!=nil{return err}
        if path!=row[2]{return fmt.Errorf("different fixed native artifact evidence path")}
    }
    return nil
}
