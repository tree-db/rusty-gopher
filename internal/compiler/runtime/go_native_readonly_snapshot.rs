//! Narrow mediator for a user-owned immutable snapshot and explicit resource outcomes.
//!
//! The source-selected hand state owns its actual file and snapshot. The runtime
//! only moves the initialized snapshot into one stable Go backing and returns
//! checked windows over that same backing. No file/path opening, read, verify,
//! Close, error-source selection, or resource-lifetime proof lives here.
//!
//! These snapshots describe the complete visible bytes, not an unproved Go
//! allocator capacity (for example, io.ReadAll's backing capacity). A caller
//! profile must prove the source cannot observe capacity, reslice beyond the
//! original visible window, mutate or expose an element address, or retain a
//! returned view after retirement. The generated Slice remains the ordinary
//! mutable Go descriptor; the source/IR observer proof, not Rust visibility,
//! must fence its use. Trusted hand Rust is not sandboxed by crate visibility.

#![forbid(unsafe_code)]

use crate::go_memory::Slice;
use crate::go_native_local_resource::LocalResourceFault;

/// Internal representation faults, never original Go errors.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(crate) enum ReadonlySnapshotFault {
    Extent,
    Range,
}

/// An independently owned, initialized complete visible byte snapshot.
/// The owned Vec is moved into one actual Go backing; no cloning of the
/// backing for every view, no uninitialized capacity, no raw handle accessor.
pub(crate) struct ReadonlyBytes {
    backing: Slice<u8>,
}

impl ReadonlyBytes {
    pub(crate) fn from_snapshot(values: Vec<u8>) -> Result<Self, ReadonlySnapshotFault> {
        i64::try_from(values.len()).map_err(|_| ReadonlySnapshotFault::Extent)?;
        Ok(Self {
            backing: Slice::literal(values),
        })
    }

    pub(crate) fn len(&self) -> u64 {
        // The constructor established a representable nonnegative Go int.
        self.backing.len() as u64
    }

    /// Same backing and actual visible range, including a nonnil empty
    /// window. The remaining initialized extent is represented by Slice;
    /// it is not a claim about the original allocator tail/capacity.
    pub(crate) fn view(
        &self,
        start: u64,
        len: u64,
    ) -> Result<ReadonlyByteView, ReadonlySnapshotFault> {
        let end = start.checked_add(len).ok_or(ReadonlySnapshotFault::Range)?;
        if end > self.len() {
            return Err(ReadonlySnapshotFault::Range);
        }
        let low = i64::try_from(start).map_err(|_| ReadonlySnapshotFault::Range)?;
        let high = i64::try_from(end).map_err(|_| ReadonlySnapshotFault::Range)?;
        Ok(ReadonlyByteView {
            backing: self.backing.view(Some(low), Some(high), None),
        })
    }
}

/// A read-only view capability for a trusted hand operation. It is neither
/// Clone nor an owned raw Slice/Ptr, and it exposes no write/address/tail API.
/// Any source-approved generated transfer uses only the explicit consumer
/// below. The complete selected lifetime proof is still required.
pub(crate) struct ReadonlyByteView {
    backing: Slice<u8>,
}

impl ReadonlyByteView {
    pub(crate) fn len(&self) -> u64 {
        self.backing.len() as u64
    }

    /// Observe one initialized visible byte (e.g. an operation's checksum).
    pub(crate) fn get(&self, index: u64) -> Option<u8> {
        if index >= self.len() {
            return None;
        }
        let index = i64::try_from(index).ok()?;
        Some(self.backing.get(index))
    }
}

/// The explicit generated result bridge consumes the exact returned view
/// and transfers its same descriptor, not a detached copy or fresh backing.
/// This is legal only with the final source-selected readonly-view proof.
/// Do not expose or call this from a hand implementation's unapproved path.
pub(crate) fn materialize_readonly_view(view: ReadonlyByteView) -> Slice<u8> {
    view.backing
}

/// Internal faults are not source Go errors. In particular, a host file,
/// metadata, read, allocation-profile or close failure must not turn into a
/// guessed error singleton, nil, or successful result.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(crate) enum LocalResourceOperationFault {
    State(LocalResourceFault),
    View(ReadonlySnapshotFault),
    Unsupported(&'static str),
}

impl From<LocalResourceFault> for LocalResourceOperationFault {
    fn from(fault: LocalResourceFault) -> Self {
        Self::State(fault)
    }
}

impl From<ReadonlySnapshotFault> for LocalResourceOperationFault {
    fn from(fault: ReadonlySnapshotFault) -> Self {
        Self::View(fault)
    }
}

