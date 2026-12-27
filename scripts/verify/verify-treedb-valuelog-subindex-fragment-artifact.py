#!/usr/bin/env python3
"""Verify retained original SubIndexPtrs compiler source receipt; no compiler/native/Rust execution."""
import argparse
import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import stat
import sys
import zipfile

PREVIOUS_ARTIFACT_ID = 17976959092
PREVIOUS_ARTIFACT_SIZE = 1438627
PREVIOUS_ARTIFACT_SHA = "0ceb46fd8ab45575ff96dd0e780228c01810aabebfcfaf000b8295b5903e9aaa"
PREVIOUS_RESULT_SHA = "a03e3477f28a52e688e927aae5f7e9c0de43b47daef3d09ec56e0871ddfeec40"
PREVIOUS_DIAGNOSTICS_SHA = "1db233450f21d9a1b270a1edc3b1dd4ffed7ce8fb3b26ef5abfc61e50ea2bcdb"
PREVIOUS_DIAGNOSTICS_BYTES = 9979675
PREVIOUS_COMPILER_PARENT = "5976f10348fdd8feddf0cdf45694a0cb98d62d8d"
PREVIOUS_WITNESS_HEAD = "c169a5140d52c59c3a3417ce6965fe28fd5c48fe"
PREVIOUS_WITNESS_TREE = "2f0885edfdbc0be1fc22688fc8b21a6a68fa438e"
PREVIOUS_SCRIPT_BLOB = "dbefbe6f23c771280caaa40178a0cebf88838b3c"
PREVIOUS_FAILURE = "different exact short-circuit slot zero initialization"
PREVIOUS_ROSTER_SHA = "09754bcb5190f6c96829b153ec59993d7c20d3374dd7526611e013fff1da6d78"
PREVIOUS_REJECT_DETAIL_SHA = "c4ebf4c35f3b475054397e3fb76f798ccb54be0f4c83c6e46c5daa93993f62d6"

# This is the exact old checked test harness, not code supplied by the
# artifact. Authenticate its bytes before loading only its definitions.
def digest(data):
    return hashlib.sha256(data).hexdigest()

def require(ok, why):
    if not ok:
        raise RuntimeError(why)

legacy_path = Path(__file__).resolve(strict=True).with_name("qualify-treedb-valuelog-subindex-fragment-source.py")
require(legacy_path.is_file() and not legacy_path.is_symlink(), "missing physical prior verifier")
legacy_raw = legacy_path.read_bytes()
require(hashlib.sha1(b"blob " + str(len(legacy_raw)).encode("ascii") + b"\0" + legacy_raw).hexdigest() == PREVIOUS_SCRIPT_BLOB,
        "different checked prior verifier bytes")
spec = importlib.util.spec_from_file_location("prior_subindex_source_verifier", legacy_path)
require(spec is not None and spec.loader is not None, "prior verifier unavailable")
legacy = importlib.util.module_from_spec(spec)
spec.loader.exec_module(legacy)
need = legacy.need
one = legacy.one
source_span = legacy.source_span
checked_original_declaration = legacy.checked_original_declaration
ORIGINAL_ID = legacy.ORIGINAL_ID

