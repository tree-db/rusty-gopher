#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo 'usage: qualify-standalone.sh /go2rust /pinned/gokit'; exit 2; }
cli=$(realpath "$1")
checkout=$(realpath "$2")
w=$(mktemp -d); echo "Standalone upstream receipts: $w"
export GOENV=off GOWORK=off GOFLAGS='' GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=1
f=examples/slices/backward.go
[[ $(git hash-object "$checkout/$f") == 5b9dffe1410b9c0ffa0994d2caecd276e620121d ]]
[[ $(git hash-object "$checkout/go.mod") == 1c685fefc71b62fde6ff0c715db3b6471c81f980 ]]
[[ $(git hash-object "$checkout/LICENSE") == 8dada3edaf50dbc082c9a125058f25def75e625a ]]
if [[ -f "$checkout/go.sum" ]]; then
    [[ $(git hash-object "$checkout/go.sum") == 31e896f8fd41f572556ec3c2cdb864e13f765ebd ]]
fi
mkdir -p "$w/input/examples/slices" "$w/bin" "$w/home"
# This source file is a complete original go run program. Neighboring
# examples have their own main functions; they are not separate files of this
# standalone command. Keep the actual module manifest and build no extra shim.
cp "$checkout/$f" "$w/input/$f"
cp "$checkout/go.mod" "$checkout/LICENSE" "$w/input/"
if [[ -f "$checkout/go.sum" ]]; then cp "$checkout/go.sum" "$w/input/"; fi
(cd "$w/input"; go run -buildvcs=false "./$f") >"$w/go.stdout"
printf '2 : Vera\n1 : Bob\n0 : Alice\n' | cmp - "$w/go.stdout"
"$cli" translate --source "$w/input" --package ./examples/slices --tests omit --stdlib-calls --postprocess none --out "$w/native"
python3 - "$w/native" "$w/input" "$f" <<'PY'
import hashlib,json,sys
from pathlib import Path
p,src,f=Path(sys.argv[1]),Path(sys.argv[2]),sys.argv[3]
m=json.loads((p/'go2rust-manifest.json').read_text())['files']
assert [(x['go'], x['sha256']) for x in m]==[(f,hashlib.sha256((src/f).read_bytes()).hexdigest())],m
sites=json.loads((p/'go2rust-stdlib-call-sites.json').read_text())['sites']
assert len(sites)==1 and sites[0]['go']==f and sites[0]['symbol']=='slices.Backward',sites
PY
bin=$(rustc --print sysroot)/bin
for n in cargo rustc rustdoc; do ln -s "$bin/$n" "$w/bin/$n"; done
for n in cc gcc as ar ld; do ln -s "$(command -v "$n")" "$w/bin/$n"; done
for mode in debug release; do
 a=(); [[ $mode == debug ]] || a=(--release)
 env -i HOME="$w/home" PATH="$w/bin" CARGO_HOME="$w/home/cargo" CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 RUSTFLAGS=-Awarnings \
  "$w/bin/cargo" run -q --offline --manifest-path "$w/native/Cargo.toml" "${a[@]}" >"$w/rust-$mode.stdout"
 cmp "$w/go.stdout" "$w/rust-$mode.stdout"
done
printf 'Complete unchanged standalone command: three exact stdout lines in Go-free Rust debug and release.\n'
