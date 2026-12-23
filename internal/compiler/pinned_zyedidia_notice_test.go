package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/token"
	"os"
	"path/filepath"
	"testing"
)

func TestPinnedOriginalParsesOneStableSourceSnapshot(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "source.go")
	data := []byte("package source\n\n// A test comment is ordinary source.\nfunc value() int { return 7 }\n")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	c := &Compiler{root: root, fs: token.NewFileSet(), parsedOriginalInputs: map[string][]byte{}}
	f, err := c.parseGoFile(path)
	if err != nil || f == nil || f.Name.Name != "source" {
		t.Fatal("expected the ordinary parsed snapshot", err)
	}
	if len(c.parsedOriginalInputs) != 1 || !bytes.Equal(c.parsedOriginalInputs[path], data) {
		t.Fatal("the original source record must contain the actual parser input bytes")
	}
	if err := c.checkParsedOriginalSources(); err != nil {
		t.Fatal(err)
	}
}

func TestPinnedProductionNoticeIndependentOfOriginalTestMetadata(t *testing.T) {
	owner := pinnedZyedidiaModule + "/mapset"
	// Make the production and test entries differ while preserving their
	// explicit roles. The notice predicate must not require the test hash.
	rows := []pinnedZyedidiaFile{{"mapset/set.go", owner, "production", "production-digest", 1}}
	manifest := []Entry{
		{Go: "mapset/set.go", Package: owner, Role: "production", SHA256: "production-digest"},
		{Go: "mapset/set_test.go", Package: owner + "_test [" + owner + ".test]", Role: "test", SHA256: "test-comment-digest"},
	}
	if !pinnedZyedidiaProductionMatches(rows, manifest) {
		t.Fatal("the unchanged production entry still requires its notice")
	}
	if pinnedZyedidiaProductionMatches(rows, manifest[1:]) {
		t.Fatal("a separate test entry cannot establish production provenance")
	}
}

func TestPinnedProductionNoticeEachRetainedProducerIsIndependent(t *testing.T) {
	rows := pinnedZyedidiaProductionFiles(pinnedZyedidiaModule + "/queue")
	if len(rows) != 2 {
		t.Fatal("ordinary Queue may retain two actual original producers")
	}
	left := Entry{Go: rows[0].path, Package: rows[0].owner, Role: rows[0].role, SHA256: rows[0].sha}
	right := Entry{Go: rows[1].path, Package: rows[1].owner, Role: rows[1].role, SHA256: rows[1].sha}
	if !pinnedZyedidiaProductionMatches(rows, []Entry{left}) ||
		!pinnedZyedidiaProductionMatches(rows, []Entry{right}) ||
		!pinnedZyedidiaProductionMatches(rows, []Entry{left, right}) {
		t.Fatal("either independently emitted exact producer requires the shared notice")
	}
	left.Package = rows[1].owner
	right.Role = "test"
	if pinnedZyedidiaProductionMatches(rows, []Entry{left, right}) {
		t.Fatal("a different physical owner or test role cannot establish production provenance")
	}
}