# Prior exact physical local-body verifier, with only its logical
# temporary type assertion corrected and explicit actual typed join
# receipt. All prior custody, operation, CFG, alias and mutant checks
# use their unchanged checked definitions from the authenticated module.
def verified_local_body_continuation(checked, receipt):
    focus = checked.get("focused_source_calls") or {}
    local = focus.get("local_body")
    need(isinstance(local, dict) and local.get("schema") == "go2rust-archive-diagnostic-focused-local-ir/v1" and
         local.get("root") == ORIGINAL_ID and local.get("startup_expanded") is False and
         local.get("emission_authority") is False and local.get("status") == "local_ir_checked" and
         not local.get("failure"), "actual original SubIndexPtrs local IR was not verified")
    checked_row = checked_original_declaration(checked["packages"], receipt)
    need(checked_row is not None and len(focus.get("bodies") or []) == 1 and
         local.get("declaration") == checked_row == focus["bodies"][0],
         "verified local IR method differs from full checked source")
    values, places, instructions, returns, calls, formals, branches, jumps, aliases = (local.get(k) for k in
        ("value_rows", "place_rows", "instruction_rows", "returns", "calls", "formal_rows", "branches",
         "jumps", "returned_receiver_descriptors"))
    need(all(isinstance(x, list) for x in (values, places, instructions, returns, calls, formals, branches, jumps, aliases)) and
         0 < len(values) == local.get("values") <= 8192 and 0 < len(places) == local.get("places") <= 8192 and
         0 < len(instructions) == local.get("instructions") <= 8192 and 0 < local.get("blocks", 0) <= 256 and
         len(returns) == 3 and len(calls) == 0 and len(formals) == 1 and len(aliases) == 1,
         "different complete original indexed method IR receipt extent")
    value_by_id = {row["id"]: row for row in values}
    place_by_id = {row["id"]: row for row in places}
    need(set(value_by_id) == set(range(1, len(values)+1)) and set(place_by_id) == set(range(1, len(places)+1)),
         "different exact method IR value or place IDs")
    receiver = local.get("receiver")
    formal = formals[0]
    need(isinstance(receiver, dict) and receiver.get("index") == -1 and receiver.get("name") == "s" and
         receiver.get("type") == "*treedb.dev/internal/valuelog.LeafFrameValuePtrSummary" and
         source_span(receiver, 2311, 2312), "different exact original typed receiver")
    need(formal.get("index") == 0 and formal.get("name") == "subIndex" and formal.get("type") == "uint8" and
         source_span(formal, 2353, 2361), "different actual original checked index formal")
    recv_symbol, needle_symbol = receiver.get("symbol"), formal.get("symbol")
    need(all(type(x) is int and x > 0 for x in (recv_symbol, needle_symbol)) and recv_symbol != needle_symbol,
         "different exact receiver/formal slot identity")
    counts, indices, producers = {}, {}, {}
    for ins in instructions:
        op, block, ix = ins.get("op"), ins.get("block"), ins.get("index")
        need(isinstance(op, str) and type(block) is int and 1 <= block <= local["blocks"] and
             type(ix) is int and ix == indices.get(block, 0) and
             all(v in value_by_id for v in ins.get("inputs", []) + ins.get("results", [])) and
             all(p in place_by_id for p in ins.get("places", [])), "invalid exact method IR instruction IDs")
        indices[block] = ix + 1
        counts[op] = counts.get(op, 0) + 1
        for v in ins["results"]:
            need(v not in producers, "nonunique physical method SSA definition")
            producers[v] = ins
    # Exact operation roster independently measured for this unchanged
    # pinned declaration (no address op_13, calls or extra storage).
    expected_operations = {"binary": 8, "const": 4, "convert": 2, "declare": 5, "is_nil": 1,
                           "len": 3, "load": 30, "store": 11, "zero": 4}
    need(counts == local.get("operations") == expected_operations, "different exact indexed method operation allowlist/roster")
    slot_symbols = {}
    for name in ("lo", "hi", "mid"):
        symbols = {p.get("symbol") for p in places if p.get("kind") == "symbol" and p.get("name") == name}
        need(len(symbols) == 1 and all(type(x) is int and x > 0 and x not in (recv_symbol, needle_symbol) for x in symbols),
             "different exact private lower-bound local slot")
        slot_symbols[name] = next(iter(symbols))
    need(len(set(slot_symbols.values())) == 3, "nonunique lower-bound local symbols")
    def slot_place(place_id, symbol=None, name=None):
        row = place_by_id.get(place_id) or {}
        return row.get("kind") == "symbol" and type(row.get("symbol")) is int and row["symbol"] > 0 and (
            symbol is None or row["symbol"] == symbol) and (
            name is None or (row.get("name") == name and row["symbol"] == slot_symbols.get(name)))
    def load_slot(value, symbol=None, name=None):
        p = producers.get(value) or {}
        return p.get("op") == "load" and len(p.get("places") or []) == 1 and slot_place(p["places"][0], symbol, name)
    def result(op):
        need(len(op.get("results") or []) == 1, "different exact single-result physical operation")
        return op["results"][0]
    def op_at(kind, start, end):
        return one([op for op in instructions if op["op"] == kind and source_span(op, start, end)],
                   "different exact method physical " + kind + " source operation")
    def load_place(place_id):
        return one([op for op in instructions if op["op"] == "load" and op.get("places") == [place_id]],
                   "different exact checked field load")
    def stores_to(name, value=None):
        return [op for op in instructions if op["op"] == "store" and len(op.get("places") or []) == 1 and
                slot_place(op["places"][0], name=name) and (value is None or op.get("inputs") == [value])]
    def branch_for(value):
        return one([row for row in branches if row.get("inputs") == [value]], "different exact source conditional branch")
    block_count = local["blocks"]
    term_blocks = set()
    jump_to = {}
    for row in branches:
        need(type(row.get("block")) is int and 1 <= row["block"] <= block_count and row["block"] not in term_blocks and
             len(row.get("targets") or []) == 2 and all(type(b) is int and 1 <= b <= block_count for b in row["targets"]) and
             len(row.get("inputs") or []) == 1 and row["inputs"][0] in value_by_id and
             value_by_id[row["inputs"][0]]["type"] in ("bool", "untyped bool"), "different typed conditional branch receipt")
        term_blocks.add(row["block"])
    for row in jumps:
        need(type(row.get("block")) is int and 1 <= row["block"] <= block_count and row["block"] not in term_blocks and
             type(row.get("target")) is int and 1 <= row["target"] <= block_count, "different actual loop jump receipt")
        term_blocks.add(row["block"])
        jump_to[row["block"]] = row["target"]
    def follows_jumps(start, target):
        seen = set()
        while start and start not in seen:
            if start == target:
                return True
            seen.add(start)
            start = jump_to.get(start)
        return False
    join_write_inventory = {}
    join_slot_types = {}
    def shared_join(left_value, right_value, left_block, right_block):
        def store_for(value):
            return one([op for op in instructions if op["op"] == "store" and op.get("inputs") == [value] and
                        len(op.get("places") or []) == 1 and slot_place(op["places"][0])],
                       "different exact short-circuit value store")
        left, right = store_for(left_value), store_for(right_value)
        symbol = place_by_id[left["places"][0]]["symbol"]
        join = jump_to.get(left["block"])
        need(left["block"] == left_block and right["block"] == right_block and
             symbol == place_by_id[right["places"][0]]["symbol"] and
             symbol not in (recv_symbol, needle_symbol, *slot_symbols.values()) and join and
             jump_to.get(right["block"]) == join, "different ordered short-circuit stores/common join")
        all_stores = [op for op in instructions if op["op"] == "store" and len(op.get("places") or []) == 1 and
                      slot_place(op["places"][0], symbol)]
        # shortCircuit declares the temporary with the exact checked
        # type of the logical expression. Go comparisons may produce
        # untyped bool. Bind the same actual type across every physical
        # store/place, declaration, zero producer and joined load.
        slot_type = place_by_id[left["places"][0]]["type"]
        declaration = one([op for op in instructions if op["op"] == "declare" and op.get("symbol") == symbol],
                          "different exact short-circuit slot declaration")
        zero = one([op for op in all_stores if len(op.get("inputs") or []) == 1 and
                    producers.get(op["inputs"][0], {}).get("op") == "zero"],
                   "different exact short-circuit slot zero initialization")
        zero_producer = producers[zero["inputs"][0]]
        need(slot_type in ("bool", "untyped bool") and
             all(place_by_id[op["places"][0]]["type"] == slot_type and value_by_id[op["inputs"][0]]["type"] == slot_type
                 for op in all_stores) and declaration.get("type") == slot_type and
             zero_producer["block"] == zero["block"] == declaration["block"] == branch_for(left_value)["block"] and
             declaration["index"] < zero_producer["index"] < zero["index"] and
             declaration["span"] == zero_producer["span"] == zero["span"] == left["span"] == right["span"] and
             len(all_stores) == 3 and left in all_stores and right in all_stores and symbol not in join_write_inventory,
             "different complete short-circuit slot typed declaration/zero/write inventory")
        join_write_inventory[symbol] = all_stores
        join_slot_types[symbol] = slot_type
        joined = one([op for op in instructions if op["block"] == join and op["op"] == "load" and
                      len(op.get("places") or []) == 1 and slot_place(op["places"][0], symbol)],
                     "different actual joined boolean load")
        need(place_by_id[joined["places"][0]]["type"] == slot_type and value_by_id[result(joined)]["type"] == slot_type,
             "different exact joined temporary result type")
        return branch_for(result(joined))
    for row in returns:
        need(type(row.get("block")) is int and 1 <= row["block"] <= block_count and row["block"] not in term_blocks and
             row.get("use_result_slots") is False and len(row.get("inputs") or []) == 1 and row["inputs"][0] in value_by_id,
             "different actual direct return receipt")
        term_blocks.add(row["block"])
    for op in instructions:
        if op["op"] == "store":
            need(op.get("places") and all(slot_place(p) and place_by_id[p].get("symbol") not in (recv_symbol, needle_symbol) for p in op["places"]),
                 "unexpected write through original receiver/formal or nonlocal storage")
        need(op["op"] not in ("address", "call", "range_init", "range_next", "map_lookup"),
             "unexpected original indexed method effect or call")
    # Exact direct receiver fields and their three indexed nested uses.
    direct_spans = [(2407, 2416), (2459, 2468), (2521, 2530), (2617, 2626), (2631, 2640), (2677, 2686)]
    record_type = "treedb.dev/internal/valuelog.LeafFrameValuePtrEntry"
    element_slice = "[]" + record_type
    result_slice = "[]treedb.dev/engine/page.ValuePtr"
    direct = {}
    all_fields = [p for p in places if p.get("kind") == "field"]
    need(len(all_fields) == 9, "actual original receiver/nested field census differs")
    for start, end in direct_spans:
        field = one([p for p in all_fields if source_span(p, start, end)], "different direct Entries source span")
        parent = place_by_id.get(field.get("parent")) or {}
        need(field.get("field_path") == [2] and field.get("type") == element_slice and parent.get("kind") == "deref" and
             load_slot(parent.get("base"), recv_symbol), "actual Entries field lacks exact receiver ancestry")
        direct[(start, end)] = field
    nested = {}
    for name, start, end, index_end, direct_end, idx, ordinal, typ in (
        ("mid", 2521, 2544, 2535, 2530, "mid", 0, "uint8"),
        ("final", 2631, 2653, 2644, 2640, "lo", 0, "uint8"),
        ("descriptor", 2677, 2695, 2690, 2686, "lo", 1, result_slice)):
        field = one([p for p in all_fields if source_span(p, start, end)], "different exact nested field source span")
        index = place_by_id.get(field.get("parent")) or {}
        root_load = load_place(direct[(start, direct_end)]["id"])
        need(field.get("field_path") == [ordinal] and field.get("type") == typ and index.get("kind") == "index" and
             index.get("type") == record_type and source_span(index, start, index_end) and
             index.get("base") == result(root_load) and load_slot(index.get("index"), name=idx),
             "different exact nested receiver field/index/slot chain")
        nested[name] = (field, index, load_place(field["id"]))
    # Nil short-circuit and counted length guards; canonical builtin
    # operations consume exactly the corresponding receiver field loads.
    receiver_nil = op_at("is_nil", 2391, 2399)
    need(receiver_nil.get("token") == "==" and len(receiver_nil["inputs"]) == 1 and load_slot(receiver_nil["inputs"][0], recv_symbol),
         "different original nil receiver predicate")
    first_len, initial_len, last_len = (op_at("len", a, b) for a, b in ((2403,2417),(2455,2469),(2613,2627)))
    for length, key in zip((first_len, initial_len, last_len), (direct_spans[0], direct_spans[1], direct_spans[3])):
        need(length.get("inputs") == [result(load_place(direct[key]["id"]))] and value_by_id[result(length)]["type"] == "int",
             "length does not observe exact receiver slice descriptor")
    nil_branch = branch_for(result(receiver_nil))
    first_field = direct[direct_spans[0]]
    first_load = load_place(first_field["id"])
    first_receiver_load = producers[place_by_id[first_field["parent"]]["base"]]
    empty = op_at("binary",2403,2422)
    need(receiver_nil["block"] == nil_branch["block"] == 1 and not any(1 in row["targets"] for row in branches) and
         not any(row["target"] == 1 for row in jumps) and
         nil_branch["targets"][1] == first_receiver_load["block"] == first_load["block"] == first_len["block"] == empty["block"] and
         first_receiver_load["index"] < first_load["index"] < first_len["index"] < empty["index"] and
         empty.get("token") == "==" and empty["inputs"][0] == result(first_len) and
         producers.get(empty["inputs"][1], {}).get("scalar_constant") == "0",
         "different initial nil guard, protected Entries dereference/load order or length predicate")
    initial_branch = shared_join(result(receiver_nil), result(empty), nil_branch["targets"][0], nil_branch["targets"][1])
    hi_initial = one(stores_to("hi", result(initial_len)), "different initial hi slot")
    lo_initial = one([op for op in stores_to("lo") if len(op["inputs"]) == 1 and
                      producers.get(op["inputs"][0], {}).get("scalar_constant") == "0"], "different initial lo slot")
    need(follows_jumps(initial_branch["targets"][1], initial_len["block"]) and
         hi_initial["block"] == lo_initial["block"] == initial_len["block"],
         "actual lower-bound initial lo/hi ordered slots differ")
    # Exact arithmetic and branch/jump geometry of the lower-bound body.
    plus, uint_cast, shift, int_cast = (
        op_at("binary",2503,2508), op_at("convert",2498,2509), op_at("binary",2498,2514), op_at("convert",2494,2515))
    need(plus.get("token") == "+" and len(plus["inputs"]) == 2 and load_slot(plus["inputs"][0], name="lo") and
         load_slot(plus["inputs"][1], name="hi") and uint_cast["inputs"] == [result(plus)] and
         value_by_id[result(uint_cast)]["type"] == "uint" and shift.get("token") == ">>" and len(shift["inputs"]) == 2 and
         shift["inputs"][0] == result(uint_cast) and producers.get(shift["inputs"][1], {}).get("scalar_constant") == "1" and
         int_cast["inputs"] == [result(shift)] and value_by_id[result(int_cast)]["type"] == "int" and
         len(stores_to("mid", result(int_cast))) == 1, "different original lower-bound midpoint arithmetic/slot")
    loop = op_at("binary",2475,2482)
    need(loop.get("token") == "<" and len(loop["inputs"]) == 2 and load_slot(loop["inputs"][0], name="lo") and
         load_slot(loop["inputs"][1], name="hi") and any(j["target"] == loop["block"] and j["block"] > loop["block"] for j in jumps),
         "different original lower-bound loop predicate/backedge")
    loop_branch = branch_for(result(loop))
    need(loop_branch["targets"][0] == plus["block"] and initial_len["block"] != loop["block"] and
         follows_jumps(jump_to.get(initial_len["block"]), loop["block"]),
         "different initialized lower-bound entry/body control edge")
    cmp = op_at("binary",2521,2555)
    need(cmp.get("token") == "<" and cmp["inputs"][0] == result(nested["mid"][2]) and load_slot(cmp["inputs"][1], needle_symbol),
         "different original midpoint SubIndex comparison")
    mid_branch = branch_for(result(cmp))
    lo_next = op_at("binary",2566,2573)
    lo_update = one(stores_to("lo", result(lo_next)), "different actual lo update")
    hi_update = one([op for op in stores_to("hi") if len(op["inputs"]) == 1 and load_slot(op["inputs"][0], name="mid")],
                    "different actual hi update")
    lo_join = jump_to.get(lo_update["block"])
    need(lo_next.get("token") == "+" and len(lo_next["inputs"]) == 2 and load_slot(lo_next["inputs"][0], name="mid") and
         producers.get(lo_next["inputs"][1], {}).get("scalar_constant") == "1" and
         lo_update["block"] == mid_branch["targets"][0] and hi_update["block"] == mid_branch["targets"][1] and
         lo_join and jump_to.get(hi_update["block"]) == lo_join and follows_jumps(lo_join, loop["block"]),
         "different original ordered midpoint branch updates/rejoined loop backedge")
    final_guard = op_at("binary",2608,2627)
    final_cmp = op_at("binary",2631,2665)
    guard_branch = branch_for(result(final_guard))
    need(loop_branch["targets"][1] == final_guard["block"] and
         final_guard.get("token") == "<" and load_slot(final_guard["inputs"][0], name="lo") and
         final_guard["inputs"][1] == result(last_len) and guard_branch["targets"][0] == nested["final"][2]["block"] and
         final_cmp.get("token") == "==" and final_cmp["inputs"][0] == result(nested["final"][2]) and
         load_slot(final_cmp["inputs"][1], needle_symbol), "different final short-circuit index/equality predicate")
    ret = one([row for row in returns if source_span(row,2670,2695)], "different original descriptor return")
    field, index, load = nested["descriptor"]
    alias = aliases[0]
    need(ret["inputs"] == [result(load)] and ret["block"] == load["block"] and
         value_by_id[result(load)]["type"] == result_slice and alias.get("field_place") == field["id"] and
         alias.get("index_place") == index["id"] and alias.get("receiver_field_place") == direct[(2677,2686)]["id"] and
         alias.get("descriptor_value") == result(load) and alias.get("return_block") == ret["block"] and
         source_span({"span": alias.get("source_span")},2677,2695), "different actual returned descriptor alias ancestry")
    final_branch = shared_join(result(final_guard), result(final_cmp), guard_branch["targets"][1], guard_branch["targets"][0])
    need(final_branch["targets"][0] == ret["block"], "true final equality branch does not return exact descriptor alias")
    # Every bound slot and both joined temporaries have the exact
    # independently identified writes, not merely a matching total.
    mid_init = one(stores_to("mid", result(int_cast)), "different exact midpoint slot")
    expected_bound_writes = {"lo": [lo_initial, lo_update], "hi": [hi_initial, hi_update], "mid": [mid_init]}
    for name, expected in expected_bound_writes.items():
        actual = stores_to(name)
        need(actual == expected or (len(actual) == len(expected) and all(op in actual for op in expected)),
             "unexpected additional/missing lower-bound local write: " + name)
    expected_symbols = set(slot_symbols.values()) | set(join_write_inventory)
    actual_store_symbols = {place_by_id[op["places"][0]]["symbol"] for op in instructions if op["op"] == "store"}
    declaration_rows = [op for op in instructions if op["op"] == "declare"]
    declarations = [op.get("symbol") for op in declaration_rows]
    expected_slot_types = {symbol:"int" for symbol in slot_symbols.values()}
    expected_slot_types.update(join_slot_types)
    need(len(join_write_inventory) == 2 and len(expected_symbols) == 5 and actual_store_symbols == expected_symbols and
         set(declarations) == expected_symbols and len(declarations) == 5 and
         all(op.get("type") == expected_slot_types[op["symbol"]] for op in declaration_rows) and
         all(p.get("type") == expected_slot_types[p["symbol"]] for p in places if p.get("kind") == "symbol" and p.get("symbol") in expected_symbols),
         "different complete private local typed declaration/write roster")
    for start, end, branch in ((2427,2437,initial_branch), (2700,2710,final_branch)):
        miss = one([row for row in returns if source_span(row,start,end)], "different nil miss return")
        val = miss["inputs"][0]
        target = branch["targets"][0 if start == 2427 else 1]
        need(value_by_id[val]["type"] == result_slice and producers.get(val, {}).get("op") == "zero" and
             follows_jumps(target, miss["block"]), "different ordered typed nil descriptor return")
    return {"checked": True, "status": "local_ir_checked", "root": ORIGINAL_ID,
            "blocks": block_count, "instructions": local["instructions"], "values": local["values"], "places": local["places"],
            "operations": counts, "receiver": receiver, "formal_rows": formals, "branches": len(branches), "jumps": len(jumps),
            "direct_receiver_fields": 6, "nested_fields": 3, "midpoint_value": result(int_cast),
            "short_circuit_slot_types": join_slot_types,
            "initial_nil_guard_load_order":{"condition_block":nil_branch["block"],"non_nil_block":first_len["block"],
                "receiver_load_index":first_receiver_load["index"],"field_load_index":first_load["index"],
                "length_index":first_len["index"],"empty_compare_index":empty["index"]},
            "returned_receiver_descriptor": alias, "startup_expanded": False, "emission_authority": False}


