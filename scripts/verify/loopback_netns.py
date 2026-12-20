#!/usr/bin/env python3
"""Run an owned wildcard-fixture executable only in a verified, private loopback."""
import errno
import fcntl
import json
import os
from pathlib import Path
import re
import shutil
import signal
import socket
import struct
import subprocess
import sys
import uuid

SIOCGIFFLAGS = 0x8913
SIOCSIFFLAGS = 0x8914
IFF_UP = 1


def require(ok, message):
    if not ok:
        raise ValueError(message)


def network_identity():
    return os.readlink("/proc/self/ns/net")


def loopback_only():
    with open("/proc/net/dev") as f:
        return sorted(line.partition(":")[0].strip() for line in f if ":" in line) == ["lo"]


def activate_private_loopback(outer_namespace, addr):
    inner = network_identity()
    require(inner != outer_namespace, "refusing wildcard main in the caller's network namespace")
    require(loopback_only(), "refusing wildcard main in a namespace with another interface")
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as s:
        req = struct.pack("=16s24x", b"lo")
        reply = bytearray(fcntl.ioctl(s, SIOCGIFFLAGS, req))
        flags = struct.unpack_from("=H", reply, 16)[0]
        if not flags & IFF_UP:
            # The explicit local-unshare path can activate its own isolated lo.
            # Docker creates lo up already; we never add network capabilities.
            struct.pack_into("=H", reply, 16, flags | IFF_UP)
            fcntl.ioctl(s, SIOCSIFFLAGS, reply)
    require(loopback_only(), "loopback is not the only interface after activation")
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.settimeout(0.5)
        require(s.connect_ex(addr) == errno.ECONNREFUSED, "private loopback port was not initially unbound")
    return inner


def readonly(src, dst):
    src = str(Path(src).resolve(strict=True))
    require("," not in src, "unexpected comma in container mount")
    return ["--mount", f"type=bind,src={src},dst={dst},readonly"]


def docker_command(docker, image, name, program, driver, inputs, out, outer):
    require(re.fullmatch(r"rg-loopback-test:[0-9]+-[0-9]+", image),
            "only this run's locally imported scratch image is supported")
    # No registry pull, bridge, published ports, daemon socket, host /proc,
    # credentials, elevated capabilities, or source/toolchain mounts.
    scripts = Path(__file__).resolve().parent
    rel_driver = driver.relative_to(scripts).as_posix()
    # The runner's system Python uses its own stdlib, not the Go/Rust toolchains.
    python = "/usr/bin/python3"
    stdlib = subprocess.check_output(
        [python, "-IB", "-c", "import sysconfig; print(sysconfig.get_path('stdlib'))"],
        env={"PATH": "", "LC_ALL": "C"}, text=True, timeout=5).strip()
    require(re.fullmatch(r"/usr/lib/python3\.[0-9]+", stdlib), "unknown system Python layout")
    mounts = []
    for path in (python, stdlib, "/lib", "/lib64"):
        mounts += readonly(path, path)
    for source in (Path(__file__).resolve(), driver, *inputs):
        source = source.resolve(strict=True)
        mounts += readonly(source, "/probe/" + source.relative_to(scripts).as_posix())
    mounts += readonly(program, "/original")
    require("," not in str(out), "unexpected comma in container output mount")
    return [
        docker, "--host", "unix:///var/run/docker.sock", "run", "--rm", "--pull", "never", "--name", name,
        "--network", "none", "--read-only", "--cap-drop", "ALL",
        "--security-opt", "no-new-privileges=true", "--user", f"{os.getuid()}:{os.getgid()}",
        "--pids-limit", "128", "--memory", "512m", "--workdir", "/work",
        "--mount", f"type=bind,src={out},dst=/work",
        "--env", "PATH=", "--env", "LC_ALL=C", "--env", "TMPDIR=/work",
        *mounts, "--entrypoint", "/usr/bin/python3", image,
        "-IB", f"/probe/{rel_driver}", "/original", outer, "/work",
    ]


def execute(program, driver, out, env, *, inputs=(), timeout=26):
    require(type(timeout) is int and 1 <= timeout <= 100, "invalid private-loopback process timeout")
    program = program.resolve(strict=True)
    driver = driver.resolve(strict=True)
    out.mkdir(mode=0o700)
    out = out.resolve(strict=True)
    require(sys.platform == "linux" and os.uname().machine == "x86_64",
            "loopback proof requires pinned Linux amd64")
    outer = network_identity()
    local_name = None
    image = env.get("RG_ORIGINAL_NETNS_IMAGE")
    if image:
        docker = shutil.which("docker", path=env.get("PATH"))
        require(docker, "this hosted wildcard proof requires the installed Docker client")
        local_name = "rg-private-loopback-" + uuid.uuid4().hex
        cmd = docker_command(docker, image, local_name, program, driver, inputs, out, outer)
        # Use the runner's ordinary local Docker daemon only. None of its
        # environment survives into the sandboxed workload.
        launch_env = {k: env[k] for k in ("PATH", "HOME") if k in env}
    else:
        unshare = shutil.which("unshare", path=env.get("PATH"))
        require(unshare, "util-linux unshare is required for the local wildcard proof")
        cmd = [unshare, "--user", "--map-root-user", "--net", "--",
               sys.executable, "-IB", str(driver), str(program), outer, str(out)]
        launch_env = {"PATH": "", "LC_ALL": "C", "TMPDIR": str(out)}
    p = subprocess.Popen(cmd, cwd=out, env=launch_env, stdin=subprocess.DEVNULL,
                         stdout=subprocess.PIPE, stderr=subprocess.PIPE, start_new_session=True)
    try:
        stdout, stderr = p.communicate(timeout=timeout)
    except subprocess.TimeoutExpired:
        if local_name:
            try:
                subprocess.run([docker, "--host", "unix:///var/run/docker.sock", "rm", "--force", local_name], timeout=5, env=launch_env,
                               stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            finally:
                if p.poll() is None:
                    p.kill()
        else:
            os.killpg(p.pid, signal.SIGKILL)
        p.communicate(timeout=3)
        raise
    (out/"proof.stdout").write_bytes(stdout)
    (out/"proof.stderr").write_bytes(stderr)
    require(p.returncode == 0,
            f"unchanged wildcard proof failed before/inside its private namespace: {stderr[-1200:]!r}")
    require(not stderr, "private namespace proof emitted diagnostics")
    return json.loads(stdout)
