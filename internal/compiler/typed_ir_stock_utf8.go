package compiler

// Canonical UTF-8 validation, counting and first-rune decoding over the
// ordinary Go byte string and read-only slice carriers.
// Startup is a separate checked projection of selected static data. Stock
// function identity is from the actual IR and selected Go importer, never a
// client spelling, position or fixture. Versioned SDK source pins below
// authenticate the matched stock implementation, not any user source.
import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
)

const typedIRUTF8Path = "unicode/utf8"

// A static-data startup is stricter than "no init function": no imports,
// foreign code, directives, exported mutable data, or dynamic initializer
// rows. The accepted private fixed-value aggregates are represented by the
// versioned native API, not by a pretend execution of an init body.
func typedIRStaticScalarAggregate(t types.Type) bool {
	switch x := t.Underlying().(type) {
	case *types.Basic:
		return x.Info()&(types.IsBoolean|types.IsInteger) != 0
	case *types.Array:
		return typedIRStaticScalarAggregate(x.Elem())
	case *types.Struct:
		for i := 0; i < x.NumFields(); i++ {
			if !typedIRStaticScalarAggregate(x.Field(i).Type()) {
				return false
			}
		}
		return true
	}
	return false
}

func typedIRStaticAggregateValue(info *types.Info, x ast.Expr) bool {
	x = ast.Unparen(x)
	t := info.TypeOf(x)
	if t == nil || !typedIRStaticScalarAggregate(t) {
		return false
	}
	if info.Types[x].Value != nil {
		return true
	}
	lit, ok := x.(*ast.CompositeLit)
	if !ok {
		return false
	}
	for _, element := range lit.Elts {
		if entry, keyed := element.(*ast.KeyValueExpr); keyed {
			if info.Types[entry.Key].Value == nil {
				return false
			}
			element = entry.Value
		}
		if !typedIRStaticAggregateValue(info, element) {
			return false
		}
	}
	return true
}

func typedIRCheckStaticStockSource(path, name string, raw []byte) error {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name+".go", raw, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	if file.Name.Name != name || len(file.Imports) != 0 {
		return fmt.Errorf("static stock startup has an import or changed package identity")
	}
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if strings.HasPrefix(comment.Text, "//go:") {
				return fmt.Errorf("static stock startup has an unmodeled directive")
			}
		}
	}
	declared := 0
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			switch d.Tok {
			case token.TYPE, token.CONST:
			case token.VAR:
				for _, spec := range d.Specs {
					v, ok := spec.(*ast.ValueSpec)
					if !ok || len(v.Names) != len(v.Values) {
						return fmt.Errorf("static stock startup lacks one value per variable")
					}
					for _, id := range v.Names {
						if id.Name == "_" || id.IsExported() {
							return fmt.Errorf("static stock startup has exported or blank mutable data")
						}
						declared++
					}
				}
			default:
				return fmt.Errorf("static stock startup has an unmodeled declaration")
			}
		case *ast.FuncDecl:
			if d.Body == nil || (d.Recv == nil && d.Name.Name == "init") {
				return fmt.Errorf("static stock startup has an initializer or foreign function")
			}
		default:
			return fmt.Errorf("static stock startup has an unmodeled declaration")
		}
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	conf := &types.Config{GoVersion: "go1.26", Sizes: types.SizesFor("gc", "amd64")}
	if _, err = conf.Check(path, fset, []*ast.File{file}, info); err != nil {
		return fmt.Errorf("selected static stock source failed type check: %w", err)
	}
	if len(info.InitOrder) != declared {
		return fmt.Errorf("selected static stock initializer census differs")
	}
	for _, row := range info.InitOrder {
		if len(row.Lhs) != 1 || row.Rhs == nil || !typedIRStaticAggregateValue(info, row.Rhs) {
			return fmt.Errorf("stock initializer is not a compile-time fixed-value aggregate")
		}
	}
	return nil
}

