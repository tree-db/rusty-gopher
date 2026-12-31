#!/usr/bin/env python3
"""Private pure retained/fresh source assembly of original grouped parser.
No compiler/native/Rust/Cargo/network invocation. A reviewed outer caller
must establish the actual independent native/input/source/oracle gates.
"""
import json,re,sys
from pathlib import Path
FINALIZER_DIR="testdata/typed_ir/treedb_readonly_generated_finalizer"
FINALIZER_ASSEMBLER_SHA="be3046223651edb5d7944fc0c4f443b73d10190872e21161da7cc4b81eeb10a8"
PACKAGE="treedb-readonly-generated-grouped-parser"
BINDING_SHA="99b380ac54d020596007e18fe1bacf5a8456e0ac5e9b60d8525c50ce8e9fc3a4"
BINDER_SHA="6ae8307ca9f9f531d8bf4a500b22aa0ef7b4a1d7cbc17bdaf8d093ec3c536a50"
SYMBOLIC_HOST_SHA="de1604038bee02db56e813607ac4c1fee037424fcd2564a7e315affb5b1eae2b"
SYMBOLIC_DRIVER_SHA="f367f460a6bf1d1fee2433f241b3b21581c215b48f0a76e7244aba9c893bb10a"
TOKEN=re.compile(rb"\b(?:Record_[0-9]+|s_[0-9]+_g_[A-Za-z0-9_]*|ir_pkg_[0-9]+_g_[A-Za-z0-9_]*)\b")
def req(ok,why):
    if not ok:raise ValueError(why)
def raw(p):
    import stat
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"nonphysical input")
    return p.read_bytes()
def sha(b):
    import hashlib
    return hashlib.sha256(b).hexdigest()
def checked(p,want):
    b=raw(p);req(len(want)==64 and sha(b)==want,"different exact assembly input");return b
def load(p,want,name):
    import importlib.util
    checked(p,want);sys.dont_write_bytecode=True
    spec=importlib.util.spec_from_file_location(name,p)
    req(spec and spec.loader,"missing exact helper");mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
    checked(p,want);return mod
def replace(b,a,c,n):
    req(n>0 and b.count(a)==n,"different exact transformation anchor count")
    return b.replace(a,c)
def symbolic(b,plan,host):
    req(len(b)==plan["base_derived_finalizer_bytes" if host else "old_bytes"] and sha(b)==plan["base_derived_finalizer_sha" if host else "old_sha"],"different exact previous finalizer adapter")
    ops=plan["changes" if host else "operations"];out=b
    for row in ops:
        a,c=row["old"].encode(),row["new"].encode()
        if host:
            req(len(a)==row["old_bytes"] and len(c)==row["new_bytes"] and sha(a)==row["old_sha"] and sha(c)==row["new_sha"],"different exact reviewed grouped seam bytes")
        out=replace(out,a,c,1)
    inv=out
    for row in reversed(ops):inv=replace(inv,row["new"].encode(),row["old"].encode(),1)
    req(inv==b and len(out)==plan["new_symbolic_bytes" if host else "new_bytes"] and sha(out)==plan["new_symbolic_sha" if host else "new_sha"],"symbolic grouped transform inverse")
    return out
