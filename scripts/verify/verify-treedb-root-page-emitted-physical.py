#!/usr/bin/env python3
"""Independent physical emission proof for actual frozen #883 root-page target.

No source acquisition, native replay, Go or Rust command, decoder,
database read, app execution or replacement implementation. Use the
actual immutable selected source/native evidence and emitted compiler
receipt. Physical output proof does not certify application parity.
"""
import hashlib
import json
import re
import stat
from pathlib import Path


SOURCE_SHA = "a0af5553ea4ef15d1325008b3120b1548cbb1147888abede621760bb82e39170"
LINKED_SHA = "be91241acb4cab3b632e2680fb6b9d03bbcd1ec825363f99d391935839f75b1f"
BINARY_SHA = "ae280d91e0a170383d0f6e1297b99cd704619377a6930c6e49e9770de70ba29b"
SELECTION_SHA = "4de0c5ad509b3c64df9501ce3f75406589251b80ab2a23fc9ee4fc92dcf4b001"
ORIGINAL_NATIVE_SHA = "f36834d2a1feeb809d43bf38df0b61f050453bda09e7fb475e6ea19231d78268"
CANDIDATE_SHA = "6ab86b7dd585cac1069090e821c3e310ba224cf2d7c1cb88bac052088ba8e181"
LOCAL_V3_SHA = "ec2434135eaed44f037d9d82df8c9007f7f9a72dcc31b76c4055b41ce3530912"
NODE_VERIFIER_SHA = "afe15c78a9d702fe6f2d4d618ecbf9af16d28e40992784426409b67b3c5da204"
PRIOR_VERIFIER_SHA = "9b328b79924e416b24e5992b6a3c56fe348d539e1e91f041a21bcb2bf026f318"
MAIN = "treedb.dev/cmd/page_root_page_probe"
READONLY = "treedb.dev/readonly"
PAGER = "treedb.dev/internal/pager"
PAGE = "treedb.dev/engine/page"
CRC = "treedb.dev/internal/crc"
NODE = "treedb.dev/internal/node"
NODE_GO = "internal/node/node.go"
GENERATED = {MAIN, READONLY, PAGE, CRC, NODE}
DECODER_FILE = "readonly/readonly.go"
DECODER_START, DECODER_END = 20613, 23768
DECODER_SHA = "b79cd2b81dab51d49c576335e39482445c7fd660d1648c1d729ba60cb4a81298"
ROOT_PAGE_START, ROOT_PAGE_END = 12879, 13558
ROOT_PAGE_SHA = "179a2779fa77b445bc03ed04d4ec0638b49c184f2c98c975a746bb1ad0e4d8a5"
PROBE_FILE = "readonly/zz_go2rust_root_page_probe.go"
PROBE_SHA = "7c1c334b3b639b5fe10fcb335d4d4600f7b43ed3329e28deaf48182a6df52b5b"
REPRESENTED_TASK_OWNERS = ["iter", "hash/crc32", "github.com/tree-db/go-crc32-asm", CRC, PAGE, NODE]
LOCAL_OMITTED_TASKS = {"treedb.dev/internal/lockfile", "treedb.dev/internal/tree"}
# Exact independently authenticated #871 retained source, same original
# selected #883 asm file. Lexical source counts only, not native calls.
EXPECTED_ASSEMBLY = [
    {
        "go_package": "treedb.dev/internal/node",
        "assembly_file": "internal/node/leaf_search_asm_amd64.s",
        "symbol": "·searchLeafColumnarV2BE16Asm(SB)",
        "argument_area_bytes": 72,
        "instruction_count": 84,
        "return_statements": 3,
        "labels": [
            "col16_loop",
            "col16_done_loop",
            "col16_not_found",
            "col16_abort"
        ],
        "branch_targets": [
            "col16_abort",
            "col16_abort",
            "col16_abort",
            "col16_abort",
            "col16_abort",
            "col16_abort",
            "col16_done_loop",
            "col16_abort",
            "col16_abort",
            "col16_abort",
            "col16_loop",
            "col16_not_found",
            "col16_abort",
            "col16_abort",
            "col16_abort"
        ],
        "frame_references": [
            "count",
            "data",
            "dataLen",
            "found",
            "headerEnd",
            "idx",
            "keyDirStart",
            "targetHi",
            "targetLo"
        ],
        "frame_destinations": [
            "found",
            "idx"
        ]
    },
    {
        "go_package": "treedb.dev/internal/node",
        "assembly_file": "internal/node/leaf_search_asm_amd64.s",
        "symbol": "·searchLeafColumnarV2BE8Asm(SB)",
        "argument_area_bytes": 64,
        "instruction_count": 75,
        "return_statements": 3,
        "labels": [
            "col_loop",
            "col_done_loop",
            "col_not_found",
            "col_abort"
        ],
        "branch_targets": [
            "col_abort",
            "col_abort",
            "col_abort",
            "col_abort",
            "col_abort",
            "col_abort",
            "col_done_loop",
            "col_abort",
            "col_abort",
            "col_abort",
            "col_loop",
            "col_not_found",
            "col_abort",
            "col_abort",
            "col_abort"
        ],
        "frame_references": [
            "count",
            "data",
            "dataLen",
            "found",
            "headerEnd",
            "idx",
            "keyDirStart",
            "target"
        ],
        "frame_destinations": [
            "found",
            "idx"
        ]
    },
    {
        "go_package": "treedb.dev/internal/node",
        "assembly_file": "internal/node/leaf_search_asm_amd64.s",
        "symbol": "·searchLeafColumnarV2VarlenAsm(SB)",
        "argument_area_bytes": 72,
        "instruction_count": 183,
        "return_statements": 3,
        "labels": [
            "colv_loop",
            "colv_first8_eq",
            "colv_with_lcp",
            "colv_reset_off",
            "colv_word_loop_body",
            "colv_word_tail",
            "colv_len_tiebreak",
            "colv_word_diff",
            "colv_short_key",
            "colv_short_loop",
            "colv_short_lt",
            "colv_short_gt",
            "colv_set_lo",
            "colv_set_hi",
            "colv_done_loop",
            "colv_eq_loop",
            "colv_eq_tail",
            "colv_found",
            "colv_not_found",
            "colv_abort"
        ],
        "branch_targets": [
            "colv_abort",
            "colv_abort",
            "colv_abort",
            "colv_abort",
            "colv_abort",
            "colv_abort",
            "colv_abort",
            "colv_abort",
            "colv_done_loop",
            "colv_abort",
            "colv_abort",
            "colv_abort",
            "colv_with_lcp",
            "colv_short_key",
            "colv_first8_eq",
            "colv_loop",
            "colv_word_loop_body",
            "colv_reset_off",
            "colv_short_key",
            "colv_word_loop_body",
            "colv_short_key",
            "colv_word_tail",
            "colv_word_diff",
            "colv_word_loop_body",
            "colv_len_tiebreak",
            "colv_word_diff",
            "colv_set_lo",
            "colv_set_hi",
            "colv_set_lo",
            "colv_set_hi",
            "colv_short_lt",
            "colv_short_lt",
            "colv_short_gt",
            "colv_short_loop",
            "colv_set_lo",
            "colv_set_hi",
            "colv_loop",
            "colv_loop",
            "colv_loop",
            "colv_loop",
            "colv_not_found",
            "colv_abort",
            "colv_abort",
            "colv_abort",
            "colv_not_found",
            "colv_eq_tail",
            "colv_not_found",
            "colv_eq_loop",
            "colv_found",
            "colv_not_found"
        ],
        "frame_references": [
            "count",
            "data",
            "dataLen",
            "found",
            "headerEnd",
            "idx",
            "keyDirStart",
            "target",
            "targetLen"
        ],
        "frame_destinations": [
            "found",
            "idx"
        ]
    },
    {
        "go_package": "treedb.dev/internal/node",
        "assembly_file": "internal/node/leaf_search_asm_amd64.s",
        "symbol": "·searchLeafPlainBE16Asm(SB)",
        "argument_area_bytes": 56,
        "instruction_count": 69,
        "return_statements": 3,
        "labels": [
            "plain16_loop",
            "plain16_done_loop",
            "plain16_not_found",
            "plain16_abort"
        ],
        "branch_targets": [
            "plain16_abort",
            "plain16_abort",
            "plain16_abort",
            "plain16_done_loop",
            "plain16_abort",
            "plain16_abort",
            "plain16_abort",
            "plain16_loop",
            "plain16_not_found",
            "plain16_abort",
            "plain16_abort",
            "plain16_abort"
        ],
        "frame_references": [
            "count",
            "data",
            "dataLen",
            "found",
            "idx",
            "targetHi",
            "targetLo"
        ],
        "frame_destinations": [
            "found",
            "idx"
        ]
    },
    {
        "go_package": "treedb.dev/internal/node",
        "assembly_file": "internal/node/leaf_search_asm_amd64.s",
        "symbol": "·searchLeafPlainBE8Asm(SB)",
        "argument_area_bytes": 48,
        "instruction_count": 60,
        "return_statements": 3,
        "labels": [
            "plain_loop",
            "plain_done_loop",
            "plain_not_found",
            "plain_abort"
        ],
        "branch_targets": [
            "plain_abort",
            "plain_abort",
            "plain_abort",
            "plain_done_loop",
            "plain_abort",
            "plain_abort",
            "plain_abort",
            "plain_loop",
            "plain_not_found",
            "plain_abort",
            "plain_abort",
            "plain_abort"
        ],
        "frame_references": [
            "count",
            "data",
            "dataLen",
            "found",
            "idx",
            "target"
        ],
        "frame_destinations": [
            "found",
            "idx"
        ]
    },
    {
        "go_package": "treedb.dev/internal/node",
        "assembly_file": "internal/node/leaf_search_asm_amd64.s",
        "symbol": "·searchLeafPlainVarlenAsm(SB)",
        "argument_area_bytes": 56,
        "instruction_count": 172,
        "return_statements": 3,
        "labels": [
            "plainv_loop",
            "plainv_first8_eq",
            "plainv_with_lcp",
            "plainv_reset_off",
            "plainv_word_loop_body",
            "plainv_word_tail",
            "plainv_len_tiebreak",
            "plainv_word_diff",
            "plainv_short_key",
            "plainv_short_loop",
            "plainv_short_lt",
            "plainv_short_gt",
            "plainv_set_lo",
            "plainv_set_hi",
            "plainv_done_loop",
            "plainv_eq_loop",
            "plainv_eq_tail",
            "plainv_found",
            "plainv_not_found",
            "plainv_abort"
        ],
        "branch_targets": [
            "plainv_abort",
            "plainv_abort",
            "plainv_abort",
            "plainv_abort",
            "plainv_abort",
            "plainv_done_loop",
            "plainv_abort",
            "plainv_abort",
            "plainv_abort",
            "plainv_with_lcp",
            "plainv_short_key",
            "plainv_first8_eq",
            "plainv_loop",
            "plainv_word_loop_body",
            "plainv_reset_off",
            "plainv_short_key",
            "plainv_word_loop_body",
            "plainv_short_key",
            "plainv_word_tail",
            "plainv_word_diff",
            "plainv_word_loop_body",
            "plainv_len_tiebreak",
            "plainv_word_diff",
            "plainv_set_lo",
            "plainv_set_hi",
            "plainv_set_lo",
            "plainv_set_hi",
            "plainv_short_lt",
            "plainv_short_lt",
            "plainv_short_gt",
            "plainv_short_loop",
            "plainv_set_lo",
            "plainv_set_hi",
            "plainv_loop",
            "plainv_loop",
            "plainv_loop",
            "plainv_loop",
            "plainv_not_found",
            "plainv_abort",
            "plainv_abort",
            "plainv_abort",
            "plainv_not_found",
            "plainv_eq_tail",
            "plainv_not_found",
            "plainv_eq_loop",
            "plainv_found",
            "plainv_not_found"
        ],
        "frame_references": [
            "count",
            "data",
            "dataLen",
            "found",
            "idx",
            "target",
            "targetLen"
        ],
        "frame_destinations": [
            "found",
            "idx"
        ]
    }
]

