#!/usr/bin/env python3
"""Independent raw root-page type/header observations on the one frozen index.

This is not the original validator, Node traversal, a root selector, DB Open,
manifest/directory validation or a proof of an arbitrary index. The caller
must retain the actual original native process and exact selected source
before and after. The numeric Node type mask and LE field helper are bound
only to the original retained selected Go source, never guessed.
"""
import hashlib
import re
import zlib

PAGE_SIZE = 4096
INDEX_BYTES = 262144
INDEX_SHA = "d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931"
PRIOR_META_SHA = "cfad076e3006b28aa68ed40349db63362fa1be3ac23554d07a58d5e695c7dc35"
PRIOR_RECORD_SHA = "b1d47d38a585bab7502b36dccbc65605dc451138b3c8c42f9df80c586d6614bc"
NODE_SOURCES = {
    "builder.go": (63502, "305c92b87be83af6f5d210281294fe69ec905cbe9ece1c86dc840c788b3d0c7d"),
    "builder_work.go": (2410, "99ab27718150a08b00974eed7475e013705bf89f2cf0c8b99f030c55246f50ca"),
    "compact.go": (5359, "d329b8a8e7673423d72015eb1c0021e7ef90a266295c04506600760e3315395a"),
    "internal.go": (51574, "39a8a95407aa89633bd18f7d61101c5227eb2423e99a38b3c9317e6da3e7c59d"),
    "internal_prefix.go": (35191, "abdef11f332e8d4a1b69c8ebb1190076f900ded8fdc778f2bfbc58fa84514fdc"),
    "leaf.go": (82913, "a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0"),
    "leaf_columnar.go": (2286, "71586ec00398767f13076bc4212ab8d0c134fe5554af8711c093b10177e51279"),
    "leaf_prefix_v2.go": (2958, "8e27ba3300c1743cf8456fa95e26604423add060d6e631d91de977de000cc414"),
    "leaf_search_asm_amd64.go": (921, "60cd586846a6e477947aedf4b375a6e3c825969dd0a70da33879abe71a45eef9"),
    "leaf_valueptr.go": (296, "98f2c11c12cfd386409e02d5308cd7dddfa27a827a53f173175595ff2de3910f"),
    "node.go": (17532, "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33"),
    "primary_directory_native_mvcc.go": (2776, "81fb2ab941ad02a60902b079169151a1c0539e4ce2687ebcc4257994ee41c20f"),
    "primary_directory_v1.go": (13888, "1a7354672c5d7d9042167cde130def05f3c0ed19d079d5a89bcdbfe20d65c00c"),
    "projection_decode.go": (8374, "0b5c8d28e85669ebc6cc801b66a4de58603aa071fb6cf35ad6d20c3ec6b1caf8"),
    "projection_work.go": (1573, "2ef733ce22914081f3e5c387056d00aac0b245aa262685e6f29d2b1d94f605e9"),
    "split.go": (11579, "19eb8b7a14c6f4a9dc155ccb265dfbbe842023fb2397c3ff3876af28a38542a3"),
}
# Actual #872 source-only original Node lexical declaration name offsets.
MASK_OFFSET, U16_OFFSET, VIEW_OFFSET = 2008, 2162, 4630
PRIOR = (
    {"slot":0,"commit":1,"durable":1,"record_id":5,"record_sha":"2ad0638dab902a8907b1536bfe74b38028d829d9adbd5e6e7516b1e24d3c16df",
     "meta_sha":"15feec18b632c0ac6121bbe6f9c83515afe9fd95f667271d50d9a41611bd5607","record_crc":1121520268,
     "root_digest":"81b2d625a1063aeac8fede32e08d6672220e707f30e56d464c12779e786550cb",
     "projection":"851d1419303be66df048962a5505c406c72975959e646466b9096539d5fcb6a9",
     "manifest":"bb45efece5fc0c5a112dc044b7f7c49c9b0a776de228ef15c4a0babe93b71ab4",
     "fields":[1,2,3,9,12611770119823220057,4,16,0,1,0,0,0]},
    {"slot":1,"commit":2,"durable":2,"record_id":11,"record_sha":"06794a37d62ea2c300c3ee31c2573c828c38c8f75620904d3eb7ef403236c40e",
     "meta_sha":"3861fb9831971399b186e29226aff8c0ff75b4926370cc9ef1c7e9cf6754b523","record_crc":1025469968,
     "root_digest":"59cac3185374a9fac5614d8093791f7863e4cb2f6ff47f2b61d4a60361ccd28a",
     "projection":"43e71de1fa2eb35b29dfd9eb99ea37c6b8ce65fea2e3a484192e198cc18e36ef",
     "manifest":"c9ccd2d17b70ce6c4485a2a7409b969d3544a514692024263a1bb7f793bfbf57",
     "fields":[2,9,3,15,12611770119823220057,10,455,2,1,0,0,0]},
)
CANDIDATE_FIELDS = ("commit_seq","user_root_page_id","system_root_page_id","total_pages","store_id",
                    "manifest_first_page","manifest_byte_len","manifest_entries","manifest_pages",
                    "dir_root_page_id","dir_physical_count","dir_logical_count")


