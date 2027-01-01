package compiler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const int63nFixture = `package main

import (
    "fmt"
    "math/rand"
)

func main(){
    a:=rand.New(rand.NewSource(42))
    b:=rand.New(rand.NewSource(42))
    x:=a.Intn(7);y:=b.Int63n(7)
    xnext:=a.Uint64();ynext:=b.Uint64()
    fmt.Printf("width|%d|%d|%d|%d\n",x,y,xnext,ynext)

    q:=rand.New(rand.NewSource(1))
    rejected:=q.Int63n((1<<62)+1)
    qnext:=q.Uint64()
    fmt.Printf("reject|%d|%d\n",rejected,qnext)

    z:=rand.New(rand.NewSource(7))
    unit:=z.Int63n(1);znext:=z.Uint64()
    fresh:=rand.New(rand.NewSource(7));firstword:=fresh.Uint64()
    fmt.Printf("unit|%d|%d|%d\n",unit,znext,firstword)

    p:=rand.New(rand.NewSource(42))
    power:=p.Int63n(1<<40);pnext:=p.Uint64()
    fmt.Printf("power|%d|%d\n",power,pnext)

    top:=rand.New(rand.NewSource(42))
    max:=top.Int63n(9223372036854775807);maxNext:=top.Uint64()
    fmt.Printf("max|%d|%d\n",max,maxNext)

    m:=rand.New(rand.NewSource(-17))
    wide:=m.Int63n(100_000_000_000_000);small:=m.Intn(97)
    small63:=m.Int63n(97);mnext:=m.Uint64()
    fmt.Printf("mixed|%d|%d|%d|%d\n",wide,small,small63,mnext)
}
`

const int63nExpected = `width|5|3|9832119173398632219|9832119173398632219
reject|4037200794235010051|3916589616287113937
unit|0|2135276795452531224|8475284246537043955
power|762734152787|9832119173398632219
max|3440579354231278675|9832119173398632219
mixed|88863909837956|57|31|17748705161034525641
`

func TestNativeLegacyRandInt63nCheckedDirectOwner(t *testing.T) {
	c, p := borrowedRandCompiler(t, int63nFixture)
	if got := borrowedRandCollect(c); got != nil || len(c.legacyRandInt63nSites) != 7 ||
		!c.legacyRandInt63nOrder || !c.legacyRandUint64Order || c.legacyRandReadOrder ||
		c.usedLegacyRandInt63n || len(c.legacyRandBorrowCalls) != 0 {
		t.Fatalf("exact seven owned positive constant stock sites: %#v", got)
	}
	seen := map[*types.Var]int{}
	e := Emitter{c: c, p: p}
	for call, v := range c.legacyRandInt63nSites {
		if e.legacyRandInt63nCandidate(call) != v || c.legacyRandLocals[v] == nil || c.legacyRandLocals[v].seed == nil {
			t.Fatal("different actual direct fresh receiver")
		}
		if expr := e.emitLegacyRandMethod(call); !strings.HasPrefix(expr, e.object(v, v.Name())+".int63n(") ||
			strings.Contains(expr, "Seeded::new") {
			t.Fatalf("must use existing evolving seeded state: %q", expr)
		}
		seen[v]++
	}
	if len(seen) != 6 || !c.usedLegacyRandInt63n {
		t.Fatal("distinct local owners and repeated mixed owner")
	}
	for v, n := range seen {
		if (v.Name()=="m" && n!=2) || (v.Name()!="m" && n!=1) {
			t.Fatal("different exact repeated receiver count", v.Name(), n)
		}
	}
	// Retyping/real method identity alone does not make a call site sealed.
	var sample *ast.CallExpr
	for call := range c.legacyRandInt63nSites { sample = call; break }
	c.legacyRandInt63nSites=nil
	if method,id:=e.legacyRandMethod(sample); method!="" || id!=nil {
		t.Fatal("unsealed actual call received new authority")
	}
}