def bind_host(b,row,actual,actual_startup):
    req(len(b)==row["symbolic_bytes"] and sha(b)==row["symbolic_sha"],"different prior symbolic reader")
    d=b
    for e in row["pre_startup_operations"]:d=replace(d,e["old"].encode(),e["new"].encode(),1)
    mapping={k.encode():v.encode() for k,v in row["actual_token_mapping"].items()}
    counts={}
    for k,v in mapping.items():
        if k.startswith(b"s_"):
            suffix=k.split(b"_g_",1)[1].decode()
            req(actual[suffix]["export"].endswith("::"+v.decode()),"different actual selected function binding")
    def sub(m):
        k=m.group();req(k in mapping,"unreviewed old ABI host identifier")
        counts[k.decode()]=counts.get(k.decode(),0)+1
        return mapping[k]
    forward=TOKEN.sub(sub,d)
    inverse={v:k for k,v in mapping.items()}
    req(len(inverse)==len(mapping) and counts==row["token_counts"] and TOKEN.sub(lambda m:inverse[m.group()],forward)==d,"complete actual host token inverse")
    out=forward
    for e in row["post_operations"]:
        a,c,n=e["old"],e["new"],e["count"]
        if a=="__GROUPED_PKG__":req(actual["QualificationParseGroupedFrame"]["export"].split("::")[1]==c,"different actual grouped package")
        elif a=="__GROUPED_PARSE__":req(actual["QualificationParseGroupedFrame"]["export"].endswith("::"+c),"different actual parser")
        elif a=="__GROUPED_TAG__":req(actual["QualificationGroupedErrorKind"]["export"].endswith("::"+c),"different actual typed error discriminator")
        elif a=="        __ACTUAL_UNION_STARTUP__":req(c=="\n".join("        "+s for s in actual_startup[:-1]),"different actual complete test startup")
        else:raise ValueError("unreviewed host placeholder")
        out=replace(out,a.encode(),c.encode(),n)
    inv=out
    for e in reversed(row["post_operations"]):inv=replace(inv,e["new"].encode(),e["old"].encode(),e["count"])
    req(inv==forward,"post binding inverse")
    inv=TOKEN.sub(lambda m:inverse[m.group()],inv)
    for e in reversed(row["pre_startup_operations"]):inv=replace(inv,e["new"].encode(),e["old"].encode(),1)
    req(inv==b and len(out)==row["derived_bytes"] and sha(out)==row["derived_sha"] and not re.search(rb"__[A-Z_]+__",out),"exact full host binding inverse")
    return out
