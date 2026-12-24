package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

// This is an observational receipt for an already completed Cargo process,
// not another compiler, an emitter, or an instruction to run Cargo. The
// caller owns actual process and selected crate identity and immutable final
// Rust source custody. Never reuse a pre-format interval after a tool changes
// its file. Neither a byte range nor a diagnostic implies functional parity.
type typedIRCargoDiagnosticStatus struct {
	Exited bool   `json:"exited"`
	Code   int    `json:"exit_code"`
	Error  string `json:"process_error,omitempty"`
}

// Ranges are recorded by the actual declaration emitter, not inferred from
// names, Rust syntax, or line numbers. Offsets in both languages are physical,
// zero-based, half-open byte offsets. Multiple separate Rust ranges may name
// the same checked Go declaration (for example concrete instances).
const (
	typedIRRustDiagnosticGeneratedBody       = "generated_body"
	typedIRRustDiagnosticHandwrittenAdapter = "handwritten_adapter"
	typedIRRustDiagnosticGeneratedABIBridge = "generated_abi_bridge"
)

type typedIRRustDiagnosticRange struct {
	Start         int    `json:"rust_start"`
	End           int    `json:"rust_end"`
	DeclarationID string `json:"declaration_id"`
	Ownership     string `json:"ownership"` // actual emitter/manual ownership, not inferred from Rust text
	GoFile        string `json:"go_file"`
	GoStart       int    `json:"go_start"`
	GoEnd         int    `json:"go_end"`
	GoSHA256      string `json:"go_sha256"`
}

type typedIRRustDiagnosticFile struct {
	Path   string                       `json:"path"`
	SHA256 string                       `json:"sha256"`
	Bytes  []byte                       `json:"-"` // actual immutable final source, supplied separately from the sidecar
	Ranges []typedIRRustDiagnosticRange `json:"ranges"`
}

type typedIRRustDiagnosticInputs struct {
	Root      string // actual absolute generated crate root, with no symlink/path rewriting
	PackageID string // actual selected Cargo package ID, obtained by caller, never guessed from a name
	Files     []typedIRRustDiagnosticFile
}

type typedIRCargoDiagnosticIssue struct {
	Record int    `json:"record,omitempty"` // one-based physical stdout record; zero for process/source-map issues
	Detail string `json:"detail"`
}

type typedIRCargoDiagnosticSpan struct {
	Children []int                      `json:"children"` // zero-based child indexes from the top message
	Index    int                        `json:"span_index"`
	Primary  *bool                      `json:"primary"`
	File     string                     `json:"file_name"`
	Start    *int                       `json:"byte_start"`
	End      *int                       `json:"byte_end"`
	Status   string                     `json:"status"`
	RustPath string                     `json:"rust_path,omitempty"`
	RustSHA256 string                   `json:"rust_sha256,omitempty"`
	Range    *typedIRRustDiagnosticRange `json:"range,omitempty"`
}

// Multiple roles of the same Go declaration remain separate. Correlated
// primary spans are observations, never a decision to activate an adapter or
// replace a generated body.
type typedIRCargoDiagnosticOwner struct {
	DeclarationID string `json:"declaration_id"`
	Ownership     string `json:"ownership"`
}

// Raw JSON (including rendered text, suggestions, secondary/child messages,
// all compiler spans, package/target metadata, and future fields) remains in
// the report's original stdout. Record and the child/span indexes point into
// those original bytes. No deduplication or warning-only filter.
type typedIRCargoDiagnostic struct {
	Record            int                          `json:"record"`
	PackageID         string                       `json:"package_id"`
	Level             string                       `json:"level"`
	Message           string                       `json:"message"`
	PrimaryStatus     string                       `json:"primary_status"`
	Declarations      []string                     `json:"primary_declarations"`
	PrimaryOwners     []typedIRCargoDiagnosticOwner `json:"primary_owners"`
	Spans             []typedIRCargoDiagnosticSpan `json:"span_mappings"`
	RawEvent          json.RawMessage              `json:"compiler_message"` // all original JSON fields; Stdout retains exact record bytes
}

type typedIRCargoDiagnosticEvent struct {
	Record int    `json:"record"`
	Reason string `json:"reason"` // empty if undecodable; raw record is still retained
}

