#!/usr/bin/env python3
"""Private pure selected source graft for the original durable scalar validators.
No compiler/native/Rust execution. Caller must bind actual native raw proof and
source maps to independent physical custody, original checkout template and
actual prior A21 inputs. Source literals contain only typed input values.
"""
import hashlib,json,copy,re
BASE_STATIC={
  "engine/page/child_ref.go": {
    "bytes": 2159,
    "sha256": "7dfdc51c569213a6fe2334dec56097077cc52347bbac39451286f39a298d02e2"
  },
  "engine/page/page.go": {
    "bytes": 1832,
    "sha256": "920204f9a331bd39db78a3d257cfd9b2b4f85f51eafe45ed2ac21e7278ac9dff"
  },
  "engine/page/value_log.go": {
    "bytes": 134,
    "sha256": "d947904e44d8fbf4031448e820c05901a2b27bbf11215061211897a1c5a0f4e9"
  },
  "engine/page/value_ptr_flags.go": {
    "bytes": 1433,
    "sha256": "cc54e83e652c842ec4b084b4a4da56b1a8de241a71f23b8b38cfc01b05b3e205"
  },
  "go.mod": {
    "bytes": 27,
    "sha256": "9ffc0dca4dbff083c4b1f29c8aa65a275ea2176efa868138ff9a7613ac1f2cf2"
  },
  "internal/node/builder.go": {
    "bytes": 396,
    "sha256": "0256b6783ea7eb027fc04c99eb9836c46cf35a72a34bb8408759bae0a256a49b"
  },
  "internal/node/internal.go": {
    "bytes": 166,
    "sha256": "d9839a8251ea856635f93f15fa53838924a7fc32850f3b63764df3f23d311de0"
  },
  "internal/node/internal_prefix.go": {
    "bytes": 12272,
    "sha256": "7762e7d89c9b0a806fa02930d2948f697f89f798aa5274dd8aad329d8496786a"
  },
  "internal/node/leaf.go": {
    "bytes": 28821,
    "sha256": "347506c0f13572e8378a897dbee8c6c4e703c52ec00c108f3e7d32a32af117ce"
  },
  "internal/node/leaf_columnar.go": {
    "bytes": 1207,
    "sha256": "fe86ffaa72f474af60f74267e86a55e31c88d22d671d3ed36924e0d3348ee5c7"
  },
  "internal/node/leaf_prefix_v2.go": {
    "bytes": 2264,
    "sha256": "c23f1ac75921a51ca9c9adee5ef2e62b785e699ba54f4f3c9eb693177c5a81d3"
  },
  "internal/node/leaf_valueptr.go": {
    "bytes": 296,
    "sha256": "98f2c11c12cfd386409e02d5308cd7dddfa27a827a53f173175595ff2de3910f"
  },
  "internal/node/node.go": {
    "bytes": 5903,
    "sha256": "28c9e0e250e34eda6a69010f49de8d6cc57aad8ca88b167cfb9c1111ee68d4cb"
  },
  "internal/node/root_bridge.go": {
    "bytes": 398,
    "sha256": "fd09d0e7d2b0f64577ca14b36ebfdba45ef571cad24c7f43163c74ae365dde27"
  },
  "internal/node/search_bridge.go": {
    "bytes": 122,
    "sha256": "fd8897700c43f2d575446acf73abd0f25aa276f50ab49ec924ceb6188b3b1823"
  },
  "internal/node/value_bridge.go": {
    "bytes": 291,
    "sha256": "338cacc7e530fb9b2dda5935a38c60e282ea0dfffe1a03e2f8e0108a6b2142d1"
  },
  "internal/tree/combined_leaf_bridge.go": {
    "bytes": 1265,
    "sha256": "4f06c5f54fa5231dd1f3e61427502966841faf78f65b46486b3f27259f13c81c"
  },
  "internal/tree/combined_leaf_state.go": {
    "bytes": 7789,
    "sha256": "33ec335d9c4ec0a5a217857be3b845990eb0c29aac836f4456215d1809f83eca"
  },
  "internal/valuelog/qualification_grouped_bridge.go": {
    "bytes": 296,
    "sha256": "bda477226f3b8e0d6183beea33698bef1f9aa2ac4632554759b79d823faffe54"
  },
  "internal/valuelog/read_grouped_batch.go": {
    "bytes": 1783,
    "sha256": "ff9dc69190d43d0263ab490471fd714280ea59d0becc3f8de39daa765f03b8c4"
  },
  "internal/valuelog/valuelog.go": {
    "bytes": 1153,
    "sha256": "dd0230cdc4c729f2c0dd8538d8d73434ede5d743ebb1d572b53ce8453bd72df3"
  },
  "internal/valuelog/vptr_summary.go": {
    "bytes": 1403,
    "sha256": "c3e11f64eedb6202321ce1853633bc2559db5894e92f5b06e17578562e2f45c5"
  },
  "readonly/qualification_finalize_bridge.go": {
    "bytes": 318,
    "sha256": "c04674d578722ad494dc4eebdaae83eebbfd6f626a0083795b2c6d9ea8d0f161"
  },
  "readonly/vlog_finalize_selected.go": {
    "bytes": 2461,
    "sha256": "0f9c789458ed51c583b9e562ab5ab879318431aeb8840c1e4317e8bab74eabf2"
  }
}
BASE_DYNAMIC={"main.go","qualification_finalizer_probe.go","qualification_grouped_probe.go"}
SCALAR_STATIC={
  "engine/page/durable_meta_v1.go": {
    "bytes": 517,
    "sha256": "a70f75d40eeb452df3e0c039a50a338451c48f2c1550eafa91b36da420f2bf02"
  },
  "engine/page/qualification_scalar_meta_bridge.go": {
    "bytes": 174,
    "sha256": "40c94257e1d8f69bd71eff0e599817ec14e5c2afcd9ac33f0468e7db5c93c063"
  },
  "internal/freelist/generation_v1_format.go": {
    "bytes": 157,
    "sha256": "8f0dd838c994bd810b17925914c5c61d4c195c2fae473458798419153f74b96d"
  },
  "internal/rootpublication/dependency_directory_v2.go": {
    "bytes": 132,
    "sha256": "e7c410bde40a3c0cb360753c1338dc28abff1207dc19028d71360fa3121c9109"
  },
  "internal/rootpublication/durable_format_v1.go": {
    "bytes": 2944,
    "sha256": "1a64e1f6755872305cc31d36cc1fbeb5f8ea248345b3e79ab281b6c8d3463f07"
  },
  "internal/rootpublication/qualification_scalar_root_bridge.go": {
    "bytes": 217,
    "sha256": "94c04f39f44c572d223cd0e78c3a62e820ca8235ce77ad990865275ddb5c14f1"
  }
}
PROBE="qualification_scalar_probe.go"
OLD_ENTRY=b";qualificationFinalizerNativeProbe();qualificationGroupedNativeProbe()}"
NEW_ENTRY=b";qualificationFinalizerNativeProbe();qualificationGroupedNativeProbe();qualificationScalarNativeProbe()}"

