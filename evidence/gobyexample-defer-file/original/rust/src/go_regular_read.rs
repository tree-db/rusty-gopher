
use std::fs::{File, OpenOptions};
use std::io::{self, Read, Seek, SeekFrom, Write};
use std::os::unix::ffi::OsStrExt;
use std::os::unix::fs::{OpenOptionsExt, PermissionsExt};
use std::path::{Path, PathBuf};

const READ_ALL_LIMIT: usize = 1 << 20;
const BUFIO_SIZE: usize = 4096;
const LINUX_NOFOLLOW: i32 = 0o400000;
const LINUX_NONBLOCK: i32 = 0o4000;

fn fatal(parts: &[&[u8]]) -> ! {
    // The certified source helper simply panics on a non-nil error;
    // there are no defers, recover or other goroutines in this graph.
    // Preserve prior stdout, Go's payload and exit code, not stack frames.
    let _ = io::stdout().flush();
    let mut err = io::stderr().lock();
    let _ = err.write_all(b"panic: ");
    for part in parts { let _ = err.write_all(part); }
    let _ = err.write_all(b"\n");
    let _ = err.flush();
    std::process::exit(2)
}

fn errno_message(e: &io::Error) -> &'static [u8] {
    match e.raw_os_error() {
        Some(2) => b"no such file or directory",
        Some(5) => b"input/output error",
        Some(9) => b"bad file descriptor",
        Some(13) => b"permission denied",
        Some(20) => b"not a directory",
        Some(21) => b"is a directory",
        Some(22) => b"invalid argument",
        Some(29) => b"illegal seek",
        Some(36) => b"file name too long",
        Some(40) => b"too many levels of symbolic links",
        Some(75) => b"value too large for defined data type",
        _ => b"regular-file profile: unqualified operating-system error",
    }
}

fn path_error(op: &[u8], path: &Path, e: &io::Error) -> ! {
    fatal(&[op, b" ", path.as_os_str().as_bytes(), b": ", errno_message(e)])
}

pub(crate) fn temp_leaf(name: &[u8]) -> PathBuf {
    let root = std::env::var_os("TMPDIR")
        .filter(|x| !x.is_empty())
        .map(PathBuf::from)
        .unwrap_or_else(|| PathBuf::from("/tmp"));
    // A stable private absolute directory is a host contract, not a
    // translation-time read. No symlink is accepted as the root itself.
    let normalized: PathBuf = root.components().collect();
    let private = root.is_absolute()
        && !root.components().any(|c| c == std::path::Component::ParentDir)
        && std::fs::symlink_metadata(&normalized).is_ok_and(|m| m.is_dir() && m.permissions().mode() & 0o077 == 0);
    if !private { fatal(&[b"regular-file profile: a private absolute TMPDIR is required"]); }
    normalized.join(std::ffi::OsStr::from_bytes(name))
}

pub(crate) struct OwnedFile { fd: File, path: PathBuf }

pub(crate) fn open(path: &Path) -> OwnedFile {
    // Under the stable private-input contract, do not even open a
    // non-regular object. Missing leaves retain Go's "open PATH" error.
    let before = std::fs::symlink_metadata(path).unwrap_or_else(|e| path_error(b"open", path, &e));
    if !before.is_file() {
        fatal(&[b"regular-file profile: not a regular file"]);
    }
    // Retain the descriptor check and no-follow/nonblock defensively;
    // this is not a sandbox against concurrent directory replacement.
    let fd = OpenOptions::new().read(true)
        .custom_flags(LINUX_NOFOLLOW | LINUX_NONBLOCK).open(path)
        .unwrap_or_else(|e| path_error(b"open", path, &e));
    let meta = fd.metadata().unwrap_or_else(|e| path_error(b"stat", path, &e));
    if !meta.is_file() {
        fatal(&[b"regular-file profile: not a regular file"]);
    }
    OwnedFile { fd, path: path.to_path_buf() }
}

pub(crate) fn read_all(path: &Path) -> Vec<u8> {
    let file = open(path);
    let mut output = Vec::new();
    file.fd.take((READ_ALL_LIMIT + 1) as u64)
        .read_to_end(&mut output)
        .unwrap_or_else(|e| path_error(b"read", &file.path, &e));
    if output.len() > READ_ALL_LIMIT {
        fatal(&[b"regular-file profile: ReadFile exceeds 1 MiB"]);
    }
    output
}

