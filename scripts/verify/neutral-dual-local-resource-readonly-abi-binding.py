#!/usr/bin/env python3
"""Pure exact ordinary readonly wrapper/physical source receipt binder.

This is not an admission checker or a process launcher. The actual prior
B ordinary typed/source/physical checker has already revalidated the whole
emitted project. Rejoin those exact normalized physical records to the
actual raw compiler receipt and actual physical Rust source for the
separate test-only ABI harness. Do not infer an operation from a name or
select arbitrary Rust text.
"""
import hashlib
import json
from pathlib import Path, PurePosixPath
import re
import stat

SCHEMA = "go2rust-neutral-readonly-snapshot-abi-binding/v1"
RECEIPT_SCHEMA = "go2rust-manual-local-resources/ordinary-receipt-v1"
HOST_SCHEMA = "go2rust-ordinary-local-resource-host/v1"
RECEIPT = "go2rust-manual-local-resources.json"
ROOT = "src/main.rs"
ROOT_ROLES = ("extent", "bounds")
SOURCE_ROOTS = {
    "extent": ("ErrExtent", "aeb6d77520463d6730c7e9a05ed1cee2f80687e225b19d2b2bed1aea77d30e67",
               "6cbc6c19eabb943efe64a242cbca654e52567b989648ad93ac5b738181c7a610", ("reader_open", "reader_get")),
    "bounds": ("ErrBounds", "5e0ebc94e649f110068509b1e6c87c58db5cecf62ed0e4c6506e46d52589180b",
               "d771c92fda98594cc057fba48b9a973446f533f97d74648f3c4108a06a1eb0eb", ("reader_get",)),
}
RUNTIMES = {
    "src/go_native_local_resource.rs": ("state_runtime", "47b0e19f3a8ca0276c5713be08cb271084aed383da28060a404a210c55a07ebc", 6909),
    "src/go_native_readonly_snapshot.rs": ("readonly_runtime", "378137f4b0780812167dc20ccd6f0db79b604065f3b61bf88e9299bfb1f9825d", 8816),
}
ACTUAL_WRAPPER_CONTRACTS = (
    ("reader_open", "construct_checked", "fresh_resource_pointer_or_canonical_source_error", ("extent",)),
    ("reader_verify", "operation_void", "scoped_void", ()),
    ("reader_count", "operation", "owned_scalar", ()),
    ("reader_get", "read_view", "same_backing_readonly_view_or_canonical_source_error", ("extent", "bounds")),
    ("reader_close", "retire", "consumed_state_successful_checked_nil_error_only", ()),
)
HAND = {
    "reader_open": ("hand/reader-open.rs", "8c50385fd80b79bcd52e979e4c98b758d6d720e6da0cda47956ed1e6eefe8140", 4586),
    "reader_verify": ("hand/reader-verify.rs", "d404ad09c66be0f1653c42610b99b6523ddb7983aa9020ed1af15825cd6f1296", 247),
    "reader_count": ("hand/reader-count.rs", "68c403e268ce3888d30bfd39d4f3f0e97ae48ed905fd2e1aeeaa7952d31e3f9d", 243),
    "reader_get": ("hand/reader-get.rs", "3eefdb3977c321231687f8b0d961f7040d1c14cf1ee3ee3edf312609e1211666", 2001),
    "reader_close": ("hand/reader-close.rs", "6173fae174b31dea41dbf6d6b34d3c82d08789b7561a0e0b00dd50d374ebf24c", 325),
}
ORIGINAL_READER_SHA = "2f228945bb851a5171985f0c0389afb13a35499314776e43b84342877ddb373b"
SYMBOL = re.compile(r"crate::[A-Za-z_][A-Za-z0-9_]*::[A-Za-z_][A-Za-z0-9_]*\Z")


def require(ok, detail):
    if not ok:
        raise RuntimeError(detail)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def relative(name):
    require(type(name) is str and name and not any(x in name for x in ("\\", "\r", "\n", "\0", ":")),
            "different canonical ABI binding file name")
    p = PurePosixPath(name)
    require(not p.is_absolute() and p.as_posix() == name and all(x not in ("", ".", "..") for x in p.parts),
            "different physical generated ABI relative path")
    return Path(*p.parts)


