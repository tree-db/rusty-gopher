
use std::cell::RefCell;
use crate::go_string::Str;

std::thread_local! {
    static OUT: RefCell<Option<Vec<u8>>> = const { RefCell::new(None) };
}
pub(crate) fn append(b: &[u8]) {
    OUT.with(|out| out.borrow_mut().as_mut().expect("Example stdout not captured").extend_from_slice(b));
}
pub(crate) fn capture_line(values: &[Str]) -> bool {
    OUT.with(|slot| {
        let mut v=slot.borrow_mut();
        let Some(out)=v.as_mut() else {return false};
        for (i,s) in values.iter().enumerate(){
            if i!=0 {out.push(b' ');}
            out.extend_from_slice(s.bytes());
        }
        out.push(b'\n');
        true
    })
}
struct Clear;
impl Drop for Clear {
    fn drop(&mut self) {OUT.with(|out| {out.borrow_mut().take();});}
}
// Go's strings.TrimSpace on raw bytes: trim the Unicode White_Space
// scalars, without interpreting or rewriting invalid UTF-8 at either end.
const SPACE: &[&[u8]] = &[
    b"\t",b"\n",b"\x0b",b"\x0c",b"\r",b" ","\u{85}".as_bytes(),"\u{a0}".as_bytes(),
    "\u{1680}".as_bytes(),"\u{2000}".as_bytes(),"\u{2001}".as_bytes(),"\u{2002}".as_bytes(),
    "\u{2003}".as_bytes(),"\u{2004}".as_bytes(),"\u{2005}".as_bytes(),"\u{2006}".as_bytes(),
    "\u{2007}".as_bytes(),"\u{2008}".as_bytes(),"\u{2009}".as_bytes(),"\u{200a}".as_bytes(),
    "\u{2028}".as_bytes(),"\u{2029}".as_bytes(),"\u{202f}".as_bytes(),"\u{205f}".as_bytes(),"\u{3000}".as_bytes()
];
fn trim_space(mut b: &[u8]) -> &[u8] {
    while let Some(s)=SPACE.iter().find(|s| b.starts_with(s)){b=&b[s.len()..];}
    while let Some(s)=SPACE.iter().find(|s| b.ends_with(s)){b=&b[..b.len()-s.len()];}
    b
}
pub(crate) fn run(body: impl FnOnce(), expected: &[u8]) {
    OUT.with(|out| {
        let mut out=out.borrow_mut();
        assert!(out.is_none(),"nested Example capture");
        *out=Some(Vec::new());
    });
    let _guard=Clear;
    body();
    let bytes=OUT.with(|out| out.borrow_mut().take().unwrap());
    assert_eq!(trim_space(&bytes),expected,"Go Example stdout differs");
}

#[cfg(not(panic = "unwind"))]
compile_error!("captured Go Example close requires Rust panic=unwind");

// Only emitted for exact selected stdout Example plans. This is the
// redirected write endpoint, not a general os.File or OS adapter.
pub(crate) fn stdout_writer() -> crate::go_io::Writer {
    crate::go_io::Writer::from_fn(|buf| {
        let n = buf.len();
        buf.with_values(append);
        (n, None)
    })
}

// Go runs the registered Close before the testing harness measures
// stdout, even if the example exits early or panics. Execute Close
// outside an active Rust unwind. The supported Go Close cannot
// explicitly panic or dispatch an opaque callback. Defensively retain
// both payloads if an unexpected cleanup panic follows a body panic.
// No Go recover model or cross-language panic stack parity is added.
#[allow(dead_code)]
struct ExampleCleanupPanics {
    body: Box<dyn std::any::Any + Send>,
    close: Box<dyn std::any::Any + Send>,
}
pub(crate) fn run_with_close(
    body: impl FnOnce(&mut Option<crate::go_io::WriteCloser>),
    expected: &[u8],
) {
    run(|| {
        let mut captured = None;
        let body_result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| body(&mut captured)));
        let close_result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            if let Some(closer) = captured.take() {
                let _ = closer.close();
            }
        }));
        match (body_result, close_result) {
            (Ok(()), Ok(())) => (),
            (Err(payload), Ok(())) | (Ok(()), Err(payload)) => std::panic::resume_unwind(payload),
            (Err(body), Err(close)) => std::panic::resume_unwind(Box::new(ExampleCleanupPanics {body, close})),
        }
    }, expected);
}
