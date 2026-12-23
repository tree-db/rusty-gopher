package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Keep the eager dependency check distinct from function availability.
// The exact Linux/amd64 stock math package has only private literal tables
// and one mode observation: useFMA = cpu.X86.HasAVX && cpu.X86.HasFMA.
// The pinned Exp bootstrap consumes that observation in its first slot.
// Each actual caller still needs a verified owner of the operation it uses.
type preparedNativeCommandMathEager struct {
	compiler *Compiler
	exp      *preparedNativeCommandExpSource
}

type nativeCommandMathStockRow struct {
	path, goFiles, assembly, imports, digest string
}

// Exact selected Go 1.26.3 Linux/amd64 v1 files, from the real Go package
// graph. The inventory includes assembly and the compiler-only unsafe leaf.
// Digest rows are filename, byte length, SHA-256, each separated by a space.
var nativeCommandMathEagerRows = []nativeCommandMathStockRow{
	{path: "math", goFiles: "abs.go acosh.go asin.go asinh.go atan.go atan2.go atanh.go bits.go cbrt.go const.go copysign.go dim.go dim_asm.go erf.go erfinv.go exp.go exp2_noasm.go exp_amd64.go exp_asm.go expm1.go floor.go floor_asm.go fma.go frexp.go gamma.go hypot.go hypot_asm.go j0.go j1.go jn.go ldexp.go lgamma.go log.go log10.go log1p.go log_asm.go logb.go mod.go modf.go nextafter.go pow.go pow10.go remainder.go signbit.go sin.go sincos.go sinh.go sqrt.go stubs.go tan.go tanh.go trig_reduce.go unsafe.go",
		assembly: "dim_amd64.s exp_amd64.s floor_amd64.s hypot_amd64.s log_amd64.s", imports: "internal/cpu math/bits unsafe", digest: "771c6f274c9d07f9b4a716e1d17f9dec4ee397b2e91fb733b43d165bf40d2e51"},
	{path: "math/bits", goFiles: "bits.go bits_errors.go bits_tables.go",
		assembly: "", imports: "unsafe", digest: "a17176048d9dc6f93a6f9abb83d0ac307dec043539258350ca207d2fbab42eae"},
	{path: "internal/cpu", goFiles: "cpu.go cpu_x86.go cpu_x86_other.go datacache_x86.go",
		assembly: "cpu.s cpu_x86.s", imports: "unsafe", digest: "45d57121260da2270366ace168158f51bb53e46664a8170a374b5a7c8b755e6f"},
	{path: "unsafe", goFiles: "unsafe.go",
		assembly: "", imports: "", digest: "b6ae59d4161bf7f6402459753fd0fcfef030ed05cf7b213cc580a510d25e8d53"},
}

func (c *Compiler) prepareNativeCommandMathEager(exp *preparedNativeCommandExpSource) *preparedNativeCommandMathEager {
	if c == nil || c.externalSource == nil || c.externalSource.whole == nil ||
		!exp.compatible(c) || !exp.origin.matches(c) || c.externalSource.goroot != c.heapGoRoot {
		return nil
	}
	for _, pin := range nativeCommandMathEagerRows {
		row := c.externalSource.rows[pin.path]
		dir := filepath.Join(c.heapGoRoot, "src", filepath.FromSlash(pin.path))
		if !nativeCommandMathStockSelection(pin, row, dir) ||
			nativeCommandMathStockDigest(row) != pin.digest {
			return nil
		}
	}
	return &preparedNativeCommandMathEager{compiler: c, exp: exp}
}

func nativeCommandMathStockSelection(pin nativeCommandMathStockRow, row GoPackage, dir string) bool {
	return row.ImportPath == pin.path && row.Name == filepath.Base(pin.path) && row.Dir == dir &&
		row.Standard && row.Goroot && row.DepOnly &&
		row.ForTest == "" && row.Module == nil && len(row.ImportMap) == 0 &&
		len(row.CgoFiles)+len(row.CFiles)+len(row.CXXFiles)+len(row.MFiles)+len(row.HFiles)+
			len(row.FFiles)+len(row.SwigFiles)+len(row.SwigCXXFiles)+len(row.SysoFiles)+
			len(row.EmbedFiles)+len(row.EmbedPatterns) == 0 &&
		strings.Join(row.GoFiles, " ") == pin.goFiles && strings.Join(row.SFiles, " ") == pin.assembly &&
		strings.Join(row.Imports, " ") == pin.imports
}

func nativeCommandMathStockDigest(row GoPackage) string {
	const last = 64 << 10
	inventory := sha256.New()
	for _, name := range append(slices.Clone(row.GoFiles), row.SFiles...) {
		if name != filepath.Base(name) || name == "." || strings.ContainsAny(name, " \\\\:\t\n") {
			return ""
		}
		path := filepath.Join(row.Dir, name)
		before, err := os.Lstat(path)
		physical, linkErr := filepath.EvalSymlinks(path)
		if err != nil || linkErr != nil || physical != path || !before.Mode().IsRegular() || before.Size() > last {
			return ""
		}
		file, err := os.Open(path)
		if err != nil {
			return ""
		}
		at, statErr := file.Stat()
		if statErr != nil || !os.SameFile(before, at) || at.Size() != before.Size() || !at.Mode().IsRegular() {
			file.Close()
			return ""
		}
		raw, readErr := io.ReadAll(io.LimitReader(file, last+1))
		post, postErr := file.Stat()
		closeErr := file.Close()
		if readErr != nil || postErr != nil || closeErr != nil || int64(len(raw)) != before.Size() ||
			!os.SameFile(at, post) || at.Size() != post.Size() || !at.ModTime().Equal(post.ModTime()) {
			return ""
		}
		sum := sha256.Sum256(raw)
		fmt.Fprintf(inventory, "%s %d %s\n", name, len(raw), hex.EncodeToString(sum[:]))
	}
	return hex.EncodeToString(inventory.Sum(nil))
}

func (q *preparedNativeCommandMathEager) beforeInit(c *Compiler, order []*Package) bool {
	return q != nil && c != nil && q.compiler == c && q.exp.compatible(c) &&
		q.exp.origin.matches(c) && slices.Equal(order, q.exp.origin.order)
}

func (q *preparedNativeCommandMathEager) matchesPlan(c *Compiler, init *closedPackageInitPlan,
	exp *preparedNativeCommandExp,
) bool {
	return q != nil && c != nil && q.compiler == c && q.exp.compatible(c) &&
		exp != nil && exp.compiler == c && exp.source == q.exp && exp.stock == q.exp.stock &&
		exp.early != nil && exp.early.origin == q.exp.origin && exp.early.init == init &&
		slices.Equal(exp.early.order, q.exp.origin.order) &&
		nativeEarlyCPUStartupOrder(c, init, exp.early.entry, exp.early.order)
}
