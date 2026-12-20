package compiler

const nativeRegularTempRuntime = `
use std::hash::{BuildHasher, RandomState};
use std::os::unix::fs::DirBuilderExt;

const LINUX_O_PATH: i32 = 0o10000000;

pub(crate) struct TempFailure(Vec<u8>);
impl TempFailure {
    pub(crate) fn test_failure(self) -> ! { panic!("{}", String::from_utf8_lossy(&self.0)); }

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

fn temp_descriptor_path(f:&File) -> PathBuf {
    PathBuf::from(format!("/proc/self/fd/{}",f.as_raw_fd()))
}

fn temp_descriptor_path_metadata(f:&File) -> io::Result<std::fs::Metadata> {
    // Resolve the owned live descriptor, never the candidate removal path.
    std::fs::metadata(temp_descriptor_path(f))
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
        Self::anchored_env_root(true).unwrap_or_else(|_| fatal(&[b"temporary-file profile: explicit stable canonical empty mode-0700 TMPDIR is required"]))
    }

    fn anchored_env_root(require_empty: bool) -> Result<Self,TempFailure> {
        let raw=std::env::var_os("TMPDIR").map(PathBuf::from).ok_or_else(Self::invalid_root)?;
        Self::anchored_root(raw,require_empty)
    }

    fn invalid_root() -> TempFailure {
        TempFailure(b"temporary-file profile: explicit stable canonical mode-0700 TMPDIR is required".to_vec())
    }

    fn anchored_root(raw: PathBuf,require_empty: bool) -> Result<Self,TempFailure> {
        let normalized: PathBuf = raw.components().collect();
        if !raw.is_absolute() || raw.components().any(|c| c == std::path::Component::ParentDir)
            || raw.as_os_str().as_bytes() != normalized.as_os_str().as_bytes() { return Err(Self::invalid_root()); }
        let directory = OpenOptions::new().read(true).custom_flags(LINUX_NOFOLLOW|LINUX_NONBLOCK|LINUX_DIRECTORY)
            .open(&raw).map_err(|_| Self::invalid_root())?;
        let root = PrivateOutput { directory, display:raw };
        let actual = std::fs::read_link(root.anchor()).map_err(|_| Self::invalid_root())?;
        if actual.as_os_str().as_bytes() != root.display.as_os_str().as_bytes() { return Err(Self::invalid_root()); }
        let m = root.directory.metadata().map_err(|_| Self::invalid_root())?;
        // SAFETY: use the shared Linux owner's no-argument uid query.
        if !m.is_dir() || m.uid() != unsafe { geteuid() } || m.permissions().mode() & 0o7777 != 0o700 { return Err(Self::invalid_root()); }
        if require_empty && std::fs::read_dir(root.anchor()).map_err(|_|Self::invalid_root())?.next().is_some() {
            return Err(TempFailure(b"temporary-file profile: explicit stable canonical empty mode-0700 TMPDIR is required".to_vec()));
        }
        Ok(Self { root, file:None, dir:None, file_deferred:false, dir_deferred:false })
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
        assert!(self.file_deferred);
        self.create_owned_dir(pattern)
    }

    fn create_owned_dir(&mut self, pattern: &[u8]) -> Result<(),TempFailure> {
        assert!(self.dir.is_none());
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
            let current = match fd.metadata() {
                Ok(meta) => meta,
                Err(e) => {
                    // Roll back only while the open directory and its
                    // registered parent entry both prove the saved identity.
                    if temp_descriptor_path_metadata(&fd).is_ok_and(|meta| meta.is_dir() && TempIdentity::of(&meta)==identity) {
                        unlink_created(&anchored,identity,true);
                    }
                    return Err(TempFailure::os(b"stat",&path,&e));
                }
            };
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
        // The already-owned O_PATH descriptor pins the directory. read_dir
        // opens its anchor with normal read permission instead of reopening
        // the namespace entry into a second simultaneous descriptor.
        let Ok(m) = d.fd.metadata() else { return; };
        if !m.is_dir() || TempIdentity::of(&m) != d.identity { return; }
        let anchor = d.anchor();
        {
            let Ok(mut entries) = std::fs::read_dir(&anchor) else { return; };
            let Some(Ok(entry)) = entries.next() else { return; };
            if entry.file_name().as_bytes() != leaf.as_slice() || entries.next().is_some() { return; }
        }
        let Ok(st) = std::fs::symlink_metadata(&path) else { return; };
        if !st.is_dir() || TempIdentity::of(&st) != d.identity { return; }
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

pub(crate) struct TestOwnedTemp {
    scope: TempScope,
    file: Option<File>,
    // Retained independently of the checked writable descriptor. O_PATH
    // pins the inode through normal and unwind cleanup without another writer.
    identity_pin: Option<File>,
    finished: bool,
}

impl TestOwnedTemp {
    pub(crate) fn new() -> Result<Self,TempFailure> {
        Self::from_scope(TempScope::anchored_env_root(false)?)
    }

    fn from_scope(mut scope:TempScope) -> Result<Self,TempFailure> {
        scope.create_owned_dir(b"rg-test-*")?;
        Ok(Self{scope,file:None,identity_pin:None,finished:false})
    }

    pub(crate) fn create(&mut self, pattern: &[u8]) -> Result<(),TempFailure> {
        assert!(self.file.is_none());
        assert!(pattern.len() <= 128 && !pattern.contains(&b'/') && !pattern.contains(&0));
        let d = self.scope.dir.as_mut().expect("owned test directory");
        assert!(d.child.is_none());
        let (prefix,suffix) = temp_pattern(pattern);
        for _ in 0..10_000 {
            let leaf = temporary_leaf(prefix,suffix);
            let name = std::ffi::OsStr::from_bytes(&leaf);
            let path = d.path.join(name);
            match OpenOptions::new().read(true).write(true).create_new(true).mode(0o600)
                .custom_flags(LINUX_NOFOLLOW|LINUX_NONBLOCK).open(d.anchor().join(name)) {
                Ok(f) => {
                    let id = match f.metadata() {
                        Ok(meta) => TempIdentity::of(&meta),
                        Err(e) => {
                            // Keep f alive while recovering identity by its
                            // descriptor, without trusting the removal path.
                            if let Ok(meta) = temp_descriptor_path_metadata(&f) {
                                if meta.is_file() && meta.nlink() == 1 {
                                    unlink_created(&d.anchor().join(name),TempIdentity::of(&meta),false);
                                }
                            }
                            // If neither observation succeeded, fail closed.
                            return Err(TempFailure::os(b"stat",&path,&e));
                        }
                    };
                    // Bind the non-I/O handle from our live descriptor, not a
                    // second name lookup that could acquire a replacement.
                    let fd_path=temp_descriptor_path(&f);
                    match OpenOptions::new().read(true).custom_flags(LINUX_O_PATH).open(fd_path) {
                        Ok(pin) => self.identity_pin=Some(pin),
                        Err(e) => {
                            unlink_created(&d.anchor().join(name),id,false);
                            return Err(TempFailure::os(b"open",&path,&e));
                        }
                    }
                    d.child=Some((leaf,id));
                    self.file=Some(f);
                    return Ok(());
                }
                Err(e) if e.kind()==io::ErrorKind::AlreadyExists => continue,
                Err(e) => return Err(TempFailure::os(b"open",&path,&e)),
            }
        }
        Err(TempFailure::os(b"createtemp",&d.path,&io::Error::from_raw_os_error(17)))
    }

    fn display_path(&self) -> PathBuf {
        let d=self.scope.dir.as_ref().expect("owned test directory");
        d.path.join(std::ffi::OsStr::from_bytes(&d.child.as_ref().expect("owned test child").0))
    }

    pub(crate) fn write(&mut self, data:&[u8]) -> Result<(),TempFailure> {
        let path=self.display_path();
        self.file.as_mut().expect("open test child").write_all(data)
            .map_err(|e|TempFailure::os(b"write",&path,&e))
    }

    pub(crate) fn sync(&self) -> Result<(),TempFailure> {
        let path=self.display_path();
        self.file.as_ref().expect("open test child").sync_all()
            .map_err(|e|TempFailure::os(b"sync",&path,&e))
    }

    pub(crate) fn close(&mut self) -> Result<(),TempFailure> {
        let path=self.display_path();
        close_once(self.file.take().expect("open test child"))
            .map_err(|e|TempFailure::os(b"close",&path,&e))
    }
    pub(crate) fn finish(mut self) -> Result<(),TempFailure> {
        assert!(self.file.is_none());
        let d=self.scope.dir.as_ref().expect("owned test directory");
        let owned=||TempFailure(b"test TempDir cleanup: unexpected or replaced entry".to_vec());
        let shown=&d.path;
        let placed=self.scope.root.anchor().join(std::ffi::OsStr::from_bytes(&d.leaf));
        let dir_meta=std::fs::symlink_metadata(&placed).map_err(|e|TempFailure::os(b"stat",shown,&e))?;
        if !dir_meta.is_dir() || TempIdentity::of(&dir_meta)!=d.identity {return Err(owned());}
        let anchor=d.anchor();
        let Some((leaf,id))=&d.child else {return Err(owned());};
        let pin=self.identity_pin.as_ref().ok_or_else(owned)?;
        let pin_meta=pin.metadata().map_err(|e|TempFailure::os(b"stat",shown,&e))?;
        if !pin_meta.is_file() || TempIdentity::of(&pin_meta)!=*id {return Err(owned());}
        let mut entries=std::fs::read_dir(&anchor).map_err(|e|TempFailure::os(b"readdir",shown,&e))?;
        let entry=entries.next().ok_or_else(owned)?.map_err(|e|TempFailure::os(b"readdir",shown,&e))?;
        if entries.next().is_some() || entry.file_name().as_bytes()!=leaf { return Err(owned()); }
        let name=std::ffi::OsStr::from_bytes(leaf);
        let child=anchor.join(name);
        let child_meta=std::fs::symlink_metadata(&child).map_err(|e|TempFailure::os(b"stat",&shown.join(name),&e))?;
        if !child_meta.is_file() || child_meta.nlink()!=1 || TempIdentity::of(&child_meta)!=*id { return Err(owned()); }
        std::fs::remove_file(&child).map_err(|e|TempFailure::os(b"remove",&shown.join(name),&e))?;
        let dir_meta=std::fs::symlink_metadata(&placed).map_err(|e|TempFailure::os(b"stat",shown,&e))?;
        if !dir_meta.is_dir() || TempIdentity::of(&dir_meta)!=d.identity {return Err(owned());}
        std::fs::remove_dir(&placed).map_err(|e|TempFailure::os(b"remove",shown,&e))?;
        self.finished=true;
        Ok(())
    }
}

impl Drop for TestOwnedTemp {
    fn drop(&mut self) {
        if !self.finished {
            drop(self.file.take());
            self.scope.cleanup_dir(self.scope.dir.as_ref().expect("owned test directory"));
        }
    }
}
`
