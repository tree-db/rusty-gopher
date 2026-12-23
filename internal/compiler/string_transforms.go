package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
)

type stringTransform uint8

const (
	stringReplace stringTransform = 1 << iota
	stringUpper
	stringReplaceAll
)

const stringTransformFeature = "stock string Replace, ReplaceAll, or ToUpper"

func (c *Compiler) stringTransformCall(p *Package, n *ast.CallExpr) stringTransform {
	if !c.stockStringByte || n.Ellipsis.IsValid() {
		return 0
	}
	f := c.standardImportedFunc(p, n)
	if f == nil || f.Pkg().Path() != "strings" || f.Pkg().Scope().Lookup(f.Name()) != f {
		return 0
	}
	var op stringTransform
	var parameters []*types.Basic
	str := types.Typ[types.String]
	switch f.Name() {
	case "Replace":
		op, parameters = stringReplace, []*types.Basic{str, str, str, types.Typ[types.Int]}
	case "ReplaceAll":
		op, parameters = stringReplaceAll, []*types.Basic{str, str, str}
	case "ToUpper":
		op, parameters = stringUpper, []*types.Basic{str}
	default:
		return 0
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 || len(n.Args) != len(parameters) ||
		sig.Params().Len() != len(parameters) || sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), str) {
		return 0
	}
	for i, t := range parameters {
		if !types.Identical(sig.Params().At(i).Type(), t) {
			return 0
		}
	}
	return op
}

func (c *Compiler) collectStringTransformCalls() {
	if !c.stockStringByte || c.pkgs["strings"] != nil {
		return
	}
	c.stringTransformCalls = map[*ast.CallExpr]stringTransform{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest != "" || c.testOnly[p.ImportPath] {
			continue
		}
		for _, f := range p.Files {
			if !c.closedPrintlnProductionFile(f) {
				continue
			}
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Name.Name == "init" {
					continue
				}
				obj, ok := p.Info.Defs[fn.Name].(*types.Func)
				if !ok {
					continue
				}
				sig := obj.Type().(*types.Signature)
				if sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 {
					continue
				}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if _, nested := n.(*ast.FuncLit); nested {
						return false
					}
					if call, ok := n.(*ast.CallExpr); ok {
						if op := c.stringTransformCall(p, call); op != 0 {
							c.stringTransformCalls[call] = op
						}
					}
					return true
				})
			}
		}
	}
}

func (e Emitter) emitStringTransform(n *ast.CallExpr, op stringTransform) string {
	if !e.production() || e.genericName != "" || e.example {
		e.reject(n, stringTransformFeature+" requires ordinary production code")
	}
	return e.renderStringTransform(n, op)
}

// Both the selected original Example and ordinary production call the same
// byte runtime. ReplaceAll is exactly stock Replace with a fixed -1 limit.
func (e Emitter) renderStringTransform(n *ast.CallExpr, op stringTransform) string {
	e.checkSiblingTrapOrder(n.Args, stringTransformFeature+" operands mix calls with potentially trapping operands")
	e.c.usesStd, e.c.usesSlice = true, true
	e.c.stringTransforms |= op
	str := types.Typ[types.String]
	if op == stringUpper {
		return "crate::go_std::strings_to_upper(" + e.eval(n.Args[0], str) + ")"
	}
	source := e.eval(n.Args[0], str)
	old := e.eval(n.Args[1], str)
	newText := e.eval(n.Args[2], str)
	limit := "-1i64"
	if op == stringReplace {
		limit = e.eval(n.Args[3], types.Typ[types.Int])
	}
	return "{ let _g_sr_source = " + source + "; let _g_sr_old = " + old + "; let _g_sr_new = " + newText +
		"; let _g_sr_limit = " + limit + "; crate::go_std::strings_replace(_g_sr_source, _g_sr_old, _g_sr_new, _g_sr_limit) }"
}

// Admit only the imported, typed standard primitive without a callback.
// This helper is also called by the named reachability preflight, before
// closedPackageInit is published.
func (c *Compiler) closedStockReplaceAllCall(p *Package, n *ast.CallExpr) bool {
	return c.namedStockTestMode && c.exactStockReplaceAllCall(p, n)
}

