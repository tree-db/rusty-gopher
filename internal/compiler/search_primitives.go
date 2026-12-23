package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
)

type searchPrimitives uint8

const (
	byteIndex searchPrimitives = 1 << iota
	byteHasSuffix
	stringSplitAfter
	stringTrimSpace
	stringSplit
	stringHasSuffix
	stringASCIIIndexRune
)

func (c *Compiler) addSearchPrimitives(features []string) []string {
	partition := stringSplitRuntime
	if c.usesPrivateStringSplit {
		partition = stringSplitWithPrivateRuntime
	} else if c.usesConstStringSplit {
		partition = stringSplitWithLiteralRuntime
	}
	for _, op := range []struct {
		use           searchPrimitives
		name, runtime string
	}{
		{byteIndex, "bytes.Index", bytesIndexRuntime},
		{byteHasSuffix, "bytes.HasSuffix", bytesHasSuffixRuntime},
		{stringSplitAfter, "strings.SplitAfter", stringSplitAfterRuntime},
		{stringTrimSpace, "strings.TrimSpace", stringTrimSpaceRuntime},
		{stringSplit, "strings.Split", partition},
		{stringHasSuffix, "strings.HasSuffix", stringHasSuffixRuntime},
		{stringASCIIIndexRune, asciiIndexRuneFeature, stringASCIIIndexRuneRuntime},
	} {
		if c.searchPrimitives&op.use != 0 {
			features = append(features, quote(op.name))
			c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(op.runtime)...)
		}
	}
	return features
}

// Go 1.26.3 strings.IndexRune first checks 0 <= r < utf8.RuneSelf
// and calls IndexByte. Admit that exact fold only, with a typed direct
// stock call and a compile-time rune; neither dynamic nor Unicode cases
// follow this byte-only rule.
func stockASCIIIndexRune(p *Package, call *ast.CallExpr, sel *ast.SelectorExpr, pkg *types.Package) (byte, bool) {
	if pkg.Path() != "strings" || len(call.Args) != 2 || call.Ellipsis.IsValid() || p.Info.Selections[sel] != nil {
		return 0, false
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return 0, false
	}
	imp, ok := p.Info.Uses[id].(*types.PkgName)
	if !ok || imp.Imported() != pkg {
		return 0, false
	}
	fn, ok := p.Info.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() != pkg || fn != pkg.Scope().Lookup("IndexRune") {
		return 0, false
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(sig.Params().At(1).Type(), types.Typ[types.Rune]) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
		return 0, false
	}
	val := p.Info.Types[call.Args[1]].Value
	if val == nil || val.Kind() != constant.Int {
		return 0, false
	}
	r, ok := constant.Int64Val(val)
	return byte(r), ok && r >= 0 && r < 128
}

const asciiIndexRuneFeature = "strings.IndexRune (constant ASCII)"

// Builtin guards depend on the typed graph, not on the order in which
// individual function bodies are emitted and select runtime helpers.
func (c *Compiler) collectASCIIIndexRuneGraph() {
	c.asciiIndexRuneGraph = false
	if !c.stockStringByte || c.pkgs["strings"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if c.asciiIndexRuneGraph {
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "IndexRune" {
					return true
				}
				id, ok := ast.Unparen(sel.X).(*ast.Ident)
				if !ok {
					return true
				}
				pkg, ok := p.Info.Uses[id].(*types.PkgName)
				if !ok {
					return true
				}
				_, c.asciiIndexRuneGraph = stockASCIIIndexRune(p, call, sel, pkg.Imported())
				return !c.asciiIndexRuneGraph
			})
			if c.asciiIndexRuneGraph {
				return
			}
		}
	}
}

func (c *Compiler) stockByteBuiltinGraph() string {
	if c.base64Graph() {
		return base64Feature
	}
	if c.asciiIndexRuneGraph {
		return asciiIndexRuneFeature
	}
	return ""
}

func (e Emitter) emitASCIIIndexRune(n *ast.CallExpr, sel *ast.SelectorExpr, pkg *types.Package) string {
	b, ok := stockASCIIIndexRune(e.p, n, sel, pkg)
	if !ok || !e.c.stockStringByte || e.c.pkgs["strings"] != nil {
		e.reject(n, "strings.IndexRune requires a direct stock call with a compile-time ASCII rune")
	}
	e.c.usesStd, e.c.usesSlice = true, true
	e.c.searchPrimitives |= stringASCIIIndexRune
	return "crate::go_std::strings_index_rune_ascii(" + e.eval(n.Args[0], types.Typ[types.String]) + ", " +
		strconv.FormatUint(uint64(b), 10) + "u8)"
}

const stringASCIIIndexRuneRuntime = `
pub fn strings_index_rune_ascii(src: Str, ascii: u8) -> i64 {
    src.bytes().iter().position(|&b| b == ascii).map_or(-1, |i| i as i64)
}
`

