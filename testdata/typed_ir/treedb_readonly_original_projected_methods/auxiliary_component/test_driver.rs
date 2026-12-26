//! Distinct test-only component driver. It invokes the exact generated
//! original Tree.Has and DB.Has bodies; no Has flag/error decision is
//! implemented here. Expected native observations stay outside this test.
use crate::go_interface::InterfaceValue;
use crate::go_memory::Slice;
use crate::go_native_local_resource::{LocalResourceHandle,new_local_resource,with_local_resource_ref,
    with_local_resource_projected_ref,take_local_resource_state};
use crate::go_native_owned_resource_lifecycle::Outcome;
use crate::hand_operations::{self,Database,EntryFlagsLookup};
use crate::reader::{AuxiliaryRootAuthority,LeafLookupProvenance};
use crate::vlog_read::ReadPtr;
use std::path::PathBuf;

type Owner=LocalResourceHandle<Database>;
fn hex_bytes(data:&[u8])->String{
    let mut out=String::with_capacity(data.len()*2);
    for b in data{use std::fmt::Write;write!(&mut out,"{b:02x}").unwrap();}
    out
}
fn env_u64(name:&str)->u64{
    std::env::var(name).expect("explicit physical auxiliary root identity").parse().expect("u64 root identity")
}
fn env_sha(name:&str)->[u8;32]{
    let text=std::env::var(name).expect("explicit physical auxiliary root SHA");
    assert_eq!(text.len(),64);
    assert!(text.bytes().all(|b|b.is_ascii_digit()||(b'a'..=b'f').contains(&b)));
    let mut out=[0;32];for i in 0..32{out[i]=u8::from_str_radix(&text[i*2..i*2+2],16).unwrap();}
    out
}
fn reads(owner:&Owner)->(Vec<ReadPtr>,Vec<(ReadPtr,[u8;32])>){
    with_local_resource_ref(owner,|lease|lease.with_state(hand_operations::auxiliary_take_reads_for_test)).unwrap()
}
fn exact_one_leaf_read(trace:(Vec<ReadPtr>,Vec<(ReadPtr,[u8;32])>),leaf:LeafLookupProvenance)->[u8;32]{
    let (requested,completed)=trace;
    let pointer=|p:ReadPtr|(p.file_id,p.offset,p.length);
    assert_eq!(requested.len(),1);assert_eq!(pointer(requested[0]),pointer(leaf.stored_leaf_pointer));
    assert_eq!(completed.len(),1);assert_eq!(pointer(completed[0].0),pointer(leaf.stored_leaf_pointer));
    assert_eq!((leaf.stored_leaf_pointer.file_id&0x7fffffff)>>23,255,"only the selected leaf log record");
    completed[0].1
}
fn error_equal(left:&InterfaceValue,right:&InterfaceValue)->bool{
    left.go_equal(right).expect("checked original error interface equality")
}
fn observe(owner:&Owner,key:&[u8],verify:bool,missing:&InterfaceValue){
    let (requested,completed)=reads(owner);assert!(requested.is_empty()&&completed.is_empty());
    let before=hand_operations::auxiliary_lower_call_count();
    let raw=with_local_resource_ref(owner,|lease|lease.with_state(|state|
        hand_operations::lookup_entry_flags(state,Some(key)))).expect("live explicit auxiliary state");
    let (found,flags,revision,leaf,row_or_insertion)=match raw{
        Outcome::Success(EntryFlagsLookup::Found{flags,revision,leaf,row})=>(true,Some(flags),Some(revision),leaf,row),
        Outcome::Success(EntryFlagsLookup::Missing{leaf,insertion_slot})=>(false,None,None,leaf,insertion_slot),
        _=>panic!("unsupported actual auxiliary lower entry observation"),
    };
    assert_eq!(hand_operations::auxiliary_lower_call_count(),before+1);
    let raw_sha=exact_one_leaf_read(reads(owner),leaf);
    let (has,err)=with_local_resource_projected_ref(owner,|projected|
        crate::ir_pkg_53_g_tree::s_108_g_Has(projected,Slice::literal(key.to_vec()))).expect("actual generated projected child lease");
    assert_eq!(hand_operations::auxiliary_lower_call_count(),before+2);
    let generated_sha=exact_one_leaf_read(reads(owner),leaf);
    assert_eq!(raw_sha,generated_sha);
    assert_eq!(leaf.checksum_checked,verify);
    println!("AUX_HAS_RUST_ROW {}",serde_json::json!({
        "key_hex":hex_bytes(key),"verify_checksums":verify,
        "actual_generated_has":has,"actual_generated_has_error_nil":error_equal(&err,&InterfaceValue::nil()),
        "actual_generated_has_error_missing":error_equal(&err,missing),
        "actual_raw_found":found,"actual_raw_flags":flags,"actual_raw_revision":revision,
        "actual_child_index":leaf.child_index,"actual_row_or_insertion":row_or_insertion,
        "actual_page_id":leaf.page_id,"actual_page_checksum":leaf.page_checksum,
        "actual_page_flags":leaf.page_flags,"actual_page_count":leaf.row_count,
        "actual_value_ptr_file_id":leaf.stored_leaf_pointer.file_id,"actual_value_ptr_offset":leaf.stored_leaf_pointer.offset,
        "actual_value_ptr_length":leaf.stored_leaf_pointer.length,"actual_leaf_page_sha256":hex_bytes(&raw_sha),
        "direct_lower_requested_leaf_records":1,"generated_child_requested_leaf_records":1,
        "actual_user_value_record_reads":0,
    }));
}
fn owner_guard(owner:&Owner,label:&str,closed:&InterfaceValue){
    let before=hand_operations::auxiliary_lower_call_count();
    let (has,err)=crate::ir_pkg_54_g_readonly::s_82_g_Has(owner.clone(),Slice::literal(b"aux-has/key/0000".to_vec()));
    let after=hand_operations::auxiliary_lower_call_count();
    assert_eq!(before,after,"actual generated owner guard must not invoke lower");
    println!("AUX_HAS_OWNER_GUARD {}",serde_json::json!({
        "label":label,"actual_generated_has":has,"actual_error_closed_identity":error_equal(&err,closed),
        "actual_error_nil":error_equal(&err,&InterfaceValue::nil()),"actual_lower_call_count_delta":after-before,
    }));
}

