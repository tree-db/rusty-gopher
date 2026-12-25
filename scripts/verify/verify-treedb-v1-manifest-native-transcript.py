"""Independent frozen original V1 dependency-manifest native transcript proof.

Pure verifier only: no Go or Rust command, native replay, database open,
root choice, V2 traversal, source acquisition, generated reader, or file
mutation. Authenticate exact original source and existing native writer
bytes; derive only the original source's checked physical manifest and
local captured-inventory relationships. The separate native observer
must actually invoke the original Go functions successfully.
"""
import hashlib
import re
import stat
import types
import zlib
from pathlib import Path

INDEX_BYTES = 262144
INDEX_SHA = "d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931"
PRIOR_CHECKER_SHA = "aaa9ab72d4b14f83f11d3383077cc2725914a2bdbb0fbf3f1beba6e37865a738"
PRIOR_CHECKER_BYTES = 19934
LOG_FILES = {
    "value_vlog/value-l0-000001.log": (62650,"2cb8c17b023cb492ea7f1597cfd3495d45f6f46c34517b5fb9cddae65a3bc2f0"),
    "leaf_vlog/value-l255-000001.log": (12049,"fe079df09fa02985315da095f2067d469b9624071ae7478c9dc71e3432230fa4"),
}
SOURCE_FILES = {
    "readonly/readonly.go": (28688,"3f07c20009144a8a7d7e374b6f2476afefa46247f0db5d0f75b7502cda505761"),
    "readonly/vlog.go": (24121,"f6fa247c3c138cbadac8094d30597d305b487608655afffa7838719c58372b40"),
    "engine/page/page.go": (11054,"912cd9d5f5c9a4d6e32b0bdcdaf9d81522b5501b6ba79503ca25bfba57013a40"),
    "engine/page/value_log.go": (513,"5daa429d4be36177e181de4a8cf10bab96fa8bd39d852b53de53c422dbfb9e03"),
}
# Physical declarations independently retained from H two exact source
# region receipts, plus prior exact checked source candidate regions
# for the same unchanged local page and readonly owners.
SOURCE_REGIONS = [
    ("readonly/readonly.go", 13560, 17264, "86f177c09f93aa1653a41c74d7fe1553ecf7d460e77436a150d9c6d3b5653da6", "validateDependencyManifestV1"),
    ("readonly/readonly.go", 18572, 20611, "376658c900abc6ad70ead6f6f52adc9c631e312e3178a9a48b63914cdcf01e95", "validateDependencyEntryBytes"),
    ("readonly/readonly.go", 12607, 12729, "1bc9a8d23981bf605b08acd726952ee9c740a692f99942726f59bb0ca16379b1", "original_call_site"),
    ("readonly/readonly.go", 17925, 18026, "81b42ca1ea7e8a957b24f6e252eea0cde5d9aa678eba8e4f177ec99d058d975a", "original_call_site"),
    ("readonly/vlog.go", 6217, 6476, "0ea526c604d374822ca72d5b9d183444e6bb62cae2aa1bc797ea003eff2ae398", "hasSegmentWithMinSize"),
    ("readonly/vlog.go", 1843, 2571, "ae681ea1c2e4634936a0756136c5f325194ab2688f6e55927a0b238b98f2b605", "ParseSegmentFileID"),
    ("readonly/readonly.go", 505, 555, "cccc0434ef7fd8c62215ee63d03358c17b2456e47ba6385322719cf13442bf56", "original const defaultChunkSize"),
    ("readonly/readonly.go", 594, 630, "267a12e6063e4923b3e041edbeb8d664b976885689ad54ed42b0e08db77d5c6f", "original const dependencyManifestPageHeaderV1"),
    ("readonly/readonly.go", 631, 711, "8cb19999f3d1a806ed9a7f7da34439472feb511345aa5b264a6d32422de0ead9", "original const dependencyManifestPayloadV1"),
    ("readonly/readonly.go", 712, 754, "1a68cf34dee51951d4e3c0247fabae2eda83a1e791592def7d516db28357a6c5", "original const maxDependencyManifestBytesV1"),
    ("readonly/readonly.go", 1053, 1131, "46a06c4ee0845e0f1f97c736bbb0c805d5d4014edbbe5f7dd5e081284e19caa5", "original var dependencyManifestPageMagicV1"),
    ("readonly/readonly.go", 1132, 1210, "49eba7e677126f128b96447fdaa40f8756cc6a801acba9ed2ac3133b873da157", "original var dependencyManifestBodyMagicV1"),
    ("readonly/readonly.go", 4351, 4552, "6c6d4523057aa55b22336a6bdc7210766bb5c520dc9d05fca97cc83fb3c82abb", "original Open handoff call"),
    ("readonly/readonly.go", 4393, 4653, "298d02c862b9dfec07e70967e4ef4da4e0d2a4f874251549c4954c7692eaa324", "original Open handoff call"),
    ("readonly/readonly.go", 4549, 4756, "7429abaf5721320ce30cb8e28aa31c6043204867eadb16edac37fbbd2e047128", "original Open handoff call"),
    ("readonly/readonly.go", 4632, 4851, "20790e8dd12c8fcd63843e95154bcee712ffdd9a20b65084499608130cee2b83", "original Open handoff call"),
    ("readonly/readonly.go", 4879, 5050, "aec69dc2c43e43ac936ce3ba43fe50b33a44a61ff45ef294aa27d2d762a99817", "original Open handoff call"),
    ("readonly/vlog.go", 1106, 1144, "af885d92244efc0c8df5bbc1122fda27665bee32a650fda827d74c804bed233d", "original const seqBits"),
    ("readonly/vlog.go", 1145, 1189, "4eead30a251f4113a28ce6e8ddbb65a0dd22fedc1bbb655ecc834ed588f6b088", "original const maxLaneID"),
    ("readonly/vlog.go", 1190, 1233, "5e0bea2455d54fe2a548ebc03c1efa0396d38184281d0bd27ee569d3b40a92e2", "original const maxSegmentSeq"),
    ("readonly/vlog.go", 2946, 3037, "1b0ebeca67987d2b90f79de6dffc147e588719b307d1c32af4824955c27783f6", "original const defaultFrameCacheMaxBytes"),
    ("readonly/vlog.go", 3286, 3468, "d102ac0d72de1d954d1592b9ce74053bf29e5568febab6b7dc6d98a8121147cf", "vlogSegment type"),
    ("readonly/vlog.go", 3470, 3880, "d9a1d099b539ffc17b6fcce7f508c2e6e16c89991a0436623d5f3f57c37b2eaa", "vlogStore type"),
    ("readonly/vlog.go", 3882, 4203, "1eae0e54a6df47cbb772c5f2bf1554965dc0e3f9775cb936190cf48f976dd138", "newVLogStore"),
    ("readonly/vlog.go", 4303, 5180, "cb265d31f176d3c70c264a2a6326bd119fef71ff7d04341522c8f2a9d0730ae0", "scanLocalDir"),
    ("readonly/vlog.go", 6478, 6805, "c186ed533097defd1ea3fdc8744807f49c376e7aed335c166ac75e1768a6ee22", "registerSegment"),
    ("readonly/vlog.go", 6807, 7355, "d24dbe7bdf2f2702f128e72b39ddb905af4049eda722897129a1151d3947ac87", "close"),
    ("engine/page/value_log.go", 292, 365, "0b849e34f63722d149c59cf60f7e55cd1e6baeb05a3acf46b02d7478cd7377db", "ValueLogFileID"),
    ("readonly/vlog.go", 2573, 2718, "a14b0699ef89a0852a9f0faede9cc1c06f345298b1830a1931fcad0ba7393315", "decodeFileID"),
    ("readonly/vlog.go", 5996, 6215, "c9f4dc8c23081752553a8f7108f9e1dfe56d78d6c0baac1c219e81b52b5650c1", "allowsCompactLeafPayload"),
]


