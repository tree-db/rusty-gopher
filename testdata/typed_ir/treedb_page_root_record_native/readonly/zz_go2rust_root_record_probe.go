// This is an authored observer for the exact frozen ordinary index
// fixture. It is added as a separate file in a disposable copy of the
// original readonly package so the original private decoder is called,
// not reimplemented. It does not open a DB or select a root.
package readonly

import (
	"treedb.dev/engine/page"
	"treedb.dev/internal/pager"
)

// ProbeDurableRootRecords observes the two durable record candidates
// represented by the actual original Meta pages. Both outcomes remain
// separate; this is not selectRoot or validateRootClosure.
func ProbeDurableRootRecords(indexPath string) bool {
	p, err := pager.OpenReadOnly(indexPath, defaultChunkSize)
	if err != nil {
		println("root_record_open_error", err.Error())
		return false
	}
	// Explicit read-only checksum verification, in addition to the
	// original durable-record decoder's independent checks.
	p.SetVerifyOnRead(true)
	physicalPageCount := p.PageCount()
	println("root_record_pages", physicalPageCount)

	decoded, accepted := 0, 0
	for slot := uint64(0); slot < 2; slot++ {
		img, err := p.Get(slot)
		if err != nil {
			println("meta_failure", slot, "get", err.Error())
			continue
		}
		if len(img) != page.PageSize {
			println("meta_failure", slot, "size")
			continue
		}
		if !page.VerifyChecksumNonMutating(img) {
			println("meta_failure", slot, "checksum")
			continue
		}
		header := page.DecodeHeader(img)
		if header.PageID != slot || page.PageType(header.Flags) != page.PageTypeMeta || header.Count != 0 {
			println("meta_failure", slot, "header")
			continue
		}
		meta, err := page.DecodeDurableMetaV1(img[page.PageHeaderSize:])
		if err != nil {
			// The prior independent native observation of this frozen
			// fixture authenticated both slots as durable MetaV1.
			// Do not silently substitute another format or candidate.
			println("meta_failure", slot, "decode", err.Error())
			continue
		}
		decoded++
		println("meta", slot, true, meta.CommitSeq, meta.DurableSeq, meta.RootRecordPageID)

		// The actual original private decoder owns all record checksum,
		// format, canonical digest, projection and bounds decisions.
		rec, err := loadDurableRootRecordV1(p, meta, physicalPageCount)
		println("record", slot, meta.RootRecordPageID, err == nil)
		if err != nil {
			println("record_error", slot, err.Error())
			continue
		}
		accepted++
		println("candidate", slot, rec.commitSeq, rec.userRootPageID,
			rec.systemRootPageID, rec.totalPages, rec.storeID,
			rec.manifestFirstPage, rec.manifestByteLen, rec.manifestEntries,
			rec.manifestPages, rec.dirRootPageID, rec.dirPhysicalCount,
			rec.dirLogicalCount)
		for index, value := range rec.manifestDigest {
			println("manifest_digest", slot, index, value)
		}
	}

	// The observer has no other live pager user. Close exactly once
	// after observing both independent candidates, even when one failed.
	closeErr := p.Close()
	closed := closeErr == nil
	if closeErr != nil {
		println("root_record_close_error", closeErr.Error())
	}
	println("root_record_summary", decoded, accepted, closed)
	return physicalPageCount >= 2 && decoded == 2 && accepted > 0 && closed
}