func (c *Compiler) exactStockReplaceAllCall(p *Package, n *ast.CallExpr) bool {
	if !c.stockStringByte || len(n.Args) != 3 || n.Ellipsis.IsValid() {
		return false
	}
	fn := c.standardImportedFunc(p, n)
	if fn == nil || fn.Pkg().Path() != "strings" || fn.Name() != "ReplaceAll" ||
		fn.Pkg().Scope().Lookup(fn.Name()) != fn {
		return false
	}
	sig := fn.Type().(*types.Signature)
	str := types.Typ[types.String]
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 3 || sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), str) {
		return false
	}
	for i := 0; i < 3; i++ {
		if !types.Identical(sig.Params().At(i).Type(), str) {
			return false
		}
	}
	return true
}

// For this caller, only an exact bounded constant Repeat may be folded.
// Its Go byte contents are known and both of its arguments are constants;
// nothing in the surrounding ReplaceAll operands is folded or reordered.
func (e Emitter) wallReplaceAllNeedle(x ast.Expr) (string, bool) {
	n, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || n.Ellipsis.IsValid() || len(n.Args) != 2 {
		return "", false
	}
	fn := e.c.standardImportedFunc(e.p, n)
	if fn == nil || fn.Pkg().Path() != "strings" || fn.Name() != "Repeat" ||
		fn.Pkg().Scope().Lookup("Repeat") != fn {
		return "", false
	}
	sig := fn.Type().(*types.Signature)
	str, integer := types.Typ[types.String], types.Typ[types.Int]
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		!sameWallStockTuple(sig.Params(), []types.Type{str, integer}) ||
		!sameWallStockTuple(sig.Results(), []types.Type{str}) {
		return "", false
	}
	value := e.p.Info.Types[ast.Unparen(n.Args[0])].Value
	times := e.p.Info.Types[ast.Unparen(n.Args[1])].Value
	if value == nil || value.Kind() != constant.String || times == nil || times.Kind() != constant.Int {
		return "", false
	}
	count, ok := constant.Int64Val(times)
	if !ok || count < 0 || count > 4096 {
		return "", false
	}
	text := constant.StringVal(value)
	if count > 0 && int64(len(text)) > 16384/count {
		return "", false
	}
	return strings.Repeat(text, int(count)), true
}

func (e Emitter) emitClosedStockReplaceAll(n *ast.CallExpr) string {
	original := e.c.closedStockTestOnly() && e.c.closedStockReplaceAllCall(e.p, n)
	var needle string
	if !original {
		if e.c.wallStockFlow == nil || !e.test || !e.c.testOnly[e.p.ImportPath] || !e.c.exactStockReplaceAllCall(e.p, n) {
			return ""
		}
		var ok bool
		needle, ok = e.wallReplaceAllNeedle(n.Args[1])
		if !ok {
			return ""
		}
	}
	e.checkSiblingTrapOrder(n.Args, "stock strings.ReplaceAll operands mix calls with potentially trapping operands")
	e.c.stringTransforms |= stringReplace
	e.c.usesStd, e.c.usesSlice = true, true
	str := types.Typ[types.String]
	source := e.eval(n.Args[0], str)
	old := ""
	if original {
		old = e.eval(n.Args[1], str)
	} else {
		old = "crate::go_string::Str::new(" + e.c.sourceByteLiteral(needle) + ")"
	}
	return "{ let _g_sr_source = " + source + "; let _g_sr_old = " + old +
		"; let _g_sr_new = " + e.eval(n.Args[2], str) + "; crate::go_std::strings_replace(_g_sr_source, _g_sr_old, _g_sr_new, -1i64) }"
}

