package compiler

import (
 "fmt"
 "path/filepath"
 "sort"
 "strings"
)

type typedIROwnedV10GeneratedReceipt struct{
 Declaration string `json:"declaration"`
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 DeclarationSHA256 string `json:"declaration_sha256"`
 BodySHA256 string `json:"body_sha256"`
 ABISHA256 string `json:"abi_sha256"`
 OriginalRust string `json:"original_rust"`
 OriginalRustSHA256 string `json:"original_rust_sha256"`
}
type typedIROwnedV10Receipt struct{
 ID string `json:"id"`
 Source typedIROwnedV10ChildSpec `json:"source"`
 Interface string `json:"interface"`
 Derive string `json:"derive_declaration"`
 ParentField string `json:"parent_field"`
 ChildType IRTypeID `json:"actual_child_pointer_type"`
 Methods []typedIROwnedV10DynamicMethod `json:"actual_methods"`
 Calls []typedIROwnedV10DynamicSite `json:"actual_calls"`
 Assertions []typedIROwnedV10AssertionSite `json:"actual_assertions"`
 Generated typedIROwnedV10GeneratedReceipt `json:"generated_method"`
 SourceViews *typedIROwnedTransientSourceViews `json:"source_transient_views"`
 IRViews *typedIROwnedTransientIRProof `json:"actual_transient_view_ir"`
}
func(in *typedIROwnedV7Input) derivedReceipt(p *IRProgram,out map[string][]byte)(*typedIROwnedV10Receipt,error){
 fail:=func()(*typedIROwnedV10Receipt,error){return nil,fmt.Errorf("missing actual derived resource emission receipt")}
 if in==nil||in.program!=p||in.derived==nil||in.manifest.Child==nil{return fail()}
 d:=in.derived;proof:=d.dynamic
 if proof==nil||proof.program!=p||d.sourceViews==nil||d.irViews==nil||d.generated==nil||d.parent==nil{return fail()}
 c:=d.generated.contract;row:=c.Declaration
 original:=filepath.ToSlash("src/go/"+strings.TrimSuffix(row.GoFile,".go")+".rs")
 if len(out[original])==0{return fail()}
 target,ok:=typedIROwnedLifecycleNominal(d.target);if !ok{return fail()}
 receipt:=&typedIROwnedV10Receipt{ID:"go.resource/v1:"+in.manifest.Child.Package+"#"+in.manifest.Child.Type,Source:*in.manifest.Child,
 Interface:target,Derive:d.derive.contract.Declaration.ID,ParentField:d.parent.Name(),ChildType:proof.childID,
 Methods:[]typedIROwnedV10DynamicMethod{},Calls:append([]typedIROwnedV10DynamicSite{},proof.sites...),Assertions:append([]typedIROwnedV10AssertionSite{},proof.assertions...),
 Generated:typedIROwnedV10GeneratedReceipt{row.ID,row.GoFile,row.GoSHA256,row.DeclarationSHA256,row.BodySHA256,c.ABI,original,typedIRManualDigest(out[original])},
 SourceViews:d.sourceViews,IRViews:d.irViews}
 for _,m:=range proof.methods{receipt.Methods=append(receipt.Methods,m)}
 sort.Slice(receipt.Methods,func(i,j int)bool{return receipt.Methods[i].Declaration<receipt.Methods[j].Declaration})
 return receipt,nil
}
