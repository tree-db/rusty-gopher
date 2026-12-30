#!/usr/bin/env python3
"""Prepare original KeyFlags, value and restart search declarations for a fresh bounded reader.

This is a source/custody assembler only. It doesn't execute native Go,
compile Rust, acquire dependencies, modify the original reader, or
assert runtime parity. Every generated source module is copied intact;
only the outer generated main's final synthetic entry call/signature
and explicit host module roster are mechanically changed. The original
generated package initialization statements are preserved byte for byte.
"""
import argparse
import hashlib
import json
import re
import shutil
import stat
from pathlib import Path

def require(ok,message):
    if not ok:
        raise ValueError(message)
def sha(data):
    return hashlib.sha256(data).hexdigest()
def pin(data):
    return {"bytes":len(data),"sha256":sha(data)}
def raw(path):
    require(path.is_absolute() and path.resolve(strict=True)==path and
            stat.S_ISREG(path.lstat().st_mode),"noncanonical file "+str(path))
    return path.read_bytes()
def write(path,data):
    path.parent.mkdir(parents=True,exist_ok=True)
    require(not path.exists() and not path.is_symlink(),"output already exists "+str(path))
    with path.open("xb") as out:
        out.write(data)
def once(data,old,new):
    require(data.count(old)==1,"different exact transform anchor: "+repr(old[:100]))
    return data.replace(old,new,1)
def transform(data,changes):
    original=data
    for old,new in changes:
        data=once(data,old,new)
    inverse=data
    for old,new in reversed(changes):
        inverse=once(inverse,new,old)
    require(inverse==original,"noninvertible exact transform")
    return data
def snapshot(root):
    require(root.is_absolute() and root.resolve(strict=True)==root and root.is_dir(),
            "noncanonical input tree")
    result={}
    for path in sorted(root.rglob("*")):
        mode=path.lstat().st_mode
        require(not stat.S_ISLNK(mode),"symlink in source tree")
        if stat.S_ISDIR(mode):
            continue
        require(stat.S_ISREG(mode),"nonregular source leaf")
        result[path.relative_to(root).as_posix()]=pin(raw(path))
    return result
def fresh(root):
    require(root.is_absolute() and root.parent.resolve(strict=True)==root.parent and
            not root.exists() and not root.is_symlink(),"nonfresh output tree "+str(root))
    root.mkdir(mode=0o700)

ASSETS = {
  "internal/compiler/runtime/go_native_local_inventory.rs": "f7b22ba1119296fa431b136c628b93dca1662a9cda1411b2e8b6abdd2654b3b6",
  "internal/compiler/runtime/go_native_local_inventory_read.rs": "7ca24a5c9ee6fafff5f4526b14eb94c82fe8d5e823e22458fc80a9255fc043d9",
  "testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs": "15a2277e8537a34915a109bec97e27c6ab3991b9bd92aa014e2f771cf1c1c527",
  "testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs": "56b27e3092dc5bfd0d8f06824c185c1db39de71c1ba2ffea1f564368f2af3f71",
  "testdata/typed_ir/treedb_readonly_stored_leaf_read/leaf_read.rs": "9f8456d00e5cf54c23610f31387c527fe74d52ca78f79136b71cb53c50271120",
  "testdata/typed_ir/treedb_readonly_selected_root/root_read.rs": "4c0e22db5c70b71a33d25033cf083a1cf36ae6091ca14d84382f440f4ef3fc9e",
  "testdata/typed_ir/treedb_readonly_public_bounded/root_v1.rs": "874f0d340a9a60aa23e560934755a3cdd720866f644f0cf8fbb864e3184633c1",
  "testdata/typed_ir/treedb_readonly_public_bounded/reader.rs": "08e67399984c7a52123df6c5016799068b7bbbe1690f34a1f87d3be4fb3a7c2e",
  "testdata/typed_ir/treedb_readonly_public_bounded/main.rs": "3c35ec7c84599b65da88c2f20fa6fb7651042290962cd46317cf2d6681cbb0b3",
  "internal/compiler/runtime/go_memory.rs": "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523",
  "testdata/typed_ir/treedb_readonly_full_native/cmd/readonly_full_probe/main.go": "a52613099eb9d238502df3829d3e5e347ee3a87e1553590c3ac4932bb1a97e65"
}
KEYFLAGS_SOURCE_PINS = {
  "go.mod": "9ffc0dca4dbff083c4b1f29c8aa65a275ea2176efa868138ff9a7613ac1f2cf2",
  "engine/page/page.go": "47b864feb90599f6dc567384d04efbe02a56b5b52a1b77decb071701d2b8a802",
  "internal/node/node.go": "359569707b62724e59e3b5a9cac9472c70f447f4e1cb3f379bc538c46b20bee6",
  "internal/node/internal.go": "d9839a8251ea856635f93f15fa53838924a7fc32850f3b63764df3f23d311de0",
  "internal/node/leaf.go": "012cc67779554fb77a2407f0cdd266345e80ea86ad92626db07d0572b5415d36",
  "main.go": "ffd16ea03e9ac8eabc3792ed3e32c61db8fa80b95d364a77b9845c835b032517",
  "internal/node/leaf_prefix_v2.go": "c23f1ac75921a51ca9c9adee5ef2e62b785e699ba54f4f3c9eb693177c5a81d3",
  "internal/node/leaf_columnar.go": "fe86ffaa72f474af60f74267e86a55e31c88d22d671d3ed36924e0d3348ee5c7",
  "internal/node/leaf_valueptr.go": "98f2c11c12cfd386409e02d5308cd7dddfa27a827a53f173175595ff2de3910f"
}
VM_PATH="internal/compiler/typed_ir_treedb_valuemeta_capsule_original_test.go"
FK_PATH="internal/compiler/typed_ir_treedb_fullkey_original_test.go"
KF_PATH="internal/compiler/typed_ir_treedb_keyflags_original_test.go"
VM_SHA="54e22baa85fe584940c3336f84485485be4b37bcc8bbb2cc5a971a8e15eab107"
FK_SHA="db06491f78b148fe38624131f95be0c955d35e72e0042185dd585c1e78f09c9f"
KF_SHA="0a013f7c5e80cfcfc5963276b1996fcbc8dd35f9cace0fbcf0b52a0faa97ab34"
BRIDGE_PATH="testdata/typed_ir/treedb_readonly_generated_keyflags/bridge.rs.in"
BRIDGE_SHA="a00e4ca7fa537b06ba51dab498895264711d2aacfe3e5bebbecf361c6bcbd2d5"
LOCK_PATH="docs/evidence/treedb-original-lower-generated-reader-2026-12-29/Cargo.lock"
LOCK_SHA="f2f6e094121c56f367500824b035afee295d2299b44a4297beac4f5c99e6c09a"
OLD_PACKAGE="original-node-lower-search-live"
PACKAGE="treedb-readonly-generated-keyflags"
BASE_LEAF="testdata/typed_ir/treedb_readonly_stored_leaf_read/leaf_read.rs"
BASE_DRIVER="testdata/typed_ir/treedb_readonly_public_bounded/main.rs"
BASE_READER="testdata/typed_ir/treedb_readonly_public_bounded/reader.rs"

