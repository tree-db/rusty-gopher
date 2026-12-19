#!/usr/bin/env bash
# Existing compiler only. The named upstream checkout is read-only.
set -euo pipefail
[[ $# == 2 ]] || { echo 'usage: qualify-euler.sh /go2rust /pinned/project-euler' >&2; exit 2; }
cli=$(realpath -e "$1"); upstream=$(realpath -e "$2"); here=$(cd "$(dirname -- "$0")"; pwd -P)
w=$(mktemp -d); printf 'Euler forward range receipts: %s\n' "$w"
if [[ ${RG_EULER_KEEP_WORK:-0} != 1 ]]; then trap 'rm -rf -- "$w"' EXIT; fi
export GOENV=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOFLAGS='' GOEXPERIMENT='' CARGO_NET_OFFLINE=true
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
rb=$(rustc --print sysroot)/bin; [[ $("$rb/rustc" --version) == 'rustc 1.93.1 '* ]]
mkdir -p "$w"/{input/go/internal/sol,tools,home,cargo}
(cd "$upstream"; sha256sum -c "$here/euler-SHA256SUMS")
cp "$upstream/LICENSE" "$w/input/"
cp "$upstream/go/go.mod" "$w/input/go/"
packages=(p0031 p0076 p0078)
for n in "${packages[@]}"; do
  from="$upstream/go/internal/sol/$n"; to="$w/input/go/internal/sol/$n"
  mkdir "$to"
  # This is the exact two-file Contents inventory at the pinned Git tree.
  diff -u <(printf '%s\n' "$n.go" "${n}_test.go") <(find "$from" -mindepth 1 -maxdepth 1 -printf '%f\n' | LC_ALL=C sort)
  cp "$from/$n.go" "$from/${n}_test.go" "$to/"
done
(cd "$w/input"; sha256sum -c "$here/euler-SHA256SUMS")
for n in cc gcc as ar ld; do ln -s "$(command -v "$n")" "$w/tools/$n"; done
env PATH="$w/tools" /bin/sh -c '! command -v go && ! command -v gofmt'

t() {
  "$cli" translate --source "$w/input/go" --package "./internal/sol/$1" --tests "$2" --postprocess none \
    --append-profile go1.26.3-linux-amd64-v1-heap --stdlib-calls --out "$3"
}
flag=-gcflags=all=-d=variablemakethreshold=0
(cd "$w/input/go"; go test -mod=readonly "$flag" -count=1 -p 1 -buildvcs=false -v ./internal/sol/p0031 ./internal/sol/p0076 ./internal/sol/p0078) | tee "$w/go-original.log"
[[ $(grep -c '^--- PASS: Test_compute ' "$w/go-original.log") == 3 ]]
grep -E 'PASS: Test_compute/divisible_by_7 ' "$w/go-original.log"
grep -E 'PASS: Test_compute/divisible_by_one_million ' "$w/go-original.log"
for n in "${packages[@]}"; do
  t "$n" omit "$w/$n"
  t "$n" omit "$w/$n-repeat"
  diff -ru "$w/$n" "$w/$n-repeat"
done
t p0078 unit-examples "$w/p0078-all"
t p0078 unit-examples "$w/p0078-all-repeat"
diff -ru "$w/p0078-all" "$w/p0078-all-repeat"
python3 -I - "$w" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
w=Path(sys.argv[1])
prefix='internal/sol/'
for name,n,unit in [('p0031','p0031',False),('p0076','p0076',False),('p0078','p0078',False),('p0078-all','p0078',True)]:
    o=w/name
    rows=json.loads((o/'go2rust-manifest.json').read_text())['files']
    g=prefix+n+'/'+n
    expected={g+'.go':'production'}
    if unit: expected[g+'_test.go']='test'
    assert {r['go']:r['role'] for r in rows}==expected and len(rows)==len(expected), rows
    for r in rows:
        inp=w/'input/go'/r['go']
        assert r['sha256']==hashlib.sha256(inp.read_bytes()).hexdigest(),r
        assert r['rust']=='src/ported/'+r['go'].removesuffix('.go')+'.rs' and (o/r['rust']).is_file(),r
    assert not list(o.rglob('*.go'))
    sites=json.loads((o/'go2rust-stdlib-call-sites.json').read_text())['sites']
    want=[]
    for file in expected:
        b=(w/'input/go'/file).read_bytes()
        for i,line in enumerate(b.splitlines(),1):
            for m in re.finditer(rb'slices\.(All|Values)\(',line):
                want.append((file,i,m.start()+1,'slices.'+m[1].decode(),'compatibility-shim'))
    assert len(want)==(2 if unit else 1)
    assert sorted(tuple(s[x] for x in ('go','line','column','symbol','kind')) for s in sites)==sorted(want),sites
    receipt=json.loads((o/'go2rust-slices-forward-profile.json').read_text())
    assert receipt['go_version']=='go1.26.3' and len(receipt['go_source_sha256'])==2
    assert not (o/'go2rust-slices-backward-profile.json').exists()
    if unit:
        tests=json.loads((o/'go2rust-test-selection.json').read_text())['roots']
        assert [(t['name'],t['kind'],t['selected'],t['go']) for t in tests]==[('Test_compute','unit',True,g+'_test.go')],tests
PY

# Supplemental production probes are kept separate from the pristine generated
# crates. They call the actual emitted Compute/Solve functions, not a hand port.
for n in "${packages[@]}"; do
  cp -a "$w/$n" "$w/$n-probe"
  mkdir "$w/$n-probe/src/bin"
  group=$(sed -n 's/.*pub mod \(p_[0-9a-f]*\);/\1/p' "$w/$n-probe/src/lib.rs")
  [[ "$group" =~ ^p_[0-9a-f]+$ ]]
  if [[ $n == p0078 ]]; then
    kind=denom
  else
    kind=coins
  fi
  sed "s/__GROUP__/$group/" "$here/euler-$kind.rs.in" > "$w/$n-probe/src/bin/probe.rs"
done
cp -a "$w/input/go" "$w/go-probe"
for n in "${packages[@]}"; do
  if [[ $n == p0078 ]]; then kind=denom; else kind=coins; fi
  sed "s/__PACKAGE__/$n/" "$here/euler-$kind.go.in" > "$w/go-probe/internal/sol/$n/rusty_gopher_oracle_test.go"
done
python3 -I - "$w" <<'PY'
import random,sys
from pathlib import Path
w=Path(sys.argv[1])
r=random.Random(292668)
with (w/'coins.tape').open('w') as f:
    for i in range(4096):
        nominal=(i%9==0)
        coins=[] if i%17==0 else ([1,2,3,5,8] if nominal else [r.randint(1,42) for _ in range(r.randrange(9))])
        print(i%181,*coins,file=f)
(w/'denom.tape').write_text(''.join(f'{d}\n' for d in (*range(2,96),1_000_000)))
PY
native() {
  env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/cargo" RUSTC="$rb/rustc" RUSTDOC="$rb/rustdoc" CARGO_INCREMENTAL=0 CARGO_TARGET_DIR="$w/native-target" \
    RUSTFLAGS=-Awarnings "$rb/cargo" "$@"
}
for n in "${packages[@]}"; do
  if [[ $n == p0078 ]]; then kind=denom; want=97; nominal=55374; elif [[ $n == p0031 ]]; then kind=coins; want=4098; nominal=73682; else kind=coins; want=4098; nominal=190569291; fi
  (cd "$w/go-probe"; RG_EULER_TAPE="$w/$kind.tape" go test -mod=readonly "$flag" -count=1 -p 1 -buildvcs=false -v -run '^TestRustyGopherTape$' "./internal/sol/$n") > "$w/$n-go-probe.log"
  sed -n 's/^TRACE //p' "$w/$n-go-probe.log" > "$w/$n-go.rows"
  [[ $(wc -l < "$w/$n-go.rows") == "$want" ]]
  [[ $(head -1 "$w/$n-go.rows") == "solve $nominal" ]]
  for mode in debug release; do
    a=(); [[ $mode == debug ]] || a=(--release)
    native run --offline --locked -j1 -q --manifest-path "$w/$n-probe/Cargo.toml" "${a[@]}" --bin probe < "$w/$kind.tape" > "$w/$n-$mode.rows"
    cmp "$w/$n-go.rows" "$w/$n-$mode.rows"
  done
done
for mode in debug release; do
  a=(); [[ $mode == debug ]] || a=(--release)
  native test --offline --locked -j1 --manifest-path "$w/p0078-all/Cargo.toml" "${a[@]}" --lib -- --list >"$w/p0078-$mode.list" 2>&1
  [[ $(sed -n 's/^.*::\(g_Test_[^:]*\): test$/\1/p' "$w/p0078-$mode.list") == g_Test_compute ]]
  native test --offline --locked -j1 --manifest-path "$w/p0078-all/Cargo.toml" "${a[@]}" --lib g_Test_compute >"$w/p0078-$mode.log" 2>&1
  grep -E 'test .*g_Test_compute \.\.\. ok$' "$w/p0078-$mode.log"
done

# Establish that the second original row actually executed, not just that
# Cargo found the outer function. Mutate its distinct expectation in a
# disposable generated Rust copy. Go inputs and audited crates remain intact.
cp -a "$w/p0078-all" "$w/second-row-mutant"
python3 -I - "$w/second-row-mutant/src/ported/internal/sol/p0078/p0078_test.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
a='g_want: crate::go_string::Str::new(&[53,53,51,55,52,])'
assert s.count(a)==1
p.write_text(s.replace(a,a.replace('52,','53,')))
PY
rc=0; native test --offline --locked -j1 --manifest-path "$w/second-row-mutant/Cargo.toml" --lib g_Test_compute >"$w/second-row-mutant.log" 2>&1 || rc=$?
[[ $rc == 101 ]]
grep -F 'Go subtest failed: divisible by one million' "$w/second-row-mutant.log"
grep -E '^ +.*::g_Test_compute$' "$w/second-row-mutant.log"
grep -F 'test result: FAILED. 0 passed; 1 failed;' "$w/second-row-mutant.log"
echo 'PASS: 3 unchanged production packages, 1 unchanged Go-free unit root with two witnessed subtests, 4096+4096+95 differential inputs per Rust profile'
