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
