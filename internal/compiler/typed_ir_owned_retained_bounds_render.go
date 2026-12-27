package compiler

import (
    "encoding/json"
    "fmt"
    "strings"
)

type typedIROwnedRetainedBoundsNames struct {
    Wrapper, Child, RootRole, HandModule, Snapshot, InputReceipt string
}

type typedIROwnedRetainedBoundsBinding struct {
    ObserverABI, QualifiedSymbol, QualifiedInputReceipt string
    Maximum int64
}

type typedIROwnedRetainedBoundsRendered struct {
    Source *typedIROwnedRetainedBoundsSource `json:"source"`
    Binding typedIROwnedRetainedBoundsBinding `json:"independent_binding"`
    BindingSHA256 string `json:"binding_sha256"`
    GeneratedABI string `json:"generated_abi"`
    Rust string `json:"rust"`
}

func typedIROwnedRetainedBoundsBindingSHA(b typedIROwnedRetainedBoundsBinding)(string,error){
    raw,err:=json.Marshal([]any{"go2rust-retained-bounds-private-provider-binding/v2",b.ObserverABI,b.QualifiedSymbol,b.QualifiedInputReceipt,b.Maximum})
    if err!=nil{return "",err};return typedIRManualDigest(raw),nil
}

// The independently authorized snapshot must supply source descriptor
// capacity and exact nilness, not infer either from the Rust allocation.
// The private caller copies raw string bytes while the live owner is held.
// Never return the original Go slices or claim alias/escape authority.
func typedIROwnedRetainedBoundsRust(source *typedIROwnedRetainedBoundsSource,n typedIROwnedRetainedBoundsNames,
    binding typedIROwnedRetainedBoundsBinding,authorizedSHA string)(*typedIROwnedRetainedBoundsRendered,error){
    fail:=func()(*typedIROwnedRetainedBoundsRendered,error){return nil,fmt.Errorf("unproved private nonescaping retained bounds render")}
    if source==nil||source.FullSliceReturnAdmission||!source.NeedsIndependentLiveOwner||!source.NeedsIndependentRetainedDescriptorObservation||
        !source.NeedsIndependentRawStringBytes||!source.NeedsIndependentSourceBoundInputReceipt||len(source.Fields)!=2||source.Fields[0]==source.Fields[1]||
        !typedIRManualCanonicalDigest(source.SourceABI)||!typedIRManualCanonicalDigest(source.ObserverABI)||source.SourceABI==source.ObserverABI||
        binding.ObserverABI!=source.ObserverABI||binding.Maximum<=0||binding.Maximum>64*1024*1024||!typedIRManualCanonicalDigest(authorizedSHA)||
        !typedIROwnedLifecycleWrapperRole(n.Wrapper){return fail()}
    for _,name:=range []string{n.Child,n.RootRole,n.HandModule,n.Snapshot,n.InputReceipt}{if !typedIROwnedLifecycleRustIdent(name){return fail()}}
    if n.Child==n.RootRole||n.Wrapper==n.Snapshot||binding.QualifiedSymbol!="crate::"+n.HandModule+"::"+n.Snapshot||binding.QualifiedInputReceipt!="crate::"+n.HandModule+"::"+n.InputReceipt{return fail()}
    digest,err:=typedIROwnedRetainedBoundsBindingSHA(binding);if err!=nil{return nil,err}
    if digest!=authorizedSHA{return fail()}
    raw,err:=json.Marshal([]any{"go2rust-private-generated-retained-bounds-observation/v2",source.SourceABI,source.ObserverABI,n,binding,digest})
    if err!=nil{return nil,err}
    generatedABI:=typedIRManualDigest(raw)
    body:=fmt.Sprintf(`pub(crate) fn %s(receiver: &%s, source: &%s) -> Outcome<(bool, i64, i64, Vec<u8>, bool, i64, i64, Vec<u8>), %s> {
    checked_derived_read(receiver, ReceiverErrorPolicy { nil: None, retired: None }, ReceiverErrorPolicy { nil: None, retired: None }, |parent, child| {
        let fault = || Outcome::Unsupported(LocalResourceOperationFault::Unsupported("unqualified retained bound descriptor"));
        let observe = |bound: Option<(Vec<u8>, usize)>| -> Option<(bool, i64, i64, Vec<u8>)> {
            match bound {
                None => Some((true, 0, 0, Vec::new())),
                Some((bytes, cap)) => {
                    if bytes.len() > cap || cap > %dusize { return None; }
                    Some((false, bytes.len() as i64, cap as i64, bytes))
                },
            }
        };
        match %s(parent, child, source) {
            Outcome::Success((start, end)) => {
                let Some((start_nil, start_len, start_cap, start_bytes)) = observe(start) else { return fault(); };
                let Some((end_nil, end_len, end_cap, end_bytes)) = observe(end) else { return fault(); };
                Outcome::Success((start_nil, start_len, start_cap, start_bytes, end_nil, end_len, end_cap, end_bytes))
            },
            Outcome::SourceError(_) => fault(),
            Outcome::Unsupported(fault) => Outcome::Unsupported(fault),
        }
    })
}
`,n.Wrapper,n.Child,binding.QualifiedInputReceipt,n.RootRole,binding.Maximum,binding.QualifiedSymbol)
    if strings.Count(body,binding.QualifiedSymbol+"(")!=1{return fail()}
    return &typedIROwnedRetainedBoundsRendered{Source:source,Binding:binding,BindingSHA256:digest,GeneratedABI:generatedABI,Rust:body},nil
}
