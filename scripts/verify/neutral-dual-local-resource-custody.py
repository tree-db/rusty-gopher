#!/usr/bin/env python3
"""Exact ordinary dual-resource neutral fixture custody and oracle helpers.

For the original tuple/void/borrowed Reader and local inventory. These
helpers do not invoke a compiler, Go, a Rust executable or a native
oracle. A root-selected ordinary actual driver may stage the explicitly
authored source, hand inputs and raw local process files and recheck
actual captured process bytes. No original TreeDB input or capsule
startup/provider claim is made here.
"""
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import stat

SOURCE = {"go.mod":{"path":"testdata/typed_ir/dual_local_resource_neutral/consumer/go.mod","sha256":"4dd6333e0c0bf8d5d0ade8acc2783c40e0070d1185d4d75267a6952683621cf7","bytes":45},"blocksource/read.go":{"path":"testdata/typed_ir/dual_local_resource_neutral/consumer/blocksource/read.go","sha256":"2f228945bb851a5171985f0c0389afb13a35499314776e43b84342877ddb373b","bytes":1587},"catalog/inventory.go":{"path":"testdata/typed_ir/dual_local_resource_neutral/consumer/catalog/inventory.go","sha256":"924b7b75c8781df4424d4a3f13207db32a2672cebc24a3ca4f583e72032bf492","bytes":5058},"cmd/probe/main.go":{"path":"testdata/typed_ir/dual_local_resource_neutral/consumer/cmd/probe/main.go","sha256":"1488a6ce3c0dbefb78436c5db6e3fd39ed4c5b2beebe97e99762379f89fce748","bytes":140}}
REVISED_CATALOG = {"path":"testdata/typed_ir/dual_local_resource_neutral/revisions/catalog-v2.go.txt","sha256":"a7f8350d9c6ea73f64ef78c6aa426413fd35b650d9e12a651650e4ac154c826e","bytes":5064}
HAND = {"hand/inventory-construct.rs":{"path":"testdata/typed_ir/dual_local_resource_neutral/hand/inventory-construct.rs","sha256":"4284178276faeee1ee4ccf826a2b3bef426a52ba106c9bedf77f1fdfa9670583","bytes":1482},"hand/inventory-scan.rs":{"path":"testdata/typed_ir/dual_local_resource_neutral/hand/inventory-scan.rs","sha256":"56074e7855a084c6635bc31d662a039c98fee6092fa47755de2640ef733dd0be","bytes":2027},"hand/inventory-contains.rs":{"path":"testdata/typed_ir/dual_local_resource_neutral/hand/inventory-contains.rs","sha256":"18760334f211f3188fe140caae9f5aefef5cfee9613ac4278cb4e1d30566fc11","bytes":365},"hand/inventory-retire.rs":{"path":"testdata/typed_ir/dual_local_resource_neutral/hand/inventory-retire.rs","sha256":"c242d9fbbbee9f5c9855e44004fdced623061497f38adaecbf6d399318232769","bytes":458},"hand/reader-open.rs":{"path":"testdata/typed_ir/dual_local_resource_neutral/hand/reader-open.rs","sha256":"8c50385fd80b79bcd52e979e4c98b758d6d720e6da0cda47956ed1e6eefe8140","bytes":4586},"hand/reader-verify.rs":{"path":"testdata/typed_ir/dual_local_resource_neutral/hand/reader-verify.rs","sha256":"d404ad09c66be0f1653c42610b99b6523ddb7983aa9020ed1af15825cd6f1296","bytes":247},"hand/reader-count.rs":{"path":"testdata/typed_ir/dual_local_resource_neutral/hand/reader-count.rs","sha256":"68c403e268ce3888d30bfd39d4f3f0e97ae48ed905fd2e1aeeaa7952d31e3f9d","bytes":243},"hand/reader-get.rs":{"path":"testdata/typed_ir/dual_local_resource_neutral/hand/reader-get.rs","sha256":"3eefdb3977c321231687f8b0d961f7040d1c14cf1ee3ee3edf312609e1211666","bytes":2001},"hand/reader-close.rs":{"path":"testdata/typed_ir/dual_local_resource_neutral/hand/reader-close.rs","sha256":"6173fae174b31dea41dbf6d6b34d3c82d08789b7561a0e0b00dd50d374ebf24c","bytes":325}}
MANIFESTS = {"baseline":{"path":"testdata/typed_ir/dual_local_resource_neutral/ordinary-manifest-baseline.json.txt","sha256":"d36c846140894b5893877f5122921795bdfeb1e4b53bd339e199253c74641b7c","bytes":12757},"revised":{"path":"testdata/typed_ir/dual_local_resource_neutral/ordinary-manifest-revised.json.txt","sha256":"bc476eaf02ca06be19e10682c9416d11deee9bca13da7064cd8a3f1dd9c62c30","bytes":12757}}
INPUT = {"path":"testdata/typed_ir/dual_local_resource_neutral/input-fixture.json","sha256":"b66c6fbd86cb0b1d36a686010814ba649d7d4d44ef29d47db112d1158c586989","bytes":2132}
DATA = {"blocks.bin":{"bytes":16,"hex":"05000000000000050501000000000006","sha256":"e530e3221f08533d763c34e46296ea9e2328ca72ec6136d1213a0ef482ebd57a"},"first/parcel-12.bin":{"bytes":5,"hex":"616c706861","sha256":"8ed3f6ad685b959ead7022518e1af76cd816f8e8ec7ccdda1ed4018e8f2223f8"},"first/notes.txt":{"bytes":7,"hex":"69676e6f726564","sha256":"3514cf816e5407a39cb7a1c1e1243f176dda121e06398a8934edb1dc426b0b34"},"second/parcel-34.bin":{"bytes":9,"hex":"616263646566676869","sha256":"19cc02f26df43cc571bc9ed7b0c4d29224a3ec229529221725ef76d021c8326f"}}
EXPECT = {"baseline":{"stdout":"","stderr":"scans true\npairs true true false false\nold-size true false true false\nnew-size false false false false\nclosed true true\ndone true\n","stderr_sha256":"282387f240756d2ea59e383da73c11eea7908be77596e7f338ff4339d8018174","exit":0},"revised":{"stdout":"","stderr":"scans true\npairs false false true true\nold-size false false false false\nnew-size true false true false\nclosed true true\ndone true\n","stderr_sha256":"933e0d39c7b8114958362c81145375025ce9ebf0ee94d28e91fac6546352aebf","exit":0}}
CASE_DIRS = ["first", "second"]
MODULE = "example.invalid/dualparcel"
ENTRY = "./cmd/probe"
MAX_BYTES = 128*1024*1024