type typedIRCargoDiagnostics struct {
	Schema        string                        `json:"schema"`
	Process       typedIRCargoDiagnosticStatus  `json:"process"`
	Stdout        []byte                        `json:"stdout"` // exact bytes (base64 in JSON)
	Stderr        []byte                        `json:"stderr"`
	Events        []typedIRCargoDiagnosticEvent `json:"events"`
	Diagnostics   []typedIRCargoDiagnostic      `json:"diagnostics"`
	StreamIssues  []typedIRCargoDiagnosticIssue `json:"stream_issues"`
	MapIssues     []typedIRCargoDiagnosticIssue `json:"source_map_issues"`
	BuildFinished *bool                         `json:"build_finished"`
	Succeeded     bool                          `json:"succeeded"` // process and complete Cargo stream, not mapping or parity
}

type typedIRCargoWireSpan struct {
	File      string          `json:"file_name"`
	Start     *int            `json:"byte_start"`
	End       *int            `json:"byte_end"`
	LineStart *int            `json:"line_start"`
	LineEnd   *int            `json:"line_end"`
	Primary   *bool           `json:"is_primary"`
	Expansion json.RawMessage `json:"expansion"`
}

type typedIRCargoWireMessage struct {
	Level    *string                    `json:"level"`
	Message  *string                    `json:"message"`
	Spans    []typedIRCargoWireSpan     `json:"spans"`
	Children []typedIRCargoWireMessage  `json:"children"`
}

func typedIRDiagnosticRelativeFile(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.HasPrefix(s, "../") &&
		!strings.ContainsAny(s, "\\:\x00") && !path.IsAbs(s) && path.Clean(s) == s
}

func typedIRDiagnosticOwnership(role string) bool {
	switch role {
	case typedIRRustDiagnosticGeneratedBody, typedIRRustDiagnosticHandwrittenAdapter, typedIRRustDiagnosticGeneratedABIBridge:
		return true
	default:
		return false
	}
}

func typedIRDiagnosticSHA(s string) bool {
	b, err := hex.DecodeString(s)
	return err == nil && len(b) == sha256.Size && hex.EncodeToString(b) == s
}

type typedIRDiagnosticMap struct {
	root, packageID string
	files           map[string]typedIRRustDiagnosticFile
	invalid         map[string]bool
	issues          []typedIRCargoDiagnosticIssue
}

func typedIRPrepareDiagnosticMap(inputs typedIRRustDiagnosticInputs) typedIRDiagnosticMap {
	m := typedIRDiagnosticMap{
		root: inputs.Root, packageID: inputs.PackageID,
		files: map[string]typedIRRustDiagnosticFile{}, invalid: map[string]bool{},
		issues: []typedIRCargoDiagnosticIssue{},
	}
	if !filepath.IsAbs(m.root) || filepath.Clean(m.root) != m.root {
		m.issues = append(m.issues, typedIRCargoDiagnosticIssue{Detail: "missing canonical actual Rust root"})
		m.root = ""
	}
	if m.packageID == "" {
		m.issues = append(m.issues, typedIRCargoDiagnosticIssue{Detail: "missing actual selected Cargo package ID"})
	}
	fail := func(file, why string) {
		delete(m.files, file)
		m.invalid[file] = true
		m.issues = append(m.issues, typedIRCargoDiagnosticIssue{Detail: fmt.Sprintf("%q: %s", file, why)})
	}
	for _, f := range inputs.Files {
		if !typedIRDiagnosticRelativeFile(f.Path) || !strings.HasSuffix(f.Path, ".rs") {
			fail(f.Path, "invalid physical relative Rust file")
			continue
		}
		if _, exists := m.files[f.Path]; exists || m.invalid[f.Path] {
			fail(f.Path, "duplicate or previously invalid physical Rust file")
			continue
		}
		if f.Bytes == nil || !typedIRDiagnosticSHA(f.SHA256) ||
			fmt.Sprintf("%x", sha256.Sum256(f.Bytes)) != f.SHA256 {
			fail(f.Path, "missing or stale final Rust bytes")
			continue
		}
		// Generated Rust is LF UTF-8. Do not claim byte coordinate identity
		// for Rust compiler source normalization (BOM/CRLF) in this receipt.
		if !utf8.Valid(f.Bytes) || bytes.HasPrefix(f.Bytes, []byte{0xef, 0xbb, 0xbf}) ||
			bytes.ContainsRune(f.Bytes, '\r') {
			fail(f.Path, "unrepresented Rust source normalization")
			continue
		}
		f.Bytes = append([]byte(nil), f.Bytes...)
		f.Ranges = append([]typedIRRustDiagnosticRange(nil), f.Ranges...)
		sort.Slice(f.Ranges, func(i, j int) bool { return f.Ranges[i].Start < f.Ranges[j].Start })
		end := 0
		valid := true
		for _, r := range f.Ranges {
			if r.Start < end || r.Start < 0 || r.End <= r.Start || r.End > len(f.Bytes) ||
				!typedIRDiagnosticUTF8Boundary(f.Bytes, r.Start) ||
				!typedIRDiagnosticUTF8Boundary(f.Bytes, r.End) ||
				strings.TrimSpace(r.DeclarationID) == "" || !typedIRDiagnosticOwnership(r.Ownership) ||
				!typedIRDiagnosticRelativeFile(r.GoFile) || !strings.HasSuffix(r.GoFile, ".go") ||
				r.GoStart < 0 || r.GoEnd <= r.GoStart || !typedIRDiagnosticSHA(r.GoSHA256) {
				valid = false
				break
			}
			end = r.End
		}
		if !valid {
			fail(f.Path, "invalid or overlapping checked declaration ranges")
			continue
		}
		m.files[f.Path] = f
	}
	return m
}