// Official Go tag go1.26.3 (commit 2dc996f71b0ebafb77e64433e58333e049488a3c).
// These pins cover the complete selected stock package and the target
// runtime decoder used by RuneCountInString's Go string range. ValidString
// and its word scan, lead/continuation tables and all local helpers are in
// utf8.go itself. Ordinary source still needs only canonical checked API
// identity; none of the provider pins are matched against user code.
const (
	typedIRUTF8SDKSource = "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"
	typedIRUTF8SDKRange  = "08e09814d245742077592fe53a434a630c3067273fa88321f893627dfad81a6f"
)

type typedIRUTF8SDKSnapshot struct {
	packageSource, runtimeRange [32]byte
}

type typedIRUTF8Provider struct {
	transaction *preparedTypedIRStock
	owner       *types.Package
	sdk         typedIRUTF8SDKSnapshot // Recheck the same selected inputs until publication.
	inventory   *typedIRStockInventoryReceipt
	validBytes  bool // Set only by the complete checked canonical operation census.
	lastRune    bool // Both canonical last-rune variants share this selected suffix asset.
	encodeRuneUsed bool // Exact proved concrete fresh local byte slice call census.
	fullRune bool // Exact checked direct FullRune call census; optional suffix only.
}

func typedIRReadUTF8Profile(profile *typedIRStockProfile) (typedIRUTF8SDKSnapshot, *typedIRStockInventoryReceipt, error) {
	var sdk typedIRUTF8SDKSnapshot
	if profile == nil || profile.GoVersion != "go1.26.3" || profile.GoOS != "linux" || profile.GoArch != "amd64" {
		return sdk, nil, fmt.Errorf("typed unicode/utf8 provider requires Go 1.26.3 linux/amd64")
	}
	metadata, err := typedIRPrivateInitActualStockMetadata(profile, typedIRUTF8Path, "utf8")
	if err != nil {
		return sdk, nil, err
	}
	if len(metadata.Imports)+len(metadata.ImportMap) != 0 {
		return sdk, nil, fmt.Errorf("static unicode/utf8 startup has a selected dependency")
	}
	inventory, err := authenticateTypedIRStockInventory(profile, typedIRStockInventorySpec{
		path: typedIRUTF8Path, name: "utf8", selected: []string{"utf8.go"},
		sources: map[string]string{"utf8.go": typedIRUTF8SDKSource},
	})
	if err != nil {
		return sdk, nil, err
	}
	source, err := typedIRPrivateInitReadPinned(inventory.dir, "utf8.go", typedIRUTF8SDKSource)
	if err != nil {
		return sdk, nil, err
	}
	if err := typedIRCheckStaticStockSource(typedIRUTF8Path, "utf8", source); err != nil {
		return sdk, nil, err
	}
	sdk.packageSource = sha256.Sum256(source)

	// This is custody of the stock decoder range invokes, not admission of
	// runtime exports or a new startup substitute for the runtime package.
	runtime, err := typedIRPrivateInitActualStockMetadata(profile, "runtime", "runtime")
	if err != nil {
		return sdk, nil, err
	}
	dir := filepath.Join(inventory.root, "src", "runtime")
	compiled, err := typedIRStockInventoryNames(dir, profile.compiledGoFiles["runtime"], true)
	if err != nil || !typedIRBytesContainsOnce(runtime.GoFiles, "utf8.go") ||
		!typedIRBytesContainsOnce(compiled, "utf8.go") {
		return sdk, nil, fmt.Errorf("missing selected runtime/utf8.go for stock string range")
	}
	rangeSource, err := typedIRPrivateInitReadPinned(dir, "utf8.go", typedIRUTF8SDKRange)
	if err != nil {
		return sdk, nil, fmt.Errorf("stock runtime/utf8.go range-helper source differs: %w", err)
	}
	sdk.runtimeRange = sha256.Sum256(rangeSource)
	return sdk, inventory, nil
}

