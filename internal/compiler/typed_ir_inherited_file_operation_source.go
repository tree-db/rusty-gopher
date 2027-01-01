package compiler

// Non-granting selected SDK operation-source receipt for the actual
// inherited process-file candidate. This records the full seven native
// source owners observed in the retained original CLI's dependency graph;
// it does not authorize startup, poll registration, I/O or a runtime type.
import (
	"crypto/sha256"
	"fmt"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
)

type typedIRInheritedFileInventoryPin struct {
	path, name                 string
	goCount, assemblyCount     int
	importDigest, sourceDigest string
}

var typedIRInheritedFileInventoryPins = []typedIRInheritedFileInventoryPin{
	{"internal/poll", "poll", 24, 0, "fccb95d3855420e404be8ca50e63b67c73a2267e191b24839d31225d4df2abc6", "2847e3b357889fdfb774d56ef3685b092539d37bf7025de637a77d91effc8863"},
	{"internal/syscall/unix", "unix", 26, 0, "d82d5d921e3c3fa77a4e0ec0f3ebf6d8844abf75f223ec8880d76b0080e23b77", "4dc57037f99bc77791f99b1300549b706da87edd22b95d12d3d92756fe6da4d4"},
	{"io", "io", 3, 0, "1d0dbf97905048aeb811901eb4c7d2ba68ca81f637299b8e77550b47a8f018ad", "08a73e3fbe3ec527c6fa909c4cb0c6b031c6152689cc7e90c2e6f0bb316bbb13"},
	{"io/fs", "fs", 9, 0, "f7ecce9e7c5be0751e438bf4af7336cddb550371b4896c3bb5cec69684a6b8fa", "1e97ad1156c0b358ea1ed0e2f94fb84af77650c4453303abec6c0a3aa6c0e23a"},
	{"os", "os", 45, 0, "4d51ad329a2eaba09a84f807cb82a14eb5006cfbe759685e8495e745682e6a5f", "3fa6dfb5fd125b4c84a14dcea965e00f68aa96ec956a545e995d3fefb238be53"},
	{"runtime", "runtime", 187, 11, "608b9d507b0abbc5765758584453a7738f83e150816541751926220e73f85422", "5c6e6b44ee386c4a8f97901bb6cfe6273fc68bc68f1b2d26ce97582612b53b24"},
	{"syscall", "syscall", 27, 1, "8e583c28bac4b8711eaae95cff9070b21be711b6a66f30a17e60deccd5068a66", "9626a0ca4062808816c3422ac39e72787ebdd13d4e26198d4d06f2bca9c81946"},
}

type typedIRInheritedFileSourceOwner struct {
	meta                        GoPackage
	dir                         string
	goFiles, compiled, assembly []string
	sourceDigest                string
}
type typedIRInheritedFileSourceReceipt struct {
	program        *IRProgram
	bindings       *typedIRInstanceBindings
	archive        *typedIROrdinaryArchivedSource
	geometry       *typedIRInheritedCarrierProof
	profile        *typedIRStockProfile
	os, io         *types.Package
	file           *types.TypeName
	pointer        types.Type
	read, write    *types.Selection
	reader, writer types.Type
	owners         []typedIRInheritedFileSourceOwner
}

