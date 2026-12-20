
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

pub(crate) fn render_bytes(values: &crate::go_slice::Slice<u8>) -> Str {
    use std::fmt::Write as _;
    values.with_values(|items| {
        let mut out = String::from("[");
        for (i, value) in items.iter().enumerate() {
            if i != 0 { out.push(' '); }
            write!(&mut out, "{}", value).unwrap();
        }
        out.push(']');
        Str::new(out.as_bytes())
    })
}