/// T is the explicit success payload: e.g. user State, ReadonlyByteView,
/// a scalar or (). R is the compiler-generated closed enum of exactly
/// selected original error root roles (or uninhabited for nil-only).
///
/// Only the generated bridge can map SourceError(R) to its independently
/// proven canonical original error identity. Unsupported is never mapped
/// to a Go error. A new source error or arbitrary interface value cannot
/// be constructed through this protocol.
pub(crate) enum LocalResourceOutcome<T, R> {
    Success(T),
    SourceError(R),
    Unsupported(LocalResourceOperationFault),
}

impl<T, R> LocalResourceOutcome<T, R> {
    /// Flatten the scoped same-state access result without confusing an
    /// internal borrow/retirement fault with a source error.
    pub(crate) fn from_state(result: Result<Self, LocalResourceFault>) -> Self {
        match result {
            Ok(outcome) => outcome,
            Err(fault) => Self::Unsupported(fault.into()),
        }
    }
}

impl<T, R> From<Result<T, LocalResourceOperationFault>> for LocalResourceOutcome<T, R> {
    fn from(result: Result<T, LocalResourceOperationFault>) -> Self {
        match result {
            Ok(value) => Self::Success(value),
            Err(fault) => Self::Unsupported(fault),
        }
    }
}

// Source-only neutral contract unit. The same-backing address check is
// internal runtime evidence, not an admission of source pointer observation.
#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn readonly_windows_share_one_backing_and_validate_visible_extent() {
        let snapshot = ReadonlyBytes::from_snapshot(vec![7, 11, 13, 17]).unwrap();
        let first = snapshot.view(0, 3).unwrap();
        let second = snapshot.view(1, 3).unwrap();
        assert_eq!(first.len(), 3);
        assert_eq!(first.get(1), Some(11));
        assert_eq!(first.get(3), None);
        assert_eq!(second.get(2), Some(17));
        assert!(matches!(snapshot.view(3, 2), Err(ReadonlySnapshotFault::Range)));
        assert!(matches!(snapshot.view(u64::MAX, 2), Err(ReadonlySnapshotFault::Range)));
        let empty = materialize_readonly_view(snapshot.view(4, 0).unwrap());
        assert!(!empty.is_nil());
        assert_eq!(empty.len(), 0);

        let a = materialize_readonly_view(first);
        let b = materialize_readonly_view(second);
        assert!(a.index_place(1).address().same(&b.index_place(0).address()));
        assert_eq!(a.to_vec(), vec![7, 11, 13]);
        assert_eq!(b.to_vec(), vec![11, 13, 17]);

        let other = ReadonlyBytes::from_snapshot(vec![7, 11, 13, 17]).unwrap();
        let c = materialize_readonly_view(other.view(1, 3).unwrap());
        assert!(!a.index_place(1).address().same(&c.index_place(0).address()));
    }

    #[test]
    fn checked_source_root_outcome_is_not_a_state_or_view_fault() {
        #[derive(Clone, Copy, Debug, PartialEq, Eq)]
        enum OriginalRoot { Extent, Bounds }

        let root = LocalResourceOutcome::<(), OriginalRoot>::SourceError(OriginalRoot::Extent);
        assert!(matches!(root, LocalResourceOutcome::SourceError(OriginalRoot::Extent)));
        let bounds = LocalResourceOutcome::<(), OriginalRoot>::from_state(
            Ok(LocalResourceOutcome::SourceError(OriginalRoot::Bounds)),
        );
        assert!(matches!(bounds, LocalResourceOutcome::SourceError(OriginalRoot::Bounds)));
        let retired = LocalResourceOutcome::<(), OriginalRoot>::from_state(
            Err(LocalResourceFault::Retired),
        );
        assert!(matches!(retired, LocalResourceOutcome::Unsupported(
            LocalResourceOperationFault::State(LocalResourceFault::Retired)
        )));

        let failed: Result<u8, LocalResourceOperationFault> =
            Err(ReadonlySnapshotFault::Range.into());
        let checked = LocalResourceOutcome::<u8, OriginalRoot>::from(failed);
        assert!(matches!(checked, LocalResourceOutcome::Unsupported(
            LocalResourceOperationFault::View(ReadonlySnapshotFault::Range)
        )));
        let success = LocalResourceOutcome::<u8, OriginalRoot>::from(Ok(17));
        assert!(matches!(success, LocalResourceOutcome::Success(17)));
    }
}