func TestNativeLegacyRandInt63nRefusesUnclosedSites(t *testing.T) {
	rewrite := func(old,next string) string {
		t.Helper()
		if !strings.Contains(int63nFixture,old) { t.Fatal("missing actual control site",old) }
		return strings.Replace(int63nFixture,old,next,1)
	}
	// All controls are valid checked Go source, not hand-constructed
	// method objects. The old owning-use census must still refuse them.
	const invocation="y:=b.Int63n(7)"
	for _,tc:=range []struct{name,source string}{
		{"zero",rewrite(invocation,"y:=b.Int63n(0)")},
		{"negative",rewrite(invocation,"y:=b.Int63n(-1)")},
		{"live dynamic bound",rewrite(invocation,"n:=int64(7);y:=b.Int63n(n)")},
		{"rebound receiver",rewrite(invocation,"b=nil;y:=b.Int63n(7)")},
		{"aliased receiver",rewrite(invocation,"alias:=b;y:=alias.Int63n(7)")},
		{"stored method",rewrite(invocation,"draw:=b.Int63n;y:=draw(7)")},
		{"captured receiver callback",rewrite(invocation,"y:=func() int64 { return b.Int63n(7) }()")},
		{"deferred new draw",rewrite(invocation,"defer b.Int63n(7);y:=int64(0)")},
		{"concurrent new draw",rewrite(invocation,"go b.Int63n(7);y:=int64(0)")},
		{"captured old draw on same owner",rewrite("ynext:=b.Uint64()","ynext:=func() uint64 { return b.Uint64() }()")},
		{"local owner inside closure","package main\nimport \"math/rand\"\nfunc main(){ _=func() int64 { r:=rand.New(rand.NewSource(42)); return r.Int63n(7) }() }\n"},
		{"borrowed formal remains Intn only",strings.Replace(borrowedRandFixture,"int64(r.Intn(7))","r.Int63n(7)",1)},
		{"source-forwarded owner remains old scope","package main\nimport \"math/rand\"\nfunc draw(s rand.Source) int64 { r:=rand.New(s);return r.Int63n(7) }\nfunc main(){ _=draw(rand.NewSource(42)) }\n"},
	} {
		t.Run(tc.name,func(t *testing.T){
			c,_:=borrowedRandCompiler(t,tc.source)
			got,ok:=borrowedRandCollect(c).(Reject)
			if !ok || got.Code!="unsupported" || c.usedLegacyRandInt63n {
				t.Fatalf("unclosed new local method must refuse: %#v",got)
			}
		})
	}
	t.Run("late mixed Read",func(t *testing.T){
		src:=rewrite(invocation,"buf:=[]byte{0};_,_=b.Read(buf);"+invocation)
		c,_:=borrowedRandCompiler(t,src)
		got,ok:=borrowedRandCollect(c).(Reject)
		if !ok||got.Code!="legacy-rand-int63n"||!c.legacyRandReadOrder||!c.legacyRandInt63nOrder||c.usedLegacyRandInt63n {
			t.Fatalf("buffered Read veto must follow complete method census: %#v",got)
		}
	})
	t.Run("same spelling is not stock owner",func(t *testing.T){
		c,_:=borrowedRandCompiler(t,"package main\nimport \"math/rand\"\ntype fake struct{}\nfunc (*fake) Int63n(n int64) int64 { return n }\nfunc main(){r:=rand.New(rand.NewSource(42));_=r.Uint64();f:=&fake{};_=f.Int63n(7)}\n")
		if got:=borrowedRandCollect(c);got!=nil||len(c.legacyRandInt63nSites)!=0||c.legacyRandInt63nOrder||c.usedLegacyRandInt63n {
			t.Fatalf("local same-spelling method must not gain stock identity: %#v",got)
		}
	})
}

func TestNativeLegacyRandInt63nOnlyDemandAndDormantOldAsset(t *testing.T) {
	for _,row:=range []struct{method string;want bool}{
		{"Int63n",true},{"Intn",false},
	} {
		t.Run(row.method,func(t *testing.T){
			c,p:=borrowedRandCompiler(t,"package main\nimport \"math/rand\"\nfunc main(){r:=rand.New(rand.NewSource(42));_=r."+row.method+"(7)}\n")
			if got:=borrowedRandCollect(c);got!=nil||c.legacyRandInt63nOrder!=row.want||c.legacyRandUint64Order||c.legacyRandReadOrder {
				t.Fatalf("different sole native method graph: %#v",got)
			}
			if runtime.Version()!="go1.26.3" { return }
			e:=Emitter{c:c,p:p}
			fn:=p.Files[0].Decls[1].(*ast.FuncDecl)
			decl:=fn.Body.List[0].(*ast.AssignStmt)
			if !strings.Contains(e.emitLegacyRandDecl(decl),"Seeded::new(") { t.Fatal("missing real direct owner") }
			call:=fn.Body.List[1].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
			if e.emitLegacyRandMethod(call)==""||c.usedLegacyRandInt63n!=row.want { t.Fatal("wrong conditional used marker") }
			c.files=map[string][]byte{}
			var top strings.Builder
			c.emitNativeLegacyRand(&top)
			asset:=string(c.files["src/go_legacy_rand.rs"]);receipt:=string(c.files["go2rust-legacy-rand-profile.json"])
			if !strings.Contains(asset,"fn state_word(")||(strings.Contains(asset,"fn int63n(")!=row.want)||
				(strings.Contains(receipt,"positive-constant direct owned Int63n")!=row.want)||
				(strings.Contains(asset,"fn intn(")==row.want) {
				t.Fatal("new runtime asset must exist only on actual new method demand, with shared state word")
			}
		})
	}
}

