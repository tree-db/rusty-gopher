#!/usr/bin/env python3
"""Independent native original grouped parser witness; no native execution.
Physical records are admitted only after the previous exact independent
readonly physical checker has reopened the frozen database and rejoined
this same original native proof. Neutral direct controls are private.
"""
import base64,collections,hashlib,json,stat,sys
from pathlib import Path
def req(x,msg):
    if not x:raise ValueError(msg)
def raw(p):
    p=Path(p);req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"nonphysical private evidence")
    return p.read_bytes()
def sha(b):return hashlib.sha256(b).hexdigest()
def b64(v):return None if v is None else base64.b64decode(v,validate=True)
def enc(v):return None if v is None else base64.b64encode(v).decode("ascii")
def le(v,i,n):return int.from_bytes(v[i:i+n],"little")
def put(p,b):
    p=Path(p);req(p.is_absolute() and p.parent.resolve(strict=True)==p.parent and not p.exists() and not p.is_symlink(),"nonfresh private output")
    with p.open("xb") as f:f.write(b)
def proof_inputs(proofp,physicalp,statusp):
    proof=raw(proofp);gate=json.loads(raw(physicalp))
    req(raw(statusp)==b"0\n" and gate["proof_sha256"]==sha(proof) and gate["independent_frozen_physical_record_bytes"] and gate["independent_frozen_database_full_inverse"] and gate["fresh_actual_native_writer_public_direct_statuses_zero"] and gate["actual_native_public_reference_equal"] and gate["actual_original_typed_owned_finalizer_equal"] and gate["actual_distinct_physical_records"]==gate["actual_distinct_logical_pointers"]==194,"different actual fresh native physical gate")
    p=json.loads(proof);n=p["Native"];records=n["Records"];rows=n["Rows"]
    req(p["Schema"]=="TREEDB_ORIGINAL_FINALIZER_PROOF_V1" and n["Schema"]=="TREEDB_ORIGINAL_READONLY_FINALIZER_NATIVE_V1" and len(records)==len(rows)==194 and sorted(row["RecordIndex"] for row in rows)==list(range(194)),"different actual physical record roster")
    out=[]
    for i,r in enumerate(records):
        b=b64(r["Body"]);hdr=b64(r["Header"])
        req(r["Grouped"] and b is not None and 12<=len(b)<=4*1024*1024 and hdr is not None and len(hdr)==20 and hdr[4]==1 and hdr[5]&1 and le(hdr,16,4)==len(b),"different authenticated grouped record body")
        out.append({"Name":f"real-{i:03d}","Body":enc(b)})
    return out,records,proof
def prepare(proofp,physicalp,statusp,dest):
    out,records,proof=proof_inputs(proofp,physicalp,statusp)
    put(dest,(json.dumps(out,separators=(",",":"))+"\n").encode())
    print(json.dumps({"actual_real_bodies":len(out),"physical_proof_sha256":sha(proof),"input_body_bytes":sum(len(b64(x["Body"])) for x in out),"private_input_only":True},sort_keys=True))
def plain_frame(records):
    # Independent neutral input expectation for actual original EncodeFrame
    # with dict0/nil. No accepted generated output comes from this helper.
    payload=b"".join(val for rid,val in records);offsets=[0]
    for rid,val in records:offsets.append(offsets[-1]+len(val))
    return bytes((1,0,len(records),0))+bytes(8)+b"".join(rid.to_bytes(8,"little") for rid,val in records)+b"".join(v.to_bytes(4,"little") for v in offsets)+payload
def controls():
    plain=plain_frame([(11,b"\x0b\x16"),(22,b"\x21")])
    max_=plain_frame([(i+1,bytes((i%251,))) for i in range(255)])
    empty=plain_frame([(1,b"")])
    def replace(b,i,part):return b[:i]+part+b[i+len(part):]
    cases=[
      ("control-plain-two",plain),("control-plain-max",max_),("control-plain-empty",empty),
      ("control-first-offset",replace(plain,28,(1).to_bytes(4,"little"))),
      ("control-nil",None),("control-empty-nonnil",b""),("control-short-header",plain[:11]),
      ("control-zero-count",replace(plain,2,b"\0")),("control-short-prefix",plain[:39]),
      ("control-zero-rid",replace(plain,12,bytes(8))),
      ("control-partial-offsets",replace(plain,36,(1).to_bytes(4,"little"))),
      ("control-summary-short",replace(plain,1,b"\x04")),("control-plain-short",plain[:-1]),
      ("control-encoded-flag",replace(plain,1,b"\x02")),("control-unknown-flag",replace(plain,1,b"\x08"))
    ]
    return [{"Name":name,"Body":enc(body)} for name,body in cases]
