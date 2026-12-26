"""Maintained ordinary imported-library manual lifecycle parity.

This fixture uses the production typed-IR CLI and existing mandatory local
toolchain. It observes two distinct source revisions. It never promotes,
edits a hand snapshot, or reruns a historical qualification program.
"""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess


def _sha(raw):
    return hashlib.sha256(raw).hexdigest()


def _digest(path):
    return _sha(path.read_bytes())


def _census(where):
    rows = {}
    for p in sorted(where.rglob("*")):
        info = p.lstat()
        if stat.S_ISDIR(info.st_mode):
            continue
        if not stat.S_ISREG(info.st_mode):
            raise RuntimeError("nonregular ordinary manual lifecycle input/output")
        raw = p.read_bytes()
        rows[p.relative_to(where).as_posix()] = (len(raw), _sha(raw))
    return rows


def _rel(raw):
    path = Path(raw)
    if not raw or path.is_absolute() or path.as_posix() != raw or ".." in path.parts:
        raise RuntimeError("noncanonical manual lifecycle path")
    return path


def _make_words(text):
    # Cargo dep-info uses Make escaping, not shell quoting.
    words, word, i = [], [], 0
    dollar = chr(36)
    while i < len(text):
        ch = text[i]
        if ch == "\\":
            if i + 1 == len(text):
                raise RuntimeError("dangling Cargo dependency escape")
            following = text[i + 1]
            if following.isspace() or following in "\\#:":
                word.append(following)
                i += 2
                continue
        if ch == "#":
            break
        if ch == dollar:
            if text[i:i + 2] != dollar * 2:
                raise RuntimeError("unescaped Cargo dependency Make variable")
            word.append(dollar)
            i += 2
            continue
        if ch.isspace():
            if word:
                words.append("".join(word))
                word = []
        else:
            word.append(ch)
        i += 1
    if word:
        words.append("".join(word))
    return words


def _make_rules(text):
    rules, pending = [], ""
    for physical in text.splitlines():
        if (len(physical) - len(physical.rstrip("\\"))) % 2:
            pending += physical[:-1] + " "
            continue
        line, pending = pending + physical, ""
        i = 0
        while i < len(line):
            ch = line[i]
            if ch == "\\" and i + 1 < len(line):
                following = line[i + 1]
                if following.isspace() or following in "\\#:":
                    i += 2
                    continue
            if ch == "#":
                break
            if ch == ":" and (i + 1 == len(line) or line[i + 1].isspace()):
                rules.append((_make_words(line[:i]), _make_words(line[i + 1:])))
                break
            i += 1
    if pending:
        raise RuntimeError("unterminated Cargo dependency continuation")
    return rules


