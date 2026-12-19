package compiler

import (
	"fmt"
	"strings"
	"unicode"
)

// Generate simple, single-code-point mappings from the compiler's Go
// Unicode tables. Rust's char::to_lowercase may expand one rune into
// several scalars; strings.ToLower uses Go's simple unicode.ToLower.
func goSimpleLowerTable() (string, int) {
	return goSimpleCaseTable("GO_SIMPLE_LOWER", unicode.ToLower)
}

func goSimpleCaseTable(name string, mapping func(rune) rune) (string, int) {
	type run struct{ lo, hi, delta rune }
	var ranges []run
	for _, r := range unicode.CaseRanges {
		for u := rune(r.Lo); u <= rune(r.Hi); u++ {
			v := mapping(u)
			if u == v {
				continue
			}
			if n := len(ranges); n != 0 && ranges[n-1].hi+1 == u && ranges[n-1].delta == v-u {
				ranges[n-1].hi = u
			} else {
				ranges = append(ranges, run{u, u, v - u})
			}
		}
	}
	var out strings.Builder
	fmt.Fprintf(&out, "const %s: &[(i32,i32,i32)] = &[\n", name)
	for _, r := range ranges {
		fmt.Fprintf(&out, "(%d,%d,%d),\n", r.lo, r.hi, r.delta)
	}
	out.WriteString("];\n")
	return out.String(), len(ranges)
}

func (c *Compiler) emitUnicodeLower() {
	data, count := goSimpleLowerTable()
	c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(data)...)
	c.files["go2rust-unicode-lower.json"] = []byte(fmt.Sprintf(
		"{\"unicode_version\":%q,\"mapping\":\"Go simple unicode.ToLower\",\"ranges\":%d}\n",
		unicode.Version, count))
}

const simpleGoLowerRuntime = `
fn simple_go_lower(rune: i32) -> i32 {
    if rune < 128 {
        if (65..=90).contains(&rune) { return rune + 32; }
        return rune;
    }
    let ix = GO_SIMPLE_LOWER.partition_point(|&(_, hi, _)| hi < rune);
    if let Some(&(lo, _, delta)) = GO_SIMPLE_LOWER.get(ix) {
        if lo <= rune { return rune + delta; }
    }
    rune
}
`

const stringLowerRuntime = simpleGoLowerRuntime + `pub fn strings_to_lower(input: Str) -> Str {
    let raw = input.bytes();
    let mut first = None;
    let mut ascii = true;
    for (i, &b) in raw.iter().enumerate() {
        if !b.is_ascii() { ascii = false; break; }
        if first.is_none() && b.is_ascii_uppercase() { first = Some(i); }
    }
    if ascii {
        let Some(i) = first else { return input; };
        let mut bytes = raw.to_vec();
        bytes[i..].make_ascii_lowercase();
        return Str::from_vec(bytes);
    }
    let mut at = first.unwrap_or_else(|| raw.iter().position(|b| !b.is_ascii()).unwrap());
    let mut output: Option<Vec<u8>> = None;
    while at < raw.len() {
        let (rune, width) = crate::go_string::raw_rune(&raw[at..]);
        let mapped = simple_go_lower(rune);
        // A genuine encoded U+FFFD is unchanged. On malformed input Go's
        // range emits RuneError for each consumed invalid byte (width 1).
        if mapped != rune || (rune == 0xfffd && width == 1) {
            let out = output.get_or_insert_with(|| {
                let mut bytes = Vec::with_capacity(raw.len().saturating_add(4));
                bytes.extend_from_slice(&raw[..at]);
                bytes
            });
            let ch = char::from_u32(mapped as u32).expect("Go lower case table contains a Unicode scalar");
            out.extend_from_slice(ch.encode_utf8(&mut [0; 4]).as_bytes());
        } else if let Some(out) = &mut output {
            out.extend_from_slice(&raw[at..at + width]);
        }
        at += width;
    }
    match output { Some(v) => Str::from_vec(v), None => input }
}
`
