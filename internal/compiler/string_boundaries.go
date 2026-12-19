package compiler

// All emitting adapter families using byte_window_index claim it here.
// Keeping the first request's position preserves ordinary Rust output
// ordering without requiring one family to know which others are enabled.
func (c *Compiler) appendByteWindowIndex() {
	if c.emittedByteWindowIndex {
		return
	}
	c.emittedByteWindowIndex = true
	const std = "src/go_std.rs"
	c.files[std] = append(c.files[std], []byte(byteWindowIndexRuntime)...)
}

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
