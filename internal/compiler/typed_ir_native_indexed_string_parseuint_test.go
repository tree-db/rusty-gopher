package compiler

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/constant"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const rgNativeIndexedSourcePrefix = `package main
import("fmt";"strconv")
func Anchor(s string)(uint64,error){return strconv.ParseUint(s,10,64)}
func Decode(items,alternate []string)(uint64,error){
`
const rgNativeIndexedSourceSuffix = `
}
func main(){
 n,e:=Decode([]string{"10","extra"},[]string{"side"})
 fmt.Println(n)
 fmt.Println(e)
 m,f:=Anchor("invalid")
 fmt.Println(m)
 fmt.Println(f)
}
`

func rgNativeIndexedPrepared(t *testing.T, body string) (*IRProgram, *typedIRInterfacePlanner, *IRFunction, []rgOwnedStringSite) {
	t.Helper()
	return rgOwnedStringPreparedText(t, rgNativeIndexedSourcePrefix+body+rgNativeIndexedSourceSuffix)
}
func rgNativeIndexedEmitter(p *IRProgram, q *typedIRInterfacePlanner, f *IRFunction) irRustEmitter {
	e := irRustEmitter{p: p, interfaces: q, fn: f, ownedStringLastUseEnabled: true}
	e.plainScalarEnabled = typedIRPlainScalarCommand(e)
	e.plainScalarSlots = prepareTypedIRPlainScalarSlots(e)
	e.plainByteHeaderSlots = prepareTypedIRPlainByteHeaderSlots(e)
	return e
}
func rgNativeIndexedSites(t *testing.T, p *IRProgram, q *typedIRInterfacePlanner, f *IRFunction) []rgOwnedStringSite {
	t.Helper()
	e := rgNativeIndexedEmitter(p, q, f)
	var out []rgOwnedStringSite
	for bi := range f.Blocks[1:] {
		b := &f.Blocks[bi+1]
		for j := range b.Instrs {
			op := &b.Instrs[j]
			if op.Op == IRCall && op.Symbol != 0 && int(op.Symbol) < len(p.Symbols) && p.Symbols[op.Symbol].Object == q.nativeNumError.parse {
				local := e
				local.block = b.ID
				local.instructionIndex = j
				out = append(out, rgOwnedStringSite{local, op})
			}
		}
	}
	if len(out) == 0 || len(p.Compiler.files) != 0 {
		t.Fatal("missing actual native indexed string site or unexpected emission")
	}
	return out
}
func rgNativeIndexedCheckOwner(t *testing.T, p *IRProgram, q *typedIRInterfacePlanner) {
	t.Helper()
	if verifyTypedIR(p) != nil || q.nativeNumError == nil || q.stock == nil || !q.stock.matches(p, q) || q.nativeNumError.revalidatePrepared(q.stock) != nil ||
		q.nativeReturned != nil && q.nativeReturned.revalidate(q.stock) != nil || len(p.Compiler.files) != 0 {
		t.Fatal("changed original actual native parser owner or emission state")
	}
}

func TestTypedIRNativeIndexedStringParseUintExactSourceAndPhysicalRows(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p, q, f, sites := rgNativeIndexedPrepared(t, "return strconv.ParseUint(items[0],7,64)")
	if len(sites) != 1 {
		t.Fatal("actual one checked native indexed parser")
	}
	at := sites[0]
	e := at.e
	s := typedIRNativeIndexedStringSampleFor(e, *at.op)
	if s == nil || s.local == nil || s.slot != f.Params[0] || s.proc != nil || s.index == nil || s.descriptor != s.index.X ||
		s.symbolPlace.Symbol != s.slot || s.indexPlace.Kind != IRPlaceIndex || s.indexPlace.Base != s.descriptorLoad.op.Results[0] ||
		s.indexPlace.Index != s.subscript.op.Results[0] || s.sample.op.Results[0] != s.value || s.callOp.row-s.descriptorLoad.row != 5 ||
		s.callOp.row-s.sample.row != 3 || s.native != q.nativeReturned || s.receipt == nil || s.contract != s.receipt.contract || s.provider == nil ||
		s.receipt.site.function != f || s.receipt.ordinal != 1 || s.owner != q.nativeNumError ||
		!reflect.DeepEqual(f.Blocks[1].Term.Inputs, at.op.Results) {
		t.Fatal("different actual checked indexed sample/returned-error receipt", s)
	}
	if typedIRLastUseOwnedStringSSA(e, *at.op, 0) != nil || prepareTypedIRLastUseStringEmission(e) != nil {
		t.Fatal("new indexed sample silently acquired the independent old formal theorem")
	}
	restore := func() {
		t.Helper()
		now := typedIRNativeIndexedStringSampleFor(e, *at.op)
		if now == nil || !reflect.DeepEqual(now, s) || !s.revalidate(e) {
			t.Fatal("actual author-owned indexed string receipt did not restore")
		}
		rgNativeIndexedCheckOwner(t, p, q)
	}
	alt, ok := p.Symbols[f.Params[1]].Object.(*types.Var)
	id, ok2 := s.index.X.(*ast.Ident)
	if !ok || !ok2 || alt == s.local || !types.Identical(alt.Type(), s.local.Type()) ||
		s.src.Info.Uses[id] != s.local {
		t.Fatal("missing same-type independent actual slice descriptor")
	}
	place := &f.Places[s.symbolPlace.ID]
	oldSymbol := place.Symbol
	place.Symbol = f.Params[1]
	ordinary := verifyTypedIR(p)
	refused := typedIRNativeIndexedStringSampleFor(e, *at.op)
	place.Symbol = oldSymbol
	if ordinary != nil || refused != nil {
		t.Fatal("copied same-type physical descriptor accepted", ordinary)
	}
	restore()
	oldObject := s.src.Info.Uses[id]
	s.src.Info.Uses[id] = alt
	place.Symbol = f.Params[1]
	ordinary = verifyTypedIR(p)
	refused = typedIRNativeIndexedStringSampleFor(e, *at.op)
	place.Symbol = oldSymbol
	s.src.Info.Uses[id] = oldObject
	if ordinary != nil || refused != nil {
		t.Fatal("copied lexical/physical slice owner accepted", ordinary)
	}
	restore()
	actualIndex := &f.Blocks[s.subscript.block].Instrs[s.subscript.row]
	oldConstant := actualIndex.Constant
	actualIndex.Constant = constant.MakeInt64(1)
	ordinary = verifyTypedIR(p)
	refused = typedIRNativeIndexedStringSampleFor(e, *at.op)
	actualIndex.Constant = oldConstant
	if ordinary != nil || refused != nil {
		t.Fatal("copied same-type constant index accepted", ordinary)
	}
	restore()
	if lit, ok := s.index.Index.(*ast.BasicLit); ok {
		tv := s.src.Info.Types[lit]
		changed := tv
		changed.Value = constant.MakeInt64(1)
		s.src.Info.Types[lit] = changed
		actualIndex.Constant = changed.Value
		ordinary = verifyTypedIR(p)
		refused = typedIRNativeIndexedStringSampleFor(e, *at.op)
		s.src.Info.Types[lit] = tv
		actualIndex.Constant = oldConstant
		if ordinary != nil || refused != nil {
			t.Fatal("copied checked constant and matching physical row bypassed actual literal source", ordinary)
		}
		restore()
	} else {
		t.Fatal("missing exact source basic literal")
	}
	prior := s.receipt
	copyReceipt := *prior
	q.nativeReturned.sites[prior.site] = &copyReceipt
	refused = typedIRNativeIndexedStringSampleFor(e, *at.op)
	q.nativeReturned.sites[prior.site] = prior
	if refused != nil {
		t.Fatal("copied existing native returned family receipt accepted")
	}
	restore()

	emission := prepareTypedIRNativeIndexedStringEmission(e, nil, nil, nil)
	if emission == nil || emission.proof == nil || !reflect.DeepEqual(emission.proof, s) {
		t.Fatal("missing exact one-row private transaction")
	}
	// Existing selected same-frame transformations retain their independent
	// transaction. Even a nominal nonnil prior frame receipt must veto the new one.
	if prepareTypedIRNativeIndexedStringEmission(e, &typedIRLastUseStringEmission{}, nil, nil) != nil ||
		prepareTypedIRNativeIndexedStringEmission(e, nil, &typedIRCallerStringRelayEmission{}, nil) != nil ||
		prepareTypedIRNativeIndexedStringEmission(e, nil, nil, &typedIRDirectUnsignedPrintfFrame{}) != nil {
		t.Fatal("new indexed sample inhibited an earlier selected frame owner")
	}
	// The later checked byte-capture owner inherits the existing
	// caller-frame gate: same-frame nominal contact refuses this proof,
	// while another exact frame's pointer does not suppress it. Actual
	// capture remains stock-free and this parser is a checked stock use.
	blocked := e
	blocked.byteCapture = &typedIRByteCaptureEmission{owner: f}
	if typedIRNativeIndexedStringSampleFor(blocked, *at.op) != nil || prepareTypedIRNativeIndexedStringEmission(blocked, nil, nil, nil) != nil || s.revalidate(blocked) {
		t.Fatal("same-frame checked byte capture acquired indexed native sample")
	}
	other := p.Function(p.Entry)
	if other == nil || other == f {
		t.Fatal("different actual entry frame")
	}
	blocked.byteCapture = &typedIRByteCaptureEmission{owner: other}
	if proof := typedIRNativeIndexedStringSampleFor(blocked, *at.op); proof == nil || !reflect.DeepEqual(proof, s) || !s.revalidate(blocked) {
		t.Fatal("unrelated checked byte capture pointer suppressed existing sample")
	}
	var raw strings.Builder
	for j, i := range f.Blocks[s.callOp.block].Instrs {
		local := e
		local.block = s.callOp.block
		local.instructionIndex = j
		row, err := local.instruction(i)
		if err != nil {
			t.Fatal(err)
		}
		if j == s.callOp.row {
			if err = emission.record(local, i, raw.Len(), row+"\n"); err == nil || emission.row.start != -1 {
				t.Fatal("copied full old native row accepted or partially committed")
			}
			if err = emission.record(local, i, raw.Len(), strings.TrimSuffix(row, "\n")); err == nil || emission.row.start != -1 {
				t.Fatal("copied short old native row accepted or partially committed")
			}
		}
		if err = emission.record(local, i, raw.Len(), row); err != nil {
			t.Fatal("actual old rendered row", j, err)
		}
		raw.WriteString(row)
	}
	next, err := emission.finish(e, raw.String())
	before := "let input=(" + e.value(s.value) + ").clone();"
	after := "let input=std::mem::take(&mut " + e.value(s.value) + ");"
	if err != nil || strings.Count(raw.String(), before) != 1 || strings.Count(next, after) != 1 ||
		strings.Replace(next, after, before, 1) != raw.String() {
		t.Fatal("different exact one physical consumer row", err)
	}
	copied := *emission
	copied.row.start++
	if x, err := copied.finish(e, raw.String()); err == nil || x != "" {
		t.Fatal("copied final physical coordinate accepted")
	}
	old := e
	old.ownedStringLastUseEnabled = false
	legacy, err := old.function(f)
	if err != nil {
		t.Fatal(err)
	}
	selected, err := e.function(f)
	if err != nil || strings.Count(legacy, before) != 1 || strings.Count(selected, after) != 1 ||
		strings.Count(selected, "std::mem::take(&mut ") != 1 ||
		strings.Replace(selected, after, before, 1) != legacy ||
		strings.Count(legacy, emission.row.old) != 1 || strings.Count(selected, emission.row.new) != 1 {
		t.Fatal("different whole-frame native indexed sample consumer-only inverse", err)
	}
	restore()
}

func TestTypedIRNativeIndexedStringParseUintStrictAdjacentFallbacks(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	for _, row := range []struct{ name, body string }{
		{"retained-sampled-identifier", "raw:=items[0]; n,e:=strconv.ParseUint(raw,7,64); if len(raw)==0{return n,e}; return n,e"},
		{"variable-index", "i:=len(alternate)-1; return strconv.ParseUint(items[i],7,64)"},
		{"variable-base", "return strconv.ParseUint(items[0],len(alternate)+6,64)"},
		{"variable-bits", "return strconv.ParseUint(items[0],7,len(alternate)+63)"},
		{"loop", "for j:=0;j<1;j++{println(j)};return strconv.ParseUint(items[0],7,64)"},
		{"unrelated-address", "j:=1;ptr:=&j;println(*ptr);return strconv.ParseUint(items[0],7,64)"},
		{"discarded-result", "strconv.ParseUint(items[0],7,64);return 0,nil"},
		{"parenthesized-index", "return strconv.ParseUint((items[0]),7,64)"},
	} {
		t.Run(row.name, func(t *testing.T) {
			p, q, _, sites := rgNativeIndexedPrepared(t, row.body)
			for _, at := range sites {
				if typedIRNativeIndexedStringSampleFor(at.e, *at.op) != nil || prepareTypedIRNativeIndexedStringEmission(at.e, nil, nil, nil) != nil {
					t.Fatal("adjacent native sampled string scope broadened", row.name)
				}
			}
			rgNativeIndexedCheckOwner(t, p, q)
		})
	}
	t.Run("two-actual-positive-sites-no-frame-choice", func(t *testing.T) {
		p, q, _, sites := rgNativeIndexedPrepared(t, "if len(items)>1{return strconv.ParseUint(items[0],7,64)};return strconv.ParseUint(items[1],7,64)")
		if len(sites) != 2 {
			t.Fatal("different actual two-site checked frame")
		}
		for _, at := range sites {
			if typedIRNativeIndexedStringSampleFor(at.e, *at.op) == nil || prepareTypedIRNativeIndexedStringEmission(at.e, nil, nil, nil) != nil {
				t.Fatal("independent actual contact or one-frame no-choice invariant")
			}
		}
		rgNativeIndexedCheckOwner(t, p, q)
	})
}

const rgNativeIndexedLinkedModule = "example.invalid/native-parseuint-index"
const rgNativeIndexedLinkedSeed = `package seed

