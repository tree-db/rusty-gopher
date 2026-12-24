#!/usr/bin/env python3
"""Independently check native root-record candidate observations on one frozen index.

The old full original writer index and both previously native-validated meta
slots are immutable inputs. This is an independent bounded byte/field oracle,
not an original Go decoder replacement, selected-root/DB-open claim, or node
traversal. The caller retains the actual native stdout/stderr/status and exact
selected source and full index before/after custody. No IO or process is run here.
"""
import hashlib
import zlib

PAGE_SIZE = 4096
INDEX_BYTES = 262144
INDEX_SHA256 = "d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931"
PRIOR_META_BYTES = 2703
PRIOR_META_SHA256 = "cfad076e3006b28aa68ed40349db63362fa1be3ac23554d07a58d5e695c7dc35"
PRIOR_META = (
    {"slot":0,"sha256":"15feec18b632c0ac6121bbe6f9c83515afe9fd95f667271d50d9a41611bd5607",
     "checksum":306193916,"commit":1,"durable":1,"record_page_id":5,
     "projection":"851d1419303be66df048962a5505c406c72975959e646466b9096539d5fcb6a9",
     "root_digest":"81b2d625a1063aeac8fede32e08d6672220e707f30e56d464c12779e786550cb"},
    {"slot":1,"sha256":"3861fb9831971399b186e29226aff8c0ff75b4926370cc9ef1c7e9cf6754b523",
     "checksum":4129227424,"commit":2,"durable":2,"record_page_id":11,
     "projection":"43e71de1fa2eb35b29dfd9eb99ea37c6b8ce65fea2e3a484192e198cc18e36ef",
     "root_digest":"59cac3185374a9fac5614d8093791f7863e4cb2f6ff47f2b61d4a60361ccd28a"},
)


def require(ok, detail):
    if not ok:
        raise ValueError(detail)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def u(raw, offset, length):
    require(0 <= offset and 0 < length and offset+length <= len(raw), "invalid original physical field bounds")
    return int.from_bytes(raw[offset:offset+length], "little")


def page_header(raw):
    require(len(raw)==PAGE_SIZE,"different actual full original page extent")
    checksum_input=raw[:8]+bytes(4)+raw[12:]
    return {"page_id":u(raw,0,8),"checksum":u(raw,8,4),"flags":u(raw,12,2),
            "count":u(raw,14,2),"computed_checksum":zlib.crc32(checksum_input)&0xffffffff}


def prior_meta(index, prior):
    # The index, original slot bytes, and unchanged raw prior native oracle
    # were separately authenticated against their original writer artifacts.
    require(type(index) is bytes and len(index)==INDEX_BYTES and sha(index)==INDEX_SHA256,
            "different frozen original writer index")
    require(type(prior) is bytes and len(prior)==PRIOR_META_BYTES and sha(prior)==PRIOR_META_SHA256,
            "different prior native Meta oracle")
    contexts=[]
    for pin in PRIOR_META:
        slot=pin["slot"]
        raw=index[slot*PAGE_SIZE:(slot+1)*PAGE_SIZE]
        require(sha(raw)==pin["sha256"], "different prior actual physical meta slot")
        header=page_header(raw)
        require(header=={"page_id":slot,"checksum":pin["checksum"],"flags":1,"count":0,
                         "computed_checksum":pin["checksum"]}, "different prior original meta checksum/header")
        body=raw[16:]
        require(body[:8]==b"TDMETV1\0" and (u(body,8,2),u(body,10,2),u(body,12,2),u(body,14,2))==(1,1,104,0),
                "different original durable meta format")
        commit,durable,root_id=(u(body,j,8) for j in (16,24,32))
        projection=body[40:72].hex()
        root_digest=body[72:104].hex()
        require(commit!=0 and durable<=commit and root_id>=2 and any(body[72:104])
                and sha(body[:40])==projection
                and (commit,durable,root_id,projection,root_digest)==
                    (pin["commit"],pin["durable"],pin["record_page_id"],pin["projection"],pin["root_digest"]),
                "different prior original meta scalar/digest observations")
        require((root_id+1)*PAGE_SIZE<=len(index),"prior candidate outside frozen physical extent")
        contexts.append({"slot":slot,"meta_sha256":pin["sha256"],"meta_header":header,
                         "commit":commit,"durable":durable,"record_page_id":root_id,
                         "projection":projection,"root_digest":root_digest})
    return contexts


