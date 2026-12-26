use crate::go_memory::Slice;

// Ordinary byte substring search: the table stores only pattern prefix
// lengths, not copied input bytes. The sampled read closures keep all
// descriptor offsets and checked indexing in the existing Slice runtime.
// Each fallback strictly decreases matched; across prefix construction
// and scanning, successful increases bound the number of fallbacks.
// O(n+m) equality comparisons (at most one full candidate, one first-byte
// comparison per later candidate, plus eight deeper comparisons before a KMP restart),
// O(m) index scratch when KMP is needed. This does not claim
// allocation-free backing reads or timing bounds for every Place shape.
fn byte_kmp_step<N, E>(
    prefix: &[i64],
    mut matched: i64,
    value: u8,
    needle_at: &mut N,
    equal: &mut E,
) -> i64
where
    N: FnMut(i64) -> u8,
    E: FnMut(u8, u8) -> bool,
{
    loop {
        if equal(needle_at(matched), value) {
            return matched + 1;
        }
        if matched == 0 {
            return 0;
        }
        matched = prefix[(matched - 1) as usize];
    }
}

fn byte_subslice_index_by<H, N, E>(
    n: i64,
    m: i64,
    reverse: bool,
    mut haystack: H,
    mut needle: N,
    mut equal: E,
) -> i64
where
    H: FnMut(i64) -> u8,
    N: FnMut(i64) -> u8,
    E: FnMut(u8, u8) -> bool,
{
    // Both lengths are sampled valid Go slice lengths. Guard in
    // descriptor coordinates before constructing the prefix table.
    if m == 0 {
        return if reverse { n } else { 0 };
    }
    if m > n {
        return -1;
    }

    // At most two legal starts cannot exceed 2*m comparisons. For
    // larger start counts, try an ordered probe before allocating the
    // prefix table. The first candidate is checked completely. On later
    // candidates, only deeper comparisons consume the fixed budget. If it expires partway
    // through an unresolved candidate, restart KMP in the same order;
    // no unverified earlier candidate can be skipped.
    let starts = n - m + 1;
    let mut budget = if starts <= 2 { None } else { Some(8usize) };
    let mut exhausted = false;
    'probe: for rank in 0..starts {
        let start = if reverse { starts - 1 - rank } else { rank };
        let mut matched = true;
        for j in 0..m {
            if rank > 0 && j > 0 {
                if let Some(remaining) = budget.as_mut() {
                    if *remaining == 0 {
                        exhausted = true;
                        break 'probe;
                    }
                    *remaining -= 1;
                }
            }
            if !equal(haystack(start + j), needle(j)) {
                matched = false;
                break;
            }
        }
        if matched {
            return start;
        }
    }
    if !exhausted {
        return -1;
    }

    let mut needle_at = |i| needle(if reverse { m - 1 - i } else { i });
    let mut prefix = vec![0i64; m as usize];
    let mut matched = 0;
    for i in 1..m {
        let value = needle_at(i);
        matched = byte_kmp_step(&prefix, matched, value, &mut needle_at, &mut equal);
        prefix[i as usize] = matched;
    }

    matched = 0;
    for i in 0..n {
        let value = haystack(if reverse { n - 1 - i } else { i });
        matched = byte_kmp_step(&prefix, matched, value, &mut needle_at, &mut equal);
        if matched == m {
            // The ending index of a reversed match is the original
            // starting index. Forward matches end m-1 bytes later.
            return if reverse { n - 1 - i } else { i + 1 - m };
        }
    }
    -1
}

pub(crate) fn byte_subslice_index(haystack: &Slice<u8>, needle: &Slice<u8>, reverse: bool) -> i64 {
    byte_subslice_index_by(
        haystack.len(),
        needle.len(),
        reverse,
        |i| haystack.get(i),
        |i| needle.get(i),
        |a, b| a == b,
    )
}
