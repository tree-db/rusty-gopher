#!/usr/bin/env python3
"""Fresh exact pinned File summary-read immediate checked source-cut census.

Only the actual named original method source is checked. The dynamic
ReaderAt, mmap/range and encrypted frame-cipher branches remain explicit
boundaries; this does not generate, implement or execute the reader.
"""
import copy
import json
from pathlib import Path
import runpy
import sys

ROOT="go.method/v1:treedb.dev/internal/valuelog#File.ReadLeafFrameValuePtrSummary"
ROOT_SIGNATURE="func(ptr treedb.dev/engine/page.ValuePtr, verifyCRC bool, dst *treedb.dev/internal/valuelog.LeafFrameValuePtrSummary) (bool, error)"
DECL_START=12972
DECL_END=17623
DECL_SHA="e7f7505222116f067f0eae62e2051671aae6ea1c010940829e57d414d33d134c"
BODY_SHA="0f92d3a536fe9be8ae0e23bd120df4672a256a75627cb34b0415fb8e8b1f08de"
DECL_BLOB="1a8e2f0ae11669a454491a01f1d501b2dd9857c9"
COMMAND="cmd/rg-valuelog-file-summary-read-root-cut-probe/main.go"
COMMAND_BYTES=b"""package main
import ("treedb.dev/internal/valuelog"; "treedb.dev/engine/page")
func main() {
    var f *valuelog.File
    var dst valuelog.LeafFrameValuePtrSummary
    _, _ = f.ReadLeafFrameValuePtrSummary(page.ValuePtr{}, false, &dst)
}
"""
STOCK_SOURCE_PINS={
 "errors/errors.go":"865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e",
 "encoding/binary/binary.go":"fc4fab16ee184c5eaafb75c2e2b8728c9dd04228f96ec8d394c9d3110f9c91df",
 "sync/atomic/value.go":"e87f0ad5c37b11b69effbb2c58b34b3fd7d4d4300b9e83a63847ff3b4835b8cc",
 "io/io.go":"3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274",
}
EXPECTED=[
    (13114,13126,b"f.readerAt()","f.readerAt"),
    (13152,13184,b"errors.New(\"valuelog: nil file\")","errors.New"),
    (13193,13220,b"page.ValuePtrIsGrouped(ptr)","page.ValuePtrIsGrouped"),
    (13302,13341,b"f.ensureCurrentWritableReadableFor(ptr)","f.ensureCurrentWritableReadableFor"),
    (13389,13437,b"int64(ptr.Offset - valueLogRecordCRCPrefixBytes)","int64"),
    (13546,13563,b"f.mmapData.Load()","f.mmapData.Load"),
    (13622,13670,b"f.ensureMmapRecordInitialRange(data, ptr, start)","f.ensureMmapRecordInitialRange"),
    (13893,13934,b"binary.LittleEndian.Uint32(header[16:20])","binary.LittleEndian.Uint32"),
    (13941,13971,b"recordSizeExceedsMax(valueLen)","recordSizeExceedsMax"),
    (14033,14057,b"uint32(headerWithoutCRC)","uint32"),
    (14076,14130,b"page.ValuePtrRecordLengthHintMatches(ptr, expectedLen)","page.ValuePtrRecordLengthHintMatches"),
    (14267,14282,b"int64(valueLen)","int64"),
    (14304,14320,b"int64(len(data))","int64"),
    (14310,14319,b"len(data)","len"),
    (14347,14390,b"f.ensureMmapRangeReadable(data, start, end)","f.ensureMmapRangeReadable"),
    (14601,14607,b"int(k)","int"),
    (14793,14799,b"int(k)","int"),
    (14805,14811,b"int(k)","int"),
    (14835,14844,b"len(body)","len"),
    (14932,14985,b"splitFrameSummaryTrailer(body, prefixLen, frameFlags)","splitFrameSummaryTrailer"),
    (15045,15076,b"f.recordMmapReadHit(ptr.Offset)","f.recordMmapReadHit"),
    (15183,15195,b"f.readerAt()","f.readerAt"),
    (15211,15243,b"ra.ReadAt(hdrAndFrame[:], start)","ra.ReadAt"),
    (15432,15478,b"binary.LittleEndian.Uint32(hdrAndFrame[16:20])","binary.LittleEndian.Uint32"),
    (15484,15514,b"recordSizeExceedsMax(valueLen)","recordSizeExceedsMax"),
    (15573,15597,b"uint32(headerWithoutCRC)","uint32"),
    (15615,15669,b"page.ValuePtrRecordLengthHintMatches(ptr, expectedLen)","page.ValuePtrRecordLengthHintMatches"),
    (15891,15897,b"int(k)","int"),
    (16074,16080,b"int(k)","int"),
    (16086,16092,b"int(k)","int"),
    (16103,16120,b"uint64(prefixLen)","uint64"),
    (16146,16162,b"uint64(valueLen)","uint64"),
    (16233,16248,b"int64(valueLen)","int64"),
    (16306,16360,b"ra.ReadAt(lenBuf[:], recordEnd-valuePtrSummaryLenSize)","ra.ReadAt"),
    (16416,16453,b"binary.LittleEndian.Uint32(lenBuf[:])","binary.LittleEndian.Uint32"),
    (16478,16496,b"uint64(trailerLen)","uint64"),
    (16522,16556,b"uint64(valueLen-uint32(prefixLen))","uint64"),
    (16538,16555,b"uint32(prefixLen)","uint32"),
    (16607,16631,b"make([]byte, trailerLen)","make"),
    (16647,16721,b"ra.ReadAt(trailerHeap, recordEnd-valuePtrSummaryLenSize-int64(trailerLen))","ra.ReadAt"),
    (16703,16720,b"int64(trailerLen)","int64"),
    (17201,17258,b"appendValueLogSummaryAAD(aadBuf[:0], f.ID, uint64(start))","appendValueLogSummaryAAD"),
    (17244,17257,b"uint64(start)","uint64"),
    (17271,17307,b"f.cipher.GetScratch(len(summaryEnv))","f.cipher.GetScratch"),
    (17291,17306,b"len(summaryEnv)","len"),
    (17347,17394,b"f.cipher.OpenFrame(decBuf[:0], summaryEnv, aad)","f.cipher.OpenFrame"),
    (17420,17447,b"f.cipher.PutScratch(decBuf)","f.cipher.PutScratch"),
    (17485,17511,b"f.cipher.PutScratch(plain)","f.cipher.PutScratch"),
    (17526,17566,b"decodeLeafValuePtrSummary(k, plain, dst)","decodeLeafValuePtrSummary"),
]
CUTS={
  "go.method/v1:treedb.dev/internal/valuelog#File.readerAt": {
    "id": "go.method/v1:treedb.dev/internal/valuelog#File.readerAt",
    "function": "readerAt",
    "role": "method",
    "go_file": "internal/valuelog/remote.go",
    "go_start": 1385,
    "go_end": 1577,
    "go_file_blob": "3088f05a0884044374077d43c4c895bf4ac25524",
    "go_sha256": "2ed19adc53e9079eab7f5659683bb7d0f16d686f37187166a3119f882ceb93c4",
    "declaration_sha256": "d75471100c1bf97534d59d9b28ec6620c20e66e0eecee801964fd7a9224839fe",
    "body_sha256": "81935a79617d6d923d0f85c09098ecb78e1260b888d54ce96854c852b9fea537",
    "go_signature": "func() io.ReaderAt"
  },
  "go.method/v1:treedb.dev/internal/valuelog#File.ensureCurrentWritableReadableFor": {
    "id": "go.method/v1:treedb.dev/internal/valuelog#File.ensureCurrentWritableReadableFor",
    "function": "ensureCurrentWritableReadableFor",
    "role": "method",
    "go_file": "internal/valuelog/manager.go",
    "go_start": 89830,
    "go_end": 90251,
    "go_file_blob": "d0f93217c60f90e3333f921b16567bf05e3954bd",
    "go_sha256": "2f292f1d2a6068f3c4ab4444fbd3a6d9d2baf23215d0a9308289501604b0312c",
    "declaration_sha256": "f955efb2832712cb02ffb700ad1decda68767124de751aa66b2d6ee9852b0613",
    "body_sha256": "caa92647639999373fd56c11ada5e3e46806cb162144a8e80ad3b13ffe6afad9",
    "go_signature": "func(ptr treedb.dev/engine/page.ValuePtr) error"
  },
  "go.method/v1:treedb.dev/internal/valuelog#File.ensureMmapRecordInitialRange": {
    "id": "go.method/v1:treedb.dev/internal/valuelog#File.ensureMmapRecordInitialRange",
    "function": "ensureMmapRecordInitialRange",
    "role": "method",
    "go_file": "internal/valuelog/reader_mmap.go",
    "go_start": 1209,
    "go_end": 1780,
    "go_file_blob": "aefe47dd7b8c6c30b65cf17daac6c515b2b707c8",
    "go_sha256": "105ac2f866d6deed3e15110dbb00ce37fa71060147b40d9e4d143b00018e2453",
    "declaration_sha256": "589859fb3f69d1adb6263acc6323f0f5243e54676466da1c4e6b9f3ad9123818",
    "body_sha256": "2e72037ae13179dcfe40377a5257445b2c92da8ef01b618cb50d2c1a0a24bc20",
    "go_signature": "func(data []byte, ptr treedb.dev/engine/page.ValuePtr, start int64) ([]byte, bool, bool)"
  },
  "go.func/v1:treedb.dev/internal/valuelog#recordSizeExceedsMax": {
    "id": "go.func/v1:treedb.dev/internal/valuelog#recordSizeExceedsMax",
    "function": "recordSizeExceedsMax",
    "role": "function",
    "go_file": "internal/valuelog/writer.go",
    "go_start": 3148,
    "go_end": 3340,
    "go_file_blob": "5eca591bef595c7b51cc036c4098090637f4f90e",
    "go_sha256": "685bc2c11ae6168b402a91cf0b4c642ee5eb4bdb5a1a2540c920d5de56e65109",
    "declaration_sha256": "d8682f1a09c4ff04eda3e4ec5f8f0ca382185320e19f31701e5804f5f2b9fbab",
    "body_sha256": "8726e53122ed1570ce9f172db7b3ef33cedb4c2b4b011832840d449cf32c29f6",
    "go_signature": "func(valueLen uint32) bool"
  },
  "go.func/v1:treedb.dev/engine/page#ValuePtrIsGrouped": {
    "id": "go.func/v1:treedb.dev/engine/page#ValuePtrIsGrouped",
    "function": "ValuePtrIsGrouped",
    "role": "function",
    "go_file": "engine/page/value_ptr_flags.go",
    "go_start": 2146,
    "go_end": 2235,
    "go_file_blob": "b0ae9af515fd01ba4c42b30161f87af6f26c7f83",
    "go_sha256": "0693297e92a3f68a81ef7ac5981f0f9cb1491faf5ebd44b2b7cac12c6f971141",
    "declaration_sha256": "55f0d8d380ad7cc5a3e67b4a5897232c9ce1a50e398ef45c66945f9b230bf09a",
    "body_sha256": "e5d270ef70c80037d8a094706a803845391f9b03cafc3e424e0162671bba32a2",
    "go_signature": "func(ptr treedb.dev/engine/page.ValuePtr) bool"
  },
  "go.func/v1:treedb.dev/engine/page#ValuePtrRecordLengthHintMatches": {
    "id": "go.func/v1:treedb.dev/engine/page#ValuePtrRecordLengthHintMatches",
    "function": "ValuePtrRecordLengthHintMatches",
    "role": "function",
    "go_file": "engine/page/value_ptr_flags.go",
    "go_start": 1523,
    "go_end": 1716,
    "go_file_blob": "b0ae9af515fd01ba4c42b30161f87af6f26c7f83",
    "go_sha256": "0693297e92a3f68a81ef7ac5981f0f9cb1491faf5ebd44b2b7cac12c6f971141",
    "declaration_sha256": "670ecd4df68f47b35723561db639c6f20fb6a7e6430c95fe088a9e27a9f5cb32",
    "body_sha256": "c4dee235cb75a9e2faa1f11febc53a586b3a16ad76aa64a8a0c72faf3e597406",
    "go_signature": "func(ptr treedb.dev/engine/page.ValuePtr, expected uint32) bool"
  },
  "go.method/v1:treedb.dev/internal/valuelog#File.ensureMmapRangeReadable": {
    "id": "go.method/v1:treedb.dev/internal/valuelog#File.ensureMmapRangeReadable",
    "function": "ensureMmapRangeReadable",
    "role": "method",
    "go_file": "internal/valuelog/reader_mmap.go",
    "go_start": 17377,
    "go_end": 18104,
    "go_file_blob": "aefe47dd7b8c6c30b65cf17daac6c515b2b707c8",
    "go_sha256": "105ac2f866d6deed3e15110dbb00ce37fa71060147b40d9e4d143b00018e2453",
    "declaration_sha256": "7942d21152667be289b234230fcedeebb5c681d3bc071c5c53033a1df7459c03",
    "body_sha256": "54c9ea63b31a01a3905260140d4229bc60804b17d1e8b0612759cd384796fc58",
    "go_signature": "func(data []byte, start int64, end int64) ([]byte, bool)"
  },
  "go.func/v1:treedb.dev/internal/valuelog#splitFrameSummaryTrailer": {
    "id": "go.func/v1:treedb.dev/internal/valuelog#splitFrameSummaryTrailer",
    "function": "splitFrameSummaryTrailer",
    "role": "function",
    "go_file": "internal/valuelog/vptr_summary.go",
    "go_start": 4528,
    "go_end": 4792,
    "go_file_blob": "0b2720966b72bc39300b9f573d246348a455c1a4",
    "go_sha256": "912da1c1cfa8077cecf6336849b09ee5135d139a2703a0b446c2da3177396b04",
    "declaration_sha256": "e09c45265207de2ec7be85eeaf2a954e2f3e5c2b6bb75093dadd7f1d504a5b6b",
    "body_sha256": "25092442a5eb7fe233d99fdaadaaad1ba9a92ad6fa4b3a9875dd4baec42bcc2a",
    "go_signature": "func(body []byte, prefixLen int, flags byte) (framePayload []byte, summaryEnvelope []byte, err error)"
  },
  "go.method/v1:treedb.dev/internal/valuelog#File.recordMmapReadHit": {
    "id": "go.method/v1:treedb.dev/internal/valuelog#File.recordMmapReadHit",
    "function": "recordMmapReadHit",
    "role": "method",
    "go_file": "internal/valuelog/cow_reader.go",
    "go_start": 14588,
    "go_end": 14853,
    "go_file_blob": "14f19789f9868480dc1b1dbda798f8844d7cb721",
    "go_sha256": "e7c24fae27cda8850a71ebf89fc83111c453b326fcdcaf33d73acfc3453708cb",
    "declaration_sha256": "8fc77254ac3d5708795d45d8823d37eefa019f41a5c3958de3ee4a2c88d6a588",
    "body_sha256": "a7856ccf9d6158c1a22c6d86ae55e24dc93265296b853e010198d56a8699116f",
    "go_signature": "func(offset uint64)"
  },
  "go.func/v1:treedb.dev/internal/valuelog#appendValueLogSummaryAAD": {
    "id": "go.func/v1:treedb.dev/internal/valuelog#appendValueLogSummaryAAD",
    "function": "appendValueLogSummaryAAD",
    "role": "function",
    "go_file": "internal/valuelog/vptr_summary.go",
    "go_start": 3265,
    "go_end": 3456,
    "go_file_blob": "0b2720966b72bc39300b9f573d246348a455c1a4",
    "go_sha256": "912da1c1cfa8077cecf6336849b09ee5135d139a2703a0b446c2da3177396b04",
    "declaration_sha256": "4f522d7eb0ace54c6b6fa88a13c3f0091152e2ed56eacec456ecf803efa6c9de",
    "body_sha256": "78174d1b23e3c5bb206abff186808893e4c8f120a7651e28f309a46910d0f5ed",
    "go_signature": "func(dst []byte, fileID uint32, frameOffset uint64) []byte"
  },
  "go.method/v1:treedb.dev/internal/crypto#FrameCipher.GetScratch": {
    "id": "go.method/v1:treedb.dev/internal/crypto#FrameCipher.GetScratch",
    "function": "GetScratch",
    "role": "method",
    "go_file": "internal/crypto/frame_cipher.go",
    "go_start": 5046,
    "go_end": 5337,
    "go_file_blob": "e2f74f13cd65bb92eea0a5f385a4a7f9ae6b98f1",
    "go_sha256": "0d3629842b4307a12b7acb6ccd69c2bea62b5a44b5f4ef5bb0cd9ab2584a22c1",
    "declaration_sha256": "5e223af3df31d6f5807d4a93f0d858ff75c31def3d2af1ffa09ad0cacf409290",
    "body_sha256": "55d1334b76445a708667e642d2c83c3ec41fa1921b03c91726d198e20c9f5a5b",
    "go_signature": "func(minCap int) []byte"
  },
  "go.method/v1:treedb.dev/internal/crypto#FrameCipher.OpenFrame": {
    "id": "go.method/v1:treedb.dev/internal/crypto#FrameCipher.OpenFrame",
    "function": "OpenFrame",
    "role": "method",
    "go_file": "internal/crypto/frame_cipher.go",
    "go_start": 6860,
    "go_end": 8100,
    "go_file_blob": "e2f74f13cd65bb92eea0a5f385a4a7f9ae6b98f1",
    "go_sha256": "0d3629842b4307a12b7acb6ccd69c2bea62b5a44b5f4ef5bb0cd9ab2584a22c1",
    "declaration_sha256": "52d94d7655ac72ff308ee75e3b2aed20001c59edb83fdf2566c16dbd4991c196",
    "body_sha256": "d095bde4c02ac2b4718e6172408657d9b8b8a4187ca52031afbc9dd08a0e2876",
    "go_signature": "func(dst []byte, ciphertext []byte, aad []byte) ([]byte, error)"
  },
  "go.method/v1:treedb.dev/internal/crypto#FrameCipher.PutScratch": {
    "id": "go.method/v1:treedb.dev/internal/crypto#FrameCipher.PutScratch",
    "function": "PutScratch",
    "role": "method",
    "go_file": "internal/crypto/frame_cipher.go",
    "go_start": 5419,
    "go_end": 5587,
    "go_file_blob": "e2f74f13cd65bb92eea0a5f385a4a7f9ae6b98f1",
    "go_sha256": "0d3629842b4307a12b7acb6ccd69c2bea62b5a44b5f4ef5bb0cd9ab2584a22c1",
    "declaration_sha256": "c66fb891e2a5f19846a6d12027d64a8655d28f15a379b9132627be161f176b3b",
    "body_sha256": "1f6e560549e9fcafe9dddc57d709c70c73ea4d9526f619692c450f5590e76962",
    "go_signature": "func(buf []byte)"
  },
  "go.func/v1:treedb.dev/internal/valuelog#decodeLeafValuePtrSummary": {
    "id": "go.func/v1:treedb.dev/internal/valuelog#decodeLeafValuePtrSummary",
    "function": "decodeLeafValuePtrSummary",
    "role": "function",
    "go_file": "internal/valuelog/vptr_summary.go",
    "go_start": 8318,
    "go_end": 11410,
    "go_file_blob": "0b2720966b72bc39300b9f573d246348a455c1a4",
    "go_sha256": "912da1c1cfa8077cecf6336849b09ee5135d139a2703a0b446c2da3177396b04",
    "declaration_sha256": "2b2ba5d4387d901d728f51c73a145cba18739077777694d936e1bf12fce57422",
    "body_sha256": "71889aae4fa85246e7d695065ebfdaee255ea101ca5dfc7fbdb624bcf1e32b19",
    "go_signature": "func(k uint8, plain []byte, dst *treedb.dev/internal/valuelog.LeafFrameValuePtrSummary) error"
  }
}
DIRECT={
  "f.readerAt": {
    "target": "go.method/v1:treedb.dev/internal/valuelog#File.readerAt",
    "package": "treedb.dev/internal/valuelog",
    "receiver": "*treedb.dev/internal/valuelog.File"
  },
  "f.ensureCurrentWritableReadableFor": {
    "target": "go.method/v1:treedb.dev/internal/valuelog#File.ensureCurrentWritableReadableFor",
    "package": "treedb.dev/internal/valuelog",
    "receiver": "*treedb.dev/internal/valuelog.File"
  },
  "f.ensureMmapRecordInitialRange": {
    "target": "go.method/v1:treedb.dev/internal/valuelog#File.ensureMmapRecordInitialRange",
    "package": "treedb.dev/internal/valuelog",
    "receiver": "*treedb.dev/internal/valuelog.File"
  },
  "recordSizeExceedsMax": {
    "target": "go.func/v1:treedb.dev/internal/valuelog#recordSizeExceedsMax",
    "package": "treedb.dev/internal/valuelog",
    "receiver": ""
  },
  "page.ValuePtrIsGrouped": {
    "target": "go.func/v1:treedb.dev/engine/page#ValuePtrIsGrouped",
    "package": "treedb.dev/engine/page",
    "receiver": ""
  },
  "page.ValuePtrRecordLengthHintMatches": {
    "target": "go.func/v1:treedb.dev/engine/page#ValuePtrRecordLengthHintMatches",
    "package": "treedb.dev/engine/page",
    "receiver": ""
  },
  "f.ensureMmapRangeReadable": {
    "target": "go.method/v1:treedb.dev/internal/valuelog#File.ensureMmapRangeReadable",
    "package": "treedb.dev/internal/valuelog",
    "receiver": "*treedb.dev/internal/valuelog.File"
  },
  "splitFrameSummaryTrailer": {
    "target": "go.func/v1:treedb.dev/internal/valuelog#splitFrameSummaryTrailer",
    "package": "treedb.dev/internal/valuelog",
    "receiver": ""
  },
  "f.recordMmapReadHit": {
    "target": "go.method/v1:treedb.dev/internal/valuelog#File.recordMmapReadHit",
    "package": "treedb.dev/internal/valuelog",
    "receiver": "*treedb.dev/internal/valuelog.File"
  },
  "appendValueLogSummaryAAD": {
    "target": "go.func/v1:treedb.dev/internal/valuelog#appendValueLogSummaryAAD",
    "package": "treedb.dev/internal/valuelog",
    "receiver": ""
  },
  "f.cipher.GetScratch": {
    "target": "go.method/v1:treedb.dev/internal/crypto#FrameCipher.GetScratch",
    "package": "treedb.dev/internal/crypto",
    "receiver": "*treedb.dev/internal/crypto.FrameCipher"
  },
  "f.cipher.OpenFrame": {
    "target": "go.method/v1:treedb.dev/internal/crypto#FrameCipher.OpenFrame",
    "package": "treedb.dev/internal/crypto",
    "receiver": "*treedb.dev/internal/crypto.FrameCipher"
  },
  "f.cipher.PutScratch": {
    "target": "go.method/v1:treedb.dev/internal/crypto#FrameCipher.PutScratch",
    "package": "treedb.dev/internal/crypto",
    "receiver": "*treedb.dev/internal/crypto.FrameCipher"
  },
  "decodeLeafValuePtrSummary": {
    "target": "go.func/v1:treedb.dev/internal/valuelog#decodeLeafValuePtrSummary",
    "package": "treedb.dev/internal/valuelog",
    "receiver": ""
  }
}
def checked_focus(ns,checked,receipt,source,pins):
    need,sha,under=ns["need"],ns["sha"],ns["under"]
    rows=checked["packages"]
    root=ns["checked_original_declaration"](rows,receipt)
    focus=checked.get("focused_source_calls")
    need(isinstance(focus,dict) and focus.get("schema")=="go2rust-archive-diagnostic-focused-source-calls/v1" and
         focus.get("root")==ROOT and not focus.get("local_body_requested") and not focus.get("local_body") and
         focus.get("root_cuts_only") is True and not focus.get("root_cut_local_ir_requested") and not focus.get("root_cut_fragment_requested") and
         not focus.get("root_cut_local_ir") and focus.get("complete_direct_static_census") is False and
         isinstance(focus.get("complete_root_cut_census",False),bool),"different exact File summary source-only immediate cut scope")
    bodies,sites,cuts=focus.get("bodies"),focus.get("sites"),focus.get("cut_declarations",[])
    need(isinstance(bodies,list) and isinstance(sites,list) and isinstance(cuts,list) and len(bodies)<=1 and len(sites)<=128 and len(cuts)<=len(sites),
         "different bounded File summary focus roster")
    for key,limit in (("indexed_owners",32),("indexed_declarations",4096),("visited_nodes",100000)):
        need(type(focus.get(key)) is int and 0<=focus[key]<=limit,"different bounded File summary focus work")
    if not focus.get("complete_root_cut_census",False):
        need(focus.get("status") in ("incomplete","root_unavailable") and isinstance(focus.get("failure"),str) and focus["failure"] and not bodies and not sites and not cuts,
             "incomplete File source focus presented as graph")
        return {"complete":False,"status":focus["status"],"reason":focus["failure"],"root_independently_source_checked":root is not None}
    need(root is not None and focus.get("status")=="complete_root_cut_census" and not focus.get("failure") and bodies==[root],
         "different exact independently checked File method root")
    owner_rows={r["package"]:r for r in rows}
    decls={}
    for package in rows:
        for decl in package.get("declarations",[]):
            need(decl["id"] not in decls,"duplicate actual checked declaration identity")
            decls[decl["id"]]=decl
    local={}
    def physical_row(row):
        p=row.get("go_file")
        need(isinstance(p,str) and p in pins and pins[p]==row.get("go_sha256"),"different exact selected original declaration source pin")
        if p not in local:
            data=under(source,p).read_bytes()
            need(len(data)<=8<<20 and sha(data)==pins[p],"different exact checked original source bytes")
            local[p]=data
        return local[p]
    root_raw=physical_row(root)
    need(sha(root_raw[DECL_START:DECL_END])==root["declaration_sha256"]==DECL_SHA,"different actual pinned original File method declaration")
    cutmap={}
    for cut in cuts:
        key=cut.get("id");want=CUTS.get(key)
        need(want is not None and all(cut.get(k)==v for k,v in want.items() if k!="go_file_blob") and cut.get("generic") is False,
             "different exact independently pinned original File direct cut declaration/signature")
        need(key not in cutmap and decls.get(key)==cut and cut.get("status")=="source_checked_unprobed",
             "different exact root direct cut custody")
        raw=physical_row(cut)
        a,b=cut["go_start"],cut["go_end"]
        need(0<=a<b<=len(raw) and ns["git_blob"](raw)==want["go_file_blob"] and sha(raw[a:b])==cut["declaration_sha256"],
             "different physical checked direct cut declaration")
        cutmap[key]=cut
    need(list(cutmap)==sorted(cutmap),"different ordered direct cut declaration roster")
    need(len(sites)==len(EXPECTED)==49 and [item["site"]["go_start"] for item in sites]==[x[0] for x in EXPECTED],
         "different exact ordered File summary call census")
    used=set();unavailable={};counts={};boundaries={};selections={};direct={};readat=0
    def record(counts,key):counts[key]=counts.get(key,0)+1
    def empty_selection(site):
        return not site.get("receiver") and not site.get("selection") and site.get("selection_indirect",False) is False
    for item,(a,b,raw,callee) in zip(sites,EXPECTED):
        site=item["site"];boundary=item.get("boundary","");kind=site.get("kind");target=site.get("target","")
        invocation="defer" if raw==b"f.cipher.PutScratch(plain)" else "call"
        need(site.get("owner")==ROOT and site.get("go_file")==root["go_file"] and site.get("go_sha256")==root["go_sha256"] and
             site.get("go_start")==a and site.get("go_end")==b and root_raw[a:b]==raw and sha(raw)==site.get("call_sha256") and
             not site.get("generic") and not site.get("closure_depth") and site.get("invocation")==invocation,
             "different exact checked File call span/order/defer role")
        if boundary:record(boundaries,boundary)
        name=callee.rsplit(".",1)[-1]
        if callee in DIRECT:
            row=DIRECT[callee];expected_target=row["target"];recv=row["receiver"]
            need(kind==("direct_method" if recv else "direct_function") and site.get("target_package")==row["package"] and site.get("target_name")==name,
                 "different actual checked File direct cut origin")
            need((target==expected_target and boundary==("defer_invocation" if invocation=="defer" else "explicit_root_cut")) or
                 (not target and boundary=="selected_owner_unavailable"),"different actual File direct/deferred cut boundary")
            if target:
                need(target in cutmap,"direct File cut lacks exact checked declaration");used.add(target)
            else:
                owner=owner_rows.get(row["package"])
                need(isinstance(owner,dict) and owner.get("status") in ("blocked_by_module","source_refused","blocked_by_dependency","source_typecheck_refused","source_typechecked_declaration_census_refused") and
                     owner.get("declarations")==[] and expected_target not in decls and expected_target not in cutmap,
                     "different exact selected unavailable owner declaration boundary")
                record(unavailable,expected_target)
            if recv:
                selection=site.get("selection");indirect=site.get("selection_indirect",False)
                need(site.get("receiver")==recv and isinstance(selection,list) and len(selection)==1 and type(selection[0]) is int and 0<=selection[0]<=128 and indirect is True,
                     "different actual checked File/FrameCipher method selection")
                geometry=(recv,tuple(selection),indirect)
                need(expected_target not in selections or selections[expected_target]==geometry,"different repeated checked method selection")
                selections[expected_target]=geometry
            else:need(empty_selection(site),"unexpected direct File function method selection")
            record(direct,expected_target);record(counts,"direct")
        elif callee=="ra.ReadAt":
            need(kind=="dynamic_interface" and boundary=="dynamic_interface" and not target and site.get("target_package")=="io" and site.get("target_name")=="ReadAt" and
                 site.get("receiver")=="io.ReaderAt" and site.get("selection")==[0] and site.get("selection_indirect",False) is False,
                 "different exact unresolved checked ReaderAt interface boundary")
            readat+=1;record(counts,"dynamic_interface")
        elif callee in ("errors.New","binary.LittleEndian.Uint32","f.mmapData.Load"):
            package={"errors.New":"errors","binary.LittleEndian.Uint32":"encoding/binary","f.mmapData.Load":"sync/atomic"}[callee]
            need(kind=="opaque_callable" and boundary=="opaque_package" and not target and site.get("target_package")==package and site.get("target_name")==name,
                 "different exact checked opaque stock callable boundary")
            if callee=="binary.LittleEndian.Uint32":
                need(site.get("receiver")=="encoding/binary.littleEndian" and site.get("selection")==[3] and site.get("selection_indirect",False) is False,
                     "different actual canonical endian method selection")
            elif callee=="f.mmapData.Load":
                need(site.get("receiver")=="sync/atomic.Value" and site.get("selection")==[0] and type(site.get("selection_indirect",False)) is bool,
                     "different actual checked opaque atomic Value.Load selection")
            else:need(empty_selection(site),"unexpected opaque function method selection")
            record(counts,"opaque")
        elif callee in ("len","make"):
            need(kind=="builtin" and not target and not boundary and not site.get("target_package") and site.get("target_name")==callee and empty_selection(site),
                 "different exact File builtin call")
            record(counts,"builtin")
        else:
            need(callee in ("int","int64","uint32","uint64") and kind=="conversion" and not target and not boundary and
                 not site.get("target_package") and not site.get("target_name") and empty_selection(site),
                 "different exact File scalar conversion")
            record(counts,"conversion")
    need(counts=={"direct":18,"opaque":5,"dynamic_interface":3,"builtin":4,"conversion":19} and readat==3 and
         set(direct)==set(CUTS) and used==set(cutmap)==set(CUTS)-set(unavailable),
         "different exact complete File source call/cut census")
    result={"complete":not unavailable,"status":"selected_owner_unavailable" if unavailable else focus["status"],
            "root":ROOT,"root_signature":root["go_signature"],"root_independently_source_checked":True,"bodies":1,"sites":len(sites),
            "direct_cut_counts":direct,"source_call_kinds":counts,"boundaries":boundaries,"unavailable_direct_counts":unavailable,
            "cut_declarations":cuts,"root_calls":sites,"unresolved_dynamic_readat_calls":readat,
            "mmap_branch_source_only":True,"encrypted_branch_source_only":True,"transitive_graph_complete":False,
            "local_ir_authority":False,"provider_authority":False,"emission_authority":False,"startup_authority":False,"execution_authority":False}
    return result

