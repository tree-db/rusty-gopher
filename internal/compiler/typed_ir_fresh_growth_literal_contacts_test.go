package compiler

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

// Go byte/string literal spelling is data, not the private method.
const typedIRFreshGrowthLiteralOnlySource = "package main\nfunc main(){\n" +
	" println(\".append_values_fresh_root(\")\n" +
	" println(" + "`raw \".append_values_fresh_root(\" \\ unchanged`" + ")\n" +
	" println(\"\\xff\\x00quoted \\\".append_values_fresh_root(\\\"\\\\\")\n" +
	"}\n"

const typedIRFreshGrowthLiteralOnlyTape = ".append_values_fresh_root(\n" +
	"raw \".append_values_fresh_root(\" \\ unchanged\n" +
	"\xff\x00quoted \".append_values_fresh_root(\"\\\n"

const typedIRFreshGrowthMixedLiteralSource = "package main\n" +
	"func outside(){println(" + "`outside .append_values_fresh_root(`" + ")}\n" +
	"func main(){\n" +
	" println(\"before .append_values_fresh_root(\")\n" +
	" a:=[]int{3}; a=append(a,4)\n" +
	" println(\"after .append_values_fresh_root(\",len(a),a[0],a[1])\n" +
	" outside()\n" +
	"}\n"

const typedIRFreshGrowthMixedLiteralTape = "before .append_values_fresh_root(\n" +
	"after .append_values_fresh_root( 2 3 4\noutside .append_values_fresh_root(\n"

func typedIRFreshGrowthLiteralContactOffsets(t *testing.T, raw string, want ...int) {
	t.Helper()
	got, err := typedIRFreshGrowthContacts(raw)
	if err != nil || len(got) != len(want) || len(want) != 0 && !reflect.DeepEqual(got, want) {
		t.Fatalf("different executable identifier offsets: %v want %v: %v", got, want, err)
	}
}

func TestTypedIRFreshGrowthExplicitHeapLiteralOnlyNativeParity(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p, q := typedIRFreshGrowthTestProgram(t, typedIRFreshGrowthLiteralOnlySource, true)
	e := irRustEmitter{p: p, interfaces: q}
	if newTypedIRFreshGrowthPlan(e) == nil || len(typedIRFreshGrowthTestRows(t, e)) != 0 {
		t.Fatal("literal data did not exercise actual explicit heap no-demand owner")
	}
	if err := emitTypedIR(p, q); err != nil {
		t.Fatal("ordinary explicit heap literal-only product", err)
	}
	out := p.Compiler.files
	main := string(out["src/go/main.rs"])
	if strings.Count(main, typedIRFreshGrowthNewToken) != 3 {
		t.Fatal("actual generated literal data did not exercise old textual census")
	}
	for path, raw := range out {
		if strings.HasSuffix(path, ".rs") && path != "src/go_memory.rs" {
			typedIRFreshGrowthLiteralContactOffsets(t, string(raw))
		}
	}
	memory := out["src/go_memory.rs"]
	if len(memory) == 0 || bytes.Contains(memory, []byte("append_values_fresh_root")) {
		t.Fatal("literal-only product installed new method")
	}
	next, ok := typedIRFreshGrowthRuntime(string(memory))
	destination := typedIRFreshGrowthTestDestinationOnlyAsset(t,next)
	if !ok || strings.Replace(destination, typedIRFreshGrowthNewMethod, "", 1) != string(memory) ||
		strings.Count(string(memory), typedIRFreshGrowthOldMethod) != 1 {
		t.Fatal("literal-only product altered prior memory inverse")
	}
	typedIRNumericProductionParityExactHeapSourceFirst(t, "example.invalid/fresh-growth-literal-only", func(*testing.T) string {
		return typedIRFreshGrowthLiteralOnlySource
	}, "", typedIRFreshGrowthLiteralOnlyTape)
}

