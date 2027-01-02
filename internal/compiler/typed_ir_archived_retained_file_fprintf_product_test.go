package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Genuine two authored, locked archive cohorts. No original Gojo claim;
// this is entry-only borrowed blocking File roots, scalar donor calls,
// literal/discarded canonical Fprintf and independent direct lexical Exit.
func TestTypedIRArchivedRetainedFileFprintfProductSourceAndStartup(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	for _, row := range []struct {
		name, main, base, middle string
		role                     borrowedProcessFileRole
	}{
		{"separate-writer", typedIRArchiveFileFprintfEnvelopeMain, typedIRArchiveFileFprintfEnvelopeBase, typedIRArchiveFileFprintfEnvelopeMiddle, borrowedProcessStdout},
		{"captured-opposite-writer", typedIRArchiveFileFprintfEnvelopeMainB, typedIRArchiveFileFprintfEnvelopeBaseB, typedIRArchiveFileFprintfEnvelopeMiddleB, borrowedProcessStderr},
	} {
		t.Run(row.name, func(t *testing.T) {
			variation := archiveTestVariation{main: row.main, base: row.base, middle: row.middle}
			phase, o, _ := typedIRArchiveFileFprintfEnvelopeSource(t, variation)
			inv, e := collectTypedIRInterfaceInventory(phase, o.bindings)
			if e != nil || inv == nil || inv.q.inheritedFile == nil || inv.q.inheritedFile.archive == nil || inv.q.inheritedFile.formatted == nil ||
				len(inv.q.standardUses) != 0 || inv.q.stock != nil || len(phase.Compiler.files) != 0 || inv.validate() != nil {
				t.Fatal("different actual archive discovery phase", e)
			}
			if inv.q.inheritedFile.prepareUses(inv) == nil || len(inv.q.standardUses) != 0 {
				t.Fatal("archived source envelope acquired premature startup use")
			}
			// Independent full actual ordinary graph and stock transaction;
			// no reuse of a provisional planner or source-only receipt.
			archiveTestProfile(t)
			app := archiveTestMakeFixture(t, variation)
			p, e := loadTypedIRWithOrdinaryArchiveIntent(app, ".", "omit", "", "", "", false, nil, "", "", true)
			if e != nil || p == nil || p.archiveSource == nil {
				t.Fatal("actual ordinary archive source", e)
			}
			q, stock, e := typedIRErrorsJoinPrepareOrdinary(p)
			if e != nil || q == nil || stock == nil || q.inheritedFile == nil || q.inheritedFile.archive == nil || q.inheritedFile.formatted == nil || verifyTypedIR(p) != nil {
				t.Fatal("actual archive File/Fprintf stock preparation", e)
			}
			r := q.inheritedFile
			f := r.formatted
			a := r.archive
			if r.sourceOwner != p.Function(p.Entry).Package || r.sourceOwner != a.entry || f.source.archive != a || f.source.sites[0].role != row.role ||
				len(q.standardUses) != 1 || len(q.standardUses[a.entrySource.Type]) != 3 || !q.ownsStandardImport(a.entrySource.Type, r.source.os) ||
				!q.ownsStandardImport(a.entrySource.Type, r.source.io) || !q.ownsStandardImport(a.entrySource.Type, f.source.canonical) ||
				r.revalidate() != nil || len(p.Compiler.files) != 0 {
				t.Fatal("different installed actual archive source/stock owner")
			}
			actions := stock.initializationActions()
			if len(actions) != 2 || actions[0] != stock.iterStartup || actions[1] != r || p.archiveSource.verifyPreparedStartupScope(p, q) != nil {
				t.Fatal("different actual archived native action ownership")
			}
			order, steps, e := p.archiveSource.preparedStockActionProjection(p, q, actions)
			if e != nil || len(order) != 61+3 || len(steps) != 5 {
				t.Fatal("different exact selected stock/source native projection", e, len(order), len(steps))
			}
			seen := map[string]bool{}
			for _, step := range steps {
				if seen[step.Owner] || step.NativeIndex < 0 || step.NativeIndex >= len(order) || order[step.NativeIndex] != step.Owner {
					t.Fatal("different actual projected rank")
				}
				seen[step.Owner] = true
				if step.Kind == "stock-action" {
					if step.Owner == "iter" {
						if step.ActionIndex != 0 || step.NativeIndex != a.iterRank {
							t.Fatal("different iter action")
						}
					} else if step.Owner == "os" {
						if step.ActionIndex != 1 || step.NativeIndex != a.osRank {
							t.Fatal("different File root action")
						}
					} else {
						t.Fatal("extra archive stock action")
					}
				}
			}
			if !seen["iter"] || !seen["os"] || !seen["example.test/base"] || !seen["example.test/middle"] || !seen[variation.mainModulePath()] {
				t.Fatal("incomplete actual projected source/action set")
			}
			deny := func(name string, mutate func() func()) {
				t.Helper()
				restore := mutate()
				bad := r.revalidate()
				restore()
				if bad == nil || r.revalidate() != nil {
					t.Fatal("copied archive source/startup receipt was accepted or original did not restore", name, bad)
				}
			}
			deny("copied envelope identity", func() func() { old := r.archive; c := *old; r.archive = &c; return func() { r.archive = old } })
			deny("copied source entry owner", func() func() {
				old := r.sourceOwner
				for _, x := range a.sources {
					if x.id != a.entry {
						r.sourceOwner = x.id
						break
					}
				}
				return func() { r.sourceOwner = old }
			})
			deny("copied source native rank", func() func() { old := a.osRank; a.osRank = a.iterRank; return func() { a.osRank = old } })
			deny("missing source archive envelope", func() func() {
				old := f.source.archive
				f.source.archive = nil
				return func() { f.source.archive = old }
			})
			site := f.source.sites[0]
			ix := typedIRInheritedCarrierIndexFor(site.frame)
			formatAt, formatOp, ok := ix.def(site.instruction.Inputs[1])
			if !ok || formatOp.Op != IRConst || formatOp.Constant.Kind() != constant.String {
				t.Fatal("missing actual Fprintf format producer")
			}
			packAt, pack, ok := ix.def(site.instruction.Inputs[2])
			if !ok || pack.Op != IRComposite || len(pack.Inputs) != 2 {
				t.Fatal("missing actual Fprintf two-scalar pack")
			}
			deny("copied actual Fprintf format constant", func() func() {
				op := &site.frame.Blocks[formatAt.block].Instrs[formatAt.index]
				old := op.Constant
				op.Constant = constant.MakeString("different")
				return func() { op.Constant = old }
			})
			deny("copied same-type boxed variadic operand order", func() func() {
				op := &site.frame.Blocks[packAt.block].Instrs[packAt.index]
				a, b := op.Inputs[0], op.Inputs[1]
				op.Inputs[0], op.Inputs[1] = b, a
				return func() { op.Inputs[0], op.Inputs[1] = a, b }
			})
			_, boxed, ok := ix.def(pack.Inputs[0])
			if !ok || boxed.Op != IRBox || len(boxed.Inputs) != 1 {
				t.Fatal("missing actual first literal box")
			}
			sampleAt, sample, ok := ix.def(boxed.Inputs[0])
			if !ok || sample.Op != IRConst || sample.Constant == nil {
				t.Fatal("missing actual first scalar literal")
			}
			deny("copied actual same-type Fprintf scalar constant", func() func() {
				op := &site.frame.Blocks[sampleAt.block].Instrs[sampleAt.index]
				old := op.Constant
				if old.Kind() == constant.Int {
					op.Constant = constant.MakeInt64(999)
				} else {
					op.Constant = constant.MakeString("different")
				}
				return func() { op.Constant = old }
			})
			lit, ok := ast.Unparen(site.call.Args[1]).(*ast.BasicLit)
			if !ok {
				t.Fatal("missing actual Fprintf source format literal")
			}
			deny("copied actual Fprintf source literal", func() func() { old := lit.Value; lit.Value = "\"different\""; return func() { lit.Value = old } })
			if e = emitTypedIR(p, q); e != nil {
				t.Fatal("actual archive File/Fprintf source emission", e)
			}
			typedIRCheckArchivedRetainedFileFprintfProductEmitted(t, func(path string) []byte {
				raw := p.Compiler.files[path]
				if raw == nil {
					t.Fatal("missing actual archive emitted member", path)
				}
				return raw
			}, row.role, variation)
		})
	}
}

