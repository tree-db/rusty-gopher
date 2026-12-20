#!/usr/bin/env python3
"""Report the complete pinned Go by Example inventory, not a blended pass rate."""
import argparse
from importlib.util import module_from_spec, spec_from_file_location
import json
from pathlib import Path

def load_sibling(name):
    spec = spec_from_file_location(name, Path(__file__).with_name(name + ".py"))
    if spec is None or spec.loader is None:
        raise ValueError(f"required verifier unavailable: {name}")
    if not Path(spec.origin).is_file():
        raise ValueError(f"required verifier unavailable: {name}")
    mod = module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod

U = load_sibling("tutorial_receipt_union")
SCOPES = frozenset(("zero-exit-byte-exact", "expected-nonzero", "normalized",
                    "causal", "opt-in", "isolated-service", "original-tests"))
CATALOG_SCHEMA = "rg-gbe-executed-evidence-references-v1"
SCHEMA = "rg-gbe-full-evidence-report-v1"


def build(index, current, past, catalogs, *, identity=None, exit_receipt=None):
    pinned = U.source_index(index)
    matched = set()
    evidence = {lesson: [] for lesson in pinned}
    if current:
        U.require(identity is not None, "current receipts need independently supplied compiler identity")
        summary = U.union(index, current, **identity)
        matched = set(summary["matched_default_exact_lessons"])
    else:
        summary = None

    for bundle in past:
        U.require(isinstance(bundle, dict) and isinstance(bundle.get("provenance"), dict),
                  "missing historical bundle provenance")
        p = bundle["provenance"]
        digest = {key: p.get(key) for key in ("commit", "tree", "compiler_sha256")}
        checked = U.union(index, [bundle], **digest)
        for lesson in checked["matched_default_exact_lessons"]:
            entry = {"scope":"zero-exit-byte-exact","basis":"validated-archive-bundle",
                     "provenance":digest}
            if entry not in evidence[lesson]:
                evidence[lesson].append(entry)

    for catalog in catalogs:
        U.require(isinstance(catalog, dict) and catalog.get("schema") == CATALOG_SCHEMA
                  and catalog.get("upstream") == U.PIN
                  and isinstance(catalog.get("references"),list), "wrong historical reference catalog")
        for item in catalog["references"]:
            U.require(isinstance(item,dict), "malformed reference")
            lesson = item.get("lesson")
            U.require(isinstance(lesson,str) and lesson in pinned, "reference outside frozen cohort")
            source, blob, _ = pinned[lesson]
            U.require(item.get("path") == source and item.get("blob") == blob, "wrong reference source")
            scope, ref = item.get("scope"), item.get("reference")
            U.require(isinstance(scope,str) and scope in SCOPES and isinstance(ref,str)
                      and 0 < len(ref) <= 1024 and ref.startswith("https://github.com/tree-db/rusty-gopher/"),
                      "invalid historical evidence scope or reference")
            detail = item.get("detail", "")
            U.require(isinstance(detail,str) and len(detail) <= 2048, "invalid evidence description")
            entry = {"scope":scope,"basis":"indexed-reference-not-reverified-by-this-command",
                     "reference":ref,"detail":detail}
            if entry not in evidence[lesson]:
                evidence[lesson].append(entry)

    terminal = None
    if exit_receipt is not None:
        U.require(identity is not None, "expected-exit receipt needs independently supplied compiler identity")
        terminal = load_sibling("tutorial_expected_exit_receipt").validate(index, exit_receipt, **identity)

    return {"schema":SCHEMA,"upstream":U.PIN,"cohort":85,
            "current_compiler":identity,"current_zero_exit_byte_exact":summary,
            "current_expected_nonzero":terminal,
            "lessons":[{"lesson":lesson,"source_path":name,"source_blob":sha,
                        "current_default_zero_exit_byte_exact":lesson in matched,
                        "current_expected_nonzero":bool(lesson=="exit" and terminal),
                        "archived_evidence":evidence[lesson]}
                       for lesson,(name,sha,_) in sorted(pinned.items())]}


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("--source-index", type=Path, default=U.INDEX)
    cli.add_argument("--commit")
    cli.add_argument("--tree")
    cli.add_argument("--compiler-sha256")
    cli.add_argument("--current", type=Path, action="append", default=[],
                     help="validated same-build zero-exit bundle, not a summary")
    cli.add_argument("--archived-exact", type=Path, action="append", default=[],
                     help="historical raw bundle; never enters current counts")
    cli.add_argument("--references", type=Path, action="append", default=[],
                     help="indexed executed evidence; labels only, no runtime aggregation")
    cli.add_argument("--expected-exit", type=Path,
                     help="separate current class, requires expected-exit validator")
    args = cli.parse_args()
    try:
        values = (args.commit,args.tree,args.compiler_sha256)
        identity = None
        if any(x is not None for x in values):
            U.require(all(U.hex_identity(v,n) for v,n in zip(values,(40,40,64))),
                      "provide the complete independently attested commit/tree/digest")
            identity = dict(zip(("commit","tree","compiler_sha256"),values))
        exit_receipt = None
        if args.expected_exit is not None:
            exit_receipt = U.read_json(args.expected_exit)
            U.require(isinstance(exit_receipt, dict),
                      "expected-exit receipt must be a JSON object")
        report = build(U.read_frozen_index(args.source_index.read_bytes()),
                       [U.read_json(p) for p in args.current],
                       [U.read_json(p) for p in args.archived_exact],
                       [U.read_json(p) for p in args.references],
                       identity=identity,
                       exit_receipt=exit_receipt)
    except (OSError, ValueError) as exc:
        cli.exit(2, f"{exc}\n")
    print(json.dumps(report,sort_keys=True,indent=2))

if __name__ == "__main__":
    main()