def require(ok, detail):
    if not ok:
        raise RuntimeError(detail)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def relative(name):
    require(type(name) is str and name and not any(x in name for x in ("\\", "\r", "\n", "\0", ":")),
            "different canonical fixture relative name")
    p=PurePosixPath(name)
    require(not p.is_absolute() and p.as_posix()==name and all(x not in ("",".","..") for x in p.parts),
            "different exact fixture path")
    return Path(*p.parts)


def raw(path):
    path=Path(path)
    require(path.is_absolute() and path.resolve(strict=True)==path
            and stat.S_ISREG(path.lstat().st_mode) and path.stat().st_size<=MAX_BYTES,
            "different canonical regular bounded fixture member: "+str(path))
    data=path.read_bytes()
    require(len(data)<=MAX_BYTES,"oversized fixture member")
    return data


def checked_json(data):
    def pairs(values):
        out={}
        for key,val in values:
            require(key not in out,"duplicate JSON fixture key")
            out[key]=val
        return out
    val=json.loads(data,object_pairs_hook=pairs)
    require(type(val) is dict,"different JSON fixture object")
    return val


def regular_pin(repository,row):
    data=raw(repository/relative(row["path"]))
    require(len(data)==row["bytes"] and sha(data)==row["sha256"],"different pinned input "+row["path"])
    return data