// This child invokes the same production parser/dispatcher as cli.go.
// No detached compiler, injected package, or synthetic import ledger.
func TestNativeLegacyRandInt63nNormalCLIChild(t *testing.T) {
	if os.Getenv("RG_LEGACY_RAND_INT63N_CLI_CHILD") != "1" {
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

func TestNativeLegacyRandInt63nNormalCLISourceFirstParity(t *testing.T) {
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
	const module = "example.invalid/owned-int63n-live"
	const mod = "module " + module + "\n\ngo 1.26.0\n"
	write(filepath.Join(input, "go.mod"), mod)
	write(filepath.Join(input, "main.go"), int63nFixture)
	checkInput := func() {
		t.Helper()
		if rows, err := os.ReadDir(input); err != nil || len(rows) != 2 ||
			string(read(filepath.Join(input, "go.mod"))) != mod ||
			string(read(filepath.Join(input, "main.go"))) != int63nFixture {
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
	stdout, stderr := run("normal production legacy CLI", input, append(append([]string(nil), goEnv...), "RG_LEGACY_RAND_INT63N_CLI_CHILD=1"),
		90*time.Second, self, "-test.run=^TestNativeLegacyRandInt63nNormalCLIChild$", "--", "translate",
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
		receipt.Scope != "explicitly seeded local Uint32, Uint64 and optionally Intn; positive-constant direct owned Int63n; no global RNG" ||
		len(receipt.SourceSHA256) != 2 ||
		receipt.SourceSHA256["rng.go"] != "e301d938fe5dbe4ef5ff52f31de68d2547c3ab50da5c95bb21c49ea983a817ab" ||
		receipt.SourceSHA256["rand.go"] != "a57f58bcc4baa4ac71fb09a6f2a8ce525f6f097d7b9c7ea61f206bcfd910aa39" {
		t.Fatal("missing exact actual positive-constant Int63n source receipt", receipt, err)
	}
	var manifest struct { Schema string; Files []Entry }
	if err := json.Unmarshal(read(filepath.Join(generated, "go2rust-manifest.json")), &manifest); err != nil ||
		manifest.Schema != "go2rust-manifest/v1" || len(manifest.Files) != 1 {
		t.Fatal("different complete actual source mapping", manifest, err)
	}
	row := manifest.Files[0]
	if row.Go != "main.go" || row.Package != module || row.Role != "production" ||
		row.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(int63nFixture))) ||
		!filepath.IsLocal(row.Rust) || !strings.HasPrefix(row.Rust, "src/") {
		t.Fatal("different actual selected source counterpart", row)
	}
	ownerSource := read(filepath.Join(generated, filepath.FromSlash(row.Rust)))
	if bytes.Count(ownerSource, []byte(".int63n(")) != 7 ||
		bytes.Contains(ownerSource, []byte(": &crate::go_legacy_rand::Seeded")) ||
		!bytes.Contains(read(filepath.Join(generated, "src/go_legacy_rand.rs")), []byte("pub(crate) fn int63n(&self, bound: i64) -> i64")) {
		t.Fatal("actual generated counterpart lost exact direct owned Int63n sites", string(ownerSource))
	}
	checkInput()
	// The distinct valid-Go dynamic positive-bound source must refuse
	// before its native program or a Rust artifact can run.
	badInput, badOutput := filepath.Join(root, "dynamic-bound-source"), filepath.Join(root, "dynamic-bound-output")
	if err := os.Mkdir(badInput, 0700); err != nil { t.Fatal(err) }
	write(filepath.Join(badInput, "go.mod"), mod)
	badSource := strings.Replace(int63nFixture, "y:=b.Int63n(7)", "bound:=int64(7);y:=b.Int63n(bound)", 1)
	if badSource == int63nFixture { t.Fatal("missing exact dynamic-bound control") }
	write(filepath.Join(badInput, "main.go"), badSource)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	bad := exec.CommandContext(ctx, self, "-test.run=^TestNativeLegacyRandInt63nNormalCLIChild$", "--", "translate",
		"--source", badInput, "--out", badOutput, "--package", ".", "--backend", "legacy", "--tests", "omit", "--postprocess", "none")
	bad.Dir = badInput
	bad.Env = append(append([]string(nil), goEnv...), "RG_LEGACY_RAND_INT63N_CLI_CHILD=1")
	var badOut, badErr bytes.Buffer
	bad.Stdout, bad.Stderr = &badOut, &badErr
	badRun := bad.Run()
	status, ok := badRun.(*exec.ExitError)
	var refusal Reject
	if !ok || status.ExitCode() != 2 || ctx.Err() != nil || badOut.Len() != 0 ||
		json.Unmarshal(badErr.Bytes(), &refusal) != nil || refusal.Code != "unsupported" ||
		!strings.Contains(refusal.Detail, "native legacy Rand local cannot escape, rebind, or use unsupported methods") {
		t.Fatalf("different actual dynamic-bound-source refusal: %v stdout=%q stderr=%q", badRun, badOut.Bytes(), badErr.Bytes())
	}
	if _, err := os.Lstat(badOutput); !os.IsNotExist(err) { t.Fatal("refused dynamic bound emitted an output", err) }

	native := filepath.Join(root, "native")
	run("stock native build", input, goEnv, 120*time.Second, goBin, "build", "-mod=readonly", "-buildvcs=false", "-o", native, ".")
	runtimeEnv := []string{"PATH="+empty, "HOME="+home, "TMPDIR="+temp, "LC_ALL=C"}
	oracle, oracleErr := run("stock native execution", input, runtimeEnv, 15*time.Second, native)
	if string(oracle) != int63nExpected || len(oracleErr) != 0 { t.Fatalf("different exact stock oracle: stdout=%q stderr=%q", oracle, oracleErr) }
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
