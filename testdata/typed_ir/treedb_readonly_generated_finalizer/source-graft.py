#!/usr/bin/env python3
"""Pure private selected-source composition proposal; no execution entrypoint.
Only exact original readonly snippets and exact synthetic probe renames.
No file reads/writes, compiler, native, Rust, network or integration.
Caller must authenticate fresh native receipts separately before invoking.
"""
import hashlib
import re

BASE_STATIC={
  "engine/page/child_ref.go": "7dfdc51c569213a6fe2334dec56097077cc52347bbac39451286f39a298d02e2",
  "engine/page/page.go": "920204f9a331bd39db78a3d257cfd9b2b4f85f51eafe45ed2ac21e7278ac9dff",
  "engine/page/value_log.go": "d947904e44d8fbf4031448e820c05901a2b27bbf11215061211897a1c5a0f4e9",
  "engine/page/value_ptr_flags.go": "cc54e83e652c842ec4b084b4a4da56b1a8de241a71f23b8b38cfc01b05b3e205",
  "go.mod": "9ffc0dca4dbff083c4b1f29c8aa65a275ea2176efa868138ff9a7613ac1f2cf2",
  "internal/node/builder.go": "0256b6783ea7eb027fc04c99eb9836c46cf35a72a34bb8408759bae0a256a49b",
  "internal/node/internal.go": "d9839a8251ea856635f93f15fa53838924a7fc32850f3b63764df3f23d311de0",
  "internal/node/internal_prefix.go": "7762e7d89c9b0a806fa02930d2948f697f89f798aa5274dd8aad329d8496786a",
  "internal/node/leaf.go": "347506c0f13572e8378a897dbee8c6c4e703c52ec00c108f3e7d32a32af117ce",
  "internal/node/leaf_columnar.go": "fe86ffaa72f474af60f74267e86a55e31c88d22d671d3ed36924e0d3348ee5c7",
  "internal/node/leaf_prefix_v2.go": "c23f1ac75921a51ca9c9adee5ef2e62b785e699ba54f4f3c9eb693177c5a81d3",
  "internal/node/leaf_valueptr.go": "98f2c11c12cfd386409e02d5308cd7dddfa27a827a53f173175595ff2de3910f",
  "internal/node/node.go": "28c9e0e250e34eda6a69010f49de8d6cc57aad8ca88b167cfb9c1111ee68d4cb",
  "internal/node/root_bridge.go": "fd09d0e7d2b0f64577ca14b36ebfdba45ef571cad24c7f43163c74ae365dde27",
  "internal/node/search_bridge.go": "fd8897700c43f2d575446acf73abd0f25aa276f50ab49ec924ceb6188b3b1823",
  "internal/node/value_bridge.go": "338cacc7e530fb9b2dda5935a38c60e282ea0dfffe1a03e2f8e0108a6b2142d1",
  "internal/tree/combined_leaf_bridge.go": "4f06c5f54fa5231dd1f3e61427502966841faf78f65b46486b3f27259f13c81c",
  "internal/tree/combined_leaf_state.go": "33ec335d9c4ec0a5a217857be3b845990eb0c29aac836f4456215d1809f83eca"
}
FINALIZER_STATIC={
  "engine/page/page.go": "2fa8617b3ee4b5bcfa53992f41ecf7058e0a3b959e08b622bab857fe989ee63a",
  "go.mod": "9ffc0dca4dbff083c4b1f29c8aa65a275ea2176efa868138ff9a7613ac1f2cf2",
  "internal/node/node.go": "51ab7c22f9152d81c9f27ffa4d96a68c3ebf32d7e87c97bfd72a43f9c7ea81fa",
  "readonly/qualification_finalize_bridge.go": "c04674d578722ad494dc4eebdaae83eebbfd6f626a0083795b2c6d9ea8d0f161",
  "readonly/vlog_finalize_selected.go": "0f9c789458ed51c583b9e562ab5ab879318431aeb8840c1e4317e8bab74eabf2"
}
PREFIX_SHA="0def16e5f2ff4a00d7a24e995dbab0d97e1003cff19f963fd44df6e40ef54ff3"
PREFIX_LEN=1608
PROBE_PATH="qualification_finalizer_probe.go"
READONLY_PATHS=("readonly/vlog_finalize_selected.go","readonly/qualification_finalize_bridge.go")
CALL_PATTERN=rb' probe\("[A-Za-z0-9_.:-]+",(?:true|false),(?:true|false),(?:true|false),(?:true|false),"(?:\\x[0-9a-f]{2})*",(?:true|false),"(?:\\x[0-9a-f]{2})*",(?:true|false),[0-9]+\)\n'
RENAMES=((b"inputLiteral(",b"qualificationFinalizerInputLiteral(",3),
         (b"hexBytes(",b"qualificationFinalizerHexBytes(",4),
         (b"probe(",b"qualificationFinalizerProbe(",1))
