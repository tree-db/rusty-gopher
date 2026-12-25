package catalog

import (
	"errors"
	"os"
	"path/filepath"
	"sync"

	"example.invalid/dualparcel/blocksource"
)

var errInventory = errors.New("inventory is closed or parcel id already exists")

type parcel struct {
	id     uint32
	size   int64
	path   string
	file   *os.File
	tagged bool
}

// This original private local type coexists with generated ordinary
// functions in this same Go file. Its captured sizes come from the
// opened files, not a later filesystem lookup.
type inventory struct {
	mu         sync.RWMutex
	captureTag bool
	closed     bool
	entries    map[uint32]*parcel
}

func newInventory(captureTag bool) *inventory {
	return &inventory{captureTag: captureTag, entries: make(map[uint32]*parcel)}
}

// These ordinary callback bodies belong to the generated source scope.
// No generated caller calls them directly outside the original scan.
func parseParcelName(name string) (uint32, bool) {
	if len(name) != 13 || name[:7] != "parcel-" || name[9:] != ".bin" {
		return 0, false
	}
	a, b := name[7], name[8]
	if a < '0' || a > '9' || b < '0' || b > '9' {
		return 0, false
	}
	return uint32(a-'0')*10 + uint32(b-'0'), true
}

func decodeParcelID(id uint32) (uint32, uint32) {
	return id / 10, id % 10
}

func keepTag(group uint32, path string) bool {
	return group%3 == 1 && len(path) != 0
}

// Original scan owns directory listing, file opening and one captured
// size. Name parsing, ID decoding and the tag predicate are distinct
// ordinary original callbacks, not a provider-side name convention.
func (s *inventory) scan(dir string) error {
	items, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.IsDir() {
			continue
		}
		id, ok := parseParcelName(item.Name())
		if !ok {
			continue
		}
		path := filepath.Join(dir, item.Name())
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		info, err := f.Stat()
		if err != nil {
			_ = f.Close()
			return err
		}
		group, _ := decodeParcelID(id)
		entry := &parcel{
			id: id, size: info.Size(), path: path,
			file: f, tagged: keepTag(group, path),
		}
		if err := s.register(entry); err != nil {
			_ = f.Close()
			return err
		}
	}
	return nil
}

// register is a genuine private source suboperation. There is no
// generated direct entry into a parcel pointer ABI.
func (s *inventory) register(entry *parcel) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errInventory
	}
	if _, exists := s.entries[entry.id]; exists {
		return errInventory
	}
	s.entries[entry.id] = entry
	return nil
}

func (s *inventory) contains(id uint32, minBytes uint64) bool {
	s.mu.RLock()
	entry, ok := s.entries[id]
	s.mu.RUnlock()
	if !ok || entry == nil || entry.size < 0 {
		return false
	}
	return uint64(entry.size) >= minBytes
}

func (s *inventory) close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	entries := make([]*parcel, 0, len(s.entries))
	for _, entry := range s.entries {
		entries = append(entries, entry)
	}
	s.entries = nil
	s.mu.Unlock()

	var errs []error
	for _, entry := range entries {
		if err := entry.file.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Independently sampled resource identities share these ordinary
// positional forwarding calls without reading either private layout.
func inspectPair(r *blocksource.Reader, s *inventory, id uint32, count uint64) (bool, error) {
	if count == 0 {
		return false, nil
	}
	return inspectBlock(r, s, id, count-1)
}

func inspectBlock(r *blocksource.Reader, s *inventory, id uint32, block uint64) (bool, error) {
	view, err := r.ReadBlock(block)
	if err != nil {
		return false, err
	}
	if len(view) == 0 {
		return false, nil
	}
	return s.contains(id, uint64(view[0])), nil
}

// Probe owns both resources. Only the owner closes each resource once
// on the original successful route, after every positional borrower.
func Probe(blockPath, firstDir, secondDir string) bool {
	r, err := blocksource.OpenBlocks(blockPath, 16)
	if err != nil {
		println("open_error", err.Error())
		return false
	}
	r.EnableCheck(true)
	count := r.Blocks()
	s := newInventory(true)

	firstErr := s.scan(firstDir)
	secondOK := false
	if firstErr == nil {
		secondErr := s.scan(secondDir)
		secondOK = secondErr == nil
	}
	scansOK := firstErr == nil && secondOK
	println("scans", scansOK)

	readsOK := false
	if scansOK {
		a, ea := inspectPair(r, s, 12, count)
		b, eb := inspectPair(r, s, 34, count)
		c, ec := inspectPair(r, s, 112, count)
		d, ed := inspectPair(r, s, 134, count)
		readsOK = ea == nil && eb == nil && ec == nil && ed == nil
		println("pairs", a, b, c, d)
		println("old-size", s.contains(12, 5), s.contains(12, 6), s.contains(34, 9), s.contains(34, 10))
		println("new-size", s.contains(112, 5), s.contains(112, 6), s.contains(134, 9), s.contains(134, 10))
	}

	invCloseErr := s.close()
	readerCloseErr := r.Close()
	println("closed", invCloseErr == nil, readerCloseErr == nil)
	return scansOK && readsOK && invCloseErr == nil && readerCloseErr == nil
}
