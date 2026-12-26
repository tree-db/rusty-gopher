"""Evidence only: one ordinary typed-IR attempt on the unchanged pinned Uni."""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import signal
import stat
import subprocess
import tempfile
import time
import zipfile


def need(ok, text):
    if not ok:
        raise RuntimeError(text)


def sha(body):
    return hashlib.sha256(body).hexdigest()


def h1(values):
    raw = "".join(f"{sha(values[name])}  {name}\n" for name in sorted(values)).encode()
    return "h1:" + base64.b64encode(hashlib.sha256(raw).digest()).decode()


def record(path, value):
    path.write_text(json.dumps(value, indent=2, sort_keys=True) + "\n")


def regular(path, bound):
    info = path.lstat()
    need(stat.S_ISREG(info.st_mode) and path.resolve(strict=True) == path
         and info.st_size <= bound, f"bad original regular-file boundary: {path.name}")
    return path.read_bytes()


def originals(root, omit_git=False):
    need(root.is_dir() and root.resolve(strict=True) == root, "noncanonical original root")
    out = {}
    for here, dirs, files in os.walk(root, followlinks=False):
        here = Path(here)
        if omit_git and here == root and ".git" in dirs:
            dirs.remove(".git")
        need(all(not (here / n).is_symlink() for n in dirs), "linked original directory")
        for n in files:
            p = here / n
            key = p.relative_to(root).as_posix()
            out[key] = regular(p, 8 << 20)
    return out


def verify_sources(pins, app, cache):
    local = originals(app, omit_git=True)
    need({n: sha(b) for n, b in local.items()} == pins["source"]["files"],
         "different complete original Uni tracked-file inventory or bytes")
    sum_lines = local["go.sum"].decode().splitlines()
    snapshots = {"source": sha(json.dumps(pins["source"]["files"], sort_keys=True).encode()), "modules": []}
    for m in pins["modules"]:
        path, version = m["module"], m["version"]
        base = cache / "cache" / "download" / path / "@v"
        zpath, mpath = base / (version + ".zip"), base / (version + ".mod")
        zraw, mraw = regular(zpath, 16 << 20), regular(mpath, 16 << 10)
        need(len(zraw) == m["bytes"] and sha(zraw) == m["zip_sha256"]
             and sha(mraw) == m["mod_sha256"], "different original archive bytes: " + path)
        prefix = path + "@" + version + "/"
        with zipfile.ZipFile(zpath) as archive:
            all_members, folded = {}, set()
            for item in archive.infolist():
                name = item.filename
                p = PurePosixPath(name)
                mode = stat.S_IFMT(item.external_attr >> 16)
                need(name.startswith(prefix) and name != prefix and name == p.as_posix()
                     and ".." not in p.parts and not item.is_dir()
                     and mode in (0, stat.S_IFREG) and item.file_size <= 8 << 20
                     and "\\" not in name and "\n" not in name and "\r" not in name
                     and name.casefold() not in folded, "unexpected original ZIP inventory: " + path)
                all_members[name] = archive.read(item)
                folded.add(name.casefold())
        need(len(all_members) == m["files"] and all_members[prefix + "go.mod"] == mraw,
             "different original ZIP module file: " + path)
        need(h1(all_members) == m["zip_h1"] and h1({"go.mod": mraw}) == m["gomod_h1"]
             and sum_lines.count(f"{path} {version} {m['zip_h1']}") == 1
             and sum_lines.count(f"{path} {version}/go.mod {m['gomod_h1']}") == 1,
             "different original Go sums: " + path)
        extracted = originals(cache / prefix[:-1])
        need(extracted == {n[len(prefix):]: b for n, b in all_members.items()},
             "different complete extracted module inventory or bytes: " + path)
        snapshots["modules"].append({
            "module": path, "version": version, "zip_sha256": sha(zraw), "mod_sha256": sha(mraw),
            "zip_h1": m["zip_h1"], "mod_h1": m["gomod_h1"], "members": len(extracted),
        })
    return snapshots