func (u *typedIRUTF8Provider) operation(f *IRFunction, i IRInstr) (string, error) {
	s := u.transaction
	p := s.program
	obj, _ := p.Symbols[i.Symbol].Object.(*types.Func)
	fail := func() (string, error) {
		return "", irUnsupported(i.Span, "unicode/utf8 provider only supports direct canonical ValidString, RuneCountInString, DecodeRuneInString, DecodeRune, Valid, DecodeLastRuneInString, DecodeLastRune, FullRune and proved local EncodeRune calls")
	}
	if obj == nil || obj.Pkg() != u.owner || !p.Symbols[i.Symbol].External || i.Op != IRCall ||
		i.Callee != 0 || i.Closure != 0 || i.Receiver != IRReceiverNone || i.Spread || i.Ellipsis ||
		len(i.Places) != 0 || len(i.FieldPath) != 0 ||
		i.Type == 0 || int(i.Type) >= len(p.Types) {
		return fail()
	}
	if obj.Name()=="EncodeRune" { return u.encodeRune(f,i,obj) }
	if len(i.Inputs)!=1 { return fail() }
	var input types.Type = types.Typ[types.String]
	var outputs []types.Type
	var op string
	switch obj.Name() {
	case "ValidString":
		op, outputs = "valid", []types.Type{types.Typ[types.Bool]}
	case "Valid":
		op, outputs = "valid_bytes", []types.Type{types.Typ[types.Bool]}
		input = types.NewSlice(types.Typ[types.Uint8])
	case "FullRune":
		op, outputs = "full_rune", []types.Type{types.Typ[types.Bool]}
		input = types.NewSlice(types.Typ[types.Uint8])
	case "RuneCountInString":
		op, outputs = "count", []types.Type{types.Typ[types.Int]}
	case "DecodeRuneInString":
		op, outputs = "decode_string", []types.Type{types.Typ[types.Int32], types.Typ[types.Int]}
	case "DecodeRune":
		op, outputs = "decode_bytes", []types.Type{types.Typ[types.Int32], types.Typ[types.Int]}
		input = types.NewSlice(types.Typ[types.Uint8])
	case "DecodeLastRuneInString":
		op, outputs = "decode_last_string", []types.Type{types.Typ[types.Int32], types.Typ[types.Int]}
	case "DecodeLastRune":
		op, outputs = "decode_last_bytes", []types.Type{types.Typ[types.Int32], types.Typ[types.Int]}
		input = types.NewSlice(types.Typ[types.Uint8])
	default:
		return fail()
	}
	if len(i.Results) != 0 && len(i.Results) != len(outputs) {
		return fail()
	}
	declared, callable := typedIRStockFunctionSignatures(obj, p.Types[i.Type].Go)
	if !irStdSignature(declared, false, []types.Type{input}, outputs) ||
		!types.Identical(declared, callable) || typedIRParamLen(declared.TypeParams()) != 0 {
		return fail()
	}
	arg, err := irInterfaceValueType(p, f, i.Inputs[0])
	if err != nil || !types.Identical(arg, input) {
		return fail()
	}
	for n, id := range i.Results {
		result, err := irInterfaceValueType(p, f, id)
		if err != nil || !types.Identical(result, outputs[n]) {
			return fail()
		}
	}
	if err = s.checkExternalInstance(i); err != nil {
		return "", err
	}
	if op == "full_rune" {
		// A canonical direct source receipt, never a retained function
		// reference or a same-signature copied physical operation.
		if f == nil || len(f.Blocks) == 0 || len(i.SelectCases) != 0 || i.SelectDefault { return fail() }
		count := 0
		for _, block := range f.Blocks[1:] {
			for index, actual := range block.Instrs {
				if !typedIRSamePushCall(actual, i) { continue }
				checked, e := typedIRCheckedDirectDependencyFunctionCall(s.bindings, f, block.ID, index, obj)
				if e != nil || checked == nil { return fail() }
				count++
			}
		}
		if count != 1 { return fail() }
	}
	return op, nil
}

