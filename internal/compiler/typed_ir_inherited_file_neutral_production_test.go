package compiler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const typedIRInheritedFileNeutralOne = `package main

import (
	"io"
	proc "os"
)

type relay struct {
	sink   io.Writer
	source io.Reader
	fault  io.Writer
}

// Two separate interface samples, same actual dynamic *os.File type.
// The target's real bytes/counts/errors, not descriptor names, are observed.
func transfer(r io.Reader, w io.Writer, report io.Writer) int {
	var backing = [8]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88}
	b := backing[2:5]
	n, e := r.Read(b[:0])
	if n != 0 || e != nil {
		_, _ = report.Write([]byte("zero-read\n"))
		return 10
	}
	for {
		n, e = r.Read(b)
		if backing[0] != 0x11 || backing[1] != 0x22 || backing[5] != 0x66 || backing[6] != 0x77 || backing[7] != 0x88 {
			_, _ = report.Write([]byte("alias-fault\n"))
			return 11
		}
		if n > 0 {
			count, err := w.Write(b[:n])
			if err != nil {
				_, _ = report.Write([]byte("write-fault:" + err.Error() + "\n"))
				return 12
			}
			if count != n {
				_, _ = report.Write([]byte("short-count\n"))
				return 13
			}
		}
		if e == io.EOF {
			_, _ = report.Write([]byte("EOF\n"))
			return 0
		}
		if e != nil {
			_, _ = report.Write([]byte("read-fault:" + e.Error() + "\n"))
			return 14
		}
		if n == 0 {
			_, _ = report.Write([]byte("empty-progress\n"))
			return 15
		}
	}
}
func marker(w io.Writer) { _, _ = w.Write([]byte("after\n")) }
func (r *relay) accept() int {
	code := transfer(r.source, r.sink, r.fault)
	func() { marker(r.fault) }()
	return code
}
func main() {
	code := (&relay{source: proc.Stdin, fault: proc.Stderr, sink: proc.Stdout}).accept()
	proc.Exit(code)
}
`
const typedIRInheritedFileNeutralTwo = `package main

import (
	"io"
	system "os"
)

type endpoint struct {
	warnings io.Writer
	receive  io.Reader
	send     io.Writer
}

func same(a, b io.Writer) bool { return a == b }
func short(r io.Reader, w io.Writer, diagnostic io.Writer) int {
	// Deliberate independent empty Write is observable if the OS descriptor
	// has the wrong access mode; it must not be optimized away.
	if n, e := w.Write(nil); n != 0 || e != nil {
		if e != nil {
			_, _ = diagnostic.Write([]byte(e.Error() + "\n"))
		}
		return 21
	}
	var part [4]byte
	n, e := r.Read(part[:])
	if e == io.EOF {
		_, _ = diagnostic.Write([]byte("empty\n"))
		return 0
	}
	if e != nil {
		_, _ = diagnostic.Write([]byte(e.Error() + "\n"))
		return 22
	}
	m, e := w.Write(part[:n])
	if e != nil {
		_, _ = diagnostic.Write([]byte(e.Error() + "\n"))
		return 23
	}
	if m != n {
		return 24
	}
	// The next read must observe the same underlying file description.
	n, e = r.Read(part[:])
	if e == io.EOF {
		_, _ = diagnostic.Write([]byte("done\n"))
		return 0
	}
	if e != nil {
		_, _ = diagnostic.Write([]byte(e.Error() + "\n"))
		return 25
	}
	if m, e = w.Write(part[:n]); e != nil || m != n {
		return 26
	}
	_, _ = diagnostic.Write([]byte("more\n"))
	return 0
}
func report(w io.Writer) { _, _ = w.Write([]byte("observed\n")) }
func (p *endpoint) drive() int {
	if !same(p.send, p.send) || same(p.send, p.warnings) {
		return 27
	}
	code := short(p.receive, p.send, p.warnings)
	func() { report(p.warnings) }()
	return code
}
func main() {
	code := (&endpoint{send: system.Stdout, receive: system.Stdin, warnings: system.Stderr}).drive()
	system.Exit(code)
}
`

