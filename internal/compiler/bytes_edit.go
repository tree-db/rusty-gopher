package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

type byteEdits uint8

const (
	byteReplaceAll byteEdits = 1 << iota
	byteTrimSuffix
	byteReplace
	byteSplit
	byteJoin
	byteTrimSpace
	byteTrimRightFunc
	byteTrimLeft
)

func (c *Compiler) standardBytesFunc(p *Package, n *ast.CallExpr) *types.Func {
	if f := c.standardImportedFunc(p, n); f != nil && f.Pkg().Path() == "bytes" {
		return f
	}
	return nil
}

// Only exact standard-library calls use the byte helpers. In particular, the
// first TrimSuffix argument may escape in its result, unlike ReplaceAll's
// read-only inputs and TrimSuffix's comparison argument.
func (e Emitter) byteEditCall(n *ast.CallExpr) (string, bool) {
	f := e.c.standardBytesFunc(e.p, n)
	if f == nil {
		return "", false
	}
	var adapter string
	switch f.Name() {
	case "Count":
		return e.emitByteCountOne(n), true
	case "ReplaceAll":
		if e.c.heapClasses == "" {
			e.reject(n, "bytes.ReplaceAll requires the pinned append heap profile")
		}
		e.c.byteEdits |= byteReplaceAll
		adapter = "replace_all_bytes"
	case "Replace", "Join":
		if e.c.heapClasses == "" {
			e.reject(n, "bytes."+f.Name()+" requires the pinned append heap profile")
		}
		if f.Name() == "Replace" {
			e.c.byteEdits |= byteReplace
			adapter = "replace_bytes"
		} else {
			e.c.byteEdits |= byteJoin
			adapter = "join_bytes"
		}
	case "Split":
		e.c.byteEdits |= byteSplit
		adapter = "split_bytes"
	case "TrimSpace":
		e.c.byteEdits |= byteTrimSpace
		adapter = "trim_space_bytes"
	case "TrimRightFunc", "TrimLeft":
		return e.emitNativeByteTrim(n, f), true
	case "TrimSuffix":
		e.c.byteEdits |= byteTrimSuffix
		adapter = "trim_suffix_bytes"
	default:
		return "", false
	}
	e.c.usesStd, e.c.usesSlice = true, true
	sig := f.Type().(*types.Signature)
	if n.Ellipsis.IsValid() || len(n.Args) != sig.Params().Len() {
		e.reject(n, "byte transformation requires ordinary positional arguments")
	}
	args := make([]string, len(n.Args))
	for i, a := range n.Args {
		want := sig.Params().At(i).Type()
		if i == 0 && (f.Name() == "TrimSuffix" || f.Name() == "Split" || f.Name() == "TrimSpace" || f.Name() == "Join") || !goBytes(want) {
			args[i] = e.eval(a, want)
		} else {
			args[i] = e.evalReadOnlySlice(a, want)
		}
	}
	return "crate::go_std::" + adapter + "(" + strings.Join(args, ", ") + ")", true
}

func (c *Compiler) appendByteEdits() {
	if c.byteEdits == 0 && !c.usesByteCountOne {
		return
	}
	var features []string
	const std = "src/go_std.rs"
	if c.usesByteCountOne {
		features = append(features, quote("bytes.Count (single-byte literal)"))
		c.files[std] = append(c.files[std], []byte(byteCountOneRuntime)...)
	}
	if c.byteEdits&byteReplaceAll != 0 {
		features = append(features, quote("bytes.ReplaceAll (pinned Go heap profile)"))
		c.files[std] = append(c.files[std], []byte(replaceAllBytesRuntime)...)
	}
	if c.byteEdits&byteTrimSuffix != 0 {
		features = append(features, quote("bytes.TrimSuffix"))
		c.files[std] = append(c.files[std], []byte(trimSuffixBytesRuntime)...)
	}
	if c.byteEdits&(byteReplace|byteSplit|byteTrimSpace) != 0 {
		c.files[std] = append(c.files[std], []byte(byteSeqRuneRuntime)...)
	}
	if c.byteEdits&(byteReplace|byteSplit) != 0 {
		c.appendByteWindowIndex()
	}
	for _, add := range []struct {
		use           byteEdits
		name, runtime string
	}{
		{byteReplace, "bytes.Replace (pinned Go heap profile)", replaceBytesRuntime},
		{byteSplit, "bytes.Split", splitBytesRuntime},
		{byteJoin, "bytes.Join (pinned Go heap profile)", joinBytesRuntime},
		{byteTrimSpace, "bytes.TrimSpace", trimSpaceBytesRuntime},
	} {
		if c.byteEdits&add.use != 0 {
			features = append(features, quote(add.name))
			c.files[std] = append(c.files[std], []byte(add.runtime)...)
		}
	}
	if c.byteEdits&byteTrimRightFunc != 0 {
		features = append(features, quote("bytes.TrimRightFunc (direct rune predicate over a live slice)"))
		c.files[std] = append(c.files[std], []byte(utf8SuffixRuntime+trimRightFuncBytesRuntime)...)
	}
	if c.byteEdits&byteTrimLeft != 0 {
		features = append(features, quote("bytes.TrimLeft (literal cutset and live slice)"))
		c.files[std] = append(c.files[std], []byte(trimLeftBytesRuntime)...)
	}
	const manifest = "go2rust-stdlib-adapters.json"
	stamp := c.files[manifest]
	c.files[manifest] = append(stamp[:len(stamp)-3], []byte(","+strings.Join(features, ",")+"]}\n")...)
}

