#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath "${1:?compiled go2rust}")
report=${2:?new evidence directory}
mkdir -- "$report"; report=$(realpath "$report")
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
export GOENV=off GOWORK=off GO111MODULE=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOTELEMETRY=off
[[ "$(go version)" == 'go version go1.26.3 linux/amd64' ]]
root=$(go env GOROOT)
stage="$root/test/typeparam"
sha256sum -c <<EOF
47539505b1fa7ea4cfd08d3f136b171789b21b05948e41bb74f8184ce84a6219  $stage/issue50552.go
41d3dcec22d1cea319a01acd6800375b897996287809de8b5f198b75f7a17859  $stage/issue50552.dir/a.go
ec5654261d11d3d26cc074be324619fe7334212de9b31a450b76c0bfb92f8f88  $stage/issue50552.dir/main.go
EOF
[[ "$(head -n 1 "$stage/issue50552.go")" == '// compiledir' ]]
[[ ! -e "$stage/issue50552.out" && ! -L "$stage/issue50552.out" ]]

# Official coverage is compilation only. The driver below is independent;
# this script does not run or report an official runtime for compiledir.
go test -p 1 -count=1 -parallel=1 -v -run '^Test$/^typeparam$/^issue50552\.go$' cmd/internal/testdir >"$report/official-compiledir.log" 2>&1
grep -E '^[[:space:]]*--- PASS: Test/typeparam/issue50552\.go([[:space:]]|$)' "$report/official-compiledir.log"
mkdir "$scratch/witness" "$scratch/witness/a"
cp -- "$stage/issue50552.dir/a.go" "$scratch/witness/a/a.go"
cat >"$scratch/witness/main.go" <<'GO'
package main
import "./a"
func main() {
	first, second := a.Builder[int]{}, a.Builder[int]{}
	println(first.New(), first.New2(), second.New2())
}
GO
cp -- "$scratch/witness/main.go" "$report/supplemental-driver.go"
(cd "$scratch/witness"; go run main.go) >"$report/supplemental-go.stdout" 2>"$report/supplemental-go.stderr"
printf '0 0 0\n' | cmp - "$report/supplemental-go.stderr"
test ! -s "$report/supplemental-go.stdout"

"$cli" translate --source "$stage" --official-rundir issue50552 --postprocess none --out "$scratch/generated"
cp -R -- "$scratch/generated" "$report/generated"
cp -R -- "$scratch/generated" "$scratch/compiled"
python3 -IB - "$scratch/generated" <<'PY'
import json, re, sys
from pathlib import Path
root = Path(sys.argv[1])
manifest = json.loads((root / 'go2rust-manifest.json').read_bytes())
assert len(manifest['files']) == 2, manifest
assert {Path(row['go']).name for row in manifest['files']} == {'a.go', 'main.go'}
owner = root / 'src/ported/issue50552.dir/a.rs'
text = owner.read_text()
match = re.findall(r'impl\s+(crate::[A-Za-z0-9_]+::_g_rec_[0-9a-f]{64})\s*\{\s*pub\(crate\)\s+fn\s+g_New2\(self\)\s*->\s*i64\s*\{\s*self\.g_New\(\)\s*\}', text)
assert len(match) == 1, text
concrete = match[0]
owner.write_text(text + f'''
#[cfg(test)]
#[test]
fn supplemental_same_receiver_forward() {{
    let first = {concrete}::default();
    let second = {concrete}::default();
    assert_eq!((first.clone().g_New(), first.g_New2(), second.g_New2()), (0, 0, 0));
}}
''')
PY

tools="$scratch/tools"; home="$scratch/home"; mkdir "$tools" "$home"
sys="$(rustc --print sysroot)/bin"
[[ "$("$sys/rustc" --version)" == 'rustc 1.93.1 '* ]]
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$tools/$tool"; done
if PATH="$tools" command -v go >/dev/null; then exit 2; fi
rm -rf -- "$scratch/witness"
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/compiled"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo build --offline --locked "${opt[@]}") >"$report/original-rust-$profile-build.log" 2>&1
  (cd "$scratch/generated"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo test --offline --locked "${opt[@]}" supplemental_same_receiver_forward) >"$report/supplemental-rust-$profile.log" 2>&1
  grep -E '^test .*supplemental_same_receiver_forward \.\.\. ok$' "$report/supplemental-rust-$profile.log"
done