func TestTypedIRArchivedRetainedFileFprintfProductRefusals(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	base, main := typedIRArchiveFileFprintfEnvelopeBase, typedIRArchiveFileFprintfEnvelopeMain
	formatLine := "fmt.Fprintf(p.sink, \"%s=%d\\n\", \"value\", 7)"
	for _, row := range []struct{ name, base, main, language string }{
		{"same-closure-donor-blank-os", strings.Replace(base, "package base", "package base\nimport _ \"os\"", 1), main, ""},
		{"donor-init", base + "\nfunc init(){}\n", main, ""},
		{"donor-global", base + "\nvar hidden int\n", main, ""},
		{"unowned-donor-division", strings.Replace(base, "n + 1", "n / 1", 1), main, ""},
		{"nonliteral-Fprintf", base, strings.Replace(main, formatLine, "pattern:=\"%s=%d\\n\"; fmt.Fprintf(p.sink,pattern,\"value\",7)", 1), ""},
		{"extra-Fprintf-result", base, strings.Replace(main, formatLine, "n,e:="+formatLine+"; _,_=n,e", 1), ""},
		{"mixed-process-args", base, strings.Replace(main, "proc.Exit(code)", "code += len(proc.Args); proc.Exit(code)", 1), ""},
		{"historical-language", base, main, "1.24"},
	} {
		t.Run(row.name, func(t *testing.T) {
			archiveTestProfile(t)
			app := archiveTestMakeFixture(t, archiveTestVariation{base: row.base, middle: typedIRArchiveFileFprintfEnvelopeMiddle, main: row.main, language: row.language})
			p, e := loadTypedIRWithOrdinaryArchiveIntent(app, ".", "omit", "", "", "", false, nil, "", "", true)
			if e != nil || p == nil || p.archiveSource == nil {
				t.Fatal("valid adjacent archived source", e)
			}
			b, e := prepareTypedIRReachableFunctions(p)
			if e != nil {
				t.Fatal("valid adjacent graph", e)
			}
			if e = lowerTypedIRInstances(p, b); e != nil {
				t.Fatal("valid adjacent lowering", e)
			}
			inv, e := collectTypedIRInterfaceInventory(p, b)
			if inv != nil || e == nil || e.Error() != "ordinary inherited stream requires the actual ordinary command graph" || len(p.Compiler.files) != 0 {
				t.Fatal("outside bounded archive envelope changed old ordinary first refusal", e)
			}
		})
	}
}

