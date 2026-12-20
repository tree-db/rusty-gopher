"""Optional fast compiler feedback, not a substitute for merge qualification.

Run with the pinned Go toolchain: TEST_REGEX='^TestSomething$' python3 -IB tooling/ci/fast_feedback.py.
Reuse your local Go build cache if desired. Test results are always fresh.
"""
import json
import os
from pathlib import Path
import subprocess
import time

ROOT = Path(__file__).resolve().parents[2]
PACKAGE = "example.invalid/go2rust/internal/compiler"
PROFILE = {
    "GOENV":"off", "GOWORK":"off", "GOFLAGS":"", "GOEXPERIMENT":"",
    "GOOS":"linux", "GOARCH":"amd64", "GOAMD64":"v1", "GOTOOLCHAIN":"local",
    "GOTELEMETRY":"off", "CGO_ENABLED":"0", "GOPROXY":"off", "GOSUMDB":"off",
}


def command(pattern):
    if pattern and "/" in pattern:
        raise SystemExit("select top-level compiler tests; slash-qualified subtest selectors are not supported")
    return ["go", "test", "-buildvcs=false", "-count=1", "-json", "-run", pattern or ".", "./internal/compiler"]


def passed_roots(log):
    rows = [json.loads(line) for line in log.splitlines()]
    return sorted({r["Test"] for r in rows
                   if r.get("Package") == PACKAGE and r.get("Action") == "pass"
                   and r.get("Test") and "/" not in r["Test"]})


def main():
    env = {**os.environ, **PROFILE}
    args = command(env.get("TEST_REGEX"))
    version = subprocess.check_output(["go", "version"], cwd=ROOT, env=env, text=True).strip()
    if version != "go version go1.26.3 linux/amd64":
        raise SystemExit(f"wrong fast-feedback Go toolchain: {version}")
    start = time.monotonic()
    result = subprocess.run(args, cwd=ROOT, env=env, text=True, capture_output=True)
    if result.returncode != 0:
        print(result.stdout, end="")
        print(result.stderr, end="")
        raise SystemExit(result.returncode)
    roots = passed_roots(result.stdout)
    if not roots:
        raise SystemExit("no compiler test roots passed; select a matching Go test regex")
    for root in roots:
        print(root)
    message = f"Focused Go compiler tests: {len(roots)} roots passed in {time.monotonic() - start:.2f}s."
    print(message)
    if summary := env.get("GITHUB_STEP_SUMMARY"):
        with Path(summary).open("a", encoding="utf-8") as handle:
            handle.write(message + "\n")


if __name__ == "__main__":
    main()
