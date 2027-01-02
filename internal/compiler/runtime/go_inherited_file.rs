//! Private proposed Linux amd64 borrowed inherited-File semantic kernel.
//! Not wired to any typed-IR source/provider/runtime. In particular the
//! caller MUST independently own startup/descriptor/signal/poller semantics
//! and materialize canonical Go error dynamic values; these RawStatus rows
//! are not a substitute for InterfaceValue, PathError or syscall.Errno.

#[cfg(not(all(target_os = "linux", target_arch = "x86_64", target_env = "gnu")))]
compile_error!("unsupported inherited File runtime target");

use crate::go_memory::{Ptr, Slice};
use std::cell::RefCell;
use std::io;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Role { Stdin, Stdout, Stderr }

impl Role {
    fn fd(self) -> i32 {
        match self { Self::Stdin => 0, Self::Stdout => 1, Self::Stderr => 2 }
    }
    pub fn path(self) -> &'static [u8] {
        match self { Self::Stdin => b"/dev/stdin", Self::Stdout => b"/dev/stdout", Self::Stderr => b"/dev/stderr" }
    }
}

// The checked Go nominal *os.File pointer maps to the common Go Ptr
// identity. Distinct Go objects may refer to the same kernel open file
// description, not the same Go pointer. No owned descriptor or Drop-close.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct InheritedFile {
    role: Role,
    initial_flags: Option<i32>,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Operation { Read, Write }
impl Operation {
    pub fn path_error_name(self) -> &'static [u8] { match self { Self::Read => b"read", Self::Write => b"write" } }
}
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum PathCause { Errno(i32), UnexpectedEof }
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum UnownedEffect { PollWait, StdoutStderrSigpipe }
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum RawStatus {
    Nil,
    Eof,
    InvalidNilReceiver,
    Path { operation: Operation, role: Role, cause: PathCause },
    // Such a row is NOT an admissible translated Go result. The
    // independent provider/runtime profile must own this effect before
    // allowing the kernel to participate in generated execution.
    Unowned { operation: Operation, role: Role, effect: UnownedEffect },
}

const F_GETFL: i32 = 3;
const O_NONBLOCK: i32 = 0o4000;
const O_ASYNC: i32 = 0x2000;
const O_DIRECT: i32 = 0x4000;
const EINTR: i32 = 4;
const EAGAIN: i32 = 11;
const EPIPE: i32 = 32;
const MAX_RW: usize = 1 << 30;

unsafe extern "C" {
    fn fcntl(fd: i32, cmd: i32, ...) -> i32;
    fn fstat(fd: i32, stat: *mut LinuxAmd64Stat) -> i32;
    fn read(fd: i32, dst: *mut u8, count: usize) -> isize;
    fn write(fd: i32, src: *const u8, count: usize) -> isize;
}
// Exact pinned Linux amd64 syscall.Stat_t storage; libc fstat uses the
// same public native ABI here. No fabricated fd provenance, no descriptor
// ownership. We deliberately exclude all pipes/sockets/terminal devices in
// this first runtime scope, so poll registration and SIGPIPE are not waived.
#[repr(C)]
#[derive(Default)]
struct LinuxAmd64Stat {
    dev: u64, ino: u64, nlink: u64, mode: u32, uid: u32, gid: u32,
    pad0: i32, rdev: u64, size: i64, blksize: i64, blocks: i64,
    atim: [i64;2], mtim: [i64;2], ctim: [i64;2], unused: [i64;3],
}
const _: [();144] = [();std::mem::size_of::<LinuxAmd64Stat>()];
const _: [();24] = [();std::mem::offset_of!(LinuxAmd64Stat, mode)];
const _: [();40] = [();std::mem::offset_of!(LinuxAmd64Stat, rdev)];

