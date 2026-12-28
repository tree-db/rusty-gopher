#!/usr/bin/env python3
"""Pure retained original Node metadata source/ABI/effect custody.
No original compiler/native/Rust execution, no unavailable old CFG grant.
"""
import argparse,copy,hashlib,importlib.util,json,re,sys
from pathlib import Path

previous=Path(__file__).with_name("measure-prior-meta-emitted-records.py")
raw=previous.read_bytes()
if previous.is_symlink() or hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()!="247f5180dcc5db8206a91e59df5264beedfcee5b":
    raise ValueError("different exact qualified prior pure measurement helper")
spec=importlib.util.spec_from_file_location("exact_prior_meta_record_measurement",previous)
if spec is None or spec.loader is None:raise ValueError("missing prior pure measurement helper")
old=importlib.util.module_from_spec(spec);spec.loader.exec_module(old)
need,sha,pin=old.need,old.sha,old.pin
EXPECTED_FILES={
    "internal/node/leaf.go":(82913,"a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0"),
    "internal/node/node.go":(17532,"44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33"),
    "internal/node/internal.go":(51574,"39a8a95407aa89633bd18f7d61101c5227eb2423e99a38b3c9317e6da3e7c59d"),
    "engine/page/page.go":(11054,"912cd9d5f5c9a4d6e32b0bdcdaf9d81522b5501b6ba79503ca25bfba57013a40"),
}
RECORDS=[
    ("Node",5,"internal/node/node.go",3446,4190,"bcc5bcc1ee539094cda41cfcf0d5e0ba4a3b9b57900378ec1eab4592c4c7c38a"),
    ("leafEntryLayout",12,"internal/node/leaf.go",389,575,"f7daef8351b1082410a30219fa6be938c13e9a1dc73dc952cc107ba1fad2dac6"),
    ("internalBaseDeltaMeta",17,"internal/node/internal.go",86,232,"36e62df841aa66413c535c3d713f5cdb6df886a3eceae93af1b94f32f38af94b"),
]
def verify_complete_records(fragment,source):
    page=source["engine/page/page.go"]
    need(page.count(b"type PageType uint16\n")==page.count(b"type EntryRevision uint64\n")==1,"different actual canonical page named scalar source")
    expected_abi={"int":"i64","uint16":"u16","uint64":"u64","byte":"u8","bool":"bool","[]byte":"crate::go_memory::Slice<u8>",
        "page.PageType":"u16","page.EntryRevision":"u64","leafEntryLayout":"crate::go_memory_types::Record_12","internalBaseDeltaMeta":"crate::go_memory_types::Record_17"}
    qualify=lambda t: ("treedb.dev/engine/"+t if t.startswith("page.") else
        "treedb.dev/internal/node."+t if t in ("leafEntryLayout","internalBaseDeltaMeta") else t)
    rows=fragment["records"];need(len(rows)==len(RECORDS)==3,"different measured complete actual original record roster")
    module=""
    for rec,(name,id,file,start,end,digest) in zip(rows,RECORDS):
        raw=source[file];decl=raw[start:end]
        need(raw[start-6:start]==b"\ntype " and decl.startswith((name+" struct {").encode()) and decl.endswith(b"}") and sha(decl)==digest and
            rec["go_type"]=="treedb.dev/internal/node."+name and rec["type_id"]==id and rec["rust_name"]=="Record_"+str(id) and
            rec["go_file"]==file and rec["go_sha256"]==sha(raw) and rec["go_start"]==start and rec["go_end"]==end and
            rec["declaration_sha256"]==digest and rec["disposition"]=="complete_checked_data_record",
            "different exact original complete checked nominal record TypeSpec")
        fields=[]
        for line in decl.decode().splitlines()[1:-1]:
            line=line.split("//",1)[0].strip()
            if line:
                key,typ=line.split();need(typ in expected_abi,"different exact original field source type")
                fields.append((key,typ))
        need(len(fields)==len(rec["fields"]) and len(fields)=={"Node":23,"leafEntryLayout":9,"internalBaseDeltaMeta":6}[name],
            "different complete original source field roster")
        rust="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+rec["rust_name"]+" {\n"
        for ordinal,(f,(key,typ)) in enumerate(zip(rec["fields"],fields)):
            rn="f_%d_g_%s"%(ordinal,key);rt=expected_abi[typ]
            need(f["ordinal"]==ordinal and f["go_name"]==key and f["go_type"]==qualify(typ) and
                f["disposition"]=="complete_checked_data" and f["rust_name"]==rn and f["rust_type"]==rt,
                "different exact original complete field ABI")
            rust+="    pub "+rn+": "+rt+",\n"
        rust+="}\n"
        need(sha(rust.encode())==rec["rust_sha256"],"different complete original generated record hash")
        module+=rust+"\n"
    need(fragment["rust_types"]==module and sha(module.encode())==fragment["rust_types_sha256"] and
        fragment["receiver"]=={"go_type":"*treedb.dev/internal/node.Node","rust_type":"crate::go_memory::Ptr<crate::go_memory_types::Record_5>"},
        "different exact complete generated record module/receiver")
    return {r["go_type"]:{"fields":len(r["fields"]),"rust_name":r["rust_name"],"rust_sha256":r["rust_sha256"]} for r in rows}

# Pure retained original metadata emitted effects. This authenticates
# observable source/physical stores/cuts, not unavailable non-return CFG.
def code_only(line):
    return re.sub(r'"(?:[^"\\]|\\.)*"','""',line)
def has_return(line):return bool(re.search(r"\breturn\b",code_only(line)))

def direct_arms(body,count):
    need(isinstance(body,str) and 0<len(body.encode())<=128<<10 and "/*" not in body and "//" not in body,
         "different bounded actual metadata code-only source")
    arms={};block=None;depth=0;arm_depth=None;match_depth=None
    for original in body.splitlines():
        line=original.strip()
        if not line:continue
        # Actual bounded source contains no Go string/char operands. The
        # only generated strings are fixed Rust diagnostic literals.
        code=code_only(line)
        before=depth;depth+=code.count("{")-code.count("}")
        need(depth>=0,"different actual generated brace geometry")
        if code=="match pc {":
            need(match_depth is None and block is None and before==2 and depth==3,"different actual dispatch shape")
            match_depth=depth;continue
        m=re.fullmatch(r"(\d+) => \{",code)
        if m:
            b=int(m.group(1))
            need(block is None and match_depth==before and depth==before+1 and b not in arms,"different unique actual lexical dispatch label")
            block=b;arm_depth=depth;arms[b]=[];continue
        if block is not None and depth<arm_depth:
            need(code=="}" and depth==match_depth,"different actual dispatch arm closure")
            block=None;arm_depth=None;continue
        if block is not None:arms[block].append((line,before==arm_depth and depth==before))
        elif has_return(line):raise ValueError("out-of-arm generated metadata return")
        elif re.search(r"\bt_\d+\s*(?:<<|>>|[+\-*/%&|^])?=(?!=)",code):raise ValueError("out-of-arm generated metadata SSA assignment")
        elif ".store(" in code and ".field(" in code or "Cut::cut_" in code or ".call_or(" in code or "Cut::read_error_" in code:
            raise ValueError("different out-of-arm generated metadata effect")
    need(depth==0 and block is None and set(arms)==set(range(1,count+1)),"different complete actual lexical metadata arm roster")
    return arms

def verify_metadata_emitted_effects(ir,rows,fragment,source_leaf):
    body=fragment["rust_fragment"]
    need(sha(body.encode())==fragment["rust_sha256"],"different actual metadata emitted source digest")
    arms=direct_arms(body,ir["blocks"])
    fields={x["place"]:x for x in ir["fields"]}
    places={x["id"]:x for x in ir["place_rows"]}
    ops={(x["block"],x["index"]):x for x in ir["instruction_rows"]}
    values={x["id"]:x for x in ir["value_rows"]}
    producer={v:x for x in ops.values() for v in x["results"]}
    records=[r for r in fragment["records"] if r["go_type"]=="treedb.dev/internal/node.Node"]
    need(len(records)==1,"different unique actual nominal Node record")
    record=records[0]
    expected={b:[] for b in arms}
    def add(block,index,line):
        need(block in expected and index>=0,"different actual emitted effect coordinates")
        expected[block].append((index,line))
    for row in rows:
        field=fields[row["place"]];place=places[row["place"]];parent=places[place["parent"]]
        abi=record["fields"][row["ordinal"]]
        need(field["name"]==abi["go_name"]==row["field"] and abi["ordinal"]==row["ordinal"] and
             abi["rust_name"]=="f_%d_g_%s"%(row["ordinal"],row["field"]) and
             place["kind"]=="field" and place.get("field_path")==[row["ordinal"]] and parent["kind"]=="deref" and parent["base"]>0 and
             values[parent["base"]]["type"]=="*treedb.dev/internal/node.Node",
             "different exact actual source physical receiver field store projection")
        name=abi["rust_name"];base=parent["base"];value=row["value"];ordinal=row["ordinal"]
        line="(((t_%d).deref_place()).field(%d, |v| &v.%s, |v| &mut v.%s)).store((t_%d).clone());"%(base,ordinal,name,name,value)
        add(row["block"],row["instruction"],line)
    def tup(items):
        if not items:return "()"
        if len(items)==1:return "("+items[0]+",)"
        return "("+", ".join(items)+")"
    def sample(results,expression):
        need(len(results)<=1,"different actual single-result original metadata cut")
        return ("t_%d = "%results[0] if results else "let _ = ")+expression+";"
    cuts={x["declaration"]["id"]:x for x in fragment["cuts"]}
    for row in ir["calls"]:
        cut=cuts[row["declaration"]["id"]];name=cut["rust_name"]
        call=ops[(row["block"],row["instruction"])]
        need(call["op"]=="call" and call["inputs"]==row["inputs"] and call["results"]==row["results"] and cut["symbol"]==row["symbol"],
             "different actual physical original cut operand/result receipt")
        args=["t_%d.clone()"%v for v in row["inputs"]]
        if cut.get("receiver"):
            m=row["method_value"];r=row["receiver_value"];ref=producer[m]
            need(ref["op"]=="method_ref" and ref["inputs"]==[r] and ref["results"]==[m] and ref["symbol"]==cut["symbol"] and
                 call["callee"]==m and ref["block"]==row["block"] and ref["index"]<row["instruction"],
                 "different exact original method receiver capture and invocation operand")
            names=["_g_arg_%d"%i for i in range(len(cut["params"]))]
            pattern=tup(names)+": "+tup([x["rust_type"] for x in cut["params"]])
            expr="{ let _g_receiver = t_%d.clone(); crate::go_callable::Func::new(move |%s| Cut::%s(%s)) }"%(r,pattern,name,", ".join(["_g_receiver.clone()"]+names))
            add(ref["block"],ref["index"],sample([m],expr))
            add(row["block"],row["instruction"],sample(row["results"],"t_%d.call_or(%s, crate::go_callable::nil_call)"%(m,tup(args))))
        else:
            need(not call.get("callee") and call["symbol"]==cut["symbol"],"different exact direct original function symbol")
            add(row["block"],row["instruction"],sample(row["results"],"Cut::"+name+"("+", ".join(args)+")"))
    error=fragment["error_read_cuts"][0]
    for read in ir["error_reads"]:
        need(read["symbol"]==error["symbol"],"different exact original error reader symbol")
        add(read["block"],read["instruction"],sample([read["value"]],"Cut::"+error["rust_name"]+"()"))
    proof=fragment["unnamed_error_result"];rets={r["block"]:r for r in ir["returns"]}
    need(len(proof["returns"])==len(rets)==5 and proof["entry"]>0 and body.count("let mut pc: u32 = %d;"%proof["entry"])==1,
         "different exact old observed unnamed return roster (not independent old CFG)")
    returned=set();samples={}
    for row in proof["returns"]:
        b=row["block"];value=row["value"];ret=rets[b];op=ops[(b,row["instruction"])]
        need(b not in returned and value not in samples and ret["span"]==row["source"] and ret["inputs"]==[value] and not ret["use_result_slots"] and
            op["results"]==[value] and op["span"]==row["error_source"] and values[value]["type"]=="error","different exact observed unnamed return operand")
        returned.add(b)
        source_span=row["error_source"]
        need(source_span["known"] and source_span["go_end"]>source_span["go_start"] and
            source_leaf[source_span["go_start"]:source_span["go_end"]]==(b"nil" if row["kind"]=="canonical_nil" else b"ErrCorruptedNode"),
            "different exact original checked return source expression")
        text="return t_%d.clone();"%value
        if row["kind"]=="canonical_nil":
            need(op["op"]=="zero" and not op.get("symbol") and not op.get("callee") and not op["places"] and not op["inputs"],"different actual direct canonical nil result")
            sample="t_%d = crate::go_root_cut_abi::RootCutError::Nil;"%value
        else:
            reads=[x for x in ir["error_reads"] if x["value"]==value and x["symbol"]==row["error_read_symbol"]]
            need(row["kind"]=="independent_error_read" and len(reads)==1 and reads[0]["block"]==b and reads[0]["instruction"]==row["instruction"] and
                reads[0]["span"]==row["error_source"] and op["op"]=="load" and op["places"]==[reads[0]["place"]] and
                reads[0]["symbol"]==fragment["error_read_cuts"][0]["symbol"],"different actual exact same-owner returned error read")
            sample="t_%d = Cut::%s();"%(value,fragment["error_read_cuts"][0]["rust_name"])
        samples[value]=(b,sample,text)
    # Enumerate every assignment to each exact sampled return SSA,
    # not just occurrences of the expected producer spelling. The
    # expected direct producer must precede the exact direct return,
    # both in its own checked arm; no alternative overwrite or sample.
    for value,(b,sample,text) in samples.items():
        assignment=re.compile(r"\bt_"+str(value)+r"\s*(?:<<|>>|[+\-*/%&|^])?=(?!=)")
        selected=[]
        for block,lines in arms.items():
            for line,direct in lines:
                if assignment.search(line) or (block==b and has_return(line)):
                    need(block==b and direct,"different exact direct returned error assignment scope")
                    selected.append(line)
        need(selected==[sample,text],"different exact direct producer/return ordering or overwrite")
    need(sum(has_return(line) for lines in arms.values() for line,_ in lines)==len(returned),"different complete observed emitted return roster")
    for b,items in expected.items():
        exact=[line for index,line in sorted(items)]
        actual=[]
        for line,direct in arms[b]:
            if (".field(" in line and ".store(" in line) or "Cut::cut_" in line or ".call_or(" in line or "Cut::read_error_" in line:
                need(direct,"nested actual emitted metadata effect")
                actual.append(line)
        need(actual==exact,"different complete ordered emitted metadata store/cut/read effects")
    return {"cache_stores":len(rows),"ordinary_cut_calls":len(ir["calls"]),"bound_method_captures":sum(bool(x.get("method_value")) for x in ir["calls"]),
            "independent_error_reads":len(ir["error_reads"]),"nonreturn_cfg_authority":False}

def unique_metadata_rows(ir):
    # Check before any keyed lookup in either retained report.
    specs=(("instruction_rows",lambda r:(r["block"],r["index"])),
           ("place_rows",lambda r:r["id"]),("value_rows",lambda r:r["id"]),("fields",lambda r:r["place"]))
    for table,key in specs:
        entries=ir[table];seen=set()
        for row in entries:
            ident=key(row)
            need(ident not in seen,"duplicate retained "+table+" identity")
            seen.add(ident)
    return True

def verify_metadata_row_controls(ir):
    unique_metadata_rows(ir)
    for table,field,value in (("instruction_rows","op","different-copied-op"),
                               ("place_rows","kind","different-copied-place"),
                               ("value_rows","type","different-copied-value"),
                               ("fields","name","different-copied-field")):
        copied=copy.deepcopy(ir);row=copy.deepcopy(copied[table][0]);need(row[field]!=value,"missing conflicting copied row")
        row[field]=value;copied[table].insert(0,row)
        try:unique_metadata_rows(copied)
        except ValueError as e:need(str(e)=="duplicate retained "+table+" identity","copied duplicate declined at unrelated boundary")
        else:raise ValueError("copied duplicate retained "+table+" authority")
    return True

def checked_structural_receipt(archive,roster):
    # Same immutable structural artifact and exact qualification as the
    # pinned earlier helper, with a unique-row census before its maps.
    data=old.read_archive(archive,old.STRUCTURAL_ARTIFACT)
    result=json.loads(data["RESULT.json"]);diag=json.loads(data["diagnostics.json"])
    need(sha(data["RESULT.json"])==old.STRUCTURAL_RESULT_SHA and sha(data["diagnostics.json"])==old.STRUCTURAL_DIAGNOSTICS_SHA and
        result["diagnostics_sha256"]==old.STRUCTURAL_DIAGNOSTICS_SHA and
        result["outcome"]=="original_node_prefix_meta_private_root_ir_checked" and result["local_status"]=="local_ir_checked" and
        result["native_original_executed"] is False and result["rust_application_built_or_executed"] is False,
        "different previously qualified structural metadata witness")
    old.checked_report_streams(data,result,"structural")
    ir=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]
    need(ir["root"]==old.ROOT and ir["status"]=="local_ir_checked" and not ir.get("fragment"),"different actual structural-only original root")
    verify_metadata_row_controls(ir)
    rows=old.verify_cache_store_receipt(ir,roster);old.verify_copied_cache_controls(ir,roster,rows)
    return rows

