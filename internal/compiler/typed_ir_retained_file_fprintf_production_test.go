package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const typedIRRetainedFileFprintfFixtureA = `package main

import (
	"fmt"
	"io"
	proc "os"
)

type relay struct {
	sink  io.Writer
	feed  io.Reader
	fault io.Writer
}

func initial(r io.Reader) int {
	var b [1]byte
	n, e := r.Read(b[:])
	if e == io.EOF {
		return 0
	}
	if e != nil || n != 1 {
		return 12
	}
	return 3
}
func marker(w io.Writer) { _, _ = w.Write([]byte("after\n")) }
func (p *relay) run() int {
	code := initial(p.feed)
	fmt.Fprintf(p.sink, "%s=%d\n", "value", 7)
	func() { marker(p.fault) }()
	return code
}
func main() {
	code := (&relay{fault: proc.Stderr, feed: proc.Stdin, sink: proc.Stdout}).run()
	proc.Exit(code)
}
`
const typedIRRetainedFileFprintfFixtureB = `package main

import (
	format "fmt"
	"io"
	host "os"
)

type endpoint struct {
	warnings io.Writer
	transmit io.Writer
	receive  io.Reader
}

func ready(r io.Reader) int {
	var one [1]byte
	n, e := r.Read(one[:])
	if e == io.EOF {
		return 0
	}
	if e != nil || n != 1 {
		return 14
	}
	return 5
}
func before(w io.Writer) { _, _ = w.Write([]byte("start\n")) }
func (p *endpoint) drive() int {
	code := ready(p.receive)
	before(p.transmit)
	func() { format.Fprintf(p.warnings, "%d:%s\n", 8, "report") }()
	return code
}
func main() {
	code := (&endpoint{receive: host.Stdin, transmit: host.Stdout, warnings: host.Stderr}).drive()
	host.Exit(code)
}
`

// Exercise only real selected source and its initial lowered graph. No
// ordinary inventory completion, stock registration, emission or target.
func typedIRRetainedFileFprintfTestSource(p *IRProgram) (*typedIRRetainedFileFprintfSource, error) {
	b, err := prepareTypedIRReachableFunctions(p)
	if err != nil {
		return nil, err
	}
	if err = lowerTypedIRInstances(p, b); err != nil {
		return nil, err
	}
	g, err := typedIRInheritedCarrierGeometry(p, b)
	if err != nil {
		return nil, err
	}
	o, err := authenticateTypedIRInheritedFileSource(p, b, g)
	if err != nil {
		return nil, err
	}
	q := newTypedIRInterfacePlanner(p)
	q.familyBindings = b
	return observeTypedIRRetainedFileFprintfSource(q, o)
}

