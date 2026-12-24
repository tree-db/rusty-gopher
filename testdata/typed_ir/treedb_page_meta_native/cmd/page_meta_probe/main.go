package main

import (
	"errors"

	"treedb.dev/engine/page"
)

// wire_inputs.go contains exactly the two original full page images read
// from the frozen Go writer's index.db, not generated metadata values.
func unchanged(img []byte, wire string) bool {
	if len(img) != len(wire) {
		return false
	}
	for i := 0; i < len(wire); i++ {
		if img[i] != wire[i] {
			return false
		}
	}
	return true
}

// This is a decode-only observation of a physical meta slot, not root
// selection. The size, CRC, header and legacy-dispatch gates follow the
// original readonly.selectRoot. Do not access a root record or any node.
func observeSlot(slot uint64, wire string) (bool, bool) {
	img := []byte(wire)
	println("slot", slot, len(img))
	if len(img) != page.PageSize {
		println("skip_size", slot, unchanged(img, wire))
		return false, false
	}
	crcOK := page.VerifyChecksumNonMutating(img)
	println("crc", slot, crcOK)
	if !crcOK {
		same := unchanged(img, wire)
		println("skip_crc", slot, same)
		return false, same
	}
	header := page.DecodeHeader(img)
	println("header", slot, header.PageID, header.Checksum, header.Flags, header.Count)
	if header.PageID != slot || page.PageType(header.Flags) != page.PageTypeMeta || header.Count != 0 {
		same := unchanged(img, wire)
		println("skip_header", slot, same)
		return false, same
	}
	body := img[page.PageHeaderSize:]
	meta, err := page.DecodeDurableMetaV1(body)
	if err == nil {
		projection := page.DurableMetaProjectionDigestV1(meta.CommitSeq, meta.DurableSeq, meta.RootRecordPageID)
		matches := meta.MetaProjectionDigest == projection
		same := unchanged(img, wire)
		println("durable", slot, meta.CommitSeq, meta.DurableSeq, meta.RootRecordPageID, matches, same)
		for i, value := range meta.MetaProjectionDigest {
			println("projection", slot, i, value)
		}
		for i, value := range meta.RootRecordDigest {
			println("root_digest", slot, i, value)
		}
		return true, matches && same
	}
	if errors.Is(err, page.ErrDurableMetaLegacyFormat) {
		legacy := page.DecodeMetaBodyCommandWALV1(body)
		same := unchanged(img, wire)
		println("legacy", slot, legacy.CommitSeq, legacy.UserRootPageID, legacy.SystemRootPageID,
			legacy.FreelistHeadID, legacy.TotalPages, legacy.LastCommitHeight,
			legacy.AppliedCommandLSN, legacy.MaxEntryRevision, same)
		return true, same
	}
	// Preserve the native reject instead of treating an unrecognized
	// format as legacy. No synthesized error, recovery or fault input.
	format := errors.Is(err, page.ErrDurableMetaFormat)
	projection := errors.Is(err, page.ErrDurableMetaProjection)
	same := unchanged(img, wire)
	println("skip_decode", slot, format, projection, same)
	return false, (format || projection) && same
}

func main() {
	decoded0, checked0 := observeSlot(0, metaSlot0)
	decoded1, checked1 := observeSlot(1, metaSlot1)
	count := 0
	if decoded0 {
		count++
	}
	if decoded1 {
		count++
	}
	println("meta_summary", count, checked0 && checked1 && count > 0)
}