func TestTypedIRFreshGrowthExplicitHeapMixedLiteralNativeParity(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p, q := typedIRFreshGrowthTestProgram(t, typedIRFreshGrowthMixedLiteralSource, true)
	e := irRustEmitter{p: p, interfaces: q}
	if newTypedIRFreshGrowthPlan(e) == nil || !reflect.DeepEqual(typedIRFreshGrowthTestRows(t, e), map[string]int{"main": 1}) {
		t.Fatal("literal plus actual int append did not exercise original row authority")
	}
	main := readableStraightActualFunction(t, p, "main")
	outside := readableStraightActualFunction(t, p, "outside")
	if err := emitTypedIR(p, q); err != nil {
		t.Fatal("ordinary explicit heap mixed literal/product", err)
	}
	mainBody := readableStraightFunctionText(t, p, main)
	outsideBody := readableStraightFunctionText(t, p, outside)
	// Old blind substring counting saw all four spellings as methods.
	if strings.Count(mainBody, typedIRFreshGrowthNewToken) != 3 ||
		strings.Count(outsideBody, typedIRFreshGrowthNewToken) != 1 {
		t.Fatal("actual body data did not exercise old textual collision")
	}
	contacts, err := typedIRFreshGrowthContacts(mainBody)
	if err != nil || len(contacts) != 1 || contacts[0] == 0 || mainBody[contacts[0]-1] != '.' ||
		!strings.HasPrefix(mainBody[contacts[0]:], "append_values_fresh_root(") {
		t.Fatal("actual selected method identity", contacts, err)
	}
	typedIRFreshGrowthLiteralContactOffsets(t, outsideBody)
	census := 0
	for path, raw := range p.Compiler.files {
		if strings.HasSuffix(path, ".rs") && path != "src/go_memory.rs" {
			ids, err := typedIRFreshGrowthContacts(string(raw))
			if err != nil {
				t.Fatal("different actual final lexical contacts", path, err)
			}
			census += len(ids)
		}
	}
	if census != 1 {
		t.Fatal("different final executable contact census", census)
	}
	memory := string(p.Compiler.files["src/go_memory.rs"])
	destination := typedIRFreshGrowthTestDestinationOnlyAsset(t,memory)
	prior := strings.Replace(destination, typedIRFreshGrowthNewMethod, "", 1)
	candidate, ok := typedIRFreshGrowthRuntime(prior)
	if !ok || candidate != memory || strings.Count(destination, typedIRFreshGrowthNewMethod) != 1 {
		t.Fatal("actual mixed output asset inverse")
	}
	typedIRNumericProductionParityExactHeapSourceFirst(t, "example.invalid/fresh-growth-mixed-literal", func(*testing.T) string {
		return typedIRFreshGrowthMixedLiteralSource
	}, "", typedIRFreshGrowthMixedLiteralTape)
}

func TestTypedIRFreshGrowthExecutableIdentifierLexicalBoundaries(t *testing.T) {
	// Actual byte offsets, not textual count. Retain nested comments,
	// CR-only line comment, escaped byte/normal literals, exact raw
	// delimiter, Unicode identifier boundary, char and lifetime.
	masked := "// .append_values_fresh_root(\r still comment .append_values_fresh_root(\n" +
		"/* .append_values_fresh_root( /* nested .append_values_fresh_root( */ end */\n" +
		"let a = b\"escaped \\\".append_values_fresh_root(\\\"\\\\\";\n" +
		"let b = \"text .append_values_fresh_root(\";\n" +
		"let c = r###\"inner \"## .append_values_fresh_root(\"###;\n" +
		"let d = br##\".append_values_fresh_root(\"##;\n" +
		"let e = cr#\".append_values_fresh_root(\"#;\n" +
		"let _ = '\\''; let _ = b'\\x2e'; let _ = 'λ';\n" +
		"let _ : &'life str; let append_values_fresh_root_more=0;\n" +
		"let append_values_fresh_rooté=1; let éappend_values_fresh_root=2;\n" +
		"let _append_values_fresh_root=3;\n"
	typedIRFreshGrowthLiteralContactOffsets(t, masked)
	const methodPrefix = "let a = s."
	const identifier = "append_values_fresh_root"
	method := methodPrefix + identifier + "(v,g);\n"
	const assocPrefix = "let call = Slice::"
	assoc := assocPrefix + identifier + ";\n"
	const rawPrefix = "let raw = r#"
	rawID := rawPrefix + identifier + ";\n"
	code := masked + method + assoc + rawID
	typedIRFreshGrowthLiteralContactOffsets(t, code, len(masked)+len(methodPrefix),
		len(masked)+len(method)+len(assocPrefix),
		len(masked)+len(method)+len(assoc)+len(rawPrefix))
	for _, malformed := range []string{
		"let a = \"unterminated .append_values_fresh_root(",
		"let a = br##\"unterminated .append_values_fresh_root(\"#",
		"/* .append_values_fresh_root( /* nested */",
	} {
		if got, err := typedIRFreshGrowthContacts(malformed); err == nil || len(got) != 0 {
			t.Fatal("malformed lexical context acquired candidate contact", got, err)
		}
	}
	// Independent old focused lexer retains its extent ceiling; used
	// whole emitted file must not inherit that unrelated bound.
	large := "/*" + strings.Repeat("x", (512<<10)+7) + "\n.append_values_fresh_root(*/\n" +
		"let text = r#\".append_values_fresh_root(\"#;\n"
	if _, err := typedIRRustCodeOnly(large); err == nil {
		t.Fatal("old focused lexical bound changed")
	}
	typedIRFreshGrowthLiteralContactOffsets(t, large+method, len(large)+len(methodPrefix))
}

