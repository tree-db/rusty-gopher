#!/usr/bin/env python3
"""One exact pinned original encoder immediate checked source census.

No encoder IR/emission/runtime/application authority. The callback body is
source-observed by closure depth, and all external or unresolved boundaries
remain explicit. The general shared source-census workflow is reused.
"""
import copy
from pathlib import Path
import runpy
import sys

ROOT="go.func/v1:treedb.dev/internal/valuelog#encodeLeafValuePtrSummaryTo"
ROOT_SIGNATURE="func(dst []byte, records []treedb.dev/internal/valuelog.Record) ([]byte, bool)"
OWNER="treedb.dev/internal/valuelog"
ORIGINAL="internal/valuelog/vptr_summary.go"
DECL_START,DECL_END=5501,8316
DECL_SHA="862f44a403f29e7d925bccf46056e1cba68bbf575f7f412d3cefa25a32e2b9c2"
BODY_SHA="1db68922cf0fe2c7db0dbc51da1ef29fbd9e9f57567da6d15457b85207317c1a"
DECL_BLOB="e0179ac9866aa6cc15e8c5d6c90308bbd1b96917"
SOURCE_SHA="912da1c1cfa8077cecf6336849b09ee5135d139a2703a0b446c2da3177396b04"
SOURCE_BLOB="0b2720966b72bc39300b9f573d246348a455c1a4"
COMMAND="cmd/rg-valuelog-summary-encoder-root-cut-probe/main.go"
COMMAND_BYTES=b"""package main
import "treedb.dev/internal/valuelog"
func main() { _, _ = valuelog.RGValuePtrSummaryEncoderRootCutProbe(nil,nil) }
"""
WRAPPER="internal/valuelog/rg_value_ptr_summary_encoder_root_cut_probe.go"
WRAPPER_BYTES=b"""package valuelog
func RGValuePtrSummaryEncoderRootCutProbe(dst []byte, records []Record) ([]byte, bool) {
    return encodeLeafValuePtrSummaryTo(dst,records)
}
"""
STOCK_SOURCE_PINS={
 "encoding/binary/binary.go":"fc4fab16ee184c5eaafb75c2e2b8728c9dd04228f96ec8d394c9d3110f9c91df",
 "slices/sort.go":"e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df",
 "slices/slices.go":"8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf",
}
EXPECTED=[
    (5585,5597,b"len(records)","len"),
    (5606,5618,b"len(records)","len"),
    (5902,5929,b"templ.IsEncodedPayload(val)","templ.IsEncodedPayload"),
    (5985,6014,b"HasCompactLeafLogPayload(val)","HasCompactLeafLogPayload"),
    (6044,6092,b"decodeCompactLeafLogPayloadTo(val, expanded[:0])","decodeCompactLeafLogPayloadTo"),
    (6125,6133,b"len(dec)","len"),
    (6211,6219,b"len(val)","len"),
    (6301,6328,b"node.NewNodeView(leafBytes)","node.NewNodeView"),
    (6334,6342,b"n.Type()","n.Type"),
    (6431,6655,b"n.ForEachLeafValuePtr(func(ptr page.ValuePtr) error {\n\t\t\tif !page.IsValueLogFileID(ptr.FileID) {\n\t\t\t\treturn nil\n\t\t\t}\n\t\t\tleafPtrs = append(leafPtrs, ptr)\n\t\t\tdistinctFiles = append(distinctFiles, ptr.FileID)\n\t\t\treturn nil\n\t\t})","n.ForEachLeafValuePtr"),
    (6492,6525,b"page.IsValueLogFileID(ptr.FileID)","page.IsValueLogFileID"),
    (6562,6583,b"append(leafPtrs, ptr)","append"),
    (6603,6636,b"append(distinctFiles, ptr.FileID)","append"),
    (6704,6717,b"len(leafPtrs)","len"),
    (6746,6759,b"len(leafPtrs)","len"),
    (6816,6877,b"append(entries, rawEntry{subIndex: uint8(i), ptrs: leafPtrs})","append"),
    (6851,6859,b"uint8(i)","uint8"),
    (6893,6906,b"len(leafPtrs)","len"),
    (6932,6944,b"len(entries)","len"),
    (6976,7002,b"slices.Sort(distinctFiles)","slices.Sort"),
    (7020,7049,b"slices.Compact(distinctFiles)","slices.Compact"),
    (7054,7072,b"len(distinctFiles)","len"),
    (7081,7099,b"len(distinctFiles)","len"),
    (7182,7200,b"len(distinctFiles)","len"),
    (7207,7219,b"len(entries)","len"),
    (7312,7320,b"cap(dst)","cap"),
    (7338,7356,b"make([]byte, need)","make"),
    (7433,7452,b"uint8(len(entries))","uint8"),
    (7439,7451,b"len(entries)","len"),
    (7454,7521,b"binary.LittleEndian.PutUint16(dst[2:4], uint16(len(distinctFiles)))","binary.LittleEndian.PutUint16"),
    (7494,7520,b"uint16(len(distinctFiles))","uint16"),
    (7501,7519,b"len(distinctFiles)","len"),
    (7594,7643,b"binary.LittleEndian.PutUint32(dst[off:off+4], id)","binary.LittleEndian.PutUint32"),
    (7713,7781,b"binary.LittleEndian.PutUint16(dst[off+1:off+3], uint16(len(e.ptrs)))","binary.LittleEndian.PutUint16"),
    (7761,7780,b"uint16(len(e.ptrs))","uint16"),
    (7768,7779,b"len(e.ptrs)","len"),
    (7864,7910,b"slices.BinarySearch(distinctFiles, ptr.FileID)","slices.BinarySearch"),
    (7981,8043,b"binary.LittleEndian.PutUint16(dst[off:off+2], uint16(fileIdx))","binary.LittleEndian.PutUint16"),
    (8027,8042,b"uint16(fileIdx)","uint16"),
    (8047,8107,b"binary.LittleEndian.PutUint64(dst[off+2:off+10], ptr.Offset)","binary.LittleEndian.PutUint64"),
    (8111,8172,b"binary.LittleEndian.PutUint32(dst[off+10:off+14], ptr.Length)","binary.LittleEndian.PutUint32"),
    (8221,8244,b"crc.Checksum(dst[:off])","crc.Checksum"),
    (8246,8296,b"binary.LittleEndian.PutUint32(dst[off:off+4], sum)","binary.LittleEndian.PutUint32"),
]
CUTS={
  "go.func/v1:treedb.dev/internal/template#IsEncodedPayload": {
    "id": "go.func/v1:treedb.dev/internal/template#IsEncodedPayload",
    "function": "IsEncodedPayload",
    "role": "function",
    "go_file": "internal/template/codec.go",
    "go_start": 450,
    "go_end": 649,
    "go_file_blob": "9fa99b29605f587398f8c7502d283eeefa5d853f",
    "go_sha256": "59295e7d0385f0767c732904343e6dfd8ebe5010054d58ec045a47b7f34885b3",
    "declaration_sha256": "5164ab2f3c3589abefe92cf8f9f0410fff6f455f27de63494c8d8aa5ddd5edd5",
    "body_sha256": "356732dfb10c8cc1b0da52d41e2ade169829a6f14a7d4f66980d4753bd088734",
    "go_signature": "func(payload []byte) bool"
  },
  "go.func/v1:treedb.dev/internal/valuelog#HasCompactLeafLogPayload": {
    "id": "go.func/v1:treedb.dev/internal/valuelog#HasCompactLeafLogPayload",
    "function": "HasCompactLeafLogPayload",
    "role": "function",
    "go_file": "internal/valuelog/leaf_page_payload.go",
    "go_start": 373,
    "go_end": 577,
    "go_file_blob": "ec7650216afbc1ba974e89ea97288b06260e6727",
    "go_sha256": "bf934c660aa0c47fed09ce92d5e268fa54d3f39752bcb8da0850032520fa847a",
    "declaration_sha256": "058329aa695ca7257b39f0ca027ef37fb9531a554eaadbb21f48457020477839",
    "body_sha256": "45034f7e82c7db5e1c85de5a99cefdb4ff03373afb03b55f2ea4fce798e490f8",
    "go_signature": "func(payload []byte) bool"
  },
  "go.func/v1:treedb.dev/internal/valuelog#decodeCompactLeafLogPayloadTo": {
    "id": "go.func/v1:treedb.dev/internal/valuelog#decodeCompactLeafLogPayloadTo",
    "function": "decodeCompactLeafLogPayloadTo",
    "role": "function",
    "go_file": "internal/valuelog/leaf_page_payload.go",
    "go_start": 4663,
    "go_end": 5538,
    "go_file_blob": "ec7650216afbc1ba974e89ea97288b06260e6727",
    "go_sha256": "bf934c660aa0c47fed09ce92d5e268fa54d3f39752bcb8da0850032520fa847a",
    "declaration_sha256": "d6d91aba8aa0ae47cc954a6c1d8f9ee748315d415a897f3b464ccffb64f54e71",
    "body_sha256": "bae75a2a0a9b93068c11287bddbde59d9ca5a42339e63c4597b6007a762dfcac",
    "go_signature": "func(payload []byte, dst []byte) ([]byte, bool, bool, error)"
  },
  "go.func/v1:treedb.dev/internal/node#NewNodeView": {
    "id": "go.func/v1:treedb.dev/internal/node#NewNodeView",
    "function": "NewNodeView",
    "role": "function",
    "go_file": "internal/node/node.go",
    "go_start": 4625,
    "go_end": 4848,
    "go_file_blob": "19d2e66ed14bf807759a152419c17c4abf7fd0e1",
    "go_sha256": "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",
    "declaration_sha256": "050b3d39ab0f5e1ee4f47f08baacdffdd9c92e88aac83f51574c88753998c019",
    "body_sha256": "09058b409edd02af1bda1ada26d6da4e88ac9a4721387d3de54c674c35859403",
    "go_signature": "func(data []byte) treedb.dev/internal/node.Node"
  },
  "go.method/v1:treedb.dev/internal/node#Node.Type": {
    "id": "go.method/v1:treedb.dev/internal/node#Node.Type",
    "function": "Type",
    "role": "method",
    "go_file": "internal/node/node.go",
    "go_start": 6934,
    "go_end": 6989,
    "go_file_blob": "19d2e66ed14bf807759a152419c17c4abf7fd0e1",
    "go_sha256": "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",
    "declaration_sha256": "77f7e506adb48e0bb2893da311dcb43ab81480cafe75e0284d64950fe1861cd6",
    "body_sha256": "b50f8d1bf4ac7dfed3ec670d94c2c33b54c916d40e358a9e52fc31f66ffd0420",
    "go_signature": "func() treedb.dev/engine/page.PageType"
  },
  "go.method/v1:treedb.dev/internal/node#Node.ForEachLeafValuePtr": {
    "id": "go.method/v1:treedb.dev/internal/node#Node.ForEachLeafValuePtr",
    "function": "ForEachLeafValuePtr",
    "role": "method",
    "go_file": "internal/node/leaf.go",
    "go_start": 27296,
    "go_end": 29855,
    "go_file_blob": "913593ff4c8dfe486f62f51879f3d9b9e090bce6",
    "go_sha256": "a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0",
    "declaration_sha256": "76cfdaf92936a25c6d34be1ef8efed7406fcc5ec69f33ed96eb5e684937745c2",
    "body_sha256": "bab7b5ef1632a461af398952ddf2ec4acfedc2cf5664876e3793d685c310bdff",
    "go_signature": "func(fn func(treedb.dev/engine/page.ValuePtr) error) error"
  },
  "go.func/v1:treedb.dev/engine/page#IsValueLogFileID": {
    "id": "go.func/v1:treedb.dev/engine/page#IsValueLogFileID",
    "function": "IsValueLogFileID",
    "role": "function",
    "go_file": "engine/page/value_log.go",
    "go_start": 139,
    "go_end": 215,
    "go_file_blob": "ab4b274c28c386ede931f045b0a6dafb9d8bd70c",
    "go_sha256": "5daa429d4be36177e181de4a8cf10bab96fa8bd39d852b53de53c422dbfb9e03",
    "declaration_sha256": "4d241aea81b5f6e05e86dc8e2f6d38a92f3ed825d4f15bc96600ccfbddccb242",
    "body_sha256": "f12643e3f2168f31079a69f41168d423701e58fea08e2147c36299b462388059",
    "go_signature": "func(id uint32) bool"
  },
  "go.func/v1:treedb.dev/internal/crc#Checksum": {
    "id": "go.func/v1:treedb.dev/internal/crc#Checksum",
    "function": "Checksum",
    "role": "function",
    "go_file": "internal/crc/crc.go",
    "go_start": 1580,
    "go_end": 1768,
    "go_file_blob": "4f8d062a4b6744524306d250d1af62c15fe0eae6",
    "go_sha256": "77d1807753b55aaa2cee24f77d68b2a04b8763908762c03aea3e3ea80bfde8e2",
    "declaration_sha256": "4595eb669c87f3478089865b44ded461c8b8dee52e92c9b2fcae970ab0cac899",
    "body_sha256": "253bb65f3f9885bca53a7144756dc76ed97ad88a388966ef8aa21d991c4f34ad",
    "go_signature": "func(data []byte) uint32"
  }
}
DIRECT={
 "templ.IsEncodedPayload":"go.func/v1:treedb.dev/internal/template#IsEncodedPayload",
 "HasCompactLeafLogPayload":"go.func/v1:treedb.dev/internal/valuelog#HasCompactLeafLogPayload",
 "decodeCompactLeafLogPayloadTo":"go.func/v1:treedb.dev/internal/valuelog#decodeCompactLeafLogPayloadTo",
 "node.NewNodeView":"go.func/v1:treedb.dev/internal/node#NewNodeView",
 "n.Type":"go.method/v1:treedb.dev/internal/node#Node.Type",
 "n.ForEachLeafValuePtr":"go.method/v1:treedb.dev/internal/node#Node.ForEachLeafValuePtr",
 "page.IsValueLogFileID":"go.func/v1:treedb.dev/engine/page#IsValueLogFileID",
 "crc.Checksum":"go.func/v1:treedb.dev/internal/crc#Checksum",
}
NODE_SELECTION={"n.Type":[83],"n.ForEachLeafValuePtr":[41]}
ENDIAN={"binary.LittleEndian.PutUint16":[1],"binary.LittleEndian.PutUint32":[4],"binary.LittleEndian.PutUint64":[7]}
SORT={"slices.Sort","slices.Compact","slices.BinarySearch"}
BUILTINS={"len","cap","append","make"}
CONVERSIONS={"uint8","uint16"}
NESTED={6492,6562,6603}

