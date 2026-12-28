#!/usr/bin/env python3
"""Run one bounded original source/physical geometry witness, no emitter."""
import hashlib
from pathlib import Path
import sys

PRIOR = "qualify-unchanged-prettybench-pointer-source.py"
PRIOR_BLOB = "52aca53d90dd42547a61e5b2408520cc30158319"
ANCHOR = '    diagnostic = evidence / "diagnostic.json"\n'
TAIL = r'''
    # The same pinned original/source/cache setup above is retained.
    # Run only the compiled compiler-package diagnostic test binary.
    # No ordinary translator/renderer or original application process.
    env["RG_PRETTYBENCH_POINTER_SOURCE"] = str(source)
    print("ACTUAL SOURCE GEOMETRY BEGIN: unchanged prettybench, no emission/native/Rust", flush=True)
    test = run([str(compiler), "-test.run=^TestTypedIRPrettybenchActualPointerLocalGeometry$", "-test.v", "-test.count=1"],
               source, env, evidence, "geometry-test", timeout=600)
    require(original == source_snapshot(), "geometry modified original source")
    require(cache_before == cache_snapshot(), "geometry changed authenticated module bytes")
    require(compiler_bytes == digest(regular(compiler)), "geometry test binary changed")
    lines = [v[len("PRETTYBENCH_POINTER_GEOMETRY "):] for v in test.stdout.decode("utf-8").splitlines()
             if v.startswith("PRETTYBENCH_POINTER_GEOMETRY ")]
    require(len(lines) == 1, "missing unique actual checked pointer geometry record")
    measured = json.loads(lines[0])
    require(isinstance(measured, dict) and measured.get("status") == "actual_local_pointer_geometry_observed" and
            measured.get("original_source_sha256") == original["prettybench.go"]["sha256"] and
            measured.get("ordinary_function_verified") is True and measured.get("source_only") is True and
            all(measured.get(k) is False for k in ("emitted", "native", "rust")),
            "different actual nonemitting geometry witness")
    require(isinstance(measured.get("physical_slot_rows"), list) and 0 < len(measured["physical_slot_rows"]) <= 64 and
            isinstance(measured.get("source_identifiers"), list) and 0 < len(measured["source_identifiers"]) <= 32 and
            type(measured.get("strict_span_mismatches")) is int and type(measured.get("exact_bound_receiver_span_mismatches")) is int and
            0 <= measured["exact_bound_receiver_span_mismatches"] <= measured["strict_span_mismatches"],
            "different bounded actual pointer source/physical geometry")
    result = {"status": "SOURCE_GEOMETRY_OBSERVED", "original_commit": ORIG, "original_tree": TREE,
              "original": original, "dependency": {"module": DEP, "version": VER, "upstream_commit": DEP_COMMIT,
              "sum": SUM, "go_mod_sum": MODSUM, **cache_before}, "source_owners": nonstock,
              "selected_exports": selected_exports, "compiler_test_binary": compiler_bytes,
              "geometry_stdout": digest(test.stdout), "geometry_stderr": digest(test.stderr),
              "actual_pointer_geometry": measured, "source_only": True, "native_execution": False,
              "rust_build": False, "rust_execution": False, "compiler_emission": False}
    data = (json.dumps(result, sort_keys=True, indent=2) + "\n").encode()
    (evidence / "RESULT.json").write_bytes(data)
    print("ACTUAL SOURCE GEOMETRY " + json.dumps(measured, sort_keys=True), flush=True)
    print("SOURCE GEOMETRY RESULT " + json.dumps({"status": result["status"], "result": digest(data),
          "native": False, "rust": False, "emitted": False}, sort_keys=True), flush=True)

if __name__ == "__main__":
    main()
'''

def main():
    old = Path(__file__).resolve(strict=True).with_name(PRIOR)
    raw = old.read_bytes()
    if hashlib.sha1(b"blob " + str(len(raw)).encode("ascii") + b"\0" + raw).hexdigest() != PRIOR_BLOB:
        raise RuntimeError("different exact prior source/setup definitions")
    original = raw.decode("utf-8")
    if original.count(ANCHOR) != 1:
        raise RuntimeError("different exact source-only setup seam")
    # Only the authenticated setup prefix is executed. The previous
    # translate/application-output/refusal code is never invoked.
    prefix = original[:original.index(ANCHOR)]
    namespace = {"__name__": "__main__", "__file__": str(old)}
    exec(compile(prefix + TAIL, str(old), "exec"), namespace, namespace)

if __name__ == "__main__":
    sys.exit(main())
