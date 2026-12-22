// Linux whole-process input view for the selected compiler profile.
// No path is ever opened in this module. A regular descriptor comes only
// from the independently checked existing private-root open operation.
use std::cell::RefCell;
use std::fs::File;
use std::io::{self, Read, Seek, SeekFrom};
use std::os::fd::AsFd;
use std::rc::Rc;

use crate::go_string::Str;

#[derive(Clone, Copy, PartialEq, Eq)]
enum Ownership {
    ProcessStdinLease,
    OwnedRegular,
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
        if self.0.owner != Ownership::OwnedRegular ||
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
