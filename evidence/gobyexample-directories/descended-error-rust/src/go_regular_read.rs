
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

use std::collections::{BTreeMap, BTreeSet};
use std::os::unix::fs::DirBuilderExt;

const DIRECTORY_O_PATH: i32 = 0o10000000;

pub(crate) struct DirectoryFailure(Vec<u8>);
impl DirectoryFailure {
    fn os(op: &[u8], path: &[u8], error: &io::Error) -> Self {
        let message: &[u8] = match error.raw_os_error() {
            Some(1) => b"operation not permitted",
            Some(17) => b"file exists",
            Some(24) => b"too many open files",
            Some(27) => b"file too large",
            Some(28) => b"no space left on device",
            Some(30) => b"read-only file system",
            Some(39) => b"directory not empty",
            Some(122) => b"disk quota exceeded",
            _ => errno_message(error),
        };
        if error.kind() == io::ErrorKind::WriteZero { return Self(b"short write".to_vec()); }
        Self([op, b" ", path, b": ", message].concat())
    }

    fn authority() -> Self {
        Self(b"owned directory profile: untracked or replaced directory entry".to_vec())
    }
}

#[derive(Clone, Copy, PartialEq, Eq)]
struct DirectoryIdentity(u64,u64);
impl DirectoryIdentity {
    fn of(meta: &std::fs::Metadata) -> Self { Self(meta.dev(),meta.ino()) }
}

struct DirectoryNode {
    id: DirectoryIdentity,
    fd: Option<File>, // Only directories retain their owned O_PATH handles.
    live_file: Option<File>, // Anchor file identity until cleanup; no public operation uses it.
}
impl DirectoryNode {
    fn is_dir(&self) -> bool { self.fd.is_some() }
    fn matches(&self, meta: &std::fs::Metadata) -> bool {
        DirectoryIdentity::of(meta) == self.id &&
            if self.is_dir() { meta.is_dir() } else { meta.is_file() && meta.nlink() == 1 }
    }
}

pub(crate) struct DirectoryEntry {
    name: Vec<u8>,
    is_dir: bool,
}

pub(crate) struct DirectoryScope {
    root: File,
    entries: BTreeMap<Vec<u8>, DirectoryNode>,
    cwd: Vec<u8>,
    deferred: Option<Vec<u8>>,
}

fn owned_directory_anchor(fd: &File) -> PathBuf {
    PathBuf::from(format!("/proc/self/fd/{}",fd.as_raw_fd()))
}

fn owned_directory_os(x: &[u8]) -> &std::ffi::OsStr { std::ffi::OsStr::from_bytes(x) }

fn owned_directory_join(parent: &[u8], leaf: &[u8]) -> Vec<u8> {
    if parent.is_empty() { leaf.to_vec() } else { [parent,b"/",leaf].concat() }
}

fn owned_directory_split(path: &[u8]) -> (&[u8], &[u8]) {
    match path.iter().rposition(|&x| x == b'/') {
        Some(i) => (&path[..i], &path[i+1..]),
        None => (b"",path),
    }
}

fn owned_directory_open(path: &Path) -> io::Result<File> {
    OpenOptions::new().read(true)
        .custom_flags(LINUX_NOFOLLOW | LINUX_NONBLOCK | LINUX_DIRECTORY | DIRECTORY_O_PATH)
        .open(path)
}

impl DirectoryScope {
    pub(crate) fn fresh() -> Self {
        let deny = || -> ! { fatal(&[b"owned directory profile: current directory must be the explicit canonical caller-owned mode-0700 TMPDIR"]); };
        let raw=std::env::var_os("TMPDIR").map(PathBuf::from).unwrap_or_else(||deny());
        let actual=std::env::current_dir().unwrap_or_else(|_|deny());
        if !raw.is_absolute() || raw.as_os_str().as_bytes() != actual.as_os_str().as_bytes() {deny();}
        // Bind actual cwd, not a string-specified path elsewhere. Only
        // this attached private directory is ever the root of traversal.
        let root=owned_directory_open(Path::new(".")).unwrap_or_else(|_|deny());
        let anchor=owned_directory_anchor(&root);
        let real=std::fs::read_link(&anchor).unwrap_or_else(|_|deny());
        let meta=root.metadata().unwrap_or_else(|_|deny());
        // SAFETY: the shared Linux geteuid query has no arguments.
        if real.as_os_str().as_bytes()!=raw.as_os_str().as_bytes() || !meta.is_dir() ||
            meta.uid()!=unsafe{geteuid()} || meta.permissions().mode()&0o7777!=0o700 {deny();}
        // No listing of the private root. A new top-level mkdir below
        // uses real exclusivity; pre-existing names are never reused.
        Self{root,entries:BTreeMap::new(),cwd:Vec::new(),deferred:None}
    }

    fn dir(&self, path: &[u8]) -> &File {
        if path.is_empty() { &self.root }
        else { self.entries.get(path).and_then(|e|e.fd.as_ref()).expect("typed owned directory") }
    }

    fn anchored(&self, known: &[u8]) -> PathBuf {
        let (parent,leaf)=owned_directory_split(known);
        owned_directory_anchor(self.dir(parent)).join(owned_directory_os(leaf))
    }

