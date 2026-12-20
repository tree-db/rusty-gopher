use super::{Reply, Request, Route, Routes};
use hyper::body::{Body, Bytes, Frame, Incoming, SizeHint};
use hyper::header::{
    CONNECTION, CONTENT_LENGTH, CONTENT_TYPE, EXPECT, HOST, X_CONTENT_TYPE_OPTIONS,
};
use hyper::server::conn::http1;
use hyper::service::service_fn;
use hyper::{Method, Request as HttpRequest, Response as HttpResponse, Version};
use hyper_util::rt::{TokioIo, TokioTimer};
use socket2::{Domain, Protocol, Socket, Type};
use std::convert::Infallible;
use std::future::Future;
use std::io;
use std::net::{Ipv4Addr, Ipv6Addr, SocketAddr, TcpListener};
use std::pin::Pin;
use std::rc::Rc;
use std::sync::{Arc, OnceLock};
use std::task::{Context, Poll};
use std::time::Duration;

// net/http's bufferBeforeChunkingSize in the pinned Go 1.26.3
// server.go. Profile handlers can't flush or set framing headers, so total
// body length determines whether Go had to commit before the handler ended.
const GO_RESPONSE_BUFFER: usize = 2048;

struct ReplyBody {
    bytes: Option<Bytes>,
    known_length: bool,
}

impl Body for ReplyBody {
    type Data = Bytes;
    type Error = Infallible;

    fn poll_frame(
        self: Pin<&mut Self>,
        _: &mut Context<'_>,
    ) -> Poll<Option<Result<Frame<Bytes>, Infallible>>> {
        Poll::Ready(
            self.get_mut()
                .bytes
                .take()
                .map(|payload| Ok(Frame::data(payload))),
        )
    }

    fn is_end_stream(&self) -> bool {
        self.bytes.is_none()
    }

    fn size_hint(&self) -> SizeHint {
        if self.known_length {
            SizeHint::with_exact(self.bytes.as_ref().map_or(0, |bytes| bytes.len() as u64))
        } else {
            // A one-frame body with an unknown wire length lets Hyper select
            // HTTP/1.1 chunking or HTTP/1.0 EOF framing from the request.
            SizeHint::default()
        }
    }
}

fn http_reply(reply: Reply, is_head: bool) -> HttpResponse<ReplyBody> {
    let size = reply.body.len();
    let auto_length = size <= GO_RESPONSE_BUFFER && (!is_head || size != 0);
    let body = ReplyBody {
        bytes: if is_head || size == 0 {
            None
        } else {
            Some(Bytes::from(reply.body))
        },
        known_length: auto_length,
    };
    let mut response = HttpResponse::builder().status(reply.status);
    if auto_length {
        response = response.header(CONTENT_LENGTH, size.to_string());
    }
    if let Some(mime) = reply.mime {
        response = response.header(CONTENT_TYPE, mime);
    }
    if reply.nosniff {
        response = response.header(X_CONTENT_TYPE_OPTIONS, "nosniff");
    }
    response.body(body).expect("closed HTTP reply fields")
}

// net/http request.go and server.go apply occurrence counting separately
// from the intentionally loose byte allowlist in stock httpguts.
// A present empty field is not the same as a missing field.
fn stock_host_failure<'a>(
    mut hosts: impl Iterator<Item = &'a [u8]>,
    require_host: bool,
) -> Option<&'static [u8]> {
    let Some(host) = hosts.next() else {
        return require_host.then_some(&b"400 Bad Request: missing required Host header"[..]);
    };
    if hosts.next().is_some() {
        return Some(b"400 Bad Request");
    }
    if !host
        .iter()
        .all(|&b| b.is_ascii_alphanumeric() || b"!$%&'()*+,-.:;=[]_~".contains(&b))
    {
        return Some(b"400 Bad Request: malformed Host header");
    }
    None
}

