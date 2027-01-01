package compiler

import (
 "bytes"
 "encoding/json"
 "fmt"
 "path/filepath"
 "strings"
)

const typedIRSDKSourceSpecReceiptPath="go2rust-sdk-source-spec.json"

// A versioned key selects only an immutable original source corpus. It never
// authorizes a provider operation or bypasses ordinary IR preparation.
func typedIRSDKSourceSelectionKey(selection string)string{
 const prefix="go1.26.3-linux-amd64-v1/"
 if !strings.HasPrefix(selection,prefix){return ""}
 key:=strings.TrimPrefix(selection,prefix)
 // Public availability is deliberate and independent of private corpus registration.
 switch key{case "cmp","unicode/utf16","container/list":default:return ""}
 if _,ok:=typedIRPureSDKSpecForKey(key);!ok{return ""}
 return key
}

func(s *typedIRPureSDKDiagnosticSource)publicOutput(p *IRProgram,out string)(string,error){
 if err:=s.checkProgram(p);err!=nil{return "",err}
 goroot:=filepath.Dir(s.sdkRoot)
 if in(goroot,p.Compiler.root)||in(p.Compiler.root,goroot){return "",fmt.Errorf("selected SDK and user source roots must be disjoint")}
 dst,err:=typedIRSelectedSourceOutput(p.Compiler.root,out)
 if err!=nil{return "",err}
 other,err:=typedIRSelectedSourceOutput(goroot,dst)
 if err!=nil||other!=dst{return "",fmt.Errorf("selected SDK source output must remain fresh and disjoint from SDK and user source: %v",err)}
 return dst,nil
}

type typedIRSDKSourceSpecReceipt struct{
 Schema string `json:"schema"`
 Selection string `json:"selection"`
 Package string `json:"package"`
 Language string `json:"language"`
 GoVersion string `json:"go_version"`
 GOOS string `json:"goos"`
 GOARCH string `json:"goarch"`
 GOAMD64 string `json:"goamd64"`
 CGOEnabled string `json:"cgo_enabled"`
 GoSource string `json:"go_source"`
 RustSource string `json:"rust_source"`
 SourceSHA256 string `json:"source_sha256"`
 SourceBytes int `json:"source_bytes"`
 PackageID int `json:"package_id"`
 FileID int `json:"file_id"`
}

func(s *typedIRPureSDKDiagnosticSource)publicReceipt(p *IRProgram,selection string)([]byte,error){
 if p==nil{return nil,fmt.Errorf("missing actual selected SDK program")}
 if err:=p.checkSourceSnapshot();err!=nil{return nil,err}
 if s==nil||p.pureSDKDiagnostic!=s||typedIRSDKSourceSelectionKey(selection)!=s.path||p.Entry==0||p.IntBits!=64||len(p.TestRoots)!=0||p.archiveSource!=nil{return nil,fmt.Errorf("different actual selected SDK public command")}
 if err:=s.checkProgram(p);err!=nil{return nil,err}
 rust:="src/go/"+strings.TrimSuffix(s.logical,".go")+".rs"
 var manifest struct{Schema,Backend string;Files []Entry}
 if err:=json.Unmarshal(p.Compiler.files["go2rust-manifest.json"],&manifest);err!=nil||manifest.Schema!="go2rust-manifest/v1"||manifest.Backend!="typed-ir"||len(manifest.Files)!=len(p.Compiler.manifest){return nil,fmt.Errorf("different actual emitted source manifest")}
 for i,entry:=range manifest.Files{if entry!=p.Compiler.manifest[i]{return nil,fmt.Errorf("different actual source manifest inverse")}}
 seen:=0
 for _,entry:=range manifest.Files{
  if entry.Go==s.logical||entry.Rust==rust{
   if entry.Go!=s.logical||entry.Rust!=rust||entry.Package!=s.path||entry.Role!="production"||entry.SHA256!=s.digest{return nil,fmt.Errorf("different actual SDK source manifest counterpart")}
   seen++
  }
 }
 if seen!=1||len(p.Compiler.files[rust])==0{return nil,fmt.Errorf("missing actual emitted authenticated SDK counterpart")}
 profile:=p.StockProfile
 receipt:=typedIRSDKSourceSpecReceipt{Schema:"go2rust-sdk-source-spec/v1",Selection:selection,Package:s.path,Language:s.language,GoVersion:profile.GoVersion,GOOS:profile.GoOS,GOARCH:profile.GoArch,GOAMD64:profile.GoAMD64,CGOEnabled:s.checkedCGO,GoSource:s.logical,RustSource:rust,SourceSHA256:s.digest,SourceBytes:len(s.raw),PackageID:int(p.packageIDs[s.checked]),FileID:int(p.fileIDs[s.file])}
 raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return nil,err}
 return append(raw,'\n'),nil
}

func(s *typedIRPureSDKDiagnosticSource)addPublicReceipt(p *IRProgram,selection string)error{
 raw,err:=s.publicReceipt(p,selection);if err!=nil{return err}
 if _,exists:=p.Compiler.files[typedIRSDKSourceSpecReceiptPath];exists{return fmt.Errorf("SDK source spec receipt output collision")}
 p.Compiler.emitGo1263Licenses()
 p.Compiler.files[typedIRSDKSourceSpecReceiptPath]=raw
 return nil
}
func(s *typedIRPureSDKDiagnosticSource)validatePublicPublication(p *IRProgram,selection,out string)error{
 checked,err:=s.publicOutput(p,out);if err!=nil||checked!=out{return fmt.Errorf("different selected SDK source output at publication: %v",err)}
 raw,err:=s.publicReceipt(p,selection);if err!=nil{return err}
 if !bytes.Equal(raw,p.Compiler.files[typedIRSDKSourceSpecReceiptPath])||!bytes.Equal(p.Compiler.files["LICENSE-Go"],go1263License)||!bytes.Equal(p.Compiler.files["PATENTS-Go"],go1263Patents){return fmt.Errorf("different selected SDK source or license publication receipt")}
 return nil
}
