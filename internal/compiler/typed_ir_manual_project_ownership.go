package compiler

// Complete, deterministic ownership of an ordinary fresh generated Rust
// crate. The manually authored input remains user-owned outside this
// output; its generated crate copy is a compiler-managed snapshot.
// This helper reads and compares previous outputs only. It never updates,
// deletes, activates, or grants an adapter or a source declaration.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	typedIRProjectOwnershipPath = "go2rust-generated-ownership.json"
	typedIRProjectOwnershipSchema = "go2rust-generated-ownership/v1"
	typedIRProjectMaxFiles = 32768
	typedIRProjectMaxFileBytes = 128 * 1024 * 1024
	typedIRProjectMaxTotalBytes = 512 * 1024 * 1024

	typedIRProjectGeneratedRole = "generated"
	typedIRProjectCounterpartRole = "go_counterpart"
	typedIRProjectManualWrapperRole = "manual_wrapper"
	typedIRProjectManualSnapshotRole = "manual_snapshot"
)

// Only the actual emitter supplies these extra origin rows, from its
// verified adapter artifacts. Neither filenames nor hand source content
// classify an output or admit a manually owned declaration.
type typedIRProjectArtifactOrigin struct {
	Path, Role, Owner, Input string
}

type typedIRProjectOwnedFile struct {
	Path string `json:"path"`
	Role string `json:"role"`
	Owner string `json:"owner"`
	Input string `json:"input,omitempty"`
	InputRole string `json:"input_role,omitempty"`
	InputSHA256 string `json:"input_sha256,omitempty"`
	Bytes int64 `json:"bytes"`
	SHA256 string `json:"sha256"`
}

type typedIRProjectOwnership struct {
	Schema string `json:"schema"`
	Files []typedIRProjectOwnedFile `json:"files"`
}

type typedIRProjectChange struct {
	Path string `json:"path"`
	Status string `json:"status"`
	BeforeRole string `json:"before_role,omitempty"`
	AfterRole string `json:"after_role,omitempty"`
}

func typedIRProjectRelative(name string) bool {
	return name != "" && utf8.ValidString(name) && !path.IsAbs(name) &&
		path.Clean(name) == name && name != "." && name != ".." &&
		!strings.HasPrefix(name, "../") && !strings.ContainsAny(name, "\\:\r\n\x00")
}

func typedIRProjectIdentity(name string) bool {
	return name != "" && utf8.ValidString(name) && strings.TrimSpace(name) == name &&
		!strings.ContainsAny(name, "\r\n\x00")
}

// Validate physical output paths including the reserved receipt. Reject
// conflicts between any file and an implied directory, even when one
// path differs only by case. Cargo receives ordinary relative paths.
func typedIRProjectPaths(names []string) error {
	files := map[string]bool{typedIRProjectOwnershipPath: true}
	for _, name := range names {
		if !typedIRProjectRelative(name) || files[name] {
			return fmt.Errorf("different or duplicate managed output path: %q", name)
		}
		files[name] = true
	}
	seen := map[string]string{}
	for name := range files {
		for p := name; p != "."; p = path.Dir(p) {
			if p != name && files[p] {
				return fmt.Errorf("managed output file is also a directory: %q", p)
			}
			key := strings.ToLower(p)
			if prior, ok := seen[key]; ok && prior != p {
				return fmt.Errorf("case-conflicting managed output paths: %q and %q", prior, p)
			}
			seen[key] = p
		}
	}
	return nil
}

type typedIRProjectManualOriginKey struct {
	owner, input string
}

