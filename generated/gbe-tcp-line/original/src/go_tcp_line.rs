use crate::go_string::Str;
use std::{
    ffi::{c_char, c_int, c_uint, c_void},
    io::{self, BufRead, BufReader, Write},
    net::{Ipv4Addr, Ipv6Addr, SocketAddr, TcpListener, TcpStream},
    os::fd::{AsFd, AsRawFd, BorrowedFd, FromRawFd, OwnedFd},
};

// The emitted module is limited to Linux x86-64 GNU.
const AF_INET: c_int = 2;
const AF_INET6: c_int = 10;
const SOCK_STREAM: c_int = 1;
const SOCK_CLOEXEC: c_int = 0o2000000;
const SOL_SOCKET: c_int = 1;
const SO_REUSEADDR: c_int = 2;
const SO_KEEPALIVE: c_int = 9;
const IPPROTO_TCP: c_int = 6;
const TCP_NODELAY: c_int = 1;
const TCP_KEEPIDLE: c_int = 4;
const TCP_KEEPINTVL: c_int = 5;
const TCP_KEEPCNT: c_int = 6;
const IPPROTO_IPV6: c_int = 41;
const IPV6_V6ONLY: c_int = 26;
const IF_NAMESIZE: usize = 16;

unsafe extern "C" {
    fn socket(domain: c_int, kind: c_int, protocol: c_int) -> c_int;
    fn setsockopt(fd: c_int, level: c_int, name: c_int, value: *const c_void, len: u32) -> c_int;
    fn bind(fd: c_int, addr: *const c_void, len: u32) -> c_int;
    fn listen(fd: c_int, backlog: c_int) -> c_int;
    fn getsockopt(fd: c_int, level: c_int, name: c_int, out: *mut c_void, len: *mut u32) -> c_int;
    fn if_indextoname(index: c_uint, name: *mut c_char) -> *mut c_char;
}

#[repr(C)]
struct SockAddrV4 {
    family: u16,
    port: u16,
    address: u32,
    padding: [u8; 8],
}

#[repr(C)]
struct SockAddrV6 {
    family: u16,
    port: u16,
    flowinfo: u32,
    address: [u8; 16],
    scope: u32,
}

const _: () = {
    assert!(std::mem::size_of::<SockAddrV4>() == 16);
    assert!(std::mem::size_of::<SockAddrV6>() == 28);
};

#[derive(Clone, Copy)]
enum ListenerStage { Socket, Ipv6Mode, SocketOption, Bind, Listen }

impl ListenerStage {
    fn name(self) -> &'static [u8] {
        match self {
            Self::Socket => b"socket",
            Self::Ipv6Mode | Self::SocketOption => b"setsockopt",
            Self::Bind => b"bind",
            Self::Listen => b"listen",
        }
    }
}

struct ListenerError { stage: ListenerStage, error: io::Error, mode_unavailable: bool }

impl ListenerError {
    fn message(&self, prefix: &[u8], addr: &str) -> Vec<u8> {
        let detail = errno_text(self.error.raw_os_error().unwrap_or(5));
        [prefix, b"listen tcp ", addr.as_bytes(), b": ", self.stage.name(), b": ", &detail].concat()
    }

    fn unavailable_ipv6(&self) -> bool {
        self.mode_unavailable || matches!((self.stage, self.error.raw_os_error()),
            (ListenerStage::Socket, Some(93|97)) |
            (ListenerStage::Ipv6Mode, Some(22|92|93|97)) |
            (ListenerStage::Bind, Some(93|97|99)))
    }
}

fn listener_stage<T>(stage: ListenerStage, result: io::Result<T>) -> Result<T, ListenerError> {
    result.map_err(|error| ListenerError { stage, error, mode_unavailable: false })
}

fn socket_result(result: c_int) -> io::Result<c_int> {
    if result == -1 { Err(io::Error::last_os_error()) } else { Ok(result) }
}

fn socket_int_option(fd: BorrowedFd<'_>, level: c_int, name: c_int, value: c_int) -> io::Result<c_int> {
    // The borrowed fd and the Linux int option value live throughout the call.
    socket_result(unsafe {
        setsockopt(fd.as_raw_fd(), level, name, (&value as *const c_int).cast(),
            std::mem::size_of_val(&value) as u32)
    })
}