impl OwnedFile {
    fn read_once(&mut self, dst: &mut [u8]) -> usize {
        loop {
            match self.fd.read(dst) {
                Ok(n) => return n,
                Err(e) if e.kind() == io::ErrorKind::Interrupted => continue,
                Err(e) => path_error(b"read", &self.path, &e),
            }
        }
    }

    pub(crate) fn checked_read(&mut self, dst: &mut [u8]) -> i64 {
        if dst.is_empty() { return 0; }
        let n = self.read_once(dst);
        if n == 0 { fatal(&[b"EOF"]); }
        n as i64
    }

    pub(crate) fn checked_read_at_least(&mut self, dst: &mut [u8], min: i64) -> i64 {
        let min = min.max(0) as usize;
        if dst.len() < min { fatal(&[b"short buffer"]); }
        let mut read = 0;
        while read < min {
            let n = self.read_once(&mut dst[read..]);
            if n == 0 {
                fatal(&[if read == 0 { b"EOF" } else { b"unexpected EOF" }]);
            }
            read += n;
        }
        read as i64
    }

    pub(crate) fn checked_seek(&mut self, offset: i64, whence: u8) -> i64 {
        let seek = match whence {
            0 if offset >= 0 => SeekFrom::Start(offset as u64),
            0 => path_error(b"seek", &self.path, &io::Error::from_raw_os_error(22)),
            1 => SeekFrom::Current(offset),
            2 => SeekFrom::End(offset),
            _ => unreachable!("proved stock whence"),
        };
        self.fd.seek(seek).unwrap_or_else(|e| path_error(b"seek", &self.path, &e)) as i64
    }

    pub(crate) fn terminal_peek(&mut self, want: usize) -> Vec<u8> {
        // As with a fresh 4096-byte Go bufio.Reader, fill toward
        // the requested prefix with real read-ahead on this cursor.
        // The proof prohibits ever observing the reader alias, capacity,
        // or this file's cursor after the one terminal peek.
        assert!(want <= BUFIO_SIZE);
        let mut buf = vec![0; BUFIO_SIZE];
        let mut filled = 0;
        while filled < want {
            let n = self.read_once(&mut buf[filled..]);
            if n == 0 { fatal(&[b"EOF"]); }
            filled += n;
        }
        buf.truncate(want);
        buf
    }
}

pub(crate) fn write_stdout(bytes: &[u8]) {
    let mut out = io::stdout().lock();
    let _ = out.write_all(bytes);
    let _ = out.flush();
}

use std::io::BufWriter;
use std::os::fd::{AsRawFd, IntoRawFd};
use std::os::unix::fs::MetadataExt;

unsafe extern "C" {
    fn geteuid() -> u32;
    fn close(fd: std::ffi::c_int) -> std::ffi::c_int;
}

const LINUX_DIRECTORY: i32 = 0o200000;

fn write_error(op: &[u8], path: &Path, error: &io::Error) -> ! {
    if error.kind() == io::ErrorKind::WriteZero {
        fatal(&[b"short write"]);
    }
    let msg: &[u8] = match error.raw_os_error() {
        Some(17) => b"file exists",
        Some(27) => b"file too large",
        Some(28) => b"no space left on device",
        Some(30) => b"read-only file system",
        Some(122) => b"disk quota exceeded",
        _ => errno_message(error),
    };
    fatal(&[op,b" ",path.as_os_str().as_bytes(),b": ",msg])
}

pub(crate) struct PrivateOutput {
    directory: File,
    display: PathBuf,
}

impl PrivateOutput {
    pub(crate) fn fresh() -> Self {
        let Some(tmp) = std::env::var_os("TMPDIR").filter(|x| !x.is_empty()) else {
            fatal(&[b"regular-file write profile: explicit private TMPDIR is required"]);
        };
        let raw = PathBuf::from(tmp);
        if !raw.is_absolute() || raw.components().any(|c| c==std::path::Component::ParentDir) {
            fatal(&[b"regular-file write profile: private absolute TMPDIR is required"]);
        }
        let display: PathBuf = raw.components().collect();
        let directory = OpenOptions::new().read(true)
            .custom_flags(LINUX_NOFOLLOW | LINUX_NONBLOCK | LINUX_DIRECTORY).open(&display)
            .unwrap_or_else(|e| write_error(b"open",&display,&e));
        let meta = directory.metadata().unwrap_or_else(|e| write_error(b"stat",&display,&e));
        // SAFETY: Linux geteuid accepts no parameters and returns the process uid.
        let effective = unsafe { geteuid() };
        if !meta.is_dir() || meta.uid()!=effective || meta.permissions().mode() & 0o7777 != 0o700 {
            fatal(&[b"regular-file write profile: caller-owned mode-0700 TMPDIR is required"]);
        }
        let result = Self { directory, display };
        let fresh = std::fs::read_dir(result.anchor())
            .unwrap_or_else(|e| write_error(b"readdir",&result.display,&e)).next().is_none();
        if !fresh { fatal(&[b"regular-file write profile: TMPDIR must be empty"]); }
        result
    }

