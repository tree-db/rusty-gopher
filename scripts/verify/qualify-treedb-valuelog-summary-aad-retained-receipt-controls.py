#!/usr/bin/env python3
"""Retained descriptor store and lexical Rust code receipt checks only.
No compiler, native build, Rust build, application or artifact execution.
"""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import re
import runpy
import sys

PARENT="3a21fa4870c34bfbc91981b772de931c772e2f98"
PRIOR_SCRIPT="scripts/verify/qualify-treedb-valuelog-summary-aad-fragment-runtime-continuation.py"
PRIOR_BLOB="1803030035f6976568706ac41047c7993932f34e"
ARTIFACT_ID=17995387572
ARTIFACT_BYTES=1481534
ARTIFACT_SHA="f6889ebcaeb300509d9e5715aef2404e9f4e53447d5e2c030383ba0db128b5fe"
class ProofError(RuntimeError):pass
def need(ok,reason):
    if not ok:raise ProofError(reason)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def git_blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def one(rows,reason):
    need(len(rows)==1,reason);return rows[0]

def lexical_code(raw):
    """Bounded Rust token receipt: omit comment/string/char contents.
    Numeric tokens remain actual code operands. This is not a Rust parser;
    the exact retained sources already compiled in #1823.
    """
    need(len(raw)<=128*1024,"oversized retained Rust lexical receipt")
    s=raw.decode("ascii");tokens=[];i=0
    while i<len(s):
        if s[i].isspace():i+=1;continue
        if s.startswith("//",i):
            e=s.find("\n",i+2);i=len(s) if e<0 else e+1;continue
        if s.startswith("/*",i):
            depth=1;i+=2
            while depth and i<len(s):
                if s.startswith("/*",i):depth+=1;i+=2
                elif s.startswith("*/",i):depth-=1;i+=2
                else:i+=1
                need(depth<=64,"different bounded Rust comment nesting")
            need(depth==0,"unterminated Rust block comment");continue
        raw_string=re.match(r'(?:br|r)(#{0,16})"',s[i:])
        if raw_string:
            end='"'+raw_string.group(1)
            j=s.find(end,i+len(raw_string.group(0)))
            need(j>=0,"unterminated Rust raw literal");i=j+len(end);tokens.append("<literal>");continue
        if s.startswith('b"',i) or s[i]=='"':
            i+=2 if s.startswith('b"',i) else 1
            closed=False
            while i<len(s):
                if s[i]=="\\":i+=2
                elif s[i]=='"':i+=1;closed=True;break
                else:i+=1
            need(closed,"unterminated Rust string literal");tokens.append("<literal>");continue
        # Generated bodies here contain no char or lifetime literals.
        # Support bounded Rust char tokens; a bare apostrophe followed
        # by an identifier without closing quote is a lifetime token.
        char=re.match(r"(?:b)?'(?:\\(?:x[0-9a-fA-F]{2}|u\{[0-9a-fA-F_]+\}|.)|[^'\\\n])'",s[i:])
        if char:
            i+=len(char.group(0));tokens.append("<literal>");continue
        ident=re.match(r"[A-Za-z_][A-Za-z0-9_]*|[0-9][A-Za-z0-9_]*|::|->|=>|==|!=|<=|>=|&&|\|\||<<|>>",s[i:])
        if ident:t=ident.group(0);tokens.append(t);i+=len(t)
        else:tokens.append(s[i]);i+=1
        need(len(tokens)<=65536,"oversized bounded Rust token inventory")
    return tokens

ROOT_TARGET="t_4 = crate::ir_pkg_1_g_crypto::s_6_g_AppendValueLogAAD(t_1.clone(), t_2.clone(), t_3.clone());"
ROOT_APPEND="t_7 = (t_5).clone().append_values((t_6).clone(), |old, new_len| crate::go_memory::qualified_heap_capacity(old, new_len, 1, false, &[0, 8, 16, 24, 32, 48, 64, 80, 96, 112, 128, 144, 160, 176, 192, 208, 224, 240, 256, 288, 320, 352, 384, 416, 448, 480, 512, 576, 640, 704, 768, 896, 1024, 1152, 1280, 1408, 1536, 1792, 2048, 2304, 2688, 3072, 3200, 3456, 4096, 4864, 5376, 6144, 6528, 6784, 6912, 8192, 9472, 9728, 10240, 10880, 12288, 13568, 14336, 16384, 18432, 19072, 20480, 21760, 24576, 27264, 28672, 32768]));"
CHILD_MARKERS={"let bytes = args.1.to_le_bytes();":2,"let _ = args.0.get(3);":1,"let _ = args.0.get(7);":1,
               "args.0.set(i as i64, byte);":2,
               "let _ = t_43.call_or((t_51.clone(), t_52.clone()), crate::go_callable::nil_call);":1,
               "let _ = t_54.call_or((t_62.clone(), t_63.clone()), crate::go_callable::nil_call);":1}
def check_markers(root,child):
    def check(raw,markers):
        tokens=lexical_code(raw)
        for text,count in markers.items():
            expected=lexical_code(text.encode())
            matches=sum(tokens[i:i+len(expected)]==expected for i in range(len(tokens)-len(expected)+1))
            need(matches==count,"different actual Rust code-token marker (not comment/literal)")
    check(root,{ROOT_TARGET:1,ROOT_APPEND:1,"return t_7.clone();":1})
    check(child,CHILD_MARKERS)
    return True

