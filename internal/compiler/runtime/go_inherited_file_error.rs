//! Proposed canonical returned-error operations for the exact pinned
//! Go1.26.3 linux/amd64 source owner, not a registered provider. Error
//! construction and full checked BoxBuilder TypeID/method roster remain
//! the owning compiler's responsibility.
//! Errno text rows are extracted from the real selected Go source
//! syscall/zerrors_linux_amd64.go (Go Authors, BSD-style license),
//! 58752 bytes SHA256 2d96a92f48c420b427f48090663c854672433142fe7c6f7d67638e1e7113a173.
//! No libc strerror/locale substitution and no extra private TypeKey.

use crate::go_interface::{InterfaceValue, MethodKey};
use crate::go_memory::Ptr;

// Go's Errno is uintptr. Error compares int(e), indexes its exact
// selected static table, and otherwise uses "errno "+strconv.Itoa(int(e)).
pub fn errno_error(value: u64) -> Vec<u8> {
    let message: Option<&[u8]> = match value as i64 {
        1 => Some(b"operation not permitted"),
        2 => Some(b"no such file or directory"),
        3 => Some(b"no such process"),
        4 => Some(b"interrupted system call"),
        5 => Some(b"input/output error"),
        6 => Some(b"no such device or address"),
        7 => Some(b"argument list too long"),
        8 => Some(b"exec format error"),
        9 => Some(b"bad file descriptor"),
        10 => Some(b"no child processes"),
        11 => Some(b"resource temporarily unavailable"),
        12 => Some(b"cannot allocate memory"),
        13 => Some(b"permission denied"),
        14 => Some(b"bad address"),
        15 => Some(b"block device required"),
        16 => Some(b"device or resource busy"),
        17 => Some(b"file exists"),
        18 => Some(b"invalid cross-device link"),
        19 => Some(b"no such device"),
        20 => Some(b"not a directory"),
        21 => Some(b"is a directory"),
        22 => Some(b"invalid argument"),
        23 => Some(b"too many open files in system"),
        24 => Some(b"too many open files"),
        25 => Some(b"inappropriate ioctl for device"),
        26 => Some(b"text file busy"),
        27 => Some(b"file too large"),
        28 => Some(b"no space left on device"),
        29 => Some(b"illegal seek"),
        30 => Some(b"read-only file system"),
        31 => Some(b"too many links"),
        32 => Some(b"broken pipe"),
        33 => Some(b"numerical argument out of domain"),
        34 => Some(b"numerical result out of range"),
        35 => Some(b"resource deadlock avoided"),
        36 => Some(b"file name too long"),
        37 => Some(b"no locks available"),
        38 => Some(b"function not implemented"),
        39 => Some(b"directory not empty"),
        40 => Some(b"too many levels of symbolic links"),
        42 => Some(b"no message of desired type"),
        43 => Some(b"identifier removed"),
        44 => Some(b"channel number out of range"),
        45 => Some(b"level 2 not synchronized"),
        46 => Some(b"level 3 halted"),
        47 => Some(b"level 3 reset"),
        48 => Some(b"link number out of range"),
        49 => Some(b"protocol driver not attached"),
        50 => Some(b"no CSI structure available"),
        51 => Some(b"level 2 halted"),
        52 => Some(b"invalid exchange"),
        53 => Some(b"invalid request descriptor"),
        54 => Some(b"exchange full"),
        55 => Some(b"no anode"),
        56 => Some(b"invalid request code"),
        57 => Some(b"invalid slot"),
        59 => Some(b"bad font file format"),
        60 => Some(b"device not a stream"),
        61 => Some(b"no data available"),
        62 => Some(b"timer expired"),
        63 => Some(b"out of streams resources"),
        64 => Some(b"machine is not on the network"),
        65 => Some(b"package not installed"),
        66 => Some(b"object is remote"),
        67 => Some(b"link has been severed"),
        68 => Some(b"advertise error"),
        69 => Some(b"srmount error"),
        70 => Some(b"communication error on send"),
        71 => Some(b"protocol error"),
        72 => Some(b"multihop attempted"),
        73 => Some(b"RFS specific error"),
        74 => Some(b"bad message"),
        75 => Some(b"value too large for defined data type"),
        76 => Some(b"name not unique on network"),
        77 => Some(b"file descriptor in bad state"),
        78 => Some(b"remote address changed"),
        79 => Some(b"can not access a needed shared library"),
        80 => Some(b"accessing a corrupted shared library"),
        81 => Some(b".lib section in a.out corrupted"),
        82 => Some(b"attempting to link in too many shared libraries"),
        83 => Some(b"cannot exec a shared library directly"),
        84 => Some(b"invalid or incomplete multibyte or wide character"),
        85 => Some(b"interrupted system call should be restarted"),
        86 => Some(b"streams pipe error"),
        87 => Some(b"too many users"),
        88 => Some(b"socket operation on non-socket"),
        89 => Some(b"destination address required"),
        90 => Some(b"message too long"),
        91 => Some(b"protocol wrong type for socket"),
        92 => Some(b"protocol not available"),
        93 => Some(b"protocol not supported"),
        94 => Some(b"socket type not supported"),
        95 => Some(b"operation not supported"),
        96 => Some(b"protocol family not supported"),
        97 => Some(b"address family not supported by protocol"),
        98 => Some(b"address already in use"),
        99 => Some(b"cannot assign requested address"),
        100 => Some(b"network is down"),
        101 => Some(b"network is unreachable"),
        102 => Some(b"network dropped connection on reset"),
        103 => Some(b"software caused connection abort"),
        104 => Some(b"connection reset by peer"),
        105 => Some(b"no buffer space available"),
        106 => Some(b"transport endpoint is already connected"),
        107 => Some(b"transport endpoint is not connected"),
        108 => Some(b"cannot send after transport endpoint shutdown"),
        109 => Some(b"too many references: cannot splice"),
        110 => Some(b"connection timed out"),
        111 => Some(b"connection refused"),
        112 => Some(b"host is down"),
        113 => Some(b"no route to host"),
        114 => Some(b"operation already in progress"),
        115 => Some(b"operation now in progress"),
        116 => Some(b"stale file handle"),
        117 => Some(b"structure needs cleaning"),
        118 => Some(b"not a XENIX named type file"),
        119 => Some(b"no XENIX semaphores available"),
        120 => Some(b"is a named type file"),
        121 => Some(b"remote I/O error"),
        122 => Some(b"disk quota exceeded"),
        123 => Some(b"no medium found"),
        124 => Some(b"wrong medium type"),
        125 => Some(b"operation canceled"),
        126 => Some(b"required key not available"),
        127 => Some(b"key has expired"),
        128 => Some(b"key has been revoked"),
        129 => Some(b"key was rejected by service"),
        130 => Some(b"owner died"),
        131 => Some(b"state not recoverable"),
        132 => Some(b"operation not possible due to RF-kill"),
        _ => None,
    };
    match message {
        Some(bytes) => bytes.to_vec(),
        None => format!("errno {}", value as i64).into_bytes(),
    }
}
pub fn errno_timeout(value: u64) -> bool {
    // Linux EAGAIN and EWOULDBLOCK are the same value.
    matches!(value, 11 | 110)
}
pub fn errno_temporary(value: u64) -> bool {
    matches!(value, 4 | 23 | 24) || errno_timeout(value)
}
// Errno.Is is intentionally absent until the actual shared canonical
// fs/os/errors sentinel identities and their existing startup owners
// are independently proved; not an error-message comparison.

