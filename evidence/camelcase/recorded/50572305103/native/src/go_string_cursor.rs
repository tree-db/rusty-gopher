use crate::go_string::Str;

pub(crate) fn valid_utf8_string(input: Str) -> bool {
    std::str::from_utf8(input.bytes()).is_ok()
}