#[test]
#[ignore="explicit native-published auxiliary fixture only"]
fn actual_auxiliary_persisted_tombstone_generated_has(){
    // These are the complete actual grouped original generated initializer
    // frames containing the two canonical singleton roots, not the old app.
    crate::ir_pkg_53_g_tree::s_32_g_init_vars_53();
    crate::ir_pkg_54_g_readonly::s_33_g_init_vars_54();
    let missing=crate::ir_pkg_53_g_tree::s_382_g_ErrKeyNotFound.with(|slot|slot.load());
    let closed=crate::ir_pkg_54_g_readonly::s_386_g_ErrClosed.with(|slot|slot.load());
    assert!(!error_equal(&missing,&InterfaceValue::nil())&&!error_equal(&closed,&InterfaceValue::nil())&&!error_equal(&missing,&closed));
    let nil:Owner=Owner::default();
    owner_guard(&nil,"nil",&closed);
    let dir=PathBuf::from(std::env::var_os("RG_HAS_AUX_FIXTURE_DIR").expect("explicit fresh auxiliary DB fixture"));
    assert!(dir.is_absolute()&&dir.canonicalize().unwrap()==dir);
    let authority=AuxiliaryRootAuthority{
        auxiliary:env_u64("RG_HAS_AUX_ROOT_PAGE"),user:env_u64("RG_HAS_AUX_USER_ROOT"),system:env_u64("RG_HAS_AUX_SYSTEM_ROOT"),
        sequence:env_u64("RG_HAS_AUX_COMMIT_SEQ"),total_pages:env_u64("RG_HAS_AUX_TOTAL_PAGES"),
        physical_root_sha256:env_sha("RG_HAS_AUX_ROOT_SHA256"),
    };
    for verify in [true,false]{
        let state=hand_operations::open_auxiliary_component_test(&dir,verify,authority).expect("actual explicit auxiliary root admission");
        let owner=new_local_resource(state);let alias=owner.clone();
        for key in [b"aux-has/key/0000".as_slice(),b"aux-has/key/0001",b"aux-has/key/0075",b"aux-has/key/0075x",b"aux-has/key/9999"]{
            observe(&owner,key,verify,&missing);
        }
        let state=take_local_resource_state(&owner).expect("retire actual auxiliary owner").expect("live state");
        owner_guard(&alias,if verify{"retired-checksum"}else{"retired-no-checksum"},&closed);
        let (requested,completed)=hand_operations::auxiliary_take_reads_for_test(&state);
        assert!(requested.is_empty()&&completed.is_empty(),"retired owner cannot read auxiliary leaf/value");
        assert!(matches!(hand_operations::close(state),Outcome::Success(())));
    }
}
