package compiler

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the actual driver protocol. The helper gives the driver
// regular export files outside GOCACHE. Never rely on their layout or names.
func startupCacheProgram(dir string) int {
	replies := json.NewEncoder(os.Stdout)
	if replies.Encode(map[string][]string{"KnownCommands": {"get", "put", "close"}}) != nil {
		return 1
	}
	requests := json.NewDecoder(os.Stdin)
	actions := make(map[string][]byte)
	pathFor := func(id []byte) string { return filepath.Join(dir, hex.EncodeToString(id)) }
	for {
		var req struct {
			ID       int64
			Command  string
			ActionID []byte
			OutputID []byte
			BodySize int64
		}
		if requests.Decode(&req) != nil {
			return 1
		}
		reply := map[string]any{"ID": req.ID}
		switch req.Command {
		case "get":
			if id, ok := actions[string(req.ActionID)]; ok {
				path := pathFor(id)
				info, err := os.Stat(path)
				if err != nil {
					return 1
				}
				reply["DiskPath"], reply["OutputID"], reply["Size"] = path, id, info.Size()
			} else {
				reply["Miss"] = true
			}
		case "put":
			var data []byte
			if req.BodySize > 0 && requests.Decode(&data) != nil {
				return 1
			}
			path := pathFor(req.OutputID)
			if int64(len(data)) != req.BodySize || os.WriteFile(path, data, 0600) != nil {
				return 1
			}
			reply["DiskPath"] = path
			actions[string(req.ActionID)] = req.OutputID
		case "close":
			if replies.Encode(reply) != nil {
				return 1
			}
			return 0
		default:
			return 1
		}
		if replies.Encode(reply) != nil {
			return 1
		}
	}
}

// Use the real cache helper for acquisition. Fail only the repeat export
// list with the helper removed, after a successful initial acquisition.
func stopStartupReplay(t *testing.T) func() string {
	t.Helper()
	driver, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	driver, err = filepath.Abs(driver)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	trace := filepath.Join(dir, "trace")
	t.Setenv("STARTUP_DRIVER", driver)
	t.Setenv("STARTUP_TRACE", trace)
	shim := `#!/bin/sh
if [ "$1" = list ]; then
    for arg in "$@"; do
        if [ "$arg" = -export ]; then
            if [ -z "$GOCACHEPROG" ] && [ "$GOENV" != "$STARTUP_CONFIG" ]; then
                echo replay >> "$STARTUP_TRACE"
                echo startup-replay-unavailable >&2
                exit 19
            fi
            echo selected >> "$STARTUP_TRACE"
        fi
    done
fi
exec "$STARTUP_DRIVER" "$@"
`
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(shim), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STARTUP_CONFIG", os.Getenv("GOENV"))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() string {
		t.Helper()
		data, err := os.ReadFile(trace)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
}