func typedIRCheckArchivedRetainedFileFprintfProductEmitted(t *testing.T, read func(string) []byte, role borrowedProcessFileRole, variation archiveTestVariation) {
	t.Helper()
	var file struct {
		Schema, Scope, Startup string
		File, PathError, Errno IRTypeID
		Methods                []struct {
			Type      IRTypeID
			Key       typedIRMethodID
			Operation string
		}
		Roles []struct {
			Role        string
			Ordinal     int
			Block       IRBlockID
			Instruction int
			Place       IRPlaceID
		}
		SelectedStock map[string]string
	}
	if e := json.Unmarshal(read("go2rust-stock-inherited-file.json"), &file); e != nil || file.Schema != "go2rust-retained-inherited-file-archive-neutral/v1" ||
		file.Startup != "actual canonical fmt-to-os Exit owner, prepared iter and os File actions at authenticated native archive ranks; final archive action trace independently required" ||
		file.File == 0 || file.PathError == 0 || file.Errno == 0 || len(file.Methods) != 4 || len(file.Roles) != 3 || len(file.SelectedStock) != 7 {
		t.Fatal("different exact archived retained File prepared receipt", e)
	}
	roots := map[string]bool{}
	for _, x := range file.Roles {
		if x.Block == 0 || x.Place == 0 || roots[x.Role] {
			t.Fatal("different actual numbered root")
		}
		roots[x.Role] = true
	}
	for _, name := range []string{"Stdin", "Stdout", "Stderr"} {
		if !roots[name] {
			t.Fatal("missing actual archived File root", name)
		}
	}
	methods := map[string]bool{}
	for _, x := range file.Methods {
		if x.Type == 0 || x.Key == 0 || methods[x.Operation] {
			t.Fatal("different actual archive dynamic File/Error methods")
		}
		methods[x.Operation] = true
	}
	for _, name := range []string{"(*os.File).Read", "(*os.File).Write", "syscall.Errno.Error", "(*fs.PathError).Error"} {
		if !methods[name] {
			t.Fatal("missing actual archive dynamic method", name)
		}
	}
	var fmtReceipt struct {
		Schema, Scope, Startup string
		WriterKey              typedIRMethodID
		Sites                  []struct {
			Frame        IRSymbolID
			Block        IRBlockID
			Instruction  int
			Writer       IRValueID
			FieldOrdinal int
			Role         string
		}
		AdditionalStock map[string]string
	}
	if e := json.Unmarshal(read("go2rust-stock-retained-file-fprintf.json"), &fmtReceipt); e != nil || fmtReceipt.Schema != "go2rust-retained-file-fprintf-archive-neutral/v1" ||
		fmtReceipt.WriterKey == 0 || len(fmtReceipt.Sites) != 1 || len(fmtReceipt.AdditionalStock) != 6 ||
		fmtReceipt.Startup != "existing canonical fmt-to-os processExit edge, exact scalar stock closure, iter and os File actions at authenticated native archive ranks; final archive action trace independently required" {
		t.Fatal("different exact archive Fprintf prepared receipt", e)
	}
	want := "Stdout"
	if role == borrowedProcessStderr {
		want = "Stderr"
	}
	s := fmtReceipt.Sites[0]
	if s.Role != want || s.Frame == 0 || s.Block == 0 || s.Writer == 0 || s.FieldOrdinal < 0 {
		t.Fatal("different actual archive Fprintf contact")
	}
	for _, name := range []string{"fmt", "internal/fmtsort", "math", "reflect", "strconv", "unicode"} {
		if fmtReceipt.AdditionalStock[name] == "" {
			t.Fatal("different actual additional stock source", name)
		}
	}
	root := read("src/main.rs")
	main := read("src/go/same.rs")
	rootStart := "crate::go_inherited_file::initialize_blocking_numbered_file_roots();"
	iterStart := "crate::go_iter_startup::initialize();"
	if bytes.Count(root, []byte(rootStart)) != 1 || bytes.Count(root, []byte(iterStart)) != 1 || bytes.Index(root, []byte(iterStart)) >= bytes.Index(root, []byte(rootStart)) ||
		bytes.Count(main, []byte("crate::go_inherited_file::root(")) != 3 || bytes.Count(main, []byte("let rg_file_fmt_bytes = crate::go_fmt_scalar::render(")) != 1 ||
		bytes.Count(main, []byte("crate::go_memory::Slice::<u8>::literal(rg_file_fmt_bytes)")) != 1 ||
		bytes.Count(main, []byte(fmt.Sprintf("bind_method::<(crate::go_memory::Slice<u8>,),(i64,crate::go_interface::InterfaceValue)>(crate::go_interface::MethodKey(%d)).expect(\"checked retained File Writer.Write\").call((rg_file_fmt_slice,))", fmtReceipt.WriterKey))) != 1 ||
		bytes.Contains(main, []byte("go_process_stream::")) || bytes.Contains(main, []byte("go_fmt_scalar::print_discard")) ||
		len(read("src/go_inherited_file.rs")) == 0 || len(read("src/go_inherited_file_error.rs")) == 0 {
		t.Fatal("different actual archive File roots/one sampled Writer renderer")
	}
	var startup struct {
		Schema, Root, RustSHA256 string
		EffectiveNativeOrder     []string
		Start, End               int
		Steps                    []typedIRArchivedStartupTraceRow
	}
	if e := json.Unmarshal(read("go2rust-ordinary-archive-stock-actions.json"), &startup); e != nil || startup.Schema != "go2rust-ordinary-archive-stock-actions/v1" || startup.Root != "src/main.rs" ||
		startup.RustSHA256 != externalSHA(root) || startup.Start < 0 || startup.End < startup.Start || startup.End > len(root) || len(startup.Steps) != 5 {
		t.Fatal("different actual archive action trace", e)
	}
	rank := map[string]int{}
	for j, x := range startup.EffectiveNativeOrder {
		if _, ok := rank[x]; ok {
			t.Fatal("duplicate native owner")
		}
		rank[x] = j
	}
	iter, okI := rank["iter"]
	fileRank, okO := rank["os"]
	entry, okM := rank[variation.mainModulePath()]
	if !okI || !okO || !okM || iter >= fileRank || fileRank >= entry {
		t.Fatal("different actual native rank order")
	}
	at, prev := startup.Start, -1
	seen := map[string]bool{}
	for _, step := range startup.Steps {
		if n, ok := rank[step.Owner]; !ok || n != step.NativeIndex || n <= prev || seen[step.Owner] || step.Start != at || step.End < step.Start || step.End > startup.End || step.SHA256 != externalSHA(root[step.Start:step.End]) {
			t.Fatal("different exact actual root trace span", step)
		}
		seen[step.Owner] = true
		at, prev = step.End, step.NativeIndex
		if step.Kind == "stock-action" {
			text := root[step.Start:step.End]
			if step.Owner == "iter" {
				if step.ActionIndex != 0 || !bytes.Contains(text, []byte(iterStart)) {
					t.Fatal("different actual iter action span")
				}
			} else if step.Owner == "os" {
				if step.ActionIndex != 1 || !bytes.Contains(text, []byte(rootStart)) {
					t.Fatal("different actual File action span")
				}
			} else {
				t.Fatal("extra actual stock action")
			}
		} else if step.Kind != "source" || step.ActionIndex != -1 || step.Source == 0 {
			t.Fatal("different exact pure donor/main source projection")
		}
	}
	if at != startup.End || !seen["iter"] || !seen["os"] || !seen["example.test/base"] || !seen["example.test/middle"] || !seen[variation.mainModulePath()] {
		t.Fatal("different actual complete archive trace")
	}
}

