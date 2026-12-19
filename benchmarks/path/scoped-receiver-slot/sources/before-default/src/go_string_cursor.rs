use crate::go_string::Str;

pub(crate) fn index_byte(input: Str, needle:u8) -> i64 {
    input.bytes().iter().position(|&b| b == needle).map_or(-1, |i| i as i64)
}

pub(crate) fn last_index_byte(input: Str, needle:u8) -> i64 {
    input.bytes().iter().rposition(|&b| b == needle).map_or(-1, |i| i as i64)
}

pub(crate) fn decode_first(input: Str) -> (i32, i64) {
    let b = input.bytes();
    if b.is_empty() { return (0xfffd, 0); }
    let (r, width) = crate::go_string::raw_rune(b);
    (r, width as i64)
}
