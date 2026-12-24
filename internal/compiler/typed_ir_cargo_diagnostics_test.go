package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// These are ordinary authored Cargo/Rust JSON protocol records. They do not
// launch Rust, nor claim to be measurements from a real failing compilation.
func typedIRDiagnosticTestJSON(t *testing.T, records ...any) []byte {
	t.Helper()
	var raw bytes.Buffer
	for _, record := range records {
		if err := json.NewEncoder(&raw).Encode(record); err != nil {
			t.Fatal(err)
		}
	}
	return raw.Bytes()
}

func typedIRDiagnosticTestSpan(file string, source []byte, start, end int, primary bool) map[string]any {
	return map[string]any{
		"file_name": file, "byte_start": start, "byte_end": end,
		"line_start": 1 + bytes.Count(source[:start], []byte{'\n'}),
		"line_end": 1 + bytes.Count(source[:end], []byte{'\n'}),
		"column_start": 1, "column_end": 2, "is_primary": primary,
		"expansion": nil, "label": "ordinary type-check diagnostic",
	}
}

func typedIRDiagnosticTestMessage(level, message string, spans, children []any) map[string]any {
	if spans == nil {
		spans = []any{}
	}
	if children == nil {
		children = []any{}
	}
	return map[string]any{
		"level": level, "message": message, "spans": spans, "children": children,
		"code": map[string]any{"code": "E0308", "explanation": nil},
		"rendered": "ordinary compiler diagnostic\n",
	}
}

func typedIRDiagnosticTestEvent(packageID, root string, message map[string]any) map[string]any {
	return map[string]any{
		"reason": "compiler-message", "package_id": packageID,
		"manifest_path": filepath.Join(root, "Cargo.toml"), "message": message,
	}
}

func typedIRDiagnosticTestInput(t *testing.T) (typedIRRustDiagnosticInputs, []byte, int) {
	t.Helper()
	root := t.TempDir()
	source := []byte("pub fn first() -> bool {\n    17\n}\npub fn second() -> bool { false }\n")
	boundary := bytes.Index(source, []byte("pub fn second"))
	if boundary <= 0 {
		t.Fatal("missing ordinary fixture boundary")
	}
	goSHA := fmt.Sprintf("%x", sha256.Sum256([]byte("package simple\nfunc first() bool { return true }\nfunc second() bool { return false }\n")))
	return typedIRRustDiagnosticInputs{
		Root: root, PackageID: "actual-fixture-cargo-package-id",
		Files: []typedIRRustDiagnosticFile{{
			Path: "src/go/source.rs", SHA256: fmt.Sprintf("%x", sha256.Sum256(source)), Bytes: source,
			Ranges: []typedIRRustDiagnosticRange{
				{Start: 0, End: boundary, DeclarationID: "simple#first", Ownership: typedIRRustDiagnosticGeneratedBody, GoFile: "source.go", GoStart: 15, GoEnd: 48, GoSHA256: goSHA},
				{Start: boundary, End: len(source), DeclarationID: "simple#second", Ownership: typedIRRustDiagnosticGeneratedBody, GoFile: "source.go", GoStart: 49, GoEnd: 84, GoSHA256: goSHA},
			},
		}},
	}, source, boundary
}

