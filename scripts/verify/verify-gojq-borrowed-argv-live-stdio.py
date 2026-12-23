#!/usr/bin/env python3
"""Qualify actual inherited, unbuffered stdout/stderr, stdin, argv and closed init in one authored program."""
import argparse
import fcntl
import json
import os
from pathlib import Path
import runpy
import selectors
import re
import shutil
import signal
import socket
import subprocess
import time

FD = runpy.run_path(str(Path(__file__).resolve().with_name("verify-gojq-v1-use-number-stdin-fd.py")))
require, run, sha, capture, jwrite = (FD[k] for k in ("require", "run", "sha", "capture", "jwrite"))
read_project, archive_project, rust_env, linked_binary = (FD[k] for k in (
    "read_project", "archive_project", "rust_env", "linked_binary"))

MODULE = "module example.invalid/borrowed-process-streams\n\ngo 1.26.3\n".encode()
ENTRY = "package main\n\nimport (\n\t\"os\"\n\n\t\"example.invalid/borrowed-process-streams/launch\"\n)\n\nfunc main() { os.Exit(launch.Run()) }\n".encode()
LAUNCH = "package launch\n\nimport (\n\t\"fmt\"\n\t\"io\"\n\t\"os\"\n)\n\ntype endpoint struct {\n\tinput io.Reader\n\toutput io.Writer\n\tdiagnostic io.Writer\n}\n\nvar prefix string\n\nfunc init() {\n\tprefix = \"out:\"\n}\n\nfunc Run() int {\n\treturn (&endpoint{input: os.Stdin, output: os.Stdout, diagnostic: os.Stderr}).run(os.Args[1:])\n}\n\nfunc (e *endpoint) run(args []string) int {\n\tif len(args) != 1 {\n\t\treturn 2\n\t}\n\tif args[0] != \"check\" {\n\t\treturn 2\n\t}\n\theader := make([]byte, len(prefix))\n\tcopy(header, []byte(prefix))\n\tn, err := e.output.Write(header)\n\tif err != nil || n != len(header) {\n\t\treturn 3\n\t}\n\tpart := fmt.Sprintf(\"%v\", 17)\n\tfmt.Printf(\"|%s=%v|\", args[0], part)\n\tdiag := []byte(\"err:\")\n\tn, err = e.diagnostic.Write(diag)\n\tif err != nil || n != len(diag) {\n\t\treturn 4\n\t}\n\tbody := make([]byte, 4)\n\tdone := 0\n\tfor done < len(body) {\n\t\tdst := body[done:]\n\t\tn, err = e.input.Read(dst)\n\t\tif err != nil || n <= 0 {\n\t\t\treturn 5\n\t\t}\n\t\tdone += n\n\t}\n\tn, err = e.output.Write(body)\n\tif err != nil || n != len(body) {\n\t\treturn 6\n\t}\n\treturn 0\n}\n".encode()
PINS = ("0c9315b33139c91f21011cd39c8d48db85b2ef062b54aed541e8708a94655553", "22ac72d46457b9dc16dce928345093ade528b144e0484ec4cad45fcd5c8f1670", "30fd959ff3b8aa3e8038b9d139902f2d5a0be5573dd4c58908f4afed030cc16f")
ROOT = "example.invalid/borrowed-process-streams"
COMMAND = "cmd/live-stream"
PREFIX = {"stdout": b"out:|check=17|", "stderr": b"err:"}
INPUT = b"data"


