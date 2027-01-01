package compiler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const borrowedRandFixture = `package main

import (
    "fmt"
    "math/rand"
)

func take(r *rand.Rand, n int) int64 {
    if n <= 0 { return -1 }
    var acc int64
    for i:=0; i<n; i++ { acc=acc*17+int64(r.Intn(7)) }
    return acc
}
func main(){
    r:=rand.New(rand.NewSource(42))
    skip:=take(r,0)
    first:=take(r,3)
    second:=take(r,2)
    next:=r.Uint64()
    other:=rand.New(rand.NewSource(42))
    independent:=take(other,3)
    otherNext:=other.Uint64()
    fmt.Printf("%d|%d|%d|%d|%d|%d\n",skip,first,second,next,independent,otherNext)
}
`

func borrowedRandCompiler(t *testing.T, inputs ...string) (*Compiler, *Package) {
	t.Helper()
	fs := token.NewFileSet()
	var parsed []*ast.File
	for i, source := range inputs {
		path := "example.invalid/noise/owner.go"
		if i != 0 {
			path = "example.invalid/noise/caller.go"
		}
		f, err := parser.ParseFile(fs, path, source, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		parsed = append(parsed, f)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	owner, err := (&types.Config{Importer: importer.Default()}).Check(typedRandSourceOwner, fs, parsed, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: owner.Path(), Name: owner.Name()}, Type: owner, Info: info, Files: parsed}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}, standardLegacyRand: true}
	return c, p
}

func borrowedRandCollect(c *Compiler) (caught any) {
	defer func() { caught = recover() }()
	c.collectNativeLegacyRand()
	return nil
}

func TestNativeLegacyRandBorrowedPrivateFormalSameOwner(t *testing.T) {
	c, p := borrowedRandCompiler(t, borrowedRandFixture)
	if got := borrowedRandCollect(c); got != nil {
		t.Fatalf("exact direct private borrowed helpers should retain the same owner: %#v", got)
	}
	fn := p.Type.Scope().Lookup("take").(*types.Func)
	q := c.legacyRandBorrowFunctions[fn]
	if q == nil || q.index != 0 || q.pkg != p || q.file != p.Files[0] ||
		len(c.legacyRandBorrowFunctions) != 1 || len(c.legacyRandBorrowFormals) != 1 ||
		c.legacyRandBorrowFormals[q.formal] != q || len(q.calls) != 1 || len(c.legacyRandBorrowCalls) != 4 ||
		len(c.legacyRandLocals) != 2 || !c.legacyRandUint64Order || c.legacyRandReadOrder {
		t.Fatal("expected one private borrowed formal, all four actual calls and two distinct seeded owners")
	}
	e := Emitter{c: c, p: p}
	if got := e.emitLegacyRandBorrowFormal(fn, q.formal, p.Files[0]); got != "g_r: &crate::go_legacy_rand::Seeded" {
		t.Fatalf("borrowed formal must be a private reference to the existing state: %q", got)
	}
	owners := map[string]int{}
	for call, site := range c.legacyRandBorrowCalls {
		if site.formal != q || p.Info.Uses[site.arg] != site.owner ||
			e.emitLegacyRandBorrowArgument(call, 1) != "" {
			t.Fatal("changed actual argument identity or ordinary sibling")
		}
		got := e.emitLegacyRandBorrowArgument(call, 0)
		if want := "&" + e.object(site.owner, site.owner.Name()); got != want || strings.Contains(got, "Seeded::new") {
			t.Fatalf("must reborrow the existing owner, not reconstruct it: %q", got)
		}
		owners[site.owner.Name()]++
	}
	if owners["r"] != 3 || owners["other"] != 1 || !c.usedLegacyRandBorrow {
		t.Fatal("expected repeated calls sharing the first owner and a separate second owner")
	}
	for call := range q.calls {
		if got := e.emitLegacyRandMethod(call); !strings.HasPrefix(got, "g_r.intn(") || !c.usedLegacyRandIntn {
			t.Fatalf("borrowed method must lower to unchanged seeded Intn: %q", got)
		}
	}
}