def verify_exact_fragment_writes(ir,rows,fragment):
    unique_metadata_rows(ir)
    ops={(o["block"],o["index"]):o for o in ir["instruction_rows"]}
    fields={f["place"]:f for f in ir["fields"]}
    expected={(r["block"],r["instruction"]):r for r in rows}
    need(len(expected)==len(rows)==len(fragment["writes"])==16,"different exact fragment write roster")
    seen=set()
    for write in fragment["writes"]:
        key=(write["block"],write["instruction"])
        need(key in expected and key not in seen,"different unique exact fragment write coordinate")
        seen.add(key);row=expected[key];op=ops[key];f=write["field"]
        need(f==fields[row["place"]] and f["place"]==row["place"] and f["name"]==row["field"] and f["ordinal"]==row["ordinal"] and
             write["value"]==row["value"] and write["source_span"]==op["span"] and
             [write["source_span"]["go_start"],write["source_span"]["go_end"]]==row["assignment"] and
             op["op"]=="store" and op["places"]==[row["place"]] and op["inputs"]==[row["value"]],
             "different exact fragment write source and physical field/value")
    need(seen==set(expected),"different complete exact fragment write coordinate coverage")
    return True

def verify_copied_fragment_writes(ir,rows,fragment):
    need(verify_exact_fragment_writes(ir,rows,fragment),"different actual fragment write authority")
    duplicated=copy.deepcopy(fragment);duplicated["writes"][1]=copy.deepcopy(duplicated["writes"][0])
    omitted=copy.deepcopy(fragment);omitted["writes"].pop()
    changed=copy.deepcopy(fragment);changed["writes"][0]["value"]+=1
    for candidate,reason in ((duplicated,"different unique exact fragment write coordinate"),
                             (omitted,"different exact fragment write roster"),
                             (changed,"different exact fragment write source and physical field/value")):
        try:verify_exact_fragment_writes(ir,rows,candidate)
        except ValueError as e:need(str(e)==reason,"copied write declined at unrelated boundary")
        else:raise ValueError("copied write receipt retained authority")
    need(verify_exact_fragment_writes(ir,rows,fragment),"different restored exact fragment writes")