def checked(repo,path,digest):
    data=raw(repo/path)
    require(sha(data)==digest,"different exact source "+path)
    return data
def literal(body,name):
    tick=bytes([96])
    prefix=b"const "+name.encode()+b" = "+tick
    require(body.count(prefix)==1,"missing unique source literal "+name)
    value,sep,_=body.split(prefix,1)[1].partition(tick)
    require(sep==tick,"unterminated exact Go raw literal")
    return value
def keyflags_source_map(repo):
    vm=checked(repo,VM_PATH,VM_SHA)
    fk=checked(repo,FK_PATH,FK_SHA)
    kf=checked(repo,KF_PATH,KF_SHA)
    leaf=once(literal(vm,"typedIRTreeDBValueMetaLeafSource"),
        b'import "treedb.dev/engine/page"',
        b'import (\n "encoding/binary"\n "math"\n "treedb.dev/engine/page"\n)')
    return {
      "go.mod":b"module treedb.dev\n\ngo 1.23\n",
      "engine/page/page.go":literal(vm,"typedIRTreeDBValueMetaPageSource"),
      "internal/node/node.go":literal(vm,"typedIRTreeDBValueMetaNodeSource")+literal(kf,"typedIRTreeDBKeyFlagsNodeAdditional"),
      "internal/node/internal.go":literal(vm,"typedIRTreeDBValueMetaInternalSource"),
      "internal/node/leaf.go":leaf+literal(fk,"typedIRTreeDBFullKeyLeafAdditions")+literal(kf,"typedIRTreeDBKeyFlagsLeafAdditional"),
      "internal/node/leaf_prefix_v2.go":literal(kf,"typedIRTreeDBKeyFlagsPrefixV2Source"),
      "internal/node/leaf_columnar.go":literal(kf,"typedIRTreeDBKeyFlagsColumnarSource"),
      "internal/node/leaf_valueptr.go":literal(kf,"typedIRTreeDBKeyFlagsValuePtrSizeSource"),
      "main.go":literal(kf,"typedIRTreeDBKeyFlagsMain"),
    }
VALUE_EXTENSION_PATH="testdata/typed_ir/treedb_readonly_generated_keyflags/value-source.json"
VALUE_EXTENSION_SHA="049e28f23e67d86a571b082dcd6e0f64af92a6c339d1f73b473f8aa047b1212b"
VALUE_FIXTURES_PATH="testdata/typed_ir/treedb_original_builder_valuemeta/native-fixtures.json"
VALUE_FIXTURES_SHA="5567d9f056aedbd9e73f2d2515514b670524748c1a31e5d60ffe88b891aed506"
VALUE_SOURCE_PINS = {
    "go.mod": "9ffc0dca4dbff083c4b1f29c8aa65a275ea2176efa868138ff9a7613ac1f2cf2",
    "engine/page/page.go": "920204f9a331bd39db78a3d257cfd9b2b4f85f51eafe45ed2ac21e7278ac9dff",
    "internal/node/node.go": "359569707b62724e59e3b5a9cac9472c70f447f4e1cb3f379bc538c46b20bee6",
    "internal/node/internal.go": "d9839a8251ea856635f93f15fa53838924a7fc32850f3b63764df3f23d311de0",
    "internal/node/leaf.go": "5667954384359c9b52433eecd265737e30473d72ff7ed1cddb42be16fadf73fe",
    "main.go": "f96f61bfb87541234b493c2fad630ce9bf02c8275b977b358a27db0fae37c202",
    "internal/node/leaf_prefix_v2.go": "c23f1ac75921a51ca9c9adee5ef2e62b785e699ba54f4f3c9eb693177c5a81d3",
    "internal/node/leaf_columnar.go": "fe86ffaa72f474af60f74267e86a55e31c88d22d671d3ed36924e0d3348ee5c7",
    "internal/node/leaf_valueptr.go": "98f2c11c12cfd386409e02d5308cd7dddfa27a827a53f173175595ff2de3910f",
    "internal/node/value_bridge.go": "338cacc7e530fb9b2dda5935a38c60e282ea0dfffe1a03e2f8e0108a6b2142d1",
}
def value_source_map(repo):
    sources=keyflags_source_map(repo)
    require({path:sha(data) for path,data in sources.items()}==KEYFLAGS_SOURCE_PINS,
        "different exact previous qualified KeyFlags source")
    ext=json.loads(checked(repo,VALUE_EXTENSION_PATH,VALUE_EXTENSION_SHA))
    require(ext["schema"]=="treedb-generated-value-declarations/v1" and
        ext["original"]=="2981ed978647a4c197912596e2581eec663cd9fd" and
        ext["page_git"]=="fa4c8cffe1867a3d27013114be62233a4c87cce7" and
        ext["leaf_git"]=="913593ff4c8dfe486f62f51879f3d9b9e090bce6",
        "different selected value declaration provenance")
    for name,digest in (
        ("value_ptr","d11653ae6c72b587dc4310d383103588fbde9c46a13e60f5a75a23c12f06d7dd"),
        ("decode_packed","39d0d7ab87294d3b2e2b9b0079f426331ac424357e4a1057c9f0db3803d1bfa8"),
        ("revision_at","896cefd105e5b7aa32e07b086ac768b5d02e3bb897961035649aa216f2028f06")):
        require(sha(ext[name].encode())==digest,"different original declaration "+name)
    fixtures=json.loads(checked(repo,VALUE_FIXTURES_PATH,VALUE_FIXTURES_SHA))
    page=unique([x for x in fixtures if x["Name"]==ext["fixture"]["name"]],"native Builder value probe page")
    data=bytes.fromhex(page["DataHex"])
    require(page["Packed"] and page["Revisions"] and len(data)==4096 and
        page["SHA256"]==ext["fixture"]["sha256"]==sha(data),
        "different native exact packed revision witness")
    probe=once(ext["probe"].encode(),b"@BUILDER_PAGE_BYTES@",
        "".join(f"\\x{x:02x}" for x in data).encode())
    pg="engine/page/page.go";leaf="internal/node/leaf.go";main="main.go"
    sources[pg]=once(sources[pg],b"package page\n",b"package page\n\nimport \"encoding/binary\"\n")+b"\n"+ext["value_ptr"].encode()+b"\n"+ext["decode_packed"].encode()
    sources[leaf]+=b"\n"+ext["revision_at"].encode()
    sources["internal/node/value_bridge.go"]=ext["observer"].encode()
    sources[main]=once(sources[main],b'import "treedb.dev/internal/node"',
        b'import (\n "treedb.dev/internal/node"\n "treedb.dev/engine/page"\n)')
    sources[main]=once(sources[main],b"plainTruncatedRevision()}",b"plainTruncatedRevision();valueBridgeProbe()}")+probe
    return sources

