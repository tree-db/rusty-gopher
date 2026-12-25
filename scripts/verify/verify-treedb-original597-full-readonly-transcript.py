#!/usr/bin/env python3
"""Independent full original 597-key readonly fixture transcript checker.

The expected values are derived only from the exact historical writer
reference, never from the current native/translated reader output. No Go
or Rust program is executed by this checker.
"""
import hashlib
import json

REFERENCE_PIN=(316975,"7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd")
KEY_SOURCE_PIN=(10669,"2fdad4bf82e03ae440fbf840a3eaa623c5ae1216a7960a1b111ce2bdb8a33eaa")
EXPECTED_TRANSCRIPT_PIN=(2013481,"ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363")
MISSES=(b"",b"0000",b"alpha/9999",b"zzz/missing",b"alpha/0005",b"beta/0042",b"gamma/0199")
DELETES=set(MISSES[-3:])

def req(ok, reason):
    if not ok:
        raise ValueError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def reference_rows(raw):
    req((len(raw),sha(raw))==REFERENCE_PIN,"different exact original writer oracle")
    lines=raw.split(b"\n")
    req(len(lines)==599 and lines[0]==b"TREEDB_ORIGINAL_597_REFERENCE_V1\t597" and lines[-1]==b"",
        "different exact original 597 writer reference envelope")
    rows=[]
    prior=None
    for line in lines[1:-1]:
        fields=line.split(b"\t")
        req(len(fields)==3 and fields[2]==b"0","different original nonnil live-value ownership")
        key,value=(bytes.fromhex(x.decode("ascii")) for x in fields[:2])
        req(key and key.hex().encode()==fields[0] and value.hex().encode()==fields[1]
            and (prior is None or prior<key),"different exact canonical sorted writer row")
        rows.append((key,value))
        prior=key
    wanted=sorted(("%s/%04d"%(prefix,i)).encode("ascii") for prefix in ("alpha","beta","gamma")
        for i in range(200) if ("%s/%04d"%(prefix,i)).encode("ascii") not in DELETES)
    req([k for k,_ in rows]==wanted and len(rows)==597 and sum(not v for _,v in rows)==149,
        "different exact original surviving key/empty-value roster")
    return rows

def key_source(raw):
    # Actual sorted key list from the frozen writer. Values are not
    # serialized into the native/translated observer source.
    rows=reference_rows(raw)
    lines=['package main','',
           '// Derived mechanically from the exact retained writer key roster; no values.',
           'var liveKeys = [...]string{']
    for key,_ in rows:
        lines.append('    '+json.dumps(key.decode("ascii"),ensure_ascii=True)+',')
    lines.extend(['}',''])
    source='\n'.join(lines).encode("ascii")
    req((len(source),sha(source))==KEY_SOURCE_PIN,"different independently reconstructed key-only source")
    return source

def expected_transcript(raw):
    rows=reference_rows(raw)
    beta=[(k,v) for k,v in rows if b"beta/"<=k<b"beta0"]
    req(len(beta)==199 and all(k.startswith(b"beta/") for k,_ in beta),
        "different exact original half-open beta prefix roster")
    lines=[]
    def row(*fields):
        lines.append(b" ".join(fields))
    def hx(value):
        return value.hex().encode("ascii")
    for verify in (b"true",b"false"):
        row(b"reader_open",verify,b"true")
        for key,value in rows:
            row(b"point",verify,hx(key),hx(value),b"true",b"true")
        for key in MISSES:
            row(b"miss",verify,hx(key),b"true",b"false")
        for tag,items,keys_only in (
            (b"forward",rows,False),(b"prefix_forward",beta,True),
            (b"reverse",list(reversed(rows)),False),(b"prefix_reverse",list(reversed(beta)),True)):
            for key,value in items:
                if keys_only:
                    row(b"scan_key",verify,tag,hx(key))
                else:
                    row(b"scan_row",verify,tag,hx(key),hx(value))
            row(b"scan_done",verify,tag,str(len(items)).encode("ascii"),b"true",b"true")
        row(b"reader_closed",verify,b"true",b"true",b"true",b"true",b"true")
    row(b"reader_done",b"true")
    body=b"\n".join(lines)+b"\n"
    req((len(body),sha(body))==EXPECTED_TRANSCRIPT_PIN,"different independently reconstructed full expected transcript")
    return body

def verify(reference,stdout,stderr,exit_status):
    req(type(exit_status) is int and exit_status==0 and stdout==b"",
        "different actual complete local readonly process status/stdout")
    expected=expected_transcript(reference)
    if stderr!=expected:
        want=expected.split(b"\n")
        got=stderr.split(b"\n")
        first=next((i for i,(a,b) in enumerate(zip(want,got),1) if a!=b),min(len(want),len(got))+1)
        raise ValueError("actual reader differs from exact independent writer-derived transcript at line "+
            str(first)+" (expected "+str(len(want)-1)+" rows, actual "+str(len(got)-1)+
            "; expected sha256 "+sha(expected)+", actual "+sha(stderr)+")")
    rows=reference_rows(reference)
    return {"schema":"treedb-original597-full-local-readonly-transcript/v1",
        "writer_reference_sha256":sha(reference),"actual_stdout_sha256":sha(stdout),
        "actual_stderr_sha256":sha(stderr),"actual_stderr_bytes":len(stderr),
        "actual_transcript_rows":len(stderr.splitlines()),"actual_complete_transcript_equal":True,
        "distinct_live_keys":len(rows),"actual_checksum_profiles":[True,False],
        "point_get_has_per_profile":597,"missing_get_has_per_profile":7,
        "full_forward_rows_per_profile":597,"full_reverse_rows_per_profile":597,
        "prefix_forward_rows_per_profile":199,"prefix_reverse_rows_per_profile":199,
        "actual_close_calls_per_profile":2,"actual_closed_api_rejections_per_profile":3,
        "actual_database_open":True,"actual_remote_segments":False,
        "prior_native_or_writer_execution_by_checker":False}
