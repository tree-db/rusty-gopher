
// Versioned optional positional-read extension for the exact existing
// local inventory owner. Append only inside its selected module; the prior
// metadata-only runtime remains byte-for-byte unchanged by this source.
// This API admits only a bounded range of an actually owned File and
// never maps internal faults to a Go error or grants a resource provider.

use std::collections::TryReserveError;
use std::os::unix::fs::FileExt;

#[derive(Debug)]
pub(crate) enum LocalInventoryReadFault {
    Owner(LocalInventoryFault),
    MissingKey(u32),
    CapturedRange { offset: u64, length: usize, captured_size: u64 },
    ReadLimit { length: usize, maximum: usize },
    Allocation(TryReserveError),
    Read(io::Error),
}

pub(crate) struct LocalInventoryRead<M: Copy> {
    bytes: Vec<u8>,
    metadata: M,
}

impl<M: Copy> LocalInventoryRead<M> {
    pub(crate) fn into_parts(self) -> (Vec<u8>, M) {
        (self.bytes, self.metadata)
    }
}

impl<M: Copy + 'static> LocalInventoryRef<'_, M> {
    /// Read exactly a caller-selected span from the actual registered
    /// captured handle. Range validation and an explicit caller read budget precede allocation and I/O.
    /// No File, fd, path re-open/restat, partial result, or RefCell guard
    /// escapes. The metadata Copy is drawn from that same owner row.
    /// This is a synchronous bounded operation for the frozen regular-file
    /// profile. An unexpected physical EOF or I/O fault is a distinct
    /// internal refusal, never an invented Go error/short-read success.
    pub(crate) fn read_exact_at(
        &self, key: u32, offset: u64, length: usize, maximum: usize,
    ) -> Result<LocalInventoryRead<M>, LocalInventoryReadFault> {
        use LocalInventoryReadFault as Fault;
        let state = self.state().map_err(Fault::Owner)?;
        let current = state.try_borrow().map_err(|_| Fault::Owner(LocalInventoryFault::BusyReceiver))?;
        if current.closed {
            return Err(Fault::Owner(LocalInventoryFault::Closed));
        }
        let row = current.files.get(&key).ok_or(Fault::MissingKey(key))?;
        let captured_size = u64::try_from(row.file.size)
            .map_err(|_| Fault::Owner(LocalInventoryFault::FileSizeOutOfRange))?;
        let requested = u64::try_from(length).ok().and_then(|n| offset.checked_add(n));
        if !requested.is_some_and(|end| end <= captured_size) {
            return Err(Fault::CapturedRange { offset, length, captured_size });
        }
        if length > maximum {
            return Err(Fault::ReadLimit { length, maximum });
        }
        let mut bytes = Vec::new();
        bytes.try_reserve_exact(length).map_err(Fault::Allocation)?;
        bytes.resize(length, 0);
        if !bytes.is_empty() {
            row.file.file.read_exact_at(&mut bytes, offset).map_err(Fault::Read)?;
        }
        Ok(LocalInventoryRead { bytes, metadata: row.metadata })
    }
}

#[cfg(test)]
mod positional_read_tests {
    use super::*;
    use std::path::PathBuf;
    use std::sync::atomic::{AtomicU64, Ordering};

    static NEXT: AtomicU64 = AtomicU64::new(0);
    struct Fixture(PathBuf);
    impl Drop for Fixture {
        fn drop(&mut self) { let _ = fs::remove_dir_all(&self.0); }
    }
    fn fixture() -> Fixture {
        let n = NEXT.fetch_add(1, Ordering::Relaxed);
        let path = std::env::temp_dir().join(format!("go-native-local-positional-unit-{}-{}", std::process::id(), n));
        fs::create_dir(&path).unwrap();
        Fixture(path)
    }
    fn open_fixture(dir: &Fixture, content: &[u8]) -> LocalInventoryHandle<bool> {
        fs::write(dir.0.join("sample"), content).unwrap();
        let directory = LocalDirectory::from_canonical_path(dir.0.as_os_str().as_bytes().to_vec()).unwrap();
        let entry = directory.list_complete().unwrap().pop().unwrap().classify().unwrap();
        let file = entry.open_regular().unwrap();
        let inventory = new_local_inventory::<bool>();
        with_local_inventory_ref(&inventory, |owner| owner.insert(19, file, true).unwrap());
        inventory
    }

    #[test]
    fn exact_same_owner_range_copy_metadata_and_alias() {
        let dir = fixture();
        let owner = open_fixture(&dir, b"abcdef");
        let alias = owner.clone();
        with_local_inventory_ref(&owner, |resource| {
            assert_eq!(resource.read_exact_at(19, 1, 3, 64).unwrap().into_parts(), (b"bcd".to_vec(), true));
            assert_eq!(resource.read_exact_at(19, 6, 0, 64).unwrap().into_parts(), (vec![], true));
            assert!(matches!(resource.read_exact_at(19, 6, 1, 64), Err(LocalInventoryReadFault::CapturedRange{..})));
            assert!(matches!(resource.read_exact_at(19, 7, 0, 64), Err(LocalInventoryReadFault::CapturedRange{..})));
            assert!(matches!(resource.read_exact_at(19, 0, 6, 5), Err(LocalInventoryReadFault::ReadLimit { length: 6, maximum: 5 })));
            assert!(matches!(resource.read_exact_at(19, u64::MAX, 2, 64), Err(LocalInventoryReadFault::CapturedRange{..})));
            assert!(matches!(resource.read_exact_at(20, 0, 1, 64), Err(LocalInventoryReadFault::MissingKey(20))));
        });
        with_local_inventory_ref(&alias, |resource| {
            let (mut data, _) = resource.read_exact_at(19, 0, 6, 64).unwrap().into_parts();
            data[0] = b'X';
            assert_eq!(resource.read_exact_at(19, 0, 6, 64).unwrap().into_parts().0, b"abcdef".to_vec());
            resource.retire().unwrap();
        });
        with_local_inventory_ref(&owner, |resource| {
            assert!(matches!(resource.read_exact_at(19, 0, 1, 64),
                Err(LocalInventoryReadFault::Owner(LocalInventoryFault::Closed))));
        });
    }

    #[test]
    fn actual_owned_inode_not_reopened_and_captured_extent_not_restatted() {
        let dir = fixture();
        let owner = open_fixture(&dir, b"abcdef");
        fs::rename(dir.0.join("sample"), dir.0.join("moved")).unwrap();
        fs::write(dir.0.join("sample"), b"wrong inode, longer").unwrap();
        with_local_inventory_ref(&owner, |resource| {
            assert_eq!(resource.read_exact_at(19, 1, 4, 64).unwrap().into_parts().0, b"bcde".to_vec());
            assert!(matches!(resource.read_exact_at(19, 6, 1, 64), Err(LocalInventoryReadFault::CapturedRange{..})));
        });
        // Artificial out-of-profile mutation of the originally owned inode:
        // a short host read must not become a successful partial result.
        let modified = fs::OpenOptions::new().write(true).open(dir.0.join("moved")).unwrap();
        modified.set_len(3).unwrap();
        with_local_inventory_ref(&owner, |resource| {
            assert!(matches!(resource.read_exact_at(19, 1, 4, 64), Err(LocalInventoryReadFault::Read(_))));
        });
    }
}