SEARCH_EXTENSION_PATH="testdata/typed_ir/treedb_readonly_generated_keyflags/search-source.json"
SEARCH_EXTENSION_SHA="b6d5ea381c4ef552c1047ce0f039fe4f2d45d0ff14876215591f441161245270"
SOURCE_PINS = {
    "go.mod": "9ffc0dca4dbff083c4b1f29c8aa65a275ea2176efa868138ff9a7613ac1f2cf2",
    "engine/page/page.go": "920204f9a331bd39db78a3d257cfd9b2b4f85f51eafe45ed2ac21e7278ac9dff",
    "internal/node/node.go": "7e821445c7c7bcdced7cdeba2e463568cd9dd22177246ff4ef3058ccab9d6a19",
    "internal/node/internal.go": "d9839a8251ea856635f93f15fa53838924a7fc32850f3b63764df3f23d311de0",
    "internal/node/leaf.go": "347506c0f13572e8378a897dbee8c6c4e703c52ec00c108f3e7d32a32af117ce",
    "main.go": "f52a9edc2d5718f8e7c392267bf169a586ea4afd5c3fc974ab03d34ec57f0acf",
    "internal/node/leaf_prefix_v2.go": "c23f1ac75921a51ca9c9adee5ef2e62b785e699ba54f4f3c9eb693177c5a81d3",
    "internal/node/leaf_columnar.go": "fe86ffaa72f474af60f74267e86a55e31c88d22d671d3ed36924e0d3348ee5c7",
    "internal/node/leaf_valueptr.go": "98f2c11c12cfd386409e02d5308cd7dddfa27a827a53f173175595ff2de3910f",
    "internal/node/value_bridge.go": "338cacc7e530fb9b2dda5935a38c60e282ea0dfffe1a03e2f8e0108a6b2142d1",
    "internal/node/builder.go": "0256b6783ea7eb027fc04c99eb9836c46cf35a72a34bb8408759bae0a256a49b",
    "internal/node/search_bridge.go": "fd8897700c43f2d575446acf73abd0f25aa276f50ab49ec924ceb6188b3b1823",
}
def source_map(repo):
    sources=value_source_map(repo)
    require({path:sha(data) for path,data in sources.items()}==VALUE_SOURCE_PINS,
        "different exact previous qualified value reader source")
    ext=json.loads(checked(repo,SEARCH_EXTENSION_PATH,SEARCH_EXTENSION_SHA))
    require(ext["schema"]=="treedb-original-restart-search-declarations/v1" and
        ext["original"]=="2981ed978647a4c197912596e2581eec663cd9fd" and
        ext["leaf_git"]=="913593ff4c8dfe486f62f51879f3d9b9e090bce6" and
        ext["node_git"]=="19d2e66ed14bf807759a152419c17c4abf7fd0e1" and
        ext["builder_git"]=="80eb7b7cd620478ff2deb74c4a13fe90e09db655",
        "different exact selected restart-search declaration provenance")
    require([sha(x.encode()) for x in ext["leaf"]]==["271ce7c790ee701bbd0aa2eb23c342b92e77210b675d2e81ae27add246717fce","7524354f6b33ada50662b2c18c695bcafd6c520fdb8e23c28665b679f5138c3e","44f2ce4769bbd4b1ec8ab33471d542321b0d79ce7922534e3e128831a6379f40","ab017d995b7480e21db92063ca67024412e667d955150a13445d95627227511b","e5873ab446d2e7ba3ed5b347d1005b2d222acebce0d999aab4e4c5abee9b4ea0"] and
        [sha(x.encode()) for x in ext["node"]]==["226e913e3d510e4fb98405767b59a1557f5234e5931c5cdc53eb621f12a81536","6a747b2f0c678d4bbaf2720a0874edcc1f9f412773fd5cf1b939817469b1e05d","e4144707fe4fa3195c1e2efd4945cba11c853bf5b4252175c7f3e87b0e8f3fa5"] and
        sha(ext["builder"].encode())=="09fc7b15c52f06a710d378ddfed3ab4d9fc636f9c4523ee1df293aef0e199623",
        "different selected original restart-search declaration bytes")
    leaf="internal/node/leaf.go";node="internal/node/node.go";main="main.go"
    sources[leaf]=once(sources[leaf],b'import (\n "encoding/binary"',b'import (\n "bytes"\n "encoding/binary"')+b"\n"+b"\n".join(x.encode() for x in ext["leaf"])
    sources[node]+=b"\n"+b"\n".join(x.encode() for x in ext["node"])
    sources["internal/node/builder.go"]=b'package node\n\nimport (\n "encoding/binary"\n "math/bits"\n)\n\n'+ext["builder"].encode()
    sources["internal/node/search_bridge.go"]=ext["bridge"].encode()
    fixtures=json.loads(checked(repo,VALUE_FIXTURES_PATH,VALUE_FIXTURES_SHA))
    small=unique([x for x in fixtures if x["Name"]==ext["small_fixture"]["name"]],"native Builder small restart-search page")
    data=bytes.fromhex(small["DataHex"])
    require(small["Packed"] and small["Revisions"] and len(data)==4096 and
        small["SHA256"]==ext["small_fixture"]["sha256"]==sha(data),
        "different native exact small packed search witness")
    probe=once(ext["probe"].encode(),b"@BUILDER_SMALL_PAGE_BYTES@",
        "".join(f"\\x{x:02x}" for x in data).encode())
    parts=sources[main].rsplit(b"\n}\n",1)
    require(len(parts)==2 and parts[1]==b"","different exact prior native value probe end")
    body=parts[0]+b'\n searchBridgeQueries("packed-restart",n)\n}\n'
    sources[main]=once(body,b"valueBridgeProbe()}",b"valueBridgeProbe();searchBridgeSmallProbe()}")+probe
    return sources

