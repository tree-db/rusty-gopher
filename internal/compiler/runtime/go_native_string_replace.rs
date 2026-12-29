// Byte replacements for the checked Go 1.26.3 linux/amd64 strings owner.
// This is the selected runtime.maxAlloc boundary for Builder.Grow.
const GO_MAX_ALLOC: u64 = 1 << 48;

const fn output_len(src: u64, old: u64, new: u64, count: u64) -> Option<usize> {
    let size = if new >= old {
        match (new - old).checked_mul(count) {
            Some(extra) => src.checked_add(extra),
            None => None,
        }
    } else {
        match (old - new).checked_mul(count) {
            Some(removed) => src.checked_sub(removed),
            None => None,
        }
    };
    match size {
        Some(n) if n <= GO_MAX_ALLOC && n <= isize::MAX as u64 => Some(n as usize),
        _ => None,
    }
}

// Exercise the arithmetic near the target allocation boundary without
// attempting to allocate large buffers.
const _: () = {
    assert!(matches!(output_len(10, 3, 1, 2), Some(6)));
    assert!(matches!(output_len(6, 3, 0, 2), Some(0)));
    assert!(matches!(
        output_len(GO_MAX_ALLOC - 2, 0, 1, 2),
        Some(281_474_976_710_656)
    ));
    assert!(output_len(GO_MAX_ALLOC - 2, 0, 1, 3).is_none());
    assert!(output_len(1, 0, 1, u64::MAX).is_none());
    assert!(output_len(0, 0, u64::MAX, 2).is_none());
};

pub(crate) fn replace(src: &[u8], old: &[u8], new: &[u8], limit: i64) -> Vec<u8> {
    if limit == 0 || old == new {
        return src.to_vec();
    }
    let max_count = usize::try_from(limit).unwrap_or(usize::MAX);
    let mut count = 0;
    let mut at = 0;
    if old.is_empty() {
        count = 1;
        while count < max_count && at < src.len() {
            at += crate::go_string_range::raw_rune_width(&src[at..]);
            count += 1;
        }
    } else {
        while count < max_count {
            let Some(offset) = byte_window_index(&src[at..], old) else {
                break;
            };
            at += offset + old.len();
            count += 1;
        }
    }
    if count == 0 {
        return src.to_vec();
    }

    let Some(size) = output_len(
        src.len() as u64,
        old.len() as u64,
        new.len() as u64,
        count as u64,
    ) else {
        let requested = (src.len() as i64).wrapping_add(
            (count as i64).wrapping_mul((new.len() as i64).wrapping_sub(old.len() as i64)),
        );
        if requested < 0 {
            panic!("strings.Builder.Grow: negative count");
        }
        if requested as u64 > GO_MAX_ALLOC {
            panic!("runtime error: makeslice: len out of range");
        }
        panic!("runtime error: growslice: len out of range");
    };
    let mut out = Vec::with_capacity(size);
    at = 0;
    if old.is_empty() {
        out.extend_from_slice(new);
        for _ in 1..count {
            let width = crate::go_string_range::raw_rune_width(&src[at..]);
            out.extend_from_slice(&src[at..at + width]);
            out.extend_from_slice(new);
            at += width;
        }
    } else {
        for _ in 0..count {
            let offset = byte_window_index(&src[at..], old).expect("counted nonoverlapping match");
            out.extend_from_slice(&src[at..at + offset]);
            out.extend_from_slice(new);
            at += offset + old.len();
        }
    }
    out.extend_from_slice(&src[at..]);
    out
}
