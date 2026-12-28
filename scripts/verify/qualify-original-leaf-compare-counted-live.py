#!/usr/bin/env python3
"""Original compareLeafKey on authentic frozen leaf keys and bounded derived
controls. Retained generated Rust only; no original compiler or Writer replay.
"""
import argparse, copy, hashlib, importlib.util, json, os, re, shutil, struct
from pathlib import Path, PurePosixPath
FIXTURE="testdata/typed_ir/treedb_original_leaf_compare_counted_live/"
SOURCE_ZIP=(327354,"149e62b71c7a22280afed30b34895d428ca085364b43ea21bc2f48b80106ec94")
SOURCE_RESULT="d31e9e0150473c84f3aaa92d9bc6b7c3158511843625b770e979f74f239d43e1"
SOURCE_DIAG="ffcefe8d9521d89e3376115379d54727c4ec4443faac3238db2de7c48ead10aa"
SOURCE_FILES={"root.rs":(35884,"56b49512c703c4c8c9452746e1906c61406dafd4566f29e660689b123224bbb7"),
              "go_memory_types.rs":(82,"58a6544b8fe85733bf83a2e4f411eb59bc356ebf6443a0623b84217061c0025d")}
RUNTIME={"go_memory.rs":"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523",
         "go_callable.rs":"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"}
PAGE_SHA="6eca34cf9bea342f3a1dff5c30fb96e4c90a164be8a7b493236b6816f7d21e86"
ROSTER_SHA="c362607d46f17014b064840862465e1e67ff7fea42ca5a88002f2f8fa7892bfb"
SDK={
 "bytes/bytes.go":"2228844174e0f9b5e751bade463cb9ad5f0cd8ef209f5cabcb3cc18d8844438c",
 "bytes/buffer.go":"4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119",
 "bytes/reader.go":"5b42a3100971836c10b1e0d3699b46cffd41c8be23d09e1642ee42ff795dc6ab",
 "bytes/iter.go":"628f8dc51af2c70325050c0125340ec01c6a7da84c53f2f5ae3ec040c7e5fc6f",
 "internal/bytealg/compare_native.go":"a5de9fede104ba03d3c627fbb837ff870896d8a730359056c5e870147ea47023",
 "internal/bytealg/compare_amd64.s":"9e9482d340d3ff9a4b2aae6350fe02e80938d2cffea2ddf7f209d9c77ea93c15",
}
def exact_module(path,name,digest):
    raw=path.read_bytes()
    if path.is_symlink() or hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()!=digest:raise ValueError("different exact prior definition-only helper "+name)
    spec=importlib.util.spec_from_file_location(name,path)
    if spec is None or spec.loader is None:raise ValueError("unavailable exact definition-only helper")
    module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
    if path.read_bytes()!=raw:raise ValueError("changed exact definition-only helper")
    return module

