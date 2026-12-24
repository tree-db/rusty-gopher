// This separate authored observer calls the original private root-record
// and root-page validators in a disposable copy of the original readonly
// package. It does not select a root, open a DB, or inspect a manifest.
package readonly

import (
	"treedb.dev/engine/page"
	"treedb.dev/internal/pager"
)

func probeBTreeRootPage(p *pager.Pager, slot uint64, role string, rootPageID, pageLimit uint64) bool {
	err := validateBTreeRootPage(p, rootPageID, pageLimit)
	println("root_page_check", slot, role, rootPageID, pageLimit, err == nil)
	if err != nil {
		println("root_page_error", slot, role, err.Error())
	}
	return err == nil
}

// ProbeBTreeRootPages checks each actual durable candidate's user and
// nonzero system B-tree root independently, including a shared root
// reached under two candidate page limits.
func ProbeBTreeRootPages(indexPath string) bool {
	p, err := pager.OpenReadOnly(indexPath, defaultChunkSize)
	if err != nil {
		println("root_page_open_error", err.Error())
		return false
	}
	p.SetVerifyOnRead(true)
	physicalPageCount := p.PageCount()
	println("root_page_pages", physicalPageCount)

	decoded, records, checks, valid := 0, 0, 0, 0
	limitsOK := true
	for slot := uint64(0); slot < 2; slot++ {
		img, err := p.Get(slot)
		if err != nil {
			println("root_page_meta_failure", slot, "get", err.Error())
			continue
		}
		if len(img) != page.PageSize {
			println("root_page_meta_failure", slot, "size")
			continue
		}
		if !page.VerifyChecksumNonMutating(img) {
			println("root_page_meta_failure", slot, "checksum")
			continue
		}
		header := page.DecodeHeader(img)
		if header.PageID != slot || page.PageType(header.Flags) != page.PageTypeMeta || header.Count != 0 {
			println("root_page_meta_failure", slot, "header")
			continue
		}
		meta, err := page.DecodeDurableMetaV1(img[page.PageHeaderSize:])
		if err != nil {
			println("root_page_meta_failure", slot, "decode", err.Error())
			continue
		}
		decoded++
		println("root_page_meta", slot, meta.CommitSeq, meta.DurableSeq, meta.RootRecordPageID)

		rec, err := loadDurableRootRecordV1(p, meta, physicalPageCount)
		println("root_page_record", slot, meta.RootRecordPageID, err == nil)
		if err != nil {
			println("root_page_record_error", slot, err.Error())
			continue
		}
		records++
		limit := rec.totalPages
		if limit == 0 {
			limit = physicalPageCount
		}
		println("root_page_candidate", slot, rec.commitSeq, rec.userRootPageID, rec.systemRootPageID, rec.totalPages, limit)
		if limit < 2 || limit > physicalPageCount {
			limitsOK = false
			println("root_page_limit_invalid", slot, limit)
			continue
		}
		checks++
		if probeBTreeRootPage(p, slot, "user", rec.userRootPageID, limit) {
			valid++
		}
		if rec.systemRootPageID != 0 {
			checks++
			if probeBTreeRootPage(p, slot, "system", rec.systemRootPageID, limit) {
				valid++
			}
		}
	}

	closeErr := p.Close()
	closed := closeErr == nil
	if closeErr != nil {
		println("root_page_close_error", closeErr.Error())
	}
	println("root_page_summary", decoded, records, checks, valid, closed)
	return physicalPageCount >= 2 && decoded == 2 && records == 2 && limitsOK && checks >= 2 && valid == checks && closed
}