def run_manual_imported_library_smoke(root, cli, go_env, rust_env, cargo, work, run, check):
    identity = "go.func/v1:example.test/manualregeneration/ledger#Normalize"
    score_id = "go.func/v1:example.test/manualregeneration/ledger#Score"
    ledger = "example.test/manualregeneration/ledger"
    command = "example.test/manualregeneration/cmd/demo"
    hand, manifest = "manual/normalize.rs", "manual/adapters.json"
    fixture = root / "testdata/typed_ir/ordinary_manual_imported_library_regeneration"
    pins = {
        "go.mod.txt": (48, "f779f03b5da3766c2be12e0ad312bcbad95dea6a2360f1f406d4793aada211d9"),
        "cmd/demo/main.go.txt": (149, "cca336701ad5d0b65633a3d38f18f590c8a36d37d0b5da052f44a6a6bcbe02d5"),
        "ledger/normalize.go.txt": (446, "e0d70f3eba83d41993046f158bdc2cf2b2d70953922d55dbf7b61d29a4fc1277"),
        "ledger/score.go.txt": (82, "a254d45f27b6f0f9998480b322e8cfdb7c0fd2347d556cb3ba1a17b19913bdc6"),
        hand: (167, "f6453ab7e22b779462c9500e799c6f702ea3c3346bb51a18316bbc570be6ef71"),
        manifest: (459, "dc75dd6da68dcad63a12ce3f757f5f8148af649e502f8d2deccaeb198224de23"),
        "variants/score-next.go.txt": (82, "5e54b83c1f0d0232f4458540a3b60e41edd0f14f222b94ba5c5f7534818471fb"),
        "variants/normalize-stale.go.txt": (450, "6073113f098af30264f60393099ced0f168370ee50a6ccac6cce43a1b8eb8b05"),
        "variants/adapters-stale.json": (459, "39d90f95b29fd1d60f4e4384aaeed95de83aeaa8b6389d3227f79e52377648b7"),
    }
    check(_census(fixture) == pins, "different exact fresh imported-library fixture")
    where = work.resolve(strict=True) / "manual imported-library regeneration"
    where.mkdir()
    source, io_home, blank, hidden, cargo_home, rust_tmp = (where / name for name in
        ("source", "home", "empty-run", "detached", "cargo-home", "rust-tmp"))
    for path in (source, io_home, blank, hidden, cargo_home, rust_tmp):
        path.mkdir()
    original = {}
    for name in pins:
        if name.startswith("variants/"):
            continue
        path = name.removesuffix(".txt")
        original[path] = (fixture / name).read_bytes()
        target = source / _rel(path)
        target.parent.mkdir(exist_ok=True, parents=True)
        target.write_bytes(original[path])
    changed = dict(original)
    changed["ledger/score.go"] = (fixture / "variants/score-next.go.txt").read_bytes()
    source_census = lambda content: {name: (len(raw), _sha(raw)) for name, raw in content.items()}
    check(_census(source) == source_census(original), "different private original local module")
    cli = cli.resolve(strict=True)
    compiler_sha = _digest(cli)
    managed = {}
    env = dict(go_env, GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOEXPERIMENT="",
               GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GODEBUG="", GOFIPS140="off",
               GOCACHEPROG="", GOPROXY="off", GONOPROXY="none", GOSUMDB="off", GOVCS="*:off")
    expected_output = {"baseline": b"scores 12 8 14\n", "refreshed": b"scores 16 12 18\n"}

    def unchanged(content, current_source=source):
        check(_census(current_source) == source_census(content) and _census(fixture) == pins
              and _digest(cli) == compiler_sha, "manual lifecycle source/fixture/compiler drift")
        for out, frozen, _, _ in managed.values():
            check(_census(out) == frozen, "prior physical generated tree changed")

    def select_generated(out, content):
        frozen = _census(out)
        document = json.loads((out / "go2rust-manifest.json").read_text())
        typed = json.loads((out / "go2rust-typed-ir.json").read_text())
        report = json.loads((out / "go2rust-manual-maintenance.json").read_text())
        abi = json.loads((out / "go2rust-manual-adapters.json").read_text())
        ownership = json.loads((out / "go2rust-generated-ownership.json").read_text())
        go_paths = {"cmd/demo/main.go": command, "ledger/normalize.go": ledger, "ledger/score.go": ledger}
        check(typed["backend"] == "typed-ir" and typed["legacy_fallback"] is False
              and typed["files"] == 3 and typed["packages"] == 2 and document["backend"] == "typed-ir",
              "wrong actual ordinary imported-library typed-IR source owners")
        counterparts = {}
        for row in document["files"]:
            name = row["go"]
            check(name in go_paths and name not in counterparts and row["package"] == go_paths[name]
                  and row["role"] == "production" and row["sha256"] == _sha(content[name]),
                  "wrong actual imported-library physical Go source mapping")
            path = _rel(row["rust"]).as_posix()
            check(path in frozen and path.endswith(".rs") and path not in counterparts.values(),
                  "missing actual separate Go file counterpart")
            counterparts[name] = path
        check(set(counterparts) == set(go_paths), "incomplete actual mapped original files")
        check(report["schema"] == "go2rust-manual-maintenance/v1" and
              report["entry_package"] == command and report["manual_bodies"] == 1 and
              report["generated_bodies"] > 0 and report["generated_bodies"] + report["manual_bodies"] == typed["functions"] and
              report["manual_manifest_sha256"] == _sha(content[manifest]) and report["compiler_sha256"] == compiler_sha and
              not report["candidate_id"] and not report["explicitly_promoted"],
              "different actual active ordinary manual maintenance contract")
        profile = {"Files": [{"Path": name, "SHA256": _sha(content[name])}
                             for name in sorted(["go.mod", *go_paths])],
                   "GoVersion": "go1.26.3", "GoOS": "linux", "GoArch": "amd64", "GoFlags": "", "IntBits": 64}
        profile["Files"].append({"Path": "go.sum", "SHA256": "absent"})
        profile["Files"].sort(key=lambda row: row["Path"])
        check(report["source_sha256"] == _sha(json.dumps(profile, separators=(",", ":")).encode()),
              "wrong actual selected module/source receipt")
        declarations = {row["id"]: row for row in report["declarations"]}
        check(len(declarations) == len(report["declarations"]) and identity in declarations and score_id in declarations,
              "missing actual stable original declaration identities")
        own, score = declarations[identity], declarations[score_id]
        normalize = content["ledger/normalize.go"]
        start = normalize.index(b"func Normalize(")
        body = normalize.index(b"{", start)
        end = normalize.rindex(b"}") + 1
        check(own["package"] == ledger and own["function"] == "Normalize" and
              own["go_file"] == "ledger/normalize.go" and own["go_sha256"] == _sha(normalize) and
              own["declaration_sha256"] == _sha(normalize[start:end]) and own["body_sha256"] == _sha(normalize[body:end]) and
              own["go_signature"] == "func(value int64) int64" and own["argument_modes"] == ["value"] and
              own["ownership"] == "manual" and own["counterpart"] == counterparts["ledger/normalize.go"] and
              own["rust_input"] == hand and own["rust_sha256"] == _sha(content[hand]) and
              score["ownership"] == "generated" and score["counterpart"] == counterparts["ledger/score.go"],
              "wrong original manual selected declaration or generated caller")
        check(abi["schema"] == "go2rust-manual-adapters/receipt-v1" and abi["manual_bodies"] == 1 and
              abi["manifest_sha256"] == _sha(content[manifest]) and len(abi["adapters"]) == 1,
              "wrong actual explicit hand ABI receipt")
        adapter = abi["adapters"][0]
        snapshot, wrapper = (_rel(own[key]).as_posix() for key in ("snapshot_path", "wrapper_path"))
        check(snapshot != wrapper and snapshot not in counterparts.values() and wrapper not in counterparts.values() and
              adapter["go_package"] == ledger and adapter["go_file"] == own["go_file"] and
              adapter["function"] == "Normalize" and adapter["go_sha256"] == own["go_sha256"] and
              adapter["go_signature"] == own["go_signature"] and adapter["argument_modes"] == ["value"] and
              adapter["role"] == "manual" and not adapter.get("readonly_bytes", False) and
              adapter["original_rust"] == own["counterpart"] and adapter["input_rust_file"] == "normalize.rs" and
              adapter["rust_sha256"] == own["rust_sha256"] and
              adapter["source_path"] == snapshot and adapter["wrapper_path"] == wrapper and
              (out / snapshot).read_bytes() == content[hand] and
              _digest(out / wrapper) == adapter["wrapper_sha256"],
              "wrong separate physical checked hand/wrapper ownership")
        original_rust = (out / own["counterpart"]).read_bytes()
        generated_score = (out / score["counterpart"]).read_bytes()
        symbols = re.findall(rb"\bfn\s+(s_[0-9]+_g_Normalize)\s*\(", original_rust)
        score_symbols = re.findall(rb"\bfn\s+(s_[0-9]+_g_Score)\s*\(", generated_score)
        generated_main = (out / counterparts["cmd/demo/main.go"]).read_bytes()
        check(len(symbols) == 1 and symbols[0] + b"(" in generated_score and
              len(score_symbols) == 1 and score_symbols[0] + b"(" in generated_main and
              ("crate::" + adapter["module"] + "::").encode() in original_rust,
              "actual generated imported-library caller does not link the checked manual wrapper")
        names = [row["path"] for row in ownership["files"]]
        check(ownership["schema"] == "go2rust-generated-ownership/v1" and names == sorted(set(names)) and
              set(names) == set(frozen) - {"go2rust-generated-ownership.json"},
              "incomplete full actual generated ownership census")
        physical_go = {path: name for name, path in counterparts.items()}
        manual_rows = {}
        for row in ownership["files"]:
            name = _rel(row["path"]).as_posix()
            check(frozen[name] == (row["bytes"], row["sha256"]), "physical owned output digest mismatch")
            if name in physical_go:
                original_name = physical_go[name]
                check(row["role"] == "go_counterpart" and row["owner"] == go_paths[original_name] and
                      row["input"] == original_name and row["input_role"] == "production" and
                      row["input_sha256"] == _sha(content[original_name]), "wrong generated counterpart provenance")
            elif row["role"] == "generated":
                check(row["owner"] == "compiler", "wrong ordinary generated owner")
            else:
                check(row["role"] in ("manual_snapshot", "manual_wrapper") and row["owner"] == identity and
                      row["input"] == hand and row["input_sha256"] == _sha(content[hand]),
                      "wrong copied hand asset provenance")
                manual_rows[name] = row["role"]
        check(manual_rows == {snapshot: "manual_snapshot", wrapper: "manual_wrapper"},
              "wrong complete separate hand assets")
        contract_keys = ("id", "package", "function", "go_file", "go_sha256", "go_file_version",
                         "declaration_sha256", "body_sha256", "signature_sha256", "go_signature", "argument_modes",
                         "ownership", "rust_input", "rust_sha256")
        contract = {key: own[key] for key in contract_keys}
        required = set(counterparts.values()) | {snapshot, wrapper, "src/main.rs"}
        return frozen, contract, (score["counterpart"], report["source_sha256"], required)

    def generate(label, content, previous=None):
        unchanged(content)
        out = where / label
        check(not out.exists(), "preexisting manual generated output")
        args = [cli, "translate", "--backend", "typed-ir", "--source", source,
                "--package", "./cmd/demo", "--tests", "omit", "--postprocess", "none",
                "--manual-adapters", manifest, "--manual-maintain", "--out", out]
        if previous is not None:
            args += ["--manual-previous", managed[previous][0]]
        run(*args, cwd=source, env=env)
        frozen, contract, detail = select_generated(out, content)
        managed[label] = out, frozen, contract, detail
        unchanged(content)

    generate("baseline", original)
    (source / "ledger/score.go").write_bytes(changed["ledger/score.go"])
    generate("refreshed", changed, "baseline")
    first, second = managed["baseline"], managed["refreshed"]
    check(first[2] == second[2] and first[3][1] != second[3][1] and
          first[1][first[3][0]] != second[1][second[3][0]],
          "unrelated caller regeneration did not preserve hand contract/change generated caller")

    # No original selected source path is present during either profile's
    # Rust build/run. Cargo dependencies must be generated local source.
    source.rename(hidden / "source")
    check(not source.exists(), "actual original source remains at translation path")
    # Only the existing pinned local Rust/linker tool paths, not arbitrary
    # inherited Cargo/Rust environment, enter the fresh build.
    pure = {"PATH": rust_env["PATH"], "RUSTC": rust_env["RUSTC"],
            "HOME": str(io_home), "CARGO_HOME": str(cargo_home), "TMPDIR": str(rust_tmp),
            "CARGO_NET_OFFLINE": "true", "CARGO_INCREMENTAL": "0", "CARGO_TERM_COLOR": "never",
            "LC_ALL": "C", "TZ": "UTC"}
    check(not shutil.which("go", path=pure["PATH"]), "Go visible in manual Rust build")

    def no_cargo_configuration(out):
        check(out.resolve(strict=True) == out and not out.is_symlink(),
              "noncanonical actual generated Cargo root")
        for ancestor in (out, *out.parents):
            for name in ("config", "config.toml"):
                check(not os.path.lexists(ancestor / ".cargo" / name),
                      "unexpected ancestor Cargo configuration")
        for name in ("config", "config.toml"):
            check(not os.path.lexists(cargo_home / name),
                  "unexpected private Cargo configuration")
        check(not os.path.lexists(out / "build.rs"), "unexpected generated build script")
    run_env = {"PATH": "", "HOME": str(io_home), "LC_ALL": "C", "TZ": "UTC"}
    outputs = {}
    for label, (out, frozen, _, detail) in managed.items():
        outputs[label] = {}
        for mode, flags in (("debug", []), ("release", ["--release"])):
            target = where / ("target-" + label)
            e = dict(pure, CARGO_TARGET_DIR=str(target))
            check(_census(out) == frozen, "generated output changed before Rust build")
            no_cargo_configuration(out)
            meta = json.loads(run(cargo, "metadata", "--offline", "--locked", "--format-version=1",
                                  cwd=out, env=e, capture=True))
            check(len(meta["packages"]) == 1 and meta["packages"][0]["source"] is None and
                  not meta["packages"][0]["dependencies"] and
                  meta["packages"][0]["manifest_path"] == str(out / "Cargo.toml") and
                  meta["workspace_root"] == str(out) and meta["target_directory"] == str(target) and
                  meta["workspace_members"] == [meta["packages"][0]["id"]] and
                  meta["resolve"]["root"] == meta["packages"][0]["id"],
                  "unexpected nonlocal manual crate dependency or Cargo workspace/target")
            bins = meta["packages"][0]["targets"]
            check(len(bins) == 1 and bins[0]["kind"] == ["bin"] and
                  bins[0]["src_path"] == str(out / "src/main.rs"),
                  "different actual ordinary generated command target/build script")
            binary = target / mode / bins[0]["name"]
            log = run(cargo, "build", "--offline", "--locked", "--bins", "--message-format=json", *flags,
                      cwd=out, env=e, capture=True)
            artifacts = [row for row in map(json.loads, log.splitlines()) if row.get("reason") == "compiler-artifact"]
            check(len(artifacts) == 1 and artifacts[0]["manifest_path"] == str(out / "Cargo.toml") and
                  artifacts[0]["target"] == bins[0] and artifacts[0]["executable"] == str(binary) and
                  artifacts[0]["fresh"] is False, "wrong actual fresh generated Cargo executable")
            depfile = binary.with_name(binary.name + ".d")
            for path in (binary, depfile):
                check(path.resolve(strict=True) == path and not path.is_symlink() and
                      stat.S_ISREG(path.lstat().st_mode), "noncanonical actual Cargo binary/depfile")
            rules = [words for targets, words in _make_rules(depfile.read_text()) if str(binary) in targets]
            check(len(rules) == 1 and len(rules[0]) == len(set(rules[0])),
                  "wrong actual selected Cargo dependency rule")
            observed = set()
            for word in rules[0]:
                path = Path(word)
                if not path.is_absolute():
                    path = out / path
                check(path.is_relative_to(out) and path.resolve(strict=True) == path and
                      path.is_file() and not path.is_symlink(), "noncanonical actual linked Rust source")
                rel = path.relative_to(out).as_posix()
                check(rel.endswith(".rs") and rel in frozen and _digest(path) == frozen[rel][1] and rel not in observed,
                      "unowned actual linked Rust physical source")
                observed.add(rel)
            check(detail[2].issubset(observed), "actual Rust executable omitted generated caller or hand asset")
            binary_pin = _digest(binary)
            actual = subprocess.run([binary], cwd=blank, env=run_env, capture_output=True, timeout=30)
            result = (actual.returncode, actual.stdout, actual.stderr)
            check(result == (0, b"", expected_output[label]) and _digest(binary) == binary_pin and
                  _census(out) == frozen, "different actual Go-free manual Rust command output/custody")
            outputs[label][mode] = result
            no_cargo_configuration(out)
            unchanged(changed, hidden / "source")
            print(f"manual imported-library {label}/{mode}: {len(observed)} actual linked Rust sources", flush=True)
    (hidden / "source").rename(source)
    # Only after both variants' fresh Rust builds/runs, execute each
    # distinct original Go program once under its exact authored revision.
    for label, content in (("baseline", original), ("refreshed", changed)):
        (source / "ledger/score.go").write_bytes(content["ledger/score.go"])
        unchanged(content)
        executable = where / ("native-" + label)
        run("go", "build", "-mod=readonly", "-trimpath", "-buildvcs=false", "-o", executable, "./cmd/demo",
            cwd=source, env=env)
        native_pin = _digest(executable)
        actual = subprocess.run([executable], cwd=blank, env=run_env, capture_output=True, timeout=30)
        result = (actual.returncode, actual.stdout, actual.stderr)
        check(result == (0, b"", expected_output[label]) and
              outputs[label]["debug"] == outputs[label]["release"] == result and _digest(executable) == native_pin,
              "actual original native and both Go-free Rust imported-library revisions differ")
        unchanged(content)
        print(f"manual imported-library {label}: {actual.stderr.decode().strip()}", flush=True)
    print("Ordinary function-level manual imported-library regeneration: baseline and refreshed Go/Rust debug/release parity passed", flush=True)