def prepare(repo,out,receipt):
    sources=source_map(repo)
    require({path:sha(data) for path,data in sources.items()}==SOURCE_PINS,
        "different exact qualified selected source capsule")
    fresh(out)
    for path,data in sources.items():
        write(out/path,data)
    write(receipt,(json.dumps({"schema":"generated-keyflags-values-restart-search-source/v3",
        "original":"2981ed978647a4c197912596e2581eec663cd9fd",
        "source_inputs":snapshot(out),"runtime_qualified":False},sort_keys=True,indent=2)+"\n").encode())

IDENT=rb"[A-Za-z_][A-Za-z0-9_]*"
RECORD=rb"Record_[0-9]+"
def unique(matchset,label):
    require(len(matchset)==1,"different actual "+label)
    return matchset[0]
def exported(crate,root,path,symbol):
    rel=path.encode()
    # A unique actual top-level package module contains the exact
    # file path and reexports the checked physical declaration.
    owners=[]
    for item in sorted((crate/"src").glob("*.rs")):
        if item.name=="main.rs":
            continue
        text=raw(item)
        matches=re.findall(rb'^#\[path = "'+re.escape(rel)+rb'"\]\nmod ('+IDENT+rb');$',text,re.M)
        if not matches:
            continue
        mod=unique(matches,"package file module for "+path)
        reexport=b"pub use self::"+mod+b"::"+symbol+b";\n"
        require(text.count(reexport)==1,"different actual package reexport "+str(reexport))
        pkg=item.stem.encode()
        require(re.fullmatch(IDENT,pkg) and root.count(b"pub mod "+pkg+b";\n")==1,
            "different actual generated package module")
        owners.append(pkg)
    owner=unique(owners,"generated package owner "+path)
    return b"crate::"+owner+b"::"+symbol
def actual_abi(out,root):
    node=raw(out/"src/go/internal/node/node.rs")
    leaf=raw(out/"src/go/internal/node/leaf.rs")
    main=raw(out/"src/go/main.rs")
    ctor,rec=unique(re.findall(
        rb'^pub fn (s_[0-9]+_g_NewNode)\(mut '+IDENT+rb': crate::go_memory::Slice<u8>\) -> crate::go_memory::Ptr<crate::go_memory_types::('+RECORD+rb')> \{$',
        node,re.M),"original NewNode ABI")
    get,other=unique(re.findall(
        rb'^pub fn (s_[0-9]+_g_GetLeafKeyFlagsView)\(mut '+IDENT+rb': crate::go_memory::Ptr<crate::go_memory_types::('+RECORD+rb')>, mut '+IDENT+
        rb': u16\) -> \(crate::go_memory::Slice<u8>, u8, crate::go_interface::InterfaceValue\) \{$',
        leaf,re.M),"original GetLeafKeyFlagsView ABI")
    bridge=raw(out/"src/go/internal/node/value_bridge.rs")
    page=raw(out/"src/go/engine/page/page.rs")
    types=raw(out/"src/go_memory_types.rs")
    receiver=rb'\(mut '+IDENT+rb': crate::go_memory::Ptr<crate::go_memory_types::('+RECORD+rb')>, mut '+IDENT+rb': u16\)'
    meta,mrec=unique(re.findall(rb'^pub fn (s_[0-9]+_g_ObserveValueMeta)'+receiver+
        rb' -> \(u8, i64, i64, crate::go_interface::InterfaceValue\) \{$',bridge,re.M),"actual value metadata observer ABI")
    revision,rrec=unique(re.findall(rb'^pub fn (s_[0-9]+_g_ObserveValueRevision)'+receiver+
        rb' -> \(u64, crate::go_interface::InterfaceValue\) \{$',bridge,re.M),"actual value revision observer ABI")
    packed,prec=unique(re.findall(rb'^pub fn (s_[0-9]+_g_DecodePackedValuePtr)\(mut '+IDENT+
        rb': crate::go_memory::Slice<u8>\) -> crate::go_memory_types::('+RECORD+rb') \{$',page,re.M),"actual packed ValuePtr ABI")
    search_file=raw(out/"src/go/internal/node/search_bridge.rs")
    search,srec=unique(re.findall(rb'^pub fn (s_[0-9]+_g_ObserveLeafSearch)\(mut '+IDENT+
        rb': crate::go_memory::Ptr<crate::go_memory_types::('+RECORD+rb')>, mut '+IDENT+
        rb': crate::go_memory::Slice<u8>\) -> \(u16, bool, crate::go_interface::InterfaceValue\) \{$',search_file,re.M),"actual original restart-search observer ABI")
    require(rec==other==mrec==rrec==srec and rec!=prec,"different actual generated Node/ValuePtr/search carriers")
    require(types.count(b"pub struct "+prec+b" {\n    pub f_0_g_Offset: u64,\n    pub f_1_g_Length: u32,\n    pub f_2_g_FileID: u32,\n}\n")==1,
        "different exact generated packed ValuePtr field ABI")
    entry=unique(re.findall(rb'^pub fn (s_[0-9]+_g_main)\(\) -> \(\) \{$',main,re.M),"synthetic entry ABI")
    return {"new":exported(out,root,"go/internal/node/node.rs",ctor),
        "get":exported(out,root,"go/internal/node/leaf.rs",get),
        "meta":exported(out,root,"go/internal/node/value_bridge.rs",meta),
        "revision":exported(out,root,"go/internal/node/value_bridge.rs",revision),
        "packed":exported(out,root,"go/engine/page/page.rs",packed),
        "packed_record":prec,
        "search":exported(out,root,"go/internal/node/search_bridge.rs",search),
        "entry":exported(out,root,"go/main.rs",entry),"record":rec}

