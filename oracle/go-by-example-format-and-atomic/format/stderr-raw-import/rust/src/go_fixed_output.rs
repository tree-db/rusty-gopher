
pub(crate) fn hex_bytes(out: &mut Vec<u8>, raw: &[u8]) {
    let hex = b"0123456789abcdef";
    for &v in raw { out.push(hex[(v >> 4) as usize]); out.push(hex[(v & 15) as usize]); }
}

pub(crate) fn codepoint(out: &mut Vec<u8>, v: u64) {
    let ch = u32::try_from(v).ok().and_then(char::from_u32).unwrap_or('\u{fffd}');
    let mut raw = [0u8; 4];
    out.extend_from_slice(ch.encode_utf8(&mut raw).as_bytes());
}

pub(crate) fn float(out: &mut Vec<u8>, v: f64, verb: u8, precision: usize) {
    use std::io::Write as _;
    if v.is_nan() { out.extend_from_slice(b"NaN"); return; }
    if v == f64::INFINITY { out.extend_from_slice(b"+Inf"); return; }
    if v == f64::NEG_INFINITY { out.extend_from_slice(b"-Inf"); return; }
    if verb == b'f' {
        write!(out, "{:.*}", precision, v).unwrap();
        return;
    }
    let text = format!("{:.*e}", precision, v);
    let (mantissa, exponent) = text.split_once('e').unwrap();
    let exponent: i32 = exponent.parse().unwrap();
    out.extend_from_slice(mantissa.as_bytes());
    out.push(verb);
    out.push(if exponent < 0 { b'-' } else { b'+' });
    write!(out, "{:02}", exponent.unsigned_abs()).unwrap();
}