// Go's Header.get uses the first stored value. Its hasToken treats commas,
// spaces, and tabs as token boundaries and compares ASCII case-insensitively.
fn unsupported_stock_expect(first: Option<&[u8]>) -> bool {
    first.is_some_and(|value| {
        !value.is_empty()
            && !value
                .split(|&b| matches!(b, b' ' | b',' | b'\t'))
                .any(|token| token.eq_ignore_ascii_case(b"100-continue"))
    })
}

fn closed_protocol_reply(
    status: u16,
    mime: Option<&'static str>,
    body: &[u8],
    head: bool,
) -> HttpResponse<ReplyBody> {
    let mut out = http_reply(
        Reply {
            status,
            body: body.to_vec(),
            mime,
            nosniff: false,
        },
        head,
    );
    out.headers_mut()
        .insert(CONNECTION, hyper::header::HeaderValue::from_static("close"));
    out
}

#[cfg(test)]
mod protocol_tests {
    use super::*;

    #[test]
    fn stock_body_free_header_checks() {
        assert_eq!(
            stock_host_failure([&b"valid.example:80"[..]].into_iter(), true),
            None
        );
        assert_eq!(stock_host_failure([&b""[..]].into_iter(), true), None);
        assert_eq!(stock_host_failure(std::iter::empty(), false), None);
        assert_eq!(
            stock_host_failure(std::iter::empty(), true),
            Some(&b"400 Bad Request: missing required Host header"[..])
        );
        assert_eq!(
            stock_host_failure([&b"same.example"[..]; 2].into_iter(), false),
            Some(&b"400 Bad Request"[..])
        );
        assert_eq!(
            stock_host_failure([&b"local fixture"[..]].into_iter(), true),
            Some(&b"400 Bad Request: malformed Host header"[..])
        );
        assert!(!unsupported_stock_expect(None));
        assert!(!unsupported_stock_expect(Some(b"")));
        assert!(!unsupported_stock_expect(Some(b"draft,\t100-ConTinue")));
        assert!(unsupported_stock_expect(Some(b"draft")));
        assert!(unsupported_stock_expect(Some(b"not-100-continue")));
    }
}

fn handle(request: HttpRequest<Incoming>, routes: &Routes<'_>) -> HttpResponse<ReplyBody> {
    let head = request.method() == Method::HEAD;
    // Ordinary HTTP/1.x profile. CONNECT, upgrades and malformed request
    // lines aren't supported application forms. Hyper retains parser duties.
    let require_host = request.version() == Version::HTTP_11 && request.method() != Method::CONNECT;
    if let Some(body) = stock_host_failure(
        request.headers().get_all(HOST).iter().map(|v| v.as_bytes()),
        require_host,
    ) {
        return closed_protocol_reply(400, Some("text/plain; charset=utf-8"), body, head);
    }
    // The rolling proof accepts body-free requests. Hyper's Incoming knows
    // whether framing promised bytes; unknown-length bodies are not read.
    if request.body().size_hint().exact() != Some(0) {
        return http_reply(
            Reply::error(
                501,
                b"request bodies are outside the HTTP/1 probe profile\n",
            ),
            head,
        );
    }
    if unsupported_stock_expect(request.headers().get(EXPECT).map(|v| v.as_bytes())) {
        return closed_protocol_reply(417, None, b"", head);
    }
    // The default Go http.Server answers general OPTIONS before calling
    // ServeMux. This is only the body-free asterisk form, not OPTIONS /path.
    if request.method() == Method::OPTIONS && request.uri().path() == "*" {
        return http_reply(
            Reply {
                status: 200,
                body: Vec::new(),
                mime: None,
                nosniff: false,
            },
            false,
        );
    }
    let decoded = Request::from_headers(
        request
            .headers()
            .iter()
            .map(|(key, value)| (key.as_str(), value.as_bytes())),
    );
    http_reply(routes.dispatch(request.uri().path(), &decoded), head)
}