func TestTypedIRCargoDiagnosticRecordedErrorOwnership(t *testing.T) {
	input, source, boundary := typedIRDiagnosticTestInput(t)
	first := bytes.Index(source, []byte("17"))
	second := bytes.Index(source, []byte("false"))
	span := typedIRDiagnosticTestSpan("src/go/source.rs", source, first, first+2, true)
	absolute := filepath.Join(input.Root, "src", "go", "source.rs")
	context := typedIRDiagnosticTestSpan(absolute, source, second, second+5, false)
	child := typedIRDiagnosticTestMessage("note", "related declaration", []any{
		typedIRDiagnosticTestSpan(absolute, source, second, second+5, true),
	}, nil)
	message := typedIRDiagnosticTestMessage("error", "mismatched types", []any{span, context}, []any{child})
	message["rendered"] = strings.Repeat("ordinary detailed compiler explanation\n", 300)
	global := typedIRDiagnosticTestMessage("note", "compilation failed", nil, nil)
	cross := typedIRDiagnosticTestMessage("error", "additional source location", []any{
		typedIRDiagnosticTestSpan("src/go/source.rs", source, boundary-1, boundary+3, true),
	}, nil)
	raw := typedIRDiagnosticTestJSON(t,
		typedIRDiagnosticTestEvent(input.PackageID, input.Root, message),
		typedIRDiagnosticTestEvent(input.PackageID, input.Root, global),
		typedIRDiagnosticTestEvent(input.PackageID, input.Root, cross),
		map[string]any{"reason": "build-finished", "success": false},
	)
	stderr := []byte("error: could not compile ordinary command\n")
	r := typedIRCargoDiagnosticReport(raw, stderr, typedIRCargoDiagnosticStatus{
		Exited: true, Code: 101, Error: "exit status 101",
	}, input)
	if len(raw) <= 4800 || r.Succeeded || r.BuildFinished == nil || *r.BuildFinished || r.Process.Code != 101 ||
		!bytes.Equal(r.Stdout, raw) || !bytes.Equal(r.Stderr, stderr) ||
		len(r.Events) != 4 || len(r.Diagnostics) != 3 || len(r.StreamIssues) != 0 || len(r.MapIssues) != 0 {
		t.Fatalf("different actual recorded failure receipt: %+v", r)
	}
	firstDiagnostic := r.Diagnostics[0]
	if firstDiagnostic.Level != "error" || firstDiagnostic.Message != "mismatched types" ||
		firstDiagnostic.PrimaryStatus != "mapped" || len(firstDiagnostic.Declarations) != 1 ||
		firstDiagnostic.Declarations[0] != "simple#first" || len(firstDiagnostic.Spans) != 3 ||
		len(firstDiagnostic.PrimaryOwners) != 1 || firstDiagnostic.PrimaryOwners[0] != (typedIRCargoDiagnosticOwner{DeclarationID: "simple#first", Ownership: typedIRRustDiagnosticGeneratedBody}) {
		t.Fatalf("different primary ownership: %+v", firstDiagnostic)
	}
	for i, span := range firstDiagnostic.Spans {
		expected := "simple#second"
		if i == 0 {
			expected = "simple#first"
		}
		if span.Status != "mapped" || span.Range == nil || span.Range.DeclarationID != expected ||
			span.RustSHA256 != input.Files[0].SHA256 || span.Range.Ownership != typedIRRustDiagnosticGeneratedBody {
			t.Fatalf("different physical span: %+v", span)
		}
	}
	if len(firstDiagnostic.Spans[2].Children) != 1 || firstDiagnostic.Spans[2].Children[0] != 0 ||
		!bytes.Equal(firstDiagnostic.RawEvent, bytes.Split(raw, []byte{'\n'})[0]) {
		t.Fatal("lost raw compiler event or child provenance")
	}
	if r.Diagnostics[1].PrimaryStatus != "global" || len(r.Diagnostics[1].Spans) != 0 ||
		r.Diagnostics[2].PrimaryStatus != "unmapped" || r.Diagnostics[2].Spans[0].Status != "cross-range" ||
		r.Diagnostics[2].Spans[0].Range != nil || len(r.Diagnostics[1].PrimaryOwners) != 0 || len(r.Diagnostics[2].PrimaryOwners) != 0 {
		t.Fatal("global or cross-range diagnostics claimed a declaration")
	}
}

func TestTypedIRCargoDiagnosticPreservesUnmappedWarningAndStatus(t *testing.T) {
	input, source, _ := typedIRDiagnosticTestInput(t)
	pos := bytes.Index(source, []byte("17"))
	spans := []any{typedIRDiagnosticTestSpan("src/go/source.rs", source, pos, pos+2, true)}
	raw := typedIRDiagnosticTestJSON(t,
		typedIRDiagnosticTestEvent(input.PackageID, input.Root, typedIRDiagnosticTestMessage("warning", "ordinary lint", spans, nil)),
		map[string]any{"reason": "build-finished", "success": true},
	)
	// The same source map from before a formatting revision cannot be
	// reused. Cargo's check status remains separate from map completeness.
	input.Files[0].Bytes = append(append([]byte{}, source...), '\n')
	r := typedIRCargoDiagnosticReport(raw, nil, typedIRCargoDiagnosticStatus{Exited: true, Code: 0}, input)
	if !r.Succeeded || len(r.MapIssues) != 1 || len(r.Diagnostics) != 1 ||
		r.Diagnostics[0].PrimaryStatus != "unmapped" || len(r.Diagnostics[0].Spans) != 1 ||
		r.Diagnostics[0].Spans[0].Status != "stale-or-invalid-file" ||
		r.Diagnostics[0].Spans[0].Range != nil || len(r.Diagnostics[0].PrimaryOwners) != 0 || !bytes.Equal(r.Stdout, raw) {
		t.Fatalf("stale source map changed check status or gained ownership: %+v", r)
	}
}

