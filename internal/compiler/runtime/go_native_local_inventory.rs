//! Bounded generic local regular-file inventory kernel for explicit
//! handwritten resource adapters. Raw Unix names, complete sorted
//! directory listing, one read-only open and one handle size sample,
//! stable shared owner identity, no path restat or detached fake files.
//!
//! This module does not select a Go type/declaration, provide a
//! filename parser, authorize a directory, interpret a host error as a
//! Go error, or claim concurrent path/symlink mutation or close errno
//! parity. The checked source/hand ownership/profile and actual
//! provider/observer/close proofs belong to the generated transaction.

#![forbid(unsafe_code)]

#[cfg(not(target_os = "linux"))]
compile_error!("explicit local inventory kernel needs the selected Linux source profile");

use crate::go_memory::Ptr;
use std::cell::RefCell;
use std::collections::{btree_map::Entry, BTreeMap};
use std::ffi::OsStr;
use std::fs::{self, DirEntry, File};
use std::io;
use std::os::unix::ffi::OsStrExt;
use std::path::Path;
use std::rc::Rc;

/// An internal unsupported-contract condition, never by itself a
/// canonical Go error or a claim about the original error family.
#[derive(Debug)]
pub(crate) enum LocalInventoryFault {
    InvalidCanonicalDirectory,
    InvalidEntryName,
    DifferentEntryPath,
    DuplicateDirectoryName,
    DirectoryRead(io::Error),
    DirectoryEntryRead(io::Error),
    DirectoryEntryType(io::Error),
    UnsupportedEntryType,
    FileOpen(io::Error),
    FileStat(io::Error),
    ChangedFileType,
    FileSizeOutOfRange,
    NilReceiver,
    BusyReceiver,
    Closed,
    DuplicateKey(u32),
}

/// Actual canonical raw source directory. The first profile admits
/// absolute paths or normalized relative components, and root "/".
/// No empty, dot, parent, repeated separator, trailing separator
/// (except root), or embedded NUL component. This is a narrower
/// canonical directory + one filename path contract, not a general
/// Go filepath.Join replacement.
pub(crate) struct LocalDirectory {
    raw: Vec<u8>,
}

impl LocalDirectory {
    pub(crate) fn from_canonical_path(raw: Vec<u8>) -> Result<Self, LocalInventoryFault> {
        if raw.is_empty() || raw.contains(&0) {
            return Err(LocalInventoryFault::InvalidCanonicalDirectory);
        }
        if raw.as_slice() != b"/" {
            let rest = if raw[0] == b'/' { &raw[1..] } else { &raw[..] };
            if rest.split(|byte| *byte == b'/').any(|part| {
                part.is_empty() || part == b"." || part == b".."
            }) {
                return Err(LocalInventoryFault::InvalidCanonicalDirectory);
            }
        }
        Ok(Self { raw })
    }

    fn child_path(&self, name: &[u8]) -> Result<Vec<u8>, LocalInventoryFault> {
        if name.is_empty() || name == b"." || name == b".." ||
            name.contains(&b'/') || name.contains(&0) {
            return Err(LocalInventoryFault::InvalidEntryName);
        }
        let mut full = self.raw.clone();
        if full.as_slice() != b"/" {
            full.push(b'/');
        }
        full.extend_from_slice(name);
        Ok(full)
    }

    /// Collect the complete directory entries before any file open or
    /// state registration. This is important for source ReadDir-like
    /// callers that do not process the returned partial list on error.
    /// File type is sampled later, once, in sorted source order.
    pub(crate) fn list_complete(&self) -> Result<Vec<LocalDirectoryEntry>, LocalInventoryFault> {
        let path = Path::new(OsStr::from_bytes(&self.raw));
        let entries = fs::read_dir(path).map_err(LocalInventoryFault::DirectoryRead)?;
        let mut out = Vec::new();
        for entry in entries {
            let entry = entry.map_err(LocalInventoryFault::DirectoryEntryRead)?;
            let name = entry.file_name().as_os_str().as_bytes().to_vec();
            let full = self.child_path(&name)?;
            if entry.path().as_os_str().as_bytes() != full.as_slice() {
                return Err(LocalInventoryFault::DifferentEntryPath);
            }
            out.push(LocalDirectoryEntry { entry, name, full });
        }
        out.sort_by(|a, b| a.name.cmp(&b.name));
        if out.windows(2).any(|pair| pair[0].name == pair[1].name) {
            return Err(LocalInventoryFault::DuplicateDirectoryName);
        }
        Ok(out)
    }
}