func typedIRInheritedFileActualMethodSet(pointer types.Type, dep *types.Package, name string) (*types.Selection, error) {
	set := types.NewMethodSet(pointer)
	selected := set.Lookup(dep, name)
	if selected == nil || selected.Kind() != types.MethodVal || selected.Recv() == nil || !types.Identical(selected.Recv(), pointer) || len(selected.Index()) != 1 {
		return nil, fmt.Errorf("different canonical inherited file %s selection", name)
	}
	f, _ := selected.Obj().(*types.Func)
	if f == nil || f.Pkg() != dep || f.Name() != name || f.Origin() != f {
		return nil, fmt.Errorf("different canonical inherited file %s declaration", name)
	}
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), pointer) ||
		!irStdSignature(typedIRSignatureWithoutReceiver(selected.Type()), false, []types.Type{types.NewSlice(types.Typ[types.Byte])}, []types.Type{types.Typ[types.Int], types.Universe.Lookup("error").Type()}) {
		return nil, fmt.Errorf("different canonical inherited file %s ABI", name)
	}
	return selected, nil
}
func authenticateTypedIRInheritedFileSource(p *IRProgram, b *typedIRInstanceBindings, g *typedIRInheritedCarrierProof) (*typedIRInheritedFileSourceReceipt, error) {
	bad := func(why string) (*typedIRInheritedFileSourceReceipt, error) {
		return nil, fmt.Errorf("unproved inherited File operation-source owner: %s", why)
	}
	if p == nil || b == nil || g == nil || g.program != p || g.bindings != b || g.archive != p.archiveSource || b.Program != p ||
		p.StockProfile == nil || len(g.roles) != 3 || !typedIRProcessExitOrdinary(p) {
		return bad("different actual checked carrier/source graph")
	}
	if err := g.revalidate(); err != nil {
		return nil, err
	}
	profile := p.StockProfile
	if profile.GoVersion != "go1.26.3" || profile.GoOS != "linux" || profile.GoArch != "amd64" || profile.GoAMD64 != "v1" ||
		profile.GoFlags != "" || profile.GoExperiment != "" {
		return bad("different pinned default Linux amd64 profile")
	}
	for _, name := range []string{"testing", "internal/coverage/cfile", "runtime/cgo", "runtime/race", "runtime/asan", "runtime/msan", "os/signal"} {
		if _, ok := profile.packages[name]; ok {
			return bad("different selected process signal/instrumentation owner " + name)
		}
	}
	if err := authenticateTypedIRProcessStreamDescriptorBindings(profile); err != nil {
		return nil, err
	}
	r := &typedIRInheritedFileSourceReceipt{program: p, bindings: b, geometry: g, archive: p.archiveSource, profile: profile}
	root, err := filepath.EvalSymlinks(profile.GoRoot)
	if err != nil {
		return nil, err
	}
	for _, pin := range typedIRInheritedFileInventoryPins {
		meta, err := typedIRPrivateInitActualStockMetadata(profile, pin.path, pin.name)
		if err != nil {
			return nil, err
		}
		dir, err := filepath.EvalSymlinks(meta.Dir)
		if err != nil || dir != filepath.Join(root, "src", filepath.FromSlash(pin.path)) {
			return bad("different actual selected owner directory " + pin.path)
		}
		goFiles, err := typedIRStockInventoryNames(dir, meta.GoFiles, false)
		if err != nil {
			return nil, err
		}
		compiled, err := typedIRStockInventoryNames(dir, profile.compiledGoFiles[pin.path], true)
		if err != nil {
			return nil, err
		}
		if len(goFiles) != pin.goCount || len(meta.SFiles) != pin.assemblyCount || !typedIRStockInventorySameSet(goFiles, compiled) ||
			len(meta.ImportMap) != 0 || fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(meta.Imports, "\x00")))) != pin.importDigest {
			return bad("different actual selected/compiled owner inventory " + pin.path)
		}
		hash := sha256.New()
		seen := map[string]bool{}
		read := func(kind, leaf string) error {
			if seen[leaf] {
				return fmt.Errorf("duplicate actual selected inherited File source member")
			}
			seen[leaf] = true
			raw, err := typedIRProcessExitReadFile(dir, leaf)
			if err != nil {
				return err
			}
			fmt.Fprintf(hash, "%s\x00%s\x00%d\x00%x\n", kind, leaf, len(raw), sha256.Sum256(raw))
			return nil
		}
		for _, leaf := range goFiles {
			if err = read("go", leaf); err != nil {
				return nil, err
			}
		}
		for _, leaf := range meta.SFiles {
			if err = read("asm", leaf); err != nil {
				return nil, err
			}
		}
		digest := fmt.Sprintf("%x", hash.Sum(nil))
		if digest != pin.sourceDigest {
			return bad("different actual selected owner bytes " + pin.path)
		}
		r.owners = append(r.owners, typedIRInheritedFileSourceOwner{meta: meta, dir: dir, goFiles: append([]string(nil), goFiles...), compiled: append([]string(nil), compiled...), assembly: append([]string(nil), meta.SFiles...), sourceDigest: digest})
	}
	for _, role := range g.roles {
		if role.variable == nil || role.field == nil || role.variable.Pkg() == nil || role.variable.Pkg().Path() != "os" || !role.variable.Pkg().Complete() || !p.StockPaths["os"] {
			return bad("different actual checked os stream owner")
		}
		if r.os == nil {
			r.os = role.variable.Pkg()
		}
		if r.os != role.variable.Pkg() || r.os.Scope().Lookup(role.variable.Name()) != role.variable {
			return bad("different canonical os stream package object")
		}
		n, ok := types.Unalias(role.field.Type()).(*types.Named)
		if !ok || n.Obj() == nil || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != "io" {
			return bad("different canonical io carrier interface")
		}
		if r.io == nil {
			r.io = n.Obj().Pkg()
		}
		if r.io != n.Obj().Pkg() {
			return bad("different canonical io package object")
		}
		if role.role == borrowedProcessStdin {
			if r.reader != nil || !typedIRInheritedCarrierCanonicalIO(p, g.source, role.field.Type(), "Reader") {
				return bad("different canonical io.Reader")
			}
			r.reader = role.field.Type()
		} else {
			if r.writer != nil && !types.Identical(r.writer, role.field.Type()) || !typedIRInheritedCarrierCanonicalIO(p, g.source, role.field.Type(), "Writer") {
				return bad("different canonical io.Writer")
			}
			r.writer = role.field.Type()
		}
	}
	if r.os == nil || r.io == nil || r.reader == nil || r.writer == nil {
		return bad("missing actual canonical stream/interface package")
	}
	r.file, _ = r.os.Scope().Lookup("File").(*types.TypeName)
	if r.file == nil || r.file.Pkg() != r.os || r.file.IsAlias() {
		return bad("different canonical os.File")
	}
	n, ok := types.Unalias(r.file.Type()).(*types.Named)
	if !ok || n.Obj() != r.file {
		return bad("different checked os.File nominal type")
	}
	r.pointer = types.NewPointer(n)
	for _, role := range g.roles {
		if !types.Identical(role.variable.Type(), r.pointer) {
			return bad("different original checked inherited File pointer")
		}
	}
	if !types.AssignableTo(r.pointer, r.reader) || !types.AssignableTo(r.pointer, r.writer) {
		return bad("different canonical os.File Reader/Writer assignment")
	}
	if r.read, err = typedIRInheritedFileActualMethodSet(r.pointer, r.os, "Read"); err != nil {
		return nil, err
	}
	if r.write, err = typedIRInheritedFileActualMethodSet(r.pointer, r.os, "Write"); err != nil {
		return nil, err
	}
	if err = p.checkSourceSnapshot(); err != nil {
		return nil, err
	}
	return r, nil
}