func TestNativeLegacyRandBorrowedFormalRefusesUnclosedUses(t *testing.T) {
	rewrite := func(old, new string) string {
		t.Helper()
		if !strings.Contains(borrowedRandFixture, old) {
			t.Fatal("missing fixture control site")
		}
		return strings.Replace(borrowedRandFixture, old, new, 1)
	}
	const body = "if n <= 0 { return -1 }"
	const caller = "first:=take(r,3)"
	for _, tc := range []struct {
		name, source string
	}{
		{"stored function", borrowedRandFixture + "\nvar saved = take\n"},
		{"exported helper", strings.ReplaceAll(borrowedRandFixture, "take(", "Take(")},
		{"formal escapes", rewrite(body, "escaped=r; "+body) + "\nvar escaped *rand.Rand\n"},
		{"formal rebound", rewrite(body, "r=rand.New(rand.NewSource(99)); "+body)},
		{"unsupported borrowed method", rewrite(body, "_=r.Uint64(); "+body)},
		{"borrowed closure", rewrite(body, "_=func(){ _=r.Intn(7) }; "+body)},
		{"formal forwarded", rewrite(body, "otherHelper(r); "+body) + "\nfunc otherHelper(r *rand.Rand){}\n"},
		{"self recursion with fresh owner", rewrite(body, "if n<0 { own:=rand.New(rand.NewSource(5)); return take(own,n+1) }; "+body)},
		{"mutual recursion with fresh owner", rewrite(body, "if n<0 { return hop(n+1) }; "+body) + "\nfunc hop(n int) int64 { own:=rand.New(rand.NewSource(5)); return take(own,n) }\n"},
		{"indirect local call", rewrite(body, "f:=hop; if n<0 { return f(n+1) }; "+body) + "\nfunc hop(n int) int64 { own:=rand.New(rand.NewSource(5)); return take(own,n) }\n"},
		{"implicit bare function range", rewrite(body, "for v:=range each { _=v }; "+body) + "\nfunc each(yield func(int) bool){ _=yield(1) }\n"},
		{"implicit named function range", rewrite(body, "for v:=range iterator { _=v }; "+body) + "\ntype sourceFn func(func(int) bool)\nfunc each(yield func(int) bool){ _=yield(1) }\nvar iterator sourceFn=each\n"},
		{"aliased actual", rewrite(caller, "alias:=r; first:=take(alias,3)")},
		{"nil actual site", rewrite(caller, "_=take(nil,1); "+caller)},
		{"effectful sibling", rewrite(caller, "first:=take(r,extra())") + "\nfunc extra() int { return 3 }\n"},
		{"deferred call", rewrite(caller, "defer take(r,1); "+caller)},
		{"concurrent call", rewrite(caller, "go take(r,1); "+caller)},
		{"capture at call", rewrite(caller, "first:=func() int64 { return take(r,3) }()")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := borrowedRandCompiler(t, tc.source)
			reject, ok := borrowedRandCollect(c).(Reject)
			if !ok || reject.Code != "unsupported" || len(c.legacyRandBorrowFunctions) != 0 ||
				len(c.legacyRandBorrowFormals) != 0 || len(c.legacyRandBorrowCalls) != 0 {
				t.Fatalf("unclosed use must not obtain partial private borrow authority: %#v", reject)
			}
		})
	}
}

func TestNativeLegacyRandBorrowedFormalOrdinaryRangesRemainLeaves(t *testing.T) {
	for _, body := range []string{
		"for i:=range 3 { _=i }; var acc int64",
		"for _,v:=range []int{0,1} { _=v }; var acc int64",
	} {
		src := strings.Replace(borrowedRandFixture, "var acc int64", body, 1)
		c, _ := borrowedRandCompiler(t, src)
		if got := borrowedRandCollect(c); got != nil || len(c.legacyRandBorrowFunctions) != 1 ||
			len(c.legacyRandBorrowCalls) != 4 {
			t.Fatalf("ordinary noncallable range must preserve the exact borrow owner: %s: %#v", body, got)
		}
	}
}