// Fixture transport, not a production listener API. Exactly one request per
// accepted connection. A caller must supply an already-created loopback
// listener and a known finite budget; no public bind, no fallback bind.
pub fn serve_loopback(
    listener: TcpListener,
    routes: &Routes<'_>,
    count: usize,
) -> Result<(), Box<dyn std::error::Error>> {
    if !listener.local_addr()?.ip().is_loopback() || !(1..=40).contains(&count) {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "unsafe fixture listener or budget",
        )
        .into());
    }
    listener.set_nonblocking(true)?;
    let rt = tokio::runtime::Builder::new_current_thread()
        .enable_io()
        .enable_time()
        .build()?;
    rt.block_on(async {
        let listener = tokio::net::TcpListener::from_std(listener)?;
        let mut h1 = http1::Builder::new();
        h1.keep_alive(false)
            .timer(TokioTimer::new())
            .header_read_timeout(Duration::from_secs(2))
            .max_headers(128)
            .max_buf_size(64 * 1024);
        for _ in 0..count {
            let (stream, _) =
                tokio::time::timeout(Duration::from_secs(4), listener.accept()).await??;
            tokio::time::timeout(
                Duration::from_secs(4),
                h1.serve_connection(
                    TokioIo::new(stream),
                    service_fn(|r| std::future::ready(Ok::<_, Infallible>(handle(r, routes)))),
                ),
            )
            .await??;
        }
        Ok::<_, Box<dyn std::error::Error>>(())
    })
}

fn bind_addr(addr: SocketAddr, dual: bool) -> io::Result<TcpListener> {
    let domain = if addr.is_ipv4() {
        Domain::IPV4
    } else {
        Domain::IPV6
    };
    let socket = Socket::new(domain, Type::STREAM, Some(Protocol::TCP))?;
    socket.set_reuse_address(true)?;
    // As in Go's sockopt_linux.go, this setting is best effort. The
    // selected socket/bind/listen errors themselves are returned unchanged.
    if addr.is_ipv6() {
        let _ = socket.set_only_v6(!dual);
    }
    socket.bind(&addr.into())?;
    socket.listen(4096)?;
    Ok(socket.into())
}

fn stock_ip_capabilities() -> (bool, bool) {
    static CAPS: OnceLock<(bool, bool)> = OnceLock::new();
    *CAPS.get_or_init(|| {
        // The Go probe asks if an IPv4 TCP socket can be created. Its
        // mapping check binds an IPv6 socket to mapped IPv4 loopback at
        // an ephemeral port; it never listens or connects.
        let ipv4 = Socket::new(Domain::IPV4, Type::STREAM, Some(Protocol::TCP)).is_ok();
        let mapped = Socket::new(Domain::IPV6, Type::STREAM, Some(Protocol::TCP))
            .and_then(|socket| {
                let _ = socket.set_only_v6(false);
                let addr: SocketAddr = (Ipv4Addr::LOCALHOST.to_ipv6_mapped(), 0).into();
                socket.bind(&addr.into())
            })
            .is_ok();
        (ipv4, mapped)
    })
}

fn bind_wildcard_with<T>(
    port: u16,
    (ipv4, mapped): (bool, bool),
    bind: impl FnOnce(SocketAddr, bool) -> io::Result<T>,
) -> io::Result<T> {
    // net.favoriteAddrFamily for the address spelled ":port": choose
    // default dual-mode IPv6 when mapping works OR IPv4 is unavailable,
    // else IPv4. Crucially, do not switch families after an actual bind
    // failure: EADDRINUSE (or a permission error) is the observable result.
    if mapped || !ipv4 {
        bind((Ipv6Addr::UNSPECIFIED, port).into(), true)
    } else {
        bind((Ipv4Addr::UNSPECIFIED, port).into(), false)
    }
}

fn bind_stock_profile(host: &str, port: u16) -> io::Result<TcpListener> {
    match host {
        "127.0.0.1" => bind_addr((Ipv4Addr::LOCALHOST, port).into(), false),
        "::1" => bind_addr((Ipv6Addr::LOCALHOST, port).into(), false),
        "" => bind_wildcard_with(port, stock_ip_capabilities(), bind_addr),
        _ => Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "unrecognized closed HTTP profile bind",
        )),
    }
}