func TestTypedIRFreshGrowthLiteralAwareExactBodyAndFinalContacts(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p, q := typedIRFreshGrowthTestProgram(t, typedIRFreshGrowthMixedLiteralSource, true)
	base := irRustEmitter{p: p, interfaces: q}
	plan := newTypedIRFreshGrowthPlan(base)
	if plan == nil {
		t.Fatal("actual explicit heap contact plan")
	}
	e := base
	e.freshGrowth = plan
	f := readableStraightActualFunction(t, p, "main")
	outside := readableStraightActualFunction(t, p, "outside")
	body, err := e.function(f)
	if err != nil || len(plan.rows[f]) != 1 {
		t.Fatal("actual mixed body", err)
	}
	side, err := e.function(outside)
	if err != nil || len(plan.rows[outside]) != 0 {
		t.Fatal("actual independently emitted literal-only body", err)
	}
	row := plan.rows[f][0]
	ids, err := typedIRFreshGrowthContacts(body)
	if err != nil || len(ids) != 1 || ids[0] != row.start+strings.Index(row.new, typedIRFreshGrowthNewToken)+1 {
		t.Fatal("different actual exact row identifier offset", ids, err)
	}
	inverse, ok := typedIRFreshGrowthBodyInverse(plan.rows[f], body)
	actualLegacy, err := base.function(f)
	if !ok || err != nil || inverse != actualLegacy || strings.Count(inverse, typedIRFreshGrowthNewToken) != 2 ||
		strings.Count(inverse, typedIRFreshGrowthOldToken) != 1 {
		t.Fatal("literal-aware inverse differs from independent legacy emission", err)
	}
	// Non-executable copied text remains exact in row-only inverse.
	tail := "\n/* .append_values_fresh_root( */\nconst TEST_TEXT: &[u8]=b\".append_values_fresh_root(\";\n" +
		"const TEST_RAW: &[u8]=br#\".append_values_fresh_root(\"#;\n"
	if got, ok := typedIRFreshGrowthBodyInverse(plan.rows[f], body+tail); !ok || got != actualLegacy+tail {
		t.Fatal("innocent Rust data altered exact body inverse")
	}
	for _, unowned := range []string{
		"\nlet x = s.append_values_fresh_root(v,g);\n",
		"\nlet x = Slice::append_values_fresh_root;\n",
		"\nlet x = r#append_values_fresh_root;\n",
	} {
		if _, ok := typedIRFreshGrowthBodyInverse(plan.rows[f], body+unowned); ok {
			t.Fatal("unowned executable identifier allowed in copied body")
		}
		if err := plan.recordBody(outside, "src/go/main.rs", 0, side+unowned); err == nil {
			t.Fatal("unowned executable identifier allowed in zero-row body")
		}
	}
	const path = "src/go/main.rs"
	prefix := "// independent literal .append_values_fresh_root(\n"
	if err := plan.recordBody(f, path, len(prefix), body); err != nil {
		t.Fatal("actual mixed row body receipt", err)
	}
	if err := plan.recordBody(outside, path, len(prefix)+len(body), side); err != nil {
		t.Fatal("actual zero-row literal body rejected", err)
	}
	original := []byte(genericMemoryRuntime)
	out := map[string][]byte{
		path:                 []byte(prefix + body + side + tail),
		"src/go_memory.rs":   bytes.Clone(original),
		"src/go/innocent.rs": []byte(tail),
	}
	sealed := plan.bodies[f]
	moved := sealed
	moved.start++
	plan.bodies[f] = moved
	if err = plan.finish(e, out); err == nil || plan.finished || !bytes.Equal(out["src/go_memory.rs"], original) {
		t.Fatal("copied body offset installed memory", err)
	}
	plan.bodies[f] = sealed
	out["src/go/unowned.rs"] = []byte("fn other(){s.append_values_fresh_root(v,g);}\n")
	if err = plan.finish(e, out); err == nil || plan.finished || !bytes.Equal(out["src/go_memory.rs"], original) {
		t.Fatal("unowned actual final identifier installed memory", err)
	}
	delete(out, "src/go/unowned.rs")
	// Keep the sealed body's exact bytes and physical starting offset,
	// but mask it in the containing output using a same-length comment
	// prefix. An unowned executable name elsewhere keeps the global
	// total at exactly one. Only the final path/offset rejoin catches it.
	unchangedFile := out[path]
	hiddenPrefix := "/*" + prefix[2:]
	hidden := hiddenPrefix + body + "*/\n" + side + tail
	if len(hiddenPrefix) != len(prefix) || hidden[sealed.start:sealed.start+len(sealed.raw)] != sealed.raw {
		t.Fatal("adverse control changed sealed body placement")
	}
	out[path] = []byte(hidden)
	out["src/go/unowned.rs"] = []byte("fn other(){s.append_values_fresh_root(v,g);}\n")
	typedIRFreshGrowthLiteralContactOffsets(t, hidden)
	typedIRFreshGrowthLiteralContactOffsets(t, string(out["src/go/unowned.rs"]), len("fn other(){s."))
	if err = plan.finish(e, out); err == nil || plan.finished || !bytes.Equal(out["src/go_memory.rs"], original) {
		t.Fatal("same-count code contact at unowned path installed memory", err)
	}
	out[path] = unchangedFile
	delete(out, "src/go/unowned.rs")
	// Same total executable contact count cannot bypass origin.
	saved := out[path]
	at := len(prefix) + ids[0]
	shifted := string(saved[:at]) + "append_values" + string(saved[at+len("append_values_fresh_root"):])
	out[path] = []byte(shifted)
	out["src/go/unowned.rs"] = []byte("fn other(){s.append_values_fresh_root(v,g);}\n")
	if err = plan.finish(e, out); err == nil || plan.finished || !bytes.Equal(out["src/go_memory.rs"], original) {
		t.Fatal("relocated sole final contact installed memory", err)
	}
	out[path] = saved
	delete(out, "src/go/unowned.rs")
	want, ok := typedIRFreshGrowthRuntime(genericMemoryRuntime)
	if err = plan.finish(e, out); err != nil || !ok || !plan.finished || string(out["src/go_memory.rs"]) != want ||
		!bytes.Equal(out[path], saved) || !bytes.Equal(out["src/go/innocent.rs"], []byte(tail)) {
		t.Fatal("restored actual method and harmless data did not rejoin", err)
	}
	// Independent zero-demand plan refuses executable name, passes data.
	p, q = typedIRFreshGrowthTestProgram(t, typedIRFreshGrowthLiteralOnlySource, true)
	e = irRustEmitter{p: p, interfaces: q}
	plan = newTypedIRFreshGrowthPlan(e)
	if plan == nil {
		t.Fatal("actual zero-demand private plan")
	}
	e.freshGrowth = plan
	out = map[string][]byte{
		"src/go/main.rs":   []byte(tail),
		"src/go_memory.rs": bytes.Clone(original),
	}
	out["src/go/unowned.rs"] = []byte("fn other(){let _ = Slice::append_values_fresh_root;}\n")
	if err := plan.finish(e, out); err == nil || plan.finished || !bytes.Equal(out["src/go_memory.rs"], original) {
		t.Fatal("zero-row unowned executable contact installed memory", err)
	}
	delete(out, "src/go/unowned.rs")
	if err := plan.finish(e, out); err != nil || !plan.finished || !bytes.Equal(out["src/go_memory.rs"], original) {
		t.Fatal("zero-row literal data did not preserve original asset", err)
	}
}
