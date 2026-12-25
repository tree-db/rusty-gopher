//! Versioned generic owner lifecycle bridge for checked generated adapters.
//!
//! This is not a Go declaration/type/provider admission or an error-identity
//! registry. The generated bridge supplies only the exact source-selected
//! receiver/retire policies and original source-error root role type.
//! Internal Busy/borrow/host faults never silently become Go errors.
//!
//! The older strict single-retire LocalResource API is unchanged. This layer
//! supports explicit source-checked idempotent retirement, ordinary/fresh
//! owned results, and an independently owned derived cursor whose private
//! parent is captured from the actual sampled generated pointer after the
//! hand constructor returns. No borrowed ResourceRef or interior state
//! reference becomes its persistent parent.

#![forbid(unsafe_code)]

use crate::go_memory::Slice;
use crate::go_native_local_resource::{
    LocalResourceFault, LocalResourceHandle, new_local_resource,
    take_local_resource_state, with_local_resource_ref,
};
use crate::go_native_readonly_snapshot::{LocalResourceOperationFault,LocalResourceOutcome};

pub(crate) type Outcome<T,R> = LocalResourceOutcome<T,R>;

/// Exact checked source roles to use for nil and retired receiver conditions.
/// The emitted source adapter, not a hand implementation or host failure,
/// determines these mappings. Busy always remains an unsupported fault.
pub(crate) struct ReceiverErrorPolicy<R> {
    pub(crate) nil: Option<R>,
    pub(crate) retired: Option<R>,
}

fn state_fault<T,R>(fault:LocalResourceFault,policy:ReceiverErrorPolicy<R>)->Outcome<T,R>{
    let root=match fault{
        LocalResourceFault::NilReceiver=>policy.nil,
        LocalResourceFault::Retired=>policy.retired,
        LocalResourceFault::BusyReceiver=>None,
    };
    match root {
        Some(role)=>Outcome::SourceError(role),
        None=>Outcome::Unsupported(LocalResourceOperationFault::State(fault)),
    }
}
fn checked_state_result<T,R>(result:Result<Outcome<T,R>,LocalResourceFault>,policy:ReceiverErrorPolicy<R>)->Outcome<T,R>{
    match result {Ok(outcome)=>outcome,Err(fault)=>state_fault(fault,policy)}
}

/// Scoped read of actual resource owner state. T is the explicit generated
/// selected result type. This does not grant any field access or source
/// escape not proved by the caller's actual checked operation contract.
pub(crate) fn checked_resource_read<S:'static,T,R>(
    handle:&LocalResourceHandle<S>,
    policy:ReceiverErrorPolicy<R>,
    invoke:impl for<'a> FnOnce(&'a S)->Outcome<T,R>,
)->Outcome<T,R>{
    checked_state_result(with_local_resource_ref(handle,|receiver|receiver.with_state(invoke)),policy)
}

/// Scoped same-owner mutation of actual resource state. No generated
/// callback, arbitrary reentry, state replacement, or borrowed state
/// reference may escape the checked hand invocation.
pub(crate) fn checked_resource_write<S:'static,T,R>(
    handle:&LocalResourceHandle<S>,
    policy:ReceiverErrorPolicy<R>,
    invoke:impl for<'a> FnOnce(&'a mut S)->Outcome<T,R>,
)->Outcome<T,R>{
    checked_state_result(with_local_resource_ref(handle,|receiver|receiver.with_state_mut(invoke)),policy)
}

/// The new retirement mode explicitly distinguishes source nil/repeated-close
/// behavior. The older single-retire bridge does not use this policy.
pub(crate) enum RetireAction<R>{
    Success,
    SourceError(R),
    Unsupported,
}
pub(crate) struct RetirePolicy<R>{
    pub(crate) nil:RetireAction<R>,
    pub(crate) retired:RetireAction<R>,
}
fn retire_action<R>(action:RetireAction<R>,fault:LocalResourceFault)->Outcome<(),R>{
    match action{
        RetireAction::Success=>Outcome::Success(()),
        RetireAction::SourceError(role)=>Outcome::SourceError(role),
        RetireAction::Unsupported=>Outcome::Unsupported(fault.into()),
    }
}

