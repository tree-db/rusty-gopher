#!/usr/bin/env python3
"""Run the ordinary static HTTP lesson on :8090 inside a fresh loopback-only namespace."""
import argparse
import errno
import fcntl
import json
import os
from pathlib import Path
import runpy
import shutil
import signal
import socket
import struct
import subprocess
import sys
import time

SCRIPT = Path(__file__).resolve()
HERE = SCRIPT.parent
ADDR = ("127.0.0.1", 8090)
SIOCGIFFLAGS = 0x8913
SIOCSIFFLAGS = 0x8914
IFF_UP = 1
VALID_CASES = {"query-route", "methodless-post", "head", "not-found"}


def require(ok, message):
    if not ok:
        raise ValueError(message)


def network_identity():
    return os.readlink("/proc/self/ns/net")


def loopback_only():
    with open("/proc/net/dev") as f:
        return sorted(line.partition(":")[0].strip() for line in f if ":" in line) == ["lo"]


def activate_private_loopback(outer_namespace):
    # Fail before changing an interface or starting anything if the
    # namespace was not detached. No bridge/veth, bind shim, DNS, or proxy.
    inner = network_identity()
    require(inner != outer_namespace, "refusing wildcard main in the caller's network namespace")
    require(loopback_only(), "refusing wildcard main in a namespace with another interface")
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as s:
        req = struct.pack("=16s24x", b"lo")
        reply = bytearray(fcntl.ioctl(s, SIOCGIFFLAGS, req))
        flags = struct.unpack_from("=H", reply, 16)[0]
        if not flags & IFF_UP:
            struct.pack_into("=H", reply, 16, flags | IFF_UP)
            fcntl.ioctl(s, SIOCSIFFLAGS, reply)
    require(loopback_only(), "loopback is not the only interface after activation")
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.settimeout(0.5)
        require(s.connect_ex(ADDR) == errno.ECONNREFUSED, "private :8090 was not initially unbound")
    return inner


def ready(p):
    stop = time.monotonic() + 6
    while time.monotonic() < stop:
        require(p.poll() is None, f"ordinary HTTP command exited before readiness: {p.returncode}")
        try:
            with socket.create_connection(ADDR, timeout=0.15):
                return
        except ConnectionRefusedError:
            time.sleep(0.02)
    raise ValueError("ordinary HTTP command did not listen on private loopback :8090")


def child(program, outer_namespace, out):
    inner = activate_private_loopback(outer_namespace)
    wire = runpy.run_path(str(HERE/"wire.py"))
    selected = [c for c in wire["CASES"] if c[0] in VALID_CASES]
    require({c[0] for c in selected} == VALID_CASES, "missing reviewed original HTTP cases")
    home = out/"home"
    home.mkdir(mode=0o700)
    env = {"PATH": "", "HOME": str(home), "TMPDIR": str(home), "LANG": "C"}
    require(shutil.which("go", path=env["PATH"]) is None, "Go present on runtime PATH")
    with (out/"original.stdout").open("wb") as stdout, (out/"original.stderr").open("wb") as stderr:
        p = subprocess.Popen([program], stdin=subprocess.DEVNULL, stdout=stdout, stderr=stderr,
                             cwd=home, env=env)
        try:
            require(os.readlink(f"/proc/{p.pid}/ns/net") == inner, "wrong command network namespace")
            ready(p)
            rows = wire["comparable"]([wire["capture"](ADDR, c) for c in selected])
            concurrent = wire["capture_production_smoke"](ADDR)
            require(p.poll() is None and loopback_only(), "ordinary listener or private isolation was lost")
        finally:
            if p.poll() is None:
                p.terminate()
                try:
                    p.wait(timeout=3)
                except subprocess.TimeoutExpired:
                    p.kill()
                    p.wait(timeout=3)
    require(p.returncode == -signal.SIGTERM, f"ordinary HTTP command ended unexpectedly: {p.returncode}")
    require(not (out/"original.stdout").stat().st_size and not (out/"original.stderr").stat().st_size,
            "ordinary HTTP command wrote unexpected diagnostics")
    return {"loopback_only": True, "port": ADDR[1], "argv": [],
            "shutdown_signal": "SIGTERM", "rows": rows, "concurrent_responses": concurrent}


def execute(program, out, env):
    """Run an immutable ordinary binary; absolutely no fallback bind on the caller's interfaces."""
    program = program.resolve(strict=True)
    out.mkdir(mode=0o700)
    out = out.resolve(strict=True)
    require(sys.platform == "linux" and os.uname().machine == "x86_64", "loopback proof requires pinned Linux amd64")
    unshare = shutil.which("unshare", path=env.get("PATH"))
    require(unshare, "util-linux unshare is required for the unchanged wildcard probe")
    cmd = [unshare, "--user", "--map-root-user", "--net", "--",
           sys.executable, "-IB", str(SCRIPT), str(program), network_identity(), str(out)]
    p = subprocess.Popen(cmd, cwd=out, env={"PATH": "", "LC_ALL": "C", "TMPDIR": str(out)},
                         stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                         start_new_session=True)
    try:
        stdout, stderr = p.communicate(timeout=26)
    except subprocess.TimeoutExpired:
        os.killpg(p.pid, signal.SIGKILL)
        p.communicate(timeout=3)
        raise
    (out/"proof.stdout").write_bytes(stdout)
    (out/"proof.stderr").write_bytes(stderr)
    require(p.returncode == 0, f"unchanged wildcard proof failed before/inside its private namespace: {stderr[-1200:]!r}")
    require(not stderr, "private namespace proof emitted diagnostics")
    return json.loads(stdout)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("program", type=Path)
    parser.add_argument("outer_namespace")
    parser.add_argument("out", type=Path)
    args = parser.parse_args()
    print(json.dumps(child(args.program, args.outer_namespace, args.out), sort_keys=True))


if __name__ == "__main__":
    main()