def inventory(root):
    require(root.is_absolute() and root.resolve(strict=True)==root and root.is_dir(),
            "different canonical physical inventory directory")
    files={};directories=[]
    def walk_error(error):
        raise error
    for directory,dirs,names in os.walk(root,topdown=True,followlinks=False,onerror=walk_error):
        dirs.sort();names.sort()
        for name in dirs:
            path=Path(directory)/name
            require(not path.is_symlink() and stat.S_ISDIR(path.lstat().st_mode),
                    "different physical fixture directory")
            directories.append(path.relative_to(root).as_posix())
        for name in names:
            path=Path(directory)/name
            data=raw(path)
            files[path.relative_to(root).as_posix()]={"bytes":len(data),"sha256":sha(data)}
    return {"directories":sorted(directories),"files":files}


def fixture_input(repository):
    data=regular_pin(repository,INPUT)
    receipt=checked_json(data)
    require(receipt["schema"]=="rustygopher-neutral-dual-local-resource-exact-authored-input-v1"
            and receipt["directories"]==CASE_DIRS and receipt["files"]==DATA
            and receipt["analytic_original_go_baseline"]==EXPECT["baseline"]
            and receipt["analytic_parser_only_revision"]==EXPECT["revised"],
            "different exact prospective authored neutral process data")
    for name,row in DATA.items():
        value=bytes.fromhex(row["hex"])
        require(len(value)==row["bytes"] and sha(value)==row["sha256"],"invalid original authored fixture bytes")
    return receipt


def ensure_fresh(repository,path):
    require(path.is_absolute() and path.parent.resolve(strict=True)==path.parent
            and not os.path.lexists(path) and not path.is_relative_to(repository),
            "fixture work root must be fresh and separate from repository")


def stage_source(repository,destination,variant,manifest_name):
    """Exact fresh source module and user-owned hand assets. No Go run."""
    require(variant in MANIFESTS,"different ordinary source variant")
    name=relative(manifest_name)
    require(len(name.parts)==1 and name.suffix==".json" and manifest_name not in SOURCE,
            "different standalone root input manifest path")
    ensure_fresh(repository,destination)
    expected={}
    destination.mkdir()
    for rel,row in SOURCE.items():
        spec=REVISED_CATALOG if variant=="revised" and rel=="catalog/inventory.go" else row
        value=regular_pin(repository,spec)
        target=destination/relative(rel)
        target.parent.mkdir(parents=True,exist_ok=True)
        target.write_bytes(value)
        expected[rel]={"bytes":len(value),"sha256":sha(value)}
    for rel,row in HAND.items():
        value=regular_pin(repository,row)
        target=destination/relative(rel)
        target.parent.mkdir(parents=True,exist_ok=True)
        target.write_bytes(value)
        expected[rel]={"bytes":len(value),"sha256":sha(value)}
    manifest=regular_pin(repository,MANIFESTS[variant])
    parsed=checked_json(manifest)
    require(parsed["schema"]=="go2rust-manual-local-resources/v1"
            and [r["id"] for r in parsed["resources"]]==["reader","inventory"],
            "different explicit original ordinary resource roster")
    expected_hands={}
    for resource in parsed["resources"]:
        spec=resource["source"]
        if resource["id"]=="reader":
            require(resource["owned_types"]==[],"different reader private owned source type roster")
        else:
            owner_types=[{"type":"parcel","go_file":"catalog/inventory.go",
                          "go_sha256":expected["catalog/inventory.go"]["sha256"],
                          "type_sha256":"e700af0189727a9ebe08892baa53142f26ac5fd68ad78e8fddc33d0d1e107ffd"}]
            parcel=raw(destination/"catalog/inventory.go")[200:291]
            require(resource["owned_types"]==owner_types and parcel.startswith(b"parcel struct {")
                    and sha(parcel)==owner_types[0]["type_sha256"],
                    "different exact original private parcel TypeSpec source pin")
        require(spec["go_file"] in expected and spec["go_sha256"]==expected[spec["go_file"]]["sha256"],
                "different exact original resource source file")
        for op in spec["operations"]:
            name=op["rust_file"]
            require(name in HAND and name not in expected_hands and op["rust_sha256"]==HAND[name]["sha256"],
                    "different immutable exact user hand source row")
            expected_hands[name]=op["rust_sha256"]
    require(set(expected_hands)==set(HAND),"omitted authored hand operation")
    (destination/relative(manifest_name)).write_bytes(manifest)
    expected[manifest_name]={"bytes":len(manifest),"sha256":sha(manifest)}
    dirs=sorted({str(p) for name in expected for p in relative(name).parents if p!=Path(".")})
    snapshot=inventory(destination)
    require(snapshot=={"directories":dirs,"files":expected},"different complete staged source/hand/manifest")
    return {"manifest_path":manifest_name,"manifest":parsed,"source_snapshot":snapshot}


