// Linux whole-process input view for the selected compiler profile.
// A checked regular descriptor already has its independently sealed
// file identity. The separately prepared direct read-only open has no
// compiler caller until approval of its complete typed Go ownership.
use std::cell::RefCell;
use std::fs::File;
use std::io::{self, IsTerminal, Read, Seek, SeekFrom};
use std::os::fd::AsFd;
use std::os::unix::fs::FileTypeExt;
use std::rc::Rc;

use crate::go_string::Str;

#[derive(Clone, Copy, PartialEq, Eq)]
enum Ownership {
    ProcessStdinLease,
    OwnedRegular,
    OwnedReadOnlyPath,
}

#[derive(Clone)]
pub(crate) struct LiveInputFile(Rc<State>);

struct State {
    owner: Ownership,
    name: Str,
    file: RefCell<Option<File>>,
}

#[derive(Clone, Copy, Debug)]
pub(crate) enum Cause {
    Closed,
    System(i32),
}

#[derive(Clone, Debug)]
pub(crate) struct FilePathError {
    pub(crate) operation: &'static [u8],
    pub(crate) path: Str,
    pub(crate) cause: Cause,
}

pub(crate) enum FileRead {
    Count(usize),
    Eof,
    Error(FilePathError),
}

impl LiveInputFile {
    pub(crate) fn lease_exact_stdin() -> io::Result<Self> {
        // This duplicate shares the real OS file description and offset.
        // Construct once for the typed os.Stdin object, then clone this
        // identity for every Reader/Closer/holder referring to it.
        let lease = io::stdin().as_fd().try_clone_to_owned()?;
        Ok(Self::new(Ownership::ProcessStdinLease, Str::new(b"/dev/stdin"), File::from(lease)))
    }

    pub(crate) fn from_checked_regular(name: Str, file: File) -> Self {
        // Caller must have completed the existing regular-file policy and
        // use that exact checked fd, not reopen from a reconstructed path.
        Self::new(Ownership::OwnedRegular, name, file)
    }

    pub(crate) fn open_prepared_read_only(name: Str) -> Result<Self, FilePathError> {
        use std::ffi::OsStr;
        use std::os::unix::ffi::OsStrExt;

        // Go's Linux path conversion preserves the original bytes. The
        // syscall receives no string when the name has an interior NUL.
        const EINVAL: i32 = 22;
        if name.bytes().contains(&0) {
            return Err(FilePathError { operation: b"open", path: name, cause: Cause::System(EINVAL) });
        }
        let path = OsStr::from_bytes(name.bytes());
        loop {
            match File::open(path) {
                Ok(file) => return Ok(Self::new(Ownership::OwnedReadOnlyPath, name, file)),
                Err(err) if err.kind() == io::ErrorKind::Interrupted => continue,
                Err(err) => {
                    let raw = err.raw_os_error().expect("Linux read-only open errno");
                    return Err(FilePathError { operation: b"open", path: name, cause: Cause::System(raw) });
                }
            }
        }
    }

    fn new(owner: Ownership, name: Str, file: File) -> Self {
        Self(Rc::new(State { owner, name, file: RefCell::new(Some(file)) }))
    }

    pub(crate) fn same_go_file(&self, other: &Self) -> bool {
        Rc::ptr_eq(&self.0, &other.0)
    }

    fn status(&self, operation: &'static [u8], cause: Cause) -> FilePathError {
        FilePathError { operation, path: self.0.name.clone(), cause }
    }

    pub(crate) fn read(&self, dst: &mut [u8]) -> FileRead {
        let mut state = self.0.file.borrow_mut();
        let Some(file) = state.as_mut() else { return FileRead::Error(self.status(b"read", Cause::Closed)); };
        if dst.is_empty() {
            return FileRead::Count(0);
        }
        loop {
            match file.read(dst) {
                Ok(0) => return FileRead::Eof,
                Ok(n) => return FileRead::Count(n),
                Err(err) if err.kind() == io::ErrorKind::Interrupted => continue,
                Err(err) if err.kind() == io::ErrorKind::WouldBlock &&
                    self.0.owner == Ownership::ProcessStdinLease &&
                    (file.is_terminal() || file.metadata().is_ok_and(|m| {
                        let kind = m.file_type();
                        kind.is_fifo() || kind.is_socket()
                    })) =>
                {
                    if let Err(status) = inherited_ready::wait_readable(file.as_fd()) {
                        let raw = status.raw_os_error().expect("Linux inherited input readiness errno");
                        return FileRead::Error(self.status(b"read", Cause::System(raw)));
                    }
                    // Preserve the same inherited file description for retries.
                    continue;
                }
                Err(err) => {
                    // std::fs::File::read on this pinned Linux native fd
                    // returns an OS errno; refusing a foreign host error
                    // is preferable to mapping it to EOF or inventing one.
                    let raw = err.raw_os_error().expect("Linux File::read errno");
                    return FileRead::Error(self.status(b"read", Cause::System(raw)));
                }
            }
        }
    }

