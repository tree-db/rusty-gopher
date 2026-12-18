package main

const goStringRuntime = `
use std::io::Write;
use std::rc::Rc;

#[derive(Clone, Debug, Default, Eq, PartialEq, Ord, PartialOrd)]
pub struct Str(Rc<Vec<u8>>);

impl Str {
    pub fn new(b: &[u8]) -> Self { Self(Rc::new(b.to_vec())) }
    pub fn bytes(&self) -> &[u8] { &self.0 }
    pub fn len(&self) -> usize { self.0.len() }
    pub fn get(&self, i: usize) -> u8 { self.0[i] }
    pub fn view(&self, low: Option<usize>, high: Option<usize>) -> Self {
        Self::new(&self.0[low.unwrap_or(0)..high.unwrap_or(self.len())])
    }
    pub fn char_indices(&self) -> impl Iterator<Item = (usize, i32)> + '_ {
        let mut i = 0;
        std::iter::from_fn(move || {
            let first = *self.0.get(i)?;
            let n = match first {
                0..=127 => 1,
                194..=223 => 2,
                224..=239 => 3,
                240..=244 => 4,
                _ => 0,
            };
            let c = if n > 0 {
                self.0.get(i..i+n).and_then(|p| std::str::from_utf8(p).ok())
                    .and_then(|s| s.chars().next())
            } else { None };
            let old = i;
            i += if c.is_some() { n } else { 1 };
            Some((old, c.unwrap_or('�') as i32))
        })
    }
}
impl std::ops::Add<&Str> for Str {
    type Output = Self;
    fn add(mut self, right: &Str) -> Self {
        Rc::make_mut(&mut self.0).extend_from_slice(right.bytes());
        self
    }
}
impl std::fmt::Display for Str {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(&String::from_utf8_lossy(self.bytes()))
    }
}

pub fn line(values: &[Str]) {
    let mut out = std::io::stdout().lock();
    for (i,v) in values.iter().enumerate() {
        if i > 0 { let _ = out.write_all(b" "); }
        let _ = out.write_all(v.bytes());
    }
    let _ = out.write_all(b"\n");
}

pub fn display(v: impl std::fmt::Display) -> Str { Str::new(v.to_string().as_bytes()) }
`

const goQuoteRuntime = `
pub fn go_quote(s: &Str) -> Vec<u8> {
    use std::io::Write;
    let mut out=vec![b'"'];
    for (start, rune) in s.char_indices() {
        let i=start;
        let ch=char::from_u32(rune as u32).unwrap();
        let mut buf=[0u8;4];
        let text=ch.encode_utf8(&mut buf).as_bytes();
        if !s.bytes()[i..].starts_with(text) {
            write!(out,"\\x{:02x}",s.bytes()[i]).unwrap();
        } else {
            match ch {
                '"' => out.extend_from_slice(b"\\\""),
                '\\' => out.extend_from_slice(b"\\\\"),
                '\x07' => out.extend_from_slice(b"\\a"), '\x08' => out.extend_from_slice(b"\\b"),
                '\x0c' => out.extend_from_slice(b"\\f"), '\n' => out.extend_from_slice(b"\\n"),
                '\r' => out.extend_from_slice(b"\\r"), '\t' => out.extend_from_slice(b"\\t"),
                '\x0b' => out.extend_from_slice(b"\\v"),
                ch if (ch as u32) < 32 || ch == '\x7f' => { write!(out,"\\x{:02x}",ch as u32).unwrap(); }
                ch if is_go_print(ch as u32) => out.extend_from_slice(text),
                ch if (ch as u32) <= 0xffff => {write!(out,"\\u{:04x}",ch as u32).unwrap();}
                ch => {write!(out,"\\U{:08x}",ch as u32).unwrap();}

            }
        }
    }
    out.push(b'"');
    out
}
`

// UTF-8 is self-synchronising only for valid input; a malformed prefix
// consumes exactly one byte in Go. Do not skip continuation bytes globally.
const runeOffsetRuntime = `
#[inline]
pub(crate) fn rune_offsets(bytes: &[u8]) -> impl Iterator<Item=usize> + '_ {
    let mut next=0usize;
    std::iter::from_fn(move || {
        let start=next;
        let first=*bytes.get(start)?;
        next+=if first<0x80 { 1 } else { go_nonascii_width(&bytes[start..]) };
        Some(start)
    })
}

#[inline]
fn go_nonascii_width(bytes: &[u8]) -> usize {
    let n=match bytes[0] {
        0xc2..=0xdf => 2,
        0xe0..=0xef => 3,
        0xf0..=0xf4 => 4,
        _ => return 1,
    };
    if let Some(seq)=bytes.get(..n) {
        if std::str::from_utf8(seq).is_ok() { return n; }
    }
    1
}
`