func TestTypedIRArchivedRetainedFileFprintfProductLinkedParity(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST") == "1")
	// One exact literal-byte holdout in the second linked cohort only.
	// The prior source/startup and source-only fixture remains unchanged.
	oldLiteral := `8, "report"`
	rawLiteral := `8, "report\x00\xff"`
	if strings.Count(typedIRArchiveFileFprintfEnvelopeMainB, oldLiteral) != 1 {
		t.Fatal("missing exact second archived Fprintf literal byte holdout")
	}
	rawSecond := strings.Replace(typedIRArchiveFileFprintfEnvelopeMainB, oldLiteral, rawLiteral, 1)
	for _, row := range []struct {
		name, main, base, middle string
		role                     borrowedProcessFileRole
		rows                     []typedIRRetainedFileCase
	}{
		{"first", typedIRArchiveFileFprintfEnvelopeMain, typedIRArchiveFileFprintfEnvelopeBase, typedIRArchiveFileFprintfEnvelopeMiddle, borrowedProcessStdout, []typedIRRetainedFileCase{
			{"empty", "", "regular", "regular", 1, "value=7\n", "after\n", ""},
			{"input", "x", "regular", "regular", 4, "value=7\n", "after\n", ""},
			{"shared", "", "regular", "shared", 1, "", "", "value=7\nafter\n"},
			{"output-full", "", "regular", "full", 1, "", "after\n", ""},
			{"output-readonly", "", "regular", "read-only", 1, "", "after\n", ""},
			{"input-directory", "", "directory", "regular", 13, "value=7\n", "after\n", ""},
			{"input-writeonly", "x", "write-only", "regular", 13, "value=7\n", "after\n", ""},
		}},
		{"second", rawSecond, typedIRArchiveFileFprintfEnvelopeBaseB, typedIRArchiveFileFprintfEnvelopeMiddleB, borrowedProcessStderr, []typedIRRetainedFileCase{
			{"empty", "", "regular", "regular", 2, "start\n", "8:report\x00\xff\n", ""},
			{"input", "x", "regular", "regular", 7, "start\n", "8:report\x00\xff\n", ""},
			{"shared", "", "regular", "shared", 2, "", "", "start\n8:report\x00\xff\n"},
			{"output-full", "", "regular", "full", 2, "", "8:report\x00\xff\n", ""},
			{"output-readonly", "", "regular", "read-only", 2, "", "8:report\x00\xff\n", ""},
			{"input-directory", "", "directory", "regular", 16, "start\n", "8:report\x00\xff\n", ""},
			{"input-writeonly", "x", "write-only", "regular", 16, "start\n", "8:report\x00\xff\n", ""},
		}},
	} {
		t.Run(row.name, func(t *testing.T) {
			empty := ""
			typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t, "", "", nil, 0, "", &empty, true, func(t *testing.T) typedIRNumericParityArchiveFixture {
				archiveTestProfile(t)
				variation := archiveTestVariation{main: row.main, base: row.base, middle: row.middle}
				app := archiveTestMakeFixture(t, variation)
				cache := os.Getenv("GOMODCACHE")
				sum, e := os.ReadFile(filepath.Join(app, "go.sum"))
				if e != nil || len(sum) == 0 {
					t.Fatal("actual archive module lock", e)
				}
				inputs := map[string][]byte{filepath.Join(app, "go.mod"): []byte(variation.mainMod()), filepath.Join(app, "go.sum"): sum,
					filepath.Join(app, "same.go"): []byte(row.main), filepath.Join(cache, "example.test/base@v1.0.0/same.go"): []byte(row.base), filepath.Join(cache, "example.test/middle@v1.0.0/same.go"): []byte(row.middle)}
				sourceRows := map[string]string{"same.go": row.main, "@modules/example.test/base@v1.0.0/same.go": row.base, "@modules/example.test/middle@v1.0.0/same.go": row.middle}
				return typedIRNumericParityArchiveFixture{root: app, inputs: inputs, mainRust: "src/go/same.rs",
					linkedRust: []string{"src/go/same.rs", "src/go/@modules/example.test/base@v1.0.0/same.rs", "src/go/@modules/example.test/middle@v1.0.0/same.rs"}, ordinaryFileMatrix: row.rows,
					verifyEmission: func(t *testing.T, gen string) {
						read := func(name string) []byte {
							raw, e := os.ReadFile(filepath.Join(gen, name))
							if e != nil {
								t.Fatal("missing actual archive source/member", name, e)
							}
							return raw
						}
						typedIRCheckArchivedRetainedFileFprintfProductEmitted(t, read, row.role, variation)
						if _, e := os.Stat(filepath.Join(gen, "src/go_process_stream.rs")); !os.IsNotExist(e) {
							t.Fatal("old direct stream token emitted", e)
						}
						var manifest struct {
							Schema, Backend string
							Files           []Entry
							NotSelected     []string `json:"not_selected"`
						}
						if e := json.Unmarshal(read("go2rust-manifest.json"), &manifest); e != nil || manifest.Schema != "go2rust-manifest/v1" || manifest.Backend != "typed-ir" || len(manifest.Files) != 3 || len(manifest.NotSelected) != 0 {
							t.Fatal("different exact original archive source mapping", e)
						}
						seen := map[string]bool{}
						for _, x := range manifest.Files {
							source, ok := sourceRows[x.Go]
							if !ok || seen[x.Go] || x.Role != "production" || x.SHA256 != externalSHA([]byte(source)) || x.Rust != "src/go/"+strings.TrimSuffix(x.Go, ".go")+".rs" {
								t.Fatal("different actual linked source map", x)
							}
							seen[x.Go] = true
						}
						var ar struct {
							Schema, GoModSHA, GoSumSHA string
							Modules                    []typedIRArchivedModulePin
							Sources                    []struct{ Go, Package, SHA256 string }
						}
						if e := json.Unmarshal(read("go2rust-ordinary-archive-source.json"), &ar); e != nil || ar.Schema != "go2rust-ordinary-archive-source/v1" || ar.GoModSHA != externalSHA([]byte(variation.mainMod())) || ar.GoSumSHA != externalSHA(sum) || len(ar.Modules) != 2 || len(ar.Sources) != 2 {
							t.Fatal("actual locked archive receipt", e)
						}
						checks := map[string]string{}
						for _, line := range strings.Split(strings.TrimSuffix(string(sum), "\n"), "\n") {
							x := strings.Fields(line)
							if len(x) != 3 || checks[x[0]+" "+x[1]] != "" {
								t.Fatal("different actual locked module row")
							}
							checks[x[0]+" "+x[1]] = x[2]
						}
						if len(checks) != 4 {
							t.Fatal("different actual checksum roster")
						}
						for j, m := range ar.Modules {
							name := []string{"example.test/base", "example.test/middle"}[j]
							if m.Path != name || m.Version != "v1.0.0" || m.Language != variation.moduleLanguage() || len(m.Packages) != 1 || m.Packages[0] != name || m.Sum != checks[name+" v1.0.0"] || m.GoModSum != checks[name+" v1.0.0/go.mod"] {
								t.Fatal("different exact module receipt")
							}
						}
						donors := map[string]bool{}
						for _, x := range ar.Sources {
							source, ok := sourceRows[x.Go]
							if !ok || x.Go == "same.go" || donors[x.Go] || x.SHA256 != externalSHA([]byte(source)) {
								t.Fatal("different actual archived donor counterpart")
							}
							donors[x.Go] = true
						}
					}}
			}, "", false)
		})
	}
}