fn listener_option(fd: &OwnedFd, stage: ListenerStage, level: c_int, name: c_int, value: c_int)
    -> Result<c_int, ListenerError>
{
    listener_stage(stage, socket_int_option(fd.as_fd(), level, name, value))
}

fn accepted_tcp_defaults(mut set: impl FnMut(c_int, c_int, c_int) -> io::Result<c_int>) {
    // Go 1.26.3 net.newTCPConn with a zero ListenConfig. NoDelay is
    // independent; SetKeepAliveConfig stops at its first error, and the
    // constructor ignores that error without discarding the accepted stream.
    let _ = set(IPPROTO_TCP, TCP_NODELAY, 1);
    for (level, name, value) in [
        (SOL_SOCKET, SO_KEEPALIVE, 1),
        (IPPROTO_TCP, TCP_KEEPIDLE, 15),
        (IPPROTO_TCP, TCP_KEEPINTVL, 15),
        (IPPROTO_TCP, TCP_KEEPCNT, 9),
    ] {
        if set(level, name, value).is_err() { break; }
    }
}

fn ipv6_only(fd: c_int) -> io::Result<bool> {
    let mut value: c_int = 0;
    let size = std::mem::size_of_val(&value) as u32;
    let mut length = size;
    socket_result(unsafe { getsockopt(fd, IPPROTO_IPV6, IPV6_V6ONLY,
        (&mut value as *mut c_int).cast(), &mut length) })?;
    if length == size { Ok(value != 0) } else { Err(io::Error::from_raw_os_error(22)) }
}

fn establish_dual_stack(change: Result<c_int, ListenerError>, current: impl FnOnce() -> io::Result<bool>)
    -> Result<(), ListenerError>
{
    let Err(mut failure) = change else { return Ok(()); };
    // Stock Go does not require an optional setsockopt to succeed if the
    // socket already supports v4-mapped endpoints. Inspect actual mode, not
    // only the request's errno. Retain that errno if mode is unknown.
    match current() {
        Ok(false) => Ok(()),
        Ok(true) => {
            failure.mode_unavailable = true;
            Err(failure)
        }
        Err(_) => Err(failure),
    }
}

fn bind_tcp(addr: SocketAddr, dual_stack: bool) -> Result<TcpListener, ListenerError> {
    let family = if addr.is_ipv4() { AF_INET } else { AF_INET6 };
    let raw = listener_stage(ListenerStage::Socket,
        socket_result(unsafe { socket(family, SOCK_STREAM | SOCK_CLOEXEC, 0) }))?;
    // Adopt a successful fd exactly once, so every setup failure closes it.
    let fd = unsafe { OwnedFd::from_raw_fd(raw) };
    if dual_stack {
        // Go explicitly requests v4-mapped support before wildcard bind;
        // the system default alone does not describe host capabilities.
        establish_dual_stack(
            listener_option(&fd, ListenerStage::Ipv6Mode, IPPROTO_IPV6, IPV6_V6ONLY, 0),
            || ipv6_only(fd.as_raw_fd()),
        )?;
    }
    listener_option(&fd, ListenerStage::SocketOption, SOL_SOCKET, SO_REUSEADDR, 1)?;
    // The sockaddr records live throughout bind(), with native families,
    // network-order ports and address bytes, and Linux socklen_t lengths.
    let bound = match addr {
        SocketAddr::V4(a) => {
            let sa = SockAddrV4 { family: AF_INET as u16, port: a.port().to_be(),
                address: u32::from_ne_bytes(a.ip().octets()), padding: [0; 8] };
            unsafe { bind(fd.as_raw_fd(), (&sa as *const SockAddrV4).cast(), std::mem::size_of_val(&sa) as u32) }
        }
        SocketAddr::V6(a) => {
            let sa = SockAddrV6 { family: AF_INET6 as u16, port: a.port().to_be(),
                flowinfo: a.flowinfo(), address: a.ip().octets(), scope: a.scope_id() };
            unsafe { bind(fd.as_raw_fd(), (&sa as *const SockAddrV6).cast(), std::mem::size_of_val(&sa) as u32) }
        }
    };
    listener_stage(ListenerStage::Bind, socket_result(bound))?;
    // Preserve the backlog of the previous std::net::TcpListener::bind
    // Linux path. Keeping the individual calls exposes their real errors.
    listener_stage(ListenerStage::Listen, socket_result(unsafe { listen(fd.as_raw_fd(), 128) }))?;
    Ok(TcpListener::from(fd))
}

