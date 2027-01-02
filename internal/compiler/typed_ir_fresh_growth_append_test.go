package compiler

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// The append argument callbacks update the old backing before the append
// itself ever reads its prefix. The offset view is full, so growth must
// detach the new result. A different call through the very same two-value
// helper retains the spare backing and its hidden tail.
const typedIRFreshGrowthFreshSource = `package main
func one(a []int, x int) []int { return append(a, x) }
func two(a []int, x, y int) []int { return append(a, x, y) }
func change(a []int, x, result int) int { a[0]=x; a[1]++; return result }
func sampled(a, alias []int) []int {
    return append(a,change(alias,50,7),change(alias,60,8))
}
func twice(a []int, x, y int) []int {
    a=append(a,x)
    return append(a,y)
}
func main(){
    whole:=[]int{10,20,30,40}
    old:=whole[1:3:3]
    alias:=whole[1:3:4]
    grown:=sampled(old,alias)
    println("growth",len(grown),cap(grown),grown[0],grown[1],grown[2],grown[3],old[0],old[1],whole[0],whole[3])
    old[0]=70
    grown[1]=80
    println("detached",old[0],alias[0],grown[0],old[1],alias[1],grown[1])
    spare:=make([]int,2,6)
    spare[0]=1;spare[1]=2
    visible:=spare[:6]
    same:=two(spare,9,10)
    same[0]=88
    visible[2]=31
    println("spare",len(same),cap(same),len(spare),cap(spare),visible[0],same[2],same[3],visible[4],visible[5])
    three:=[]int{1,2,3}
    five:=two(three,4,5)
    full:=five[:cap(five)]
    five[0]=90
    println("tail",len(five),cap(five),full[0],full[1],full[2],full[3],full[4],full[5],three[0])
    var absent []int
    unchanged:=append(absent)
    first:=one(absent,-7)
    println("nil",absent==nil,unchanged==nil,first==nil,len(first),cap(first),first[0])
    again:=twice([]int{4},5,6)
    all:=again[:cap(again)]
    println("twice",len(again),cap(again),all[0],all[1],all[2],all[3])
}
`

const typedIRFreshGrowthFreshTape = "growth 4 4 60 32 7 8 60 32 10 40\n" +
	"detached 70 70 60 32 32 80\n" +
	"spare 4 6 2 6 88 31 10 0 0\n" +
	"tail 5 6 90 2 3 4 5 0 1\n" +
	"nil true true false 1 1 -7\n" +
	"twice 3 4 4 5 6 0\n"

// All these legal Go operations have an existing different element or
// spread/zero-value renderer. An authenticated heap table does not make
// them actual canonical predeclared int nonspread append contacts.
const typedIRFreshGrowthFallbackSource = `package main
type count int
func wide(a []int64,v int64)[]int64{return append(a,v)}
func nominal(a []count,v count)[]count{return append(a,v)}
func text(a []string,v string)[]string{return append(a,v)}
func spread(a,b []int)[]int{return append(a,b...)}
func none(a []int)[]int{return append(a)}
func main(){
    a:=wide([]int64{8},-9)
    b:=nominal([]count{11},12)
    c:=text([]string{"first"},"a\xff\x00")
    var empty []int
    d:=spread([]int{21},[]int{22,23})
    println(len(a),cap(a),a[0],a[1],len(b),cap(b),b[0],b[1])
    println(len(c),c[0],c[1])
    println(len(d),cap(d),d[0],d[1],d[2],none(empty)==nil)
}
`
const typedIRFreshGrowthFallbackTape = "2 2 8 -9 2 2 11 12\n2 first a\xff\x00\n3 3 21 22 23 true\n"

const typedIRFreshGrowthDefaultSource = `package main
var maintained []int
func push(v int){maintained=append(maintained,v)}
func main(){push(3);push(4);println(len(maintained),cap(maintained),maintained[0],maintained[1])}
`

