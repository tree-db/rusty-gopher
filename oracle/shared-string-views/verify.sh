#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
d=$(cd "$here/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= RUSTFLAGS=-Awarnings
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
mkdir "$w/go" "$w/empty"
printf 'module example.org/rg/shared-views\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$here/main.go.in" "$w/go/main.go"
(cd "$w/go";go build -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/original" .)
"$w/original" >"$w/expected"
(cd "$d";go build -buildvcs=false -trimpath -o "$w/gopher" .)
"$w/gopher" translate --source "$w/go" --package . --tests omit --postprocess none \
  --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/rust"
str="$w/rust/src/go_string.rs"
grep -Fq 'pub struct Str(Rc<Vec<u8>>, usize, usize)' "$str"
cat >>"$str" <<'RS'
#[cfg(test)]
#[test]
fn shared_storage_views_are_relative_to_visible_bytes() {
    let raw = Str::new(b"hide\xff\x00bytes");
    let a = raw.view(Some(4), None);
    let b = a.view(Some(1), Some(3));
    assert_eq!(a.bytes().as_ptr(), raw.bytes().as_ptr().wrapping_add(4));
    assert_eq!(b.bytes().as_ptr(), raw.bytes().as_ptr().wrapping_add(5));
    drop(a);
    drop(raw);
    assert_eq!(b.bytes(), b"\x00b");
    assert_eq!(b.view(Some(2), None).len(), 0);
    assert!(std::panic::catch_unwind(|| b.view(None, Some(3))).is_err());
    let saved = b.clone();
    assert_eq!((b+&Str::new(b"?")).bytes(), b"\x00b?");
    assert_eq!(saved.bytes(), b"\x00b");
}
RS
for mode in debug release;do
  flags=()
  if [[ $mode == release ]];then flags+=(--release);fi
  (cd "$w/rust";cargo test --quiet --offline --locked --target-dir "$w/target" "${flags[@]}")
  (cd "$w/rust";cargo build --quiet --offline --locked --target-dir "$w/target" "${flags[@]}")
  (cd "$w/empty";env -i PATH="$w/empty" "$w/target/$mode/go2rust-output") >"$w/actual"
  cmp "$w/expected" "$w/actual"
done
# A view operating on whole storage instead of its visible window must fail.
sed -i 's/Self(self.0.clone(),self.1+lo,self.1+hi)/Self(self.0.clone(),lo,hi)/' "$str"
(cd "$w/rust";cargo build --quiet --offline --locked --target-dir "$w/target")
if (cd "$w/empty";env -i PATH="$w/empty" "$w/target/debug/go2rust-output") >"$w/mutant" 2>/dev/null;then
    ! cmp -s "$w/expected" "$w/mutant" || { echo 'view offset fault survived' >&2; exit 1; }
fi
printf 'PASS: raw bytes, nested/empty bounds, sharing, concatenation, byte copying, Builder/Repeat and offset fault\n'
