//! The direct checked strconv.QuoteToASCII operation. Go's ordinary
//! quote renderer already supplies all ASCII escapes, malformed-byte
//! escapes, and Go-version-pinned printability. Its output is valid UTF-8.
//! QuoteToASCII differs only by escaping every remaining non-ASCII rune.
//! Keep the shared formatter asset and all its exact pins unchanged.
pub(crate) fn quote_to_ascii(input: &[u8]) -> Vec<u8> {
    let quoted = crate::go_fmt_scalar::strconv_quote(input);
    let text = std::str::from_utf8(&quoted).expect("ordinary Go quoting produces valid UTF-8");
    let mut ascii = Vec::with_capacity(quoted.len());
    for c in text.chars() {
        if c.is_ascii() {
            ascii.push(c as u8);
        } else {
            let r = c as u32;
            let escaped = if r <= 0xffff {
                format!("\\u{:04x}", r)
            } else {
                format!("\\U{:08x}", r)
            };
            ascii.extend_from_slice(escaped.as_bytes());
        }
    }
    ascii
}
