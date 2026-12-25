//! Test-only assertions for the ordinary selected immutable snapshot result ABI.
//!
//! The independent qualifier supplies closures bound to the *actual generated*
//! operation symbols and the actual generated original source error globals.
//! There are no substitute wrapper functions, resource state, source error
//! constructors, raw host calls, or test-specific storage implementation here.
//! This explicitly is an internal Rust runtime/bridge test: backing/retirement
//! observations are NOT an admission of Go source address, cap, or after-close
//! observations. The untouched ordinary generated project remains separate.

#![forbid(unsafe_code)]

use crate::go_interface::InterfaceValue;
use crate::go_memory::Slice;
use crate::go_native_local_resource::{
    with_local_resource_ref, LocalResourceFault, LocalResourceHandle,
};

/// Values must be independently bound to the exact authored immutable input,
/// not derived from the generated command's output.
pub(crate) struct ReadonlySnapshotAbiInput<'a> {
    pub(crate) path: &'a [u8],
    pub(crate) invalid_geometry: i64,
    pub(crate) valid_geometry: i64,
    pub(crate) expected_count: u64,
    pub(crate) expected_first_view: &'a [u8],
}

fn assert_source_equal(actual: &InterfaceValue, root: &InterfaceValue) {
    assert!(!actual.is_nil());
    assert!(actual.go_equal(root).expect("actual selected comparable error family"));
}

/// Invoke through the same actual generated wrappers the ordinary lowered
/// source calls. The qualifier must identify and authenticate these bindings
/// against physical generated source and the exact per-operation root receipt.
/// It may only adapt ordinary by-value receiver sampling with a Ptr clone.
pub(crate) fn assert_readonly_snapshot_abi<S: 'static>(
    input: ReadonlySnapshotAbiInput<'_>,
    extent: &InterfaceValue,
    bounds: &InterfaceValue,
    open: impl Fn(Vec<u8>, i64) -> (LocalResourceHandle<S>, InterfaceValue),
    set_verify: impl Fn(&LocalResourceHandle<S>, bool),
    count: impl Fn(&LocalResourceHandle<S>) -> u64,
    read: impl Fn(&LocalResourceHandle<S>, u64) -> (Slice<u8>, InterfaceValue),
    close: impl Fn(&LocalResourceHandle<S>) -> InterfaceValue,
) {
    assert!(!extent.is_nil());
    assert!(!bounds.is_nil());
    assert!(!extent.go_equal(bounds).expect("actual distinct comparable source roots"));
    assert!(input.expected_count > 0);
    assert!(!input.expected_first_view.is_empty());

    // A separate independently source-proven constant failure before File
    // acquisition. No actual owner is created by the original operation.
    let (failed, extent_err) = open(input.path.to_vec(), input.invalid_geometry);
    assert!(failed.is_nil());
    assert_source_equal(&extent_err, extent);
    assert!(!extent_err.go_equal(bounds).expect("different original source roots"));

    // Actual ordinary construction, two real independently owned states,
    // one observed alias of the first stable sampled Ptr root.
    let (first, first_open_err) = open(input.path.to_vec(), input.valid_geometry);
    let (second, second_open_err) = open(input.path.to_vec(), input.valid_geometry);
    assert!(first_open_err.is_nil());
    assert!(second_open_err.is_nil());
    assert!(!first.is_nil());
    assert!(!second.is_nil());
    assert!(!first.same(&second));
    let alias = first.clone();
    assert!(alias.same(&first));
    set_verify(&first, true);
    set_verify(&second, true);
    assert_eq!(count(&first), input.expected_count);
    assert_eq!(count(&alias), input.expected_count);
    assert_eq!(count(&second), input.expected_count);

    // The same borrowed visible block returned through two actual sampled
    // aliases must be the same live initialized backing, not two detached
    // copies. Internal Rust element identity is tested, not a source grant.
    let (a, ae) = read(&first, 0);
    let (b, be) = read(&alias, 0);
    let (other, oe) = read(&second, 0);
    assert!(ae.is_nil() && be.is_nil() && oe.is_nil());
    assert!(!a.is_nil() && !b.is_nil() && !other.is_nil());
    assert_eq!(a.to_vec().as_slice(), input.expected_first_view);
    assert_eq!(b.to_vec().as_slice(), input.expected_first_view);
    assert_eq!(other.to_vec().as_slice(), input.expected_first_view);
    for offset in 0..a.len() {
        let first_element = a.index_place(offset).address();
        assert!(first_element.same(&b.index_place(offset).address()));
        assert!(!first_element.same(&other.index_place(offset).address()));
    }

    // Real original logical range errors, computed from this actual owner
    // and its measured count; no missing file or host fault injection.
    let invalid_id = count(&first);
    let (bad_a, bad_err_a) = read(&first, invalid_id);
    let (bad_b, bad_err_b) = read(&alias, invalid_id);
    assert!(bad_a.is_nil() && bad_b.is_nil());
    assert_source_equal(&bad_err_a, bounds);
    assert_source_equal(&bad_err_b, bounds);
    assert!(bad_err_a.go_equal(&bad_err_b).expect("same original bounds singleton"));
    assert!(!bad_err_a.go_equal(extent).expect("different original extent singleton"));

    // No successful view survives its owner's retirement. Verify actual
    // consumed owner state internally, never execute an original method
    // on a retired source resource. Safe std::fs::File Drop consumes the
    // actual user-owned File; no close errno/fault parity is claimed.
    drop((a, b, other, bad_a, bad_b));
    assert!(close(&first).is_nil());
    let retired = with_local_resource_ref(&alias, |receiver| receiver.with_state(|_| ()));
    assert!(matches!(retired, Err(LocalResourceFault::Retired)));

    // Retirement of one actual owner does not retire the distinct owner.
    let (still_live, still_live_err) = read(&second, 0);
    assert!(still_live_err.is_nil());
    assert!(!still_live.is_nil());
    assert_eq!(still_live.to_vec().as_slice(), input.expected_first_view);
    drop(still_live);
    assert!(close(&second).is_nil());
    let retired = with_local_resource_ref(&second, |receiver| receiver.with_state(|_| ()));
    assert!(matches!(retired, Err(LocalResourceFault::Retired)));
}
