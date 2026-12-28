#!/usr/bin/env python3
"""Pure retained original lower Node source branch/loop update custody.
Use only actual checked dispatch/instruction rows already serialized by #2029,
not new phantom branch receipts, compiler/native/Rust replay, or runtime grant.
"""
import argparse,copy,hashlib,io,json,re,stat,zipfile
from pathlib import Path
ARCHIVE=(311328,"0757558e5926af50dcb5b1bf2bc6623f4e76ea3ee2055483d94d865980f9f6f8")
RESULT_SHA="76638cdd2acb787bd9c795812364dc6e88ec12f4f6dd6f2dd111d6ededa94192"
DIAG_SHA="6be9faa15da12414b3e8b1228f6493a8d8f423c89c4fac115cd444d15b61d6a1"
SOURCE=(82913,"a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0")
ROOT="go.method/v1:treedb.dev/internal/node#Node.searchLeafColumnarPrefixV2"
def sha(raw):return hashlib.sha256(raw).hexdigest()
def need(ok,why):
    if not ok:raise ValueError(why)
def span(row):return (row["go_start"],row["go_end"]) if row.get("known") else None
def read_archive(path):
    need(not path.is_symlink() and path.is_file() and path.stat().st_size==ARCHIVE[0],"different exact actual lower source archive physical extent")
    with path.open("rb") as f:raw=f.read(ARCHIVE[0]+1)
    need((len(raw),sha(raw))==ARCHIVE,"different exact actual lower source artifact")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist();names={"RESULT.json","diagnostics.json","translate.stdout","translate.stderr"}
        need(len(rows)==len(names) and {r.filename for r in rows}==names and all(not r.is_dir() and
           stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and not(r.flag_bits&1) and 0<=r.file_size<=8<<20 for r in rows) and sum(r.file_size for r in rows)<=16<<20,
           "different bounded original lower source artifact members")
        data={r.filename:z.read(r) for r in rows}
        need(all(len(data[r.filename])==r.file_size for r in rows),"different exact actual lower source member extents")
    return data
def closing(raw,at,end):
    need(raw[at:at+1]==b"{","different original checked source brace")
    depth=0
    for i in range(at,end):
        if raw[i]==123:depth+=1
        if raw[i]==125:
            depth-=1
            if depth==0:return i+1
    raise ValueError("different complete original source block")
def expected_source(raw):
    lo,hi=69564,70229
    need(raw[lo:lo+13]==b"for lo < hi {" and raw[hi-1:hi]==b"}","different exact original lower loop body")
    rows=[]
    for condition,operands in (
      (b"idx >= count",(b"idx",b"count",">=")),
      (b"idx+1 < count",(b"idx+1",b"count","<")),
      (b"keyStart < keysBlobBase || keyEnd < keyStart || keyEnd > len(data)",None),
      (b"restartPrefixLen != 0",(b"restartPrefixLen",b"0","!=")),
      (b"compareLeafKey(k, key) <= 0",(b"compareLeafKey(k, key)",b"0","<="))):
        needle=b"if "+condition+b" {"
        need(raw[lo:hi].count(needle)==1,"different unique checked original inner If")
        start=raw.index(needle,lo,hi);c0=start+3;c1=c0+len(condition);then0=c1+1;then1=closing(raw,then0,hi)
        end=then1;other=None
        if raw[then1:then1+7]==b" else {":
            else0=then1+6;end=closing(raw,else0,hi);other=(else0,end)
        op_spans=None
        if operands:
            left,right,token=operands
            need(condition.startswith(left) and condition.endswith(right),"different original source comparison")
            op_spans=((c0,c0+len(left)),(c1-len(right),c1),token)
        rows.append({"source":(start,end),"condition":(c0,c1),"then":(then0,then1),"else":other,"operands":op_spans})
    writes={}
    for begin,end,text,rhs in (
      (69539,69546,b"lo := 0",b"0"),(69548,69562,b"hi := restarts",b"restarts"),
      (69664,69672,b"hi = mid",b"mid"),(70187,70199,b"lo = mid + 1",b"mid + 1"),(70214,70222,b"hi = mid",b"mid")):
        need(raw[begin:end]==text,"different exact original checked loop update source")
        writes[(begin,end)]=(end-len(rhs),end)
    return rows,writes
