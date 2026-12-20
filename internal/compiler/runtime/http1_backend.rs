use super::{Reply, Request, Route, Routes};
use hyper::body::{Body, Bytes, Frame, Incoming, SizeHint};
use hyper::header::{CONTENT_LENGTH, CONTENT_TYPE, X_CONTENT_TYPE_OPTIONS};
use hyper::server::conn::http1;
use hyper::service::service_fn;
use hyper::{Method, Request as HttpRequest, Response as HttpResponse};
use hyper_util::rt::{TokioIo, TokioTimer};
use std::convert::Infallible;
use std::future::Future;
use std::io;
use socket2::{Domain, Protocol, Socket, Type};
use std::net::{Ipv4Addr, Ipv6Addr, SocketAddr, TcpListener};
use std::rc::Rc;
use std::sync::Arc;
use std::pin::Pin;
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
        Poll::Ready(self.get_mut().bytes.take().map(|payload| Ok(Frame::data(payload))))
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
        bytes: if is_head || size == 0 { None } else { Some(Bytes::from(reply.body)) },
        known_length: auto_length,
    };
    let mut response = HttpResponse::builder().status(reply.status);
    if auto_length {
        response = response.header(CONTENT_LENGTH, size.to_string());
    }
    if let Some(mime) = reply.mime { response = response.header(CONTENT_TYPE, mime); }
    if reply.nosniff {
        response = response.header(X_CONTENT_TYPE_OPTIONS, "nosniff");
    }
    response.body(body).expect("closed HTTP reply fields")
}

