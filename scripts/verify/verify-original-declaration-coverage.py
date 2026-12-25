"""Independent per-original-declaration physical coverage reconciliation.

This pure helper consumes explicit, already source-authorized normalized
checked declaration and emitted range/ownership records, never infers an
implementation from a Go counterpart filename or a Rust symbol suffix.
It independently rechecks original files/declaration regions, final Rust
files/ranges and manual input snapshots. It does not establish graph
reachability, body semantics, startup/provider authority or runtime parity.
The caller must validate complete final emitter/source/ownership custody.
"""
import hashlib
import re
import stat
from pathlib import Path, PurePosixPath

MAX_FILE_BYTES = 128 * 1024 * 1024
DECLARATION_KEYS = {"id", "kind", "go_package", "go_file", "go_sha256",
                    "declaration_start", "declaration_end", "declaration_sha256"}
RANGE_KEYS = {"rust_start", "rust_end", "declaration_id", "go_file",
              "go_start", "go_end", "go_sha256", "ownership"}
OWNERSHIP_KEYS = {"path", "role", "owner", "input", "input_role",
                  "input_sha256", "bytes", "sha256"}
ROLES = {"generated_body", "handwritten_adapter", "generated_abi_bridge"}
ID_KIND = {"go.func/v1:": "function", "go.method/v1:": "method",
           "go.type/v1:": "type", "go.init-value/v1:": "initializer"}


def require(ok, detail):
    if not ok:
        raise ValueError(detail)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def digest(value):
    return type(value) is str and re.fullmatch(r"[0-9a-f]{64}", value) is not None


def identity(value):
    return type(value) is str and value and value.strip() == value and not any(c in value for c in "\r\n\x00")


def checked_id(value):
    require(identity(value), "different actual stable declaration identity")
    for prefix, kind in ID_KIND.items():
        if value.startswith(prefix):
            rest = value[len(prefix):]
            require(rest.count("#") == 1, "different actual stable declaration identity components")
            package, name = rest.split("#")
            require(identity(package) and identity(name), "different stable original owner/name")
            return kind, package
    raise ValueError("unsupported actual stable original declaration identity")


def relative(name, suffix=None):
    require(identity(name) and not any(c in name for c in "\\:\r\n\x00"),
            "different canonical physical relative source path")
    p = PurePosixPath(name)
    require(bool(p.parts) and not p.is_absolute() and p.as_posix() == name and
            all(x not in ("", ".", "..") for x in p.parts)
            and (suffix is None or p.suffix == suffix),
            "different canonical original/emitted relative path")
    return Path(*p.parts)


def root(path):
    p = Path(path)
    require(p.is_absolute() and p.resolve(strict=True) == p and stat.S_ISDIR(p.lstat().st_mode),
            "different canonical source/output root")
    return p


def disjoint(a, b):
    return a != b and a not in b.parents and b not in a.parents


def raw_at(base, name, suffix=None):
    p = base / relative(name, suffix)
    require(p.resolve(strict=True) == p and stat.S_ISREG(p.lstat().st_mode)
            and p.stat().st_size <= MAX_FILE_BYTES, "different actual canonical regular bounded source file")
    data = p.read_bytes()
    require(len(data) <= MAX_FILE_BYTES, "oversized source file")
    return data


def interval(raw, start, end):
    require(type(start) is int and type(end) is int and 0 <= start < end <= len(raw),
            "different actual physical half-open source region")
    return raw[start:end]


def unique(rows, field, reason):
    require(type(rows) is list and all(type(x) is dict and field in x for x in rows), reason)
    result = {}
    for row in rows:
        key = row[field]
        require(identity(key) and key not in result, reason)
        result[key] = row
    return result


