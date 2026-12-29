"""Use a local immutable Go by Example checkout; no cloning or network access."""
import argparse, hashlib, json, os, re, shutil, subprocess, sys, tempfile
from collections import Counter
from pathlib import Path, PurePosixPath
HERE = Path(__file__).resolve().parent
P = json.loads((HERE / "provenance.json").read_text())
p = argparse.ArgumentParser(description=__doc__)
p.add_argument("upstream", type=Path, help="local Go by Example Git checkout")
p.add_argument("compiler", type=Path, help="existing go2rust executable")
p.add_argument("output", type=Path, help="new scratch directory only")
p.add_argument("--batch", metavar="ID,ID|all", help="replay checked-in pure exact-transcript commands")
p.add_argument("--profile", choices=("default","heap"), default="default")
p.add_argument("--shard", default="1/1", metavar="I/N", help="divide sorted batch cases into stable one-based shards")
p.add_argument("--expect-compiler-sha", help="require this already-qualified executable digest")
p.add_argument("--compiler-commit", help="confirmed compiler checkout commit")
p.add_argument("--build-sha256", help="digest of the current Extended build receipt")
p.add_argument("--compiler-tree", help="confirmed compiler checkout tree")
p.add_argument("--retain-generated", action="store_true", help="preserve full emitted Rust for batch admissions")
p.add_argument("--pinned-snapshot", action="store_true",
    help="batch only: first input is a pre-materialized 85-lesson indexed snapshot, not a Git checkout")
p.add_argument("--batch-plan", action="store_true", help="inspect selection only; do not invoke Go, Rust or a lesson")
a = p.parse_args()
if not __debug__:
    p.error("run without optimization: replay checks require Python assertions")
if not a.batch and (a.profile != "default" or a.shard != "1/1" or
                    a.retain_generated or a.batch_plan or a.pinned_snapshot):
    p.error("batch options require --batch")
compiler_checkout = {}
if a.compiler_commit is not None or a.compiler_tree is not None:
    if not all(re.fullmatch(r"[0-9a-f]{40}", x or "") for x in (a.compiler_commit, a.compiler_tree)):
        p.error("compiler commit and tree require two full Git object IDs")
    compiler_checkout = {"compiler_commit":a.compiler_commit,"compiler_tree":a.compiler_tree}
if a.build_sha256 is not None:
    compiler_checkout["build_sha256"] = a.build_sha256
if a.batch:
    safe = [tuple(line.split()) for line in (HERE / "batch-safe-run.txt").read_text().splitlines()
            if line.strip() and not line.lstrip().startswith("#")]
    assert len(safe) == len(set(safe))
    allowed = {slug for profile,slug in safe if profile == a.profile}
    picked = sorted(allowed if a.batch == "all" else set(a.batch.split(",")))
    if not picked or set(picked)-allowed:
        p.error(f"not in the checked-in pure allowlist ({a.profile}): {sorted(set(picked)-allowed)}")
    try:
        i,n=map(int,a.shard.split("/"))
        assert 1<=i<=n<=len(picked)
    except (AssertionError,ValueError):
        p.error("shard must be one-based I/N; N cannot exceed the selected case count")
    picked = picked[i-1::n]
    if a.batch_plan:
        print(json.dumps({"profile":a.profile, "shard":a.shard, "cases":picked},sort_keys=True))
        sys.exit(0)
    if not a.expect_compiler_sha or not re.fullmatch(r"[0-9a-f]{64}",a.expect_compiler_sha):
        p.error("batch replay requires --expect-compiler-sha with the qualified executable SHA-256")
repo = a.upstream.resolve(strict=True)
cli = a.compiler.resolve(strict=True)
out = a.output.absolute()
if out.exists() or out.is_symlink():
    p.error("output already exists")
def replay_environment(environment):
    # The private copied audit may select only the actual checkout-owned
    # approved Cargo graph implementation. No environment override or
    # cache acquisition occurs here; the audit checks an explicit cache
    # only when a generated dependency-bearing project reaches it.
    module = HERE.parents[1]/"tooling/ci/approved_cargo_graphs.py"
    if not module.is_file() or module.resolve(strict=True)!=module:
        raise ValueError("canonical checkout-owned approved Cargo graph module unavailable")
    env=dict(environment)
    supplied=env.get("RG_GBE_APPROVED_CARGO_MODULE")
    if supplied is not None and supplied!=str(module):
        raise ValueError("different ambient approved Cargo graph module")
    env["RG_GBE_APPROVED_CARGO_MODULE"]=str(module)
    return env


def git(*args):
    return subprocess.check_output(["git","--no-replace-objects","-C",str(repo),*args],env={**os.environ,"GIT_NO_LAZY_FETCH":"1"})
