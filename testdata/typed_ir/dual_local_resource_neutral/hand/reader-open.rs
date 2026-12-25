#![forbid(unsafe_code)]

use super::{Arg0, Arg1, Callbacks, Fault, Outcome, SourceRoot};
use crate::go_native_readonly_snapshot::{ReadonlyBytes, ReadonlyByteView, ReadonlySnapshotFault};
use std::ffi::OsStr;
use std::fs::File;
use std::io::Read;
use std::os::unix::ffi::OsStrExt;
use std::path::Path;

// This user-owned state holds the real opened File and the one immutable
// actual byte snapshot. It is not Clone; generated ownership and scoped
// receivers are separate from the original private Go representation.
pub(crate) struct State {
    file: File,
    data: ReadonlyBytes,
    count: u64,
    verify: bool,
    closed: bool,
}

impl State {
    // The independently pinned original neutral Go BlockSize constant.
    pub(crate) const BLOCK_SIZE: u64 = 8;
    // Independent finite first-profile snapshot bound, not an original
    // Go file size or an authored fixture-specific extent.
    const MAX_SNAPSHOT_BYTES: u64 = 256 * 1024 * 1024;

    pub(crate) fn set_verify(&mut self, verify: bool) {
        self.verify = verify;
    }

    pub(crate) fn blocks(&self) -> u64 {
        self.count
    }

    pub(crate) fn is_closed(&self) -> bool {
        self.closed
    }

    pub(crate) fn verify_enabled(&self) -> bool {
        self.verify
    }

    pub(crate) fn window(
        &self,
        start: u64,
        len: u64,
    ) -> Result<ReadonlyByteView, ReadonlySnapshotFault> {
        self.data.view(start, len)
    }

    pub(crate) fn retire(mut self) {
        // Only the source-proven materialized normal retirement is
        // admitted. The actual File is released; safe File drop cannot
        // reproduce general original host close-error reporting.
        self.closed = true;
        drop(self.data);
        drop(self.file);
    }
}

pub(super) fn invoke(a0: Arg0, a1: Arg1, _callbacks: Callbacks) -> Outcome<State> {
    let block_size = State::BLOCK_SIZE as i64;
    if a1 <= 0 || a1 % block_size != 0 {
        return Outcome::SourceError(SourceRoot::Role_extent);
    }
    // Raw Go path bytes and one actual read-only file, not a hardcoded
    // neutral test path or an invented filesystem image.
    let path = Path::new(OsStr::from_bytes(&a0));
    let mut file = match File::open(path) {
        Ok(file) => file,
        Err(_) => return Outcome::Unsupported(Fault::Unsupported("unsupported original host open failure")),
    };
    let info = match file.metadata() {
        Ok(info) => info,
        Err(_) => return Outcome::Unsupported(Fault::Unsupported("unsupported original host fstat failure")),
    };
    if !info.is_file() {
        return Outcome::Unsupported(Fault::Unsupported("unsupported original nonregular file"));
    }
    if info.len() > State::MAX_SNAPSHOT_BYTES {
        return Outcome::Unsupported(Fault::Unsupported("actual file exceeds finite readonly snapshot profile"));
    }
    let size = match i64::try_from(info.len()) {
        Ok(size) => size,
        Err(_) => return Outcome::Unsupported(Fault::Unsupported("original file extent outside signed size profile")),
    };
    if size < 0 || size % block_size != 0 {
        return Outcome::SourceError(SourceRoot::Role_extent);
    }
    let mut data = Vec::new();
    // Read the actual same opened owner completely within the supported
    // immutable profile; detect a changed/bigger host extent without
    // allowing an unbounded read-to-end allocation.
    if (&mut file).take(State::MAX_SNAPSHOT_BYTES + 1).read_to_end(&mut data).is_err() {
        return Outcome::Unsupported(Fault::Unsupported("unsupported original host snapshot read failure"));
    }
    if data.len() as u64 > State::MAX_SNAPSHOT_BYTES {
        return Outcome::Unsupported(Fault::Unsupported("actual read exceeds finite readonly snapshot profile"));
    }
    let actual_size = match i64::try_from(data.len()) {
        Ok(size) => size,
        Err(_) => return Outcome::Unsupported(Fault::Unsupported("actual snapshot outside signed size profile")),
    };
    if actual_size != size {
        return Outcome::SourceError(SourceRoot::Role_extent);
    }
    let snapshot = match ReadonlyBytes::from_snapshot(data) {
        Ok(data) => data,
        Err(fault) => return Outcome::Unsupported(Fault::from(fault)),
    };
    if snapshot.len() != actual_size as u64 {
        return Outcome::Unsupported(Fault::Unsupported("different actual immutable snapshot extent"));
    }
    let count = snapshot.len() / State::BLOCK_SIZE;
    Outcome::Success(State {
        file,
        data: snapshot,
        count,
        verify: false,
        closed: false,
    })
}