const replaceAllBytesRuntime = `
pub fn replace_all_bytes(src: Slice<u8>, old: Slice<u8>, new: Slice<u8>) -> Slice<u8> {
    // Go's DecodeRune advances one byte for each malformed UTF-8 encoding.
    fn rune_width(bytes: &[u8]) -> usize {
        let width = match bytes[0] {
            0..=127 => return 1,
            194..=223 => 2,
            224..=239 => 3,
            240..=244 => 4,
            _ => return 1,
        };
        if bytes.get(..width).is_some_and(|b| std::str::from_utf8(b).is_ok()) {
            width
        } else {
            1
        }
    }
    let replaced = src.with_values(|s| old.with_values(|o| new.with_values(|r| {
        if o.is_empty() {
            let mut out = Vec::new();
            let mut pos = 0;
            out.extend_from_slice(r);
            while pos < s.len() {
                let end = pos + rune_width(&s[pos..]);
                out.extend_from_slice(&s[pos..end]);
                out.extend_from_slice(r);
                pos = end;
            }
            return Some(out);
        }
        let mut hit = s.windows(o.len()).position(|w| w == o)?;
        let mut out = Vec::new();
        let mut start = 0;
        loop {
            out.extend_from_slice(&s[start..hit]);
            out.extend_from_slice(r);
            start = hit + o.len();
            let Some(next) = s[start..].windows(o.len()).position(|w| w == o) else {
                break;
            };
            hit = start + next;
        }
        out.extend_from_slice(&s[start..]);
        Some(out)
    })));
    match replaced {
        // Go uses make for at least one match: cap equals len, even when
        // replacing everything with nothing makes a non-nil empty slice.
        Some(out) => Slice::literal(out),
        // With no match Go copies with append([]byte(nil), s...), retaining
        // nil for zero bytes and using its allocator size class otherwise.
        None => Slice::<u8>::default().append_slice(src, 1, false),
    }
}
`

const trimSuffixBytesRuntime = `
pub fn trim_suffix_bytes(src: Slice<u8>, suffix: Slice<u8>) -> Slice<u8> {
    let drop = src.with_values(|s| suffix.with_values(|x| if s.ends_with(x) {x.len()} else {0}));
    if drop == 0 {
        src
    } else {
        // Keep the original backing and capacity, even for an empty result.
        src.view(None, Some(src.len() as usize - drop), None)
    }
}
`

const byteSeqRuneRuntime = `
// Decode exactly one Go UTF-8 rune. An invalid sequence consumes one byte.
fn bytes_decode_unit(src: &[u8]) -> (i32, usize) {
    let width = match src[0] {
        b @ 0..=127 => return (i32::from(b), 1),
        194..=223 => 2,
        224..=239 => 3,
        240..=244 => 4,
        _ => 1,
    };
    if width > 1 {
        if let Some(unit) = src.get(..width).and_then(|v| std::str::from_utf8(v).ok()) {
            return (unit.chars().next().unwrap() as i32, width);
        }
    }
    (0xfffd, 1)
}
`

