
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

use std::hash::{BuildHasher, RandomState};
use std::os::unix::fs::DirBuilderExt;

const LINUX_O_PATH: i32 = 0o10000000;

pub(crate) struct TempFailure(Vec<u8>);
impl TempFailure {
    fn os(op: &[u8], path: &Path, e: &io::Error) -> Self {
        if e.kind() == io::ErrorKind::WriteZero { return Self(b"short write".to_vec()); }
        let why: &[u8] = match e.raw_os_error() {
            Some(1) => b"operation not permitted",
            Some(17) => b"file exists",
            Some(24) => b"too many open files",
            Some(27) => b"file too large",
            Some(28) => b"no space left on device",
            Some(30) => b"read-only file system",
            Some(122) => b"disk quota exceeded",
            _ => errno_message(e),
        };
        Self([op,b" ",path.as_os_str().as_bytes(),b": ",why].concat())
    }
}

fn temp_pattern(p: &[u8]) -> (&[u8], &[u8]) {
    match p.iter().rposition(|&b| b == b'*') {
        Some(i) => (&p[..i],&p[i+1..]),
        None => (p,b""),
    }
}

fn temporary_leaf(prefix: &[u8], suffix: &[u8]) -> Vec<u8> {
    // A new Rust std randomized state supplies 32 bits for a Go-shaped
    // decimal name. Only exclusive creation is authoritative; there
    // is no claim about reproducing Go's stream or cryptographic strength.
    let n = RandomState::new().hash_one(()) as u32;
    [prefix,n.to_string().as_bytes(),suffix].concat()
}

#[derive(Clone,Copy,PartialEq,Eq)]
struct TempIdentity(u64,u64);

impl TempIdentity {
    fn of(m: &std::fs::Metadata) -> Self { Self(m.dev(),m.ino()) }
}

fn unlink_created(path: &Path, id: TempIdentity, directory: bool) {
    let Ok(m) = std::fs::symlink_metadata(path) else { return; };
    if TempIdentity::of(&m) != id { return; }
    if directory && m.is_dir() {
        // Deliberately nonrecursive: stop rather than delete unknown contents.
        let _ = std::fs::remove_dir(path);
    } else if !directory && m.is_file() && m.nlink() == 1 {
        let _ = std::fs::remove_file(path);
    }
}

struct TrackedTempFile { file: OwnedFile, leaf: Vec<u8>, identity: TempIdentity }
struct TrackedTempDir {
    fd: File, path: PathBuf, leaf: Vec<u8>, identity: TempIdentity, child: Option<(Vec<u8>,TempIdentity)>,
}
impl TrackedTempDir {
    fn anchor(&self) -> PathBuf { PathBuf::from(format!("/proc/self/fd/{}",self.fd.as_raw_fd())) }
}

pub(crate) struct TempScope {
    root: PrivateOutput,
    file: Option<TrackedTempFile>,
    dir: Option<TrackedTempDir>,
    file_deferred: bool,
    dir_deferred: bool,
}

impl TempScope {
    pub(crate) fn fresh() -> Self {
        let deny = || -> ! { fatal(&[b"temporary-file profile: explicit stable canonical empty mode-0700 TMPDIR is required"]); };
        let raw = std::env::var_os("TMPDIR").map(PathBuf::from).unwrap_or_else(|| deny());
        let normalized: PathBuf = raw.components().collect();
        if !raw.is_absolute() || raw.components().any(|c| c == std::path::Component::ParentDir)
            || raw.as_os_str().as_bytes() != normalized.as_os_str().as_bytes() { deny(); }
        let directory = OpenOptions::new().read(true).custom_flags(LINUX_NOFOLLOW|LINUX_NONBLOCK|LINUX_DIRECTORY)
            .open(&raw).unwrap_or_else(|_| deny());
        let root = PrivateOutput { directory, display:raw };
        let actual = std::fs::read_link(root.anchor()).unwrap_or_else(|_| deny());
        if actual.as_os_str().as_bytes() != root.display.as_os_str().as_bytes() { deny(); }
        let m = root.directory.metadata().unwrap_or_else(|_| deny());
        // SAFETY: use the shared Linux owner's no-argument uid query.
        if !m.is_dir() || m.uid() != unsafe { geteuid() } || m.permissions().mode() & 0o7777 != 0o700 { deny(); }
        if std::fs::read_dir(root.anchor()).unwrap_or_else(|_| deny()).next().is_some() { deny(); }
        Self { root, file:None, dir:None, file_deferred:false, dir_deferred:false }
    }

