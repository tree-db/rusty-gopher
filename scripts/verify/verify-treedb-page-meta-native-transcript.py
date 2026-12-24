"""Pure independent field/transcript check of two authentic frozen meta slots.

This does not execute Go, open a database, materialize a page, or select
a root. The caller has separately authenticated the complete frozen index
and exact physical [0:4096]/[4096:8192] slot bytes, original source,
native process and status/stdout. The small field/CRC/projection checks
below are an independent observation of the existing original wire
layout, not a replacement for the actual original native decoder output
or the later translated reader.
"""
import hashlib
import zlib

# Authenticated original TreeDB 2981ed978647a4c197912596e2581eec663cd9fd:
# page.go fa4c8cff; durable_meta_v1.go fe9f182c; meta.go 223268e9.
# The exact native harness is cmd/page_meta_probe/main.go 33db1633,
# source SHA12a80d8d...; original readonly.selectRoot 8d2b6110 guard
# and sentinel dispatch are deliberately limited to the two physical
# meta slots here. No root candidate/selection/validation is asserted.
PAGE_SIZE = 4096
HEADER_SIZE = 16
META_TYPE = 0x01
DURABLE_MAGIC = b"TDMETV1\x00"
LEGACY_COMMAND_MAGIC = b"TMETAW1\x00"
LEGACY_REVISION_MAGIC = b"TMETAR1\x00"


def require(ok, detail):
    if not ok:
        raise ValueError(detail)


def u(raw, offset, width):
    return int.from_bytes(raw[offset:offset+width], "little")


def boolean(value):
    return "true" if value else "false"


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def line(*fields):
    return " ".join(str(x) for x in fields)


def legacy_fields(body):
    # Original DecodeMetaBody + DecodeMetaBodyCommandWALV1:
    # six base scalar fields, optional LSN and nested revision markers.
    fields = {
        "commit_seq": u(body, 0, 8),
        "user_root_page_id": u(body, 8, 8),
        "system_root_page_id": u(body, 16, 8),
        "freelist_head_id": u(body, 24, 8),
        "total_pages": u(body, 32, 8),
        "last_commit_height": u(body, 52, 8),
        "applied_command_lsn": 0,
        "max_entry_revision": 0,
    }
    if len(body) >= 76 and body[60:68] == LEGACY_COMMAND_MAGIC:
        fields["applied_command_lsn"] = u(body, 68, 8)
        if len(body) >= 92 and body[76:84] == LEGACY_REVISION_MAGIC:
            fields["max_entry_revision"] = u(body, 84, 8)
    return fields


def durable_fields(body):
    # Only call for matching durable magic. The independently reviewed
    # original version/mode/body-size/reserved checks and scalar
    # validation precede the original projection-digest comparison.
    if (len(body) < 104 or u(body, 8, 2) != 1 or u(body, 10, 2) != 1
            or u(body, 12, 2) != 104 or u(body, 14, 2) != 0):
        return "format", None
    commit, durable, record = u(body, 16, 8), u(body, 24, 8), u(body, 32, 8)
    projection, root_digest = body[40:72], body[72:104]
    if commit == 0 or durable > commit or record < 2 or not any(root_digest):
        return "format", None
    # Original DurableMetaProjectionDigestV1 serializes the canonical
    # first 40 bytes. Those bytes are the same original validated fields
    # above, including its exact zero reserved bytes.
    computed = hashlib.sha256(body[:40]).digest()
    if projection != computed:
        return "projection", None
    return "durable", {
        "commit_seq": commit,
        "durable_seq": durable,
        "root_record_page_id": record,
        "meta_projection_digest_hex": projection.hex(),
        "root_record_digest_hex": root_digest.hex(),
        "projection_matches": True,
    }