/// Take the one live state from the exact sampled owner before invoking its
/// hand retirement. Repeated/aliased retirement cannot invoke the old state
/// twice. Even if hand retirement fails, the source-selected owner remains
/// retired; this mode is only valid for source contracts with that behavior.
pub(crate) fn checked_idempotent_retire<S:'static,R>(
    handle:&LocalResourceHandle<S>,
    policy:RetirePolicy<R>,
    invoke:impl FnOnce(S)->Outcome<(),R>,
)->Outcome<(),R>{
    match take_local_resource_state(handle){
        Ok(Some(state))=>invoke(state),
        Ok(None)|Err(LocalResourceFault::Retired)=>retire_action(policy.retired,LocalResourceFault::Retired),
        Err(LocalResourceFault::NilReceiver)=>retire_action(policy.nil,LocalResourceFault::NilReceiver),
        Err(LocalResourceFault::BusyReceiver)=>Outcome::Unsupported(LocalResourceFault::BusyReceiver.into()),
    }
}

/// A derived resource header contains one privately captured parent pointer
/// plus the independent hand state. Neither its parent nor the inner cursor
/// may be extracted by hand code. The generated bridge is responsible for
/// proving this exact derived concrete type and interface upcast from source.
pub(crate) struct DerivedState<P:'static,C:'static>{
    parent:LocalResourceHandle<P>,
    cursor:C,
}
pub(crate) type DerivedHandle<P:'static,C:'static> = LocalResourceHandle<DerivedState<P,C>>;

/// Call the hand constructor on the live parent, release its scoped borrow,
/// THEN capture that exact sampled parent pointer in a new derived identity.
/// This does not permit a hand callback to choose a different owner or lend
/// the parent's state beyond the operation.
pub(crate) fn construct_derived_resource<P:'static,C:'static,R>(
    parent:&LocalResourceHandle<P>,
    policy:ReceiverErrorPolicy<R>,
    invoke:impl for<'a> FnOnce(&'a P)->Outcome<C,R>,
)->Outcome<DerivedHandle<P,C>,R>{
    match checked_resource_read(parent,policy,invoke){
        Outcome::Success(cursor)=>Outcome::Success(new_local_resource(DerivedState{
            parent:parent.clone(),cursor,
        })),
        Outcome::SourceError(role)=>Outcome::SourceError(role),
        Outcome::Unsupported(fault)=>Outcome::Unsupported(fault),
    }
}

/// Observe the same current derived state and original parent. Parent and
/// cursor conditions are separately source-selected. The hand operation
/// receives scoped views only; no Ptr or ResourceRef is exposed to it.
pub(crate) fn checked_derived_read<P:'static,C:'static,T,R>(
    handle:&DerivedHandle<P,C>,
    cursor_policy:ReceiverErrorPolicy<R>,
    parent_policy:ReceiverErrorPolicy<R>,
    invoke:impl for<'a,'b> FnOnce(&'a P,&'b C)->Outcome<T,R>,
)->Outcome<T,R>{
    checked_resource_read(handle,cursor_policy,|state|{
        checked_resource_read(&state.parent,parent_policy,|parent|invoke(parent,&state.cursor))
    })
}

