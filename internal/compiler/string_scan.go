package compiler

import "strconv"

// These adapters inspect the Go byte string directly. In particular, the
// IndexAny and Fields rune scans use Str's one-invalid-byte RuneError iterator.
type stringScans uint8

const (
	stringFields stringScans = 1 << iota
	stringIndex
	stringIndexAny
	stringUnicodeIsSpace
	stringRuneCount
)

func (c *Compiler) addStringScans(features []string) []string {
	for _, a := range []struct {
		use     stringScans
		name    string
		runtime string
	}{
		{stringFields, "strings.Fields", stringFieldsRuntime},
		{stringIndex, "strings.Index", stringIndexRuntime},
		{stringIndexAny, "strings.IndexAny", stringIndexAnyRuntime},
		{stringUnicodeIsSpace, "unicode.IsSpace", unicodeIsSpaceRuntime},
		{stringRuneCount, "unicode/utf8.RuneCountInString", stringRuneCountRuntime},
	} {
		if c.stringScans&a.use != 0 {
			features = append(features, strconv.Quote(a.name))
			c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(a.runtime)...)
		}
	}
	return features
}

const goWhiteSpaceRune = `matches!(c, 0x09..=0x0d | 0x20 | 0x85 | 0xa0 | 0x1680 | 0x2000..=0x200a
            | 0x2028 | 0x2029 | 0x202f | 0x205f | 0x3000)`

const unicodeIsSpaceRuntime = `
pub fn unicode_is_space(c: i32) -> bool {
    ` + goWhiteSpaceRune + `
}
`

const stringFieldsRuntime = `
pub fn strings_fields(src: Str) -> Slice<Str> {
    fn space(c: i32) -> bool {
        ` + goWhiteSpaceRune + `
    }
    fn split<I: Iterator<Item=(usize,i32)>>(
        bytes: &[u8],
        scan: impl Fn() -> I,
    ) -> Slice<Str> {
        let mut in_field = false;
        let count = scan().filter(|&(_,rune)| {
            let next = !space(rune);
            let starts = !in_field && next;
            in_field = next;
            starts
        }).count();
        let mut fields = Vec::with_capacity(count);
        let mut start = None;
        for (i,rune) in scan().chain(std::iter::once((bytes.len(), 0x20))) {
            if space(rune) {
                if let Some(lo) = start.take() {
                    fields.push(Str::new(&bytes[lo..i]));
                }
            } else if start.is_none() {
                start = Some(i);
            }
        }
        Slice::literal(fields)
    }
    let bytes=src.bytes();
    // Two borrowed passes size the single output vector exactly. No copy of
    // the source or separate table of field spans is needed.
    if bytes.is_ascii() {
        split(bytes, || bytes.iter().copied().map(i32::from).enumerate())
    } else {
        split(bytes, || src.char_indices())
    }
}
`

