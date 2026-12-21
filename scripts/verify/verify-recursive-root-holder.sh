#!/usr/bin/env bash
# Replay the unchanged queue production package and a separate positive typed
# holder test; no claim about translating the upstream queue unit test.
set -euo pipefail
mode=checkout
if [[ ${1-} == --package-tree ]]; then
    mode=tree
    shift
fi
[[ $# == 3 ]] || { echo "usage: $0 [--package-tree] CLI PINNED_QUEUE_CHECKOUT FRESH_EVIDENCE_DIR" >&2; exit 2; }
cli=$(realpath -e "$1")
checkout=$(realpath -e "$2")
mkdir -- "$3"
out=$(realpath -e "$3")
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -- "$w"/{rust-only,home,tmp}
export GOENV=off GOWORK=off GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOMAXPROCS=2 TMPDIR="$w/tmp" GOTMPDIR="$w/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG
rustbin="$(rustc --print sysroot)/bin"
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $("$rustbin/rustc" --version | awk '{print $2}') == 1.93.1 ]]
for tool in cargo rustc rustdoc; do ln -s "$rustbin/$tool" "$w/rust-only/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(realpath -e "$(command -v "$tool")")" "$w/rust-only/$tool"; done
if PATH="$w/rust-only" command -v go >/dev/null; then exit 2; fi
sha256sum "$cli" >"$out/compiler.sha256"
go version -m "$cli" >"$out/compiler-build-info"

commit=5f1db25d065fd47fa90a90f18c05b6a6e418c830
top=0638351d1522bcfab8220bb3a74912dac0dd9f54
queue=ac24532eea2386b65663f7897dfeb0d7f5cf9f75
upstream=(git --no-replace-objects -C "$checkout")
if [[ $mode == checkout ]]; then
    [[ $("${upstream[@]}" rev-parse HEAD) == "$commit" ]]
    [[ $("${upstream[@]}" rev-parse 'HEAD^{tree}') == "$top" ]]
    [[ $("${upstream[@]}" rev-parse 'HEAD:data-structures/queue') == "$queue" ]]
else
    # Offline replay by Git package tree alone, not an assertion of having
    # checked out the entire upstream commit on this machine.
    [[ $("${upstream[@]}" cat-file -t "$queue") == tree ]]
fi
printf 'origin reference: %s\nverified package tree: %s\nsource admission: %s\n' \
    "$commit" "$queue" "$mode" >"$out/upstream.txt"
mkdir -- "$w/fifo" "$w/holder"
"${upstream[@]}" archive "$queue" | tar -xf - -C "$w/fifo"
(cd "$w/fifo"; sha256sum -c <<'HASH'
752b0b89d24f6a1ee5ac8226301cf5a137dd39dc838dd5dabd8c3d27ee07db90  linked-queue.go
98a4165b4fa354b425ed160828f69e9d1277d55fd1228fce507a2406dd9ff8dc  linked-queue_test.go
HASH
) >"$out/upstream-files.log"
printf 'module example.invalid/queue-replay\n\ngo 1.26.0\n' >"$w/fifo/go.mod"
mkdir -p -- "$w/fifo/cmd/replay"
cat >"$w/fifo/cmd/replay/main.go" <<'GO'
package main

import (
	"fmt"

	queue "example.invalid/queue-replay"
)

func main() {
	q := &queue.LinkedQueue{}
	other := &queue.LinkedQueue{}
	fmt.Println(q.Size())
	q.Add("quartz")
	q.Add("ink")
	other.Add("separate")
	fmt.Println(q.Size())
	fmt.Println(other.Size())
	fmt.Println(q.Peek())
	fmt.Println(q.Peek())
	fmt.Println(other.Peek())
	q.Remove()
	q.Add("雪")
	fmt.Println(q.Peek())
	fmt.Println(q.Size())
	q.Remove()
	fmt.Println(q.Peek())
	q.Remove()
	fmt.Println(q.Size())
	fmt.Println(other.Peek())
	other.Remove()
	fmt.Println(other.Size())
}
GO
mkdir -- "$out"/{production,holdout}
printf '0\n2\n1\nquartz\nquartz\nseparate\nink\n2\n雪\n0\nseparate\n0\n' >"$out/production/expected.stdout"
(cd "$w/fifo"; go build -mod=readonly -p=1 -o "$w/oracle" ./cmd/replay)
timeout 10s env -i "$w/oracle" >"$out/production/go.stdout" 2>"$out/production/go.stderr"
test ! -s "$out/production/go.stderr"
cmp "$out/production/expected.stdout" "$out/production/go.stdout"

printf 'module example.invalid/root-holder-replay\n\ngo 1.26.0\n' >"$w/holder/go.mod"
cat >"$w/holder/holder.go" <<'GO'
package holder

type vertex struct {
	value int
	next  *vertex
}

type roots struct {
	first *vertex
	last  *vertex
	count int
}
GO
cat >"$w/holder/holder_test.go" <<'GO'
package holder

