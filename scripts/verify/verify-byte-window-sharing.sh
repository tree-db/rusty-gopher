#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.."; pwd -P)
o="$d/oracle/byte-window-sharing"
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 CGO_ENABLED=0
unset GODEBUG GOEXPERIMENT GOCOMPILEDEBUG
[[ $(go env GOVERSION GOOS GOARCH | paste -sd /) == go1.26.3/linux/amd64 ]]
[[ $(rustc --version | cut -d' ' -f2) == 1.93.1 ]]
c=${1:-"$w/go2rust"}
if [[ -z ${1:-} ]]; then (cd "$d"; go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
mkdir -p "$w/src/cmd/reference" "$w/tools" "$w/home"
printf 'module replay.invalid/byte-window\ngo 1.26\n' > "$w/src/go.mod"
cp "$o/observe.go.in" "$w/src/cmd/reference/main.go"
python3 -I "$d/oracle/go-glob/cases.py" | awk -F '\t' '$1=="P"' > "$w/inputs"
printf 'P\t~\t00\nP\t~\t~\n' >> "$w/inputs"
[[ $(wc -l < "$w/inputs") -eq 4115 ]]
sys=$(rustc --print sysroot)/bin
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc ar as ld; do ln -s "$(command -v "$t")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'unexpected Go tool' >&2; exit 1; fi

for graph in mixedsplit mixedreplace byteonly; do
 mkdir "$w/src/$graph"
 {
  printf 'package %s\nimport "bytes"\n' "$graph"
  if [[ "$graph" != byteonly ]]; then
   printf 'import "strings"\nfunc Text(s,p string) []string { return strings.Split(s,p) }\n'
  fi
  if [[ "$graph" != mixedreplace ]]; then
   printf 'func Split(s,p []byte) [][]byte { return bytes.Split(s,p) }\n'
  fi
  if [[ "$graph" != mixedsplit ]]; then
   printf 'func Replace(s,p,r []byte,n int) []byte { return bytes.Replace(s,p,r,n) }\n'
  fi
 } > "$w/src/$graph/p.go"
done

for graph in mixedsplit mixedreplace byteonly; do
 # bytes.Split exposes its ordinary capacity without a heap override;
 # bytes.Replace is qualified only with the existing pinned heap profile.
 flags=(); goflags=()
 if [[ "$graph" != mixedsplit ]]; then
  flags=(--append-profile go1.26.3-linux-amd64-v1-heap)
  goflags=(-gcflags=all=-d=variablemakethreshold=0)
 fi
 "$c" translate --source "$w/src" --package "./$graph" --tests omit --postprocess none "${flags[@]}" --out "$w/$graph"
 std="$w/$graph/src/go_std.rs"
 [[ $(grep -c '^pub(crate) fn byte_window_index(' "$std") -eq 1 ]]
 (cd "$w/src"; go run -p 1 -buildvcs=false "${goflags[@]}" ./cmd/reference "$graph" < "$w/inputs") > "$w/$graph.go"
 [[ $(wc -l < "$w/$graph.go") -eq 4115 ]]
 group=$(find "$w/$graph/src/groups" -mindepth 1 -maxdepth 1 -type d -printf '%f\n')
 [[ "$group" =~ ^p_[0-9a-f]{16}$ ]]
 mkdir -p "$w/$graph/src/bin"
 python3 -I - "$o/observe.rs.in" "$w/$graph/src/bin/observe.rs" "$graph" "$group" <<'PY'
from pathlib import Path
import sys
source,dest,kind,group=sys.argv[1:]
text='text(&mut out,api::g_Text(Str::new(a.as_deref().unwrap_or_default()),Str::new(b.as_deref().unwrap_or_default())));'
splice='split(&mut out,api::g_Split(source.clone(),pattern.clone()));'
replace='replace(&mut out,source,pattern,api::g_Replace);'
body={
    'mixedsplit':(text,splice),
    'mixedreplace':(text,replace),
    'byteonly':('',splice+replace),
}[kind]
Path(dest).write_text(Path(source).read_text().replace('GROUP',group).replace('LET_TEXT',body[0]).replace('REPORT_BYTE',body[1]))
PY
 for mode in debug release; do
  opts=(); [[ "$mode" == debug ]] || opts=(--release)
  env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
   "$w/tools/cargo" run --quiet --offline --locked "${opts[@]}" --manifest-path "$w/$graph/Cargo.toml" < "$w/inputs" > "$w/$graph.$mode"
  cmp -- "$w/$graph.go" "$w/$graph.$mode"
 done
 printf 'PASS %s: one helper, 4,115 Go/Rust parity records in each profile\n' "$graph"
done
