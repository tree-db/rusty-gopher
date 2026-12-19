package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// Admit only real direct calls to these two standard string operations.
// Here Go strings can contain arbitrary bytes; a Rust &str would change
// matching and empty-separator splitting for malformed UTF-8.
func stringPartitionFor(f *types.Func) searchPrimitives {
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "strings" || f.Pkg().Scope().Lookup(f.Name()) != f {
		return 0
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || s.Variadic() || s.TypeParams().Len() != 0 || s.Params().Len() != 2 || s.Results().Len() != 1 {
		return 0
	}
	for i := 0; i < 2; i++ {
		if !types.Identical(s.Params().At(i).Type(), types.Typ[types.String]) {
			return 0
		}
	}
	result := s.Results().At(0).Type()
	switch f.Name() {
	case "Split":
		if types.Identical(result, types.NewSlice(types.Typ[types.String])) {
			return stringSplit
		}
	case "HasSuffix":
		if types.Identical(result, types.Typ[types.Bool]) {
			return stringHasSuffix
		}
	}
	return 0
}

func (c *Compiler) collectStringPartitionOrder() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.stringPartitionOrder {
					return false
				}
				// Type and constant expressions are not emitted as runtime
				// expressions. In contrast a skipped logical operand can
				// still need emitted Rust and admit an otherwise new graph.
				if x, ok := n.(ast.Expr); ok {
					t := p.Info.Types[x]
					if t.IsType() || t.Value != nil {
						return false
					}
				}
				if call, ok := n.(*ast.CallExpr); ok && stringPartitionFor(c.standardImportedFunc(p, call)) != 0 {
					c.stringPartitionOrder = true
					return false
				}
				return true
			})
			if c.stringPartitionOrder {
				return
			}
		}
	}
}

// A constant Go string consists of immutable bytes. No Str allocation or
// Unicode conversion is required for a read-only separator or affix.
func (e Emitter) constantStringBytes(x ast.Expr) (string, bool) {
	v := e.p.Info.Types[x].Value
	if v == nil || v.Kind() != constant.String {
		return "", false
	}
	return rustByteLiteral(constant.StringVal(v)), true
}

func (e Emitter) stringPartitionCall(n *ast.CallExpr) string {
	k := stringPartitionFor(e.c.standardImportedFunc(e.p, n))
	if k == 0 {
		return e.asciiTrimRightCall(n)
	}
	e.checkStringPartitionArgs(n)
	e.c.searchPrimitives |= k
	e.c.usesStd, e.c.usesSlice = true, true
	method := "strings_split"
	if k == stringHasSuffix {
		method = "strings_has_suffix"
	}
	str := types.Typ[types.String]
	host, arg := e.eval(n.Args[0], str), e.eval(n.Args[1], str)
	if literal, ok := e.constantStringBytes(n.Args[1]); ok {
		if k == stringHasSuffix {
			return "(" + host + ").bytes().ends_with(" + literal + ")"
		}
		e.c.usesConstStringSplit = true
		return "crate::go_std::strings_split_literal(" + host + ", " + literal + ")"
	}
	return "crate::go_std::" + method + "(" + host + ", " + arg + ")"
}

func (e Emitter) checkStringPartitionArgs(n *ast.CallExpr) {
	if len(n.Args) != 2 || n.Ellipsis.IsValid() {
		e.reject(n, "unsupported native string partition call form")
	}
	if !e.skipPanicOrder {
		e.checkSiblingTrapOrder(n.Args, "string partition arguments mix calls with potentially trapping operands")
	}
}

const stringHasSuffixRuntime = `
pub fn strings_has_suffix(s:Str, suffix:Str)->bool{
    s.bytes().ends_with(suffix.bytes())
}
`

const stringSplitRuntime = `
pub fn strings_split(src:Str, sep:Str)->Slice<Str>{
    let bytes=src.bytes();
    let pattern=sep.bytes();
` + stringSplitBody

const stringSplitWithLiteralRuntime = `
pub fn strings_split(src:Str, sep:Str)->Slice<Str>{
    strings_split_literal(src,sep.bytes())
}
pub fn strings_split_literal(src:Str, pattern:&[u8])->Slice<Str>{
    let bytes=src.bytes();
` + stringSplitBody

// Only crates using a proven private local get this variant. Shared callers
// in the same crate still receive the original Rc-backed slice header.
const stringSplitWithPrivateRuntime = `
pub fn strings_split(src:Str, sep:Str)->Slice<Str>{
    strings_split_literal(src,sep.bytes())
}
pub fn strings_split_literal(src:Str, pattern:&[u8])->Slice<Str>{
    Slice::literal(strings_split_owned(src,pattern))
}
pub(crate) fn strings_split_owned(src:Str, pattern:&[u8])->Vec<Str>{
    let bytes=src.bytes();
` + stringSplitEmptyFields + `        return fields;
    }
` + stringSplitNonemptyFields + `    fields
}
`

const stringSplitBody = stringSplitEmptyFields + `        return Slice::literal(fields);
    }
` + stringSplitNonemptyFields + `    Slice::literal(fields)
}
`

const stringSplitEmptyFields = `    if pattern.is_empty(){
        let mut fields=Vec::with_capacity(src.char_indices().count());
        let mut chars=src.char_indices().map(|(i,_)|i).peekable();
        while let Some(start)=chars.next(){
            fields.push(src.view(Some(start),Some(chars.peek().copied().unwrap_or(bytes.len()))));
        }
`

const stringSplitNonemptyFields = `    let mut count=1usize;
    let mut start=0usize;
    while let Some(relative)=byte_window_index(&bytes[start..],pattern){
        start+=relative+pattern.len();
        count+=1;
    }
    let mut fields=Vec::with_capacity(count);
    start=0;
    while let Some(relative)=byte_window_index(&bytes[start..],pattern){
        let end=start+relative;
        fields.push(src.view(Some(start),Some(end)));
        start=end+pattern.len();
    }
    fields.push(src.view(Some(start),None));
`
