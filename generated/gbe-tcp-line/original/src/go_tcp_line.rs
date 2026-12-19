use crate::go_string::Str;
use std::{
    ffi::{c_int, c_void},
    io::{self, BufRead, BufReader, Write},
    net::{Ipv4Addr, Ipv6Addr, SocketAddr, TcpListener, TcpStream},
    os::fd::AsRawFd,
};

unsafe extern "C" {
    fn getsockopt(fd: c_int, level: c_int, name: c_int, out: *mut c_void, len: *mut u32) -> c_int;
}

fn log(bytes: &[u8]) {
    let row = crate::go_logging::classic(3, b"", b"", 0, bytes);
    crate::go_logging::write_stream(true,&row);
}
fn listener(addr: &str) -> io::Result<TcpListener> {
    if let Some(p) = addr.strip_prefix(':') {
        let port: u16 = p.parse().expect("checked numeric port");
        // Stock net.Listen("tcp", ":port") selects a dual-stack wildcard on
        // hosts supporting v4-mapped v6, with a v4 fallback without IPv6.
        // A host selecting IPv6-only cannot use this profile silently.
        let sock = match TcpListener::bind((Ipv6Addr::UNSPECIFIED, port)) {
            Ok(sock) => sock,
            Err(e) if matches!(e.raw_os_error(), Some(93|97|99)) => {
                return TcpListener::bind((Ipv4Addr::UNSPECIFIED,port))
            }
            Err(e) => return Err(e),
        };
        let mut v6only: c_int = 0;
        let mut length: u32 = std::mem::size_of_val(&v6only) as u32;
        // These constants are Linux IPPROTO_IPV6 and IPV6_V6ONLY.
        // Storage points to a live c_int and a u32 Linux socklen_t.
        let rc = unsafe { getsockopt(sock.as_raw_fd(),41,26,(&mut v6only as *mut c_int).cast(),&mut length) };
        if rc!=0 || length!=4 || v6only!=0 {
            crate::go_logging::write_stream(true,b"unsupported TCP line profile: no dual-stack wildcard\n");
            std::process::exit(125);
        }
        Ok(sock)
    } else {
        TcpListener::bind(addr.parse::<SocketAddr>().expect("checked loopback address"))
    }
}

type TextFormat = (&'static [u8], &'static [u8]);

fn line_reply(mut sock: TcpStream, delim: u8, reply: TextFormat, read_err: TextFormat, write_err: TextFormat) {
    let local = sock.local_addr().map(|a| a.to_string()).unwrap_or_default();
    let peer = sock.peer_addr().map(|a| a.to_string()).unwrap_or_default();
    let mut line = Vec::new();
    // Match stock Go bufio.NewReader's read-ahead, not Rust's default.
    let result = BufReader::with_capacity(4096, &mut sock).read_until(delim, &mut line);
    match result {
        Err(e) => {
            log(&[read_err.0, b"read tcp ", local.as_bytes(), b"->", peer.as_bytes(),
                b": read: ", &errno_text(e.raw_os_error().unwrap_or(5)), read_err.1].concat());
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
        log(&[write_err.0, b"write tcp ",local.as_bytes(),b"->",peer.as_bytes(),
            b": write: ",&errno_text(e.raw_os_error().unwrap_or(5)),write_err.1].concat());
    }
}

pub(crate) fn serve(addr:&str,listen_err:&[u8],accept_err:&[u8],delim:u8,reply:TextFormat,read_err:TextFormat,write_err:TextFormat) {
    let ln = match listener(addr) {
        Ok(ln) => ln,
        Err(e) => {
            log(&[listen_err,b"listen tcp ",addr.as_bytes(),b": bind: ",&errno_text(e.raw_os_error().unwrap_or(5))].concat());
            std::process::exit(1);
        }
    };
    let bind = ln.local_addr().map(|a|a.to_string()).unwrap_or_else(|_|addr.to_owned());
    loop {
        match ln.accept() {
            Ok((s,_)) => {
                // One independent handler owns the connection until EOF
                // or one response, just as the closed source goroutine does.
                std::thread::spawn(move || line_reply(s,delim,reply,read_err,write_err));
            }
            Err(e) => log(&[accept_err,b" accept tcp ",bind.as_bytes(),b": accept4: ",&errno_text(e.raw_os_error().unwrap_or(5))].concat()),
        }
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
