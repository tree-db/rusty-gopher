#[path="go_shared_memory.rs"]
mod go_shared_memory;
#[path="go_channel_generic.rs"]
mod go_channel;

use go_shared_memory::{SharedPlace, SharedPtr, SharedValue, structural};
use go_channel::Chan;
use std::sync::{Arc,atomic::{AtomicBool,Ordering}};
use std::panic::{catch_unwind,AssertUnwindSafe};

struct Inner { a:[i64;3] }
impl structural::Sealed for Inner {}
impl SharedValue for Inner {
    fn go_copy(&self)->Self { Self{a:self.a.go_copy()} }
}
struct Record { n:i64, inner:Inner }
impl structural::Sealed for Record {}
impl SharedValue for Record {
    fn go_copy(&self)->Self { Self{n:self.n, inner:self.inner.go_copy()} }
}
fn record(n:i64,a:[i64;3])->Record { Record{n,inner:Inner{a}} }
fn nested(root:&SharedPlace<Record>,index:i64)->SharedPlace<i64>{
    root.field(1,|r|&r.inner,|r|&mut r.inner)
        .field(0,|v|&v.a,|v|&mut v.a).index_place(index)
}

#[test]
fn aliases_and_nested_projection_stay_live_after_root_replacement(){
    let root=SharedPlace::new(record(1,[2,3,4]));
    let p=root.address();
    let alias=p.clone();
    let a=root.field(0,|r|&r.n,|r|&mut r.n).address();
    let b=nested(&alias.deref_place(),1).address();
    assert!(p==alias);
    assert!(a==root.field(0,|r|&r.n,|r|&mut r.n).address());
    assert!(b==nested(&root,1).address());
    assert!(b!=nested(&root,2).address());
    assert!(p!=SharedPtr::new(record(1,[2,3,4])));
    assert_eq!(b.diagnostic_address_bytes(),nested(&root,1).address().diagnostic_address_bytes());
    assert_ne!(b.diagnostic_address_bytes(),nested(&root,2).address().diagnostic_address_bytes());
    root.store(record(9,[10,11,12]));
    assert_eq!(a.deref_place().load(),9);
    assert_eq!(b.deref_place().load(),11);
    b.deref_place().store(77);
    assert_eq!(root.load().inner.a,[10,77,12]);
    a.deref_place().store(13);
    assert_eq!(alias.deref_place().load().n,13);
}

#[test]
fn actual_channel_transfer_preserves_pointer_alias_and_thread_safety(){
    fn send_sync<T:Send+Sync>(){}
    send_sync::<SharedPlace<Record>>();
    send_sync::<SharedPtr<Record>>();
    send_sync::<Chan<SharedPtr<Record>>>();
    let root=SharedPlace::new(record(1,[2,3,4]));
    let p=root.address();
    let input=Chan::<SharedPtr<Record>>::make(0);
    let ack=Chan::<SharedPtr<Record>>::make(0);
    let from=input.clone();
    let to=ack.clone();
    let worker=std::thread::spawn(move||{
        let(q,ok)=from.recv();assert!(ok);
        q.deref_place().field(0,|r|&r.n,|r|&mut r.n).store(21);
        nested(&q.deref_place(),2).store(43);
        to.send(q);
    });
    input.send(p.clone());
    let(returned,ok)=ack.recv();assert!(ok&&returned==p);
    worker.join().unwrap();
    assert_eq!(root.load().n,21);
    assert_eq!(root.load().inner.a,[2,3,43]);
    let projection=nested(&root,0).address();
    let child=projection.clone();
    std::thread::spawn(move||child.deref_place().store(65)).join().unwrap();
    assert_eq!(nested(&root,0).load(),65);
}

