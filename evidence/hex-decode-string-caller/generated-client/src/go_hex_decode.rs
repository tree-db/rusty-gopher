
use crate::go_error::{self, GoError};
use crate::go_slice::Slice;
use crate::go_string::Str;

std::thread_local! {
    static ERR_LENGTH: GoError = go_error::new_text(Str::new(b"encoding/hex: odd length hex string"));
}

pub(crate) fn invalid_byte_text(b: u8) -> Str {
    let mut text = b"encoding/hex: invalid byte: ".to_vec();
    crate::go_string::append_sharp_unicode(&mut text, u64::from(b));
    Str::new(&text)
}

fn digit(b: u8) -> Option<u8> {
    match b {
        b'0'..=b'9' => Some(b - b'0'),
        b'a'..=b'f' => Some(b - b'a' + 10),
        b'A'..=b'F' => Some(b - b'A' + 10),
        _ => None,
    }
}

pub(crate) fn decode_string(s: Str) -> (Slice<u8>, GoError) {
    let src = s.bytes();
    let dst = Slice::make(src.len() / 2, None);
    let mut written = 0;
    let mut pairs = src.chunks_exact(2);
    for pair in &mut pairs {
        let Some(hi) = digit(pair[0]) else {
            return (dst.view(None, Some(written), None), go_error::new_byte(0, pair[0]));
        };
        let Some(lo) = digit(pair[1]) else {
            return (dst.view(None, Some(written), None), go_error::new_byte(0, pair[1]));
        };
        dst.set(written, (hi << 4) | lo);
        written += 1;
    }
    let err = match pairs.remainder() {
        [] => None,
        [b] if digit(*b).is_none() => go_error::new_byte(0, *b),
        [_] => ERR_LENGTH.with(Clone::clone),
        _ => unreachable!(),
    };
    (dst.view(None, Some(written), None), err)
}