def require(ok, detail):
    if not ok:
        raise ValueError(detail)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def le(raw, offset, width):
    require(0<=offset and 0<width and offset+width<=len(raw),"different physical page-field extent")
    return int.from_bytes(raw[offset:offset+width],"little")


def header(raw):
    require(type(raw) is bytes and len(raw)==PAGE_SIZE,"different full original page extent")
    return {"page_id":le(raw,0,8),"checksum":le(raw,8,4),"flags":le(raw,12,2),
            "count":le(raw,14,2),"computed_checksum":zlib.crc32(raw[:8]+bytes(4)+raw[12:])&0xffffffff}


def function_region(raw, name_offset, name):
    # The actual name offsets are independently retained lexical source
    # metadata; verify the exact physical function anchor before reading
    # only its ordinary brace-delimited source region.
    prefix=b"func "+name
    start=name_offset-5
    require(start>=0 and raw[start:start+len(prefix)]==prefix,"different original Node source function anchor")
    opening=raw.index(b"{",name_offset)
    depth=0
    token=re.compile(rb"//[^\n]*|/\*.*?\*/|\"(?:\\.|[^\"\\])*\"|'(?:\\.|[^'\\])*'|`[^`]*`|[{}]",re.S)
    for m in token.finditer(raw,opening):
        if m.group()==b"{":
            depth+=1
        elif m.group()==b"}":
            depth-=1
            if depth==0:
                return raw[start:m.end()],raw[opening+1:m.start()]
    raise ValueError("missing exact original Node function extent")


def source_compact(raw):
    # For these exact simple retained helper regions, strip comments
    # and whitespace, not executable operators or other source tokens.
    raw=re.sub(rb"//[^\n]*|/\*.*?\*/",b"",raw,flags=re.S)
    return re.sub(rb"\s+",b"",raw)


