// Owned clones of the two actual inherited output descriptors. No file
// path is opened. Using File rather than std::io::Stdout/Err preserves
// the direct Go File write rather than Rust's convenience line buffering.
// This carries ordinary live inherited descriptors only; arbitrary close,
// numeric fd operations and process-signal disposition are not admitted.
use std::cell::RefCell;
use std::ffi::{c_int, c_ulong};
use std::fs::File;
use std::io::{self, IsTerminal, Write};
use std::os::fd::AsFd;
use std::os::unix::fs::FileTypeExt;
use std::ptr;
use std::rc::Rc;

use crate::go_live_input_file::{Cause, FilePathError};
use crate::go_slice::Slice;
use crate::go_string::Str;

const EPIPE: c_int = 32; // Linux inherited output errno
// rustygopher:stdout-sigpipe-declarations
// rustygopher:stdout-sigpipe-action

#[derive(Clone, Copy)]
enum Role {
    Stdout,
    Stderr,
}

impl Role {
    fn name(self) -> &'static [u8] {
        match self {
            Self::Stdout => b"/dev/stdout",
            Self::Stderr => b"/dev/stderr",
        }
    }

    fn lease(self) -> io::Result<File> {
        let owned = match self {
            Self::Stdout => io::stdout().as_fd().try_clone_to_owned()?,
            Self::Stderr => io::stderr().as_fd().try_clone_to_owned()?,
        };
        Ok(File::from(owned))
    }
}

struct Inner {
    role: Role,
    // Exactly one descriptor lease per inherited Go file role; data and
    // kernel cursor are shared by all cloned interfaces to that role.
    file: RefCell<File>,
}

#[derive(Clone)]
pub(crate) struct OutputFile(Rc<Inner>);

impl OutputFile {
    fn bind(role: Role) -> Self {
        let file = role.lease().expect("qualified inherited Go process output descriptor");
        Self(Rc::new(Inner { role, file: RefCell::new(file) }))
    }

    fn write_failure(&self, n: usize, cause: Cause) -> crate::go_io::WriteResult {
        let path = Str::new(self.0.role.name());
        (n as i64, crate::go_error::new_os_path(FilePathError { operation: b"write", path, cause }))
    }

    pub(crate) fn write_go(&self, data: Slice<u8>) -> crate::go_io::WriteResult {
        let bytes = data.to_vec();
        let mut file = self.0.file.borrow_mut();
        let mut n = 0usize;
        // Stock Linux internal/poll stream I/O bounds each syscall.
        const MAX_WRITE: usize = 1 << 30;
        loop {
            let end = bytes.len().min(n.saturating_add(MAX_WRITE));
            let available = &bytes[n..end];
            match file.write(available) {
                Ok(written) => {
                    assert!(written <= available.len(), "OS File write result beyond supplied buffer");
                    n += written;
                    if n == bytes.len() {
                        return (n as i64, None);
                    }
                    if written == 0 {
                        return self.write_failure(n, Cause::UnexpectedEof);
                    }
                }
                Err(e) if e.kind() == io::ErrorKind::Interrupted => continue,
                // Only these actual inherited process roles have Go's
                // epipecheck behavior. Unrelated files and pipes keep errors.
                Err(e) if e.raw_os_error() == Some(EPIPE) => stdout_broken_pipe(),
                Err(e) if e.kind() == io::ErrorKind::WouldBlock &&
                    file.metadata().is_ok_and(|m| {
                        let kind = m.file_type();
                        kind.is_fifo() || kind.is_socket() ||
                            (kind.is_char_device() && file.is_terminal())
                    }) =>
                {
                    if let Err(status) = crate::go_live_input_file::wait_borrowed_output_write(file.as_fd()) {
                        let raw = status.raw_os_error().expect("Linux inherited output write readiness errno");
                        return self.write_failure(n, Cause::System(raw));
                    }
                }
                Err(e) => {
                    let raw = e.raw_os_error().expect("Linux File::write errno");
                    return self.write_failure(n, Cause::System(raw));
                }
            }
        }
    }

    pub(crate) fn is_terminal(&self) -> bool {
        self.0.file.borrow().is_terminal()
    }
}

pub(crate) fn stdout() -> OutputFile {
    std::thread_local! {
        static FILE: OutputFile = OutputFile::bind(Role::Stdout);
    }
    FILE.with(Clone::clone)
}

pub(crate) fn stderr() -> OutputFile {
    std::thread_local! {
        static FILE: OutputFile = OutputFile::bind(Role::Stderr);
    }
    FILE.with(Clone::clone)
}
