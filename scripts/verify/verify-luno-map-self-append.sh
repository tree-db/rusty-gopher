#!/usr/bin/env bash
set -euo pipefail
(( $# <= 1 )) || exit 2
root=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' && "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
c=${1:-"$w/rg"}; if (( $# == 0 )); then (cd "$root"; go build -p 1 -buildvcs=false -trimpath -o "$c" .); fi
c=$(realpath -e "$c"); u="$root/upstream/luno-graph-97e3cbb2"; o="$root/oracle/luno-map-self-append"
profile=go1.26.3-linux-amd64-v1-heap; heap=-gcflags=all=-d=variablemakethreshold=0
cp -a "$u" "$w/go"
python3 -I - "$w/go" <<'PY'
from pathlib import Path
import sys,hashlib
r=Path(sys.argv[1]); pin={'LICENSE':'b13d25b922e9050ec214f8ca75b517d00504b246','go.mod':'d5477595090fa8fdecaf4bb7444bc299d2b5089c','go.sum':'4bbd07c71521dae150414dafd0a727def8562533','internal/graph/graph.go':'f9001fb7c579166f474c932aecbf5dc4c42a464c','internal/graph/graph_test.go':'278ae797417f0d2ebf5a51bb49971cb18512f713'}
assert all(not p.is_symlink() and (p.is_dir() or p.is_file()) for p in r.rglob('*'))
assert {str(x.relative_to(r)) for x in r.rglob('*') if x.is_file()}==set(pin)
def h(k,x): return hashlib.sha1(k+b' '+str(len(x)).encode()+b'\0'+x).hexdigest()
for p,d in pin.items(): assert h(b'blob',(r/p).read_bytes())==d
rows=[b'100644 '+Path(p).name.encode()+b'\0'+bytes.fromhex(d) for p,d in sorted(pin.items()) if p.startswith('internal/')]
assert h(b'tree',b''.join(rows))=='f6291c2f35a95a7c74ce503f9e83e54943c0c1dd'
PY
for name in rust twin; do "$c" translate --source "$w/go" --package ./internal/graph --tests omit --append-profile "$profile" --postprocess none --out "$w/$name"; done
diff -rq "$w/rust" "$w/twin"
python3 -I - "$w/rust/go2rust-manifest.json" <<'PY'
import json,sys
p=json.load(open(sys.argv[1])); assert [(f['go'],f['rust'],f['role']) for f in p['files']]==[('internal/graph/graph.go','src/ported/internal/graph/graph.rs','production')]
PY
mkdir -p "$w/go/cmd/replay" "$w/rust/src/bin" "$w/tools" "$w/home"
cp "$o/go.in" "$w/go/cmd/replay/main.go"
mod=$(sed -n 's/^.*pub mod \(p_[0-9a-f]*\);$/\1/p' "$w/rust/src/lib.rs"); [[ $mod =~ ^p_[0-9a-f]{16}$ ]]
sed "s/MODULE/$mod/g" "$o/rust.in" > "$w/rust/src/bin/replay.rs"
python3 -I - <<'PY' > "$w/input"
import random
r=random.Random(202612181302)
edge=[-9223372036854775808,9223372036854775807,-31,-30,-1,0,0,1,1,2]
for e in range(96):
 for i in range(80):
  a=edge[r.randrange(len(edge))] if i%9 else i%5
  if i%5==0:a=r.randint(-24,24)
  b=edge[r.randrange(len(edge))] if i%7 else r.randint(-24,24)
  print(e,a,b)
PY
(cd "$w/go"; go run -p 1 "$heap" ./cmd/replay) < "$w/input" > "$w/go.out"
[[ $(wc -l < "$w/go.out") == 7680 ]]
printf '%s  %s\n' f927f32b795cc80fbab4db029c1b66b0050a9f2c9e77f7260c14f64114e082f0 "$w/go.out" | sha256sum -c -
sys=$(dirname "$(command -v rustc)"); for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done; for t in cc gcc as ar ld; do ln -s "$(command -v "$t")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'Go visible in Rust replay' >&2; exit 1; fi
native(){ (cd "$w/rust"; env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"); }
for v in debug release; do flags=(); [[ $v != release ]] || flags=(--release); native run --quiet --offline --locked "${flags[@]}" --bin replay < "$w/input" > "$w/rust.$v"; cmp "$w/go.out" "$w/rust.$v"; done
# The native implementation still must put the updated header into the map.
python3 -I - "$w/rust/src/ported/internal/graph/graph.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); rows=p.read_text().splitlines(keepends=True)
x=[i for i,row in enumerate(rows) if '.append_borrowed_values(&[g_to]' in row and '_gm_host.put(_gm_key,_gm_rhs);' in row]
assert len(x)==1,x
rows[x[0]]=rows[x[0]].replace('_gm_host.put(_gm_key,_gm_rhs);','let _ = _gm_rhs;')
p.write_text(''.join(rows))
PY
native run --quiet --offline --locked --bin replay < "$w/input" > "$w/mutant"
if cmp -s "$w/go.out" "$w/mutant"; then echo 'drop-map-store mutant survived' >&2; exit 1; fi
for demo in rebind-value rebind-key separate-owners separate-keys competing-trap unsupported-spread positive-key; do
 f="$w/$demo"; mkdir "$f"; printf 'module example.invalid/mapappend\n\ngo 1.26.3\n' > "$f/go.mod"; cp "$o/$demo.in" "$f/core.go"
 (cd "$f"; go test -p 1 .) >/dev/null
 rc=0; "$c" translate --source "$f" --package . --tests omit --append-profile "$profile" --postprocess none --out "$w/out-$demo" >"$w/$demo.log" 2>&1 || rc=$?
 if [[ $demo == positive-key ]]; then [[ $rc == 0 && -d $w/out-$demo ]]; else
  [[ $rc == 2 && ! -e $w/out-$demo && ! -L $w/out-$demo ]]; grep -Fq 'separate a map, pointer or slice read from sibling calls' "$w/$demo.log"
 fi
done
if [[ -n ${LUNO_GRAPH_OUTPUT:-} ]]; then
    source "$root/scripts/verify/replay-output.sh"
    publish_rust_replay "$LUNO_GRAPH_OUTPUT" "$w/twin" "$w/rust/src/bin/replay.rs" "$w/input" "$w/go.out"
fi
awk -F/ '{if($5=="true")n++; if($8>0 && $10>$8)g++}END{if(n!=2232 || g!=2020)exit 1; print "PASS: 7,680 identical graph steps/profile, "n" reserved panics, "g" nonempty capacity growths; mutation and scope controls passed"}' "$w/go.out"