META=(
 ("CommitSeq",64),("DurableSeq",64),("RootRecordPageID",64),
 ("MetaProjectionDigest",32*8),("RootRecordDigest",32*8),
)
FREELIST=(("HeaderPageID",64),("GenerationID",64),("CommitSeq",64),("HighWater",64),("Digest",32*8))
MANIFEST=(("FirstPageID",64),("ByteLength",64),("EntryCount",32),("PageCount",32),("Digest",32*8))
DIRECTORY=(("RootPageID",64),("PhysicalCount",64),("LogicalCount",64))
ROOT=(
 ("CommitSeq",64),("DurableSeq",64),("UserRootPageID",64),("SystemRootPageID",64),
 ("TotalPages",64),("MaxEntryRevision",64),("AppliedCommandLSN",64),("LastCommitHeight",64),
 ("Freelist",("freelist.GenerationRefV1",FREELIST)),
 ("FreelistFreeCount",64),("FreelistRetiredCount",64),
 ("Manifest",("rootpublication.DependencyManifestRefV1",MANIFEST)),
 ("Directory",("rootpublication.DependencyDirectoryRefV2",DIRECTORY)),
 ("ParentRecordPageID",64),("ParentCommitSeq",64),
 ("ParentRecordDigest",32*8),("MetaProjectionDigest",32*8),("StoreID",64),
)
PROBE_PREFIX=b'''package main

import (
 "treedb.dev/engine/page"
 "treedb.dev/internal/freelist"
 "treedb.dev/internal/rootpublication"
)

func qualificationScalarMetaProbe(slot uint64,label string,value page.DurableMetaV1){
 e:=page.QualificationMetaValidateV1(value)
 tag:=3
 if e==nil {tag=0} else if e==page.ErrDurableMetaFormat && e!=rootpublication.ErrDurableRootRecordFormat {tag=1} else if e==rootpublication.ErrDurableRootRecordFormat {tag=2}
 println("scalar-meta",slot,label,tag)
}
func qualificationScalarRootProbe(slot uint64,label string,id uint64,value rootpublication.DurableRootRecordV1){
 e:=rootpublication.QualificationRootValidateV1(value,id)
 tag:=3
 if e==nil {tag=0} else if e==rootpublication.ErrDurableRootRecordFormat && e!=page.ErrDurableMetaFormat {tag=1} else if e==page.ErrDurableMetaFormat {tag=2}
 println("scalar-root",slot,label,id,tag)
}
func qualificationScalarNativeProbe(){
 println("scalar-sentinels",page.ErrDurableMetaFormat!=nil,rootpublication.ErrDurableRootRecordFormat!=nil,page.ErrDurableMetaFormat!=rootpublication.ErrDurableRootRecordFormat)
'''
def req(ok,why):
    if not ok:raise ValueError(why)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def once(data,old,new):
    req(data.count(old)==1,"different unique scalar source anchor")
    return data.replace(old,new,1)
