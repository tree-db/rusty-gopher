use crate::go_string_range::raw_rune;

// Match Go's backward decode. One malformed trailing byte must stay
// distinct from a valid encoding ending immediately before it.
fn last_rune(raw: &[u8]) -> (i32, usize) {
    let end = raw.len();
    let mut start = end - 1;
    let limit = end.saturating_sub(4);
    while start > limit && raw[start] & 0xc0 == 0x80 {
        start -= 1;
    }
    let (rune, width) = raw_rune(&raw[start..]);
    if width == end - start {
        (rune, width)
    } else {
        (0xfffd, 1)
    }
}

pub(crate) fn trim_space(raw: &[u8]) -> Vec<u8> {
    let mut start = 0;
    let mut end = raw.len();
    while start < end {
        let (rune, width) = raw_rune(&raw[start..end]);
        if !is_space(rune) {
            break;
        }
        start += width;
    }
    while start < end {
        let (rune, width) = last_rune(&raw[start..end]);
        if !is_space(rune) {
            break;
        }
        end -= width;
    }
    raw[start..end].to_vec()
}
