// This separately authored observer calls the original private durable-root
// and V1 dependency-manifest validators with the original local value-log
// store. It does not select a root, open a DB, or read value-log records.
package readonly

import (
	"treedb.dev/engine/page"
	"treedb.dev/internal/pager"
)

// ProbeDependencyManifestsV1 validates each actual durable candidate's V1
// dependency manifest against the original store built by the local scans.
func ProbeDependencyManifestsV1(indexPath, valueLogDir, leafLogDir string) bool {
	p, err := pager.OpenReadOnly(indexPath, defaultChunkSize)
	if err != nil {
		println("manifest_open_error", err.Error())
		return false
	}
	p.SetVerifyOnRead(true)
	physicalPageCount := p.PageCount()
	println("manifest_pages", physicalPageCount)

	vs := newVLogStore(true)
	valueScanErr := vs.scanLocalDir(valueLogDir)
	println("manifest_scan", "value_vlog", valueScanErr == nil)
	if valueScanErr != nil {
		println("manifest_scan_error", "value_vlog", valueScanErr.Error())
	}
	scansOK := false
	if valueScanErr == nil {
		leafScanErr := vs.scanLocalDir(leafLogDir)
		println("manifest_scan", "leaf_vlog", leafScanErr == nil)
		if leafScanErr != nil {
			println("manifest_scan_error", "leaf_vlog", leafScanErr.Error())
		}
		scansOK = leafScanErr == nil
	}

	decoded, records, checks, valid := 0, 0, 0, 0
	if scansOK {
		for slot := uint64(0); slot < 2; slot++ {
			img, err := p.Get(slot)
			if err != nil {
				println("manifest_meta_failure", slot, "get", err.Error())
				continue
			}
			if len(img) != page.PageSize {
				println("manifest_meta_failure", slot, "size")
				continue
			}
			if !page.VerifyChecksumNonMutating(img) {
				println("manifest_meta_failure", slot, "checksum")
				continue
			}
			header := page.DecodeHeader(img)
			if header.PageID != slot || page.PageType(header.Flags) != page.PageTypeMeta || header.Count != 0 {
				println("manifest_meta_failure", slot, "header")
				continue
			}
			meta, err := page.DecodeDurableMetaV1(img[page.PageHeaderSize:])
			if err != nil {
				println("manifest_meta_failure", slot, "decode", err.Error())
				continue
			}
			decoded++
			println("manifest_meta", slot, meta.CommitSeq, meta.DurableSeq, meta.RootRecordPageID)

			rec, err := loadDurableRootRecordV1(p, meta, physicalPageCount)
			println("manifest_record", slot, meta.RootRecordPageID, err == nil)
			if err != nil {
				println("manifest_record_error", slot, err.Error())
				continue
			}
			records++
			limit := rec.totalPages
			if limit == 0 {
				limit = physicalPageCount
			}
			println("manifest_candidate", slot, rec.commitSeq, rec.manifestFirstPage, rec.manifestByteLen, rec.manifestEntries, rec.manifestPages, rec.totalPages, limit)
			for i, v := range rec.manifestDigest {
				println("manifest_candidate_digest", slot, i, v)
			}
			if limit < 2 || limit > physicalPageCount {
				println("manifest_limit_invalid", slot, limit)
				continue
			}
			if rec.dirRootPageID != 0 || rec.manifestFirstPage == 0 {
				println("manifest_format_unsupported", slot, rec.dirRootPageID, rec.manifestFirstPage)
				continue
			}
			checks++
			err = validateDependencyManifestV1(p, vs, rec, limit)
			println("manifest_result", slot, err == nil)
			if err != nil {
				println("manifest_error", slot, err.Error())
				continue
			}
			valid++
		}
	}

	vlogCloseErr := vs.close()
	if vlogCloseErr != nil {
		println("manifest_vlog_close_error", vlogCloseErr.Error())
	}
	pagerCloseErr := p.Close()
	if pagerCloseErr != nil {
		println("manifest_pager_close_error", pagerCloseErr.Error())
	}
	vlogClosed, pagerClosed := vlogCloseErr == nil, pagerCloseErr == nil
	println("manifest_summary", decoded, records, checks, valid, vlogClosed, pagerClosed)
	return physicalPageCount >= 2 && scansOK && decoded == 2 && records == 2 && checks == 2 && valid == checks && vlogClosed && pagerClosed
}