func TestTypedIRRetainedFileFprintfSourceObservation(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST") == "1")
	for _, c := range []struct {
		name, source string
		role         borrowedProcessFileRole
		closure      bool
	}{
		{"separate-writer", typedIRRetainedFileFprintfFixtureA, borrowedProcessStdout, false},
		{"captured-opposite-writer", typedIRRetainedFileFprintfFixtureB, borrowedProcessStderr, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := readableStraightActualSource(t, c.source)
			r, err := typedIRRetainedFileFprintfTestSource(p)
			if err != nil || r == nil || len(r.sites) != 1 {
				t.Fatal("actual non-granting retained File Fprintf source", err)
			}
			site := r.sites[0]
			if site.role != c.role || (site.frame.Closure != 0) != c.closure ||
				r.q.stock != nil || r.q.inheritedFile != nil || r.q.processStreams != nil ||
				len(r.q.standardUses) != 0 || len(r.q.demanded) != 0 || len(r.q.fmtPieces) != 0 || len(p.Compiler.files) != 0 {
				t.Fatal("different initial contact or non-granting scope")
			}
			if err = r.revalidate(); err != nil {
				t.Fatal(err)
			}
			if old, err := observeTypedIRInheritedFileLocalFlow(r.source); err == nil || old != nil {
				t.Fatal("old local-only flow accepted a stock consumer", err)
			}
			flow, err := observeTypedIRInheritedFileLocalFlowWithFprintf(r.source, r)
			if err != nil || flow == nil || flow.formatted != r || len(flow.formals) != 2 || len(flow.calls) != 2 {
				t.Fatal("different non-granting complete local/stock contact partition", err)
			}
			if err = flow.revalidate(); err != nil {
				t.Fatal(err)
			}
			flow.formatted = nil
			if err = flow.revalidate(); err == nil {
				t.Fatal("copied partition omitted stock contact")
			}
			flow.formatted = r
			if err = flow.revalidate(); err != nil {
				t.Fatal("did not restore complete contact partition", err)
			}
			refuse := func(label string, change func() func()) {
				t.Helper()
				undo := change()
				err := r.revalidate()
				undo()
				if err == nil {
					t.Fatal("accepted copied Fprintf source/physical owner", label)
				}
				if err = r.revalidate(); err != nil {
					t.Fatal("did not restore exact receipt", label, err)
				}
			}
			refuse("copied receipt role", func() func() {
				old := r.sites[0].role
				if old == borrowedProcessStdout {
					r.sites[0].role = borrowedProcessStderr
				} else {
					r.sites[0].role = borrowedProcessStdout
				}
				return func() { r.sites[0].role = old }
			})
			refuse("retargeted physical same Writer field", func() func() {
				place := &site.frame.Places[site.fieldPlace]
				old := place.Field[0]
				other := -1
				for _, x := range r.source.geometry.roles {
					if x.role != borrowedProcessStdin && x.role != site.role {
						other = x.ordinal
					}
				}
				if other < 0 || old == other {
					t.Fatal("missing opposite actual Writer field")
				}
				place.Field[0] = other
				return func() { place.Field[0] = old }
			})
			refuse("phantom canonical fmt use", func() func() {
				id := ast.NewIdent("Fprintf")
				r.source.geometry.source.Info.Uses[id] = r.origin
				return func() { delete(r.source.geometry.source.Info.Uses, id) }
			})
			refuse("copied wrong consumer role", func() func() {
				old := r.sites[0].ordinal
				r.sites[0].ordinal = -1
				return func() { r.sites[0].ordinal = old }
			})
			if len(r.q.standardUses) != 0 || len(r.q.demanded) != 0 || len(r.q.fmtPieces) != 0 || r.q.stock != nil || len(p.Compiler.files) != 0 {
				t.Fatal("non-granting receipt changed ordinary ownership")
			}
			// Separate actual complete ordinary source transaction. Do
			// not use the earlier observation planner as authority.
			actual := readableStraightActualSource(t, c.source)
			q, s, err := typedIRErrorsJoinPrepareOrdinary(actual)
			if err != nil || q == nil || s == nil || q.inheritedFile == nil || q.inheritedFile.formatted == nil || q.processStreams != nil {
				t.Fatal("actual canonical retained File Fprintf provider", err)
			}
			provider := q.inheritedFile.formatted
			if err = provider.revalidate(s); err != nil {
				t.Fatal(err)
			}
			if provider.writerKey == 0 || len(provider.formats) != 1 || len(provider.startup.owners) != 6 || s.processExit.independent != nil ||
				s.processExit.console != provider.source.canonical || len(s.initializationActions()) != 2 || s.initializationActions()[0] != s.iterStartup || s.initializationActions()[1] != q.inheritedFile {
				t.Fatal("different actual mixed File Fprintf startup/operation receipt")
			}
			deny := func(label string, change func() func()) {
				t.Helper()
				undo := change()
				err := provider.revalidate(s)
				undo()
				if err == nil {
					t.Fatal("accepted copied actual Fprintf provider", label)
				}
				if err = provider.revalidate(s); err != nil {
					t.Fatal("did not restore actual Fprintf provider", label, err)
				}
			}
			deny("copied Writer method key", func() func() {
				old := provider.writerKey
				provider.writerKey = q.inheritedFile.errorKey
				return func() { provider.writerKey = old }
			})
			deny("copied exact format pieces", func() func() {
				old := provider.formats[0].pieces
				provider.formats[0].pieces = nil
				return func() { provider.formats[0].pieces = old }
			})
			deny("copied startup receipt", func() func() {
				old := provider.startup
				copy := *old
				provider.startup = &copy
				return func() { provider.startup = old }
			})
			deny("different startup transaction", func() func() {
				old := provider.startup.transaction
				copy := *old
				provider.startup.transaction = &copy
				return func() { provider.startup.transaction = old }
			})
			deny("copied original Exit lexical owner", func() func() {
				old := provider.startup.exitSite.call
				copy := *old
				provider.startup.exitSite.call = &copy
				return func() { provider.startup.exitSite.call = old }
			})
			deny("copied startup closure", func() func() {
				old := provider.startup.full
				provider.startup.full = provider.startup.base
				return func() { provider.startup.full = old }
			})
			deny("copied selected stock inventory", func() func() {
				old := provider.startup.owners[0].sourceDigest
				provider.startup.owners[0].sourceDigest = "different"
				return func() { provider.startup.owners[0].sourceDigest = old }
			})
			if err = emitTypedIR(actual, q); err != nil {
				t.Fatal("actual retained Fprintf Rust source emission", err)
			}
			typedIRCheckRetainedFileFprintfEmitted(t, actual.Compiler.files, c.role)

		})
	}
}

