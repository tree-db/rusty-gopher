package compiler

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "path/filepath"
)

// Private, explicit nominal source owner receipt, not a stock/provider or ABI grant.
type typedIRPrivateSDKNominalProof struct{
 owner,exported *types.Package
 info *types.Info
 file *ast.File
 tokenFile *token.File
 digest string
 fingerprint [32]byte
 roots,fields,methods,functions,rows int
}
func(s *typedIRPureSDKDiagnosticSource)buildNominalProof()(*typedIRPrivateSDKNominalProof,error){
 if s==nil||!s.spec.nominalRecords||s.spec.constraints||s.compiler==nil||s.compiler.fs==nil||s.owner==nil||s.owner.Type==nil||s.owner.Info==nil||s.owner.State!=2||len(s.owner.Info.InitOrder)!=0||
  s.owner.Type==s.exported||s.exported==nil||s.owner.Type.Path()!=s.path||s.exported.Path()!=s.path||s.owner.Type.Name()!=s.spec.name||s.exported.Name()!=s.spec.name||
  s.compiler.pkgs[s.path]!=s.owner||len(s.owner.Files)!=1||s.owner.Files[0]!=s.file||s.file==nil||s.checkedCGO!="0"{return nil,fmt.Errorf("different actual private nominal SDK source owner")}
 spec,ok:=typedIRPureSDKSpecForKey(s.path)
 if !ok||spec!=s.spec||s.digest!=spec.digest||s.physical!=filepath.Join(s.sdkRoot,filepath.FromSlash(s.path),spec.file)||len(s.raw)!=spec.bytes{return nil,fmt.Errorf("different exact private nominal SDK corpus")}
 raw,err:=typedIRPureSDKDiagnosticFile(s.sdkRoot,s.physical,s.digest);if err!=nil||!bytes.Equal(raw,s.raw){return nil,fmt.Errorf("different private nominal SDK physical source")}
 tf:=s.compiler.fs.File(s.file.Pos())
 if tf==nil||tf.Name()!=s.virtual||s.virtual!=filepath.Join(s.compiler.root,filepath.FromSlash(s.logical))||s.logical!="__go2rust_sdk__/"+s.path+"/"+spec.file{return nil,fmt.Errorf("different private nominal SDK designated token file")}
 obs,err:=typedIRNominalSourceCertificateInFile(raw,s.compiler.fs,s.file,s.owner.Type,s.exported,s.owner.Info,types.SizesFor("gc","amd64"),"go1.26",tf)
 if err!=nil{return nil,err}
 return &typedIRPrivateSDKNominalProof{owner:s.owner.Type,exported:s.exported,info:s.owner.Info,file:s.file,tokenFile:tf,digest:s.digest,fingerprint:sha256.Sum256([]byte(fmt.Sprintf("%q",obs.Rows))),roots:obs.Roots,fields:obs.Fields,methods:obs.Methods,functions:obs.Functions,rows:len(obs.Rows)},nil
}
func(s *typedIRPureSDKDiagnosticSource)revalidateNominalProof()error{
 if s==nil||s.nominalProof==nil{return fmt.Errorf("missing private nominal SDK source proof")}
 now,err:=s.buildNominalProof();if err!=nil{return err}
 if now==nil||*now!=*s.nominalProof{return fmt.Errorf("different current private nominal SDK source proof")}
 return nil
}
