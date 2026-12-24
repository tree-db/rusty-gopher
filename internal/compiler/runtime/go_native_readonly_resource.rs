//! Fixed-unit readonly file resource for an explicitly owned native adapter.
//!
//! This is not a Go package provider, mmap implementation, or type admission.
//! The checked adapter must supply original source-derived owner/view geometry,
//! immutable-file/readonly/lifetime/observer proof, real operation and error
//! ownership, and an explicit snapshot byte budget. No source is discovered
//! here. All methods below are private-to-crate bridge operations, not Go
//! methods or a grant to copy the original Go resource value.

use crate::go_memory::{Ptr, Slice};
use std::cell::RefCell;
use std::ffi::OsStr;
use std::fs::{File, Metadata};
use std::io;
use std::os::unix::ffi::OsStrExt;
use std::os::unix::fs::{FileExt, MetadataExt};
use std::path::Path;
use std::rc::Rc;

#[derive(Debug)]
pub(crate) enum ReadOnlyResourceError {
    Io(io::Error),
    InvalidLayout(&'static str),
    Allocation,
    ChangedDuringRead,
    NilHandle,
    Closed,
    OutOfBounds,
    BorrowConflict,
}

impl From<io::Error> for ReadOnlyResourceError {
    fn from(error: io::Error) -> Self {
        Self::Io(error)
    }
}

pub(crate) type ResourceResult<T> = Result<T, ReadOnlyResourceError>;

/// A declaration-bound semantic source error role, not an allocated Go
/// error or its identity. Only the exact generated operation bridge may
/// resolve an actually admitted role to the original shared error root.
/// Neither internal resource failures nor newly created text errors may
/// masquerade as one of these source identities.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(crate) enum ResourceSourceError {
    FileSize,
    OutOfBounds,
}

pub(crate) enum ResourceOutcome<T> {
    Success(T),
    SourceError(ResourceSourceError),
    Unsupported(ReadOnlyResourceError),
}

impl<T> From<ResourceResult<T>> for ResourceOutcome<T> {
    fn from(result: ResourceResult<T>) -> Self {
        match result {
            Ok(value) => Self::Success(value),
            Err(error) => Self::Unsupported(error),
        }
    }
}

/// One actual source-owned mapping extent, expressed in physical file bytes.
/// Separate owners have separate backing identities; windows of the same
/// owner must reuse the same live backing.
pub(crate) struct ReadOnlyOwnerExtent {
    pub(crate) file_offset: u64,
    pub(crate) bytes: u64,
}

/// One actual source chunk/window descriptor into an owner. Capacity is the
/// source descriptor's real capacity, not its visible length or Rust Vec
/// capacity. This may extend beyond the visible fixed units of this window.
pub(crate) struct ReadOnlyWindowExtent {
    pub(crate) owner: usize,
    pub(crate) first_unit: u64,
    pub(crate) units: u64,
    pub(crate) owner_offset: u64,
    pub(crate) visible_bytes: u64,
    pub(crate) capacity_bytes: u64,
}

/// This initial generic profile is a complete contiguous fixed-unit file,
/// with distinct contiguous owner extents and contiguous visible windows.
/// Arbitrary physical routing, holes, overlapping owners, remap/growth and
/// concurrent changes are deliberately not represented.
pub(crate) struct FixedUnitLayout {
    pub(crate) unit_bytes: u64,
    pub(crate) logical_units: u64,
    pub(crate) owners: Vec<ReadOnlyOwnerExtent>,
    pub(crate) windows: Vec<ReadOnlyWindowExtent>,
}

#[derive(Clone, Copy, PartialEq, Eq)]
struct FileStamp {
    device: u64,
    inode: u64,
    bytes: u64,
    modified: i64,
    modified_ns: i64,
    changed: i64,
    changed_ns: i64,
}

fn regular_stamp(metadata: Metadata) -> ResourceResult<FileStamp> {
    if !metadata.is_file() {
        return Err(ReadOnlyResourceError::InvalidLayout("not a regular file"));
    }
    Ok(FileStamp {
        device: metadata.dev(),
        inode: metadata.ino(),
        bytes: metadata.len(),
        modified: metadata.mtime(),
        modified_ns: metadata.mtime_nsec(),
        changed: metadata.ctime(),
        changed_ns: metadata.ctime_nsec(),
    })
}

fn checked_end(start: u64, bytes: u64) -> ResourceResult<u64> {
    start
        .checked_add(bytes)
        .ok_or(ReadOnlyResourceError::InvalidLayout("byte extent overflow"))
}