s = P["input"]["commit"]
rows = json.loads((HERE/"source-index.json").read_text())
aux = json.loads((HERE/"auxiliary-index.json").read_text())
if a.pinned_snapshot:
    go_files = {f.relative_to(repo).as_posix() for f in (repo/"examples").rglob("*.go") if f.is_file()}
else:
    assert git("rev-parse",s+"^{commit}").decode().strip() == s
    assert git("rev-parse",s+"^{tree}").decode().strip() == P["input"]["tree"]
    go_files = {
        f for f in git("ls-tree","-r","--name-only",s,"--","examples").decode().splitlines()
        if f.endswith(".go")
    }
assert go_files == {row["path"] for row in rows} and len(rows) == 85
if a.batch:
    from_index = {PurePosixPath(row["path"]).parent.name:row for row in rows}
    assert set(picked) <= from_index.keys()
    primary_paths = [from_index[slug] for slug in picked]
    assert all(not row["path"].endswith("_test.go") for row in primary_paths)
    # An auxiliary file belongs only to a selected lesson's package.
    # Repository-wide files (for example go.mod) are not runtime inputs.
    selected_inputs = {}
    for slug in picked:
        primary = from_index[slug]
        package = PurePosixPath(primary["path"]).parent
        selected_inputs[slug] = [primary] + [
            row for row in aux if package in PurePosixPath(row["path"]).parents
        ]
    paths = [row for slug in picked for row in selected_inputs[slug]]
    assert len(paths) == len({row["path"] for row in paths})
else:
    paths = rows + aux
payload = {}
for row in paths:
    name = row["path"]
    f = PurePosixPath(name)
    assert not f.is_absolute() and ".." not in f.parts and f.as_posix() == name
    if a.pinned_snapshot:
        path = repo/f
        assert path.resolve(strict=True) == path, name
        blob = path.read_bytes()
    else:
        blob = git("show",s+":"+name)
    oid = hashlib.sha1(b"blob "+str(len(blob)).encode()+b"\0"+blob).hexdigest()
    assert len(blob) == row["size"] and oid == row["sha"], name
    payload[name] = blob
if not a.batch:
    assert len(payload["examples.txt"].decode().splitlines()) == 85
assert subprocess.check_output(["go","version"],text=True,env={**os.environ,"GOENV":"off","GOTOOLCHAIN":"local","GOPROXY":"off","GOSUMDB":"off"}).strip() == P["go"]
assert subprocess.check_output(["rustc","--version"],text=True,env={**os.environ,"RUSTUP_AUTO_INSTALL":"0"}).split()[1] == P["rust"]
actual = hashlib.sha256(cli.read_bytes()).hexdigest()
if a.expect_compiler_sha is not None and actual != a.expect_compiler_sha:
    p.error("qualified compiler SHA-256 does not match executable")
def setup_tools(directory):
    p = directory/"native-tools"
    p.mkdir()
    for tool in ("cc","gcc","as","ar","ld"):
        have = shutil.which(tool)
        if have:
            (p/tool).symlink_to(Path(have).resolve())
def materialize(directory, files):
    for name,blob in files.items():
        f = directory/"upstream"/name
        f.parent.mkdir(parents=True,exist_ok=True)
        f.write_bytes(blob)
    for name in ("audit.py","source-index.json","auxiliary-index.json","safe-run.txt"):
        shutil.copyfile(HERE/name,directory/name)
    setup_tools(directory)
def read_one(path, stage, slug):
    records=list(map(json.loads,path.read_text().splitlines()))
    if len(records)!=1 or records[0].get("id")!=slug:
        raise ValueError(f"{slug}: expected one {stage} record")
    return records[0]