type typedIRRetainedFileCase struct {
	name, input, inputMode, outputMode string
	status                             int
	stdout, stderr, combined           string
}
type typedIRRetainedFileObservation struct {
	name, inputMode, outputMode string
	status                      int
	stdout, stderr, combined    string
}

func typedIRCheckRetainedFileMatrix(t *testing.T, rows []typedIRRetainedFileCase) {
	t.Helper()
	if len(rows) == 0 || len(rows) > 12 {
		t.Fatal("invalid retained File direct endpoint matrix")
	}
	seen := map[string]bool{}
	for _, row := range rows {
		if row.name == "" || seen[row.name] || len(row.input) > 65536 || row.status < 0 || row.status > 255 {
			t.Fatal("invalid retained File row", row.name)
		}
		seen[row.name] = true
		switch row.inputMode {
		case "regular", "directory", "write-only":
		default:
			t.Fatal("invalid retained File stdin mode")
		}
		switch row.outputMode {
		case "regular", "full", "read-only", "shared":
		default:
			t.Fatal("invalid retained File stdout mode")
		}
		if row.outputMode == "shared" && (row.stdout != "" || row.stderr != "") || row.outputMode != "shared" && row.combined != "" ||
			(row.outputMode == "full" || row.outputMode == "read-only") && row.stdout != "" {
			t.Fatal("different retained File stream observation contract", row.name)
		}
	}
}