#[cfg(test)]
mod bind_tests {
    use super::*;

    #[test]
    fn go_wildcard_chooses_a_family_before_binding() {
        for ((v4, mapped), want_v4) in [
            ((true, true), false),
            ((true, false), true),
            ((false, false), false),
            ((false, true), false),
        ] {
            let expected: SocketAddr = if want_v4 {
                (Ipv4Addr::UNSPECIFIED, 1234).into()
            } else {
                (Ipv6Addr::UNSPECIFIED, 1234).into()
            };
            let good = bind_wildcard_with(1234, (v4, mapped), |addr, dual| Ok((addr, dual)));
            assert_eq!(good.unwrap(), (expected, !want_v4));
            for errno in [98, 13, 97] {
                // Occupied, denied, chosen family unavailable.
                let mut calls = 0;
                let result = bind_wildcard_with(1234, (v4, mapped), |addr, dual| {
                    calls += 1;
                    assert_eq!((addr, dual), (expected, !want_v4));
                    Err::<(), _>(io::Error::from_raw_os_error(errno))
                });
                assert_eq!(calls, 1);
                assert_eq!(result.unwrap_err().raw_os_error(), Some(errno));
            }
        }
    }
}

// Pinned Linux x86-64. Match the stock Go accept temporary class that can
// surface through this adapter. Both I/O pollers normally absorb would-block;
// don't classify arbitrary networking or resource errors as temporary.
fn temporary_linux_accept(error: &io::Error) -> bool {
    matches!(
        error.kind(),
        io::ErrorKind::Interrupted
            | io::ErrorKind::WouldBlock
            | io::ErrorKind::TimedOut
            | io::ErrorKind::ConnectionAborted
            | io::ErrorKind::ConnectionReset
    ) || matches!(error.raw_os_error(), Some(23 | 24)) // ENFILE | EMFILE
}

#[derive(Default)]
struct AcceptBackoff {
    millis: u64,
}

impl AcceptBackoff {
    fn retry_delay(&mut self) -> Duration {
        self.millis = if self.millis == 0 {
            5
        } else {
            (self.millis * 2).min(1000)
        };
        Duration::from_millis(self.millis)
    }
}

async fn accept_with_retry<T, A, AFut, S, SFut>(
    backoff: &mut AcceptBackoff,
    mut accept: A,
    mut sleep: S,
) -> io::Result<T>
where
    A: FnMut() -> AFut,
    AFut: Future<Output = io::Result<T>>,
    S: FnMut(Duration) -> SFut,
    SFut: Future<Output = ()>,
{
    loop {
        match accept().await {
            Ok(value) => {
                backoff.millis = 0;
                return Ok(value);
            }
            Err(err) if temporary_linux_accept(&err) => sleep(backoff.retry_delay()).await,
            Err(err) => return Err(err),
        }
    }
}

#[cfg(test)]
mod accept_tests {
    use super::*;
    use std::future::ready;

    #[test]
    fn linux_accept_classifier() {
        for errno in [4, 11, 23, 24, 103, 104, 110] {
            assert!(
                temporary_linux_accept(&io::Error::from_raw_os_error(errno)),
                "errno {errno}"
            );
        }
        for errno in [1, 9, 12, 13, 22, 95, 105, 111] {
            assert!(
                !temporary_linux_accept(&io::Error::from_raw_os_error(errno)),
                "errno {errno}"
            );
        }
    }