def lexical_controls(root,child):
    def reject(a,b):
        try:check_markers(a,b)
        except ProofError as e:
            need(str(e)=="different actual Rust code-token marker (not comment/literal)","unrelated lexical negative")
            return True
        raise ProofError("comment/literal-only Rust marker accepted")
    raw=ROOT_APPEND.encode();need(root.count(raw)==1,"missing actual root heap marker")
    comment=root.replace(raw,b"/* "+raw+b" */",1)
    string=root.replace(raw,b'let _ = r#"'+raw+b'"#;',1)
    need(raw in comment and raw in string,"counterfeit raw marker not retained")
    target=ROOT_TARGET.encode()
    line=one([line for line in child.splitlines() if b"let bytes = args.1.to_le_bytes();" in line and b"get(3)" in line],"missing actual first canonical endian code marker")
    child_comment=child.replace(line,b"/* "+line+b" */",1)
    need(line in child_comment,"counterfeit child raw marker not retained")
    return {"heap_comment_only":reject(comment,child),"heap_literal_only":reject(string,child),"stock_comment_only":reject(root,child_comment)}

def child_dst_census(closure):
    b=closure["bodies"][1];ops=b["instruction_rows"];places={p["id"]:p for p in b["place_rows"]}
    need(len(places)==b["places"],"different actual child physical place inventory")
    slot=one([f for f in b["formal_rows"] if f["name"]=="dst"],"missing actual checked child dst formal")
    need(slot["symbol"]==7,"different actual checked child dst symbol")
    stores=[o for o in ops if o["op"]=="store" and any(places[p].get("symbol")==7 for p in o["places"])]
    need(len(stores)==2,"different complete actual child descriptor slot store census")
    for o,block,value in zip(stores,(2,4),(16,21)):
        need(o["block"]==block and o["inputs"]==[value] and len(o["places"])==1,"different actual growth/re-slice descriptor store")
        p=places[o["places"][0]]
        need(p["kind"]=="symbol" and p["symbol"]==7 and not any(p.get(k) for k in ("parent","base","index","field_path")),"different exact direct child dst place")
    ret=one(b["returns"],"missing actual child return")
    last=one([o for o in ops if o["results"]==[64]],"missing actual child final descriptor load")
    stock=closure["stock_calls"][-1]
    need(ret["block"]==last["block"]==stock["block"]==4 and ret["inputs"]==[64] and last["op"]=="load" and
         len(last["places"])==1 and places[last["places"][0]]["symbol"]==7 and
         stores[1]["index"]<stock["index"]<last["index"],"different actual retained reslice/stock/final-return chronology")
    return {"stores":[{"block":o["block"],"index":o["index"],"value":o["inputs"][0]} for o in stores],"final_load_index":last["index"]}

def stale_descriptor_control(closure,actual):
    q=copy.deepcopy(closure);body=q["bodies"][1]
    store=one([o for o in body["instruction_rows"] if o["block"]==actual["stores"][1]["block"] and o["index"]==actual["stores"][1]["index"]],"missing copied reslice store")
    bad=copy.deepcopy(store);bad["inputs"]=[17];bad["index"]=actual["final_load_index"]
    # A copied receipt counterexample, not a claim of ordinary verifier validity.
    for row in body["instruction_rows"]:
        if row["block"]==4 and row["index"]>=bad["index"]:row["index"]+=1
    body["instruction_rows"].append(bad);body["instructions"]+=1
    try:child_dst_census(q)
    except ProofError as e:
        need(str(e)=="different complete actual child descriptor slot store census","unrelated stale-store negative");return True
    raise ProofError("copied stale child descriptor store accepted")

def main():
    p=argparse.ArgumentParser();p.add_argument("--artifact",required=True);p.add_argument("--out",required=True);args=p.parse_args()
    repo=Path(__file__).resolve(strict=True).parents[2];script=repo/PRIOR_SCRIPT
    out=Path(args.out);need(out.is_absolute() and not out.exists() and out.parent.resolve(strict=True)==out.parent,"proof output not fresh")
    out.mkdir(mode=0o700)
    report={"schema":"rg-retained-two-owner-byte-fragment-additional-source-receipt/v1","outcome":"incomplete","source_head":PARENT,
            "artifact_id":ARTIFACT_ID,"artifact_bytes":ARTIFACT_BYTES,"artifact_sha256":ARTIFACT_SHA,
            "compiler_invoked":False,"native_executed":False,"rust_built_or_executed":False,"application_executed":False}
    try:
        need(script.resolve(strict=True)==script and git_blob(script.read_bytes())==PRIOR_BLOB,"different exact prior independent retained verifier")
        prior=runpy.run_path(str(script),run_name="retained_verified_source")
        artifact=Path(args.artifact);rows=prior["read_artifact"](artifact)
        prior["expected_sources"](rows,repo) # exact source/diagnostic/durable custody only
        diag=json.loads(rows["diagnostics.json"]);closure=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["local_body"]["function_closure"]
        report["actual_store_census"]=child_dst_census(closure)
        report["stale_descriptor_control"]=stale_descriptor_control(closure,report["actual_store_census"])
        need(check_markers(rows["root.rs"],rows["child.rs"]),"missing actual code-token marker receipt")
        report["lexical_controls"]=lexical_controls(rows["root.rs"],rows["child.rs"])
        report["actual_root_sha256"]=sha(rows["root.rs"]);report["actual_child_sha256"]=sha(rows["child.rs"])
        report["raw_zip_preserved"]=False
        report["outcome"]="retained_descriptor_store_and_rust_code_tokens_verified_no_execution"
        return 0
    except (ProofError,OSError,ValueError,KeyError,TypeError,RuntimeError) as e:
        report["outcome"]="retained_receipt_verification_failure";report["reason"]=str(e);return 1
    finally:
        (out/"RESULT.json").write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        print(json.dumps(report,sort_keys=True))
if __name__=="__main__":sys.exit(main())
