package compiler

import (
    "bytes"
    "io/fs"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func archiveTestMappedPhysicalFiles(t *testing.T,dir string)map[string][]byte{
    t.Helper()
    files:=map[string][]byte{}
    if err:=filepath.WalkDir(dir,func(path string,d fs.DirEntry,err error)error{
        if err!=nil{return err}
        if d.IsDir(){return nil}
        if !d.Type().IsRegular(){t.Fatalf("different generated physical file %s",path)}
        rel,err:=filepath.Rel(dir,path);if err!=nil{return err}
        raw,err:=os.ReadFile(path);if err!=nil{return err}
        files[filepath.ToSlash(rel)]=raw
        return nil
    });err!=nil{t.Fatal(err)}
    return files
}

func archiveTestManualMapOwnership(t *testing.T,m *typedIRRustSourceMap,files map[string][]byte,v archiveTestVariation){
    t.Helper()
    if m==nil||m.Schema!=typedIRRustSourceMapSchema||m.Scope!="emitted"||
        len(files["go2rust-ordinary-archive-source.json"])==0||len(files["go2rust-manual-adapters.json"])==0||
        files[typedIRProjectOwnershipPath]!=nil||files[typedIRManualMaintenancePath]!=nil{
        t.Fatal("different actual ordinary v1 archived manual map envelope")
    }
    const identity="go.func/v1:example.test/base#Scale"
    roles:=map[string]int{}
    for _,file:=range m.Files{
        for _,row:=range file.Ranges{
            if row.DeclarationID!=identity{continue}
            if row.GoFile!=archiveTestManualGoFile||row.GoSHA256!=typedIRManualDigest([]byte(v.base))||
                row.GoStart<0||row.GoEnd>len(v.base)||row.GoEnd<=row.GoStart||
                !strings.Contains(v.base[row.GoStart:row.GoEnd],"func Scale("){
                t.Fatalf("different exact archived manual original declaration interval: %+v",row)
            }
            roles[row.Ownership]++
            if row.Ownership==typedIRRustDiagnosticHandwrittenAdapter{
                body:=files[file.Path]
                if row.Start!=0||row.End!=len(body)||len(body)==0{
                    t.Fatal("different actual complete copied hand asset ownership")
                }
            }
        }
    }
    if len(roles)!=2||roles[typedIRRustDiagnosticGeneratedABIBridge]!=2||roles[typedIRRustDiagnosticHandwrittenAdapter]!=1{
        t.Fatalf("different archived hand and bridge map ownership: %v",roles)
    }
}

func archiveTestManualSourceMap(t *testing.T,app,plain,mapped string,v archiveTestVariation){
    t.Helper()
    archiveTestManualReceipt(t,app,mapped,v)
    original:=archiveTestMappedPhysicalFiles(t,plain)
    actual:=archiveTestMappedPhysicalFiles(t,mapped)
    if len(actual)!=len(original)+1||len(actual[typedIRRustSourceMapPath])==0{
        t.Fatal("different optional archive hand source-map file roster")
    }
    for path,raw:=range original{
        if !bytes.Equal(raw,actual[path]){t.Fatalf("source map changed actual generated file %s",path)}
    }
    m,files,err:=typedIRReadRustSourceMap(mapped)
    if err!=nil||!typedIRRustCheckSame(actual,files){t.Fatalf("different complete archived manual map custody: %v",err)}
    archiveTestManualMapOwnership(t,m,files,v)
    // The archive proof and independently owned hand assets are part of
    // the same physical v1 map inventory. Missing source custody is
    // never downgraded to a weaker hand-only view.
    marker:=filepath.Join(mapped,"go2rust-ordinary-archive-source.json")
    if err=os.Remove(marker);err!=nil{t.Fatal(err)}
    if _,_,err=typedIRReadRustSourceMap(mapped);err==nil{t.Fatal("missing archive receipt accepted for explicit hand map")}
    if err=os.WriteFile(marker,actual["go2rust-ordinary-archive-source.json"],0600);err!=nil{t.Fatal(err)}
    if _,_,err=typedIRReadRustSourceMap(mapped);err!=nil{t.Fatal(err)}
}
