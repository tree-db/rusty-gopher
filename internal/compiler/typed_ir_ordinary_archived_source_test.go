package compiler

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const archiveTestBase = `package base
import "fmt"
type Token struct { N int }
func seed() Token { fmt.Println("base var", 3); return Token{N:3} }
var Seed = seed()
func init(){ Seed.N *= 2; fmt.Println("base init", Seed.N) }
func Report(stage string, value int){ fmt.Println(stage, value) }
`
const archiveTestMiddle = `package middle
import "example.test/base"
func makeValue() base.Token { n:=base.Seed.N+1; base.Report("middle var",n); return base.Token{N:n} }
var Value = makeValue()
func init(){ Value.N *= 2; base.Report("middle init",Value.N) }
func Report(stage string, value int){ base.Report(stage,value) }
func Run(x int){ base.Report("entry", x*Value.N) }
`
const archiveTestMain = `package main
import "example.test/middle"
func first() int { value:=middle.Value.N+1; middle.Report("command var",value); return value }
var n = first()
func init(){ n+=2; middle.Report("command init",n) }
func main(){ middle.Run(n) }
`
const archiveTestOutput = "base var 3\nbase init 6\nmiddle var 7\nmiddle init 14\ncommand var 15\ncommand init 17\nentry 238\n"
const archiveTestMod = "module example.test/command\n\ngo 1.26.3\n\nrequire (\n\texample.test/middle v1.0.0\n\texample.test/base v1.0.0 // indirect\n)\n"

// Seed a local module proxy using authored original modules. The real Go
// driver calculates all normal go.sum entries; neither replace nor an
// alternate Go manifest participates. This never contacts a network proxy.
type archiveTestVariation struct {
	base, main, peer, middle string
	diamond          bool
	language, output string
	implicitBase, compatibilityNegative bool
	baseMembers []archiveTestMember
	emptyOutput bool
	expectedStderr string
	donorPrefix string
	mainModule string // independent local module identity witness
	baseManifestExtra,middleManifestExtra,mainManifestExtra string
	extraModules []archiveTestModule // independent versioned test-owned donors
	localMembers []archiveTestMember // independent selected local source variants
}

type archiveTestMember struct{ name, body string }
type archiveTestModule struct {
	path, require, language string
	members       []archiveTestMember
}

const archiveTestDiamondMod = "module example.test/command\n\ngo 1.26.3\n\nrequire example.test/archive v1.0.0\n"
const archiveTestDiamondMain = `package main
import ("fmt"; _ "example.test/archive/a"; _ "example.test/archive/aa")
func main(){fmt.Println("main")}
`
const archiveTestDiamondMainTwin = `package main
import ("fmt"; _ "example.test/archive/aa"; _ "example.test/archive/a")
func main(){fmt.Println("main")}
`
const archiveTestDiamondOutput = "b\naa\nz\na\nmain\n"

func archiveTestModules(v archiveTestVariation) []archiveTestModule {
	if v.diamond {
		return []archiveTestModule{{path: "example.test/archive", language:"1.26.3", members: []archiveTestMember{
			{"a/node.go", `package a
import ("fmt"; _ "example.test/archive/m")
func init(){fmt.Println("a")}
`},
			{"aa/node.go", `package aa
import ("fmt"; _ "example.test/archive/b")
func init(){fmt.Println("aa")}
`},
			{"b/node.go", `package b
import "fmt"
func init(){fmt.Println("b")}
`},
			{"m/node.go", `package m
import _ "example.test/archive/z"
`},
			{"z/node.go", `package z
import "fmt"
func init(){fmt.Println("z")}
`},
		}}}
	}
	middle:=v.middle
	if middle==""{middle=archiveTestMiddle}
	prefix:=v.donorPrefix
	if prefix==""{prefix="example.test"}
	modules := []archiveTestModule{
		{path: prefix+"/base", language:v.moduleLanguage(), members: []archiveTestMember{{"same.go", v.base}}},
		{path: prefix+"/middle", language:v.moduleLanguage(), require: "\nrequire "+prefix+"/base v1.0.0\n", members: []archiveTestMember{{"same.go", middle}}},
	}
	modules[0].require+=v.baseManifestExtra
	modules[1].require+=v.middleManifestExtra
	modules[0].members = append(modules[0].members, v.baseMembers...)
	if v.implicitBase{modules[0].language=""}
	if v.peer != "" {
		modules[1].members = append(modules[1].members, archiveTestMember{"peer/same.go", v.peer})
	}
	return append(modules,v.extraModules...)
}