func typedIRProjectEncodeOwnership(m typedIRProjectOwnership) ([]byte, error) {
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

// All actual compiler outputs are covered. A Go counterpart remains a
// counterpart even if another receipt identifies particular manually
// owned declarations in it. The separate input hash on a manual wrapper
// and its copied implementation authenticates the same supplied bytes,
// not automatic generation of the original Go body.
func typedIRProjectBuildOwnership(files map[string][]byte, counterparts []Entry,
	extras []typedIRProjectArtifactOrigin) ([]byte, error) {
	if len(files) == 0 || len(files) > typedIRProjectMaxFiles {
		return nil, fmt.Errorf("missing or oversized managed output roster")
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	if err := typedIRProjectPaths(names); err != nil {
		return nil, err
	}
	m := typedIRProjectOwnership{Schema: typedIRProjectOwnershipSchema, Files: make([]typedIRProjectOwnedFile, len(names))}
	index := map[string]int{}
	var total int64
	for i, name := range names {
		raw := files[name]
		total += int64(len(raw))
		if len(raw) > typedIRProjectMaxFileBytes || total > typedIRProjectMaxTotalBytes {
			return nil, fmt.Errorf("managed output byte bound")
		}
		index[name] = i
		m.Files[i] = typedIRProjectOwnedFile{Path: name, Role: typedIRProjectGeneratedRole,
			Owner: "compiler", Bytes: int64(len(raw)), SHA256: typedIRManualDigest(raw)}
	}
	usedGo := map[string]bool{}
	for _, entry := range counterparts {
		i, ok := index[entry.Rust]
		if !ok || m.Files[i].Role != typedIRProjectGeneratedRole || path.Ext(entry.Rust) != ".rs" ||
			!typedIRProjectRelative(entry.Go) || path.Ext(entry.Go) != ".go" ||
			!typedIRProjectIdentity(entry.Package) || usedGo[entry.Go] ||
			(entry.Role != "production" && entry.Role != "test") ||
			!typedIRManualCanonicalDigest(entry.SHA256) {
			return nil, fmt.Errorf("different actual Go counterpart ownership: %q", entry.Rust)
		}
		usedGo[entry.Go] = true
		row := &m.Files[i]
		row.Role, row.Owner, row.Input = typedIRProjectCounterpartRole, entry.Package, entry.Go
		row.InputRole, row.InputSHA256 = entry.Role, entry.SHA256
	}
	wrappers, snapshots := map[typedIRProjectManualOriginKey]int{}, map[typedIRProjectManualOriginKey]int{}
	for _, extra := range extras {
		i, ok := index[extra.Path]
		if !ok || m.Files[i].Role != typedIRProjectGeneratedRole ||
			!typedIRProjectIdentity(extra.Owner) || !typedIRProjectRelative(extra.Input) ||
			path.Ext(extra.Input) != ".rs" || path.Ext(extra.Path) != ".rs" {
			return nil, fmt.Errorf("different actual manual artifact ownership: %q", extra.Path)
		}
		key := typedIRProjectManualOriginKey{extra.Owner, extra.Input}
		var roster map[typedIRProjectManualOriginKey]int
		switch extra.Role {
		case typedIRProjectManualWrapperRole:
			roster = wrappers
		case typedIRProjectManualSnapshotRole:
			roster = snapshots
		default:
			return nil, fmt.Errorf("different actual manual artifact role: %q", extra.Role)
		}
		if _, exists := roster[key]; exists {
			return nil, fmt.Errorf("duplicate actual manual artifact role: %q", extra.Path)
		}
		roster[key] = i
		row := &m.Files[i]
		row.Role, row.Owner, row.Input = extra.Role, extra.Owner, extra.Input
	}
	for key, wi := range wrappers {
		si, ok := snapshots[key]
		if !ok {
			return nil, fmt.Errorf("manual wrapper lacks its actual input snapshot: %q", m.Files[wi].Path)
		}
		digest := m.Files[si].SHA256
		m.Files[wi].InputSHA256, m.Files[si].InputSHA256 = digest, digest
	}
	if len(wrappers) != len(snapshots) {
		return nil, fmt.Errorf("manual input snapshot lacks its actual wrapper")
	}
	if err := typedIRProjectCheckOwnership(m); err != nil {
		return nil, err
	}
	return typedIRProjectEncodeOwnership(m)
}

func typedIRProjectCheckOwnership(m typedIRProjectOwnership) error {
	if m.Schema != typedIRProjectOwnershipSchema || len(m.Files) == 0 || len(m.Files) > typedIRProjectMaxFiles {
		return fmt.Errorf("different or oversized previous managed output receipt")
	}
	names := make([]string, 0, len(m.Files))
	wrappers, snapshots := map[typedIRProjectManualOriginKey]string{}, map[typedIRProjectManualOriginKey]string{}
	usedGo := map[string]bool{}
	var total int64
	for i, row := range m.Files {
		if i > 0 && m.Files[i-1].Path >= row.Path {
			return fmt.Errorf("different managed output path order")
		}
		names = append(names, row.Path)
		if row.Bytes < 0 || row.Bytes > typedIRProjectMaxFileBytes ||
			!typedIRManualCanonicalDigest(row.SHA256) || !typedIRProjectIdentity(row.Owner) {
			return fmt.Errorf("different managed output file receipt: %q", row.Path)
		}
		total += row.Bytes
		if total > typedIRProjectMaxTotalBytes {
			return fmt.Errorf("managed output byte bound")
		}
		switch row.Role {
		case typedIRProjectGeneratedRole:
			if row.Owner != "compiler" || row.Input != "" || row.InputRole != "" || row.InputSHA256 != "" {
				return fmt.Errorf("different generated output provenance: %q", row.Path)
			}
		case typedIRProjectCounterpartRole:
			if path.Ext(row.Path) != ".rs" || !typedIRProjectRelative(row.Input) || path.Ext(row.Input) != ".go" ||
				(row.InputRole != "production" && row.InputRole != "test") ||
				!typedIRManualCanonicalDigest(row.InputSHA256) || usedGo[row.Input] {
				return fmt.Errorf("different original counterpart provenance: %q", row.Path)
			}
			usedGo[row.Input] = true
		case typedIRProjectManualWrapperRole, typedIRProjectManualSnapshotRole:
			if !typedIRProjectRelative(row.Input) || path.Ext(row.Input) != ".rs" ||
				path.Ext(row.Path) != ".rs" || row.InputRole != "" ||
				!typedIRManualCanonicalDigest(row.InputSHA256) {
				return fmt.Errorf("different copied manual input provenance: %q", row.Path)
			}
			key := typedIRProjectManualOriginKey{row.Owner, row.Input}
			roster := wrappers
			if row.Role == typedIRProjectManualSnapshotRole {
				if row.SHA256 != row.InputSHA256 {
					return fmt.Errorf("different manual snapshot bytes: %q", row.Path)
				}
				roster = snapshots
			}
			if _, exists := roster[key]; exists {
				return fmt.Errorf("duplicate manual origin role: %q", row.Path)
			}
			roster[key] = row.InputSHA256
		default:
			return fmt.Errorf("different managed output role: %q", row.Role)
		}
	}
	if err := typedIRProjectPaths(names); err != nil {
		return err
	}
	if len(wrappers) != len(snapshots) {
		return fmt.Errorf("different complete manual artifact provenance")
	}
	for key, digest := range wrappers {
		if snapshots[key] != digest {
			return fmt.Errorf("different manual wrapper/input snapshot binding")
		}
	}
	return nil
}

func typedIRProjectDecodeOwnership(raw []byte) (typedIRProjectOwnership, error) {
	var m typedIRProjectOwnership
	if len(raw) == 0 || len(raw) > typedIRProjectMaxFileBytes {
		return m, fmt.Errorf("missing or oversized generated ownership receipt")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	if err := typedIRManualJSONValue(d); err != nil {
		return m, err
	}
	if _, err := d.Token(); err != io.EOF {
		return m, fmt.Errorf("trailing generated ownership JSON")
	}
	d = json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&m); err != nil {
		return m, err
	}
	if err := typedIRProjectCheckOwnership(m); err != nil {
		return m, err
	}
	canonical, err := typedIRProjectEncodeOwnership(m)
	if err != nil || !bytes.Equal(canonical, raw) {
		return m, fmt.Errorf("different canonical generated ownership receipt")
	}
	return m, nil
}

// A bounded regular read from the canonical prior output. No symlink
// traversal and no access to unknown file contents. This observes a
// previous snapshot; any later adoption must recheck its own inputs.
func typedIRProjectReadRegular(file string, size int64) ([]byte, error) {
	resolved, err := filepath.EvalSymlinks(file)
	if err != nil || resolved != file {
		return nil, fmt.Errorf("noncanonical previous output file: %q", file)
	}
	before, err := os.Lstat(file)
	if err != nil || !before.Mode().IsRegular() || before.Size() < 0 ||
		before.Size() > typedIRProjectMaxFileBytes || (size >= 0 && before.Size() != size) {
		return nil, fmt.Errorf("different previous regular output file: %q", file)
	}
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	same := func(info os.FileInfo) bool {
		return info.Mode().IsRegular() && os.SameFile(before, info) &&
			info.Size() == before.Size() && info.ModTime().Equal(before.ModTime())
	}
	opened, err := f.Stat()
	if err != nil || !same(opened) {
		return nil, fmt.Errorf("previous output changed before read: %q", file)
	}
	raw, err := io.ReadAll(io.LimitReader(f, before.Size()+1))
	if err != nil {
		return nil, err
	}
	after, err := f.Stat()
	if err != nil || !same(after) || int64(len(raw)) != before.Size() {
		return nil, fmt.Errorf("previous output changed during read: %q", file)
	}
	current, err := os.Lstat(file)
	if err != nil || !same(current) {
		return nil, fmt.Errorf("previous output path changed during read: %q", file)
	}
	return raw, nil
}

func typedIRProjectPreviousCensus(dir string, m typedIRProjectOwnership) error {
	return typedIRProjectCensus(dir, m, typedIRProjectOwnershipPath)
}

// Both a previous maintenance marker and an embedded diagnostic-map
// ownership receipt authenticate the complete same physical file roster.
func typedIRProjectCensus(dir string, m typedIRProjectOwnership, marker string) error {
	if !typedIRProjectRelative(marker) || path.Dir(marker) != "." {
		return fmt.Errorf("different generated snapshot marker path")
	}
	files := map[string]bool{marker: true}
	dirs := map[string]bool{".": true}
	for _, row := range m.Files {
		if files[row.Path] {
			return fmt.Errorf("different duplicate generated snapshot marker or file")
		}
		files[row.Path] = true
		for parent := path.Dir(row.Path); parent != "."; parent = path.Dir(parent) {
			dirs[parent] = true
		}
	}
	seen := map[string]bool{}
	err := filepath.WalkDir(dir, func(name string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(dir, name)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink in previous generated output: %q", relative)
		}
		if entry.IsDir() {
			if !dirs[relative] {
				return fmt.Errorf("unowned directory in previous generated output: %q", relative)
			}
			return nil
		}
		if !typedIRProjectRelative(relative) || !files[relative] || seen[relative] {
			return fmt.Errorf("unowned file in previous generated output: %q", relative)
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("nonregular previous generated output: %q", relative)
		}
		seen[relative] = true
		return nil
	})
	if err != nil {
		return err
	}
	if len(seen) != len(files) {
		return fmt.Errorf("missing owned files in previous generated output")
	}
	return nil
}

// Read only a complete previously managed ordinary crate, with no
// unowned files or directories. Build output caches must be kept
// separately. Unknown file contents are never read and nothing is
// modified or removed, even when regeneration cannot be reconciled.
func typedIRProjectSnapshotDirectory(dir string) (string, error) {
	if dir == "" {
		return "", fmt.Errorf("missing previous generated output directory")
	}
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	actual, err := filepath.EvalSymlinks(absolute)
	if err != nil || actual != absolute {
		return "", fmt.Errorf("noncanonical previous generated output directory")
	}
	info, err := os.Lstat(actual)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("previous generated output is not a directory")
	}
	return actual, nil
}

