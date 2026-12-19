#!/usr/bin/env bash
set -euo pipefail
r=$(cd "$(dirname -- "$0")/../.." && pwd -P); old=$(realpath "$1"); new=$(realpath "$2"); w=$(realpath -m "$3"); mkdir "$w"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
cp -a "$r/upstream/jackc-pgx-pgio-e2af963" "$w/pgx"
mkdir -p "$w/pgx/cmd/probe"; cp "$r/oracle/terminal-byte-forward/control.go.in" "$w/pgx/cmd/probe/main.go"
(cd "$w/pgx"; sha256sum -c SHA256SUMS; go build -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/go-bin" ./cmd/probe)
PATH=/nonexistent "$w/go-bin" > "$w/go.txt"
[[ $(wc -l < "$w/go.txt") == 108 ]]
for lane in before after; do
 c=$old; [[ $lane != after ]] || c=$new
 "$c" translate --source "$w/pgx" --package ./internal/pgio --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/$lane"
done
python3 - "$w" <<'PY'
import pathlib, re, sys
p=pathlib.Path(sys.argv[1]);a,b=(p/k for k in ('before','after'));fname='src/ported/internal/pgio/write.rs'
def tree(d):return {f.relative_to(d).as_posix():f.read_bytes() for f in d.rglob('*') if f.is_file()}
a,b=tree(a),tree(b);assert set(a)==set(b);assert {k for k in a if a[k]!=b[k]}=={fname}
for w in [16,32,64]:
 decl=rb'pub fn g_AppendInt'+str(w).encode()+rb'[^\n]*\nreturn ([^\n]*)\n'
 aa,=re.findall(decl,a[fname]);bb,=re.findall(decl,b[fname]);assert aa.replace(b'(g_buf).clone()',b'g_buf')==bb and aa!=bb
PY
for lane in before after; do
 m=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/$lane/src/lib.rs")
 [[ -n "$m" ]]; mkdir "$w/$lane/examples"; sed "s/MODULE/$m/g" "$r/oracle/terminal-byte-forward/control.rs.in" > "$w/$lane/examples/control.rs"
 for profile in debug release; do
  flags=(); [[ $profile != release ]] || flags+=(--release)
  (cd "$w/$lane"; cargo build --locked --offline -q "${flags[@]}" --example control)
  PATH=/nonexistent "$w/$lane/target/$profile/examples/control" > "$w/$lane-$profile.txt"
  cmp "$w/go.txt" "$w/$lane-$profile.txt"
 done
done
mkdir "$w/negative"
printf 'module example.invalid/forwarder-boundary\n\ngo 1.26\n' > "$w/negative/go.mod"
cat > "$w/negative/f.go" <<'GO'
package f
func pack(b []byte,n uint32) []byte { return append(b,byte(n>>24),byte(n>>16),byte(n>>8),byte(n)) }
func arithmetic(b []byte,n int32) []byte { return pack(b,uint32(n+1)) }
func unwrap(b []byte,n int32) []byte { return pack(b[:],uint32(n)) }
func nonPacker(b []byte,n uint32) []byte { return b }
func other(b []byte,n int32) []byte { return nonPacker(b,uint32(n)) }
GO
(cd "$w/negative"; go test .)
"$old" translate --source "$w/negative" --package . --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/negative-old"
"$new" translate --source "$w/negative" --package . --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/negative-new"
diff -rq "$w/negative-old" "$w/negative-new"
echo '108 capacity/full-tail/alias rows match Go in old/new Rust debug/release; three noncertified forwarders unchanged.'