def verified_focus(ns,checked,receipt,source,pins):
    actual=checked_focus(ns,checked,receipt,source,pins)
    if not actual["complete"]:return actual
    need,ProbeError=ns["need"],ns["ProbeError"]
    base=checked["focused_source_calls"]
    def refused(label,mutate,reason):
        f=copy.deepcopy(base);mutate(f)
        try:checked_focus(ns,dict(checked,focused_source_calls=f),receipt,source,pins)
        except ProbeError as e:need(str(e)==reason,"different File source control refusal: "+label+" "+str(e));return True
        raise ProbeError("counterfeit File source receipt accepted: "+label)
    def reorder(f):f["sites"][0],f["sites"][1]=f["sites"][1],f["sites"][0]
    def dynamic_receiver(f):
        row=next(x["site"] for x in f["sites"] if x["site"].get("target_name")=="ReadAt");row["receiver"]="*treedb.dev/internal/valuelog.File"
    def dynamic_target(f):
        row=next(x["site"] for x in f["sites"] if x["site"].get("target_name")=="ReadAt");row["target"]="go.func/v1:io#ReadAt"
    def endian_ordinal(f):
        row=next(x["site"] for x in f["sites"] if x["site"].get("target_name")=="Uint32");row["selection"]=[2]
    def lose_defer(f):
        row=next(x for x in f["sites"] if x["site"].get("invocation")=="defer");row["site"]["invocation"]="call";row["boundary"]="explicit_root_cut"
    def cut_signature(f):f["cut_declarations"][0]["go_signature"]="func()"
    def direct_receiver(f):
        row=next(x["site"] for x in f["sites"] if x["site"].get("target_name")=="readerAt");row["receiver"]="*treedb.dev/internal/valuelog.Set"
    actual["receipt_controls"]={
        "ordered_sites":refused("ordered sites",reorder,"different exact ordered File summary call census"),
        "dynamic_reader_receiver":refused("different ReaderAt interface receiver",dynamic_receiver,"different exact unresolved checked ReaderAt interface boundary"),
        "dynamic_phantom_target":refused("phantom direct ReaderAt target",dynamic_target,"different exact unresolved checked ReaderAt interface boundary"),
        "stock_endian_ordinal":refused("wrong Uint32 ordinal",endian_ordinal,"different actual canonical endian method selection"),
        "defer_role":refused("lost defer source role",lose_defer,"different exact checked File call span/order/defer role"),
        "cut_signature":refused("wrong direct cut signature",cut_signature,"different exact independently pinned original File direct cut declaration/signature"),
        "direct_receiver":refused("wrong File receiver",direct_receiver,"different actual checked File/FrameCipher method selection")}
    return actual

def main():
    helper=Path(__file__).resolve(strict=True).with_name("retained-root-cut-source-census-support.py")
    raw=helper.read_bytes()
    import hashlib
    blob=hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
    if blob!="544b7954a31bb38f027b6ed8c311f12a53eea46d":raise RuntimeError("different exact shared source census support")
    support=runpy.run_path(str(helper),run_name="retained_root_cut_support")
    config={"root_id":ROOT,"root_role":"method","root_signature":ROOT_SIGNATURE,"decl_start":DECL_START,"decl_end":DECL_END,
            "decl_sha256":DECL_SHA,"body_sha256":BODY_SHA,"decl_blob":DECL_BLOB,"command":COMMAND,"command_bytes":COMMAND_BYTES,
            "wrapper":None,"wrapper_bytes":None,"sites":[row[:3] for row in EXPECTED],"cuts":CUTS,"stock_source_pins":STOCK_SOURCE_PINS,
            "outcome_prefix":"original_file_summary_read","compiler_parent":"9cca7e2ed1d54b735a1263b77f2d6e4a07e38326"}
    return support["run_source_census"](config,verified_focus)

if __name__=="__main__":sys.exit(main())