def raw(root, name):
    path = root / relative(name)
    require(root.is_absolute() and root.resolve(strict=True) == root
            and path.resolve(strict=True) == path and stat.S_ISREG(path.lstat().st_mode)
            and path.stat().st_size <= 128 * 1024 * 1024,
            "different canonical physical ABI binding member: " + name)
    return path.read_bytes()


def checked_json(data):
    def pairs(rows):
        out = {}
        for key, value in rows:
            require(key not in out, "duplicate actual compiler receipt key")
            out[key] = value
        return out
    result = json.loads(data, object_pairs_hook=pairs)
    require(type(result) is dict, "different actual compiler ABI receipt object")
    return result


def physical_pin(generated, inventory, linked, path, digest):
    require(path in inventory and path in linked and path.endswith(".rs"),
            "different actual necessary physical ABI source member")
    data = raw(generated, path)
    require(inventory[path] == {"bytes": len(data), "sha256": sha(data)}
            and digest == sha(data), "different actual physical ABI member hash")
    return data


def range_row(generated, inventory, linked, row, *, symbol=True, role=None, storage=None):
    path = row["rust_file"]
    require(path in inventory and path in linked and path.endswith(".rs"),
            "different actual necessary physical ABI range member")
    data = raw(generated, path)
    start, end = row["rust_start"], row["rust_end"]
    digest = row["rust_sha256"]
    require(inventory[path] == {"bytes": len(data), "sha256": sha(data)}
            and type(start) is int and type(end) is int and 0 <= start < end <= len(data)
            and digest == sha(data[start:end]), "different actual physical ABI range bytes")
    result = {"rust_path": path, "start": start, "end": end, "sha256": digest}
    if symbol:
        name = row["rust_symbol"]
        require(type(name) is str and SYMBOL.fullmatch(name) is not None,
                "different actual generated callable/root Rust symbol")
        result["symbol"] = name
    if role is not None:
        result["role"] = role
    if storage is not None:
        result["storage"] = storage
    return result, data[start:end]


def only(rows, predicate, detail):
    found = [r for r in rows if predicate(r)]
    require(len(found) == 1, detail)
    return found[0]


def exact_roles(value, roles):
    require(type(value) is list and all(type(x) is str for x in value)
            and len(value) == len(set(value)) and set(value) == set(roles),
            "different exact selected operation error-root role set")


def require_once(data, value, detail):
    require(data.count(value.encode("ascii")) == 1, detail)


def wrapper_checks(wrapper, callback_role, roots):
    # These are the exact F4635b106 wrapper conversion forms, not an
    # alternate implementation or a general Rust source recognizer.
    data = wrapper.decode("utf-8", "strict")
    require("new_text_error(" not in data and "Slice::literal(" not in data and ".to_vec(" not in data,
            "unexpected error recreation or detached borrowed buffer in actual wrapper")
    if callback_role == "reader_open":
        require_once(wrapper, "Outcome::Success(state) => (crate::go_native_local_resource::new_local_resource(state), crate::go_interface::InterfaceValue::nil()),",
                     "different actual fresh readonly constructor outcome")
        nil = "crate::go_memory::Ptr::default()"
    elif callback_role == "reader_get":
        require_once(wrapper, "Outcome::Success(view) => (crate::go_native_readonly_snapshot::materialize_readonly_view(view), crate::go_interface::InterfaceValue::nil()),",
                     "different actual consuming same-backing readonly view outcome")
        require_once(wrapper, "match crate::go_native_local_resource::with_local_resource_ref(&receiver, |sample| source::invoke(",
                     "different actual scoped sampled readonly receiver")
        nil = "crate::go_memory::Slice::default()"
    else:
        nil = None
    if nil is not None:
        for role, symbol in roots.items():
            require_once(wrapper, "Outcome::SourceError(SourceRoot::Role_" + role + ") => (" +
                         nil + ", " + symbol + ".with(|slot| slot.load())),",
                         "different actual canonical original error load and typed nil result")
        require(data.count("Outcome::SourceError(") == len(roots)
                and data.count("Outcome::Unsupported(fault) => panic!(") == 1,
                "different actual selected outcome/unsupported branch census")
    else:
        require("Outcome::SourceError(" not in data and not roots,
                "unexpected source error mapping in nil/scalar/void operation")
        if callback_role in ("reader_verify", "reader_count"):
            require_once(wrapper, "crate::go_native_local_resource::with_local_resource_ref(&receiver, |sample| source::invoke(",
                         "different actual sampled readonly state operation")
        elif callback_role == "reader_close":
            require_once(wrapper, "let state = crate::go_native_local_resource::take_local_resource_state(&receiver)",
                         "different actual same owner consumed retirement")
            require_once(wrapper, "source::invoke(state, Callbacks { _private: () })",
                         "different actual moved user retirement state")
            require_once(wrapper, "crate::go_interface::InterfaceValue::nil()",
                         "different actual successful normal close result")
        else:
            raise RuntimeError("different closed readonly operation role")