# Reuse all prior verifier logic and all eleven actual negative controls;
# its global local-body verifier is intentionally this precise successor.
legacy.verified_local_body = verified_local_body_continuation

PAIR_KEYS = {"profile": "profile_command", "cache": "cache_setup", "go-list": "go_list", "translate": "compiler"}
MEMBERS = {"RESULT.json", "diagnostics.json"} | {f"{label}.{stream}" for label in PAIR_KEYS for stream in ("stdout","stderr")}

def read_prior(archive):
    require(archive.stat().st_size == PREVIOUS_ARTIFACT_SIZE, "different retained artifact size")
    raw = archive.read_bytes()
    require(digest(raw) == PREVIOUS_ARTIFACT_SHA, "different retained artifact bytes")
    with zipfile.ZipFile(archive) as z:
        rows = z.infolist()
        require(len(rows) == len(MEMBERS) and {row.filename for row in rows} == MEMBERS and
                sum(row.file_size for row in rows) <= 96*1024*1024, "different retained exact bounded member inventory")
        for row in rows:
            require(not row.is_dir() and stat.S_IFMT(row.external_attr >> 16) in (0, stat.S_IFREG) and
                    0 <= row.file_size <= 64*1024*1024 and not row.flag_bits & 1, "unsafe or oversized retained member")
        data = {name:z.read(name) for name in MEMBERS}
    require(digest(data["RESULT.json"]) == PREVIOUS_RESULT_SHA, "different retained prior RESULT")
    require(len(data["diagnostics.json"]) == PREVIOUS_DIAGNOSTICS_BYTES and
            digest(data["diagnostics.json"]) == PREVIOUS_DIAGNOSTICS_SHA, "different retained compiler diagnostics")
    previous = json.loads(data["RESULT.json"])
    require(previous.get("schema") == "rg-fresh-original-valuelog-subindex-fragment/v1" and
            previous.get("compiler_parent") == PREVIOUS_COMPILER_PARENT and
            previous.get("outcome") == "probe_integrity_or_operation_failure" and previous.get("first_reason") == PREVIOUS_FAILURE and
            previous.get("compiler_stage") == "source" and previous.get("diagnostics_bytes") == PREVIOUS_DIAGNOSTICS_BYTES and
            previous.get("diagnostics_sha256") == PREVIOUS_DIAGNOSTICS_SHA and
            previous.get("native_original_executed") is False and previous.get("rust_application_built_or_executed") is False,
            "different retained first actual measurement/qualification failure")
    for label, key in PAIR_KEYS.items():
        receipt = previous[key]
        require(receipt["status"] == (2 if label == "translate" else 0), "different previously measured stage status")
        for stream in ("stdout","stderr"):
            body = data[f"{label}.{stream}"]
            require(len(body) == receipt[f"{stream}_bytes"] and digest(body) == receipt[f"{stream}_sha256"],
                    "different retained exact stage transcript")
    original, selected, reject = previous["original"], previous["selection"], previous["first_reject"]
    require(original.get("commit") == legacy.PIN and original.get("tree") == legacy.TREE and
            original.get("go_blob") == legacy.ORIGINAL_BLOB and original.get("go_file") == legacy.ORIGINAL and
            original.get("go_start") == legacy.DECL_START and original.get("go_end") == legacy.DECL_END and
            [(row["go_type"],row["go_file"],row["go_start"],row["go_end"],row["declaration_git_blob"]) for row in original["nominal_type_sources"]] == legacy.NOMINAL_TYPES and
            previous.get("reachability_additions") == {legacy.COMMAND:digest(legacy.COMMAND_BYTES)},
            "different retained original immutable declaration custody")
    require(selected["package_count"] == 209 and selected["external_module_count"] == 11 and
            selected["external_package_rows"] == 48 and previous["selected_local_tree"] ==
            {"roster_sha256":PREVIOUS_ROSTER_SHA,"selected_local_files":316,"tracked_files":315,"tracked_source_bytes":4334205},
            "different retained actual source selection custody")
    listed = legacy.stream_json(data["go-list.stdout"])
    actual_paths = [row.get("ImportPath") for row in listed]
    require(len(listed) == 209 and len(set(actual_paths)) == 209 and
            "treedb.dev/internal/valuelog" in actual_paths and "treedb.dev/cmd/rg-valuelog-subindex-fragment-source-probe" in actual_paths,
            "different retained raw selected package roster")
    require(reject.get("code") == "typed-ir-source" and digest(reject["detail"].encode()) == PREVIOUS_REJECT_DETAIL_SHA,
            "different retained ordinary source preflight boundary")
    return previous, data["diagnostics.json"]