def root_observation(index, meta):
    root_id=meta["record_page_id"]
    page_count=len(index)//PAGE_SIZE
    require(2<=root_id<page_count,"actual candidate outside prior authenticated physical index")
    start=root_id*PAGE_SIZE
    raw=index[start:start+PAGE_SIZE]
    header=page_header(raw)
    observation={"slot":meta["slot"],"meta_sha256":meta["meta_sha256"],
                 "record_page_id":root_id,"index_offset":start,"bytes":len(raw),
                 "page_sha256":sha(raw),"header":header,"expected_root_digest":meta["root_digest"],
                 "accepted":False}
    # Exact original readonly.loadDurableRootRecordV1 ordered validation.
    # Errors from actual file/page reads or close are not computable from a
    # retained byte image; the expected complete byte-based observation
    # intentionally cannot bless an additional IO failure.
    errors={
        "checksum":"readonly: durable root record checksum mismatch",
        "format":"readonly: durable root record format invalid",
        "root_digest":"readonly: durable root record digest mismatch",
        "meta_projection":"readonly: durable root record meta projection mismatch",
        "root_fields":"readonly: durable root record bounds invalid",
        "v2_reserved":"readonly: durable root record v2 digest non-zero",
        "v2_directory_root":"readonly: durable root record v2 missing directory root",
    }
    def failed(reason):
        observation["failure"]=reason
        observation["original_error"]=errors[reason]
        return observation

    if header["checksum"]!=header["computed_checksum"]:
        return failed("checksum")
    if (header["page_id"],header["flags"],header["count"])!=(root_id,0x000a,0):
        return failed("format")
    version=u(raw,24,2)
    if raw[16:24]!=b"DROOTV1\0" or version not in (1,2) or u(raw,26,2)!=384:
        return failed("format")
    if any(raw[28:32]) or any(raw[352:384]) or any(raw[384:]):
        return failed("format")
    stored_digest=raw[312:344].hex()
    canonical=raw[:8]+bytes(4)+raw[12:312]+bytes(32)+raw[344:]
    computed_digest=sha(canonical)
    observation.update({"record_version":version,"stored_root_digest":stored_digest,
                        "computed_root_digest":computed_digest})
    if stored_digest!=meta["root_digest"] or computed_digest!=meta["root_digest"]:
        return failed("root_digest")
    commit,durable,user_root,system_root,total_pages=(u(raw,off,8) for off in (32,40,48,56,64))
    projection=raw[280:312].hex()
    store_id=u(raw,344,8)
    if (commit,durable,projection)!=(meta["commit"],meta["durable"],meta["projection"]):
        return failed("meta_projection")
    if not (0<total_pages<=page_count) or user_root==0:
        return failed("root_fields")
    fields={"commit_seq":commit,"user_root_page_id":user_root,"system_root_page_id":system_root,
            "total_pages":total_pages,"store_id":store_id,"manifest_first_page":0,
            "manifest_byte_len":0,"manifest_entries":0,"manifest_pages":0,
            "dir_root_page_id":0,"dir_physical_count":0,"dir_logical_count":0}
    if version==2:
        if any(raw[200:232]):
            return failed("v2_reserved")
        fields.update({"dir_root_page_id":u(raw,176,8),"dir_physical_count":u(raw,184,8),
                       "dir_logical_count":u(raw,192,8)})
        if fields["dir_root_page_id"]==0:
            return failed("v2_directory_root")
        manifest_digest=bytes(32)
    else:
        fields.update({"manifest_first_page":u(raw,176,8),"manifest_byte_len":u(raw,184,8),
                       "manifest_entries":u(raw,192,4),"manifest_pages":u(raw,196,4)})
        manifest_digest=raw[200:232]
    observation.update({"accepted":True,"durable_seq":durable,"projection_digest":projection,
                        "fields":fields,"manifest_digest":manifest_digest.hex()})
    return observation


