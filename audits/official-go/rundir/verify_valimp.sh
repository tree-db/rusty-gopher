#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath "${1:?compiled go2rust}")
report=${2:?new evidence directory}; mkdir -- "$report"; report=$(realpath "$report")
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
root="$(go env GOROOT)"
python3 -IB audits/official-go/rundir/verify_rundir.py --catalog audits/official-go/rundir/package-graphs.json --goroot "$root" --out "$scratch/native" --case valimp --native
"$cli" translate --source "$root/test/typeparam" --official-rundir valimp --postprocess none --out "$scratch/generated"
"$cli" translate --source "$root/test/typeparam" --official-rundir valimp --postprocess none --out "$scratch/repeated"
diff -rq -- "$scratch/generated" "$scratch/repeated"
python3 -IB - "$scratch/generated" "$scratch/native" <<'PY'
import hashlib, json, sys
from pathlib import Path
generated, native = map(Path, sys.argv[1:])
manifest = json.loads((generated / "go2rust-manifest.json").read_bytes())
rows = manifest["files"]
expected = {"valimp.dir/a.go": "test/a", "valimp.dir/main.go": "main"}
assert len(rows) == 2 and {row["go"]: row["package"] for row in rows} == expected, rows
for row in rows:
    assert row["role"] == "production"
    assert row["sha256"] == hashlib.sha256((native / row["go"]).read_bytes()).hexdigest()
    assert (generated / row["rust"]).is_file()
ledger = json.loads((generated / "go2rust-specializations.json").read_bytes())
assert len(ledger) == 4 and {
    (x["package"], x["function"], tuple(x["go_type_args"])) for x in ledger
} == {("test/a", func, (typ,)) for func in ("Get", "Set") for typ in ("int", "string")}, ledger
source = (generated / "src/ported/valimp.dir/a.rs").read_text()
assert source.count("#[inline(never)]") == 8
PY
tools="$scratch/tools"; home="$scratch/home"; mkdir "$tools" "$home"
sys="$(rustc --print sysroot)/bin"
[[ "$("$sys/rustc" --version)" == 'rustc 1.93.1 '* ]]
for s in cargo rustc rustdoc; do ln -s "$sys/$s" "$tools/$s"; done
for s in cc gcc as ar ld; do ln -s "$(command -v "$s")" "$tools/$s"; done
if PATH="$tools" command -v go >/dev/null; then exit 2; fi
cp -R -- "$scratch/generated" "$report/generated"
cp -R -- "$scratch/native" "$report/original"
cp -- "$root/LICENSE" "$report/GO-LICENSE"
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/generated"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/$profile.stdout" 2>"$report/$profile.stderr"
  cmp -- "$report/original/valimp.stdout" "$report/$profile.stdout"
  cmp -- "$report/original/valimp.stderr" "$report/$profile.stderr"
done
# Success is silent. In a disposable generated copy only, replace one
# already-evaluated getter result; require that original assertion to fire.
python3 -IB - "$report/generated" "$scratch/assertion-mutant" "$report/assertion-cases.json" <<'PY'
import json, re, shutil, sys
from pathlib import Path
original, mutant, receipt = map(Path, sys.argv[1:])
shutil.copytree(original, mutant)
main = mutant / "src/ported/valimp.dir/main.rs"
lines = main.read_text().splitlines(keepends=True)
sites = [(i, m) for i, line in enumerate(lines) if (m := re.fullmatch(
    r"(let mut g_got: (i64|crate::go_string::Str) = )_gr0;\n", line))]
assert [site[1][2] for site in sites] == ["i64"]*4 + ["crate::go_string::Str"]*4
cases = []
for pos, (i, site) in enumerate(sites, 1):
    assert "g_Get" in lines[i-1] and "_gr0, _gr1" in lines[i-1]
    assert lines[i+1].startswith("let mut g_want: ") and lines[i+2].startswith("if ") and lines[i+3].startswith("panic!(")
    if pos <= 4:
        bad = f"{100+pos}i64"
        payload = f"Get() == {100+pos}, want {pos}"
    else:
        bad = f'crate::go_string::Str::new(b"wrong{pos}")'
        want = "abcd"[pos-5]
        payload = (f'Get() == "wrong{pos}", want "{want}"' if pos <= 6 else
                   f"Get() == %!d(string=wrong{pos}), want %!d(string={want})")
    cases.append({"position": pos, "rust_panic_line": i+4, "payload": payload})
    lines[i] = (site[1] + f'{{ eprintln!("valimp-check:{pos}"); '
                + f'if std::env::var("RG_VALIMPCHECK").as_deref() == Ok("{pos}") '
                + "{ " + bad + " } else { _gr0 } };\n")
