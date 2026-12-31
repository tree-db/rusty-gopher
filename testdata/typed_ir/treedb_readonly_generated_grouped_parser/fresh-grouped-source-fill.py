#!/usr/bin/env python3
"""Private selected grouped source fill from actual fresh native direct proof.
No native/compiler/Rust execution. Returns source-map bytes only to the
reviewed caller. Expected native oracle stays separate and never enters Go.
"""
import base64,hashlib,importlib.util,json,stat,sys
from pathlib import Path
ASSETS={
 "source-template.json":(6295,"d53e53d4c6f3e1ec4e95584da0774ed0a4594d5668eab24eed7ff59a15951265"),
 "bridge.go":(296,"bda477226f3b8e0d6183beea33698bef1f9aa2ac4632554759b79d823faffe54"),
 "shared-probe.go":(2076,"7e9d25abf72876ae439889127542760b642048dbf438dd570faeac82ee3bc2d5"),
 "fresh-native-checker.py":(8538,"3949e3a97bedc9207d947beb11235a64053404200df4a4fd1ec15098cd1e33b2")
}
def req(x,msg):
    if not x:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"nonphysical private source input");return p.read_bytes()
def checked(p,want):
    b=raw(p);req((len(b),sha(b))==want,"different exact reviewed grouped source asset");return b
def literal(b):return '"'+''.join('\\x%02x'%x for x in b)+'"'
def fill(assets,proof,physical_gate,physical_status,real_inputs,cases,native_stderr,native_stdout,native_status,expected_oracle,grouped_gate,grouped_status,template_identity):
    req(set(assets)==set(ASSETS),"different exact fresh grouped source assets")
    vetted={k:checked(assets[k],v) for k,v in ASSETS.items()}
    paths=(proof,physical_gate,physical_status,real_inputs,cases,native_stderr,native_stdout,native_status,expected_oracle,grouped_gate,grouped_status,template_identity)
    req(len(set(paths))==len(paths),"overlap in direct fresh native proof custody")
    before={p:raw(p) for p in paths}
    req(before[physical_status]==before[native_status]==before[grouped_status]==b"0\n" and before[native_stdout]==b"","different actual fresh native/independent process statuses")
    identity=json.loads(before[template_identity])
    req(identity["schema"]=="TREEDB_GROUPED_PARSER_PINNED_CHECKOUT_TEMPLATE_IDENTITY_V1" and identity["actual_selected_source_byte_identity"] and identity["input_inverse"] and identity["original_commit"]=="2981ed978647a4c197912596e2581eec663cd9fd" and identity["original_tree"]=="71db458e2a0bdf346cfcc62423a7fa4d40a7d608","missing actual original checkout/template byte rejoin")
    sys.dont_write_bytecode=True
    spec=importlib.util.spec_from_file_location("exact_fresh_grouped_native_checker",assets["fresh-native-checker.py"]);m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
    real,records,proof_raw=m.proof_inputs(proof,physical_gate,physical_status)
    rows=json.loads(before[cases]);gate=json.loads(before[grouped_gate])
    req(json.loads(before[real_inputs])==real and rows==real+m.controls() and len(rows)==209 and len({r["Name"] for r in rows})==209 and gate["schema"]=="TREEDB_ORIGINAL_GROUPED_PARSER_NATIVE_WITNESS_V1" and gate["fresh_readonly_physical_proof_rejoined"] and gate["actual_complete_native_typed_tuple_alias_equal"] and gate["actual_input_inverse"] and gate["actual_array_value_copy"] and gate["actual_native_rows"]==210 and gate["actual_real_bodies"]==194 and gate["actual_direct_controls"]==15 and gate["actual_typed_errors"]==9,"different actual fresh original parser/native witness")
    native=before[native_stderr];req(native==before[expected_oracle] and pin(native)=={"bytes":gate["actual_stderr_bytes"],"sha256":gate["actual_stderr_sha256"]} and gate["raw_cases_sha256"]==sha(before[cases]),"different actual fresh oracle bytes")
    modeled=("".join(m.row_line(r["Name"],m.b64(r["Body"])) for r in rows)+"array-value-copy 0 0 true true\n").encode()
    req(modeled==native and len(native.splitlines())==210,"different independent exact fresh native parser tuple")
    template=json.loads(vetted["source-template.json"]);files={k:v.encode() for k,v in template["files"].items()}
    req(set(files)=={"go.mod","internal/valuelog/read_grouped_batch.go","internal/valuelog/valuelog.go","internal/valuelog/vptr_summary.go"} and all(template["pins"][k]==pin(b) for k,b in files.items()) and all(identity["original_counterparts"][k]["selected"]==pin(files[k]) for k in identity["original_counterparts"]),"different actual original selected template")
    files["internal/valuelog/qualification_grouped_bridge.go"]=vetted["bridge.go"]
    files["shared_probe.go"]=vetted["shared-probe.go"]
    main=["package main\n\nfunc main(){\n"];bodies=[]
    for i,r in enumerate(rows):
        req(set(r)=={"Name","Body"} and isinstance(r["Name"],str) and r["Name"].isascii() and r["Name"] and (r["Name"].startswith("real-") if i<194 else r["Name"].startswith("control-")),"different actual native case label")
        b=m.b64(r["Body"]);req((b is not None or i>=194) and (b is None or len(b)<=4*1024*1024),"different actual native input body")
        bodies.append(b)
        main.append(" groupedProbe("+literal(r["Name"].encode())+","+literal(b or b"")+","+("true" if b is not None else "false")+")\n")
    req(rows[194]["Name"]=="control-plain-two" and rows[195]["Name"]=="control-plain-max","different actual array-copy pair")
    main.append(" groupedArrayValueProbe("+literal(bodies[194])+","+literal(bodies[195])+")\n}\n")
    files["main.go"]="".join(main).encode()
    req(len(files)==7 and len(files["main.go"])<300000 and all(raw(p)==before[p] for p in paths) and all(checked(assets[k],v)==vetted[k] for k,v in ASSETS.items()) and before[proof]==proof_raw,"exact fresh grouped input inverse")
    return files,{"schema":"TREEDB_GROUPED_PARSER_FRESH_PRIVATE_SOURCE_FILL_V1","actual_real_input_rows":194,"actual_control_input_rows":15,"actual_copy_input_pairs":1,"source":{k:pin(v) for k,v in files.items()},"native_oracle":pin(native),"native_oracle_rows":210,"fresh_native_proof":pin(proof_raw),"input_inverse":True,"source_only_input_literals":True}
# No executable main. Caller keeps files and all expectation/output private.
