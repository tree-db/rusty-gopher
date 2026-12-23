// Go 1.26.3 strconv.AppendInt / AppendUint. Use the checked shared Go
// slice header/backing and its verified linux/amd64 heap-capacity policy.
use crate::go_slice::Slice;

const DIGITS: &[u8; 36] = b"0123456789abcdefghijklmnopqrstuvwxyz";

// Each stock unsigned encoding appends one full digit group. An inline
// fixed buffer is enough even for u64::MAX in base two.
pub(crate) fn append_uint(dst: Slice<u8>, mut value: u64, radix: i64) -> Slice<u8> {
    if !(2..=36).contains(&radix) {
        panic!("strconv: illegal AppendInt/FormatInt base");
    }
    let base = radix as u64;
    let mut scratch = [0u8; 64];
    let mut at = scratch.len();
    loop {
        at -= 1;
        scratch[at] = DIGITS[(value % base) as usize];
        value /= base;
        if value == 0 {
            break;
        }
    }
    dst.append_values(scratch[at..].to_vec(), 1, false)
}

#[allow(dead_code)]
pub(crate) fn append_int(mut dst: Slice<u8>, value: i64, radix: i64) -> Slice<u8> {
    let mut magnitude = value as u64;
    if value < 0 {
        // Append the sign BEFORE delegation and before radix validation,
        // as the stock provider does. If the digits later grow the
        // slice, the earlier sign remains visible to old aliases.
        dst = dst.append_values(vec![b'-'], 1, false);
        magnitude = magnitude.wrapping_neg();
    }
    append_uint(dst, magnitude, radix)
}