    fn check_search(&self, known: &[u8], op: &[u8], shown: &[u8]) -> Result<(),DirectoryFailure> {
        // Opening "." via the descriptor tests actual search permission
        // on this component; merely holding O_PATH would bypass it.
        owned_directory_open(&owned_directory_anchor(self.dir(known)).join("."))
            .map(|_|()).map_err(|e|DirectoryFailure::os(op,shown,&e))
    }

    fn fixed_path(&self, raw: &[u8], op: &[u8]) -> Result<Vec<u8>,DirectoryFailure> {
        self.check_search(&self.cwd, op, raw)?;
        if raw == b"." {return Ok(self.cwd.clone());}
        let full=owned_directory_join(&self.cwd,raw);
        let mut at=self.cwd.clone();
        let mut components=raw.split(|&x|x==b'/').peekable();
        while let Some(leaf)=components.next() {
            at=owned_directory_join(&at,leaf);
            if components.peek().is_some(){self.check_search(&at,op,raw)?;}
        }
        Ok(full)
    }

    pub(crate) fn mkdir(&mut self, raw: &[u8], mode: u32, all: bool) -> Result<(),DirectoryFailure> {
        let mut path=self.cwd.clone();
        let mut partial=Vec::new();
        let mut components=raw.split(|&x|x==b'/').peekable();
        while let Some(leaf)=components.next() {
            partial=owned_directory_join(&partial,leaf);
            let shown=if all {partial.as_slice()} else {raw};
            let child=owned_directory_join(&path,leaf);
            self.check_search(&path,b"mkdir",shown)?;
            if all || components.peek().is_none() {
                if !all || !self.entries.contains_key(&child) {
                    let place=self.anchored(&child);
                    std::fs::DirBuilder::new().mode(mode).create(&place)
                        .map_err(|e|DirectoryFailure::os(b"mkdir",shown,&e))?;
                    let fd=owned_directory_open(&place)
                        .map_err(|e|DirectoryFailure::os(b"open",shown,&e))?;
                    let meta=fd.metadata().map_err(|e|DirectoryFailure::os(b"stat",shown,&e))?;
                    if !meta.is_dir() {return Err(DirectoryFailure::authority());}
                    self.entries.insert(child.clone(),DirectoryNode{id:DirectoryIdentity::of(&meta),fd:Some(fd),live_file:None});
                }
            }
            path=child;
        }
        Ok(())
    }

    pub(crate) fn write_file(&mut self,raw:&[u8], bytes:&[u8], mode:u32)->Result<(),DirectoryFailure>{
        let full=self.fixed_path(raw,b"open")?;
        let path=self.anchored(&full);
        let mut fd=OpenOptions::new().write(true).mode(mode).create_new(true)
            .custom_flags(LINUX_NOFOLLOW|LINUX_NONBLOCK).open(&path)
            .map_err(|e|DirectoryFailure::os(b"open",raw,&e))?;
        let meta=fd.metadata().map_err(|e|DirectoryFailure::os(b"stat",raw,&e))?;
        if !meta.is_file() || meta.nlink()!=1 {return Err(DirectoryFailure::authority());}
        // Retain a separate O_PATH descriptor for provenance without
        // extending the lifetime of the original writable file or its close.
        let witness=OpenOptions::new().read(true).custom_flags(LINUX_NOFOLLOW|DIRECTORY_O_PATH)
            .open(&path).map_err(|e|DirectoryFailure::os(b"open",raw,&e))?;
        let observed=witness.metadata().map_err(|e|DirectoryFailure::os(b"stat",raw,&e))?;
        if !observed.is_file() || DirectoryIdentity::of(&observed)!=DirectoryIdentity::of(&meta) {
            return Err(DirectoryFailure::authority());
        }
        self.entries.insert(full,DirectoryNode{id:DirectoryIdentity::of(&meta),fd:None,live_file:Some(witness)});
        let written=fd.write_all(bytes);
        let closed=close_once(fd);
        written.map_err(|e|DirectoryFailure::os(b"write",raw,&e))?;
        closed.map_err(|e|DirectoryFailure::os(b"close",raw,&e))
    }

    pub(crate) fn chdir(&mut self,raw:&[u8])->Result<(),DirectoryFailure>{
        let mut at=self.cwd.clone();
        self.check_search(&at,b"chdir",raw)?;
        for step in raw.split(|&x|x==b'/') {
            // Ascend using proved logical keys. Never resolve '..' through
            // a host path; lowerer requires staying inside the root.
            at=if step==b".." {owned_directory_split(&at).0.to_vec()}
                else {owned_directory_join(&at,step)};
            self.check_search(&at,b"chdir",raw)?;
        }
        self.cwd=at;
        Ok(())
    }

