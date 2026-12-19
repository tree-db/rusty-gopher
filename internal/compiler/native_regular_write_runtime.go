package compiler

const nativeRegularWriteRuntime = `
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
`
