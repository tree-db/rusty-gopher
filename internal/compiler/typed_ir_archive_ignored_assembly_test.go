package compiler

import (
	"bytes"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const archiveTestIgnoredAssemblyLeaf = "carrier_solaris_amd64.s"
const archiveTestIgnoredAssembly = "TEXT ·inert(SB),0,$0-0\n\tRET\n"

func archiveTestIgnoredAssemblyProfile() typedIRGoEnvironment {
	return typedIRGoEnvironment{
		GOVERSION: "go1.26.3", GOOS: "linux", GOARCH: "amd64", GOAMD64: "v1", CGO_ENABLED: "0",
		GOFIPS140: "off", GOPROXY: "off", GONOPROXY: "none", GOSUMDB: "off", GOVCS: "*:off",
		GOROOT: "/sdk", GOMODCACHE: "/archive-cache", GOCACHE: "/compile-cache",
	}
}

func TestTypedIRArchivedIgnoredAssemblyNameAndRoster(t *testing.T) {
	if runtime.Version() != "go1.26.3" {
		t.Skip("name exclusion uses pinned Go1.26.3")
	}
	e := archiveTestIgnoredAssemblyProfile()
	const pkg = "sub/"
	const source = "package sub\n"
	member := typedIRArchivedMember{size: int64(len(archiveTestIgnoredAssembly)), sha: externalSHA([]byte(archiveTestIgnoredAssembly))}
	for _, name := range []string{archiveTestIgnoredAssemblyLeaf, "carrier_arm64.s"} {
		if !typedIRArchiveNameExcludedAssembly(&e, name) {
			t.Fatalf("pinned excluded name refused: %q", name)
		}
	}
	for _, name := range []string{"carrier_linux_amd64.s", "carrier_unknown_amd64.s", "carrier_amd64.s", "carrier.S", "carrier.sx",
		"_carrier_solaris_amd64.s", ".carrier_solaris_amd64.s", "sub/" + archiveTestIgnoredAssemblyLeaf, "../" + archiveTestIgnoredAssemblyLeaf} {
		if typedIRArchiveNameExcludedAssembly(&e, name) {
			t.Fatalf("selected or out-of-scope name admitted: %q", name)
		}
	}
	tags := e
	tags.GOFLAGS = "-tags=solaris"
	if typedIRArchiveNameExcludedAssembly(&tags, archiveTestIgnoredAssemblyLeaf) {
		t.Fatal("alternate driver profile granted ordinary filename metadata")
	}
	for _, tc := range []struct {
		name   string
		mutate func(*typedIRSelectedListPackage, map[string]typedIRArchivedMember)
		want   string
	}{
		{"exact", func(_ *typedIRSelectedListPackage, _ map[string]typedIRArchivedMember) {}, ""},
		{"missing-empty-row", func(r *typedIRSelectedListPackage, _ map[string]typedIRArchivedMember) {
			r.IgnoredOtherFiles = nil
		}, "unrepresented archived assembly member"},
		{"same leaf only in sibling", func(_ *typedIRSelectedListPackage, m map[string]typedIRArchivedMember) {
			delete(m, pkg+archiveTestIgnoredAssemblyLeaf)
		}, "unproved name-excluded assembly member"},
		{"duplicate ignored row", func(r *typedIRSelectedListPackage, _ map[string]typedIRArchivedMember) {
			r.IgnoredOtherFiles = append(r.IgnoredOtherFiles, r.IgnoredOtherFiles[0])
		}, "unproved name-excluded assembly member"},
		{"reported hidden", func(r *typedIRSelectedListPackage, _ map[string]typedIRArchivedMember) {
			r.IgnoredOtherFiles = []string{"_" + archiveTestIgnoredAssemblyLeaf}
		}, "unproved name-excluded assembly member"},
		{"missing uppercase row", func(_ *typedIRSelectedListPackage, m map[string]typedIRArchivedMember) {
			m[pkg+"carrier.S"] = member
		}, "unrepresented archived assembly member"},
		{"missing preprocessed row", func(_ *typedIRSelectedListPackage, m map[string]typedIRArchivedMember) {
			m[pkg+"carrier.sx"] = member
		}, "unrepresented archived assembly member"},
		{"opened matching filename", func(r *typedIRSelectedListPackage, m map[string]typedIRArchivedMember) {
			m[pkg+"carrier_amd64.s"] = member
			r.IgnoredOtherFiles = []string{"carrier_amd64.s"}
		}, "unproved name-excluded assembly member"},
		{"trusted hash absent", func(_ *typedIRSelectedListPackage, m map[string]typedIRArchivedMember) {
			m[pkg+archiveTestIgnoredAssemblyLeaf] = typedIRArchivedMember{size: member.size}
		}, "unproved name-excluded assembly member"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			members := map[string]typedIRArchivedMember{
				pkg + "source.go":                           {captured: true, source: []byte(source)},
				pkg + archiveTestIgnoredAssemblyLeaf:        member,
				pkg + "_" + archiveTestIgnoredAssemblyLeaf:  member, // legitimate omitted physical leaf
				"sibling/" + archiveTestIgnoredAssemblyLeaf: member, // cannot satisfy this owner's name
				pkg + "child/carrier_linux_amd64.s":         member, // another package, never this roster
			}
			row := typedIRSelectedListPackage{GoPackage: GoPackage{
				ImportPath: "example.test/donor/sub", GoFiles: []string{"source.go"}, IgnoredOtherFiles: []string{archiveTestIgnoredAssemblyLeaf},
			}, CompiledGoFiles: []string{"/sealed/sub/source.go"}}
			tc.mutate(&row, members)
			work := newTypedIRArchiveWorkBudget(24)
			work.extractedPaths = int64(len(members) + len(row.IgnoredOtherFiles))
			archive := &typedIRArchivedModuleSnapshot{work: work, members: members, verifiedRoots: []string{""}}
			got, err := typedIRArchiveSelectedGoInventoryWithIgnoredAssembly("/sealed/sub", row, archive, pkg, &e)
			if work.extractedPaths != 0 {
				t.Fatalf("inventory and name work not charged before selection: %d", work.extractedPaths)
			}
			if tc.want != "" {
				if got != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("different atomic roster refusal: %v %v", got, err)
				}
				return
			}
			if err != nil || len(got) != 1 || !bytes.Equal(got["source.go"], []byte(source)) {
				t.Fatalf("exact roster should return only original selected Go input: %v %v", got, err)
			}
			got, err = typedIRArchiveSelectedGoInventoryWithIgnoredAssembly("/sealed/sub", row, archive, pkg, &e)
			if got != nil || err == nil || !strings.Contains(err.Error(), "extracted path work budget exceeded") {
				t.Fatalf("reused an exhausted per-owner inventory budget: %v %v", got, err)
			}
		})
	}
}

