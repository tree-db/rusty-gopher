
const PRIME: u32 = 16777619;
fn power(mut n: usize) -> u32 {
    let (mut r, mut sq) = (1u32, PRIME);
    while n != 0 {
        if n & 1 != 0 { r = r.wrapping_mul(sq); }
        sq = sq.wrapping_mul(sq);
        n >>= 1;
    }
    r
}
fn polynomial(iter: impl Iterator<Item=u8>) -> u32 {
    iter.fold(0u32, |h, b| h.wrapping_mul(PRIME).wrapping_add(b as u32))
}
pub(crate) fn hash(s: &[u8]) -> (u32,u32) {
    (polynomial(s.iter().copied()),power(s.len()))
}
pub(crate) fn hash_rev(s: &[u8]) -> (u32,u32) {
    (polynomial(s.iter().rev().copied()),power(s.len()))
}
pub(crate) fn indexed(s: &[u8], sep: &[u8]) -> i64 {
    if sep.is_empty(){ return 0; }
    s.windows(sep.len()).position(|s| s == sep).map_or(-1, |i| i as i64)
}
pub(crate) fn rk(s: &[u8], sep: &[u8]) -> i64 {
    let n = sep.len();
    let (expected,pow) = hash(sep);
    let mut h = polynomial(s[..n].iter().copied());
    if h == expected && &s[..n] == sep { return 0; }
    for i in n..s.len() {
        h = h.wrapping_mul(PRIME).wrapping_add(s[i] as u32).wrapping_sub(pow.wrapping_mul(s[i-n] as u32));
        if h == expected && &s[i+1-n..i+1] == sep { return (i+1-n) as i64; }
    }
    -1
}
pub(crate) fn rk_last(s: &[u8], sep: &[u8]) -> i64 {
    let n = sep.len();
    let (expected,pow) = hash_rev(sep);
    let end = s.len().checked_sub(n).expect("Go bytealg reverse search operand out of bounds");
    let mut h = polynomial(s[end..].iter().rev().copied());
    if h == expected && &s[end..] == sep { return end as i64; }
    for i in (0..end).rev() {
        h = h.wrapping_mul(PRIME).wrapping_add(s[i] as u32).wrapping_sub(pow.wrapping_mul(s[i+n] as u32));
        if h == expected && &s[i..i+n] == sep { return i as i64; }
    }
    -1
}