fn handle(request: HttpRequest<Incoming>, routes: &Routes<'_>) -> HttpResponse<ReplyBody> {
    let head = request.method() == Method::HEAD;
    // The rolling proof accepts body-free requests. Hyper's Incoming knows
    // whether framing promised bytes; unknown-length bodies are not read.
    if request.body().size_hint().exact() != Some(0) {
        return http_reply(Reply::error(501, b"request bodies are outside the HTTP/1 probe profile\n"), head);
    }
    let decoded = Request::from_headers(
        request.headers().iter().map(|(key, value)| (key.as_str(), value.as_bytes())),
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
    if !listener.local_addr()?.ip().is_loopback() || !(1..=32).contains(&count) {
        return Err(io::Error::new(io::ErrorKind::InvalidInput, "unsafe fixture listener or budget").into());
    }
    listener.set_nonblocking(true)?;
    let rt = tokio::runtime::Builder::new_current_thread().enable_io().enable_time().build()?;
    rt.block_on(async {
        let listener = tokio::net::TcpListener::from_std(listener)?;
        let mut h1 = http1::Builder::new();
        h1.keep_alive(false)
            .timer(TokioTimer::new())
            .header_read_timeout(Duration::from_secs(2))
            .max_headers(128)
            .max_buf_size(64 * 1024);
        for _ in 0..count {
            let (stream, _) = tokio::time::timeout(Duration::from_secs(4), listener.accept()).await??;
            tokio::time::timeout(Duration::from_secs(4), h1.serve_connection(
                TokioIo::new(stream),
                service_fn(|r| std::future::ready(Ok::<_, Infallible>(handle(r, routes)))),
            )).await??;
        }
        Ok::<_, Box<dyn std::error::Error>>(())
    })
}

fn bind_addr(addr: SocketAddr, dual: bool) -> io::Result<TcpListener> {
    let domain = if addr.is_ipv4() { Domain::IPV4 } else { Domain::IPV6 };
    let socket = Socket::new(domain, Type::STREAM, Some(Protocol::TCP))?;
    socket.set_reuse_address(true)?;
    if addr.is_ipv6() { socket.set_only_v6(!dual)?; }
    socket.bind(&addr.into())?;
    socket.listen(4096)?;
    Ok(socket.into())
}

fn bind_stock_profile(host: &str, port: u16) -> io::Result<TcpListener> {
    match host {
        "127.0.0.1" => bind_addr((Ipv4Addr::LOCALHOST, port).into(), false),
        "::1" => bind_addr((Ipv6Addr::LOCALHOST, port).into(), false),
        "" => match bind_addr((Ipv6Addr::UNSPECIFIED, port).into(), true) {
            // Only fall back when IPv6 cannot be used, not when the address was
            // occupied or denied. Pinned Linux EPROTONOSUPPORT/EAFNOSUPPORT.
            Err(e) if matches!(e.raw_os_error(), Some(93 | 97)) =>
                bind_addr((Ipv4Addr::UNSPECIFIED, port).into(), false),
            result => result,
        },
        _ => Err(io::Error::new(io::ErrorKind::InvalidInput, "unrecognized closed HTTP profile bind")),
    }
}

// Pinned Linux x86-64. Match the stock Go accept temporary class that can
// surface through this adapter. Both I/O pollers normally absorb would-block;
// don't classify arbitrary networking or resource errors as temporary.
fn temporary_linux_accept(error: &io::Error) -> bool {
    matches!(error.kind(),
        io::ErrorKind::Interrupted | io::ErrorKind::WouldBlock
        | io::ErrorKind::TimedOut | io::ErrorKind::ConnectionAborted
        | io::ErrorKind::ConnectionReset)
        || matches!(error.raw_os_error(), Some(23 | 24)) // ENFILE | EMFILE
}

#[derive(Default)]
struct AcceptBackoff {
    millis: u64,
}

impl AcceptBackoff {
    fn retry_delay(&mut self) -> Duration {
        self.millis = if self.millis == 0 { 5 } else { (self.millis * 2).min(1000) };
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
            assert!(temporary_linux_accept(&io::Error::from_raw_os_error(errno)), "errno {errno}");
        }
        for errno in [1, 9, 12, 13, 22, 95, 105, 111] {
            assert!(!temporary_linux_accept(&io::Error::from_raw_os_error(errno)), "errno {errno}");
        }
    }

    #[test]
    fn retry_caps_resets_and_stops() {
        let rt = tokio::runtime::Builder::new_current_thread().build().unwrap();
        let mut state = AcceptBackoff::default();
        let mut waits = Vec::new();
        let mut tries = 0;
        let first = rt.block_on(accept_with_retry(&mut state, || {
            tries += 1;
            ready(if tries <= 12 { Err(io::Error::from_raw_os_error(24)) } else { Ok(91) })
        }, |delay| {
            waits.push(delay.as_millis());
            ready(())
        }));
        assert_eq!(first.unwrap(), 91);
        assert_eq!(tries, 13);
        assert_eq!(waits, [5, 10, 20, 40, 80, 160, 320, 640, 1000, 1000, 1000, 1000]);
        let mut outcomes = [
            Err(io::Error::from_raw_os_error(103)),
            Err(io::Error::from_raw_os_error(9)),
            Ok(99),
        ].into_iter();
        let stopped = rt.block_on(accept_with_retry(&mut state, || {
            ready(outcomes.next().expect("ran past the permanent error"))
        }, |delay| {
            waits.push(delay.as_millis());
            ready(())
        }));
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
    listener.set_nonblocking(true)?;
    let runtime = tokio::runtime::Builder::new_current_thread().enable_io().enable_time().build()?;
    let local = tokio::task::LocalSet::new();
    local.block_on(&runtime, async move {
        let routes = Rc::new(routes);
        let listener = tokio::net::TcpListener::from_std(listener)?;
        let permits = Arc::new(tokio::sync::Semaphore::new(128));
        let mut accept_backoff = AcceptBackoff::default();
        loop {
            let permit = permits.clone().acquire_owned().await.map_err(io::Error::other)?;
            let (stream, _) = accept_with_retry(
                &mut accept_backoff,
                || listener.accept(),
                tokio::time::sleep,
            ).await?;
            let routes = routes.clone();
            tokio::task::spawn_local(async move {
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
        }
    })
}