HOST_MODS=b"mod go_native_local_inventory;\nmod codec;\nmod vlog_read;\nmod leaf_read;\nmod root_read;\nmod root_v1;\nmod reader;\nmod generated_keyflags;\nmod reader_driver;\n"
def outer_main(generated,root,abi):
    start=b"fn main() {\n"
    require(root.count(start)==1 and root.endswith(b"}\n"),"different simple generated outer main")
    prefix,body=root.split(start,1)
    require(not any(line in prefix.splitlines(keepends=True) for line in HOST_MODS.splitlines(keepends=True)),
        "generated root already owns proposed host module")
    calls=body[:-2].splitlines(keepends=True)
    terminal=b"    "+abi["entry"]+b"();\n"
    require(calls and calls[-1]==terminal,"different exact generated synthetic terminal")
    # Preserve each exact compiled stock/source initializer. The prior
    # actual KeyFlags source output has the separate checked iter startup
    # receipt. Never synthesize that action or call it twice.
    iter_line=b"    crate::go_iter_startup::initialize();\n"
    require(calls[:-1].count(iter_line)==1 and
        prefix.count(b"mod go_iter_startup;\n")==1,
        "different actual selected iter startup action")
    iter_receipt=json.loads(raw(generated/"go2rust-stock-iter-init.json"))
    require(iter_receipt["Package"]=="iter" and iter_receipt["PrivateVar"]=="goexitPanicValue"
        and iter_receipt["Initializer"]=="new(int) boxed into any"
        and raw(generated/"src/go_iter_startup.rs").count(b"pub(crate) fn initialize() {\n")==1,
        "different actual checked iter initializer receipt/module")
    local=[]
    for line in calls[:-1]:
        if line==iter_line:
            continue
        init=re.fullmatch(rb"    (crate::("+IDENT+rb")::(s_[0-9]+_g_"+IDENT+rb"))\(\);\n",line)
        require(init is not None and b"init" in init.group(3).lower(),
            "unsupported actual generated startup statement "+repr(line))
        package=init.group(2);symbol=init.group(3)
        require(prefix.count(b"pub mod "+package+b";\n")==1 and
            re.search(rb"^pub use self::"+IDENT+rb"::"+symbol+rb";$",raw(generated/"src"/(package.decode()+".rs")),re.M) is not None,
            "missing actual generated package initializer reexport")
        local.append(symbol)
    require(local and len(set(local))==len(local),"missing or duplicate actual source package initializer")
    initializer=b"".join(calls[:-1])
    new_start=b"fn main() -> std::process::ExitCode {\n"
    new_terminal=(b"    if std::env::args_os().skip(1).eq([std::ffi::OsString::from(\"--qualify-original-source-probe\")]) {\n"
        +b"    "+terminal+b"        return std::process::ExitCode::SUCCESS;\n    }\n"
        +b"    crate::reader_driver::run_reader()\n")
    composed=prefix+HOST_MODS+new_start+initializer+new_terminal+b"}\n"
    inverse=once(once(once(composed,HOST_MODS,b""),new_start,start),new_terminal,terminal)
    require(inverse==root,"different outer driver transformation inverse")
    return composed,initializer