def prove(ir,raw):
    branches,writes=expected_source(raw);cfg=ir["dispatch_control"];loop=ir["loop_control"]
    terms={x["block"]:x for x in cfg["terms"]}
    need(cfg["entry"]>0 and set(terms)==set(range(1,ir["blocks"]+1)) and len(terms)==len(cfg["terms"]),
         "different actual complete retained checked CFG")
    ops={}
    for x in ir["instruction_rows"]:
        ops.setdefault(x["block"],[]).append(x)
    for b,items in ops.items():
        need([x["index"] for x in items]==list(range(len(items))),"different exact actual block operation order")
    points={}
    for items in ops.values():
        for x in items:
            for value in x["results"]:
                need(value not in points,"different unique actual SSA producer");points[value]=x
    preds={b:[] for b in terms}
    for b,t in terms.items():
        for target in t["targets"]:
            need(target in terms,"different actual checked CFG target");preds[target].append(b)
    loopspan=span(loop["span"])
    need(loopspan==(69564,70229) and terms[loop["header"]]["kind"]=="branch" and terms[loop["header"]]["inputs"]==[loop["predicate"]] and
         terms[loop["header"]]["targets"]==[loop["body"],loop["done"]] and span(terms[loop["header"]]["span"])==loopspan,
         "different actual checked source loop orientation")
    need(all(terms[b]["kind"]=="jump" and terms[b]["inputs"]==[] and terms[b]["targets"]==[loop["header"]] and span(terms[b]["span"])==loopspan
        for b in (loop["entry"],loop["post"])) and sorted(preds[loop["header"]])==sorted([loop["entry"],loop["post"]]) and
        preds[loop["done"]]==[loop["header"]],"different actual original loop entry/post backedge receipt")
    continues=loop["continues"]
    need(len(continues)==1 and span(continues[0]["span"])==(69676,69684) and raw[69676:69684]==b"continue" and
         continues[0]["target"]==loop["post"] and terms[continues[0]["block"]]["kind"]=="jump" and
         terms[continues[0]["block"]]["inputs"]==[] and terms[continues[0]["block"]]["targets"]==[loop["post"]] and
         span(terms[continues[0]["block"]]["span"])==(69676,69684),
         "different exact original source continue-to-post target")
    normal=loop["normal_body_exit"]
    need(terms[normal]["kind"]=="jump" and terms[normal]["inputs"]==[] and terms[normal]["targets"]==[loop["post"]] and
         span(terms[normal]["span"])==loopspan and sorted(preds[loop["post"]])==sorted([normal,continues[0]["block"]]),
         "different actual normal-loop/continue post predecessor roster")
    region=set();todo=[loop["body"]]
    while todo:
        b=todo.pop()
        if b==loop["post"]:continue
        need(b not in (loop["header"],loop["entry"],loop["done"]) and b in terms,"different actual source loop body scope")
        if b in region:continue
        region.add(b);todo+=terms[b]["targets"]
    places={x["id"]:x for x in ir["place_rows"]}
    need(len(places)==len(ir["place_rows"]),"different exact retained Place roster")
    vals={x["id"]:x for x in ir["value_rows"]}
    need(len(vals)==len(ir["value_rows"]),"different exact retained value roster")
    control_symbols={}
    # Exact pinned original scalar source producer shapes; not a
    # general Go expression parser. Physical operation/token/literal
    # and sampled local identity both follow the original source.
    integers={"lo":"int","hi":"int","mid":"int","restarts":"int","idx":"uint16","count":"uint16",
              "keyStart":"int","keyEnd":"int","keysBlobBase":"int","restartPrefixLen":"int"}
    def source_arg(ext,value,block,before,depth=0):
        need(depth<12 and value in points and value in vals,"different bounded source operand producer")
        q=points[value];source=raw[ext[0]:ext[1]]
        # Actual retained direct IRCall records its checked callable
        # signature, not its one SSA result type. The measured original
        # compareLeafKey source site is the only represented call here.
        if source==b"compareLeafKey(k, key)" and q["op"]=="call":
            type_identity=(q["type"]=="func(a []byte, b []byte) int" and vals[value]["type"]=="int" and span(vals[value]["span"])==ext)
        else:type_identity=q["type"]==vals[value]["type"]
        producer_identity=(q["block"]==block and q["index"]<before and span(q["span"])==ext and q["results"]==[value] and type_identity)
        if not producer_identity:
            print("RG_RETAINED_LOWER_OPERAND_MISMATCH "+json.dumps({"source_extent":list(ext),"source":source.decode(),"value":value,
                "expected_block":block,"before":before,"actual_producer":q,"actual_value_row":vals[value]},sort_keys=True),flush=True)
        need(producer_identity,"different exact source operand producer identity/order")
        if re.fullmatch(rb"[0-9]+",source):
            need(q["op"]=="const" and not q["inputs"] and not q["places"] and q.get("scalar_constant")==str(int(source)),
                 "different exact source operand literal")
            return q
        if re.fullmatch(rb"[A-Za-z_][A-Za-z0-9_]*",source):
            name=source.decode()
            need(q["op"]=="load" and len(q["places"])==1 and not q["inputs"],"different actual checked local operand load")
            pl=places[q["places"][0]]
            need(pl["kind"]=="symbol" and pl.get("name")==name and pl.get("symbol",0)>0 and span(pl["span"])==ext and
                 pl["type"]==q["type"] and (name not in integers or q["type"]==integers[name]) and
                 (name not in control_symbols or pl["symbol"]==control_symbols[name]),"different actual checked local operand source/symbol")
            return q
        if source in (b"idx+1",b"mid + 1"):
            cut=source.index(b"+");l=(ext[0],ext[0]+len(source[:cut].rstrip()));r=(ext[0]+cut+1+len(source[cut+1:])-len(source[cut+1:].lstrip()),ext[1])
            need(q["op"]=="binary" and q.get("token")=="+" and len(q["inputs"])==2 and not q["places"],
                 "different exact original source addition producer")
            left=source_arg(l,q["inputs"][0],block,q["index"],depth+1);right=source_arg(r,q["inputs"][1],block,q["index"],depth+1)
            need(left["index"]<right["index"]<q["index"] and left["type"]==right["type"]==q["type"],
                 "different original addition sampled typed operands/order")
            return q
        if source==b"len(data)":
            need(q["op"]=="len" and q.get("name")=="len" and len(q["inputs"])==1 and not q["places"],
                 "different retained checked len source producer")
            source_arg((ext[0]+4,ext[1]-1),q["inputs"][0],block,q["index"],depth+1)
            return q
        if source==b"compareLeafKey(k, key)":
            found=[x for x in ir["calls"] if x["block"]==block and x["instruction"]==q["index"]]
            need(len(found)==1 and q["op"]=="call" and q.get("symbol",0)>0 and len(q["inputs"])==2 and not q["places"] and
                 not q.get("callee") and found[0]["symbol"]==q["symbol"] and found[0]["instance"]==q.get("instance",0) and found[0]["inputs"]==q["inputs"] and found[0]["results"]==[value] and
                 found[0]["declaration"]["function"]=="compareLeafKey" and found[0]["declaration"]["go_signature"]==q["type"] and
                 (found[0]["site"]["go_start"],found[0]["site"]["go_end"])==ext,
                 "different actual checked comparison cut operand producer")
            a=source_arg((ext[0]+15,ext[0]+16),q["inputs"][0],block,q["index"],depth+1)
            b=source_arg((ext[0]+18,ext[0]+21),q["inputs"][1],block,q["index"],depth+1)
            need(a["index"]<b["index"]<q["index"],"different exact sampled comparison cut arguments")
            return q
        raise ValueError("different bounded original source operand expression")
    header_value=points[loop["predicate"]]
    header_start=loopspan[0]+4
    need(raw[header_start:header_start+7]==b"lo < hi" and header_value["op"]=="binary" and header_value.get("token")=="<" and
         header_value["block"]==loop["header"] and header_value["inputs"]==loop["operands"] and len(loop["operands"])==2,
         "different actual original checked loop header comparison")
    for name,extent,value in (("lo",(header_start,header_start+2),loop["operands"][0]),("hi",(header_start+5,header_start+7),loop["operands"][1])):
        q=source_arg(extent,value,loop["header"],header_value["index"])
        control_symbols[name]=places[q["places"][0]]["symbol"]
    need(len(set(control_symbols.values()))==2,"different actual distinct checked loop variable symbols")
    def check_cond(ext,value,block,before,depth=0):
        need(depth<8 and value in points,"different bounded retained condition")
        p=points[value];source=raw[ext[0]:ext[1]]
        need(p["block"]==block and p["index"]<before and span(p["span"])==ext and p["results"]==[value] and
            p["type"] in ("bool","untyped bool"),"different exact retained checked conditional producer")
        cut=source.rfind(b" || ")
        if cut<0:
            for token in (b" < ",b" > ",b" <= ",b" >= ",b" != ",b" == "):
                if token in source:
                    need(source.count(token)==1,"different exact source comparison token")
                    at=source.index(token);a=(ext[0],ext[0]+at);b=(ext[0]+at+len(token),ext[1])
                    need(p["op"]=="binary" and p["token"]==token.strip().decode() and len(p["inputs"])==2,
                         "different retained nested condition comparison")
                    l,r=[points[v] for v in p["inputs"]]
                    need(l["block"]==r["block"]==block and l["index"]<r["index"]<p["index"] and span(l["span"])==a and span(r["span"])==b,
                         "different retained nested condition operand order")
                    source_arg(a,p["inputs"][0],block,p["index"])
                    source_arg(b,p["inputs"][1],block,p["index"])
                    return []
            raise ValueError("different bounded original short-circuit source shape")
        left=(ext[0],ext[0]+cut);right=(ext[0]+cut+4,ext[1])
        need(p["op"]=="load" and len(p["places"])==1 and not p["inputs"] and p["index"]==0,
             "different exact retained short-circuit merge sample")
        pid=p["places"][0];pl=places[pid];symbol=pl["symbol"]
        need(symbol>0 and pl["kind"]=="symbol" and span(pl["span"])==ext and pl["type"]==p["type"] and
             not any(pl.get(k) for k in ("parent","base","index","field_path")),"different actual retained short-circuit temporary place")
        branches=[t for t in terms.values() if t["kind"]=="branch" and span(t["span"])==ext]
        need(len(branches)==1 and branches[0]["block"]!=block and len(branches[0]["inputs"])==1 and len(branches[0]["targets"])==2,
             "different actual retained short-circuit source branch")
        t=branches[0];src=t["block"];skip,rhs=t["targets"];lv=t["inputs"][0]
        need(skip!=rhs and preds[skip]==preds[rhs]==[src] and len(ops.get(skip,[]))==1,
             "different exact retained OR true-skip/false-RHS edge")
        nested=check_cond(left,lv,src,len(ops[src]),depth+1)
        rows=[o for group in ops.values() for o in group if o.get("symbol")==symbol or
              any(places[place].get("symbol")==symbol for place in o["places"])]
        declarations=[o for o in rows if o["op"]=="declare"];stores=[o for o in rows if o["op"]=="store"];loads=[o for o in rows if o["op"]=="load"]
        need(len(rows)==5 and len(declarations)==1 and len(stores)==3 and loads==[p],
             "different exact retained short-circuit temporary use/write census")
        decl=declarations[0];initial=[o for o in stores if o["block"]==src];skips=[o for o in stores if o["block"]==skip]
        residual=[o for o in stores if o["block"] not in (src,skip)]
        need(decl["block"]==src and decl["index"]>points[lv]["index"] and span(decl["span"])==ext and
             len(initial)==len(skips)==len(residual)==1,"different exact retained short-circuit temp declaration/store order")
        init=initial[0];sample=skips[0];end=residual[0];end_block=end["block"]
        need(init["index"]==decl["index"]+2 and len(init["inputs"])==len(init["places"])==1 and init["places"]!=[pid] and
             span(init["span"])==ext and places[init["places"][0]]["symbol"]==symbol and
             span(places[init["places"][0]]["span"])==ext,"different retained short-circuit zero initialization store")
        zero=points[init["inputs"][0]]
        need(zero["block"]==src and zero["index"]==decl["index"]+1 and zero["op"]=="zero" and span(zero["span"])==ext and
             not zero["inputs"] and not zero["places"] and not zero.get("symbol") and len(zero["results"])==1,
             "different retained short-circuit actual value-only initial zero")
        need(sample["places"]==end["places"]==[pid] and sample["inputs"]==[lv] and len(end["inputs"])==1 and
             span(sample["span"])==span(end["span"])==ext and end_block not in (skip,src),
             "different retained OR sampled left/right stores")
        nested+=check_cond(right,end["inputs"][0],end_block,end["index"],depth+1)
        need(all(terms[b]["kind"]=="jump" and terms[b]["targets"]==[block] and span(terms[b]["span"])==ext for b in (skip,end_block)) and
             sorted(preds[block])==sorted([skip,end_block]),"different retained short-circuit exact merge edges")
        region=set();todo=[rhs]
        while todo:
            q=todo.pop()
            if q==block:continue
            need(q not in (src,skip) and q in terms,"different retained short-circuit RHS region")
            if q in region:continue
            region.add(q)
            for o in ops.get(q,[]):
                if o is end:continue
                zspan=span(o["span"])
                need(zspan is not None and right[0]<=zspan[0]<zspan[1]<=right[1],"different retained RHS physical source interval")
            if q!=end_block:
                zspan=span(terms[q]["span"])
                need(zspan is not None and right[0]<=zspan[0]<zspan[1]<=right[1],"different retained RHS terminator source interval")
            need(terms[q]["targets"] and all(target!=block or q==end_block for target in terms[q]["targets"]),
                 "different retained RHS merge exit")
            todo+=terms[q]["targets"]
        need(end_block in region and all(fr in region or (q==rhs and fr==src) for q in region for fr in preds[q]),
             "different retained RHS region ingress")
        degrees={q:sum(fr in region for fr in preds[q]) for q in region};ready=[q for q in region if degrees[q]==0];visited=0
        while ready:
            q=ready.pop();visited+=1
            for nxt in terms[q]["targets"]:
                if nxt in region:
                    degrees[nxt]-=1
                    if degrees[nxt]==0:ready.append(nxt)
        need(visited==len(region),"different retained acyclic RHS source geometry")
        return nested+[{"source":list(ext),"branch":src,"skip":skip,"rhs":rhs,"merge":block,"temporary":symbol}]
    proven=[]
    for source in branches:
        ifspan=source["source"];cond=source["condition"]
        br=[t for t in terms.values() if t["kind"]=="branch" and span(t["span"])==ifspan]
        jumps=[t for t in terms.values() if t["kind"]=="jump" and span(t["span"])==ifspan]
        need(len(br)==1 and br[0]["block"] in region and len(br[0]["inputs"])==1 and len(br[0]["targets"])==2 and
            jumps and all(len(t["targets"])==1 and t["block"] in region for t in jumps) and len({t["targets"][0] for t in jumps})==1,
            "different exact actual original If branch/source join")
        branch=br[0];block=branch["block"];yes,no=branch["targets"];join=jumps[0]["targets"][0]
        need(yes!=no and all(x in region for x in (yes,no,join)) and join not in (yes,no,block) and preds[yes]==preds[no]==[block],
            "different unique actual source arm entry")
        pred=points[branch["inputs"][0]]
        need(pred["block"]==block and span(pred["span"])==cond and pred["type"] in ("bool","untyped bool") and len(pred["results"])==1,
            "different original checked conditional sample")
        short_circuit=[]
        if source["operands"]:
            a,b,token=source["operands"]
            need(pred["op"]=="binary" and pred["token"]==token and len(pred["inputs"])==2,"different exact original conditional operator")
            p0,p1=[points[v] for v in pred["inputs"]]
            need(p0["block"]==p1["block"]==block and p0["index"]<p1["index"]<pred["index"] and
                span(p0["span"])==a and span(p1["span"])==b,"different exact original conditional operand order")
            source_arg(a,pred["inputs"][0],block,pred["index"])
            source_arg(b,pred["inputs"][1],block,pred["index"])
        else:short_circuit=check_cond(cond,branch["inputs"][0],block,len(ops[block]))
        def arm(entry,extent):
            if extent is None:
                t=terms[entry]
                need(not ops.get(entry) and t["kind"]=="jump" and span(t["span"])==ifspan and t["targets"]==[join],
                    "different original absent Else arm")
                return {entry}
            def contained(row):
                sp=span(row);return sp is not None and extent[0]<=sp[0]<sp[1]<=extent[1]
            seen=set();todo=[entry];witness=False
            while todo:
                b=todo.pop()
                if b in (join,loop["post"]):continue
                need(b in region and b!=block,"different original selected source arm reachability")
                if b in seen:continue
                seen.add(b)
                for op in ops.get(b,[]):
                    need(contained(op["span"]),"different original ordered source arm statement");witness=True
                t=terms[b]
                if span(t["span"])==ifspan:need(t["kind"]=="jump" and t["targets"]==[join],"different original source arm join")
                else:
                    need(contained(t["span"]),"different original ordered source arm terminator");witness=True
                todo+=t["targets"]
            need(witness and all(from_ in seen or (b==entry and from_==block) for b in seen for from_ in preds[b]),
                "different actual original ordered source arm ingress")
            return seen
        positive=arm(yes,source["then"]);negative=arm(no,source["else"])
        need(not positive.intersection(negative),"different disjoint original source arms")
        proven.append({"source":list(ifspan),"condition":list(cond),"block":block,"predicate":branch["inputs"][0],"true":yes,"false":no,"join":join,"short_circuit":short_circuit})
    need(continues[0]["block"]==proven[0]["true"],"different original direct source continue arm")
    seen=set(); floors={};updated=[]
    for write in sorted(loop["stores"],key=lambda x:(x["block"],x["instruction"])):
        sp=span(write["span"]);b=write["block"];at=write["instruction"];op=ops[b][at]
        need(sp in writes and sp not in seen and span(op["span"])==sp and op["op"]=="store" and op["inputs"]==[write["value"]],
             "different exact actual checked control source store")
        lhs=raw[sp[0]:sp[1]].split()[0].decode();place=places[write["place"]]
        need(lhs in control_symbols and op["places"]==[write["place"]] and write["symbol"]==control_symbols[lhs] and
             place["kind"]=="symbol" and place.get("symbol")==control_symbols[lhs] and place.get("name")==lhs and
             span(place["span"])==(sp[0],sp[0]+len(lhs)),"different exact actual source control-store destination")
        seen.add(sp);sourceFloor,physicalFloor=floors.get(b,(-1,-1))
        need(sp[0]>=sourceFloor,"different actual same-block control source store order")
        root=points[write["value"]]
        need(span(root["span"])==writes[sp],"different exact original RHS source root")
        def rhs_tree(v,before,active):
            need(v not in active,"different actual cyclic RHS producer")
            p=points[v]
            need(p["block"]==b and physicalFloor<p["index"]<before,"different actual RHS producer sampling after preceding source store")
            for child in p["inputs"]:rhs_tree(child,p["index"],active|{v})
        rhs_tree(write["value"],at,set())
        source_arg(writes[sp],write["value"],b,at)
        floors[b]=(sp[1],at)
        updated.append({"store":list(sp),"rhs":list(writes[sp]),"block":b,"instruction":at,"producer":root["index"],"prior_floor":physicalFloor})
    need(seen==set(writes),"different actual complete checked source loop update roster")
    return proven,updated
