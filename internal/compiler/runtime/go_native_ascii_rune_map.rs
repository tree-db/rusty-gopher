// The proved ASCII scalar mapper branch of Go 1.26.3 strings.Map.
// Keep valid non-ASCII bytes and replace each undecodable raw byte with
// U+FFFD exactly as Go's range and strings.Builder.WriteRune do.
use crate::go_string::Str;

const GO_MAX_BYTES: usize = 1usize << 48;

pub(crate) fn map(input: Str, table: &[u8; 128]) -> Option<Str> {
    let raw = input.bytes();
    let mut out: Option<Vec<u8>> = None;
    let mut i = 0usize;
    while i < raw.len() {
        let (r, size) = crate::go_string::raw_rune(&raw[i..]);
        let invalid = r == 0xfffd && size == 1;
        let shifted = (0..128).contains(&r) && table[r as usize] != r as u8;
        if invalid || shifted {
            if out.is_none() {
                let cap = raw.len().checked_add(4)?;
                if cap > GO_MAX_BYTES {
                    return None;
                }
                let mut fresh = Vec::with_capacity(cap);
                fresh.extend_from_slice(&raw[..i]);
                out = Some(fresh);
            }
        }
        if let Some(out) = &mut out {
            let encoded = if invalid { 3 } else { size };
            if out.len().checked_add(encoded)? > GO_MAX_BYTES {
                return None;
            }
            if invalid {
                out.extend_from_slice(b"\xef\xbf\xbd");
            } else if shifted {
                out.push(table[r as usize]);
            } else {
                out.extend_from_slice(&raw[i..i + size]);
            }
        }
        i += size;
    }
    Some(match out {
        None => input,
        Some(v) => Str::from_vec(v),
    })
}