func setupStartupCache(t *testing.T) (string, string, string) {
	t.Helper()
	helper, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cache := t.TempDir()
	t.Setenv("GO2RUST_TEST_STARTUP_CACHE_DIR", cache)
	t.Setenv("GOCACHEPROG", "")
	config := filepath.Join(t.TempDir(), "goenv")
	body := "GOAMD64=v1\nGOCACHEPROG=\"" + helper + "\" -test.run=^TestTypedIRStartupCacheProgram$\n"
	if err := os.WriteFile(config, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOENV", config)
	return cache, config, body
}

func TestTypedIRStartupCacheProgram(t *testing.T) {
	const marker = "GO2RUST_TEST_STARTUP_CACHE_DIR"
	if dir := os.Getenv(marker); dir != "" {
		os.Exit(startupCacheProgram(dir))
	}
	typedIRMathPureTestProfile(t)
	cache, config, body := setupStartupCache(t)
	dir := t.TempDir()
	for name, src := range map[string]string{
		"go.mod":         "module example.org/cached\n\ngo 1.23\n",
		"state/state.go": "package state\nvar N int\n",
		"a/a.go":         "package a\nimport (\"fmt\"; \"example.org/cached/state\")\nfunc init(){fmt.Println(17);state.N=state.N*10+1}\n",
		"b/b.go":         "package b\nimport \"example.org/cached/state\"\nfunc init(){state.N=state.N*10+2}\n",
		"main.go":        "package main\nimport (_ \"example.org/cached/a\";_ \"example.org/cached/b\";\"example.org/cached/state\")\nfunc main(){println(state.N)}\n",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("stock requires replay", func(t *testing.T) {
		trace := stopStartupReplay(t)
		p, err := loadTypedIR(dir, ".", "omit")
		if p != nil || err == nil || !strings.Contains(err.Error(), "startup-replay-unavailable") || trace() != "selected\nreplay\n" {
			t.Fatalf("stock replay: %v, commands %q", err, trace())
		}
	})
	p, err := loadTypedIR(dir, ".", "omit")
	if err != nil {
		t.Fatal(err)
	}
	if p.ordinaryStartup == nil || p.ordinaryStartup.localOnly || len(p.InitPackages) != 4 || p.Packages[p.InitPackages[1]].Path != "example.org/cached/b" || p.Packages[p.InitPackages[2]].Path != "example.org/cached/a" {
		t.Fatalf("wrong selected order: %v", p.InitPackages)
	}
	if entries, err := os.ReadDir(cache); err != nil || len(entries) == 0 {
		t.Fatal("helper did not publish exports")
	}
	for _, row := range p.ordinaryStartup.rows {
		if strings.HasPrefix(row.Export, cache+string(os.PathSeparator)) {
			t.Fatalf("used helper path for %s", row.ImportPath)
		}
	}
	if raw, err := os.ReadFile(config); err != nil || string(raw) != body {
		t.Fatal("changed original GOENV")
	}
}

func TestTypedIRStartupChangedAfterList(t *testing.T) {
	typedIRMathPureTestProfile(t)
	t.Setenv("GOCACHEPROG", "")
	dir := t.TempDir()
	for name, src := range map[string]string{
		"go.mod":         "module example.org/replace\n\ngo 1.26.3\n",
		"state/state.go": "package state\nvar N int\n",
		"a/a.go":         "package a\nimport (\"fmt\"; \"example.org/replace/state\")\nfunc init(){fmt.Println(17);state.N=state.N*10+1}\n",
		"b/b.go":         "package b\nimport \"example.org/replace/state\"\nfunc init(){state.N=state.N*10+2}\n",
		"main.go":        "package main\nimport (_ \"example.org/replace/a\";_ \"example.org/replace/b\";\"example.org/replace/state\")\nfunc main(){println(state.N)}\n",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	driver, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	name := filepath.Join(dir, "state", "state.go")
	const changed = "package state\nvar N int\nfunc init(){N=3}\n"
	t.Setenv("STARTUP_DRIVER", driver)
	t.Setenv("STARTUP_CHANGED", changed)
	t.Setenv("STARTUP_FILE", name)
	t.Setenv("STARTUP_ONCE", filepath.Join(bin, "listed"))
	shim := `#!/bin/sh
"$STARTUP_DRIVER" "$@" || exit $?
if [ "$1" = list ] && [ ! -f "$STARTUP_ONCE" ]; then
    printf '%s' "$STARTUP_CHANGED" > "$STARTUP_FILE"
    echo listed > "$STARTUP_ONCE"
fi
`
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(shim), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	p, err := loadTypedIR(dir, ".", "omit")
	if raw, readErr := os.ReadFile(name); readErr != nil || string(raw) != changed {
		t.Fatal("initializer not installed after export selection")
	}
	if p != nil || err == nil || !strings.Contains(err.Error(), "different selected startup export") {
		t.Fatalf("accepted stale initializer export: %v", err)
	}
	if _, err := loadTypedIR(dir, ".", "omit"); err != nil {
		t.Fatalf("stable edited source: %v", err)
	}
}

func TestTypedIRStartupExportIdentity(t *testing.T) {
	write := func(body string) string {
		file := filepath.Join(t.TempDir(), "launcher.go")
		if err := os.WriteFile(file, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		return file
	}
	encode := func(rows ...typedIRStartupExport) []byte {
		var data []byte
		for _, row := range rows {
			raw, err := json.Marshal(row)
			if err != nil {
				t.Fatal(err)
			}
			data = append(data, raw...)
		}
		return data
	}
	tests := &typedIRTestSelection{base: "example.org/unit"}
	var a, main typedIRStartupExport
	a.ImportPath, a.Export, a.BuildID = tests.base, "cache/test", "first"
	a.GoFiles = []string{"base.go"}
	empty := a
	empty.GoFiles, empty.Export, empty.BuildID = nil, "", ""
	if _, err := typedIRMatchStartupExports(encode(empty), encode(empty), tests); err != nil {
		t.Fatalf("test-only ordinary row: %v", err)
	}
	if _, err := typedIRMatchStartupExports(encode(empty), encode(empty), nil); err == nil {
		t.Fatal("accepted empty production export")
	}
	main.ImportPath, main.Export, main.Name, main.BuildID = tests.base+".test", "cache/main", "main", "generated"
	main.GoFiles = []string{write("package main\n")}
	main.Imports = []string{tests.base}
	selected := encode(a, main)
	a.Export = "disk/test"
	main.Export, main.BuildID, main.GoFiles = "disk/main", "regenerated", []string{write("package main\n")}
	if rows, err := typedIRMatchStartupExports(selected, encode(main, a), tests); err != nil || len(rows) != 2 || rows[1].Export != a.Export {
		t.Fatalf("disk cache replay: %v", err)
	}
	old := main
	old.GoFiles = []string{write("package main\n")}
	old.CompiledGoFiles = old.GoFiles
	relocated := main
	relocated.CompiledGoFiles = relocated.GoFiles
	if _, err := typedIRMatchStartupExports(encode(a, old), encode(a, relocated), tests); err != nil {
		t.Fatalf("relocated compiled test launcher: %v", err)
	}
	for _, compiled := range [][]string{nil, {write("package other\n")}, {write("package main\n")}, {main.GoFiles[0], main.GoFiles[0]}} {
		changed := main
		changed.CompiledGoFiles = compiled
		if _, err := typedIRMatchStartupExports(encode(a, old), encode(a, changed), tests); err == nil {
			t.Fatalf("accepted compiled launcher drift %v", compiled)
		}
	}
	for _, change := range []string{"build", "source", "imports", "launcher", "duplicate", "missing", "absent export", "identity"} {
		x, y := a, main
		switch change {
		case "build":
			x.BuildID = "other"
		case "source":
			x.GoFiles = []string{"new.go"}
		case "imports":
			y.Imports = nil
		case "launcher":
			y.GoFiles = []string{write("package main\nfunc main(){}\n")}
		case "absent export":
			x.Export = ""
		case "identity":
			x.ImportPath += "x"
		}
		fresh := encode(x, y)
		if change == "duplicate" {
			fresh = encode(x, x, y)
		}
		if change == "missing" {
			fresh = encode(y)
		}
		if _, err := typedIRMatchStartupExports(selected, fresh, tests); err == nil {
			t.Fatalf("accepted %s drift", change)
		}
	}
}
