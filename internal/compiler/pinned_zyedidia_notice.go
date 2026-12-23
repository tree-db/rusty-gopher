package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

const pinnedZyedidiaModule = "github.com/zyedidia/generic"
const pinnedZyedidiaNoticePath = "licenses/external/" + pinnedZyedidiaModule + "@fa8e3265198be8ef21f42badd2a087cb042f82f9/LICENSE"

type pinnedZyedidiaFile struct {
	path, owner, role, sha string
	size int64
}

// The donor receipt identifies each production input independently. The
// selected Queue graph can contain either or both original producers.
func pinnedZyedidiaProductionFiles(target string) []pinnedZyedidiaFile {
	list := pinnedZyedidiaFile{"list/list.go", pinnedZyedidiaModule + "/list", "production",
		"8ac7acb0840c86d6d85158b170c3c3df5473a1a491d37270ca297b5715ae7aa4", 2777}
	switch target {
	case pinnedZyedidiaModule + "/list":
		return []pinnedZyedidiaFile{list}
	case pinnedZyedidiaModule + "/queue":
		return []pinnedZyedidiaFile{list, {"queue/queue.go", target, "production",
			"efd96c302e131f27e4261635ccb08551816ba93de6f6d56b46e452bab187dfd4", 3126}}
	case pinnedZyedidiaModule + "/mapset":
		return []pinnedZyedidiaFile{{"mapset/set.go", target, "production",
			"1d58857eec98e61dd1c1a62302c01d4827c278d0691268a29319d5d0adec7c3a", 1169}}
	case pinnedZyedidiaModule + "/stack":
		return []pinnedZyedidiaFile{{"stack/stack.go", target, "production",
			"2fd4453e9176f1966ab80c94f1bdaf078acaa3720a0cf894f3cc6e0d0ca0adca",1985}}
	}
	return nil
}

// A notice belongs to the exact selected production input, not merely a
// package name or a similar generic body. Test bytes are recorded by their
// own source manifest and original-test verifier, not by notice eligibility.
// Each retained actual producer can independently require the shared notice.
func (c *Compiler) carryPinnedZyedidiaNotice(owner *Package) error {
	if owner == nil || owner.Type == nil || owner.Type.Path() != owner.ImportPath || owner.Module == nil || !owner.Module.Main || owner.Module.Dir != c.root {
		return nil
	}
	var matches bool
	if owner.ImportPath == pinnedZyedidiaModule + "/array2d" {
		if owner.Dir != filepath.Join(c.root, "array2d") {
			return nil
		}
		const source = "array2d/array2d.go"
		const digest = "4687cac7b04f213d34543027e0f0f7594aece1618569611bab9979f75236a1af"
		raw := c.parsedOriginalInputs[filepath.Join(c.root, source)]
		if len(raw) != 5078 || fmt.Sprintf("%x", sha256.Sum256(raw)) != digest {
			return nil
		}
		matches = pinnedZyedidiaProductionMatches([]pinnedZyedidiaFile{{source, owner.ImportPath, "production", digest, 5078}}, c.manifest)
	}
	for _, want := range pinnedZyedidiaProductionFiles(owner.ImportPath) {
		producer := c.pkgs[want.owner]
		if producer == nil || producer.Type == nil || producer.Type.Path() != want.owner ||
			producer.ImportPath != want.owner || producer.Module == nil || !producer.Module.Main || producer.Module.Dir != c.root ||
			producer.Dir != filepath.Join(c.root, filepath.Dir(want.path)) ||
			!pinnedZyedidiaProductionMatches([]pinnedZyedidiaFile{want}, c.manifest) {
			continue
		}
		// The manifest must describe the same captured bytes supplied to
		// the parser, not a later read of a merely similarly named file.
		path := filepath.Join(c.root, want.path)
		raw, captured := c.capturedOriginalSource(path)
		if !captured {
			// An explicit byte-capacity parse owns its snapshot instead
			// of an ordinary donor capture. It is the same parser input
			// used by the manifest above, not a new read or seed.
			raw, captured = c.parsedByteCapInputs[path]
		}
		if captured && int64(len(raw)) == want.size && fmt.Sprintf("%x", sha256.Sum256(raw)) == want.sha {
			matches = true
		}
	}
	if !matches {
		return nil
	}
	if physical, err := filepath.EvalSymlinks(c.root); err != nil || physical != c.root {
		return fmt.Errorf("pinned Zyedidia source needs its own physical module root")
	}
	raw, err := readPinnedZyedidiaFile(filepath.Join(c.root, "LICENSE"),
		"86fd50a69f26f949b9bf0a840c0c60f167a0aa8c8b8d27fa37724d47f0413d70", 1074)
	if err != nil {
		return err
	}
	if _, exists := c.files[pinnedZyedidiaNoticePath]; exists {
		return fmt.Errorf("pinned Zyedidia notice output path already occupied")
	}
	c.files[pinnedZyedidiaNoticePath] = raw
	return nil
}