def require(ok, detail):
    if not ok:
        raise ValueError(detail)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def read_regular(path, size, digest):
    path = Path(path).absolute()
    require(path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),
            "different original canonical regular verifier file")
    data=path.read_bytes()
    require(len(data)==size and sha(data)==digest, "different exact original verifier bytes")
    return data


def le(raw, start, width):
    require(type(start) is int and type(width) is int and 0<=start and 0<width and start+width<=len(raw),
            "different original physical little-endian field extent")
    return int.from_bytes(raw[start:start+width],"little")


def checked_source_regions(source_files):
    require(isinstance(source_files,dict) and set(source_files)==set(SOURCE_FILES),
            "different complete pinned original input source roster")
    for name,(size,digest) in SOURCE_FILES.items():
        data=source_files[name]
        require(type(data) is bytes and len(data)==size and sha(data)==digest,
                "different exact immutable original Go source: "+name)
    for name,start,end,digest,role in SOURCE_REGIONS:
        raw=source_files[name]
        require(0<=start<end<=len(raw) and sha(raw[start:end])==digest,
                "different original source region: "+name+":"+role)


# Resolve only explicitly assigned ordinary Go integer constants
# in the exact original authenticated files. No execution of Go
# source or arbitrary expression evaluation. Unused unrelated
# declarations do not become provider/source permissions.
ASSIGNED_CONST = re.compile(rb"^([A-Za-z_][A-Za-z_0-9]*)(?:[ \t]+([A-Za-z_][A-Za-z_0-9]*))?[ \t]*=[ \t]*(.+)$")
CONST_GROUP = re.compile(rb"(?ms)^[ \t]*const[ \t]*\([ \t]*(?://[^\r\n]*)?(?:\r?\n)(.*?)^[ \t]*\)")
CONST_SINGLE = re.compile(rb"(?m)^[ \t]*const[ \t]+([^\r\n]+)$")
EXPR_TOKEN = re.compile(r"0[xX][0-9a-fA-F_]+|[0-9][0-9_]*|[A-Za-z_][A-Za-z_0-9]*|<<|>>|&\^|[()*+\-|&^]")