    pub(crate) fn seek(&self, offset: i64, whence: i64) -> Result<i64, FilePathError> {
        let mut state = self.0.file.borrow_mut();
        let file = state.as_mut().ok_or_else(|| self.status(b"seek", Cause::Closed))?;
        const EINVAL: i32 = 22;
        // A negative absolute start and an unknown whence are invalid on
        // the selected architecture. Preserve ordinary kernel ESPIPE on a
        // real process pipe rather than substituting a synthetic result.
        let query = match whence {
            0 if offset >= 0 => SeekFrom::Start(offset as u64),
            1 => SeekFrom::Current(offset),
            2 => SeekFrom::End(offset),
            _ => return Err(self.status(b"seek", Cause::System(EINVAL))),
        };
        let p = file.seek(query).map_err(|err| {
            self.status(b"seek", Cause::System(err.raw_os_error().expect("Linux File::seek errno")))
        })?;
        Ok(i64::try_from(p).expect("Linux signed off_t position"))
    }

    pub(crate) fn close_after_proved_discard(&self, observed_stdin: Option<&Self>) -> bool {
        // This is the selected application ownership operation, not a
        // general Go Close that exposes the OS result. The Go guard
        // i.file != i.stdin, plus our explicit descriptor ownership, must
        // both agree. All clones observe exactly the shared closed state.
        if !matches!(self.0.owner, Ownership::OwnedRegular | Ownership::OwnedReadOnlyPath) ||
            observed_stdin.is_some_and(|input| self.same_go_file(input)) {
            return false;
        }
        let fd = self.0.file.borrow_mut().take();
        let once = fd.is_some();
        drop(fd);
        once
    }
}


pub(crate) fn numbered_stdin() -> crate::go_io::Reader {
    std::thread_local! {
        static STDIN_LEASE: LiveInputFile = LiveInputFile::lease_exact_stdin()
            .expect("qualified native stdin must have an open descriptor");
    }
    STDIN_LEASE.with(|file| crate::go_io::Reader::from_live_input(file.clone()))
}

// This native profile is checked as Linux amd64 before emission. Keep
// readiness local to the single inherited pipe/socket/terminal lease; polling
// does not change flags on the shared open-file description.
#[cfg(all(target_os = "linux", target_arch = "x86_64"))]
mod inherited_ready {
    use std::ffi::{c_int, c_short, c_ulong};
    use std::io;
    use std::os::fd::{AsRawFd, BorrowedFd};

    #[repr(C)]
    struct PollFd {
        fd: c_int,
        events: c_short,
        revents: c_short,
    }

    unsafe extern "C" {
        fn poll(fds: *mut PollFd, nfds: c_ulong, timeout: c_int) -> c_int;
    }

    pub(super) fn wait_readable(fd: BorrowedFd<'_>) -> io::Result<()> {
        const POLLIN: c_short = 0x001;
        const POLLERR: c_short = 0x008;
        const POLLHUP: c_short = 0x010;
        const POLLNVAL: c_short = 0x020;
        const EBADF: c_int = 9;
        const EIO: c_int = 5;
        loop {
            let mut entry = PollFd { fd: fd.as_raw_fd(), events: POLLIN, revents: 0 };
            // SAFETY: one initialized writable C pollfd is borrowed for
            // the synchronous call, and the BorrowedFd keeps its File
            // live; Linux amd64 uses c_ulong for nfds_t. The C API
            // neither retains the pointer nor takes ownership of the fd.
            let result = unsafe { poll(&mut entry, 1, -1) };
            if result == 1 {
                if entry.revents & POLLNVAL != 0 {
                    return Err(io::Error::from_raw_os_error(EBADF));
                }
                if entry.revents & (POLLIN | POLLHUP | POLLERR) != 0 {
                    // Read again to obtain real data, EOF, or an OS errno.
                    return Ok(());
                }
                return Err(io::Error::from_raw_os_error(EIO));
            }
            if result == 0 {
                continue;
            }
            let status = io::Error::last_os_error();
            if status.kind() != io::ErrorKind::Interrupted {
                return Err(status);
            }
        }
    }
}

#[cfg(not(all(target_os = "linux", target_arch = "x86_64")))]
compile_error!("live JSON v1 inherited pipe/socket/terminal readiness requires Linux amd64");