// The provider must generate these noncapturing access functions from
// the actual checked fs.PathError's Op, Path, Err field identity and
// common nominal memory layout. No alternate error state layout or
// pointer is supplied by the runtime.
pub struct PathErrorAccess<T> {
    pub op: for<'a> fn(&'a T) -> &'a [u8],
    pub path: for<'a> fn(&'a T) -> &'a [u8],
    pub cause: fn(&T) -> InterfaceValue,
}

pub fn path_error_text<T: Clone + 'static>(
    receiver: Ptr<T>, access: PathErrorAccess<T>, error_method: MethodKey,
) -> Vec<u8> {
    let record = receiver.deref_place().load();
    // Exact Go source samples Op then Path then Err. No Go location
    // borrow is held while invoking the actual nested error method.
    let mut bytes = (access.op)(&record).to_vec();
    bytes.push(b' ');
    bytes.extend_from_slice((access.path)(&record));
    bytes.extend_from_slice(b": ");
    let cause = (access.cause)(&record);
    let text = cause.bind_method::<(), Vec<u8>>(error_method)
        .expect("Go PathError.Error actual nested error method").call(());
    bytes.extend_from_slice(&text);
    bytes
}
pub fn path_error_unwrap<T: Clone + 'static>(
    receiver: Ptr<T>, access: PathErrorAccess<T>,
) -> InterfaceValue {
    let record = receiver.deref_place().load();
    (access.cause)(&record)
}
pub fn path_error_timeout<T: Clone + 'static>(
    receiver: Ptr<T>, access: PathErrorAccess<T>, timeout_method: MethodKey,
) -> bool {
    let record = receiver.deref_place().load();
    let cause = (access.cause)(&record);
    // This is the source's actual t,ok := Err.(interface{Timeout()bool}).
    // Complete dynamic metadata must be preserved even if no method is
    // demanded; when invoked the actual method must be bound.
    if !cause.implements(&[timeout_method]) {
        return false;
    }
    cause.bind_method::<(), bool>(timeout_method)
        .expect("Go PathError.Timeout actual nested method").call(())
}