def authenticate_node_source(node_sources):
    """Check exact retained selected Go source and derive the original mask.

    This is a pure preflight; a missing/unsupported source form is a STOP
    before native launch. The actual physical source is already in the
    authorized original restore. No source acquisition or compilation here.
    """
    require(isinstance(node_sources,dict) and set(node_sources)==set(NODE_SOURCES),
            "different exact original selected Node Go source roster")
    for name,(size,digest) in NODE_SOURCES.items():
        raw=node_sources[name]
        require(type(raw) is bytes and len(raw)==size and sha(raw)==digest,
                "different actual retained Node source bytes: "+name)
    node=node_sources["node.go"]
    require(node[MASK_OFFSET:MASK_OFFSET+len(b"pageTypeMask")]==b"pageTypeMask",
            "different original pageTypeMask physical name anchor")
    end=node.index(b"\n",MASK_OFFSET)
    mask_line=node[MASK_OFFSET:end].split(b"//",1)[0].strip()
    # Actual first source preflight measured a typed named bit expression,
    # not a literal. Authenticate the complete original const group and
    # resolve its bounded uint16 literal/OR/complement dependency chain.
    # Unknown operators, identifiers, types or forward/cyclic bindings
    # still refuse. No guessed numeric mask or arbitrary evaluation.
    group=node[598:2080]
    group_sha=sha(group)
    require(group_sha=="6cc8d8afa17bffc29ff4104ffa694781882697645d96f8c722cefd56fe220769",
            "different actual original Node const group")
    declarations={}
    for line in group.splitlines():
        line=line.split(b"//",1)[0].strip()
        if line in (b"",b"const (",b")"):
            continue
        match=re.fullmatch(rb"([A-Za-z_][A-Za-z_0-9]*)(?:[ \t]+(uint16))?[ \t]*=[ \t]*(.+)",line)
        require(match is not None,"unproved original Node const declaration")
        name,typ,expr=match.groups()
        require(name not in declarations,"duplicate original Node const declaration")
        declarations[name]=(typ,expr.strip(),len(declarations))
    known={}
    def uint16_constant(name):
        if name in known:
            return known[name]
        require(name in declarations,"unbound actual original Node flag constant")
        typ,expr,ordinal=declarations[name]
        def prior(identifier):
            require(identifier in declarations and declarations[identifier][2]<ordinal,
                    "unproved original Node flag const dependency order")
            return uint16_constant(identifier)
        literal=re.fullmatch(rb"0[xX][0-9A-Fa-f_]+|0[bB][01_]+|0[oO][0-7_]+|[0-9_]+",expr)
        if literal:
            require(typ==b"uint16","unproved actual original typed flag literal")
            lower=expr.replace(b"_",b"").decode("ascii").lower()
            if lower.startswith(("0x","0o","0b")):
                value=int(lower,0)
            elif len(lower)>1 and lower.startswith("0"):
                value=int(lower,8)
            else:
                value=int(lower,10)
        elif re.fullmatch(rb"\^[ \t]*[A-Za-z_][A-Za-z_0-9]*",expr):
            require(typ in (None,b"uint16"),"different actual typed flag complement")
            value=prior(expr[1:].strip())^0xffff
        elif re.fullmatch(rb"[A-Za-z_][A-Za-z_0-9]*(?:[ \t]*\|[ \t]*[A-Za-z_][A-Za-z_0-9]*)+",expr):
            require(typ in (None,b"uint16"),"different actual typed flag union")
            value=0
            for identifier in expr.split(b"|"):
                value|=prior(identifier.strip())
        else:
            raise ValueError("unproved actual original Node uint16 flag constant expression: "+name.decode("ascii"))
        require(0<=value<=0xffff,"different actual original uint16 flag width")
        known[name]=value
        return value
    require(re.fullmatch(rb"pageTypeMask[ \t]*=[ \t]*\^nodeFlagMask",mask_line) is not None
            and declarations.get(b"NodeHeaderSize",(None,None,None))[1]==b"page.PageHeaderSize",
            "different actual original Node mask/header source binding")
    mask=uint16_constant(b"pageTypeMask")
    require(known.get(b"leafNodeFlagMask")==0xf440 and known.get(b"internalNodeFlagMask")==0x0b80
            and known.get(b"nodeFlagMask")==0xffc0 and mask==0x003f
            and mask&3==3 and mask&4==4,"different independently measured original Node typed flag expression")
    flags=[{"name":name.decode("ascii"),"value":known[name],"type":"uint16",
            "expression_sha256":sha(declarations[name][1])}
           for name in declarations if name in known]
    # Exact newly retained actual original helper and cached type
    # source spans; they are not guessed direct-expression spellings.
    field_decl,field_body=function_region(node,U16_OFFSET,b"getUint16At")
    field_raw=node[2157:2263]
    require(field_decl+b"\n"==field_raw
            and sha(field_raw)=="f76d55fdcc370f3b33884acbbf49b84e2f275cf7efc2824f50967a84573c0009"
            and source_compact(field_body)==b"_=b[off+1]returnuint16(b[off])|uint16(b[off+1])<<8"
            and source_compact(field_decl).startswith(b"funcgetUint16At(b[]byte,offint)uint16{"),
            "different actual original Node u16 byte-order helper")
    view_decl,view_body=function_region(node,VIEW_OFFSET,b"NewNodeView")
    view_raw=node[4625:4849]
    view=source_compact(view_body)
    require(view_decl+b"\n"==view_raw
            and sha(view_raw)=="373c7e65a4ef2aa61b84264a806a1de3d825622b5f3975034762c829fd1bf252"
            and view==b"n:=Node{data:data}iflen(data)>=NodeHeaderSize{flags:=getUint16At(data,12)n.ptype=page.PageType(flags&pageTypeMask)n.count=getUint16At(data,14)}returnn",
            "different actual original NodeView cached flags/type expression")
    accessor=node[6934:6990]
    require(sha(accessor)=="6b5d87b2cde01cc01023b67577ddfd45e434728766ddae1e64773998ec25608c"
            and source_compact(accessor)==b"func(n*Node)Type()page.PageType{returnn.ptype}",
            "different actual original Node cached type accessor")
    return {"actual_selected_node_source_count":len(NODE_SOURCES),
            "node_go_sha256":sha(node),"mask_constant_offset":MASK_OFFSET,
            "mask_constant_sha256":sha(mask_line),"const_group_sha256":group_sha,
            "typed_flag_constants":flags,"page_type_mask":mask,
            "u16_helper_sha256":sha(field_raw),"u16_mode":"little_endian_source",
            "new_node_view_sha256":sha(view_raw),"type_accessor_sha256":sha(accessor),
            "type_cached_field":"ptype","type_byte_offset":12}


