#!/usr/bin/env python3
"""Pure isolated assembly draft for actual finalizer-extended union.
Requires independently authenticated native/source and exact ABI/body gate;
no native, compiler, Cargo, Rust, network or public artifact work.
"""
import hashlib,importlib.util,json,re,stat,sys
from pathlib import Path
A19="scripts/verify/qualify-treedb-readonly-generated-combined-scan.py"
A19_SHA="1ec15d10244fdb5e4ca314df72158cd0e9dc85658fd7d922cd2823542fba0ee3"
PACKAGE="treedb-readonly-generated-finalizer"
HOST_TRANSFORM_SHA="a09b1ab328427648a1abb3f6bed965bb81be8dc5364bbfdc9d6365bfdde754d1"
DRIVER_TRANSFORM_SHA="d479a638b3dfef2aaa9e5ab9d7bc13f4ba11312f1fc583dd47f8aa45863578bd"
REBIND_SHA="c8e5d61d0b6f771f778428d8ee1f80e6ea4147b1436ad17e872314b441dcda31"
BINDER_SHA="36f4916347ace2862ac4fac2516c0b21327490b97b7570b0d197f7157e71cc24"
RECORD_REJOIN_SHA="10efa270645525fcb9168206aa4c908fa3d43fb700c95a06b7fc320bce4fdc41"
BODY_GATE_SHA="ae77cd8cf1be169df36fa5cb5c0d41118299afbd6b33480deb817675f9bb7f75"
LEXICAL_GATE_SHA="d3f3e9d09a8f6442f6891eb1128bf84d499961c28ae9f9fd6f316e7ad6bdb5c7"
TOKEN=re.compile(rb"\b(?:Record_[0-9]+|s_[0-9]+_g_[A-Za-z0-9_]*)\b")
def req(x,why):
    if not x:raise ValueError(why)
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"nonphysical input")
    return p.read_bytes()
def sha(b):return hashlib.sha256(b).hexdigest()
def checked(p,want):
    b=raw(p);req(sha(b)==want,"different exact reviewed assembly input");return b
def load(p,want,name):
    checked(p,want);sys.dont_write_bytecode=True
    spec=importlib.util.spec_from_file_location(name,p)
    req(spec is not None and spec.loader is not None,"different exact reviewed assembly helper")
    mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
    checked(p,want);return mod
def once(b,a,c):
    req(b.count(a)==1,"different unique mechanical transformation anchor")
    return b.replace(a,c,1)
def literal_transform(b,plan,host):
    if host:
        req(len(b)==plan["base_bytes"] and sha(b)==plan["base_sha"],"different protected exact host finalizer preimage")
        changes=plan["changes"]
    else:
        req(len(b)==plan["old_bytes"] and sha(b)==plan["old_sha"],"different current exact driver preimage")
        changes=plan["operations"]
    d=b
    for row in changes:
        a=row["old"].encode();c=row["new"].encode()
        if host:req(len(a)==row["old_bytes"] and sha(a)==row["old_sha"] and len(c)==row["new_bytes"] and sha(c)==row["new_sha"],"different exact unique seam anchor")
        d=once(d,a,c)
    inv=d
    for row in reversed(changes):inv=once(inv,row["new"].encode(),row["old"].encode())
    req(inv==b,"host transformation inverse")
    req(len(d)==plan["derived_bytes" if host else "new_bytes"] and sha(d)==plan["derived_sha" if host else "new_sha"],"different reviewed exact derived host")
    return d
def rebind(b,row,mapping):
    req(len(b)==row["old_bytes"] and sha(b)==row["old_sha"],"different protected A19 exact host adapter")
    counts={}
    def sub(m):
        key=m.group();req(key in mapping,"unreviewed old host ABI identifier")
        k=key.decode();counts[k]=counts.get(k,0)+1
        return mapping[key]
    forward=TOKEN.sub(sub,b)
    req(counts==row["substitutions"] and len(set(mapping.values()))==len(mapping),"different actual reviewed host token mapping/count")
    inverse={v:k for k,v in mapping.items()}
    req(TOKEN.sub(lambda m:inverse[m.group()],forward)==b,"host ABI token inverse")
    d=forward
    if row["additional_actual_readonly_startup"]:
        a=b"        crate::ir_pkg_3_g_node::s_12_g_init_vars_3();"
        c=a+b"\n        crate::ir_pkg_5_g_readonly::s_13_g_init_vars_5();"
        d=once(d,a,c);req(once(d,c,a)==forward,"actual canonical test startup inverse")
    req(len(d)==row["derived_bytes"] and sha(d)==row["derived_sha"],"different actual reviewed host ABI derivation")
    return d