main.write_text("".join(lines))
receipt.write_text(json.dumps(cases, indent=2) + "\n")
PY
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/assertion-mutant"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo build --offline --locked --quiet "${opt[@]}")
  exe="$scratch/assertion-mutant/target/$profile/go2rust-output"
  for pos in 0 1 2 3 4 5 6 7 8; do
    base="$report/assertions-$profile-$pos"
    status=0
    timeout 15s env -i "PATH=$tools" "HOME=$home" "RG_VALIMPCHECK=$pos" "$exe" >"$base.stdout" 2>"$base.stderr" || status=$?
    printf '%s\n' "$status" >"$base.status"
  done
done
python3 -IB - "$report" <<'PY'
import json, re, sys
from pathlib import Path
report = Path(sys.argv[1])
cases = json.loads((report / "assertion-cases.json").read_bytes())
for profile in ("debug", "release"):
    for case in [{"position": 0}] + cases:
        pos = case["position"]
        base = report / f"assertions-{profile}-{pos}"
        out, err, status = (Path(str(base) + "." + ext).read_bytes() for ext in ("stdout", "stderr", "status"))
        assert not out, (base, out)
        marks = re.findall(rb"(?m)^valimp-check:([1-8])$", err)
        assert marks == [str(i).encode() for i in range(1, (pos or 8)+1)], (base, err)
        if pos == 0:
            assert status == b"0\n" and len(err.splitlines()) == 8, (base, status, err)
        else:
            assert status == b"101\n", (base, status, err)
            location = rb"panicked at [^\n]*valimp\.dir/main\.rs:" + str(case["rust_panic_line"]).encode() + rb":[0-9]+:"
            assert len(re.findall(location, err)) == 1, (base, err)
            assert case["payload"].encode() in err.splitlines(), (base, err)
PY
fixtures=audits/official-go/rundir/scalar-owner-holdout
materialize_holdout() {
  local dir=$1 relative
  mkdir -p -- "$dir/slot"
  # Templates are not first-party Go packages. Restore file names only in
  # this disposable module, leaving every admitted source byte unchanged.
  for relative in go.mod main.go slot/holder.go slot/methods.go; do
    cp -- "$fixtures/$relative.in" "$dir/$relative"
  done
}
materialize_holdout "$scratch/holdout"
(cd "$scratch/holdout"; GOWORK=off go run .) >"$report/holdout-go.stdout"
"$cli" translate --source "$scratch/holdout" --postprocess none --out "$scratch/holdout-generated"
cp -R "$scratch/holdout-generated" "$report/holdout-generated"
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/holdout-generated"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/holdout-$profile.stdout" 2>"$report/holdout-$profile.stderr"
  cmp "$report/holdout-go.stdout" "$report/holdout-$profile.stdout"
  test ! -s "$report/holdout-$profile.stderr"
done
for bad in Hide Sneak; do
  materialize_holdout "$scratch/$bad"
  sed -i "s/slot.Move(ptr, -42)/slot.$bad(ptr, -42)/" "$scratch/$bad/main.go"
  cat "$fixtures/$bad.go.in" >>"$scratch/$bad/slot/holder.go"
  (cd "$scratch/$bad"; GOWORK=off go run .) >"$report/control-$bad-go.stdout"
  if "$cli" translate --source "$scratch/$bad" --postprocess none --out "$scratch/refused-$bad" >"$report/control-$bad-rejection.log" 2>&1; then
    echo "forbidden accessor $bad unexpectedly translated" >&2; exit 2
  fi
  test ! -e "$scratch/refused-$bad"
  grep -F '"code":"unsupported"' "$report/control-$bad-rejection.log"
done
# The retained pointer shadows no dummy: its post-write reader is exercised.
printf '0 true\n-42 23 23\n\377\000A\ntrue false true false\ntrue false true false\n' >"$scratch/expected"
cmp "$scratch/expected" "$report/holdout-go.stdout"
printf 'Tested commit: %s\nTested tree: %s\n' "$(git rev-parse HEAD)" "$(git rev-parse HEAD^{tree})" >"$report/PROVENANCE.txt"
(cd "$report"; find . -type f -print0 | sort -z | xargs -0 sha256sum) >"$scratch/SHA256SUMS"
mv -- "$scratch/SHA256SUMS" "$report/"
