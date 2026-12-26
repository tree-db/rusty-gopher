// Go 1.26.3 strings.genSplit and explode, in the existing go_std byte
// string module. Reuse byte_window_index and shared immutable Str views.
// Preserve the visible logical capacity, including a clipped positive
// count leaving spare zero string slots that a Go reslice can observe.
// Stock makeslice uses the logical two-word Go string element size, not the
// Rust Str representation. Clip the requested split count before this check.
fn new_split_fields(slots: usize) -> Slice<Str> {
    assert!((slots as u128) * 16 <= (1u128 << 48), "runtime error: makeslice: len out of range");
    Slice::make(slots, None)
}

fn strings_split_limited<const AFTER: bool>(src: Str, sep: Str, count: i64) -> Slice<Str> {
    if count == 0 {
        return Slice::default();
    }
    let raw = src.bytes();
    let pat = sep.bytes();
    if pat.is_empty() {
        let runes = src.char_indices().count();
        let slots = if count < 0 { runes } else { runes.min(usize::try_from(count).unwrap_or(usize::MAX)) };
        let fields = new_split_fields(slots);
        if slots == 0 {
            return fields;
        }
        let mut start = 0usize;
        for i in 0..slots - 1 {
            let (_, size) = crate::go_string::raw_rune(&raw[start..]);
            let end = start + size;
            fields.set(i, src.view(Some(start), Some(end)));
            start = end;
        }
        fields.set(slots - 1, src.view(Some(start), None));
        return fields;
    }
    let mut start = 0usize;
    let slots = if count < 0 {
        let mut n = 1usize;
        while let Some(at) = byte_window_index(&raw[start..], pat) {
            start += at + pat.len();
            n += 1;
        }
        n
    } else {
        usize::try_from(count).unwrap_or(usize::MAX).min(raw.len() + 1)
    };
    let fields = new_split_fields(slots);
    let saved = if AFTER { pat.len() } else { 0 };
    start = 0;
    let mut n = 0usize;
    while n < slots - 1 {
        let Some(at) = byte_window_index(&raw[start..], pat) else { break };
        let end = start + at;
        fields.set(n, src.view(Some(start), Some(end + saved)));
        start = end + pat.len();
        n += 1;
    }
    fields.set(n, src.view(Some(start), None));
    fields.view(None, Some(n + 1), None)
}

pub(crate) fn strings_split_n(src: Str, sep: Str, n: i64) -> Slice<Str> {
    strings_split_limited::<false>(src, sep, n)
}

pub(crate) fn strings_split_after_n(src: Str, sep: Str, n: i64) -> Slice<Str> {
    strings_split_limited::<true>(src, sep, n)
}
