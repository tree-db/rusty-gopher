package main

const byteWindowIndexRuntime = `
pub(crate) fn byte_window_index(bytes:&[u8], needle:&[u8])->Option<usize>{
    match needle {
        []=>Some(0),
        [b]=>bytes.iter().position(|x|x==b),
        _=>bytes.windows(needle.len()).position(|w| w==needle)
    }
}
`

const stringCutRuntime = `
pub fn strings_cut(src: Str, sep: Str) -> (Str, Str, bool) {
    match byte_window_index(src.bytes(), sep.bytes()) {
        Some(i) => (src.view(None, Some(i)), src.view(Some(i + sep.len()), None), true),
        None => (src, Str::default(), false),
    }
}
`

const stringHasPrefixRuntime = `
pub fn strings_has_prefix(src: Str, prefix: Str) -> bool {
    src.bytes().starts_with(prefix.bytes())
}
`