def assemble(repo,source,generated,out,receipt,fresh_source_receipt,inputs):
    # Complete actual native proof and current protected/source/compiler
    # input custody is checked by the reviewed outer orchestration first.
    paths=(repo,source,generated,out,receipt,*inputs.values())
    req(all(x.is_absolute() for x in paths) and len(set(paths))==len(paths) and all(x not in y.parents for x in (repo,source,generated,out,receipt) for y in (repo,source,generated,out,receipt) if x!=y),"distinct private roots")
    fdir=repo/FINALIZER_DIR
    finalizer=load(fdir/"assemble-finalizer.py",FINALIZER_ASSEMBLER_SHA,"protected_finalizer_assembly")
    a19=finalizer.load(repo/finalizer.A19,finalizer.A19_SHA,"protected_combined_scan_assembly")
    old,base=a19.load_prior(repo)
    binder=load(inputs["binder"],BINDER_SHA,"grouped_actual_fresh_abi")
    sc,before,observed=binder.bind(source,generated,fresh_source_receipt,inputs["abi_pins"])
    actual=observed["actual_physical_symbols"]
    plan=json.loads(checked(inputs["host_rebind"],BINDING_SHA))
    req(plan["schema"]=="M_GROUPED_PARSER_ACTUAL_RETAINED_UNION_HOST_REBIND_V1" and [v.strip() for v in observed["actual_outer_calls"]]==plan["actual_startup"],"different actual full union startup")
    row_by_name={r["name"]:r for r in plan["rows"]}
    oldplan=json.loads(finalizer.checked(fdir/"a19-host-rebind.json",finalizer.REBIND_SHA))
    oldmap={k.encode():v.encode() for k,v in oldplan["old_to_actual_tokens"].items()}
    host={}
    for row in oldplan["file_rows"]:
        name=row["name"];data=base.checked(repo,a19.DIR+"/"+name,a19.HOST_PINS[name])
        host[name]=finalizer.rebind(data,row,oldmap)
    host["reader_driver.rs"]=finalizer.literal_transform(host["reader_driver.rs"],json.loads(finalizer.checked(fdir/"driver-transform.json",finalizer.DRIVER_TRANSFORM_SHA)),False)
    assets={k:base.checked(repo,k,v) for k,v in base.ASSETS.items()}
    host["vlog_read.rs"]=finalizer.literal_transform(assets["testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"],json.loads(finalizer.checked(fdir/"host-transform.json",finalizer.HOST_TRANSFORM_SHA)),True)
    req(set(host)==set(row_by_name),"different full prior adapter roster")
    for name,b in host.items():
        row=row_by_name[name];req(len(b)==row["prior_bytes"] and sha(b)==row["prior_sha"],"different actual exact prior finalizer host")
    host["vlog_read.rs"]=symbolic(host["vlog_read.rs"],json.loads(checked(inputs["grouped_host_transform"],SYMBOLIC_HOST_SHA)),True)
    host["reader_driver.rs"]=symbolic(host["reader_driver.rs"],json.loads(checked(inputs["grouped_driver_transform"],SYMBOLIC_DRIVER_SHA)),False)
    host={"src/"+name:bind_host(b,row_by_name[name],actual,plan["actual_startup"]) for name,b in host.items()}
    host["src/go_native_local_inventory.rs"]=assets["internal/compiler/runtime/go_native_local_inventory.rs"]+assets["internal/compiler/runtime/go_native_local_inventory_read.rs"]
    host["src/codec.rs"]=assets["testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs"]
    host["src/root_v1.rs"]=assets["testdata/typed_ir/treedb_readonly_public_bounded/root_v1.rs"]
    req(len(host)==11 and not set(host)&set(before),"would overwrite actual emitted original code")
    root=raw(generated/"src/main.rs")
    composed,init=base.outer_main(generated,root,{"entry":actual["main"]["export"].encode()})
    req(init==("\n".join(observed["actual_outer_calls"][:-1])+"\n").encode(),"different actual preserved startup order")
    mods=b"mod generated_keyflags;\nmod reader_driver;\n"
    augmented=b"mod generated_keyflags;\nmod generated_root;\nmod generated_combined;\nmod reader_driver;\n"
    prior=composed;composed=replace(prior,mods,augmented,1);req(replace(composed,augmented,mods,1)==prior,"outer mod inverse")
    req(sha(raw(generated/"src/go_memory.rs"))==base.ASSETS["internal/compiler/runtime/go_memory.rs"],"different actual memory carrier")
    cargo=(f'[package]\nname = "{PACKAGE}"\nversion = "0.1.0"\nedition = "2021"\npublish = false\n\n'
      '[dependencies]\nminlz = { package = "minio-minlz", version = "=1.3.0", path = "../minlz/crates/minlz" }\n'
      'zstd = "=0.13.3"\nserde_json = "=1.0.145"\nsha2 = "=0.10.9"\n').encode()
    old_lock=base.checked(repo,base.LOCK_PATH,base.LOCK_SHA)
    a=('name = "'+base.OLD_PACKAGE+'"\n').encode();b=('name = "'+PACKAGE+'"\n').encode()
    lock=replace(old_lock,a,b,1);req(replace(lock,b,a,1)==old_lock,"locked dependency inverse")
    base.fresh(out)
    for k,p in before.items():
        data=raw(generated/k);req(len(data)==p["bytes"] and sha(data)==p["sha256"],"different actual emitted byte")
        if k=="src/main.rs":data=composed
        elif k=="Cargo.toml":data=cargo
        elif k=="Cargo.lock":data=lock
        base.write(out/k,data)
    for k,data in host.items():base.write(out/k,data)
    assembled=binder.census(out);kept=set(before)-{"src/main.rs","Cargo.toml","Cargo.lock"}
    req(len(assembled)==63 and sum(k.endswith(".rs") for k in assembled)==55 and len(kept)==49 and set(assembled)==set(before)|set(host) and all(binder.shape(assembled[k])==binder.shape(before[k]) for k in kept) and binder.census(source)==sc and binder.census(generated)==before,"complete source/generated/assembly inverse")
    base.write(receipt,(json.dumps({"schema":"private-grouped-parser-extended-readonly-assembly/v1","runtime_qualified":False,"source":sc,"generated_original":before,"assembled":assembled,"retained_generated_count":len(kept),"actual_physical_symbols":actual,"startup":init.decode(),"host_assets":{k:base.pin(v) for k,v in host.items()},"locked_dependency_union_before":base.pin(old_lock),"locked_dependency_union_after":base.pin(lock),"source_and_generated_inverse":True},sort_keys=True)+"\n").encode())