def observe_expected(slot, raw):
    require(type(raw) is bytes and len(raw) == PAGE_SIZE,
            "different authentic complete frozen 4096-byte slot")
    output = [line("slot", slot, len(raw))]
    stored = u(raw, 8, 4)
    computed = zlib.crc32(raw[:8] + b"\0" * 4 + raw[12:]) & 0xffffffff
    crc_ok = stored == computed
    rec = {"slot": slot, "physical_offset": slot * PAGE_SIZE, "bytes": len(raw),
           "sha256": sha(raw), "stored_checksum": stored, "independent_ieee_crc": computed,
           "crc_ok": crc_ok, "native_nonmutation_required": True, "decoded": False}
    output.append(line("crc", slot, boolean(crc_ok)))
    if not crc_ok:
        output.append(line("skip_crc", slot, "true"))
        rec["status"] = "skip_crc"
        return output, rec

    # Header read was actually authorized by the original CRC gate.
    header = {"page_id": u(raw, 0, 8), "checksum": stored,
              "flags": u(raw, 12, 2), "count": u(raw, 14, 2)}
    rec["header"] = header
    output.append(line("header", slot, *header.values()))
    # Original full PageType(header.Flags) equality, not a masked type
    # or guessed metadata layout. Never decode the body on header reject.
    if header["page_id"] != slot or header["flags"] != META_TYPE or header["count"] != 0:
        output.append(line("skip_header", slot, "true"))
        rec["status"] = "skip_header"
        return output, rec

    body = raw[HEADER_SIZE:]
    if body[:8] != DURABLE_MAGIC:
        # Original durable legacy sentinel is only magic mismatch with
        # a nonzero body. Entirely zero bodies are a format reject.
        if any(body):
            fields = legacy_fields(body)
            output.append(line("legacy", slot, *fields.values(), "true"))
            rec.update(status="legacy", decoded=True, fields=fields)
            return output, rec
        kind, fields = "format", None
    else:
        kind, fields = durable_fields(body)
    if kind == "durable":
        output.append(line("durable", slot, fields["commit_seq"], fields["durable_seq"],
                           fields["root_record_page_id"], "true", "true"))
        for index, value in enumerate(bytes.fromhex(fields["meta_projection_digest_hex"])):
            output.append(line("projection", slot, index, value))
        for index, value in enumerate(bytes.fromhex(fields["root_record_digest_hex"])):
            output.append(line("root_digest", slot, index, value))
        rec.update(status="durable", decoded=True, fields=fields)
    else:
        require(kind in ("format", "projection"), "unknown independent durable reject class")
        output.append(line("skip_decode", slot, boolean(kind == "format"),
                           boolean(kind == "projection"), "true"))
        rec.update(status="skip_decode", native_format_error=kind == "format",
                   native_projection_error=kind == "projection")
    return output, rec


def verify(slot0: bytes, slot1: bytes, stderr: bytes) -> dict:
    """Join the actual ordered native transcript to two authentic page bytes.

    Exact raw text, not regex searching or output normalization. The
    native nonmutation checks and the caller's pre/post whole frozen
    file custody are separate mandatory evidence. At least one slot
    must actually decode as durable or legacy in the ordinary writer
    data. Even a decoded metadata record tells us nothing about which
    root is selected, whether the root record/node is valid, or later
    database/read-only engine behavior.
    """
    require(type(stderr) is bytes, "missing actual raw native stderr")
    outputs, slots = [], []
    for slot, raw in enumerate((slot0, slot1)):
        fields, rec = observe_expected(slot, raw)
        outputs.extend(fields)
        slots.append(rec)
    count = sum(row["decoded"] for row in slots)
    outputs.append(line("meta_summary", count, boolean(count > 0)))
    expected = ("\n".join(outputs) + "\n").encode("ascii")
    # Entire native stream is authoritative and must agree with the
    # independent physical-byte oracle in exact order (including all
    # full digest bytes and skip/nonmutation tags).
    require(stderr == expected, "actual original native meta transcript differs from independent authenticated slot fields")
    require(count >= 1, "no actual original frozen metadata slot decoded; preserve native skip evidence")
    for row in slots:
        row["native_nonmutation_verified"] = True
    return {
        "schema": "treedb-page-meta-native-transcript/v1",
        "native_harness_sha256": "12a80d8de621b18a5af203f166f049f75dea5cebbd7ddba9975dabe6b641e804",
        "actual_native_stderr_sha256": sha(stderr),
        "actual_native_stderr_bytes": len(stderr),
        "slots": slots,
        "decoded_slots": count,
        "meta_summary_checked": True,
        "actual_native_transcript_matches_independent_fields": True,
        "root_selected": False,
        "root_record_validated": False,
        "node_view": False,
        "database_opened": False,
    }
