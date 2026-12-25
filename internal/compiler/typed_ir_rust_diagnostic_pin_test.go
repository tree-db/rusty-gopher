package compiler

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypedIRRustCheckSourceMapIntegrityScopes(t *testing.T) {
	digest := strings.Repeat("a", 64)
	for _, row := range []struct {
		scope, actual, expected, want string
		fail bool
	}{
		{"emitted", digest, "", "local_consistency_only", false},
		{"legacy_manual_only", digest, "", "local_consistency_only", false},
		{"emitted", digest, digest, "caller_pinned_emitted", false},
		{"legacy_manual_only", digest, digest, "caller_pinned_legacy_derived", false},
		{"emitted", digest, strings.Repeat("b",64), "pin_mismatch", true},
		{"legacy_manual_only", digest, strings.Repeat("b",64), "pin_mismatch", true},
		{"emitted", digest, "bad", "invalid_pin", true},
		{"emitted", digest, strings.Repeat("A",64), "invalid_pin", true},
	} {
		actual, err := typedIRRustCheckMapIntegrity(row.scope,row.actual,row.expected)
		if actual != row.want || (err != nil) != row.fail {
			t.Fatalf("scope %s: got (%q, %v), want (%q, failed=%v)",row.scope,actual,err,row.want,row.fail)
		}
	}
}

// A generated body edit and corresponding map/ownership edit can be
// locally consistent. Verify the retained independent digest detects that
// distinction and the actual diagnostic entry point refuses before Cargo.
func TestTypedIRRustCheckPinnedMapRejectsCoherentLocalDrift(t *testing.T) {
	_, mapped := diagnosticRustSourceOutput(t,true)
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil { t.Fatal(err) }
	project := filepath.Join(root,"generated")
	if err = os.Mkdir(project,0700);err != nil { t.Fatal(err) }
	write := func(path string, raw []byte) {
		t.Helper()
		name:=filepath.Join(project,filepath.FromSlash(path))
		if err:=os.MkdirAll(filepath.Dir(name),0700);err!=nil{t.Fatal(err)}
		if err:=os.WriteFile(name,raw,0600);err!=nil{t.Fatal(err)}
	}
	for path, raw := range mapped { write(path,raw) }

	m, err := typedIRRustSourceMapDecode(mapped[typedIRRustSourceMapPath])
	if err != nil { t.Fatal(err) }
	pinned := typedIRManualDigest(mapped[typedIRRustSourceMapPath])
	if _,_,err=typedIRReadRustSourceMap(project);err!=nil{t.Fatal(err)}
	path:=m.Files[0].Path
	changed:=append(append([]byte(nil),mapped[path]...),[]byte("// coherent local edit\n")...)
	m.Files[0].SHA256=typedIRManualDigest(changed)
	found:=false
	for i:=range m.Ownership.Files{
		if m.Ownership.Files[i].Path==path{
			m.Ownership.Files[i].SHA256=typedIRManualDigest(changed)
			m.Ownership.Files[i].Bytes=int64(len(changed))
			found=true
		}
	}
	if !found{t.Fatal("missing mapped ownership")}
	raw,err:=typedIRRustSourceMapEncode(m)
	if err!=nil{t.Fatal(err)}
	write(path,changed)
	write(typedIRRustSourceMapPath,raw)
	if _,_,err=typedIRReadRustSourceMap(project);err!=nil{
		t.Fatalf("coherently edited local inventory should pass local checks: %v",err)
	}
	report:=filepath.Join(root,"diagnostics.json")
	exit:=runTypedIRDiagnoseRust([]string{"--generated",project,"--report",report,"--expected-source-map-sha256",pinned})
	if exit!=2 { t.Fatalf("different mismatch exit: %d",exit) }
	got,err:=os.ReadFile(report)
	if err!=nil{t.Fatal(err)}
	var r typedIRRustCheckReport
	if err=json.Unmarshal(got,&r);err!=nil{t.Fatal(err)}
	if r.Status!="failed"||r.Phase!="source_custody"||r.MapIntegrity!="pin_mismatch"||
		r.ExpectedSourceMapSHA256!=pinned||r.SourceMapSHA256!=typedIRManualDigest(raw)||
		r.SourceMap!=nil||r.CheckedProject!=""||r.Metadata!=nil||r.Cargo!=nil||
		r.PackageID!=""||r.Toolchain!=nil||r.ToolVersions!=nil||r.CheckedSourceIntact{
		t.Fatalf("unexpected diagnostic attribution or tool invocation after pin mismatch: %+v",r)
	}
	for file,want:=range map[string][]byte{path:changed,typedIRRustSourceMapPath:raw}{
		live,err:=os.ReadFile(filepath.Join(project,filepath.FromSlash(file)))
		if err!=nil||!bytes.Equal(live,want){t.Fatalf("pin mismatch modified project: %s: %v",file,err)}
	}
}