fn interface_zone(index: u32) -> Option<Vec<u8>> {
    let mut name = [0u8; IF_NAMESIZE];
    // if_indextoname accepts an IF_NAMESIZE-byte Linux output buffer.
    if unsafe { if_indextoname(index, name.as_mut_ptr().cast()) }.is_null() {
        return None;
    }
    let end = name.iter().position(|&b| b == 0)?;
    (end != 0).then(|| name[..end].to_vec())
}

fn tcp_addr_with_zone(addr: SocketAddr, zone_name: impl FnOnce(u32) -> Option<Vec<u8>>) -> Vec<u8> {
    let SocketAddr::V6(a) = addr else { return addr.to_string().into_bytes(); };
    // net.IP.String unmaps IPv4-in-IPv6 before TCPAddr joins host and port.
    // An IPv4-compatible (not mapped) address stays IPv6.
    let host = a.ip().to_ipv4_mapped().map_or_else(|| a.ip().to_string(), |v4| v4.to_string());
    let zone = (a.scope_id() != 0).then(|| {
        zone_name(a.scope_id()).unwrap_or_else(|| a.scope_id().to_string().into_bytes())
    });
    let bracket = host.as_bytes().contains(&b':') || zone.as_ref().is_some_and(|z| z.contains(&b':'));
    let port = a.port().to_string();
    let mut out = Vec::with_capacity(host.len() + port.len() + 3 + zone.as_ref().map_or(0, |z| z.len() + 1));
    if bracket { out.push(b'['); }
    out.extend_from_slice(host.as_bytes());
    if let Some(zone) = zone {
        out.push(b'%');
        out.extend_from_slice(&zone);
    }
    if bracket { out.push(b']'); }
    out.push(b':');
    out.extend_from_slice(port.as_bytes());
    out
}

fn go_tcp_addr(addr: SocketAddr) -> Vec<u8> {
    tcp_addr_with_zone(addr, interface_zone)
}

fn log(bytes: &[u8]) {
    let row = crate::go_logging::classic(3, b"", b"", 0, bytes);
    crate::go_logging::write_stream(true,&row);
}
fn listener(addr: &str) -> Result<TcpListener, ListenerError> {
    if let Some(p) = addr.strip_prefix(':') {
        let port: u16 = p.parse().expect("checked numeric port");
        // Stock net.Listen("tcp", ":port") selects a dual-stack wildcard on
        // hosts supporting v4-mapped v6, with a v4 fallback without IPv6.
        // A host selecting IPv6-only cannot use this profile silently.
        let sock = match bind_tcp(SocketAddr::from((Ipv6Addr::UNSPECIFIED, port)), true) {
            Ok(sock) => sock,
            Err(e) if e.unavailable_ipv6() => {
                return bind_tcp(SocketAddr::from((Ipv4Addr::UNSPECIFIED,port)), false)
            }
            Err(e) => return Err(e),
        };
        if ipv6_only(sock.as_raw_fd()).unwrap_or(true) {
            crate::go_logging::write_stream(true,b"unsupported TCP line profile: no dual-stack wildcard\n");
            std::process::exit(125);
        }
        Ok(sock)
    } else {
        bind_tcp(addr.parse::<SocketAddr>().expect("checked loopback address"), false)
    }
}

fn report_worker_launch<T>(result: io::Result<T>, report: impl FnOnce(&[u8])) {
    if let Err(e) = result {
        let detail = errno_text(e.raw_os_error().unwrap_or(5));
        report(&[b"TCP line: spawn connection worker: ".as_slice(), &detail].concat());
    }
}

type TextFormat = (&'static [u8], &'static [u8]);