def assigned_constants(data):
    out={}
    source_rows=[]
    for m in CONST_GROUP.finditer(data):
        source_rows.extend(m.group(1).splitlines())
    source_rows.extend(m.group(1) for m in CONST_SINGLE.finditer(data))
    for line in source_rows:
        line=line.split(b"//",1)[0].strip()
        m=ASSIGNED_CONST.fullmatch(line)
        if m is None:
            continue
        name=m.group(1).decode("ascii")
        # A use below must resolve uniquely; unrelated complex
        # definitions remain opaque and unused.
        try:
            expr=m.group(3).decode("ascii")
        except UnicodeDecodeError:
            continue
        require(name not in out, "ambiguous explicitly assigned original constant: "+name)
        out[name]=expr
    return out


def scalar_row(data, offset, name):
    encoded=name.encode("ascii")
    require(data[offset:offset+len(encoded)]==encoded, "different original constant physical name anchor: "+name)
    end=data.index(b"\n",offset)
    raw=data[offset:end].split(b"//",1)[0].strip()
    m=ASSIGNED_CONST.fullmatch(raw)
    require(m is not None and m.group(1)==encoded, "unproved original explicitly assigned constant: "+name)
    return m.group(3).decode("ascii")


def bounded_int_expression(expr, resolve):
    require(isinstance(expr,str) and expr.strip(), "empty original integer expression")
    tokens=[]; pos=0
    while pos<len(expr):
        if expr[pos].isspace():
            pos+=1
            continue
        m=EXPR_TOKEN.match(expr,pos)
        require(m is not None, "unsupported exact original integer expression: "+expr)
        tokens.append(m.group())
        pos=m.end()
    index=0
    precedence={"|":1,"^":1,"+":1,"-":1,"<<":2,">>":2,"&":2,"&^":2,"*":2}
    limit=1<<64

    def atom():
        nonlocal index
        require(index<len(tokens), "truncated original integer expression: "+expr)
        t=tokens[index];index+=1
        if t=="(":
            v=parse(1)
            require(index<len(tokens) and tokens[index]==")", "different original integer expression delimiters")
            index+=1
            return v
        if t in ("+","-"):
            v=atom()
            return v if t=="+" else -v
        if re.fullmatch(r"(?:0[xX][0-9a-fA-F]+(?:_[0-9a-fA-F]+)*|[0-9]+(?:_[0-9]+)*)",t):
            q=t.replace("_","")
            if not q.lower().startswith("0x"):
                require(q=="0" or not q.startswith("0"), "unsupported original octal integer form")
            return int(q,16 if q.lower().startswith("0x") else 10)
        require(re.fullmatch(r"[A-Za-z_][A-Za-z_0-9]*",t) is not None,
                "unsupported original integer atom "+t)
        if t=="uint32" and index<len(tokens) and tokens[index]=="(":
            index+=1;v=parse(1)
            require(index<len(tokens) and tokens[index]==")", "different original uint32 cast")
            index+=1
            return v&0xffffffff
        return resolve(t)

    def parse(minimum):
        nonlocal index
        lhs=atom()
        while index<len(tokens):
            op=tokens[index]
            level=precedence.get(op,0)
            if level<minimum:
                break
            index+=1
            rhs=parse(level+1)
            if op in ("<<",">>"):
                require(0<=rhs<64 and lhs>=0, "unproved original shift extent")
                lhs=(lhs<<rhs) if op=="<<" else (lhs>>rhs)
            elif op=="|":lhs=lhs|rhs
            elif op=="^":lhs=lhs^rhs
            elif op=="&":lhs=lhs&rhs
            elif op=="&^":lhs=lhs&~rhs
            elif op=="*":lhs=lhs*rhs
            elif op=="+":lhs=lhs+rhs
            elif op=="-":lhs=lhs-rhs
            require(-limit<lhs<limit, "unproved original integer expression width")
        return lhs

    value=parse(1)
    require(index==len(tokens) and type(value) is int and -limit<value<limit,
            "different complete original integer expression: "+expr)
    return value