CANDIDATE_FIELDS=(
    "commit_seq","user_root_page_id","system_root_page_id","total_pages","store_id",
    "manifest_first_page","manifest_byte_len","manifest_entries","manifest_pages",
    "dir_root_page_id","dir_physical_count","dir_logical_count",
)


def verify(index:bytes, prior_meta_stderr:bytes, stdout:bytes, stderr:bytes)->dict:
    """Check only actual native ordinary root-record probe transcript and immutable input.

    A valid source-level candidate here is not a selected root: actual tree and
    directory validation, root closure, open/read API and Node traversal remain
    separate. Error rows are verified against the original ordered byte checks;
    unknown IO/startup errors fail closed instead of being treated as success.
    """
    contexts=prior_meta(index,prior_meta_stderr)
    physical_count=len(index)//PAGE_SIZE
    require(type(stdout) is bytes and stdout==b"" and type(stderr) is bytes and stderr,
            "different actual native root-record output streams")
    records=[]
    lines=[f"root_record_pages {physical_count}"]
    for meta in contexts:
        slot=meta["slot"]
        root_id=meta["record_page_id"]
        lines.append(f'meta {slot} true {meta["commit"]} {meta["durable"]} {root_id}')
        observation=root_observation(index,meta)
        records.append(observation)
        ok=observation["accepted"]
        lines.append(f"record {slot} {root_id} {'true' if ok else 'false'}")
        if not ok:
            lines.append(f'record_error {slot} {observation["original_error"]}')
            continue
        fields=observation["fields"]
        lines.append(f"candidate {slot} "+" ".join(str(fields[name]) for name in CANDIDATE_FIELDS))
        digest=bytes.fromhex(observation["manifest_digest"])
        require(len(digest)==32,"different actual manifest digest width")
        lines.extend(f"manifest_digest {slot} {j} {value}" for j,value in enumerate(digest))
    accepted=sum(item["accepted"] for item in records)
    done=physical_count>=2 and len(contexts)==2 and accepted>0
    # The actual original pager must close successfully. A native close
    # failure or partial/unknown output is never a substitute for this row.
    lines.append(f"root_record_summary {len(contexts)} {accepted} true")
    lines.append(f"root_record_done {'true' if done else 'false'}")
    expected=("\n".join(lines)+"\n").encode("ascii")
    if stderr!=expected:
        actual_lines=stderr.splitlines()
        expected_lines=expected.splitlines()
        mismatch=next((j for j,(a,b) in enumerate(zip(actual_lines,expected_lines)) if a!=b),
                      min(len(actual_lines),len(expected_lines)))
        raise ValueError(f"different actual root-record transcript at line {mismatch+1}; "
                         f"actual SHA256 {sha(stderr)}, independent expected SHA256 {sha(expected)}")
    require(done,"no actually accepted durable root-record candidate")
    return {"schema":"treedb-original597-native-root-record-transcript-proof/v1",
            "index_bytes":len(index),"index_sha256":sha(index),"physical_page_count":physical_count,
            "prior_meta_stderr_bytes":len(prior_meta_stderr),"prior_meta_stderr_sha256":sha(prior_meta_stderr),
            "actual_stdout_bytes":len(stdout),"actual_stdout_sha256":sha(stdout),
            "actual_stderr_bytes":len(stderr),"actual_stderr_sha256":sha(stderr),
            "actual_complete_transcript_equal":True,
            "decoded_meta_slots":len(contexts),"accepted_record_candidates":accepted,
            "pager_closed":True,"candidate_records":records,
            "selected_root_claim":False,"root_closure_validation":False,
            "database_open_claim":False,"node_traversal":False}