def proc(label, argv, cwd, env, ev, timeout=180):
    # Large/invalid streams stay in disposable scratch, not in the public evidence set.
    cap = 4 << 20
    with tempfile.TemporaryDirectory(dir=ev.parent) as scratch:
        stdout, stderr = Path(scratch) / "stdout", Path(scratch) / "stderr"
        with stdout.open("wb") as out, stderr.open("wb") as err:
            p = subprocess.Popen(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL, stdout=out, stderr=err,
                                 start_new_session=True)
            deadline = time.monotonic() + timeout
            bad = ""
            while p.poll() is None:
                if time.monotonic() >= deadline:
                    bad = "timed out"
                if max(stdout.stat().st_size, stderr.stat().st_size) > cap:
                    bad = "bounded stream exceeded"
                if bad:
                    try:
                        os.killpg(p.pid, signal.SIGKILL)
                    except ProcessLookupError:
                        pass
                    p.wait()
                    break
                time.sleep(0.05)
        (ev / (label + ".status")).write_text(f"{p.returncode}\n")
        need(not bad and max(stdout.stat().st_size, stderr.stat().st_size) <= cap,
             label + ": " + (bad or "bounded stream exceeded"))
        raw_out, raw_err = stdout.read_bytes(), stderr.read_bytes()
        (ev / (label + ".stdout")).write_bytes(raw_out)
        (ev / (label + ".stderr")).write_bytes(raw_err)
    return p.returncode, raw_out, raw_err


def rows_from_json(body):
    raw = body.decode()
    decoder = json.JSONDecoder()
    out = {}
    while raw.strip():
        raw = raw.lstrip()
        row, end = decoder.raw_decode(raw)
        path = row["ImportPath"]
        need(path not in out, "duplicate selected package")
        out[path] = row
        raw = raw[end:]
    return out


def selection(pins, app, cache, raw):
    rows = rows_from_json(raw)
    plan = pins["selection"]
    main = rows[plan["main"]]
    need(len(rows) == plan["node_count"] and main["Name"] == "main"
         and main["Module"]["Main"] and main["Module"]["GoVersion"] == plan["main_language"]
         and main.get("DefaultGODEBUG") == plan["defaults"]
         and sum(not r.get("DepOnly") for r in rows.values()) == 1,
         "different actual production command selection")
    modules = {m["module"]: m for m in pins["modules"]}
    out = {}
    for path, r in sorted(rows.items()):
        need(not r.get("ForTest") and not r.get("Error") and not r.get("DepsErrors"),
             "different actual compilation profile or listed source error")
        if r.get("Standard"):
            continue
        owner = r["Module"]
        need(not owner.get("Replace"), "different module owner")
        root = app
        if not owner.get("Main"):
            m = modules.get(owner["Path"])
            need(m is not None and owner["Version"] == m["version"] and owner["Sum"] == m["zip_h1"]
                 and owner["GoModSum"] == m["gomod_h1"] and owner["GoVersion"] == m["language"],
                 "different selected original module pin")
            root = cache / (owner["Path"] + "@" + owner["Version"])
        directory = Path(r["Dir"]).resolve(strict=True)
        need(directory.is_relative_to(root) and Path(owner["Dir"]).resolve(strict=True) == root,
             "different original package directory")
        files = {}
        # Retain actual readonly Go metadata; never impose RG's narrower build selection on the oracle.
        for name in r["GoFiles"]:
            need(name == PurePosixPath(name).name and name not in files, "different active source basename")
            files[name] = sha(regular(directory / name, 8 << 20))
        out[path] = {"module": owner["Path"], "files": files, "GoFiles": r["GoFiles"],
                     "CompiledGoFiles": r.get("CompiledGoFiles", []), "Imports": r.get("Imports", []),
                     "IgnoredGoFiles": r.get("IgnoredGoFiles", []),
                     "IgnoredOtherFiles": r.get("IgnoredOtherFiles", [])}
    need(set(out) == set(plan["ordinary_owners"]), "different actual original source package inventory")
    snapshot = json.dumps(out, sort_keys=True, separators=(",", ":")).encode()
    need(sha(snapshot) == plan["production_projection_sha256"],
         "different actual pinned production file/import selection")
    return out


def refusal(status, stdout, stderr, out_present):
    if status == 0:
        return None
    need(status == 2 and not stdout and not out_present, "non-atomic or unexpected translator termination")
    message = json.loads(stderr)
    need(isinstance(message, dict) and isinstance(message.get("code"), str) and message["code"]
         and isinstance(message.get("detail"), str) and message["detail"], "missing explicit translator diagnostic")
    # Separately surface driver/cache/setup failures rather than voting them as translator coverage.
    detail = message["detail"].lower()
    need(not any(x in detail for x in ("go list:", "go env:", "go list failed", "go env failed", "module lookup disabled",
                                        "executable file not found", "no space left")),
         "Go tool/environment failure, not translator semantic evidence")
    return message