/// The entry belongs to one actual completed listing. Its path is
/// derived from the canonical directory and the raw single-component
/// name. It cannot be fabricated from an arbitrary filename or used
/// as a path to a different directory.
pub(crate) struct LocalDirectoryEntry {
    entry: DirEntry,
    name: Vec<u8>,
    full: Vec<u8>,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(crate) enum LocalEntryKind {
    Directory,
    Regular,
    Other,
}

pub(crate) struct ClassifiedLocalEntry {
    name: Vec<u8>,
    full: Vec<u8>,
    kind: LocalEntryKind,
}

impl LocalDirectoryEntry {
    pub(crate) fn classify(self) -> Result<ClassifiedLocalEntry, LocalInventoryFault> {
        // DirEntry::file_type is the actual entry classification, not
        // a path size/stat operation. It does not follow a symlink.
        // The underlying filesystem may need metadata for its type;
        // no particular system-call count is claimed.
        let file_type = self.entry.file_type()
            .map_err(LocalInventoryFault::DirectoryEntryType)?;
        let kind = if file_type.is_dir() {
            LocalEntryKind::Directory
        } else if file_type.is_file() {
            LocalEntryKind::Regular
        } else {
            LocalEntryKind::Other
        };
        Ok(ClassifiedLocalEntry { name: self.name, full: self.full, kind })
    }
}

impl ClassifiedLocalEntry {
    pub(crate) fn kind(&self) -> LocalEntryKind {
        self.kind
    }

    pub(crate) fn raw_name(&self) -> &[u8] {
        &self.name
    }

    pub(crate) fn raw_path(&self) -> &[u8] {
        &self.full
    }

    /// The caller must first run the exact source-authorized name
    /// filter/parser. This consuming token then permits one regular
    /// read-only File open and one metadata query on that owned handle.
    /// We deliberately do not provide an arbitrary-path open function,
    /// path metadata recheck, second File or later size restat.
    ///
    /// A frozen immutable directory and file profile is mandatory.
    /// This is NOT a no-symlink-follow/race-safe open guarantee
    /// against a concurrent change of the already classified entry.
    pub(crate) fn open_regular(self) -> Result<OpenedLocalFile, LocalInventoryFault> {
        if self.kind != LocalEntryKind::Regular {
            return Err(LocalInventoryFault::UnsupportedEntryType);
        }
        let path = Path::new(OsStr::from_bytes(&self.full));
        let file = File::open(path).map_err(LocalInventoryFault::FileOpen)?;
        let metadata = file.metadata().map_err(LocalInventoryFault::FileStat)?;
        if !metadata.is_file() {
            return Err(LocalInventoryFault::ChangedFileType);
        }
        let size = i64::try_from(metadata.len())
            .map_err(|_| LocalInventoryFault::FileSizeOutOfRange)?;
        Ok(OpenedLocalFile { path: self.full, size, file })
    }
}

/// One actual owned File; not Clone, not a pathname-to-size mock, not
/// a borrowed host handle. Do not expose a raw reader/closer/fd in
/// this first metadata-only profile. A future exact selected value
/// read can add a separately checked borrowed operation on this
/// same owned File without reopening it.
pub(crate) struct OpenedLocalFile {
    path: Vec<u8>,
    size: i64,
    file: File,
}

impl OpenedLocalFile {
    pub(crate) fn raw_path(&self) -> &[u8] {
        &self.path
    }

