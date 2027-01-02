package compiler

// One local retained canonical File Writer consumer. No arbitrary Writer,
// callback, returned Fprintf value, archived command or other fmt operand.
import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/types"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

type typedIRRetainedFileFprintfFormat struct {
	plan   typedIRStdCallPlan
	pieces []typedIRFmtPiece
}
type typedIRRetainedFileFprintfStartup struct {
	self        *typedIRRetainedFileFprintfStartup
	transaction *preparedTypedIRStock
	exit        *typedIRProcessExitProvider
	exitSite    typedIRIndependentProcessSite
	base, full  []string
	owners      []typedIRInheritedFileSourceOwner
}
type typedIRRetainedFileFprintfProvider struct {
	self      *typedIRRetainedFileFprintfProvider
	file      *typedIRInheritedFileProvider
	source    *typedIRRetainedFileFprintfSource
	writerKey typedIRMethodID
	formats   []typedIRRetainedFileFprintfFormat
	startup   *typedIRRetainedFileFprintfStartup
}

var typedIRRetainedFileFprintfDeltaPins = []typedIRInheritedFileInventoryPin{
	{"fmt", "fmt", 5, 0, "5a2577a6105bfbf2aec2792872ee10186452cb9d07621ececa8c9428ae55c66c", "b9be30dd2bfd040c941ebdacaf5c0bb90769e206c3d549600466e711dcbb48a8"},
	{"internal/fmtsort", "fmtsort", 1, 0, "4a1f962b7e6161963e676b0926b7982fe252efef922783c166adb9c85d9a94f5", "41421a6f305e80fabc2b8b2885b29f4cfa30a0e9306cfd89e548a3e37b0c4349"},
	{"math", "math", 53, 5, "549599a9c3feb0010cbdde71e4a201aca7f8d13918c928e0a6d215bad84f3327", "329a169fa702b2e07682dc124bc8804afb54fb6aed096e0c042e77a312bc9a1b"},
	{"reflect", "reflect", 11, 1, "a77455c53c8c84b4add648fbec48cbfdff077b3da82d0da480ee3ad68e780608", "01007f0e908fc174b66fc0e0ae349d6daaebc4cb6bd1c20f33a8aeef167473c8"},
	{"strconv", "strconv", 5, 0, "bc6df6e5a13736120525da6d0eedac94fdb987d22f72bd17917411cfedb8c544", "a64dce1c4bb2db656ed95570497aa761fb405f14ec50210428f664dd3867fd8f"},
	{"unicode", "unicode", 5, 0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", "21f1373646653f34f23aea1b0cd4c9ff8c935e1d11f5dd82819a9feff41a862e"},
}

const typedIRRetainedFileFprintfBaseClosure = "cmp errors internal/abi internal/asan internal/bisect internal/bytealg internal/byteorder internal/chacha8rand internal/coverage/rtcov internal/cpu internal/filepathlite internal/goarch internal/godebug internal/godebugs internal/goexperiment internal/goos internal/msan internal/oserror internal/poll internal/profilerecord internal/race internal/reflectlite internal/runtime/atomic internal/runtime/cgroup internal/runtime/exithook internal/runtime/gc internal/runtime/gc/scan internal/runtime/maps internal/runtime/math internal/runtime/pprof/label internal/runtime/sys internal/runtime/syscall/linux internal/strconv internal/stringslite internal/sync internal/synctest internal/syscall/execenv internal/syscall/unix internal/testlog internal/trace/tracev2 internal/unsafeheader io io/fs iter math/bits os path runtime slices sync sync/atomic syscall time unicode/utf8 unsafe"
const typedIRRetainedFileFprintfFullClosure = "cmp errors fmt internal/abi internal/asan internal/bisect internal/bytealg internal/byteorder internal/chacha8rand internal/coverage/rtcov internal/cpu internal/filepathlite internal/fmtsort internal/goarch internal/godebug internal/godebugs internal/goexperiment internal/goos internal/msan internal/oserror internal/poll internal/profilerecord internal/race internal/reflectlite internal/runtime/atomic internal/runtime/cgroup internal/runtime/exithook internal/runtime/gc internal/runtime/gc/scan internal/runtime/maps internal/runtime/math internal/runtime/pprof/label internal/runtime/sys internal/runtime/syscall/linux internal/strconv internal/stringslite internal/sync internal/synctest internal/syscall/execenv internal/syscall/unix internal/testlog internal/trace/tracev2 internal/unsafeheader io io/fs iter math math/bits os path reflect runtime slices strconv sync sync/atomic syscall time unicode unicode/utf8 unsafe"

func typedIRRetainedFileFprintfStockDelta(p *IRProgram) ([]string, []string, []typedIRInheritedFileSourceOwner, error) {
	bad := func(why string) ([]string, []string, []typedIRInheritedFileSourceOwner, error) {
		return nil, nil, nil, fmt.Errorf("different actual retained Fprintf stock delta: %s", why)
	}
	if p == nil || p.StockProfile == nil {
		return bad("missing actual selection")
	}
	base, e := typedIRFlagBoundaryStockClosure(p, []string{"os", "io", "runtime"})
	if e != nil {
		return nil, nil, nil, e
	}
	full, e := typedIRFlagBoundaryStockClosure(p, []string{"os", "io", "runtime", "fmt"})
	if e != nil {
		return nil, nil, nil, e
	}
	names := func(m map[string]bool) []string {
		out := make([]string, 0, len(m))
		for x := range m {
			out = append(out, x)
		}
		sort.Strings(out)
		return out
	}
	a, z := names(base), names(full)
	if strings.Join(a, " ") != typedIRRetainedFileFprintfBaseClosure || strings.Join(z, " ") != typedIRRetainedFileFprintfFullClosure || len(p.StockPaths) != len(full) {
		return bad("different exact selected closure")
	}
	for path := range full {
		if !p.StockPaths[path] {
			return bad("missing actual closure member")
		}
	}
	root, err := filepath.EvalSymlinks(p.StockProfile.GoRoot)
	if err != nil {
		return nil, nil, nil, err
	}
	var owners []typedIRInheritedFileSourceOwner
	for _, pin := range typedIRRetainedFileFprintfDeltaPins {
		if base[pin.path] || !full[pin.path] {
			return bad("different additional stock owner")
		}
		meta, err := typedIRPrivateInitActualStockMetadata(p.StockProfile, pin.path, pin.name)
		if err != nil {
			return nil, nil, nil, err
		}
		dir, err := filepath.EvalSymlinks(meta.Dir)
		if err != nil || dir != filepath.Join(root, "src", filepath.FromSlash(pin.path)) {
			return bad("different physical source owner")
		}
		files, err := typedIRStockInventoryNames(dir, meta.GoFiles, false)
		if err != nil {
			return nil, nil, nil, err
		}
		compiled, err := typedIRStockInventoryNames(dir, p.StockProfile.compiledGoFiles[pin.path], true)
		if err != nil {
			return nil, nil, nil, err
		}
		if len(files) != pin.goCount || len(meta.SFiles) != pin.assemblyCount || !typedIRStockInventorySameSet(files, compiled) || len(meta.ImportMap) != 0 ||
			fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(meta.Imports, "\x00")))) != pin.importDigest {
			return bad("different selected/compiled source owner " + pin.path)
		}
		h := sha256.New()
		seen := map[string]bool{}
		read := func(kind, leaf string) error {
			if seen[leaf] {
				return fmt.Errorf("duplicate actual Fprintf stock member")
			}
			seen[leaf] = true
			raw, err := typedIRProcessExitReadFile(dir, leaf)
			if err != nil {
				return err
			}
			fmt.Fprintf(h, "%s\x00%s\x00%d\x00%x\n", kind, leaf, len(raw), sha256.Sum256(raw))
			return nil
		}
		for _, leaf := range files {
			if err = read("go", leaf); err != nil {
				return nil, nil, nil, err
			}
		}
		for _, leaf := range meta.SFiles {
			if err = read("asm", leaf); err != nil {
				return nil, nil, nil, err
			}
		}
		digest := fmt.Sprintf("%x", h.Sum(nil))
		if digest != pin.sourceDigest {
			return bad("different source bytes " + pin.path)
		}
		owners = append(owners, typedIRInheritedFileSourceOwner{meta: meta, dir: dir, goFiles: append([]string(nil), files...), compiled: append([]string(nil), compiled...), assembly: append([]string(nil), meta.SFiles...), sourceDigest: digest})
	}
	return a, z, owners, nil
}
func prepareTypedIRRetainedFileFprintf(r *typedIRInheritedFileProvider, source *typedIRRetainedFileFprintfSource) (*typedIRRetainedFileFprintfProvider, error) {
	if r == nil || r.q == nil || source == nil || source.q != r.q || source.source != r.source || r.flow == nil || r.flow.formatted != source ||
		!r.q.inventoryPending || r.q.stock != nil || len(r.q.standardUses) != 0 || len(r.q.fmtPieces) != 0 {
		return nil, fmt.Errorf("different actual retained Fprintf discovery owner")
	}
	if err := source.revalidate(); err != nil {
		return nil, err
	}
	ty, key, err := r.q.nativeInterfaceMethod(r.source.io, "Writer")
	if err != nil || key == 0 || !types.Identical(ty, r.source.writer) {
		return nil, fmt.Errorf("different actual Writer method identity")
	}
	r.q.demanded[key] = true // discovery only, no format / use / startup
	f := &typedIRRetainedFileFprintfProvider{file: r, source: source, writerKey: key}
	f.self = f
	return f, nil
}
func (f *typedIRRetainedFileFprintfProvider) scope(r *typedIRInheritedFileProvider) bool {
	return f != nil && f.self == f && f.file == r && r != nil && r.self == r && r.q != nil && r.source != nil && r.source.geometry != nil && r.source.geometry.source != nil && r.source.geometry.source.Type != nil && r.q.inheritedFile == r && r.formatted == f && f.source != nil &&
		f.source.q == r.q && f.source.source == r.source && f.source.archive == r.archive && r.flow != nil && r.flow.formatted == f.source && f.writerKey != 0 && r.q.demanded[f.writerKey]
}
func (f *typedIRRetainedFileFprintfProvider) actualFormat(site typedIRRetainedFileFprintfSite) (typedIRRetainedFileFprintfFormat, error) {
	if f == nil || f.file == nil || f.file.q == nil || site.source == nil || site.source.Info == nil || site.call == nil || site.frame == nil {
		return typedIRRetainedFileFprintfFormat{}, fmt.Errorf("missing actual retained Fprintf format owner")
	}
	q := f.file.q
	op := site.instruction
	if len(op.Inputs) != 3 || len(op.Results) != 0 {
		return typedIRRetainedFileFprintfFormat{}, fmt.Errorf("different exact discarded Fprintf")
	}
	plan, err := q.proveNativeFormatOperands(site.frame, op, true, op.Inputs[1:])
	if err != nil {
		return typedIRRetainedFileFprintfFormat{}, err
	}
	key := typedIRFmtSite{fn: site.frame, format: op.Inputs[1], pack: op.Inputs[2], symbol: op.Symbol}
	pieces, ok := q.fmtPieces[key]
	if plan == nil || !ok || plan.kind != typedIRStdSprintf {
		return typedIRRetainedFileFprintfFormat{}, fmt.Errorf("missing actual Fprintf format pieces")
	}
	for _, piece := range pieces {
		if piece.index < 0 {
			continue
		}
		if piece.index >= len(site.call.Args)-2 || piece.spec.flags != 0 || piece.spec.width != -1 || piece.spec.precision != -1 ||
			piece.spec.verb != 's' && piece.spec.verb != 'd' {
			return typedIRRetainedFileFprintfFormat{}, fmt.Errorf("outside exact retained Fprintf scalar format domain")
		}
		typ := site.source.Info.TypeOf(site.call.Args[piece.index+2])
		if typ == nil || piece.spec.verb == 's' && !types.Identical(types.Default(typ), types.Typ[types.String]) ||
			piece.spec.verb == 'd' && !types.Identical(types.Default(typ), types.Typ[types.Int]) {
			return typedIRRetainedFileFprintfFormat{}, fmt.Errorf("different checked Fprintf scalar constant type")
		}
	}
	var copied []typedIRFmtPiece
	if pieces != nil {
		copied = append(make([]typedIRFmtPiece, 0, len(pieces)), pieces...)
	}
	return typedIRRetainedFileFprintfFormat{*plan, copied}, nil
}
func (f *typedIRRetainedFileFprintfProvider) prepareFormats(i *typedIRInterfaceInventory) error {
	if f == nil {
		return nil
	}
	r := f.file
	if !f.scope(r) || i == nil || !i.finished || i.q != r.q || i.bindings != r.source.bindings || !r.q.inventoryPending || r.q.stock != nil || r.stock != nil ||
		len(f.formats) != 0 || f.startup != nil || len(r.q.fmtPieces) != 0 {
		return fmt.Errorf("different actual retained Fprintf final proof phase")
	}
	if err := f.source.revalidate(); err != nil {
		return err
	}
	src := r.source.geometry.source
	if src == nil || !r.q.standardUses[src.Type][r.source.os] || r.q.standardUses[src.Type][f.source.canonical] {
		return fmt.Errorf("different prior File root use or premature fmt use")
	}
	for _, site := range f.source.sites {
		format, err := f.actualFormat(site)
		if err != nil {
			return err
		}
		f.formats = append(f.formats, format)
		if err = r.q.recordStandardUse(site.frame.Package, site.instruction.Symbol); err != nil {
			return err
		}
	}
	return nil
}
func (f *typedIRRetainedFileFprintfProvider) startupProof(s *preparedTypedIRStock) (*typedIRRetainedFileFprintfStartup, error) {
	if f == nil || f.file == nil {
		return nil, fmt.Errorf("missing actual retained Fprintf startup owner")
	}
	r := f.file
	bad := func(why string) (*typedIRRetainedFileFprintfStartup, error) {
		return nil, fmt.Errorf("different actual retained File Fprintf startup: %s", why)
	}
	if !f.scope(r) || s == nil || s.owner != r.q || s.program != r.source.program || s.bindings != r.source.bindings || s.processExit == nil ||
		s.processExit.os != r.source.os || s.processExit.console != f.source.canonical || s.processExit.independent != nil ||
		s.processExit.streams != nil || s.processExit.args != nil || s.processExit.foldedArgs != nil || s.processExit.internalFlag != nil ||
		!s.processExit.exit || s.iterStartup == nil || s.iterStartup.stock != s || s.iterStartup.facts == nil || !s.iterStartup.dueFor(r.sourceOwner) ||
		!s.ioStartup.owns(s.program, r.source.io) || len(f.formats) != len(f.source.sites) {
		return bad("different mixed local File/Exit/format receipt")
	}
	p := s.program
	src := p.SourcePackage(r.sourceOwner)
	if src == nil || src != r.source.geometry.source || !r.q.standardUses[src.Type][r.source.os] || !r.q.standardUses[src.Type][r.source.io] ||
		!r.q.standardUses[src.Type][f.source.canonical] || len(r.q.standardUses) != 1 || len(r.q.standardUses[src.Type]) != 3 ||
		!s.processExit.legacySourceOwner(src) {
		return bad("different exact source use owners")
	}
	if err := f.source.revalidate(); err != nil {
		return nil, err
	}
	for j, site := range f.source.sites {
		key := typedIRFmtSite{fn: site.frame, format: site.instruction.Inputs[1], pack: site.instruction.Inputs[2], symbol: site.instruction.Symbol}
		old, ok := r.q.fmtPieces[key]
		if !ok || !reflect.DeepEqual(old, f.formats[j].pieces) {
			return bad("different actual prepared format pieces")
		}
		fresh, err := f.actualFormat(site)
		if err != nil {
			return nil, err
		}
		if !reflect.DeepEqual(fresh, f.formats[j]) {
			return bad("different actual retained format plan")
		}
	}
	if len(r.q.fmtPieces) != len(f.formats) {
		return bad("extra actual format operation")
	}
	// The actual existing direct fmt-to-os owner remains the process
	// startup owner. Rejoin the exact original Exit status producer
	// independently without fabricating a no-fmt startup receipt.
	u := s.processExit
	var sites []typedIRIndependentProcessSite
	for _, fn := range p.Functions {
		for _, block := range fn.Blocks[1:] {
			for j, op := range block.Instrs {
				if !u.matches(op.Symbol) {
					continue
				}
				if err := u.checkCall(fn, op); err != nil {
					return nil, err
				}
				site, err := u.independentSite(fn, block.ID, j, op)
				if err != nil {
					return nil, err
				}
				sites = append(sites, site)
			}
		}
	}
	if len(sites) != 1 || sites[0].source != src {
		return bad("different local os.Exit contact count")
	}
	if proof, err := authenticateTypedIRProcessExitSourceMode(s.profile, false); err != nil || proof != u.sourceProof {
		return bad("different legacy fmt-to-os startup and exit-hook receipt")
	}
	osMeta, err := typedIRPrivateInitActualStockMetadata(s.profile, "os", "os")
	if err != nil || len(osMeta.ImportMap) != 0 || !typedIRProcessExitContainsOnce(osMeta.Imports, "slices") {
		return bad("missing actual os to slices startup")
	}
	sliceMeta, err := typedIRPrivateInitActualStockMetadata(s.profile, "slices", "slices")
	if err != nil || len(sliceMeta.ImportMap) != 0 || !typedIRProcessExitContainsOnce(sliceMeta.Imports, "iter") {
		return bad("missing actual slices to iter startup")
	}
	due, err := typedIRIterDuePackages(p)
	if err != nil || !reflect.DeepEqual(due, s.iterStartup.due) {
		return bad("different actual iter due")
	}
	for _, pin := range typedIRIndependentProcessStartupPins {
		if _, err = typedIRProcessExitPinned(s.profile, pin); err != nil {
			return nil, err
		}
	}
	base, full, owners, err := typedIRRetainedFileFprintfStockDelta(p)
	if err != nil {
		return nil, err
	}
	// Exact selected source pins, literal string/int scalar format,
	// no arbitrary Writer or callbacks, no pool capacity/retention,
	// no math/reflect/scan/error stock API observation. Not universal
	// stock initializer or allocation-equivalence evidence.
	receipt := &typedIRRetainedFileFprintfStartup{transaction: s, exit: u, exitSite: sites[0], base: base, full: full, owners: owners}
	receipt.self = receipt
	return receipt, nil
}
func (f *typedIRRetainedFileFprintfProvider) sealStartup(s *preparedTypedIRStock) error {
	if f == nil || f.startup != nil {
		return fmt.Errorf("different retained Fprintf startup lifecycle")
	}
	proof, err := f.startupProof(s)
	if err != nil {
		return err
	}
	f.startup = proof
	return nil
}
func (r *typedIRRetainedFileFprintfStartup) same(now *typedIRRetainedFileFprintfStartup, s *preparedTypedIRStock) bool {
	if r == nil || now == nil || s == nil || r.self != r || now.self != now || r.transaction != s || now.transaction != s || r.exit != s.processExit || now.exit != s.processExit {
		return false
	}
	a, b := r.exitSite, now.exitSite
	return a.source == b.source && a.fn == b.fn && a.file == b.file && a.call == b.call && a.selector == b.selector && a.id == b.id && a.qualifier == b.qualifier &&
		a.block == b.block && a.index == b.index && a.statusBlock == b.statusBlock && a.statusIndex == b.statusIndex &&
		reflect.DeepEqual(a.operation, b.operation) && reflect.DeepEqual(a.statusProducer, b.statusProducer) &&
		reflect.DeepEqual(r.base, now.base) && reflect.DeepEqual(r.full, now.full) && reflect.DeepEqual(r.owners, now.owners)
}
func (f *typedIRRetainedFileFprintfProvider) revalidate(s *preparedTypedIRStock) error {
	if f == nil || f.file == nil || f.file.source == nil || f.file.q == nil || f.startup == nil || s == nil || f.file.stock != s || !s.matches(f.file.source.program, f.file.q) {
		return fmt.Errorf("different installed retained Fprintf owner")
	}
	fresh, err := f.startupProof(s)
	if err != nil {
		return err
	}
	if !f.startup.same(fresh, s) {
		return fmt.Errorf("different final retained Fprintf startup receipt")
	}
	q := f.file.q
	count := 0
	for _, d := range q.dynamic {
		if !q.boxed[d.ID] || !types.Identical(d.Go, f.file.source.pointer) {
			continue
		}
		for _, m := range d.Methods {
			if m.ID == f.writerKey {
				if m.Method != f.file.source.write.Obj() || f.file.native[m.Selection] != typedIRInheritedFileWrite {
					return fmt.Errorf("different bound actual File Writer.Write method")
				}
				count++
			}
		}
	}
	if count != 1 {
		return fmt.Errorf("missing unique bound actual File Writer.Write")
	}
	return nil
}
func (f *typedIRRetainedFileFprintfProvider) instruction(e irRustEmitter, i IRInstr) (string, bool, error) {
	if f == nil {
		return "", false, nil
	}
	r := f.file
	if !f.scope(r) || r.checkEmitter(&e) != nil || f.startup == nil {
		return "", true, fmt.Errorf("different actual retained Fprintf emitter owner")
	}
	if i.Symbol == 0 || int(i.Symbol) >= len(e.p.Symbols) || e.p.Symbols[i.Symbol].Object != f.source.origin {
		return "", false, nil
	}
	for j, site := range f.source.sites {
		if site.frame != e.fn || site.position.block != e.block || site.position.index != e.instructionIndex {
			continue
		}
		if j >= len(f.formats) || !reflect.DeepEqual(i, site.instruction) || len(i.Inputs) != 3 || len(i.Results) != 0 {
			return "", true, fmt.Errorf("different actual retained Fprintf physical emitter row")
		}
		format := f.formats[j]
		plan := format.plan
		keys := fmt.Sprintf("crate::go_interface_std::FormatKeys { error: %s, stringer: %s, formatter: %s }", irStdMethod(plan.errorMethod), irStdMethod(plan.stringer), irStdMethod(plan.formatter))
		// True ordinary Writer.Write exactly once after complete formatting.
		// Real return tuple is discarded only by the checked original call.
		return fmt.Sprintf("{ let rg_file_fmt_bytes = crate::go_fmt_scalar::render(&(%s).to_vec(),%s,%s).expect(\"checked retained File scalar Fprintf domain\"); let rg_file_fmt_slice = crate::go_memory::Slice::<u8>::literal(rg_file_fmt_bytes); let _ = (%s).bind_method::<(crate::go_memory::Slice<u8>,),(i64,crate::go_interface::InterfaceValue)>(%s).expect(\"checked retained File Writer.Write\").call((rg_file_fmt_slice,)); }", e.value(i.Inputs[2]), typedIRFmtRustPieces(format.pieces), keys, e.value(i.Inputs[0]), irStdMethod(f.writerKey)), true, nil
	}
	return "", true, fmt.Errorf("unowned actual retained Fprintf operation")
}
func (f *typedIRRetainedFileFprintfProvider) appendReceipt(e irRustEmitter, out map[string][]byte) error {
	if f == nil {
		return nil
	}
	if e.interfaces == nil || out == nil {
		return fmt.Errorf("missing actual retained Fprintf asset receipt owner")
	}
	if err := f.revalidate(e.interfaces.stock); err != nil {
		return err
	}
	type row struct {
		Frame        IRSymbolID
		Block        IRBlockID
		Instruction  int
		Writer       IRValueID
		FieldOrdinal int
		Role         string
	}
	var sites []row
	for _, x := range f.source.sites {
		role := "Stdout"
		if x.role == borrowedProcessStderr {
			role = "Stderr"
		}
		sites = append(sites, row{x.frame.Symbol, x.position.block, x.position.index, x.value, x.ordinal, role})
	}
	owners := map[string]string{}
	for _, owner := range f.startup.owners {
		owners[owner.meta.ImportPath] = owner.sourceDigest
	}
	schema := "go2rust-retained-file-fprintf-local/v1"
	scope := "prepared exact local retained File Writer, discarded literal scalar Fprintf only; no archive, arbitrary Writer, callbacks or returned result"
	startup := "existing canonical fmt-to-os processExit edge, exact scalar stock closure, independent iter then os File roots before sole local source"
	if f.file.archive != nil {
		schema = "go2rust-retained-file-fprintf-archive-neutral/v1"
		scope = "prepared exact locked ordinary archive entry retained File Writer, selected scalar-only donors, independently rejoined discarded literal scalar Fprintf; no arbitrary Writer, donor stream transfer, callbacks or returned result"
		startup = "existing canonical fmt-to-os processExit edge, exact scalar stock closure, iter and os File actions at authenticated native archive ranks; final archive action trace independently required"
	}
	data, err := json.Marshal(struct {
		Schema, Scope, Startup string
		WriterKey              typedIRMethodID
		Sites                  []row
		AdditionalStock        map[string]string
	}{
		schema, scope, startup, f.writerKey, sites, owners})
	if err != nil {
		return err
	}
	path := "go2rust-stock-retained-file-fprintf.json"
	if _, ok := out[path]; ok {
		return fmt.Errorf("duplicate retained Fprintf receipt")
	}
	out[path] = append(data, '\n')
	return nil
}