def wrong_join_type_control(checked, original):
    wrong = copy.deepcopy(checked)
    local = wrong["focused_source_calls"]["local_body"]
    symbols = {p["symbol"] for p in local["place_rows"] if p.get("kind") == "symbol" and p.get("type") in ("bool","untyped bool")}
    row = one([row for row in local["instruction_rows"] if row["op"] == "declare" and row.get("symbol") in symbols][:1],
              "missing actual short-circuit declaration for adverse control")
    row["type"] = "int"
    return legacy.must_refuse(lambda: verified_local_body_continuation(wrong,original), "different checked joined declaration type")

def hoisted_first_entries_load_control(checked, original):
    wrong = copy.deepcopy(checked)
    local = wrong["focused_source_calls"]["local_body"]
    instructions = local["instruction_rows"]
    places = {p["id"]:p for p in local["place_rows"]}
    field = one([p for p in places.values() if p["kind"] == "field" and source_span(p,2407,2416)],
                "missing actual first Entries field for adverse control")
    load = one([op for op in instructions if op["op"] == "load" and op.get("places") == [field["id"]]],
               "missing actual first Entries load for adverse control")
    base = one([op for op in instructions if places[field["parent"]]["base"] in op.get("results",[])],
               "missing actual first receiver base load for adverse control")
    predicate = one([op for op in instructions if op["op"] == "is_nil" and source_span(op,2391,2399)],
                    "missing receiver nil predicate for adverse control")
    entry, old_rhs = predicate["block"], load["block"]
    need(entry != old_rhs == base["block"] and base["index"] < load["index"],
         "different actual protected first Entries load before mutation")
    # Put both dependent loads at the end of the entry block, before its
    # terminator. Keep producer IDs/operands, total counts and the actual
    # branch/len location unchanged. The new nil dominator check, not
    # merely the instruction-index census, must reject the counterfeit.
    last = max(op["index"] for op in instructions if op["block"] == entry)
    base["block"],base["index"] = entry,last+1
    load["block"],load["index"] = entry,last+2
    instructions.sort(key=lambda op:(op["block"],op["index"]))
    next_index = {}
    for row in instructions:
        row["index"] = next_index.get(row["block"],0)
        next_index[row["block"]] = row["index"]+1
    return legacy.must_refuse(lambda: verified_local_body_continuation(wrong,original), "Entries dereference hoisted before receiver nil guard")

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--artifact",required=True)
    parser.add_argument("--out",required=True)
    args = parser.parse_args()
    archive = legacy.physical(Path(args.artifact))
    out = Path(args.out)
    require(out.is_absolute() and out.parent.resolve(strict=True) == out.parent and not out.exists(), "output must be fresh and physical")
    out.mkdir(mode=0o700)
    report = {"schema":"rg-retained-original-valuelog-subindex-fragment-verification/v1",
              "prior_artifact":{"id":PREVIOUS_ARTIFACT_ID,"bytes":PREVIOUS_ARTIFACT_SIZE,"sha256":PREVIOUS_ARTIFACT_SHA},
              "prior_witness_head":PREVIOUS_WITNESS_HEAD,"prior_witness_tree":PREVIOUS_WITNESS_TREE,
              "prior_compiler_parent":PREVIOUS_COMPILER_PARENT,"prior_result_sha256":PREVIOUS_RESULT_SHA,
              "prior_failure":PREVIOUS_FAILURE,"source_compiler_reexecuted":False,"native_original_executed":False,
              "rust_application_built_or_executed":False,"ordinary_project_emitted":False,"outcome":"incomplete"}
    code = 1
    try:
        previous, raw = read_prior(archive)
        report.update({key:previous[key] for key in ("original","selection","selected_local_tree","reachability_additions","first_reject","compiler_sha256")})
        diagnostics = out / "diagnostics.json"
        with diagnostics.open("xb") as handle:
            handle.write(raw)
        checked = json.loads(raw)["archive_source_admission"]["diagnostic_checked_source"]
        observation = checked["focused_source_calls"]["local_body"].get("fragment") or {}
        report["retained_fragment_observation_before_verification"] = {"status":observation.get("status"),"failure":observation.get("failure")}
        report["receipt_controls"] = legacy.verify_receipt_controls(out)
        result = legacy.verified_compiler_refusal(diagnostics,previous["first_reject"],previous["selection"],previous["original"],report)
        report["archive_admission"]["actual_receipt_controls"]["different_join_declaration_type"] = wrong_join_type_control(checked,previous["original"])
        report["archive_admission"]["actual_receipt_controls"]["hoisted_first_entries_load"] = hoisted_first_entries_load_control(checked,previous["original"])
        require(result == "original_method_fragment_rendered_no_execution", "retained exact fragment not verified")
        report["outcome"] = "retained_original_method_fragment_verified_no_execution"
        code = 0
    except (RuntimeError,OSError,ValueError,KeyError,TypeError,IndexError,zipfile.BadZipFile) as error:
        report["outcome"] = "artifact_verification_failure"
        report["first_reason"] = str(error)
    finally:
        (out/"RESULT.json").write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        admission = report.get("archive_admission") or {}
        print(json.dumps({"outcome":report["outcome"],"first_reason":report.get("first_reason"),"result_sha256":digest((out/"RESULT.json").read_bytes()),
                          "prior_artifact":report["prior_artifact"],"prior_result_sha256":PREVIOUS_RESULT_SHA,
                          "source_compiler_reexecuted":False,"native_original_executed":False,"rust_application_built_or_executed":False,
                          "ordinary_project_emitted":False,"retained_fragment_observation_before_verification":report.get("retained_fragment_observation_before_verification"),
                          "focused_local_ir":admission.get("focused_local_ir"),"actual_receipt_controls":admission.get("actual_receipt_controls"),
                          "focused_method_fragment":admission.get("focused_method_fragment")},sort_keys=True))
    return code

if __name__ == "__main__":
    sys.exit(main())