struct AcceptedEndpoints {
    local: Option<SocketAddr>,
    peer: SocketAddr,
}

impl AcceptedEndpoints {
    fn io_message(&self, operation: &[u8], format: TextFormat, errno: c_int) -> Vec<u8> {
        let local = self.local.map(go_tcp_addr);
        let peer = go_tcp_addr(self.peer);
        // Go's OpError prints an arrow only when both endpoints are present.
        let (source, arrow) = local.as_deref().map_or((b"".as_slice(), b"".as_slice()), |a| (a, b"->"));
        [format.0, operation, b" tcp ", source, arrow, &peer,
            b": ", operation, b": ", &errno_text(errno), format.1].concat()
    }
}

fn line_reply(mut sock: TcpStream, endpoints: AcceptedEndpoints, delim: u8, reply: TextFormat, read_err: TextFormat, write_err: TextFormat) {
    let mut line = Vec::new();
    // Match stock Go bufio.NewReader's read-ahead, not Rust's default.
    let result = BufReader::with_capacity(4096, &mut sock).read_until(delim, &mut line);
    match result {
        Err(e) => {
            log(&endpoints.io_message(b"read", read_err, e.raw_os_error().unwrap_or(5)));
            return;
        }
        Ok(_) if line.last()!=Some(&delim) => {
            log(&[read_err.0,b"EOF",read_err.1].concat());
            return;
        }
        Ok(_) => {}
    }

    let trimmed = crate::go_std::strings_trim_space(Str::from_vec(line));
    let message = crate::go_std::strings_to_upper(trimmed);
    let result = [reply.0, message.bytes(), reply.1].concat();
    if let Err(e) = sock.write_all(&result) {
        log(&endpoints.io_message(b"write", write_err, e.raw_os_error().unwrap_or(5)));
    }
}

pub(crate) fn serve(addr:&str,listen_err:&[u8],accept_err:&[u8],delim:u8,reply:TextFormat,read_err:TextFormat,write_err:TextFormat) {
    let ln = match listener(addr) {
        Ok(ln) => ln,
        Err(e) => {
            log(&e.message(listen_err, addr));
            std::process::exit(1);
        }
    };
    let bind = ln.local_addr().map(go_tcp_addr).unwrap_or_else(|_|addr.as_bytes().to_vec());
    loop {
        match ln.accept() {
            Ok((s, peer)) => {
                // As in Go's netFD.accept, capture the local endpoint now and
                // retain the peer returned by accept. Diagnostics need neither
                // a later peer query nor address formatting on the happy path.
                let endpoints = AcceptedEndpoints { local: s.local_addr().ok(), peer };
                accepted_tcp_defaults(|level, name, value| socket_int_option(s.as_fd(), level, name, value));
                // A successful worker owns the connection until EOF or one
                // reply. If launch fails, the unstarted closure drops its
                // socket and the main listener and other workers stay alive.
                report_worker_launch(
                    std::thread::Builder::new().spawn(move || line_reply(s,endpoints,delim,reply,read_err,write_err)),
                    log,
                );
            }
            Err(e) => log(&[accept_err,b" accept tcp ",&bind,b": accept4: ",&errno_text(e.raw_os_error().unwrap_or(5))].concat()),
        }
    }
}

#[cfg(test)]
mod diagnostic_tests {
    use super::*;
    use std::net::SocketAddrV6;

    fn unscoped(s: &str) -> Vec<u8> {
        tcp_addr_with_zone(s.parse().unwrap(), |_| panic!("unscoped address looked up an interface"))
    }

    #[test]
    fn ordinary_and_mapped_ipv4_are_dotted_unbracketed() {
        assert_eq!(unscoped("127.0.0.1:8090").as_slice(), b"127.0.0.1:8090");
        assert_eq!(unscoped("[::ffff:127.0.0.1]:43210").as_slice(), b"127.0.0.1:43210");
    }

    #[test]
    fn true_ipv6_and_ipv4_compatible_keep_ipv6_brackets() {
        assert_eq!(unscoped("[::1]:8090").as_slice(), b"[::1]:8090");
        assert_eq!(unscoped("[::192.0.2.1]:8090").as_slice(), b"[::c000:201]:8090");
    }