def prior_records(index, observation):
    require(type(index) is bytes and len(index)==INDEX_BYTES and sha(index)==INDEX_SHA,
            "different actual frozen original writer index")
    require(isinstance(observation,dict)
            and observation["schema"]=="treedb-original597-native-root-record-transcript-proof/v1"
            and observation["index_sha256"]==INDEX_SHA and observation["index_bytes"]==INDEX_BYTES
            and observation["physical_page_count"]==64
            and observation["prior_meta_stderr_bytes"]==2703
            and observation["prior_meta_stderr_sha256"]==PRIOR_META_SHA
            and observation["actual_stdout_bytes"]==0 and observation["actual_stdout_sha256"]==sha(b"")
            and observation["actual_stderr_bytes"]==1816 and observation["actual_stderr_sha256"]==PRIOR_RECORD_SHA
            and observation["actual_complete_transcript_equal"] is True
            and observation["decoded_meta_slots"]==2 and observation["accepted_record_candidates"]==2
            and observation["pager_closed"] is True and observation["selected_root_claim"] is False
            and observation["root_closure_validation"] is False and observation["database_open_claim"] is False
            and observation["node_traversal"] is False,
            "different prior independently verified actual root-record observation")
    records=observation["candidate_records"]
    require(isinstance(records,list) and len(records)==len(PRIOR)==2,"different complete prior root-record candidates")
    for r,pin in zip(records,PRIOR,strict=True):
        start=pin["record_id"]*PAGE_SIZE
        raw=index[start:start+PAGE_SIZE]
        meta_raw=index[pin["slot"]*PAGE_SIZE:(pin["slot"]+1)*PAGE_SIZE]
        actual_header=header(raw)
        require(sha(meta_raw)==pin["meta_sha"]
                and (actual_header["page_id"],actual_header["flags"],actual_header["count"])==(pin["record_id"],0x0a,0)
                and actual_header["checksum"]==actual_header["computed_checksum"]==pin["record_crc"]
                and le(raw,24,2)==1
                and (le(raw,32,8),le(raw,40,8),le(raw,48,8),le(raw,56,8),le(raw,64,8))==
                    (pin["commit"],pin["durable"],pin["fields"][1],pin["fields"][2],pin["fields"][3]),
                "different independently checked actual prior record/raw source relation")
        require(r["accepted"] is True and r["slot"]==pin["slot"] and r["record_page_id"]==pin["record_id"]
                and r["index_offset"]==start and r["bytes"]==PAGE_SIZE
                and r["page_sha256"]==sha(raw)==pin["record_sha"]
                and r["meta_sha256"]==pin["meta_sha"]
                and r["header"]==actual_header and r["header"]["checksum"]==pin["record_crc"]
                and r["record_version"]==1 and r["durable_seq"]==pin["durable"]
                and r["expected_root_digest"]==r["stored_root_digest"]==r["computed_root_digest"]==pin["root_digest"]
                and r["projection_digest"]==pin["projection"] and r["manifest_digest"]==pin["manifest"]
                and set(r["fields"])==set(CANDIDATE_FIELDS)
                and [r["fields"][name] for name in CANDIDATE_FIELDS]==pin["fields"],
                "different exact prior actual candidate record/physical source join")
    return records