// A regular translated producer also carries its own exact donor
// notice, independently of a specialised runtime plan. Qualify only
// actually emitted manifest rows, then reuse the unchanged captured
// producer/root/size/digest/physical LICENSE checks. Existing specialised
// receipt ownership (including Array2D) has already run above.
func(c *Compiler) carryPinnedOrdinaryZyedidiaNotice() error {
	if raw,exists:=c.files[pinnedZyedidiaNoticePath];exists{
		if len(raw)!=1074||fmt.Sprintf("%x",sha256.Sum256(raw))!="86fd50a69f26f949b9bf0a840c0c60f167a0aa8c8b8d27fa37724d47f0413d70"{
			return fmt.Errorf("pinned Zyedidia notice output path already occupied")
		}
		return nil
	}
	for _,row:=range c.manifest{
		emitted,found:=c.files[row.Rust]
		if row.Rust==""||!found||len(emitted)==0||row.Role!="production"{continue}
		for _,want:=range pinnedZyedidiaProductionFiles(row.Package){
			if row.Package!=want.owner||row.Go!=want.path||row.SHA256!=want.sha{continue}
			if err:=c.carryPinnedZyedidiaNotice(c.pkgs[want.owner]);err!=nil{return err}
			if _,exists:=c.files[pinnedZyedidiaNoticePath];exists{return nil}
		}
	}
	return nil
}

func readPinnedZyedidiaFile(path, sha string, size int64) ([]byte, error) {
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() != size {
		return nil, fmt.Errorf("missing or noncanonical pinned Zyedidia %s", filepath.Base(path))
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	before, err := f.Stat()
	if err != nil || !before.Mode().IsRegular() || before.Size() != size || !os.SameFile(st, before) {
		return nil, fmt.Errorf("pinned Zyedidia source changed while opening %s", filepath.Base(path))
	}
	raw, err := io.ReadAll(io.LimitReader(f, size+1))
	after, statErr := f.Stat()
	if err != nil || statErr != nil || !os.SameFile(before, after) || after.Size() != size ||
		!after.ModTime().Equal(before.ModTime()) || int64(len(raw)) != size || fmt.Sprintf("%x", sha256.Sum256(raw)) != sha {
		return nil, fmt.Errorf("pinned Zyedidia checksum mismatch for %s", filepath.Base(path))
	}
	return raw, nil
}

func pinnedZyedidiaProductionMatches(required []pinnedZyedidiaFile, manifest []Entry) bool {
	for _, want := range required {
		count := 0
		for _, row := range manifest {
			if row.Go == want.path && row.Package == want.owner && row.Role == want.role && row.SHA256 == want.sha {
				count++
			}
		}
		if count == 1 {
			return true
		}
	}
	return false
}

// Select potential production inputs from the already acquired ordinary
// Go listing. This metadata is only a candidate census; it never alone
// activates stricter donor capture on a normal translation.
func (c *Compiler) pinnedZyedidiaCandidates(dir string, listing []byte) []pinnedZyedidiaFile {
	var target string
	switch dir {
	case filepath.Join(c.root, "list"):
		target = pinnedZyedidiaModule + "/list"
	case filepath.Join(c.root, "queue"):
		target = pinnedZyedidiaModule + "/queue"
	case filepath.Join(c.root, "mapset"):
		target = pinnedZyedidiaModule + "/mapset"
	case filepath.Join(c.root, "stack"):
		target = pinnedZyedidiaModule + "/stack"
	default:
		return nil
	}
	wanted := pinnedZyedidiaProductionFiles(target)
	dec := json.NewDecoder(bytes.NewReader(listing))
	selected := 0
	rows := map[string]int{}
	for {
		var p GoPackage
		err := dec.Decode(&p)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil
		}
		if p.ForTest != "" || p.Standard || p.Goroot || p.Module == nil || !p.Module.Main || p.Module.Dir != c.root {
			continue
		}
		if p.ImportPath == target && p.Dir == dir && !p.DepOnly {
			selected++
		}
		for _, want := range wanted {
			if p.ImportPath != want.owner || p.Dir != filepath.Join(c.root, filepath.Dir(want.path)) {
				continue
			}
			for _, filename := range p.GoFiles {
				if filename == filepath.Base(want.path) {
					rows[want.path]++
				}
			}
		}
	}
	if selected != 1 {
		return nil
	}
	var candidates []pinnedZyedidiaFile
	for _, want := range wanted {
		if rows[want.path] == 1 {
			candidates = append(candidates, want)
		}
	}
	return candidates
}