    #[test]
    fn scoped_ipv6_uses_interface_bytes_or_a_numeric_fallback() {
        let addr = SocketAddr::V6(SocketAddrV6::new("fe80::1".parse().unwrap(), 7090, 0, 7));
        let named = tcp_addr_with_zone(addr, |index| {
            assert_eq!(index, 7);
            Some(b"eth\xff".to_vec())
        });
        assert_eq!(named.as_slice(), b"[fe80::1%eth\xff]:7090");
        assert_eq!(tcp_addr_with_zone(addr, |_| None).as_slice(), b"[fe80::1%7]:7090");
    }

    #[test]
    fn connection_diagnostic_uses_the_captured_endpoints() {
        let peer = "[::ffff:127.0.0.1]:43210".parse().unwrap();
        let addresses = AcceptedEndpoints { local: Some("127.0.0.1:8090".parse().unwrap()), peer };
        assert_eq!(addresses.io_message(b"read", (b"Read error: ", b"!"), 5).as_slice(),
            b"Read error: read tcp 127.0.0.1:8090->127.0.0.1:43210: read: input/output error!");
        let peer_only = AcceptedEndpoints { local: None, peer };
        assert_eq!(peer_only.io_message(b"write", (b"Write error: ", b""), 32).as_slice(),
            b"Write error: write tcp 127.0.0.1:43210: write: broken pipe");
    }

    #[test]
    fn listener_diagnostic_preserves_each_operation_with_the_same_errno() {
        for (step, expected) in [(ListenerStage::Socket, b"socket".as_slice()),
            (ListenerStage::Ipv6Mode, b"setsockopt"),
            (ListenerStage::SocketOption, b"setsockopt"),
            (ListenerStage::Bind, b"bind"), (ListenerStage::Listen, b"listen")]
        {
            let Err(failure) = listener_stage::<()>(step, Err(io::Error::from_raw_os_error(24)))
            else { panic!("synthetic listener failure was lost"); };
            let want = [b"Error listening:listen tcp 127.0.0.1:8090: ".as_slice(),
                expected, b": too many open files"].concat();
            assert_eq!(failure.message(b"Error listening:", "127.0.0.1:8090"), want);
        }
    }

    #[test]
    fn wildcard_fallback_does_not_mask_an_occupied_port_or_resource_failure() {
        let failure = |stage, errno| ListenerError {
            stage, error: io::Error::from_raw_os_error(errno), mode_unavailable: false,
        };
        assert!(failure(ListenerStage::Socket, 97).unavailable_ipv6()); // EAFNOSUPPORT
        assert!(failure(ListenerStage::Ipv6Mode, 92).unavailable_ipv6()); // ENOPROTOOPT
        assert!(failure(ListenerStage::Bind, 99).unavailable_ipv6()); // EADDRNOTAVAIL
        assert!(!failure(ListenerStage::Bind, 98).unavailable_ipv6()); // EADDRINUSE
        assert!(!failure(ListenerStage::Socket, 24).unavailable_ipv6()); // EMFILE
        assert!(!failure(ListenerStage::SocketOption, 92).unavailable_ipv6());
    }

    #[test]
    fn denied_dual_stack_request_checks_the_existing_mode() {
        let denied = || listener_stage(ListenerStage::Ipv6Mode, Err(io::Error::from_raw_os_error(1)));
        assert!(establish_dual_stack(Ok(0), || panic!("successful option request checked for a fallback")).is_ok());
        assert!(establish_dual_stack(denied(), || Ok(false)).is_ok());
        let Err(v6_only) = establish_dual_stack(denied(), || Ok(true))
        else { panic!("already IPv6-only mode must not be accepted"); };
        assert!(v6_only.unavailable_ipv6());
        let Err(unknown_mode) = establish_dual_stack(denied(), || Err(io::Error::from_raw_os_error(5)))
        else { panic!("unknown IPv6 mode must not be accepted"); };
        assert!(!unknown_mode.unavailable_ipv6());
        assert_eq!(unknown_mode.error.raw_os_error(), Some(1));
    }

