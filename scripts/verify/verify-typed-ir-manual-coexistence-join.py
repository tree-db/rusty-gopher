"""Additional physical join for the exact ordinary local-v3/state-v2 fixture.

This consumes both independent completed source/ABI/emission proofs from
one actual translation. It does not invoke a tool, manufacture either
receipt, replace either verifier, or claim independent Go type checking.
"""
import hashlib
import re


LOCAL = "example.invalid/manualstateconsumer"
EXTERNAL = "example.invalid/extstate"
GO_SHA = "af11927aa6335326c2762b10866a50cc4f4ce078ace96dd4011b609e39952d52"
LOCAL_MANIFEST_SHA = "35c054cfb5ad4e5705c5930fcfbd0c6ae6d97fa678d4311051c4cd627b9dd928"
EXTERNAL_MANIFEST_SHA = "ea3ed41fdcca9ff23d56556c8158f40afc542b722d07837d6ed90c70cfa40cfb"


def verify_joint_coexistence(proof, owners, local_startup, regions, external_receipt, v2):
    """Check the additional shared caller, ordered rows and root action.

    The caller supplies the actual local Proof object and its verified
    owner/startup/regions results, the independently verified actual
    external state receipt, and pinned immutable v2 lexical helpers.
    The separately verified physical source inventories and linked
    dependency proofs remain required.
    """
    require = v2["require"]
    number = v2["number"]
    keys = v2["require_keys"]
    rows = v2["rows"]
    lex = proof.rust_tokens
    positions = v2["positions"]
    top_positions = v2["top_positions"]
    rust_symbol = v2["rust_symbol"]
    package_module = v2["package_module"]
    function_extent = v2["function_extent"]

    def sha(raw):
        return hashlib.sha256(raw).hexdigest()

    def generated(rel, suffix):
        return proof.selected_file(proof.generated, rel, suffix)

    source_file = proof.physical(proof.source, "main.go", ".go")
    original = source_file.read_bytes()
    require(sha(original) == GO_SHA and proof.max_file == 1 and proof.max_package == 1
            and proof.snapshot.get("main.go") == {"sha256": GO_SHA, "bytes": len(original)},
            "different actual combined local source custody")

    def source_range(span):
        fid = v2["source_span"](source_file, span, 1)
        lo, hi = number(span["Start"]), number(span["End"])
        require(fid == 1 and 0 <= lo < hi <= len(original), "different actual combined source span")
        return original[lo:hi]

    local_path = generated("go2rust-manual-adapters.json", ".json")
    external_path = generated("go2rust-external-manual-adapters.json", ".json")
    region_path = generated("go2rust-manual-unsafe-regions.json", ".json")
    startup_path = generated("go2rust-external-source-startup.json", ".json")
    local = proof.receipt
    ext = external_receipt
    startup = ext["startup"]
    require(proof.check_json(local_path) == local
            and proof.check_json(external_path) == ext
            and proof.check_json(startup_path) == startup
            and proof.manifest_rel == "manual-adapters.json"
            and proof.manifest_sha == LOCAL_MANIFEST_SHA
            and local["manifest_path"] == "manual-adapters.json"
            and local["manifest_sha256"] == LOCAL_MANIFEST_SHA
            and local["schema"] == "go2rust-manual-adapters/receipt-v2"
            and ext["manifest_path"] == "external-manual.json"
            and ext["manifest_sha256"] == EXTERNAL_MANIFEST_SHA
            and ext["schema"] == "go2rust-external-manual-adapters/receipt-v2"
            and sha(proof.physical(proof.source, "manual-adapters.json", ".json").read_bytes())
                == LOCAL_MANIFEST_SHA
            and sha(proof.physical(proof.source, "external-manual.json", ".json").read_bytes())
                == EXTERNAL_MANIFEST_SHA
            and sha(region_path.read_bytes()) == regions["receipt_sha256"],
            "different actual combined manifests or independent receipt custody")

    # Distinct roles, counts and identities. The original external
    # unsupported observer is not a local graph-negative omission.
    adapters = rows(local["adapters"])
    initializers = rows(local["initializers"])
    functions = rows(ext["manual_external_functions"])
    omissions = rows(regions["omitted_declarations"])
    unsupported = rows(startup["initialized_value"]["unsupported_observers"])
    require(number(local["manual_bodies"], 1) == len(adapters) == 1
            and number(local["manual_initializer_actions"], 1) == len(initializers) == 1
            and number(local["mixed_package_initializer_owners"], 1) == 1
            and number(ext["manual_external_initializer_count"], 1) == 1
            and number(ext["manual_external_function_count"], 1) == len(functions) == 1
            and number(ext["manual_external_call_site_count"], 1) == 3
            and len(omissions) == len(unsupported) == 1
            and adapters[0]["go_package"] == LOCAL and adapters[0]["function"] == "DecodeMark"
            and omissions[0]["role"] == "omitted_unreached"
            and omissions[0]["entry"]["package"] == LOCAL
            and omissions[0]["entry"]["function"] == "LowByte"
            and omissions[0]["entry"]["receiver_type"] == "Mark"
            and omissions[0]["entry"]["pointer"] is True
            and unsupported[0]["go_package"] == EXTERNAL
            and unsupported[0]["function"] == "Snapshot"
            and unsupported[0]["role"] == "unsupported_observer_not_implemented"
            and ext["readonly_runtime_needed"] is False,
            "different explicit combined source, manual or unsupported role counts")
    function = functions[0]
    require(function["go_package"] == EXTERNAL and function["function"] == "Value"
            and function["module"] == "manual_external_1",
            "different actual initialized external observer")

    require(set(owners) == {LOCAL} and len(rows(local["initializer_owners"])) == 1,
            "different actual combined local initializer census")
    verified = owners[LOCAL]
    owner = verified["receipt"]
    require(owner == local["initializer_owners"][0]
            and owner["package"] == LOCAL and number(owner["package_id"], 1) == 1
            and owner["package_name"] == "main" and owner["go_file"] == "main.go"
            and number(owner["file_id"], 1) == 1 and number(owner["entry_block"], 1) == 1
            and owner["rust"] == "src/go/main.rs",
            "different actual combined initializer source/rust owner")
    owner_symbol = number(owner["symbol"], 1)
    owner_instance = number(owner["instance"], 1)
    owner_name = rust_symbol(owner_symbol, "init_vars_1")
    package = package_module(1, "main")
    require(verified["name"] == owner_name and verified["module"] == package
            and verified["counterpart"] == generated(owner["rust"], ".rs"),
            "different independently bound actual initializer owner")
    initializer = initializers[0]
    require(initializer["go_package"] == LOCAL and initializer["variable"] == "nativeLittleEndian"
            and number(initializer["owner_symbol"], 1) == owner_symbol
            and number(initializer["instance"], 1) == owner_instance
            and number(initializer["init_ordinal"]) == 1 and number(initializer["id"], 1) == 1
            and number(initializer["block"], 1) == owner["entry_block"],
            "different actual explicitly local manual initializer")

    actual_rows = rows(owner["rows"])
    require(len(actual_rows) == 4 and len(verified["emitted_rows"]) == len(actual_rows),
            "different actual whole original mixed InitOrder")
    wanted = [
        ("externalBefore", "generated", b"extstate.Value(0)"),
        ("nativeLittleEndian", "manual_initializer", None),
        ("externalAfter", "generated", b"extstate.Value(1)"),
        ("combined", "generated", b"externalBefore + externalAfter"),
    ]
    for ordinal, (row, (name, role, rhs)) in enumerate(zip(actual_rows, wanted)):
        lhs = rows(row["lhs"])
        require(number(row["ordinal"]) == ordinal and row["go_file"] == "main.go"
                and row["role"] == role and number(row["manual_id"]) == (1 if ordinal == 1 else 0)
                and len(lhs) == 1 and lhs[0]["name"] == name
                and number(lhs[0]["symbol"], 1) > 0 and source_range(lhs[0]["span"]) == name.encode(),
                "different actual combined original local initializer row")
        piece = source_range(row["span"])
        if rhs is not None:
            require(piece == rhs, "different actual combined original ordinary RHS")
        else:
            require(piece.startswith(b"func() bool {") and piece.endswith(b"}()")
                    and initializer["span"] == row["span"]
                    and initializer["symbol"] == lhs[0]["symbol"],
                    "different actual manually owned original initializer RHS")

    require(local_startup == local["startup"] and len(rows(local_startup)) == 2,
            "different actual sole-local source startup roster")
    init_root, entry = local_startup
    require(init_root["package"] == entry["package"] == LOCAL
            and init_root["package_id"] == entry["package_id"] == 1
            and init_root["package_name"] == entry["package_name"] == "main"
            and init_root["kind"] == "package_initializer" and init_root["go_name"] == "init_vars_1"
            and init_root["symbol"] == owner_symbol
            and entry["kind"] == "entry" and entry["go_name"] == "main",
            "different actual local initializer/command source ownership")
    entry_symbol = number(entry["symbol"], 1)
    entry_name = rust_symbol(entry_symbol, "main")
    require(len({owner_symbol, entry_symbol, number(function["symbol"], 1),
                 number(adapters[0]["symbol"], 1), number(initializer["symbol"], 1)}) == 5,
            "different actual combined distinct source/bridge symbol identities")

    path = generated(owner["rust"], ".rs")
    raw = path.read_bytes()
    rust_tokens = lex(raw.decode("utf-8"))
    _, entry_start, entry_end = function_extent(
        rust_tokens, ["pub", "fn", entry_name, "(", ")", "-", ">", "(", ")"])
    manual_name = rust_symbol(adapters[0]["symbol"], "DecodeMark")
    manual_call = ["crate", "::", package, "::", manual_name, "("]
    local_call_sites = positions(rust_tokens, manual_call)
    require(len(local_call_sites) == 2
            and all(entry_start <= pos < entry_end for pos in local_call_sites),
            "different two ordinary local manual adapter calls in actual main")
    bridge = ["crate", "::", "manual_external_1", "::", "call", "("]
    all_sites = positions(rust_tokens, bridge)
    sites = rows(function["call_sites"])
    require(len(sites) == len(all_sites) == 3,
            "different actual combined external invocation census")
    seen_calls, seen_tokens, joined, main_instance = set(), set(), [], None
    for site in sites:
        keys(site, ("go_package", "go_file", "go_sha256", "span", "caller_symbol",
                    "caller_instance", "caller_closure", "caller_rust", "caller_rust_symbol",
                    "caller_file_id", "rust_start", "rust_end", "rust_sha256",
                    "block", "instruction", "discarded"))
        call = source_range(site["span"])
        require(call in (b"extstate.Value(0)", b"extstate.Value(1)", b"extstate.Value(2)")
                and call not in seen_calls and original.count(call) == 1
                and site["go_package"] == LOCAL and site["go_file"] == "main.go"
                and site["go_sha256"] == GO_SHA and number(site["caller_file_id"], 1) == 1
                and number(site["caller_closure"]) == 0 and site["caller_rust"] == owner["rust"]
                and site["discarded"] is False,
                "different actual combined external original source/caller")
        seen_calls.add(call)
        lo, hi = number(site["rust_start"]), number(site["rust_end"])
        require(0 <= lo < hi <= len(raw) and sha(raw[lo:hi]) == site["rust_sha256"],
                "different actual combined physical external call bytes")
        match = re.fullmatch(
            rb"(t_[1-9][0-9]*) = crate::manual_external_1::call\(\((t_[1-9][0-9]*)\)\.clone\(\)\);\n\n",
            raw[lo:hi])
        require(match is not None, "different actual sampled external argument/result statement")
        result, sample = (value.decode("ascii") for value in match.groups())
        require(result != sample, "different actual combined sampled result identity")
        piece = lex(raw[lo:hi].decode("utf-8"))
        prefix = lex(raw[:lo].decode("utf-8"))
        suffix = lex(raw[hi:].decode("utf-8"))
        first, last = len(prefix), len(prefix) + len(piece)
        calls = positions(piece, bridge)
        require(prefix + piece + suffix == rust_tokens and len(calls) == 1
                and first + calls[0] in all_sites and first + calls[0] not in seen_tokens,
                "different actual combined external statement/token range")
        seen_tokens.add(first + calls[0])
        symbol = number(site["caller_symbol"], 1)
        instance = number(site["caller_instance"], 1)
        block, instruction = number(site["block"], 1), number(site["instruction"])

        if call == b"extstate.Value(2)":
            require(symbol == entry_symbol and instance != owner_instance
                    and site["caller_rust_symbol"] == entry_name
                    and entry_start <= first < last <= entry_end,
                    "different actual ordinary main external caller")
            main_instance = instance
            continue

        ordinal = 0 if call == b"extstate.Value(0)" else 2
        row = actual_rows[ordinal]
        require(symbol == owner_symbol and instance == owner_instance and block == owner["entry_block"]
                and site["caller_rust_symbol"] == owner_name and row["role"] == "generated"
                and site["span"] == row["span"] and number(row["begin"]) < instruction
                and instruction + 2 == number(row["end"]),
                "external call differs from its actual ordinary original InitOrder row")
        row_lo, row_hi = number(row["rust_start"]), number(row["rust_end"])
        require(number(owner["rust_operations_start"]) <= row_lo < lo < hi < row_hi
                <= number(owner["rust_operations_end"])
                and sha(raw[row_lo:row_hi]) == row["rust_sha256"],
                "external call does not lie in its exact actual ordinary emitted row")
        before = lex(raw[row_lo:lo].decode("utf-8"))
        after = lex(raw[hi:row_hi].decode("utf-8"))
        require(before + piece + after == verified["emitted_rows"][ordinal]
                and len(top_positions(before, [sample, "="])) == 1
                and not positions(before, [result, "="]),
                "different actual ordered argument sampling within the ordinary emitted row")
        lhs = row["lhs"][0]
        global_name = rust_symbol(lhs["symbol"], lhs["name"])
        declaration = ["thread_local", "!", "{", "pub", "static", global_name, ":",
                       "crate", "::", "go_memory", "::", "Place", "<", "u32", ">"]
        require(len(top_positions(rust_tokens, declaration)) == 1,
                "missing actual original ordinary initialized global Place")
        store = ["(", "crate", "::", package, "::", global_name, ".", "with", "(",
                 "|", "slot", "|", "slot", ".", "clone", "(", ")", ")", ")",
                 ".", "store", "(", "(", result, ")", ".", "clone", "(", ")", ")", ";"]
        require(after == store, "actual external result not stored into its own original local global")
        joined.append({"ordinal": ordinal, "variable": lhs["name"], "symbol": lhs["symbol"],
                       "caller_symbol": symbol, "caller_instance": instance, "block": block,
                       "instruction": instruction, "source_span": site["span"],
                       "row_rust_start": row_lo, "row_rust_end": row_hi,
                       "row_rust_sha256": row["rust_sha256"],
                       "call_rust_start": lo, "call_rust_end": hi,
                       "call_rust_sha256": site["rust_sha256"], "argument": sample, "result": result})

    require(len(seen_calls) == len(seen_tokens) == len(all_sites) == 3
            and seen_tokens == set(all_sites) and main_instance is not None
            and len({owner_instance, main_instance, number(function["instance"], 1),
                     number(adapters[0]["instance"], 1)}) == 4,
            "different complete local/ordinary external caller and instance identities")
    joined.sort(key=lambda row: row["ordinal"])
    manual_row = actual_rows[1]
    require([row["ordinal"] for row in joined] == [0, 2]
            and joined[0]["instruction"] < manual_row["begin"] < manual_row["end"] <= joined[1]["instruction"]
            and joined[0]["call_rust_end"] < manual_row["rust_start"]
            < manual_row["rust_end"] < joined[1]["call_rust_start"],
            "ordinary actual external calls do not bracket the local manual initializer")

    root = generated("src/main.rs", ".rs")
    require(root == proof.root and startup["root_rust"] == "src/main.rs"
            and number(startup["due_package"], 1) == 1 and startup["due_package_path"] == LOCAL,
            "different actual combined external startup due local owner")
    root_raw = root.read_bytes()
    root_tokens = lex(root_raw.decode("utf-8"))
    action_lo, action_hi = number(startup["rust_start"]), number(startup["rust_end"])
    action = b"    crate::manual_external_startup::initialize();\n"
    require(0 <= action_lo < action_hi <= len(root_raw)
            and root_raw[action_lo:action_hi] == action
            and sha(action) == startup["rust_sha256"],
            "different actual combined dependency initialization action bytes")
    before = lex(root_raw[:action_lo].decode("utf-8"))
    action_tokens = lex(action.decode("utf-8"))
    after = lex(root_raw[action_hi:].decode("utf-8"))
    _, main_start, main_end = function_extent(root_tokens, ["fn", "main", "(", ")"])
    init_call = ["crate", "::", package, "::", owner_name, "(", ")", ";"]
    entry_call = ["crate", "::", package, "::", entry_name, "(", ")", ";"]
    require(before + action_tokens + after == root_tokens
            and len(before) == main_start and positions(root_tokens, action_tokens) == [main_start]
            and root_tokens[main_start:main_end] == action_tokens + init_call + entry_call,
            "actual dependency root must initialize once before original local InitOrder and entry")

    return {"schema": "go2rust-manual-coexistence/physical-join-v1",
            "local_manifest_sha256": LOCAL_MANIFEST_SHA, "external_manifest_sha256": EXTERNAL_MANIFEST_SHA,
            "local_receipt_sha256": sha(local_path.read_bytes()),
            "external_receipt_sha256": sha(external_path.read_bytes()),
            "local_regions_sha256": sha(region_path.read_bytes()),
            "external_startup_sha256": sha(startup_path.read_bytes()),
            "local_package": LOCAL, "initializer_owner_symbol": owner_symbol,
            "initializer_owner_instance": owner_instance, "entry_symbol": entry_symbol,
            "external_root_action": {"path": "src/main.rs", "start": action_lo,
                                     "end": action_hi, "sha256": startup["rust_sha256"]},
            "joined_ordinary_initializer_calls": joined,
            "local_manual_initializer_ordinal": 1, "local_manual_bodies": 1,
            "local_manual_initializer_actions": 1, "local_manual_call_sites": len(local_call_sites),
            "external_manual_functions": 1,
            "external_manual_initializer_actions": 1, "external_ordinary_call_sites": 3,
            "local_graph_negative_omissions": 1, "external_unsupported_observers": 1,
            "authority": "compiler actual shared graph and instruction-boundary proof; independent original source/whole-row byte spans, sampled call/store lexical linkage and startup token ordering"}