OLD_KEY_BLOCK=b"        let previous=entries.last().map_or(&[][..],|row|row.key.as_slice());\n        let prefix=usize::from(le16(page,prefix_dir+ix*2)?);\n        if (ix%RESTART==0&&prefix!=0)||prefix>previous.len(){return Err(LeafFault::Corrupt);}\n        let suffix=&page[key_start..key_end];\n        let key_len=prefix.checked_add(suffix.len()).ok_or(LeafFault::Corrupt)?;\n        if key_len>maximum_key_bytes{return Err(LeafFault::KeyBudget);}\n        // Original key scratch is a reusable alias; this sequential\n        // owned view copies only the visible logical key, not capacity.\n        let mut key=Vec::with_capacity(key_len);\n        key.extend_from_slice(&previous[..prefix]);key.extend_from_slice(suffix);\n        let flags=*page.get(flags_dir+ix).ok_or(LeafFault::Corrupt)?;"
NEW_KEY_BLOCK=b"        let prefix=usize::from(le16(page,prefix_dir+ix*2)?);\n        if (ix%RESTART==0&&prefix!=0)||prefix>previous_len{return Err(LeafFault::Corrupt);}\n        let key_len=prefix.checked_add(key_end-key_start).ok_or(LeafFault::Corrupt)?;\n        if key_len>maximum_key_bytes{return Err(LeafFault::KeyBudget);}\n        let flags=*page.get(flags_dir+ix).ok_or(LeafFault::Corrupt)?;\n        let direct_offset=if prefix==0{Some(key_start)}else{None};"
ENTRY_OLD=b"    let mut entries:Vec<LeafEntry<'a>>=Vec::with_capacity(count);"
ENTRY_NEW=b"    // Finish all handwritten structural validation before entering any\n    // generated function. Store only checked lengths/offsets, flags,\n    // revisions and original value views; never reconstruct key bytes.\n    let mut checked:Vec<(usize,Option<usize>,u8,u64,LeafValue<'a>)>=Vec::with_capacity(count);\n    let mut previous_len=0usize;"
END_OLD=b"        entries.push(LeafEntry{key,value,flags,revision:rev});\n    }\n    Ok((hdr,entries))"
END_NEW=b"        checked.push((key_len,direct_offset,flags,rev,value));\n        previous_len=key_len;\n    }\n    let mut keys=GeneratedPageKeys::new(page)?;\n    let mut entries:Vec<LeafEntry<'a>>=Vec::with_capacity(count);\n    for (ix,(key_len,direct_offset,raw_flags,rev,value)) in checked.into_iter().enumerate(){\n        let (key,flags)=keys.key_flags(ix,key_len,direct_offset,raw_flags)?;\n        entries.push(LeafEntry{key,value,flags,revision:rev});\n    }\n    keys.finish(page,count)?;\n    Ok((hdr,entries))"
def leaf_derived(data):
    key_only=transform(data,[
       (b"use crate::vlog_read::ReadPtr;",b"use crate::vlog_read::ReadPtr;\nuse crate::generated_keyflags::GeneratedPageKeys;"),
       (b"    KeyBudget,\n",b"    KeyBudget,\n    GeneratedKey,\n"),
       (b"    if count==0 {return Ok((hdr,Vec::new()));}",
        b"    if count==0 {GeneratedPageKeys::new(page)?.finish(page,0)?;return Ok((hdr,Vec::new()));}"),
       (ENTRY_OLD,ENTRY_NEW),
       (OLD_KEY_BLOCK,NEW_KEY_BLOCK),
       (END_OLD,END_NEW),
    ])
    require(sha(key_only)=="b7767ebbe6746149d41a9476ec6f636f1af375cfeef9614a98491e991935e2ee",
        "different prior qualified key-only decoder derivation")
    values=transform(key_only,[
       (b"    // generated function. Store only checked lengths/offsets, flags,\n    // revisions and original value views; never reconstruct key bytes.\n    let mut checked:Vec<(usize,Option<usize>,u8,u64,LeafValue<'a>)>=Vec::with_capacity(count);",b"    // generated function. Store only checked lengths/offsets and flags;\n    // never reconstruct key bytes, value pointer fields or revisions.\n    let mut checked:Vec<(usize,Option<usize>,u8,usize,usize)>=Vec::with_capacity(count);"),
       (b"        let rev=le64(page,revision_dir+ix*8)?;",b"        let rev_start=revision_dir+ix*8;\n        if page.get(rev_start..rev_start+8).is_none(){return Err(LeafFault::Corrupt);}"),
       (b"        let value=if flags&TOMBSTONE!=0 {LeafValue::Tombstone}\n        else if flags&POINTER!=0 {\n            if val_end-val_start!=12{return Err(LeafFault::Corrupt);}\n            LeafValue::Pointer(ReadPtr{offset:u64::from(le32(page,val_start)?),length:le32(page,val_start+4)?,\n                file_id:le32(page,val_start+8)?})\n        }else{LeafValue::Inline(&page[val_start..val_end])};\n        checked.push((key_len,direct_offset,flags,rev,value));",b"        if flags&TOMBSTONE==0 && flags&POINTER!=0 && val_end-val_start!=12{return Err(LeafFault::Corrupt);}\n        checked.push((key_len,direct_offset,flags,val_start,val_end));"),
       (b"    for (ix,(key_len,direct_offset,raw_flags,rev,value)) in checked.into_iter().enumerate(){\n        let (key,flags)=keys.key_flags(ix,key_len,direct_offset,raw_flags)?;\n        entries.push(LeafEntry{key,value,flags,revision:rev});\n    }",b"    for (ix,(key_len,direct_offset,raw_flags,raw_start,raw_end)) in checked.into_iter().enumerate(){\n        let (key,flags)=keys.key_flags(ix,key_len,direct_offset,raw_flags)?;\n        let (start,end,revision,pointer)=keys.value_parts(ix,flags,raw_start,raw_end)?;\n        let value=if flags&TOMBSTONE!=0{LeafValue::Tombstone}\n        else if flags&POINTER!=0{LeafValue::Pointer(pointer.ok_or(LeafFault::GeneratedKey)?)}\n        else{LeafValue::Inline(page.get(start..end).ok_or(LeafFault::GeneratedKey)?)};\n        entries.push(LeafEntry{key,value,flags,revision});\n    }"),
    ])
    require(sha(values)=="3acf8a92feaa0e5af0ad05becfc8d2c8a385bc81dad4eae42fbe180669614643",
        "different prior staged value decoder derivation")
    checked_values=transform(values,[
       (b"GeneratedPageKeys::new(page)?.finish(page,0)?",b"GeneratedPageKeys::new(page)?.finish(page,0,0)?"),
       (b"    let mut checked:Vec<(usize,Option<usize>,u8,usize,usize)>=Vec::with_capacity(count);\n    let mut previous_len=0usize;",b"    let mut checked:Vec<(usize,Option<usize>,u8,usize,usize,u64)>=Vec::with_capacity(count);\n    let mut previous_len=0usize;\n    let mut expected_packed=0usize;"),
       (b"        if page.get(rev_start..rev_start+8).is_none(){return Err(LeafFault::Corrupt);}",b"        let checked_revision=le64(page,rev_start)?; // independent scalar oracle, never an accepted revision"),
       (b"        if flags&TOMBSTONE==0 && flags&POINTER!=0 && val_end-val_start!=12{return Err(LeafFault::Corrupt);}\n        checked.push((key_len,direct_offset,flags,val_start,val_end));",b"        if flags&TOMBSTONE==0 && flags&POINTER!=0 {\n            if val_end-val_start!=12{return Err(LeafFault::Corrupt);}\n            expected_packed+=1;\n        }\n        checked.push((key_len,direct_offset,flags,val_start,val_end,checked_revision));"),
       (b"    for (ix,(key_len,direct_offset,raw_flags,raw_start,raw_end)) in checked.into_iter().enumerate(){",b"    for (ix,(key_len,direct_offset,raw_flags,raw_start,raw_end,checked_revision)) in checked.into_iter().enumerate(){"),
       (b"        let (start,end,revision,pointer)=keys.value_parts(ix,flags,raw_start,raw_end)?;",b"        let (start,end,revision,pointer)=keys.value_parts(ix,flags,raw_start,raw_end)?;\n        if revision!=checked_revision{return Err(LeafFault::GeneratedKey);}"),
       (b"    keys.finish(page,count)?;",b"    keys.finish(page,count,expected_packed)?;"),
    ])
    require(sha(checked_values)=="53c23faa58ebe82a6278c105548a74efdb0a3387ca3e65651d66a0b905cb0df9",
        "different prior qualified complete value decoder derivation")
    return transform(checked_values,[
       (b"pub(crate) fn decode_leaf<'a>(page:&'a [u8],verify_checksum:bool,maximum_key_bytes:usize)\n    ->Result<(LeafHeader,Vec<LeafEntry<'a>>),LeafFault>{\n    if page.len()!=PAGE_SIZE",b"pub(crate) fn decode_leaf<'a>(page:&'a [u8],verify_checksum:bool,maximum_key_bytes:usize)\n    ->Result<(LeafHeader,Vec<LeafEntry<'a>>),LeafFault>{\n    let (hdr,rows,search)=decode_leaf_query(page,verify_checksum,maximum_key_bytes,None)?;\n    if search.is_some(){return Err(LeafFault::GeneratedKey);}\n    Ok((hdr,rows))\n}\npub(crate) fn decode_leaf_query<'a>(page:&'a [u8],verify_checksum:bool,maximum_key_bytes:usize,target:Option<&[u8]>)\n    ->Result<(LeafHeader,Vec<LeafEntry<'a>>,Option<(usize,bool)>),LeafFault>{\n    if page.len()!=PAGE_SIZE"),
       (b"if count==0 {GeneratedPageKeys::new(page)?.finish(page,0,0)?;return Ok((hdr,Vec::new()));}",b"if count==0 {GeneratedPageKeys::new(page)?.finish(page,0,0,0)?;return Ok((hdr,Vec::new(),None));}"),
       (b"    keys.finish(page,count,expected_packed)?;\n    Ok((hdr,entries))",b"    // Preserve the existing outer reader's exact invalid-order refusal.\n    // Only a fully decoded, locally sorted page reaches original search;\n    // the reader still checks parent bounds and the selected value closure.\n    let sorted=!entries.windows(2).any(|p|p[0].key>=p[1].key);\n    let search=match target{\n        Some(key) if sorted=>Some(keys.search(key,&entries)?),\n        _=>None,\n    };\n    let expected_search=if target.is_some()&&sorted{1}else{0};\n    keys.finish(page,count,expected_packed,expected_search)?;\n    Ok((hdr,entries,search))"),
    ])