// Ordinary candidate discovery reads at most the known producer size plus
// one byte. Missing or different source merely leaves normal parsing in
// effect; no donor-only file restriction follows from names or metadata.
// A match becomes the exact seed byte slice of the parser capture below.
func pinnedZyedidiaCaptureSeeds(root string, candidates []pinnedZyedidiaFile) map[string][]byte {
	var seeds map[string][]byte
	for _, want := range candidates {
		path := filepath.Join(root, want.path)
		// This is a filter, not ordinary source validation. A different
		// file is left to the same original parser path as before.
		physical, err := filepath.EvalSymlinks(path)
		if err != nil || physical != path || !in(root, path) {
			continue
		}
		st, err := os.Lstat(path)
		if err != nil || !st.Mode().IsRegular() || st.Size() != want.size {
			continue
		}
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		raw, err := io.ReadAll(io.LimitReader(f, want.size+1))
		closeErr := f.Close()
		if err != nil || closeErr != nil || int64(len(raw)) != want.size || fmt.Sprintf("%x", sha256.Sum256(raw)) != want.sha {
			continue
		}
		if seeds == nil {
			seeds = map[string][]byte{}
		}
		seeds[path] = raw
	}
	return seeds
}

func (c *Compiler) preparePinnedZyedidiaCapture(dir string, listing []byte) {
	// Only canonical, matched producer seeds require the strict reader
	// and publication recheck. Ordinary local sources retain the same
	// read/parse semantics, and notice identity comes from actual parser
	// bytes even if no listed producer qualified as a canonical seed.
	candidates := c.pinnedZyedidiaCandidates(dir, listing)
	c.parsedOriginalInputs = pinnedZyedidiaCaptureSeeds(c.root, candidates)
	if len(candidates) == 0 {
		return
	}
	c.parsedOrdinaryOriginalInputs = map[string][]byte{}
	if len(c.parsedOriginalInputs) == 0 {
		// Mere metadata does not change an unrelated ordinary source's
		// parser path. Record only the potential producer inputs.
		c.parsedOrdinaryOriginalCandidates = map[string]bool{}
		for _, want := range candidates {
			c.parsedOrdinaryOriginalCandidates[filepath.Join(c.root, want.path)] = true
		}
	}
}

// A canonical seed retains the prior graph-wide ordinary byte snapshot.
// Without one, only individually listed producer paths need ordinary byte
// custody for their exact notice; nothing becomes strict on that account.
func (c *Compiler) wantsOrdinaryOriginalCapture(path string) bool {
	return c.parsedOrdinaryOriginalInputs != nil &&
		(c.parsedOrdinaryOriginalCandidates == nil || c.parsedOrdinaryOriginalCandidates[path])
}

// Explicit closed profiles keep their prior whole-graph strict capture.
// Ordinary known-donor selection never makes an unseeded source strict.
func (c *Compiler) requiresStrictOriginalInput(path string) bool {
	if c.parsedOriginalInputs == nil {
		return false
	}
	if c.parsedOrdinaryOriginalInputs == nil {
		return true
	}
	_, seeded := c.parsedOriginalInputs[path]
	return seeded
}

func (c *Compiler) capturedOriginalSource(path string) ([]byte, bool) {
	if raw, found := c.parsedOriginalInputs[path]; found {
		return raw, true
	}
	raw, found := c.parsedOrdinaryOriginalInputs[path]
	return raw, found
}

func readParsedOriginalSource(root, path string) ([]byte, error) {
	physical, err := filepath.EvalSymlinks(path)
	if err != nil || physical != path || !in(root, path) {
		return nil, fmt.Errorf("noncanonical original Go input: %s", path)
	}
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() < 0 || st.Size() > 1<<20 {
		return nil, fmt.Errorf("unproved original Go input: %s", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	before, err := f.Stat()
	if err != nil || !before.Mode().IsRegular() || !os.SameFile(st, before) || before.Size() != st.Size() {
		return nil, fmt.Errorf("original Go input could not be pinned: %s", path)
	}
	raw, err := io.ReadAll(io.LimitReader(f, st.Size()+1))
	after, statErr := f.Stat()
	if err != nil || statErr != nil || !os.SameFile(before, after) || after.Size() != st.Size() ||
		!after.ModTime().Equal(before.ModTime()) || int64(len(raw)) != st.Size() {
		return nil, fmt.Errorf("original Go input differs from its captured bytes: %s", path)
	}
	return raw, nil
}

func (c *Compiler) captureParsedOriginalSource(path string) ([]byte, error) {
	raw, err := readParsedOriginalSource(c.root, path)
	if err != nil {
		return nil, err
	}
	if old, exists := c.parsedOriginalInputs[path]; exists && !bytes.Equal(old, raw) {
		return nil, fmt.Errorf("original Go parses have different inputs: %s", path)
	}
	c.parsedOriginalInputs[path] = raw
	return raw, nil
}

func (c *Compiler) checkParsedOriginalSources() error {
	paths := make([]string, 0, len(c.parsedOriginalInputs))
	for path := range c.parsedOriginalInputs {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		raw, err := readParsedOriginalSource(c.root, path)
		if err != nil || !bytes.Equal(raw, c.parsedOriginalInputs[path]) {
			return fmt.Errorf("original parsed Go input no longer matches its source: %s", path)
		}
	}
	return nil
}