def validate_root_page_emission(generated, source_root, source_snapshot, linked_metadata, native_input,
                                capsule_manifest, local_v3_manifest, candidate_json, manual_verifier,
                                node_verifier, source_evidence_path, prior_verifier, retained_textflag_header=None):
    # Only the old measured validator's pure physical/canonical helper
    # functions and exact unchanged resource asset pins are reused. Its
    # old target, old fixed owner counts and pipeline are never called.
    prior_path = Path(prior_verifier.__file__)
    if (not prior_path.is_absolute() or prior_path.resolve(strict=True) != prior_path
            or not stat.S_ISREG(prior_path.lstat().st_mode)
            or hashlib.sha256(prior_path.read_bytes()).hexdigest() != PRIOR_VERIFIER_SHA):
        raise RuntimeError("different authenticated prior pure physical checker source")
    req, sha, digest_string, compact, unique = (prior_verifier.req, prior_verifier.sha, prior_verifier.digest_string,
        prior_verifier.compact, prior_verifier.unique)
    root, relative, raw, doc, source_slice = (prior_verifier.root, prior_verifier.relative, prior_verifier.raw,
        prior_verifier.doc, prior_verifier.source_slice)
    source_file_key, source_pin_key, selected_owner_sha, member_key, effect_key = (
        prior_verifier.source_file_key, prior_verifier.source_pin_key, prior_verifier.selected_owner_sha,
        prior_verifier.member_key, prior_verifier.effect_key)
    ref_key, require_refs = prior_verifier.ref_key, prior_verifier.require_refs
    MANUAL_HELPER_SHA, RESOURCE_IDS, RESOURCE_KERNEL = (prior_verifier.MANUAL_HELPER_SHA,
        prior_verifier.RESOURCE_IDS, prior_verifier.RESOURCE_KERNEL)
    RESOURCE_HAND_SHA, RESOURCE_WRAPPER, ROOT_ERRORS = (prior_verifier.RESOURCE_HAND_SHA,
        prior_verifier.RESOURCE_WRAPPER, prior_verifier.ROOT_ERRORS)
    raw(Path(node_verifier.__file__), NODE_VERIFIER_SHA)

    def subset_receipts(source_root, sidecar, selected, spec, owner):
        use = sidecar["selected_subset_use"]
        foreign = sidecar["selected_subset_foreign_source"]
        part = sidecar["selected_private_initializer_partition"]
        unsafe = sidecar["selected_subset_unsafe_body_regions"]
        endian = sidecar["selected_subset_target_endian_initializers"]
        manifest_sha = sidecar["manifest_sha256"]
        use_sha, foreign_sha, part_sha = (sha(compact(x)) for x in (use, foreign, part))
        req(sidecar["selected_subset_use_sha256"] == use_sha
            and use["manifest_sha256"] == foreign["manifest_sha256"] == part["manifest_sha256"] == manifest_sha
            and use["private_initializer_partition_sha256"] == part_sha
            and foreign["schema"] == "go2rust-selected-source-dispositions/receipt-v1"
            and foreign["go_version"] == "go1.26.3" and foreign["go_os"] == "linux"
            and foreign["go_arch"] == "amd64" and foreign["go_amd64"] == "v1"
            and part["schema"] == "go2rust-selected-private-initializer-partition/source-receipt-v1"
            and part["checked_source_purity_only"] is True and part["observer_grant"] is False
            and digest_string(part["role_sha256"]) and digest_string(part["selection_sha256"])
            and part["selection_sha256"] == sidecar["source_selection_sha256"]
            and all(type(use[k]) is int and use[k] > 0 for k in ("checked_instances", "checked_callable_references",
                "checked_symbols", "checked_functions"))
            and type(use["checked_dynamic_types"]) is int and use["checked_dynamic_types"] >= 0,
            "different actual selected subset original source and final observer receipt")
        req(unsafe["schema"] == "go2rust-selected-subset-unsafe-body-regions/v1"
            and unsafe["selected_subset_use_sha256"] == use_sha and unsafe["closed_selected_command_only"] is True
            and endian["schema"] == "go2rust-selected-subset-target-endian/source-receipt-v1"
            and endian["go_os"] == "linux" and endian["go_arch"] == "amd64"
            and endian["required_rust_target"] == "x86_64-unknown-linux-gnu" and endian["required_rust_endian"] == "little"
            and len(endian["initializers"]) == 1
            and endian["initializers"][0]["id"] == "go.init-value/v1:" + NODE + "#builderNativeLittleEndian",
            "different exact generated subset unsafe source metadata or target endian receipt")
        # Independently bind all selected Node original Go files and the
        # separate original assembly file from the actual native snapshot.
        node_source = selected[NODE]
        source_rows = {}
        for f in node_source["files"]:
            if f["role"] != "go":
                continue
            path = Path(f["physical"]).relative_to(source_root).as_posix()
            raw(source_root / relative(path), f["sha256"], f["bytes"])
            source_rows[path] = f
        rows = unique(foreign["selected_go_files"], lambda x: x["file"], "selected foreign-owner Go source")
        req(len(rows) == len(source_rows) == 16 and set(rows) == set(source_rows),
            "different complete generated subset checked Go physical roster")
        for path, row in rows.items():
            req(row["go_package"] == NODE and row["bytes"] == source_rows[path]["bytes"]
                and row["sha256"] == source_rows[path]["sha256"], "different exact selected generated subset Go source")
        nested = spec["foreign_source"]
        # The compiler canonicalizes each selected foreign bodyless
        # declaration roster by its stable ID before recording the receipt.
        # The immutable policy rows retain original source order; require
        # every complete row in the exact canonical emitted order, not a set.
        declared_bodyless = unique(nested["bodyless_functions"], lambda x: x["id"],
                                   "explicit selected bodyless declaration ID")
        expected_foreign = {"go_package": NODE, "disposition": nested["disposition"],
                            "assembly_files": nested["assembly_files"],
                            "bodyless_functions": [declared_bodyless[id] for id in sorted(declared_bodyless)]}
        req(foreign["packages"] == [expected_foreign] and nested["disposition"] == "generated_unentered_assembly",
            "different exact explicit generated subset foreign declarations")
        for asm in nested["assembly_files"]:
            raw(source_root / relative(asm["file"]), asm["sha256"], asm["bytes"])
            matching = [x for x in node_source["files"] if x["role"] == "assembly"
                        and Path(x["physical"]) == source_root / relative(asm["file"])]
            req(len(matching) == 1 and matching[0]["sha256"] == asm["sha256"]
                and matching[0]["bytes"] == asm["bytes"], "different actual native selected foreign source")
        for fn in nested["bodyless_functions"]:
            src = raw(source_root / relative(fn["go_file"]), fn["go_sha256"])
            req(sha(source_slice(src, fn["declaration_start"], fn["declaration_end"], "original unentered declaration"))
                    == fn["declaration_sha256"]
                and sha(source_slice(src, fn["directive_start"], fn["directive_end"], "original unentered directive"))
                    == fn["directive_sha256"]
                and source_slice(src, fn["directive_start"], fn["directive_end"], "original noescape") == b"//go:noescape",
                "different actual original selected foreign declaration regions")
        wanted_bodyless = [{"id": f["id"], "package": NODE, "go_file": f["go_file"],
                             "declaration_start": f["declaration_start"], "declaration_end": f["declaration_end"],
                             "declaration_sha256": f["declaration_sha256"]} for f in nested["bodyless_functions"]]
        req({x["id"]: x for x in use["unentered_bodyless"]} == {x["id"]: x for x in wanted_bodyless}
            and len(use["unentered_bodyless"]) == len(wanted_bodyless) == 6
            and foreign["capsule_texts"] == EXPECTED_ASSEMBLY,
            "different actual source-only unentered foreign body/closed text inventory")
        header = foreign["textflag_header"]
        goroot = Path(selected["runtime"]["dir"]).parent.parent
        req(header["file"] == "pkg/include/textflag.h", "different actual target assembly header path")
        # Retained-only requalification may supply this one original
        # pinned header byte file without restoring the Go toolchain.
        # The default path remains the original actual GOROOT header;
        # either route must match every measured byte and the same flag.
        header_path = goroot / relative(header["file"])
        if retained_textflag_header is not None:
            header_path = Path(retained_textflag_header)
            req(header_path.is_absolute() and header_path.name == "textflag.h"
                and header_path.resolve(strict=True) == header_path,
                "different canonical retained original textflag header")
        header_source = raw(header_path, header["sha256"], header["bytes"])
        req(re.search(rb"(?m)^#define[ \t]+NOSPLIT[ \t]+4(?:[ \t]|$)", header_source) is not None,
            "different actual narrow textflag declaration")
        # Every actual original singleton InitOrder row remains in the
        # independent source census. This is not inferred native per-row
        # execution; only the original checked order in both receipts.
        part_owners = unique(part["owners"], lambda x: x["go_package"], "original initializer partition owner")
        used_owners = unique(use["packages"], lambda x: x["package"], "actual selected initializer observer owner")
        req(set(part_owners) == {NODE} and set(used_owners) == GENERATED, "different actual original initializer owner graph")
        original = part_owners[NODE]
        observed = used_owners[NODE]
        req(original["represented_initializer_count"] == 13 and original["omitted_initializer_count"] == 8
            and len(original["globals"]) == len(original["initializers"]) == 21
            and len(original["omitted"]) == 8 and original["explicit_inits"] == observed["explicit_inits"] == []
            and len(observed["initializers"]) == 21 and len(observed["globals"]) == 13
            and len(observed["omitted_globals"]) == 8,
            "different actual complete original Node initializer partition")
        def exact_region(region):
            req(region["go_file"] in source_rows
                and region["go_sha256"] == source_rows[region["go_file"]]["sha256"], "different original Node source region")
            src = raw(source_root / relative(region["go_file"]), region["go_sha256"])
            cut = source_slice(src, region["start"], region["end"], "original checked Node source region")
            req(sha(cut) == region["sha256"], "different actual original checked Node source region hash")
            return cut
        variable_effects = unique([x for x in spec["effects"] if x["kind"] == "variable"],
                                  lambda x: x["name"], "original checked global source effect")
        globals_by_name = unique(original["globals"], lambda x: x["name"], "original checked global")
        req(set(variable_effects) == set(globals_by_name) and len(variable_effects) == 21,
            "different actual original Node Var source effect census")
        disposition = "source_only_unobserved_private_closure_record"
        for name, row in globals_by_name.items():
            left, vs = row["name_source"], row["value_spec"]
            eff = variable_effects[name]
            req(row["id"] == "go.init-value/v1:" + NODE + "#" + name
                and exact_region(left) == name.encode()
                and left["go_file"] == vs["go_file"] and vs["start"] <= left["start"] < left["end"] <= vs["end"]
                and Path(left["go_file"]).name == eff["file"] and left["start"] == eff["offset"]
                and row["disposition"] == (disposition if eff["disposition"] == "unrepresented" else "represented"),
                "different actual original checked global physical/phase source")
            exact_region(vs)
        req(observed["globals"] == [x["name"] for x in original["globals"] if x["disposition"] == "represented"]
            and observed["omitted_globals"] == [x["name"] for x in original["globals"] if x["disposition"] == disposition],
            "different actual global storage roster partition")
        input_omissions = unique(spec["private_initializers"], lambda x: x["id"], "explicit private source initializer")
        bound_omissions = unique(original["omitted"], lambda x: x["spec"]["id"], "checked omitted private source initializer")
        req(set(input_omissions) == set(bound_omissions) and len(input_omissions) == 8,
            "different exact original private closure-record source requests")
        represented_rows, omitted_rows = [], []
        for ordinal, (row, watched) in enumerate(zip(original["initializers"], observed["initializers"])):
            rhs = row["rhs"]
            exact_region(rhs)
            req(row["ordinal"] == watched["ordinal"] == ordinal and len(row["lhs"]) == 1 and row["lhs"] == watched["lhs"]
                and row["disposition"] == watched["disposition"]
                and row.get("omitted_id") == watched.get("omitted_id")
                and (rhs["go_file"], rhs["start"], rhs["end"], rhs["sha256"]) ==
                    (watched["go_file"], watched["start"], watched["end"], watched["rhs_sha256"])
                and row["lhs"][0] in globals_by_name and row["disposition"] == globals_by_name[row["lhs"][0]]["disposition"],
                "different actual preserved original checked InitOrder source row")
            if row["disposition"] == disposition:
                ident = row["omitted_id"]
                candidate = input_omissions[ident]
                actual = bound_omissions[ident]
                decl = globals_by_name[row["lhs"][0]]["value_spec"]
                cb = actual["callback"]
                exact_region(cb)
                req(actual["spec"] == candidate and actual["ordinal"] == ordinal
                    and ident == globals_by_name[row["lhs"][0]]["id"]
                    and (candidate["go_file"], candidate["go_sha256"], candidate["rhs_start"], candidate["rhs_end"], candidate["rhs_sha256"])
                        == (rhs["go_file"], rhs["go_sha256"], rhs["start"], rhs["end"], rhs["sha256"])
                    and (candidate["value_spec_start"], candidate["value_spec_end"], candidate["value_spec_sha256"])
                        == (decl["start"], decl["end"], decl["sha256"])
                    and cb["go_file"] == rhs["go_file"] and rhs["start"] <= cb["start"] < cb["end"] <= rhs["end"]
                    and isinstance(actual["field_name"], str) and actual["field_name"]
                    and type(actual["field_ordinal"]) is int and actual["field_ordinal"] >= 0,
                    "different actual original inert closure-record physical source partition")
                omitted_rows.append(row)
            else:
                req(row["disposition"] == "represented" and not row.get("omitted_id"),
                    "different actual represented original initializer row")
                represented_rows.append(row)
        req(len(represented_rows) == 13 and len(omitted_rows) == 8
            and {x["omitted_id"] for x in omitted_rows} == set(input_omissions)
            and {x["lhs"][0] for x in original["initializers"]} == set(globals_by_name)
            and type(observed["init_owner_symbol"]) is int and observed["init_owner_symbol"] > 0
            and type(observed["init_owner_instance"]) is int and observed["init_owner_instance"] > 0,
            "different actual original initializer partition and InitOwner")
        # Exact Go struct field order, not arbitrary reordered input JSON.
        fields = ("file", "offset", "kind", "name", "disposition", "phase", "reason")
        effect_rows = [{name: e[name] for name in fields} for e in spec["effects"]]
        local_spec = {name: spec[name] for name in ("path", "name", "disposition", "provider")}
        local_spec.update({"files": [{key: f[key] for key in ("name", "role", "sha256")} for f in spec["files"]],
                           "supported": spec["supported"], "unsupported": spec["unsupported"], "effects": effect_rows})
        local_spec["foreign_source"] = {name: nested[name] for name in ("disposition", "assembly_files", "bodyless_functions")}
        local_spec["private_initializers"] = [{key: x[key] for key in ("id", "go_file", "go_sha256", "value_spec_start",
            "value_spec_end", "value_spec_sha256", "rhs_start", "rhs_end", "rhs_sha256", "disposition")}
            for x in spec["private_initializers"]]
        local_spec["foreign_source"]["assembly_files"] = [{key: x[key] for key in ("file", "bytes", "sha256")} for x in nested["assembly_files"]]
        local_spec["foreign_source"]["bodyless_functions"] = [{key: x[key] for key in ("id", "go_file", "go_sha256",
            "declaration_start", "declaration_end", "declaration_sha256", "asm_symbol",
            "directive_start", "directive_end", "directive_sha256")} for x in nested["bodyless_functions"]]
        source_sha = sha(compact([manifest_sha, owner["source_sha256"], sha(compact(local_spec)),
            sha(compact(effect_rows)), part_sha, foreign_sha, str(len(represented_rows)), str(len(omitted_rows)),
            "actual checked generated subset source census; no observer grant"]))
        omitted_effects = []
        for e in effect_rows:
            if e["disposition"] == "represented":
                req(e["phase"] == "task" and e["kind"] == "variable", "different represented original Node source row")
                continue
            req(e["disposition"] == "unrepresented" and e["phase"] == "source_only", "different omitted original Node source row")
            unit_id = ":".join((NODE, e["file"], str(e["offset"]), e["kind"], e["name"]))
            effect_proof = sha(compact([SOURCE_SHA, manifest_sha, owner["source_sha256"], NODE, e["file"], str(e["offset"]),
                e["kind"], e["name"], e["disposition"], e["phase"], e["reason"]]))
            proof = sha(compact([effect_proof, source_sha, use_sha, "actual checked generated subset unrepresented original source effect"]))
            observer = sha(compact([sidecar["observer_scope_sha256"], proof, NODE, e["reason"]]))
            omitted_effects.append((unit_id, e, proof, observer))
        req(len(omitted_effects) == 21, "different exact nonemitting original Node source policy")
        # Independently reconstruct the one genuine generated local source
        # group digest from the original represented RHS source intervals.
        # Actual native record and all function-code hashes are joined
        # separately below. Never count these RHS rows as native functions.
        file_ids = {}
        for package in sorted(GENERATED):
            for name in selected[package]["go_files"]:
                path = (Path(selected[package]["dir"]) / name).relative_to(source_root).as_posix()
                file_ids[path] = len(file_ids) + 1
        group_id = "local-group-" + str(observed["init_owner_symbol"])
        group_data = [owner["source_sha256"], group_id, str(observed["init_owner_instance"]), NODE + ".init"]
        for row in represented_rows:
            rhs = row["rhs"]
            group_data.extend([str(file_ids[rhs["go_file"]]), str(rhs["start"]), str(rhs["end"]), rhs["sha256"]])
        return {"source_sha": source_sha, "omitted": omitted_effects, "group_id": group_id,
                "group_proof": sha(compact(group_data)), "group_symbol": observed["init_owner_symbol"]}

    def source_policy(source_root, native, candidate, policy):
        req(native["schema"] == "go2rust-dependency-capsules/source-snapshot-v1"
            and native["main"] == candidate["main"] == MAIN
            and native["root"] == candidate["root"] == str(source_root)
            and candidate["schema"] == "go2rust-dependency-capsules/native-selected-candidates-v1"
            and candidate["source_snapshot_sha256"] == SOURCE_SHA
            and candidate["go_list_sha256"] == SELECTION_SHA
            and candidate["no_provider_grant"] is True and candidate["source_effect_authority"] is False
            and candidate["program_execution"] is False and candidate["rust_translation"] is False
            and policy["schema"] == "go2rust-dependency-capsules/v4",
            "different actual original selected source/candidate/policy scope")
        selected = unique(native["packages"], lambda row: row["path"], "selected source owner")
        measured = unique(candidate["packages"], lambda row: row["path"], "candidate source owner")
        local_specs = unique(policy["local_packages"], lambda row: row["path"], "explicit local role")
        nonlocal_specs = unique(policy["packages"], lambda row: row["path"], "explicit nonlocal owner")
        req(list(selected) == list(measured) and len(selected) == 168
            and len(local_specs) == 18 and len(nonlocal_specs) == 150
            and set(local_specs).isdisjoint(nonlocal_specs)
            and set(local_specs) | set(nonlocal_specs) == set(selected)
            and {p for p, row in local_specs.items() if row["disposition"] == "generated"} == GENERATED - {NODE}
            and {p for p, row in local_specs.items() if row["disposition"] == "generated_subset"} == {NODE},
            "different complete selected physical local/nonlocal role graph")
        sources, gen_files, omitted_files, policy_owners = {}, {}, set(), {}
        for path, actual in selected.items():
            measured_row = measured[path]
            req(actual["name"] == measured_row["name"] and actual["imports"] == measured_row["imports"]
                and actual["export_sha256"] == measured_row["export_sha256"]
                and actual["export_path"] == measured_row["export_path"]
                and measured_row["local"] == (path in local_specs),
                "different exact selected candidate package: " + path)
            files = unique(actual["files"], source_file_key, "native selected file")
            measured_files = unique(measured_row["files"], source_file_key, "candidate selected file")
            req(set(files) == set(measured_files), "different physical selected candidate files: " + path)
            spec = local_specs[path] if path in local_specs else nonlocal_specs[path]
            module = None if not actual["module_path"] else {
                "path": actual["module_path"], "version": actual["module_version"], "sum": actual["module_sum"],
                "go_mod_sum": actual["go_mod_sum"], "go_mod_sha256": actual["go_mod_sha256"], "go_version": actual["go_version"]}
            policy_module = spec.get("module")
            req(measured_row["module"] == module and measured_row["standard"] == (module is None)
                and (path in local_specs or (policy_module is None if module is None else
                    isinstance(policy_module, dict) and {key: policy_module[key] for key in module} == module)),
                "different actual source/candidate/policy module identity: " + path)
            req(spec["name"] == actual["name"]
                and {source_pin_key(row) for row in spec["files"]} == {key[:3] for key in files}
                and len(spec["files"]) == len(files),
                "different complete explicit source file pins: " + path)
            if path == NODE:
                req(spec["provider"] == "generated_local" and spec["supported"] == spec["unsupported"] == []
                    and len(spec["effects"]) == 34
                    and len(spec["private_initializers"]) == 8
                    and len(spec["foreign_source"]["assembly_files"]) == 1
                    and len(spec["foreign_source"]["bodyless_functions"]) == 6,
                    "different exact generated Node source subset policy")
                measured_effects = measured_row["local_effects"] + measured_row["blockers"]
                req([effect_key(x) for x in spec["effects"]] == [effect_key(x) for x in measured_effects]
                    and len({effect_key(x) for x in measured_effects}) == 34,
                    "different complete actual selected Node lexical effect census")
            elif path in GENERATED:
                req(spec["provider"] == "generated_local"
                    and spec["supported"] == spec["unsupported"] == spec["effects"] == [],
                    "generated local owner gained a manual source disposition")
            else:
                if path in local_specs:
                    req(spec["disposition"] == "source_only"
                        and spec["provider"] == ("manual_readonly_resource" if path == PAGER else "omitted_local"),
                        "different explicit local source-only ownership")
                roster = spec["supported"] + spec["unsupported"]
                req(set(unique(roster, member_key, "explicit source member")) ==
                    set(unique(measured_row["members"], member_key, "actual exported candidate member")),
                    "different actual complete source member dispositions: " + path)
                effects = measured_row["local_effects"] + measured_row["blockers"]
                req(set(unique(spec["effects"], effect_key, "explicit source effect")) ==
                    set(unique(effects, effect_key, "actual source effect/blocker candidate")),
                    "different actual complete source effect census: " + path)
                policy_owners[path] = spec
            if path in local_specs:
                for f in actual["files"]:
                    if f["role"] != "go":
                        continue
                    physical = Path(f["physical"])
                    go_file = physical.relative_to(source_root).as_posix()
                    req(physical == source_root / relative(go_file) and go_file not in sources,
                        "different original local Go physical identity")
                    sources[go_file] = (f, path)
                    raw(physical, f["sha256"], f["bytes"])
                    if path in GENERATED:
                        gen_files[go_file] = path
                    else:
                        omitted_files.add(go_file)
        req(len(gen_files) == 30 and len(omitted_files) == 77 and len(sources) == 107
            and len(policy_owners) == 163 and sum(p == NODE for p in gen_files.values()) == 16,
            "different actual root-page source disposition counts")
        return selected, local_specs, sources, gen_files, omitted_files, policy_owners


    def generated_counterparts(generated, source_root, sources, gen_files, omitted_files):
        common = doc(raw(generated / "go2rust-typed-ir.json"))
        mappings = doc(raw(generated / "go2rust-manifest.json"))
        req(common["backend"] == "typed-ir" and common["legacy_fallback"] is False
            and common["packages"] == len(GENERATED) and common["files"] == len(gen_files)
            and all(type(common[k]) is int and common[k] > 0 for k in ("functions", "blocks")),
            "different actual generated typed-IR compiler receipt")
        req(mappings["schema"] == "go2rust-manifest/v1" and mappings["backend"] == "typed-ir"
            and mappings["not_selected"] == sorted(omitted_files), "different explicit source-only Go paths")
        rows = unique(mappings["files"], lambda x: x["go"], "generated counterpart")
        req(set(rows) == set(gen_files), "different complete generated local Go counterparts")
        counterparts = {}
        for go_file, item in rows.items():
            pin, path = sources[go_file]
            rust_file = "src/go/" + go_file[:-3] + ".rs"
            req(item["package"] == gen_files[go_file] == path and item["role"] == "production"
                and item["sha256"] == pin["sha256"] and item["rust"] == rust_file,
                "different actual generated counterpart: " + go_file)
            raw(source_root / relative(go_file), pin["sha256"], pin["bytes"])
            counterpart = raw(generated / relative(rust_file))
            req(counterpart.startswith(("// Typed Go source counterpart: " + go_file + "\n").encode()),
                "different original physical counterpart header: " + go_file)
            counterparts[go_file] = rust_file
        actual_rs = set()
        for file in (generated / "src").rglob("*"):
            req(not file.is_symlink(), "symlinked generated output")
            if file.is_file() and file.suffix == ".rs":
                raw(file)
                actual_rs.add(file.relative_to(generated).as_posix())
        req({p for p in actual_rs if p.startswith("src/go/")} == set(counterparts.values()),
            "unowned or source-only generated counterpart")
        return common, counterparts, actual_rs


    def linked_effects(generated, source_root, native, linked, native_spec, sidecar, selected, local_specs, policy_owners, policy, counterparts):
        req(sidecar["schema"] == "go2rust-dependency-capsules/receipt-v4"
            and sidecar["native_binary_sha256"] == BINARY_SHA
            and sidecar["source_snapshot_sha256"] == SOURCE_SHA
            and sidecar["actual_linked_init_evidence"] == linked
            and sidecar["linked_evidence_sha256"] == sha(compact(linked))
            and sidecar["original_native_manifest_sha256"] == ORIGINAL_NATIVE_SHA
            and sidecar["original_linked_metadata_sha256"] == LINKED_SHA
            and sidecar["native_process_cwd"] == native_spec["process_cwd"]
            and sidecar["native_input_freeze_sha256"] == native_spec["input_freeze_sha256"],
            "different actual fixed separate-process native receipt")
        for key in ("source_selection_sha256", "observer_scope_sha256", "graph_sha256",
                    "immutable_root_startup_sha256", "inactive_type_metadata_sha256"):
            req(digest_string(sidecar[key]), "missing actual receipt digest: " + key)
        observed = [{k: row[k] for k in ("role", "observed_packages")} for row in sidecar["provider_observers"]]
        declared = [{k: row[k] for k in ("role", "observed_packages")} for row in policy["provider_observers"]]
        req(observed == declared and bool(observed)
            and all(digest_string(r["proof_sha256"]) for r in sidecar["provider_observers"]),
            "different exact bound provider observer scope")
        source_owners = unique(sidecar["source_checked_dependency_owners"], lambda x: x["path"], "source-checked owner")
        req(set(source_owners) == set(policy_owners), "different exact source-checked dependency roster")
        for path, spec in policy_owners.items():
            actual = source_owners[path]
            role = "local_source_only" if path in local_specs else spec["role"]
            req(actual["role"] == role and actual["provider"] == spec["provider"]
                and actual["supported"] == spec["supported"] and actual["unsupported"] == spec["unsupported"]
                and actual["original_source_effects"] == spec["effects"]
                and {(f["path"], f["role"], f["sha256"], f["bytes"]) for f in actual["source_files"]} ==
                    {source_file_key(f) for f in selected[path]["files"]}
                and len(actual["source_files"]) == len(selected[path]["files"]),
                "different exact physical source/member/effect receipt: " + path)
        by_path = unique(sidecar["owners"], lambda x: x["path"], "fixed source graph owner")
        by_id = unique(sidecar["owners"], lambda x: x["id"], "fixed source graph owner ID")
        req(list(by_path) == list(selected) and set(by_id) == set(range(1, 169)),
            "different exact ordered selected source graph")
        local_ids = set()
        for j, (path, actual) in enumerate(by_path.items(), 1):
            req(actual["id"] == j and actual["imports"] == [by_path[x]["id"] for x in selected[path]["imports"]]
                and actual["source_sha256"] == selected_owner_sha(selected[path])
                and digest_string(actual["effect_census_sha256"]),
                "different actual source owner/direct imports: " + path)
            local_id = actual.get("local_package_id", 0)
            req(bool(local_id) == (path in GENERATED)
                and actual.get("local_source_only", False) == (path in local_specs and path not in GENERATED)
                and actual.get("local_generated_subset", False) == (path == NODE),
                "different actual generated vs local source-only owner identity")
            if local_id:
                req(type(local_id) is int and local_id not in local_ids, "repeated actual generated local IR ID")
                local_ids.add(local_id)
        req(local_ids == set(range(1, len(GENERATED) + 1)), "different actual generated local IR package IDs")
        graph_data = [sidecar["manifest_sha256"], SOURCE_SHA, sidecar["source_selection_sha256"],
                      sidecar["observer_scope_sha256"], sidecar["native_receipt_sha256"]]
        for owner in by_id.values():
            graph_data.extend([owner["path"], owner["source_sha256"], owner["effect_census_sha256"]])
        req(sidecar["graph_sha256"] == sha(compact(graph_data)), "different complete actual owner/source/effect graph digest")
        effects = unique(sidecar["effects"], ref_key, "actual source effect unit")
        subset = subset_receipts(source_root, sidecar, selected, local_specs[NODE], by_path[NODE])
        phase_ids = {"static": 1, "static_read": 2, "task": 3, "lazy": 4, "source_only": 5}
        disposition_ids = {"represented": 1, "explicitly_unrepresented": 2}
        for owner in by_id.values():
            rows = [x for x in sidecar["effects"] if x["owner"] == owner["id"]]
            actual = [x["unit"] for x in rows]
            req(actual == owner["effect_units"] and (bool(actual) != bool(owner.get("no_effects_sha256")))
                and (actual or digest_string(owner["no_effects_sha256"])), "different complete owner effect census")
            if owner["path"] == NODE:
                # One real represented original owner task, followed by
                # exact independent source-only metadata rows. Never a
                # native action or invocation for each private variable.
                task_units = [x for x in rows if x["phase"] == "task"]
                metadata = [x for x in rows if x["phase"] == "source_only"]
                req(len(task_units) == 1 and task_units[0]["disposition"] == "represented"
                    and task_units[0]["unit"] == subset["group_id"] and task_units[0]["proof_sha256"] == subset["group_proof"]
                    and task_units[0]["action"] == "local-init-symbol-" + str(subset["group_symbol"])
                    and len(metadata) == 21 and rows == task_units + metadata
                    and [x["unit"] for x in metadata] == [e[0] for e in subset["omitted"]],
                    "different generated subset represented task and nonemitting metadata order")
                census = [owner["source_sha256"], "actual local source groups", task_units[0]["proof_sha256"],
                          "actual generated local subset complete source and no-live proof", subset["source_sha"],
                          sidecar["selected_subset_use_sha256"]] + [x["proof_sha256"] for x in metadata]
                no_effects_label = "actual empty local InitOrder and explicit init census"
            elif owner["path"] in GENERATED:
                census = [owner["source_sha256"], "actual local source groups"] + [x["proof_sha256"] for x in rows]
                no_effects_label = "actual empty local InitOrder and explicit init census"
            else:
                census = [owner["source_sha256"], "complete source effect units"]
                no_effects_label = "actual empty selected declaration and linkage census"
                for unit in rows:
                    census.extend([unit["unit"], unit["proof_sha256"], str(phase_ids[unit["phase"]]),
                                   str(disposition_ids[unit["disposition"]]), unit.get("action", ""),
                                   unit.get("observer_sha256", ""), unit.get("pure_sha256", "")])
                    if unit.get("native_task_group_sha256"):
                        census.append(unit["native_task_group_sha256"])
            req(owner["effect_census_sha256"] == sha(compact(census)), "different actual complete effect-unit census digest")
            if not actual:
                req(owner["no_effects_sha256"] == sha(compact([owner["source_sha256"], owner["effect_census_sha256"],
                                                              no_effects_label])), "different exact source zero-work receipt")
        req(all(key[0] in by_id for key in effects), "unowned actual source effect")
        task_rows = sidecar["actual_linked_task_order"]
        effective, seen = [], {}
        for phase in ("runtime_list", "main_list"):
            for task in linked[phase]["tasks"]:
                if task["symbol"] in seen:
                    req(seen[task["symbol"]] == task, "different repeated native linked task record")
                    continue
                seen[task["symbol"]] = task
                effective.append((phase == "runtime_list", task))
        req(len(effective) == len(task_rows) == 61, "different measured native linked task count")
        task_by_owner = unique(task_rows, lambda x: x["owner"], "native task owner")
        task_refs = []
        for row, (runtime_phase, task) in zip(task_rows, effective):
            owner = by_id[row["owner"]]
            req(row["runtime_phase"] is runtime_phase and row["actual_linked_task"] == task
                and task["symbol"] == owner["path"] + "..inittask"
                and owner["task_coverage_sha256"] == sha(compact([SOURCE_SHA, owner["source_sha256"],
                    owner["effect_census_sha256"], owner["path"], sha(compact(task)), sidecar["manifest_sha256"]]
                    + owner["effect_units"])),
                "different actual runtime-first linked task record/owner and bound effect coverage")
            refs = [ref_key(x) for x in row["ordered_effect_units"]]
            req(refs and refs == [k for k, e in effects.items() if k[0] == row["owner"] and e["phase"] == "task"],
                "different actual native task effect-unit group")
            task_refs.extend(refs)
        req(sidecar["no_linked_executable_invocation"] == [x for x in by_id if x not in task_by_owner]
            and all("task_coverage_sha256" not in by_id[x] for x in by_id if x not in task_by_owner),
            "different actual non-invoked native owner complement")
        phases = {"static", "static_read", "task", "lazy", "source_only"}
        omitted, represented = {}, {}
        for key, unit in effects.items():
            req(unit["phase"] in phases and digest_string(unit["proof_sha256"]), "different actual effect unit proof")
            if unit["disposition"] == "represented":
                req(unit["phase"] != "source_only" and not unit.get("observer_sha256")
                    and not unit.get("native_task_group_sha256") and not unit.get("reason"),
                    "represented unit masquerades as source omission")
                req(bool(unit.get("action")) == (unit["phase"] in ("static", "task"))
                    and (unit["phase"] not in ("static", "static_read") or digest_string(unit["pure_sha256"]))
                    and (unit["phase"] in ("static", "static_read") or not unit.get("pure_sha256"))
                    and (unit["phase"] not in ("static_read", "lazy") or unit["after"] == []),
                    "different actual represented phase/action proof")
                represented[key] = unit
            else:
                req(unit["disposition"] == "explicitly_unrepresented" and unit["phase"] != "static_read"
                    and not unit.get("action") and not unit.get("pure_sha256") and unit["after"] == []
                    and digest_string(unit["observer_sha256"]) and bool(unit["reason"])
                    and (unit["phase"] != "source_only" or by_id[key[0]]["path"] not in GENERATED or by_id[key[0]]["path"] == NODE),
                    "different exact explicit omitted effect observer proof")
                omitted[key] = unit
        expected_source_omissions = set()
        for path, declaration in policy_owners.items():
            owner = by_path[path]
            for source_effect in declaration["effects"]:
                if source_effect["disposition"] not in ("unrepresented", "launch_baseline"):
                    continue
                req(source_effect["phase"] == "source_only", "different explicit original omission source-only phase")
                unit_id = ":".join((path, source_effect["file"], str(source_effect["offset"]),
                                    source_effect["kind"], source_effect["name"]))
                key = owner["id"], unit_id
                expected_source_omissions.add(key)
                unit = omitted[key]
                proof = sha(compact([SOURCE_SHA, sidecar["manifest_sha256"], owner["source_sha256"],
                                     path, source_effect["file"], str(source_effect["offset"]), source_effect["kind"],
                                     source_effect["name"], source_effect["disposition"], source_effect["phase"],
                                     source_effect["reason"]]))
                observer = sha(compact([sidecar["observer_scope_sha256"], proof, path, source_effect["reason"]]))
                req(unit["phase"] == "source_only" and unit["proof_sha256"] == proof
                    and unit["reason"] == source_effect["reason"] and unit["observer_sha256"] == observer,
                    "different actual original source-only effect/observer proof")
        for unit_id, source_effect, proof, observer in subset["omitted"]:
            key = by_path[NODE]["id"], unit_id
            req(key not in expected_source_omissions and key in omitted, "missing actual generated subset original effect unit")
            unit = omitted[key]
            req(unit["phase"] == "source_only" and unit["proof_sha256"] == proof
                and unit["observer_sha256"] == observer and unit["reason"] == source_effect["reason"]
                and not unit.get("native_task_group_sha256") and not unit.get("action") and unit["after"] == [],
                "different exact generated subset nonemitting effect and final observer receipt")
            expected_source_omissions.add(key)
        require_refs(sidecar["source_only"], expected_source_omissions, "source-only phase roster")
        req(expected_source_omissions == {k for k in omitted if effects[k]["phase"] == "source_only"},
            "missing or fabricated original source-only effect unit")
        # Every represented dependency/source-only owner source effect
        # must also survive. Runtime target constants are the only extra
        # source-member (not source-effect) units in this explicit profile.
        for path, declaration in policy_owners.items():
            owner_id = by_path[path]["id"]
            want_counts = {}
            for row in declaration["effects"]:
                if row["disposition"] in ("unrepresented", "launch_baseline"):
                    continue
                phase = row["phase"]
                want_counts[phase] = want_counts.get(phase, 0) + 1
            extra = {"target-constant-" + x["name"] for x in declaration["supported"]
                     if path == "runtime" and declaration["provider"] == "runtime_target"
                     and x["kind"] == "constant" and x["name"] in ("GOARCH", "GOOS")}
            seen_extra = set()
            got_counts = {}
            for key, unit in represented.items():
                if key[0] != owner_id:
                    continue
                if key[1] in extra:
                    req(unit["phase"] == "static_read", "different actual represented runtime target source value")
                    seen_extra.add(key[1])
                else:
                    phase = unit["phase"]
                    got_counts[phase] = got_counts.get(phase, 0) + 1
            req(got_counts == want_counts and seen_extra == extra,
                "different actual represented source effect phase census: " + path)
        require_refs(sidecar["unrepresented"], omitted, "unrepresented effect roster")
        require_refs(sidecar["static_read"], [k for k in represented if effects[k]["phase"] == "static_read"], "static-read roster")
        require_refs(sidecar["lazy"], [k for k in represented if effects[k]["phase"] == "lazy"], "lazy roster")
        req(set(task_refs) == {k for k, unit in effects.items() if unit["phase"] == "task"}
            and len(task_refs) == len(set(task_refs)), "source-only or missing effects masquerade as native task")
        omissions = unique(policy["native_task_group_omissions"], lambda x: x["package"], "manifest native omission group")
        actual_omissions = {}
        actual_represented_task_owners = []
        for row in task_rows:
            owner, task = by_id[row["owner"]], row["actual_linked_task"]
            path = owner["path"]
            keys = [ref_key(x) for x in row["ordered_effect_units"]]
            omitted_keys = [k for k in keys if k in omitted]
            if omitted_keys:
                req(len(keys) == len(omitted_keys) == 1 and path in omissions and path not in GENERATED,
                    "different actual explicit whole native omitted group")
                k = keys[0]
                declaration = omissions[path]
                group = {"Domain": "go2rust-fixed-linked-native-omission-group/v1", "Path": path,
                         "SourceSHA": owner["source_sha256"], "NativeReceiptSHA": sidecar["native_receipt_sha256"],
                         "BinarySHA": BINARY_SHA, "Task": task}
                digest = sha(compact(group))
                fields = ("file", "offset", "kind", "name", "disposition", "phase", "reason")
                source_census = sha(compact([{name: row[name] for name in fields} for row in policy_owners[path]["effects"]]))
                group_fields = ("package", "task_symbol", "native_task_sha256", "reason")
                group_policy_sha = sha(compact({name: declaration[name] for name in group_fields}))
                proof = sha(compact([SOURCE_SHA, sidecar["manifest_sha256"], owner["source_sha256"],
                                     source_census, group_policy_sha, digest, sidecar["observer_scope_sha256"],
                                     "actual native linked task-group explicitly omitted under complete fixed observer scope"]))
                observer = sha(compact([sidecar["observer_scope_sha256"], proof, path, declaration["reason"]]))
                req(declaration["task_symbol"] == task["symbol"] and declaration["native_task_sha256"] == sha(compact(task))
                    and effects[k]["native_task_group_sha256"] == digest and k[1] == "native-linked-task-group:" + digest
                    and effects[k]["reason"] == declaration["reason"] and effects[k]["proof_sha256"] == proof
                    and effects[k]["observer_sha256"] == observer,
                    "different actual immutable native task-group origin")
                actual_omissions[path] = k
            else:
                actual_represented_task_owners.append(path)
        req(set(actual_omissions) == set(omissions) and len(actual_omissions) == 55
            and set(actual_omissions) & set(local_specs) == LOCAL_OMITTED_TASKS
            and actual_represented_task_owners == REPRESENTED_TASK_OWNERS,
            "different actual represented vs explicit omitted native group roster")
        req(all(not unit.get("native_task_group_sha256") for k, unit in omitted.items() if unit["phase"] != "task"),
            "non-native source omission claims actual linked group")
        static = require_refs(sidecar["static"], [k for k in represented if effects[k]["phase"] == "static"], "represented static roster")
        req([by_id[k[0]]["path"] for k in static] == [PAGER, PAGER, READONLY],
            "different actual pure static source dependency order (not native task order)")
        expected_actions = static + [k for k in task_refs if k in represented]
        actions = sidecar["represented_startup_actions"]
        req([ref_key(row) for row in actions] == expected_actions and len(actions) == len(set(expected_actions)),
            "different actual represented startup action sequence")
        req(sidecar["root_rust"] == "src/main.rs", "different actual Rust command root")
        body = raw(generated / "src/main.rs")
        header = b"fn main() {\n"
        req(body.count(header) == 1, "different unique emitted command entry")
        start = body.index(header) + len(header)
        ancestry = {}
        for owner in by_id.values():
            deps = set(owner["imports"])
            req(all(dep in ancestry for dep in deps), "different actual source prerequisite order")
            ancestry[owner["id"]] = deps | set().union(*(ancestry[dep] for dep in deps))
        completed = set()
        for action in actions:
            key = ref_key(action)
            unit = effects[key]
            region = source_slice(body, action["rust_start"], action["rust_end"], "startup action")
            req(action["rust_start"] == start and sha(region) == action["rust_sha256"]
                and action["action"] == unit["action"]
                and len({ref_key(x) for x in unit["after"]}) == len(unit["after"])
                and all(ref_key(x) in completed and (x["owner"] == key[0] or x["owner"] in ancestry[key[0]])
                        for x in unit["after"]),
                "different actual represented physical startup action or prerequisite")
            if action["action"].startswith("resource-error-root-"):
                role = action["action"].removeprefix("resource-error-root-")
                req(role in ROOT_ERRORS and region == ("    crate::go_manual_resource_errors::init_" + role + "();\n").encode(),
                    "different real source-owned static resource action")
            if action["action"].startswith("local-init-symbol-"):
                symbol = action["action"].removeprefix("local-init-symbol-")
                req(re.fullmatch(rb"    crate::ir_pkg_[0-9]+_[A-Za-z0-9_]+::s_" + symbol.encode() + rb"_[A-Za-z0-9_]+\(\);\n", region),
                    "different actual generated local startup symbol call")
            completed.add(key)
            start = action["rust_end"]
        # The actual ordinary emitter mangles the checked names as g_main.
        # Join the unique final invocation to its real selected command module,
        # wrapper export, and already authenticated original Go counterpart.
        invocation = re.fullmatch(rb"    crate::(ir_pkg_[0-9]+_g_main)::(s_[0-9]+_g_main)\(\);\n}\n", body[start:])
        req(invocation is not None, "different actual command call after complete represented startup")
        module, symbol = invocation.groups()
        main_file = MAIN.removeprefix("treedb.dev/") + "/main.go"
        module_number = sorted(GENERATED).index(MAIN) + 1
        source_number = 1 + sum(len(selected[x]["go_files"]) for x in sorted(GENERATED)[:module_number - 1])
        req(selected[MAIN]["go_files"] == ["main.go"] and main_file in counterparts
            and module == ("ir_pkg_%d_g_main" % module_number).encode()
            and body[:body.index(header)].count(b"pub mod " + module + b";\n") == 1,
            "different actual selected command source or module")
        module_file = raw(generated / relative("src/" + module.decode("ascii") + ".rs"))
        source_module = ("source_%d" % source_number).encode()
        counterpart_path = counterparts[main_file]
        req(counterpart_path.startswith("src/"), "different actual command counterpart path")
        wrapper = (b'#[path = "' + counterpart_path.removeprefix("src/").encode() + b'"]\nmod ' + source_module
                   + b";\npub use self::" + source_module + b"::" + symbol + b";\n")
        req(module_file == wrapper, "different actual command wrapper and export")
        command_body = raw(generated / relative(counterpart_path))
        counterpart_header = ("// Typed Go source counterpart: " + main_file + "\n").encode()
        declaration = b"pub fn " + symbol + b"() -> () {\n"
        req(command_body.startswith(counterpart_header + declaration)
            and command_body.count(declaration) == 1,
            "different actual selected command function in original counterpart")
        return by_path, by_id, effects, task_by_owner, actual_omissions, static, actions


    def physical_operation_sites(generated, source_root, selected, counterparts, sidecar):
        files, file_packages = {}, {}
        for package in sorted(GENERATED):
            for name in selected[package]["go_files"]:
                source_path = (Path(selected[package]["dir"]) / name).relative_to(source_root).as_posix()
                files[source_path] = len(files) + 1
                file_packages[source_path] = package
        rust_to_go = {path: name for name, path in counterparts.items()}
        action_owner = {x["id"]: x["path"] for x in sidecar["owners"]}
        local_actions = {}
        static_refs = {ref_key(x) for x in sidecar["static"]}
        readonly_static_symbol = None
        for action in sidecar["represented_startup_actions"]:
            prefix = "local-init-symbol-"
            if action["action"].startswith(prefix):
                symbol = int(action["action"].removeprefix(prefix))
                local_actions[symbol] = action_owner[action["owner"]]
                if ref_key(action) in static_refs and local_actions[symbol] == READONLY:
                    req(readonly_static_symbol is None, "different actual singleton readonly static source group")
                    readonly_static_symbol = symbol
        req(readonly_static_symbol is not None, "missing actual readonly generated static source group")
        req(set(files) == set(counterparts), "different exact generated IR source-file roster")
        root_page_source = source_slice(raw(source_root / DECODER_FILE), ROOT_PAGE_START, ROOT_PAGE_END, "original root-page validator")
        req(sha(root_page_source) == ROOT_PAGE_SHA, "different actual original private root-page validation source")
        root_get = re.findall(rb"\bp\.Get\([A-Za-z_][A-Za-z0-9_]*\)", root_page_source)
        req(len(root_get) == 1, "different actual original root-page Pager.Get call source")
        root_get = root_get[0].decode("ascii")
        forwards_expected = [
            ("loadDurableRootRecordV1(p, meta, physicalPageCount)", PROBE_FILE),
            ('probeBTreeRootPage(p, slot, "user", rec.userRootPageID, limit)', PROBE_FILE),
            ('probeBTreeRootPage(p, slot, "system", rec.systemRootPageID, limit)', PROBE_FILE),
            ("validateBTreeRootPage(p, rootPageID, pageLimit)", PROBE_FILE),
        ]
        resource_expected = {
            "manual-resource-open": [("pager.OpenReadOnly(indexPath, defaultChunkSize)", PROBE_FILE)],
            "manual-resource-open-store": [("pager.OpenReadOnly(indexPath, defaultChunkSize)", PROBE_FILE)],
            "manual-resource-set_verify": [("p.SetVerifyOnRead(true)", PROBE_FILE)],
            "manual-resource-count": [("p.PageCount()", PROBE_FILE)],
            "manual-resource-get": [("p.Get(slot)", PROBE_FILE), ("p.Get(meta.RootRecordPageID)", DECODER_FILE),
                                    (root_get, DECODER_FILE)],
            "manual-resource-close": [("p.Close()", PROBE_FILE)],
            "manual-resource-forward-receiver": forwards_expected,
            "manual-resource-forward-invoke": forwards_expected,
        }
        for role in ("set_verify", "count", "get", "close"):
            resource_expected["manual-resource-" + role + "-receiver"] = resource_expected["manual-resource-" + role][:]
        sites = sidecar["emitted_operation_sites"]
        physical = unique(sites, lambda row: (row["caller_symbol"], row["block"], row["instruction"]), "physical emitted IR site")
        req(list(physical) == sorted(physical), "different canonical actual physical operation order")
        source_bodies, rust_bodies, funcs, ranges, roles, resource_actual = {}, {}, {}, {}, {}, {}
        decoder_callers, root_page_callers = set(), set()
        constructor_stores = {}
        for site in sites:
            go_file, rust_file, caller = site["go_file"], site["rust_file"], site["caller_rust_symbol"]
            req(go_file in counterparts and rust_file in rust_to_go
                and type(site["caller_symbol"]) is int and site["caller_symbol"] > 0
                and type(site["caller_instance"]) is int and site["caller_instance"] > 0
                and caller.startswith("s_" + str(site["caller_symbol"]) + "_"),
                "different actual source counterpart/operation caller")
            if rust_file != counterparts[go_file]:
                # A single real original package InitOwner can contain an
                # initializer from another physical source file. Cross-file
                # placement is allowed only for its actual represented local
                # startup action in the same canonical generated package.
                req(local_actions.get(site["caller_symbol"]) == file_packages[go_file] ==
                    file_packages[rust_to_go[rust_file]], "different actual cross-file initializer owner")
            if go_file not in source_bodies:
                source_bodies[go_file] = raw(source_root / relative(go_file))
            if rust_file not in rust_bodies:
                body = raw(generated / relative(rust_file))
                rust_bodies[rust_file] = body
                methods = list(re.finditer(rb"(?m)^pub fn (s_[0-9]+_[A-Za-z0-9_]+)\(", body))
                funcs[rust_file] = {}
                for j, method in enumerate(methods):
                    name = method.group(1).decode("ascii")
                    upper = methods[j + 1].start() if j + 1 < len(methods) else len(body)
                    # Each actual ordinary emitter function is appended as
                    # one string, with no nested public IR function. The
                    # intervening CFG blocks have unindented braces: use
                    # the exact next function header, not the first brace.
                    req(name not in funcs[rust_file] and body[method.start():upper].endswith(b"}\n"),
                        "different actual emitted function interval")
                    funcs[rust_file][name] = (method.start(), upper)
            source, body = source_bodies[go_file], rust_bodies[rust_file]
            span, instr = site["go_span"], site["instruction_span"]
            req(set(span) == set(instr) == {"File", "Start", "End"}
                and span["File"] == instr["File"] == files[go_file]
                and 0 <= instr["Start"] <= instr["End"] <= len(source),
                "different precise original operation and IR instruction span")
            expression = source_slice(source, span["Start"], span["End"], "original selected operation")
            emitted = source_slice(body, site["rust_start"], site["rust_end"], "physical selected operation")
            req(sha(emitted) == site["rust_sha256"] and caller in funcs[rust_file],
                "different physical selected operation bytes or caller")
            first, last = funcs[rust_file][caller]
            req(first <= site["rust_start"] < site["rust_end"] <= last,
                "emitted operation lies outside its actual Rust caller")
            ranges.setdefault(rust_file, []).append((site["rust_start"], site["rust_end"]))
            role = site["role"]
            roles[role] = roles.get(role, 0) + 1
            if role == "errors-new-init-store":
                package = file_packages[go_file]
                req(local_actions.get(site["caller_symbol"]) == package,
                    "different actual original global error constructor Store owner")
                if package == READONLY:
                    req(site["caller_symbol"] == readonly_static_symbol,
                        "readonly constructor Store not in its actual represented static InitOwner")
                constructor_stores[package] = constructor_stores.get(package, 0) + 1
            if go_file == DECODER_FILE and DECODER_START <= span["Start"] < span["End"] <= DECODER_END:
                req(caller.endswith("_loadDurableRootRecordV1"), "original private decoder site has a different generated caller")
                decoder_callers.add(caller)
            if go_file == DECODER_FILE and ROOT_PAGE_START <= span["Start"] < span["End"] <= ROOT_PAGE_END:
                req(caller.endswith("_validateBTreeRootPage"), "original private root-page site has a different generated caller")
                root_page_callers.add(caller)
            if role.startswith("manual-resource-"):
                req(role in resource_expected, "unowned actual resource operation role")
                resource_actual.setdefault(role, []).append((expression.decode("utf-8"), go_file))
                if go_file == DECODER_FILE:
                    target_caller = ("loadDurableRootRecordV1" if DECODER_START <= span["Start"] < DECODER_END
                                     else "validateBTreeRootPage")
                    req((target_caller == "loadDurableRootRecordV1" and span["End"] <= DECODER_END)
                        or ROOT_PAGE_START <= span["Start"] < span["End"] <= ROOT_PAGE_END,
                        "different original private resource call region")
                else:
                    req(go_file == PROBE_FILE, "different exact authored resource observer source")
                    target_caller = ("probeBTreeRootPage" if expression.startswith(b"validateBTreeRootPage(")
                                     else "ProbeBTreeRootPages")
                req(caller.endswith("_" + target_caller), "different actual resource operation caller")
                direct = role.removeprefix("manual-resource-")
                if direct in RESOURCE_IDS:
                    req(("crate::manual_resource_" + direct + "::call(").encode() in emitted,
                        "resource invocation did not enter its exact ABI bridge")
                elif role != "manual-resource-forward-invoke":
                    req(b"crate::manual_resource_" not in emitted,
                        "resource sampling/store re-invokes a hand implementation")
        for bounds in ranges.values():
            ordered = sorted(bounds)
            req(all(a[1] <= b[0] for a, b in zip(ordered, ordered[1:])), "overlapping physical operation spans")
        req(set(resource_actual) == set(resource_expected)
            and all(sorted(resource_actual[k]) == sorted(v) for k, v in resource_expected.items())
            and sum(len(v) for v in resource_actual.values()) == 22,
            "different actual source resource, sample, store and forward site census")
        req(constructor_stores == {PAGE: 6, READONLY: 9, NODE: 12}, "different actual original generated error-root Store census")
        req(len(decoder_callers) == len(root_page_callers) == 1,
            "missing original private root-record/root-page generated callers")
        decoder, root_page = next(iter(decoder_callers)), next(iter(root_page_callers))
        target_probe = [name for name in funcs[counterparts[PROBE_FILE]] if name.endswith("_probeBTreeRootPage")]
        req(len(target_probe) == 1, "missing actual ordinary generated forwarding caller")
        target_symbols = {"loadDurableRootRecordV1": decoder, "validateBTreeRootPage": root_page,
                          "probeBTreeRootPage": target_probe[0]}
        # Bind each original direct forwarding call to its actual
        # sampled pointer and single generated invocation. The authored
        # source has three calls in the original owner (one decoder,
        # two independent root probes) and one nested call through the
        # probe's original p formal. Numeric IR IDs come only from
        # actual receipt rows, never a guessed emission order.
        def forward_key(row):
            span = row["go_span"]
            return row["go_file"], span["File"], span["Start"], span["End"]

        def caller_key(row):
            return row["caller_symbol"], row["caller_instance"], row["caller_rust_symbol"]

        forwards = unique([row for row in sites if row["role"] == "manual-resource-forward-invoke"],
                          forward_key, "actual original forwarded call")
        samples = unique([row for row in sites if row["role"] == "manual-resource-forward-receiver"],
                         forward_key, "actual original forwarded sampled pointer")
        req(len(forwards) == 4 and set(forwards) == set(samples),
            "different actual original ordinary forwarded resource call roster")
        opens = [row for row in sites if row["role"] == "manual-resource-open"]
        closes = [row for row in sites if row["role"] == "manual-resource-close"]
        req(len(opens) == len(closes) == 1 and caller_key(opens[0]) == caller_key(closes[0]),
            "different actual original resource root owner")
        owner = caller_key(opens[0])
        req(owner[2].endswith("_ProbeBTreeRootPages"), "different original owner call function")
        root_targets, nested_targets = [], []
        for key, row in forwards.items():
            sample = samples[key]
            go_span = row["go_span"]
            text = source_bodies[row["go_file"]][go_span["Start"]:go_span["End"]].decode("utf-8")
            name = text.split("(", 1)[0]
            target = target_symbols[name]
            instr_span = sample["instruction_span"]
            req(caller_key(sample) == caller_key(row) and sample["block"] == row["block"]
                and sample["instruction"] < row["instruction"]
                and row["instruction_span"] == go_span
                and go_span["Start"] <= instr_span["Start"] < instr_span["End"] <= go_span["End"]
                and source_bodies[row["go_file"]][instr_span["Start"]:instr_span["End"]] == b"p",
                "different actual direct forwarded resource pointer sample and invocation")
            req(("::" + target + "(").encode() in rust_bodies[row["rust_file"]][row["rust_start"]:row["rust_end"]],
                "ordinary generated forwarding did not call its actual original local target")
            if name == "validateBTreeRootPage":
                req(row["caller_rust_symbol"] == target_symbols["probeBTreeRootPage"] and caller_key(row) != owner,
                    "different actual nested ordinary borrower and its generated caller")
                nested_targets.append(name)
            else:
                req(caller_key(row) == owner, "different actual direct forwarding owner")
                root_targets.append(name)
        req(sorted(root_targets) == ["loadDurableRootRecordV1", "probeBTreeRootPage", "probeBTreeRootPage"]
            and nested_targets == ["validateBTreeRootPage"],
            "different actual original owner-rooted forwarding graph")
        # The new explicit plain scalar Errorf role is measured in
        # the checked source preflight. Bind positive physical sites
        # to the actual original private root-page validator; do not
        # invent a count from the observer census.
        plain = [row for row in sites if row["role"] == "fmt-errorf-plain-scalar"
                 and row["go_file"] == DECODER_FILE
                 and ROOT_PAGE_START <= row["go_span"]["Start"] < row["go_span"]["End"] <= ROOT_PAGE_END]
        req(bool(plain) and all(row["caller_rust_symbol"] == root_page and
            source_bodies[row["go_file"]][row["go_span"]["Start"]:row["go_span"]["End"]].startswith(b"fmt.Errorf(")
            for row in plain), "missing actual original private root-page plain scalar Errorf emission")
        req(sha(source_slice(raw(source_root / DECODER_FILE), DECODER_START, DECODER_END, "private decoder")) == DECODER_SHA
            and sha(raw(source_root / PROBE_FILE)) == PROBE_SHA,
            "different original private decoder or explicit native observer source")
        return roles, decoder, root_page


    def check_local_manual(generated, source_root, local_manifest, counterparts, manual_verifier):
        # Reuse only the existing pinned pure bridge/token checks, never its
        # historical application, test-runner, or source selection pipeline.
        raw(Path(manual_verifier.__file__), MANUAL_HELPER_SHA)
        explicit = doc(raw(local_manifest, LOCAL_V3_SHA))
        receipt = doc(raw(generated / "go2rust-manual-adapters.json"))
        regions = doc(raw(generated / "go2rust-manual-unsafe-regions.json"))
        req(explicit["schema"] == "go2rust-manual-adapters/v3"
            and receipt["schema"] == "go2rust-manual-adapters/receipt-v2"
            and receipt["manifest_sha256"] == LOCAL_V3_SHA and receipt["manual_bodies"] == 1
            and len(receipt["adapters"]) == len(explicit["adapters"]) == 1
            and receipt["manual_initializer_actions"] == len(receipt["initializers"]) == len(explicit["initializers"]) == 2
            and regions["schema"] == "go2rust-manual-unsafe-regions/v1"
            and regions["manifest_sha256"] == LOCAL_V3_SHA
            and [r["entry"] for r in regions["omitted_declarations"]] == explicit["omissions"]
            and len(regions["omitted_declarations"]) == 10,
            "different exact original page manual/initializer/omission proof")
        body_spec, body = explicit["adapters"][0], receipt["adapters"][0]
        spec_inits = unique(explicit["initializers"], lambda x: x["variable"], "manual initializer declaration")
        init_rows = unique(receipt["initializers"], lambda x: x["variable"], "manual initializer receipt")
        req(body["function"] == body_spec["function"] == "DecodeHeader"
            and set(init_rows) == set(spec_inits) == {"nativeLittleEndian", "builderNativeLittleEndian"},
            "different original page/Node hand-owned declarations")
        for row, spec in [(body, body_spec)] + [(init_rows[v], spec_inits[v]) for v in spec_inits]:
            source = raw(source_root / relative(spec["go_file"]), spec["go_sha256"])
            req(bool(source), "missing original page source")
            original_hand = raw(local_manifest.parent / relative(spec["rust_file"]), spec["rust_sha256"])
            copied = raw(generated / relative(row["source_path"]), spec["rust_sha256"])
            wrapper = raw(generated / relative(row["wrapper_path"]), row.get("wrapper_sha256"))
            req(copied == original_hand and b"#[forbid(unsafe_code)]" in wrapper
                and "unsafe" not in manual_verifier.rust_tokens(copied.decode("utf-8")),
                "different actual explicit page hand input and generated ABI bridge")
        manual_verifier.exact_symbol_bridge(generated / relative(counterparts[body_spec["go_file"]]),
                                            body["symbol"], body["function"], body["module"])
        for row in regions["omitted_declarations"]:
            spec = row["entry"]
            source = raw(source_root / relative(spec["go_file"]), spec["go_sha256"])
            span = row["declaration"]
            req(row["role"] == "omitted_unreached" and 0 <= span["Start"] < span["End"] <= len(source),
                "different actual explicit omitted original declaration source span")
        path = receipt["readonly_runtime_path"]
        raw(generated / relative(path), receipt["readonly_runtime_sha256"])
        return receipt, regions


    def check_resource_assets(generated, source_root, capsule_manifest, policy, sidecar, by_path, effects, actions, manual_verifier):
        receipt_path = generated / "go2rust-manual-resources.json"
        receipt_raw = raw(receipt_path, sidecar["resource_receipt_sha256"])
        receipt = doc(receipt_raw)
        specs = policy["manual_resources"]
        req(len(specs) == 1, "different explicit resource manifest")
        spec = specs[0]
        req(receipt["schema"] == "go2rust-manual-resources/receipt-v2"
            and receipt.get("view_carrier_mode") == spec.get("view_carrier_mode") == "local_record_field_readonly"
            and receipt["scope"] == "explicit fixed-unit readonly snapshot; no general live mmap, fault or writer parity"
            and receipt["go_package"] == spec["package"] == PAGER
            and receipt["nominal_type"] == spec["type"] == "Pager"
            and receipt["go_file"] == spec["go_file"]
            and receipt["go_sha256"] == spec["go_sha256"] and receipt["type_sha256"] == spec["type_sha256"],
            "different actual original opaque resource type receipt")
        raw_type = raw(source_root / relative(spec["go_file"]), spec["go_sha256"])
        req(sha(source_slice(raw_type, receipt["type_start"], receipt["type_end"], "original Pager type")) == spec["type_sha256"],
            "different actual original Pager type bytes")
        operations = unique(receipt["operations"], lambda row: row["role"], "resource ABI operation")
        declarations = unique(spec["operations"], lambda row: row["role"], "resource manifest operation")
        req(set(operations) == set(declarations) == set(RESOURCE_IDS), "different exact five resource operation roles")
        resource_assets = unique(sidecar["resource_assets"], lambda row: row["path"], "resource output asset")
        expected_assets = {"src/go_native_readonly_resource.rs": "manual_resource_runtime",
                           "src/go_manual_resource_errors.rs": "manual_resource_abi_bridge",
                           "go2rust-manual-resources.json": "manual_resource_receipt"}
        for role, row in operations.items():
            op = declarations[role]
            function, declaration_id = RESOURCE_IDS[role]
            req(op["function"] == function and row["declaration_id"] == declaration_id
                and row["go_file"] == op["go_file"] and row["go_sha256"] == op["go_sha256"]
                and row["declaration_sha256"] == op["declaration_sha256"]
                and row["body_sha256"] == op["body_sha256"] and row["rust_input"] == op["rust_file"]
                and row["hand_sha256"] == op["rust_sha256"] == RESOURCE_HAND_SHA[role]
                and row["wrapper_sha256"] == RESOURCE_WRAPPER[role][1],
                "different exact original resource stable operation/source ABI receipt")
            source = raw(source_root / relative(op["go_file"]), op["go_sha256"])
            req(sha(source_slice(source, row["declaration_start"], row["declaration_end"], "resource declaration")) == op["declaration_sha256"]
                and sha(source_slice(source, row["body_start"], row["body_end"], "resource body")) == op["body_sha256"]
                and row["declaration_start"] < row["body_start"] < row["body_end"] <= row["declaration_end"],
                "different exact original resource declaration/body bytes")
            wrapper_path, hand_path = "src/manual_resource_" + role + ".rs", "src/manual_resource_" + role + "_source.rs"
            req(row["wrapper_path"] == wrapper_path and row["hand_path"] == hand_path,
                "different exact resource physical wrapper/hand paths")
            hand = raw(capsule_manifest.parent / relative(op["rust_file"]), op["rust_sha256"])
            copied = raw(generated / relative(hand_path), row["hand_sha256"])
            wrapper = raw(generated / relative(wrapper_path), RESOURCE_WRAPPER[role][1], RESOURCE_WRAPPER[role][0])
            req(copied == hand and b"#[forbid(unsafe_code)]" in wrapper
                and ('#[path = "manual_resource_' + role + '_source.rs"]').encode() in wrapper
                and b"source::invoke" in wrapper and b"pub(crate) fn call(" in wrapper
                and "unsafe" not in manual_verifier.rust_tokens(hand.decode("utf-8"))
                and (b"with_resource_ref(&receiver" in wrapper) == (role != "open")
                and (b"load_file_size()" in wrapper) == (role == "open")
                and (b"load_out_of_bounds()" in wrapper) == (role == "get"),
                "different actual resource handwritten input/generated checked ABI bridge")
            expected_assets[wrapper_path] = "manual_resource_abi_bridge"
            expected_assets[hand_path] = "manual_resource_handwritten"
        req(set(resource_assets) == set(expected_assets) and len(resource_assets) == 13,
            "different exact resource hand/runtime/bridge physical asset census")
        for path, role in expected_assets.items():
            row = resource_assets[path]
            req(row["role"] == role, "different resource physical asset role")
            raw(generated / relative(path), row["sha256"], row["bytes"])
        req(receipt["kernel_sha256"] == RESOURCE_KERNEL[1], "different independently pinned resource kernel receipt")
        kernel = raw(generated / "src/go_native_readonly_resource.rs", RESOURCE_KERNEL[1], RESOURCE_KERNEL[0])
        req("unsafe" not in manual_verifier.rust_tokens(kernel.decode("utf-8")), "different safe readonly resource runtime scope")
        error_bridge = raw(generated / "src/go_manual_resource_errors.rs", receipt["error_bridge_sha256"])
        roots = unique(receipt["error_roots"], lambda row: row["role"], "resource static error root")
        declared_roots = unique(spec["error_roots"], lambda row: row["role"], "resource static error declaration")
        req(set(roots) == set(declared_roots) == set(ROOT_ERRORS),
            "different exact static source-owned resource roots")
        root_order = []
        for role, (variable, message) in ROOT_ERRORS.items():
            row, declared = roots[role], declared_roots[role]
            req(row["variable"] == declared["variable"] == variable and row["text_sha256"] == sha(message),
                "different original resource singleton error message")
            source = raw(source_root / relative(declared["go_file"]), declared["go_sha256"])
            rhs = b"errors.New(" + json.dumps(message.decode("ascii")).encode("ascii") + b")"
            matches = list(re.finditer(rb"\b" + variable.encode() + rb"\s*=\s*" + re.escape(rhs), source))
            req(len(matches) == 1 and sha(matches[0].group()) == declared["declaration_sha256"]
                and sha(rhs) == declared["rhs_sha256"], "different actual original static error declaration/RHS")
            key = by_path[PAGER]["id"], row["unit"]
            root_order.append((declared["go_file"], matches[0].start(), key))
            effect = effects[key]
            req(row["proof_sha256"] == effect["proof_sha256"] and effect["phase"] == "static"
                and effect["disposition"] == "represented" and effect["action"] == "resource-error-root-" + role
                and len([a for a in actions if ref_key(a) == key]) == 1
                and error_bridge.count(("fn init_" + role + "()").encode()) == 1
                and error_bridge.count(("fn load_" + role + "()").encode()) == 1
                and error_bridge.count(("static ROOT_" + role.upper() + ":").encode()) == 1
                and ("new_text_error(vec![" + ", ".join(map(str, message)) + "]").encode() in error_bridge,
                "different actual once-only static resource root source/effect/action")
        req([ref_key(a) for a in actions if a["owner"] == by_path[PAGER]["id"]] ==
            [key for _, _, key in sorted(root_order)], "different original resource static source declaration order")
        return receipt



    def check_carrier_physical(generated, source_root, selected, counterparts, resource):
        carrier = resource["view_carrier"]
        logical = carrier["sites"]
        physical = resource["view_carrier_physical_sites"]
        req(carrier["go_package"] == NODE and carrier["type"] == "Node" and carrier["field"] == "data"
            and type(carrier["field_ordinal"]) is int and carrier["field_ordinal"] >= 0
            and all(type(carrier[k]) is int and carrier[k] > 0 for k in ("type_id", "values", "slots"))
            and len(logical) == len(physical) and len(logical) > 0,
            "different actual selected local record readonly view")
        key = lambda x: (x["function"], x["block"], x["index"])
        logical_keys = unique(logical, key, "checked original readonly carrier site")
        physical_keys = unique(physical, key, "actual physical readonly carrier site")
        req(list(logical_keys) == list(physical_keys), "different actual checked/physical carrier order")
        file_ids = {}
        for package in sorted(GENERATED):
            for name in selected[package]["go_files"]:
                path = (Path(selected[package]["dir"]) / name).relative_to(source_root).as_posix()
                file_ids[path] = len(file_ids) + 1
        spans, source, files, functions, role_counts = {}, {}, {}, {}, {}
        want_callers = {"construct_record_view": "NewNodeView", "receive_direct_record_result": "validateBTreeRootPage",
            "return_local_record_view": "NewNodeView", "sample_local_carrier_address": "validateBTreeRootPage",
            "form_local_carrier_scalar_method": "validateBTreeRootPage",
            "invoke_local_carrier_scalar_method": "validateBTreeRootPage", "read_disjoint_receiver_scalar": "Type",
            "store_disjoint_local_scalar": "NewNodeView"}
        roles = set(want_callers) | {"store_local_carrier", "load_local_carrier", "read_disjoint_local_scalar"}
        # These are observed source/IR ownership intervals, not a second
        # Node decoder or a reconstructed runtime/alias proof.
        for want, row in zip(logical, physical):
            exact = {k: row[k] for k in want}
            extras = set(row) - set(want)
            req(exact == want and extras == ({"caller_rust_symbol", "rust_file", "rust_start", "rust_end", "rust_sha256"}
                | ({"terminator"} if want["role"] == "return_local_record_view" else set()))
                and row.get("terminator", False) is (want["role"] == "return_local_record_view")
                and want["role"] in roles
                and type(want["function"]) is int and want["function"] > 0
                and type(want["instance"]) is int and want["instance"] > 0
                and type(want["block"]) is int and want["block"] > 0
                and type(want["index"]) is int and want["index"] >= 0,
                "different checked and emitted actual readonly carrier site")
            go_file, rust_file, caller = want["go_file"], row["rust_file"], row["caller_rust_symbol"]
            req(go_file in file_ids and go_file in counterparts and rust_file == counterparts[go_file]
                and caller.startswith("s_" + str(want["function"]) + "_"),
                "different exact physical original carrier caller and counterpart")
            if go_file not in source:
                source[go_file] = raw(source_root / relative(go_file), want["go_sha256"])
            original = source[go_file]
            go_span = want["go_span"]
            req(sha(original) == want["go_sha256"] and set(go_span) == {"File", "Start", "End"}
                and go_span["File"] == file_ids[go_file], "different original carrier source file")
            source_slice(original, go_span["Start"], go_span["End"], "actual original carrier source")
            if rust_file not in files:
                buf = raw(generated / relative(rust_file))
                files[rust_file] = buf
                methods = list(re.finditer(rb"(?m)^pub fn (s_[0-9]+_[A-Za-z0-9_]+)\(", buf))
                intervals = {}
                for j, method in enumerate(methods):
                    name = method.group(1).decode("ascii")
                    end = methods[j + 1].start() if j + 1 < len(methods) else len(buf)
                    req(name not in intervals and buf[method.start():end].endswith(b"}\n"),
                        "different actual physical carrier function intervals")
                    intervals[name] = method.start(), end
                functions[rust_file] = intervals
            buf = files[rust_file]
            emitted = source_slice(buf, row["rust_start"], row["rust_end"], "actual emitted carrier operation")
            req(sha(emitted) == row["rust_sha256"] and caller in functions[rust_file],
                "different exact emitted carrier source bytes")
            first, last = functions[rust_file][caller]
            req(first <= row["rust_start"] < row["rust_end"] <= last, "different actual carrier caller physical bounds")
            spans.setdefault(rust_file, []).append((row["rust_start"], row["rust_end"]))
            role = want["role"]
            role_counts[role] = role_counts.get(role, 0) + 1
            if role in want_callers:
                req(caller.endswith("_" + want_callers[role]), "different actual original record carrier role caller")
            if caller.endswith("_validateBTreeRootPage"):
                req(go_file == DECODER_FILE and ROOT_PAGE_START <= go_span["Start"] < go_span["End"] <= ROOT_PAGE_END,
                    "different exact original private root-page carrier source")
            elif caller.endswith("_NewNodeView"):
                req(go_file == NODE_GO and 4625 <= go_span["Start"] < go_span["End"] <= 4849,
                    "different actual original NewNodeView carrier source")
            elif caller.endswith("_Type"):
                req(go_file == NODE_GO and 6934 <= go_span["Start"] < go_span["End"] <= 6990,
                    "different actual original cached Type accessor source")
            else:
                req(False, "different ordinary original selected record carrier owner")
        for list_of_spans in spans.values():
            pairs = sorted(list_of_spans)
            req(all(a[1] <= b[0] for a, b in zip(pairs, pairs[1:])), "overlapping physical carrier operation ranges")
        req(set(want_callers) <= set(role_counts) and "store_local_carrier" in role_counts,
            "missing actual selected record construction/return/receiver/scalar operation proof")
        return role_counts

    generated, source_root = root(generated), root(source_root)
    source_snapshot, linked_metadata, native_input = map(Path, (source_snapshot, linked_metadata, native_input))
    capsule_manifest, local_v3_manifest, candidate_json = map(Path, (capsule_manifest, local_v3_manifest, candidate_json))
    native_raw = raw(source_snapshot, SOURCE_SHA, 1227501)
    linked_raw = raw(linked_metadata, LINKED_SHA, 31860)
    candidate_raw = raw(candidate_json, CANDIDATE_SHA, 15224232)
    native, linked, candidate = doc(native_raw), doc(linked_raw), doc(candidate_raw)
    input_raw, policy_raw = raw(native_input), raw(capsule_manifest)
    spec, policy = doc(input_raw), doc(policy_raw)
    req(spec["schema"] == "go2rust-fixed-native-artifact/v2" and spec["main_package"] == MAIN
        and spec["source_sha256"] == SOURCE_SHA and spec["binary_sha256"] == BINARY_SHA
        and spec["selection_sha256"] == SELECTION_SHA and spec["linked_metadata_sha256"] == LINKED_SHA
        and spec["original_manifest_sha256"] == ORIGINAL_NATIVE_SHA
        and source_snapshot == native_input.parent / relative(spec["source_file"])
        and linked_metadata == native_input.parent / relative(spec["linked_metadata_file"])
        and linked["binary_sha256"] == BINARY_SHA and linked["binary_bytes"] == 3434953
        and linked["build_path"] == MAIN and linked["go_version"] == "go1.26.3",
        "different immutable actual root-page native input envelope")
    for kind in ("selection", "source", "binary", "build_receipt", "process_receipt",
                 "input_freeze", "linked_metadata", "original_manifest"):
        size = linked["binary_bytes"] if kind == "binary" else None
        raw(native_input.parent / relative(spec[kind + "_file"]), spec[kind + "_sha256"], size)
    original = doc(raw(native_input.parent / relative(spec["original_manifest_file"]), ORIGINAL_NATIVE_SHA))
    for key in ("main_package", "process_cwd", "input_freeze_sha256", "selection_file", "selection_sha256",
                "source_file", "source_sha256", "binary_file", "binary_sha256", "build_receipt_file",
                "build_receipt_sha256", "process_receipt_file", "process_receipt_sha256",
                "linked_metadata_file", "linked_metadata_sha256"):
        req(spec[key] == original[key], "different historical native process field: " + key)
    selected, local, sources, gen_files, omitted_files, policy_owners = source_policy(source_root, native, candidate, policy)
    common, counterparts, rust_sources = generated_counterparts(generated, source_root, sources, gen_files, omitted_files)
    sidecar_raw = raw(generated / "go2rust-dependency-capsules.json")
    sidecar = doc(sidecar_raw)
    req(sidecar["manifest_sha256"] == sha(policy_raw) and sidecar["native_receipt_sha256"] == sha(input_raw),
        "different actual generated capsule and original input manifest receipt")
    by_path, by_id, effects, tasks, omissions, static, actions = linked_effects(
        generated, source_root, native, linked, spec, sidecar, selected, local, policy_owners, policy, counterparts)
    roles, decoder, root_page = physical_operation_sites(generated, source_root, selected, counterparts, sidecar)
    manual, regions = check_local_manual(generated, source_root, local_v3_manifest, counterparts, manual_verifier)
    explicit = doc(raw(local_v3_manifest, LOCAL_V3_SHA))
    req(sidecar["selected_subset_use"]["unentered_unsafe"] == explicit["omissions"]
        and sidecar["selected_subset_unsafe_body_regions"]["manual_manifest_sha256"] == manual["manifest_sha256"],
        "different exact original manual omission and final selected source observer join")
    resource = check_resource_assets(generated, source_root, capsule_manifest, policy, sidecar,
                                     by_path, effects, actions, manual_verifier)
    carrier_roles = check_carrier_physical(generated, source_root, selected, counterparts, resource)
    node_physical = node_verifier.verify_root_page_node(source_root, generated, local_v3_manifest, sidecar, source_evidence_path)
    for category in ("runtime_assets", "cargo_assets", "licenses"):
        rows = unique(sidecar[category], lambda x: x["path"], category)
        for row in rows.values():
            raw(generated / relative(row["path"]), row["sha256"], row["bytes"])
    req({(x["path"], x["role"]) for x in sidecar["cargo_assets"]} ==
        {("Cargo.toml", "cargo_manifest"), ("Cargo.lock", "cargo_lock")}
        and {(x["path"], x["role"]) for x in sidecar["runtime_assets"]} ==
        {(name, "runtime_asset") for name in ("src/go_crc32_roots.rs", "src/go_stock_crc32_roots.rs",
                                             "src/go_selected_crc32_external.rs", "src/go_selected_sha256.rs")}
        and "src/go_selected_sha256.rs" in rust_sources
        and "src/go_iter_startup.rs" in rust_sources
        and {x["path"] for x in sidecar["resource_assets"] if x["path"].endswith(".rs")} <= rust_sources,
        "different actual Cargo/runtime/hand physical output source roster")
    return {
        "schema": "treedb-root-page-emitted-physical-receipt/v1",
        "native_binary_sha256": BINARY_SHA,
        "original_source_snapshot_sha256": SOURCE_SHA,
        "candidate_sha256": CANDIDATE_SHA,
        "capsule_receipt_sha256": sha(sidecar_raw),
        "typed_ir": common,
        "generated_original_packages": sorted(GENERATED),
        "generated_original_go_counterparts": len(counterparts),
        "explicit_source_only_original_go_files": sorted(omitted_files),
        "actual_selected_owners": len(by_path),
        "inactive_type_metadata_sha256": sidecar["inactive_type_metadata_sha256"],
        "actual_linked_native_groups": len(tasks),
        "actual_explicit_omitted_native_groups": len(omissions),
        "represented_static_actions": [{"owner": by_id[x[0]]["path"], "unit": x[1]} for x in static],
        "represented_startup_actions": actions,
        "actual_physical_operation_role_counts": roles,
        "original_private_generated_decoder": decoder,
        "original_private_generated_root_page_validator": root_page,
        "actual_physical_carrier_role_counts": carrier_roles,
        "actual_node_physical_source_receipt": node_physical,
        "selected_subset_use_sha256": sidecar["selected_subset_use_sha256"],
        "manual_bodies": [x["function"] for x in manual["adapters"]],
        "manual_initializers": [x["variable"] for x in manual["initializers"]],
        "explicit_closed_command_only_omitted_declarations": len(regions["omitted_declarations"]),
        "manual_resource_operations": [x["declaration_id"] for x in resource["operations"]],
        "manual_resource_static_error_roots": resource["error_roots"],
        "required_linked_rust_sources": sorted(rust_sources),
        "native_replay": False,
        "application_run": False,
        "selected_root_claim": False,
        "root_closure_validation": False,
        "node_traversal": False,
    }