func TestTypedIRCargoDiagnosticDistinctHandwrittenAndBridgeOwners(t *testing.T) {
	input, _, _ := typedIRDiagnosticTestInput(t)
	// Independent ordinary synthetic protocol spans. Both physical files
	// name the same checked declaration, with separate actual owner roles
	// supplied by the hypothetical emitter/manual source custody.
	hand := []byte("pub fn example() -> bool { 17 }\n")
	bridge := []byte("pub fn call_example() -> bool { example() }\n")
	base := input.Files[0].Ranges[0]
	handRange, bridgeRange := base, base
	handRange.Start, handRange.End, handRange.Ownership = 0, len(hand), typedIRRustDiagnosticHandwrittenAdapter
	bridgeRange.Start, bridgeRange.End, bridgeRange.Ownership = 0, len(bridge), typedIRRustDiagnosticGeneratedABIBridge
	input.Files = []typedIRRustDiagnosticFile{
		{Path: "src/manual/snapshot.rs", SHA256: fmt.Sprintf("%x", sha256.Sum256(hand)), Bytes: hand, Ranges: []typedIRRustDiagnosticRange{handRange}},
		{Path: "src/manual/wrapper.rs", SHA256: fmt.Sprintf("%x", sha256.Sum256(bridge)), Bytes: bridge, Ranges: []typedIRRustDiagnosticRange{bridgeRange}},
	}
	handPos := bytes.Index(hand, []byte("17"))
	bridgePos := bytes.Index(bridge, []byte("example() }"))
	handSpan := typedIRDiagnosticTestSpan(input.Files[0].Path, hand, handPos, handPos+2, true)
	bridgeContext := typedIRDiagnosticTestSpan(input.Files[1].Path, bridge, bridgePos, bridgePos+9, false)
	bridgePrimary := typedIRDiagnosticTestSpan(input.Files[1].Path, bridge, bridgePos, bridgePos+9, true)
	raw := typedIRDiagnosticTestJSON(t,
		typedIRDiagnosticTestEvent(input.PackageID, input.Root, typedIRDiagnosticTestMessage("error", "mismatched types", []any{handSpan, bridgeContext}, nil)),
		typedIRDiagnosticTestEvent(input.PackageID, input.Root, typedIRDiagnosticTestMessage("error", "related source locations", []any{handSpan, bridgePrimary}, nil)),
		map[string]any{"reason": "build-finished", "success": false},
	)
	r := typedIRCargoDiagnosticReport(raw, nil, typedIRCargoDiagnosticStatus{Exited: true, Code: 101, Error: "exit status 101"}, input)
	if r.Succeeded || len(r.Diagnostics) != 2 || len(r.MapIssues) != 0 {
		t.Fatalf("different recorded diagnostic receipt: %+v", r)
	}
	first, correlated := r.Diagnostics[0], r.Diagnostics[1]
	if first.PrimaryStatus != "mapped" || len(first.PrimaryOwners) != 1 ||
		first.PrimaryOwners[0].Ownership != typedIRRustDiagnosticHandwrittenAdapter ||
		len(first.Spans) != 2 || first.Spans[1].Range == nil ||
		first.Spans[1].Range.Ownership != typedIRRustDiagnosticGeneratedABIBridge {
		t.Fatalf("secondary wrapper context changed handwritten error ownership: %+v", first)
	}
	if correlated.PrimaryStatus != "mapped" || len(correlated.Declarations) != 1 ||
		correlated.Declarations[0] != base.DeclarationID || len(correlated.PrimaryOwners) != 2 ||
		correlated.PrimaryOwners[0] != (typedIRCargoDiagnosticOwner{DeclarationID: base.DeclarationID, Ownership: typedIRRustDiagnosticGeneratedABIBridge}) ||
		correlated.PrimaryOwners[1] != (typedIRCargoDiagnosticOwner{DeclarationID: base.DeclarationID, Ownership: typedIRRustDiagnosticHandwrittenAdapter}) {
		t.Fatalf("same declaration collapsed distinct ownership roles: %+v", correlated)
	}
}
