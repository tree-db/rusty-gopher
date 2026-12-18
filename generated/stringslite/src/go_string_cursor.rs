use crate::go_string::Str;

pub(crate) fn index_byte(input: Str, needle:u8) -> i64 {
    input.bytes().iter().position(|&b| b == needle).map_or(-1, |i| i as i64)
}