fn neutral_descriptor_supported(fd: i32) -> bool {
    let flags = unsafe { fcntl(fd, F_GETFL, 0) };
    if flags < 0 || flags & (O_NONBLOCK | O_ASYNC | O_DIRECT) != 0 { return false; }
    let mut info = LinuxAmd64Stat::default();
    if unsafe { fstat(fd,&mut info) } != 0 { return false; }
    // Regular files, directories, and exact Linux /dev/null and /dev/full
    // character-device identities. Different fd access mode remains real;
    // e.g. read from write-only file and write to read-only file are not
    // preflight errors, but are canonical PathError observations.
    match info.mode & 0xf000 {
        0x8000 | 0x4000 => true,
        0x2000 => matches!(info.rdev, 0x103 | 0x107),
        _ => false,
    }
}
pub fn unsupported_effect() -> ! {
    // Outside the explicitly supported descriptor profile. This is not a
    // Go error, panic, success or matching command output. Never construct
    // a false canonical error value for any unowned runtime effect.
    // The diagnostic endpoint itself may be unsupported or invalid. Never
    // panic while reporting an out-of-scope process boundary.
    let _ = std::io::Write::write_all(&mut std::io::stderr(), b"rusty-gopher unsupported inherited File descriptor effect\n");
    std::process::exit(125);
}

pub fn initialize_blocking_numbered_file_roots() {
    if !(0..=2).all(neutral_descriptor_supported) { unsupported_effect(); }
    if initialize_numbered_file_roots().is_err() { unsupported_effect(); }
}

fn errno() -> i32 {
    io::Error::last_os_error().raw_os_error().expect("Linux raw descriptor errno")
}

struct Roots {
    stdin: Ptr<InheritedFile>,
    stdout: Ptr<InheritedFile>,
    stderr: Ptr<InheritedFile>,
}
thread_local! {
    // The ordinary compiler's supported sequential executor must
    // initialize actual stock roots once, in checked startup order.
    // Lazy initialization at first source load is not accepted.
    static ROOTS: RefCell<Option<Roots>> = const { RefCell::new(None) };
}

fn sample(role: Role) -> Ptr<InheritedFile> {
    // The actual Go NewFile call uses F_GETFL, treats failure as zero
    // flags, and still allocates for a non-negative descriptor number.
    // Unlike BorrowedFd::borrow_raw this remains well-defined for an
    // invalid numbered fd; FFI returns the real errno.
    let flags = unsafe { fcntl(role.fd(), F_GETFL, 0) };
    Ptr::new(InheritedFile {
        role,
        initial_flags: if flags < 0 { None } else { Some(flags) },
    })
}

// This is only a private prospective mechanism for the exact one
// checked startup owner. It does not perform Go's nonblocking netpoll
// registration or emulate runtime signal policy. The owning compiler
// transaction must separately account for both before any invocation.
fn initialize_numbered_file_roots() -> Result<(), &'static str> {
    ROOTS.with(|cell| {
        let mut roots = cell.borrow_mut();
        if roots.is_some() { return Err("duplicate inherited File startup roots"); }
        let stdin = sample(Role::Stdin);
        let stdout = sample(Role::Stdout);
        let stderr = sample(Role::Stderr);
        for root in [&stdin,&stdout,&stderr] {
            let flags=root.deref_place().load().initial_flags;
            if flags.is_none_or(|n| n & (O_NONBLOCK | O_ASYNC | O_DIRECT) != 0) {
                return Err("changed inherited File startup descriptor flags");
            }
        }
        *roots = Some(Roots { stdin, stdout, stderr });
        Ok(())
    })
}
pub fn root(role: Role) -> Result<Ptr<InheritedFile>, &'static str> {
    ROOTS.with(|cell| {
        let roots = cell.borrow();
        let roots = roots.as_ref().ok_or("missing actual inherited File startup")?;
        Ok(match role {
            Role::Stdin => roots.stdin.clone(),
            Role::Stdout => roots.stdout.clone(),
            Role::Stderr => roots.stderr.clone(),
        })
    })
}