fn checked_bytes(units: u64, unit_bytes: u64) -> ResourceResult<u64> {
    units
        .checked_mul(unit_bytes)
        .ok_or(ReadOnlyResourceError::InvalidLayout("unit extent overflow"))
}

fn go_int(bytes: u64) -> ResourceResult<i64> {
    i64::try_from(bytes)
        .map_err(|_| ReadOnlyResourceError::InvalidLayout("Go int extent overflow"))
}

fn host_len(bytes: u64) -> ResourceResult<usize> {
    usize::try_from(bytes)
        .map_err(|_| ReadOnlyResourceError::InvalidLayout("host extent overflow"))
}

impl FixedUnitLayout {
    fn validate(&self, physical_bytes: u64, max_snapshot_bytes: u64) -> ResourceResult<()> {
        if self.unit_bytes == 0
            || physical_bytes == 0
            || physical_bytes > max_snapshot_bytes
            || physical_bytes % self.unit_bytes != 0
        {
            return Err(ReadOnlyResourceError::InvalidLayout(
                "unsupported physical unit extent or snapshot budget",
            ));
        }
        let _ = host_len(physical_bytes)?;
        let _ = go_int(physical_bytes)?;
        let physical_units = physical_bytes / self.unit_bytes;
        if self.logical_units > physical_units || self.owners.is_empty() || self.windows.is_empty() {
            return Err(ReadOnlyResourceError::InvalidLayout(
                "unsupported logical or mapping extent",
            ));
        }
        let mut next_owner_offset = 0;
        for owner in &self.owners {
            if owner.file_offset != next_owner_offset
                || owner.bytes == 0
                || owner.bytes % self.unit_bytes != 0
            {
                return Err(ReadOnlyResourceError::InvalidLayout(
                    "unsupported mapping-owner geometry",
                ));
            }
            next_owner_offset = checked_end(owner.file_offset, owner.bytes)?;
            if next_owner_offset > physical_bytes {
                return Err(ReadOnlyResourceError::InvalidLayout("owner beyond physical file"));
            }
        }
        if next_owner_offset != physical_bytes {
            return Err(ReadOnlyResourceError::InvalidLayout("incomplete physical owners"));
        }
        let mut next_unit = 0;
        for window in &self.windows {
            if window.first_unit != next_unit || window.units == 0 {
                return Err(ReadOnlyResourceError::InvalidLayout(
                    "unsupported visible window ordering",
                ));
            }
            let owner = self
                .owners
                .get(window.owner)
                .ok_or(ReadOnlyResourceError::InvalidLayout("unknown window owner"))?;
            let visible_bytes = checked_bytes(window.units, self.unit_bytes)?;
            let physical_offset = checked_bytes(window.first_unit, self.unit_bytes)?;
            if visible_bytes != window.visible_bytes
                || window.visible_bytes > window.capacity_bytes
                || checked_end(window.owner_offset, window.capacity_bytes)? > owner.bytes
                || checked_end(owner.file_offset, window.owner_offset)? != physical_offset
            {
                return Err(ReadOnlyResourceError::InvalidLayout(
                    "different physical window offset, length or capacity",
                ));
            }
            next_unit = checked_end(window.first_unit, window.units)?;
            if next_unit > physical_units {
                return Err(ReadOnlyResourceError::InvalidLayout("window beyond physical file"));
            }
        }
        if next_unit != physical_units {
            return Err(ReadOnlyResourceError::InvalidLayout("incomplete physical windows"));
        }
        Ok(())
    }
}

/// A pending real read-only file, not yet a represented native resource.
/// The adapter obtains the physical extent from this exact opened file and
/// supplies its source-proved layout. Installing the layout consumes this
/// owner; no second path lookup or per-window reopen.
pub(crate) struct PendingReadOnlyFile {
    file: File,
    initial: FileStamp,
}

impl PendingReadOnlyFile {
    pub(crate) fn open(path_bytes: &[u8]) -> ResourceResult<Self> {
        // Unix Go strings are raw bytes. Do not require valid UTF-8 or
        // substitute a different path. This module's initial use must
        // establish the exact native target and source/file custody.
        let path = Path::new(OsStr::from_bytes(path_bytes));
        let file = File::open(path)?;
        let initial = regular_stamp(file.metadata()?)?;
        Ok(Self { file, initial })
    }