def records(generated,record_equality):
    current=raw(generated/"src/go_memory_types.rs")
    req(len(current)==record_equality["new_full_type"]["bytes"] and sha(current)==record_equality["new_full_type"]["sha256"],"different exact actual current type file")
    for row in record_equality["records"]:
        marker=f"pub struct Record_{row['new_id']} {{".encode()
        hits=re.findall(rb"(?m)^"+re.escape(marker)+rb"\n[^}]+^\}\n",current)
        req(len(hits)==1 and len(hits[0])==row["new_bytes"] and sha(hits[0])==row["new_sha"] and row["exact_nested_record_rename_only"],"different complete recursive actual type carrier")
def assemble(repo,source,generated,out,receipt,fresh_source_receipt,inputs):
    # No self-made proof acceptance. Reviewed outer caller must authenticate
    # actual prior/current core body-rejoin result and fresh native physical
    # input/source/selected raw oracle receipt before invoking this function.
    # Exact independently reviewed actual retained comparison receipts.
    body_gate=json.loads(checked(inputs["body_gate"],BODY_GATE_SHA))
    lexical_gate=json.loads(checked(inputs["lexical_gate"],LEXICAL_GATE_SHA))
    req(lexical_gate["status"]=="OBSERVED_LEXICAL_REGION_COMPARISON" and lexical_gate["exact_prior_file_hashes_and_input_inverse"] and lexical_gate["changed_quoted_or_comment_regions"]==0 and set(lexical_gate["files"])==set(body_gate["files"]),"different actual retained lexical inspection")
    req(body_gate["status"]=="PASS_EXACT_BIJECTIVE_ID_REBIND_ONLY" and body_gate["actual_bidirectional_body_inverse"] is True and body_gate["runtime_qualified"] is False,"missing independently reviewed original body equivalence")
    paths=(repo,source,generated,out,receipt,*inputs.values())
    req(all(p.is_absolute() for p in paths) and len(set(paths))==len(paths) and all(x not in y.parents for x in (repo,source,generated,out,receipt) for y in (repo,source,generated,out,receipt) if x!=y),"distinct private roots")
    a19=load(repo/A19,A19_SHA,"protected_combined_range_assembly")
    old,base=a19.load_prior(repo)
    binder=load(inputs["binder"],BINDER_SHA,"observed_finalizer_fresh_abi")
    sc,before,observed=binder.bind(source,generated,fresh_source_receipt,inputs["abi_pins"])
    pins=json.loads(checked(inputs["abi_pins"],binder.ABI_PINS_SHA))
    core_keys={"src/go_memory_types.rs","src/go/internal/tree/combined_leaf_state.rs","src/go/internal/tree/combined_leaf_bridge.rs","src/go/internal/node/root_bridge.rs","src/go/internal/node/internal_prefix.rs","src/go/engine/page/child_ref.rs","src/go/internal/node/node.rs","src/go/internal/node/leaf.rs","src/go/internal/node/value_bridge.rs","src/go/internal/node/search_bridge.rs","src/go/engine/page/page.rs"}
    req(set(body_gate["files"])==core_keys and all(body_gate["files"][k]["new_sha256"]==pins["static_generated_rust"][k]["sha256"] and body_gate["files"][k]["tokens"]>0 for k in core_keys),"different actual old/current original body-gate files")
    record_equality=json.loads(checked(inputs["record_rejoin"],RECORD_REJOIN_SHA))
    records(generated,record_equality)
    rebind_plan=json.loads(checked(inputs["rebind"],REBIND_SHA));mapping={k.encode():v.encode() for k,v in rebind_plan["old_to_actual_tokens"].items()}
    actual_syms=observed["actual_physical_symbols"]
    for oldname,newname in rebind_plan["old_to_actual_tokens"].items():
        if oldname.startswith("s_") and "init_vars_" not in oldname:
            suffix=oldname.split("_g_",1)[1]
            req(actual_syms[suffix]["export"].endswith("::"+newname),"different actual observed generated host operation binding")
    req(set(r["name"] for r in rebind_plan["file_rows"])==set(a19.HOST_PINS),"different exact A19 host adapter roster")
    host={}
    for row in rebind_plan["file_rows"]:
        name=row["name"];data=base.checked(repo,a19.DIR+"/"+name,a19.HOST_PINS[name])
        host["src/"+name]=rebind(data,row,mapping)
    driver="src/reader_driver.rs";host[driver]=literal_transform(host[driver],json.loads(checked(inputs["driver_transform"],DRIVER_TRANSFORM_SHA)),False)
    assets={k:base.checked(repo,k,v) for k,v in base.ASSETS.items()}
    host["src/go_native_local_inventory.rs"]=assets["internal/compiler/runtime/go_native_local_inventory.rs"]+assets["internal/compiler/runtime/go_native_local_inventory_read.rs"]
    host["src/codec.rs"]=assets["testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs"]
    host["src/root_v1.rs"]=assets["testdata/typed_ir/treedb_readonly_public_bounded/root_v1.rs"]
    host["src/vlog_read.rs"]=literal_transform(assets["testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"],json.loads(checked(inputs["host_transform"],HOST_TRANSFORM_SHA)),True)
    req(len(host)==11 and not set(host)&set(before),"would overwrite retained generated output")
    root=raw(generated/"src/main.rs")
    composed,init=base.outer_main(generated,root,{"entry":actual_syms["main"]["export"].encode()})
    req(init==("\n".join(observed["actual_outer_calls"][:-1])+"\n").encode(),"different actual preserved startup order")
    mods=b"mod generated_keyflags;\nmod reader_driver;\n"
    augmented=b"mod generated_keyflags;\nmod generated_root;\nmod generated_combined;\nmod reader_driver;\n"
    prior=composed;composed=once(prior,mods,augmented);req(once(composed,augmented,mods)==prior,"outer host mod inverse")
    req(sha(raw(generated/"src/go_memory.rs"))==base.ASSETS["internal/compiler/runtime/go_memory.rs"],"different actual current memory carrier")
    cargo=(f'[package]\nname = "{PACKAGE}"\nversion = "0.1.0"\nedition = "2021"\npublish = false\n\n'
      '[dependencies]\nminlz = { package = "minio-minlz", version = "=1.3.0", path = "../minlz/crates/minlz" }\n'
      'zstd = "=0.13.3"\nserde_json = "=1.0.145"\nsha2 = "=0.10.9"\n').encode()
    old_lock=base.checked(repo,base.LOCK_PATH,base.LOCK_SHA)
    old_name=('name = "'+base.OLD_PACKAGE+'"\n').encode();new_name=('name = "'+PACKAGE+'"\n').encode()
    lock=once(old_lock,old_name,new_name);req(once(lock,new_name,old_name)==old_lock,"locked dependency inverse")
    base.fresh(out)
    for k,p in before.items():
        data=raw(generated/k);req(len(data)==p["bytes"] and sha(data)==p["sha256"],"different actual emitted byte")
        if k=="src/main.rs":data=composed
        elif k=="Cargo.toml":data=cargo
        elif k=="Cargo.lock":data=lock
        base.write(out/k,data)
    for k,data in host.items():base.write(out/k,data)
    assembled=binder.census(out);kept=set(before)-{"src/main.rs","Cargo.toml","Cargo.lock"}
    req(len(assembled)==57 and sum(k.endswith(".rs") for k in assembled)==49 and len(kept)==43 and set(assembled)==set(before)|set(host) and all(binder.shape(assembled[k])==binder.shape(before[k]) for k in kept) and binder.census(source)==sc and binder.census(generated)==before,"complete source/generated/assembly inverse")
    base.write(receipt,(json.dumps({"schema":"private-finalizer-extended-readonly-assembly/v1","runtime_qualified":False,"source":sc,"generated_original":before,"assembled":assembled,"retained_generated_count":len(kept),"actual_physical_symbols":actual_syms,"startup":init.decode(),"host_assets":{k:base.pin(v) for k,v in host.items()},"locked_dependency_union_before":base.pin(old_lock),"locked_dependency_union_after":base.pin(lock),"source_and_generated_inverse":True},sort_keys=True)+"\n").encode())