def resolver(rows, extra=None):
    active=set();used={}
    extra={} if extra is None else dict(extra)
    def resolve(name):
        if name in extra:
            require(type(extra[name]) is int,"different original scalar parameter")
            return extra[name]
        if name in used:
            return used[name]
        require(name in rows and name not in active,
                "unproved actual original integer binding: "+name)
        active.add(name)
        value=bounded_int_expression(rows[name],resolve)
        active.remove(name)
        used[name]=value
        return value
    return resolve,used


def authenticate_manifest_source(source_files):
    """Pure original source preflight; no output grant or original execution.

    Full file pins and independently known original body/const anchors
    precede extraction of actual source-bound numeric expressions. The
    retained laneBits and page ValueLogFileID expression values were not
    assumed from example names or earlier fixture runs.
    """
    checked_source_regions(source_files)
    ro=source_files["readonly/readonly.go"]
    vl=source_files["readonly/vlog.go"]
    pg=source_files["engine/page/page.go"]
    vlog_id=source_files["engine/page/value_log.go"]

    page_rows=assigned_constants(pg)
    id_rows=assigned_constants(vlog_id)
    require(not set(page_rows)&set(id_rows), "ambiguous actual page package constant binding")
    page_rows.update(id_rows)
    for off,name in ((211,"PageSize"),(1512,"PageTypeDependencyManifest")):
        exact=scalar_row(pg,off,name)
        require(page_rows.get(name)==exact,"different original page constant binding: "+name)
    resolve_page,used_page=resolver(page_rows)
    page_size=resolve_page("PageSize")
    page_type=resolve_page("PageTypeDependencyManifest")
    require(page_size==4096 and 0<=page_type<=0xffff,"different actual physical manifest page type/extent")

    vlog_rows=assigned_constants(vl)
    for start,end,name in ((1106,1144,"seqBits"),(1145,1189,"maxLaneID"),(1190,1233,"maxSegmentSeq")):
        at=vl.index(name.encode("ascii"),start,end)
        exact=scalar_row(vl,at,name)
        require(vlog_rows.get(name)==exact,"different original VLog scalar binding: "+name)
    resolve_vlog,used_vlog=resolver(vlog_rows)
    lane_bits=resolve_vlog("laneBits")
    seq_bits=resolve_vlog("seqBits")
    max_lane=resolve_vlog("maxLaneID")
    max_seq=resolve_vlog("maxSegmentSeq")
    require(0<lane_bits<31 and seq_bits==31-lane_bits
            and max_lane==(1<<lane_bits)-1 and max_seq==(1<<seq_bits)-1,
            "different original lane/sequence integer dependency relationships")

    # Actual original ValueLogFileID source region has already been
    # authenticated by full file and independent original declaration
    # hash. Restrict to one exact receiverless uint32 parameter and
    # single returned integer expression; no function evaluation.
    fn=vlog_id[292:365].decode("ascii")
    m=re.fullmatch(r"func\s+ValueLogFileID\s*\(\s*([A-Za-z_][A-Za-z_0-9]*)\s+uint32\s*\)\s*uint32\s*\{\s*return\s+([^;{}\n]+)\s*\}",fn)
    require(m is not None, "unproved original ValueLogFileID source expression")
    parameter,expr=m.groups()
    require(parameter not in page_rows and re.search(r"\b"+re.escape(parameter)+r"\b",expr),
            "different original ValueLogFileID actual parameter use")
    # Resolve expression bindings on the two real immutable original
    # filenames, never a guessed identifier or extra input. All later
    # actual candidates use this same pinned source expression.
    for path in LOG_FILES:
        segment=parse_segment_number(path.encode("ascii"),max_lane,max_seq,seq_bits)
        require(segment is not None,"original captured filename not parseable through checked source: "+path)
        resolve_one,used_one=resolver(page_rows,{parameter:segment})
        value=bounded_int_expression(expr,resolve_one)
        require(0<=value<=0xffffffff,"different original ValueLogFileID uint32 result")
        used_page.update(used_one)

    # Derive these direct authenticated original readonly declarations.
    # The payload formula contains exactly the pinned page selector
    # and already resolved readonly header constant.
    def readonly_expression(name,start,end):
        at=ro.index(name.encode("ascii"),start,end)
        return scalar_row(ro,at,name)
    expr_header=readonly_expression("dependencyManifestPageHeaderV1",594,630)
    expr_max=readonly_expression("maxDependencyManifestBytesV1",712,754)
    expr_chunk=readonly_expression("defaultChunkSize",505,555)
    def unexpected(name):
        raise ValueError("unproved original readonly integer binding: "+name)
    header=bounded_int_expression(expr_header,unexpected)
    max_manifest=bounded_int_expression(expr_max,unexpected)
    default_chunk=bounded_int_expression(expr_chunk,unexpected)
    expr_payload=readonly_expression("dependencyManifestPayloadV1",631,711)
    require(re.sub(r"\s+","",expr_payload)=="page.PageSize-dependencyManifestPageHeaderV1",
            "different original manifest payload capacity expression")
    payload=page_size-header
    def magic(name,start,end):
        raw=ro[start:end].strip()
        m=re.fullmatch(re.escape(name.encode("ascii"))+rb"[ \t]*=[ \t]*\[8\]byte\{([^{}]+)\}",raw)
        require(m is not None,"unproved original manifest magic byte literal: "+name)
        values=[]
        for term in m.group(1).split(b","):
            t=term.strip()
            if t==b"0": values.append(0)
            else:
                require(re.fullmatch(rb"'[A-Z0-9]'",t) is not None,"unproved original manifest magic byte")
                values.append(t[1])
        require(len(values)==8,"different actual original manifest magic extent")
        return bytes(values)
    page_magic=magic("dependencyManifestPageMagicV1",1053,1131)
    body_magic=magic("dependencyManifestBodyMagicV1",1132,1210)
    require(header==96 and payload>0 and max_manifest>=16 and default_chunk>0,
            "different original manifest header/payload/max or pager chunk geometry")
    return {"page_size":page_size,"page_type":page_type,"manifest_header":header,
            "manifest_payload_capacity":payload,"max_manifest_bytes":max_manifest,
            "actual_default_pager_chunk_bytes":default_chunk,
            "manifest_page_magic_hex":page_magic.hex(),"manifest_body_magic_hex":body_magic.hex(),
            "original_source_file_sha256":{name:pin[1] for name,pin in SOURCE_FILES.items()},
            "authenticated_source_region_count":len(SOURCE_REGIONS),
            "lane_bits":lane_bits,"seq_bits":seq_bits,"max_lane":max_lane,"max_seq":max_seq,
            "value_log_id_parameter":parameter,"value_log_id_expression":expr,
            "value_log_id_constant_bindings":{name:page_rows[name] for name in used_page},
            "actual_page_const_value_bindings":dict(used_page),
            "actual_vlog_const_value_bindings":dict(used_vlog)}