/// Mutate the independent derived state while observing its original live
/// parent. Reentry/concurrency are not admitted by this scoped single-thread
/// resource boundary, even if a particular operation is read-only.
pub(crate) fn checked_derived_write<P:'static,C:'static,T,R>(
    handle:&DerivedHandle<P,C>,
    cursor_policy:ReceiverErrorPolicy<R>,
    parent_policy:ReceiverErrorPolicy<R>,
    invoke:impl for<'a,'b> FnOnce(&'a P,&'b mut C)->Outcome<T,R>,
)->Outcome<T,R>{
    checked_resource_write(handle,cursor_policy,|state|{
        let parent=&state.parent;
        let cursor=&mut state.cursor;
        checked_resource_read(parent,parent_policy,|p|invoke(p,cursor))
    })
}

/// Retire only the independent derived state. Parent identity is kept alive
/// until the hand cursor close returns. It is not implicitly retired. This
/// mode requires a checked source cursor-close contract independent of the
/// parent's live state (no arbitrary parent side effects).
pub(crate) fn checked_derived_retire<P:'static,C:'static,R>(
    handle:&DerivedHandle<P,C>,
    policy:RetirePolicy<R>,
    invoke:impl FnOnce(C)->Outcome<(),R>,
)->Outcome<(),R>{
    checked_idempotent_retire(handle,policy,|state|{
        let DerivedState{parent,cursor}=state;
        let result=invoke(cursor);
        drop(parent);
        result
    })
}

/// Explicit Go nil/non-nil owned byte result. This is not a borrowed page or
/// cursor view. The hand Vec is moved into one actual Go backing and Rust
/// allocator spare capacity is not exposed as a Go capacity observation.
pub(crate) enum OwnedBytes{
    Nil,
    NonNil(Vec<u8>),
}
pub(crate) fn materialize_owned_bytes(bytes:OwnedBytes)->Result<Slice<u8>,LocalResourceOperationFault>{
    match bytes{
        OwnedBytes::Nil=>Ok(Slice::default()),
        OwnedBytes::NonNil(values)=>{
            i64::try_from(values.len()).map_err(|_|LocalResourceOperationFault::Unsupported("owned bytes extent"))?;
            Ok(Slice::literal(values))
        }
    }
}

#[cfg(test)]
mod tests{
    use super::*;
    use std::cell::Cell;
    use std::rc::Rc;