    fn list_known(&self,full:&[u8],shown:&[u8])->Result<Vec<DirectoryEntry>,DirectoryFailure>{
        let read=std::fs::read_dir(owned_directory_anchor(self.dir(full)))
            .map_err(|e|DirectoryFailure::os(b"open",shown,&e))?;
        let mut result=Vec::new();
        let mut seen=BTreeSet::new();
        for entry in read {
            let entry=entry.map_err(|e|DirectoryFailure::os(b"readdirent",shown,&e))?;
            let leaf=entry.file_name();
            let name=leaf.as_bytes();
            let key=owned_directory_join(full,name);
            let known=self.entries.get(&key).ok_or_else(DirectoryFailure::authority)?;
            // The raw name has now matched a tracked entry. Only at this
            // point inspect its no-follow metadata; no unknown path opens.
            let meta=std::fs::symlink_metadata(self.anchored(&key)).map_err(|_|DirectoryFailure::authority())?;
            if !known.matches(&meta) || !seen.insert(name.to_vec()) {return Err(DirectoryFailure::authority());}
            result.push(DirectoryEntry{name:name.to_vec(),is_dir:known.is_dir()});
        }
        if seen.len()!=self.entries.keys().filter(|k|owned_directory_split(k).0==full).count() {
            return Err(DirectoryFailure::authority());
        }
        result.sort_by(|a,b| a.name.cmp(&b.name)); // Go compares underlying string bytes.
        Ok(result)
    }

    pub(crate) fn read_dir(&self,raw:&[u8])->Result<Vec<DirectoryEntry>,DirectoryFailure>{
        let full=self.fixed_path(raw,b"open")?;
        self.list_known(&full,raw)
    }

    pub(crate) fn print(&self,bytes:&[u8]){write_stdout(&[bytes,b"\n"].concat());}
    fn print_row(prefix:&[u8], name:&[u8], dir:bool){
        let yes:&[u8]=if dir{b"true"}else{b"false"};
        write_stdout(&[prefix,b" ",name,b" ",yes,b"\n"].concat());
    }

    pub(crate) fn print_list(&self,entries:&[DirectoryEntry],prefix:&[u8]){
        for e in entries {Self::print_row(prefix,&e.name,e.is_dir);}
    }

    pub(crate) fn walk_dir(&self,raw:&[u8],prefix:&[u8])->Result<(),DirectoryFailure>{
        let key=self.fixed_path(raw,b"lstat")?;
        let mut pending=vec![(key,raw.to_vec(),true)];
        while let Some((path,display,is_dir))=pending.pop(){
            let known=self.entries.get(&path).ok_or_else(DirectoryFailure::authority)?;
            let observed=std::fs::symlink_metadata(self.anchored(&path)).map_err(|_|DirectoryFailure::authority())?;
            if !known.matches(&observed) || is_dir!=known.is_dir(){return Err(DirectoryFailure::authority());}
            Self::print_row(prefix,&display,is_dir);
            if is_dir{
                // Go invokes the successful callback before reading children.
                // Its proved error-only second visit just returns the error.
                for child in self.list_known(&path,&display)?.into_iter().rev(){
                    pending.push((owned_directory_join(&path,&child.name),owned_directory_join(&display,&child.name),child.is_dir));
                }
            }
        }
        Ok(())
    }

    pub(crate) fn defer_removal(&mut self,leaf:&[u8]){
        self.deferred=Some(leaf.to_vec());
    }

    fn remove_owned(&self,top:Vec<u8>){
        // Only this ledger participates in cleanup. On an unreadable dir
        // preserve any child, like the ignored Go RemoveAll error. Unknown
        // entries are never enumerated/opened/unlinked by this routine.
        let mut pending=vec![(top,false)];
        while let Some((key,after_children))=pending.pop(){
            let Some(known)=self.entries.get(&key) else{continue};
            let loc=self.anchored(&key);
            let Ok(meta)=std::fs::symlink_metadata(&loc) else{continue};
            if !known.matches(&meta){continue;}
            if !known.is_dir(){
                // Keep the O_PATH handle alive until the inode comparison
                // and exact once unlink have completed.
                if known.live_file.is_some(){let _=std::fs::remove_file(&loc);}
                continue;
            }
            match std::fs::remove_dir(&loc){
                Ok(())=>continue,
                Err(e) if !after_children && matches!(e.raw_os_error(),Some(13|17|39))=>{},
                Err(_)=>continue,
            }
            // Reopening for read matches Go's decision to descend. Identity
            // must still be the same directory; never consider its dirents.
            let Ok(probe)=OpenOptions::new().read(true).custom_flags(LINUX_NOFOLLOW|LINUX_NONBLOCK|LINUX_DIRECTORY).open(&loc)
                else{continue};
            if !probe.metadata().is_ok_and(|m|known.matches(&m)){continue;}
            pending.push((key.clone(),true));
            for child in self.entries.keys().rev(){
                if owned_directory_split(child).0==key.as_slice(){pending.push((child.clone(),false));}
            }
        }
    }

    pub(crate) fn finish(self,result:Result<(),DirectoryFailure>){
        if let Some(leaf)=&self.deferred{
            // The argument is a value captured at defer, but its relative
            // path is resolved by Go when invoked, not at registration.
            let actual=owned_directory_join(&self.cwd,leaf);
            if self.entries.contains_key(&actual) {self.remove_owned(actual);}
        }
        if let Err(failure)=result{fatal(&[&failure.0]);}
    }
}