func typedIRFreshGrowthTestProgram(t *testing.T, source string, heap bool) (*IRProgram, *typedIRInterfacePlanner) {
	t.Helper()
	p := readableStraightActualSource(t, source)
	if p.StockProfile == nil || p.Compiler.heapClasses != "" || p.Compiler.heapProfileName != "" || p.constantEarlyReturnExplicitAppend {
		t.Fatal("different original ordinary source profile")
	}
	if heap {
		// Same authenticated SDK input path as the real explicit loader.
		// Read/validate environment before assigning any candidate profile.
		t.Setenv("PATH", filepath.Join(runtime.GOROOT(), "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
		t.Setenv("GOENV", "off")
		t.Setenv("GOFLAGS", "")
		t.Setenv("GOEXPERIMENT", "")
		t.Setenv("GOTOOLCHAIN", "local")
		driver, e := exec.LookPath("go")
		if e != nil || driver != filepath.Join(runtime.GOROOT(), "bin", "go") {
			t.Fatal("different actual Go driver", e)
		}
		env, e := exec.Command(driver, "env", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "GOEXPERIMENT", "GOFLAGS", "GOROOT").Output()
		if e != nil || string(env) != "go1.26.3\nlinux\namd64\nv1\n\n\n"+runtime.GOROOT()+"\n" {
			t.Fatal("different effective authenticated heap target", e, string(env))
		}
		classes, receipt, flag, root := loadHeapProfile(p.Compiler.root, heapMode)
		if len(receipt) == 0 || flag != heapBuildFlag || root != runtime.GOROOT() ||
			p.StockProfile.GoRoot != root || typedIRManualDigest([]byte(classes)) != typedIRFreshGrowthHeapClassesSHA {
			t.Fatal("different actual heap source/classes receipt")
		}
		p.Compiler.heapClasses = classes
		p.Compiler.heapGoRoot = root
		p.Compiler.heapProfileName = heapMode
		p.constantEarlyReturnExplicitAppend = true
	}
	q, s, e := typedIRErrorsJoinPrepareOrdinary(p)
	if e != nil || q == nil || s == nil || !s.matches(p, q) || verifyTypedIR(p) != nil || p.checkSourceSnapshot() != nil {
		t.Fatal("different actual checked ordinary append graph", e)
	}
	return p, q
}

func typedIRFreshGrowthTestRows(t *testing.T, e irRustEmitter) map[string]int {
	t.Helper()
	got := map[string]int{}
	for _, f := range e.p.Functions {
		if f == nil || f.Decl == nil || f.Decl.Name == nil {
			continue
		}
		for _, b := range f.Blocks[1:] {
			for j, i := range b.Instrs {
				if i.Op != IRAppend {
					continue
				}
				a := e
				a.fn, a.block, a.instructionIndex = f, b.ID, j
				row, ok := typedIRFreshGrowthOldRow(a, i)
				if ok {
					// Actual renderer (not independent guessed code) is the
					// previous complete original row for this sampled IR.
					x, err := a.instruction(i)
					if err != nil || x != row || strings.Count(x, typedIRFreshGrowthOldToken) != 1 ||
						strings.Contains(x, typedIRFreshGrowthNewToken) {
						t.Fatal("different ordinary append row", err)
					}
					got[f.Decl.Name.Name]++
				}
			}
		}
	}
	return got
}

func TestTypedIRFreshGrowthExplicitHeapNativeParity(t *testing.T) {
	typedIRNumericProductionParityExactHeapSourceFirst(t, "example.invalid/ordinary-fresh-int-growth", func(*testing.T) string {
		return typedIRFreshGrowthFreshSource
	}, "", typedIRFreshGrowthFreshTape)
}

func TestTypedIRFreshGrowthExplicitHeapFallbackNativeParity(t *testing.T) {
	typedIRNumericProductionParityExactHeapSourceFirst(t, "example.invalid/ordinary-growth-fallback", func(*testing.T) string {
		return typedIRFreshGrowthFallbackSource
	}, "", typedIRFreshGrowthFallbackTape)
}

func TestTypedIRFreshGrowthActualPhysicalAndAssetInverse(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p, q := typedIRFreshGrowthTestProgram(t, typedIRFreshGrowthFreshSource, true)
	e := irRustEmitter{p: p, interfaces: q}
	want := map[string]int{"one": 1, "two": 1, "sampled": 1, "twice": 2}
	if !typedIRFreshGrowthOrdinaryProfile(e) || !reflect.DeepEqual(typedIRFreshGrowthTestRows(t, e), want) {
		t.Fatal("different actual explicit integer append selection")
	}

	// Exact raw method asset is independently pinned; earlier memory
	// owners may select their independently authenticated variants.
	raw, ok := typedIRFreshGrowthRuntime(genericMemoryRuntime)
	destination := typedIRFreshGrowthTestDestinationOnlyAsset(t,raw)
	if !ok || len(raw) != 32177 || typedIRManualDigest([]byte(raw)) != typedIRFreshGrowthRawRuntimeSHA ||
		strings.Replace(destination, typedIRFreshGrowthNewMethod, "", 1) != genericMemoryRuntime ||
		strings.Count(destination, typedIRFreshGrowthOldMethod) != 1 {
		t.Fatal("different exact fresh root runtime inverse")
	}
	for _, changed := range []string{genericMemoryRuntime + "\n", strings.Replace(genericMemoryRuntime, typedIRFreshGrowthOldMethod, typedIRFreshGrowthOldMethod+"\n", 1), raw} {
		if _, ok := typedIRFreshGrowthRuntime(changed); ok {
			t.Fatal("unproved/copied memory asset acquired another derivation")
		}
	}

	// Preserve source evaluation chronology. Physical append has an
	// actual sampled descriptor before both effectful argument calls;
	// the two scalar call results occur in the original argument order.
	sampled := readableStraightActualFunction(t, p, "sampled")
	count := 0
	for _, b := range sampled.Blocks[1:] {
		for j, i := range b.Instrs {
			if i.Op != IRAppend {
				continue
			}
			count++
			if len(i.Inputs) != 3 {
				t.Fatal("different actual ordered append operands")
			}
			base, bOK := typedIRNoGrowthProducer(sampled, i.Inputs[0])
			left, lOK := typedIRNoGrowthProducer(sampled, i.Inputs[1])
			right, rOK := typedIRNoGrowthProducer(sampled, i.Inputs[2])
			if !bOK || !lOK || !rOK || base.op.Op != IRLoad || left.op.Op != IRCall || right.op.Op != IRCall ||
				base.block != b.ID || left.block != b.ID || right.block != b.ID ||
				!(base.index < left.index && left.index < right.index && right.index < j) ||
				left.op.Symbol == 0 || left.op.Symbol != right.op.Symbol || left.op.Instance != right.op.Instance {
				t.Fatal("different actual argument-before-backing-read chronology")
			}
		}
	}
	if count != 1 {
		t.Fatal("different actual mutation-sampling call")
	}
	frames := map[*IRFunction]IRFunction{}
	for _, f := range p.Functions {
		frames[f] = typedIRInterfaceInventoryCloneBody(f)
	}
	boxes, dynamic, pieces := len(q.boxed), len(q.dynamic), len(q.fmtPieces)
	// This existing explicit heap source profile has no source-map
	// authority; ordinary optional mapping remains a separate control.
	if cap, err := newTypedIRRustSourceMapCapture(p, q.familyBindings); err == nil || cap != nil {
		t.Fatal("explicit heap append acquired unsupported map profile")
	}
	if err := emitTypedIR(p, q); err != nil {
		t.Fatal("actual explicit integer append emission", err)
	}
	if verifyTypedIR(p) != nil || len(frames) != len(p.Functions) || boxes != len(q.boxed) || dynamic != len(q.dynamic) || pieces != len(q.fmtPieces) {
		t.Fatal("fresh growth changed ordinary IR/stock ownership")
	}
	for _, f := range p.Functions {
		if before, ok := frames[f]; !ok || !reflect.DeepEqual(before, typedIRInterfaceInventoryCloneBody(f)) {
			t.Fatal("fresh growth rewrote actual physical IR")
		}
	}
	out := p.Compiler.files
	contacts := 0
	for path, body := range out {
		if path != "src/go_memory.rs" && strings.HasSuffix(path, ".rs") {
			contacts += bytes.Count(body, []byte(typedIRFreshGrowthNewToken))
		}
	}
	if contacts != 5 || out[typedIRRustSourceMapPath] != nil {
		t.Fatal("different actual production contact roster", contacts)
	}
	for name, n := range want {
		f := readableStraightActualFunction(t, p, name)
		body := readableStraightFunctionText(t, p, f)
		if strings.Count(body, typedIRFreshGrowthNewToken) != n || strings.Contains(body, typedIRFreshGrowthOldToken) {
			t.Fatal("different actual production row ownership", name)
		}
	}
	asset := string(out["src/go_memory.rs"])
	destination := typedIRFreshGrowthTestDestinationOnlyAsset(t,asset)
	before := strings.Replace(destination, typedIRFreshGrowthNewMethod, "", 1)
	expected, ok := typedIRFreshGrowthRuntime(before)
	if !ok || asset != expected || strings.Count(destination, typedIRFreshGrowthNewMethod) != 1 ||
		strings.Count(before, typedIRFreshGrowthOldMethod) != 1 || strings.Contains(before, "append_values_fresh_root") {
		t.Fatal("different finalized runtime asset inverse")
	}
}

func TestTypedIRFreshGrowthExactRowAndBodyAdversarial(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p, q := typedIRFreshGrowthTestProgram(t, typedIRFreshGrowthFreshSource, true)
	e := irRustEmitter{p: p, interfaces: q}
	plan := newTypedIRFreshGrowthPlan(e)
	if plan == nil {
		t.Fatal("actual fresh root explicit owner")
	}
	e.freshGrowth = plan
	f := readableStraightActualFunction(t, p, "twice")
	var rowE irRustEmitter
	var rowOp IRInstr
	found := 0
	for _, b := range f.Blocks[1:] {
		for j, i := range b.Instrs {
			if i.Op != IRAppend {
				continue
			}
			found++
			if found == 1 {
				rowE = e
				rowE.fn, rowE.block, rowE.instructionIndex = f, b.ID, j
				rowOp = i
			}
		}
	}
	if found != 2 {
		t.Fatal("different actual two-row transaction fixture")
	}
	old, ok := typedIRFreshGrowthOldRow(rowE, rowOp)
	if !ok {
		t.Fatal("actual old append row")
	}
	// Blocking by an independent frame owner never alters the old row.
	if x, err := plan.row(rowE, rowOp, 0, old, true); err != nil || x != old || len(plan.rows) != 0 {
		t.Fatal("blocked row obtained authority", err)
	}
	if x, err := plan.row(rowE, rowOp, 0, old+"\n", false); err != nil || x != old+"\n" || len(plan.rows) != 0 {
		t.Fatal("inexact old raw row obtained authority", err)
	}
	copied := rowOp
	copied.Inputs = append([]IRValueID(nil), rowOp.Inputs...)
	copied.Symbol = 0
	if x, ok := typedIRFreshGrowthOldRow(rowE, copied); ok || x != "" {
		t.Fatal("copied builtin identity obtained row")
	}
	other := rowE
	other.instructionIndex++
	if _, ok := typedIRFreshGrowthOldRow(other, rowOp); ok {
		t.Fatal("copied physical ordinal obtained row")
	}

	// Real function emission performs both append row captures; the
	// old row is reconstructed through the ordinary physical renderer.
	body, err := e.function(f)
	if err != nil || len(plan.rows[f]) != 2 || strings.Count(body, typedIRFreshGrowthNewToken) != 2 {
		t.Fatal("actual two-row body emission", err)
	}
	rows := plan.rows[f]
	inverse, ok := typedIRFreshGrowthBodyInverse(rows, body)
	if !ok || strings.Count(inverse, typedIRFreshGrowthOldToken) != 2 ||
		strings.ReplaceAll(inverse, typedIRFreshGrowthOldToken, typedIRFreshGrowthNewToken) != body {
		t.Fatal("different complete actual body inverse")
	}
	// Both final old rows equal independent legacy actual emission.
	legacy := e
	legacy.freshGrowth = nil
	expected, err := legacy.function(f)
	if err != nil || inverse != expected {
		t.Fatal("inverse differs from actual original function emission", err)
	}

	// Rejoin the exact sealed original instruction even if a new valid
	// typed operation could itself admit this local runtime identity.
	actual := &f.Blocks[rows[0].e.block].Instrs[rows[0].e.instructionIndex]
	prior := *actual
	changed := prior
	changed.Inputs = append([]IRValueID(nil), prior.Inputs...)
	// Replace just the original physical row span with the distinct
	// second append's span; the old receipt must not rejoin it.
	changed.Span = rows[1].instruction.Span
	*actual = changed
	if _, ok := typedIRFreshGrowthBodyInverse(rows, body); ok {
		*actual = prior
		t.Fatal("stale copied physical append accepted")
	}
	*actual = prior
	if _, ok := typedIRFreshGrowthBodyInverse(rows, body); !ok {
		t.Fatal("restored actual body inverse failed")
	}
	badRows := append([]typedIRFreshGrowthRow(nil), rows...)
	badRows[1].start++
	if _, ok := typedIRFreshGrowthBodyInverse(badRows, body); ok {
		t.Fatal("copied row offset accepted")
	}
	if _, err := plan.row(rows[0].e, rows[0].instruction, rows[0].start, rows[0].old, false); err == nil {
		t.Fatal("duplicate physical row accepted")
	}

	// A second actual frame has two same-type value operands. A swap
	// preserves the generic checked type/SSA graph, but the old sealed
	// emission transaction must reject that stale physical receipt.
	swapPlan := newTypedIRFreshGrowthPlan(legacy)
	if swapPlan == nil {
		t.Fatal("actual distinct two-value owner")
	}
	swapE := legacy
	swapE.freshGrowth = swapPlan
	two := readableStraightActualFunction(t, p, "two")
	swapBody, err := swapE.function(two)
	if err != nil || len(swapPlan.rows[two]) != 1 {
		t.Fatal("actual two-value row", err)
	}
	swap := swapPlan.rows[two][0]
	slot := &two.Blocks[swap.e.block].Instrs[swap.e.instructionIndex]
	original := *slot
	altered := original
	altered.Inputs = append([]IRValueID(nil), original.Inputs...)
	if len(altered.Inputs) != 3 || altered.Inputs[1] == altered.Inputs[2] {
		t.Fatal("actual separate scalar operands")
	}
	altered.Inputs[1], altered.Inputs[2] = altered.Inputs[2], altered.Inputs[1]
	*slot = altered
	ordinary := verifyTypedIR(p)
	_, accepted := typedIRFreshGrowthBodyInverse(swapPlan.rows[two], swapBody)
	*slot = original
	if ordinary != nil || accepted || verifyTypedIR(p) != nil {
		t.Fatal("copied same-type scalar operand remained sealed", ordinary)
	}
	if _, ok := typedIRFreshGrowthBodyInverse(swapPlan.rows[two], swapBody); !ok {
		t.Fatal("restored exact distinct scalar receipt")
	}

	path := "src/go/main.rs"
	prefix := "// exact detached body prefix\n"
	if err = plan.recordBody(f, path, len(prefix), body+"\n"+typedIRFreshGrowthNewToken); err == nil {
		t.Fatal("unowned extra copied body contact accepted")
	}
	if err = plan.recordBody(f, path, len(prefix), body); err != nil {
		t.Fatal(err)
	}
	originalAsset := []byte(genericMemoryRuntime)
	out := map[string][]byte{path: []byte(prefix + body), "src/go_memory.rs": append([]byte(nil), originalAsset...)}
	out[path] = []byte("!" + prefix + body)
	if err = plan.finish(e, out); err == nil || plan.finished || !bytes.Equal(out["src/go_memory.rs"], originalAsset) {
		t.Fatal("shifted body installed asset", err)
	}
	out[path] = []byte(prefix + body)
	badAsset := append(append([]byte(nil), originalAsset...), '\n')
	out["src/go_memory.rs"] = append([]byte(nil), badAsset...)
	if err = plan.finish(e, out); err == nil || plan.finished || !bytes.Equal(out["src/go_memory.rs"], badAsset) {
		t.Fatal("copied memory installed", err)
	}
	out["src/go_memory.rs"] = append([]byte(nil), originalAsset...)
	out["src/go/intruder.rs"] = []byte(typedIRFreshGrowthNewToken)
	if err = plan.finish(e, out); err == nil || plan.finished || !bytes.Equal(out["src/go_memory.rs"], originalAsset) {
		t.Fatal("unowned final contact installed asset", err)
	}
	delete(out, "src/go/intruder.rs")
	valid, ok := typedIRFreshGrowthRuntime(genericMemoryRuntime)
	if err = plan.finish(e, out); err != nil || !ok || !plan.finished || string(out["src/go_memory.rs"]) != valid {
		t.Fatal("restored complete exact final asset", err)
	}
}

func TestTypedIRFreshGrowthProfileAndNoDemand(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p, q := typedIRFreshGrowthTestProgram(t, typedIRFreshGrowthFallbackSource, true)
	e := irRustEmitter{p: p, interfaces: q}
	plan := newTypedIRFreshGrowthPlan(e)
	if plan == nil || len(typedIRFreshGrowthTestRows(t, e)) != 0 {
		t.Fatal("different actual explicit no-demand profile")
	}
	e.freshGrowth = plan
	original := p.Compiler.heapClasses
	p.Compiler.heapClasses = original + " "
	if newTypedIRFreshGrowthPlan(e) != nil {
		t.Fatal("forged heap classes acquired authority")
	}
	p.Compiler.heapClasses = original
	p.constantEarlyReturnExplicitAppend = false
	if newTypedIRFreshGrowthPlan(e) != nil {
		t.Fatal("missing exact explicit profile acquired authority")
	}
	p.constantEarlyReturnExplicitAppend = true
	if newTypedIRFreshGrowthPlan(e) == nil {
		t.Fatal("restored actual explicit profile failed")
	}

	out := map[string][]byte{"src/go_memory.rs": []byte(genericMemoryRuntime)}
	if err := plan.finish(e, out); err != nil || string(out["src/go_memory.rs"]) != genericMemoryRuntime {
		t.Fatal("no-demand transaction changed memory asset", err)
	}
	if err := emitTypedIR(p, q); err != nil {
		t.Fatal("actual explicit no-demand fallback emission", err)
	}
	if strings.Contains(string(p.Compiler.files["src/go_memory.rs"]), "append_values_fresh_root") {
		t.Fatal("non-int/spread/zero-value demand selected fresh method")
	}
	oldValues, oldSpread := 0, 0
	for path, raw := range p.Compiler.files {
		if path != "src/go_memory.rs" && strings.HasSuffix(path, ".rs") {
			if bytes.Contains(raw, []byte(typedIRFreshGrowthNewToken)) {
				t.Fatal("no-demand emitted new method", path)
			}
			oldValues += bytes.Count(raw, []byte(typedIRFreshGrowthOldToken))
			oldSpread += bytes.Count(raw, []byte(".append_slice("))
		}
	}
	if oldValues != 3 || oldSpread != 1 {
		t.Fatal("different existing fallback rows", oldValues, oldSpread)
	}

	// An independently admitted default-profile global self append must
	// keep its actual existing ordinary method and no fresh-root asset.
	p, q = typedIRFreshGrowthTestProgram(t, typedIRFreshGrowthDefaultSource, false)
	e = irRustEmitter{p: p, interfaces: q}
	if newTypedIRFreshGrowthPlan(e) != nil || len(typedIRFreshGrowthTestRows(t, e)) != 0 {
		t.Fatal("default profile acquired explicit integer append candidate")
	}
	capture, err := newTypedIRRustSourceMapCapture(p, q.familyBindings)
	if err != nil {
		t.Fatal("existing ordinary default optional map", err)
	}
	if err = emitTypedIR(p, q, capture); err != nil {
		t.Fatal("existing default global append emission", err)
	}
	if !bytes.Contains(p.Compiler.files["src/go/main.rs"], []byte(typedIRFreshGrowthOldToken)) ||
		bytes.Contains(p.Compiler.files["src/go/main.rs"], []byte(typedIRFreshGrowthNewToken)) ||
		bytes.Contains(p.Compiler.files["src/go_memory.rs"], []byte("append_values_fresh_root")) {
		t.Fatal("default global append changed existing renderer")
	}
	m, err := typedIRRustSourceMapDecode(p.Compiler.files[typedIRRustSourceMapPath])
	if err != nil || m.Scope != "emitted" {
		t.Fatal("existing final default map", err)
	}
	for _, owner := range m.Ownership.Files {
		live, ok := p.Compiler.files[owner.Path]
		if !ok || owner.Bytes != int64(len(live)) || owner.SHA256 != externalSHA(live) {
			t.Fatal("different exact default map owner", owner.Path)
		}
	}

	// The earlier default ordinary local-growth refusal remains atomic.
	p, q = typedIRFreshGrowthTestProgram(t, `package main
func main(){var a []int;a=append(a,1);println(len(a))}
`, false)
	if newTypedIRFreshGrowthPlan(irRustEmitter{p: p, interfaces: q}) != nil {
		t.Fatal("unproved default local append acquired candidate")
	}
	if err = emitTypedIR(p, q); err == nil || !strings.Contains(err.Error(), "append needs the authenticated Go target heap-growth profile") || len(p.Compiler.files) != 0 {
		t.Fatal("unproved default local append changed earlier atomic refusal", err)
	}
}