    fn anchor(&self) -> PathBuf {
        // An owned Linux directory descriptor anchors all leaf operations;
        // a subsequent rename of the original display path cannot redirect them.
        PathBuf::from(format!("/proc/self/fd/{}",self.directory.as_raw_fd()))
    }

    fn create(&self, leaf: &[u8], mode: u32, read: bool) -> OwnedFile {
        let leaf = std::ffi::OsStr::from_bytes(leaf);
        let path = self.display.join(leaf);
        let fd = OpenOptions::new().write(true).read(read).create_new(true).mode(mode)
            .custom_flags(LINUX_NOFOLLOW | LINUX_NONBLOCK).open(self.anchor().join(leaf))
            .unwrap_or_else(|e| write_error(b"open",&path,&e));
        // create_new atomically refuses every existing name, including
        // symlinks and other hardlinks; there is no truncation operation.
        OwnedFile { fd, path }
    }

    pub(crate) fn write_file(&self, leaf: &[u8], bytes: &[u8], mode: u32) {
        let mut file = self.create(leaf,mode,false);
        let write = file.fd.write_all(bytes);
        let closed = close_once(file.fd);
        if let Err(e) = write { write_error(b"write",&file.path,&e); }
        if let Err(e) = closed { write_error(b"close",&file.path,&e); }
    }

    pub(crate) fn create_deferred(&self, leaf: &[u8]) -> DeferredFileWriter {
        DeferredFileWriter(Some(self.create(leaf,0o666,true)))
    }
}

fn close_once(file: File) -> io::Result<()> {
    let fd = file.into_raw_fd();
    // SAFETY: File transferred its sole ownership. Close once, even when
    // Linux reports EINTR; retrying could close a reused descriptor.
    if unsafe { close(fd) } == 0 { Ok(()) } else { Err(io::Error::last_os_error()) }
}

pub(crate) struct DeferredFileWriter(Option<OwnedFile>);

impl DeferredFileWriter {
    pub(crate) fn write_checked(&mut self, bytes: &[u8]) -> i64 {
        let result = self.0.as_mut().expect("proved owner").fd.write_all(bytes);
        if let Err(e) = result {
            let file = self.0.take().expect("proved deferred close");
            let _ = close_once(file.fd);
            write_error(b"write",&file.path,&e);
        }
        bytes.len() as i64
    }
    pub(crate) fn sync_ignored(&self) {
        let _ = self.0.as_ref().expect("proved owner").fd.sync_all();
    }
    pub(crate) fn buffer(&mut self) -> BufWriter<&mut File> {
        BufWriter::with_capacity(BUFIO_SIZE,&mut self.0.as_mut().expect("proved owner").fd)
    }
    pub(crate) fn close_deferred(mut self) {
        if let Some(file) = self.0.take() { let _ = close_once(file.fd); }
    }
}

pub(crate) fn buffer_bytes<T: Write>(buf: &mut BufWriter<T>, bytes: &[u8]) -> i64 {
    // Go buffers an exactly full write, while Rust can bypass its
    // empty buffer at capacity. The compiler keeps all pending bytes
    // strictly below capacity so neither calls the file on this path.
    assert!(buf.buffer().len() + bytes.len() < BUFIO_SIZE);
    buf.write_all(bytes).expect("proved below native buffer capacity");
    bytes.len() as i64
}

pub(crate) fn flush_once<T: Write>(mut buf: BufWriter<T>) {
    let _ = buf.flush(); // the authenticated source ignores the result
    let _ = buf.into_parts(); // do not silently retry a failed Go Flush on Drop
}

impl DeferredFileWriter {
    pub(crate) fn write_ignored(&mut self, bytes: &[u8]) {
        // fmt.Fprintln already read every operand and ignores both results.
        // The real regular-file write may retain a short prefix on error.
        let _ = self.0.as_mut().expect("proved owner").fd.write_all(bytes);
    }

    pub(crate) fn close_checked(mut self) {
        let file = self.0.take().expect("proved deferred close");
        if let Err(e) = close_once(file.fd) {
            write_error(b"close", &file.path, &e);
        }
    }
}
