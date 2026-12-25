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
type archiveTestVariation struct{ base, main, peer string }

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
	for _, dep := range []struct{ path, src, require string }{
		{"example.test/base", variation.base, ""},
		{"example.test/middle", archiveTestMiddle, "\nrequire example.test/base v1.0.0\n"},
	} {
		dir := filepath.Join(proxy, filepath.FromSlash(dep.path), "@v")
		if err = os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		mod := "module " + dep.path + "\n\ngo 1.26.3\n" + dep.require
		write(filepath.Join(dir, version+".mod"), []byte(mod))
		write(filepath.Join(dir, version+".info"), []byte("{\"Version\":\"v1.0.0\",\"Time\":\"2026-01-01T00:00:00Z\"}\n"))
		var out bytes.Buffer
		zw := zip.NewWriter(&out)
		members := []struct{ name, body string }{{"go.mod", mod}, {"same.go", dep.src}}
		if dep.path == "example.test/middle" && variation.peer != "" {
			members = append(members, struct{ name, body string }{"peer/same.go", variation.peer})
		}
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
	write(filepath.Join(app, "go.mod"), []byte(archiveTestMod))
	write(filepath.Join(app, "same.go"), []byte(variation.main))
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
			if out != nil || err == nil || !strings.Contains(err.Error(), row.diagnostic) {
				t.Fatalf("unproved startup not refused: %v", err)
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
	return []archiveTestStartupCase{
		{"ordered", archiveTestVariation{base: archiveTestBase, main: archiveTestMain}, ""},
		{"unsupported-stock-startup", archiveTestVariation{base: strings.Replace(archiveTestBase, `import "fmt"`, `import ("fmt"; _ "strings")`, 1), main: archiveTestMain}, "typed-ir external package initialization not yet lowered: strings"},
		{"incomparable-dependency-startup", archiveTestVariation{base: archiveTestBase, main: strings.Replace(archiveTestMain, entry, `import ("example.test/middle"; _ "example.test/middle/peer")`, 1), peer: peer}, "unproved relative order of archived source initializers: example.test/base and example.test/middle/peer"},
		{"unproved-opaque-predecessor", archiveTestVariation{base: archiveTestBase, main: strings.Replace(archiveTestMain, entry, `import ("example.test/middle"; _ "strings")`, 1)}, "unproved opaque startup predecessor of archived source example.test/base: strings"},
	}
}
