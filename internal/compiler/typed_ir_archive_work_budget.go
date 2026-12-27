package compiler

import (
	"bytes"
	"fmt"
	"io"
	"time"
)

// The zero value is the existing ordinary eight-module profile. A larger
// profile is an explicit selected-source diagnostic request, not a provider,
// manual, native, resource, or dependency-identity grant.
type typedIRArchiveModuleLimit int

const (
	typedIRArchiveDefaultModuleLimit = 8
	typedIRArchiveDefaultOwnerPackageLimit = 16
	typedIRArchiveExpandedOwnerPackageLimit = 40
	typedIRArchiveExpandedPackageLimit = 192
)

func (l typedIRArchiveModuleLimit) effective() (int, error) {
	switch l {
	case 0:
		return typedIRArchiveDefaultModuleLimit, nil
	case 24, 32:
		return int(l), nil
	default:
		return 0, fmt.Errorf("archive source module limit must be explicitly 24 or 32")
	}
}

// Expanded package-count metadata is a distinct bounded selection profile,
// not a resource grant. Actual source/archive work remains metered by the
// same original eight-module aggregate ceilings below.
func (l typedIRArchiveModuleLimit) ownerPackageLimit() int {
	if l==0{return typedIRArchiveDefaultOwnerPackageLimit}
	return typedIRArchiveExpandedOwnerPackageLimit
}
func (l typedIRArchiveModuleLimit) permitsOwnerPackages(n int) bool {
	if _,err:=l.effective();err!=nil{return false}
	return n>=1&&n<=l.ownerPackageLimit()
}
func (l typedIRArchiveModuleLimit) permitsExternalPackages(n int) bool {
	if _,err:=l.effective();err!=nil{return false}
	// The original default aggregate is already implied by the exact
	// eight-module and sixteen-package owner bounds.
	if l==0{return n>=1&&n<=typedIRArchiveDefaultModuleLimit*typedIRArchiveDefaultOwnerPackageLimit}
	return n>=1&&n<=typedIRArchiveExpandedPackageLimit
}

// An expanded transaction retains the original eight-module actual work
// ceilings and every per-module cap. Only the serial nonretained fixed
// EOCD allowance follows the independently bounded explicit module count;
// actual ReaderAt work remains separately capped at the original ceiling.
// Failed attempts spend the same budget: no refund, reset, or transfer
// between categories. The ordinary default path has no new accounting.
type typedIRArchiveWorkBudget struct {
	compressed, compressedReads, uncompressed, members, central, tail, paths, retained int64
	extractedBytes, extractedPaths, sumBytes, manifestBytes, parserOutput int64
	parserRemaining time.Duration
}

func newTypedIRArchiveWorkBudget(l typedIRArchiveModuleLimit) *typedIRArchiveWorkBudget {
	if l == 0 {
		return nil
	}
	return &typedIRArchiveWorkBudget{
		compressed: 8 * typedIRArchiveZipMax,
		compressedReads: 8 * typedIRArchiveZipMax,
		uncompressed: 8 * typedIRArchiveZipMax,
		members: 8 * typedIRArchiveMemberMax,
		central: 8 * typedIRArchiveDirectoryBytesMax,
		// The fixed, serial EOCD preflight may run once for each explicitly
		// selected archive. Actual compressed read work remains separately
		// bounded by the original eight-module ReaderAt budget.
		tail: int64(l) * typedIRArchiveZIPTailMax,
		paths: 8 * typedIRArchiveDirectoryNodesMax,
		retained: typedIRArchiveSelectedBytesMax,
		extractedBytes: 8 * typedIRArchiveZipMax,
		extractedPaths: 8 * typedIRArchiveDirectoryNodesMax,
		sumBytes: 8 * 2 * (1 << 20),
		manifestBytes: 8 * typedIRArchiveGoModMax,
		parserOutput: 8 * (256<<10),
		parserRemaining: 8 * 10 * time.Second,
	}
}

func (b *typedIRArchiveWorkBudget) spend(kind string, n int64) error {
	if b == nil {
		return nil
	}
	var left *int64
	switch kind {
	case "compressed ZIP bytes":
		left = &b.compressed
	case "compressed ZIP read bytes":
		left = &b.compressedReads
	case "uncompressed ZIP bytes":
		left = &b.uncompressed
	case "ZIP members":
		left = &b.members
	case "ZIP central directory bytes":
		left = &b.central
	case "ZIP end record bytes":
		left = &b.tail
	case "ZIP path work":
		left = &b.paths
	case "selected retained Go bytes":
		left = &b.retained
	case "extracted member bytes":
		left = &b.extractedBytes
	case "extracted path work":
		left = &b.extractedPaths
	case "pinned checksum input bytes":
		left = &b.sumBytes
	case "cached module manifest bytes":
		left = &b.manifestBytes
	case "donor parser output bytes":
		left = &b.parserOutput
	default:
		return fmt.Errorf("invalid expanded archive work budget category")
	}
	if n < 0 || n > *left {
		return fmt.Errorf("expanded archive aggregate %s budget exceeded (requested=%d; remaining=%d)", kind,n,*left)
	}
	*left -= n
	return nil
}

func (b *typedIRArchiveWorkBudget) parserTimeout() time.Duration {
	if b == nil || b.parserRemaining > 10*time.Second {
		return 10*time.Second
	}
	return b.parserRemaining
}

func (b *typedIRArchiveWorkBudget) parserSpend(n time.Duration) {
	if b == nil {
		return
	}
	if n < 0 || n >= b.parserRemaining {
		b.parserRemaining = 0
	} else {
		b.parserRemaining -= n
	}
}

// The pinned donor parser's expanded-profile stdout is bounded before each
// buffered write, including aggregate output across failed parser attempts.
type typedIRArchiveParserOutput struct {
	work *typedIRArchiveWorkBudget
	body bytes.Buffer
	failure error
}
func (o *typedIRArchiveParserOutput) Write(p []byte) (int,error) {
	if o.failure!=nil{return 0,o.failure}
	if len(p)>(256<<10)-o.body.Len(){o.failure=fmt.Errorf("archived donor parser output exceeds per-module bound");return 0,o.failure}
	if err:=o.work.spend("donor parser output bytes",int64(len(p)));err!=nil{o.failure=err;return 0,err}
	return o.body.Write(p)
}

// Account every actual compressed-reader request, including metadata probes
// and repeated member reads. Reserve before the underlying call; no credit
// is returned for partial reads, EOF, or later validation failure.
type typedIRArchiveReadMeter struct {
	reader io.ReaderAt
	work *typedIRArchiveWorkBudget
	failure error
}
func (m *typedIRArchiveReadMeter) ReadAt(dst []byte,off int64)(int,error){
	if m.failure!=nil{return 0,m.failure}
	if err:=m.work.spend("compressed ZIP read bytes",int64(len(dst)));err!=nil{m.failure=err;return 0,err}
	return m.reader.ReadAt(dst,off)
}