func TestPinnedOriginalCaptureUsesSelectedModuleIdentity(t *testing.T) {
	root := t.TempDir()
	c := &Compiler{root: root}
	dir := filepath.Join(root, "queue")
	// This is ordinary Go listing metadata: Go's module files can have
	// different comments or unrelated checksums without changing the
	// selected typed package identity.
	row := func(path, packageDir, moduleRoot, source string, main, dep bool) []byte {
		// Exercise the input's ordinary go list JSON shape, without
		// coupling this source-identity test to a duplicate anonymous module struct.
		data, err := json.Marshal(map[string]any{
			"ImportPath": path, "Dir": packageDir, "DepOnly": dep, "GoFiles": []string{source},
			"Module": map[string]any{"Main": main, "Dir": moduleRoot, "GoVersion": "1.26.0"},
		})
		if err != nil {
			t.Fatal(err)
		}
		return append(data, '\n')
	}
	own := row(pinnedZyedidiaModule+"/queue", dir, root, "queue.go", true, false)
	prior := row(pinnedZyedidiaModule+"/list", filepath.Join(root,"list"), root, "list.go", true, true)
	candidates := c.pinnedZyedidiaCandidates(dir, append(prior, own...))
	if len(candidates) != 2 || candidates[0].owner != pinnedZyedidiaModule+"/list" || candidates[1].owner != pinnedZyedidiaModule+"/queue" {
		t.Fatal("the selected main-module Queue may identify its two actual listed producers")
	}
	if len(c.pinnedZyedidiaCandidates(dir, row("example.invalid/queue", dir, root, "queue.go", true, false))) != 0 ||
		len(c.pinnedZyedidiaCandidates(dir, row(pinnedZyedidiaModule+"/queue", dir, root, "queue.go", false, false))) != 0 ||
		len(c.pinnedZyedidiaCandidates(dir, row(pinnedZyedidiaModule+"/queue", dir, filepath.Join(root, "elsewhere"), "queue.go", true, false))) != 0 ||
		len(c.pinnedZyedidiaCandidates(dir, row(pinnedZyedidiaModule+"/queue", dir, root, "queue.go", true, true))) != 0 ||
		len(c.pinnedZyedidiaCandidates(dir, row(pinnedZyedidiaModule+"/queue", dir, root, "other.go", true, false))) != 0 {
		t.Fatal("an unrelated source, directory or package row cannot establish the selected original scope")
	}
	listDir := filepath.Join(root, "list")
	listing := row(pinnedZyedidiaModule+"/list",listDir,root,"list.go",true,false)
	if got:=c.pinnedZyedidiaCandidates(listDir,listing); len(got)!=1 || got[0].owner!=pinnedZyedidiaModule+"/list" {
		t.Fatal("standalone original List is independently eligible")
	}
	stackDir := filepath.Join(root, "stack")
	stackListing := row(pinnedZyedidiaModule+"/stack", stackDir, root, "stack.go", true, false)
	if got := c.pinnedZyedidiaCandidates(stackDir, stackListing); len(got) != 1 ||
		got[0].owner != pinnedZyedidiaModule+"/stack" || got[0].path != "stack/stack.go" {
		t.Fatal("standalone actual Stack candidate participates in the independent source receipt")
	}
	// A normal different source with the same selected import path must
	// not inherit the donor-specific file restrictions.
	if err:=os.MkdirAll(dir,0700);err!=nil {t.Fatal(err)}
	path:=filepath.Join(dir,"queue.go")
	raw:=[]byte("package queue\nfunc meaning() int { return 7 }\n")
	if err:=os.WriteFile(path,raw,0600);err!=nil {t.Fatal(err)}
	c.preparePinnedZyedidiaCapture(dir,own)
	if c.parsedOriginalInputs!=nil {
		t.Fatal("module and import names alone cannot enable strict capture")
	}
	if !c.wantsOrdinaryOriginalCapture(path) ||
		c.wantsOrdinaryOriginalCapture(filepath.Join(dir,"ordinary.go")) ||
		c.requiresStrictOriginalInput(path) {
		t.Fatal("without a canonical seed only the listed producer needs ordinary parser byte custody")
	}
	c.fs=token.NewFileSet()
	f,err:=c.parseGoFile(path)
	if err!=nil||f==nil||f.Name.Name!="queue"||c.parsedOriginalInputs!=nil {
		t.Fatal("ordinary same-import translation retains its ordinary parser behavior",err)
	}
	parsed,found:=c.capturedOriginalSource(path)
	if !found||!bytes.Equal(parsed,raw)||c.requiresStrictOriginalInput(path) ||
		len(c.parsedOrdinaryOriginalInputs)!=1 {
		t.Fatal("the ordinary candidate receipt must identify actual parser bytes without strict rechecks")
	}
}