def checked_source(prior,witness,archive,original,proof):
    require,sha,pin=prior.require,prior.sha,prior.pin
    files=prior.read_zip(archive,SOURCE_ZIP,max_members=7,limit=8<<20)
    require(set(files)=={"RESULT.json","diagnostics.json","translate.stdout","translate.stderr","root.rs","go_memory_types.rs","fragment-pins.json"},
        "different exact verified original compare source artifact roster")
    require(sha(files["RESULT.json"])==SOURCE_RESULT and sha(files["diagnostics.json"])==SOURCE_DIAG,
        "different immutable actual original source report bytes")
    result=json.loads(files["RESULT.json"]);diag=json.loads(files["diagnostics.json"])
    require(result["outcome"]=="original_leaf_compare_private_fragment_observed" and result["local_status"]=="local_ir_checked" and
        result["native_original_executed"] is False and result["rust_application_built_or_executed"] is False and
        result["diagnostics_sha256"]==SOURCE_DIAG and json.loads(files["translate.stderr"])==result["first_reject"]==diag["normal_failure"] and
        result["checked_source"]["complete"] is True and result["checked_source"]["packages"]==19 and result["checked_source"]["declarations"]==1932,
        "different measured source-only compiler receipt")
    local=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["local_body"]
    focus=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]
    raw=prior.physical(original/"internal/node/leaf.go")
    require(len(raw)==82913 and sha(raw)==witness.FILE_SHA and len(focus["sites"])==19 and focus["root"]==witness.ORIGINAL_ID and
        [r["site"] for r in focus["sites"]]==[r["site"] for r in result["focus"]["sites"]] and
        local["declaration"]==result["checked_source"]["root"] and local["status"]=="local_ir_checked" and
        (local["blocks"],local["instructions"],local["values"],local["places"])==(113,338,294,153),
        "different exact authentic original source/local IR")
    require(witness.measure_counted_stock(local,raw)==result["local_ir"]["counted_stock"],"different qualified retained counted stock receipt")
    def positive_fragment(ir,report):
        outer=ir["fragment"]
        require(ir["status"]=="local_ir_checked" and outer["status"]=="fragment_rendered" and not outer.get("failure") and
            report["fragment"]["status"]=="fragment_rendered" and not report["fragment"].get("failure") and
            [k for k,v in outer.items() if k.endswith("receipt") and isinstance(v,dict)]==["scalar_stock_receipt"],
            "different positive-only retained original source fragment status/receipt")
        return outer["scalar_stock_receipt"]
    frag=positive_fragment(local,result)
    for state in ("refused","blocked_by_local_ir"):
        copied=copy.deepcopy(local);copied["fragment"]["status"]=state;copied["fragment"]["failure"]="copied refusal with phantom receipt"
        try:positive_fragment(copied,result)
        except ValueError:pass
        else:raise ValueError("accepted copied refusal attached to generated source receipt")
    emitted,runtime=witness.measured_fragment_assets(local,frag)
    require(runtime==RUNTIME and json.loads(files["fragment-pins.json"])==result["fragment"] and
        result["fragment"]["measured_endian_stock_source_pins"]==witness.ENDIAN_STOCK_PINS and
        frag["rust_symbol"]=="s_1_g_compareLeafKey" and
        all(emitted[path]==files[path] and tuple(pin(files[path]))==want for path,want in SOURCE_FILES.items()),
        "different actual generated comparator type/root and runtime receipt")
    assets={path:files[path] for path in SOURCE_FILES}
    for x in frag["runtime_sources"]:
        data=x["source"].encode()
        require(x["path"] not in assets and sha(data)==RUNTIME[x["path"]],"different actual runtime source bytes")
        assets[x["path"]]=data
    require(set(assets)==set(SOURCE_FILES)|set(RUNTIME),"different exact retained generated/Rust runtime roster")
    # Independent source/IR checks for the late witness-only review.
    extra=additional_receipts(prior,witness,local,raw)
    for path,data in assets.items():prior.write(proof/path,data)
    prior.jsonfile(proof/"retained-original-compare-source.json",{"source_zip":SOURCE_ZIP,"result_sha256":SOURCE_RESULT,
         "diagnostics_sha256":SOURCE_DIAG,"source_hashes":{n:pin(v) for n,v in assets.items()},"additional_source_ir_custody":extra,"copied_refusal_receipt_controls":2})
    return assets,frag["rust_symbol"],witness.ENDIAN_STOCK_PINS