    pub(crate) fn captured_size(&self) -> i64 {
        self.size
    }
}

struct InventoryRow<M> {
    file: OpenedLocalFile,
    metadata: M,
}

struct InventoryState<M> {
    closed: bool,
    files: BTreeMap<u32, InventoryRow<M>>,
}

/// Private cloneable Rust header over one real inventory state. A
/// generated resource bridge may hold it in a stable Ptr root; this
/// is not a Go value-copy grant. Only header copies share this owner,
/// never duplicate the opened File or metadata payload. Source-owned
/// resource-specific configuration/cache/dictionary state is separate.
pub(crate) struct LocalInventoryHeader<M: 'static> {
    state: Rc<RefCell<InventoryState<M>>>,
}

impl<M: 'static> Clone for LocalInventoryHeader<M> {
    fn clone(&self) -> Self {
        Self { state: self.state.clone() }
    }
}

pub(crate) type LocalInventoryHandle<M: 'static> = Ptr<LocalInventoryHeader<M>>;

pub(crate) fn new_local_inventory<M: 'static>() -> LocalInventoryHandle<M> {
    Ptr::new(LocalInventoryHeader {
        state: Rc::new(RefCell::new(InventoryState { closed: false, files: BTreeMap::new() })),
    })
}

/// The receiver is valid only for the generated invocation's actual
/// sampled handle. No raw Ptr/Place, RefCell guard, File, metadata
/// reference, or Clone escape accessor.
pub(crate) struct LocalInventoryRef<'a, M: 'static> {
    handle: &'a LocalInventoryHandle<M>,
}

pub(crate) fn with_local_inventory_ref<M: 'static, R>(
    handle: &LocalInventoryHandle<M>,
    invoke: impl for<'a> FnOnce(LocalInventoryRef<'a, M>) -> R,
) -> R {
    invoke(LocalInventoryRef { handle })
}

impl<M: 'static> LocalInventoryRef<'_, M> {
    fn state(&self) -> Result<Rc<RefCell<InventoryState<M>>>, LocalInventoryFault> {
        if self.handle.is_nil() {
            return Err(LocalInventoryFault::NilReceiver);
        }
        Ok(self.handle.deref_place().load().state)
    }

    /// Register the actual opened owner under the source-selected key
    /// and separately provided owned metadata. No replace-on-duplicate.
    /// On refusal, retire the rejected File and metadata only AFTER
    /// releasing the inner state borrow. No caller-supplied callback
    /// executes while state is borrowed.
    pub(crate) fn insert(
        &self,
        key: u32,
        file: OpenedLocalFile,
        metadata: M,
    ) -> Result<(), LocalInventoryFault> {
        let state = self.state()?;
        let row = InventoryRow { file, metadata };
        let rejected = {
            let mut current = state.try_borrow_mut()
                .map_err(|_| LocalInventoryFault::BusyReceiver)?;
            if current.closed {
                Some((LocalInventoryFault::Closed, row))
            } else {
                match current.files.entry(key) {
                    Entry::Occupied(_) => Some((LocalInventoryFault::DuplicateKey(key), row)),
                    Entry::Vacant(slot) => {
                        slot.insert(row);
                        None
                    }
                }
            }
        };
        if let Some((fault, row)) = rejected {
            drop(row);
            return Err(fault);
        }
        Ok(())
    }

    /// The source query uses the same captured size of the actual
    /// registered owned File, not the current size or path identity.
    /// Absence/closed empty map is false. No filesystem access.
    pub(crate) fn has_captured_minimum(
        &self,
        key: u32,
        minimum: u64,
    ) -> Result<bool, LocalInventoryFault> {
        let state = self.state()?;
        let current = state.try_borrow().map_err(|_| LocalInventoryFault::BusyReceiver)?;
        Ok(current.files.get(&key).is_some_and(|row| {
            row.file.size >= 0 && (row.file.size as u64) >= minimum
        }))
    }

