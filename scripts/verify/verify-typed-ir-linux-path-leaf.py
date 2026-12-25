#!/usr/bin/env python3
"""Pinned Linux differential for the raw-byte policy leaf only, not provider admission."""
import argparse
import hashlib
import itertools
import os
from pathlib import Path
import random
import shutil
import subprocess
import tempfile

GO_SRC = r"""package main
import ("bufio"; "encoding/hex"; "fmt"; "os"; "path/filepath")
func main() {
  scan := bufio.NewScanner(os.Stdin)
  scan.Buffer(make([]byte, 4096), 1048576)
  out := bufio.NewWriter(os.Stdout)
  for scan.Scan() {
    raw, err := hex.DecodeString(scan.Text())
    if err != nil { panic(err) }
    s := string(raw)
    fmt.Fprintf(out, "%x\t%x\n", filepath.Dir(s), filepath.FromSlash(s))
  }
  if err := scan.Err(); err != nil { panic(err) }
  if err := out.Flush(); err != nil { panic(err) }
}
"""

RUST_SRC = r"""mod go_native_byte_lexical;
use std::io::{self, BufRead, Write};
fn decode(s: &str) -> Vec<u8> {
    assert_eq!(s.len() % 2, 0);
    (0..s.len()).step_by(2)
        .map(|i| u8::from_str_radix(&s[i..i+2], 16).unwrap()).collect()
}
fn encode(raw: &[u8], out: &mut impl Write) {
    const DIGITS: &[u8] = b"0123456789abcdef";
    for &byte in raw {
        out.write_all(&[DIGITS[(byte >> 4) as usize], DIGITS[(byte & 15) as usize]]).unwrap();
    }
}
fn main() {
    let stdin = io::stdin();
    let mut out = io::BufWriter::new(io::stdout().lock());
    for line in stdin.lock().lines() {
        let raw = decode(&line.unwrap());
        encode(&go_native_byte_lexical::dir(&raw), &mut out);
        out.write_all(b"\t").unwrap();
        encode(&go_native_byte_lexical::from_slash(&raw), &mut out);
        out.write_all(b"\n").unwrap();
    }
    out.flush().unwrap();
}
"""

def run(args, cwd, env, stdin=None):
    return subprocess.run(args, cwd=cwd, env=env, input=stdin, check=False,
                          capture_output=True, timeout=180)

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--kernel", type=Path, default=Path(
        "internal/compiler/runtime/go_native_byte_lexical.rs"))
    p.add_argument("--evidence-dir", required=True, type=Path)
    args = p.parse_args()
    evidence = args.evidence_dir.resolve()
    evidence.mkdir(parents=True, exist_ok=False)
    def retained(name, result):
        (evidence / (name + ".stdout")).write_bytes(result.stdout)
        (evidence / (name + ".stderr")).write_bytes(result.stderr)
        (evidence / (name + ".status")).write_text(str(result.returncode) + "\n")
        result.check_returncode()
        return result
    kernel = args.kernel.resolve()
    env = dict(os.environ, GOENV="off", GOWORK="off", GOTOOLCHAIN="local",
               GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
               GOFLAGS="", GOEXPERIMENT="", GODEBUG="", GOPROXY="off",
               GOSUMDB="off", GOCACHEPROG="", GOFIPS140="off")
    alphabet = b"/.ab\\\x00\xff"
    paths = [bytes(path) for n in range(7) for path in itertools.product(alphabet, repeat=n)]
    rng = random.Random(0xC17A)
    for _ in range(4096):
        # Mixed raw bytes, including malformed UTF-8 and deliberate dot paths.
        pieces = [rng.choice((b"..", b".", b"", b"a", bytes(
            rng.randrange(256) for _ in range(rng.randrange(12)))))
                  for _ in range(rng.randrange(40))]
        paths.append(b"/".join(pieces))
    paths.extend((b"/" * 4096, b"../" * 4096, b"a/../" * 4096, b"x" * 65536 + b"/y"))
    payload = b"".join(path.hex().encode("ascii") + b"\n" for path in paths)
    (evidence / "input.hex").write_bytes(payload)
    (evidence / "kernel.sha256").write_text(hashlib.sha256(kernel.read_bytes()).hexdigest() + "\n")
    with tempfile.TemporaryDirectory() as tmp:
        work = Path(tmp)
        assert retained("go_env", run(["go", "env", "GOVERSION", "GOOS", "GOARCH", "GOHOSTOS",
                    "GOHOSTARCH"], work, env)).stdout.split() == [
                        b"go1.26.3", b"linux", b"amd64", b"linux", b"amd64"]
        version = retained("rust_version", run(["rustc", "--version", "--verbose"], work, env)).stdout
        assert b"release: 1.93.1\n" in version and b"host: x86_64-unknown-linux-gnu\n" in version
        (work / "native.go").write_text(GO_SRC)
        (work / "main.rs").write_text(RUST_SRC)
        shutil.copyfile(kernel, work / "go_native_byte_lexical.rs")
        retained("go_build", run(["go", "build", "-o", "go_native", "native.go"], work, env))
        expected = retained("go_run", run([str(work / "go_native")], work, env, payload))
        assert not expected.stderr
        rows = expected.stdout.splitlines()
        assert len(rows) == len(paths)
        for profile, flags in (("debug", []), ("release", ["-C", "opt-level=3"])):
            out = "rust_" + profile
            retained(out + "_build", run(["rustc", "--edition=2021", *flags, "main.rs", "-o", out], work, env))
            actual = retained(out + "_run", run([str(work / out)], work, env, payload))
            assert not actual.stderr
            if actual.stdout != expected.stdout:
                from itertools import zip_longest
                for i, (a, b) in enumerate(zip_longest(rows, actual.stdout.splitlines())):
                    if a != b:
                        raise AssertionError((profile, i, paths[i].hex() if i < len(paths) else None, a, b))
                raise AssertionError((profile, "raw byte mismatch"))
            print(profile, len(paths), "cases", hashlib.sha256(actual.stdout).hexdigest())
        print("kernel_sha256", hashlib.sha256(kernel.read_bytes()).hexdigest())
        print("input_sha256", hashlib.sha256(payload).hexdigest())
        print("native_sha256", hashlib.sha256(expected.stdout).hexdigest())

if __name__ == "__main__":
    main()
