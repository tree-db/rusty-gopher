#!/usr/bin/env python3
"""Fill private selected finalizer source only from fresh independently checked actual native proof.
No writer, native replay, compiler or Rust invocation here.
"""
import base64,hashlib,json,sys
from pathlib import Path
TEMPLATE_SHA="0a4f75eca22fa71f41031a5281d312a69891037d727072b2495063fbe5310f15"
def req(x,msg):
    if not x:raise ValueError(msg)
def raw(p):
    p=Path(p);req(p.is_absolute() and p.resolve(strict=True)==p and p.is_file() and not p.is_symlink(),"nonphysical private input")
    return p.read_bytes()
def sha(b):return hashlib.sha256(b).hexdigest()
def exact(p,n,h):
    b=raw(p);req(len(b)==n and sha(b)==h,"different exact retained input")
    return b
def b64(v):
    if v is None:return None
    return base64.b64decode(v,validate=True)
def boolean(v):
    req(type(v) is bool,"different actual native bool")
    return "true" if v else "false"
def go_string(b):
    return '"'+''.join("\\x%02x"%v for v in (b or b""))+'"'
def hx(b):
    return "n" if b is None else "b:"+b.hex()
DRIVER=r'''package main

import (
 "bytes"
 "treedb.dev/readonly"
)

func inputLiteral(raw string,present bool) []byte {
 if !present{return nil}
 out:=make([]byte,len(raw))
 for i:=0;i<len(raw);i++{out[i]=raw[i]}
 return out
}
func hexBytes(b []byte) string {
 if b==nil{return "n"}
 const digits="0123456789abcdef"
 out:=make([]byte,2+len(b)*2)
 out[0]='b';out[1]=':'
 for i:=0;i<len(b);i++ {
  out[2+2*i]=digits[int(b[i]>>4)]
  out[3+2*i]=digits[int(b[i]&15)]
 }
 return string(out)
}
func probe(name string,real,allow,copyResult,overlap bool,inputRaw string,inputPresent bool,backingRaw string,backingPresent bool,dstLen int){
 input:=inputLiteral(inputRaw,inputPresent)
 backing:=inputLiteral(backingRaw,backingPresent)
 if overlap{
  if len(input)>len(backing)||!bytes.Equal(input,backing[:len(input)]){println("PRIVATE_OVERLAP_GUARD_REFUSED",name);return}
  input=backing[:len(input)]
 }
 dst:=backing[:dstLen]
 out,used,kind:=readonly.QualificationFinalizeValue(allow,input,dst,copyResult)
 aliasInput:=len(out)>0&&len(input)>0 && &out[0]==&input[0]
 aliasDst:=len(out)>0&&cap(dst)>0 && &out[0]==&dst[:cap(dst)][0]
 ownedMutation:=false
 if kind==0&&!used&&!aliasInput&&len(input)>0&&len(out)>0{
  before:=make([]byte,len(out));copy(before,out)
  input[0]^=1;ownedMutation=bytes.Equal(out,before);input[0]^=1
 }
 c:=cap(out)
 if real{
  // Full-package direct real native proof records owned identity and
  // bytes, not actual output capacity. Never invent a measured cap.
  c=-1
 }
 println(name,kind,used,out==nil,c,aliasInput,aliasDst,ownedMutation,hexBytes(out),hexBytes(input),hexBytes(dst[:cap(dst)]))
}
func main(){
'''
def make(templatep,proofp,checkerp):
    # The reviewed outer runs the one actual fresh original writer, public
    # observer and direct physical observer; the independent checker binds
    # its full actual frozen DB and process statuses. No historical payload
    # hash or expected output is supplied to the selected Go source.
    template=json.loads(exact(templatep,4141,TEMPLATE_SHA))
    p_raw=raw(proofp);p=json.loads(p_raw);gate=json.loads(raw(checkerp))
    proof_sha=sha(p_raw)
    req(gate["schema"]=="TREEDB_ORIGINAL_FINALIZER_NATIVE_CHECK_V1" and gate["proof_sha256"]==proof_sha and gate["independent_frozen_physical_record_bytes"] and gate["independent_frozen_database_full_inverse"] and gate["fresh_actual_native_writer_public_direct_statuses_zero"] and gate["actual_native_public_reference_equal"] and gate["actual_original_typed_owned_finalizer_equal"] and gate["actual_real_logical_rows"]==194 and gate["direct_controls"]==17 and gate["genuine_compact_input_source"]=="real-native" and gate["actual_occurrence_counts"]["compact"]>0 and gate["actual_occurrence_counts"]["ordinary"]>0,"different actual independently checked fresh native source input scope")
    req(template["schema"]=="TREEDB_ORIGINAL_FINALIZER_SELECTED_TEMPLATE_V1" and template["original"]=="2981ed978647a4c197912596e2581eec663cd9fd" and len(template["files"])==5 and {k:sha(v.encode()) for k,v in template["files"].items()}==template["sha256"],"different exact source template")
    files=dict(template["files"]);rows=p["Native"]["Rows"];controls=p["Controls"];req(len(rows)==194 and len(controls)==17,"different actual row census")
    calls=[];oracle=[];names=set();payload_bytes=0
    def one(name,real,allow,copy,overlap,inp,dst,dstlen,kind,used,out,cap,alias_i,alias_d,owned,input_after,dst_after):
        nonlocal payload_bytes
        req(name not in names and name and all(c.isascii() and (c.isalnum() or c=="-") for c in name),"different exact private observation label")
        names.add(name)
        req(0<=dstlen<=len(dst or b"")<=4096 and len(inp or b"")<=4096 and len(out or b"")<=4096 and (not overlap or inp is not None and dst is not None and dst[:len(inp)]==inp),"different actual bounded native observation input")
        payload_bytes+=len(inp or b"")+len(dst or b"")
        calls.append(" probe("+','.join(('"'+name+'"',boolean(real),boolean(allow),boolean(copy),boolean(overlap),go_string(inp),boolean(inp is not None),go_string(dst),boolean(dst is not None),str(dstlen)))+")")
        oracle.append(" ".join((name,str(kind),boolean(used),boolean(out is None),str(cap),boolean(alias_i),boolean(alias_d),boolean(owned),hx(out),hx(input_after),hx(dst_after))))
    for r in rows:
        inp=b64(r["Payload"]);out=b64(r["Output"])
        req(r["Role"] in ("leaf","value") and not r["UsedDst"] and not r["NilOutput"] and r["OwnedCopy"] and r["PublicReadEqual"] and inp is not None and out is not None and len(inp)>0 and len(out)>0,"different actual real owned observation")
        one("real-"+r["Role"]+"-"+str(r["RootIndex"])+"-"+str(r["RowIndex"]).replace("-","minus"),True,p["Native"]["Records"][r["RecordIndex"]]["AllowCompact"],True,False,inp,None,0,0,False,out,-1,False,False,True,inp,None)
    for r in controls:
        one("control-"+r["Name"],False,r["Allow"],r["CopyResult"],r["Overlap"],b64(r["InputBefore"]),b64(r["DstBefore"]),r["DstLen"],r["Kind"],r["UsedDst"],b64(r["Output"]),r["OutputCap"],r["AliasInput"],r["AliasDst"],r["OwnedMutation"],b64(r["InputAfter"]),b64(r["DstAfter"]))
    req(len(calls)==len(oracle)==211 and payload_bytes<=160*1024,"different exact actual bounded selected row input total")
    files["main.go"]=DRIVER+"\n".join(calls)+"\n}\n"
    expected="\n".join(oracle)+"\n"
    return {"schema":"TREEDB_ORIGINAL_FINALIZER_SELECTED_FILLED_V1","native_proof_sha256":proof_sha,"original_template":template["sha256"],"files":files,"source_sha256":{k:sha(v.encode()) for k,v in files.items()},"private_expected_stderr":expected,"private_expected_sha256":sha(expected.encode()),"actual_real_rows":194,"actual_direct_controls":17,"prior_native_counts":gate["actual_occurrence_counts"],"selected_payload_bytes":payload_bytes}
if __name__=="__main__":
    req(len(sys.argv)==4,"expected three exact fresh private inputs")
    print(json.dumps(make(*sys.argv[1:]),sort_keys=True,separators=(",",":")))