const stringIndexRuntime = `
pub fn strings_index(src: Str, needle: Str) -> i64 {
    let bytes=src.bytes();
    let pattern=needle.bytes();
    match pattern {
        [] => 0,
        [b] => bytes.iter().position(|x| x==b).map_or(-1, |i| i as i64),
        _ if bytes.len()>=514 => strings_index_sparse_then_long(bytes, pattern).map_or(-1, |i| i as i64),
        _ => bytes.windows(pattern.len()).position(|window| window==pattern)
            .map_or(-1, |i| i as i64),
    }
}

// Keep the general long matcher as a separate, unchanged hot loop.
// The sparse prefix pays for itself only after four full lead-free blocks.
#[inline(always)]
fn strings_index_sparse_then_long(bytes: &[u8], pattern: &[u8]) -> Option<usize> {
    let lead = pattern[0];
    let count = bytes.len().checked_sub(pattern.len())? + 1;
    if count <= 512 || bytes[0] == lead {
        return strings_index_long::<true>(bytes, pattern);
    }
    let mut skipped = strings_index_skip_no_lead(&bytes[..count], lead);
    if skipped < 128 {
        // An isolated early lead can stop the bulk scan even when most of
        // the remaining subject is lead-free. Certify its whole candidate
        // block first, then try the fast skip once more after that block.
        let next = skipped + 32;
        let rest = &bytes[next..count]; // count > 512, skipped < 128
        if rest[..128].contains(&lead) {
            return strings_index_long::<true>(bytes, pattern);
        }
        let tail = pattern.len() - 1;
        if let Some(found) = strings_index_long::<false>(&bytes[skipped..next + tail], pattern) {
            return Some(skipped + found);
        }
        skipped = next + 128 + strings_index_skip_no_lead(&rest[128..], lead);
    }
    if skipped == count {
        return None;
    }
    // A rebased tail is not early in the original search. Keep its
    // word filter active even if the first probes collide.
    strings_index_long::<false>(&bytes[skipped..], pattern).map(|found| skipped + found)
}

// Skip only whole blocks that cannot contain the first byte. A nonzero
// mask is never interpreted as a byte index: subtraction can borrow a
// bit into a neighboring lane, but cannot hide the first zero lane.
#[inline(never)]
fn strings_index_skip_no_lead(bytes: &[u8], lead: u8) -> usize {
    #[inline(always)]
    fn hit(word: &[u8], repeated: u64) -> u64 {
        let x = u64::from_le_bytes(word.try_into().expect("eight scan bytes")) ^ repeated;
        x.wrapping_sub(0x0101010101010101) & !x & 0x8080808080808080
    }

    let repeated = u64::from_le_bytes([lead; 8]);
    let mut skipped = 0;
    for block in bytes.chunks_exact(32) {
        let any = hit(&block[..8], repeated)
            | hit(&block[8..16], repeated)
            | hit(&block[16..24], repeated)
            | hit(&block[24..], repeated);
        if any != 0 {
            break;
        }
        skipped += 32;
    }
    skipped
}

#[inline(never)]
fn strings_index_long<const ALLOW_EARLY_DENSE: bool>(bytes: &[u8], pattern: &[u8]) -> Option<usize> {
    const PREFIX: usize = 16;
    let count = bytes.len().checked_sub(pattern.len())?+1;
    let prefix = if ALLOW_EARLY_DENSE { PREFIX } else { 0 };
    if ALLOW_EARLY_DENSE {
        let mut windows = bytes.windows(pattern.len());
        if count<=512 {return windows.position(|w| w==pattern);}
        if let Some(found) = windows.take(PREFIX).position(|w| w==pattern) {
            return Some(found);
        }
    }
    let tail = pattern.len() - 1;
    let center = pattern.len() / 2;
    let mut false_hits = 0;
    let mut i = prefix;
    let words = u64::from_le_bytes([pattern[0]; 8]);
    let centers = u64::from_le_bytes([pattern[center]; 8]);
    let ends = u64::from_le_bytes([pattern[tail]; 8]);
    // Set the high bit of each byte lane that is exactly zero. Masking
    // the input high bit prevents carries crossing byte boundaries.
    #[inline(always)]
    fn zero_lanes(x: u64) -> u64 {
        const LOW: u64 = 0x7f7f7f7f7f7f7f7f;
        !(x | ((x & LOW) + LOW)) & !LOW
    }
    #[inline(always)]
    fn word(chunk: &[u8]) -> u64 {
        u64::from_le_bytes(chunk.try_into().expect("eight scan bytes"))
    }
    let first_blocks = bytes[prefix..count].chunks_exact(8);
    let mid_blocks = bytes[prefix + center..count + center].chunks_exact(8);
    let last_blocks = bytes[prefix + tail..].chunks_exact(8);
    for ((first, mid), last) in first_blocks.zip(mid_blocks).zip(last_blocks) {
        let mut mask = zero_lanes(word(first) ^ words);
        if mask != 0 {
            mask &= zero_lanes(word(mid) ^ centers) & zero_lanes(word(last) ^ ends);
            while mask != 0 {
                let pos = i + (mask.trailing_zeros() as usize / 8);
                if bytes[pos..].starts_with(pattern) { return Some(pos); }
                if ALLOW_EARLY_DENSE {
                    false_hits += 1;
                    if false_hits == 8 && pos < PREFIX + 64 {
                        return bytes[pos + 1..].windows(pattern.len()).position(|w| w == pattern)
                            .map(|k| pos + 1 + k);
                    }
                }
                mask &= mask - 1;
            }
        }
        i += 8;
    }
    for pos in i..count {
        if bytes[pos] == pattern[0] && bytes[pos + center] == pattern[center]
            && bytes[pos + tail] == pattern[tail] && bytes[pos..].starts_with(pattern) {
            return Some(pos);
        }
    }
    None
}
`

const stringIndexAnyRuntime = `
pub fn strings_index_any(src: Str, chars: Str) -> i64 {
    let wanted=chars.bytes();
    if wanted.is_empty() {return -1;}
    let bytes=src.bytes();
    if wanted.is_ascii() {
        // ASCII characters cannot occur inside the encoding of another rune.
        let mut set=0u128;
        for &b in wanted {set|=1u128<<b;}
        return bytes.iter().position(|&b|b<128 && ((set>>b)&1)!=0)
            .map_or(-1, |i|i as i64);
    }
    src.char_indices().find(|&(_,rune)| chars.char_indices().any(|(_,r)|r==rune))
        .map_or(-1, |(i,_)|i as i64)
}
`

const stringRuneCountRuntime = `
pub fn string_rune_count(src: Str) -> i64 {
    if src.bytes().is_ascii() { src.len() as i64 }
    else { src.char_indices().count() as i64 }
}
`
