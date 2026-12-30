package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// Replay the untouched Go SDK generic cache command.  The original
// stdout oracle has no trailing newline.  Its dormant channel field
// contributes the canonical channel type runtime, not worker behavior.
// The exact linked-fixture harness already supplies source-first actual
// native Go and Go-free Rust debug/release in either ordinary layout.
func TestTypedIRUntouchedOfficialGenericCacheIssue50109WholeRuntime(t *testing.T) {
	const module = "example.test/official-issue50109"
	const sourceSHA = "15ded7eabff56b9ce509c413e4c9c2dc2d751f44ca2638f3d8432655b947aae5"
	const stdout = "MySuperStruct"
	stderr := ""
	for _, readable := range []bool{false, true} {
		name := "default"
		if readable { name = "readable" }
		t.Run(name, func(t *testing.T) {
			factory := func(t *testing.T) typedIRNumericParityArchiveFixture {
				t.Helper()
				raw := typedIRReadablePinnedOfficialSource(t, "typeparam/issue50109.go", "30aebb2c948bea6174b5519c6e2f5fa61512f5d0")
				if len(raw) != 2287 || fmt.Sprintf("%x", sha256.Sum256(raw)) != sourceSHA {
					t.Fatal("different exact original generic cache SDK command")
				}
				mod := []byte("module " + module + "\n\ngo 1.23\n")
				if len(mod) != 49 || fmt.Sprintf("%x", sha256.Sum256(mod)) != "52405cea90bd6d34a46f842de371270217af4b06317cc2f3529de22ed6f44be6" {
					t.Fatal("different exact original generic cache module")
				}
				root, err := filepath.EvalSymlinks(t.TempDir())
				if err != nil || !filepath.IsAbs(root) { t.Fatal("different physical original source root", err) }
				inputs := map[string][]byte{filepath.Join(root,"go.mod"):mod, filepath.Join(root,"main.go"):raw}
				for path, data := range inputs {
					if err := os.WriteFile(path,data,0600); err != nil { t.Fatal(err) }
				}
				// Independently prepare the actual checked stock startup
				// and layout from the same unmodified input, not by
				// accepting an arbitrary extra or a frozen type-ID.
				checked, err := loadTypedIR(root,".","omit")
				if err != nil || checked == nil || checked.Compiler == nil || checked.archiveSource != nil {
					t.Fatal("different ordinary original generic cache graph",err)
				}
				checked.Compiler.typedIRReadableLocals = readable
				checked.Compiler.typedIRReadableModules = readable
				planner, stock, err := typedIRErrorsJoinPrepareOrdinary(checked)
				if err != nil || planner == nil || stock == nil || !stock.matches(checked,planner) || stock.iterStartup == nil {
					t.Fatal("different actual canonical stock fmt startup",err)
				}
				if err := emitTypedIR(checked,planner); err != nil { t.Fatal("actual independent canonical startup emission",err) }
				const counterpart = "src/go/main.rs"
				const iterRuntime = "src/go_iter_startup.rs"
				const iterReceipt = "go2rust-stock-iter-init.json"
				const channelRuntime = "src/go_channel.rs"
				expected := map[string]bool{
					"Cargo.toml":true,"Cargo.lock":true,"LICENSE-Go":true,"PATENTS-Go":true,
					"go2rust-manifest.json":true,"go2rust-typed-ir.json":true,iterReceipt:true,
					"src/main.rs":true,counterpart:true,"src/typed_ir_runtime.rs":true,
					"src/go_memory.rs":true,"src/go_memory_types.rs":true,"src/go_map.rs":true,
					"src/go_callable.rs":true,"src/go_interface.rs":true,"src/go_interface_std.rs":true,
					"src/go_fmt_scalar.rs":true,"src/go_exit.rs":true,"src/go_string_range.rs":true,
					iterRuntime:true,channelRuntime:true,
				}
				// This one checked main-module source has one wrapper.
				// Its readable name comes from the same module path
				// used by the actual source-admission receipt.
				wrapper := "src/ir_pkg_1_g_main.rs"
				if readable { wrapper = "src/official_issue50109.rs" }
				expected[wrapper] = true
				linked := make([]string,0,len(expected))
				for rel := range expected { if filepath.Ext(rel) == ".rs" { linked = append(linked,rel) } }
				sort.Strings(linked)
				var before map[string][32]byte
				return typedIRNumericParityArchiveFixture{
					root:root,inputs:inputs,mainRust:counterpart,linkedRust:linked,
					verifyEmission:func(t *testing.T,generated string) {
						t.Helper()
						read := func(rel string) []byte {
							t.Helper()
							path := filepath.Join(generated,rel)
							info, err := os.Lstat(path)
							if err != nil || !info.Mode().IsRegular() { t.Fatal("missing physical original generated file",rel,err) }
							actual, err := filepath.EvalSymlinks(path)
							if err != nil || actual != path { t.Fatal("different physical original generated file",rel,err) }
							data, err := os.ReadFile(path)
							if err != nil { t.Fatal(err) }
							return data
						}
						census := map[string][32]byte{}
						if err := filepath.WalkDir(generated,func(path string,d os.DirEntry,err error)error{
							if err != nil { return err }
							if d.IsDir() { return nil }
							rel,err := filepath.Rel(generated,path)
							if err != nil || !filepath.IsLocal(rel) { return fmt.Errorf("different local generated path %s",path) }
							if d.Type()&os.ModeSymlink != 0 { return fmt.Errorf("generated symlink %s",path) }
							census[rel] = sha256.Sum256(read(rel))
							return nil
						});err != nil { t.Fatal(err) }
						if err := readableModuleQualificationExactRoster(expected,census);err != nil { t.Fatal(err) }
						if before == nil { before = census } else {
							for rel,want := range before { if got,ok := census[rel]; !ok || got != want { t.Fatal("generated source changed during runtime qualification",rel) } }
						}
						var manifest struct{Schema,Backend string; Files []Entry}
						if err := json.Unmarshal(read("go2rust-manifest.json"),&manifest);err != nil ||
							manifest.Schema != "go2rust-manifest/v1" || manifest.Backend != "typed-ir" || len(manifest.Files) != 1 {
							t.Fatal("different exact original source manifest",err)
						}
						row := manifest.Files[0]
						if row.Go != "main.go" || row.Package != module || row.Role != "production" || row.Rust != counterpart || row.SHA256 != sourceSHA {
							t.Fatal("different exact original source mapping",row)
						}
						rootBytes := read("src/main.rs")
						if !bytes.Equal(read(channelRuntime),[]byte(genericTypedChannelRuntime)) ||
							bytes.Count(rootBytes,[]byte("mod go_channel;\n")) != 1 ||
							bytes.Count(rootBytes,[]byte("mod go_iter_startup;\n")) != 1 ||
							bytes.Count(rootBytes,[]byte("crate::go_iter_startup::initialize();\n")) != 1 {
							t.Fatal("different canonical original linked startup and channel type")
						}
						for _,rel := range []string{iterRuntime,iterReceipt} {
							want := checked.Compiler.files[rel]
							if len(want) == 0 || !bytes.Equal(want,read(rel)) { t.Fatal("different independently prepared stock startup asset",rel) }
						}
						body := read(counterpart)
						for _,row := range []struct{ marker string; count int }{
							{"crate::go_interface::BoxBuilder::<",3},
							{".bind_method::<",2},{".method::<",2},{".assert_concrete::<",1},
							{".lookup(",1},{".put(",1},
							{".field(0, |v| &v.f_0_g_anyCache",2},
							{"name: \"*main.AnyCache[any]\"",1},{"name: \"*main.MyStruct\"",1},
							{"crate::go_fmt_scalar::print_discard(",2},
						} {
							if bytes.Count(body,[]byte(row.marker)) != row.count {
								t.Fatalf("different actual original generic cache operation %q",row.marker)
							}
						}
					},
				}
			}
			if readable {
				typedIRNumericProductionParityCheckedReadableFixtureMode(t,0,stdout,&stderr,factory)
			} else {
				typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,0,stdout,&stderr,true,factory)
			}
		})
	}
}