func TestPinnedOriginalCaptureUsesMatchingSeedBytes(t *testing.T) {
	root,err:=filepath.EvalSymlinks(t.TempDir())
	if err!=nil {t.Fatal(err)}
	data:=[]byte("package source\nfunc value() int { return 7 }\n")
	path:=filepath.Join(root,"source.go")
	if err:=os.WriteFile(path,data,0600);err!=nil {t.Fatal(err)}
	row:=pinnedZyedidiaFile{"source.go","example.invalid/source","production",
		fmt.Sprintf("%x",sha256.Sum256(data)),int64(len(data))}
	seed:=pinnedZyedidiaCaptureSeeds(root,[]pinnedZyedidiaFile{row})
	if len(seed)!=1||!bytes.Equal(seed[path],data) {
		t.Fatal("only exact expected source bytes can enable strict capture")
	}
	c:=&Compiler{root:root,fs:token.NewFileSet(),parsedOriginalInputs:seed,
		parsedOrdinaryOriginalInputs:map[string][]byte{}}
	f,err:=c.parseGoFile(path)
	if err!=nil||f==nil||f.Name.Name!="source"||!bytes.Equal(c.parsedOriginalInputs[path],data) {
		t.Fatal("the actual parser has the same exact matched seed bytes",err)
	}
	otherPath:=filepath.Join(root,"ordinary.go")
	ordinary:=[]byte("package source\nfunc ordinary() int { return 9 }\n")
	if err:=os.WriteFile(otherPath,ordinary,0600);err!=nil {t.Fatal(err)}
	if _,err:=c.parseGoFile(otherPath);err!=nil {t.Fatal(err)}
	parsed,found:=c.capturedOriginalSource(otherPath)
	if !found||!bytes.Equal(parsed,ordinary)||c.requiresStrictOriginalInput(otherPath)||
		len(c.parsedOriginalInputs)!=1 {
		t.Fatal("an ordinary sibling keeps the actual parser bytes without becoming a strict producer")
	}
	if err:=c.checkParsedOriginalSources();err!=nil {t.Fatal(err)}
	// A benign ordinary matching producer also belongs to the active
	// explicit byte-capacity capture. Both proof maps must retain the
	// exact same bytes given to the parser, not a second physical read.
	dual:=&Compiler{root:root,fs:token.NewFileSet(),parsedOriginalInputs:seed,
		parsedOrdinaryOriginalInputs:map[string][]byte{},parsedByteCapInputs:map[string][]byte{}}
	f,err=dual.parseGoFile(path)
	original,capacity:=dual.parsedOriginalInputs[path],dual.parsedByteCapInputs[path]
	if err!=nil||f==nil||f.Name.Name!="source"||len(original)!=len(data)||len(capacity)!=len(data)||
		!bytes.Equal(original,data)||!bytes.Equal(capacity,data)||&original[0]!=&capacity[0] {
		t.Fatal("both active parser captures must use a single exact source byte slice",err)
	}
	// A different ordinary expected source of the same size does not
	// qualify; this is an in-memory comparison, not a change to a live parse.
	other:=[]byte("package source\nfunc value() int { return 8 }\n")
	row.sha=fmt.Sprintf("%x",sha256.Sum256(other))
	if got:=pinnedZyedidiaCaptureSeeds(root,[]pinnedZyedidiaFile{row});got!=nil {
		t.Fatal("a matching path and byte count are not a donor identity")
	}
}

func TestPinnedOriginalSourceCapturePoliciesSeparateOrdinaryFromExplicit(t *testing.T) {
	const seed = "/checked/seed.go"
	const other = "/checked/other.go"
	c := &Compiler{}
	if c.requiresStrictOriginalInput(seed) {
		t.Fatal("no selected donor means ordinary parser behavior")
	}
	c.parsedOriginalInputs = map[string][]byte{}
	if !c.requiresStrictOriginalInput(seed) || !c.requiresStrictOriginalInput(other) {
		t.Fatal("explicit closed graph still requires its whole parser snapshot")
	}
	c.parsedOriginalInputs[seed] = []byte("package source\n")
	c.parsedOrdinaryOriginalInputs = map[string][]byte{}
	if !c.requiresStrictOriginalInput(seed) || c.requiresStrictOriginalInput(other) {
		t.Fatal("ordinary selected donor only makes its canonical producer seeds strict")
	}
}
