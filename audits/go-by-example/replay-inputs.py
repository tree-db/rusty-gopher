#!/usr/bin/env python3
"""Go by Example exact input-aware transcripts: Embed Directive and Line Filters."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import selectors
import shutil
import signal
import subprocess
import tempfile
import time

HERE = Path(__file__).resolve().parent
PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
PROFILES = ("go", "debug", "release")
RUST_TARGET = "x86_64-unknown-linux-gnu"
SCHEMA = "rusty-gopher-gbe-input-transcripts-v2"
STREAM_CHUNKS = (b"first\r\n", b"tail")
SOURCE = {k: f"examples/{k}/{k}.go" for k in ("embed-directive", "line-filters")}

# Original programs and assets are not modified. These are finite external
# stdin workloads, not changes to the lesson source files.
CASES = {
    "embed-directive": [
        ("pinned-assets", b"", (0, b"", b"hello go\nhello go\n123\n456\n")),
    ],
    "line-filters": [
        ("ascii-crlf-partial", b"cedar\r\nSea Breeze\npine", (0, b"CEDAR\nSEA BREEZE\nPINE\n", b"")),
        ("unicode-invalid-empty", b"ma\xc3\xb1ana \xce\xbc\xff\r\n\nlast\r",
         (0, b"MA\xc3\x91ANA \xce\x9c\xef\xbf\xbd\n\nLAST\n", b"")),
        ("limit-after-emitted-line", b"first\r\n" + b"x"*65536 + b"\nignored\n",
         (1, b"FIRST\n", b"error: bufio.Scanner: token too long\n")),
        ("stdout-before-eof", None, (0, b"FIRST\nTAIL\n", b"")),
    ],
}


def require(ok, why):
    if not ok:
        raise ValueError(why)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def checked(cmd, cwd, env, timeout=120):
    args = list(map(str, cmd))
    p = subprocess.run(args, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                       capture_output=True, timeout=timeout)
    require(p.returncode == 0, f"{args!r}: exit {p.returncode}: {p.stdout!r} {p.stderr!r}")
    return p.stdout


def locked_inputs(upstream, env):
    git = ("git", "--no-replace-objects", "-C", upstream)
    require(checked((*git, "rev-parse", "HEAD"), upstream, env).decode().strip() == PIN,
            "wrong pinned Go by Example revision")
    sources = json.loads((HERE/"source-index.json").read_text())
    sidecars = json.loads((HERE/"auxiliary-index.json").read_text())
    roots = {x["path"]: x for x in sources if x["path"] in SOURCE.values()}
    assets = {x["path"]: x for x in sidecars
              if x["path"].startswith("examples/embed-directive/folder/")}
    require(set(roots) == set(SOURCE.values()) and set(assets) == {
        "examples/embed-directive/folder/file1.hash",
        "examples/embed-directive/folder/file2.hash",
        "examples/embed-directive/folder/single_file.txt",
    }, "pinned input inventory is incomplete or has drifted")
    files = {}
    for path, info in (roots | assets).items():
        blob = checked((*git, "rev-parse", f"{PIN}:{path}"), upstream, env).decode().strip()
        raw = checked((*git, "cat-file", "blob", blob), upstream, env)
        require(blob == info["sha"] and len(raw) == info["size"], f"pinned blob mismatch: {path}")
        files[path] = (raw, blob)
    # Ensure checked-in expected bytes track the authenticated original assets.
    a,b,c = [files["examples/embed-directive/folder/"+s][0]
             for s in ("single_file.txt", "file1.hash", "file2.hash")]
    require(CASES["embed-directive"][0][2][2] == a+a+b+c, "embedded text oracle no longer matches assets")
    return files


def stdin_workloads():
    """Archive only the bytes of finite, checked-in workload definitions."""
    for lesson, cases in CASES.items():
        for case, stdin, _ in cases:
            chunks = STREAM_CHUNKS if stdin is None else (stdin,)
            raw = b"".join(chunks)
            yield lesson, case, raw, dict(
                stdin_file=f"transcripts/{lesson}/{case}/stdin.bin",
                stdin_len=len(raw), stdin_sha256=sha(raw),
                stdin_chunk_lengths=[len(chunk) for chunk in chunks],
            )


def archive_stdin(out):
    manifest = {}
    for lesson, case, raw, record in stdin_workloads():
        path = out/record["stdin_file"]
        path.parent.mkdir(parents=True, exist_ok=True)
        with path.open("xb") as stream:
            stream.write(raw)
        manifest.setdefault(lesson, {})[case] = record
    return manifest


def collect_process(binary, cwd, env, stdin):
    p = subprocess.Popen([str(binary)], cwd=cwd, env=env, start_new_session=True,
                         stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    try:
        if stdin is not None:
            out,err = p.communicate(stdin, timeout=10)
            return p.returncode,out,err,False
        assert p.stdin is not None and p.stdout is not None
        first, tail = STREAM_CHUNKS
        p.stdin.write(first)
        p.stdin.flush()
        prefix = bytearray()
        deadline = time.monotonic() + 5
        with selectors.DefaultSelector() as ready:
            ready.register(p.stdout, selectors.EVENT_READ)
            while len(prefix) < len(b"FIRST\n"):
                remaining = deadline-time.monotonic()
                require(remaining > 0 and ready.select(remaining),
                        "no complete stdout line while stdin was still open")
                line = os.read(p.stdout.fileno(), len(b"FIRST\n")-len(prefix))
                require(bool(line), "stdout closed before the first streamed line")
                prefix += line
            require(not ready.select(0), "received an extra line or EOF before the last input was sent")
        require(prefix == b"FIRST\n" and p.poll() is None, f"bad streamed first line {prefix!r}")
        out,err = p.communicate(tail, timeout=5)
        return p.returncode,bytes(prefix)+out,err,True
    finally:
        if p.poll() is None:
            try:
                os.killpg(p.pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            p.communicate()


def run_profiles(go, rust, compiler, env, native, rust_env, slug, files, out, work, digest, stdin_cases, log):
    src, generated = work/"go",work/"generated"
    src.mkdir(parents=True)
    name = Path(SOURCE[slug]).name
    (src/"go.mod").write_text(f"module example.invalid/gobyexample/{slug}\n\ngo 1.26.3\n")
    relevant = {p:v for p,v in files.items() if p.startswith(f"examples/{slug}/")}
    for path,(raw,_) in relevant.items():
        dest = src/Path(path).relative_to(f"examples/{slug}")
        dest.parent.mkdir(parents=True,exist_ok=True)
        dest.write_bytes(raw)
    gold = work/"go-original"
    checked((go, "build", "-p", "1", "-trimpath", "-buildvcs=false",
             "-ldflags=-s -w", "-o", gold, "."), src, env, timeout=60)
    checked((compiler, "translate", "--source", src, "--package", ".", "--tests", "omit",
             "--postprocess", "none", "--out", generated), src, env, timeout=45)
    m = json.loads((generated/"go2rust-manifest.json").read_text())["files"]
    expected_source = sha(relevant[SOURCE[slug]][0])
    require(len(m) == 1 and m[0]["go"] == name and m[0]["sha256"] == expected_source,
            f"{slug}: missing original-to-Rust counterpart")
    leaf = generated/m[0]["rust"]
    require(leaf.is_file() and leaf.resolve() == leaf and leaf.is_relative_to(generated),
            f"{slug}: invalid generated leaf")
    generated_hashes = {str(f.relative_to(generated)):sha(f.read_bytes())
                        for f in sorted(generated.rglob("*")) if f.is_file() and f.resolve() == f}
    shutil.rmtree(src)  # Neither binary sees Go source or original embed assets.
    for profile in PROFILES:
        exe = gold
        if profile != "go":
            exe = work/f"rust-{profile}"
            opt, checks = ("0", "yes") if profile == "debug" else ("3", "no")
            args = (rust, "--edition=2021", "-Awarnings", "-C", f"opt-level={opt}",
                    "-C", f"debug-assertions={checks}", "-C", f"overflow-checks={checks}",
                    "--crate-name", "go2rust_output")
            link = ()
            if (generated/"src/lib.rs").is_file():
                lib = work/"libgo2rust_output.rlib"
                checked((*args, "--crate-type", "rlib", generated/"src/lib.rs", "-o", lib), work, rust_env)
                link = ("--extern", f"go2rust_output={lib}")
            checked((*args, *link, generated/"src/main.rs", "-o", exe), work, rust_env)
        for case, stdin, wanted in CASES[slug]:
            rc, stdout, stderr, live = collect_process(exe, work, native, stdin)
            case_out = (out/stdin_cases[case]["stdin_file"]).parent
            (case_out/f"{profile}.stdout").write_bytes(stdout)
            (case_out/f"{profile}.stderr").write_bytes(stderr)
            require((rc,stdout,stderr) == wanted and live == (stdin is None),
                    f"{slug}/{profile}/{case}: mismatch ({rc}, {stdout!r}, {stderr!r}, {live})")
            row = dict(lesson=slug,case=case,profile=profile,source_sha256=expected_source,
                       compiler_sha256=digest,**stdin_cases[case],
                       exit=rc,stdout_sha256=sha(stdout),stderr_sha256=sha(stderr),
                       stdout_observed_before_stdin_eof=live,status="verified")
            log.write(json.dumps(row,sort_keys=True)+"\n")
            log.flush()
    return { "inputs": {p:dict(git_blob=v[1],sha256=sha(v[0]),length=len(v[0])) for p,v in relevant.items()},
             "emitted_file_sha256":generated_hashes }


def pinned_rustc(wrapper, cwd, env):
    # Keep the shim basename, but do not let its default select a different
    # installed toolchain when the replay deliberately filters the environment.
    probe = dict(env, RUSTUP_TOOLCHAIN="1.93.1", RUSTUP_AUTO_INSTALL="0")
    # Honor a custom toolchain installation only when invoking the proxy.
    if "RUSTUP_HOME" in os.environ:
        probe["RUSTUP_HOME"] = os.environ["RUSTUP_HOME"]
    rust = Path(checked((wrapper, "--print", "sysroot"), cwd, probe).decode().strip())/"bin/rustc"
    version = checked((rust, "-Vv"), cwd, env).decode()
    require(version.startswith("rustc 1.93.1 ") and "host: "+RUST_TARGET in version.splitlines(),
            f"wrong Rust 1.93.1 Linux GNU toolchain at {rust}: {version!r}")
    return rust, version


def replay(upstream, compiler, digest, out):
    require(len(digest) == 64 and sha(compiler.read_bytes()) == digest,
            "incorrect previously built compiler SHA-256")
    require(not os.path.lexists(out), "output already exists")
    env = {k:v for k,v in os.environ.items() if k in ("HOME","PATH","GOCACHE","GOCACHEPROG",
                                 "GOMODCACHE","GOGC","GOMEMLIMIT","LD_LIBRARY_PATH","TMPDIR")}
    env.update(GOENV="off",GOWORK="off",GOTOOLCHAIN="local",GOFLAGS="",GOEXPERIMENT="",GOCOMPILEDEBUG="",
               GODEBUG="",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",
               GOPROXY="off",GOSUMDB="off",GOTELEMETRY="off",GOMAXPROCS="2",GIT_NO_LAZY_FETCH="1")
    go, wrapper = (shutil.which(tool,path=env["PATH"]) for tool in ("go","rustc"))
    require(go and wrapper,"pinned Go and Rust must already be installed")
    require(checked((go,"version"), upstream, env).strip() == b"go version go1.26.3 linux/amd64",
            "wrong stock Go 1.26.3 toolchain")
    rust, version = pinned_rustc(wrapper, upstream, env)
    files = locked_inputs(upstream,env)
    out.mkdir()
    stdin_manifest = archive_stdin(out)
    results = {}
    # Scratch is outside the deliverable folder, so even an interrupted job
    # cannot accidentally archive original fixtures, binaries or linker paths.
    with tempfile.TemporaryDirectory(prefix=".input-work-",dir=out.parent) as d:
        work = Path(d)
        tools,tmp = work/"native-tools",work/"tmp"
        tools.mkdir()
        tmp.mkdir()
        env.update(TMPDIR=str(tmp),GOTMPDIR=str(tmp))
        for name in ("cc","gcc","ld","ar","as"):
            if found := shutil.which(name,path=env["PATH"]):
                (tools/name).symlink_to(Path(found).resolve())
        native = dict(PATH=str(tools),HOME=str(work),LANG="C.UTF-8",TZ="UTC",TMPDIR=str(tmp))
        require(not shutil.which("go",path=native["PATH"]), "native PATH unexpectedly contains Go")
        rust_env = dict(native)
        if "LD_LIBRARY_PATH" in env:
            rust_env["LD_LIBRARY_PATH"] = env["LD_LIBRARY_PATH"]
        with (out/"results.jsonl").open("x") as log:
            for slug in SOURCE:
                per_lesson = work/slug
                per_lesson.mkdir()
                results[slug] = run_profiles(go,rust,compiler,env,native,rust_env,slug,files,out,
                                             per_lesson,digest,stdin_manifest[slug],log)
    require(sha(compiler.read_bytes()) == digest, "compiler changed during replay")
    (out/"summary.json").write_text(json.dumps(dict(
        schema=SCHEMA, upstream_commit=PIN, compiler_sha256=digest, rust_version=version,
        profile="default", runtime_profiles=list(PROFILES), lessons=results,
        stdin_workloads=stdin_manifest,
        input_cases=sum(map(len,CASES.values())), verified_original_lessons=len(results),
    ),indent=2,sort_keys=True)+"\n")
    print("2 unchanged lessons; 5 input cases in each of Go and both Go-free Rust profiles.",flush=True)


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("upstream",type=Path)
    p.add_argument("compiler",type=Path)
    p.add_argument("expected_compiler_sha256")
    p.add_argument("fresh_output",type=Path)
    a=p.parse_args()
    replay(a.upstream.resolve(strict=True),a.compiler.resolve(strict=True),
           a.expected_compiler_sha256,a.fresh_output.absolute())