func TestTypedIRRetainedFileFprintfSourceRefusals(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST") == "1")
	base := typedIRRetainedFileFprintfFixtureA
	line := "fmt.Fprintf(p.sink, \"%s=%d\\n\", \"value\", 7)"
	for _, c := range []struct{ name, source string }{
		{"actual-consumed-result", strings.Replace(base, line, "n, e := "+line+"; _, _ = n, e", 1)},
		{"actual-spread", strings.Replace(base, line, "fmt.Fprintf(p.sink, \"%s=%d\\n\", []any{\"value\",7}...)", 1)},
		{"nonliteral-format", strings.Replace(base, line, "pattern := \"%s=%d\\n\"; fmt.Fprintf(p.sink,pattern,\"value\",7)", 1)},
		{"other-fmt-contact", base + "\nfunc dormant(){ _ = fmt.Sprintf(\"different\") }\n"},
		{"extra-direct-stream", strings.Replace(base, line, "fmt.Fprintf(proc.Stdout,\"different\"); "+line, 1)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.source == base {
				t.Fatal("missing exact source control delta")
			}
			p := readableStraightActualSource(t, c.source)
			if r, err := typedIRRetainedFileFprintfTestSource(p); err == nil || r != nil || len(p.Compiler.files) != 0 {
				t.Fatal("unproved Fprintf source/physical contact was observed as owned", err)
			}
			actual := readableStraightActualSource(t, c.source)
			if q, _, err := typedIRErrorsJoinPrepareOrdinary(actual); err == nil || q != nil && q.inheritedFile != nil || len(actual.Compiler.files) != 0 {
				t.Fatal("unproved retained Fprintf source gained actual provider authority", err)
			}
		})
	}
}

