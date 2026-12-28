package compiler

import (
	"encoding/hex"
	"fmt"
	"go/build"
	"io"
	"path"
	"runtime"
	"strings"
)

// The existing archive stream hashes regular original members. This
// helper accounts only for held-out metadata; it never reads an assembly
// header, retains an assembly body, grants a source leaf or prepares a
// native initializer.
func typedIRArchiveVisibleAssemblyMember(name string) bool {
	return name != "" && path.Base(name) == name &&
		!strings.HasPrefix(name, ".") && !strings.HasPrefix(name, "_") &&
		(strings.HasSuffix(name, ".s") || strings.HasSuffix(name, ".S") || strings.HasSuffix(name, ".sx"))
}

func typedIRArchiveNameExcludedAssembly(profile *typedIRGoEnvironment, name string) bool {
	if profile == nil || !typedIRDependencyCapsuleProfile(*profile) || runtime.Version() != "go1.26.3" ||
		!typedIRArchiveVisibleAssemblyMember(name) || !strings.HasSuffix(name, ".s") {
		return false
	}
	for _, c := range name {
		if !(c == '_' || c == '-' || c == '.' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return false
		}
	}
	// MatchFile is here only a second, filename-only discriminator
	// for the actual frozen Go list. No host BuildTags, assembly
	// content, inherited CgoEnabled or alternate effective profile.
	opened := false
	match := build.Context{
		GOOS: profile.GOOS, GOARCH: profile.GOARCH,
		OpenFile: func(string) (io.ReadCloser, error) {
			opened = true
			return nil, fmt.Errorf("ordinary archive name-only assembly check cannot open source")
		},
	}
	selected, err := match.MatchFile(".", name)
	return !selected && !opened && err == nil
}

// Run only in the already precharged ordinary selected-owner inventory
// pass. The same pass accounts for the reverse archive roster, even if
// the selected metadata declares no ignored members at all.
func typedIRArchiveIgnoredAssemblyRoster(profile *typedIRGoEnvironment, row typedIRSelectedListPackage, archive *typedIRArchivedModuleSnapshot, prefix string) (map[string]bool, error) {
	names := make(map[string]bool, len(row.IgnoredOtherFiles))
	for _, name := range row.IgnoredOtherFiles {
		m, ok := archive.members[prefix+name]
		sum, err := hex.DecodeString(m.sha)
		if names[name] || !ok || m.captured || len(m.source) != 0 || m.size < 0 ||
			err != nil || len(sum) != 32 || !typedIRArchiveNameExcludedAssembly(profile, name) {
			return nil, fmt.Errorf("invalid selected archived package metadata: %s: unproved name-excluded assembly member %q", row.ImportPath, name)
		}
		names[name] = true
	}
	return names, nil
}
