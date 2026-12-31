#!/usr/bin/env python3
"""Independent private grouped-parser event comparison from actual native
direct parser tuple and original public geometry route schedule. No generated
expected output is supplied to Rust. Existing finalizer comparison remains.
"""
import base64,collections,hashlib,importlib.util,json,stat,sys
from pathlib import Path
CHECKER_SHA="3949e3a97bedc9207d947beb11235a64053404200df4a4fd1ec15098cd1e33b2"
ROUTE_SHA="c9e65e8dba9e09bb5b4283beadc1d51bbe4ad6c3e51e1d3cc852eb91ddabbeda"
def req(x,msg):
    if not x:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"nonphysical private evidence");return p.read_bytes()
def load(p,want,name):
    before=raw(p);req(sha(before)==want,"different exact independent oracle helper")
    sys.dont_write_bytecode=True;spec=importlib.util.spec_from_file_location(name,p);m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
    req(raw(p)==before,"exact oracle helper inverse");return m
def boolean(x):
    req(type(x) is bool,"different actual native bool");return str(x).lower()
def b64(x):return None if x is None else base64.b64decode(x,validate=True)
def check(checker_path,route_path,native,public_gate,proof,physical_gate,physical_status,real_inputs,cases,native_parser_stderr,native_parser_stdout,native_parser_status,expected_native_parser,parser_gate,parser_status,actual_finalizer_ledger,actual_grouped_ledger,prior_reader_checked):
    paths=(checker_path,route_path,native,public_gate,proof,physical_gate,physical_status,real_inputs,cases,native_parser_stderr,native_parser_stdout,native_parser_status,expected_native_parser,parser_gate,parser_status,actual_finalizer_ledger,actual_grouped_ledger)
    req(len(set(paths))==len(paths),"overlap in actual independent oracle evidence")
    before={p:raw(p) for p in paths}
    checker=load(checker_path,CHECKER_SHA,"exact_native_grouped_checker");route=load(route_path,ROUTE_SHA,"exact_native_ordered_route_callback")
    real,records,proofraw=checker.proof_inputs(proof,physical_gate,physical_status)
    inputs=json.loads(before[cases]);gate=json.loads(before[parser_gate]);actual=before[native_parser_stderr]
    req(before[physical_status]==before[native_parser_status]==before[parser_status]==b"0\n" and before[native_parser_stdout]==b"" and actual==before[expected_native_parser] and len(actual.splitlines())==210 and pin(actual)=={"bytes":gate["actual_stderr_bytes"],"sha256":gate["actual_stderr_sha256"]} and gate["raw_cases_sha256"]==sha(before[cases]) and gate["fresh_readonly_physical_proof_rejoined"] and gate["actual_complete_native_typed_tuple_alias_equal"] and gate["actual_input_inverse"] and gate["actual_native_rows"]==210 and json.loads(before[real_inputs])==real and inputs==real+checker.controls(),"different actual fresh native grouped typed tuple proof")
    model=("".join(checker.row_line(r["Name"],checker.b64(r["Body"])) for r in inputs)+"array-value-copy 0 0 true true\n").encode()
    req(model==actual,"different independently reproduced fresh native parser result")
    tuples={}
    for idx,(line,record,row) in enumerate(zip(actual.splitlines()[:len(records)],records,real)):
        fields=line.decode("ascii").split(" ")
        req(len(fields)==18 and fields[:2]==["grouped",row["Name"]] and fields[1]==f"real-{idx:03d}" and record["Grouped"],"different actual direct native real tuple row")
        version,flags,fk,reserved,dictid,k,rawlen,kind,payload_len,payload_cap=map(int,fields[2:12])
        nil,alias,mut,inverse,offsethex,payloadhex=fields[12:]
        body=b64(row["Body"]);payload=bytes.fromhex(payloadhex[2:])
        req(body==b64(record["Body"]) and version==1 and fk==k and 1<=k<=255 and kind==0 and nil=="false" and inverse=="true" and flags in (0,1,4,5) and payloadhex.startswith("b:") and len(payload)==payload_len and len(offsethex)==256*8 and (mut=="true" if payload_len else mut=="false"),"different actual original admitted frame metadata")
        offsets=[int(offsethex[i:i+8],16) for i in range(0,len(offsethex),8)]
        req(offsets[:k+1]==record["Offsets"] and offsets[k]==rawlen and len(b64(record["Raw"]) or b"")==rawlen and offsets[k+1:]==[0]*(255-k),"different actual native raw offsets/decoded metadata")
        tuples[idx]={
            "record":record,"version":version,"flags":flags,"k":k,"codec":reserved,"dict":dictid,"rawlen":rawlen,
            "body_len":len(body),"body_sha":sha(body),"payload_len":payload_len,"payload_sha":sha(payload),
            "payload_cap":payload_cap,"alias":int(alias),"nil":nil,
            "offset_sha":sha(b"".join(v.to_bytes(4,"little") for v in offsets))
        }
    proof_rows=json.loads(proofraw)["Native"]["Rows"];by_ptr={}
    for row in proof_rows:
        p=row["Pointer"];ref=(p["FileID"],p["Offset"],p["Length"]);item=tuples[row["RecordIndex"]];record=item["record"]
        req(ref not in by_ptr and (p["FileID"],p["Offset"])==(record["FileID"],record["Offset"]) and row["PublicReadEqual"] and row["OwnedCopy"] and row["Role"] in ("leaf","value"),"different native physical/logical pointer custody")
        by_ptr[ref]=(item,row["Role"])
    req(len(by_ptr)==len(tuples)==194,"different actual native complete physical closure")
    expected=[];refs=set();roles=collections.Counter();contexts=collections.Counter();flags=collections.Counter()
    def observe(context,ref,role,grouped):
        req(grouped and ref in by_ptr,"unsupported or missing actual grouped fixture pointer")
        item,native_role=by_ptr[ref];record=item["record"];req(role==native_role,"different actual native grouped role route")
        suffix=[str(x) for x in ref]+[boolean(record["AllowCompact"]),str(item["version"]),str(item["flags"]),str(item["k"]),str(item["codec"]),str(item["dict"]),str(item["rawlen"]),str(item["body_len"]),item["body_sha"],str(item["payload_len"]),item["payload_sha"],str(item["payload_cap"]),str(item["alias"]),item["nil"],item["offset_sha"],"0"]
        expected.append("\t".join(["grouped",context]+suffix))
        refs.add(ref);roles[role]+=1;flags[str(item["flags"])]+=1
        contexts["scan" if context.startswith("scan:") else "point_get" if ":get:" in context else "point_has"]+=1
    # The callback receives values from original independent native route
    # construction, not from the generated finalizer ledger or its digest.
    # The existing independent finalizer ledger comparison still must pass.
    finalizer=route.check(native,public_gate,proof,physical_gate,actual_finalizer_ledger,prior_reader_checked,observe)
    want=("RG_GENERATED_GROUPED_PARSER_V1\t"+str(len(expected))+"\n"+"\n".join(expected)+"\n").encode()
    req(before[actual_grouped_ledger]==want and len(expected)==finalizer["actual_original_finalizer_calls"] and len(refs)==len(by_ptr)==194 and roles["leaf"]==prior_reader_checked["leaf"]["page_decodes"] and roles["leaf"]+roles["value"]==len(expected) and dict(contexts)==finalizer["actual_context_counts"] and sum(flags.values())==len(expected),"actual original generated parser ordered native frame/array/payload/route ledger differs")
    req(all(raw(p)==before[p] for p in paths),"full actual grouped/finalizer/native ledger input inverse")
    return finalizer,{"actual_original_grouped_parser_calls":len(expected),"actual_distinct_native_logical_pointers":len(refs),"actual_role_counts":dict(roles),"actual_context_counts":dict(contexts),"actual_grouped_frame_flags":dict(flags),"actual_one_to_one_grouped_parser_finalizer":True,"actual_native_direct_parser_rows":210,"ordered_actual_native_frame_array_payload_and_route_equality":True,"native_direct_observation_not_public_internal_call_count":True,"raw_private_ledger_not_published":True,"input_inverse":True}
# Pure checker only, no execution entry or external IO.