// Go's []byte(constant string) globals may be used only at an admitted
// read-only site. The general global-slice load and all writes stay blocked.
func (e Emitter) constantPrivateBytes(v *types.Var, s *ast.ValueSpec) bool {
	if !goBytes(v.Type()) || ast.IsExported(v.Name()) || len(s.Names) != 1 || len(s.Values) != 1 {
		return false
	}
	call, ok := ast.Unparen(s.Values[0]).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || !e.p.Info.Types[call.Fun].IsType() || !goBytes(e.p.Info.TypeOf(call)) {
		return false
	}
	value := e.p.Info.Types[call.Args[0]].Value
	return value != nil && value.Kind() == constant.String
}

func (e Emitter) privateBytesRead(x ast.Expr) *types.Var {
	v := e.globalVar(x)
	if v == nil || !goBytes(v.Type()) || v.Pkg() != e.p.Type || ast.IsExported(v.Name()) {
		return nil
	}
	for _, f := range e.p.Files {
		for _, a := range f.Decls {
			d, ok := a.(*ast.GenDecl)
			if !ok || d.Tok != token.VAR {
				continue
			}
			for _, n := range d.Specs {
				s := n.(*ast.ValueSpec)
				if len(s.Names) != 1 || len(s.Values) != 1 || e.p.Info.Defs[s.Names[0]] != v {
					continue
				}
				if e.constantPrivateBytes(v, s) {
					return v
				}
				if e.constantByteSliceLiteral(s.Values[0]) {
					e.c.usesPrivateConstBytes = true
					return v
				}
			}
		}
	}
	return nil
}

const bytesIndexRuntime = `
pub fn bytes_index(src: Slice<u8>, needle:Slice<u8>)->i64{
    src.with_values(|bytes| needle.with_values(|pattern|byte_window_index(bytes,pattern)))
       .map_or(-1,|i|i as i64)
}
`
const bytesHasSuffixRuntime = `
pub fn bytes_has_suffix(src:Slice<u8>, needle:Slice<u8>)->bool{
    src.with_values(|bytes|needle.with_values(|pattern|bytes.ends_with(pattern)))
}
`
const stringSplitAfterRuntime = `
pub fn strings_split_after(src:Str, sep:Str)->Slice<Str>{
    let bytes=src.bytes();
    let pattern=sep.bytes();
    if pattern.is_empty(){
        let mut fields=Vec::with_capacity(src.char_indices().count());
        let mut it=src.char_indices().map(|(i,_)|i).peekable();
        while let Some(start)=it.next(){
            fields.push(src.view(Some(start),Some(it.peek().copied().unwrap_or(bytes.len()))));
        }
        return Slice::literal(fields);
    }
    let mut count=1usize;
    let mut start=0usize;
    while let Some(relative)=byte_window_index(&bytes[start..],pattern){
        start+=relative+pattern.len();
        count+=1;
    }
    let mut fields=Vec::with_capacity(count);
    start=0;
    while let Some(relative)=byte_window_index(&bytes[start..],pattern){
        let end=start+relative+pattern.len();
        fields.push(src.view(Some(start),Some(end)));
        start=end;
    }
    fields.push(src.view(Some(start),None));
    Slice::literal(fields)
}
`
const stringTrimSpaceRuntime = `
pub fn strings_trim_space(src: Str)->Str{
    use crate::go_string::raw_rune;
    fn space(c:i32)->bool{
      matches!(c,0x09..=0x0d|0x20|0x85|0xa0|0x1680|0x2000..=0x200a|0x2028|0x2029|0x202f|0x205f|0x3000)
    }
    let b=src.bytes();
    let mut lo=0;
    let mut hi=b.len();
    while lo<hi {
       let (c,width)=raw_rune(&b[lo..hi]);
       if !space(c){break;}
       lo+=width;
    }
    while lo<hi {
       // Find the possible lead byte of the last UTF-8 width, never
       // scanning past the (at most four-byte) candidate. If malformed
       // the final byte is RuneError and therefore not whitespace.
       let mut i=hi-1;
       while i>lo && i>hi.saturating_sub(4) && b[i]&0xc0==0x80{i-=1;}
       let (c,width)=raw_rune(&b[i..hi]);
       if i+width!=hi || !space(c){break;}
       hi=i;
    }
    if lo==hi {Str::default()} else {src.view(Some(lo),Some(hi))}
}
`

// All writes and unproved aliasing reads of a global table remain rejected.
// A constant literal is therefore usable at the existing content-only sites.
func (e Emitter) constantByteSliceLiteral(x ast.Expr) bool {
	l, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok || !goBytes(e.p.Info.TypeOf(l)) {
		return false
	}
	for _, elt := range l.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if e.p.Info.Types[kv.Key].Value == nil {
				return false
			}
			elt = kv.Value
		}
		if v := e.p.Info.Types[elt].Value; v == nil || v.Kind() != constant.Int {
			return false
		}
	}
	return true
}
