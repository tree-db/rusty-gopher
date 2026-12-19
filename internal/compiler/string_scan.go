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
        _ if bytes.len()>=514 => strings_index_long(bytes, pattern).map_or(-1, |i| i as i64),
        _ => bytes.windows(pattern.len()).position(|window| window==pattern)
            .map_or(-1, |i| i as i64),
    }
}

#[inline(never)]
fn strings_index_long(bytes: &[u8], pattern: &[u8]) -> Option<usize> {
    const PREFIX: usize = 16;
    let count = bytes.len().checked_sub(pattern.len())?+1;
    let mut windows = bytes.windows(pattern.len());
    if count<=512 {return windows.position(|w| w==pattern);}
    if let Some(found) = windows.take(PREFIX).position(|w| w==pattern) {
        return Some(found);
    }
    let tail = pattern.len()-1;
    let (first, last) = (pattern[0], pattern[tail]);
    let middle = &pattern[1..tail];
    let center_at = pattern.len()/2;
    let center = pattern[center_at];
    let mut false_hits = 0;
    for (i, (&a, &b)) in bytes[PREFIX..count].iter().zip(&bytes[PREFIX+tail..]).enumerate() {
        if a!=first || b!=last {continue;}
        let pos=i+PREFIX;
        if bytes[pos+center_at]!=center {continue;}
        if bytes[pos+1..].starts_with(middle) {return Some(pos);}
        false_hits+=1;
        if false_hits==8 && i<64 {
            // Both edge bytes recur densely here. Return to the original
            // exact scan rather than doing redundant prefilter work.
            return bytes[pos+1..].windows(pattern.len()).position(|w| w==pattern).map(|k| pos+1+k);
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