func TestNativeLegacyRandBorrowedFormalDoesNotBroadenSourceOrReadModes(t *testing.T) {
	t.Run("cross-file call", func(t *testing.T) {
		c, _ := borrowedRandCompiler(t,
			"package main\nimport \"math/rand\"\nfunc take(r *rand.Rand,n int) int { return r.Intn(n) }\n",
			"package main\nimport \"math/rand\"\nfunc main(){ r:=rand.New(rand.NewSource(42)); _=take(r,7) }\n")
		got, ok := borrowedRandCollect(c).(Reject)
		if !ok || got.Code != "unsupported" || len(c.legacyRandBorrowCalls) != 0 {
			t.Fatal("a helper-only import in another file must not acquire a new Rand authority")
		}
	})
	t.Run("mixed buffered Read", func(t *testing.T) {
		src := strings.Replace(borrowedRandFixture, "next:=r.Uint64()", "buf:=[]byte{0}; _,_=r.Read(buf); next:=r.Uint64()", 1)
		c, _ := borrowedRandCompiler(t, src)
		got, ok := borrowedRandCollect(c).(Reject)
		if !ok || got.Code != "legacy-rand-borrow" || !c.legacyRandReadOrder {
			t.Fatalf("late mixed Read discovery must refuse the new borrowed shape: %#v", got)
		}
	})
	t.Run("old owning route unchanged", func(t *testing.T) {
		c, _ := borrowedRandCompiler(t, "package main\nimport \"math/rand\"\nfunc main(){ r:=rand.New(rand.NewSource(42)); _=r.Intn(7); _=r.Uint64() }\n")
		if got := borrowedRandCollect(c); got != nil || len(c.legacyRandBorrowCalls) != 0 ||
			len(c.legacyRandBorrowFunctions) != 0 || c.usedLegacyRandBorrow {
			t.Fatalf("old direct owning route unexpectedly changed: %#v", got)
		}
	})
}

const borrowedRandExpected = "-1|1483|22|3534334367214237261|1483|1926012586526624009\n"

// This child invokes the same production parser/dispatcher as cli.go.
// No detached compiler, injected package, or synthetic import ledger.
func TestNativeLegacyRandBorrowedNormalCLIChild(t *testing.T) {
	if os.Getenv("RG_LEGACY_RAND_BORROW_CLI_CHILD") != "1" {
		return
	}
	for i, arg := range os.Args {
		if arg == "--" {
			os.Args = append([]string{"go2rust"}, os.Args[i+1:]...)
			os.Exit(Run())
		}
	}
	t.Fatal("missing ordinary production CLI arguments")
}