func typedIRProjectReadPrevious(dir string) (map[string][]byte, error) {
	actual, err := typedIRProjectSnapshotDirectory(dir)
	if err != nil { return nil, err }
	marker := filepath.Join(actual, typedIRProjectOwnershipPath)
	raw, err := typedIRProjectReadRegular(marker, -1)
	if err != nil { return nil, err }
	m, err := typedIRProjectDecodeOwnership(raw)
	if err != nil { return nil, err }
	return typedIRProjectReadInventory(actual, m, typedIRProjectOwnershipPath, raw)
}

// This is a read-only exact snapshot, not a signature or permission to
// adopt, mutate or build any output. The caller authenticates the actual
// marker schema and calls again at its own transaction boundary.
func typedIRProjectReadInventory(actual string, m typedIRProjectOwnership, markerName string, raw []byte) (map[string][]byte, error) {
	if err := typedIRProjectCheckOwnership(m); err != nil { return nil, err }
	if err := typedIRProjectCensus(actual, m, markerName); err != nil {
		return nil, err
	}
	current := map[string][]byte{markerName: raw}
	for _, row := range m.Files {
		body, err := typedIRProjectReadRegular(filepath.Join(actual, filepath.FromSlash(row.Path)), row.Bytes)
		if err != nil {
			return nil, err
		}
		if typedIRManualDigest(body) != row.SHA256 {
			return nil, fmt.Errorf("edited previous generated output: %q", row.Path)
		}
		current[row.Path] = body
	}
	if err := typedIRProjectCensus(actual, m, markerName); err != nil {
		return nil, err
	}
	now, err := typedIRProjectReadRegular(filepath.Join(actual, markerName), int64(len(raw)))
	if err != nil || !bytes.Equal(now, raw) {
		return nil, fmt.Errorf("previous generated ownership receipt changed")
	}
	return current, nil
}