def verify_retained(archive,structural,source_paths):
    source={k:Path(p).read_bytes() for k,p in source_paths.items()}
    need(set(source)==set(EXPECTED_FILES) and all(tuple(pin(v))==EXPECTED_FILES[k] for k,v in source.items()),"different exact public original source bytes")
    roster=old.source_assignment_roster(Path(source_paths["internal/node/leaf.go"]))
    structural_rows=checked_structural_receipt(structural,roster)
    data=old.read_archive(archive,old.ARTIFACT);result=json.loads(data["RESULT.json"])
    need(sha(data["RESULT.json"])==old.RESULT_SHA and sha(data["diagnostics.json"])==old.DIAGNOSTICS_SHA and
        result["outcome"]=="probe_integrity_or_operation_failure" and result["first_reason"]=="different exact original Node projected record roster" and
        result["native_original_executed"] is False and result["rust_application_built_or_executed"] is False,
        "different actual retained original emission boundary")
    old.checked_report_streams(data,result,"emitted")
    local_pins=result["selection"]["local_source_pins"]
    need(all(local_pins[k]==sha(v) for k,v in source.items()),"different original actual selected source receipt")
    ir=json.loads(data["diagnostics.json"])["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]
    fragment=ir["fragment"]
    need(ir["root"]==old.ROOT and ir["status"]=="local_ir_checked" and (ir["blocks"],ir["instructions"],ir["values"],ir["places"],ir["type_rows"])==(22,144,105,104,23) and
        not ir["startup_expanded"] and not ir["provider_authority"] and not ir["emission_authority"] and not ir.get("dispatch_control") and
        fragment["root"]==old.ROOT and fragment["status"]=="fragment_rendered" and fragment["full_root_control"] and fragment["error_nilness_only"] and
        not fragment["full_go_layout"] and not fragment["application_authority"] and not fragment["cut_implementation_authority"],
        "different actual retained metadata private fragment scope")
    for key,digest in (("rust_fragment","rust_sha256"),("rust_types","rust_types_sha256"),("cut_trait_rust","cut_trait_sha256")):
        need(0<len(fragment[key].encode())<=128<<10 and sha(fragment[key].encode())==fragment[digest],"different exact retained emitted source digest")
    records=verify_complete_records(fragment,source)
    verify_metadata_row_controls(ir)
    rows=old.verify_cache_store_receipt(ir,roster);old.verify_copied_cache_controls(ir,roster,rows)
    verify_copied_fragment_writes(ir,rows,fragment)
    need(rows==structural_rows,"different exact structural and emitted physical cache store custody")
    # Exact checked original immediate cut declarations and caller hand
    # primitive boundary. These are public source bytes, not native output.
    node=source["internal/node/node.go"]
    cut_sources={
      "Count":b"func (n *Node) Count() uint16 {\n\treturn n.count\n}",
      "leafEntryRevisions":b"func (n *Node) leafEntryRevisions() bool {\n\tif n.ptype != page.PageTypeLeaf {\n\t\treturn false\n\t}\n\treturn n.rawFlags()&leafEntryRevisionFlag != 0\n}",
      "getUint16At":b"func getUint16At(b []byte, off int) uint16 {\n\t_ = b[off+1]\n\treturn uint16(b[off]) | uint16(b[off+1])<<8\n}",
    }
    for name,word in cut_sources.items():
        found=[x for x in fragment["cuts"] if x["declaration"]["function"]==name]
        need(len(found)==1,"different exact actual original cut declaration")
        cut=found[0];decl=cut["declaration"];lo,hi=decl["go_start"],decl["go_end"]
        need(decl["go_file"]=="internal/node/node.go" and decl["go_sha256"]==sha(node) and node[lo:hi]==word and
            decl["declaration_sha256"]==sha(word) and cut["calls"]==1 and cut["needs_independent_implementation"] and
            cut["rust_name"]=="cut_"+str(cut["symbol"]),"different exact checked immediate original cut source and ABI")
    need(b"func (n *Node) rawFlags() uint16 {\n\treturn getUint16At(n.data, 12)\n}" in node and
        b"func NewNodeView(data []byte) Node {\n\tn := Node{data: data}\n\tif len(data) >= NodeHeaderSize {\n\t\tflags := getUint16At(data, 12)\n\t\tn.ptype = page.PageType(flags & pageTypeMask)\n\t\tn.count = getUint16At(data, 14)\n\t}\n\treturn n\n}" in node,
        "different exact original hand caller primitive source")
    effects=verify_metadata_emitted_effects(ir,rows,fragment,source["internal/node/leaf.go"])
    need(effects=={"cache_stores":16,"ordinary_cut_calls":3,"bound_method_captures":2,"independent_error_reads":2,"nonreturn_cfg_authority":False},
         "different complete observable metadata effect roster")
    # Use the same actual validator for copied rehashed altered bytes.
    original=fragment["rust_fragment"]
    arms=direct_arms(original,ir["blocks"])
    field_line=next(line for rows in arms.values() for line,direct in rows if direct and ".field(" in line and ".store(" in line)
    method=next(line for rows in arms.values() for line,direct in rows if direct and "Cut::cut_" in line and "_g_receiver" in line)
    direct=next(line for rows in arms.values() for line,direct in rows if direct and "Cut::cut_" in line and "_g_receiver" not in line)
    reader=next(line for rows in arms.values() for line,direct in rows if direct and "Cut::read_error_" in line)
    change_receiver=re.sub(r"let _g_receiver = t_(\d+)\.clone\(\)",lambda m:"let _g_receiver = t_%d.clone()"%(int(m[1])+1),method,count=1)
    change_arg=re.sub(r"(Cut::cut_\d+\(t_)(\d+)",lambda m:m[1]+str(int(m[2])+1),direct,count=1)
    for label,old_line,new_line in (
      ("nested_store",field_line,"if false {\n"+field_line+"\n}"),("different_receiver",method,change_receiver),
      ("different_direct_argument",direct,change_arg),("extra_reader",reader,reader+"\n"+reader)):
        need(old_line!=new_line and original.count(old_line)==1,"missing unique actual copied "+label+" control")
        candidate=copy.deepcopy(fragment);candidate["rust_fragment"]=original.replace(old_line,new_line,1);candidate["rust_sha256"]=sha(candidate["rust_fragment"].encode())
        try:verify_metadata_emitted_effects(ir,rows,candidate,source["internal/node/leaf.go"])
        except ValueError:pass
        else:raise ValueError("copied "+label+" retained emitted authority")
    ret=next(r for r in fragment["unnamed_error_result"]["returns"] if r["kind"]=="independent_error_read")
    value=ret["value"];sample="t_%d = Cut::%s();"%(value,fragment["error_read_cuts"][0]["rust_name"])
    returned="return t_%d.clone();"%value
    need(original.count(sample)==original.count(returned)==original.count("match pc {")==1,"different exact copied return controls")
    moved=original.replace(sample,"",1).replace(returned,returned+"\n"+sample,1)
    overwritten=original.replace(sample,sample+"\nt_%d = crate::go_root_cut_abi::RootCutError::Nil;"%value,1)
    outside=original.replace("match pc {","return crate::go_root_cut_abi::RootCutError::Nil;\nmatch pc {",1)
    inline=original.replace(sample,"if true { return crate::go_root_cut_abi::RootCutError::Nil; }\n"+sample,1)
    for changed,wanted in ((moved,"different exact direct producer/return ordering or overwrite"),
                           (overwritten,"different exact direct producer/return ordering or overwrite"),
                           (outside,"out-of-arm generated metadata return"),(inline,"different exact direct producer/return ordering or overwrite")):
        need(changed!=original,"different actual copied return source")
        candidate=copy.deepcopy(fragment);candidate["rust_fragment"]=changed;candidate["rust_sha256"]=sha(changed.encode())
        try:verify_metadata_emitted_effects(ir,rows,candidate,source["internal/node/leaf.go"])
        except ValueError as e:need(str(e)==wanted,"copied return control declined at different boundary")
        else:raise ValueError("copied return control retained emitted authority")
    need(verify_metadata_emitted_effects(ir,rows,fragment,source["internal/node/leaf.go"])==effects,"different restored actual emitted effects")
    print("RG_META_RETAINED_EFFECT_QUALIFICATION "+json.dumps({"source_files":{k:pin(v) for k,v in source.items()},
       "records":records,"artifact":old.ARTIFACT,"effects":effects,"copied_recomputed_effect_controls":4,"copied_recomputed_return_controls":4,"exact_fragment_writes":16,"copied_duplicate_rows_refused_each_report":4,"copied_fragment_write_controls":3,
       "rust_symbol":fragment["rust_symbol"],"rust_pin":pin(original.encode()),"types_pin":pin(fragment["rust_types"].encode()),
       "trait_pin":pin(fragment["cut_trait_rust"].encode()),"runtime_assets":fragment["runtime_assets"],"cuts":fragment["cuts"],
       "error_read_cuts":fragment["error_read_cuts"],"old_nonreturn_cfg_not_serialized":True,"compiler_native_rust_executed":False},sort_keys=True))
    return fragment
if __name__=="__main__":
    p=argparse.ArgumentParser()
    for flag in ("archive","structural","leaf","node","internal","page"):p.add_argument("--"+flag,required=True,type=Path)
    a=p.parse_args()
    verify_retained(a.archive,a.structural,{"internal/node/leaf.go":a.leaf,"internal/node/node.go":a.node,"internal/node/internal.go":a.internal,"engine/page/page.go":a.page})
