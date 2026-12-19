package compiler

var ownedDirectoryPins = map[string]string{
	"os/dir.go":          "bc8540932fe12e7e5325ec8f0075eaa5014241343ea45f0f9b755f00fc672efc",
	"os/dir_unix.go":     "0de1bd5b40affb85fb104b4f04589fcaad093cd4b8165f6b2161427f7935bad0",
	"os/path.go":         "a901784cb6abfb4817a379bdc909f42090b9cc5e49a6b2dac5c06ee6e844966a",
	"os/removeall_at.go": "77d5ea8558ccf4d1018ac6baad111d67d6bc39ab120cf6efe18065700b6d14eb",
	"io/fs/fs.go":        "8dbcead59f3be21f03691b92b77b8d4430cefb63dd39736f773c492e9265f83d",
	"io/fs/walk.go":      "09de459e421e28f05c2eae1b5848cc616aa0879760d24e955faa056de47c26f0",
}

const nativeOwnedDirectoriesRuntime = `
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
`