def direct(exe, cwd, env, proof, label, *, socket_input=None):
    output = {"stdout": bytearray(), "stderr": bytearray()}
    pre_feed = None
    status = None
    inherited = subprocess.PIPE if socket_input is None else socket_input[1]
    proc = subprocess.Popen([exe, "check"], cwd=cwd, env=env,
                            stdin=inherited, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    deadline = time.monotonic() + 12
    try:
        with selectors.DefaultSelector() as sel:
            for name in output:
                stream = getattr(proc, name)
                os.set_blocking(stream.fileno(), False)
                sel.register(stream, selectors.EVENT_READ, name)
            while sel.get_map():
                if pre_feed is None and all(bytes(output[k]) == PREFIX[k] for k in output):
                    pre_feed = {k: sha(bytes(v)) for k, v in output.items()}
                    if socket_input is None:
                        proc.stdin.write(INPUT)
                        proc.stdin.close()
                    else:
                        # The parent established an empty nonblocking socket
                        # before launch. Stock Go stays live after both output
                        # prompts, without output or EOF before we feed it.
                        # This observes the phase, not an actual child syscall.
                        quiet = time.monotonic() + 0.12
                        while (remaining := quiet - time.monotonic()) > 0:
                            require(not sel.select(timeout=remaining) and proc.poll() is None,
                                    "process exited or produced output before inherited socket data")
                        sender, receiver, shared_flags = socket_input
                        require(fcntl.fcntl(receiver.fileno(), fcntl.F_GETFL) == shared_flags,
                                "the child changed inherited stdin file status flags")
                        sender.sendall(INPUT)
                        sender.shutdown(socket.SHUT_WR)
                budget = deadline - time.monotonic()
                require(budget > 0, "ordinary borrowed process streams did not reach the known phase")
                events = sel.select(timeout=budget)
                if not events:
                    raise RuntimeError("ordinary borrowed process streams did not reach the known phase")
                for key, _ in events:
                    available = 4096 - len(output[key.data])
                    chunk = os.read(key.fileobj.fileno(), min(available + 1, 1024))
                    if not chunk:
                        sel.unregister(key.fileobj)
                    else:
                        output[key.data] += chunk[:available]
                        require(len(chunk) <= available, "authored witness exceeded the finite output budget")
                        if pre_feed is None:
                            require(PREFIX[key.data].startswith(output[key.data]), "unexpected bytes before stdin")
            status = proc.wait(timeout=max(0.1, deadline - time.monotonic()))
    finally:
        if proc.poll() is None:
            proc.kill()
            proc.wait(timeout=2)
        if status is None:
            status = proc.returncode
        (proof / f"{label}.stdout").write_bytes(output["stdout"])
        (proof / f"{label}.stderr").write_bytes(output["stderr"])
        (proof / f"{label}.exit-status").write_text(str(status) + "\n", encoding="ascii")
        jwrite(proof / f"{label}.phases.json", {
            "before_feeding_stdin": pre_feed, "stdin_sha256": sha(INPUT), "status": status,
        })
        for stream in (proc.stdin, proc.stdout, proc.stderr):
            if stream is not None:
                stream.close()
    require(pre_feed == {k: sha(v) for k, v in PREFIX.items()} and status == 0 and
            bytes(output["stdout"]) == PREFIX["stdout"] + INPUT and
            bytes(output["stderr"]) == PREFIX["stderr"],
            "expected real two independent outputs before sending the single benign stdin frame")
    return {"pre_feed": pre_feed, "status": status, "stdout_sha256": sha(bytes(output["stdout"])),
            "stderr_sha256": sha(bytes(output["stderr"]))}


def delayed_socket_stdin(exe, cwd, env, proof, label):
    sender, receiver = socket.socketpair(socket.AF_UNIX, socket.SOCK_STREAM)
    with sender, receiver:
        sender.settimeout(1)
        receiver.setblocking(False)
        shared_flags = fcntl.fcntl(receiver.fileno(), fcntl.F_GETFL)
        require(shared_flags & os.O_NONBLOCK, "missing inherited nonblocking input status")
        try:
            receiver.recv(1)
        except BlockingIOError:
            pass
        else:
            raise RuntimeError("expected an empty nonblocking input socket before launch")
        row = direct(exe, cwd, env, proof, label, socket_input=(sender, receiver, shared_flags))
        require(fcntl.fcntl(receiver.fileno(), fcntl.F_GETFL) == shared_flags,
                "the child changed the same inherited stdin file status flags")
    return row | {"transport": "nonblocking local stream socket", "empty_before_launch": True,
                  "observed_live_before_feed_min_ms": 120, "preserved_file_status_flags": True}


def closed_output(exe, cwd, env, proof, label, role):
    reader, writer = os.pipe()
    os.close(reader)
    redirected = {role: writer, "stderr" if role == "stdout" else "stdout": subprocess.PIPE}
    try:
        child = subprocess.Popen([exe, "check"], cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                                 close_fds=True, restore_signals=True, **redirected)
    finally:
        os.close(writer)
    try:
        stdout, stderr = child.communicate(timeout=10)
    finally:
        if child.poll() is None:
            child.kill()
            child.wait(timeout=2)
    stdout, stderr = stdout or b"", stderr or b""
    (proof / f"{label}.stdout").write_bytes(stdout)
    (proof / f"{label}.stderr").write_bytes(stderr)
    status = child.returncode
    (proof / f"{label}.exit-status").write_text(str(status) + "\n", encoding="ascii")
    require(status == -signal.SIGPIPE and stderr == b"" and
            stdout == (PREFIX["stdout"] if role == "stderr" else b""),
            "closed inherited " + role + " must terminate by actual SIGPIPE")
    return {"status": status, "stdout_sha256": sha(stdout), "stderr_sha256": sha(stderr)}


def saturated_socket_output(exe, cwd, env, proof, label, role):
    other = "stderr" if role == "stdout" else "stdout"
    send, receive = socket.socketpair(socket.AF_UNIX, socket.SOCK_STREAM)
    with send, receive:
        send.setblocking(False)
        send.setsockopt(socket.SOL_SOCKET, socket.SO_SNDBUF, 4096)
        prefill = bytearray()
        # The final one-byte probe rules out spare capacity for a short write.
        for width in (4096, 1):
            while len(prefill) < 64 * 1024:
                try:
                    n = send.send(b"\xa5" * width)
                except BlockingIOError:
                    break
                require(0 < n <= width, "unexpected socketpair fill result")
                prefill.extend(b"\xa5" * n)
            else:
                raise RuntimeError("socketpair did not reach bounded backpressure")
        require(bool(prefill), "empty prefilled socket")
        redirect = {role: send, other: subprocess.PIPE}
        child = subprocess.Popen([exe, "check"], cwd=cwd, env=env, stdin=subprocess.PIPE, bufsize=0,
                                 close_fds=True, restore_signals=True, **redirect)
        send.close()  # only the child owns the sending descriptor from here
        pipe = getattr(child, other)
        output = {role: bytearray(), other: bytearray()}
        expected = {"stdout": PREFIX["stdout"] + INPUT, "stderr": PREFIX["stderr"]}
        prefixes = {role: bytes(prefill) + expected[role], other: expected[other]}
        held = False
        deadline = time.monotonic() + 12
        status = None
        try:
            os.set_blocking(pipe.fileno(), False)
            if role == "stderr":
                # The unchanged program writes this peer prefix immediately
                # before invoking the backpressured stderr write.
                with selectors.DefaultSelector() as ready:
                    ready.register(pipe, selectors.EVENT_READ)
                    while len(output[other]) < len(PREFIX[other]):
                        budget = deadline - time.monotonic()
                        require(budget > 0 and ready.select(timeout=budget), "missing independent stdout prefix")
                        chunk = os.read(pipe.fileno(), len(PREFIX[other]) - len(output[other]))
                        require(bool(chunk), "stdout closed before its independent prefix")
                        output[other] += chunk
                    require(bytes(output[other]) == PREFIX[other], "incorrect independent stdout prefix")
            # Do not consume a single byte from this socket until the child
            # has had a bounded opportunity to attempt the already-full write.
            try:
                child.wait(timeout=0.35)
            except subprocess.TimeoutExpired:
                held = True
            if child.poll() is None:
                try:
                    require(child.stdin.write(INPUT) == len(INPUT), "short benign stdin feed")
                except BrokenPipeError:
                    pass
            child.stdin.close()
            receive.setblocking(False)
            with selectors.DefaultSelector() as sel:
                sel.register(receive, selectors.EVENT_READ, role)
                sel.register(pipe, selectors.EVENT_READ, other)
                while sel.get_map():
                    budget = deadline - time.monotonic()
                    require(budget > 0, "inherited socket output did not finish")
                    events = sel.select(timeout=budget)
                    require(bool(events), "timed out draining two inherited outputs")
                    for key, _ in events:
                        name = key.data
                        room = len(prefixes[name]) - len(output[name])
                        try:
                            chunk = os.read(key.fd, min(room + 1, 4096))
                        except BlockingIOError:
                            continue
                        if not chunk:
                            sel.unregister(key.fileobj)
                            continue
                        require(len(chunk) <= room, "unexpected extra inherited output")
                        output[name] += chunk
                        require(prefixes[name].startswith(output[name]), "inherited output bytes out of order")
            status = child.wait(timeout=max(0.1, deadline - time.monotonic()))
        finally:
            if child.poll() is None:
                child.kill()
                child.wait(timeout=2)
            if status is None:
                status = child.returncode
            if not child.stdin.closed:
                child.stdin.close()
            pipe.close()
            for name, data in output.items():
                # Retain the full socket byte stream, including the known
                # independently written prefill, rather than a summary only.
                (proof / f"{label}.{name}").write_bytes(data)
            jwrite(proof / f"{label}.phases.json", {
                "role": role, "prefill_bytes": len(prefill), "prefill_sha256": sha(prefill),
                "child_alive_before_draining": held, "status": status,
            })
        require(held and status == 0 and all(bytes(output[k]) == prefixes[k] for k in output),
                "backpressured nonblocking inherited " + role + " must deliver the whole write")
        return {"status": status, "stdout_sha256": sha(expected["stdout"]),
                "stderr_sha256": sha(expected["stderr"]), "socket_prefilled_to_would_block": True,
                "child_alive_before_draining": held}


def verify_output_edges(exe, cwd, env, proof, label):
    cases = {}
    for role in ("stdout", "stderr"):
        closed = f"closed-reader-{role}"
        pressure = f"socket-backpressure-{role}"
        cases[closed] = closed_output(exe, cwd, env, proof, f"{label}-{closed}", role)
        cases[pressure] = saturated_socket_output(exe, cwd, env, proof, f"{label}-{pressure}", role)
    return cases


def physical(frozen):
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    rows = {x["go"]: x for x in manifest["files"]}
    names = {COMMAND + "/main.go": (ENTRY, ROOT + "/" + COMMAND),
             "launch/launch.go": (LAUNCH, ROOT + "/launch")}
    require(manifest["schema"] == "go2rust-manifest/v1" and len(manifest["files"]) == 2 and
            set(rows) == set(names) and not manifest.get("test_only_packages"),
            "exact ordinary authored package inventory missing")
    entry = Path("src/main.rs")
    entry_text = frozen[entry.parts]
    aliases, generated = {}, {}
    required = {entry.parts}
    for name, (original, package) in names.items():
        row = rows[name]
        leaf = Path("src/ported") / Path(name).with_suffix(".rs")
        require((row["package"], row["role"], row["rust"], row["sha256"]) ==
                (package, "production", leaf.as_posix(), sha(original)),
                "actual input source is not physically mapped")
        group_name = "p_" + sha(package.encode())[:16]
        group = Path("src/groups", group_name, "mod.rs")
        expected_module = f'#[path="groups/{group_name}/mod.rs"] pub mod {group_name};'.encode()
        require(expected_module in entry_text.splitlines(), "crate did not link mapped package " + package)
        declare = []
        for line in frozen[group.parts].decode().splitlines():
            module = re.fullmatch(r'#\[path="([^"]+)"\] mod f_[a-f0-9]{16};', line)
            if module and not module[1].startswith("/") and Path(os.path.normpath(group.parent.as_posix() + "/" + module[1])) == leaf:
                declare.append(module[1])
        require(len(declare) == 1, "no unique group declaration physically bound to the manifest Rust file")
        rel = declare[0]
        aliases[group.parent.as_posix() + "/" + rel] = leaf.parts
        required.update((group.parts, leaf.parts))
        generated[name] = frozen[leaf.parts]
    implementation = generated["launch/launch.go"]
    for marker in (b"go_live_input_file::numbered_stdin()", b"go_borrowed_process_output::stdout()",
                   b"go_borrowed_process_output::stderr()", b"go_process_input::args()", b".read(", b".write("):
        require(marker in implementation, "native live typed slot missing: " + repr(marker))
    require(implementation.count(b"go_borrowed_process_output::stdout().write_go(") == 1 and
            b"std::io::stdout().lock()" not in implementation,
            "the direct implicit formatter must write through the same native stdout File")
    require(b"std::process::exit" in generated[COMMAND + "/main.go"] or b"std::process::exit" in entry_text,
            "native terminal status missing")
    input_runtime = frozen[("src", "go_live_input_file.rs")]
    require(b"self.0.owner == Ownership::ProcessStdinLease" in input_runtime and
            b"kind.is_fifo() || kind.is_socket()" in input_runtime and
            b"inherited_ready::wait_readable(file.as_fd())" in input_runtime,
            "the same linked native input lease must own socket read readiness")
    runtime = frozen[("src", "go_borrowed_process_output.rs")]
    require(b"fn stdout_broken_pipe() -> !" in runtime and
            b"kind.is_fifo() || kind.is_socket()" in runtime and
            b"rustygopher:stdout-sigpipe-" not in runtime,
            "the same linked native output file must own signal and writable readiness")
    required.update(("src", fn) for fn in ("go_io.rs", "go_live_input_file.rs",
                    "go_borrowed_process_output.rs", "go_error.rs"))
    return required, aliases


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("proof", type=Path)
    p.add_argument("work", type=Path)
    a = p.parse_args()
    cli, proof, work = (x.absolute() for x in (a.compiler, a.proof, a.work))
    require(cli.resolve(strict=True) == cli and cli.is_file() and
            work.parent == proof.parent and work != proof, "use verified compiler and separate fresh roots")
    require(tuple(sha(v) for v in (MODULE, ENTRY, LAUNCH)) == PINS, "authored fixture changed")
    digest = sha(cli.read_bytes())
    for d in (proof, work):
        d.mkdir(mode=0o700)
    for sub in ("tmp", "tools", "run", "empty-path", "cargo-home", "go-source"):
        (work / sub).mkdir(mode=0o700)
    go = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOFLAGS": "", "GOEXPERIMENT": "", "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(work / "tmp"),
    }
    provider = go | {"RUSTUP_TOOLCHAIN": "1.93.1"}
    require(run(["go", "version"], work, go).stdout == b"go version go1.26.3 linux/amd64\n" and
            run(["rustc", "--version"], work, provider).stdout.startswith(b"rustc 1.93.1 "), "wrong tools")
    rust, runner = rust_env(work, provider)
    home = work / "go-source"
    for name, value in {"go.mod": MODULE, COMMAND + "/main.go": ENTRY, "launch/launch.go": LAUNCH}.items():
        at = home / name
        at.parent.mkdir(exist_ok=True, parents=True)
        at.write_bytes(value)
        (proof / (name.replace("/", "_") + ".source")).write_bytes(value)
    go_exe = work / "run" / "go-native"
    capture(["go", "build", "-p=1", FD["GO_HEAP"], "-o", go_exe, "./" + COMMAND], home, go, proof, "go-build")
    baseline = direct(go_exe, work / "run", go, proof, "go")
    baseline_edges = verify_output_edges(go_exe, work / "run", go, proof, "go")
    baseline_socket = delayed_socket_stdin(go_exe, work / "run", go, proof, "go-stdin-socket")
    out = work / "emitted"
    capture([cli, "translate", "--source", home, "--package", "./" + COMMAND, "--tests", "omit",
             "--rust-layout", "legacy", "--postprocess", "none", "--closed-package-init",
             "--append-profile", FD["HEAP"], "--out", out], home, go, proof, "translate")
    require((home / (COMMAND + "/main.go")).read_bytes() == ENTRY and
            (home / "launch/launch.go").read_bytes() == LAUNCH and
            (home / "go.mod").read_bytes() == MODULE, "original authored bytes changed")
    frozen = read_project(out)
    snap = proof / "generated"
    archive_project(snap, frozen)
    require(read_project(snap) == frozen, "archived bytes disagree")
    jwrite(proof / "generated.json", {"/".join(k): sha(v) for k, v in sorted(frozen.items())})
    chain, aliases = physical(frozen)
    shutil.rmtree(home)
    shutil.rmtree(out)
    go_exe.unlink()

    cargo = work / "tools" / "cargo"
    require(run([cargo, "--version"], work, rust).stdout.startswith(b"cargo 1.93.1 "), "wrong Cargo")
    tested = {}
    for profile in ("debug", "release"):
        src, target = work / f"{profile}-private", work / f"{profile}-target"
        archive_project(src, frozen)
        require(read_project(src) == frozen and read_project(snap) == frozen and not target.exists(),
                "compile must use fresh sealed evidence")
        try:
            flags = ["--release"] if profile == "release" else []
            log = capture([cargo, "build", "--offline", "--locked", "--message-format=json", *flags],
                          src, rust | {"CARGO_TARGET_DIR": str(target)}, proof, f"{profile}-build")
            exe, dep = linked_binary(log, target, profile, src, frozen, chain, aliases)
            (proof / f"{profile}.rustc-dep-info").write_bytes(dep)
            live = direct(exe, work / "run", runner, proof, profile)
            edges = verify_output_edges(exe, work / "run", runner, proof, profile)
            stdin_socket = delayed_socket_stdin(exe, work / "run", runner, proof, profile + "-stdin-socket")
            require(live == baseline and edges == baseline_edges and stdin_socket == baseline_socket,
                    "native full-process phase mismatch")
            tested[profile] = live | {"output_edges": edges, "stdin_socket": stdin_socket,
                                      "linked_dep_info_sha256": sha(dep)}
        finally:
            require(read_project(src) == frozen and read_project(snap) == frozen,
                    "compiled or archived project changed")
            shutil.rmtree(src)
    require(sha(cli.read_bytes()) == digest, "compiler changed during qualification")
    receipt = {"scope": "one authored same-process two-package native borrowed stdin/out/err/argv and interleaved implicit fmt example",
               "compiler": digest, "go_flags": FD["GO_HEAP"], "pins": PINS,
               "go": baseline, "go_output_edges": baseline_edges,
               "go_stdin_socket": baseline_socket, "rust": tested}
    jwrite(proof / "receipt.json", receipt)
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