def main():
    p=argparse.ArgumentParser();p.add_argument("--archive",type=Path,required=True);p.add_argument("--source",type=Path,required=True);a=p.parse_args()
    need(not a.source.is_symlink() and a.source.is_file() and a.source.stat().st_size==SOURCE[0],"different physical public original source")
    raw=a.source.read_bytes();need((len(raw),sha(raw))==SOURCE,"different exact original public leaf source")
    data=read_archive(a.archive);need(sha(data["RESULT.json"])==RESULT_SHA and sha(data["diagnostics.json"])==DIAG_SHA,"different actual retained emitted source report")
    result=json.loads(data["RESULT.json"]);command=result["compiler"]
    need(result["outcome"]=="original_node_prefix_search_loop_private_root_fragment_rendered" and result["native_original_executed"] is False and
        result["rust_application_built_or_executed"] is False and command["status"]==2 and
        all(command[k+"_sha256"]==sha(data["translate."+k]) and command[k+"_bytes"]==len(data["translate."+k]) for k in ("stdout","stderr")) and
        json.loads(data["translate.stderr"])==result["first_reject"],"different actual retained lower source boundary/streams")
    need(result["selection"]["local_source_pins"]["internal/node/leaf.go"]==sha(raw),"different actual selected original leaf source custody")
    ir=json.loads(data["diagnostics.json"])["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]
    need(ir["root"]==ROOT and ir["status"]=="local_ir_checked" and ir["fragment"]["status"]=="fragment_rendered" and
        ir["fragment"]["rust_sha256"]=="3dac51c53128a5604ab63ac6b9a2fd8432834cf3b137aa53187ca81eaf0e67f9" and
        sha(ir["fragment"]["rust_fragment"].encode())==ir["fragment"]["rust_sha256"],"different actual retained emitted lower root")
    rows,updates=prove(ir,raw)
    # Copy the first exact source branch ordered targets only.
    copied=copy.deepcopy(ir);term=next(x for x in copied["dispatch_control"]["terms"] if x["block"]==rows[0]["block"]);term["targets"].reverse()
    try:prove(copied,raw)
    except ValueError as e:need(str(e)=="different actual original ordered source arm ingress","copied swapped target declined at different boundary")
    else:raise ValueError("copied swapped original source branch retained authority")
    copied=copy.deepcopy(ir);short=next(x for row in rows for x in row["short_circuit"]);term=next(x for x in copied["dispatch_control"]["terms"] if x["block"]==short["branch"]);term["targets"].reverse()
    try:prove(copied,raw)
    except ValueError as e:need("short-circuit" in str(e) or "OR" in str(e),"copied OR polarity declined at different boundary")
    else:raise ValueError("copied swapped retained OR polarity retained authority")
    # Copy a genuinely earlier available same-block control RHS sample:
    # move only the actual hi initialization load before lo's store and
    # repair serialized operation/store indexes to keep physical receipt
    # coordinates internally consistent.
    first,second=[x for x in updates if x["block"]==ir["loop_control"]["entry"]]
    need(first["instruction"]<second["producer"]<second["instruction"],"different actual consecutive initial update sample")
    copied=copy.deepcopy(ir);items=copied["instruction_rows"]
    idx=[i for i,x in enumerate(items) if x["block"]==first["block"]]
    part=[items[i] for i in idx];moving=part.pop(second["producer"]);part.insert(first["instruction"],moving)
    old_indexes={x["index"]:j for j,x in enumerate(part)}
    for j,x in enumerate(part):x["index"]=j
    for i,x in zip(idx,part):items[i]=x
    for write in copied["loop_control"]["stores"]:
        if write["block"]==first["block"]:write["instruction"]=old_indexes[write["instruction"]]
    try:prove(copied,raw)
    except ValueError as e:need("RHS producer sampling" in str(e),"copied RHS floor declined at different boundary")
    else:raise ValueError("copied prior source store sampling retained authority")
    # Five independently copied controls address the exact late
    # retained custody findings; the immutable actual archive stays
    # unchanged and no previous compiler/native/Rust is executed.
    def refused(candidate,wanted):
        try:prove(candidate,raw)
        except ValueError as e:need(str(e)==wanted,"copied retained source custody control declined at unrelated boundary")
        else:raise ValueError("copied retained source custody control was accepted")
    copied=copy.deepcopy(ir);c=copied["loop_control"]["continues"][0]
    next(t for t in copied["dispatch_control"]["terms"] if t["block"]==c["block"])["targets"]=[rows[0]["join"]]
    refused(copied,"different exact original source continue-to-post target")
    copied=copy.deepcopy(ir);target=next(r for r in copied["loop_control"]["stores"] if span(r["span"])==(69664,69672))
    lo=next(r for r in copied["loop_control"]["stores"] if span(r["span"])==(69539,69546))
    next(o for o in copied["instruction_rows"] if (o["block"],o["index"])==(target["block"],target["instruction"]))["places"]=[lo["place"]]
    refused(copied,"different exact actual source control-store destination")
    for expression,wanted in ((b"idx+1","different exact original source addition producer"),(b"mid + 1","different exact original source addition producer")):
        copied=copy.deepcopy(ir);candidates=[o for o in copied["instruction_rows"] if o["op"]=="binary" and o.get("token")=="+" and
              span(o["span"]) is not None and raw[span(o["span"])[0]:span(o["span"])[1]]==expression]
        need(len(candidates)==1,"different actual distinct source addition control");candidates[0]["token"]="-"
        refused(copied,wanted)
    copied=copy.deepcopy(ir);post=copied["loop_control"]["post"]
    next(t for t in copied["dispatch_control"]["terms"] if t["block"]==post)["targets"]=[copied["loop_control"]["done"]]
    refused(copied,"different actual original loop entry/post backedge receipt")
    copied=copy.deepcopy(ir);calls=[o for o in copied["instruction_rows"] if o["op"]=="call" and o.get("name")=="compareLeafKey"]
    need(len(calls)==1 and calls[0]["type"]=="func(a []byte, b []byte) int","different actual measured direct callable signature control")
    calls[0]["type"]="int"
    refused(copied,"different exact source operand producer identity/order")
    need(prove(ir,raw)==(rows,updates),"different restored actual source branch/update proof")
    print("RG_RETAINED_LOWER_BRANCH_ORDER "+json.dumps({"actual_branches":rows,"actual_updates":updates,
        "copied_swapped_targets_OR_polarity_and_early_rhs_refused":True,"copied_additional_source_custody_controls_refused":5,"copied_call_signature_control_refused":True,"archive":ARCHIVE,"source":SOURCE,
        "compiler_native_rust_executed":False,"old_nonreturn_cfg_available":True},sort_keys=True))
if __name__=="__main__":main()