def additional_receipts(prior,witness,local,raw):
    require=prior.require
    def verify(ir):
        stock=ir["scalar_stock"];affine=stock["affine"];counted=stock["counted"]
        def span(r):return r["go_start"],r["go_end"]
        def key(rows,f):
            result={f(r):r for r in rows};require(len(result)==len(rows),"duplicate independent original IR row");return result
        ops=key(ir["instruction_rows"],lambda r:(r["block"],r["index"]))
        by_block={}
        for r in ops.values():by_block.setdefault(r["block"],[]).append(r)
        for rows in by_block.values():rows.sort(key=lambda x:x["index"])
        producers=key([{"id":v,"op":r} for r in ops.values() for v in r["results"]],lambda r:r["id"])
        places=key(ir["place_rows"],lambda r:r["id"])
        branches=key(ir["branches"],lambda r:r["block"]);jumps=key(ir["jumps"],lambda r:r["block"])
        returns=key(ir["returns"],lambda r:r["block"])
        calls=key(stock["calls"],lambda r:span(r["source"]))
        views=key(affine["views"],lambda r:span(r["source"]))
        # Exact source argument ordinal, not just common enclosing call.
        slot_views={}
        for a,b,part,kind,_,name in witness.SITES:
            if kind!="opaque_callable":continue
            for arg,match in enumerate(re.finditer(rb"[ab]\[[^\]]+\]",part)):
                extent=(a+match.start(),a+match.end())
                require(extent not in slot_views,"duplicate exact original view argument source")
                slot_views[extent]=((a,b),arg,match.group())
        require(set(slot_views)==set(views) and len(views)==18,"different exact source affine view arguments")
        for extent,v in views.items():
            site,arg,text=slot_views[extent];c=calls[site]
            require(arg<len(c["inputs"]) and c["inputs"][arg]==v["result"],
                    "different exact original affine view argument ordinal")
        # The checked minimum assignment is in actual block1.
        entry=affine["min_branch"];require(entry==1,"different actual checked original entry")
        successors={}
        for k,r in branches.items():successors[k]=list(r["targets"])
        for k,r in jumps.items():
            require(k not in successors,"duplicate original control terminator");successors[k]=[r["target"]]
        for k in returns:
            require(k not in successors,"duplicate original return/control terminator");successors[k]=[]
        def reachable(start,omit=None):
            seen=set();todo=[start]
            while todo:
                b=todo.pop()
                if b in seen:continue
                require(1<=b<=ir["blocks"],"invalid actual selected CFG block")
                seen.add(b)
                require(b in successors,"reachable original block lacks serialized terminator")
                for i,n in enumerate(successors[b]):
                    if omit!=(b,i):todo.append(n)
            return seen
        all_reachable=reachable(entry)
        minslot=affine["min_symbol"]
        def sample_slot(v,slot,source_span,block):
            r=producers[v]["op"]
            require(r["op"]=="load" and r["block"]==block and span(r["span"])==source_span and len(r["places"])==1 and
                places[r["places"][0]]["kind"]=="symbol" and places[r["places"][0]]["symbol"]==slot,
                "different checked original sampled canonical source slot")
            return r
        def const_value(v,expected,source_span,block):
            r=producers[v]["op"]
            require(r["op"]=="const" and r.get("scalar_constant")==str(expected) and r["block"]==block and span(r["span"])==source_span,
                "different checked original constant sample")
            return r
        for extent,v in views.items():
            text=slot_views[extent][2].replace(b" ",b"")
            limits=text[2:-1].split(b":");require(len(limits)==2,"different original two-index window")
            lo,hi=limits
            if lo.startswith(b"minLen-"):
                require(hi==b"minLen","different original affine minimum-relative bound")
                required=int(lo[len(b"minLen-"):])
            elif hi:
                required=int(hi)
            else:
                required=int(lo)
            require(required>0 and v["required_min"]==required,"different original affine required lower bound")
            b=branches[v["guard_branch"]];edge=v["guard_edge"]
            require(edge in (0,1) and b["targets"][edge]==v["guard_target"] and len(b["inputs"])==1,
                    "different actual affine guard edge")
            row=producers[b["inputs"][0]]["op"];a,z=span(row["span"]);text=raw[a:z]
            m=re.fullmatch(rb"minLen (>=|>|<=|<|==) ([0-9]+)",text)
            require(m is not None and row["op"]=="binary" and row["token"]==m[1].decode() and len(row["inputs"])==2 and
                    row["block"]==b["block"],"different exact original affine source guard predicate")
            lo=sample_slot(row["inputs"][0],minslot,(a,a+6),b["block"])
            hi=const_value(row["inputs"][1],int(m[2]),(z-len(m[2]),z),b["block"])
            require(lo["index"]<hi["index"]<row["index"],"different ordered original guard operands")
            token=m[1];bound=int(m[2])
            if edge==0 and token in (b">=",b"=="):lower=bound
            elif edge==0 and token==b">":lower=bound+1
            elif edge==1 and token==b"<":lower=bound
            elif edge==1 and token==b"<=":lower=bound+1
            else:raise ValueError("original affine guard edge does not prove a lower bound")
            require(lower>=required and b["block"] in all_reachable and v["block"] in reachable(v["guard_target"]) and
                    v["block"] not in reachable(entry,(b["block"],edge)),
                    "different actual affine lower bound or dominating checked edge")
        # Exact source comparison operands belong to their own consumer.
        loop_start=raw.index(b"for i := 0; i < minLen; i++ {",witness.DECL_START,witness.DECL_END)
        loop_end=raw.index(b"\n\tif la < lb",loop_start)
        loop=raw[loop_start:loop_end]
        reads=key(counted["reads"],lambda r:span(r["source"]))
        for comparison in re.finditer(rb"a\[i\] (!=|<) b\[i\]",loop):
            a=loop_start+comparison.start();z=loop_start+comparison.end()
            left=reads[a,a+4];right=reads[z-4,z]
            require(left["consumer"]==right["consumer"],"different exact counted comparison operand association")
            c=producers[left["consumer"]]["op"]
            require(span(c["span"])==(a,z) and c["token"]==comparison[1].decode() and c["inputs"]==[left["result"],right["result"]],
                "different exact source comparison ordered byte read operands")
        # The complete live proof was already measured; independently
        # rejoin the serialized initialization, header, fresh copy, and
        # increment of the same canonical induction slot.
        slot=counted["index_symbol"];init_start=loop_start+len(b"for ")
        init_end=init_start+len(b"i := 0");cond_start=init_end+2
        cond_end=cond_start+len(b"i < minLen");post_start=cond_end+2;post_end=post_start+3
        init=by_block[counted["entry"]][-3:];header=by_block[counted["header"]];post=by_block[counted["post"]]
        def store(r,v,sp,place_sp):
            require(r["op"]=="store" and r["inputs"]==[v] and span(r["span"])==sp and len(r["places"])==1 and
                places[r["places"][0]]["symbol"]==slot and span(places[r["places"][0]]["span"])==place_sp,
                "different exact original induction store")
        def decl(r,sp):
            require(r["op"]=="declare" and r["symbol"]==slot and span(r["span"])==sp,"different exact original induction declaration")
        require(len(init)==3 and len(header)==3 and len(post)==7,"different actual original induction instruction chronology")
        zero=init[0]["results"][0];const_value(zero,0,(init_end-1,init_end),counted["entry"])
        decl(init[1],(init_start,init_end));store(init[2],zero,(init_start,init_end),(init_start,init_start+1))
        cond=header[2];require(cond["op"]=="binary" and cond["token"]=="<" and span(cond["span"])==(cond_start,cond_end) and
            cond["inputs"]==[header[0]["results"][0],header[1]["results"][0]],"different exact original induction header")
        sample_slot(cond["inputs"][0],slot,(cond_start,cond_start+1),counted["header"])
        sample_slot(cond["inputs"][1],minslot,(cond_end-6,cond_end),counted["header"])
        full=(loop_start,loop_end)
        copied=post[0]["results"][0];sample_slot(copied,slot,full,counted["post"])
        decl(post[1],full);store(post[2],copied,full,full)
        load=post[3]["results"][0];sample_slot(load,slot,(post_start,post_end),counted["post"])
        one=post[4]["results"][0];const_value(one,1,(post_start,post_end),counted["post"])
        add=post[5];require(add["op"]=="binary" and add["token"]=="+" and add["inputs"]==[load,one] and
            span(add["span"])==(post_start,post_end),"different exact original induction +1 operation")
        store(post[6],add["results"][0],(post_start,post_end),(post_start,post_start+1))
        return {"view_argument_ordinals":len(views),"guard_lower_bounds_and_dominance":len(views),
                "exact_comparison_pairs":2,"exact_induction_operations":13}
    result=verify(local)
    # Copied, self-consistently modified receipt rows are rejected by
    # the same verifier used for the immutable actual original rows.
    def refuse(label,mutate):
        copied=copy.deepcopy(local);mutate(copied)
        try:verify(copied)
        except (ValueError,KeyError,IndexError):return label
        raise ValueError("accepted copied changed original source/IR "+label)
    def swap_view(ir):
        row=next(x for x in ir["scalar_stock"]["calls"] if len(x["inputs"])==2);row["inputs"].reverse()
        op=next(r for r in ir["instruction_rows"] if (r["block"],r["index"])==(row["block"],row["instruction"]))
        op["inputs"].reverse()
    def swap_pairs(ir):
        rows=ir["scalar_stock"]["counted"]["reads"];a,b=rows[0]["consumer"],rows[2]["consumer"]
        for r in rows:r["consumer"]=b if r["consumer"]==a else a
        aa,bb=[next(r for r in ir["instruction_rows"] if v in r["results"]) for v in (a,b)]
        aa["inputs"],bb["inputs"]=bb["inputs"],aa["inputs"]
    def wrong_min(ir):
        ir["scalar_stock"]["affine"]["views"][0]["required_min"]=1
    def wrong_edge(ir):
        row=ir["scalar_stock"]["affine"]["views"][0];b=next(x for x in ir["branches"] if x["block"]==row["guard_branch"])
        row["guard_edge"]=1-row["guard_edge"];row["guard_target"]=b["targets"][row["guard_edge"]]
    def wrong_increment(ir):
        post=ir["scalar_stock"]["counted"]["post"]
        row=next(x for x in ir["instruction_rows"] if x["block"]==post and x["op"]=="const" and x.get("scalar_constant")=="1")
        row["scalar_constant"]="2"
    result["copied_refusals"]=[refuse(label,fn) for label,fn in (("argument_ordinal",swap_view),("comparison_source_pair",swap_pairs),
        ("required_min",wrong_min),("guard_edge",wrong_edge),("induction_increment",wrong_increment))]
    return result