def reader_derived(data):
    return transform(data,[
       (b"use crate::leaf_read::{LeafValue,decode_leaf};",b"use crate::leaf_read::{LeafValue,decode_leaf_query};"),
       (b"    fn load_leaf(&self,i:usize)->R<Vec<Row>>{\n        let child=self.children.get(i).ok_or(ReaderError::InvalidFormat)?;",b"    fn load_leaf(&self,i:usize)->R<Vec<Row>>{\n        let (rows,search)=self.load_leaf_query(i,None)?;\n        if search.is_some(){return Err(ReaderError::InvalidFormat);}\n        Ok(rows)\n    }\n    fn load_leaf_query(&self,i:usize,target:Option<&[u8]>)->R<(Vec<Row>,Option<(usize,bool)>)>{\n        let child=self.children.get(i).ok_or(ReaderError::InvalidFormat)?;"),
       (b"        let (_,rows)=decode_leaf(&page,self.opts.verify_checksums,self.opts.max_key_bytes).map_err(other)?;",b"        let (_,rows,search)=decode_leaf_query(&page,self.opts.verify_checksums,self.opts.max_key_bytes,target).map_err(other)?;"),
       (b"        Ok(rows.into_iter().map(|r|Row{key:r.key,value:match r.value{\n            LeafValue::Inline(v)=>RowValue::Inline(v.to_vec()),LeafValue::Pointer(p)=>RowValue::Pointer(p),LeafValue::Tombstone=>RowValue::Tombstone}}).collect())",b"        if target.is_some()!=search.is_some(){return Err(ReaderError::InvalidFormat);}\n        Ok((rows.into_iter().map(|r|Row{key:r.key,value:match r.value{\n            LeafValue::Inline(v)=>RowValue::Inline(v.to_vec()),LeafValue::Pointer(p)=>RowValue::Pointer(p),LeafValue::Tombstone=>RowValue::Tombstone}}).collect(),search))"),
       (b"        let rows=self.load_leaf(self.child_index(key))?;\n        match rows.binary_search_by(|r|r.key.as_slice().cmp(key)){\n            Ok(i)=>match &rows[i].value{RowValue::Tombstone=>Ok(None),v=>Ok(Some(v.clone()))},\n            Err(_)=>Ok(None),\n        }",b"        let (rows,search)=self.load_leaf_query(self.child_index(key),Some(key))?;\n        let (i,found)=search.ok_or(ReaderError::InvalidFormat)?;\n        if !found{return Ok(None);}\n        match &rows.get(i).ok_or(ReaderError::InvalidFormat)?.value{\n            RowValue::Tombstone=>Ok(None),v=>Ok(Some(v.clone())),\n        }"),
    ])
DRIVER_MODS=b"mod go_memory;\nmod go_native_local_inventory;\nmod codec;\nmod vlog_read;\nmod leaf_read;\nmod root_read;\nmod root_v1;\nmod reader;\n"
DRIVER_OLD=b"fn main()->ExitCode{match run(){Ok(())=>ExitCode::SUCCESS,Err(e)=>{eprintln!(\"{e}\");ExitCode::FAILURE}}}"
DRIVER_NEW=b"pub(crate) fn run_reader()->ExitCode{\n    match run(){\n        Ok(())=>match crate::generated_keyflags::write_ledger(){\n            Ok(())=>ExitCode::SUCCESS,\n            Err(e)=>{eprintln!(\"private generated key ledger: {e}\");ExitCode::FAILURE}\n        },\n        Err(e)=>{eprintln!(\"{e}\");ExitCode::FAILURE}\n    }\n}"
def driver_derived(data):
    # Empty byte replacement cannot use the generic inverse helper.
    require(data.count(DRIVER_MODS)==1,"different exact old driver module roster")
    at=data.index(DRIVER_MODS)
    tail=once(data[:at]+data[at+len(DRIVER_MODS):],DRIVER_OLD,DRIVER_NEW)
    inv=once(tail,DRIVER_NEW,DRIVER_OLD)
    require(inv[:at]+DRIVER_MODS+inv[at:]==data,"different host driver inverse")
    return tail