def model(inp):
    # Independent checked format model for only the actual original parser
    # tuple. It deliberately does not implement readonly receiver policy or
    # decompression. Failed prefix can retain partial offset array.
    b=inp or b"";offsets=[0]*256
    def fail():return (0,0,0,0,0,0,0,1,offsets,None,0,-1,False)
    if len(b)<12 or b[0]!=1:return fail()
    k=b[2]
    if k==0:return fail()
    prefix=12+8*k+4*(k+1)
    if len(b)<prefix:return fail()
    if any(le(b,12+8*i,8)==0 for i in range(k)):return fail()
    start=12+8*k;prev=0
    for i in range(k+1):
        x=le(b,start+4*i,4)
        if x<prev:return fail()
        offsets[i]=x;prev=x
    flags=b[1];rawlen=offsets[k]
    end=len(b)
    if flags&4:
        if len(b)-prefix<4:return fail()
        trailer=le(b,len(b)-4,4)
        if trailer==0 or trailer+4>len(b)-prefix:return fail()
        end-=trailer+4
    payload=b[prefix:end]
    if not payload and rawlen!=0:return fail()
    if flags&3==0 and len(payload)!=rawlen:return fail()
    return (b[0],flags,k,b[3],le(b,4,8),k,rawlen,0,offsets,payload,len(b)-prefix,prefix if payload else -1,bool(payload))
def bools(x):return "true" if x else "false"
def hx(b):return "n" if b is None else "b:"+b.hex()
def row_line(name,inp):
    version,flags,fk,reserved,dictid,k,rawlen,kind,offs,payload,cap,alias,mutation=model(inp)
    offhex="".join(f"{x:08x}" for x in offs)
    return " ".join(["grouped",name,*map(str,(version,flags,fk,reserved,dictid,k,rawlen,kind,len(payload or b""),cap)),bools(payload is None),str(alias),bools(mutation),"true",offhex,hx(payload)])+"\n"
def verify(proofp,physicalp,statusp,realp,casesp,stderrp,observerstatus,stdoutp,expectedp):
    real,records,proof=proof_inputs(proofp,physicalp,statusp)
    req(json.loads(raw(realp))==real and raw(observerstatus)==b"0\n" and raw(stdoutp)==b"","different actual native original witness process/real input")
    case_raw=raw(casesp);cases=json.loads(case_raw);control=controls()
    req(cases==real+control and len(cases)==209 and len({r["Name"] for r in cases})==209,"different actual real/native-builder or authored neutral roster")
    flags=collections.Counter();ks=collections.Counter();direct_alias=0;errors=0
    for i,r in enumerate(cases):
        inp=b64(r["Body"]);v,f,fk,res,did,k,rawlen,kind,offs,payload,cap,alias,mut=model(inp)
        if i<len(real):
            record=records[i];decoded=b64(record["Raw"]) or b""
            req(kind==0 and record["Offsets"]==offs[:k+1] and rawlen==len(decoded) and offs[k]==rawlen and record["Grouped"],"different actual original real native grouped decoded metadata")
            flags[str(f)]+=1;ks[str(k)]+=1
        errors+=int(kind!=0);direct_alias+=int(mut)
    expected=("".join(row_line(r["Name"],b64(r["Body"])) for r in cases)+"array-value-copy 0 0 true true\n").encode()
    actual=raw(stderrp)
    req(actual==expected and len(actual.splitlines())==210 and sum(flags.values())==194 and errors==9,"different exact actual native original parser tuple/array/view/error")
    put(expectedp,expected)
    req(raw(casesp)==case_raw and raw(proofp)==proof,"actual original parser proof/input inverse")
    result={"schema":"TREEDB_ORIGINAL_GROUPED_PARSER_NATIVE_WITNESS_V1","actual_real_bodies":194,"actual_direct_controls":15,"actual_native_rows":210,"actual_typed_errors":errors,"actual_nonempty_alias_mutation_controls":direct_alias,"actual_array_value_copy":True,"actual_real_flags":dict(flags),"actual_real_k":dict(ks),"actual_real_body_bytes":sum(len(b64(r["Body"])) for r in real),"actual_all_fixed_offset_cells":256,"actual_complete_native_typed_tuple_alias_equal":True,"actual_input_inverse":True,"fresh_readonly_physical_proof_rejoined":True,"native_internal_public_method_instrumentation":False,"raw_cases_sha256":sha(case_raw),"actual_stderr_sha256":sha(actual),"actual_stderr_bytes":len(actual)}
    print(json.dumps(result,sort_keys=True,separators=(",",":")))
if __name__=="__main__":
    req(len(sys.argv)>=2,"expected exact private checker phase")
    if sys.argv[1]=="prepare":
        req(len(sys.argv)==6,"expected four exact private input paths");prepare(*sys.argv[2:])
    elif sys.argv[1]=="verify":
        req(len(sys.argv)==11,"expected nine exact private input paths");verify(*sys.argv[2:])
    else:raise ValueError("different private checker phase")