def sdk_receipt(prior,proof,original,go,env,endian):
    require=prior.require
    raw=prior.run(proof,"stock-goroot",prior.shared.verified_tool_command(go,"env","GOROOT"),original,env)
    root=Path(raw.decode().strip()).resolve(strict=True)
    require((root/"bin/go").resolve(strict=True)==go,"different selected actual stock Go root")
    raw=prior.run(proof,"stock-byte-comparison-list",prior.shared.verified_tool_command(go,"list","-json","-mod=readonly","bytes","internal/bytealg"),original,env)
    rows=list(prior.fifth.source.stream_json(raw));by={r["ImportPath"]:r for r in rows}
    require(len(rows)==len(by)==2 and set(by)=={"bytes","internal/bytealg"},"different actual selected bytes/bytealg metadata")
    for path,row in by.items():
        require(row.get("Standard") is True and row.get("Goroot") is True and Path(row["Dir"]).resolve(strict=True)==root/"src"/path,
            "different actual canonical selected SDK package")
    require(set(by["bytes"]["GoFiles"])=={"bytes.go","buffer.go","reader.go","iter.go"} and
        by["bytes"].get("Imports",[]).count("internal/bytealg")==1 and
        by["internal/bytealg"]["GoFiles"].count("compare_native.go")==1 and
        by["internal/bytealg"]["SFiles"].count("compare_amd64.s")==1,"different actual selected bytes comparison source roster")
    expected={**SDK,**{"encoding/binary/"+k:v for k,v in endian.items()}}
    actual={k:prior.sha(prior.physical(root/"src"/k)) for k in expected}
    def check(pins):require(pins==expected,"different independently measured selected SDK source pins")
    check(actual);bad=dict(actual);bad["bytes/bytes.go"]="0"*64
    try:check(bad)
    except ValueError:pass
    else:raise ValueError("accepted copied wrong bytes source digest")
    prior.jsonfile(proof/"independent-stock-source-pins.json",{"files":actual,"copied_refusal":True})
    return actual