func TestTypedIRArchivedIgnoredAssemblyActualOrdinaryCustody(t *testing.T) {
	if runtime.Version() != "go1.26.3" || (runtime.GOOS != "linux" && runtime.GOOS != "darwin") {
		t.Skip("ordinary archive proof uses pinned Go1.26.3 Unix SDK")
	}
	archiveTestProfile(t)
	app := archiveTestMakeFixture(t, archiveTestVariation{
		base: archiveTestBase, main: archiveTestMain,
		baseMembers: []archiveTestMember{{archiveTestIgnoredAssemblyLeaf, archiveTestIgnoredAssembly}},
	})
	p, err := loadTypedIRWithOrdinaryArchiveIntent(app, ".", "omit", "", "", "", false, nil, "", "", true)
	if err != nil || p == nil || p.archiveSource == nil {
		t.Fatalf("actual ordinary source-only archive selection: %v", err)
	}
	s := p.archiveSource
	const pkg = "example.test/base"
	var row typedIRSelectedListPackage
	for _, r := range s.rows {
		if r.ImportPath == pkg {
			row = r
			break
		}
	}
	compiled, err := typedIRStockInventoryNames(row.Dir, row.CompiledGoFiles, true)
	if err != nil || !slices.Equal(row.GoFiles, []string{"same.go"}) || !slices.Equal(compiled, row.GoFiles) ||
		!slices.Equal(row.IgnoredOtherFiles, []string{archiveTestIgnoredAssemblyLeaf}) || typedIRArchivedSelectedForeign(row.GoPackage) {
		t.Fatalf("different actual ignored-only Go selection: %v %+v", err, row.GoPackage)
	}
	var pin typedIRArchivedModulePin
	for _, q := range s.pin.Modules {
		if q.Path == pkg {
			pin = q
			break
		}
	}
	archive := s.graph.capturedModules[pkg]
	if archive == nil || pin.Path != pkg || len(archive.verifiedRoots) == 0 {
		t.Fatal("missing original verified package archive")
	}
	m := archive.members[archiveTestIgnoredAssemblyLeaf]
	if m.captured || len(m.source) != 0 || m.sha != "304c99d34b5475dc50c076c2e23f288ae21149ef828f81831f7ba3229d5657e3" {
		t.Fatal("ignored physical .s was not exact digest-only custody")
	}
	if len(p.Files) != 4 {
		t.Fatalf("unexpected selected source owners/files: %d", len(p.Files))
	}
	for _, f := range p.Files[1:] {
		if !strings.HasSuffix(f.Path, ".go") {
			t.Fatalf("ignored file entered Go source roster: %s", f.Path)
		}
	}
	if err = p.checkSourceSnapshot(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, want string
		mutate     func(*typedIRSelectedListPackage)
	}{
		{"missing actual ignored row", "unrepresented archived assembly member", func(r *typedIRSelectedListPackage) { r.IgnoredOtherFiles = nil }},
		{"active native metadata stays fenced", "invalid selected archived package metadata", func(r *typedIRSelectedListPackage) { r.SFiles = r.IgnoredOtherFiles }},
		{"embed metadata stays fenced", "invalid selected archived package metadata", func(r *typedIRSelectedListPackage) { r.EmbedFiles = r.IgnoredOtherFiles }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := row
			tc.mutate(&bad)
			got, e := typedIRArchivedPackageFilesWithPolicies(s.cache, bad, pin, archive, false, &s.env)
			if got != nil || e == nil || !strings.Contains(e.Error(), tc.want) {
				t.Fatalf("atomic actual metadata refusal: %v %v", got, e)
			}
		})
	}
	if got, e := typedIRArchivedPackageFilesWithResourceIntent(s.cache, row, pin, archive, true); got != nil || e == nil {
		t.Fatalf("ordinary ignored metadata leaked into explicit resource policy: %v %v", got, e)
	}
	if len(p.Compiler.files) != 0 {
		t.Fatal("metadata selection created generated outputs")
	}
	if filepath.Base(row.Dir) != "base@v1.0.0" {
		t.Fatalf("different physical donor selected: %s", row.Dir)
	}
}
