

// Match the pinned non-Strict RawStdEncoding; CR/LF do not consume a
// sextet, but they count in the original byte offsets and allocation.
pub(crate) fn decode_raw_standard(input: Str) -> (Slice<u8>, crate::go_error::GoError) {
    let raw = input.bytes();
    let mut out = vec![0u8; raw.len() / 4 * 3 + raw.len() % 4 * 6 / 8];
    let (mut written, mut used) = (0usize, 0usize);
    let mut quantum = [0u8; 4];
    let mut error = None;
    for (i, &byte) in raw.iter().enumerate() {
        if newline(byte) {
            continue;
        }
        let Some(x) = sextet(byte, false) else {
            error = Some(i);
            break;
        };
        quantum[used] = x;
        used += 1;
        if used == 4 {
            out[written] = quantum[0] << 2 | quantum[1] >> 4;
            out[written + 1] = quantum[1] << 4 | quantum[2] >> 2;
            out[written + 2] = quantum[2] << 6 | quantum[3];
            written += 3;
            used = 0;
        }
    }
    if error.is_none() {
        if used == 1 {
            error = Some(raw.len() - 1); // EOF less one consumed sextet.
        } else if used > 1 {
            out[written] = quantum[0] << 2 | quantum[1] >> 4;
            written += 1;
            if used == 3 {
                out[written] = quantum[1] << 4 | quantum[2] >> 2;
                written += 1;
            }
        }
    }
    let header = Slice::literal(out).view(None, Some(written), None);
    let err = error.and_then(|at| crate::go_error::new_int(GO_BASE64_ERROR_TAG, at as i64));
    (header, err)
}