    pub(crate) fn create_file(&mut self, pattern: &[u8]) -> Result<(),TempFailure> {
        assert!(self.file.is_none());
        let (prefix,suffix) = temp_pattern(pattern);
        for _ in 0..10_000 {
            let leaf = temporary_leaf(prefix,suffix);
            let name = std::ffi::OsStr::from_bytes(&leaf);
            let path = self.root.display.join(name);
            let open = OpenOptions::new().read(true).write(true).create_new(true).mode(0o600)
                .custom_flags(LINUX_NOFOLLOW|LINUX_NONBLOCK).open(self.root.anchor().join(name));
            match open {
                Ok(fd) => {
                    let m = fd.metadata().map_err(|e| TempFailure::os(b"stat",&path,&e))?;
                    self.file = Some(TrackedTempFile { file:OwnedFile { fd,path }, leaf, identity:TempIdentity::of(&m) });
                    return Ok(());
                }
                Err(e) if e.kind() == io::ErrorKind::AlreadyExists => continue,
                Err(e) => return Err(TempFailure::os(b"open",&path,&e)),
            }
        }
        let pattern = [prefix,b"*",suffix].concat();
        Err(TempFailure::os(b"createtemp",&self.root.display.join(std::ffi::OsStr::from_bytes(&pattern)),&io::Error::from_raw_os_error(17)))
    }

    pub(crate) fn create_dir(&mut self, pattern: &[u8]) -> Result<(),TempFailure> {
        assert!(self.file_deferred && self.dir.is_none());
        let (prefix,suffix) = temp_pattern(pattern);
        for _ in 0..10_000 {
            let leaf = temporary_leaf(prefix,suffix);
            let name = std::ffi::OsStr::from_bytes(&leaf);
            let anchored = self.root.anchor().join(name);
            let path = self.root.display.join(name);
            match std::fs::DirBuilder::new().mode(0o700).create(&anchored) {
                Ok(()) => {},
                Err(e) if e.kind() == io::ErrorKind::AlreadyExists => continue,
                Err(e) => return Err(TempFailure::os(b"mkdir",&path,&e)),
            }
            let m = std::fs::symlink_metadata(&anchored).map_err(|e| TempFailure::os(b"stat",&path,&e))?;
            let identity = TempIdentity::of(&m);
            // MkdirTemp itself does not need read access to the newly
            // created directory. Keep its identity even if umask masked
            // owner permission bits; the later WriteFile has its own check.
            let fd = match OpenOptions::new().read(true).custom_flags(LINUX_O_PATH|LINUX_NOFOLLOW|LINUX_DIRECTORY).open(&anchored) {
                Ok(fd) => fd,
                Err(e) => {
                    unlink_created(&anchored,identity,true);
                    return Err(TempFailure::os(b"open",&path,&e));
                }
            };
            let current = fd.metadata().map_err(|e| TempFailure::os(b"stat",&path,&e))?;
            if !current.is_dir() || TempIdentity::of(&current) != identity {
                return Err(TempFailure(b"temporary-file profile: created directory changed".to_vec()));
            }
            self.dir = Some(TrackedTempDir { fd,path,leaf,identity,child:None });
            return Ok(());
        }
        let pattern = [prefix,b"*",suffix].concat();
        Err(TempFailure::os(b"mkdirtemp",&self.root.display.join(std::ffi::OsStr::from_bytes(&pattern)),&io::Error::from_raw_os_error(17)))
    }

    pub(crate) fn defer_file(&mut self) {
        assert!(self.file.is_some() && !self.file_deferred);
        self.file_deferred=true;
    }
    pub(crate) fn defer_dir(&mut self) {
        assert!(self.file_deferred && self.dir.is_some() && !self.dir_deferred);
        self.dir_deferred=true;
    }