    // Numeric Linux option triples in the order the pinned Go accept path uses.
    const STOCK_ACCEPT_OPTIONS: [(c_int, c_int, c_int); 5] = [
        (6, 1, 1), (1, 9, 1), (6, 4, 15), (6, 5, 15), (6, 6, 9),
    ];

    #[test]
    fn accepted_connections_attempt_the_go_default_options_in_order() {
        let mut observed = Vec::new();
        accepted_tcp_defaults(|level, name, value| {
            observed.push((level, name, value));
            Ok(0)
        });
        assert_eq!(observed.as_slice(), &STOCK_ACCEPT_OPTIONS);
    }

    #[test]
    fn accepted_connection_options_stop_only_the_failing_keepalive_sequence() {
        for fail_at in 0..STOCK_ACCEPT_OPTIONS.len() {
            let mut observed = Vec::new();
            accepted_tcp_defaults(|level, name, value| {
                observed.push((level, name, value));
                if observed.len() == fail_at + 1 { Err(io::Error::from_raw_os_error(1)) } else { Ok(0) }
            });
            let expected = if fail_at == 0 { &STOCK_ACCEPT_OPTIONS[..] } else { &STOCK_ACCEPT_OPTIONS[..=fail_at] };
            assert_eq!(observed.as_slice(), expected);
        }
    }

    #[test]
    fn unsuccessful_worker_launch_reports_one_error_and_returns() {
        let mut errors = Vec::new();
        report_worker_launch::<()>(Err(io::Error::from_raw_os_error(11)), |e| errors.push(e.to_vec()));
        report_worker_launch(Ok(()), |_| panic!("successful worker launch reported an error"));
        assert_eq!(errors.len(), 1);
        assert_eq!(errors[0].as_slice(), b"TCP line: spawn connection worker: resource temporarily unavailable");
    }
}

