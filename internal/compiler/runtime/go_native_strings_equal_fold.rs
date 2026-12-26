// Go 1.26.3 strings.EqualFold / unicode.SimpleFold. Pair table is emitted
// from the pinned Go compiler's canonical one-rune fold cycles.
pub(crate) fn go_simple_fold(r: i32) -> i32 {
    match GO_SIMPLE_FOLD.binary_search_by_key(&r, |&(from, _)| from) {
        Ok(i) => GO_SIMPLE_FOLD[i].1,
        Err(_) => r,
    }
}

pub(crate) fn strings_equal_fold(left: crate::go_string::Str, right: crate::go_string::Str) -> bool {
    let a = left.bytes();
    let b = right.bytes();
    let mut l = 0usize;
    let mut r = 0usize;
    while l < a.len() && r < b.len() {
        let ap = a[l];
        let bp = b[r];
        if (ap | bp) < 128 {
            l += 1;
            r += 1;
            let lo = ap.min(bp);
            let hi = ap.max(bp);
            if lo != hi && !((b'A'..=b'Z').contains(&lo) && lo + 32 == hi) {
                return false;
            }
            continue;
        }
        let (ac, aw) = crate::go_string::raw_rune(&a[l..]);
        let (bc, bw) = crate::go_string::raw_rune(&b[r..]);
        l += aw;
        r += bw;
        if ac == bc {
            continue;
        }
        let lo = ac.min(bc);
        let hi = ac.max(bc);
        let mut next = go_simple_fold(lo);
        while next != lo && next < hi {
            next = go_simple_fold(next);
        }
        if next != hi {
            return false;
        }
    }
    l == a.len() && r == b.len()
}