func (c *Compiler) emitStringTransforms(features []string) []string {
	if c.stringTransforms == 0 {
		return features
	}
	cmd := exec.Command("go", "env", "-json", "GOROOT", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "GOEXPERIMENT", "GOFLAGS")
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	raw, err := cmd.Output()
	var env map[string]string
	if err != nil || json.Unmarshal(raw, &env) != nil || env["GOVERSION"] != "go1.26.3" || env["GOOS"] != "linux" || env["GOARCH"] != "amd64" || env["GOAMD64"] != "v1" || env["GOEXPERIMENT"] != "" || env["GOFLAGS"] != "" || runtime.Version() != "go1.26.3" {
		fail("string-transform-profile", "requires stock Go 1.26.3 linux/amd64 v1 for translation and compiler construction")
	}
	paths := []struct{ name, sha string }{{"strings/strings.go", "ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"}}
	if c.stringTransforms&(stringReplace|stringReplaceAll) != 0 {
		paths = append(paths,
			struct{ name, sha string }{"strings/builder.go", "02370c56ffbd50bbe8e8ab02f8cc0a0ecf934f02981aeb9a85b025daffdb428b"},
			struct{ name, sha string }{"internal/stringslite/strings.go", "764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"},
			struct{ name, sha string }{"unicode/utf8/utf8.go", "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
			struct{ name, sha string }{"runtime/malloc.go", "67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f"},
			struct{ name, sha string }{"runtime/slice.go", "90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0"})
	}
	if c.stringTransforms&stringUpper != 0 {
		paths = append(paths, struct{ name, sha string }{"unicode/letter.go", "b35a6d259313cef88d07e9e4027b8bd72c60ae140418f5be2c41a2ecea6074fe"},
			struct{ name, sha string }{"unicode/tables.go", "6a88d48746c4b2c471cc04ae40559694b734770212e6f5ea5f1962adb0c0bdb1"})
	}
	profile := map[string]string{"go_profile": "go1.26.3-linux-amd64-v1"}
	for _, f := range paths {
		data, err := os.ReadFile(filepath.Join(env["GOROOT"], "src", f.name))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != f.sha {
			fail("string-transform-profile", "toolchain source differs: "+f.name)
		}
		profile[f.name] = f.sha
	}
	if c.stringTransforms&stringReplace != 0 {
		features = append(features, quote("strings.Replace (raw bytes; empty old at Go rune boundaries)"))
	}
	if c.stringTransforms&stringReplaceAll != 0 {
		features = append(features, quote("strings.ReplaceAll (raw bytes; empty old at Go rune boundaries)"))
	}
	if c.stringTransforms&(stringReplace|stringReplaceAll) != 0 {
		c.appendByteWindowIndex()
		c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], stringReplaceRuntime...)
	}
	if c.stringTransforms&stringUpper != 0 {
		features = append(features, quote("strings.ToUpper (Go simple Unicode casing)"))
		table, _ := goSimpleCaseTable("GO_SIMPLE_UPPER", unicode.ToUpper)
		c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], stringUpperRuntime+table...)
		profile["unicode_version"] = unicode.Version
	}
	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		fail("string-transform-profile", err.Error())
	}
	c.files["go2rust-string-transforms.json"] = append(data, '\n')
	c.emitGo1263Licenses()
	return features
}