fn errno_text(x: i32) -> Vec<u8> { match x {
1 => b"operation not permitted".to_vec(),
2 => b"no such file or directory".to_vec(),
3 => b"no such process".to_vec(),
4 => b"interrupted system call".to_vec(),
5 => b"input/output error".to_vec(),
6 => b"no such device or address".to_vec(),
7 => b"argument list too long".to_vec(),
8 => b"exec format error".to_vec(),
9 => b"bad file descriptor".to_vec(),
10 => b"no child processes".to_vec(),
11 => b"resource temporarily unavailable".to_vec(),
12 => b"cannot allocate memory".to_vec(),
13 => b"permission denied".to_vec(),
14 => b"bad address".to_vec(),
15 => b"block device required".to_vec(),
16 => b"device or resource busy".to_vec(),
17 => b"file exists".to_vec(),
18 => b"invalid cross-device link".to_vec(),
19 => b"no such device".to_vec(),
20 => b"not a directory".to_vec(),
21 => b"is a directory".to_vec(),
22 => b"invalid argument".to_vec(),
23 => b"too many open files in system".to_vec(),
24 => b"too many open files".to_vec(),
25 => b"inappropriate ioctl for device".to_vec(),
26 => b"text file busy".to_vec(),
27 => b"file too large".to_vec(),
28 => b"no space left on device".to_vec(),
29 => b"illegal seek".to_vec(),
30 => b"read-only file system".to_vec(),
31 => b"too many links".to_vec(),
32 => b"broken pipe".to_vec(),
33 => b"numerical argument out of domain".to_vec(),
34 => b"numerical result out of range".to_vec(),
35 => b"resource deadlock avoided".to_vec(),
36 => b"file name too long".to_vec(),
37 => b"no locks available".to_vec(),
38 => b"function not implemented".to_vec(),
39 => b"directory not empty".to_vec(),
40 => b"too many levels of symbolic links".to_vec(),
41 => b"errno 41".to_vec(),
42 => b"no message of desired type".to_vec(),
43 => b"identifier removed".to_vec(),
44 => b"channel number out of range".to_vec(),
45 => b"level 2 not synchronized".to_vec(),
46 => b"level 3 halted".to_vec(),
47 => b"level 3 reset".to_vec(),
48 => b"link number out of range".to_vec(),
49 => b"protocol driver not attached".to_vec(),
50 => b"no CSI structure available".to_vec(),
51 => b"level 2 halted".to_vec(),
52 => b"invalid exchange".to_vec(),
53 => b"invalid request descriptor".to_vec(),
54 => b"exchange full".to_vec(),
55 => b"no anode".to_vec(),
56 => b"invalid request code".to_vec(),
57 => b"invalid slot".to_vec(),
58 => b"errno 58".to_vec(),
59 => b"bad font file format".to_vec(),
60 => b"device not a stream".to_vec(),
61 => b"no data available".to_vec(),
62 => b"timer expired".to_vec(),
63 => b"out of streams resources".to_vec(),
64 => b"machine is not on the network".to_vec(),
65 => b"package not installed".to_vec(),
66 => b"object is remote".to_vec(),
67 => b"link has been severed".to_vec(),
68 => b"advertise error".to_vec(),
69 => b"srmount error".to_vec(),
70 => b"communication error on send".to_vec(),
71 => b"protocol error".to_vec(),
72 => b"multihop attempted".to_vec(),
73 => b"RFS specific error".to_vec(),
74 => b"bad message".to_vec(),
75 => b"value too large for defined data type".to_vec(),
76 => b"name not unique on network".to_vec(),
77 => b"file descriptor in bad state".to_vec(),
78 => b"remote address changed".to_vec(),
79 => b"can not access a needed shared library".to_vec(),
80 => b"accessing a corrupted shared library".to_vec(),
81 => b".lib section in a.out corrupted".to_vec(),
82 => b"attempting to link in too many shared libraries".to_vec(),
83 => b"cannot exec a shared library directly".to_vec(),
84 => b"invalid or incomplete multibyte or wide character".to_vec(),
85 => b"interrupted system call should be restarted".to_vec(),
86 => b"streams pipe error".to_vec(),
87 => b"too many users".to_vec(),
88 => b"socket operation on non-socket".to_vec(),
89 => b"destination address required".to_vec(),
90 => b"message too long".to_vec(),
91 => b"protocol wrong type for socket".to_vec(),
92 => b"protocol not available".to_vec(),
93 => b"protocol not supported".to_vec(),
94 => b"socket type not supported".to_vec(),
95 => b"operation not supported".to_vec(),
96 => b"protocol family not supported".to_vec(),
97 => b"address family not supported by protocol".to_vec(),
98 => b"address already in use".to_vec(),
99 => b"cannot assign requested address".to_vec(),
100 => b"network is down".to_vec(),
101 => b"network is unreachable".to_vec(),
102 => b"network dropped connection on reset".to_vec(),
103 => b"software caused connection abort".to_vec(),
104 => b"connection reset by peer".to_vec(),
105 => b"no buffer space available".to_vec(),
106 => b"transport endpoint is already connected".to_vec(),
107 => b"transport endpoint is not connected".to_vec(),
108 => b"cannot send after transport endpoint shutdown".to_vec(),
109 => b"too many references: cannot splice".to_vec(),
110 => b"connection timed out".to_vec(),
111 => b"connection refused".to_vec(),
112 => b"host is down".to_vec(),
113 => b"no route to host".to_vec(),
114 => b"operation already in progress".to_vec(),
115 => b"operation now in progress".to_vec(),
116 => b"stale file handle".to_vec(),
117 => b"structure needs cleaning".to_vec(),
118 => b"not a XENIX named type file".to_vec(),
119 => b"no XENIX semaphores available".to_vec(),
120 => b"is a named type file".to_vec(),
121 => b"remote I/O error".to_vec(),
122 => b"disk quota exceeded".to_vec(),
123 => b"no medium found".to_vec(),
124 => b"wrong medium type".to_vec(),
125 => b"operation canceled".to_vec(),
126 => b"required key not available".to_vec(),
127 => b"key has expired".to_vec(),
128 => b"key has been revoked".to_vec(),
129 => b"key was rejected by service".to_vec(),
130 => b"owner died".to_vec(),
131 => b"state not recoverable".to_vec(),
132 => b"operation not possible due to RF-kill".to_vec(),
133 => b"errno 133".to_vec(),
_ => format!("errno {}", x).into_bytes(),
} }