def native_compare(prior,repo,prior_repo,original,work,db,proof,go,endian,outcome):
    require=prior.require;native=prior.native;old=prior.old;shared=prior.shared
    native.check_snapshot_inputs()
    env=prior.fifth.native_environment(original,work,proof,go)
    sdk=sdk_receipt(prior,proof,original,go,env,endian)
    entries=native.pinned_tree(original,old.ORIGINAL,old.ORIGINAL_TREE)
    for name,want in (("go.mod","01d10380cb96f256d108836a4a5dce102752068d"),("go.sum","fe7fef4db2959524b6e3cd89c721a31c540924ea")):
        require(entries[name]==("100644","blob",want),"different original native manifest")
    mod=native.git_bytes(original,"cat-file","blob",entries["go.mod"][2]);summ=native.git_bytes(original,"cat-file","blob",entries["go.sum"][2])
    require(prior.blob(mod)==entries["go.mod"][2] and prior.blob(summ)==entries["go.sum"][2],"different original manifest object")
    source=prior.tracked(repo,FIXTURE+"native_probe.go");observer=prior.tracked(repo,FIXTURE+"native_observer.go.txt")
    donor=prior.tracked(prior_repo,"testdata/typed_ir/treedb_original_node_lower_native_diagnostic/native_observer.go.txt","ceee33c95832f9c98733a671f5341eabce02c47d")
    a=b"func rgLowerDiagnosticKeys(data []byte) [][]byte {";z=b"\n\nfunc RustyGopherLowerSearchDiagnostic("
    require(donor.count(a)==donor.count(z)==observer.count(b"// @EXACT_DECODER@")==1,"different exact prior source decoder definition")
    decoder=donor[donor.index(a):donor.index(z)]
    observer=observer.replace(b"// @EXACT_DECODER@",decoder)
    require(observer.count(decoder)==1,"different exact copied fixture-only decoder")
    tree_observer=prior.tracked(prior.fifth_repo,prior.fifth.FIXTURE+"native_next_observer.go.txt","d893e3b6dfb8b111581a92d3fe83ee06273bcb50")
    module="treedb.dev/leaf-compare-counted-witness";discover=work/"native-discovery"
    native.native_module(discover,mod,summ,original,source,module);before=prior.census(discover)
    rows=native.selected_list(discover,proof,"native-discovery-source",env,go)
    selected,mandatory,dirs=prior.local_selection(rows,original,module);require(prior.census(discover)==before,"changed native discovery")
    paths=set(mandatory);paths.update(name for name in entries if PurePosixPath(name).parent.as_posix() in dirs)
    snapshot=work/"native-snapshot";manifest=native.stage_pinned_files(original,snapshot,entries,paths)
    observer_paths={"treedb.dev/internal/node":"internal/node/zz_rusty_gopher_leaf_compare_witness.go",
        "treedb.dev/internal/tree":"internal/tree/zz_rusty_gopher_next_witness.go"}
    for path,raw in ((observer_paths["treedb.dev/internal/node"],observer),(observer_paths["treedb.dev/internal/tree"],tree_observer)):
        require(path not in entries and path not in manifest,"different exclusive native observer source")
        dest=snapshot/native.safe_path(path);prior.write(dest,raw);dest.chmod(0o400)
        manifest[path]={"git":prior.blob(raw),"pin":prior.pin(raw),"mode":0o400}
    native.verify_snapshot(snapshot,manifest)
    prior.jsonfile(proof/"native-original-source-snapshot.json",{"commit":old.ORIGINAL,"tree":old.ORIGINAL_TREE,"files":manifest,
        "fixture_decoder_git":prior.blob(decoder)})
    root=work/"native";native.native_module(root,mod,summ,snapshot,source,module);before=prior.census(root)
    selected2,required2,dirs2=prior.local_selection(native.selected_list(root,proof,"native-snapshot-selected-source",env,go),snapshot,module,observer_paths=observer_paths)
    require((selected2,required2,dirs2)==(selected,mandatory,dirs),"different native immutable selected source roster")
    native.verify_snapshot(snapshot,manifest);require(prior.census(root)==before,"changed native observer source")
    binary=work/"native-compare"
    prior.run(proof,"native-build",shared.verified_tool_command(go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"."),root,env)
    bp=prior.pin(prior.physical(binary));native.verify_snapshot(snapshot,manifest);require(prior.census(root)==before,"changed native build input")
    old.check_db(db);page=work/"private-leaf.bin";matrix=work/"private-matrix.tsv"
    outcome["native_original_attempted"]=True
    prior.run(proof,"native-original",[binary,db,page,matrix],root,env,timeout=60)
    outcome["native_original_executed"]=True
    old.check_db(db);native.verify_snapshot(snapshot,manifest);prior.source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    require(prior.census(root)==before and prior.pin(prior.physical(binary))==bp,"changed actual native selected source or binary")
    stderr=prior.physical(proof/"native-original.stderr")
    require(prior.physical(proof/"native-original.stdout")==b"","unexpected native original stdout")
    input_bytes,expected,decoded=independent_matrix(prior,prior.physical(page))
    require(prior.physical(matrix)==input_bytes and stderr==expected,"different actual original native matrix or independently expected comparator transcript")
    prior.jsonfile(proof/"real-leaf-matrix.json",{"page":prior.pin(prior.physical(page)),"key_roster_sha256":ROSTER_SHA,
        "key_count":160,"real_rows":478,"derived_rows":94,"matrix":prior.pin(input_bytes),"expected_observations":prior.pin(expected),
        "decoded":decoded,"selected_ref":[1,0,2139095041,4,1073745410,0],"read_only_and_no_writer_replay":True})
    return matrix,expected,{"binary":bp,"observations":prior.pin(stderr),"sdk":sdk}