def parse_segment_number(path_or_name,max_lane,max_seq,seq_bits):
    # This exact frozen local profile has ASCII physical names.
    # Refuse non-ASCII/Unicode-trimming cases rather than pretending
    # Python is the unrestricted Go strings.TrimSpace provider.
    require(type(path_or_name) is bytes and all(v<128 for v in path_or_name),
            "unproved original non-ASCII segment path in exact frozen scope")
    text=path_or_name.strip(b" \t\r\n\v\f")
    # Original filepath.Base on the actual linux profile removes
    # trailing slash runs and uses the last path component.
    trimmed=text.rstrip(b"/")
    if not text: base=b"."
    elif not trimmed: base=b"/"
    else: base=trimmed.rsplit(b"/",1)[-1]
    if not base.startswith(b"value-l") or not base.endswith(b".log"):
        return None
    body=base[len(b"value-l"):-len(b".log")]
    dash=body.find(b"-")
    if dash<=0 or dash>=len(body)-1:
        return None
    def decimal32(raw):
        if not raw or any(x<48 or x>57 for x in raw):
            return None
        value=0
        for digit in raw:
            value=value*10+digit-48
            if value>0xffffffff:
                return None
        return value
    lane,seq=decimal32(body[:dash]),decimal32(body[dash+1:])
    if lane is None or lane>max_lane or seq is None or seq==0 or seq>max_seq:
        return None
    return (lane<<seq_bits)|seq


def source_file_id(path_or_name,source):
    number=parse_segment_number(path_or_name,source["max_lane"],source["max_seq"],source["seq_bits"])
    if number is None:
        return None
    resolve,_=resolver(source["value_log_id_constant_bindings"],
        {source["value_log_id_parameter"]:number})
    value=bounded_int_expression(source["value_log_id_expression"],resolve)
    require(0<=value<=0xffffffff,"different original checked ValueLogFileID uint32 result")
    return value