def stage_process_input(repository,destination):
    """Fresh exact readonly process cwd; no compiler or workload run."""
    fixture_input(repository)
    ensure_fresh(repository,destination)
    destination.mkdir()
    for name in CASE_DIRS:
        (destination/relative(name)).mkdir()
    for name,row in DATA.items():
        target=destination/relative(name)
        target.write_bytes(bytes.fromhex(row["hex"]))
        target.chmod(0o444)
    for name in CASE_DIRS:
        (destination/relative(name)).chmod(0o555)
    destination.chmod(0o555)
    return verify_process_input(repository,destination)


def verify_process_input(repository,destination):
    fixture_input(repository)
    expected={"directories":CASE_DIRS,"files":{name:{"bytes":row["bytes"],"sha256":row["sha256"]}
                for name,row in DATA.items()}}
    result=inventory(destination)
    require(result==expected,"different complete actual neutral readonly input or unexpected file")
    for name in DATA:
        require((destination/relative(name)).stat().st_mode & 0o222 == 0,
                "actual neutral input file is writable")
    for name in ["",*CASE_DIRS]:
        path=destination/relative(name) if name else destination
        require(path.stat().st_mode & 0o222 == 0,"actual neutral cwd is writable")
    return result


def verify_transcript(proof,variant,labels=("native-run","debug-run","release-run")):
    """Independent actual captured files; no process launch or inferred status."""
    require(variant in EXPECT and len(set(labels))==len(labels)==3,
            "different actual measurement label set")
    expected=EXPECT[variant]
    want=expected["stderr"].encode("ascii")
    require(expected["exit"]==0 and expected["stdout"]=="" and sha(want)==expected["stderr_sha256"],
            "different frozen source-derived visible neutral oracle")
    result={}
    for label in labels:
        require(relative(label).parent==Path("."),"different actual process log label")
        status=raw(proof/(label+".status"))
        stdout=raw(proof/(label+".stdout"))
        stderr=raw(proof/(label+".stderr"))
        require(status==b"0\n" and stdout==b"" and stderr==want,
                label+": actual original neutral dual resource result differs")
        result[label]={"exit":0,"stdout_sha256":sha(stdout),"stderr_sha256":sha(stderr),"stderr_bytes":len(stderr)}
    return result


def recheck_original(repository):
    """Rejoin every original source/hand/template/descriptor byte."""
    src_root=repository/"testdata/typed_ir/dual_local_resource_neutral/consumer"
    hand_root=repository/"testdata/typed_ir/dual_local_resource_neutral/hand"
    source_rows={name:{"bytes":row["bytes"],"sha256":row["sha256"]} for name,row in SOURCE.items()}
    source_dirs=sorted({str(p) for name in source_rows for p in relative(name).parents if p!=Path(".")})
    hand_rows={relative(name).name:{"bytes":row["bytes"],"sha256":row["sha256"]} for name,row in HAND.items()}
    require(inventory(src_root)=={"directories":source_dirs,"files":source_rows}
            and inventory(hand_root)=={"directories":[],"files":hand_rows},
            "different complete immutable original source or hand fixture census")
    for row in SOURCE.values():
        regular_pin(repository,row)
    regular_pin(repository,REVISED_CATALOG)
    for row in HAND.values():
        regular_pin(repository,row)
    for row in MANIFESTS.values():
        regular_pin(repository,row)
    fixture_input(repository)