func TestNativeLegacyRandBorrowedNormalCLISourceFirstParity(t *testing.T) {
	if runtime.Version() != "go1.26.3" || runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("exact legacy Rand parity needs Go 1.26.3 Linux/amd64")
	}
	need := func(name string) string {
		t.Helper()
		p, err := exec.LookPath(name)
		if err != nil {
			if os.Getenv("CI") == "true" || os.Getenv("GITHUB_ACTIONS") == "true" {
				t.Fatalf("required pinned CI tool %s: %v", name, err)
			}
			t.Skipf("optional local tool %s unavailable: %v", name, err)
		}
		p, err = filepath.Abs(p)
		if err != nil { t.Fatal(err) }
		return p
	}
	run := func(label, cwd string, env []string, limit time.Duration, path string, args ...string) ([]byte, []byte) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), limit)
		defer cancel()
		cmd := exec.CommandContext(ctx, path, args...)
		cmd.Dir, cmd.Env = cwd, env
		var out, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &stderr
		if err := cmd.Run(); err != nil || ctx.Err() != nil {
			t.Fatalf("%s: %v (context %v)\nstdout=%s\nstderr=%s", label, err, ctx.Err(), out.Bytes(), stderr.Bytes())
		}
		return out.Bytes(), stderr.Bytes()
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil || !filepath.IsAbs(root) { t.Fatal("noncanonical qualification root", root, err) }
	input, generated := filepath.Join(root, "source"), filepath.Join(root, "generated")
	linkers, empty := filepath.Join(root, "linkers"), filepath.Join(root, "empty-path")
	home, cargoHome, temp := filepath.Join(root, "home"), filepath.Join(root, "cargo-home"), filepath.Join(root, "tmp")
	for _, dir := range []string{input, linkers, empty, home, cargoHome, temp} {
		if err := os.Mkdir(dir, 0700); err != nil { t.Fatal(err) }
	}
	write := func(path, value string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(value), 0600); err != nil { t.Fatal(err) }
	}
	read := func(path string) []byte {
		t.Helper()
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() { t.Fatal("missing generated regular file", path, err) }
		b, err := os.ReadFile(path)
		if err != nil { t.Fatal(err) }
		return b
	}
	const module = "example.invalid/borrowed-rand-live"
	const mod = "module " + module + "\n\ngo 1.26.0\n"
	write(filepath.Join(input, "go.mod"), mod)
	write(filepath.Join(input, "main.go"), borrowedRandFixture)
	checkInput := func() {
		t.Helper()
		if rows, err := os.ReadDir(input); err != nil || len(rows) != 2 ||
			string(read(filepath.Join(input, "go.mod"))) != mod ||
			string(read(filepath.Join(input, "main.go"))) != borrowedRandFixture {
			t.Fatal("actual complete ordinary input changed", err)
		}
	}
	goBin := filepath.Join(runtime.GOROOT(), "bin", "go")
	cache := os.Getenv("GOCACHE")
	if !filepath.IsAbs(cache) {
		raw, _ := run("local Go cache", input, os.Environ(), 15*time.Second, goBin, "env", "GOCACHE")
		cache = strings.TrimSpace(string(raw))
	}
	if !filepath.IsAbs(cache) { t.Fatal("missing actual absolute Go cache") }
	goEnv := []string{
		"PATH="+filepath.Join(runtime.GOROOT(), "bin"), "GOROOT="+runtime.GOROOT(),
		"HOME="+home, "TMPDIR="+temp, "GOCACHE="+cache, "GOENV=off", "GOTOOLCHAIN=local",
		"GOWORK=off", "GO111MODULE=on", "GOOS=linux", "GOARCH=amd64", "GOAMD64=v1",
		"CGO_ENABLED=0", "GOPROXY=off", "GOSUMDB=off", "GOFLAGS=", "GOEXPERIMENT=",
		"GOCOMPILEDEBUG=", "GODEBUG=", "GOFIPS140=off", "GOTELEMETRY=off", "LC_ALL=C",
	}
	version, _ := run("actual Go tool profile", input, goEnv, 15*time.Second, goBin, "env", "GOVERSION", "GOOS", "GOARCH", "GOAMD64")
	if string(version) != "go1.26.3\nlinux\namd64\nv1\n" { t.Fatalf("different stock Go profile: %q", version) }
	rustup := need("rustup")
	const pinned = "1.93.1-x86_64-unknown-linux-gnu"
	list, _ := run("installed Rust toolchains", root, os.Environ(), 15*time.Second, rustup, "toolchain", "list")
	installed := false
	for _, line := range strings.Split(string(list), "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == pinned { installed = true }
	}
	if !installed {
		if os.Getenv("CI") == "true" || os.Getenv("GITHUB_ACTIONS") == "true" { t.Fatal("required pinned Rust toolchain absent") }
		t.Skip("optional pinned local Rust toolchain absent")
	}
	rustTool := func(name string) string {
		t.Helper()
		raw, _ := run("actual pinned Rust "+name, root, os.Environ(), 15*time.Second, rustup, "which", "--toolchain", pinned, name)
		p, err := filepath.EvalSymlinks(strings.TrimSpace(string(raw)))
		if err != nil || !filepath.IsAbs(p) { t.Fatal("missing actual pinned Rust tool", name, err) }
		return p
	}
	cargo, rustc := rustTool("cargo"), rustTool("rustc")
	for _, name := range []string{"cc", "gcc", "ld", "as", "ar", "ranlib", "strip", "objcopy"} {
		if err := os.Symlink(need(name), filepath.Join(linkers, name)); err != nil { t.Fatal(err) }
	}
	rustPath := filepath.Dir(cargo)+string(os.PathListSeparator)+linkers
	for _, p := range append(filepath.SplitList(rustPath), empty) {
		if _, err := os.Lstat(filepath.Join(p, "go")); !os.IsNotExist(err) { t.Fatal("Go must be absent from build/runtime PATH", p, err) }
	}
	rustEnv := []string{
		"PATH="+rustPath, "HOME="+home, "CARGO_HOME="+cargoHome, "TMPDIR="+temp,
		"RUSTC="+rustc, "CARGO_NET_OFFLINE=true", "CARGO_INCREMENTAL=0", "LC_ALL=C",
	}
	ver, _ := run("actual Rust profile", root, rustEnv, 15*time.Second, rustc, "-vV")
	if !bytes.Contains(ver, []byte("release: 1.93.1\n")) || !bytes.Contains(ver, []byte("host: x86_64-unknown-linux-gnu\n")) {
		t.Fatal("different pinned Rust compiler profile", string(ver))
	}
	self, err := os.Executable()
	if err != nil { t.Fatal(err) }
	// First the actual legacy CLI source path; no application has run yet.
	checkInput()
	stdout, stderr := run("normal production legacy CLI", input, append(append([]string(nil), goEnv...), "RG_LEGACY_RAND_BORROW_CLI_CHILD=1"),
		90*time.Second, self, "-test.run=^TestNativeLegacyRandBorrowedNormalCLIChild$", "--", "translate",
		"--source", input, "--out", generated, "--package", ".", "--backend", "legacy", "--tests", "omit", "--postprocess", "none")
	t.Logf("actual production CLI stdout=%q stderr=%q", stdout, stderr)
	if len(stderr) != 0 { t.Fatal("unexpected source-first CLI diagnostics", string(stderr)) }
	var receipt struct {
		Source string `json:"source"`
		Scope string `json:"scope"`
		SourceSHA256 map[string]string `json:"source_sha256"`
	}
	if err := json.Unmarshal(read(filepath.Join(generated, "go2rust-legacy-rand-profile.json")), &receipt); err != nil ||
		receipt.Source != "Go 1.26.3 math/rand NewSource" ||
		receipt.Scope != "explicitly seeded local Uint32, Uint64 and optionally Intn; direct private borrowed existing seeded Rand Intn; no global RNG" ||
		len(receipt.SourceSHA256) != 2 ||
		receipt.SourceSHA256["rng.go"] != "e301d938fe5dbe4ef5ff52f31de68d2547c3ab50da5c95bb21c49ea983a817ab" ||
		receipt.SourceSHA256["rand.go"] != "a57f58bcc4baa4ac71fb09a6f2a8ce525f6f097d7b9c7ea61f206bcfd910aa39" {
		t.Fatal("missing exact actual borrowed seeded source receipt", receipt, err)
	}
	var manifest struct { Schema string; Files []Entry }
	if err := json.Unmarshal(read(filepath.Join(generated, "go2rust-manifest.json")), &manifest); err != nil ||
		manifest.Schema != "go2rust-manifest/v1" || len(manifest.Files) != 1 {
		t.Fatal("different complete actual source mapping", manifest, err)
	}
	row := manifest.Files[0]
	if row.Go != "main.go" || row.Package != module || row.Role != "production" ||
		row.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(borrowedRandFixture))) ||
		!filepath.IsLocal(row.Rust) || !strings.HasPrefix(row.Rust, "src/") {
		t.Fatal("different actual selected source counterpart", row)
	}
	ownerSource := read(filepath.Join(generated, filepath.FromSlash(row.Rust)))
	if !bytes.Contains(ownerSource, []byte(": &crate::go_legacy_rand::Seeded")) {
		t.Fatal("actual generated counterpart missing private borrowed formal", string(ownerSource))
	}
	checkInput()
	// The distinct valid-Go recursive fresh-owner source must refuse
	// before either its native program or a Rust artifact can run.
	badInput, badOutput := filepath.Join(root, "recursive-source"), filepath.Join(root, "recursive-output")
	if err := os.Mkdir(badInput, 0700); err != nil { t.Fatal(err) }
	write(filepath.Join(badInput, "go.mod"), mod)
	badSource := strings.Replace(borrowedRandFixture, "if n <= 0 { return -1 }",
		"if n<0 { own:=rand.New(rand.NewSource(5)); return take(own,n+1) }; if n <= 0 { return -1 }", 1)
	if badSource == borrowedRandFixture { t.Fatal("missing exact recursion control") }
	write(filepath.Join(badInput, "main.go"), badSource)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	bad := exec.CommandContext(ctx, self, "-test.run=^TestNativeLegacyRandBorrowedNormalCLIChild$", "--", "translate",
		"--source", badInput, "--out", badOutput, "--package", ".", "--backend", "legacy", "--tests", "omit", "--postprocess", "none")
	bad.Dir = badInput
	bad.Env = append(append([]string(nil), goEnv...), "RG_LEGACY_RAND_BORROW_CLI_CHILD=1")
	var badOut, badErr bytes.Buffer
	bad.Stdout, bad.Stderr = &badOut, &badErr
	badRun := bad.Run()
	status, ok := badRun.(*exec.ExitError)
	var refusal Reject
	if !ok || status.ExitCode() != 2 || ctx.Err() != nil || badOut.Len() != 0 ||
		json.Unmarshal(badErr.Bytes(), &refusal) != nil || refusal.Code != "unsupported" ||
		!strings.Contains(refusal.Detail, "native legacy Rand local cannot escape, rebind, or use unsupported methods") {
		t.Fatalf("different actual recursive-source refusal: %v stdout=%q stderr=%q", badRun, badOut.Bytes(), badErr.Bytes())
	}
	if _, err := os.Lstat(badOutput); !os.IsNotExist(err) { t.Fatal("refused recursion emitted an output", err) }

	native := filepath.Join(root, "native")
	run("stock native build", input, goEnv, 120*time.Second, goBin, "build", "-mod=readonly", "-buildvcs=false", "-o", native, ".")
	runtimeEnv := []string{"PATH="+empty, "HOME="+home, "TMPDIR="+temp, "LC_ALL=C"}
	oracle, oracleErr := run("stock native execution", input, runtimeEnv, 15*time.Second, native)
	if string(oracle) != borrowedRandExpected || len(oracleErr) != 0 { t.Fatalf("different exact stock oracle: stdout=%q stderr=%q", oracle, oracleErr) }
	for _, mode := range []string{"debug", "release"} {
		args := []string{"build", "--locked", "--offline"}
		if mode == "release" { args = append(args, "--release") }
		_, buildErr := run("Go-free Cargo "+mode, generated, rustEnv, 120*time.Second, cargo, args...)
		t.Logf("actual %s compiler diagnostics: %s", mode, buildErr)
		bin := filepath.Join(generated, "target", mode, "go2rust-output")
		if info, err := os.Lstat(bin); err != nil || !info.Mode().IsRegular() { t.Fatal("missing actual "+mode+" executable", err) }
		got, gotErr := run("Go-free direct "+mode, generated, runtimeEnv, 15*time.Second, bin)
		if !bytes.Equal(got, oracle) || !bytes.Equal(gotErr, oracleErr) {
			t.Fatalf("actual %s parity mismatch: stdout=%q stderr=%q", mode, got, gotErr)
		}
		if !bytes.Equal(read(filepath.Join(generated, filepath.FromSlash(row.Rust))), ownerSource) {
			t.Fatal("generated source counterpart mutated", mode)
		}
	}
	checkInput()
}