def root_page(index, slot, role, page_id, page_limit, mask):
    require(type(page_id) is int and type(page_limit) is int and 2<=page_id<page_limit<=len(index)//PAGE_SIZE,
            "independent original root-page bounds check failed")
    start=page_id*PAGE_SIZE
    raw=index[start:start+PAGE_SIZE]
    h=header(raw)
    # The original validator calls real Pager.Get first; an IO/read or
    # early verification error can only come from actual native output.
    # On this positive bounded fixture, refuse rather than invent it.
    require(h["checksum"]==h["computed_checksum"],"independent original root-page checksum mismatch")
    require(h["page_id"]==page_id,"independent original root-page ID header mismatch")
    typ=h["flags"]&mask
    require(typ in (0x03,0x04),"independent original unexpected root page type: "+str(typ))
    # Original validator does not require a count or full Flags match.
    return {"slot":slot,"role":role,"page_id":page_id,"page_limit":page_limit,
            "index_offset":start,"page_bytes":len(raw),"page_sha256":sha(raw),"header":h,
            "node_cached_type":typ,"independent_valid":True}


def verify(index:bytes, prior_root_record_observation:dict, stdout:bytes, stderr:bytes, *, node_sources:dict)->dict:
    """Compare actual four original root-page observations, not select a root."""
    source=authenticate_node_source(node_sources)
    records=prior_records(index,prior_root_record_observation)
    require(type(stdout) is bytes and stdout==b"" and type(stderr) is bytes and stderr,
            "different actual original root-page native streams")
    physical=len(index)//PAGE_SIZE
    observed=[]
    lines=[f"root_page_pages {physical}"]
    for r,pin in zip(records,PRIOR,strict=True):
        slot=pin["slot"]
        fields=r["fields"]
        lines.append(f'root_page_meta {slot} {pin["commit"]} {pin["durable"]} {pin["record_id"]}')
        lines.append(f'root_page_record {slot} {pin["record_id"]} true')
        limit=fields["total_pages"] or physical
        require(2<=limit<=physical,"different actual candidate page limit")
        user,system=fields["user_root_page_id"],fields["system_root_page_id"]
        lines.append(f'root_page_candidate {slot} {fields["commit_seq"]} {user} {system} {fields["total_pages"]} {limit}')
        for role,page_id in (("user",user),("system",system)):
            require(page_id!=0,"different prior actual nonzero root relation")
            row=root_page(index,slot,role,page_id,limit,source["page_type_mask"])
            observed.append(row)
            lines.append(f"root_page_check {slot} {role} {page_id} {limit} true")
    require([(r["slot"],r["role"],r["page_id"],r["page_limit"]) for r in observed]==
            [(0,"user",2,9),(0,"system",3,9),(1,"user",9,15),(1,"system",3,15)]
            and observed[1]["page_sha256"]==observed[3]["page_sha256"],
            "different exact actual prior candidate root-page relations")
    lines.extend(("root_page_summary 2 2 4 4 true","root_page_done true"))
    expected=("\n".join(lines)+"\n").encode("ascii")
    if stderr!=expected:
        a,b=stderr.splitlines(),expected.splitlines()
        mismatch=next((j for j,(x,y) in enumerate(zip(a,b)) if x!=y),min(len(a),len(b)))
        raise ValueError(f"different actual root-page transcript at line {mismatch+1}; actual SHA256 {sha(stderr)}, independent expected SHA256 {sha(expected)}")
    return {"schema":"treedb-original597-native-root-page-transcript-proof/v1",
            "index_bytes":len(index),"index_sha256":sha(index),"physical_page_count":physical,
            "prior_native_root_record_stderr_sha256":PRIOR_RECORD_SHA,
            "actual_stdout_bytes":len(stdout),"actual_stdout_sha256":sha(stdout),
            "actual_stderr_bytes":len(stderr),"actual_stderr_sha256":sha(stderr),
            "actual_complete_transcript_equal":True,"decoded_meta_slots":2,"accepted_record_candidates":2,
            "root_page_checks":4,"valid_root_page_checks":4,"pager_closed":True,
            "authenticated_node_source":source,"observations":observed,"unique_physical_root_pages":3,
            "shared_system_root_same_raw_page_under_distinct_limits":True,
            "selected_root_claim":False,"root_closure_validation":False,"database_open_claim":False,
            "node_traversal":False,"manifest_directory_validation":False}