ITER_SYMBOL = "crate::go_iter_startup::initialize"
ITER_MODULE = "src/go_iter_startup.rs"
ITER_SOURCE_RECEIPT = "go2rust-stock-iter-init.json"
ITER_MAIN_LINE = b"    crate::go_iter_startup::initialize();\n"


def verified_iter_startup(generated, inventory, linked, receipt, verified):
    # The measured scope now has exactly one real previously supported
    # stock initializer. Rejoin only this fixed actual semantic and
    # physical stock proof; never infer an extra symbol from main.
    semantic_rows = receipt["host"]["stock_startup"]
    physical_rows = receipt["stock_startup_ranges"]
    require(type(semantic_rows) is list and len(semantic_rows) == 1
            and type(physical_rows) is list and len(physical_rows) == 1,
            "different actual sole selected ordinary iter startup roster")
    semantic, physical = semantic_rows[0], physical_rows[0]
    require(semantic["schema"] == "go2rust-ordinary-resource-stock-iter-startup/v1"
            and semantic["owner"] == "iter" and semantic["action"] == "private_init"
            and semantic["action_symbol"] == ITER_SYMBOL
            and semantic["private_var"] == "goexitPanicValue"
            and semantic["initializer"] == "new(int) boxed into any"
            and semantic["payload_name"] == "*int" and semantic["payload_comparable"] is True
            and semantic["payload_method_count"] == 0
            and semantic["selected_provider_dependencies"] == []
            and semantic["direct_type_use_count"] == semantic["push_operation_count"] == semantic["sort_operation_count"] == 0,
            "different actual checked ordinary iter private allocation scope")
    require(set(physical) == {"owner", "action", "main", "module", "source_receipt"}
            and physical["owner"] == "iter" and physical["action"] == "private_init",
            "different exact physical stock startup row")
    for pin, path in ((physical["module"], ITER_MODULE),
                      (physical["source_receipt"], ITER_SOURCE_RECEIPT)):
        require(set(pin) == {"path", "sha256", "bytes"} and pin["path"] == path
                and path in inventory, "different actual fixed stock source asset")
        data = raw(generated, path)
        require(inventory[path] == {"bytes": len(data), "sha256": sha(data)}
                and pin["bytes"] == len(data) and pin["sha256"] == sha(data),
                "different actual physical stock startup/source receipt bytes")
    require(ITER_MODULE in linked, "missing actual stock startup source linkage")
    source_receipt = checked_json(raw(generated, ITER_SOURCE_RECEIPT))
    stock = {"semantic": semantic, "physical": physical, "source_receipt": source_receipt}
    require(verified["stock_startup"] == stock,
            "different exact B verified actual stock startup receipt")
    main, line = range_row(generated, inventory, linked, physical["main"], symbol=False)
    require(main["rust_path"] == ROOT and line == ITER_MAIN_LINE,
            "different actual sole physical iter startup main action")
    return stock


def main_symbols(body, entry, expected, stock):
    # Actual complete original root's selected function range only. Every
    # initializer must be a real physical generated body row. The final
    # original application command is identified but never invoked.
    text = body.decode("ascii", "strict")
    lines = text.splitlines(keepends=True)
    require(len(lines) >= 3 and lines[0] == "fn main() {\n" and lines[-1] == "}\n",
            "different actual emitted command root shape")
    calls = []
    for line in lines[1:-1]:
        found = re.fullmatch(r"    (?:crate::)?([A-Za-z_][A-Za-z0-9_]*::[A-Za-z_][A-Za-z0-9_]*)\(\);\n", line)
        require(found is not None, "non-selected action in actual ordinary root sequence")
        calls.append("crate::" + found.group(1))
    require(calls and calls[-1] == entry and calls[:-1]
            and len(calls) == len(set(calls)) and calls.count(ITER_SYMBOL) == 1
            and set(calls[:-1]) == set(expected) | {ITER_SYMBOL}
            and type(stock["semantic"]["before_initializer_count"]) is int
            and calls.index(ITER_SYMBOL) == stock["semantic"]["before_initializer_count"],
            "different exact original ordinary initializer/main and actual iter action sequence")
    return [call for call in calls[:-1] if call != ITER_SYMBOL]


