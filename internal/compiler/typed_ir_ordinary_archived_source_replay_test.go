//go:build rg_ordinary_archive_replay

package compiler

import (
	"bytes"
	"context"
	"debug/buildinfo"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// See docs/typed-ir-ordinary-archived-source.md. This opt-in test drives the
// actual CLI and isolated native builds. Ordinary package tests cover custody
// without requiring Cargo or provisioning an extra workflow/job.
func TestTypedIROrdinaryArchivedSourceReplay(t *testing.T) {
	cli, evidence := os.Getenv("RG_ORDINARY_ARCHIVE_CLI"), os.Getenv("RG_ORDINARY_ARCHIVE_EVIDENCE")
	host, rustVersion := "x86_64-unknown-linux-gnu", "1.93.1"
	localDarwin := os.Getenv("RG_ORDINARY_ARCHIVE_LOCAL_DARWIN") == "1"
	if localDarwin {
		if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
			t.Fatal("local feedback requires Darwin/arm64")
		}
		host, rustVersion = "aarch64-apple-darwin", "1.90.0"
	} else if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Fatal("qualification requires Linux/amd64; local feedback is a separate opt-in")
	}
	if runtime.Version() != "go1.26.3" || !filepath.IsAbs(cli) || !filepath.IsAbs(evidence) {
		t.Fatal("provide the exact Go1.26.3 compiler and fresh evidence directory as absolute paths")
	}
	archiveTestProfile(t)
	cli, err := filepath.EvalSymlinks(cli)
	if err != nil {
		t.Fatal(err)
	}
	info, err := buildinfo.ReadFile(cli)
	if err != nil || info.GoVersion != "go1.26.3" || info.Main.Path != "example.invalid/go2rust" {
		t.Fatalf("unrecognized actual compiler build: %v", err)
	}
	gitField := func(ref string) string {
		c := exec.Command("git", "--no-replace-objects", "rev-parse", ref)
		out, err := c.Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(out))
	}
	rev, tree := gitField("HEAD"), gitField("HEAD^{tree}")
	claimed := map[string]string{}
	for _, s := range info.Settings {
		claimed[s.Key] = s.Value
	}
	if claimed["vcs"] != "git" || claimed["vcs.revision"] != rev || claimed["vcs.modified"] != "false" ||
		claimed["GOOS"] != runtime.GOOS || claimed["GOARCH"] != runtime.GOARCH || claimed["CGO_ENABLED"] != "0" ||
		!localDarwin && claimed["GOAMD64"] != "v1" {
		t.Fatal("compiler was not built from the exact clean replay checkout")
	}
	if err = os.Mkdir(evidence, 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name string, body []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(evidence, name), body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name string) []byte {
		t.Helper()
		body, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	write("identity.txt", []byte(fmt.Sprintf("commit %s\ntree %s\ncompiler SHA256 %s\nGo %s %s/%s\nRust host %s\nlocal only %t\n",
		rev, tree, externalSHA(read(cli)), info.GoVersion, runtime.GOOS, runtime.GOARCH, host, localDarwin)))
	run := func(label, cwd string, env []string, want int, bin string, args ...string) ([]byte, []byte) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Dir = cwd
		cmd.Env = env
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		status := 0
		if failure, ok := err.(*exec.ExitError); ok {
			status = failure.ExitCode()
		} else if err != nil {
			status = -1
		}
		write(label+".stdout", stdout.Bytes())
		write(label+".stderr", stderr.Bytes())
		write(label+".status", []byte(fmt.Sprintf("%d\n", status)))
		if ctx.Err() != nil || status != want {
			t.Fatalf("%s: status %d (want %d): %v\n%s", label, status, want, err, stderr.Bytes())
		}
		return stdout.Bytes(), stderr.Bytes()
	}
	work := t.TempDir()
	tools, home := filepath.Join(work, "rust-bin"), filepath.Join(work, "home")
	for _, d := range []string{tools, home} {
		if err = os.Mkdir(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	current, err := exec.LookPath("rustc")
	if err != nil {
		t.Fatal(err)
	}
	sysroot, _ := run("rust-sysroot", work, os.Environ(), 0, current, "--print", "sysroot")
	rustbin := filepath.Join(strings.TrimSpace(string(sysroot)), "bin")
	linkers := []string{"cc", "gcc", "as", "ar", "ld"}
	if localDarwin {
		linkers = []string{"cc", "clang", "ld", "xcrun"}
	}
	for _, name := range append([]string{"cargo", "rustc", "rustdoc"}, linkers...) {
		bin := filepath.Join(rustbin, name)
		if name != "cargo" && name != "rustc" && name != "rustdoc" {
			bin, err = exec.LookPath(name)
			if err != nil {
				t.Fatal(err)
			}
		}
		bin, err = filepath.EvalSymlinks(bin)
		if err != nil || !filepath.IsAbs(bin) {
			t.Fatalf("unavailable exact tool %s", name)
		}
		if err = os.Symlink(bin, filepath.Join(tools, name)); err != nil {
			t.Fatal(err)
		}
	}
	// Cargo and rustc get exactly this newly created allowlist as PATH.
	// Check installed names and Go absence rather than relying on the
	// workflow runner's ordinary PATH or stripping one substring from it.
	bins, err := os.ReadDir(tools)
	if err != nil {
		t.Fatal(err)
	}
	allow := append([]string{"cargo", "rustc", "rustdoc"}, linkers...)
	slices.Sort(allow)
	got := make([]string, 0, len(bins))
	for _, bin := range bins {
		got = append(got, bin.Name())
	}
	if !slices.Equal(got, allow) {
		t.Fatalf("Rust PATH is not the exact tool allowlist: %v", got)
	}
	if _, err = os.Lstat(filepath.Join(tools, "go")); !os.IsNotExist(err) {
		t.Fatalf("Go is present or PATH could not be inspected: %v", err)
	}
	write("rust-path.txt", []byte("go-on-rust-path=false\nprogram-path=empty\nallowed-tools="+strings.Join(got, ",")+"\n"))
	rustEnv := []string{"PATH=" + tools, "HOME=" + home, "CARGO_HOME=" + filepath.Join(home, "cargo"), "LANG=C", "CARGO_BUILD_JOBS=1", "CARGO_NET_OFFLINE=true", "CARGO_INCREMENTAL=0"}
	output, _ := run("rustc-version", work, rustEnv, 0, filepath.Join(tools, "rustc"), "-vV")
	if !bytes.Contains(output, []byte("release: "+rustVersion+"\n")) || !bytes.Contains(output, []byte("host: "+host+"\n")) {
		t.Fatal("wrong Rust release or host")
	}
	output, _ = run("cargo-version", work, rustEnv, 0, filepath.Join(tools, "cargo"), "--version")
	if !bytes.HasPrefix(output, []byte("cargo "+rustVersion+" ")) {
		t.Fatal("wrong Cargo release")
	}
	rustRun := filepath.Join(work, "rust-program-empty-cwd")
	if err = os.Mkdir(rustRun, 0700); err != nil {
		t.Fatal(err)
	}
	direct := []string{"PATH=", "LANG=C"}
	resume:=os.Getenv("RG_ORDINARY_ARCHIVE_RESUME_HISTORIC")
	retained:=map[string][]byte{}
	if resume!=""{
		if localDarwin||!filepath.IsAbs(resume){t.Fatal("historical resume requires the exact pinned Linux receipt directory")}
		const emptySHA="e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
		const okSHA="9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"
		pins:=map[string]string{
			"go-build.stderr":"6fad8e57b7c9849aa66880591844d2743fb7392ffd099b35fd01734f4eacdf0e",
			"go-build.stdout":emptySHA,"go-build.status":okSHA,
			"go.stdout":"b3f7bf32b7a42c19689385549f3973b181cbf3ccd728e9a8a7e4a40f64be85ac",
			"go.stderr":emptySHA,"go.status":okSHA,
			"translate.stdout":"261433668971cc62eec412103a328e7633f6c4269c9ccb3bc7dd1f1eca5b1d7b",
			"translate.stderr":emptySHA,"translate.status":okSHA,
			"archive-origin.json":"c2051934e1c18b4a9a0a9f7ad5872815d55ca863dac6d0fd5bd47958734a4165",
		}
		for name,want:=range pins{
			raw:=read(filepath.Join(resume,"historic-implicit-donor-"+name))
			if externalSHA(raw)!=want{t.Fatalf("different exact retained historical native/source receipt: %s",name)}
			retained[name]=raw
			write("retained-historic-implicit-donor-"+name,raw)
		}
		write("historical-resume.txt",[]byte("prior run 51771329296 artifact 17843227187 sha256 3152e07e04f30f079c115c47f52b18e5aeb614997aff9e8bd015e18d0cdace57\nprevious native and four matched startup positives/two explicit negative controls retained; historic Rust not previously executed\n"))
	}
	runtimeResume:=os.Getenv("RG_ORDINARY_ARCHIVE_RUNTIME_ROOT_RESUME")
	runtimeNative:=map[string][]byte{}
	if runtimeResume!=""{
		if localDarwin||resume!=""||!filepath.IsAbs(runtimeResume){
			t.Fatal("runtime-root resume requires its own exact pinned Linux receipt directory")
		}
		pins:=map[string]string{
			"go-build.status":"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa",
			"go-build.stderr":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
			"go-build.stdout":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
			"go.status":"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa",
			"go.stderr":"195a5c8e97f8615dc7bddc79157ae633626778249ba798056d639abf2ca7f489",
			"selected-graph.status":"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa",
			"selected-graph.stderr":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
			"go.stdout":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
			"selected-graph.stdout":"c6228c26e7f3673693c36c7df095d0fc3425a3d9fa47e2302118bdcdc3707b4e",
		}
		for name,digest:=range pins{
			raw,err:=os.ReadFile(filepath.Join(runtimeResume,"independent-owned-stock-"+name))
			if err!=nil||externalSHA(raw)!=digest{t.Fatalf("different retained actual runtime-root native receipt: %s",name)}
			runtimeNative[name]=raw
			write("retained-independent-owned-stock-"+name,raw)
		}
		write("runtime-root-resume.txt",[]byte("prior run 51776576802 artifact 17845590162 sha256 21e649f72104dcc23d11a9e0d22e35c87075833399330f61d80510dfa6f09df1\nunchanged prior native executable not rebuilt; only current Rust candidate is executed\n"))
	}
	actionResume:=os.Getenv("RG_ORDINARY_ARCHIVE_ACTION_RESUME")
	actionNative:=map[string]map[string][]byte{}
	if actionResume!=""{
		if localDarwin||resume!=""||runtimeResume!=""||!filepath.IsAbs(actionResume){
			t.Fatal("stock-action resume requires its own exact pinned Linux receipt directory")
		}
		pins:=map[string]map[string]string{
			"action-after-independent-source":{
				"go-build.status":"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa",
				"go-build.stderr":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
				"go-build.stdout":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
				"go.status":"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa",
				"go.stderr":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
				"go.stdout":"195a5c8e97f8615dc7bddc79157ae633626778249ba798056d639abf2ca7f489",
				"selected-graph.status":"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa",
				"selected-graph.stderr":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
				"selected-graph.stdout":"a4647bba233911acee95f0c3fda181da98d467c55432f7241f1e0783f9da62e5",
			},
			"action-explicit-slices":{
				"go-build.status":"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa",
				"go-build.stderr":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
				"go-build.stdout":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
				"go.status":"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa",
				"go.stderr":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
				"go.stdout":"745870127300b24c50dc8e0e85e38df206f8e9e65840495834492a7147f83fd1",
				"selected-graph.status":"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa",
				"selected-graph.stderr":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
				"selected-graph.stdout":"ce363a2adab3bb3737275b9fdb983e5b5a558f5f9e26a736ef62be1385275145",
			},
		}
		for label,files:=range pins{
			actionNative[label]=map[string][]byte{}
			for name,digest:=range files{
				raw,err:=os.ReadFile(filepath.Join(actionResume,label,name))
				if err!=nil||externalSHA(raw)!=digest{t.Fatalf("different retained actual explicit action native receipt: %s/%s",label,name)}
				actionNative[label][name]=raw
				write("retained-"+label+"-"+name,raw)
			}
		}
		write("stock-action-resume.txt",[]byte("prior fmt+bits run 51775975218 artifact 17845370685 SHA 5c6dc2897179468a7e4405ffafc4ceceea763dff73fbc51d7f4ec8170e4474ee\nprior SortFunc run 51778185938 artifact 17845327909 SHA 8729ad65f83a1508b01cbc51b5e65cf2b05f4117288065a667ab16af6c130ec2\nprior native executables not rebuilt or rerun\n"))
	}
	cases:=archiveTestStartupCases()
	rootDomainOnly:=os.Getenv("RG_ORDINARY_ARCHIVE_ROOT_DOMAIN_ONLY")=="1"
	if rootDomainOnly{
		if resume!=""||runtimeResume!=""||actionResume!=""||localDarwin||os.Getenv("RG_ORDINARY_ARCHIVE_MANUAL_ONLY")=="1"||
			os.Getenv("RG_ORDINARY_ARCHIVE_PREPARED_STARTUP_ONLY")=="1"||os.Getenv("RG_ORDINARY_ARCHIVE_ACTIONS_ONLY")=="1"||
			os.Getenv("RG_ORDINARY_ARCHIVE_SIDECARS_ONLY")=="1"{t.Fatal("root main-domain qualification requires its own pinned Linux run")}
		cases=[]archiveTestStartupCase{{"root-domain-main",archiveTestVariation{base:archiveTestBase,main:archiveTestMain,mainModule:"example.test"},""}}
	}
	streamingOnly:=os.Getenv("RG_ORDINARY_ARCHIVE_STREAMING_ONLY")=="1"
	if streamingOnly{
		if rootDomainOnly||resume!=""||runtimeResume!=""||actionResume!=""||localDarwin||
			os.Getenv("RG_ORDINARY_ARCHIVE_MANUAL_ONLY")=="1"||
			os.Getenv("RG_ORDINARY_ARCHIVE_PREPARED_STARTUP_ONLY")=="1"||os.Getenv("RG_ORDINARY_ARCHIVE_ACTIONS_ONLY")=="1"||
			os.Getenv("RG_ORDINARY_ARCHIVE_SIDECARS_ONLY")=="1"{t.Fatal("streaming archive qualification requires its own pinned Linux run")}
		cases=[]archiveTestStartupCase{{"streamed-large-archive",archiveTestVariation{base:archiveTestBase,main:archiveTestMain,baseMembers:archiveTestStreamingMembers(t)},""}}
	}
	selectionOnly:=os.Getenv("RG_ORDINARY_ARCHIVE_SELECTED_GO_ONLY")=="1"
	selectionFixedOnly:=os.Getenv("RG_ORDINARY_ARCHIVE_SELECTED_GO_FIXED_ONLY")=="1"
	if selectionFixedOnly&&!selectionOnly{t.Fatal("fixed-slot source witness requires its selected Go profile")}
	if selectionOnly{
		if rootDomainOnly||streamingOnly||resume!=""||runtimeResume!=""||actionResume!=""||localDarwin||
			os.Getenv("RG_ORDINARY_ARCHIVE_ADMISSION_ONLY")=="1"||os.Getenv("RG_ORDINARY_ARCHIVE_MANUAL_ONLY")=="1"||
			os.Getenv("RG_ORDINARY_ARCHIVE_PREPARED_STARTUP_ONLY")=="1"||os.Getenv("RG_ORDINARY_ARCHIVE_ACTIONS_ONLY")=="1"||
			os.Getenv("RG_ORDINARY_ARCHIVE_SIDECARS_ONLY")=="1"{t.Fatal("selected Go source qualification requires its own pinned Linux run")}
		if selectionFixedOnly{
			cases=[]archiveTestStartupCase{archiveTestSelectedGoFixedCase(t)}
		}else{cases=[]archiveTestStartupCase{archiveTestSelectedGoCase(t)}}
	}
	admissionOnly:=os.Getenv("RG_ORDINARY_ARCHIVE_ADMISSION_ONLY")=="1"
	if admissionOnly{
		if rootDomainOnly||streamingOnly||resume!=""||runtimeResume!=""||actionResume!=""||localDarwin||
			os.Getenv("RG_ORDINARY_ARCHIVE_MANUAL_ONLY")=="1"||
			os.Getenv("RG_ORDINARY_ARCHIVE_PREPARED_STARTUP_ONLY")=="1"||os.Getenv("RG_ORDINARY_ARCHIVE_ACTIONS_ONLY")=="1"||
			os.Getenv("RG_ORDINARY_ARCHIVE_SIDECARS_ONLY")=="1"{t.Fatal("archive source admission qualification requires its own pinned Linux run")}
		cases=archiveTestAdmissionCases(t)
		selectedCase:=os.Getenv("RG_ORDINARY_ARCHIVE_ADMISSION_CASE")
		if selectedCase!=""{
			if selectedCase!="canonical-donor-retract"&&selectedCase!="canonical-donor-inert"&&selectedCase!="archive-admission-batch"{t.Fatal("different isolated source admission case")}
			cases=slices.DeleteFunc(cases,func(row archiveTestStartupCase)bool{return row.name!=selectedCase})
			if len(cases)!=1{t.Fatal("different source admission case roster")}
		}
	}
	manualOnly:=os.Getenv("RG_ORDINARY_ARCHIVE_MANUAL_ONLY")=="1"
	if manualOnly{
		if resume!=""||runtimeResume!=""||actionResume!=""||localDarwin||
			os.Getenv("RG_ORDINARY_ARCHIVE_PREPARED_STARTUP_ONLY")=="1"||os.Getenv("RG_ORDINARY_ARCHIVE_ACTIONS_ONLY")=="1"||
			os.Getenv("RG_ORDINARY_ARCHIVE_SIDECARS_ONLY")=="1"{t.Fatal("archive body adapter qualification requires its own pinned Linux run")}
		cases=[]archiveTestStartupCase{{"archive-v1-manual",archiveTestManualVariation(),""}}
	}
	if os.Getenv("RG_ORDINARY_ARCHIVE_SIDECARS_ONLY")=="1"{
		if resume!=""||localDarwin{t.Fatal("sidecar qualification requires its own pinned Linux run")}
		cases=archiveTestSidecarCases()
	}
	if os.Getenv("RG_ORDINARY_ARCHIVE_PREPARED_STARTUP_ONLY")=="1"{
		if resume!=""||localDarwin||os.Getenv("RG_ORDINARY_ARCHIVE_SIDECARS_ONLY")=="1"{t.Fatal("prepared startup qualification requires its own pinned Linux run")}
		cases=archiveTestPreparedStartupCases()
	}
	if os.Getenv("RG_ORDINARY_ARCHIVE_ACTIONS_ONLY")=="1"{
		if resume!=""||runtimeResume!=""||actionResume==""||localDarwin||
			os.Getenv("RG_ORDINARY_ARCHIVE_PREPARED_STARTUP_ONLY")=="1"||os.Getenv("RG_ORDINARY_ARCHIVE_SIDECARS_ONLY")=="1"{
			t.Fatal("stock-action qualification requires its own retained native pinned Linux run")
		}
		cases=archiveTestActionOrderCases()
	}
	selectedFixedNativePath:=os.Getenv("RG_ORDINARY_ARCHIVE_SELECTED_FIXED_RETAINED_NATIVE")
	if selectedFixedNativePath!=""&&(!selectionOnly||!selectionFixedOnly||len(cases)!=1||cases[0].name!="actual-selected-go-fixed-slots"){
		t.Fatal("retained fixed-slot evidence requires its exact source selection witness")
	}
	inertNativePath:=os.Getenv("RG_ORDINARY_ARCHIVE_INERT_RETAINED_NATIVE")
	if inertNativePath!=""&&(!admissionOnly||len(cases)!=1||cases[0].name!="archive-admission-batch"){
		t.Fatal("retained donor metadata native evidence requires its exact prior case")
	}
	for _, row := range cases {
		if resume!=""&&!slices.Contains([]string{"historic-implicit-donor","modern-explicit-language-twin","modern-implicit-donor-twin","historic-panicnil-sensitive"},row.name){continue}
		name := row.name
		app := archiveTestMakeFixture(t, row.variation)
		cache := os.Getenv("GOMODCACHE") // created by this fixture, not caller source
		manualPath:=""
		if manualOnly{manualPath=archiveTestManualWrite(t,app,archiveTestManualSpec(row.variation))}
		crate, stock := filepath.Join(work, "crate-"+name), filepath.Join(work, "go-"+name)
		goEnv := typedIRGoCommand(app, "version").Env
		native := make([]string, 0, len(goEnv))
		for _, kv := range goEnv {
			if !strings.HasPrefix(kv, "GOOS=") && !strings.HasPrefix(kv, "GOARCH=") {
				native = append(native, kv)
			}
		}
		native = append(native, "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH)
		goTool, err := exec.LookPath("go")
		if err != nil {
			t.Fatal(err)
		}
		reuseHistorical:=resume!=""&&name=="historic-implicit-donor"
		reuseRuntime:=runtimeResume!=""&&name=="independent-owned-stock"
		reuseAction:=actionResume!=""&&actionNative[name]!=nil
		reuseInert:=inertNativePath!=""&&name=="archive-admission-batch"
		reuseFixed:=selectedFixedNativePath!=""&&name=="actual-selected-go-fixed-slots"
		reuseNative:=reuseHistorical||reuseRuntime||reuseAction||reuseInert||reuseFixed
		var observed,stderr,buildLog []byte
		var inertPrior,fixedPrior map[string][]byte
		if reuseFixed{
			fixedPrior=archiveTestSelectedFixedRetained(t,selectedFixedNativePath)
			for label,body:=range fixedPrior{write("prior-fixed-"+label,body)}
			write("fixed-native-reference.txt",[]byte("artifact 17853575520 exact fixed-slot native0 and successful translation0/checked FileVersions from prior #988; current native executable not built or run. Retrying translation only because prior emitted crate was not retained.\n"))
			observed,stderr,buildLog=fixedPrior[name+"-go.stdout"],fixedPrior[name+"-go.stderr"],fixedPrior[name+"-go-build.stderr"]
		}else if reuseInert{
			inertPrior=archiveTestInertRetained(t,inertNativePath)
			for label,body:=range inertPrior{write("prior-978-"+label,body)}
			write("prior-native-reference.txt",[]byte("artifact 17851394911 exact negative native0 from #978; current native executable not built or run\n"))
			observed,stderr,buildLog=inertPrior[name+"-go.stdout"],inertPrior[name+"-go.stderr"],inertPrior[name+"-go-build.stderr"]
		}else if reuseHistorical{
			// Exact retained actual native process and compile trace. There
			// is no stock executable created or used in this retry.
			observed,stderr,buildLog=retained["go.stdout"],retained["go.stderr"],retained["go-build.stderr"]
		}else if reuseRuntime{
			// Bind the exact original fixture bytes from the prior tested
			// compiler checkout and actual selected module metadata below.
			for path,digest:=range map[string]string{
				filepath.Join(app,"same.go"):"8442e70a713ad51d15956cf3ea64c254701b1f83d78f69031e2690943a968f89",
				filepath.Join(app,"go.mod"):"172335a6bc022d8016806b6568ed93e7d9eaf24499e134607526309bfb189cdf",
				filepath.Join(cache,"example.test/base@v1.0.0/same.go"):"3cec7b16b3aaabb86fa674faba54d575f5a79fc8965d57f30c126430b2ca0ded",
				filepath.Join(cache,"example.test/middle@v1.0.0/same.go"):"a98333e9f5f2112b5902d3829972fd15a81c181885d596ed72708c247093dc02",
			}{
				raw,err:=os.ReadFile(path)
				if err!=nil||externalSHA(raw)!=digest{t.Fatalf("different exact retained runtime-root native source: %s",path)}
			}
			observed,stderr,buildLog=runtimeNative["go.stdout"],runtimeNative["go.stderr"],runtimeNative["go-build.stderr"]
		}else if reuseAction{
			mainSHA:="3719bc592f8139139293b3ec47f94d19a46918c9f174bade3b1af5131d68c18e"
			if name=="action-explicit-slices"{mainSHA="8d4c0d369554fa2895cf7ec1c0cd3d70ca109f5b65d0492e65f274a7b80cec86"}
			for path,digest:=range map[string]string{
				filepath.Join(app,"same.go"):mainSHA,
				filepath.Join(app,"go.mod"):"172335a6bc022d8016806b6568ed93e7d9eaf24499e134607526309bfb189cdf",
				filepath.Join(cache,"example.test/base@v1.0.0/same.go"):"3cec7b16b3aaabb86fa674faba54d575f5a79fc8965d57f30c126430b2ca0ded",
				filepath.Join(cache,"example.test/middle@v1.0.0/same.go"):"a98333e9f5f2112b5902d3829972fd15a81c181885d596ed72708c247093dc02",
			}{
				raw,err:=os.ReadFile(path)
				if err!=nil||externalSHA(raw)!=digest{t.Fatalf("different exact retained explicit action native source: %s",path)}
			}
			prior:=actionNative[name]
			observed,stderr,buildLog=prior["go.stdout"],prior["go.stderr"],prior["go-build.stderr"]
		}else{
			buildArgs:=[]string{"build","-mod=readonly","-o",stock,"."}
			if name=="historic-implicit-donor"{buildArgs=append([]string{"build","-x","-a"},buildArgs[1:]...)}
			_,buildLog=run(name+"-go-build",app,native,0,goTool,buildArgs...)
			observed,stderr=run(name+"-go",work,direct,0,stock)
		}
		if name=="historic-implicit-donor"{
			matched:=false
			for _,line:=range bytes.Split(buildLog,[]byte{'\n'}){
				if bytes.Contains(line,[]byte("-p example.test/base "))&&bytes.Contains(line,[]byte("-lang=go1.16 ")){matched=true}
			}
			if !matched{t.Fatal("actual native donor compile did not use the pinned implicit Go1.16 language")}
		}
		if string(observed) != row.variation.expectedStdout() || string(stderr)!=row.variation.expectedStderr {
			t.Fatalf("different scoped Go startup witness: %q %q", observed, stderr)
		}
		if rootDomainOnly{
			// Actual selected command metadata and exact original module/source
			// bytes, not a fabricated ImportPath or a rewritten donor module.
			raw,stderr:=run(name+"-selected-main",app,native,0,goTool,"list","-mod=readonly","-compiled","-json",".")
			var selected typedIRSelectedListPackage
			if len(stderr)!=0||json.Unmarshal(raw,&selected)!=nil||selected.ImportPath!="example.test"||
				selected.Module==nil||!selected.Module.Main||selected.Module.Path!="example.test"||
				selected.Module.GoVersion!="1.26.3"||selected.Module.Replace!=nil||selected.Name!="main"||
				selected.Dir!=app||selected.Module.Dir!=app||
				!slices.Equal(selected.GoFiles,[]string{row.variation.mainName()}){
				t.Fatalf("wrong actual selected root-domain main metadata: %s",raw)
			}
			if !bytes.Equal(read(filepath.Join(app,"go.mod")),[]byte(row.variation.mainMod()))||
				!bytes.Equal(read(filepath.Join(app,row.variation.mainName())),[]byte(row.variation.main)){
				t.Fatal("different exact original root-domain command/module bytes")
			}
			for _,name2:=range []string{"go.mod","go.sum",row.variation.mainName()}{
				write(name+"-original-"+name2,read(filepath.Join(app,name2)))
			}
		}
		var selectedRoots *typedIRArchivedRuntimeRoots
		selectedPins := maps.Clone(typedIRArchivedRuntimeRootPins)
		if strings.HasPrefix(name,"independent-")||strings.HasPrefix(name,"action-"){
			// Retain the complete real native Go-list dependency graph
			// and the deterministic lexical-ready order. This is source
			// ordering evidence, not proof of stock native effects.
			raw,stderr:=run(name+"-selected-graph",app,native,0,goTool,"list","-mod=readonly","-deps","-compiled","-json",".")
			selected,err:=typedIRArchiveSelectedRows(raw)
			if len(stderr)!=0||err!=nil{t.Fatalf("invalid actual selected startup graph: %v",err)}
			if reuseRuntime||reuseAction{
				priorRaw:=runtimeNative["selected-graph.stdout"]
				if reuseAction{priorRaw=actionNative[name]["selected-graph.stdout"]}
				old,err:=archiveTestNormalizedSelected(priorRaw)
				now,err2:=archiveTestNormalizedSelected(raw)
				if err!=nil||err2!=nil||!reflect.DeepEqual(old,now){
					t.Fatalf("current actual selected runtime-root origin/metadata differs from retained native: %v %v",err,err2)
				}
			}
			rows:=map[string]typedIRSelectedListPackage{}
			edges:=map[string][]string{}
			for _,row:=range selected{rows[row.ImportPath]=row}
			for path,row:=range rows{
				edges[path],err=typedIRArchivedDirect(row,rows)
				if err!=nil{t.Fatal(err)}
			}
			selectedRoots,err=typedIRArchivedRuntimeRootPlan(rows,edges,"example.test/command")
			if err!=nil{t.Fatal(err)}
			write(name+"-selected-lexical-order.txt",[]byte(strings.Join(selectedRoots.EffectiveOrder,"\n")+"\n"))
			// Keep the original native selection comparable with retained
			// evidence. In the independent iter cases also inspect the
			// actual exports from this fixture, before invoking the CLI.
			wantAction:=name=="independent-explicit-stock-action"||strings.HasPrefix(name,"action-")
			if wantAction {
				raw, diagnostic := run(name+"-native-exports", app, native, 0, goTool,
					"list", "-mod=readonly", "-deps", "-compiled", "-export", "-json", ".")
				exports, err := typedIRArchiveSelectedRows(raw)
				if err != nil || len(diagnostic) != 0 || len(exports) != len(selected) {
					t.Fatalf("different native task graph: %v %s", err, diagnostic)
				}
				for i, listed := range exports {
					original := selected[i]
					// Only -export requests the archive and its build ID.
					// Keep any build ID the first list did supply binding.
					original.Export = listed.Export
					if original.BuildID == "" {
						original.BuildID = listed.BuildID
					}
					if !reflect.DeepEqual(original, listed) {
						t.Fatalf("export selection changed for %s", listed.ImportPath)
					}
					rows[listed.ImportPath] = listed
				}
				env, diagnostic := run(name+"-native-task-env", app, native, 0, goTool, "env", "-json", "GOROOT", "GOCACHE")
				var profile typedIRGoEnvironment
				if len(diagnostic) != 0 || json.Unmarshal(env, &profile) != nil {
					t.Fatalf("invalid native task profile: %s", diagnostic)
				}
				probe := exec.Command(goTool, "version")
				probe.Dir, probe.Env = app, native
				tasks, err := typedIRExecutableInitTasks(rows, edges, "example.test/command", func(id string) string { return id }, profile, probe, captureTypedIRStartupSDK(profile.GOROOT))
				if err != nil {
					t.Fatal(err)
				}
				selectedRoots, err = typedIRArchivedRuntimeRootPlanWithPriorities(rows, edges, "example.test/command", tasks)
				if err != nil {
					t.Fatal(err)
				}
				maps.Copy(selectedPins, typedIRExecutableInitPins)
			}
			order:=selectedRoots.EffectiveOrder
			prefix:=row.variation.donorPrefix
			if prefix==""{prefix="example.test"}
			base,middle:=slices.Index(order,prefix+"/base"),slices.Index(order,prefix+"/middle")
			main,rootPos:=slices.Index(order,"example.test/command"),slices.Index(order,"runtime")
			if rootPos<0||base<=rootPos||middle<=base||main<=middle{t.Fatalf("different actual effective runtime-first source order: %v",order)}
			if slices.Contains(order,"iter")!=wantAction{t.Fatalf("fixture does not isolate actual selected stock action: %v",order)}
			if name=="action-before-independent-source"{
				if i:=slices.Index(order,"iter");i<=rootPos||i>=base{t.Fatalf("fixture lacks actual stock action before independent source: %v",order)}
			}else if wantAction{
				if i:=slices.Index(order,"iter");i<=middle||i>=main{t.Fatalf("fixture lacks actual stock action after independent source: %v",order)}
			}else if i:=slices.Index(order,"math/bits");i<0||i>=rootPos||!slices.Contains(selectedRoots.ImplicitOnly,"runtime"){
				t.Fatalf("fixture lacks actual implicit runtime bootstrap: %v",order)
			}
			write(name+"-selected-effective-order.txt",[]byte(strings.Join(order,"\n")+"\n"))
		}
		if strings.HasPrefix(name,"sidecars-"){
			// Authenticate the actual native selected metadata, not a
			// guessed extension class. Retain the raw driver stdout.
			raw,stderr:=run(name+"-selected-metadata",app,native,0,goTool,"list","-mod=readonly","-compiled","-json","example.test/base")
			var selected typedIRSelectedListPackage
			if len(stderr)!=0||json.Unmarshal(raw,&selected)!=nil||selected.ImportPath!="example.test/base"||
				!slices.Equal(selected.GoFiles,[]string{"same.go"}){
				t.Fatalf("wrong actual selected sidecar metadata: %s",raw)
			}
			switch name{
			case "sidecars-ordinary":
				if typedIRArchivedForeign(selected.GoPackage){t.Fatalf("arbitrary non-Go metadata has build effects: %s",raw)}
			case "sidecars-embedded":
				if !slices.Equal(selected.EmbedFiles,[]string{"settings.toml"})||!slices.Equal(selected.EmbedPatterns,[]string{"settings.toml"}){t.Fatalf("actual embed metadata missing: %s",raw)}
			case "sidecars-native-assembly":
				if !slices.Equal(selected.SFiles,[]string{"probe_amd64.s"}){t.Fatalf("actual assembly metadata missing: %s",raw)}
			}
			for i,m:=range row.variation.baseMembers{
				body:=read(filepath.Join(cache,"example.test/base@v1.0.0",filepath.FromSlash(m.name)))
				if !bytes.Equal(body,[]byte(m.body)){t.Fatalf("different actual selected archive member: %s",m.name)}
				write(fmt.Sprintf("%s-member-%d.bin",name,i),body)
			}
		}
		if admissionOnly{
			raw,diagnostic:=run(name+"-selected-graph",app,native,0,goTool,"list","-mod=readonly","-deps","-compiled","-json",".")
			selected,err:=typedIRArchiveSelectedRows(raw)
			if len(diagnostic)!=0||err!=nil{t.Fatalf("invalid actual selected source admission graph: %v",err)}
			if reuseInert{archiveTestInertJoinRetained(t,inertPrior,app,cache,raw)}
			owners:=map[string]typedIRSelectedListPackage{}
			for _,owner:=range selected{
				if !owner.Standard&&owner.Module!=nil&&!owner.Module.Main{owners[owner.ImportPath]=owner}
			}
			modules:=archiveTestModules(row.variation)
			if len(owners)!=len(modules){t.Fatal("unexpected actual selected versioned donor roster")}
			for i,mod:=range modules{
				owner,ok:=owners[mod.path]
				if !ok||owner.Module.Path!=mod.path||owner.Module.Version!="v1.0.0"||owner.Module.GoVersion!=mod.language||owner.Module.Replace!=nil{
					t.Fatalf("different actual selected donor metadata: %s",mod.path)
				}
				physical:=filepath.Join(cache,"cache/download",filepath.FromSlash(mod.path),"@v","v1.0.0.mod")
				body:=read(physical)
				expected:="module "+mod.path+"\n"
				if mod.language!=""{expected+="\ngo "+mod.language+"\n"}
				expected+=mod.require
				if !bytes.Equal(body,[]byte(expected)){t.Fatal("different actual authenticated source donor manifest")}
				write(fmt.Sprintf("%s-donor-%d.mod",name,i),body)
				if name=="canonical-donor-retract"&&mod.path=="example.test/base"{
					if externalSHA(body)!=archiveTestDonorRetractSHA{t.Fatal("different independent base donor metadata bytes")}
					// Check the actual canonical parser result on these same
					// selected physical bytes, without another Go app run.
					parser,err:=newTypedIRArchiveDonorManifestParser(app,archiveTestDonorParserProfile(t,app))
					if err!=nil{t.Fatal(err)}
					proof,err:=parser.parse(body,typedIRArchivedModulePin{Path:mod.path,Language:mod.language})
					if err!=nil||proof==nil||proof.RetractCount!=3||proof.SHA256!=archiveTestDonorRetractSHA{t.Fatalf("canonical donor receipt differs: %v",err)}
					evidence,err:=json.Marshal(proof);if err!=nil{t.Fatal(err)}
					write(name+"-canonical-donor.json",evidence)
				}
				if name=="canonical-donor-inert"{
					parser,err:=newTypedIRArchiveDonorManifestParser(app,archiveTestDonorParserProfile(t,app))
					if err!=nil{t.Fatal(err)}
					proof,err:=parser.parse(body,typedIRArchivedModulePin{Path:mod.path,Language:mod.language})
					if err!=nil||proof==nil||proof.IgnoredExcludeCount!=([]int{1,0})[i]||proof.IgnoredReplaceCount!=([]int{0,1})[i]{
						t.Fatalf("different actual ignored donor metadata proof: %+v %v",proof,err)
					}
					evidence,err:=json.Marshal(proof);if err!=nil{t.Fatal(err)}
					write(fmt.Sprintf("%s-donor-%d-canonical.json",name,i),evidence)
				}
				if mod.path=="example.test/zeta"{
					if !slices.Equal(owner.SFiles,[]string{"probe_amd64.s"}){t.Fatal("actual selected donor assembly source absent")}
					for j,member:=range mod.members{
						body:=read(filepath.Join(cache,filepath.FromSlash(mod.path+"@v1.0.0"),member.name))
						if !bytes.Equal(body,[]byte(member.body)){t.Fatal("different actual selected foreign source bytes")}
						write(fmt.Sprintf("%s-zeta-%d.bin",name,j),body)
					}
				}
			}
		}
		var actualSelectedGo map[string][]string
		if selectionOnly{
			raw,diagnostic:=run(name+"-selected-go-metadata",app,native,0,goTool,"list","-mod=readonly","-deps","-compiled","-json",".")
			if len(diagnostic)!=0{t.Fatal("unexpected actual source selection diagnostic")}
			actualSelectedGo=archiveTestSelectedGoMetadata(t,raw)
			if reuseFixed{archiveTestSelectedFixedJoinRetained(t,fixedPrior,app,cache,row.variation,raw)}
			for i,member:=range row.variation.baseMembers{
				body:=read(filepath.Join(cache,"example.test/base@v1.0.0",member.name))
				if !bytes.Equal(body,[]byte(member.body)){t.Fatal("different actual original selected/ignored/test source inventory bytes")}
				write(fmt.Sprintf("%s-original-donor-%d.bin",name,i),body)
			}
			for i,member:=range row.variation.localMembers{
				body:=read(filepath.Join(app,member.name))
				if !bytes.Equal(body,[]byte(member.body)){t.Fatal("different actual selected original local file")}
				write(fmt.Sprintf("%s-original-local-%d.bin",name,i),body)
			}
		}
		if streamingOnly{
			raw,diagnostic:=run(name+"-selected-metadata",app,native,0,goTool,"list","-mod=readonly","-compiled","-json","example.test/base")
			var selected typedIRSelectedListPackage
			if len(diagnostic)!=0||json.Unmarshal(raw,&selected)!=nil||
				selected.ImportPath!="example.test/base"||!slices.Equal(selected.GoFiles,[]string{"same.go"})||typedIRArchivedForeign(selected.GoPackage){
				t.Fatalf("different actual streaming archive selected source: %s",raw)
			}
			zipPath:=filepath.Join(cache,"cache/download/example.test/base/@v/v1.0.0.zip")
			size,digest:=archiveTestStreamingFile(t,zipPath)
			if size<=16<<20||size>typedIRArchiveZipMax{t.Fatalf("fixture does not exceed old ZIP bound: %d",size)}
			var members [][3]any
			for _,m:=range row.variation.baseMembers{
				n,sha:=archiveTestStreamingFile(t,filepath.Join(cache,"example.test/base@v1.0.0",filepath.FromSlash(m.name)))
				if n!=int64(len(m.body))||sha!=externalSHA([]byte(m.body)){t.Fatalf("different actual original sidecar: %s",m.name)}
				members=append(members,[3]any{m.name,n,sha})
			}
			snapshot,hash,err:=typedIRArchiveReadModule(cache,"cache/download/example.test/base/@v/v1.0.0.zip","example.test/base@v1.0.0/",map[string]bool{"":true},typedIRArchiveSelectedBytesMax)
			if err!=nil{t.Fatal(err)}
			for _,m:=range row.variation.baseMembers{
				p,ok:=snapshot.members[m.name]
				if !ok||p.captured||p.source!=nil||p.size!=int64(len(m.body))||p.sha!=externalSHA([]byte(m.body)){t.Fatalf("sidecar was lost or materialized in streaming snapshot: %s",m.name)}
			}
			receipt,err:=json.MarshalIndent(map[string]any{"zip_bytes":size,"zip_sha256":digest,"archive_h1":hash,"uncompressed_bytes":snapshot.uncompressedBytes,"retained_selected_bytes":snapshot.retainedBytes,"members":members},"","  ")
			if err!=nil{t.Fatal(err)}
			write(name+"-streaming-custody.json",receipt)
		}
		assertNeverReadAbsent:=func(){
			if name!="canonical-donor-inert"{return}
			for _,abs:=range []string{filepath.Join(app,"never-read"),filepath.Join(cache,"example.test/middle@v1.0.0","never-read")}{
				if _,err:=os.Lstat(abs);!os.IsNotExist(err){t.Fatal("ignored donor replacement destination exists or was materialized")}
			}
		}
		assertNeverReadAbsent()
		want := 0
		if row.diagnostic != ""||row.variation.compatibilityNegative {
			want = 2
		}
		translateArgs:=[]string{"translate", "--backend", "typed-ir", "--source", app, "--package", ".", "--tests", "omit", "--postprocess", "none", "--out", crate}
		if manualOnly{translateArgs=append(translateArgs,"--manual-adapters",manualPath)}
		var sourceAdmissionPath string
		if admissionOnly&&name=="archive-admission-batch"{
			sourceAdmissionPath=filepath.Join(work,"archive-admission-batch.json")
			translateArgs=append(translateArgs,"--diagnostics",sourceAdmissionPath,"--diagnostic-scope","selected")
		}
		stdout, stderr := run(name+"-translate", work, goEnv, want, cli,translateArgs...)
		assertNeverReadAbsent()
		// Only the admitted selected-source variant can enter here.
		// Keep the exact generated crate before any later witness
		// assertions so a harness failure never loses the Rust inputs.
		if selectionOnly&&want==0{archiveTestRetainSelectedCrate(t,crate,evidence,name)}
		if want != 0 {
			var why Reject
			_, statErr := os.Lstat(crate)
			if sourceAdmissionPath==""&&len(stdout)!=0||!os.IsNotExist(statErr)||json.Unmarshal(stderr,&why)!=nil||why.Code==""||why.Detail==""||
				!row.variation.compatibilityNegative&&why.Detail!=row.diagnostic {
				t.Fatalf("non-atomic or different startup refusal: %q %q", stdout, stderr)
			}
			if sourceAdmissionPath!=""{
				raw:=read(sourceAdmissionPath);write(name+"-source-admission.json",raw)
				archiveTestAdmissionReport(t,raw,why)
			}
			continue
		}
		modules := archiveTestModules(row.variation)
		type original struct{ owner, raw string }
		expected := map[string]original{
			row.variation.mainName(): {row.variation.mainModulePath(), row.variation.main},
		}
		if selectionOnly{
			for _,member:=range row.variation.localMembers{
				if !slices.Contains(actualSelectedGo[row.variation.mainModulePath()],member.name){t.Fatal("missing actual selected local Go variant")}
				expected[member.name]=original{row.variation.mainModulePath(),member.body}
			}
		}
		for _, module := range modules {
			for _, member := range module.members {
				if !strings.HasSuffix(member.name,".go"){continue}
				owner := module.path
				if dir := filepath.ToSlash(filepath.Dir(member.name)); dir != "." {
					owner += "/" + dir
				}
				if selectionOnly&&!slices.Contains(actualSelectedGo[owner],filepath.Base(member.name)){continue}
				expected["@modules/"+module.path+"@v1.0.0/"+member.name] = original{owner, member.body}
			}
		}
		if !bytes.Equal(stdout, []byte(fmt.Sprintf("typed-ir: generated %d Go source counterparts\n", len(expected)))) || len(stderr) != 0 {
			t.Fatal("unexpected CLI success output")
		}
		if selectionOnly{
			versions:=archiveTestSelectedGoFileVersions(t,app)
			write(name+"-checked-file-versions.json",versions)
			if reuseFixed&&(!bytes.Equal(stdout,fixedPrior[name+"-translate.stdout"])||
				!bytes.Equal(stderr,fixedPrior[name+"-translate.stderr"])||!bytes.Equal(versions,fixedPrior[name+"-checked-file-versions.json"])){
				t.Fatal("current fixed-slot translation/source proof differs from retained actual")
			}
		}
		origin := read(filepath.Join(crate,"go2rust-ordinary-archive-source.json"))
		if reuseHistorical&&(!bytes.Equal(origin,retained["archive-origin.json"])||!bytes.Equal(stdout,retained["translate.stdout"])||!bytes.Equal(stderr,retained["translate.stderr"])){
			t.Fatal("current retranslation does not match the exact retained native source/module origin")
		}
		var pins struct {
			Schema, GoModSHA, GoSumSHA string
			Modules                    []typedIRArchivedModulePin
			Sources                    []struct{ Go, Package, SHA256 string }
		}
		sum := read(filepath.Join(app, "go.sum"))
		archiveExpected:=0
		for logical:=range expected{if strings.HasPrefix(logical,"@modules/"){archiveExpected++}}
		if json.Unmarshal(origin, &pins) != nil || pins.Schema != "go2rust-ordinary-archive-source/v1" ||
			externalSHA(read(filepath.Join(app, "go.mod"))) != pins.GoModSHA || externalSHA(sum) != pins.GoSumSHA ||
			len(pins.Modules) != len(modules) || len(pins.Sources) != archiveExpected {
			t.Fatal("different ordinary module origin receipt")
		}
		var donorSumLines []string
		seenArchive := map[string]bool{}
		for i, module := range modules {
			m := pins.Modules[i]
			packages := []string{}
			for _, member := range module.members {
				if !strings.HasSuffix(member.name,".go"){continue}
				logical := "@modules/" + module.path + "@v1.0.0/" + member.name
				selected,ok:=expected[logical]
				if !ok{
					if selectionOnly{continue}
					t.Fatalf("missing original expected archive source: %s",logical)
				}
				owner := selected.owner
				if !slices.Contains(packages, owner) {
					packages = append(packages, owner)
				}
			}
			slices.Sort(packages)
			if m.Path != module.path || m.Version != "v1.0.0" || m.Language != module.language ||
				!slices.Equal(m.Packages, packages) || !typedIRExternalSum(m.Sum) || !typedIRExternalSum(m.GoModSum) {
				t.Fatalf("different physical module provenance: %s", module.path)
			}
			donorSumLines = append(donorSumLines, module.path+" v1.0.0 "+m.Sum, module.path+" v1.0.0/go.mod "+m.GoModSum)
		}
		for _, src := range pins.Sources {
			want, ok := expected[src.Go]
			leaf, archived := strings.CutPrefix(src.Go, "@modules/")
			if !ok || !archived || seenArchive[src.Go] || src.Package != want.owner ||
				src.SHA256 != externalSHA([]byte(want.raw)) ||
				externalSHA(read(filepath.Join(cache, filepath.FromSlash(leaf)))) != src.SHA256 {
				t.Fatalf("different physical dependency provenance: %s", src.Go)
			}
			seenArchive[src.Go] = true
		}
		actualLines := strings.Split(strings.TrimSuffix(string(sum), "\n"), "\n")
		slices.Sort(donorSumLines)
		slices.Sort(actualLines)
		if !slices.Equal(actualLines, donorSumLines) {
			t.Fatal("receipt disagrees with exact ordinary Go sum entries")
		}
		write(name+"-archive-origin.json", origin)
		if manualOnly{
			raw:=archiveTestManualReceipt(t,app,crate,row.variation)
			write(name+"-manual-receipt.json",raw)
			write(name+"-manual-input.json",read(manualPath))
			write(name+"-hand-source.rs",read(filepath.Join(app,"owned","bridge.rs")))
			write(name+"-original-archive-source.go",read(filepath.Join(cache,"example.test/base@v1.0.0","same.go")))
			var typedReceipt typedIRManualAssetReceipt
			if err=json.Unmarshal(raw,&typedReceipt);err!=nil{t.Fatal(err)}
			ad:=typedReceipt.Adapters[0]
			write(name+"-emitted-hand.rs",read(filepath.Join(crate,filepath.FromSlash(ad.SourcePath))))
			write(name+"-emitted-wrapper.rs",read(filepath.Join(crate,filepath.FromSlash(ad.WrapperPath))))
		}
		if selectedRoots!=nil{
			rootRaw:=read(filepath.Join(crate,"go2rust-ordinary-archive-runtime-roots.json"))
			write(name+"-runtime-roots.json",rootRaw)
			var receipt struct{
				Schema string
				typedIRArchivedRuntimeRoots
				SDKSourceSHA256 map[string]string
			}
			if json.Unmarshal(rootRaw,&receipt)!=nil||receipt.Schema!=typedIRArchivedRuntimeRootSchema||
				!reflect.DeepEqual(&receipt.typedIRArchivedRuntimeRoots,selectedRoots)||
				!reflect.DeepEqual(receipt.SDKSourceSHA256,selectedPins){
				t.Fatalf("different actual emitted executable-runtime-root receipt: %s",rootRaw)
			}
			if strings.HasPrefix(name,"action-"){
				prefix:=row.variation.donorPrefix
				if prefix==""{prefix="example.test"}
				actionRaw:=read(filepath.Join(crate,"go2rust-ordinary-archive-stock-actions.json"))
				rootRust:=read(filepath.Join(crate,"src/main.rs"))
				iterRaw:=read(filepath.Join(crate,"go2rust-stock-iter-init.json"))
				archiveTestActionPhysicalReceipt(t,name,prefix,selectedRoots,actionRaw,rootRust,iterRaw)
				write(name+"-stock-actions.json",actionRaw)
				write(name+"-actual-root.rs",rootRust)
				write(name+"-stock-iter-init.json",iterRaw)
			}
		}
		historical,err:=os.ReadFile(filepath.Join(crate,"go2rust-ordinary-archive-compatibility.json"))
		if row.variation.language=="1.12"{
			if err==nil{write(name+"-compatibility.json",historical)}
			const frozenDefaults="asynctimerchan=1,containermaxprocs=0,cryptocustomrand=1,decoratemappings=0,gotestjsonbuildtext=1,gotypesalias=0,httpcookiemaxnum=0,httplaxcontentlength=1,httpmuxgo121=1,httpservecontentkeepheaders=1,multipathtcp=0,netedns0=0,panicnil=1,randseednop=0,rsa1024min=0,tls10server=1,tls3des=1,tlsmlkem=0,tlsrsakex=1,tlssecpmlkem=0,tlssha1=1,tlsunsafeekm=1,updatemaxprocs=0,urlmaxqueryparams=0,urlstrictcolons=0,winreadlinkvolume=0,winsymlink=0,x509keypairleaf=0,x509negativeserial=1,x509rsacrt=0,x509sha256skid=0,x509usepolicies=0"
			var proof typedIRArchivedCompatibilityReceipt
			if err!=nil||json.Unmarshal(historical,&proof)!=nil||proof.Schema!="go2rust-ordinary-archive-compatibility/v1"||
				proof.Language!="1.12"||proof.TableSHA!=typedIRArchivedGodebugTableSHA||len(proof.Effects)!=32||
				proof.EffectiveDefaults!=frozenDefaults||!slices.Equal(proof.OpaqueImports,[]string{"fmt"}){
				t.Fatalf("different actual historical compatibility receipt: %v %s",err,historical)
			}
			var proved []typedIRArchivedDefaultSetting
			for _,effect:=range proof.Effects{
				if effect.Reason==""{t.Fatal("missing historical setting-specific proof reason")}
				proved=append(proved,effect.typedIRArchivedDefaultSetting)
			}
			if typedIRArchivedDefaultString(proved)!=frozenDefaults{t.Fatalf("different exact proved historical settings: %s",typedIRArchivedDefaultString(proved))}
		}else if !os.IsNotExist(err){t.Fatalf("unexpected historical runtime compatibility receipt: %v",err)}
		implicit,err:=os.ReadFile(filepath.Join(crate,"go2rust-ordinary-archive-implicit-language.json"))
		if row.variation.implicitBase{
			if err==nil{write(name+"-implicit-language.json",implicit)}
			var proof struct{Schema,DriverSourceSHA string;Files []typedIRArchivedImplicitLanguageRow}
			if err!=nil||json.Unmarshal(implicit,&proof)!=nil||
				proof.Schema!="go2rust-ordinary-archive-implicit-language/v1"||proof.DriverSourceSHA!=typedIRArchivedImplicitLanguageSHA||
				len(proof.Files)!=1||proof.Files[0]!=(typedIRArchivedImplicitLanguageRow{Package:"example.test/base",File:"same.go",DeclaredLanguage:"",EffectiveLanguage:"go1.16"}){
				t.Fatalf("different actual donor implicit language receipt: %v",err)
			}
		}else if !os.IsNotExist(err){t.Fatalf("unexpected implicit language receipt: %v",err)}
		manifest := read(filepath.Join(crate, "go2rust-manifest.json"))
		var rows struct {
			Files []Entry `json:"files"`
		}
		if json.Unmarshal(manifest, &rows) != nil || len(rows.Files) != len(expected) {
			t.Fatal("wrong physical counterpart manifest")
		}
		write(name+"-manifest.json", manifest)
		var mapped []string
		for _, e := range rows.Files {
			raw, ok := expected[e.Go]
			leaf := "src/go/" + strings.TrimSuffix(e.Go, ".go") + ".rs"
			if !ok || e.Rust != leaf || e.Role != "production" || e.Package != raw.owner || e.SHA256 != externalSHA([]byte(raw.raw)) {
				t.Fatalf("wrong retained counterpart: %+v", e)
			}
			delete(expected, e.Go)
			mapped = append(mapped, e.Rust)
		}
		rustLeaves := archiveTestCrateSources(t, crate)
		for _, leaf := range mapped {
			if !slices.Contains(rustLeaves, leaf) {
				t.Fatalf("missing generated counterpart %s", leaf)
			}
		}
		if streamingOnly{
			// Mutate a single byte of the exact same extracted sidecar,
			// not the ZIP. Original native and emitted crate remain intact.
			rel:=filepath.Join(cache,"example.test/base@v1.0.0",filepath.FromSlash(archiveTestStreamingLarge))
			info,err:=os.Stat(rel)
			if err!=nil||!info.Mode().IsRegular(){t.Fatal("missing authenticated original large member")}
			if err=os.Chmod(rel,0600);err!=nil{t.Fatal(err)}
			f,err:=os.OpenFile(rel,os.O_RDWR,0600);if err!=nil{t.Fatal(err)}
			var value [1]byte
			const offset=9*1024*1024
			if _,err=f.ReadAt(value[:],offset);err!=nil{t.Fatal(err)}
			value[0]^=1
			if _,err=f.WriteAt(value[:],offset);err!=nil{t.Fatal(err)}
			if err=f.Close();err!=nil{t.Fatal(err)}
			n,sha:=archiveTestStreamingFile(t,rel)
			if n!=18<<20||sha!=archiveTestStreamingMutatedSHA{t.Fatal("independent exact mutated sidecar pin differs")}
			write(name+"-mutation.txt",[]byte(fmt.Sprintf("bytes=%d\nsha256=%s\noffset=%d\n",n,sha,offset)))
			badOut:=filepath.Join(work,"mutated-large-archive")
			mutationArgs:=append([]string(nil),translateArgs...)
			mutationArgs[len(mutationArgs)-1]=badOut
			badStdout,badStderr:=run(name+"-mutation-translate",work,goEnv,2,cli,mutationArgs...)
			var refusal Reject
			if _,statErr:=os.Lstat(badOut);len(badStdout)!=0||!os.IsNotExist(statErr)||json.Unmarshal(badStderr,&refusal)!=nil||
				!strings.Contains(refusal.Detail,"archived extracted package bytes differ"){
				t.Fatalf("mutated sidecar did not atomically refuse: %q %q",badStdout,badStderr)
			}
			f,err=os.OpenFile(rel,os.O_RDWR,0600);if err!=nil{t.Fatal(err)}
			value[0]^=1
			if _,err=f.WriteAt(value[:],offset);err!=nil{t.Fatal(err)}
			if err=f.Close();err!=nil{t.Fatal(err)}
			if err=os.Chmod(rel,info.Mode().Perm());err!=nil{t.Fatal(err)}
			n,sha=archiveTestStreamingFile(t,rel)
			if n!=18<<20||sha!=archiveTestStreamingLargeSHA{t.Fatal("failed to restore test-owned exact source")}
		}
		// The stock reference process has already ended and its bytes/status
		// are retained. Its executable is not present when testing Rust.
		if reuseNative{
			if _,err=os.Lstat(stock);!os.IsNotExist(err){t.Fatal("unexpected native executable in historical resume")}
		}else if err=os.Remove(stock);err!=nil{t.Fatal(err)}
		// Detach every original path, including both cache leaves and the
		// local proxy. Only the checked emitted crate and Linux toolchain are
		// visible on the Rust build path. Fixture cleanup remains test-owned.
		t.Cleanup(func() {
			// Restore the test-owned cache name so its cleanup restores
			// permissions on the standard read-only module directories.
			detached := filepath.Join(filepath.Dir(cache), "detached-cache")
			if _, err := os.Lstat(detached); os.IsNotExist(err) {
				return
			}
			if err := os.Rename(detached, cache); err != nil {
				t.Error(err)
			}
		})
		for _, src := range []string{app, cache, filepath.Join(filepath.Dir(app), "proxy")} {
			if err = os.Rename(src, filepath.Join(filepath.Dir(src), "detached-"+filepath.Base(src))); err != nil {
				t.Fatal(err)
			}
		}
		for _, profile := range []string{"debug", "release"} {
			target := filepath.Join(work, "target-"+name+"-"+profile)
			args := []string{"build", "--offline", "--locked", "--target-dir", target, "--message-format=json-render-diagnostics"}
			if profile == "release" {
				args = append(args, "--release")
			}
			cargoOutput, _ := run(name+"-"+profile+"-cargo", crate, rustEnv, 0, filepath.Join(tools, "cargo"), args...)
			executable := ""
			for _, line := range bytes.Split(bytes.TrimSpace(cargoOutput), []byte{'\n'}) {
				var msg struct {
					Reason, Executable string
					Target             struct{ Kind []string }
				}
				if json.Unmarshal(line, &msg) != nil {
					t.Fatalf("%s: invalid cargo artifact stream", profile)
				}
				if msg.Reason != "compiler-artifact" || msg.Executable == "" {
					continue
				}
				if executable != "" || len(msg.Target.Kind) != 1 || msg.Target.Kind[0] != "bin" ||
					filepath.Dir(msg.Executable) != filepath.Join(target, profile) {
					t.Fatalf("%s: ambiguous or unconfined actual cargo executable", profile)
				}
				executable = msg.Executable
			}
			if executable == "" {
				t.Fatalf("%s: missing actual cargo executable", profile)
			}
			dirEntries, err := os.ReadDir(rustRun)
			if err != nil || len(dirEntries) != 0 {
				t.Fatal("Rust process working directory is not empty")
			}
			out, stderr := run(name+"-"+profile, rustRun, direct, 0, executable)
			if !bytes.Equal(out, observed) || string(stderr)!=row.variation.expectedStderr {
				t.Fatalf("%s: different actual Rust stdout/stderr", profile)
			}
			files, err := filepath.Glob(filepath.Join(target, profile, "deps", "go2rust_output-*.d"))
			if err != nil || len(files) != 1 {
				t.Fatalf("%s: missing fresh actual Rust dep-info", profile)
			}
			deps := read(files[0])
			archiveTestRustDepInfo(t, crate, files[0], deps, rustLeaves)
			write(name+"-"+profile+".rustc-dep-info", deps)
		}
	}
}

// Scope the proof to one dependency-free binary. Cargo cannot discover a
// project build script or an inherited config from any of the crate's
// ancestors; the test separately gives it a fresh CARGO_HOME.
func archiveTestCrateSources(t *testing.T, crate string) []string {
	t.Helper()
	const manifest = "[package]\nname = \"go2rust-output\"\nversion = \"0.0.0\"\nedition = \"2021\"\npublish = false\n"
	const lock = "# Generated by go2rust.\nversion = 4\n\n[[package]]\nname = \"go2rust-output\"\nversion = \"0.0.0\"\n"
	for name, want := range map[string]string{"Cargo.toml": manifest, "Cargo.lock": lock} {
		got, err := os.ReadFile(filepath.Join(crate, name))
		if err != nil || string(got) != want {
			t.Fatalf("unexpected Cargo package/dependency topology: %s", name)
		}
	}
	for dir := crate; ; dir = filepath.Dir(dir) {
		if _, err := os.Lstat(filepath.Join(dir, ".cargo")); !os.IsNotExist(err) {
			t.Fatalf("unexpected Cargo ancestor configuration at %s", dir)
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	got := []string{}
	if err := filepath.WalkDir(crate, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(crate, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if rel == "src" || strings.HasPrefix(rel, "src/") {
			if d.IsDir() {
				if d.Name() == ".cargo" {
					return fmt.Errorf("unexpected Cargo configuration directory: %s", rel)
				}
				return nil
			}
			if !d.Type().IsRegular() || !strings.HasSuffix(rel, ".rs") || strings.ContainsAny(rel, " \t\r\n\\:") {
				return fmt.Errorf("unexpected generated Rust input: %s", rel)
			}
			got = append(got, rel)
			return nil
		}
		if d.Type().IsRegular() && !strings.Contains(rel, "/") && (rel == "Cargo.toml" || rel == "Cargo.lock" || rel == "LICENSE-Go" || rel == "PATENTS-Go" || strings.HasPrefix(rel, "go2rust-") && strings.HasSuffix(rel, ".json")) {
			return nil
		}
		return fmt.Errorf("unexpected generated crate input: %s", rel)
	}); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(got, "src/main.rs") {
		t.Fatal("missing sole ordinary Cargo entry")
	}
	slices.Sort(got)
	return got
}

// Read only the first real compiled target (not the following per-file phony
// declarations). It must enumerate each known generated Rust input exactly
// once, including both archived counterparts.
func archiveTestRustDepInfo(t *testing.T, crate, depFile string, data []byte, expected []string) {
	t.Helper()
	line, _, _ := strings.Cut(string(data), "\n")
	left, right, ok := strings.Cut(line, ": ")
	if !ok || left != depFile || len(data) > 256*1024 {
		t.Fatal("unexpected first rustc dep-info target")
	}
	found := []string{}
	for _, raw := range strings.Fields(right) {
		if filepath.IsAbs(raw) {
			if !in(crate, raw) {
				t.Fatalf("unexpected external rustc input %s", raw)
			}
			rel, err := filepath.Rel(crate, raw)
			if err != nil {
				t.Fatal(err)
			}
			raw = filepath.ToSlash(rel)
		}
		if !strings.HasPrefix(raw, "src/") || filepath.ToSlash(filepath.Clean(raw)) != raw || slices.Contains(found, raw) {
			t.Fatalf("invalid or repeated rustc input %s", raw)
		}
		found = append(found, raw)
	}
	slices.Sort(found)
	if !slices.Equal(found, expected) {
		t.Fatalf("actual rustc dependency membership differs: got %v, want %v", found, expected)
	}
}


func archiveTestActionPhysicalReceipt(t *testing.T,name,prefix string,roots *typedIRArchivedRuntimeRoots,raw,rootRust,iterRaw []byte){
	t.Helper()
	var receipt struct{
		Schema,Root,RustSHA256 string
		EffectiveNativeOrder []string
		Start,End int
		Steps []typedIRArchivedStartupTraceRow
	}
	if json.Unmarshal(raw,&receipt)!=nil||receipt.Schema!="go2rust-ordinary-archive-stock-actions/v1"||
		receipt.Root!="src/main.rs"||receipt.RustSHA256!=externalSHA(rootRust)||
		!slices.Equal(receipt.EffectiveNativeOrder,roots.EffectiveOrder)||len(receipt.Steps)!=4||
		receipt.Start<0||receipt.End>len(rootRust)||receipt.End<=receipt.Start{
		t.Fatalf("different actual archived stock action receipt: %s",raw)
	}
	var iterProof struct{Package,PrivateVar,Initializer string;DuePackages []string}
	if json.Unmarshal(iterRaw,&iterProof)!=nil||iterProof.Package!="iter"||
		iterProof.Initializer!="new(int) boxed into any"||!slices.Equal(iterProof.DuePackages,[]string{"example.test/command"}){
		t.Fatalf("different actual stock action dependency proof: %s",iterRaw)
	}
	at:=receipt.Start;rank:=-1;actions:=0
	seen:=map[string]bool{}
	baseIndex,middleIndex,actionIndex:=-1,-1,-1
	for i,row:=range receipt.Steps{
		if row.Start!=at||row.End<row.Start||row.End>receipt.End||row.NativeIndex<=rank||
			row.NativeIndex>=len(roots.EffectiveOrder)||roots.EffectiveOrder[row.NativeIndex]!=row.Owner||
			seen[row.Owner]||externalSHA(rootRust[row.Start:row.End])!=row.SHA256{
			t.Fatalf("different actual archived startup physical step: %+v",row)
		}
		at,rank=row.End,row.NativeIndex;seen[row.Owner]=true
		switch row.Kind{
		case "source":
			if row.Source==0||row.ActionIndex!=-1{t.Fatal("different actual source initializer binding")}
			switch row.Owner{
			case prefix+"/base":
				baseIndex=i
				if row.Start==row.End{t.Fatal("missing actual generated base initializer code")}
			case prefix+"/middle":
				middleIndex=i
				if row.Start==row.End{t.Fatal("missing actual generated middle initializer code")}
			case "example.test/command":
			default:t.Fatalf("unexpected source owner in action trace: %s",row.Owner)
			}
		case "stock-action":
			if row.Owner!="iter"||row.Source!=0||row.ActionIndex!=0||
				string(rootRust[row.Start:row.End])!="    crate::go_iter_startup::initialize();\n"{
				t.Fatal("wrong actual emitted iter initialization statement")
			}
			actions++;actionIndex=i
		default:t.Fatalf("unexpected action trace kind: %s",row.Kind)
		}
	}
	if at!=receipt.End||actions!=1||baseIndex<0||middleIndex<=baseIndex||
		bytes.Count(rootRust,[]byte("crate::go_iter_startup::initialize();"))!=1{
		t.Fatal("missing or duplicate actual stock/source startup statements")
	}
	if name=="action-before-independent-source"{
		if actionIndex>=baseIndex{t.Fatal("actual iter statement was not before independent original source initializer")}
	}else if actionIndex<=middleIndex{t.Fatal("actual iter statement was not after independent original source initializer")}
}

func archiveTestRetainSelectedCrate(t *testing.T,crate,evidence,name string){
	t.Helper()
	leaves:=archiveTestCrateSources(t,crate)
	dest:=filepath.Join(evidence,name+"-emitted-crate")
	if err:=os.Mkdir(dest,0700);err!=nil{t.Fatal(err)}
	// archiveTestCrateSources already rejects unknown/nonregular
	// source and root entries; copy exact bytes without modifying crate.
	roots,err:=os.ReadDir(crate);if err!=nil{t.Fatal(err)}
	for _,entry:=range roots{
		if !entry.IsDir(){leaves=append(leaves,entry.Name())}
	}
	for _,leaf:=range leaves{
		src:=filepath.Join(crate,filepath.FromSlash(leaf))
		raw,err:=os.ReadFile(src);if err!=nil{t.Fatal(err)}
		dst:=filepath.Join(dest,filepath.FromSlash(leaf))
		if err=os.MkdirAll(filepath.Dir(dst),0700);err!=nil{t.Fatal(err)}
		if err=os.WriteFile(dst,raw,0600);err!=nil{t.Fatal(err)}
	}
}