func (u *typedIRUTF8Provider) matchesSymbol(id IRSymbolID) bool {
	p := u.transaction.program
	return id != 0 && int(id) < len(p.Symbols) && p.Symbols[id].Object != nil &&
		p.Symbols[id].Object.Pkg() == u.owner
}

func prepareTypedIRUTF8Provider(s *preparedTypedIRStock) (*typedIRUTF8Provider, error) {
	p := s.program
	// Export data often mentions an incomplete transitive package in
	// otherwise unrelated stock programs. Probe identity only for a
	// direct local stock import, never claim those transitive references.
	var o *types.Package
	for _, pkg := range p.Packages[1:] {
		source := p.SourcePackage(pkg.ID)
		if source == nil || source.Type == nil {
			return nil, fmt.Errorf("missing checked source package for unicode/utf8 preparation")
		}
		for _, dep := range source.Type.Imports() {
			if dep == nil || dep.Path() != typedIRUTF8Path || !p.StockPaths[typedIRUTF8Path] || p.packageIDs[dep] != 0 {
				continue
			}
			if o != nil && o != dep {
				return nil, fmt.Errorf("conflicting direct checked unicode/utf8 packages")
			}
			o = dep
		}
	}
	if o == nil {
		return nil, nil
	}
	actual, err := s.owner.actualStockPackage(typedIRUTF8Path)
	if err != nil {
		return nil, err
	}
	if actual != o || !o.Complete() || o.Name() != "utf8" || len(o.Imports()) != 0 || p.IntBits != 64 {
		return nil, fmt.Errorf("different actual checked unicode/utf8 owner")
	}
	u := &typedIRUTF8Provider{transaction: s, owner: o}
	active := false
	for _, f := range p.Functions {
		for _, b := range f.Blocks[1:] {
			for _, i := range b.Instrs {
				if !u.matchesSymbol(i.Symbol) {
					continue
				}
				op, opErr := u.operation(f, i)
				if opErr != nil {
					return nil, opErr
				}
				u.validBytes = u.validBytes || op == "valid_bytes"
				u.lastRune = u.lastRune || op == "decode_last_string" || op == "decode_last_bytes"
				u.encodeRuneUsed = u.encodeRuneUsed || op == "encode_rune"
				u.fullRune = u.fullRune || op == "full_rune"
				if err = s.owner.recordStandardUse(f.Package, i.Symbol); err != nil {
					return nil, err
				}
				active = true
			}
		}
	}
	if !active {
		return nil, nil
	}
	u.sdk, u.inventory, err = typedIRReadUTF8Profile(s.profile)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (u *typedIRUTF8Provider) instruction(e irRustEmitter, i IRInstr) (string, bool, error) {
	if !u.matchesSymbol(i.Symbol) {
		return "", false, nil
	}
	if e.p != u.transaction.program || e.interfaces != u.transaction.owner || e.interfaces.stock != u.transaction {
		return "", true, fmt.Errorf("different prepared unicode/utf8 transaction")
	}
	op, err := u.operation(e.fn, i)
	if err != nil {
		return "", true, err
	}
	if op == "valid_bytes" && !u.validBytes {
		return "", true, fmt.Errorf("different prepared unicode/utf8 byte validity census")
	}
	if op == "full_rune" && !u.fullRune {
		return "", true, fmt.Errorf("different prepared unicode/utf8 FullRune census")
	}
	if (op == "decode_last_string" || op == "decode_last_bytes") && !u.lastRune {
		return "", true, fmt.Errorf("different prepared unicode/utf8 last-rune census")
	}
	call := fmt.Sprintf("crate::go_native_utf8_string::%s(&%s)", op, e.value(i.Inputs[0]))
	if op=="encode_rune" {
		if !u.encodeRuneUsed { return "",true,fmt.Errorf("different prepared unicode/utf8 EncodeRune census") }
		call=fmt.Sprintf("crate::go_native_utf8_string::encode_rune(&%s, %s.clone())",e.value(i.Inputs[0]),e.value(i.Inputs[1]))
	}
	switch len(i.Results) {
	case 0:
		return call + ";\n", true, nil
	case 1:
		return e.value(i.Results[0]) + " = " + call + ";\n", true, nil
	case 2:
		// The checked canonical two-result call is evaluated once. Bind both
		// components before publishing either IR result.
		return fmt.Sprintf("{ let (__rg_rune, __rg_width) = %s; %s = __rg_rune; %s = __rg_width; }\n",
			call, e.value(i.Results[0]), e.value(i.Results[1])), true, nil
	default:
		return "", true, fmt.Errorf("different checked unicode/utf8 result arity")
	}
}

func (u *typedIRUTF8Provider) asset() ([]byte, error) {
	s := u.transaction
	if s.owner.stock != s || s.utf8 != u {
		return nil, fmt.Errorf("different final unicode/utf8 asset owner")
	}
	now, inv, err := typedIRReadUTF8Profile(s.profile)
	if err != nil {
		return nil, err
	}
	if now != u.sdk || !u.inventory.same(inv) {
		return nil, fmt.Errorf("selected unicode/utf8 startup source changed")
	}
	// Rejoin the actual last-rune IR census before adding the new asset.
	last, encode, full := false, false, false
	for _, f := range s.program.Functions {
		for _, b := range f.Blocks[1:] {
			for _, i := range b.Instrs {
				if !u.matchesSymbol(i.Symbol) { continue }
				op, err := u.operation(f, i)
				if err != nil { return nil, err }
				last = last || op == "decode_last_string" || op == "decode_last_bytes"
				encode = encode || op == "encode_rune"
				full = full || op == "full_rune"
			}
		}
	}
	if last != u.lastRune { return nil, fmt.Errorf("different final unicode/utf8 last-rune census") }
	if encode != u.encodeRuneUsed { return nil, fmt.Errorf("different final unicode/utf8 EncodeRune census") }
	if full != u.fullRune { return nil, fmt.Errorf("different final unicode/utf8 FullRune census") }
	asset := typedIRUTF8Runtime
	if u.validBytes { asset += typedIRUTF8ValidBytesRuntime }
	if u.lastRune { asset += typedIRUTF8LastRuneRuntime }
	if u.encodeRuneUsed { asset += typedIRUTF8EncodeRuneRuntime }
	if u.fullRune { asset += typedIRUTF8FullRuneRuntime }
	return []byte(asset), nil
}

const typedIRUTF8Runtime = `// unicode/utf8 byte-carrier operations; private static decode tables represented
// by semantic UTF-8 decoding, not a Go runtime or UTF-8 String value.
pub(crate) fn valid(bytes: &[u8]) -> bool {
    std::str::from_utf8(bytes).is_ok()
}

pub(crate) fn count(bytes: &[u8]) -> i64 {
    let (mut at, mut count) = (0, 0);
    while at < bytes.len() {
        at += crate::go_string_range::raw_rune_width(&bytes[at..]);
        count += 1;
    }
    count
}

// The common decoder's input is nonempty. Go's two canonical DecodeRune
// APIs additionally specify RuneError/width zero for an empty input.
pub(crate) fn decode_string(bytes: &[u8]) -> (i32, i64) {
    if bytes.is_empty() {
        return (0xfffd, 0);
    }
    let (rune, width) = crate::go_string_range::raw_rune(bytes);
    (rune, width as i64)
}

// A live Go slice is not its capacity or full backing allocation. Sample
// only its visible first at most four bytes, with no heap/full-slice copy.
// The shared decoder implements malformed/truncated width-one semantics.
pub(crate) fn decode_bytes(bytes: &crate::go_memory::Slice<u8>) -> (i32, i64) {
    let len = bytes.len().min(4);
    let mut prefix = [0u8; 4];
    for i in 0..len {
        prefix[i as usize] = bytes.get(i);
    }
    decode_string(&prefix[..len as usize])
}
`


// Valid([]byte) reuses the already authenticated nonempty raw decoder,
// sampling only the visible slice. Keep the previous runtime asset exact
// for programs without this canonical checked call.
const typedIRUTF8ValidBytesRuntime = `
// At a non-ASCII byte, width one is the decoder's invalid-sequence
// result; U+FFFD encoded as a valid rune has width three. Never inspect
// bytes beyond the visible length, including a subview's spare capacity.
pub(crate) fn valid_bytes(bytes: &crate::go_memory::Slice<u8>) -> bool {
    let len = bytes.len();
    let mut at = 0;
    while at < len {
        let first = bytes.get(at);
        if first < 128 {
            at += 1;
            continue;
        }
        let n = (len - at).min(4);
        let mut prefix = [0u8; 4];
        prefix[0] = first;
        for i in 1..n {
            prefix[i as usize] = bytes.get(at + i);
        }
        let (_, width) = decode_string(&prefix[..n as usize]);
        if width == 1 {
            return false;
        }
        at += width;
    }
    true
}
`

// Both selected DecodeLastRune variants work on the final at most four
// visible bytes. The selected SDK performs a bounded backwards RuneStart
// search, then the same raw decoder as DecodeRune, and requires its width
// to reach the actual end. No string conversion, backing-capacity read or
// change to the existing first-rune decoder is needed.
const typedIRUTF8LastRuneRuntime = `
pub(crate) fn decode_last_string(bytes: &[u8]) -> (i32, i64) {
    let end = bytes.len();
    if end == 0 { return (0xfffd, 0); }
    let last = bytes[end - 1];
    if last < 128 { return (last as i32, 1); }
    let lim = end.saturating_sub(4);
    let mut start = end - 1;
    while start > lim {
        start -= 1;
        if bytes[start] & 0xc0 != 0x80 { break; }
    }
    let (rune, width) = decode_string(&bytes[start..end]);
    if start + width as usize != end { return (0xfffd, 1); }
    (rune, width)
}

pub(crate) fn decode_last_bytes(bytes: &crate::go_memory::Slice<u8>) -> (i32, i64) {
    let end = bytes.len();
    let n = end.min(4);
    let mut suffix = [0u8; 4];
    for i in 0..n {
        suffix[i as usize] = bytes.get(end - n + i);
    }
    decode_last_string(&suffix[..n as usize])
}
`

// FullRune's selected Go definition is a first-rune completeness test,
// not validation. The exact pinned first-byte and accept-range table
// semantics include a known-invalid prefix as a complete RuneError.
// Read only the actual visible prefix; no capacity or backing access.
const typedIRUTF8FullRuneRuntime = `
pub(crate) fn full_rune(bytes: &crate::go_memory::Slice<u8>) -> bool {
    let n = bytes.len();
    if n == 0 { return false; }
    let first = bytes.get(0);
    let (width, lo, hi) = match first {
        0xc2..=0xdf => (2, 0x80, 0xbf),
        0xe0 => (3, 0xa0, 0xbf),
        0xe1..=0xec | 0xee..=0xef => (3, 0x80, 0xbf),
        0xed => (3, 0x80, 0x9f),
        0xf0 => (4, 0x90, 0xbf),
        0xf1..=0xf3 => (4, 0x80, 0xbf),
        0xf4 => (4, 0x80, 0x8f),
        _ => return true, // ASCII or a width-one error rune.
    };
    if n >= width { return true; }
    if n > 1 {
        let second = bytes.get(1);
        if second < lo || second > hi { return true; }
    }
    if n > 2 {
        let third = bytes.get(2);
        if third < 0x80 || third > 0xbf { return true; }
    }
    false
}
`