func (v archiveTestVariation) mainName() string {
	if v.diamond {
		return "main.go"
	}
	return "same.go"
}

func(v archiveTestVariation) moduleLanguage()string{
	if v.language!=""{return v.language}
	return "1.26.3"
}
func (v archiveTestVariation) mainModulePath() string {
    if v.mainModule!=""{return v.mainModule}
    return "example.test/command"
}

func (v archiveTestVariation) mainMod() string {
	if v.diamond {
		return strings.Replace(archiveTestDiamondMod,"module example.test/command","module "+v.mainModulePath(),1)
	}
	mod:=strings.Replace(archiveTestMod,"go 1.26.3","go "+v.moduleLanguage(),1)
	mod=strings.Replace(mod,"module example.test/command","module "+v.mainModulePath(),1)
	if v.donorPrefix!=""{
		mod=strings.ReplaceAll(mod,"example.test/base",v.donorPrefix+"/base")
		mod=strings.ReplaceAll(mod,"example.test/middle",v.donorPrefix+"/middle")
	}
	return mod+v.mainManifestExtra
}

func (v archiveTestVariation) expectedStdout() string {
	if v.emptyOutput{return ""}
	if v.output!=""{return v.output}
	if v.diamond {
		return archiveTestDiamondOutput
	}
	if v.peer != "" {
		return strings.Replace(archiveTestOutput, "command var", "peer 1\ncommand var", 1)
	}
	return archiveTestOutput
}