def bind_actual(source, generated, manifest, original, verified):
    """Build only the symbol/range binding consumed by the pinned ABI core.

    verified is the exact normalized return of B's independent whole actual
    ordinary receipt checker; that callback is re-run before and after the
    Rust-only test. The original physical compiler receipt is not replaced by
    this separate test binding.
    """
    receipt_raw = raw(generated, RECEIPT)
    receipt = checked_json(receipt_raw)
    require(receipt == original["receipt"] and type(verified) is dict
            and set(receipt) == {"schema", "input_sha256", "operations", "actual_use", "host",
                                 "assets", "physical_sites", "body_ranges", "root_ranges", "main_range", "owned_types",
                                 "stock_startup_ranges"}
            and receipt["schema"] == RECEIPT_SCHEMA
            and sha(raw(source, "manual-local-resources.json")) == receipt["input_sha256"]
            and checked_json(raw(source, "manual-local-resources.json")) == manifest,
            "different actual revalidated ordinary resource receipt/manifest")
    inventory = original["inventory"]["files"]
    linked = set(verified["required_linked_sources"])
    owned = receipt["owned_types"]
    require(owned == verified["owned_types"] and type(owned) is list and len(owned) == 2
            and [r["owner"] for r in owned] == ["reader", "inventory"]
            and [r["id"] for r in manifest["resources"]] == ["reader", "inventory"]
            and owned[0]["types"] == [] and manifest["resources"][0]["owned_types"] == []
            and len(owned[1]["types"]) == len(manifest["resources"][1]["owned_types"]) == 1,
            "different exact B verified ordinary owned private source type scope")
    parcel = owned[1]["types"][0]
    spec = manifest["resources"][1]["owned_types"][0]
    require(set(parcel) == {"type", "go_file", "go_sha256", "type_sha256", "go_span",
                            "no_independent_observer"}
            and all(parcel[k] == v for k, v in spec.items())
            and parcel["type"] == "parcel" and parcel["go_file"] == "catalog/inventory.go"
            and parcel["no_independent_observer"] is True and
            (parcel["go_span"]["Start"], parcel["go_span"]["End"]) == (200, 291),
            "different exact approved private parcel TypeSpec and no-independent-observer receipt")
    parcel_source = raw(source, parcel["go_file"])
    require(sha(parcel_source) == parcel["go_sha256"]
            and sha(parcel_source[200:291]) == parcel["type_sha256"],
            "different actual original private TypeSpec source bytes")
    body_ranges, root_ranges, main_range = (verified[x] for x in ("body_ranges", "root_ranges", "main_range"))
    require(body_ranges == receipt["body_ranges"] and root_ranges == receipt["root_ranges"]
            and main_range == receipt["main_range"]
            and type(body_ranges) is list and type(root_ranges) is list and type(main_range) is dict,
            "different actual normalized and raw physical body/root/main ranges")
    operations, roots = verified["operations"], verified["roots"]
    require(type(operations) is dict and type(roots) is dict
            and type(receipt["operations"]) is list
            and len(receipt["operations"]) == len(operations) == 9
            and len({r["role"] for r in receipt["operations"]}) == len(operations)
            and operations == {r["role"]: r for r in receipt["operations"]},
            "different independently verified actual ordinary operation map")
    host = receipt["host"]
    require(type(host) is dict and host["schema"] == HOST_SCHEMA
            and host["host_fault_policy"] == "explicit_unsupported_no_close_errno_parity"
            and type(host["error_roots"]) is list and len(host["error_roots"]) == 2
            and verified["host"] == host and verified["physical_sites"] == receipt["physical_sites"]
            and set(roots) == set(ROOT_ROLES)
            and roots == {r["source"]["role"]: r for r in host["error_roots"]},
            "different independently verified original canonical source-root map")
    startup = host["ordinary_error_initializers"]
    require(type(startup) is list and len(startup) == 3 and verified["initializers"] == startup
            and {(z["package"], z["variable"]) for z in startup} ==
            {("example.invalid/dualparcel/blocksource", "ErrExtent"),
             ("example.invalid/dualparcel/blocksource", "ErrBounds"),
             ("example.invalid/dualparcel/catalog", "errInventory")}
            and len({z["symbol"] for z in startup}) == 3
            and len({z["constructor_symbol"] for z in startup}) == 1,
            "different actual original ordinary InitOrder error constructors")
    assets = receipt["assets"]
    require(type(assets) is list and len(assets) == len({a["path"] for a in assets}),
            "different actual resource runtime asset roster")
    for path, (role, digest, size) in RUNTIMES.items():
        asset = only(assets, lambda r: r["path"] == path, "missing exact actual readonly resource runtime")
        require(asset == {"path": path, "role": role, "sha256": digest, "bytes": size}
                and len(physical_pin(generated, inventory, linked, path, digest)) == size,
                "different exact previously reviewed readonly/state runtime bytes")
    root_rows = []
    checked_error_methods = set()
    for role in ROOT_ROLES:
        source_root = roots[role]
        variable, declaration_hash, rhs_hash, root_ops = SOURCE_ROOTS[role]
        original_root = source_root["source"]
        require(source_root["owner"] == "reader" and original_root["role"] == role
                and original_root["variable"] == variable
                and original_root["go_file"] == "blocksource/read.go"
                and original_root["go_sha256"] == ORIGINAL_READER_SHA
                and original_root["declaration_sha256"] == declaration_hash
                and original_root["rhs_sha256"] == rhs_hash
                and type(source_root["symbol"]) is int and source_root["symbol"] > 0
                and type(source_root["error_method"]) is int and source_root["error_method"] > 0,
                "different original readonly canonical error root declaration/role")
        checked_error_methods.add(source_root["error_method"])
        exact_roles(source_root["operation_roles"], root_ops)
        started = only(startup, lambda z: z["variable"] == variable and
                        z["package"] == "example.invalid/dualparcel/blocksource",
                        "missing actual original selected error root initializer")
        for key in ("symbol", "constructor_symbol", "initializer_function", "initializer_instance",
                    "initializer_block", "initializer_store_index", "initializer_rhs_span"):
            require(source_root[key] == started[key], "different actual canonical root and InitOrder " + key)
        physical = only(root_ranges, lambda r: r["owner"] == "reader" and r["role"] == role,
                        "different exact actual selected readonly error root physical range")
        require(physical["symbol"] == source_root["symbol"],
                "different actual canonical original error global and physical root symbol")
        out, _ = range_row(generated, inventory, linked, physical, role=role, storage="thread_local_place")
        init_body = only(body_ranges, lambda r: r["kind"] == "initializer"
                         and r["function"] == started["initializer_function"]
                         and r["instance"] == started["initializer_instance"],
                         "missing actual original error root containing generated init body")
        for index_key, site_role in (("initializer_call_index", "initializer-ctor"),
                                     ("initializer_store_index", "initializer-store")):
            site = only(receipt["physical_sites"], lambda r:
                        r["function"] == started["initializer_function"]
                        and r["instance"] == started["initializer_instance"]
                        and r["block"] == started["initializer_block"]
                        and r["index"] == started[index_key]
                        and {"owner": "reader", "role": site_role} in r["roles"],
                        "different actual original selected error-root ctor/store site")
            _, region = range_row(generated, inventory, linked, site, symbol=False)
            require(site["rust_file"] == init_body["rust_file"]
                    and init_body["rust_start"] <= site["rust_start"] < site["rust_end"] <= init_body["rust_end"],
                    "different actual error-root ctor/store containing original init body")
            if site_role == "initializer-ctor":
                require_once(region, "crate::go_interface_std::new_text_error(",
                             "different actual original canonical text error factory")
                require_once(region, "crate::go_interface::MethodKey(" + str(source_root["error_method"]) + ")",
                             "different actual canonical source error method key")
            else:
                require_once(region, out["symbol"],
                             "different actual original canonical root global initializer store")
                require_once(region, ".store(", "different actual canonical root store operation")
        root_rows.append(out)
    require(len(checked_error_methods) == 1, "different canonical original Error method identity")
    root_symbols = {row["role"]: row["symbol"] for row in root_rows}
    require(len(set(root_symbols.values())) == len(ROOT_ROLES),
            "different distinct actual readonly source error globals")
    op_rows = []
    for role, mode, contract, expected_roots in ACTUAL_WRAPPER_CONTRACTS:
        row = operations[role]
        require(row["owner"] == "reader" and row["role"] == role and row["mode"] == mode
                and row["result_contract"] == contract and row["callbacks"] == []
                and row["go_file"] == "blocksource/read.go" and row["go_sha256"] == ORIGINAL_READER_SHA,
                "different actual original Reader operation/source/typed result contract")
        exact_roles(row["source_root_roles"], expected_roots)
        physical = only(body_ranges,
                        lambda r: r["kind"] == "operation" and r["owner"] == "reader" and r["role"] == role,
                        "different exact actual ordinary Reader callable body range")
        require(physical["function"] == row["function_symbol"] and physical["instance"] == row["instance"]
                and physical["rust_symbol"] == row["function_rust"],
                "different actual checked selected operation and physical generated function identity")
        out, body = range_row(generated, inventory, linked, physical, role=role)
        op_rows.append(out)
        hand_path, hand_hash, hand_bytes = HAND[role]
        original_hand = raw(source, hand_path)
        require(row["hand_input"] == hand_path and row["hand_sha256"] == hand_hash
                and len(original_hand) == hand_bytes and sha(original_hand) == hand_hash,
                "different actual original unchanged ordinary hand source")
        hand = physical_pin(generated, inventory, linked, row["hand_snapshot"], hand_hash)
        require(len(hand) == hand_bytes and hand == original_hand,
                "different actual hand snapshot bytes")
        wrapper = physical_pin(generated, inventory, linked, row["wrapper"], row["wrapper_sha256"])
        for path, asset_role, digest, size in ((row["hand_snapshot"], "hand_snapshot", hand_hash, hand_bytes),
                                               (row["wrapper"], "wrapper", row["wrapper_sha256"], len(wrapper))):
            asset = only(assets, lambda r: r["path"] == path, "missing actual selected resource asset")
            require(asset == {"path": path, "role": asset_role, "sha256": digest, "bytes": size},
                    "different actual selected wrapper/hand asset row")
        module = "manual_local_resource_" + row["owner"] + "_" + row["role"]
        require(row["wrapper"] == "src/" + module + ".rs" and
                row["hand_snapshot"] == "src/" + module + "_source.rs",
                "different actual F explicit resource module/snapshot ownership")
        require_once(body, "crate::" + module + "::call(",
                     "different original generated operation counterpart wrapper call")
        wrapper_checks(wrapper, role, {r: root_symbols[r] for r in expected_roots})
    entry_range = only(body_ranges, lambda r: r["kind"] == "entry",
                       "different exact original generated command entry body")
    entry, _ = range_row(generated, inventory, linked, entry_range)
    initializers = {}
    init_by_function = {}
    for row in body_ranges:
        if row["kind"] == "initializer":
            item, _ = range_row(generated, inventory, linked, row)
            require(item["symbol"] not in initializers and row["function"] not in init_by_function,
                    "duplicate actual original package initializer symbol")
            initializers[item["symbol"]] = item
            init_by_function[row["function"]] = item["symbol"]
    main, body = range_row(generated, inventory, linked, main_range, symbol=False)
    require(main["rust_path"] == ROOT, "different actual generated crate root entry range")
    stock = verified_iter_startup(generated, inventory, linked, receipt, verified)
    stock_main = stock["physical"]["main"]
    require(main["start"] <= stock_main["rust_start"] < stock_main["rust_end"] <= main["end"],
            "different actual stock action containing physical main range")
    order = main_symbols(body, entry["symbol"], initializers, stock)
    init_packages = stock["semantic"]["init_packages"]
    require(type(init_packages) is list
            and all(type(row["initializer_symbol"]) is int and row["initializer_symbol"] >= 0 for row in init_packages)
            and all(row["initializer_symbol"] == 0 or row["initializer_symbol"] in init_by_function
                    for row in init_packages)
            and [init_by_function[row["initializer_symbol"]] for row in init_packages
                 if row["initializer_symbol"] != 0] == order,
            "different actual checked source package initializer order")
    return {"schema": SCHEMA, "receipt_sha256": sha(receipt_raw), "main": main, "entry": entry,
            "initializers": [initializers[symbol] for symbol in order], "operations": op_rows,
            "roots": root_rows, "stock_startup": stock}