func typedIRDiagnosticUTF8Boundary(b []byte, pos int) bool {
	return pos >= 0 && pos <= len(b) && (pos == len(b) || utf8.RuneStart(b[pos]))
}

func (m typedIRDiagnosticMap) relativeFile(name string) (string, bool) {
	if m.root == "" {
		return "", false
	}
	if filepath.IsAbs(name) {
		// Only exact lexical absolute paths inside the actual crate. No
		// basename/suffix, path-cleaning, or remapped-directory heuristics.
		if filepath.Clean(name) != name {
			return "", false
		}
		rel, err := filepath.Rel(m.root, name)
		if err != nil {
			return "", false
		}
		rel = filepath.ToSlash(rel)
		return rel, typedIRDiagnosticRelativeFile(rel) &&
			filepath.Join(m.root, filepath.FromSlash(rel)) == name
	}
	return name, typedIRDiagnosticRelativeFile(name)
}

func (m typedIRDiagnosticMap) span(packageID, manifest string, children []int, index int, s typedIRCargoWireSpan) typedIRCargoDiagnosticSpan {
	r := typedIRCargoDiagnosticSpan{
		Children: append([]int{}, children...), Index: index, Primary: s.Primary,
		File: s.File, Start: s.Start, End: s.End, Status: "unmapped",
	}
	if m.packageID == "" || packageID != m.packageID {
		r.Status = "unverified-package"
		return r
	}
	// Newer Cargo records the manifest path as well as package_id.
	// When present it must agree with the same actual crate root.
	if manifest != "" && (m.root == "" || manifest != filepath.Join(m.root, "Cargo.toml")) {
		r.Status = "unverified-manifest"
		return r
	}
	// Preserve macro provenance in the original message, but do not use
	// expansion, call-site, or def-site guessing to claim a declaration.
	if len(s.Expansion) == 0 || !bytes.Equal(bytes.TrimSpace(s.Expansion), []byte("null")) {
		r.Status = "unverified-expansion"
		return r
	}
	rel, ok := m.relativeFile(s.File)
	if !ok {
		r.Status = "unmapped-path"
		return r
	}
	r.RustPath = rel
	if m.invalid[rel] {
		r.Status = "stale-or-invalid-file"
		return r
	}
	f, ok := m.files[rel]
	if !ok {
		r.Status = "unmapped-file"
		return r
	}
	r.RustSHA256 = f.SHA256
	if s.Start == nil || s.End == nil || s.Primary == nil ||
		s.LineStart == nil || s.LineEnd == nil {
		r.Status = "unverified-coordinates"
		return r
	}
	start, end := *s.Start, *s.End
	if start < 0 || end < start || end > len(f.Bytes) ||
		!typedIRDiagnosticUTF8Boundary(f.Bytes, start) ||
		!typedIRDiagnosticUTF8Boundary(f.Bytes, end) ||
		bytes.Count(f.Bytes[:start], []byte{'\n'})+1 != *s.LineStart ||
		bytes.Count(f.Bytes[:end], []byte{'\n'})+1 != *s.LineEnd {
		r.Status = "unverified-coordinates"
		return r
	}
	// A point at a boundary could identify either adjacent region; do
	// not infer a target from a zero-width insertion suggestion.
	if start == end {
		r.Status = "zero-width"
		return r
	}
	intersects := false
	for _, decl := range f.Ranges {
		if start >= decl.Start && end <= decl.End {
			copy := decl
			r.Range, r.Status = &copy, "mapped"
			return r
		}
		if start < decl.End && end > decl.Start {
			intersects = true
		}
	}
	if intersects {
		r.Status = "cross-range"
	} else {
		r.Status = "outside-declaration"
	}
	return r
}