def checked_focus(ns,checked,receipt,source,pins):
    need,sha,blob,under=(ns[k] for k in ("need","sha","git_blob","under"))
    root=ns["checked_original_declaration"](checked["packages"],receipt)
    f=checked.get("focused_source_calls")
    need(isinstance(f,dict) and f.get("schema")=="go2rust-archive-diagnostic-focused-source-calls/v1" and f.get("root")==ROOT and
         f.get("root_cuts_only") is True and f.get("complete_direct_static_census") is False and
         not f.get("local_body_requested") and not f.get("local_body") and not f.get("root_observation") and not f.get("root_cut_local_ir"),
         "different explicit encoder source-only immediate root focus")
    bodies,sites,cutrows=f.get("bodies"),f.get("sites"),f.get("cut_declarations",[])
    need(isinstance(bodies,list) and isinstance(sites,list) and isinstance(cutrows,list) and len(bodies)<=1 and
         len(sites)<=2048 and len(cutrows)<=len(sites),"different bounded actual encoder focused rows")
    for k,limit in (("indexed_owners",32),("indexed_declarations",4096),("visited_nodes",100000)):
        need(type(f.get(k)) is int and 0<=f[k]<=limit,"different actual bounded encoder census")
    if not f.get("complete_root_cut_census",False):
        need(f.get("status") in ("incomplete","root_unavailable") and isinstance(f.get("failure"),str) and f["failure"] and
             not bodies and not sites and not cutrows,"different honest incomplete encoder focus")
        return {"complete":False,"status":f["status"],"reason":f["failure"],"root_independently_source_checked":root is not None}
    need(root is not None and bodies==[root] and f.get("status")=="complete_root_cut_census" and not f.get("failure") and
         len(sites)==len(EXPECTED)==43,"different complete actual encoder root source call roster")
    raw=under(source,ORIGINAL).read_bytes()
    need(len(raw)==17624 and blob(raw)==SOURCE_BLOB and sha(raw)==SOURCE_SHA and pins.get(ORIGINAL)==SOURCE_SHA,"different original selected encoder bytes")
    need(sha(raw[DECL_START:DECL_END])==DECL_SHA and sha(raw[raw.index(b"{",DECL_START):DECL_END])==BODY_SHA,"different exact encoder declaration/body bytes")
    owners={}
    for pkg in checked["packages"]:
        name=pkg.get("package")
        need(isinstance(name,str) and name and name not in owners,"different unique checked owner roster")
        owners[name]=pkg
    # Authenticate every original potential local cut's source bytes,
    # separately from whether its actual checked owner is available.
    for ident,want in CUTS.items():
        data=under(source,want["go_file"]).read_bytes()
        decl=data[want["go_start"]:want["go_end"]]
        need(blob(data)==want["go_file_blob"] and sha(data)==want["go_sha256"] and pins.get(want["go_file"])==want["go_sha256"] and
             sha(decl)==want["declaration_sha256"] and sha(decl[decl.index(b"{"):])==want["body_sha256"],
             "different exact pinned original encoder potential cut declaration")
    resolved=set();observed=[];counts={};boundaries={};nested=[]
    for item,(start,end,data,name) in zip(sites,EXPECTED):
        s=item.get("site",{});boundary=item.get("boundary","")
        need(s.get("owner")==ROOT and s.get("go_file")==ORIGINAL and s.get("go_sha256")==SOURCE_SHA and
             s.get("go_start")==start and s.get("go_end")==end and raw[start:end]==data and s.get("call_sha256")==sha(data) and
             s.get("invocation")=="call","different exact ordered encoder source call")
        depth=1 if start in NESTED else 0
        need(s.get("closure_depth",0)==depth,"different exact original encoder callback ancestry")
        if depth:nested.append(item)
        if name in DIRECT:
            ident=DIRECT[name];want=CUTS[ident]
            owner=ident.split(":",1)[1].split("#",1)[0]
            pkg=owners.get(owner)
            need(s.get("target_package")==owner and s.get("target_name")==want["function"] and not s.get("generic"),
                 "different actual encoder direct callable source identity")
            if name in NODE_SELECTION:
                need(s.get("receiver")=="treedb.dev/internal/node.Node" and s.get("selection")==NODE_SELECTION[name] and not s.get("selection_indirect"),
                     "different exact original Node method selection")
            else:
                need(not s.get("receiver") and not s.get("selection") and not s.get("selection_indirect"),"different direct function selection metadata")
            if pkg is None:
                need(s.get("kind")=="opaque_callable" and boundary=="opaque_package" and not s.get("target"),"different explicit absent-owner encoder cut boundary")
            elif pkg.get("status")!="source_typechecked":
                need(s.get("kind")=="direct_"+want["role"] and boundary=="selected_owner_unavailable" and not s.get("target"),"different explicit unavailable-owner encoder cut boundary")
            else:
                need(s.get("kind")=="direct_"+want["role"] and s.get("target")==ident and
                     boundary==("nested_closure" if depth else "explicit_root_cut"),"different exact checked encoder direct cut target")
                resolved.add(ident)
        elif name in ENDIAN:
            need(s.get("kind")=="opaque_callable" and boundary=="opaque_package" and s.get("target_package")=="encoding/binary" and
                 s.get("target_name")==name.rsplit(".",1)[1] and s.get("receiver")=="encoding/binary.littleEndian" and
                 s.get("selection")==ENDIAN[name] and not s.get("selection_indirect") and not s.get("generic") and not s.get("target"),
                 "different exact canonical selected endian source boundary")
        elif name in SORT:
            need(s.get("kind")=="opaque_callable" and boundary=="opaque_package" and s.get("target_package")=="slices" and
                 s.get("target_name")==name.rsplit(".",1)[1] and s.get("generic") is True and
                 not s.get("receiver") and not s.get("selection") and not s.get("selection_indirect") and not s.get("target"),
                 "different exact canonical generic slices source boundary")
        elif name in BUILTINS or name in CONVERSIONS:
            kind="builtin" if name in BUILTINS else "conversion"
            need(s.get("kind")==kind and (s.get("target_name")==name if kind=="builtin" else not s.get("target_name")) and boundary==("nested_closure" if depth else "") and
                 not s.get("target_package") and not s.get("target") and not s.get("receiver") and not s.get("selection") and not s.get("generic"),
                 "different exact checked encoder builtin/conversion source")
        else:raise ns["ProbeError"]("unregistered original encoder source call")
        counts[s["kind"]]=counts.get(s["kind"],0)+1
        boundaries[boundary]=boundaries.get(boundary,0)+1
        observed.append(item)
    need(len(nested)==3 and [row["site"]["go_start"] for row in nested]==sorted(NESTED) and
         sha(raw[6453:6654])=="6e438a54cae757fa2f7eb1a4036926358f3f9c360357acd59eafdc74bfcd664f",
         "different complete callback source subcensus")
    need([r.get("id") for r in cutrows]==sorted(resolved),"different complete actual resolved encoder cut roster")
    for cut in cutrows:
        ident=cut["id"];want=CUTS[ident];owner=ident.split(":",1)[1].split("#",1)[0]
        matches=[(pkg,row) for pkg in checked["packages"] for row in pkg.get("declarations",[]) if row.get("id")==ident]
        need(len(matches)==1 and matches[0][0].get("package")==owner and matches[0][0].get("status")=="source_typechecked",
             "different independently checked encoder containing cut owner")
        need(matches[0][1]==cut,"different exact repeated actual encoder cut row")
        need(all(cut.get(k)==v for k,v in want.items() if k!="go_file_blob") and cut.get("status")=="source_checked_unprobed" and cut.get("generic") is False,
             "different independently pinned checked encoder cut signature/source")
    # Same-owner compact payload cut must be available in a complete
    # independently checked root. Other selected-owner limitations are
    # retained as explicit reported boundaries, not made into fake cuts.
    need(DIRECT["HasCompactLeafLogPayload"] in resolved and DIRECT["decodeCompactLeafLogPayloadTo"] in resolved,
         "different exact original same-owner encoder cut availability")
    unavailable=sorted(set(CUTS)-resolved)
    need(sum(counts.values())==43 and counts.get("builtin")==20 and counts.get("conversion")==5 and
         sum(1 for row in observed if row["site"].get("target_package") in ("encoding/binary","slices"))==10,
         "different complete independent encoder source category census")
    return {"complete":not unavailable,"source_site_census_complete":True,
            "status":"selected_owner_unavailable" if unavailable else f["status"],"root_independently_source_checked":True,"root_signature":ROOT_SIGNATURE,
            "bodies":1,"sites":len(sites),"counts":counts,"boundaries":boundaries,"root_calls":observed,
            "callback_source_rows":nested,"callback_literal_source":{"go_start":6453,"go_end":6654,"sha256":"6e438a54cae757fa2f7eb1a4036926358f3f9c360357acd59eafdc74bfcd664f","capture_execution_qualified":False},"checked_cut_declarations":cutrows,"resolved_cut_count":len(resolved),
            "unavailable_potential_cuts":unavailable,"transitive_graph_complete":False,
            "local_ir_authority":False,"emission_authority":False,"startup_authority":False,"application_authority":False}