    pub(crate) fn physical_bytes(&self) -> u64 {
        self.initial.bytes
    }

    pub(crate) fn finish(
        self,
        layout: FixedUnitLayout,
        max_snapshot_bytes: u64,
        verify_on_read: bool,
    ) -> ResourceResult<ReadOnlyResourceHandle> {
        layout.validate(self.initial.bytes, max_snapshot_bytes)?;
        if regular_stamp(self.file.metadata()?)? != self.initial {
            return Err(ReadOnlyResourceError::ChangedDuringRead);
        }

        let mut owners = Vec::new();
        owners
            .try_reserve_exact(layout.owners.len())
            .map_err(|_| ReadOnlyResourceError::Allocation)?;
        for owner in &layout.owners {
            let len = host_len(owner.bytes)?;
            let mut values = Vec::new();
            values
                .try_reserve_exact(len)
                .map_err(|_| ReadOnlyResourceError::Allocation)?;
            values.resize(len, 0);
            // Read once into the real backing of this original owner.
            // This safe immutable-file profile is NOT live mmap parity;
            // a whole-probe immutable input/observer proof remains needed.
            self.file.read_exact_at(&mut values, owner.file_offset)?;
            owners.push(Slice::literal(values));
        }
        if regular_stamp(self.file.metadata()?)? != self.initial {
            return Err(ReadOnlyResourceError::ChangedDuringRead);
        }

        let mut windows = Vec::new();
        windows
            .try_reserve_exact(layout.windows.len())
            .map_err(|_| ReadOnlyResourceError::Allocation)?;
        for window in &layout.windows {
            let backing = owners
                .get(window.owner)
                .ok_or(ReadOnlyResourceError::InvalidLayout("different window owner"))?;
            let low = go_int(window.owner_offset)?;
            let high = go_int(checked_end(window.owner_offset, window.visible_bytes)?)?;
            let max = go_int(checked_end(window.owner_offset, window.capacity_bytes)?)?;
            // Same owner descriptor, real original offset/length/capacity.
            // Distinct windows can alias the backing/tail of one owner.
            let view = backing.view(Some(low), Some(high), Some(max));
            windows.push(Window { first_unit: window.first_unit, units: window.units, view });
        }

        let state = ResourceState {
            file: Some(self.file),
            owners,
            windows,
            unit_bytes: layout.unit_bytes,
            logical_units: layout.logical_units,
            verify_on_read,
            closed: false,
        };
        // Exactly one stable outer Place for this successfully installed
        // resource. All generated pointer aliases clone this same Ptr.
        Ok(Ptr::new(ReadOnlyResourceHeader(Rc::new(RefCell::new(state)))))
    }
}

struct Window {
    first_unit: u64,
    units: u64,
    view: Slice<u8>,
}

struct ResourceState {
    file: Option<File>,
    owners: Vec<Slice<u8>>,
    windows: Vec<Window>,
    unit_bytes: u64,
    logical_units: u64,
    verify_on_read: bool,
    closed: bool,
}

impl ResourceState {
    fn require_open(&self) -> ResourceResult<()> {
        if self.closed || self.file.is_none() {
            return Err(ReadOnlyResourceError::Closed);
        }
        Ok(())
    }
}

/// Clone is only an internal adapter header over the same owned resource,
/// never a copy of its File or the original Go nominal resource value.
/// Actual typed admission must forbid Go whole-resource values/projections;
/// only the selected pointer handle/approved direct operations may see this.
#[derive(Clone)]
pub(crate) struct ReadOnlyResourceHeader(Rc<RefCell<ResourceState>>);

pub(crate) type ReadOnlyResourceHandle = Ptr<ReadOnlyResourceHeader>;

fn sample_header(handle: &ReadOnlyResourceHandle) -> ResourceResult<ReadOnlyResourceHeader> {
    if handle.is_nil() {
        return Err(ReadOnlyResourceError::NilHandle);
    }
    // The actual selected operation receives the already sampled Ptr.
    // Ordinary Place::load clones only this private header, not File state.
    Ok(handle.deref_place().load())
}

fn logical_count(handle: &ReadOnlyResourceHandle) -> ResourceResult<u64> {
    let header = sample_header(handle)?;
    let state = header.0.try_borrow().map_err(|_| ReadOnlyResourceError::BorrowConflict)?;
    state.require_open()?;
    Ok(state.logical_units)
}