func typedIRCargoMessageShape(m typedIRCargoWireMessage) bool {
	if m.Level == nil || *m.Level == "" || m.Message == nil || m.Spans == nil || m.Children == nil {
		return false
	}
	for _, c := range m.Children {
		if !typedIRCargoMessageShape(c) {
			return false
		}
	}
	return true
}

func typedIRCargoMessageFailed(m typedIRCargoWireMessage) bool {
	if m.Level != nil {
		switch {
		case *m.Level == "error", *m.Level == "failure-note", *m.Level == "ice", strings.HasPrefix(*m.Level, "error:"):
			return true
		}
	}
	for _, c := range m.Children {
		if typedIRCargoMessageFailed(c) {
			return true
		}
	}
	return false
}

func (m typedIRDiagnosticMap) diagnostic(record int, packageID, manifest string, message typedIRCargoWireMessage, raw []byte) typedIRCargoDiagnostic {
	d := typedIRCargoDiagnostic{
		Record: record, PackageID: packageID, Level: *message.Level, Message: *message.Message,
		Declarations: []string{}, PrimaryOwners: []typedIRCargoDiagnosticOwner{}, Spans: []typedIRCargoDiagnosticSpan{}, RawEvent: append(json.RawMessage(nil), raw...),
	}
	var visit func(typedIRCargoWireMessage, []int)
	visit = func(msg typedIRCargoWireMessage, children []int) {
		for i, s := range msg.Spans {
			d.Spans = append(d.Spans, m.span(packageID, manifest, children, i, s))
		}
		for i, c := range msg.Children {
			visit(c, append(append([]int{}, children...), i))
		}
	}
	visit(message, nil)
	declarations := map[string]bool{}
	owners := map[typedIRCargoDiagnosticOwner]bool{}
	primary, unmapped := 0, 0
	for _, span := range d.Spans {
		// Child messages and secondary spans can give valuable context;
		// they never establish a primary owner for the top diagnostic.
		if len(span.Children) != 0 {
			continue
		}
		if span.Primary == nil {
			primary++
			unmapped++
			continue
		}
		if !*span.Primary {
			continue
		}
		primary++
		if span.Range == nil {
			unmapped++
		} else {
			declarations[span.Range.DeclarationID] = true
			owners[typedIRCargoDiagnosticOwner{DeclarationID: span.Range.DeclarationID, Ownership: span.Range.Ownership}] = true
		}
	}
	for id := range declarations {
		d.Declarations = append(d.Declarations, id)
	}
	sort.Strings(d.Declarations)
	for owner := range owners {
		d.PrimaryOwners = append(d.PrimaryOwners, owner)
	}
	sort.Slice(d.PrimaryOwners, func(i, j int) bool {
		a, b := d.PrimaryOwners[i], d.PrimaryOwners[j]
		if a.DeclarationID != b.DeclarationID { return a.DeclarationID < b.DeclarationID }
		return a.Ownership < b.Ownership
	})
	// PrimaryStatus remains about complete Go declaration attribution;
	// PrimaryOwners distinguishes separate generated and handwritten roles.
	switch {
	case len(message.Spans) == 0:
		d.PrimaryStatus = "global"
	case primary == 0 || len(d.Declarations) == 0:
		d.PrimaryStatus = "unmapped"
	case unmapped != 0:
		d.PrimaryStatus = "mixed"
	case len(d.Declarations) > 1:
		d.PrimaryStatus = "multiple-declarations"
	default:
		d.PrimaryStatus = "mapped"
	}
	return d
}

