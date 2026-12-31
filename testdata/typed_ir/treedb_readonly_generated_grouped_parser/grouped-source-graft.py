#!/usr/bin/env python3
"""Pure private source-map graft, no execution entry. Caller authenticates
actual original source/native receipts and exact fresh input-only case fill.
Prior helper sources and original valuelog declarations remain byte exact.
"""
import hashlib,re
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
  "readonly/qualification_finalize_bridge.go": {
    "bytes": 318,
    "sha256": "c04674d578722ad494dc4eebdaae83eebbfd6f626a0083795b2c6d9ea8d0f161"
  },
  "readonly/vlog_finalize_selected.go": {
    "bytes": 2461,
    "sha256": "0f9c789458ed51c583b9e562ab5ab879318431aeb8840c1e4317e8bab74eabf2"
  }
}
GROUPED_STATIC={
  "go.mod": {
    "bytes": 27,
    "sha256": "9ffc0dca4dbff083c4b1f29c8aa65a275ea2176efa868138ff9a7613ac1f2cf2"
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
  "shared_probe.go": {
    "bytes": 2076,
    "sha256": "7e9d25abf72876ae439889127542760b642048dbf438dd570faeac82ee3bc2d5"
  }
}
BASE_DYNAMIC={"main.go","qualification_finalizer_probe.go"}
GROUPED_ORIGINAL_CONTENT=(
 "internal/valuelog/qualification_grouped_bridge.go",
 "internal/valuelog/read_grouped_batch.go",
 "internal/valuelog/valuelog.go",
 "internal/valuelog/vptr_summary.go",
)
PROBE="qualification_grouped_probe.go"
OLD_ENTRY=b";qualificationFinalizerNativeProbe()}"
NEW_ENTRY=b";qualificationFinalizerNativeProbe();qualificationGroupedNativeProbe()}"
RENAMES=(
 (b"inputLiteral(",b"qualificationGroupedInputLiteral(",5),
 (b"hexBytes(",b"qualificationGroupedHexBytes(",2),
 (b"offsetsHex(",b"qualificationGroupedOffsetsHex(",6),
 (b"groupedProbe(",b"qualificationGroupedProbe(",1),
 (b"groupedArrayValueProbe(",b"qualificationGroupedArrayValueProbe(",1),
)
CALL=re.compile(rb' groupedProbe\("(?:\\x[0-9a-f]{2})+","(?:\\x[0-9a-f]{2})*",(?:true|false)\)\n')
COPY=re.compile(rb' groupedArrayValueProbe\("(?:\\x[0-9a-f]{2})+","(?:\\x[0-9a-f]{2})+"\)\n')
def req(x,msg):
    if not x:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def validate(files,custody,static,dynamic):
    req(set(files)==set(custody)==set(static)|set(dynamic),"different actual selected source roster")
    req(all(type(v) is bytes and pin(v)==custody[k] for k,v in files.items()),"different actual independently checked source custody")
    req(all(custody[k]==v for k,v in static.items()),"different original selected source static bytes")
def once(data,a,b):
    req(data.count(a)==1,"different unique private entry anchor");return data.replace(a,b,1)
def compose(base,base_custody,grouped,grouped_custody,real_rows,direct_controls,copy_count):
    # No native execution, caller must bind both maps to the actual independent
    # selected source/native proof and independently verified checkout identity.
    validate(base,base_custody,BASE_STATIC,BASE_DYNAMIC)
    validate(grouped,grouped_custody,GROUPED_STATIC,{"main.go"})
    req(len(base)==22 and len(grouped)==7 and base["go.mod"]==grouped["go.mod"] and (real_rows,direct_controls,copy_count)==(194,15,1),"different actual grouped source or native proof scope")
    req(all(k not in base for k in (*GROUPED_ORIGINAL_CONTENT,PROBE)),"would overwrite prior selected original source")
    for name in (*(new[:-1] for _,new,_ in RENAMES),b"qualificationGroupedNativeProbe"):
        req(all(name not in v for k,v in base.items() if k.endswith(".go")),"synthetic grouped name collision")
    shared=grouped["shared_probe.go"]
    renamed=shared
    for old,new,count in RENAMES:
        req(renamed.count(old)==count and new not in renamed,"different exact synthetic helper identifier count")
        renamed=renamed.replace(old,new)
    inv=renamed
    for old,new,count in reversed(RENAMES):
        req(inv.count(new)==count,"different inverse synthetic helper identifier count");inv=inv.replace(new,old)
    req(inv==shared,"exact synthetic grouped helper inverse")
    main=grouped["main.go"];lines=main.splitlines(keepends=True)
    req(lines[:3]==[b"package main\n",b"\n",b"func main(){\n"] and lines[-1]==b"}\n" and len(lines)==real_rows+direct_controls+copy_count+4 and all(CALL.fullmatch(line) for line in lines[3:-2]) and COPY.fullmatch(lines[-2]),"different actual input-only grouped probe call roster")
    calls=b"".join(lines[3:-1])
    req(calls.count(b"groupedProbe(")==real_rows+direct_controls and calls.count(b"groupedArrayValueProbe(")==copy_count,"different actual input-only grouped probe call count")
    renamed_calls=calls.replace(b"groupedProbe(",b"qualificationGroupedProbe(").replace(b"groupedArrayValueProbe(",b"qualificationGroupedArrayValueProbe(")
    req(renamed_calls.replace(b"qualificationGroupedProbe(",b"groupedProbe(").replace(b"qualificationGroupedArrayValueProbe(",b"groupedArrayValueProbe(")==calls,"exact synthetic input call inverse")
    body=b"func qualificationGroupedNativeProbe(){\n"+renamed_calls+b"}\n"
    req(shared.endswith(b"\n") and body.endswith(b"}\n"),"different synthetic source boundary")
    result=dict(base)
    result["main.go"]=once(base["main.go"],OLD_ENTRY,NEW_ENTRY)
    req(once(result["main.go"],NEW_ENTRY,OLD_ENTRY)==base["main.go"],"prior entry byte inverse")
    result[PROBE]=renamed+b"\n"+body
    req(result[PROBE][:len(renamed)]==renamed and result[PROBE][len(renamed):]==b"\n"+body,"synthetic composition inverse")
    for k in GROUPED_ORIGINAL_CONTENT:result[k]=grouped[k]
    req(len(result)==27 and sum(k.endswith(".go") for k in result)==26 and set(result)==set(base)|set(GROUPED_ORIGINAL_CONTENT)|{PROBE} and all(result[k]==v for k,v in base.items() if k!="main.go") and all(result[k]==grouped[k] for k in GROUPED_ORIGINAL_CONTENT),"complete original source union inverse")
    return result
# No executable main; actual provenance/ABI/native source comparator external.