FROZEN_FILES = {
    "index.db":(INDEX_BYTES,INDEX_SHA),
    "leaf_vlog/manifest.durable.0000000000000001.json":(343,"fc73005dc6143cf238211581e75869ef08d794fd4749e1b00f8a418a5426e9a5"),
    "leaf_vlog/manifest.durable.0000000000000002.json":(391,"3763dc6308dc6e66797a11a9305165f1b692e36526e2e857cd1cb1925b1148b4"),
    **LOG_FILES,
}


def source_inventory(index,frozen_files,source):
    # The separate native driver verifies canonical regular physical
    # process-cwd files + directory inventory before and after. This
    # pure checker joins their exact retained original bytes and mirrors
    # the original scan's actual name filter and captured file size.
    require(isinstance(frozen_files,dict) and set(frozen_files)==set(FROZEN_FILES)
            and type(index) is bytes and frozen_files["index.db"]==index,
            "different actual complete original manifest observer cwd data")
    for path,(size,digest) in FROZEN_FILES.items():
        data=frozen_files[path]
        require(type(data) is bytes and len(data)==size and sha(data)==digest,
                "different exact retained frozen source file: "+path)
    seen={}; skipped=[]; scanned=[]
    for directory in ("value_vlog","leaf_vlog"):
        paths=sorted(path for path in frozen_files if path.startswith(directory+"/"))
        scanned.append({"directory":directory,"physical_files":paths})
        for path in paths:
            # Original scanLocalDir passes entry.Name(), not the
            # parent directory. The same actual file bytes are then
            # opened and Stat's captured size enters registerSegment.
            name=path.rsplit("/",1)[-1].encode("ascii")
            file_id=source_file_id(name,source)
            if file_id is None:
                skipped.append(path)
                continue
            require(file_id not in seen,"original local VLog duplicate registration")
            seen[file_id]={"file_id":file_id,"path":path,"size":len(frozen_files[path]),
                           "sha256":sha(frozen_files[path])}
    require({r["path"] for r in seen.values()}==set(LOG_FILES) and len(seen)==2
            and set(skipped)==set(FROZEN_FILES)-set(LOG_FILES)-{"index.db"},
            "different exact original local scan file filter and captured log inventory")
    return seen,scanned,skipped


def string_evidence(raw):
    require(type(raw) is bytes, "different actual original dependency string bytes")
    try:
        text=raw.decode("utf-8")
    except UnicodeDecodeError:
        text=None
    return {"bytes":len(raw),"sha256":sha(raw),"hex":raw.hex(),"utf8_if_valid":text}


def dependency_entry(data,inventory,source,ordinal,offset):
    # Exact original source validates only this prefix and specific
    # two kind names, not the remaining entry fields. Preserve any
    # trailing bytes without inventing an extra per-entry EOF guard.
    off=0
    def take(n,reason):
        nonlocal off
        require(type(n) is int and n>=0 and n<=len(data)-off,reason)
        raw=data[off:off+n];off+=n
        return raw
    def string(reason):
        n=int.from_bytes(take(4,reason),"little")
        return take(n,reason)
    fields={}
    for name,label in (("kind","kind"),("lane","lane"),("resource_id","resourceID"),
                       ("diagnostic_path","path"),("platform","platform")):
        fields[name]=string("readonly: dependency entry missing "+label)
    identity_bytes=take(8+16+8+8+32,"readonly: dependency entry identity truncated")
    frontier=int.from_bytes(take(8,"readonly: dependency entry missing frontier bytes"),"little")
    kind=fields["kind"]
    selected=None
    if kind in (b"value-log",b"outer-leaf-log"):
        chosen="diagnostic_path"
        file_id=source_file_id(fields[chosen],source)
        if file_id is None:
            chosen="resource_id"
            file_id=source_file_id(fields[chosen],source)
        require(file_id is not None,
                "original actual manifest dependency has unparseable segment id")
        # Do not fall back to the resourceID after a diagnostic path
        # parsed to a missing/truncated segment: original code does not.
        seg=inventory.get(file_id)
        require(seg is not None and seg["size"]>=0 and seg["size"]>=frontier,
                "original actual manifest dependency segment missing/truncated")
        selected={"file_id_from":chosen,"file_id":file_id,"original_frozen_path":seg["path"],
                  "original_captured_size":seg["size"],"frontier_bytes":frontier,
                  "physical_file_sha256":seg["sha256"]}
    return {"ordinal":ordinal,"payload_entry_offset":offset,"entry_bytes":len(data),
            "entry_sha256":sha(data),"original_strings":{name:string_evidence(x) for name,x in fields.items()},
            "original_skipped_identity_bytes":len(identity_bytes),
            "original_skipped_identity_sha256":sha(identity_bytes),"frontier_bytes":frontier,
            "original_remaining_entry_bytes":len(data)-off,"original_remaining_entry_sha256":sha(data[off:]),
            "original_segment_size_predicate":selected,"original_known_kind_segment_lookup":selected is not None}