impl InheritedFile {
    fn nonblocking(self) -> bool {
        self.initial_flags.is_some_and(|n| n & O_NONBLOCK != 0)
    }
    fn path(self, operation: Operation, cause: PathCause) -> RawStatus {
        RawStatus::Path { operation, role: self.role, cause }
    }
    fn unowned(self, operation: Operation, effect: UnownedEffect) -> RawStatus {
        RawStatus::Unowned { operation, role: self.role, effect }
    }
}

pub fn read_raw(receiver: Ptr<InheritedFile>, dst: Slice<u8>) -> (i64, RawStatus) {
    // Go File.checkValid happens before the empty-slice fast return.
    if receiver.is_nil() { return (0, RawStatus::InvalidNilReceiver); }
    let file = receiver.deref_place().load();
    let length = usize::try_from(dst.len()).expect("Go slice length");
    if length == 0 { return (0, RawStatus::Nil); }
    let count = length.min(MAX_RW);
    // No foreign kernel call retains a Go location borrow. Only the
    // successful returned prefix is copied to the original live view;
    // surrounding backing, overlap and nil semantics remain unchanged.
    // A later ownership proof may replace this temporary with a genuinely
    // borrowed contiguous view; it must not assume all Slice storage is Vec.
    let mut scratch = vec![0u8; count];
    loop {
        let n = unsafe { read(file.role.fd(), scratch.as_mut_ptr(), count) };
        if n >= 0 {
            let n = usize::try_from(n).expect("kernel read count");
            assert!(n <= count, "invalid kernel read count");
            if n == 0 { return (0, RawStatus::Eof); }
            for j in 0..n { dst.set(j as i64, scratch[j]); }
            return (n as i64, RawStatus::Nil);
        }
        let e = errno();
        if e == EINTR { continue; }
        if e == EAGAIN && file.nonblocking() {
            return (0, file.unowned(Operation::Read, UnownedEffect::PollWait));
        }
        return (0, file.path(Operation::Read, PathCause::Errno(e)));
    }
}

pub fn write_raw(receiver: Ptr<InheritedFile>, src: Slice<u8>) -> (i64, RawStatus) {
    if receiver.is_nil() { return (0, RawStatus::InvalidNilReceiver); }
    let file = receiver.deref_place().load();
    // Snapshot only because the precise current sequential source proof
    // excludes concurrent source mutation and callback reentry during the
    // kernel operation. No Go pointer aliases or retained byte storage
    // are manufactured. Future backing-window access can optimize this.
    let bytes = src.to_vec();
    let mut total = 0usize;
    loop {
        let max = total.saturating_add(MAX_RW).min(bytes.len());
        let remaining = &bytes[total..max];
        // Empty write still executes the original syscall, unlike Read.
        let n = unsafe { write(file.role.fd(), remaining.as_ptr(), remaining.len()) };
        if n < 0 {
            let e = errno();
            if e == EINTR { continue; }
            if e == EAGAIN && file.nonblocking() {
                return (total as i64, file.unowned(Operation::Write, UnownedEffect::PollWait));
            }
            if e == EPIPE && file.role != Role::Stdin {
                return (total as i64, file.unowned(Operation::Write, UnownedEffect::StdoutStderrSigpipe));
            }
            return (total as i64, file.path(Operation::Write, PathCause::Errno(e)));
        }
        let n = usize::try_from(n).expect("kernel write count");
        assert!(n <= remaining.len(), "invalid kernel write count");
        total += n;
        if total == bytes.len() { return (total as i64, RawStatus::Nil); }
        if n == 0 {
            // internal/poll.FD.Write returns io.ErrUnexpectedEOF in
            // this case. File.Write then wraps that nonnil error, not
            // a synthesized bare io.ErrShortWrite string.
            return (total as i64, file.path(Operation::Write, PathCause::UnexpectedEof));
        }
    }
}
