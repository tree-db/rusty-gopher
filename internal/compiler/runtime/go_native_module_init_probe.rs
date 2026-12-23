// Only for the proved ModuleLoader stat/read transaction (Linux).
#[cfg(not(all(target_os = "linux", target_arch = "x86_64")))]
compile_error!("native module init probes require the pinned linux/amd64 profile");

use crate::go_live_input_file::{Cause, FilePathError};
use crate::go_string::Str;
use std::ffi::OsStr;
use std::fs;
use std::os::unix::ffi::OsStrExt;

pub(crate) fn directory(path: Str) -> Result<bool, FilePathError> {
    let raw = path.bytes();
    if raw.contains(&0) {
        return Err(FilePathError { operation: b"stat", path, cause: Cause::System(22) });
    }
    loop {
        match fs::metadata(OsStr::from_bytes(raw)) {
            Ok(meta) => return Ok(meta.is_dir()),
            Err(e) if e.raw_os_error() == Some(4) => continue,
            Err(e) => return Err(FilePathError {
                operation: b"stat", path, cause: Cause::System(e.raw_os_error().expect("Linux stat errno"))
            }),
        }
    }
}

pub(crate) fn missing_stat(e: &FilePathError) -> bool {
    e.operation == b"stat" && matches!(e.cause, Cause::System(2))
}
