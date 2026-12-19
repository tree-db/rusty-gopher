use crate::go_string::Str;

pub(crate) fn decode_first(input: Str) -> (i32, i64) {
    let b = input.bytes();
    if b.is_empty() { return (0xfffd, 0); }
    let (r, width) = crate::go_string::raw_rune(b);
    (r, width as i64)
}