OLD_ENTRY=b";combinedNativePagesProbe()}"
NEW_ENTRY=b";combinedNativePagesProbe();qualificationFinalizerNativeProbe()}"

def req(ok,why):
    if not ok:raise ValueError(why)
def sha(data):return hashlib.sha256(data).hexdigest()
def exact_once(data,old,new):
    req(data.count(old)==1,"different unique synthetic source anchor")
    return data.replace(old,new,1)
def validate_map(files,custody,static):
    req(set(files)==set(custody)==set(static)|{"main.go"},"different actual selected source closure")
    req(all(type(v) is bytes and sha(v)==custody[k] for k,v in files.items()),"different actual source receipt")
    req(all(custody[k]==v for k,v in static.items()),"changed exact selected original source")
def compose(base,base_custody,finalizer,finalizer_custody,real_rows,direct_controls):
    # Both custody maps must be obtained from independently authenticated
    # actual native proof/fillers; never infer them from untrusted literals.
    validate_map(base,base_custody,BASE_STATIC)
    validate_map(finalizer,finalizer_custody,FINALIZER_STATIC)
    req(len(base)==19 and len(finalizer)==6 and type(real_rows) is int and type(direct_controls) is int
        and real_rows==194 and direct_controls==17,"different actual prior qualified native fixture roster")
    req(base["go.mod"]==finalizer["go.mod"],"different exact selected module")
    req(base["engine/page/page.go"].count(b"\tPageSize = 4096\n")==1
        and base["engine/page/page.go"].count(b"\tPageHeaderSize = 16\n")==1
        and base["internal/node/node.go"].count(b"\tNodeHeaderSize = page.PageHeaderSize\n")==1,
        "different exact existing original page/node constants")
    for name in (b"qualificationFinalizerInputLiteral",b"qualificationFinalizerHexBytes",b"qualificationFinalizerProbe",b"qualificationFinalizerNativeProbe"):
        req(all(name not in v for k,v in base.items() if k.endswith(".go")),"synthetic name collision")
    req(all(k not in base for k in (*READONLY_PATHS,PROBE_PATH)),"source union overwrites original prior source")
    main=finalizer["main.go"];prefix=main[:PREFIX_LEN];tail=main[PREFIX_LEN:]
    req(sha(prefix)==PREFIX_SHA,"different exact actual standalone synthetic helper prefix")
    lines=tail.splitlines(keepends=True)
    req(lines[0]==b"func main(){\n" and lines[-1]==b"}\n"
        and len(lines)==real_rows+direct_controls+2 and all(re.fullmatch(CALL_PATTERN,v) for v in lines[1:-1]),
        "different independently authenticated input-only probe schedule")
    new_prefix=prefix
    for old,new,count in RENAMES:
        req(new_prefix.count(old)==count and new not in new_prefix,"different exact synthetic identifier count")
        new_prefix=new_prefix.replace(old,new)
    check_prefix=new_prefix
    for old,new,count in reversed(RENAMES):
        req(check_prefix.count(new)==count,"different inverse synthetic identifier count")
        check_prefix=check_prefix.replace(new,old)
    req(check_prefix==prefix,"synthetic helper inverse")
    new_lines=[b"func qualificationFinalizerNativeProbe(){\n"]+[b" qualificationFinalizerProbe("+v[len(b" probe("):] for v in lines[1:-1]]+[lines[-1]]
    req(b"func main(){\n"+b"".join(b" probe("+v[len(b" qualificationFinalizerProbe("):] for v in new_lines[1:-1])+new_lines[-1]==tail,
        "synthetic main probe inverse")
    result=dict(base)
    result["main.go"]=exact_once(base["main.go"],OLD_ENTRY,NEW_ENTRY)
    req(exact_once(result["main.go"],NEW_ENTRY,OLD_ENTRY)==base["main.go"],"existing source entry inverse")
    result[PROBE_PATH]=new_prefix+b"".join(new_lines)
    for k in READONLY_PATHS:result[k]=finalizer[k]
    req(len(result)==22 and sum(k.endswith(".go") for k in result)==21
        and set(result)==set(base)|set(READONLY_PATHS)|{PROBE_PATH}
        and all(result[k]==v for k,v in base.items() if k!="main.go")
        and all(result[k]==finalizer[k] for k in READONLY_PATHS),
        "original source union inverse")
    # Fresh compiler ABI/startup, native combined source comparator and
    # actual emitted source counts are not established by this function.
    return result

# Deliberately no executable main; staged source composition only.