    #[test]
    fn retry_caps_resets_and_stops() {
        let rt = tokio::runtime::Builder::new_current_thread()
            .build()
            .unwrap();
        let mut state = AcceptBackoff::default();
        let mut waits = Vec::new();
        let mut tries = 0;
        let first = rt.block_on(accept_with_retry(
            &mut state,
            || {
                tries += 1;
                ready(if tries <= 12 {
                    Err(io::Error::from_raw_os_error(24))
                } else {
                    Ok(91)
                })
            },
            |delay| {
                waits.push(delay.as_millis());
                ready(())
            },
        ));
        assert_eq!(first.unwrap(), 91);
        assert_eq!(tries, 13);
        assert_eq!(
            waits,
            [5, 10, 20, 40, 80, 160, 320, 640, 1000, 1000, 1000, 1000]
        );
        let mut outcomes = [
            Err(io::Error::from_raw_os_error(103)),
            Err(io::Error::from_raw_os_error(9)),
            Ok(99),
        ]
        .into_iter();
        let stopped = rt.block_on(accept_with_retry(
            &mut state,
            || ready(outcomes.next().expect("ran past the permanent error")),
            |delay| {
                waits.push(delay.as_millis());
                ready(())
            },
        ));
        assert_eq!(stopped.unwrap_err().raw_os_error(), Some(9));
        assert_eq!(outcomes.next().unwrap().unwrap(), 99);
        assert_eq!(&waits[12..], [5]);
    }
}

// V1 deliberately uses a bounded HTTP/1 server (no TLS, body or upgrade
// API). Callers ignore the error only if original Go used it as a statement.
pub fn listen_and_serve(host: &str, port: u16, routes: &'static [Route]) -> io::Result<()> {
    let routes = Routes::checked(routes).map_err(io::Error::other)?;
    let listener = bind_stock_profile(host, port)?;
    serve_production(listener, routes, None)
}

#[cfg(test)]
pub fn serve_production_loopback(
    listener: TcpListener,
    routes: &'static [Route],
) -> io::Result<()> {
    if !listener.local_addr()?.ip().is_loopback() {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "unsafe production fixture listener",
        ));
    }
    // Exactly two prebound loopback connections. Production main is not
    // executed. The fixture shares startup after bind, accept retry + permit
    // acquisition, the spawned tasks, live dispatch, and the H1 builder.
    serve_production(
        listener,
        Routes::checked(routes).map_err(io::Error::other)?,
        Some(2),
    )
}

fn serve_production(
    listener: TcpListener,
    routes: Routes<'static>,
    connection_budget: Option<usize>,
) -> io::Result<()> {
    listener.set_nonblocking(true)?;
    let runtime = tokio::runtime::Builder::new_current_thread()
        .enable_io()
        .enable_time()
        .build()?;
    let local = tokio::task::LocalSet::new();
    local.block_on(&runtime, async move {
        let routes = Rc::new(routes);
        let listener = tokio::net::TcpListener::from_std(listener)?;
        let permits = Arc::new(tokio::sync::Semaphore::new(128));
        let mut accept_backoff = AcceptBackoff::default();
        let mut test_tasks = Vec::new();
        loop {
            let permit = permits
                .clone()
                .acquire_owned()
                .await
                .map_err(io::Error::other)?;
            let (stream, _) = accept_with_retry(
                &mut accept_backoff,
                || listener.accept(),
                tokio::time::sleep,
            )
            .await?;
            let routes = routes.clone();
            let task = tokio::task::spawn_local(async move {
                let _permit = permit;
                let mut h1 = http1::Builder::new();
                h1.timer(TokioTimer::new())
                    .header_read_timeout(Duration::from_secs(5))
                    .max_headers(128)
                    .max_buf_size(64 * 1024);
                let server = h1.serve_connection(
                    TokioIo::new(stream),
                    service_fn(|r| std::future::ready(Ok::<_, Infallible>(handle(r, &routes)))),
                );
                // Profile bound includes idle keep-alive and slow writers.
                let _ = tokio::time::timeout(Duration::from_secs(60), server).await;
            });
            if let Some(max) = connection_budget {
                test_tasks.push(task);
                if test_tasks.len() == max {
                    for task in test_tasks {
                        task.await.map_err(io::Error::other)?;
                    }
                    return Ok(());
                }
            }
        }
    })
}