def json_unique(raw):
    def pairs(items):
        result={}
        for k,v in items:
            req(k not in result,"duplicate native input key");result[k]=v
        return result
    return json.loads(raw,object_pairs_hook=pairs)
def uint(v,bits):
    req(type(v) is int and 0<=v<1<<bits,"invalid native integer width")
    return str(v)
def record_literal(value,typename,fields):
    req(type(value) is dict and set(value)=={n for n,_ in fields},"incomplete nominal native scalar record")
    parts=[]
    for name,kind in fields:
        v=value[name]
        if isinstance(kind,tuple):
            field=record_literal(v,kind[0],kind[1])
        elif kind==256:
            req(type(v) is list and len(v)==32,"invalid native digest width")
            field="[32]byte{"+",".join(uint(x,8) for x in v)+"}"
        else:
            req(kind in (32,64),"unreviewed scalar width")
            field=uint(v,kind)
        parts.append(name+":"+field)
    return typename+"{"+",".join(parts)+"}"
def physical_rows(raw,actual_raw_pin):
    # Actual physical/read-only/typed independent native gate is external.
    # The historical raw proof has 96 rows; a fresh proof may contain only
    # the exact eight selected cases, but may not invent expected outcomes.
    req(pin(raw)==actual_raw_pin,"different independent actual native raw proof")
    d=json_unique(raw)
    req(set(d)=={"IndexBytes","Slots","MetaControls","RootControls","SameOwnedFile","ValuesUnchanged"}
        and d["SameOwnedFile"] is True and d["ValuesUnchanged"] is True and
        type(d["IndexBytes"]) is int and d["IndexBytes"]>=8192 and d["IndexBytes"]%4096==0
        and type(d["Slots"]) is list and len(d["Slots"])==2,"different same-owned actual native slot proof")
    slots=d["Slots"]
    req([x["Slot"] for x in slots]==[0,1],"different actual native slot order")
    rows=[]
    for slot in slots:
        req(set(slot)=={"Slot","MetaImageSHA","RecordImageSHA","RecordPageID","MetaDecode","RecordDecode",
                       "MetaValidate","RootValidate","Meta","Root"} and
            all(type(slot[k]) is str and re.fullmatch(r"[0-9a-f]{64}",slot[k]) for k in ("MetaImageSHA","RecordImageSHA")) and
            all(slot[k]=="nil" for k in ("MetaDecode","RecordDecode","MetaValidate","RootValidate")),
            "both actual physical V1 slots required")
        i=slot["Slot"];rid=slot["RecordPageID"];meta=slot["Meta"];root=slot["Root"]
        uint(i,64);uint(rid,64)
        req(2<=rid<d["IndexBytes"]//4096 and meta["RootRecordPageID"]==rid and
            meta["CommitSeq"]==root["CommitSeq"] and meta["DurableSeq"]==root["DurableSeq"] and
            meta["MetaProjectionDigest"]==root["MetaProjectionDigest"],"different actual joined scalar values")
        record_literal(meta,"page.DurableMetaV1",META);record_literal(root,"rootpublication.DurableRootRecordV1",ROOT)
        rows += [{"Role":"meta","Slot":i,"Label":"physical","PageID":i,"Value":meta,"Result":slot["MetaValidate"]},
                 {"Role":"root","Slot":i,"Label":"physical","PageID":rid,"Value":root,"Result":slot["RootValidate"]}]
        for role,controls,original,fields,typename,want in (
            ("meta",d["MetaControls"],meta,META,"page.DurableMetaV1","meta-format"),
            ("root",d["RootControls"],root,ROOT,"rootpublication.DurableRootRecordV1","root-format"),
        ):
            [control]=[x for x in controls if x["Slot"]==i and x["Label"]=="commit-zero"]
            keys={"Slot","Label","Value","Result"}|({"PageID"} if role=="root" else set())
            req(set(control)==keys and control["Result"]==want and
                (role=="meta" or control["PageID"]==rid),"different actual direct detached control")
            changed=copy.deepcopy(original);changed["CommitSeq"]=0
            req(control["Value"]==changed,"native detached control is not exact commit-zero copy")
            record_literal(control["Value"],typename,fields)
            rows.append({"Role":role,"Slot":i,"Label":"commit-zero","PageID":i if role=="meta" else rid,
                         "Value":control["Value"],"Result":control["Result"]})
    req(len(rows)==8,"different selected direct native scalar input count")
    return rows
