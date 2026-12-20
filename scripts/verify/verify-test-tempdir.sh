#!/usr/bin/env bash
set -euo pipefail
[[ $# -eq 1 ]] || { echo 'usage: verify-test-tempdir.sh /absolute/path/to/go2rust' >&2; exit 2; }
compiler=$(realpath "$1")
repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd -P)
scratch=$(mktemp -d "${RUNNER_TEMP:-/tmp}/rg-test-tempdir.XXXXXXXX")
trap 'rm -rf -- "$scratch"' EXIT
mkdir "$scratch/source" "$scratch/go-tmp" "$scratch/tools" "$scratch/empty" "$scratch/cargo-home"
mkdir -m700 "$scratch/rust-tmp"
mkdir -m750 "$scratch/invalid-rust-tmp"
printf '%s\n' 'module tempcontrol' 'go 1.26.3' >"$scratch/source/go.mod"
printf '%s\n' 'package tempcontrol' >"$scratch/source/control.go"
cat >"$scratch/source/control_test.go" <<'GO'
package tempcontrol
import("os";"testing")
func TestPrivateTemporaryDescriptor(t *testing.T) {
 d:=t.TempDir()
 f,err:=os.CreateTemp(d,"part*.leaf")
 if err!=nil { t.Fatal(err) }
 if _,err:=f.Write([]byte("kept"));err!=nil { t.Fatal(err) }
 if err:=f.Sync();err!=nil { t.Fatal(err) }
 if err:=f.Close();err!=nil { t.Fatal(err) }
}
GO
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off
[[ $(go version) = 'go version go1.26.3 linux/amd64' ]]
(cd "$scratch/source"; TMPDIR="$scratch/go-tmp" go test -count=1 -v .) >"$scratch/go.log"
grep -E '^--- PASS: TestPrivateTemporaryDescriptor ' "$scratch/go.log"
[[ $(grep -c '^--- PASS: ' "$scratch/go.log") -eq 1 ]]
test -z "$(find "$scratch/go-tmp" -mindepth 1 -maxdepth 1 -print -quit)"
"$compiler" translate --source "$scratch/source" --package . --tests unit-examples --out "$scratch/rust"
python3 -IB - "$scratch/source" "$scratch/rust" <<'PY'
from pathlib import Path
import hashlib,json,re,sys
source,rust = map(Path,sys.argv[1:])
post=json.loads((rust/"go2rust-postprocess.json").read_text())
assert post["schema"]=="go2rust-postprocess/v1" and post["mode"]=="fix"
assert post["rustfmt"].startswith("rustfmt ")
entries=json.loads((rust/"go2rust-manifest.json").read_text())["files"]
assert len(entries)==2 and {e["go"] for e in entries}=={"control.go","control_test.go"}
for e in entries:
    assert e["sha256"]==hashlib.sha256((source/e["go"]).read_bytes()).hexdigest()
    assert e["role"]==("test" if e["go"].endswith("_test.go") else "production")
    assert (rust/e["rust"]).resolve().is_relative_to(rust) and (rust/e["rust"]).is_file()
assert (rust/"src/go_test_temp.rs").is_file()
[unit]=[e for e in entries if e["role"]=="test"]
text=(rust/unit["rust"]).read_text()
ops=list(re.finditer(r'\b(?:TestOwnedTemp\s*::\s*(new)|scope\s*\.\s*(create|write|sync|close|finish))\s*\(',text))
assert [m.group(1) or m.group(2) for m in ops]==["new","create","write","sync","close","finish"],text
for method,want in (("create",b"part*.leaf"),("write",b"kept")):
    m=re.search(r"\bscope\s*\.\s*"+method+r"\s*\(\s*(b\"[^\"]*\"|&\s*\[[0-9,\s]+\])\s*\)",text)
    assert m,(method,text)
    operand=m.group(1)
    actual=operand[2:-1].encode() if operand.startswith('b"') else bytes(map(int,re.findall(r"[0-9]+",operand)))
    assert actual==want,(method,actual,want)
PY
# Compile valid Go mutants without running them; Rust must refuse atomically.
python3 -IB - "$scratch" <<'PY_NEGATIVE'
from pathlib import Path
import sys
scratch=Path(sys.argv[1]); source=scratch/"source"
original=(source/"control_test.go").read_text()
variants={
    "uncovered-os": original+'\nfunc UncoveredTempDir() string { return os.TempDir() }\n',
    "different-directory": original.replace('os.CreateTemp(d,','os.CreateTemp(d+"",'),
    "unchecked-close": original.replace('if err:=f.Close();err!=nil { t.Fatal(err) }','f.Close()'),
    "extra-failure-behavior": original.replace('if err!=nil { t.Fatal(err) }','if err!=nil { t.Log("create failed"); t.Fatal(err) }'),
}
for name,mutant in variants.items():
    assert mutant!=original,name
    dest=scratch/f"negative-{name}";dest.mkdir()
    for filename in ("go.mod","control.go"):
        (dest/filename).write_bytes((source/filename).read_bytes())
    (dest/"control_test.go").write_text(mutant)
PY_NEGATIVE
for case in uncovered-os different-directory unchecked-close extra-failure-behavior; do
    input="$scratch/negative-$case"
    (cd "$input"; TMPDIR="$scratch/go-tmp" go test -run '^$' .) >"$scratch/$case.go.log"
    status=0
    "$compiler" translate --source "$input" --package . --tests unit-examples \
      --out "$scratch/deny-$case" >"$scratch/$case.stdout" 2>"$scratch/$case.stderr" || status=$?
    [[ "$status" -eq 2 && ! -e "$scratch/deny-$case" ]]
    grep -F 'unsupported import os' "$scratch/$case.stderr" "$scratch/$case.stdout"
    rm -rf -- "$input"
done
rm -rf -- "$scratch/source"
[[ ! -e "$scratch/source" ]]
for tool in cargo rustc rustdoc cc gcc as ld ar; do
    ln -s "$(command -v "$tool")" "$scratch/tools/$tool"
done
for profile in debug release; do
    flag=()
    if [[ "$profile" = release ]]; then flag=(--release); fi
    (unset GOROOT GOPATH GOMODCACHE GOENV; export PATH="$scratch/tools"
      if command -v go >/dev/null; then echo 'Go leaked into Rust build PATH' >&2; exit 1; fi
      CARGO_HOME="$scratch/cargo-home" CARGO_TARGET_DIR="$scratch/target" cargo test --offline --locked --no-run --lib "${flag[@]}" --manifest-path "$scratch/rust/Cargo.toml" --message-format=json) >"$scratch/$profile.jsonl"
    exe=$(python3 -IB -c 'import json,sys; [v]=[j["executable"] for j in map(json.loads,sys.stdin) if j.get("reason")=="compiler-artifact" and j.get("profile",{}).get("test") and j.get("executable")];print(v)' <"$scratch/$profile.jsonl")
    TMPDIR="$scratch/rust-tmp" PATH="$scratch/empty" "$exe" --list --format terse >"$scratch/$profile.list"
    grep -E '(::g_TestPrivateTemporaryDescriptor|::test_private_temporary_descriptor): test$' "$scratch/$profile.list"
    [[ $(grep -c ': test$' "$scratch/$profile.list") -eq 1 ]]
    TMPDIR="$scratch/rust-tmp" PATH="$scratch/empty" "$exe" --test-threads 1 >"$scratch/$profile.log"
    grep -F 'test result: ok. 1 passed; 0 failed; 0 ignored;' "$scratch/$profile.log"
    status=0
    TMPDIR="$scratch/invalid-rust-tmp" PATH="$scratch/empty" "$exe" --test-threads 1 \
      >"$scratch/$profile.invalid.log" 2>&1 || status=$?
    [[ "$status" -eq 101 ]]
    grep -F 'temporary-file profile: explicit stable canonical mode-0700 TMPDIR is required' "$scratch/$profile.invalid.log"
    grep -F 'test result: FAILED. 0 passed; 1 failed;' "$scratch/$profile.invalid.log"
    test -z "$(find "$scratch/invalid-rust-tmp" -mindepth 1 -maxdepth 1 -print -quit)"
    test -z "$(find "$scratch/rust-tmp" -mindepth 1 -maxdepth 1 -print -quit)"
done
printf '%s\n' "Verified one synthetic TempDir/Write/Sync/Close control: Go 1.26.3 and native Go-free Rust debug and release; no retained directory contents."

# Exercise constructor and cleanup failures separately against the exact runtime.
# Both controls use the verifier-owned root only.
python3 -IB - "$repo_root/internal/compiler" "$scratch/anchored-control.rs" <<'PY_RUNTIME'
from pathlib import Path
import sys
source_dir,output=map(Path,sys.argv[1:])
sources=[]
for leaf in ("native_regular_read_runtime.go","native_regular_write_runtime.go","native_regular_temp_runtime.go"):
    raw=(source_dir/leaf).read_text()
    sources.append(raw.split("`",1)[1].rsplit("`",1)[0])
output.write_text("\n".join(sources))
PY_RUNTIME
cat >> "$scratch/anchored-control.rs" <<'RUST_CONTROL'

#[test]
fn test_owned_temp_control() {
 use std::io::Read;
 let mut t = TestOwnedTemp::new().unwrap_or_else(|e| panic!("{}", String::from_utf8_lossy(&e.0)));
 let dir=t.scope.dir.as_ref().unwrap().path.clone();
 t.create(b"part*.leaf").unwrap_or_else(|e| panic!("{}",String::from_utf8_lossy(&e.0)));
 t.write(b"kept").unwrap_or_else(|e| panic!("{}",String::from_utf8_lossy(&e.0)));
 t.sync().unwrap_or_else(|e| panic!("{}",String::from_utf8_lossy(&e.0)));
 t.close().unwrap_or_else(|e| panic!("{}",String::from_utf8_lossy(&e.0)));
 assert!(t.file.is_none());
 let pin = t.identity_pin.as_ref().expect("independent identity must outlive checked close");
 let d=t.scope.dir.as_ref().unwrap();
 assert!(TempIdentity::of(&pin.metadata().unwrap())==d.child.as_ref().unwrap().1);
 assert!(pin.metadata().unwrap().is_file());
 let (leaf,id)=d.child.as_ref().unwrap();
 let mut f=OpenOptions::new().read(true).custom_flags(LINUX_NOFOLLOW|LINUX_NONBLOCK)
   .open(d.anchor().join(std::ffi::OsStr::from_bytes(leaf))).unwrap();
 assert!(TempIdentity::of(&f.metadata().unwrap())==*id);
 let mut got=Vec::new();
 f.read_to_end(&mut got).unwrap();
 assert_eq!(got,b"kept");
 drop(f);t.finish().unwrap_or_else(|e| panic!("{}",String::from_utf8_lossy(&e.0)));
 assert!(!dir.exists());
}

#[test]
fn constructor_failure_unwinds_scoped() {
    let failed=std::panic::catch_unwind(|| {
        TestOwnedTemp::from_scope(TempScope::anchored_root(PathBuf::from("relative-not-probed"),false)
            .unwrap_or_else(|e|e.test_failure())).unwrap_or_else(|e|e.test_failure());
    });
    assert!(failed.is_err());
}

#[test]
fn unknown_child_refuses_cleanup() {
    let mut t=TestOwnedTemp::new().unwrap_or_else(|e|e.test_failure());
    t.create(b"part*.leaf").unwrap_or_else(|e|e.test_failure());
    t.close().unwrap_or_else(|e|e.test_failure());
    let known=t.display_path();
    let dir=t.scope.dir.as_ref().unwrap().path.clone();
    let unknown=dir.join("unknown-control-leaf");
    File::create_new(&unknown).unwrap();
    assert!(t.finish().is_err());
    assert!(unknown.is_file());
    assert!(known.is_file());
    std::fs::remove_file(unknown).unwrap();
    std::fs::remove_file(known).unwrap();
    std::fs::remove_dir(dir).unwrap();
}
#[test]
fn owned_scope_exit_cleans_live_descriptor() {
    let (dir,child);
    {
        let mut t=TestOwnedTemp::new().unwrap_or_else(|e|e.test_failure());
        t.create(b"ordinary*.leaf").unwrap_or_else(|e|e.test_failure());
        t.write(b"owned").unwrap_or_else(|e|e.test_failure());
        dir=t.scope.dir.as_ref().unwrap().path.clone();
        child=t.display_path();
        let writer=t.file.as_ref().expect("owned live file");
        let ordinary=writer.metadata().unwrap();
        let fallback=temp_descriptor_path_metadata(writer).unwrap();
        assert!(TempIdentity::of(&ordinary)==TempIdentity::of(&fallback));
        assert!(fallback.is_file());
        assert!(child.is_file());
        assert!(dir.is_dir());
        // Ordinary lexical scope exit with an open writer exercises the
        // unfinished-state destructor also used when a test unwinds.
    }
    assert!(!child.exists());
    assert!(!dir.exists());
}
#[test]
fn owned_scope_unwind_cleans_live_descriptor() {
    let mut created = None;
    let outcome = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let mut t = TestOwnedTemp::new().unwrap_or_else(|e| e.test_failure());
        t.create(b"unwind*.leaf").unwrap_or_else(|e| e.test_failure());
        t.write(b"owned").unwrap_or_else(|e| e.test_failure());
        let dir = t.scope.dir.as_ref().unwrap().path.clone();
        let child = t.display_path();
        assert!(t.file.is_some() && child.is_file() && dir.is_dir());
        created = Some((dir, child));
        // An ordinary test panic after successful acquisition: no failing
        // filesystem call, rename, competing operation, or fault injection.
        TempFailure(b"owned-scope unwind control".to_vec()).test_failure();
    }));
    let payload = outcome.expect_err("synthetic test panic must unwind");
    assert_eq!(
        payload.downcast_ref::<String>().map(String::as_str),
        Some("owned-scope unwind control")
    );
    let (dir, child) = created.expect("test completed successful acquisition");
    assert!(!child.exists());
    assert!(!dir.exists());
}
RUST_CONTROL
for profile in debug release; do
    opt=()
    if [[ "$profile" = release ]]; then opt=(-O); fi
    PATH="$scratch/tools" rustc --edition 2021 -Awarnings --test "${opt[@]}" "$scratch/anchored-control.rs" -o "$scratch/runtime-test"
    TMPDIR="$scratch/rust-tmp" PATH="$scratch/empty" "$scratch/runtime-test" --test-threads=1 >"$scratch/$profile.runtime.log"
    grep -F 'test result: ok. 5 passed; 0 failed; 0 ignored;' "$scratch/$profile.runtime.log"
    test -z "$(find "$scratch/rust-tmp" -mindepth 1 -maxdepth 1 -print -quit)"
done
