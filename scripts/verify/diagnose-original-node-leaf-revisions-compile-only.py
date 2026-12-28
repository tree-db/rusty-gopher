#!/usr/bin/env python3
"""Compile-only diagnosis of the exact prior public generated leaf chain.
No database/fixture acquisition, native Go, Rust execution, private observations,
historical compiler replay, or application parity claim.
"""
import argparse,ast,hashlib,io,json,os,re,shutil,stat,subprocess,types,zipfile
from pathlib import Path,PurePosixPath
from collections import Counter
class ProbeError(ValueError):pass
def require(ok,reason):
    if not ok:raise ProbeError(reason)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return len(raw),sha(raw)
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()
def physical(path):
    require(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different physical regular input")
    return path.read_bytes()
def git(root,*args):
    result=subprocess.run(["git","--no-replace-objects","-C",str(root),*args],capture_output=True,timeout=120)
    require(result.returncode==0,"different exact Git source custody")
    return result.stdout.decode().strip()
def tracked(repo,name,want):
    raw=physical(repo/name)
    require(git(repo,"ls-files","--error-unmatch","--",name)==name and git(repo,"rev-parse","HEAD:"+name)==blob(raw)==want,
        "different exact public tracked source")
    return raw
def definitions(raw,namespace,functions,constants=()):
    tree=ast.parse(raw);rows={};wanted=set(functions)|set(constants)
    for row in tree.body:
        name=None
        if isinstance(row,ast.FunctionDef) and not row.decorator_list:name=row.name
        elif isinstance(row,ast.Assign) and len(row.targets)==1 and isinstance(row.targets[0],ast.Name):name=row.targets[0].id
        if name in wanted:
            require(name not in rows,"duplicate exact helper declaration");rows[name]=row
    require(set(rows)==wanted and all(isinstance(rows[n],ast.FunctionDef) for n in functions) and
        all(isinstance(rows[n],ast.Assign) for n in constants),"different exact selected helper declarations")
    # Constants are exact authenticated literal values, not computed
    # expressions or transitive file/loader access.
    for name in constants:ast.literal_eval(rows[name].value)
    selected=ast.Module(body=[rows[n] for n in constants]+[rows[n] for n in functions],type_ignores=[])
    exec(compile(selected,"<authenticated public selected definitions>","exec"),namespace)
def public_inputs(repo,original,rawflags,get16,archive):
    driver=tracked(repo,"scripts/verify/qualify-original-node-leaf-revisions-live.py","0312a5a9c075d9508c5b1af3e801876a2909f657")
    witness=tracked(repo,"scripts/verify/qualify-treedb-original-node-leaf-revisions-emitted.py","ab529e697eaaa50afeb9c00e3970ae58cad275e6")
    ns=dict(globals())
    definitions(driver,ns,("source_pin","read_zip","checked_source"),
        ("ORIGINAL","ORIGINAL_TREE","FIXTURE","SOURCE_ZIP","SOURCE_RESULT","SOURCE_DIAG","ROOT_PIN","TYPES_PIN","TRAIT_PIN","PINS_PIN","MEMORY_PIN","CALLABLE_PIN",
        "RAWFLAGS","RAWFLAGS_TREE","RAWFLAGS_DIR","RAWFLAGS_ROOT","RAWFLAGS_TRAIT","RAWFLAGS_RECEIPT","GET16","GET16_TREE","GET16_PATH","GET16_PIN","SYMBOL","RECORD","CUT"))
    # The exact old checked_source expects optional want on tracked().
    # Preserve the prior function definition instead of guessing a
    # changed tracked-source interface.
    definitions(driver,ns,("tracked",))
    wn=dict(ns);wn["need"]=require;wn["common"]=types.SimpleNamespace(git_blob=blob)
    def witness_path(path):
        require(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different exact public witness source")
        return path
    wn["physical"]=witness_path
    definitions(witness,wn,("exactly_source","exact_guarded_bool_ir","qualify_leaf_revisions_fragment"),("ORIGINAL","FILE_SHA","ORIGINAL_ID","CUT_ID"))
    ns["source_pin"](original,ns["ORIGINAL"],ns["ORIGINAL_TREE"])
    sources,root=ns["checked_source"](types.SimpleNamespace(witness=types.SimpleNamespace(**wn)),repo,original,archive,rawflags,get16)
    # Same exact existing Rust test driver, not a reconstructed wrapper.
    caller=tracked(repo,ns["FIXTURE"]+"rust_probe.rs","46b614ac9ce2c97453774fecc9e6df176d978842")
    require(caller.count(b"root::s_1_g_leafEntryRevisions::<Cuts>")==2 and caller.count(b"rawflags_root::s_1_g_rawFlags::<FlagsCuts>")==1 and
        caller.count(b"get16_root::s_1_g_getUint16At")==1,"different exact generated three-root caller sites")
    exact={**sources,"main.rs":caller}
    require(set(exact)=={"root.rs","go_memory_types.rs","go_root_cut_abi.rs","rawflags_root.rs","rawflags_cut_abi.rs","get16_root.rs","go_memory.rs","go_callable.rs","main.rs"},
        "different exact linked guarded method public source roster")
    return exact
def safe_diagnostic(stream,allowed):
    # Rustc is compiling public, authenticated sources only. Never echo
    # rendered diagnostics, source text, arbitrary paths or raw streams.
    for line in stream.splitlines():
        try:row=json.loads(line)
        except (ValueError,UnicodeDecodeError):continue
        if not isinstance(row,dict) or row.get("level")!="error":continue
        out={"level":"error","code":None,"message":"<noncanonical-or-overlong-public-diagnostic>","primary":None}
        code=row.get("code")
        if isinstance(code,dict) and isinstance(code.get("code"),str) and re.fullmatch(r"E[0-9]{4}",code["code"]):out["code"]=code["code"]
        message=row.get("message")
        if isinstance(message,str) and len(message)<=160 and re.fullmatch(r"[A-Za-z0-9_ ,:;<>=(){}&*+!?.|\[\]'^%\-\`\"]*",message):out["message"]=message
        for span in row.get("spans",[]):
            if not isinstance(span,dict) or span.get("is_primary") is not True:continue
            name=span.get("file_name")
            if isinstance(name,str) and Path(name).name in allowed and all(type(span.get(k)) is int and 1<=span[k]<=100000 for k in ("line_start","column_start")):
                out["primary"]={"source":Path(name).name,"line":span["line_start"],"column":span["column_start"]};break
        return out
    return {"level":"error","code":None,"message":"<no-canonical-public-diagnostic>","primary":None}
def census(root):
    rows={}
    for p in sorted(root.rglob("*")):
        require(not p.is_symlink(),"different public compile source census")
        if not p.is_dir():rows[p.relative_to(root).as_posix()]=pin(physical(p))
    return rows
def compile_only(private,exact,rustc,outcome):
    src=private/"rust-src";src.mkdir();build=private/"rust-build";build.mkdir()
    for name,raw in exact.items():
        with (src/name).open("xb") as f:f.write(raw)
    before=census(src);paths={src/name for name in exact}
    home=private/"rust-home";home.mkdir();tmp=private/"rust-tmp";tmp.mkdir();tools=private/"rust-tools";tools.mkdir()
    outcome["substage"]="tool-custody"
    tool_rows={}
    for name in ("rustc","cc","gcc","ar","as","ld","ranlib","strip","sh","uname"):
        chosen=str(rustc) if name=="rustc" else shutil.which(name)
        require(chosen,"different selected Rust linker tool")
        target=Path(chosen).resolve(strict=True);raw=physical(target);require(os.access(target,os.X_OK),"different executable Rust tool")
        (tools/name).symlink_to(target);tool_rows[name]={"path":str(target),"pin":pin(raw)}
    require(shutil.which("go",path=str(tools)) is None and shutil.which("cc",path=str(tools))==str(tools/"cc"),"different Go-free Rust path")
    require(tuple(tool_rows["rustc"]["pin"])==(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"),"different pinned Rust compiler")
    env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    outcome["substage"]="rustc-version"
    version=subprocess.run([str(rustc),"--version","--verbose"],cwd=src,env=env,stdin=subprocess.DEVNULL,capture_output=True,timeout=120)
    outcome["process_status"]=version.returncode
    require(version.returncode==0 and b"release: 1.93.1" in version.stdout and b"host: x86_64-unknown-linux-gnu" in version.stdout,"different exact Rust toolchain")
    for mode,level,debug in (("debug","0","yes"),("release","3","no")):
        # Same rustc command/inputs as the old run, except JSON diagnostic
        # display format, which does not change Rust semantics or linkage.
        outcome["substage"]="rust-"+mode+"-build"
        crate="original_node_leaf_revisions_"+mode;binary=build/crate;dep=build/(crate+".d")
        proc=subprocess.run([str(rustc),"--edition=2021","--crate-name="+crate,"-C","opt-level="+level,"-C","debug-assertions="+debug,
            "-C","panic=unwind","-C","linker="+str(tools/"cc"),"--out-dir",str(build),"--emit=link,dep-info","--error-format=json","main.rs"],
            cwd=src,env=env,stdin=subprocess.DEVNULL,capture_output=True,timeout=240)
        outcome["process_status"]=proc.returncode
        if proc.returncode!=0:
            outcome["public_compile_diagnostic"]=safe_diagnostic(proc.stderr,set(exact))
            raise ProbeError("actual public Rust compile failed")
        outcome["substage"]="rust-"+mode+"-dependency-custody"
        physical(binary);dr=physical(dep);rules={}
        for line in dr.decode().splitlines():
            lhs,sep,rhs=line.partition(": ")
            if sep and lhs in (str(binary),str(dep)):
                require(lhs not in rules,"duplicate actual Rust dep output rule");rules[lhs]=rhs.split(" ")
        require(set(rules)=={str(binary),str(dep)} and rules[str(binary)]==rules[str(dep)],"different actual exact Rust output dep rules")
        linked=[]
        for item in rules[str(binary)]:
            path=Path(item);path=Path(os.path.abspath(path if path.is_absolute() else src/path))
            require(path.resolve(strict=True)==path and path.is_file(),"different actual linked source");linked.append(path)
        require(len(linked)==len(set(linked))==9 and set(linked)==paths and census(src)==before,"different exact actual nine guarded leaf revision source assets")
        for name,row in tool_rows.items():
            require((tools/name).resolve(strict=True)==Path(row["path"]) and pin(physical(Path(row["path"])))==row["pin"],"different selected Rust tool")
        require(shutil.which("go",path=str(tools)) is None,"Go unexpectedly present after Rust compile")
        outcome["compiled_modes"].append(mode)
    outcome["substage"]="complete"
    return {name:pin(raw) for name,raw in exact.items()}
def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repo","original","rawflags","get16","source-proof","work","rustc"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    for path in (a.repo,a.original,a.rawflags,a.get16,a.source_proof,a.rustc):
        require(path.is_absolute() and path.resolve(strict=True)==path,"different physical public compile input")
    require(a.work.is_absolute() and a.work.parent.resolve(strict=True)==a.work.parent and not a.work.exists(),"different fresh compile-only work")
    os.umask(0o077);a.work.mkdir(mode=0o700);private=a.work/"private";private.mkdir(mode=0o700)
    outcome={"status":"failed","substage":"retained-public-source","process_status":None,"compiled_modes":[],"native_original_executed":False,
        "rust_application_executed":False,"database_acquired":False,"private_observations_acquired":False,"historical_compiler_replayed":False,
        "application_parity_authority":False}
    try:
        exact=public_inputs(a.repo,a.original,a.rawflags,a.get16,a.source_proof)
        outcome["substage"]="public-driver-roster"
        source_pins=compile_only(private,exact,a.rustc,outcome)
        outcome.update({"status":"PASS","linked_public_sources_per_mode":9,"source_pins":source_pins})
    except (ProbeError,ValueError,KeyError,OSError,subprocess.TimeoutExpired):
        raise ProbeError("actual public compile-only diagnostic failed at "+outcome["substage"]) from None
    finally:
        shutil.rmtree(private)
        outcome["private_work_removed"]=not private.exists()
        with (a.work/"RESULT.json").open("x") as f:json.dump(outcome,f,sort_keys=True,indent=2);f.write("\n")
        print("RG_ORIGINAL_NODE_LEAF_REVISIONS_COMPILE_ONLY "+json.dumps(outcome,sort_keys=True),flush=True)
if __name__=="__main__":main()