import "testing"

func TestOwnershipAliases(t *testing.T) {
	h := &roots{}
	alias := h
	if alias != h || h.first != nil || h.last != nil {
		t.Fatal("zero holder or pointer alias")
	}

	n := &vertex{value: 7}
	distinct := &vertex{value: 7}
	n.next = n
	h.first = n
	h.last = n
	h.count = 1
	saved := *h

	if saved.first != saved.last || saved.first == distinct {
		t.Fatal("copy did not preserve distinct node identities")
	}
	alias.first.value = 11
	if saved.first.value != 11 {
		t.Fatal("aliased node update was copied instead of shared")
	}

	*h = roots{}
	if alias.first != nil || alias.last != nil || alias.count != 0 {
		t.Fatal("reset did not update the addressable holder")
	}
	if saved.count != 1 || saved.first != saved.last || saved.first.next != n || saved.first.value != 11 {
		t.Fatal("copy lost its counters or live graph")
	}

	saved.first.next = distinct
	if n.next != distinct {
		t.Fatal("rewire through a copied holder changed a different graph")
	}
}
GO
(cd "$w/holder"; go test -mod=readonly -p=1 -count=1 -run '^TestOwnershipAliases$' -v .) >"$out/holdout/go.log"
grep -Eq '^--- PASS: TestOwnershipAliases \(' "$out/holdout/go.log"

translate() {
    local group=$1 source=$2 pkg=$3 tests=$4
    "$cli" translate --source "$source" --package "$pkg" --tests "$tests" \
        --postprocess none --out "$w/$group" >"$out/$group/translate.stdout" 2>"$out/$group/translate.stderr"
    python3 -IB - "$group" "$source" "$w/$group" <<'PY'
import hashlib, json, sys
from pathlib import Path
group, source, rust = sys.argv[1], Path(sys.argv[2]), Path(sys.argv[3])
roles = {
    "production":{"linked-queue.go":"production", "cmd/replay/main.go":"production"},
    "holdout":{"holder.go":"production", "holder_test.go":"test"},
}[group]
rows = json.loads((rust / "go2rust-manifest.json").read_text())["files"]
assert len(rows) == len(roles), rows
assert {row["go"]: row["role"] for row in rows} == roles, rows
for row in rows:
    assert row["sha256"] == hashlib.sha256((source / row["go"]).read_bytes()).hexdigest(), row
    assert row["rust"] == "src/ported/" + row["go"].removesuffix(".go") + ".rs", row
    assert (rust / row["rust"]).is_file(), row
assert not list(rust.rglob("*.go"))
PY
    cp -- "$w/$group/go2rust-manifest.json" "$out/$group/"
}
translate production "$w/fifo" ./cmd/replay omit
translate holdout "$w/holder" . unit-examples
rm -r -- "$w/fifo" "$w/holder"

for group in production holdout; do
    action=(build)
    if [[ $group == holdout ]]; then action=(test --lib --no-run); fi
    for profile in debug release; do
        flags=()
        if [[ $profile == release ]]; then flags=(--release); fi
        log="$out/$group/$profile"
        (cd "$w/$group"; timeout 90s env -i "PATH=$w/rust-only" "HOME=$w/home" "TMPDIR=$TMPDIR" \
            "CARGO_HOME=$w/home/cargo" CARGO_NET_OFFLINE=true CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 \
            RUSTFLAGS=-Awarnings cargo "${action[@]}" --offline --locked --message-format=json "${flags[@]}") \
            >"$log.build.jsonl" 2>"$log.build.stderr"
        exe=$(python3 -IB - "$log.build.jsonl" <<'PY'
import json, sys
from pathlib import Path
rows = [json.loads(line) for line in Path(sys.argv[1]).read_text().splitlines()]
[exe] = [row["executable"] for row in rows if row.get("reason") == "compiler-artifact" and row.get("executable")]
print(exe)
PY
)
        if [[ $group == holdout ]]; then
            timeout 10s env -i "$exe" --list --format terse >"$log.list"
            fullname=$(python3 -IB - "$log.list" <<'PY'
import sys
from pathlib import Path
[name] = [line.removesuffix(": test") for line in Path(sys.argv[1]).read_text().splitlines()
          if line.endswith(": test")]
assert name.split("::")[-1] == "g_TestOwnershipAliases", name
print(name)
PY
)
            timeout 10s env -i "$exe" --exact "$fullname" --test-threads=1 --nocapture \
                >"$log.stdout" 2>"$log.stderr"
            grep -Fxq "test $fullname ... ok" "$log.stdout"
            grep -Fq '1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$log.stdout"
        else
            timeout 10s env -i "$exe" >"$log.stdout" 2>"$log.stderr"
            cmp "$out/$group/go.stdout" "$log.stdout"
        fi
        test ! -s "$log.stderr"
    done
done
echo 'PASS: unchanged queue production plus external FIFO client, and separate holder alias identity test, in Go and Go-free Rust debug/release'