// A deterministic, read-only report of a freshly staged next crate
// against an exact previous managed snapshot. A changed role or input
// provenance is a change even if generated bytes compare equal. Removed
// rows are proposals for the fresh crate only, never source deletion or
// manual-declaration adoption authority.
func typedIRProjectCompareOwnership(previous []byte, current map[string][]byte, next []byte) ([]typedIRProjectChange, error) {
	old, err := typedIRProjectDecodeOwnership(previous)
	if err != nil {
		return nil, err
	}
	newer, err := typedIRProjectDecodeOwnership(next)
	if err != nil {
		return nil, err
	}
	return typedIRProjectCompareRows(current,previous,old.Files,newer.Files)
}

// Shared physical reconciliation only. Both callers must authenticate
// their distinct canonical ownership profile before entering this helper.
func typedIRProjectCompareRows(current map[string][]byte, previous []byte, old, newer []typedIRProjectOwnedFile) ([]typedIRProjectChange,error) {
	if len(current) != len(old)+1 || !bytes.Equal(current[typedIRProjectOwnershipPath], previous) {
		return nil, fmt.Errorf("different complete previous generated output census")
	}
	before, after := map[string]typedIRProjectOwnedFile{}, map[string]typedIRProjectOwnedFile{}
	for _, row := range old {
		raw, ok := current[row.Path]
		if !ok || int64(len(raw)) != row.Bytes || typedIRManualDigest(raw) != row.SHA256 {
			return nil, fmt.Errorf("edited or missing previous generated output: %q", row.Path)
		}
		before[row.Path] = row
	}
	names := make([]string, 0, len(old)+len(newer))
	for _, row := range old {
		names = append(names, row.Path)
	}
	for _, row := range newer {
		after[row.Path] = row
		if _, ok := before[row.Path]; !ok {
			names = append(names, row.Path)
		}
	}
	sort.Strings(names)
	out := make([]typedIRProjectChange, 0, len(names))
	for _, name := range names {
		a, oldOK := before[name]
		b, newOK := after[name]
		change := typedIRProjectChange{Path: name, BeforeRole: a.Role, AfterRole: b.Role}
		switch {
		case !oldOK:
			change.Status = "added"
		case !newOK:
			change.Status = "removed"
		case a == b:
			change.Status = "unchanged"
		default:
			change.Status = "changed"
		}
		out = append(out, change)
	}
	return out, nil
}