    pub(crate) fn write_file(&mut self, bytes: &[u8]) -> Result<(),TempFailure> {
        let f = &mut self.file.as_mut().expect("proved file owner").file;
        f.fd.write_all(bytes).map_err(|e| TempFailure::os(b"write",&f.path,&e))
    }

    pub(crate) fn write_child(&mut self, leaf: &[u8], bytes: &[u8], mode: u32) -> Result<(),TempFailure> {
        assert!(!leaf.is_empty() && leaf != b"." && leaf != b".." && !leaf.contains(&b'/') && !leaf.contains(&0));
        let d = self.dir.as_mut().expect("proved directory owner");
        assert!(d.child.is_none());
        let name = std::ffi::OsStr::from_bytes(leaf);
        let path = d.path.join(name);
        let mut f = OpenOptions::new().write(true).create_new(true).mode(mode).custom_flags(LINUX_NOFOLLOW|LINUX_NONBLOCK)
            .open(d.anchor().join(name)).map_err(|e| TempFailure::os(b"open",&path,&e))?;
        let m = f.metadata().map_err(|e| TempFailure::os(b"stat",&path,&e))?;
        d.child = Some((leaf.to_vec(),TempIdentity::of(&m)));
        let write = f.write_all(bytes);
        let close = close_once(f);
        if let Err(e) = write { return Err(TempFailure::os(b"write",&path,&e)); }
        close.map_err(|e| TempFailure::os(b"close",&path,&e))
    }

    fn print(prefix: &[u8], path: &Path) {
        write_stdout(&[prefix,b" ",path.as_os_str().as_bytes(),b"\n"].concat());
    }
    pub(crate) fn print_file(&self,p: &[u8]) { Self::print(p,&self.file.as_ref().expect("proved file owner").file.path); }
    pub(crate) fn print_dir(&self,p: &[u8]) { Self::print(p,&self.dir.as_ref().expect("proved directory owner").path); }

    fn cleanup_dir(&self, d: &TrackedTempDir) {
        let path = self.root.anchor().join(std::ffi::OsStr::from_bytes(&d.leaf));
        let Ok(st) = std::fs::symlink_metadata(&path) else { return; };
        if !st.is_dir() || TempIdentity::of(&st) != d.identity { return; }
        // Go's RemoveAll first tries removing the entry itself. Even
        // an unreadable empty directory can be removed from its parent.
        match std::fs::remove_dir(&path) {
            Ok(()) => return,
            Err(e) if matches!(e.raw_os_error(), Some(17|39)) => {},
            Err(_) => return,
        }
        let Some((leaf,id)) = &d.child else { return; };
        // A nonempty Go RemoveAll needs to open and enumerate the
        // directory. Do not delete a known child directly if this
        // would bypass a permission failure or the directory changed.
        let Ok(fd) = OpenOptions::new().read(true).custom_flags(LINUX_NOFOLLOW|LINUX_NONBLOCK|LINUX_DIRECTORY).open(&path)
            else { return; };
        let Ok(m) = fd.metadata() else { return; };
        if !m.is_dir() || TempIdentity::of(&m) != d.identity { return; }
        let anchor = PathBuf::from(format!("/proc/self/fd/{}",fd.as_raw_fd()));
        let Ok(mut entries) = std::fs::read_dir(&anchor) else { return; };
        let Some(Ok(entry)) = entries.next() else { return; };
        if entry.file_name().as_bytes() != leaf.as_slice() || entries.next().is_some() { return; }
        unlink_created(&anchor.join(std::ffi::OsStr::from_bytes(leaf)),*id,false);
        unlink_created(&path,d.identity,true);
    }

    pub(crate) fn finish(self, result: Result<(),TempFailure>) {
        // The compiler proves registration order, so cleanup is known LIFO.
        if self.dir_deferred {
            self.cleanup_dir(self.dir.as_ref().expect("proved directory cleanup"));
        }
        if self.file_deferred {
            let f = self.file.as_ref().expect("proved file cleanup");
            unlink_created(&self.root.anchor().join(std::ffi::OsStr::from_bytes(&f.leaf)),f.identity,false);
        }
        if let Err(e) = result { fatal(&[&e.0]); }
    }
}
