
use crate::go_string::Str;

fn rooted(path: &[u8]) -> bool { path.first() == Some(&b'/') }

fn append_part(out: &mut Vec<u8>, part: &[u8]) {
    if !out.is_empty() && out.as_slice() != b"/" { out.push(b'/'); }
    out.extend_from_slice(part);
}

// Linux paths are byte sequences. No UTF-8 decoding, path-join platform
// overrides, filesystem lookup, or normalization through std::path.
fn clean(path: &[u8]) -> Vec<u8> {
    let absolute = rooted(path);
    let mut parts: Vec<&[u8]> = Vec::new();
    for p in path.split(|&b| b == b'/') {
        if p.is_empty() || p == b"." { continue; }
        if p == b".." {
            if parts.last().is_some_and(|&last| last != b"..") {
                parts.pop();
                continue;
            }
            if absolute { continue; }
        }
        parts.push(p);
    }
    let mut out = if absolute { vec![b'/'] } else { Vec::new() };
    for p in parts { append_part(&mut out, p); }
    if out.is_empty() { out.push(b'.'); }
    out
}

pub(crate) fn join(args: &[Str]) -> Str {
    let mut joined = Vec::new();
    for a in args {
        let b = a.bytes();
        if !b.is_empty() {
            append_part(&mut joined, b);
        }
    }
    if joined.is_empty() { Str::default() } else { Str::new(&clean(&joined)) }
}

pub(crate) fn dir(p: Str) -> Str {
    let b = p.bytes();
    let prefix = b.iter().rposition(|&c| c == b'/').map_or(&b[..0], |i| &b[..=i]);
    Str::new(&clean(prefix))
}

pub(crate) fn is_abs(p: Str) -> bool { rooted(p.bytes()) }

pub(crate) fn ext(p: Str) -> Str {
    let b = p.bytes();
    let last = b.iter().rposition(|&x| x == b'/' || x == b'.');
    match last {
        Some(i) if b[i] == b'.' => Str::new(&b[i..]),
        _ => Str::default(),
    }
}

pub(crate) fn trim_suffix(s: Str, suffix: Str) -> Str {
    match s.bytes().strip_suffix(suffix.bytes()) {
        Some(prefix) if prefix.len() != s.bytes().len() => Str::new(prefix),
        _ => s,
    }
}

fn parts(b: &[u8]) -> impl Iterator<Item=&[u8]> {
    b.split(|&x| x == b'/').filter(|p| !p.is_empty())
}

pub(crate) fn rel(base: Str, target: Str) -> (Str, Option<std::rc::Rc<crate::go_string::Str>>) {
    let b = clean(base.bytes());
    let t = clean(target.bytes());
    if b == t { return (Str::new(b"."), Default::default()); }
    let bp: Vec<&[u8]> = if b.as_slice() == b"." { Vec::new() } else { parts(&b).collect() };
    let tp: Vec<&[u8]> = parts(&t).collect();
    let common = bp.iter().zip(&tp).take_while(|(a, b)| a == b).count();
    if rooted(&b) != rooted(&t) || bp.get(common).is_some_and(|&p| p == b"..") {
        let mut msg = b"Rel: can't make ".to_vec();
        msg.extend_from_slice(target.bytes());
        msg.extend_from_slice(b" relative to ");
        msg.extend_from_slice(base.bytes());
        let msg = Str::new(&msg);
        return (Str::default(), Some(std::rc::Rc::new(msg)));
    }
    let climb = bp.len() - common;
    let mut out = Vec::new();
    for _ in 0..climb { append_part(&mut out, b".."); }
    for p in &tp[common..] { append_part(&mut out, p); }
    if climb == 0 {
        (Str::new(&out), Default::default())
    } else {
        (Str::new(&clean(&out)), Default::default())
    }
}