def assemble(repo,source,generated,out,receipt):
    sources=source_map(repo)
    require({path:sha(data) for path,data in sources.items()}==SOURCE_PINS and
        snapshot(source)=={path:pin(data) for path,data in sources.items()},
        "different actual selected source bytes")
    original=snapshot(generated)
    manifest=json.loads(raw(generated/"go2rust-manifest.json"))
    rows=manifest["files"]
    expected={path:data for path,data in sources.items() if path.endswith(".go")}
    require(manifest["schema"]=="go2rust-manifest/v1" and manifest["backend"]=="typed-ir"
        and manifest.get("not_selected")==[] and len(rows)==len(expected)
        and {row["go"] for row in rows}==set(expected),"different exact actual emission roster")
    for row in rows:
        path=row["go"]
        pkg="treedb.dev" if path=="main.go" else "treedb.dev/"+str(Path(path).parent)
        rust="src/go/"+path.removesuffix(".go")+".rs"
        require(row=={"go":path,"rust":rust,"package":pkg,"role":"production","sha256":sha(expected[path])}
            and rust in original,"different actual physical source counterpart "+path)
    root=raw(generated/"src/main.rs")
    abi=actual_abi(generated,root)
    composed,initializer=outer_main(generated,root,abi)
    require(sha(raw(generated/"src/go_memory.rs"))==ASSETS["internal/compiler/runtime/go_memory.rs"],
        "different actual generated Go memory carrier bytes")
    old_cargo=raw(generated/"Cargo.toml");old_lock=raw(generated/"Cargo.lock")
    require(old_cargo==b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n'
        and old_lock==b'# Generated by go2rust.\nversion = 4\n\n[[package]]\nname = "go2rust-output"\nversion = "0.0.0"\n',
        "unexpected generated Cargo dependency scope")
    host_cargo=(f'[package]\nname = "{PACKAGE}"\nversion = "0.1.0"\nedition = "2021"\npublish = false\n\n'
        '[dependencies]\nminlz = { package = "minio-minlz", version = "=1.3.0", path = "../minlz/crates/minlz" }\n'
        'zstd = "=0.13.3"\nserde_json = "=1.0.145"\nsha2 = "=0.10.9"\n').encode()
    old_bound_lock=checked(repo,LOCK_PATH,LOCK_SHA)
    lock=once(old_bound_lock,('name = "'+OLD_PACKAGE+'"\n').encode(),('name = "'+PACKAGE+'"\n').encode())
    expected_root=b"[[package]]\nname = \"original-node-lower-search-live\"\nversion = \"0.1.0\"\ndependencies = [\n \"minio-minlz\",\n \"serde_json\",\n \"sha2\",\n \"zstd\",\n]\n"
    renamed_root=once(expected_root,('name = "'+OLD_PACKAGE+'"\n').encode(),('name = "'+PACKAGE+'"\n').encode())
    require(old_bound_lock.count(expected_root)==1 and lock.count(renamed_root)==1
        and once(lock,renamed_root,expected_root)==old_bound_lock,
        "different locked bounded reader dependency union")
    assets={path:checked(repo,path,digest) for path,digest in ASSETS.items()}
    leaf=leaf_derived(assets[BASE_LEAF]);driver=driver_derived(assets[BASE_DRIVER]);reader=reader_derived(assets[BASE_READER])
    require(sha(leaf)=="94f2460934e603e67135210a995e2c508f7ee16c6d58435bc94e19b2ff8dd1d6" and sha(reader)=="90b4db699c2ff7baaf454b7c825061c8022e7283429910a4513eec959d907f72" and sha(driver)=="c7bea0b3940ddfc565713a7a346bbbff5575c4555d2e7beb06cf8ed6d0b302b5",
        "different exact derived bounded reader source")
    bridge=checked(repo,BRIDGE_PATH,BRIDGE_SHA)
    # Same Node carrier placeholder appears in the struct type and
    # one import; replace all and independently verify inverse.
    require(bridge.count(b"@NODE_RECORD@")==2,"different bridge record placeholders")
    bridge=bridge.replace(b"@NODE_RECORD@",abi["record"])
    bridge=once(bridge,b"@NEW_NODE@",abi["new"])
    bridge=once(bridge,b"@GET_KEYFLAGS@",abi["get"])
    bridge=once(bridge,b"@GET_VALUE_META@",abi["meta"])
    bridge=once(bridge,b"@GET_VALUE_REVISION@",abi["revision"])
    bridge=once(bridge,b"@DECODE_PACKED@",abi["packed"])
    bridge=once(bridge,b"@GET_LEAF_SEARCH@",abi["search"])
    require(b"@" not in bridge,"remaining unresolved generated ABI")
    host={
        "src/go_native_local_inventory.rs":assets["internal/compiler/runtime/go_native_local_inventory.rs"]+
            assets["internal/compiler/runtime/go_native_local_inventory_read.rs"],
        "src/codec.rs":assets["testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs"],
        "src/vlog_read.rs":assets["testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"],
        "src/leaf_read.rs":leaf,
        "src/root_read.rs":assets["testdata/typed_ir/treedb_readonly_selected_root/root_read.rs"],
        "src/root_v1.rs":assets["testdata/typed_ir/treedb_readonly_public_bounded/root_v1.rs"],
        "src/reader.rs":reader,
        "src/generated_keyflags.rs":bridge,"src/reader_driver.rs":driver,
    }
    require(not set(host)&set(original),"actual generated file would be overwritten")
    require(b"key.extend_from_slice" not in leaf and b"keys.key_flags" in leaf
        and b"keys.value_parts" in leaf and b"offset:u64::from(le32(page,val_start)" not in leaf
        and b"revision!=checked_revision" in leaf and b"expected_packed" in leaf
        and b"le64(page,revision_dir+ix*8)" not in leaf,
        "handwritten key or packed value/revision decoding remains in executable leaf decoder")
    require(b"binary_search_by" not in reader and b"self.load_leaf_query(self.child_index(key),Some(key))" in reader
        and b"keys.search(key,&entries)" in leaf,"handwritten point search remains in executable reader")
    fresh(out)
    for name in original:
        data=raw(generated/name)
        require(pin(data)==original[name],"generated source changed during copy")
        if name=="src/main.rs":data=composed
        elif name=="Cargo.toml":data=host_cargo
        elif name=="Cargo.lock":data=lock
        write(out/name,data)
    for name,data in host.items():
        write(out/name,data)
    actual=snapshot(out)
    retained=set(original)-{"src/main.rs","Cargo.toml","Cargo.lock"}
    require(set(actual)==set(original)|set(host) and all(actual[n]==original[n] for n in retained)
        and snapshot(generated)==original,"actual generated source custody/inverse failed")
    write(receipt,(json.dumps({"schema":"generated-keyflags-values-restart-search-assembly-source-only/v3",
        "runtime_qualified":False,
        "generated_original":original,"assembled":actual,"exact_retained_generated_files":sorted(retained),
        "outer_main_before":pin(root),"outer_main_after":pin(composed),
        "preserved_initializers_utf8":initializer.decode(),"actual_abi":{k:v.decode() for k,v in abi.items()},
        "qualification_only_original_source_entry":"--qualify-original-source-probe",
        "no_handwritten_accepted_point_search":True,
        "host_assets":{k:pin(v) for k,v in host.items()},
        "locked_dependency_union_before":pin(old_bound_lock),"locked_dependency_union_after":pin(lock),
        "original_generated_sources_immutable":True,"no_handwritten_key_assembly":True,"no_handwritten_accepted_packed_pointer_or_revision_value":True,
        "scope":"bounded host storage/CRC/layout preflight + actual generated original key/flags, value metadata, revision, packed pointer and profile-specific point search; no runtime claim"},sort_keys=True,indent=2)+"\n").encode())

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("phase",choices=["prepare","assemble"])
    p.add_argument("--repository",type=Path,required=True)
    p.add_argument("--out",type=Path,required=True)
    p.add_argument("--receipt",type=Path,required=True)
    p.add_argument("--source",type=Path)
    p.add_argument("--generated",type=Path)
    a=p.parse_args()
    require(a.repository.is_absolute() and a.repository.resolve(strict=True)==a.repository,"noncanonical repository")
    require(a.repository not in a.out.parents and a.repository not in a.receipt.parents,
        "do not mutate the source checkout")
    if a.phase=="prepare":
        prepare(a.repository,a.out,a.receipt)
    else:
        require(a.source is not None and a.generated is not None,"missing actual source/emission inputs")
        assemble(a.repository,a.source,a.generated,a.out,a.receipt)
if __name__=="__main__":
    main()