def manifest_candidate(index,record,inventory,source):
    fields=record["fields"]
    slot=record["slot"]
    first=fields["manifest_first_page"]
    length=fields["manifest_byte_len"]
    entries=fields["manifest_entries"]
    pages=fields["manifest_pages"]
    limit=fields["total_pages"]
    physical=len(index)//source["page_size"]
    digest=bytes.fromhex(record["manifest_digest"])
    header=source["manifest_header"]
    page_size=source["page_size"]
    chunk_capacity=source["manifest_payload_capacity"]
    require(fields["dir_root_page_id"]==0 and 2<=limit<=physical and first!=0,
            "different original accepted V1 manifest candidate/source page limit")
    require(first>=2 and 16<=length<=source["max_manifest_bytes"] and pages>0
            and len(digest)==32 and any(digest),"readonly: dependency manifest ref invalid")
    want_pages=(length+chunk_capacity-1)//chunk_capacity
    require(pages==want_pages and first<=limit and pages<=limit-first,
            "readonly: dependency manifest pages out of bounds")
    accumulated=bytearray(); page_rows=[]
    for idx in range(pages):
        pid=first+idx
        absolute=pid*page_size
        image=index[absolute:absolute+page_size]
        require(len(image)==page_size,"different actual physical manifest page extent")
        crc=le(image,8,4)
        computed_crc=zlib.crc32(image[:8]+bytes(4)+image[12:])&0xffffffff
        # The original observer turns on pager verify-on-read. A raw
        # CRC failure may reject before validator's own checksum error;
        # this positive proof refuses rather than fabricating that fault.
        require(crc==computed_crc,"unproved actual pager read/manifest page checksum")
        flags,count=le(image,12,2),le(image,14,2)
        require(le(image,0,8)==pid and flags==source["page_type"] and count==0
                and image[16:24]==bytes.fromhex(source["manifest_page_magic_hex"])
                and le(image,24,2)==1 and le(image,26,2)==header
                and le(image,28,4)==idx and le(image,32,4)==pages
                and le(image,36,4)==entries and le(image,40,8)==length
                and image[56:88]==digest and not any(image[92:96]),
                "readonly: dependency manifest page %d header invalid"%pid)
        next_page=le(image,48,8)
        chunk_len=le(image,88,4)
        want_next=pid+1 if idx+1<pages else 0
        remaining=length-len(accumulated)
        want_chunk=min(remaining,chunk_capacity)
        require(next_page==want_next and chunk_len==want_chunk
                and 0<=chunk_len<=chunk_capacity and not any(image[header+chunk_len:]),
                "readonly: dependency manifest page %d chain invalid"%pid)
        chunk=image[header:header+chunk_len]
        require(len(chunk)==chunk_len,"different exact actual manifest payload extent")
        accumulated.extend(chunk)
        page_rows.append({"page_id":pid,"index_offset":absolute,"page_sha256":sha(image),
                          "checksum":crc,"computed_checksum":computed_crc,"flags":flags,"count":count,
                          "page_ordinal":idx,"page_count":pages,"entry_count":entries,
                          "manifest_byte_len":length,"manifest_digest":digest.hex(),
                          "next_page_id":next_page,"chunk_bytes":chunk_len,"chunk_sha256":sha(chunk),
                          "zero_tail_bytes":page_size-header-chunk_len})
    payload=bytes(accumulated)
    require(len(payload)==length and sha(payload)==digest.hex(),"readonly: dependency manifest digest mismatch")
    require(len(payload)>=16 and payload[:8]==bytes.fromhex(source["manifest_body_magic_hex"])
            and le(payload,8,2)==1 and le(payload,10,2)==16 and le(payload,12,4)==entries,
            "readonly: dependency manifest body header invalid")
    off=16; rows=[]
    for i in range(entries):
        require(off+4<=len(payload),"readonly: dependency manifest entry truncated")
        extent=le(payload,off,4)
        off+=4
        require(extent>0 and off+extent<=len(payload),"readonly: dependency manifest entry length invalid")
        rows.append(dependency_entry(payload[off:off+extent],inventory,source,i,off))
        off+=extent
    require(off==len(payload),"readonly: dependency manifest trailing bytes")
    return {"slot":slot,"native_record_page_id":record["record_page_id"],
            "commit_seq":fields["commit_seq"],"durable_seq":record["durable_seq"],
            "manifest_first_page":first,"manifest_bytes":length,"manifest_entries":entries,
            "manifest_pages":pages,"candidate_page_limit":limit,"manifest_digest":digest.hex(),
            "actual_reassembled_payload_sha256":sha(payload),"actual_original_page_checks":page_rows,
            "actual_original_entry_prefixes":rows,"actual_original_manifest_validation":True}