    /// Mark closed and detach all owned rows before any retirement.
    /// No arbitrary callback/destructor under the state borrow.
    /// Dropping the real Files releases their handles, but safe Rust
    /// File drop cannot report host close errno. This is explicitly
    /// only the normal supported owner-retirement contract, not a
    /// Go I/O error or error-aggregation parity claim.
    pub(crate) fn retire(&self) -> Result<(), LocalInventoryFault> {
        let state = self.state()?;
        let retired = {
            let mut current = state.try_borrow_mut()
                .map_err(|_| LocalInventoryFault::BusyReceiver)?;
            if current.closed {
                None
            } else {
                current.closed = true;
                Some(std::mem::take(&mut current.files))
            }
        };
        drop(retired);
        Ok(())
    }
}

// Pure/runtime contract units only. They do not implement an original
// application filename parser, establish a source provider, or claim
// arbitrary host-fault/concurrent-path parity.
#[cfg(test)]
mod tests {
    use super::*;
    use std::os::unix::ffi::OsStringExt;
    use std::path::PathBuf;
    use std::sync::atomic::{AtomicU64, Ordering};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    struct Fixture(PathBuf);
    impl Drop for Fixture {
        fn drop(&mut self) {
            let _ = fs::remove_file(self.0.join("alpha"));
            let _ = fs::remove_file(self.0.join(std::ffi::OsString::from_vec(vec![0xff, b'x'])));
            let _ = fs::remove_dir(self.0.join("directory"));
            let _ = fs::remove_dir(&self.0);
        }
    }

    fn fixture() -> Fixture {
        let n = NEXT.fetch_add(1, Ordering::Relaxed);
        let path = std::env::temp_dir().join(format!(
            "go-native-local-inventory-unit-{}-{}", std::process::id(), n
        ));
        fs::create_dir(&path).unwrap();
        Fixture(path)
    }

    #[test]
    fn raw_sorted_names_real_captured_files_and_owned_retirement() {
        let fixture = fixture();
        let other_name = std::ffi::OsString::from_vec(vec![0xff, b'x']);
        fs::write(fixture.0.join(&other_name), b"abc").unwrap();
        fs::write(fixture.0.join("alpha"), b"hello").unwrap();
        fs::create_dir(fixture.0.join("directory")).unwrap();

        let directory = LocalDirectory::from_canonical_path(
            fixture.0.as_os_str().as_bytes().to_vec()
        ).unwrap();
        let entries = directory.list_complete().unwrap();
        let names: [&[u8]; 3] = [b"alpha", b"directory", &[0xff, b'x']];
        let owner = new_local_inventory::<bool>();
        let alias = owner.clone();
        with_local_inventory_ref(&owner, |resource| {
            assert_eq!(entries.len(), names.len());
            for (entry, expected) in entries.into_iter().zip(names) {
                let classified = entry.classify().unwrap();
                assert_eq!(classified.raw_name(), expected);
                // Neutral explicit name approval in this authored unit
                // only; the kernel itself never interprets a filename.
                if expected == b"directory" {
                    assert_eq!(classified.kind(), LocalEntryKind::Directory);
                } else {
                    assert_eq!(classified.kind(), LocalEntryKind::Regular);
                    let captured = classified.open_regular().unwrap();
                    let key = if expected == b"alpha" { 1 } else { 2 };
                    assert_eq!(captured.captured_size(), if key == 1 { 5 } else { 3 });
                    resource.insert(key, captured, key == 1).unwrap();
                }
            }
        });
        with_local_inventory_ref(&alias, |resource| {
            assert!(resource.has_captured_minimum(1, 5).unwrap());
            assert!(!resource.has_captured_minimum(1, 6).unwrap());
            assert!(resource.has_captured_minimum(2, 3).unwrap());
            assert!(!resource.has_captured_minimum(3, 0).unwrap());
            resource.retire().unwrap();
        });
        with_local_inventory_ref(&owner, |resource| {
            assert!(!resource.has_captured_minimum(1, 0).unwrap());
            resource.retire().unwrap();
        });
    }
}