def verify_original_declaration_coverage(source_root, generated, declarations, counterparts,
                                         range_files, ownership_files, manual_source_root=None):
    """Check physical implementation coverage of only these original IDs.

    declarations: explicit normalized original checked/pinned declarations
      with DECLARATION_KEYS. Types remain metadata, never callable counts.
    counterparts: exact already verified original Go file -> Rust output.
    range_files: actual typedIRRustDiagnosticFile rows, with canonical
      path/full sha256/ranges using the existing normalized Range fields.
    ownership_files: actual go2rust generated-ownership file rows, or
      exactly normalized rows from independently verified capsule source
      and per-declaration manual resource receipts. This helper cannot
      invent their meaning or confer a source/operation grant.
    manual_source_root: canonical root for actual user-owned hand inputs.
      When a manual snapshot is attributed, its bytes must match this
      original input and an explicit same-owner physical ABI bridge.

    A missing original declaration mapping remains unknown. An ABI bridge
    alone is not a handwritten implementation. Unknown/out-of-scope
    declarations in a supplied actual map are never counted toward this
    explicit roster, even if their physical rows are valid.
    """
    src, out = root(source_root), root(generated)
    require(disjoint(src, out), "overlapping original source and generated output")
    hand = root(manual_source_root) if manual_source_root is not None else None
    require(hand is None or disjoint(hand, out), "manual input overlaps generated output")
    original, emitted, input_bytes = {}, {}, {}
    def get_source(name):
        if name not in original:
            original[name] = raw_at(src, name, ".go")
        return original[name]
    def get_emitted(name):
        if name not in emitted:
            emitted[name] = raw_at(out, name, ".rs")
        return emitted[name]
    def get_manual_input(name):
        require(hand is not None, "missing actual user-owned manual input root")
        if name not in input_bytes:
            input_bytes[name] = raw_at(hand, name, ".rs")
        return input_bytes[name]

    expected = unique(declarations, "id", "different explicit original declaration roster")
    require(bool(expected), "empty explicit original declaration roster")
    for dec in expected.values():
        require(set(dec) == DECLARATION_KEYS, "different normalized original declaration fields")
        kind, package = checked_id(dec["id"])
        require(kind == dec["kind"] and package == dec["go_package"] and
                digest(dec["go_sha256"]) and digest(dec["declaration_sha256"]),
                "different stable checked original declaration owner")
        go = get_source(dec["go_file"])
        require(sha(go) == dec["go_sha256"] and
                sha(interval(go, dec["declaration_start"], dec["declaration_end"])) == dec["declaration_sha256"],
                "different exact physical original declaration source")

    require(type(counterparts) is dict and all(type(k) is str and type(v) is str for k, v in counterparts.items())
            and len(set(counterparts.values())) == len(counterparts),
            "different exact actual original Go counterpart roster")
    for name, path in counterparts.items():
        relative(name, ".go")
        relative(path, ".rs")
    ownership = unique(ownership_files, "path", "different actual normalized generated ownership roster")
    for path, own in ownership.items():
        relative(path)
        require(set(own) <= OWNERSHIP_KEYS and {"path", "role", "owner", "bytes", "sha256"} <= set(own)
            and own["role"] in {"generated", "go_counterpart", "manual_wrapper", "manual_snapshot"}
            and identity(own["owner"]) and type(own["bytes"]) is int and 0 <= own["bytes"] <= MAX_FILE_BYTES
            and digest(own["sha256"]), "different normalized actual physical file ownership")
    files = unique(range_files, "path", "different emitted source-range file roster")
    by_id = {}
    for path, file in files.items():
        require(set(file) == {"path", "sha256", "ranges"} and digest(file["sha256"])
                and type(file["ranges"]) is list and path in ownership,
                "different exact emitted source-range file fields or ownership")
        rust = get_emitted(path)
        own = ownership[path]
        require(sha(rust) == file["sha256"] == own["sha256"] and len(rust) == own["bytes"],
                "different actual emitted physical file bytes or ownership")
        prior_end = 0
        for row in file["ranges"]:
            require(type(row) is dict and set(row) == RANGE_KEYS and row["ownership"] in ROLES
                    and digest(row["go_sha256"]), "different normalized checked physical declaration range")
            declaration_id = row["declaration_id"]
            kind, package = checked_id(declaration_id)
            require(kind != "type", "original type metadata attributed as callable implementation")
            rust_region = interval(rust, row["rust_start"], row["rust_end"])
            require(prior_end <= row["rust_start"], "overlapping or unordered actual emitted declaration ranges")
            prior_end = row["rust_end"]
            go = get_source(row["go_file"])
            require(sha(go) == row["go_sha256"], "different mapped original physical Go source file")
            go_region = interval(go, row["go_start"], row["go_end"])
            target = expected.get(declaration_id)
            if target is not None:
                require(row["go_file"] == target["go_file"] and row["go_sha256"] == target["go_sha256"]
                        and row["go_start"] == target["declaration_start"] and row["go_end"] == target["declaration_end"]
                        and sha(go_region) == target["declaration_sha256"],
                        "different exact original declaration range for stable mapped owner")
            role = row["ownership"]
            if own["role"] == "go_counterpart":
                require(role in {"generated_body", "generated_abi_bridge"}
                        and counterparts.get(row["go_file"]) == path
                        and own["owner"] == package and own.get("input") == row["go_file"]
                        and own.get("input_role") in {"production", "test"}
                        and own.get("input_sha256") == row["go_sha256"],
                        "different actual Go counterpart declaration ownership or role")
            elif own["role"] in {"manual_wrapper", "manual_snapshot"}:
                require((role == "generated_abi_bridge") == (own["role"] == "manual_wrapper")
                        and (role == "handwritten_adapter") == (own["role"] == "manual_snapshot")
                        and own["owner"] == declaration_id
                        and row["rust_start"] == 0 and row["rust_end"] == len(rust)
                        and digest(own.get("input_sha256")) and identity(own.get("input")),
                        "different stable per-declaration manual wrapper/snapshot ownership")
                input_raw = get_manual_input(own["input"])
                require(sha(input_raw) == own["input_sha256"]
                        and (own["role"] != "manual_snapshot" or input_raw == rust),
                        "different actual original handwritten input or copied snapshot")
            else:
                raise ValueError("unowned generated asset attributed as an original implementation")
            by_id.setdefault(declaration_id, []).append({
                **row, "rust_file": path, "rust_file_sha256": file["sha256"],
                "rust_region_sha256": sha(rust_region), "physical_file_role": own["role"]
            })

    # Verify attributed same-owner manual pairs for all supplied ranges,
    # including additional IDs not counted in this selected roster.
    for declaration_id, rows in by_id.items():
        require(len({(x["go_file"], x["go_start"], x["go_end"], x["go_sha256"]) for x in rows}) == 1,
                "same stable original declaration mapped to different physical source regions")
        actual_generated = [x for x in rows if x["ownership"] == "generated_body"]
        wrappers = [x for x in rows if x["physical_file_role"] == "manual_wrapper"]
        snapshots = [x for x in rows if x["physical_file_role"] == "manual_snapshot"]
        bridge_shells = [x for x in rows if x["physical_file_role"] == "go_counterpart"
                         and x["ownership"] == "generated_abi_bridge"]
        require(not (actual_generated and (wrappers or snapshots or bridge_shells)),
                "same original declaration attributed as both generated body and manual implementation")
        if wrappers or snapshots:
            require(len(wrappers) == len(snapshots) == 1 and len(bridge_shells) <= 1,
                    "missing or ambiguous actual per-declaration manual wrapper/snapshot pair")
            w = ownership[wrappers[0]["rust_file"]]
            m = ownership[snapshots[0]["rust_file"]]
            require(w["owner"] == m["owner"] == declaration_id and w["input"] == m["input"]
                    and w["input_sha256"] == m["input_sha256"] == m["sha256"]
                    and wrappers[0]["go_file"] == snapshots[0]["go_file"]
                    and wrappers[0]["go_start"] == snapshots[0]["go_start"]
                    and wrappers[0]["go_end"] == snapshots[0]["go_end"]
                    and wrappers[0]["go_sha256"] == snapshots[0]["go_sha256"],
                    "different exact per-declaration original source and manual input pair")
            for shell in bridge_shells:
                require(all(shell[k] == snapshots[0][k] for k in ("go_file", "go_start", "go_end", "go_sha256")),
                        "different actual original shell and manual physical declaration source")

    results = []
    for declaration_id, dec in expected.items():
        rows = by_id.get(declaration_id, [])
        if dec["kind"] == "type":
            require(not rows, "original type metadata has a callable body range")
            status = "source_type_metadata_only"
        elif any(x["ownership"] == "generated_body" for x in rows):
            status = "generated_body"
        elif any(x["ownership"] == "handwritten_adapter" for x in rows):
            status = "manual_implementation_with_bridge"
        elif rows:
            status = "bridge_only_not_implementation"
        else:
            status = "body_mapping_not_observed"
        results.append({**dec, "physical_body_status": status,
                        "physical_ranges": rows,
                        "implementation_coverage": status in {"generated_body", "manual_implementation_with_bridge"}})
    counts = {}
    for row in results:
        k = row["physical_body_status"]
        counts[k] = counts.get(k, 0) + 1
    return {
        "schema": "go2rust-independent-original-declaration-physical-coverage/v1",
        "original_declarations": results,
        "status_counts": counts,
        "original_covered_declarations": sum(x["implementation_coverage"] for x in results),
        "original_callable_declarations": sum(x["kind"] in {"function", "method"} for x in results),
        "original_covered_callable_declarations": sum(x["kind"] in {"function", "method"} and x["implementation_coverage"] for x in results),
        "additional_mapped_declarations_not_counted": sorted(set(by_id) - set(expected)),
        "source_or_provider_grant": False,
        "runtime_or_reachability_claim": False,
    }
