package main

import (
	"go/ast"
	"go/types"
	"strings"
)

type byteEdits uint8

const (
	byteReplaceAll byteEdits = 1 << iota
	byteTrimSuffix
)

// Resolve the actual imported standard function, not the selector spelling.
func (c *Compiler) standardBytesFunc(p *Package, n *ast.CallExpr) *types.Func {
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	info := p.Info
	pkg, ok := info.ObjectOf(id).(*types.PkgName)
	if !ok || pkg.Imported().Path() != "bytes" || c.pkgs["bytes"] != nil {
		return nil
	}
	f, ok := info.ObjectOf(sel.Sel).(*types.Func)
	if !ok || f.Pkg() != pkg.Imported() {
		return nil
	}
	return f
}

// These newly admitted calls evaluate byte operands before entering the
// adapter. An unsequenced trap must not jump ahead of a sibling Go call.
func (c *Compiler) checkedByteAdapter(p *Package, n *ast.CallExpr) bool {
	if f := c.standardBytesFunc(p, n); f != nil {
		switch f.Name() {
		case "Index", "HasSuffix", "TrimSuffix", "ReplaceAll":
			return true
		}
	}
	return false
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
	case "ReplaceAll":
		if e.c.heapClasses == "" {
			e.reject(n, "bytes.ReplaceAll requires the pinned append heap profile")
		}
		e.c.byteEdits |= byteReplaceAll
		adapter = "replace_all_bytes"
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
		if i == 0 && f.Name() == "TrimSuffix" {
			args[i] = e.eval(a, want)
		} else {
			args[i] = e.evalReadOnlySlice(a, want)
		}
	}
	return "crate::go_std::" + adapter + "(" + strings.Join(args, ", ") + ")", true
}

func (c *Compiler) appendByteEdits() {
	if c.byteEdits == 0 {
		return
	}
	var features []string
	const std = "src/go_std.rs"
	if c.byteEdits&byteReplaceAll != 0 {
		features = append(features, quote("bytes.ReplaceAll (pinned Go heap profile)"))
		c.files[std] = append(c.files[std], []byte(replaceAllBytesRuntime)...)
	}
	if c.byteEdits&byteTrimSuffix != 0 {
		features = append(features, quote("bytes.TrimSuffix"))
		c.files[std] = append(c.files[std], []byte(trimSuffixBytesRuntime)...)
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