def batch():
    go_env={**os.environ,"GOENV":"off","GOTOOLCHAIN":"local","GOPROXY":"off","GOSUMDB":"off","GOFLAGS":""}
    binary_version=subprocess.check_output(["go","version","-m",cli],text=True,env=go_env)
    if binary_version.splitlines()[0].split()[-1]!="go1.26.3":
        p.error("qualified compiler was not built with go1.26.3")
    rust_host=subprocess.check_output(["rustc","-vV"],text=True,
        env={**os.environ,"RUSTUP_AUTO_INSTALL":"0"}).strip()
    if "host: x86_64-unknown-linux-gnu" not in rust_host.splitlines():
        p.error("batch verification requires native Rust x86_64 Linux GNU")
    if shutil.disk_usage(out.parent).free<96*1024**2:
        p.error("need ≥96 MiB free on the output filesystem before starting")
    env=replay_environment({k:v for k,v in os.environ.items() if k!="GOCACHEPROG"})
    out.mkdir()
    if bridge:=env.pop("RG_GBE_BATCH_GOCACHEPROG",None):
        env["GOCACHEPROG"]=bridge
    outcomes=[]
    for slug in picked:
        receipt={"id":slug,"profile":a.profile,"compiler_sha256":actual,**compiler_checkout}
        if shutil.disk_usage(out).free<96*1024**2:
            receipt.update(status="scratch-floor",stage="before-case")
        else:
            with tempfile.TemporaryDirectory(prefix=".case-",dir=out) as tmp:
                case=Path(tmp)
                primary, *assets = selected_inputs[slug]
                case_inputs = {row["path"]: payload[row["path"]] for row in [primary, *assets]}
                materialize(case, case_inputs)
                if assets:
                    receipt["auxiliary_inputs"] = [
                        {"path": row["path"], "git_blob": row["sha"], "bytes": row["size"],
                         "sha256": hashlib.sha256(case_inputs[row["path"]]).hexdigest()}
                        for row in assets
                    ]
                (case/"batch-isolated-case").touch()
                shutil.copyfile(HERE/"batch-safe-run.txt",case/"batch-safe-run.txt")
                suite=case/f"batch-{a.profile}"
                args=[str(cli),"batch","--profile",a.profile,"--only",slug,"--batch-native"]
                try:
                    receipt["admission"]=read_one(subprocess_run(case,"admit",args,env,
                                                                 suite/"admission.jsonl"),"admit",slug)
                    if receipt["admission"]["status"]=="admitted":
                        receipt["native"]=read_one(subprocess_run(case,"verify",args,env,
                                                                  suite/"native.jsonl"),"verify",slug)
                        receipt["status"]=receipt["native"]["status"]
                    else:
                        receipt["status"]=receipt["admission"]["status"]
                except (OSError,ValueError,subprocess.CalledProcessError) as exc:
                    receipt.update(status="harness-failure",diagnostic=str(exc))
                files=[f for f in (suite/"scratch").glob("*") if f.suffix in (".stdout",".stderr")]
                if files:
                    dest=out/"transcripts"/slug
                    dest.mkdir(parents=True)
                    for f in files:
                        shutil.copyfile(f,dest/f.name)
                if a.retain_generated and receipt.get("admission",{}).get("status")=="admitted":
                    shutil.copytree(suite/"generated"/slug,out/"generated"/slug)
        print(slug,receipt["status"],flush=True)
        outcomes.append(receipt)
        with (out/"results.jsonl").open("a") as f:
            f.write(json.dumps(receipt,sort_keys=True)+"\n")
    unchanged = hashlib.sha256(cli.read_bytes()).hexdigest()==actual
    summary={"schema":"rusty-gopher-gbe-pure-batch-v1","upstream_commit":s,
             "upstream_tree":P["input"]["tree"],
             "source_receipt":"indexed-blobs" if a.pinned_snapshot else "git-commit-and-indexed-blobs",
             "compiler_sha256":actual,"compiler_unchanged":unchanged,**compiler_checkout,
             "results_sha256":hashlib.sha256((out/"results.jsonl").read_bytes()).hexdigest(),
             "go":P["go"],"rust":rust_host,"profile":a.profile,"shard":a.shard,
             "selected":picked,"counts":dict(Counter(row["status"] for row in outcomes))}
    (out/"summary.json").write_text(json.dumps(summary,sort_keys=True,indent=2)+"\n")
    return unchanged and all(row["status"]=="verified" for row in outcomes)
def subprocess_run(case, stage, args, env, report):
    subprocess.run([sys.executable,"-I",str(case/"audit.py"),stage,*args],check=True,env=env)
    return report
if a.batch:
    sys.exit(0 if batch() else 1)

if actual != P["compiler"]["binary_sha256"]:
    print("Different compiler executable digest; this is a new run, not the archived binary.",file=sys.stderr)
env=replay_environment(os.environ)
out.mkdir()
materialize(out,payload)
suite = out/"replay-default"
ledgers = {}
for mode in ("admit","verify"):
    if hashlib.sha256(cli.read_bytes()).hexdigest() != actual:
        p.error("qualified compiler changed before census stage")
    subprocess.run([sys.executable,"-I",str(out/"audit.py"),mode,str(cli),"replay"],check=True,env=env)
    if hashlib.sha256(cli.read_bytes()).hexdigest() != actual:
        p.error("qualified compiler changed during census stage")
    name = "admission.jsonl" if mode == "admit" else "native.jsonl"
    ledgers[name] = hashlib.sha256((suite/name).read_bytes()).hexdigest()
    for saved, digest in ledgers.items():
        if hashlib.sha256((suite/saved).read_bytes()).hexdigest() != digest:
            p.error("census ledger changed between stages")
receipt = {"schema":"rusty-gopher-gbe-census-v1", "compiler_sha256":actual, **compiler_checkout,
           "upstream_commit":s, "upstream_tree":P["input"]["tree"], "ledgers":ledgers}
(suite/"census.json").write_text(json.dumps(receipt,sort_keys=True)+"\n")