const replaceBytesRuntime = `
pub fn replace_bytes(src: Slice<u8>, old: Slice<u8>, new: Slice<u8>, limit: i64) -> Slice<u8> {
    if limit == 0 { return Slice::<u8>::default().append_slice(src, 1, false); }
    let mut left = if limit < 0 { usize::MAX } else { limit as usize };
    let replaced = src.with_values(|s| old.with_values(|o| new.with_values(|r| {
        if o.is_empty() {
            let mut out = Vec::new();
            let mut pos = 0;
            out.extend_from_slice(r);
            left -= 1;
            while pos < s.len() && left != 0 {
                let end = pos + bytes_decode_unit(&s[pos..]).1;
                out.extend_from_slice(&s[pos..end]);
                out.extend_from_slice(r);
                pos = end;
                left -= 1;
            }
            out.extend_from_slice(&s[pos..]);
            return Some(out);
        }
        let mut hit = byte_window_index(s, o)?;
        let mut out = Vec::new();
        let mut start = 0;
        loop {
            out.extend_from_slice(&s[start..hit]);
            out.extend_from_slice(r);
            start = hit + o.len();
            left -= 1;
            if left == 0 { break; }
            let Some(next) = byte_window_index(&s[start..], o) else { break; };
            hit = start + next;
        }
        out.extend_from_slice(&s[start..]);
        Some(out)
    })));
    match replaced {
        Some(out) => Slice::literal(out),
        None => Slice::<u8>::default().append_slice(src, 1, false),
    }
}
`

const splitBytesRuntime = `
pub fn split_bytes(src: Slice<u8>, sep: Slice<u8>) -> Slice<Slice<u8>> {
    src.with_values(|s| sep.with_values(|p| {
        let mut start = 0;
        let mut parts = Vec::new();
        if p.is_empty() {
            // Go makes len(src) slots for explode, even if multiple
            // bytes form one rune. The unused slots must be nil, and
            // the last slot retains its original capacity if reached.
            while start < s.len() {
                if parts.len() + 1 == s.len() {
                    parts.push(src.view(Some(start), None, None));
                    break;
                }
                let end = start + bytes_decode_unit(&s[start..]).1;
                parts.push(src.view(Some(start), Some(end), Some(end)));
                start = end;
            }
            let used = parts.len();
            parts.resize(s.len(), Slice::default());
            Slice::literal(parts).view(None, Some(used), None)
        } else {
            while let Some(match_at) = byte_window_index(&s[start..], p) {
                let end = start + match_at;
                parts.push(src.view(Some(start), Some(end), Some(end)));
                start = end + p.len();
            }
            parts.push(src.view(Some(start), None, None));
            Slice::literal(parts)
        }
    }))
}
`

const joinBytesRuntime = `
pub fn join_bytes(parts: Slice<Slice<u8>>, sep: Slice<u8>) -> Slice<u8> {
    parts.with_values(|rows| match rows {
        [] => Slice::literal(Vec::new()),
        [only] => Slice::<u8>::default().append_slice(only.clone(), 1, false),
        _ => sep.with_values(|p| {
            let gaps = rows.len() - 1;
            if !p.is_empty() && p.len() >= (i64::MAX as usize) / gaps {
                panic!("bytes: Join output length overflow");
            }
            let total = rows.iter().try_fold(p.len() * gaps, |n, r| {
                n.checked_add(r.len() as usize).filter(|&m| m <= i64::MAX as usize)
            }).expect("bytes: Join output length overflow");
            let mut out = Vec::with_capacity(total);
            for (i, row) in rows.iter().enumerate() {
                if i != 0 { out.extend_from_slice(p); }
                row.with_values(|r| out.extend_from_slice(r));
            }
            Slice::literal(out)
        }),
    })
}
`

const trimSpaceBytesRuntime = `
pub fn trim_space_bytes(src: Slice<u8>) -> Slice<u8> {
    let (lo,hi) = src.with_values(|s| {
        let mut pos = 0;
        let mut first = None;
        let mut last = 0;
        while pos < s.len() {
            let (c,w) = bytes_decode_unit(&s[pos..]);
            if !(` + goWhiteSpaceRune + `) {
                if first.is_none() { first = Some(pos); }
                last = pos + w;
            }
            pos += w;
        }
        (first,last)
    });
    match lo {
        Some(first) => src.view(Some(first), Some(hi), None),
        None => Slice::default(),
    }
}
`