#[test]
fn structural_value_copy_preserves_pointer_fields_not_pointee_snapshot(){
    struct Envelope { link:SharedPtr<i64>, count:i64 }
    impl structural::Sealed for Envelope {}
    impl SharedValue for Envelope {
        fn go_copy(&self)->Self { Self{link:self.link.go_copy(),count:self.count} }
    }
    let p=SharedPtr::new(4i64);
    let local=SharedPlace::new(Envelope{link:p.clone(),count:7});
    let copy=local.load();
    local.field(1,|e|&e.count,|e|&mut e.count).store(9);
    copy.link.deref_place().store(22);
    assert_eq!(copy.count,7);
    assert_eq!(local.load().count,9);
    assert!(local.load().link==copy.link);
    assert_eq!(p.deref_place().load(),22);
    local.store(Envelope{link:SharedPtr::new(5),count:10});
    assert!(local.load().link!=copy.link);
    assert_eq!(copy.link.deref_place().load(),22);
}

#[test]
fn nil_and_bounds_are_deferred_to_actual_place_access(){
    let nil=SharedPtr::<i64>::default();
    assert!(nil.is_nil()&&nil==nil.clone());
    assert!(nil!=SharedPtr::new(0));
    assert_eq!(nil.diagnostic_address_bytes(),b"0x0");
    let invalid=nil.deref_place();
    assert!(catch_unwind(AssertUnwindSafe(||invalid.load())).is_err());
    assert!(catch_unwind(AssertUnwindSafe(||invalid.store(1))).is_err());
    assert!(catch_unwind(AssertUnwindSafe(||invalid.address())).is_err());
    let root=SharedPlace::new([1i64,2,3]);
    for index in [-1,3]{
        let invalid=root.index_place(index);
        assert!(catch_unwind(AssertUnwindSafe(||invalid.load())).is_err());
        assert!(catch_unwind(AssertUnwindSafe(||invalid.store(9))).is_err());
    }
    root.index_place(1).store(12);
    assert_eq!(root.load(),[1,12,3]);
}

#[test]
fn displaced_drop_reenters_after_shared_lock_released(){
    struct Probe(Option<Box<dyn FnOnce()+Send>>);
    impl Drop for Probe {
        fn drop(&mut self){if let Some(f)=self.0.take(){f()}}
    }
    let root=SharedPlace::new(Probe(None));
    let alias=root.clone();
    let called=Arc::new(AtomicBool::new(false));
    let signal=called.clone();
    root.store(Probe(Some(Box::new(move||{
        alias.validate(); // would deadlock if old value dropped under the lock
        signal.store(true,Ordering::SeqCst);
    }))));
    root.store(Probe(None));
    assert!(called.load(Ordering::SeqCst));
}

#[test]
fn zero_sized_pointees_refuse_at_non_nil_construction_not_comparison(){
    fn zero_pointee<T>(f: impl FnOnce()->T) {
        let panic=catch_unwind(AssertUnwindSafe(f)).err().expect("non-nil zero-sized pointer unexpectedly constructed");
        let message=panic.downcast_ref::<&str>().copied().or_else(||panic.downcast_ref::<String>().map(String::as_str));
        assert_eq!(message,Some("zero-sized pointee outside shared prototype"));
    }
    zero_pointee(|| SharedPtr::new([0i64;0]));
    let zero=SharedPlace::new([0i64;0]);
    assert_eq!(zero.load(),[]);
    zero.store([]);
    zero_pointee(|| zero.address());
    struct Container { zero:[i64;0], live:i64 }
    let owner=SharedPlace::new(Container{zero:[],live:7});
    zero_pointee(|| owner.field(0,|v|&v.zero,|v|&mut v.zero).address());
    let live=owner.field(1,|v|&v.live,|v|&mut v.live).address();
    assert!(live==live.clone()); assert_eq!(live.deref_place().load(),7);
    let zero_array=SharedPlace::new([[0i64;0];2]);
    zero_pointee(|| zero_array.index_place(1).address());
    let nil=SharedPtr::<[i64;0]>::default();
    assert!(nil.is_nil()&&nil==nil.clone());
    assert_eq!(nil.diagnostic_address_bytes(),b"0x0");
}