def probe(rows):
    req(len(rows)==8,"different input-only scalar case count")
    go=[PROBE_PREFIX];expected=["scalar-sentinels true true true\n"]
    for r in rows:
        req(set(r)=={"Role","Slot","Label","PageID","Value","Result"} and
            r["Role"] in ("meta","root") and r["Label"] in ("physical","commit-zero"),"different scalar case identity")
        slot=uint(r["Slot"],64);id=uint(r["PageID"],64);label=json.dumps(r["Label"])
        role=r["Role"]
        req(r["Result"] in ("nil",role+"-format"),"unrecognized actual native typed result")
        tag=0 if r["Result"]=="nil" else 1
        if role=="meta":
            req(r["PageID"]==r["Slot"],"different actual meta page identity")
            value=record_literal(r["Value"],"page.DurableMetaV1",META)
            go.append((" qualificationScalarMetaProbe("+slot+","+label+","+value+")\n").encode())
            expected.append(f"scalar-meta {slot} {r['Label']} {tag}\n")
        else:
            value=record_literal(r["Value"],"rootpublication.DurableRootRecordV1",ROOT)
            go.append((" qualificationScalarRootProbe("+slot+","+label+","+id+","+value+")\n").encode())
            expected.append(f"scalar-root {slot} {r['Label']} {id} {tag}\n")
    out=b"".join(go)+b"}\n"
    req(len(out)<32768 and out.count(b"\n qualificationScalarMetaProbe(")==4 and
        out.count(b"\n qualificationScalarRootProbe(")==4,"different complete compact input source")
    # Expected native direct typed rows and the independently known distinct
    # initializer guard stay OUTSIDE source; selected native comparator must
    # measure the sentinel row and match complete expected output before emit.
    return out,"".join(expected).encode()
def compose(base,base_custody,scalar,scalar_custody,raw,actual_raw_pin):
    req(set(base)==set(base_custody)==set(BASE_STATIC)|BASE_DYNAMIC and len(base)==27
        and all(type(x) is bytes and pin(x)==base_custody[k] for k,x in base.items())
        and all(base_custody[k]==p for k,p in BASE_STATIC.items()),"different exact prior A21 source custody")
    req(set(scalar)==set(scalar_custody)==set(SCALAR_STATIC) and
        all(type(x) is bytes and pin(x)==SCALAR_STATIC[k]==scalar_custody[k] for k,x in scalar.items())
        and not set(scalar)&set(base) and PROBE not in base,"different exact selected scalar source custody")
    for name in (b"qualificationScalarMetaProbe",b"qualificationScalarRootProbe",b"qualificationScalarNativeProbe"):
        req(all(name not in x for k,x in base.items() if k.endswith(".go")),"synthetic source collision")
    rows=physical_rows(raw,actual_raw_pin)
    body,expected=probe(rows)
    result=dict(base)
    result["main.go"]=once(base["main.go"],OLD_ENTRY,NEW_ENTRY)
    req(once(result["main.go"],NEW_ENTRY,OLD_ENTRY)==base["main.go"],"prior A21 main inverse")
    result.update(scalar);result[PROBE]=body
    req(set(result)==set(base)|set(scalar)|{PROBE} and len(result)==34 and
        all(result[k]==v for k,v in base.items() if k!="main.go") and
        all(result[k]==v for k,v in scalar.items()),"complete original/synthetic source union inverse")
    return result,expected,{"schema":"M_SCALAR_PRIVATE_INPUT_ONLY_SOURCE_GRAFT_V1",
        "actual_raw_native_pin":actual_raw_pin,"actual_selected_direct_rows":8,
        "derived_expected_rows":9,"expected":pin(expected),"source":{k:pin(v) for k,v in result.items()},
        "source_and_prior_main_inverse":True,"native_selected_comparator_required":True,
        "runtime_qualified":False}
# No executable entry; independent actual native/source/ABI proof is mandatory.