    #[derive(Clone,Copy,Debug,PartialEq,Eq)]
    enum Role{Closed,CursorClosed,Failure}
    fn parent_policy()->ReceiverErrorPolicy<Role>{ReceiverErrorPolicy{nil:Some(Role::Closed),retired:Some(Role::Closed)}}
    fn cursor_policy()->ReceiverErrorPolicy<Role>{ReceiverErrorPolicy{nil:Some(Role::CursorClosed),retired:Some(Role::CursorClosed)}}
    fn idempotent()->RetirePolicy<Role>{RetirePolicy{nil:RetireAction::Success,retired:RetireAction::Success}}
    struct Root {values:Vec<Vec<u8>>, drops:Rc<Cell<u64>>}
    impl Drop for Root{fn drop(&mut self){self.drops.set(self.drops.get()+1);}}
    struct Cursor{index:usize,drops:Rc<Cell<u64>>}
    impl Drop for Cursor{fn drop(&mut self){self.drops.set(self.drops.get()+1);}}
    fn root(drops:&Rc<Cell<u64>>,byte:u8)->LocalResourceHandle<Root>{
        new_local_resource(Root{values:vec![vec![byte],vec![]],drops:drops.clone()})
    }
    #[test]
    fn exact_receiver_fault_roles_and_alias_idempotence(){
        let drops=Rc::new(Cell::new(0));
        let first=root(&drops,17);let alias=first.clone();let second=root(&drops,29);
        assert!(first.same(&alias));assert!(!first.same(&second));
        let nil:LocalResourceHandle<Root>=Default::default();
        assert!(matches!(checked_resource_read(&nil,parent_policy(),|_|Outcome::Success(())),Outcome::SourceError(Role::Closed)));
        assert!(matches!(checked_resource_read(&nil,ReceiverErrorPolicy::<Role>{nil:None,retired:Some(Role::Closed)},|_|Outcome::Success(())),
            Outcome::Unsupported(LocalResourceOperationFault::State(LocalResourceFault::NilReceiver))));
        assert!(matches!(checked_resource_write(&alias,parent_policy(),|s|{s.values[0][0]=31;Outcome::Success(())}),Outcome::Success(())));
        assert!(matches!(checked_resource_read(&first,parent_policy(),|s|Outcome::Success(s.values[0][0])),Outcome::Success(31)));
        assert!(matches!(checked_resource_read(&second,parent_policy(),|s|Outcome::Success(s.values[0][0])),Outcome::Success(29)));
        // Test deliberately attempts reentry, which valid selected hand
        // contracts prohibit, to prove Busy cannot masquerade as Closed.
        assert!(matches!(checked_resource_write(&first,parent_policy(),|_|{
            checked_resource_read(&alias,parent_policy(),|_|Outcome::Success(()))
        }),Outcome::Unsupported(LocalResourceOperationFault::State(LocalResourceFault::BusyReceiver))));
        assert!(matches!(checked_idempotent_retire(&nil,idempotent(),|_|panic!("nil state")),Outcome::Success(())));
        assert!(matches!(checked_idempotent_retire(&first,idempotent(),|state|{
            // Original owner is already retired; no borrow remains.
            assert!(matches!(checked_resource_read(&alias,parent_policy(),|_|Outcome::Success(())),Outcome::SourceError(Role::Closed)));
            drop(state);Outcome::SourceError(Role::Failure)
        }),Outcome::SourceError(Role::Failure)));
        assert_eq!(drops.get(),1);
        assert!(matches!(checked_idempotent_retire(&alias,idempotent(),|_|panic!("washed-out state")),Outcome::Success(())));
        assert!(matches!(checked_resource_read(&first,parent_policy(),|_|Outcome::Success(())),Outcome::SourceError(Role::Closed)));
        assert!(matches!(checked_idempotent_retire(&second,idempotent(),|_|Outcome::Success(())),Outcome::Success(())));
        assert_eq!(drops.get(),2);
        assert!(matches!(checked_idempotent_retire(&nil,RetirePolicy{nil:RetireAction::<Role>::Unsupported,retired:RetireAction::Success},
            |_|Outcome::Success(())),Outcome::Unsupported(LocalResourceOperationFault::State(LocalResourceFault::NilReceiver))));
        assert!(matches!(checked_idempotent_retire(&alias,RetirePolicy{nil:RetireAction::Success,retired:RetireAction::SourceError(Role::Failure)},
            |_|Outcome::Success(())),Outcome::SourceError(Role::Failure)));
    }
    #[test]
    fn derived_owner_retains_actual_parent_and_distinct_cursor_identity(){
        let rd=Rc::new(Cell::new(0));let cd=Rc::new(Cell::new(0));
        let owner=root(&rd,87);let alias=owner.clone();
        let other=root(&rd,13);
        let create=|p:&Root|{assert_eq!(p.values.len(),2);Outcome::Success(Cursor{index:0,drops:cd.clone()})};
        let cur=match construct_derived_resource(&owner,parent_policy(),create){
            Outcome::Success(v)=>v,_=>panic!("actual derived construction"),
        };
        let cur2=match construct_derived_resource(&other,parent_policy(),|_|Outcome::Success(Cursor{index:0,drops:cd.clone()})){
            Outcome::Success(v)=>v,_=>panic!("second actual derived construction"),
        };
        let c_alias=cur.clone();assert!(cur.same(&c_alias));assert!(!cur.same(&cur2));
        assert!(matches!(checked_derived_read(&cur,cursor_policy(),parent_policy(),|p,c|Outcome::Success(p.values[c.index][0])),Outcome::Success(87)));
        assert!(matches!(checked_derived_read(&cur2,cursor_policy(),parent_policy(),|p,c|Outcome::Success(p.values[c.index][0])),Outcome::Success(13)));
        assert!(matches!(checked_derived_write(&c_alias,cursor_policy(),parent_policy(),|_,c|{
            c.index+=1;Outcome::Success(())
        }),Outcome::Success(())));
        let empty=match checked_derived_read(&cur,cursor_policy(),parent_policy(),|p,c|Outcome::Success(OwnedBytes::NonNil(p.values[c.index].clone()))){
            Outcome::Success(v)=>materialize_owned_bytes(v).unwrap(),_=>panic!("actual derived current"),
        };
        assert!(!empty.is_nil());assert_eq!(empty.len(),0);
        // Original parent variable released; derived captures same owner Ptr
        // and therefore the independently constructed parent still exists.
        drop(owner);assert_eq!(rd.get(),0);
        assert!(matches!(checked_idempotent_retire(&alias,idempotent(),|_|Outcome::Success(())),Outcome::Success(())));
        assert_eq!(rd.get(),1);
        assert!(matches!(checked_derived_read(&cur,cursor_policy(),parent_policy(),|_,_|Outcome::Success(())),Outcome::SourceError(Role::Closed)));
        assert!(matches!(checked_derived_retire(&cur,idempotent(),|_|Outcome::Success(())),Outcome::Success(())));
        assert_eq!(cd.get(),1);
        assert!(matches!(checked_derived_write(&c_alias,cursor_policy(),parent_policy(),|_,_|Outcome::Success(())),Outcome::SourceError(Role::CursorClosed)));
        assert!(matches!(checked_derived_retire(&c_alias,idempotent(),|_|panic!("repeated cursor close")),Outcome::Success(())));
        assert!(matches!(construct_derived_resource(&alias,parent_policy(),|_|panic!("retired parent constructor")),Outcome::<DerivedHandle<Root,Cursor>,Role>::SourceError(Role::Closed)));
        assert!(matches!(checked_derived_retire(&cur2,idempotent(),|_|Outcome::Success(())),Outcome::Success(())));
        assert_eq!(cd.get(),2);assert_eq!(rd.get(),1);
        assert!(matches!(checked_idempotent_retire(&other,idempotent(),|_|Outcome::Success(())),Outcome::Success(())));
        assert_eq!(rd.get(),2);
    }
    #[test]
    fn owned_bytes_nil_empty_fresh_and_generated_copy_backing(){
        let nil=materialize_owned_bytes(OwnedBytes::Nil).unwrap();assert!(nil.is_nil());
        let empty=materialize_owned_bytes(OwnedBytes::NonNil(vec![])).unwrap();
        assert!(!empty.is_nil());assert_eq!(empty.len(),0);assert_eq!(empty.cap(),0);
        let mut data=Vec::with_capacity(128);data.extend_from_slice(&[3,5,7]);
        let fresh=materialize_owned_bytes(OwnedBytes::NonNil(data)).unwrap();
        assert_eq!(fresh.cap(),3);
        let other=materialize_owned_bytes(OwnedBytes::NonNil(vec![3,5,7])).unwrap();
        fresh.set(0,101);assert_eq!(other.to_vec(),vec![3,5,7]);
        assert!(!fresh.index_place(0).address().same(&other.index_place(0).address()));
        // This mirrors an actual generated Copy(dst) wrapper. Data fits
        // within the typed Go backing; growth policy must not be invoked.
        let dst=Slice::<u8>::make(0,8);let prior=dst.view(Some(0),Some(8),None);
        let out=dst.view(Some(0),Some(0),None).append_slice(&other,|_,_|panic!("within-capacity growth"));
        assert_eq!(out.len(),3);assert_eq!(out.cap(),8);
        assert!(out.index_place(0).address().same(&prior.index_place(0).address()));
        assert_eq!(prior.get(0),3);assert_eq!(prior.get(1),5);assert_eq!(prior.get(2),7);
    }
}