// Preserve every recorded byte, including partial diagnostics or a malformed
// record. A successful process alone is insufficient: require the one actual
// affirmative Cargo completion, no malformed stream, and no compiler error.
// Mapping completeness is separate from actual check success; an unmapped
// warning or a global compiler diagnostic is still a diagnostic.
func typedIRCargoDiagnosticReport(rawStdout, rawStderr []byte, status typedIRCargoDiagnosticStatus, inputs typedIRRustDiagnosticInputs) *typedIRCargoDiagnostics {
	m := typedIRPrepareDiagnosticMap(inputs)
	r := &typedIRCargoDiagnostics{
		Schema: "go2rust-cargo-diagnostics/v1", Process: status,
		Stdout: append([]byte{}, rawStdout...), Stderr: append([]byte{}, rawStderr...),
		Events: []typedIRCargoDiagnosticEvent{}, Diagnostics: []typedIRCargoDiagnostic{},
		StreamIssues: []typedIRCargoDiagnosticIssue{}, MapIssues: m.issues,
	}
	issue := func(record int, detail string) {
		r.StreamIssues = append(r.StreamIssues, typedIRCargoDiagnosticIssue{Record: record, Detail: detail})
	}
	completions := 0
	compilerFailed := false
	for i, line := range bytes.Split(rawStdout, []byte{'\n'}) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue // original physical bytes remain in Stdout
		}
		record := i + 1
		var event struct {
			Reason       string          `json:"reason"`
			Success      *bool           `json:"success"`
			PackageID    string          `json:"package_id"`
			ManifestPath string          `json:"manifest_path"`
			Message      json.RawMessage `json:"message"`
		}
		if err := json.Unmarshal(line, &event); err != nil || event.Reason == "" {
			r.Events = append(r.Events, typedIRCargoDiagnosticEvent{Record: record})
			issue(record, "invalid or unclassified Cargo JSON event")
			continue
		}
		r.Events = append(r.Events, typedIRCargoDiagnosticEvent{Record: record, Reason: event.Reason})
		if completions != 0 && event.Reason != "build-finished" {
			issue(record, "Cargo event follows build completion")
		}
		switch event.Reason {
		case "build-finished":
			completions++
			if completions != 1 || event.Success == nil {
				issue(record, "invalid or repeated Cargo build-finished event")
				r.BuildFinished = nil
			} else {
				r.BuildFinished = event.Success
			}
		case "compiler-message":
			var message typedIRCargoWireMessage
			if err := json.Unmarshal(event.Message, &message); err != nil || !typedIRCargoMessageShape(message) {
				issue(record, "incomplete compiler-message; original raw event retained")
				d := typedIRCargoDiagnostic{
					Record: record, PackageID: event.PackageID, PrimaryStatus: "unverified-message",
					Declarations: []string{}, PrimaryOwners: []typedIRCargoDiagnosticOwner{}, Spans: []typedIRCargoDiagnosticSpan{},
					RawEvent: append(json.RawMessage(nil), line...),
				}
				if message.Level != nil { d.Level = *message.Level }
				if message.Message != nil { d.Message = *message.Message }
				r.Diagnostics = append(r.Diagnostics, d)
				continue
			}
			if typedIRCargoMessageFailed(message) {
				compilerFailed = true
			}
			r.Diagnostics = append(r.Diagnostics, m.diagnostic(record, event.PackageID, event.ManifestPath, message, line))
		}
	}
	if completions != 1 {
		issue(0, "Cargo did not report exactly one build completion")
	}
	r.Succeeded = status.Exited && status.Code == 0 && status.Error == "" &&
		completions == 1 && r.BuildFinished != nil && *r.BuildFinished &&
		len(r.StreamIssues) == 0 && !compilerFailed
	return r
}