const stringReplaceRuntime = `
// Compatible with Go 1.26.3 strings.Replace. See LICENSE-Go.
// Builder.Grow starts with an empty byte buffer. On the pinned linux/amd64
// Go profile, MakeNoZero rejects any positive size above runtime.maxAlloc.
const GO_STRING_REPLACE_MAX: u64 = 1u64 << 48;

const fn strings_replace_output_len(source: u64, old: u64, new: u64, count: u64) -> Option<u64> {
    let size = if new >= old {
        match (new - old).checked_mul(count) {
            Some(extra) => source.checked_add(extra),
            None => None,
        }
    } else {
        match (old - new).checked_mul(count) {
            Some(removed) => source.checked_sub(removed),
            None => None,
        }
    };
    match size {
        Some(n) if n <= GO_STRING_REPLACE_MAX => Some(n),
        _ => None,
    }
}

// These pure boundary controls allocate nothing in any generated build.
const _: () = {
    assert!(matches!(strings_replace_output_len(10, 3, 1, 2), Some(6)));
    assert!(matches!(strings_replace_output_len(6, 3, 0, 2), Some(0)));
    assert!(matches!(strings_replace_output_len(GO_STRING_REPLACE_MAX - 2, 0, 1, 2),
        Some(GO_STRING_REPLACE_MAX)));
    assert!(strings_replace_output_len(GO_STRING_REPLACE_MAX - 2, 0, 1, 3).is_none());
    assert!(strings_replace_output_len(1, 0, 1, u64::MAX).is_none());
    assert!(strings_replace_output_len(0, 0, u64::MAX, 2).is_none());
};

pub fn strings_replace(src: Str, old: Str, new: Str, limit: i64) -> Str {
    let raw = src.bytes();
    let from = old.bytes();
    let to = new.bytes();
    if limit == 0 || from == to { return src; }
    let max_count = usize::try_from(limit).unwrap_or(usize::MAX);
    let mut count = 0;
    let mut at = 0;
    if from.is_empty() {
        count = 1; // The initial boundary, including for an empty source.
        while count < max_count && at < raw.len() {
            let (_, width) = crate::go_string::raw_rune(&raw[at..]);
            at += width;
            count += 1;
        }
    } else {
        while count < max_count {
            let Some(rel) = byte_window_index(&raw[at..], from) else { break; };
            at += rel + from.len();
            count += 1;
        }
    }
    if count == 0 { return src; }

    let Some(size) = strings_replace_output_len(raw.len() as u64, from.len() as u64,
        to.len() as u64, count as u64) else {
        let requested = (raw.len() as i64).wrapping_add((count as i64)
            .wrapping_mul((to.len() as i64).wrapping_sub(from.len() as i64)));
        if requested < 0 {
            panic!("strings.Builder.Grow: negative count");
        }
        if requested as u64 > GO_STRING_REPLACE_MAX {
            panic!("runtime error: makeslice: len out of range");
        }
        // If stock int arithmetic wrapped to an in-range count, refuse the
        // oversized eventual result without attempting intermediate allocation.
        panic!("runtime error: growslice: len out of range");
    };
    let mut out = Vec::with_capacity(usize::try_from(size).expect("Go string size fits the target profile"));
    at = 0;
    if from.is_empty() {
        out.extend_from_slice(to);
        for _ in 1..count {
            let (_, width) = crate::go_string::raw_rune(&raw[at..]);
            out.extend_from_slice(&raw[at..at + width]);
            out.extend_from_slice(to);
            at += width;
        }
    } else {
        for _ in 0..count {
            let rel = byte_window_index(&raw[at..], from).expect("counted non-overlapping match");
            out.extend_from_slice(&raw[at..at + rel]);
            out.extend_from_slice(to);
            at += rel + from.len();
        }
    }
    out.extend_from_slice(&raw[at..]);
    Str::from_vec(out)
}
`

const stringUpperRuntime = `
// Upper-case mapping derived from Go 1.26.3 unicode.CaseRanges. See LICENSE-Go.
fn simple_go_upper(rune: i32) -> i32 {
    if rune < 128 {
        return if (97..=122).contains(&rune) { rune - 32 } else { rune };
    }
    let i = GO_SIMPLE_UPPER.partition_point(|&(_, hi, _)| hi < rune);
    if let Some(&(lo, _, delta)) = GO_SIMPLE_UPPER.get(i) {
        if lo <= rune { return rune + delta; }
    }
    rune
}
pub fn strings_to_upper(input: Str) -> Str {
    let raw = input.bytes();
    if raw.is_ascii() {
        if !raw.iter().any(u8::is_ascii_lowercase) { return input; }
        let mut out = raw.to_vec();
        out.make_ascii_uppercase();
        return Str::from_vec(out);
    }
    let mut at = 0;
    let mut output: Option<Vec<u8>> = None;
    while at < raw.len() {
        let (rune, width) = crate::go_string::raw_rune(&raw[at..]);
        let mapped = simple_go_upper(rune);
        if mapped != rune || (rune == 0xfffd && width == 1) {
            let out = output.get_or_insert_with(|| {
                let mut bytes = Vec::with_capacity(raw.len().saturating_add(4));
                bytes.extend_from_slice(&raw[..at]);
                bytes
            });
            let ch = char::from_u32(mapped as u32).expect("Go upper-case table contains a Unicode scalar");
            out.extend_from_slice(ch.encode_utf8(&mut [0; 4]).as_bytes());
        } else if let Some(out) = &mut output {
            out.extend_from_slice(&raw[at..at + width]);
        }
        at += width;
    }
    match output { Some(v) => Str::from_vec(v), None => input }
}
`