def main():
    p = argparse.ArgumentParser(description=__doc__)
    for arg in ("pins", "source", "cache", "evidence"):
        p.add_argument("--" + arg, type=Path, required=True)
    p.add_argument("--go", type=Path)
    p.add_argument("--compiler", type=Path)
    args = p.parse_args()
    pins = json.loads(args.pins.read_bytes())
    need(pins["schema"] == "original-uni-first-refusal-v1" and len(pins["modules"]) == 5
         and len(pins["source"]["files"]) == 43, "different original proof pins")
    app, cache = args.source.resolve(strict=True), args.cache.resolve(strict=True)
    ev = args.evidence.resolve()
    need(not ev.is_relative_to(app) and not ev.is_relative_to(cache), "output within original source")
    ev.mkdir()
    result = {"compiler_anchor": pins["compiler"], "pins_sha256": sha(args.pins.read_bytes()),
              "source_revision": pins["source"]["git_commit"], "source_tree": pins["source"]["tree"],
              "native_reexecution": False, "original_tests_executed": False,
              "rust_execution": False, "application_parity": False, "phase": "custody"}
    try:
        before = verify_sources(pins, app, cache)
        record(ev / "source-custody.json", before)
        if args.compiler is None:
            result["phase"] = "custody-only-no-translator"
            return
        need(args.go is not None, "missing exact trusted Go command")
        compiler, go = args.compiler.resolve(strict=True), args.go.resolve(strict=True)
        result["compiler_sha256"] = sha(regular(compiler, 160 << 20))
        with tempfile.TemporaryDirectory(prefix="uni-first-refusal-", dir=ev.parent) as temp:
            root = Path(temp)
            for n in ("home", "gocache", "tmp"):
                (root / n).mkdir()
            env = dict(pins["profile"])
            env.update(HOME=str(root / "home"), PATH=str(go.parent) + ":/usr/bin:/bin",
                       GOROOT=str(go.parent.parent), GOENV="off", GOMODCACHE=str(cache),
                       GOCACHE=str(root / "gocache"), TMPDIR=str(root / "tmp"),
                       GOTOOLCHAIN="local", GOTELEMETRY="off", GOMAXPROCS="2", LANG="C", LC_ALL="C")
            status, body, stderr = proc("toolchain", [go, "version"], root, env, ev)
            need(status == 0 and body == b"go version go1.26.3 linux/amd64\n" and not stderr,
                 "different actual host Go toolchain")
            status, body, stderr = proc("compiler-buildinfo", [go, "version", "-m", compiler], root, env, ev)
            lines = body.decode().splitlines()
            flags = dict(line.removeprefix("\tbuild\t").split("=", 1)
                         for line in lines if line.startswith("\tbuild\t") and "=" in line)
            need(status == 0 and not stderr and lines and lines[0] == f"{compiler}: go1.26.3"
                 and flags.get("vcs.revision") == pins["compiler"]["ref"] and flags.get("vcs.modified") == "false"
                 and tuple(flags.get(x) for x in ("GOOS", "GOARCH", "GOAMD64", "CGO_ENABLED"))
                 == ("linux", "amd64", "v1", "0"), "different exact clean pinned compiler")
            status, body, stderr = proc("profile", [go, "env", "-json", *pins["profile"]], root, env, ev)
            need(status == 0 and json.loads(body) == pins["profile"] and not stderr, "different actual Go launch profile")
            result["phase"] = "production-metadata"
            status, body, stderr = proc("selected-go", [go, "list", "-mod=readonly", "-deps", "-compiled", "-json", "."],
                                        app, env, ev)
            need(status == 0 and not stderr, "stock Go metadata unavailable")
            record(ev / "selected-source.json", selection(pins, app, cache, body))
            need(verify_sources(pins, app, cache) == before, "original source changed during selection")
            crate = root / "rust-crate"
            argv = [compiler, "translate", "--backend", "typed-ir", "--source", app,
                    "--package", ".", "--tests", "omit", "--postprocess", "none", "--out", crate]
            need(not os.path.lexists(crate), "output path already exists")
            result["phase"] = "ordinary-translate"
            result["argv"] = [str(x) for x in argv]
            status, out, err = proc("translate", argv, root, env, ev)
            result.update(status=status, output_path_exists=os.path.lexists(crate),
                          stdout_sha256=sha(out), stderr_sha256=sha(err))
            need(sha(regular(compiler, 160 << 20)) == result["compiler_sha256"]
                 and verify_sources(pins, app, cache) == before, "compiler or originals changed during translation")
            verdict = refusal(status, out, err, result["output_path_exists"])
            if verdict is None:
                result["phase"] = "translation-returned-success-not-qualified"
                raise RuntimeError("unexpected success: no Rust execution or parity claimed")
            result["diagnostic"] = verdict
            result["phase"] = "measured-atomic-first-refusal"
    except Exception as exc:
        result["stop"] = str(exc)
        raise
    finally:
        record(ev / "result.json", result)


if __name__ == "__main__":
    main()
