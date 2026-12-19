use crate::go_string::Str;

pub(crate) fn count_byte(input: Str, needle:u8) -> i64 {
    input.bytes().iter().filter(|&&b| b == needle).count() as i64
}