func archiveTestMakeFixture(t *testing.T, variation archiveTestVariation) string {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	app := filepath.Join(base, "app")
	if err = os.Mkdir(app, 0700); err != nil {
		t.Fatal(err)
	}
	proxy, cache := filepath.Join(base, "proxy"), filepath.Join(base, "cache")
	write := func(name string, body []byte) {
		t.Helper()
		if err = os.WriteFile(name, body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	const version = "v1.0.0"
	for _, dep := range archiveTestModules(variation) {
		dir := filepath.Join(proxy, filepath.FromSlash(dep.path), "@v")
		if err = os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		mod := "module "+dep.path+"\n"
		if dep.language!=""{mod+="\ngo "+dep.language+"\n"}
		mod+=dep.require
		write(filepath.Join(dir, version+".mod"), []byte(mod))
		write(filepath.Join(dir, version+".info"), []byte("{\"Version\":\"v1.0.0\",\"Time\":\"2026-01-01T00:00:00Z\"}\n"))
		var out bytes.Buffer
		zw := zip.NewWriter(&out)
		members := append([]archiveTestMember{{"go.mod", mod}}, dep.members...)
		for _, member := range members {
			f, err := zw.Create(dep.path + "@" + version + "/" + member.name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = f.Write([]byte(member.body)); err != nil {
				t.Fatal(err)
			}
		}
		if err = zw.Close(); err != nil {
			t.Fatal(err)
		}
		write(filepath.Join(dir, version+".zip"), out.Bytes())
	}
	write(filepath.Join(app, "go.mod"), []byte(variation.mainMod()))
	write(filepath.Join(app, variation.mainName()), []byte(variation.main))
	for _,member:=range variation.localMembers{
		if !typedIRArchiveVisibleGoMember(member.name)||member.name==variation.mainName(){t.Fatal("noncanonical local source variant fixture")}
		name:=filepath.Join(app,member.name)
		if _,err=os.Lstat(name);!os.IsNotExist(err){t.Fatal("duplicate local source variant fixture")}
		write(name,[]byte(member.body))
	}
	t.Setenv("GOMODCACHE", cache)
	// Go writes versioned module directories read-only; change only this
	// disposable fixture's own permissions so testing can remove it.
	t.Cleanup(func() {
		if err := filepath.WalkDir(cache, func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return os.Chmod(name, 0700)
			}
			return nil
		}); err != nil && !os.IsNotExist(err) {
			t.Error(err)
		}
	})
	cmd := typedIRGoCommand(app, "mod", "download", "all")
	for i, setting := range cmd.Env {
		if strings.HasPrefix(setting, "GOPROXY=") {
			cmd.Env[i] = "GOPROXY=file://" + proxy
		}
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("local go mod download: %v\n%s", err, out)
	}
	return app
}

func archiveTestProfile(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{
		"GOENV": "off", "GOTOOLCHAIN": "local", "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
		"GOFLAGS": "", "GOEXPERIMENT": "", "GO111MODULE": "on", "GOFIPS140": "off", "GOCACHEPROG": "", "GODEBUG": "",
	} {
		t.Setenv(k, v)
	}
	var version typedIRGoEnvironment
	raw, err := typedIRGoOutput(t.TempDir(), "env", "-json", "GOVERSION")
	if err != nil || json.Unmarshal(raw, &version) != nil || version.GOVERSION != "go1.26.3" {
		t.Fatalf("different runtime Go SDK: %v %s", err, raw)
	}
}

func TestTypedIRArchivedOrdinaryRootMainModulePath(t *testing.T){
    for _,name:=range []string{"example.test","example.test/command","a","a-b.test"}{
        if !typedIRArchivedMainModulePath(name){t.Fatalf("valid safe local main path rejected: %q",name)}
    }
    for _,name:=range []string{"",".","..","../bad","a/../b","a//b","/a","a/","a\\b","a b","A","a.","%2e%2e"}{
        if typedIRArchivedMainModulePath(name){t.Fatalf("noncanonical local main path admitted: %q",name)}
    }
    if wholeExternalPath.MatchString("example.test"){t.Fatal("a local root path unexpectedly granted external source ownership")}
    // No new graph/process directives: same module-language grammar,
    // exact actual source custody and the existing indirect marker.
    pin:=typedIRArchivedModulePin{Path:"example.test",Language:"1.26.3"}
    mod:=[]byte("module example.test\n\ngo 1.26.3\n\nrequire (\n example.test/base v1.0.0\n)\nrequire (\n example.test/middle v1.0.0 // indirect\n)\n")
    cleaned:=bytes.ReplaceAll(mod,[]byte(" // indirect"),nil)
    if !typedIRArchivedModuleLanguage(cleaned,pin){t.Fatal("ordinary root main module requirements refused")}
    if typedIRArchivedModuleLanguage(append(append([]byte(nil),cleaned...),[]byte("replace example.test/base => ../bad\n")...),pin){
        t.Fatal("local root-path classification granted a replacement directive")
    }
}

func TestTypedIROrdinaryArchivedSourceProduction(t *testing.T) {
	if runtime.Version() != "go1.26.3" || (runtime.GOOS != "linux" && runtime.GOOS != "darwin") {
		t.Skip("ordinary archive source uses the pinned local Go1.26.3 Unix SDK")
	}
	archiveTestProfile(t)
	app := archiveTestMakeFixture(t, archiveTestVariation{base: archiveTestBase, main: archiveTestMain})
	p, err := loadTypedIRWithOrdinaryArchiveIntent(app, ".", "omit", "", "", "", false, nil, "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if p.archiveSource == nil || len(p.InitPackages) != 3 || len(p.Files) != 4 || len(p.archiveSource.pin.Modules) != 2 {
		t.Fatal("incomplete original archive source graph")
	}
	wantPkgs := []string{"example.test/base", "example.test/middle", "example.test/command"}
	for j, id := range p.InitPackages {
		owner := p.Packages[id]
		if owner.Path != wantPkgs[j] || len(owner.InitOrder) != 1 || len(owner.InitFuncs) != 1 {
			t.Fatalf("unexpected original startup rows: %+v", owner)
		}
		if j > 0 && !slices.Contains(owner.Source.Type.Imports(), p.Packages[p.InitPackages[j-1]].Source.Type) {
			t.Fatal("checker duplicated named source package identity")
		}
	}
	wantFiles := []string{"@modules/example.test/base@v1.0.0/same.go", "same.go", "@modules/example.test/middle@v1.0.0/same.go"}
	for ix, f := range p.Files[1:] {
		if f.Path != wantFiles[ix] || !filepath.IsAbs(f.Physical) {
			t.Fatalf("bad original source identity: %+v", f)
		}
	}
	if err = p.checkSourceSnapshot(); err != nil {
		t.Fatal(err)
	}

	t.Run("ineligible persistent configuration stays legacy", func(t *testing.T) {
		config := filepath.Join(t.TempDir(), "goenv")
		if err := os.WriteFile(config, nil, 0600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("GOENV", config)
		out, err := loadTypedIRWithOrdinaryArchiveIntent(app, ".", "omit", "", "", "", false, nil, "", "", true)
		if out != nil || err == nil || !strings.Contains(err.Error(), "typed-ir source dependency outside selected main module") {
			t.Fatalf("persistent configuration entered archive ownership: %v", err)
		}
	})

	// A legal local source edit after loading invalidates pending publication.
	name := filepath.Join(app, "same.go")
	if err = os.WriteFile(name, []byte(archiveTestMain+"\n// changed after selection\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = p.checkSourceSnapshot(); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("accepted a changed original source snapshot: %v", err)
	}
	if len(p.Compiler.files) != 0 {
		t.Fatal("source validation unexpectedly wrote generated files")
	}
	if err = os.WriteFile(name, []byte(archiveTestMain), 0600); err != nil {
		t.Fatal(err)
	}

	// No changed extracted dependency leaf can be published either. Edit a
	// disposable authored fixture after binding; do not mutate its archive.
	donor := p.Files[1].Physical
	prior, err := os.ReadFile(donor)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chmod(donor, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(donor, append(bytes.Clone(prior), '\n'), 0600); err != nil {
		t.Fatal(err)
	}
	if err = p.checkSourceSnapshot(); err == nil ||
		!strings.Contains(err.Error(), "changed") && !strings.Contains(err.Error(), "bytes differ") {
		t.Fatalf("accepted changed extracted source origin: %v", err)
	}
	if err = os.WriteFile(donor, prior, 0600); err != nil {
		t.Fatal(err)
	}
	if err = p.checkSourceSnapshot(); err != nil {
		t.Fatal(err)
	}

	// Normal Go local path replacement is not a versioned archive grant.
	mod := filepath.Join(app, "go.mod")
	replace := "\nreplace example.test/base v1.0.0 => " + filepath.ToSlash(filepath.Join(p.archiveSource.cache, "example.test/base@v1.0.0")) + "\n"
	if err = os.WriteFile(mod, []byte(archiveTestMod+replace), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := loadTypedIRWithOrdinaryArchiveIntent(app, ".", "omit", "", "", "", false, nil, "", "", true)
	if out != nil || err == nil || !strings.Contains(err.Error(), "module identity or import remap") {
		t.Fatalf("accepted a replaced ordinary module: %v", err)
	}
	for _, row := range archiveTestStartupCases()[2:] {
		t.Run(row.name, func(t *testing.T) {
			app := archiveTestMakeFixture(t, row.variation)
			out, err := loadTypedIRWithOrdinaryArchiveIntent(app, ".", "omit", "", "", "", false, nil, "", "", true)
			if row.variation.compatibilityNegative{
				if out==nil||err!=nil||out.archiveSource==nil{t.Fatalf("historical source selection refused prematurely: %v",err)}
				if _,err=out.archiveSource.compatibilityReceipt(out);err==nil||!strings.Contains(err.Error(),"panicnil"){
					t.Fatalf("historical panic/recover source proof not refused: %v",err)
				}
				return
			}
			if row.diagnostic != "" && row.name!="unproved-opaque-predecessor" {
				if out != nil || err == nil || !strings.Contains(err.Error(), row.diagnostic) {
					t.Fatalf("unproved startup not refused: %v", err)
				}
				return
			}
			if err != nil || out == nil || out.archiveSource == nil {
				t.Fatalf("complete known source startup refused: %v", err)
			}
			var owners []string
			for _, id := range out.InitPackages {
				owners = append(owners, out.Packages[id].Path)
			}
			want := []string{"example.test/base", "example.test/middle", "example.test/command"}
			if row.variation.peer!=""{want=[]string{"example.test/base","example.test/middle","example.test/middle/peer","example.test/command"}}
			if row.variation.diamond {
				want = []string{"example.test/archive/b", "example.test/archive/aa", "example.test/archive/z", "example.test/archive/m", "example.test/archive/a", "example.test/command"}
			}
			if !slices.Equal(owners, want) {
				t.Fatalf("different full graph source projection: %v, want %v", owners, want)
			}
			if row.variation.language!=""{
				receipt,err:=out.archiveSource.compatibilityReceipt(out)
				if err!=nil{t.Fatal(err)}
				if (row.variation.language=="1.12")!=(receipt!=nil){t.Fatal("different actual historical compatibility receipt")}
			}
			implicit,err:=out.archiveSource.graph.implicitLanguageRows()
			if err!=nil||row.variation.implicitBase!=(len(implicit)>0){t.Fatalf("different implicit donor receipt: %v %v",implicit,err)}
			if row.variation.implicitBase&&(len(implicit)!=1||implicit[0].Package!="example.test/base"||implicit[0].DeclaredLanguage!=""||implicit[0].EffectiveLanguage!="go1.16"){
				t.Fatalf("different authenticated donor implicit language: %v",implicit)
			}
			if err = out.checkSourceSnapshot(); err != nil {
				t.Fatal(err)
			}
			out.InitPackages[0], out.InitPackages[1] = out.InitPackages[1], out.InitPackages[0]
			if err = out.checkSourceSnapshot(); err == nil || !strings.Contains(err.Error(), "startup order") {
				t.Fatalf("changed startup order accepted: %v", err)
			}
		})
	}
}

type archiveTestStartupCase struct {
	name       string
	variation  archiveTestVariation
	diagnostic string
}

func archiveTestStartupCases() []archiveTestStartupCase {
	const entry = `import "example.test/middle"`
	const peer = `package peer
import "fmt"
var Value=1
func init(){fmt.Println("peer", Value)}
`
	const loop=`func Loop() int {
	var f [3]func()int
	for i:=0;i<3;i++{f[i]=func()int{return i}}
	return f[0]()*100+f[1]()*10+f[2]()
}
`
	legacyBase:=archiveTestBase+"\n"+loop
	legacyMiddle:=archiveTestMiddle+"\nfunc Loop()int{return base.Loop()}\n"
	legacyMain:=strings.Replace(archiveTestMain,"func main(){ middle.Run(n) }","func main(){ middle.Report(\"donor loop\",middle.Loop()); middle.Report(\"local loop\",Loop()); middle.Run(n) }",1)+"\n"+loop
	oldOutput:=strings.Replace(archiveTestOutput,"entry 238","donor loop 333\nlocal loop 333\nentry 238",1)
	modernOutput:=strings.Replace(archiveTestOutput,"entry 238","donor loop 12\nlocal loop 12\nentry 238",1)
	implicitModern:=strings.Replace(archiveTestOutput,"entry 238","donor loop 333\nlocal loop 12\nentry 238",1)
	const panicProbe=`func compatibilityProbe()(value int){
	defer func(){if recover()==nil{value=1}else{value=2}}()
	panic(nil)
}
`
	panicMain:=strings.Replace(archiveTestMain,"func main(){ middle.Run(n) }","func main(){ middle.Report(\"panicnil\",compatibilityProbe()); middle.Run(n) }",1)+"\n"+panicProbe
	panicOutput:=strings.Replace(archiveTestOutput,"entry 238","panicnil 1\nentry 238",1)
	return []archiveTestStartupCase{
		{"ordered", archiveTestVariation{base: archiveTestBase, main: archiveTestMain}, ""},
		{"unsupported-stock-startup", archiveTestVariation{base: strings.Replace(archiveTestBase, `import "fmt"`, `import ("fmt"; _ "strings")`, 1), main: archiveTestMain}, "typed-ir external package initialization not yet lowered: strings"},
		{"incomparable-dependency-startup", archiveTestVariation{base: archiveTestBase, main: strings.Replace(archiveTestMain, entry, `import ("example.test/middle"; _ "example.test/middle/peer")`, 1), peer: peer}, ""},
		{"unproved-opaque-predecessor", archiveTestVariation{base: archiveTestBase, main: strings.Replace(archiveTestMain, entry, `import ("example.test/middle"; _ "strings")`, 1)}, "typed-ir external package initialization not yet lowered: strings"},
		{"diamond", archiveTestVariation{main: archiveTestDiamondMain, diamond: true}, ""},
		{"diamond-import-twin", archiveTestVariation{main: archiveTestDiamondMainTwin, diamond: true}, ""},
		{"historic-implicit-donor",archiveTestVariation{base:legacyBase,main:legacyMain,middle:legacyMiddle,language:"1.12",implicitBase:true,output:oldOutput},""},
		{"modern-explicit-language-twin",archiveTestVariation{base:legacyBase,main:legacyMain,middle:legacyMiddle,language:"1.26.3",output:modernOutput},""},
		{"modern-implicit-donor-twin",archiveTestVariation{base:legacyBase,main:legacyMain,middle:legacyMiddle,language:"1.26.3",implicitBase:true,output:implicitModern},""},
		{"historic-panicnil-sensitive",archiveTestVariation{base:archiveTestBase,main:panicMain,language:"1.12",output:panicOutput,compatibilityNegative:true},""},
	}
}

func TestTypedIRArchivedStartupSchedule(t *testing.T) {
	pkg := func(name string, imports ...string) typedIRSelectedListPackage {
		return typedIRSelectedListPackage{GoPackage: GoPackage{ImportPath: name, Imports: imports}}
	}
	// "zz" is opaque and "z" silent; projecting opaque nodes first
	// would incorrectly schedule b before a.
	input := []typedIRSelectedListPackage{
		pkg("b", "zz"), pkg("a", "z", "zz"), pkg("zz"), pkg("z"),
	}
	want := []string{"z", "zz", "a", "b"}
	for _, rows := range [][]typedIRSelectedListPackage{input, {input[3], input[2], input[1], input[0]}} {
		got, err := typedIRArchivedStartupSchedule(rows)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("different lexical-ready full order: %v %v", got, err)
		}
	}
	for _, rows := range [][]typedIRSelectedListPackage{
		nil,
		{pkg("x"), pkg("x")},
		{pkg("x", "x")},
		{pkg("x", "absent")},
		{pkg("x", "y"), pkg("y", "x")},
	} {
		if got, err := typedIRArchivedStartupSchedule(rows); err == nil || got != nil {
			t.Fatalf("invalid complete startup graph accepted: %v %v", got, err)
		}
	}
}

// These are unrelated, arbitrary archived data rather than special
// project filenames. Exactly one actual Go build inventory is selected.
func archiveTestSidecarCases() []archiveTestStartupCase {
	return []archiveTestStartupCase{
		{"sidecars-ordinary", archiveTestVariation{base:archiveTestBase,main:archiveTestMain,baseMembers:[]archiveTestMember{
			{".ci-settings","unrelated opaque configuration\n"},
			{"allocation-blobs","not Go source\x00\xff"},
			{"notes/noextension","arbitrary nested document\x00\xff"},
			{"settings.toml","arbitrary data\n"},
			{"library.rs","deliberately not valid Rust\n"},
			{"metadata/plan.rgmeta","opaque nested bytes\x00\xfe"},
		}}, ""},
		{"sidecars-embedded", archiveTestVariation{
			base:strings.Replace(archiveTestBase, "import \"fmt\"", "import (\"fmt\"; _ \"embed\")",1)+
				"\n//go:embed settings.toml\nvar archivePayload string\n",
			main:archiveTestMain, baseMembers:[]archiveTestMember{{"settings.toml","embedded native Go bytes\n"}},
		}, "invalid selected archived package metadata: example.test/base"},
		{"sidecars-native-assembly", archiveTestVariation{
			base:strings.Replace(archiveTestBase,"func seed() Token {","func seed() Token { archiveProbe();",1)+"\nfunc archiveProbe()\n",
			main:archiveTestMain,baseMembers:[]archiveTestMember{{"probe_amd64.s","#include \"textflag.h\"\nTEXT ·archiveProbe(SB), NOSPLIT, $0-0\n RET\n"}},
		}, "invalid selected archived package metadata: example.test/base"},
	}
}

func TestTypedIROrdinaryArchivedSidecarSelection(t *testing.T) {
	if runtime.Version() != "go1.26.3" || (runtime.GOOS != "linux" && runtime.GOOS != "darwin") {
		t.Skip("ordinary archive source uses the pinned local Go1.26.3 Unix SDK")
	}
	archiveTestProfile(t)
	for _, row := range archiveTestSidecarCases() {
		t.Run(row.name,func(t *testing.T){
			app:=archiveTestMakeFixture(t,row.variation)
			p,err:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true)
			if row.diagnostic!="" {
				if p!=nil||err==nil||!strings.Contains(err.Error(),row.diagnostic){
					t.Fatalf("actual selected non-Go effect was not refused: %v",err)
				}
				return
			}
			if err!=nil||p==nil||p.archiveSource==nil||len(p.Files)!=4{t.Fatalf("arbitrary inert archive members changed selected Go source: %v",err)}
			s:=p.archiveSource
			captured:=s.graph.capturedModules["example.test/base"]
			for _,member:=range row.variation.baseMembers {
				pin,found:=captured.members[member.name]
				if !found||pin.size!=int64(len(member.body))||pin.sha!=externalSHA([]byte(member.body))||pin.captured||pin.source!=nil{
					t.Fatalf("missing original sidecar custody: %s",member.name)
				}
				for _,file:=range p.Files[1:] {
					if strings.HasSuffix(file.Path,"/"+member.name){t.Fatalf("sidecar became a Go counterpart: %s",member.name)}
				}
			}
			if err=p.checkSourceSnapshot();err!=nil{t.Fatal(err)}
			// Editing an inert leaf still changes the exact authenticated
			// original artifact, even though no generated code uses it.
			member:=row.variation.baseMembers[0]
			donor:=filepath.Join(s.cache,"example.test/base@v1.0.0",member.name)
			if err=os.Chmod(donor,0600);err!=nil{t.Fatal(err)}
			if err=os.WriteFile(donor,[]byte(member.body+"changed"),0600);err!=nil{t.Fatal(err)}
			if err=p.checkSourceSnapshot();err==nil||!strings.Contains(err.Error(),"bytes differ") {
				t.Fatalf("changed original non-Go member escaped capture: %v",err)
			}
			if err=os.WriteFile(donor,[]byte(member.body),0600);err!=nil{t.Fatal(err)}
			if err=p.checkSourceSnapshot();err!=nil{t.Fatal(err)}
		})
	}
}

const archiveTestPreparedBase = `package base
var Seed = 3
func init(){Seed *= 2}
`
const archiveTestPreparedMiddle = `package middle
import "example.test/base"
var Value=base.Seed+1
func init(){Value*=2}
`

func archiveTestPreparedStartupCases() []archiveTestStartupCase {
	return []archiveTestStartupCase{
		{"independent-owned-stock",archiveTestVariation{base:archiveTestPreparedBase,middle:archiveTestPreparedMiddle,main:`package main
import ("math/bits";"example.test/middle")
func main(){println("state",middle.Value,"bits",bits.OnesCount64(7))}
`,emptyOutput:true,expectedStderr:"state 14 bits 3\n"},""},
		{"independent-unowned-stock",archiveTestVariation{base:archiveTestPreparedBase,middle:archiveTestPreparedMiddle,main:`package main
import (_ "math/bits";"example.test/middle")
func main(){println("state",middle.Value)}
`,emptyOutput:true,expectedStderr:"state 14\n"},"typed-ir external package initialization not yet lowered: math/bits"},
		{"independent-explicit-stock-action",archiveTestVariation{base:archiveTestPreparedBase,middle:archiveTestPreparedMiddle,main:`package main
import ("fmt";"slices";"example.test/middle")
func main(){
	values:=[]int{4,2,3}
	slices.SortFunc(values,func(a,b int)int{return a-b})
	fmt.Println("state",middle.Value,"sorted",values[0],values[1],values[2])
}
`,output:"state 14 sorted 2 3 4\n"},""},
	}
}

func TestTypedIROrdinaryArchivedPreparedStartupSelection(t *testing.T) {
	if runtime.Version()!="go1.26.3"||(runtime.GOOS!="linux"&&runtime.GOOS!="darwin"){
		t.Skip("ordinary archive source uses the pinned local Go1.26.3 Unix SDK")
	}
	archiveTestProfile(t)
	for _,row:=range archiveTestPreparedStartupCases(){
		t.Run(row.name,func(t *testing.T){
			app:=archiveTestMakeFixture(t,row.variation)
			p,err:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true)
			if err!=nil||p==nil||p.archiveSource==nil{t.Fatalf("source-only checking incorrectly required prepared stock effects: %v",err)}
			s:=p.archiveSource
			schedule,err:=typedIRArchivedStartupSchedule(s.rows)
			if err!=nil{t.Fatal(err)}
			a,b:=slices.Index(schedule,"example.test/base"),slices.Index(schedule,"example.test/middle")
			main:=slices.Index(schedule,"example.test/command")
			wantAction:=row.name=="independent-explicit-stock-action"
			rootPos:=slices.Index(schedule,"runtime")
			if rootPos<0||a<=rootPos||b<=a||main<=b{t.Fatalf("different effective runtime-first source order: %v",schedule)}
			if slices.Contains(schedule,"iter")!=wantAction{
				t.Fatalf("fixture does not isolate the actual selected stock action: %v",schedule)
			}
			if wantAction{
				if i:=slices.Index(schedule,"fmt");i<=b||main<=i{t.Fatalf("explicit action fixture lacks later stock dependency: %v",schedule)}
			}else if i:=slices.Index(schedule,"math/bits");i<0||i>=rootPos||!slices.Contains(s.graph.runtimeRoots.ImplicitOnly,"runtime"){
				t.Fatalf("fixture lacks actual implicit runtime bootstrap (math/bits is in runtime closure): %v",schedule)
			}
			projected,err:=s.projectedStartupOrder(p)
			if err!=nil||!slices.Equal(projected,p.InitPackages){t.Fatalf("source projection mismatch: %v",err)}
			// Preserve this unchanged order and actual source-only custody
			// for all three variants, including the later final refusals.
			if err=p.checkSourceSnapshot();err!=nil{t.Fatal(err)}
		})
	}
}

// The native runtime and main lists are computed independently, then
// executed runtime-first. Pre-marking shared z as initialized in the
// main ready queue would schedule a before b, contrary to native linker
// ordering of the main list even though the z task is skipped at runtime.
func TestTypedIRArchivedRuntimeRootSchedule(t *testing.T){
	pkg:=func(path,name string,stock,depOnly bool,imports,deps []string)typedIRSelectedListPackage{
		return typedIRSelectedListPackage{GoPackage:GoPackage{ImportPath:path,Name:name,
			Standard:stock,Goroot:stock,DepOnly:depOnly,Imports:imports},Deps:deps}
	}
	base:=[]typedIRSelectedListPackage{
		pkg("runtime","runtime",true,true,[]string{"zzstock"},[]string{"zzstock"}),
		pkg("zzstock","zzstock",true,true,nil,nil),
		pkg("example.test/a","a",false,true,[]string{"zzstock"},[]string{"zzstock"}),
		pkg("example.test/b","b",false,true,nil,nil),
		pkg("example.test/main","main",false,false,[]string{"example.test/a","example.test/b"},
			[]string{"example.test/a","example.test/b","runtime","zzstock"}),
	}
	want:=[]string{"zzstock","runtime","example.test/b","example.test/a","example.test/main"}
	if got,err:=typedIRArchivedStartupSchedule(base);err!=nil||!slices.Equal(got,want){
		t.Fatalf("runtime/main independently ordered projection differs: %v %v",got,err)
	}
	orphan:=append(slices.Clone(base),pkg("unexpected","unexpected",true,true,nil,nil))
	orphan[4].Deps=append(slices.Clone(orphan[4].Deps),"unexpected")
	missing:=slices.Clone(base);missing[4].Deps=[]string{"example.test/a","example.test/b","zzstock"}
	unproved:=slices.Clone(base);unproved[1].Standard=false
	wrongRuntimeDeps:=slices.Clone(base);wrongRuntimeDeps[0].Deps=nil
	for _,rows:=range [][]typedIRSelectedListPackage{orphan,missing,unproved,wrongRuntimeDeps}{
		if got,err:=typedIRArchivedStartupSchedule(rows);err==nil||got!=nil{
			t.Fatalf("invalid selected implicit root metadata accepted: %v",got)
		}
	}
}

func archiveTestActionOrderCases() []archiveTestStartupCase {
	// First and second are exact predecessors with already retained
	// native process oracles. The later-sorting donor is a new distinct
	// source witness: iter's native node is before both generated donors,
	// even though only the main command imports a dependent stock package.
	return []archiveTestStartupCase{
		{"action-after-independent-source",archiveTestVariation{base:archiveTestPreparedBase,middle:archiveTestPreparedMiddle,main:`package main
import ("fmt";"math/bits";"example.test/middle")
func main(){fmt.Println("state",middle.Value,"bits",bits.OnesCount64(7))}
`,output:"state 14 bits 3\n"},""},
		{"action-explicit-slices",archiveTestPreparedStartupCases()[2].variation,""},
		{"action-before-independent-source",archiveTestVariation{
			donorPrefix:"zz.example",base:archiveTestPreparedBase,
			middle:strings.ReplaceAll(archiveTestPreparedMiddle,"example.test/base","zz.example/base"),
			main:`package main
import ("fmt";"zz.example/middle")
func main(){fmt.Println("state",middle.Value)}
`,output:"state 14\n"},""},
	}
}

func TestTypedIRArchivedStockActionProjection(t *testing.T){
	order:=[]string{"runtime","example.test/base","iter","example.test/middle","example.test/main"}
	sources:=map[string]IRPackageID{"example.test/base":1,"example.test/middle":2,"example.test/main":3}
	want:=[]typedIRArchivedActionStep{
		{"source","example.test/base",1,1,-1},
		{"stock-action","iter",2,0,0},
		{"source","example.test/middle",3,2,-1},
		{"source","example.test/main",4,3,-1},
	}
	// The due consumer is main, but the native owner is between the
	// first two source nodes. The old "first due" writer would be wrong.
	actual,err:=typedIRArchivedProjectActions(order,sources,[]typedIRArchivedActionBinding{{"iter",[]IRPackageID{3}}})
	if err!=nil||!slices.Equal(actual,want){t.Fatalf("different exact action-node projection: %v %v",actual,err)}
	for _,actions:=range [][]typedIRArchivedActionBinding{
		{{"missing",[]IRPackageID{3}}},
		{{"iter",[]IRPackageID{3}},{"iter",[]IRPackageID{2}}},
		{{"iter",[]IRPackageID{1}}},
		{{"iter",[]IRPackageID{3,3}}},
		{{"iter",[]IRPackageID{}}},
		{{"example.test/base",[]IRPackageID{3}}},
	}{
		if got,err:=typedIRArchivedProjectActions(order,sources,actions);err==nil||got!=nil{
			t.Fatalf("unexpected actual stock action plan admitted: %v",got)
		}
	}
}