def independent_matrix(prior,raw):
    require=prior.require
    require(len(raw)==4096 and prior.sha(raw)==PAGE_SHA,"different independent exact actual page bytes")
    def read(i):
        require(0<=i<=len(raw)-2,"different actual directory bounds");return struct.unpack_from("<H",raw,i)[0]
    require(read(12)==0xf044 and read(14)==160,"different actual selected expanded PrefixV2 header")
    count=read(14);valdir=16+2*count;flags=valdir+2*count;prefix=flags+count;rev=prefix+2*count;end=rev+8*count;base=read(16)
    require(end<=base<=len(raw),"different selected key blob base")
    keys=[];last=b""
    for i in range(count):
        lo=read(16+2*i);hi=read(16+2*(i+1)) if i+1<count else len(raw);pre=read(prefix+2*i)
        require(base<=lo<=hi<=len(raw) and pre<=len(last) and (i%16!=0 or pre==0),"different independent exact physical prefix/suffix")
        k=last[:pre]+raw[lo:hi];require(k and (not i or last<k),"different independent strict actual key order")
        keys.append(k);last=k
    roster=b"".join(str(len(k)).encode()+b":"+k for k in keys)
    require(prior.sha(roster)==ROSTER_SHA and keys[0]==b"alpha/0000" and keys[-1]==b"alpha/0160","different authentic decoded key roster")
    matrix=[];observations=[]
    def desc(x):return False,0,len(x),x
    def check(label,a,b):
        def fields(d):
            nil,lo,hi,backing=d;return ["true" if nil else "false",str(lo),str(hi),backing.hex()]
        x=a[3][a[1]:a[2]];y=b[3][b[1]:b[2]];want=(x>y)-(x<y)
        matrix.append("\t".join([label]+fields(a)+fields(b)+[str(want)])+"\n")
        observations.append(f"{label}|{want}|{want}|true\n")
    for i,k in enumerate(keys):check(f"real-self-{i:03d}",desc(k),desc(k))
    for i,(a,b) in enumerate(zip(keys,keys[1:])):
        check(f"real-forward-{i:03d}",desc(a),desc(b));check(f"real-reverse-{i:03d}",desc(b),desc(a))
    seed=keys[79]
    for n in (0,1,2,3,4,5,7,8,9,15,16,17,23,24,25,31,32,33,64):
        a=bytes(seed[i%len(seed)] for i in range(n));check(f"derived-equal-{n:02d}",desc(a),desc(a))
        if n:
            for pos in sorted({0,n//2,n-1}):
                b=bytearray(a);b[pos]^=128;check(f"derived-diff-{n:02d}-{pos:02d}",desc(a),desc(bytes(b)))
        check(f"derived-prefix-{n:02d}",desc(a),desc(a+b"\xff"))
    nil=(True,0,0,b"");empty=desc(b"")
    check("derived-nil-empty",nil,empty);check("derived-empty-nil",empty,nil);check("derived-nil-real",nil,desc(keys[0]))
    backing=b"\xa5\x5a\x11"+keys[79]+b"\xff\x22\x33\x44";offset=(False,3,3+len(keys[79]),backing)
    check("derived-offset-equal",offset,desc(keys[79]));check("derived-offset-other",offset,desc(keys[80]))
    require(len(matrix)==len(observations)==572,"different bounded full actual/derived comparator matrix")
    return "".join(matrix).encode(),"".join(observations).encode(),{"first":keys[0].hex(),"last":keys[-1].hex(),"keys_blob_base":base,"header_end":end}

def rust_compare(prior,repo,work,proof,inputs,symbol,matrix,expected,rustc,outcome):
    require=prior.require
    src=work/"rust-src";src.mkdir();build=work/"rust-build";build.mkdir()
    driver=prior.tracked(repo,FIXTURE+"rust_probe.rs").decode()
    require(driver.count("@METHOD@")==1,"different exact independent Rust caller ABI")
    driver=driver.replace("@METHOD@",symbol);require("@" not in driver,"different exact resolved caller")
    exact={**inputs,"main.rs":driver.encode()}
    for name,raw in exact.items():prior.write(src/name,raw)
    paths={src/name for name in exact};before=prior.census(src)
    home=work/"rust-home";home.mkdir();tmp=work/"rust-tmp";tmp.mkdir();tools=work/"rust-tools";tools.mkdir()
    tools_rows={}
    for name in ("rustc","cc","gcc","ar","as","ld","ranlib","strip","sh","uname"):
        chosen=str(rustc) if name=="rustc" else shutil.which(name)
        require(chosen,"different selected Rust linker tool")
        target=Path(chosen).resolve(strict=True);raw=prior.physical(target)
        require(os.access(target,os.X_OK),"different selected executable linker tool")
        (tools/name).symlink_to(target);tools_rows[name]={"path":str(target),"pin":prior.pin(raw)}
    require(shutil.which("go",path=str(tools)) is None and shutil.which("cc",path=str(tools))==str(tools/"cc"),"different Go-free Rust/linker PATH")
    require(tuple(tools_rows["rustc"]["pin"])==(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"),"different pinned Rust compiler")
    env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    version=prior.run(proof,"rustc-version",[rustc,"--version","--verbose"],src,env)
    require(b"release: 1.93.1" in version and b"host: x86_64-unknown-linux-gnu" in version,"different exact Rust toolchain")
    result={};matrix_pin=prior.pin(prior.physical(matrix))
    for mode,level,debug in (("debug","0","yes"),("release","3","no")):
        crate="original_counted_compare_"+mode;binary=build/crate;dep=build/(crate+".d")
        prior.run(proof,"rust-"+mode+"-build",[rustc,"--edition=2021","--crate-name="+crate,"-C","opt-level="+level,"-C","debug-assertions="+debug,
            "-C","panic=unwind","-C","linker="+str(tools/"cc"),"--out-dir",build,"--emit=link,dep-info","main.rs"],src,env,timeout=240)
        bp=prior.pin(prior.physical(binary));dr=prior.physical(dep);rules={}
        for line in dr.decode().splitlines():
            lhs,sep,rhs=line.partition(": ")
            if sep and lhs in (str(binary),str(dep)):
                require(lhs not in rules,"duplicate actual Rust dep output rule");rules[lhs]=rhs.split(" ")
        require(set(rules)=={str(binary),str(dep)} and rules[str(binary)]==rules[str(dep)],"different actual exact Rust output dep rules")
        linked=[]
        for item in rules[str(binary)]:
            path=Path(item);path=Path(os.path.abspath(path if path.is_absolute() else src/path))
            require(path.resolve(strict=True)==path and path.is_file(),"different actual physical linked source");linked.append(path)
        require(len(linked)==len(set(linked))==5 and set(linked)==paths and prior.census(src)==before,"different exact five linked original comparator source assets")
        prior.write(proof/("rust-"+mode+".d"),dr)
        require(prior.pin(prior.physical(matrix))==matrix_pin,"changed private actual canonical matrix before Rust")
        prior.run(proof,"rust-"+mode+"-compare",[binary,matrix],src,env,timeout=60,expect=(b"",expected))
        require(prior.pin(prior.physical(binary))==bp and prior.physical(dep)==dr and prior.census(src)==before and
            prior.pin(prior.physical(matrix))==matrix_pin,"changed linked Rust source/binary/input")
        for name,row in tools_rows.items():
            require((tools/name).resolve(strict=True)==Path(row["path"]) and prior.pin(prior.physical(Path(row["path"])))==row["pin"],"changed exact selected Rust tool")
        require(shutil.which("go",path=str(tools)) is None,"Go unexpectedly present after Rust run")
        outcome["rust_modes_executed"].append(mode)
        result[mode]={"binary":bp,"dependency_sha256":prior.sha(dr),"source_prerequisites":len(paths),
            "observations":prior.pin(prior.physical(proof/("rust-"+mode+"-compare.stderr")))}
    prior.jsonfile(proof/"rust-source-custody.json",{"inputs":{n:prior.pin(raw) for n,raw in exact.items()},"tools":tools_rows,
        "rustc_version":prior.pin(version),"go_free_path":True,"linked_modes":result})
    return result

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repo","original","prior-repo","writer","source-proof","work","rustc","go-tool"):
        p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    for path in (a.repo,a.original,a.prior_repo,a.writer,a.source_proof,a.rustc,a.go_tool):
        if not path.is_absolute() or path.resolve(strict=True)!=path:raise ValueError("different actual physical comparison input")
    prior=exact_module(a.prior_repo/"scripts/verify/qualify-original-node-lower-search-live.py","qualified_storage_native_definition_helpers","4841b3b9e45d30c3a9d81988c77e93ee621a1b50")
    witness=exact_module(a.repo/"scripts/verify/qualify-treedb-original-leaf-compare-counted-stock.py","qualified_exact_original_source_witness","a0c5f07307221a098885cef2e848d9c41d957f96")
    require=prior.require;old=prior.old
    for repo,head,tree in ((a.prior_repo,"1ad26b859737c90b58f2a090293f5f10331e87cb","6a3122dbad9e9ec1cb6f9dce563abd2c9bac643e"),
        (prior.fifth_repo,prior.FIFTH_COMMIT,prior.FIFTH_TREE),(prior.compare_repo,prior.COMPARE_HEAD,prior.COMPARE_TREE),
        (a.original,old.ORIGINAL,old.ORIGINAL_TREE)):
        prior.source_pin(repo,head,tree)
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different private fresh comparator work")
    work.mkdir();proof=work/"proof";proof.mkdir();db=work/"db"
    outcome={"status":"failed","native_original_attempted":False,"native_original_executed":False,"rust_modes_executed":[],
        "original_compiler_replayed":False,"old_native_lower_or_writer_replayed":False}
    try:
        inputs,symbol,endian=checked_source(prior,witness,a.source_proof,a.original,proof)
        old.restore_db(a.writer,db,proof)
        matrix,expected,native=native_compare(prior,a.repo,a.prior_repo,a.original,work,db,proof,a.go_tool,endian,outcome)
        rust=rust_compare(prior,a.repo,work,proof,inputs,symbol,matrix,expected,a.rustc,outcome)
        old.check_db(db)
        for repo,head,tree in ((a.prior_repo,"1ad26b859737c90b58f2a090293f5f10331e87cb","6a3122dbad9e9ec1cb6f9dce563abd2c9bac643e"),
            (prior.fifth_repo,prior.FIFTH_COMMIT,prior.FIFTH_TREE),(prior.compare_repo,prior.COMPARE_HEAD,prior.COMPARE_TREE),
            (a.original,old.ORIGINAL,old.ORIGINAL_TREE)):
            prior.source_pin(repo,head,tree)
        require(tuple(prior.pin(prior.physical(a.source_proof)))==SOURCE_ZIP,"changed authenticated original generated source archive")
        require(len(expected.splitlines())==572 and outcome["rust_modes_executed"]==["debug","release"],"different complete comparator parity census")
        outcome.update({"status":"PASS","original_method":"compareLeafKey","actual_real_key_rows":478,"derived_rows":94,
            "observations":prior.pin(expected),"native":native,"rust":rust,"actual_page_sha256":PAGE_SHA,"decoded_key_roster_sha256":ROSTER_SHA,
            "selected_readonly_fixture_acquisition_only":True,"general_application_authority":False,"new_stock_provider":False})
    except Exception as error:
        raw=str(error).encode(errors="replace")
        outcome["failure"]={"type":type(error).__name__,"bytes":len(raw),"sha256":hashlib.sha256(raw).hexdigest(),
                            "excerpt":raw[:4096].decode(errors="replace"),"truncated":len(raw)>4096}
        raise
    finally:
        if outcome["status"]!="PASS":
            # On failure export only bounded output excerpts and full
            # sizes/digests, never unqualified raw source or streams.
            logs=sorted(proof.glob("*.stderr"))
            rows=[]
            for path in logs[:32]:
                require(path.resolve(strict=True)==path and path.is_file(),"different private failure stream path")
                digest=hashlib.sha256();n=0;prefix=b""
                with path.open("rb") as stream:
                    for chunk in iter(lambda:stream.read(65536),b""):
                        n+=len(chunk);digest.update(chunk)
                        if len(prefix)<4096:prefix=(prefix+chunk)[:4096]
                rows.append({"name":path.name,"bytes":n,"sha256":digest.hexdigest(),
                    "excerpt":prefix.decode(errors="replace"),"truncated":n>4096})
            prior.jsonfile(proof/"failure-diagnostics.json",{"streams":rows,"stream_count":len(logs),"truncated_stream_count":len(logs)>32})
        prior.jsonfile(proof/"RESULT.json",outcome);print("RG_ORIGINAL_COUNTED_LEAF_COMPARE_PARITY "+json.dumps(outcome,sort_keys=True),flush=True)
if __name__=="__main__":main()
