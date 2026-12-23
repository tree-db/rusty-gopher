#!/usr/bin/env python3
"""Qualify eight unchanged positive original Gammazero Deque units, not its whole suite."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile

ROOT = Path(__file__).resolve().parents[2]
DONOR = "610179f8334623677273c5dc8c63ec699e263c0e"
TREE = "685b9692e7275b23ed382889a490715469f48636"
PACKAGE, TARGET = "github.com/gammazero/deque", "."
PINS = {
    "deque.go": ("ff10996205e4e0c0d53cf370e3ea6c9baec35ad4", 11723, "9f7e0dd21fc2a69768efff10bc0047557d2282bd6524c1e63e0260717d5a15cd"),
    "doc.go": ("dfff00adb44eb39641f9208744e0aba68cd34893", 1561, "0a67253319552d8152f3b22bfcc94c9eba06335efaa8bd9e3d2527ed9233ee7b"),
    "deque_test.go": ("c91e6b4d5fb93d4d7100ff77b199c5dc468431bc", 17750, "1c76ecaf52d4f8692cdfc28ef4217828a2b73c9fc9b698934d0fdb8c46bfa91f"),
    "go.mod": ("0eb7579b1d1a49f0c2199ba363aa19dfb4029098", 43, "c1d1df414428d6d51baa5c9a43d7ca074b8ac6cd95db7a141e12da24a555e6ff"),
    "LICENSE": ("0566f2661bac6253e105030cd73c51fb6a5e1edf", 1073, "33b7614d6cb1f09eb73b72656228375212267f74ea4719768dc8aef5aad288a7"),
    "README.md": ("ee2dbb8886ddb1dfab1cc7cfe0c4977c77698a97", 4113, "75434319cf852cfb5f8122b0af3912887b2ed367ed6cafc82640675ce1f26632"),
}
GO_FILES = ("deque.go", "doc.go", "deque_test.go")
SELECTED = frozenset(("TestEmpty", "TestNil", "TestFrontBack", "TestGrowShrinkBack",
                      "TestGrowShrinkFront", "TestSimple", "TestBufferWrap", "TestBufferWrapReverse"))
ALL_UNITS = SELECTED | frozenset(("TestLen", "TestBack", "TestGrow", "TestNew", "TestRotate",
    "TestAt", "TestSet", "TestClear", "TestIndex", "TestRIndex", "TestInsert", "TestRemove", "TestSwap",
    "TestFrontBackOutOfRangePanics", "TestPopFrontOutOfRangePanics", "TestPopBackOutOfRangePanics",
    "TestAtOutOfRangePanics", "TestSetOutOfRangePanics", "TestInsertOutOfRangePanics",
    "TestRemoveOutOfRangePanics", "TestSetMBaseapacity"))
PROBE = "TestPinnedGammazeroDequeRetainsCompleteTypedRingOwner"
PROCESS = "scripts/verify/private-replay-sessions.py"
PROJECT = "scripts/verify/verify-mds-original-value.py"
NOTICE_READER = "scripts/verify/read-carried-source-notices.py"
NOTICE = ("licenses", "external", "github.com", "gammazero", "deque@v1.0.0", "LICENSE")
HELPERS = {
    NOTICE_READER: "0cf781e365f150e21041df4d26b0a03fe5e69e60ebdc88434f0c99e6b911110c",
    PROCESS: "90589a16701b003d5325701d1a5f8d5533c8ca418546964d96735fa36ef00aa6",
    PROJECT: "10d1bad5d57f49367f135a15769515482c74a0ddf3f94ab1f7c3f4c9899a888f",
    "scripts/verify/verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c",
    "scripts/verify/verify-stock-slices-index.py": "74900a6e35245bd4eef89696f9d7ca8b315d030098752c072645c32bcff411f4",
    "scripts/verify/verify-zero-channel.py": "e02091a053ea22dcf7922fa2a1c0881116ef28b016933bf929984e1f95533350",
}


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def put(root, rel, raw):
    path = root / rel
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("xb") as fd:
        assert fd.write(raw) == len(raw)


def record(root, rel, data):
    put(root, rel, (json.dumps(data, sort_keys=True, indent=2) + "\n").encode())


def json_sequence(raw):
    dec = json.JSONDecoder()
    left = raw.decode().lstrip()
    while left:
        row, end = dec.raw_decode(left)
        yield row
        left = left[end:].lstrip()


def authentic(run, donor, source, out):
    def git(label, *args):
        return run(label, ["git", "--no-replace-objects", *args], donor, timeout=15)

    assert git("donor-lineage", "rev-parse", "HEAD", "HEAD^{tree}").decode().splitlines() == [DONOR, TREE]
    roster = git("donor-tree", "ls-tree", "-r", "-z", "HEAD").split(b"\0")
    assert roster.pop() == b""
    all_paths = {row.split(b"\t", 1)[1].decode() for row in roster}
    assert all_paths == set(PINS) | {".github/workflows/go.yml", ".github/workflows/main.yml", ".gitignore"}
    sealed = {}
    for i, (name, (blob, size, expected)) in enumerate(PINS.items()):
        assert f"100644 blob {blob}\t{name}".encode() in roster
        raw = git("donor-content-" + str(i), "cat-file", "blob", "HEAD:" + name)
        assert len(raw) == size and sha(raw) == expected
        assert hashlib.sha1(f"blob {size}\0".encode() + raw).hexdigest() == blob
        physical = donor / name
        assert physical.is_file() and physical.resolve(strict=True) == physical and physical.read_bytes() == raw
        put(source, name, raw)
        put(out, "upstream/" + name, raw)
        sealed[name] = raw
    assert set(re.findall(rb"(?m)^func (Test\w+)\(", sealed["deque_test.go"])) == {n.encode() for n in ALL_UNITS}
    assert len(ALL_UNITS) == 29 and len(SELECTED) == 8
    return sealed


def bind_project(frozen):
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    select = json.loads(frozen[("go2rust-test-selection.json",)])
    records = json.loads(frozen[("go2rust-generic-records.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages")
    assert not manifest.get("not_selected")
    assert (select["schema"], select["mode"], select["package"]) == (
        "go2rust-test-selection/v1", "unit-examples", PACKAGE)
    units = {x["name"]: x for x in select["roots"] if x["kind"] == "unit"}
    assert set(units) == ALL_UNITS
    assert {name for name, row in units.items() if row["selected"]} == SELECTED
    assert all(row["go"] == "deque_test.go" and row["package"] == PACKAGE for row in units.values())
    assert all(row["kind"] in ("unit", "benchmark") for row in select["roots"])
    assert all(not row["selected"] for row in select["roots"] if row["kind"] == "benchmark")
    assert len(select["roots"]) == len(ALL_UNITS) + 9
    assert {x["name"] for x in select.get("omitted_unit_helpers", [])} <= {"assertPanics", "checkRotate"}
    assert len(records) == 2
    for row in records:
        assert row["package"] == PACKAGE and row["type"] == "Deque" and row["test_only"]
    assert {tuple(row["go_type_args"]) for row in records} == {("int",), ("string",)}
    assert {row["rust_symbol"] for row in records} == {"__rg_slice_owner_g_Deque_int", "__rg_slice_owner_g_Deque_string"}
    group = "p_" + sha(PACKAGE.encode())[:16]
    facade = Path("src/groups", group, "mod.rs")
    chain = [Path("src", x + ".rs") for x in ("lib", "go_ptr", "go_slice", "go_string", "go_typed_panic")] + [facade]
    assert frozen[("src", "lib.rs")].splitlines().count(
        f'#[path="groups/{group}/mod.rs"] pub mod {group};'.encode()) == 1
    rows = {r["go"]: r for r in manifest["files"]}
    assert len(manifest["files"]) == 3 and set(rows) == set(GO_FILES)
    aliases, mapped, expected_names = {}, {}, []
    for name in GO_FILES:
        role = "test" if name.endswith("_test.go") else "production"
        leaf = "f_" + sha(name.encode())[:16]
        source = Path("src/ported", name.removesuffix(".go") + ".rs")
        row = rows[name]
        assert (row["package"],row["role"],row["rust"],row["sha256"]) == (
            PACKAGE, role, source.as_posix(), PINS[name][2])
        relative = "../../" + source.relative_to("src").as_posix()
        gate = "#[cfg(test)] " if role == "test" else ""
        assert frozen[facade.parts].splitlines().count(f'{gate}#[path="{relative}"] mod {leaf};'.encode()) == 1
        chain.append(source)
        aliases[(facade.parent/relative).as_posix()] = source
        code = frozen[source.parts]
        mapped[name] = {"go_sha256":PINS[name][2],"rust_sha256":sha(code),"rust_path":source.as_posix()}
        tests = re.findall(rb"(?m)^#\[test\]\nfn (\w+)\(\)",code)
        if role=="test":
            assert set(tests)=={("g_"+root).encode() for root in SELECTED} and len(tests)==8
            assert b"Ptr::<crate::" in code and b"::default()" in code
            assert b"_g_owner.with(|v| v.g_buf.len())" in code and b"Some(&mut |_g_pred_item:" in code
            assert b"g_assertPanics" not in code and b"g_checkRotate" not in code
            expected_names = [group+"::"+leaf+"::g_"+root for root in sorted(SELECTED)]
        else:
            assert not tests
        if name=="deque.go":
            assert code.count(b"impl __rg_slice_owner_g_Deque_")==50
            assert b"g_buf: crate::go_slice::Slice<i64>" in code
            assert b"g_buf: crate::go_slice::Slice<crate::go_string::Str>" in code
            assert b"VecDeque" not in code
            for token in (b"g_head: i64",b"g_tail: i64",b"g_count: i64",b"g_minCap: i64",b".copy_from(",b".view(",b".set(",
                          b"wrapping_rem(",b"panic_builtin_str(",b"Default::default()",b"_g_owner.is_nil()",b"_g_pred.as_deref_mut()"):
                assert token in code,token
    return chain,aliases,mapped,expected_names


def qualify(opt,sessions):
    out=opt.evidence.absolute()
    out.mkdir(mode=0o700)
    state={"phase":"provenance","upstream":DONOR,"upstream_tree":TREE,"scope":"eight unchanged finite positive original units only",
           "all_original_units":sorted(ALL_UNITS),"selected_original_units":sorted(SELECTED),
           "not_executed_original_units":sorted(ALL_UNITS-SELECTED)}
    try:
        for path,expected in HELPERS.items():
            physical=ROOT/path
            assert physical.resolve(strict=True)==physical and physical.is_file() and sha(physical.read_bytes())==expected,path
        helper=runpy.run_path(str(ROOT/PROJECT))
        read_project,archive_project,linked_test=(helper[x] for x in ("read_project","archive_project","linked_test"))
        read_notices=runpy.run_path(str(ROOT/NOTICE_READER))["read_carried_notices"]
        def frozen_project(crate):
            files=read_project(crate)
            notices=read_notices(crate,{NOTICE:PINS["LICENSE"][2]})
            assert not files.keys()&notices.keys()
            return files|notices
        comp,donor,rust_bin=(p.resolve(strict=True) for p in (opt.compiler,opt.donor,opt.rust_bin))
        assert comp==opt.compiler.absolute() and sha(comp.read_bytes())==opt.compiler_sha256
        with tempfile.TemporaryDirectory(prefix="rg-original-deque-") as tmp:
            work=Path(tmp).resolve()
            source,clean,tools,gocache,modcache,home,private_tmp=(work/x for x in ("source","clean","tools","go-cache","module-cache","home","tmp"))
            stream=out/"commands"
            for p in (source,clean,tools,gocache,modcache,home,private_tmp,stream):p.mkdir(mode=0o700)
            host=dict(HOME=str(home),TMPDIR=str(private_tmp),TZ="UTC",LC_ALL="C")
            go=host|dict(PATH=os.environ["PATH"],GOENV="off",GOFLAGS="",GOEXPERIMENT="",GOWORK="off",
                         GOTOOLCHAIN="local",GOTELEMETRY="off",GOPROXY="off",GOSUMDB="off",GOVCS="*:off",
                         GONOPROXY="none",GOPRIVATE="",CGO_ENABLED="0",GOOS="linux",GOARCH="amd64",GOAMD64="v1",
                         GOMAXPROCS="2",GOCACHE=str(gocache),GOMODCACHE=str(modcache))
            direct=host|{"PATH":""}
            def run(name,argv,cwd=source,env=go,timeout=90,quiet=True):
                status,raw,err=sessions.command(name,argv,cwd,env,stream,timeout=timeout,limit=512*1024)
                assert status==0 and (not quiet or not err),(name,status)
                return raw
            assert run("go-version",["go","version"])==b"go version go1.26.3 linux/amd64\n"
            commit,tree=run("actual-source",["git","--no-replace-objects","rev-parse","HEAD","HEAD^{tree}"],ROOT).decode().splitlines()
            if os.environ.get("GITHUB_ACTIONS")=="true":assert commit==os.environ["GITHUB_SHA"]
            state.update(compiler_commit=commit,compiler_tree=tree,compiler_sha256=opt.compiler_sha256)
            sealed=authentic(run,donor,source,out)
            def unchanged():
                assert {x.relative_to(source).as_posix():x.read_bytes() for x in source.rglob("*") if x.is_file()}==sealed
                assert sha(comp.read_bytes())==opt.compiler_sha256
            state["phase"]="native-selected-original"
            effective=json.loads(run("go-package",["go","list","-mod=readonly","-json",TARGET]))
            assert effective["ImportPath"]==PACKAGE and effective["Module"]["Path"]==PACKAGE
            assert effective["Module"]["Dir"]==str(source) and effective["Module"]["GoVersion"]=="1.22"
            assert set(effective["GoFiles"])=={"deque.go","doc.go"} and effective["TestGoFiles"]==["deque_test.go"]
            assert not any(effective.get(k) for k in ("XTestGoFiles","CgoFiles","IgnoredGoFiles","SFiles","EmbedFiles"))
            assert set(effective["Imports"])=={"fmt"} and set(effective["TestImports"])=={"fmt","testing","unicode"}
            deps=list(json_sequence(run("go-deps",["go","list","-mod=readonly","-test","-deps",
                     "-json=ImportPath,Dir,Standard,Goroot,ForTest,GoFiles,Imports,Module,Incomplete",TARGET])))
            assert deps and not any(d.get("Incomplete") for d in deps)
            user={d["ImportPath"]:d for d in deps if not d.get("Standard") and not d.get("Goroot")}
            assert set(user)=={PACKAGE,PACKAGE+" ["+PACKAGE+".test]",PACKAGE+".test"}
            assert set(user[PACKAGE+" ["+PACKAGE+".test]"]["GoFiles"])==set(GO_FILES)
            state["active_graph"]=sorted(user)
            native=work/"go-native"
            run("go-original-build",["go","test","-c","-mod=readonly","-buildvcs=false","-o",native,TARGET],timeout=150)
            listed=run("go-original-list",[native,"-test.list","^Test"],clean,direct)
            assert set(listed.splitlines())=={n.encode() for n in ALL_UNITS}
            choose="^("+"|".join(sorted(SELECTED))+")$"
            binary=sha(native.read_bytes())
            raw=run("go-selected-original-root",[native,"-test.v","-test.count=1","-test.parallel=1","-test.run="+choose],clean,direct)
            assert set(re.findall(rb"(?m)^=== RUN   (\S+)$",raw))=={n.encode() for n in SELECTED}
            assert set(re.findall(rb"(?m)^--- PASS: (\S+) \(",raw))=={n.encode() for n in SELECTED}
            assert raw.splitlines()[-1]==b"PASS" and b"SKIP:" not in raw and sha(native.read_bytes())==binary
            state["native"]={"passed":sorted(SELECTED),"binary_sha256":binary,"registered_roots":sorted(ALL_UNITS)}
            native.unlink()
            unchanged()
            state["phase"]="separate-typed-source-probe"
            raw=run("original-typed-source-probe",["go","test","-mod=readonly","-buildvcs=false","-count=1","-json",
                "-tags","rg_original_scalar_slice_owner_deque","-run","^"+PROBE+"$","./internal/compiler"],ROOT,
                go|{"GO2RUST_PINNED_GAMMAZERO_DEQUE_SOURCE":str(source)},timeout=170)
            events=[json.loads(line) for line in raw.splitlines()]
            expected={PROBE,PROBE+"/int",PROBE+"/string",PROBE+"/int32"}
            assert {r["Test"] for r in events if r.get("Action")=="pass" and "Test" in r}==expected
            assert not any(r.get("Action") in ("skip","fail") for r in events)
            state["separate_typed_source_probe"]=sorted(expected)
            unchanged()
            state["phase"]="translate-selected-original"
            generated=work/"generated"
            omit=[item for name in sorted(ALL_UNITS-SELECTED) for item in ("--omit-unit-root",name)]
            run("translate",[comp,"translate","--source",source,"--package",TARGET,"--tests","unit-examples",*omit,
                "--closed-scalar-slice-owner-tests","--rust-layout","legacy","--postprocess","none","--out",generated],timeout=120)
            unchanged()
            frozen=frozen_project(generated)
            assert 0<sum(map(len,frozen.values()))<1024*1024 and frozen[NOTICE]==sealed["LICENSE"]
            put(out,"donor-notices/LICENSE",frozen[NOTICE])
            archive=out/"generated"
            archive_project(archive,frozen)
            assert frozen_project(archive)==frozen
            chain,aliases,mapped,names=bind_project(frozen)
            state["mapped"]=mapped
            for p in (source,generated,gocache,modcache):shutil.rmtree(p)
            for name in ("rustc","rustdoc","cargo"):
                executable=(rust_bin/name).resolve(strict=True)
                assert executable.parent==rust_bin
                (tools/name).symlink_to(executable)
            for name in ("cc","gcc","as","ar","ld"):
                location=shutil.which(name,path=go["PATH"])
                assert location is not None
                (tools/name).symlink_to(Path(location).resolve(strict=True))
            assert shutil.which("go",path=str(tools)) is None
            rust=host|dict(PATH=str(tools),CARGO_NET_OFFLINE="true",CARGO_INCREMENTAL="0",CARGO_BUILD_JOBS="1",
                           RUSTC=str(tools/"rustc"),RUSTDOC=str(tools/"rustdoc"))
            for name in ("rustc","cargo"):
                assert run(name+"-version",[tools/name,"--version"],clean,rust).split()[1]==b"1.93.1"
            sysroot=Path(run("rust-sysroot",[tools/"rustc","--print","sysroot"],clean,rust).decode().strip())
            assert sysroot.resolve(strict=True)==rust_bin.parent
            state["rust"]={}
            for profile in ("debug","release"):
                state["phase"]="selected-original-"+profile
                crate,target,cargo_home=(work/(profile+"-"+x) for x in ("crate","target","cargo-home"))
                cargo_home.mkdir(mode=0o700)
                archive_project(crate,frozen)
                mode=rust|{"CARGO_TARGET_DIR":str(target),"CARGO_HOME":str(cargo_home)}
                flags=["--release"] if profile=="release" else []
                assert not os.path.lexists(target) and frozen_project(crate)==frozen
                build=run("compile-"+profile,[tools/"cargo","test","--lib","--no-run","--offline","--locked",
                            "--message-format=json",*flags],crate,mode,timeout=135,quiet=False)
                binary,dep=linked_test(build,target,crate,profile,chain,aliases,frozen)
                put(out,profile+".rustc-dep-info",dep)
                digest=sha(binary.read_bytes())
                listed=run("list-"+profile,[binary,"--list","--format","terse"],clean,direct)
                assert sorted(listed.decode().splitlines())==sorted(n+": test" for n in names)
                result=run("run-"+profile,[binary,"--test-threads","1","--nocapture"],clean,direct)
                assert sorted(x.decode() for x in re.findall(rb"(?m)^test (\S+) \.\.\. ok$",result))==sorted(names)
                assert b"8 passed; 0 failed; 0 ignored" in result
                assert sha(binary.read_bytes())==digest and frozen_project(crate)==frozen_project(archive)==frozen
                assert all(not os.path.lexists(p) for p in (source,generated,gocache,modcache))
                state["rust"][profile]={"passed":sorted(names),"binary_sha256":digest,"dependency_sha256":sha(dep),
                    "required_linked_files":[p.as_posix() for p in chain]}
        state["phase"]="eight-selected-original-deque-units-complete"
        print(json.dumps(state,sort_keys=True))
    finally:
        record(out,"status.json",state)


if __name__=="__main__":
    if not __debug__:raise SystemExit("original Deque qualification requires assertions")
    parser=argparse.ArgumentParser(description=__doc__)
    for field in ("donor","compiler","evidence","rust-bin","cleanup-marker"):
        parser.add_argument("--"+field,type=Path,required=True)
    parser.add_argument("--compiler-sha256",required=True)
    opt=parser.parse_args()
    assert sha((ROOT/PROCESS).read_bytes())==HELPERS[PROCESS]
    runpy.run_path(str(ROOT/PROCESS))["replay_with_custody"](opt,qualify)
