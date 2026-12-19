from pathlib import Path
import json
import re
import subprocess
import sys

if not __debug__:
    raise SystemExit("Python assertions are required")

suite, path, scratch = sys.argv[1:]
path, scratch = Path(path), Path(scratch)

# Byte-preserving markers in source order. Rust and Go have distinct
# test harness prefixes, failure envelopes and process status conventions.
cases = {
    "primes": {
        "TestBelowTwo": (False, []),
        "TestFatalDirect": (True, [b"trace:fatal-left", b"trace:fatal-right", b"fatal-direct {x}"]),
        "TestFatalfRaw": (True, [b"fatalf {raw} \xff 7"]),
        "TestErrorThenReturn": (True, [b"error-before-return", b"trace:continued-before-return"]),
        "TestErrorFallthrough": (True, [b"errorf diagnostic 17", b"trace:continued-after-errorf"]),
        "TestErrorScalarHelper": (True, [b"error-from-scalar-helper", b"trace:continued-after-helper"]),
        "TestErrorThenFatal": (True, [b"error-before-fatal", b"trace:continued-before-fatal", b"fatal-after-error {x}"]),
        "TestShortCircuit": (False, [b"trace:and-left", b"trace:or-left", b"trace:or-body"]),
        "TestEarlyReturnPass": (False, []),
        "TestConditionalErrorPass": (False, []),
    },
    "contexts": {
        "TestForwardedHandle": (True, [b"error-forwarded-cell", b"trace:continued-after-forwarded-cell"]),
        "TestChildFailure": (True, [b"fatal-child {x}", b"trace:parent-continued-after-child"]),
    },
}[suite]

layouts = ("default", "readable-before", "readable") if suite == "primes" else ("default",)
def check(exe, args, case, prefix, expected_status, required, env):
    result = subprocess.run([exe, *args], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=10, env=env)
    body = result.stdout
    (path / f"{prefix}-{case}.log").write_bytes(body)
    assert result.returncode == expected_status, (prefix, case, result.returncode, expected_status, body)
    if prefix == "go":
        assert f"=== RUN   {case}\n".encode() in body, (case, body)
    else:
        assert b"running 1 test" in body, (prefix, case, body)
    assert b"MUST_NOT_" not in body, (prefix, case, body)
    cursor = 0
    for marker in required:
        assert body.count(marker) == 1, (prefix, case, marker, body)
        cursor = body.index(marker, cursor) + len(marker)

for case, (fails, required) in cases.items():
    check(str(scratch/f"{suite}-go"), ["-test.run", f"^{case}$", "-test.v"], case, "go", int(fails), required, None)

def receipt(layout):
    return json.loads((path/layout/"go2rust-rust-layout.json").read_bytes())

if suite == "primes":
    a, b = path/"readable-before", path/"readable"
    prior, current = receipt("readable-before"), receipt("readable")
    assert prior == current and current["layout"] == "readable"
    row, = (x for x in current["files"] if x["go"] == "primes_test.go")
    before = (a/row["rust"]).read_text()
    after = (b/row["rust"]).read_text()
    names = {s["rust_name"]:s["go_name"] for s in current["symbols"] if s["kind"] == "function"}
    def functions(raw):
        marks = list(re.finditer(r"(?m)^(?:pub(?:\((?:crate|super|self)\))?\s+)?fn ([A-Za-z_]\w*)\(", raw))
        return {names[m[1]]:raw[m.end():marks[i+1].start() if i+1 < len(marks) else len(raw)]
                for i,m in enumerate(marks) if m[1] in names}
    old, new = functions(before), functions(after)
    for case in cases:
        assert "_g_failed" in old[case] and "(|| {" in old[case], case
    for case in ("TestBelowTwo", "TestFatalDirect", "TestFatalfRaw", "TestShortCircuit", "TestEarlyReturnPass"):
        assert not any(s in new[case] for s in ("_g_failed", "(|| {", "Go test reported one or more errors")), case
    for case in ("TestErrorFallthrough", "TestErrorScalarHelper", "TestErrorThenFatal", "TestConditionalErrorPass"):
        assert "(|| {" not in new[case], case
        assert "let mut _g_failed = false;" in new[case] and "assert!(!_g_failed," in new[case], case
    assert "(|| {" in new["TestErrorThenReturn"] and "assert!(!_g_failed," in new["TestErrorThenReturn"]
    assert "panic!(\"{}\"" in new["TestFatalDirect"] and "resume_unwind" in new["TestFatalfRaw"]

env = {"PATH": str(scratch/"rust-only")}
for layout in layouts:
    if layout == "default":
        local_names = {key:"g_"+key for key in cases}
    else:
        local_names = {s["go_name"]:s["rust_name"] for s in receipt(layout)["symbols"] if s["kind"] == "function"}
    for mode in ("debug", "release"):
        events = map(json.loads, (scratch/f"{suite}-{layout}-{mode}.jsonl").read_bytes().splitlines())
        exe, = (item["executable"] for item in events
                if item.get("reason") == "compiler-artifact" and item.get("profile", {}).get("test") and item.get("executable"))
        names = subprocess.run([exe, "--list"], stdout=subprocess.PIPE, check=True, timeout=10, env=env).stdout
        exact = {entry.rsplit(b"::", 1)[-1].decode():entry.decode()
                 for line in names.splitlines() if line.endswith(b": test") for entry in [line[:-len(b": test")]]}
        assert set(exact) == {local_names[case] for case in cases}, (layout, mode, exact)
        for case, (fails, required) in cases.items():
            check(exe, ["--exact", exact[local_names[case]], "--nocapture"], case, f"{layout}-{mode}",
                  101 if fails else 0, required, env)
print(f"{suite}: {len(cases)} exact Go roots; {len(layouts)*2} matching Rust layouts/profiles per root")