def matcher(ns,checked,receipt,source,pins):
    need,ProbeError=ns["need"],ns["ProbeError"]
    actual=checked_focus(ns,checked,receipt,source,pins)
    if not actual.get("source_site_census_complete",False):return actual
    def refused(mutate,why):
        changed=copy.deepcopy(checked);f=changed["focused_source_calls"]
        mutate(changed,f)
        try:checked_focus(ns,changed,receipt,source,pins)
        except ProbeError as exc:
            need(str(exc)==why,"different exact copied encoder control boundary: "+str(exc));return True
        raise ProbeError("incorrect copied encoder source receipt accepted")
    def wrong_order(c,f):f["sites"][0],f["sites"][1]=f["sites"][1],f["sites"][0]
    def wrong_depth(c,f):next(s["site"] for s in f["sites"] if s["site"]["go_start"]==6492)["closure_depth"]=0
    def wrong_generic(c,f):next(s["site"] for s in f["sites"] if s["site"]["go_start"]==6976)["generic"]=False
    def wrong_endian(c,f):next(s["site"] for s in f["sites"] if s["site"]["go_start"]==8047)["selection"]=[4]
    def wrong_node(c,f):next(s["site"] for s in f["sites"] if s["site"]["go_start"]==6431)["selection"]=[44]
    def wrong_signature(c,f):
        ident=DIRECT["HasCompactLeafLogPayload"]
        row=next(row for pkg in c["packages"] for row in pkg.get("declarations",[]) if row.get("id")==ident)
        cut=next(x for x in f["cut_declarations"] if x.get("id")==ident)
        row["go_signature"]=cut["go_signature"]="func(payload []uint16) bool"
    def wrong_owner(c,f):
        ident=DIRECT["HasCompactLeafLogPayload"]
        origin=next(pkg for pkg in c["packages"] if any(row.get("id")==ident for row in pkg.get("declarations",[])))
        other=next(pkg for pkg in c["packages"] if pkg.get("package")!=OWNER and pkg.get("status")=="source_typechecked")
        row=next(row for row in origin["declarations"] if row.get("id")==ident)
        origin["declarations"].remove(row);other.setdefault("declarations",[]).append(row)
    actual["receipt_controls"]={
        "source_call_order":refused(wrong_order,"different exact ordered encoder source call"),
        "callback_ancestry":refused(wrong_depth,"different exact original encoder callback ancestry"),
        "generic_stock":refused(wrong_generic,"different exact canonical generic slices source boundary"),
        "endian_selection":refused(wrong_endian,"different exact canonical selected endian source boundary"),
        "node_selection":refused(wrong_node,"different exact original Node method selection"),
        "same_forged_signature_both_rows":refused(wrong_signature,"different independently pinned checked encoder cut signature/source"),
        "containing_owner":refused(wrong_owner,"different independently checked encoder containing cut owner"),
    }
    return actual

if __name__=="__main__":
    ns=runpy.run_path(str(Path(__file__).resolve(strict=True).parent/"retained-root-cut-source-census-support.py"))
    sys.exit(ns["run_source_census"]({
        "root_id":ROOT,"root_role":"function","root_signature":ROOT_SIGNATURE,"decl_start":DECL_START,"decl_end":DECL_END,
        "decl_sha256":DECL_SHA,"body_sha256":BODY_SHA,"decl_blob":DECL_BLOB,
        "command":COMMAND,"command_bytes":COMMAND_BYTES,"wrapper":WRAPPER,"wrapper_bytes":WRAPPER_BYTES,
        "sites":[row[:3] for row in EXPECTED],"cuts":CUTS,"stock_source_pins":STOCK_SOURCE_PINS,
        "outcome_prefix":"original_summary_encoder","compiler_parent":"9cca7e2ed1d54b735a1263b77f2d6e4a07e38326",
        "observe_root":False,"emit_root":False,"report_schema":"rg-fresh-original-valuelog-summary-encoder-root-cut/v1",
    },matcher))