// This verifies the same independently captured selected source and
// concrete method identities at the next actual graph boundary. The
// go/types method set may allocate new Selection objects; compare actual
// origin, signature, receiver path and package, not selection pointer.
func (r *typedIRInheritedFileSourceReceipt) revalidate() error {
	if r == nil || r.program == nil || r.bindings == nil || r.geometry == nil {
		return fmt.Errorf("missing actual inherited File operation-source receipt")
	}
	now, err := authenticateTypedIRInheritedFileSource(r.program, r.bindings, r.geometry)
	if err != nil {
		return err
	}
	sameSelection := func(a, b *types.Selection) bool {
		return a != nil && b != nil && a.Obj() == b.Obj() && a.Kind() == b.Kind() && a.Indirect() == b.Indirect() &&
			types.Identical(a.Recv(), b.Recv()) && types.Identical(a.Type(), b.Type()) && slices.Equal(a.Index(), b.Index())
	}
	if now.archive != r.archive || now.profile != r.profile || now.os != r.os || now.io != r.io || now.file != r.file ||
		!typedIRMethodSiteIdentical(now.pointer, r.pointer) || !typedIRMethodSiteIdentical(now.reader, r.reader) || !typedIRMethodSiteIdentical(now.writer, r.writer) ||
		!sameSelection(now.read, r.read) || !sameSelection(now.write, r.write) || len(now.owners) != len(r.owners) {
		return fmt.Errorf("different actual inherited File source/checked operation receipt")
	}
	for i, a := range r.owners {
		b := now.owners[i]
		if a.meta.ImportPath != b.meta.ImportPath || a.meta.Name != b.meta.Name || a.dir != b.dir || a.sourceDigest != b.sourceDigest ||
			!slices.Equal(a.goFiles, b.goFiles) || !slices.Equal(a.compiled, b.compiled) || !slices.Equal(a.assembly, b.assembly) {
			return fmt.Errorf("different actual inherited File source owner %s", a.meta.ImportPath)
		}
	}
	return nil
}
