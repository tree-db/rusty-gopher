
pub(crate) fn base(path: crate::go_string::Str) -> crate::go_string::Str {
    use crate::go_string::Str;
    let b = path.bytes();
    if b.is_empty() {
        return Str::new(b".");
    }
    let Some(last) = b.iter().rposition(|&c| c != b'/') else {
        return Str::new(b"/");
    };
    let b = &b[..=last];
    Str::new(&b[b.iter().rposition(|&c| c == b'/').map_or(0, |i| i+1)..])
}