// Child-only actual descriptors; never alter a parent stdio fd. Output written
// to a real readonly or /dev/full endpoint is not a captured stdout stream.
func typedIRRunRetainedFileMatrix(t *testing.T, binary, runtimePath string, rows []typedIRRetainedFileCase) []typedIRRetainedFileObservation {
	t.Helper()
	raw, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(raw)
	var out []typedIRRetainedFileObservation
	for _, row := range rows {
		root := t.TempDir()
		home, tmp, cwd, indir := filepath.Join(root, "home"), filepath.Join(root, "tmp"), filepath.Join(root, "cwd"), filepath.Join(root, "directory")
		for _, d := range []string{home, tmp, cwd, indir} {
			if err = os.Mkdir(d, 0700); err != nil {
				t.Fatal(err)
			}
		}
		inputPath := filepath.Join(root, "input")
		if err = os.WriteFile(inputPath, []byte(row.input), 0600); err != nil {
			t.Fatal(err)
		}
		var in *os.File
		switch row.inputMode {
		case "regular":
			in, err = os.Open(inputPath)
		case "write-only":
			in, err = os.OpenFile(inputPath, os.O_WRONLY, 0600)
		case "directory":
			in, err = os.Open(indir)
		}
		if err != nil {
			t.Fatal(err)
		}
		stdoutPath, stderrPath := filepath.Join(root, "stdout"), filepath.Join(root, "stderr")
		var stdout, stderr *os.File
		expectedReadonly := []byte("unchanged read-only sink")
		switch row.outputMode {
		case "regular", "shared":
			stdout, err = os.OpenFile(stdoutPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		case "full":
			info, e := os.Stat("/dev/full")
			if e != nil || info.Mode()&os.ModeCharDevice == 0 {
				t.Fatal("missing actual /dev/full endpoint", e)
			}
			stdout, err = os.OpenFile("/dev/full", os.O_WRONLY, 0)
		case "read-only":
			if err = os.WriteFile(stdoutPath, expectedReadonly, 0600); err != nil {
				t.Fatal(err)
			}
			stdout, err = os.Open(stdoutPath)
		}
		if err != nil {
			in.Close()
			t.Fatal(err)
		}
		if row.outputMode == "shared" {
			stderr = stdout
		} else {
			stderr, err = os.OpenFile(stderrPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		}
		if err != nil {
			in.Close()
			stdout.Close()
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		cmd := exec.CommandContext(ctx, binary)
		cmd.Dir = cwd
		cmd.Env = []string{"PATH=" + runtimePath, "HOME=" + home, "TMPDIR=" + tmp, "LC_ALL=C", "LANG=C", "TZ=UTC"}
		cmd.Stdin = in
		cmd.Stdout = stdout
		cmd.Stderr = stderr
		err = cmd.Run()
		timedOut := ctx.Err() != nil
		cancel()
		status := 0
		if exit, ok := err.(*exec.ExitError); ok {
			status = exit.ExitCode()
		} else if err != nil {
			status = -1
		}
		if e := in.Close(); e != nil {
			t.Fatal(e)
		}
		if e := stdout.Close(); e != nil {
			t.Fatal(e)
		}
		if stderr != stdout {
			if e := stderr.Close(); e != nil {
				t.Fatal(e)
			}
		}
		got := typedIRRetainedFileObservation{name: row.name, inputMode: row.inputMode, outputMode: row.outputMode, status: status}
		read := func(path string) string {
			data, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			return string(data)
		}
		if row.outputMode == "shared" {
			got.combined = read(stdoutPath)
		} else {
			got.stderr = read(stderrPath)
			switch row.outputMode {
			case "regular":
				got.stdout = read(stdoutPath)
			case "read-only":
				if read(stdoutPath) != string(expectedReadonly) {
					t.Fatal("read-only sink changed")
				}
			}
		}
		if timedOut || status != row.status || got.stdout != row.stdout || got.stderr != row.stderr || got.combined != row.combined {
			t.Fatalf("actual retained File %s %s differs: status %d/%d stdout %q/%q stderr %q/%q combined %q/%q", binary, row.name, status, row.status, got.stdout, row.stdout, got.stderr, row.stderr, got.combined, row.combined)
		}
		if read(inputPath) != row.input {
			t.Fatal("actual inherited input backing file changed")
		}
		for _, d := range []string{home, tmp, cwd, indir, runtimePath} {
			entries, e := os.ReadDir(d)
			if e != nil || len(entries) != 0 {
				t.Fatal("unexpected retained File child side output", d, e)
			}
		}
		again, e := os.ReadFile(binary)
		if e != nil || sha256.Sum256(again) != digest {
			t.Fatal("changed actual retained File binary", e)
		}
		out = append(out, got)
	}
	return out
}

// Outside-profile generated refusal is a separate negative, not native
// parity. The child owns a real pipe descriptor, closed writer and regular
// output files. It must stop before the original source writes its markers.
func typedIRRetainedFileRejectPipe(t *testing.T, binary, runtimePath string) {
	t.Helper()
	raw, e := os.ReadFile(binary)
	if e != nil {
		t.Fatal(e)
	}
	digest := sha256.Sum256(raw)
	root := t.TempDir()
	in, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		in.Close()
		t.Fatal(err)
	}
	out, err := os.Create(filepath.Join(root, "out"))
	if err != nil {
		in.Close()
		t.Fatal(err)
	}
	stderr, err := os.Create(filepath.Join(root, "err"))
	if err != nil {
		in.Close()
		out.Close()
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	cmd := exec.CommandContext(ctx, binary)
	cmd.Dir = root
	cmd.Env = []string{"PATH=" + runtimePath, "HOME=" + root, "TMPDIR=" + root, "LC_ALL=C", "LANG=C"}
	cmd.Stdin = in
	cmd.Stdout = out
	cmd.Stderr = stderr
	err = cmd.Run()
	timedOut := ctx.Err() != nil
	cancel()
	for _, f := range []*os.File{in, out, stderr} {
		if e := f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	exit, ok := err.(*exec.ExitError)
	a, e := os.ReadFile(filepath.Join(root, "out"))
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(root, "err"))
	if e != nil {
		t.Fatal(e)
	}
	if timedOut || !ok || exit.ExitCode() != 125 || len(a) != 0 || string(b) != "rusty-gopher unsupported inherited File descriptor effect\n" {
		t.Fatalf("unowned pipe did not fail closed: %v %q %q", err, a, b)
	}
	again, e := os.ReadFile(binary)
	if e != nil || sha256.Sum256(again) != digest {
		t.Fatal("changed actual retained File unsupported pipe binary", e)
	}
}

func typedIRCheckRetainedFileEmitted(t *testing.T, generated string, read func(string) []byte) {
	t.Helper()
	typedIRCheckRetainedFileEmittedStartup(t, generated, read, "actual independent iter action before os File roots before sole local source")
}
func typedIRCheckRetainedFileEmittedStartup(t *testing.T, generated string, read func(string) []byte, startup string) {
	t.Helper()
	var receipt struct {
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
	if e := json.Unmarshal(read("go2rust-stock-inherited-file.json"), &receipt); e != nil || receipt.Schema != "go2rust-retained-inherited-file-neutral/v1" ||
		receipt.Scope == "" || receipt.Startup != startup ||
		receipt.File == 0 || receipt.PathError == 0 || receipt.Errno == 0 || len(receipt.Methods) != 4 || len(receipt.Roles) != 3 || len(receipt.SelectedStock) != 7 {
		t.Fatal("different genuine retained File provider receipt", e, receipt)
	}
	roles := map[string]bool{}
	for _, r := range receipt.Roles {
		if r.Block == 0 || r.Place == 0 || roles[r.Role] {
			t.Fatal("different actual retained File role receipt")
		}
		roles[r.Role] = true
	}
	if !roles["Stdin"] || !roles["Stdout"] || !roles["Stderr"] {
		t.Fatal("missing actual numbered File roles")
	}
	methods := map[string]bool{}
	for _, m := range receipt.Methods {
		if m.Type == 0 || m.Key == 0 || methods[m.Operation] {
			t.Fatal("different actual retained File method receipt")
		}
		methods[m.Operation] = true
	}
	for _, name := range []string{"(*os.File).Read", "(*os.File).Write", "syscall.Errno.Error", "(*fs.PathError).Error"} {
		if !methods[name] {
			t.Fatal("missing actual canonical error/File method", name)
		}
	}
	root := read("src/main.rs")
	main := read("src/go/main.rs")
	start := bytes.Index(root, []byte("crate::go_iter_startup::initialize();"))
	files := bytes.Index(root, []byte("crate::go_inherited_file::initialize_blocking_numbered_file_roots();"))
	if start < 0 || files <= start || bytes.Count(root, []byte("crate::go_inherited_file::initialize_blocking_numbered_file_roots();")) != 1 || bytes.Count(main, []byte("crate::go_inherited_file::root(")) != 3 ||
		!bytes.Contains(main, []byte("crate::go_inherited_file::read_raw(")) || !bytes.Contains(main, []byte("crate::go_inherited_file::write_raw(")) ||
		!bytes.Contains(main, []byte("crate::go_inherited_file_error::errno_error(")) || !bytes.Contains(main, []byte("crate::go_inherited_file_error::path_error_text(")) {
		t.Fatal("different actual common File/typed-error startup and emitter")
	}
	if len(read("src/go_inherited_file.rs")) == 0 || len(read("src/go_inherited_file_error.rs")) == 0 {
		t.Fatal("missing actual retained File assets")
	}
	_ = generated
}

func TestTypedIRRetainedInheritedFileNeutralSource(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST") == "1")
	for _, fixture := range []struct{ name, source string }{{"first", typedIRInheritedFileNeutralOne}, {"second", typedIRInheritedFileNeutralTwo}} {
		t.Run(fixture.name, func(t *testing.T) {
			// The real initial lowered inventory must retain no native
			// import use. A copied premature use is not discovery authority.
			phase := readableStraightActualSource(t, fixture.source)
			bindings, phaseErr := prepareTypedIRReachableFunctions(phase)
			if phaseErr != nil || bindings == nil {
				t.Fatal("actual retained File inventory graph", phaseErr)
			}
			if phaseErr = lowerTypedIRInstances(phase, bindings); phaseErr != nil {
				t.Fatal(phaseErr)
			}
			inventory, phaseErr := collectTypedIRInterfaceInventory(phase, bindings)
			if phaseErr != nil || inventory == nil || inventory.q.inheritedFile == nil || len(inventory.q.standardUses) != 0 {
				t.Fatal("different actual retained File discovery phase", phaseErr)
			}
			if phaseErr = inventory.validate(); phaseErr != nil {
				t.Fatal(phaseErr)
			}
			candidate := inventory.q.inheritedFile
			if phaseErr = candidate.prepareUses(inventory); phaseErr == nil || len(inventory.q.standardUses) != 0 {
				t.Fatal("premature retained File startup use was admitted", phaseErr)
			}
			root := candidate.source.geometry.caller
			role := candidate.source.geometry.roles[0]
			if phaseErr = inventory.q.recordStandardUse(root.Package, root.Places[role.place].Symbol); phaseErr != nil {
				t.Fatal("could not stage copied premature native use control", phaseErr)
			}
			if phaseErr = inventory.validate(); phaseErr == nil || !strings.Contains(phaseErr.Error(), "provisional native proof or startup use") {
				t.Fatal("provisional startup use was accepted", phaseErr)
			}
			delete(inventory.q.standardUses, candidate.source.geometry.source.Type)
			if phaseErr = inventory.validate(); phaseErr != nil {
				t.Fatal("did not restore actual discovery inventory", phaseErr)
			}

			p := readableStraightActualSource(t, fixture.source)
			q, s, err := typedIRErrorsJoinPrepareOrdinary(p)
			if err != nil || q == nil || s == nil || q.inheritedFile == nil || q.processStreams != nil {
				t.Fatal("actual retained File ordinary provider", err)
			}
			r := q.inheritedFile
			if err = r.revalidate(); err != nil {
				t.Fatal(err)
			}
			refuse := func(name string, mutate func() func()) {
				t.Helper()
				undo := mutate()
				err := r.revalidate()
				undo()
				if err == nil {
					t.Fatal("accepted copied retained File receipt", name)
				}
				if err = r.revalidate(); err != nil {
					t.Fatal("did not restore actual retained File receipt", name, err)
				}
			}
			refuse("copied installed owner", func() func() {
				old := q.inheritedFile
				copy := *old
				q.inheritedFile = &copy
				return func() { q.inheritedFile = old }
			})
			refuse("copied file TypeID", func() func() { old := r.fileID; r.fileID = r.errnoID; return func() { r.fileID = old } })
			refuse("copied returned error box", func() func() { old := r.pathBox; r.pathBox = r.errnoBox; return func() { r.pathBox = old } })
			for selection, kind := range r.native {
				if kind == typedIRInheritedFileRead {
					refuse("retargeted same ABI native method", func() func() {
						r.native[selection] = typedIRInheritedFileWrite
						return func() { r.native[selection] = kind }
					})
					break
				}
			}
			refuse("missing selected compiled SDK member", func() func() {
				old := p.StockProfile.compiledGoFiles["os"]
				if len(old) < 2 {
					t.Fatal("missing actual os compiled roster")
				}
				p.StockProfile.compiledGoFiles["os"] = append([]string(nil), old[1:]...)
				return func() { p.StockProfile.compiledGoFiles["os"] = old }
			})
			refuse("same signature selected File method", func() func() {
				old := r.source.read
				r.source.read = r.source.write
				return func() { r.source.read = old }
			})
			refuse("same typed singleton retarget", func() func() {
				old := r.errors.eof
				r.errors.eof = r.errors.unexpectedEOF
				return func() { r.errors.eof = old }
			})
			refuse("different physical consumer formal", func() func() { f := r.flow.formals[0]; old := f.symbol; f.symbol = 0; return func() { f.symbol = old } })
			refuse("missing source root", func() func() {
				id := r.source.geometry.roles[0].source.Sel
				delete(r.allowed, id)
				return func() { r.allowed[id] = true }
			})
			if err = emitTypedIR(p, q); err != nil {
				t.Fatal("actual retained File Rust source emission", err)
			}
			typedIRCheckRetainedFileEmitted(t, "", func(path string) []byte { return p.Compiler.files[path] })
		})
	}
}

func TestTypedIRRetainedInheritedFileNeutralSourceRefusals(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST") == "1")
	for _, s := range []struct{ name, source string }{
		{"extra-os-source", strings.Replace(typedIRInheritedFileNeutralOne, "proc.Exit(code)", "_ = proc.Stdout.Name(); proc.Exit(code)", 1)},
		{"retained-receiver", strings.Replace(typedIRInheritedFileNeutralOne, "return code", "saved := r; _ = saved; return code", 1)},
		{"second-root", strings.Replace(typedIRInheritedFileNeutralTwo, "system.Exit(code)", "_ = system.Stdout; system.Exit(code)", 1)},
		{"mixed-args", strings.Replace(typedIRInheritedFileNeutralTwo, "system.Exit(code)", "_ = system.Args; system.Exit(code)", 1)},
	} {
		t.Run(s.name, func(t *testing.T) {
			if s.source == typedIRInheritedFileNeutralOne || s.source == typedIRInheritedFileNeutralTwo {
				t.Fatal("missing source control delta")
			}
			p := readableStraightActualSource(t, s.source)
			if q, _, err := typedIRErrorsJoinPrepareOrdinary(p); err == nil || q != nil && q.inheritedFile != nil {
				t.Fatal("unproved inherited File source was admitted")
			}
		})
	}
}

func TestTypedIRRetainedInheritedFileNeutralLinkedParity(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST") == "1")
	cases := []struct {
		name, source string
		rows         []typedIRRetainedFileCase
	}{
		{"first", typedIRInheritedFileNeutralOne, []typedIRRetainedFileCase{
			{"empty", "", "regular", "regular", 0, "", "EOF\nafter\n", ""},
			{"bytes", "abcd\x00\xff\n", "regular", "regular", 0, "abcd\x00\xff\n", "EOF\nafter\n", ""},
			{"directory", "", "directory", "regular", 14, "", "read-fault:read /dev/stdin: is a directory\nafter\n", ""},
			{"write-only", "tape", "write-only", "regular", 14, "", "read-fault:read /dev/stdin: bad file descriptor\nafter\n", ""},
			{"full", "x", "regular", "full", 12, "", "write-fault:write /dev/stdout: no space left on device\nafter\n", ""},
			{"readonly", "x", "regular", "read-only", 12, "", "write-fault:write /dev/stdout: bad file descriptor\nafter\n", ""},
		}},
		{"second", typedIRInheritedFileNeutralTwo, []typedIRRetainedFileCase{
			{"empty", "", "regular", "regular", 0, "", "empty\nobserved\n", ""},
			{"boundary", "abcd", "regular", "regular", 0, "abcd", "done\nobserved\n", ""},
			{"short", "abcde", "regular", "regular", 0, "abcde", "more\nobserved\n", ""},
			{"shared", "abcd", "regular", "shared", 0, "", "", "abcddone\nobserved\n"},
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
				inputs := map[string][]byte{filepath.Join(root, "go.mod"): []byte("module example.test/retained_file_" + fixture.name + "\n\ngo 1.26.3\n"), filepath.Join(root, "main.go"): []byte(fixture.source)}
				for path, raw := range inputs {
					if err = os.WriteFile(path, raw, 0600); err != nil {
						t.Fatal(err)
					}
				}
				return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/main.rs", linkedRust: []string{"src/go/main.rs"}, ordinaryFileMatrix: fixture.rows, verifyEmission: func(t *testing.T, generated string) {
					typedIRCheckRetainedFileEmitted(t, generated, func(path string) []byte {
						data, e := os.ReadFile(filepath.Join(generated, path))
						if e != nil {
							t.Fatal(e)
						}
						return data
					})
					raw, e := os.ReadFile(filepath.Join(generated, "go2rust-manifest.json"))
					var m struct {
						Schema, Backend string
						Files           []Entry
					}
					if e != nil || json.Unmarshal(raw, &m) != nil || m.Schema != "go2rust-manifest/v1" || m.Backend != "typed-ir" || len(m.Files) != 1 || m.Files[0].Go != "main.go" || m.Files[0].Rust != "src/go/main.rs" || m.Files[0].SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(fixture.source))) || m.Files[0].Package != "example.test/retained_file_"+fixture.name || m.Files[0].Role != "production" {
						t.Fatal("different actual retained File source counterpart", e)
					}
				}}
			}, "", false)
		})
	}
}