fn set_verify_on_read(
    handle: &ReadOnlyResourceHandle,
    value: bool,
) -> ResourceResult<()> {
    let header = sample_header(handle)?;
    let mut state = header.0.try_borrow_mut().map_err(|_| ReadOnlyResourceError::BorrowConflict)?;
    state.require_open()?;
    state.verify_on_read = value;
    Ok(())
}

fn verify_on_read(handle: &ReadOnlyResourceHandle) -> ResourceResult<bool> {
    let header = sample_header(handle)?;
    let state = header.0.try_borrow().map_err(|_| ReadOnlyResourceError::BorrowConflict)?;
    state.require_open()?;
    Ok(state.verify_on_read)
}

/// Return the real shared view of the requested logical unit. This is a
/// two-index view on the already initialized source chunk descriptor:
/// capacity is the remaining descriptor capacity, not unit size. No
/// allocation, reread, checksum, or detached copy on Get.
fn get(
    handle: &ReadOnlyResourceHandle,
    unit: u64,
) -> ResourceResult<Slice<u8>> {
    let header = sample_header(handle)?;
    let state = header.0.try_borrow().map_err(|_| ReadOnlyResourceError::BorrowConflict)?;
    state.require_open()?;
    if unit >= state.logical_units {
        return Err(ReadOnlyResourceError::OutOfBounds);
    }
    let window = state
        .windows
        .iter()
        .find(|w| unit >= w.first_unit && unit - w.first_unit < w.units)
        .ok_or(ReadOnlyResourceError::OutOfBounds)?;
    let low = checked_bytes(unit - window.first_unit, state.unit_bytes)?;
    let high = checked_end(low, state.unit_bytes)?;
    let lo = go_int(low)?;
    let hi = go_int(high)?;
    if hi > window.view.len() {
        return Err(ReadOnlyResourceError::OutOfBounds);
    }
    // The returned header can outlive this internal borrow. It must not
    // escape the admitted readonly source lifetime or back the original
    // decoder's canonicalization writes. Actual IR/use proof is mandatory.
    Ok(window.view.view(Some(lo), Some(hi), None))
}

/// End the real successful readonly resource lifetime and release its owned
/// File and retained backing descriptors outside the state borrow. The
/// ordinary selected proof must establish no post-retirement use of escaped
/// Slice clones, no arbitrary Go callback under borrow, and exact supported
/// close semantics. std::fs::File drop releases the file owner; it does not
/// report arbitrary OS close syscall errors. These internal errors are not
/// Go error-interface identities or a claim of fault parity.
fn retire(handle: &ReadOnlyResourceHandle) -> ResourceResult<()> {
    let header = sample_header(handle)?;
    let (file, owners, windows) = {
        let mut state = header.0.try_borrow_mut().map_err(|_| ReadOnlyResourceError::BorrowConflict)?;
        state.require_open()?;
        let file = state.file.take().ok_or(ReadOnlyResourceError::Closed)?;
        state.closed = true;
        (file, std::mem::take(&mut state.owners), std::mem::take(&mut state.windows))
    };
    drop(windows);
    drop(owners);
    drop(file);
    Ok(())
}

/// Invocation-local receiver capability for a trusted handwritten resource
/// method. The generated call samples the actual stable Ptr once, then
/// lends only this scoped reference. No raw pointer/Place/header accessor,
/// Clone, or whole resource read/write API. The owned method result may
/// contain a specifically admitted Slice view, not this borrowed receiver.
pub(crate) struct ReadOnlyResourceRef<'a> {
    handle: &'a ReadOnlyResourceHandle,
}

pub(crate) fn with_resource_ref<R>(
    handle: &ReadOnlyResourceHandle,
    call: impl for<'a> FnOnce(ReadOnlyResourceRef<'a>) -> R,
) -> R {
    // No state borrow is held while entering handwritten code.
    call(ReadOnlyResourceRef { handle })
}

impl ReadOnlyResourceRef<'_> {
    pub(crate) fn logical_count(&self) -> ResourceResult<u64> {
        logical_count(self.handle)
    }

    pub(crate) fn set_verify_on_read(&self, value: bool) -> ResourceResult<()> {
        set_verify_on_read(self.handle, value)
    }

    pub(crate) fn verify_on_read(&self) -> ResourceResult<bool> {
        verify_on_read(self.handle)
    }

    pub(crate) fn get(&self, unit: u64) -> ResourceResult<Slice<u8>> {
        get(self.handle, unit)
    }

    pub(crate) fn retire(&self) -> ResourceResult<()> {
        retire(self.handle)
    }
}