import "strconv"

// Genuine local checked slice-index sample; the original provider sees
// the same sampled bytes. Branch is a later, independent descriptor
// observation, not an extra physical use of the first string sample.
func ReadAt(items []string) (uint64, error) {
	number, problem := strconv.ParseUint(items[0], 10, 64)
	if len(items) > 1 {
		return number, problem
	}
	return number, problem
}

func SmallAt(items []string) (uint64, error) {
	return strconv.ParseUint(items[0], 16, 8)
}

// Adjacent fallback: actual source argument is an identifier, not the
// initial direct IndexExpr theorem. Existing caller/callee owners remain.
func KeepSample(items []string) (uint64, error) {
	raw := items[0]
	number, problem := strconv.ParseUint(raw, 10, 64)
	if len(raw) == 0 {
		return number, problem
	}
	return number, problem
}
`
const rgNativeIndexedLinkedMain = `package main

import (
	"fmt"
	"example.invalid/native-parseuint-index/seed"
)

func main() {
	for _, raw := range [8]string{"0", "42", "18446744073709551615", "18446744073709551616!", "!18446744073709551616", "", "\xff\x00", "1\x00\xff"} {
		number, problem := seed.ReadAt([]string{raw, "other"})
		fmt.Println(number)
		fmt.Println(problem)
	}
	for _, raw := range [3]string{"ff", "100", "100!"} {
		number, problem := seed.SmallAt([]string{raw})
		fmt.Println(number)
		fmt.Println(problem)
	}
	items := []string{"18446744073709551616!", "tail"}
	alias := items[0]
	first, kept := seed.ReadAt(items)
	items[0] = "10"
	second, later := seed.ReadAt(items)
	fmt.Println(alias)
	fmt.Println(items[0])
	fmt.Println(first)
	fmt.Println(kept)
	fmt.Println(second)
	fmt.Println(later)
	number, problem := seed.KeepSample([]string{"17"})
	fmt.Println(number)
	fmt.Println(problem)
}
`
const rgNativeIndexedLinkedStdout = `0
<nil>
42
<nil>
18446744073709551615
<nil>
18446744073709551615
strconv.ParseUint: parsing "18446744073709551616!": value out of range
0
strconv.ParseUint: parsing "!18446744073709551616": invalid syntax
0
strconv.ParseUint: parsing "": invalid syntax
0
strconv.ParseUint: parsing "\xff\x00": invalid syntax
0
strconv.ParseUint: parsing "1\x00\xff": invalid syntax
255
<nil>
255
strconv.ParseUint: parsing "100": value out of range
255
strconv.ParseUint: parsing "100!": value out of range
18446744073709551616!
10
18446744073709551615
strconv.ParseUint: parsing "18446744073709551616!": value out of range
10
<nil>
17
<nil>
`

func rgNativeIndexedFixture(t *testing.T) (string, map[string][]byte, map[string]string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil || !filepath.IsAbs(root) {
		t.Fatal("actual canonical fixture root", err)
	}
	files := map[string]string{"main.go": rgNativeIndexedLinkedMain, "seed/value.go": rgNativeIndexedLinkedSeed}
	inputs := map[string][]byte{filepath.Join(root, "go.mod"): []byte("module " + rgNativeIndexedLinkedModule + "\n\ngo 1.26.0\n")}
	for name, source := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		inputs[path] = []byte(source)
	}
	for path, raw := range inputs {
		if err = os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return root, inputs, files
}
func rgNativeIndexedVerifyManifest(t *testing.T, out, module string, files map[string]string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(out, "go2rust-manifest.json"))
	var manifest struct {
		Schema, Backend string
		Files           []Entry
		NotSelected     []json.RawMessage `json:"not_selected"`
	}
	if err != nil || json.Unmarshal(raw, &manifest) != nil || manifest.Schema != "go2rust-manifest/v1" || manifest.Backend != "typed-ir" || len(manifest.Files) != len(files) || len(manifest.NotSelected) != 0 {
		t.Fatal("different actual native indexed source manifest", err)
	}
	seen := map[string]bool{}
	for _, row := range manifest.Files {
		source, ok := files[row.Go]
		pkg := module
		dir := filepath.ToSlash(filepath.Dir(row.Go))
		if dir != "." {
			pkg += "/" + dir
		}
		if !ok || seen[row.Go] || row.Package != pkg || row.Role != "production" || row.SHA256 != typedIRManualDigest([]byte(source)) ||
			row.Rust != "src/go/"+strings.TrimSuffix(row.Go, ".go")+".rs" {
			t.Fatal("different actual source counterpart", row)
		}
		seen[row.Go] = true
	}
	core, err := os.ReadFile(filepath.Join(out, "src/go_parse_uint_core.rs"))
	if err != nil || !bytes.Equal(core, typedIRParseUintCoreRust) {
		t.Fatal("different actual existing ParseUint runtime asset", err)
	}
}

func TestTypedIRNativeIndexedStringParseUintOrdinaryLinkedParity(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	stderr := ""
	typedIRNumericProductionParityCheckedFixtureMode(t, "", "", nil, 0, rgNativeIndexedLinkedStdout, &stderr, true, func(t *testing.T) typedIRNumericParityArchiveFixture {
		root, inputs, files := rgNativeIndexedFixture(t)
		return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/main.rs", linkedRust: []string{"src/go/main.rs", "src/go/seed/value.rs"},
			verifyEmission: func(t *testing.T, out string) {
				rgNativeIndexedVerifyManifest(t, out, rgNativeIndexedLinkedModule, files)
				raw, err := os.ReadFile(filepath.Join(out, "src/go/seed/value.rs"))
				body := string(raw)
				if err != nil || strings.Count(body, "let input=std::mem::take(&mut t_") != 2 || strings.Count(body, "std::mem::take(&mut ") != 2 || strings.Count(body, "let input=(t_") != 1 ||
					strings.Contains(body, " = std::mem::take(&mut v_") {
					t.Fatal("actual linked indexed sample selections and retained ordinary fallback", err)
				}
				raw, err = os.ReadFile(filepath.Join(out, "src/go/main.rs"))
				if err != nil || strings.Contains(string(raw), "let input=std::mem::take(") {
					t.Fatal("unrelated caller acquired native indexed parser", err)
				}
				memory, err := os.ReadFile(filepath.Join(out, "src/go_memory.rs"))
				if err != nil || !bytes.Equal(memory, []byte(genericMemoryRuntime)) {
					t.Fatal("changed generic memory runtime", err)
				}
			}}
	})
}

func TestTypedIRNativeIndexedStringParseUintOrdinaryMappedPlainInverse(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	emit := func(mapped bool) map[string][]byte {
		t.Helper()
		root, _, _ := rgNativeIndexedFixture(t)
		p, err := loadTypedIR(root, ".", "omit")
		if err != nil || p == nil {
			t.Fatal("actual ordinary checked indexed source", err)
		}
		q, stock, err := typedIRErrorsJoinPrepareOrdinary(p)
		if err != nil || q == nil || stock == nil || !stock.matches(p, q) || verifyTypedIR(p) != nil {
			t.Fatal("actual prepared source/stock", err)
		}
		fmtAsset, err := typedIRFmtRuntimeAssets(p.Compiler)
		if err != nil {
			t.Fatal(err)
		}
		if mapped {
			capture, err := newTypedIRRustSourceMapCapture(p, q.familyBindings)
			if err != nil {
				t.Fatal(err)
			}
			if err = emitTypedIR(p, q, capture); err != nil {
				t.Fatal(err)
			}
		} else if err = emitTypedIR(p, q); err != nil {
			t.Fatal(err)
		}
		files := p.Compiler.files
		if !bytes.Equal(files["src/go_parse_uint_core.rs"], typedIRParseUintCoreRust) ||
			!bytes.Equal(files["src/go_memory.rs"], []byte(genericMemoryRuntime)) || !bytes.Equal(files["src/go_fmt_scalar.rs"], fmtAsset) ||
			!bytes.Equal(files["src/go_interface_std.rs"], typedIRInterfaceStdRuntime) {
			t.Fatal("indexed sample changed existing runtime assets")
		}
		return files
	}
	plain, mapped := emit(false), emit(true)
	raw, ok := mapped[typedIRRustSourceMapPath]
	if !ok || len(raw) == 0 || len(mapped) != len(plain)+1 || plain[typedIRRustSourceMapPath] != nil {
		t.Fatal("different optional indexed sample source map")
	}
	for path, body := range plain {
		if !bytes.Equal(mapped[path], body) {
			t.Fatal("different actual plain/mapped output", path)
		}
	}
	m, err := typedIRRustSourceMapDecode(raw)
	if err != nil || m.Scope != "emitted" || len(m.Ownership.Files) != len(plain) {
		t.Fatal("different map/ownership", err)
	}
	owners := map[string]bool{}
	for _, o := range m.Ownership.Files {
		b, ok := plain[o.Path]
		if !ok || owners[o.Path] || o.Bytes != int64(len(b)) || o.SHA256 != typedIRManualDigest(b) {
			t.Fatal("different actual final owner bytes", o.Path)
		}
		owners[o.Path] = true
	}
	want := map[string]int{"ReadAt": 1, "SmallAt": 1, "KeepSample": 0}
	seen := map[string]bool{}
	for _, f := range m.Files {
		if f.Path != "src/go/seed/value.rs" {
			continue
		}
		body := mapped[f.Path]
		if len(body) == 0 || f.SHA256 != typedIRManualDigest(body) {
			t.Fatal("different final emitted seed file")
		}
		for _, r := range f.Ranges {
			if r.GoFile != "seed/value.go" || r.GoSHA256 != typedIRManualDigest([]byte(rgNativeIndexedLinkedSeed)) ||
				r.Ownership != typedIRRustDiagnosticGeneratedBody || r.GoStart < 0 || r.GoEnd > len(rgNativeIndexedLinkedSeed) || r.GoStart >= r.GoEnd ||
				r.Start < 0 || r.End > len(body) || r.Start >= r.End {
				t.Fatal("different actual final indexed source range", r)
			}
			goBody := rgNativeIndexedLinkedSeed[r.GoStart:r.GoEnd]
			rustBody := string(body[r.Start:r.End])
			name := ""
			for fn := range want {
				if strings.HasPrefix(goBody, "func "+fn+"(") {
					name = fn
					break
				}
			}
			if name == "" || seen[name] || !strings.Contains(r.DeclarationID, "#"+name) || strings.Count(rustBody, "std::mem::take(&mut ") != want[name] ||
				strings.Count(rustBody, "let input=(") != 1-want[name] {
				t.Fatal("different final actual indexed selected/fallback source range", name, r)
			}
			seen[name] = true
		}
	}
	if len(seen) != len(want) {
		t.Fatal("incomplete actual final indexed source range census", seen)
	}
}

func rgNativeIndexedOsArgsFixture(t *testing.T) (string, map[string][]byte, map[string]string) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil || !filepath.IsAbs(base) {
		t.Fatal(err)
	}
	root := filepath.Join(base, "source")
	typedIRFlagOrdinaryFixture(t, root, typedIRFlagRedundantMain)
	if err = os.WriteFile(filepath.Join(root, "value", "value.go"), []byte(typedIRFlagRedundantValue), 0600); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"main.go": typedIRFlagRedundantMain, "value/value.go": typedIRFlagRedundantValue}
	inputs := map[string][]byte{filepath.Join(root, "go.mod"): []byte(typedIRFlagOrdinaryMod)}
	for k, v := range files {
		inputs[filepath.Join(root, filepath.FromSlash(k))] = []byte(v)
	}
	return root, inputs, files
}

func TestTypedIRNativeIndexedStringParseUintActualOsArgsLinkedParity(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	root, _, _ := rgNativeIndexedOsArgsFixture(t)
	p, err := loadTypedIR(root, ".", "omit")
	if err != nil || p == nil {
		t.Fatal("actual retained ordinary os.Args source", err)
	}
	q, stock, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || q == nil || stock == nil || stock.flagBool == nil || stock.processExit == nil || stock.processExit.args == nil || verifyTypedIR(p) != nil {
		t.Fatal("actual retained combined flag/Args and native owner", err)
	}
	f := readableStraightActualFunction(t, p, "main")
	sites := rgNativeIndexedSites(t, p, q, f)
	if len(sites) != 1 {
		t.Fatal("exact actual os.Args indexed parser call")
	}
	at := sites[0]
	s := typedIRNativeIndexedStringSampleFor(at.e, *at.op)
	if s == nil || s.proc != stock.processExit.args || s.procSite.expr != s.descriptor || s.procSite.result != s.descriptorLoad.op.Results[0] ||
		s.local != nil || s.slot != 0 || s.receipt != nil || s.contract != nil || s.provider != nil || s.owner != q.nativeNumError ||
		stock.processExit.args.flagObserver != stock.flagBool {
		t.Fatal("actual os.Args native owned source must not invent a lazy returned error family", s)
	}
	if prepareTypedIRNativeIndexedStringEmission(at.e, nil, nil, nil) == nil {
		t.Fatal("actual retained os.Args one-row transaction")
	}
	// Actual process source/IR receipt is already a separate stock owner;
	// copying its recorded site must not grant a fresh native move.
	original := s.proc.physical[f][s.symbolPlace.ID]
	changed := original
	changed.index++
	s.proc.physical[f][s.symbolPlace.ID] = changed
	refused := typedIRNativeIndexedStringSampleFor(at.e, *at.op)
	s.proc.physical[f][s.symbolPlace.ID] = original
	if refused != nil || !s.revalidate(at.e) {
		t.Fatal("copied retained os.Args receipt accepted or original not restored")
	}
	rgNativeIndexedCheckOwner(t, p, q)
	old := at.e
	old.ownedStringLastUseEnabled = false
	legacy, err := old.function(f)
	if err != nil {
		t.Fatal(err)
	}
	selected, err := at.e.function(f)
	before := "let input=(" + at.e.value(s.value) + ").clone();"
	after := "let input=std::mem::take(&mut " + at.e.value(s.value) + ");"
	if err != nil || strings.Count(legacy, before) != 1 || strings.Count(selected, after) != 1 ||
		strings.Replace(selected, after, before, 1) != legacy {
		t.Fatal("different entire actual process Args function inverse", err)
	}
	rows := []typedIRNumericParityArgvCase{
		{name: "decimal", args: []string{"255"}, status: 0, stdout: "number:ff\n"},
		{name: "max", args: []string{"18446744073709551615"}, status: 0, stdout: "number:ffffffffffffffff\n"},
		{name: "overflow", args: []string{"18446744073709551616!"}, status: 1, stdout: "invalid\n"},
		{name: "syntax", args: []string{"wrong"}, status: 1, stdout: "invalid\n"},
		{name: "raw-invalid", args: []string{"\xff\n"}, status: 1, stdout: "invalid\n"},
		{name: "missing", status: 1, stdout: "need value\n"},
		{name: "flag", args: []string{"-show"}, status: 0, stdout: "ready\n"},
		{name: "help", args: []string{"-help"}, status: 0, stderr: "Usage of before:\n  -show\n    \tshow marker\n"},
		{name: "invalid-flag", args: []string{"-show=wrong"}, status: 2, stderr: "invalid boolean value \"wrong\" for -show: parse error\nUsage of before:\n  -show\n    \tshow marker\n"},
	}
	empty := ""
	typedIRNumericProductionParityCheckedFixtureMode(t, "", "", nil, 0, "", &empty, true, func(t *testing.T) typedIRNumericParityArchiveFixture {
		root, inputs, files := rgNativeIndexedOsArgsFixture(t)
		return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/main.rs", linkedRust: []string{"src/go/main.rs", "src/go/value/value.rs"},
			ordinaryArgvMatrix: &typedIRNumericParityArgvMatrix{argv0: "before", rows: rows},
			verifyEmission: func(t *testing.T, out string) {
				rgNativeIndexedVerifyManifest(t, out, "example.invalid/typed-flag-command", files)
				raw, err := os.ReadFile(filepath.Join(out, "src/go/main.rs"))
				body := string(raw)
				if err != nil || strings.Count(body, "let input=std::mem::take(&mut t_") != 1 || strings.Count(body, "let input=(t_") != 0 {
					t.Fatal("actual linked process Args native consumer not exact", err)
				}
				raw, err = os.ReadFile(filepath.Join(out, "go2rust-stock-flag-bool.json"))
				var flag struct {
					Schema     string
					Shared     string `json:"shared_args_proof"`
					Operations []string
					Order      []string `json:"startup_action_order"`
				}
				if err != nil || json.Unmarshal(raw, &flag) != nil || flag.Schema != "go2rust-stock-flag-bool/v1" || len(flag.Shared) != 64 ||
					!reflect.DeepEqual(flag.Operations, []string{"flag.Bool(string,bool,string)*bool", "flag.Parse()"}) ||
					!reflect.DeepEqual(flag.Order, []string{"iter", "flag"}) {
					t.Fatal("different existing retained flag/Args receipt", err)
				}
			}}
	})
}