func typedIRCheckRetainedFileFprintfEmitted(t *testing.T, files map[string][]byte, role borrowedProcessFileRole) {
	t.Helper()
	read := func(path string) []byte {
		raw, ok := files[path]
		if !ok {
			t.Fatal("missing actual Fprintf asset", path)
		}
		return raw
	}
	typedIRCheckRetainedFileEmittedStartup(t, "", read, "actual mixed fmt-to-os Exit owner, iter action before os File roots before sole local source")
	var receipt struct {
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
	if err := json.Unmarshal(read("go2rust-stock-retained-file-fprintf.json"), &receipt); err != nil || receipt.Schema != "go2rust-retained-file-fprintf-local/v1" ||
		receipt.WriterKey == 0 || len(receipt.Sites) != 1 || len(receipt.AdditionalStock) != 6 || receipt.Scope == "" ||
		receipt.Startup != "existing canonical fmt-to-os processExit edge, exact scalar stock closure, independent iter then os File roots before sole local source" {
		t.Fatal("different actual retained Fprintf prepared receipt", err, receipt)
	}
	expected := "Stdout"
	if role == borrowedProcessStderr {
		expected = "Stderr"
	}
	site := receipt.Sites[0]
	if site.Role != expected || site.Frame == 0 || site.Block == 0 || site.Writer == 0 || site.FieldOrdinal < 0 {
		t.Fatal("different actual Fprintf source/physical role")
	}
	for _, p := range []string{"fmt", "internal/fmtsort", "math", "reflect", "strconv", "unicode"} {
		if receipt.AdditionalStock[p] == "" {
			t.Fatal("missing actual Fprintf additional stock source", p)
		}
	}
	main := read("src/go/main.rs")
	if bytes.Count(main, []byte("let rg_file_fmt_bytes = crate::go_fmt_scalar::render(")) != 1 ||
		bytes.Count(main, []byte("crate::go_memory::Slice::<u8>::literal(rg_file_fmt_bytes)")) != 1 ||
		bytes.Count(main, []byte(fmt.Sprintf("bind_method::<(crate::go_memory::Slice<u8>,),(i64,crate::go_interface::InterfaceValue)>(crate::go_interface::MethodKey(%d)).expect(\"checked retained File Writer.Write\").call((rg_file_fmt_slice,))", receipt.WriterKey))) != 1 ||
		bytes.Contains(main, []byte("go_process_stream::")) || bytes.Contains(main, []byte("go_fmt_scalar::print_discard")) {
		t.Fatal("different actual linked Fprintf renderer/Writer dispatch")
	}
	if _, ok := files["src/go_process_stream.rs"]; ok {
		t.Fatal("old direct process token was emitted in retained Fprintf")
	}
}

func TestTypedIRRetainedFileFprintfLinkedParity(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST") == "1")
	cases := []struct {
		name, source string
		role         borrowedProcessFileRole
		rows         []typedIRRetainedFileCase
	}{
		{"first", typedIRRetainedFileFprintfFixtureA, borrowedProcessStdout, []typedIRRetainedFileCase{
			{"empty", "", "regular", "regular", 0, "value=7\n", "after\n", ""},
			{"input", "x", "regular", "regular", 3, "value=7\n", "after\n", ""},
			{"shared", "", "regular", "shared", 0, "", "", "value=7\nafter\n"},
			{"output-full", "", "regular", "full", 0, "", "after\n", ""},
			{"output-readonly", "", "regular", "read-only", 0, "", "after\n", ""},
			{"input-directory", "", "directory", "regular", 12, "value=7\n", "after\n", ""},
			{"input-writeonly", "x", "write-only", "regular", 12, "value=7\n", "after\n", ""},
		}},
		{"second", typedIRRetainedFileFprintfFixtureB, borrowedProcessStderr, []typedIRRetainedFileCase{
			{"empty", "", "regular", "regular", 0, "start\n", "8:report\n", ""},
			{"input", "x", "regular", "regular", 5, "start\n", "8:report\n", ""},
			{"shared", "", "regular", "shared", 0, "", "", "start\n8:report\n"},
			{"output-full", "", "regular", "full", 0, "", "8:report\n", ""},
			{"output-readonly", "", "regular", "read-only", 0, "", "8:report\n", ""},
			{"input-directory", "", "directory", "regular", 14, "start\n", "8:report\n", ""},
			{"input-writeonly", "x", "write-only", "regular", 14, "start\n", "8:report\n", ""},
		}},
	}
	for _, fixture := range cases {
		t.Run(fixture.name, func(t *testing.T) {
			empty := ""
			typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t, "", "", nil, 0, "", &empty, true, func(t *testing.T) typedIRNumericParityArchiveFixture {
				root, err := filepath.EvalSymlinks(t.TempDir())
				if err != nil {
					t.Fatal(err)
				}
				inputs := map[string][]byte{filepath.Join(root, "go.mod"): []byte("module example.test/retained_file_fprintf_" + fixture.name + "\n\ngo 1.26.3\n"), filepath.Join(root, "main.go"): []byte(fixture.source)}
				for path, raw := range inputs {
					if err = os.WriteFile(path, raw, 0600); err != nil {
						t.Fatal(err)
					}
				}
				return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/main.rs", linkedRust: []string{"src/go/main.rs"}, ordinaryFileMatrix: fixture.rows, verifyEmission: func(t *testing.T, generated string) {
					files := map[string][]byte{}
					for _, name := range []string{"src/main.rs", "src/go/main.rs", "src/go_inherited_file.rs", "src/go_inherited_file_error.rs", "go2rust-stock-inherited-file.json", "go2rust-stock-retained-file-fprintf.json", "go2rust-manifest.json"} {
						raw, e := os.ReadFile(filepath.Join(generated, name))
						if e != nil {
							t.Fatal(e)
						}
						files[name] = raw
					}
					if _, e := os.Stat(filepath.Join(generated, "src/go_process_stream.rs")); !os.IsNotExist(e) {
						t.Fatal("unexpected actual direct process token runtime", e)
					}
					typedIRCheckRetainedFileFprintfEmitted(t, files, fixture.role)
					var m struct {
						Schema, Backend string
						Files           []Entry
					}
					if e := json.Unmarshal(files["go2rust-manifest.json"], &m); e != nil || m.Schema != "go2rust-manifest/v1" || m.Backend != "typed-ir" || len(m.Files) != 1 || m.Files[0].Go != "main.go" ||
						m.Files[0].Rust != "src/go/main.rs" || m.Files[0].SHA256 != typedIRManualDigest([]byte(fixture.source)) || m.Files[0].Package != "example.test/retained_file_fprintf_"+fixture.name || m.Files[0].Role != "production" {
						t.Fatal("different actual retained Fprintf counterpart", e)
					}
				}}
			}, "", false)
		})
	}
}