def prior_record_checker(path):
    raw=read_regular(path,PRIOR_CHECKER_BYTES,PRIOR_CHECKER_SHA)
    module=types.ModuleType("retained_root_page_original_record_join")
    module.__file__=str(path)
    exec(compile(raw,str(path),"exec"),module.__dict__)
    return module


def verify(index,prior_root_record_observation,stdout,stderr,*,original_sources,
           frozen_files,prior_checker_path,native_exit):
    """Require actual positive original validation of both physical V1 candidates.

    All inputs are retained actual raw bytes and earlier independently
    verified record proof. The current separately built native observer
    has already run once under separate F/H custody. No process here.
    """
    source=authenticate_manifest_source(original_sources)
    inventory,scans,skipped=source_inventory(index,frozen_files,source)
    require(type(native_exit) is int and native_exit==0 and type(stdout) is bytes and stdout==b"" and type(stderr) is bytes,
            "different actual native manifest observer status or streams")
    checker=prior_record_checker(prior_checker_path)
    records=checker.prior_records(index,prior_root_record_observation)
    physical=len(index)//source["page_size"]
    require(physical==64 and len(records)==2,"different actual prior physical root record set")
    lines=[f"manifest_pages {physical}",
           "manifest_scan value_vlog true","manifest_scan leaf_vlog true"]
    manifests=[]
    for record in records:
        current=manifest_candidate(index,record,inventory,source)
        manifests.append(current)
        slot=current["slot"]; rec=current["native_record_page_id"]
        commit=current["commit_seq"]; durable=current["durable_seq"]
        first=current["manifest_first_page"]; length=current["manifest_bytes"]
        entries=current["manifest_entries"]; pages=current["manifest_pages"]
        total=record["fields"]["total_pages"]; limit=current["candidate_page_limit"]
        lines.append(f"manifest_meta {slot} {commit} {durable} {rec}")
        lines.append(f"manifest_record {slot} {rec} true")
        lines.append(f"manifest_candidate {slot} {commit} {first} {length} {entries} {pages} {total} {limit}")
        for i,v in enumerate(bytes.fromhex(current["manifest_digest"])):
            lines.append(f"manifest_candidate_digest {slot} {i} {v}")
        lines.append(f"manifest_result {slot} true")
    lines.extend(("manifest_summary 2 2 2 2 true true","manifest_done true"))
    expected=("\n".join(lines)+"\n").encode("ascii")
    require(stderr==expected,"different actual native original manifest transcript, source result or close status")
    require(len(manifests)==2 and all(x["actual_original_manifest_validation"] is True for x in manifests),
            "different actual original manifest candidate validation")
    return {"schema":"treedb-original597-native-v1-dependency-manifest-transcript-proof/v1",
            "index_bytes":len(index),"index_sha256":sha(index),"physical_page_count":physical,
            "actual_native_exit":native_exit,"actual_stdout_bytes":len(stdout),"actual_stdout_sha256":sha(stdout),
            "actual_stderr_bytes":len(stderr),"actual_stderr_sha256":sha(stderr),
            "actual_complete_transcript_equal":True,
            "prior_root_record_stderr_sha256":prior_root_record_observation["actual_stderr_sha256"],
            "decoded_meta_slots":2,"accepted_record_candidates":2,"manifest_validation_calls":2,
            "valid_manifest_candidates":2,"actual_vlog_closed":True,"actual_pager_closed":True,
            "authenticated_original_source":source,"actual_original_local_scan_order":scans,
            "actual_original_nonsegment_names_skipped":skipped,
            "actual_original_captured_segment_inventory":list(inventory.values()),
            "actual_original_manifest_candidates":manifests,
            "selected_root_claim":False,"root_closure_validation":False,"full_root_closure_validation":False,
            "v2_dependency_directory_validation":False,"database_open_claim":False,
            "node_traversal":False,"value_log_record_reads":False,"remote_segments":False,
            "native_execution_by_verifier":False}
