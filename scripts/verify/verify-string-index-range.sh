#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P); w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' && "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
c=${1:-"$w/go2rust"}; if [[ $# == 0 ]]; then (cd "$d";go build -p 1 -trimpath -buildvcs=false -o "$c" .);fi
c=$(realpath -- "$c"); p="$d/oracle/string-index-range";cp -a -- "$p/source" "$w/source"
for stage in a b;do "$c" translate --source "$w/source" --package . --tests omit --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$stage";done
diff -rq "$w/a" "$w/b"
cp "$p/shared.go.in" "$w/source/shared.go"
"$c" translate --source "$w/source" --package . --tests omit --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/shared"
grep -Fq 'pub struct Str(Rc<Vec<u8>>, usize, usize)' "$w/shared/src/go_string.rs"
grep -Fq 'pub struct Str(Rc<Vec<u8>>);' "$w/a/src/go_string.rs"
mkdir -p "$w/source/cmd/probe" "$w/a/src/bin";cp "$p/go.in" "$w/source/cmd/probe/main.go"
(cd "$w/source";go run -p 1 -gcflags=all=-d=variablemakethreshold=0 ./cmd/probe) > "$w/go.out";rm -r "$w/source"
python3 - "$p" "$w" <<'PYC'
import pathlib,re,sys
p,w=map(pathlib.Path,sys.argv[1:]);out=w/'a'
mod,=re.findall(r'pub mod (p_[0-9a-f]+)',(out/'src/lib.rs').read_text());(out/'src/bin/probe.rs').write_text((p/'rust.in').read_text().replace('MODULE',mod))
body=(out/'src/ported/scan.rs').read_text()
assert body.count('crate::go_string::rune_offsets(')==4
assert body.count('_grange.char_indices()')==1
assert body.count('g_s.get(')==3
assert '((g_s).clone()).get(' in body, 'computed index must keep the normal staged host'
PYC
mkdir "$w/shared/src/bin";cp "$w/a/src/bin/probe.rs" "$w/shared/src/bin/probe.rs"
for variant in a shared; do
for profile in debug release;do args=();if [[ "$profile" == release ]];then args=(--release);fi
 (cd "$w/$variant";cargo build --locked --offline "${args[@]}" --bin probe); env -i "$w/$variant/target/$profile/probe" > "$w/$profile.out";cmp "$w/go.out" "$w/$profile.out"
done
done
# Negative control: treating all bytes as rune starts must disagree with Go.
python3 - "$w/a/src/go_string.rs" <<'PYC'
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text();mark='next+=if first<0x80 { 1 } else { go_nonascii_width(&bytes[start..]) };'
assert s.count(mark)==1;p.write_text(s.replace(mark,'next+=1;'))
PYC
(cd "$w/a";cargo build --locked --offline --release --bin probe);env -i "$w/a/target/release/probe" > "$w/mutant.out"
if cmp -s "$w/go.out" "$w/mutant.out"; then echo 'raw-byte mutant escaped' >&2; exit 1;fi
echo "PASS: $(wc -l < "$w/go.out") Go/Rust rows per profile (six observations per row, both string storage variants); snapshot/rebinding/panic/computed-index/value controls; raw-byte mutant detected"
