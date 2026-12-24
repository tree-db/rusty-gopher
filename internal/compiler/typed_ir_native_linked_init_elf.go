package compiler

// Held read-only linked init-list evidence extraction, independent of
// the archive task graph and scheduler. Same immutable native artifact
// bytes must be authenticated by the future ordinary author verifier.
// No caller, compiler profile or effect authority is enabled here.

import (
	"bytes"
	"crypto/sha256"
	"debug/buildinfo"
	"debug/dwarf"
	"debug/elf"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

type typedIRNativeELFRange struct {
	Address uint64 `json:"address"`
	Offset  uint64 `json:"file_offset"`
	Size    uint64 `json:"size"`
	SHA256  string `json:"sha256"`
}

type typedIRNativeELFFunctionPC struct {
	Symbol string `json:"symbol"`
	Code   typedIRNativeELFRange `json:"code"`
}

type typedIRNativeELFTask struct {
	Symbol    string `json:"symbol"`
	Record    typedIRNativeELFRange `json:"record"`
	State     uint32 `json:"state"`
	Nfns      uint32 `json:"nfns"`
	Functions []typedIRNativeELFFunctionPC `json:"functions"`
}

type typedIRNativeELFList struct {
	Header      typedIRNativeELFRange `json:"slice_header"`
	ArraySymbol string `json:"array_symbol"`
	Array       *typedIRNativeELFRange `json:"array,omitempty"` // nil if actually empty
	DataAddress uint64 `json:"data_address"`
	Len         uint64 `json:"len"`
	Cap         uint64 `json:"cap"`
	Tasks       []typedIRNativeELFTask `json:"tasks"`
}

type typedIRNativeELFUnlistedTask struct {
	Symbol  string `json:"symbol"`
	Address uint64 `json:"address"`
	Size    uint64 `json:"size"`
}

// Only linked physical facts. An unlisted symbol is not an authenticated
// absence of a compiled archive task or an executed native effect.
type typedIRNativeELFInitEvidence struct {
	BinarySHA256   string `json:"binary_sha256"`
	BinaryBytes    int `json:"binary_bytes"`
	BuildPath      string `json:"build_path"`
	GoVersion      string `json:"go_version"`
	ModuleData     typedIRNativeELFRange `json:"first_moduledata"`
	ModuleLayout   typedIRNativeModuleLayout `json:"moduledata_dwarf_layout"`
	LastModule     typedIRNativeELFRange `json:"last_module_pointer"`
	Runtime        typedIRNativeELFList `json:"runtime_list"`
	Main           typedIRNativeELFList `json:"main_list"`
	OtherTaskSymbols []typedIRNativeELFUnlistedTask `json:"other_linked_task_symbols"`
}

type typedIRNativeELFReader struct {
	raw []byte
	f   *elf.File
	names map[string][]elf.Symbol
	tasks map[uint64][]elf.Symbol
	functions map[uint64][]elf.Symbol
}

func typedIRNativeELFDigest(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// Verify that the physical subrange is mapped by one actual file-backed
// load segment and the symbol's own allocated section, at the same offset.
// Never read from a virtual-only/BSS range or infer data from code addresses.
func (r *typedIRNativeELFReader) read(sym elf.Symbol, delta, n uint64, code bool) ([]byte, typedIRNativeELFRange, error) {
	var out typedIRNativeELFRange
	if n == 0 || delta > sym.Size || n > sym.Size-delta ||
		sym.Value > ^uint64(0)-delta || int(sym.Section) <= 0 || int(sym.Section) >= len(r.f.Sections) {
		return nil, out, fmt.Errorf("invalid linked init symbol range")
	}
	addr := sym.Value + delta
	sec := r.f.Sections[sym.Section]
	if sec.Type != elf.SHT_PROGBITS || sec.Flags&elf.SHF_ALLOC == 0 ||
		(sec.Flags&elf.SHF_EXECINSTR != 0) != code ||
		addr < sec.Addr || addr-sec.Addr > sec.Size || n > sec.Size-(addr-sec.Addr) ||
		sec.Offset > ^uint64(0)-(addr-sec.Addr) {
		return nil, out, fmt.Errorf("linked init symbol is not in its actual allocated section")
	}
	offset := sec.Offset + (addr - sec.Addr)
	if offset > uint64(len(r.raw)) || n > uint64(len(r.raw))-offset {
		return nil, out, fmt.Errorf("linked init section range outside native bytes")
	}
	mapped := 0
	for _, prog := range r.f.Progs {
		if prog.Type != elf.PT_LOAD || addr < prog.Vaddr {
			continue
		}
		d := addr - prog.Vaddr
		if d > prog.Filesz || n > prog.Filesz-d || d > prog.Memsz || n > prog.Memsz-d ||
			prog.Off > ^uint64(0)-d {
			continue
		}
		if prog.Off+d != offset || (code && prog.Flags&elf.PF_X == 0) {
			return nil, out, fmt.Errorf("linked init section and segment mapping disagree")
		}
		mapped++
	}
	if mapped != 1 {
		return nil, out, fmt.Errorf("missing or ambiguous linked file-backed init mapping")
	}
	raw := r.raw[offset : offset+n]
	out = typedIRNativeELFRange{Address: addr, Offset: offset, Size: n, SHA256: typedIRNativeELFDigest(raw)}
	return raw, out, nil
}

func (r *typedIRNativeELFReader) named(name string) (elf.Symbol, error) {
	found := r.names[name]
	if len(found) != 1 || found[0].Section == elf.SHN_UNDEF {
		return elf.Symbol{}, fmt.Errorf("missing or ambiguous native init symbol %s", name)
	}
	return found[0], nil
}

func (r *typedIRNativeELFReader) readTask(pc uint64) (typedIRNativeELFTask, error) {
	var out typedIRNativeELFTask
	found := r.tasks[pc]
	if pc == 0 || pc%8 != 0 || len(found) != 1 {
		return out, fmt.Errorf("missing or ambiguous linked init task pointer")
	}
	sym := found[0]
	buf, record, err := r.read(sym, 0, sym.Size, false)
	if err != nil {
		return out, err
	}
	if len(buf) < 8 {
		return out, fmt.Errorf("short linked init task")
	}
	state := binary.LittleEndian.Uint32(buf[0:4])
	nfns := binary.LittleEndian.Uint32(buf[4:8])
	if state != 0 || nfns == 0 || uint64(len(buf)) != 8+8*uint64(nfns) {
		return out, fmt.Errorf("different actual linked executable init task header")
	}
	out = typedIRNativeELFTask{
		Symbol: sym.Name, Record: record, State: state, Nfns: nfns,
		Functions: []typedIRNativeELFFunctionPC{},
	}
	for i := uint64(0); i < uint64(nfns); i++ {
		off := 8 + i*8
		target := binary.LittleEndian.Uint64(buf[off : off+8])
		fns := r.functions[target]
		if target == 0 || len(fns) != 1 || fns[0].Size == 0 {
			return typedIRNativeELFTask{}, fmt.Errorf("missing or ambiguous linked native init function PC")
		}
		_, code, err := r.read(fns[0], 0, fns[0].Size, true)
		if err != nil {
			return typedIRNativeELFTask{}, err
		}
		out.Functions = append(out.Functions, typedIRNativeELFFunctionPC{Symbol: fns[0].Name, Code: code})
	}
	return out, nil
}

func (r *typedIRNativeELFReader) readList(owner elf.Symbol, headerOffset uint64, arrayName string) (typedIRNativeELFList, error) {
	var out typedIRNativeELFList
	buf, header, err := r.read(owner, headerOffset, 24, false)
	if err != nil {
		return out, err
	}
	ptr := binary.LittleEndian.Uint64(buf[0:8])
	n := binary.LittleEndian.Uint64(buf[8:16])
	capacity := binary.LittleEndian.Uint64(buf[16:24])
	if n != capacity || n > uint64(len(r.raw))/8 {
		return out, fmt.Errorf("different actual native linked init slice header")
	}
	out = typedIRNativeELFList{Header: header, DataAddress: ptr, Len: n, Cap: capacity, Tasks: []typedIRNativeELFTask{}}
	arrays := r.names[arrayName]
	if len(arrays) > 1 {
		return typedIRNativeELFList{}, fmt.Errorf("ambiguous native linked init array symbol")
	}
	if n == 0 {
		// Prove the empty slice from the actual header. An associated
		// zero-length linker symbol can exist, but no bytes/tasks invented.
		if len(arrays) == 0 {
			if ptr != 0 {
				return typedIRNativeELFList{}, fmt.Errorf("unowned empty native linked init array")
			}
		} else {
			sym := arrays[0]
			if sym.Size != 0 || (ptr != 0 && ptr != sym.Value) ||
				int(sym.Section) <= 0 || int(sym.Section) >= len(r.f.Sections) {
				return typedIRNativeELFList{}, fmt.Errorf("different actual empty linked init symbol")
			}
			sec := r.f.Sections[sym.Section]
			if sec.Type != elf.SHT_PROGBITS || sec.Flags&elf.SHF_ALLOC == 0 || sec.Flags&elf.SHF_EXECINSTR != 0 ||
				sym.Value < sec.Addr || sym.Value-sec.Addr > sec.Size || (ptr != 0 && ptr%8 != 0) {
				return typedIRNativeELFList{}, fmt.Errorf("different actual empty init symbol section")
			}
			out.ArraySymbol = sym.Name
		}
		return out, nil
	}
	if ptr == 0 || ptr%8 != 0 || len(arrays) != 1 ||
		arrays[0].Value != ptr || arrays[0].Size != n*8 {
		return typedIRNativeELFList{}, fmt.Errorf("different actual linked init array identity")
	}
	sym := arrays[0]
	array, rng, err := r.read(sym, 0, sym.Size, false)
	if err != nil {
		return typedIRNativeELFList{}, err
	}
	out.ArraySymbol, out.Array = sym.Name, &rng
	seen := map[uint64]bool{}
	for i := uint64(0); i < n; i++ {
		address := binary.LittleEndian.Uint64(array[i*8 : i*8+8])
		if seen[address] {
			return typedIRNativeELFList{}, fmt.Errorf("duplicate task in one linked native init array")
		}
		seen[address] = true
		task, err := r.readTask(address)
		if err != nil {
			return typedIRNativeELFList{}, err
		}
		out.Tasks = append(out.Tasks, task)
	}
	return out, nil
}

// Physical runtime.moduledata field offsets from actual binary DWARF,
// cross-checked against the pinned linker/runtime field serialization.
// Refuse missing layout authority instead of using a guessed byte range.
type typedIRNativeModuleLayout struct {
	Size         uint64 `json:"size"`
	Inittasks    uint64 `json:"inittasks_offset"`
	Hasmain      uint64 `json:"hasmain_offset"`
	Bad          uint64 `json:"bad_offset"`
	Next         uint64 `json:"next_offset"`
	Pluginpath   uint64 `json:"pluginpath_offset"`
	Pkghashes    uint64 `json:"pkghashes_offset"`
	Modulename   uint64 `json:"modulename_offset"`
	Modulehashes uint64 `json:"modulehashes_offset"`
}

func typedIRNativeELFModuleLayout(f *elf.File) (typedIRNativeModuleLayout, error) {
	var out typedIRNativeModuleLayout
	d, err := f.DWARF()
	if err != nil {
		return out, err
	}
	reader := d.Reader()
	seen := false
	for {
		entry, err := reader.Next()
		if err != nil {
			return out, err
		}
		if entry == nil {
			break
		}
		if (entry.Tag != dwarf.TagStructType && entry.Tag != dwarf.TagTypedef) ||
			entry.Val(dwarf.AttrName) != "runtime.moduledata" {
			continue
		}
		t, err := d.Type(entry.Offset)
		if err != nil {
			return out, err
		}
		for depth := 0; depth < 8; depth++ {
			switch x := t.(type) {
			case *dwarf.TypedefType:
				t = x.Type
			case *dwarf.QualType:
				t = x.Type
			default:
				depth = 8
			}
		}
		st, ok := t.(*dwarf.StructType)
		if !ok || st.Incomplete {
			continue
		}
		if st.Size() <= 0 {
			return out, fmt.Errorf("invalid actual runtime.moduledata DWARF size")
		}
		layout := typedIRNativeModuleLayout{Size: uint64(st.Size())}
		field := func(name string, size uint64, dst *uint64) error {
			found := false
			for _, member := range st.Field {
				if member.Name != name {
					continue
				}
				if found || member.Type == nil || member.ByteOffset < 0 ||
					member.Type.Size() < 0 || uint64(member.Type.Size()) != size ||
					uint64(member.ByteOffset) > layout.Size || size > layout.Size-uint64(member.ByteOffset) {
					return fmt.Errorf("different actual runtime.moduledata field %s", name)
				}
				found = true
				*dst = uint64(member.ByteOffset)
			}
			if !found {
				return fmt.Errorf("missing actual runtime.moduledata field %s", name)
			}
			return nil
		}
		for _, check := range []struct {
			name string
			size uint64
			dst  *uint64
		}{
			{"inittasks", 24, &layout.Inittasks}, {"hasmain", 1, &layout.Hasmain},
			{"bad", 1, &layout.Bad}, {"next", 8, &layout.Next},
			{"pluginpath", 16, &layout.Pluginpath}, {"pkghashes", 24, &layout.Pkghashes},
			{"modulename", 16, &layout.Modulename}, {"modulehashes", 24, &layout.Modulehashes},
		} {
			if err := field(check.name, check.size, check.dst); err != nil {
				return out, err
			}
		}
		// From pinned symtab.go linker serialization through the init slice
		// at byte 472 and ordinary executable main flag at byte 536.
		if layout.Inittasks != 472 || layout.Hasmain != 536 || (seen && layout != out) {
			return out, fmt.Errorf("different pinned native moduledata layout")
		}
		out, seen = layout, true
	}
	if !seen {
		return out, fmt.Errorf("missing actual native runtime.moduledata DWARF layout")
	}
	return out, nil
}

// A profile corroboration only. The actual compiler distribution, command
// capture, exact selected archives/source and environment remain independent
// verifier authority, not inferred from self-reported embedded strings.
func typedIRNativeELFBuildPath(raw []byte, expectedMainPath string) (string, string, error) {
	bi, err := buildinfo.Read(bytes.NewReader(raw))
	if err != nil {
		return "", "", err
	}
	if bi.GoVersion != "go1.26.3" || bi.Path != expectedMainPath || expectedMainPath == "" {
		return "", "", fmt.Errorf("different actual linked Go version or main package")
	}
	settings := map[string]string{}
	for _, s := range bi.Settings {
		if _, found := settings[s.Key]; found || s.Key == "" {
			return "", "", fmt.Errorf("duplicate linked native build setting")
		}
		settings[s.Key] = s.Value
	}
	for _, setting := range [][2]string{
		{"GOOS", "linux"}, {"GOARCH", "amd64"}, {"GOAMD64", "v1"},
		{"CGO_ENABLED", "0"}, {"-compiler", "gc"}, {"-buildmode", "exe"},
	} {
		if settings[setting[0]] != setting[1] {
			return "", "", fmt.Errorf("different linked normal Go setting %s", setting[0])
		}
	}
	for _, key := range []string{
		"-gcflags", "-asmflags", "-ldflags", "-gccgoflags", "-pgo", "-cover",
		"-race", "-asan", "-msan", "-tags", "GOEXPERIMENT", "GOFIPS140", "DefaultGODEBUG",
	} {
		if settings[key] != "" {
			return "", "", fmt.Errorf("unsupported linked native build setting %s", key)
		}
	}
	return bi.Path, bi.GoVersion, nil
}

// Call only on the exact immutable actual native binary snapshot from the
// ordinary author verifier. No file launch, external command or toolchain
// change. Native arrays independently observed here are not derived from
// task graph scheduling and do not prove unlinked archive edge-only facts.
func typedIRInspectNativeLinkedInitELF(raw []byte, expectedMainPath string) (*typedIRNativeELFInitEvidence, error) {
	path, version, err := typedIRNativeELFBuildPath(raw, expectedMainPath)
	if err != nil {
		return nil, err
	}
	f, err := elf.NewFile(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if f.Class != elf.ELFCLASS64 || f.Data != elf.ELFDATA2LSB ||
		f.Machine != elf.EM_X86_64 || f.Type != elf.ET_EXEC {
		return nil, fmt.Errorf("different actual ordinary native ELF profile")
	}
	for _, prog := range f.Progs {
		if prog.Type == elf.PT_INTERP || prog.Type == elf.PT_DYNAMIC {
			return nil, fmt.Errorf("dynamic native init module profile unsupported")
		}
	}
	layout, err := typedIRNativeELFModuleLayout(f)
	if err != nil {
		return nil, err
	}
	syms, err := f.Symbols()
	if err != nil {
		return nil, err
	}
	r := &typedIRNativeELFReader{raw: raw, f: f, names: map[string][]elf.Symbol{},
		tasks: map[uint64][]elf.Symbol{}, functions: map[uint64][]elf.Symbol{}}
	for _, sym := range syms {
		if sym.Name == "" || sym.Section == elf.SHN_UNDEF {
			continue
		}
		r.names[sym.Name] = append(r.names[sym.Name], sym)
		if strings.HasSuffix(sym.Name, "..inittask") {
			r.tasks[sym.Value] = append(r.tasks[sym.Value], sym)
		}
		if elf.ST_TYPE(sym.Info) == elf.STT_FUNC {
			r.functions[sym.Value] = append(r.functions[sym.Value], sym)
		}
	}
	module, err := r.named("runtime.firstmoduledata")
	if err != nil || module.Size != layout.Size {
		return nil, fmt.Errorf("different actual first linked moduledata size")
	}
	moduleRaw, moduleRange, err := r.read(module, 0, module.Size, false)
	if err != nil {
		return nil, err
	}
	if moduleRaw[layout.Hasmain] != 1 || moduleRaw[layout.Bad] != 0 ||
		binary.LittleEndian.Uint64(moduleRaw[layout.Next:layout.Next+8]) != 0 {
		return nil, fmt.Errorf("different ordinary single-main linked moduledata")
	}
	zero := func(start, size uint64) bool {
		for _, value := range moduleRaw[start : start+size] {
			if value != 0 {
				return false
			}
		}
		return true
	}
	if !zero(layout.Pluginpath, 16) || !zero(layout.Pkghashes, 24) ||
		!zero(layout.Modulename, 16) || !zero(layout.Modulehashes, 24) {
		return nil, fmt.Errorf("unexpected linked plugin/shared module fields")
	}
	last, err := r.named("runtime.lastmoduledatap")
	if err != nil || last.Size != 8 {
		return nil, fmt.Errorf("missing ordinary linked lastmodule pointer")
	}
	lastRaw, lastRange, err := r.read(last, 0, 8, false)
	if err != nil {
		return nil, err
	}
	if binary.LittleEndian.Uint64(lastRaw) != module.Value {
		return nil, fmt.Errorf("different actual final linked module owner")
	}
	runtimeHeader, err := r.named("runtime.runtime_inittasks")
	if err != nil || runtimeHeader.Size != 24 {
		return nil, fmt.Errorf("missing actual linked runtime init slice")
	}
	runtimeList, err := r.readList(runtimeHeader, 0, "go:runtime.inittasks")
	if err != nil {
		return nil, err
	}
	mainList, err := r.readList(module, layout.Inittasks, "go:main.inittasks")
	if err != nil {
		return nil, err
	}
	out := &typedIRNativeELFInitEvidence{
		BinarySHA256: typedIRNativeELFDigest(raw), BinaryBytes: len(raw), BuildPath: path, GoVersion: version,
		ModuleData: moduleRange, ModuleLayout: layout, LastModule: lastRange, Runtime: runtimeList, Main: mainList,
		OtherTaskSymbols: []typedIRNativeELFUnlistedTask{},
	}
	listed := map[uint64]bool{}
	for _, list := range []typedIRNativeELFList{runtimeList, mainList} {
		for _, task := range list.Tasks {
			listed[task.Record.Address] = true
		}
	}
	// Unlisted linked task symbols are physical evidence only. No inferred
	// execution, absence of an archive task or omission grant.
	for address, aliases := range r.tasks {
		if listed[address] {
			continue
		}
		for _, sym := range aliases {
			out.OtherTaskSymbols = append(out.OtherTaskSymbols, typedIRNativeELFUnlistedTask{
				Symbol: sym.Name, Address: sym.Value, Size: sym.Size,
			})
		}
	}
	sort.Slice(out.OtherTaskSymbols, func(i, j int) bool {
		a, b := out.OtherTaskSymbols[i], out.OtherTaskSymbols[j]
		if a.Symbol != b.Symbol {
			return a.Symbol < b.Symbol
		}
		if a.Address != b.Address {
			return a.Address < b.Address
		}
		return a.Size < b.Size
	})
	return out, nil
}
