#!/usr/bin/env python3
"""Pure durable original→relocated ABI provenance of the already qualified
fifth movement witness. No original translation, native or Rust execution.
The compact tracked supplement contains only public source pins and alias
identities; no raw database, archive, binary, or private input is exported.
"""
import argparse
import hashlib
import io
import json
from pathlib import Path
import re
import stat
import zipfile
ARCHIVE_BYTES=872483
ARCHIVE_SHA="9c3604af2808cb9bcd44cfdb85945b374182ffe386db3f5e4bcc4cc7a3ed3159"
WITNESS="2665430029b0bdb6e25b94d60fe57fb61512b2f2"
SETKEY_SHA="d9bfa2bca2e737628931457abf1aedddd5141ca56b4b8637fc2a7e1359953f18"
CARRIER=b"#[derive(Clone, Copy, Default)]\npub enum RootCutError { #[default] Nil, NonNil }\nimpl RootCutError { pub fn is_nil(self) -> bool { matches!(self, Self::Nil) } }\n"
REEXPORT=b"pub use crate::go_root_cut_abi::RootCutError;\n"
NAMES={"treedb.dev/engine/page.ChildRef":"Record_12","treedb.dev/engine/page.LogRecordRef":"Record_15","treedb.dev/internal/tree.combinedLeafKeyState":"Record_201"}
COUNTS={"treedb.dev/engine/page.ChildRef":3,"treedb.dev/engine/page.LogRecordRef":4,"treedb.dev/internal/tree.combinedLeafKeyState":19}
def need(ok,why):
    if not ok:raise ValueError(why)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return [len(raw),sha(raw)]
def read(path,limit):
    need(path.is_absolute() and path.resolve(strict=True)==path and path.is_file() and path.stat().st_size<=limit,"different bounded actual source file")
    return path.read_bytes()
def aliases_bytes(mapping):
    need(len(mapping)==len(set(mapping.values()))==3 and all(re.fullmatch(r"Record_[0-9]+",x) for x in list(mapping)+list(mapping.values())),"different unique canonical record aliases")
    return "".join("pub use crate::go_memory_types::"+mapping[k]+" as "+k+";\n" for k in sorted(mapping)).encode()
def normalize_type(value,mapping):
    token=r"crate::go_memory_types::(Record_[0-9]+)\b"
    refs=re.findall(token,value)
    need(set(refs)<=set(mapping) and value.count("crate::go_memory_types::")==len(refs),"different actual shared nominal type references")
    return re.sub(token,lambda m:"crate::go_memory_types::"+mapping[m.group(1)],value)
def field_join(left,right,mapping,name):
    need(len(left)==len(right)==COUNTS[name],"different exact complete actual shared record field roster")
    for i,(lf,rf) in enumerate(zip(left,right)):
        need(lf["ordinal"]==rf["ordinal"]==i and all(lf[k]==rf[k] for k in ("go_name","go_type","rust_name")) and
            rf["disposition"]!="omitted_nonobserved" and normalize_type(lf["rust_type"],mapping)==rf["rust_type"],
            "different actual complete physical shared field ABI")
def next_record_bytes(name,fields):
    parts=["#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+name+" {\n"]
    parts.extend("    pub "+r["rust_name"]+": "+r["rust_type"]+",\n" for r in fields)
    return ("".join(parts)+"}\n").encode()
def main():
    p=argparse.ArgumentParser();p.add_argument("--archive",type=Path,required=True);p.add_argument("--source",type=Path,required=True);p.add_argument("--supplement",type=Path,required=True);a=p.parse_args()
    raw=read(a.archive,ARCHIVE_BYTES)
    need(len(raw)==ARCHIVE_BYTES and sha(raw)==ARCHIVE_SHA,"different exact fifth qualified archive")
    manifest=json.loads(read(a.source/"manifest.json",32768))
    supplement=json.loads(read(a.supplement,32768))
    need(supplement["schema"]=="rg-durable-iterator-original-relocation-provenance/v1" and
        supplement["qualified_witness_head"]==manifest["qualified_witness_head"]==WITNESS and
        supplement["qualified_source_artifact"]==manifest["qualified_source_artifact"]=={"id":18004185590,"bytes":ARCHIVE_BYTES,"sha256":ARCHIVE_SHA} and
        supplement["shared_next_nominal_records"]==NAMES and supplement["shared_next_field_counts"]==COUNTS and
        set(supplement["shared_source_identities"])==set(NAMES) and
        supplement["compiler_native_rust_executed"] is False,"different exact compact qualified provenance identity")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        infos=z.infolist();names={x.filename for x in infos}
        need(len(names)==len(infos)==98 and all(not x.is_dir() and not x.flag_bits&1 and stat.S_IFMT(x.external_attr>>16) in (0,stat.S_IFREG) for x in infos),
            "different exact safe authenticated source proof roster")
        def member(name,limit=8<<20):
            need(name in names and 0<z.getinfo(name).file_size<=limit,"missing bounded exact proof member "+name)
            data=z.read(name);need(len(data)==z.getinfo(name).file_size,"different exact member extent");return data
        def linked(name):
            data=read(a.source/name,128<<10)
            need(pin(data)==manifest["linked_public_source"][name] and data==member("rust-live/src/"+name,128<<10),"different exact linked durable public source "+name)
            return data
        shared_records=linked("go_memory_types.rs")
        next_trait=linked("go_root_cut_abi.rs")
        key,adv=supplement["source_pins"]["setkey"],supplement["source_pins"]["advance"]
        setkey_original=member("proof/original-generated-setkey.rs",128<<10)
        setkey_relocated=member("proof/relocated-generated-setkey.rs",128<<10)
        setkey_alias=member("proof/checked-setkey-record-aliases.rs",128<<10)
        setkey=json.loads(member("proof/setkey-shared-record-abi.json"))
        store=json.loads(member("proof/retained-setkey-rendered-store-custody.json"))
        need(setkey_original and sha(setkey_original)==SETKEY_SHA==key["original_rust_sha256"]==store["source_sha256"] and
            store["ordered_stores"]==key["ordered_original_stores"]==7 and set(store["controls"])=={"same_signature_noop","same_typed_store_swap"} and
            setkey["generated_original"]==pin(setkey_original) and setkey["relocated"]==key["relocated"]==pin(setkey_relocated) and
            setkey["aliases"]==key["aliases"]==pin(setkey_alias) and setkey_relocated==linked("setkey_generated.rs") and setkey_alias==linked("go_setkey_types.rs") and
            setkey["same_live_receiver"] is key["same_live_receiver"] is True and setkey["exact_namespace_inverse"] is key["exact_namespace_inverse"] is True and
            setkey["general_layout_authority"] is False and set(setkey["controls"])=={"different_field_abi","omitted_field","different_source_identity"} and
            setkey["shared_memory"]=={"path":"go_memory.rs","sha256":manifest["ordinary_runtime_asset_pins"]["go_memory.rs"][1]},
            "different actual qualified original SetKey/ordered stores and linked provenance")
        setmap={r["original_fragment_record"]:r["next_fragment_record"] for r in setkey["joined"]}
        need(setmap==key["record_aliases"] and setkey_alias==aliases_bytes(setmap) and
            setkey_relocated.replace(b"crate::go_setkey_types::",b"crate::go_memory_types::")==setkey_original,
            "different exact original SetKey inverse and record aliases")
        need({r["go_type"] for r in setkey["joined"]}==set(NAMES) and len(setkey["joined"])==3,"different exact SetKey shared nominal records")
        for row in setkey["joined"]:
            name=row["go_type"];identity=row["source_identity"]
            need(row["next_fragment_record"]==NAMES[name] and isinstance(identity,dict) and identity and
                identity==supplement["shared_source_identities"][name],"different actual original SetKey checked source record identity")
            field_join(row["fields"],row["next_fields"],setmap,name)
            need(shared_records.count(next_record_bytes(NAMES[name],row["next_fields"]))==1,"different actual linked shared record for SetKey")
        advance_original=member("proof/original-advance-root.rs",128<<10)
        trait_original=member("proof/original-advance-trait.rs",128<<10)
        advance_relocated=member("proof/relocated-advance-root.rs",128<<10)
        trait_relocated=member("proof/relocated-advance-trait.rs",128<<10)
        advance_alias=member("proof/checked-advance-record-aliases.rs",128<<10)
        advance=json.loads(member("proof/advance-shared-record-abi.json"))
        compile_result=json.loads(member("proof/retained-advance-compile-result.json"))["private_compile"]
        need(adv["original"]==manifest["source_pins"]["advance"] and
            sha(advance_original)==adv["original"]["rust_sha256"]==compile_result["source_pins"]["root.rs"] and
            sha(trait_original)==adv["original"]["cut_trait_sha256"]==compile_result["source_pins"]["go_root_cut_abi.rs"] and
            adv["original"]["rust_types_sha256"]==compile_result["source_pins"]["go_memory_types.rs"] and
            pin(advance_relocated)==adv["relocated_root"] and pin(trait_relocated)==adv["relocated_trait"] and pin(advance_alias)==adv["aliases"] and
            advance_relocated==linked("advance_generated.rs") and trait_relocated==linked("go_advance_cut_abi.rs") and advance_alias==linked("go_advance_types.rs") and
            advance["same_live_receiver"] is adv["same_live_receiver"] is True and advance["exact_namespace_inverse"] is adv["exact_namespace_inverse"] is True and
            advance["private_nilness_carrier_reexport"] is adv["private_nilness_carrier_reexport"] is True and
            advance["general_layout_authority"] is adv["general_layout_authority"] is False and
            advance["error_identity_authority"] is adv["error_identity_authority"] is False and set(advance["controls"])=={"abi","omit","source"},
            "different actual qualified original advanceOne source/type/trait and linked provenance")
        amap=advance["aliases"]
        def inverse(data):
            return data.replace(b"crate::go_advance_types::",b"crate::go_memory_types::").replace(b"crate::go_advance_cut_abi::",b"crate::go_root_cut_abi::")
        need(amap==adv["record_aliases"] and advance_alias==aliases_bytes(amap) and inverse(advance_relocated)==advance_original and
            next_trait.startswith(CARRIER) and trait_original.startswith(CARRIER) and trait_relocated.startswith(REEXPORT) and
            CARRIER+inverse(trait_relocated[len(REEXPORT):])==trait_original,
            "different exact original advanceOne inverse and same private carrier trait")
        need(set(advance["records"])==set(advance["next_records"])==set(NAMES),"different exact advanceOne shared nominal records")
        for name in NAMES:
            row,nextrow=advance["records"][name],advance["next_records"][name]
            need(row["go_type"]==nextrow["go_type"]==name and nextrow["rust_name"]==NAMES[name] and
                amap[row["rust_name"]]==nextrow["rust_name"] and row["disposition"]==nextrow["disposition"]=="complete_checked_data_record" and
                all(row[k]==nextrow[k]==supplement["shared_source_identities"][name][k] for k in ("go_file","go_sha256","go_start","go_end","declaration_sha256")),
                "different actual original and shared nominal record TypeSpec")
            field_join(row["fields"],nextrow["fields"],amap,name)
            need(shared_records.count(next_record_bytes(NAMES[name],nextrow["fields"]))==1,"different actual linked shared record for advanceOne")
    # A recomputed alias digest does not establish the independently
    # authenticated original mapping. Similarly a relocated body
    # change with a recomputed local pin fails the inverse.
    def checked_inverse(body,alias,mapping,original,want_body,want_alias,invert):
        need(pin(body)==want_body and pin(alias)==want_alias and alias==aliases_bytes(mapping) and invert(body)==original,
            "different exact qualified original relocation and linked alias")
    for data,alias,mapping,original,invert in (
        (setkey_relocated,setkey_alias,setmap,setkey_original,lambda x:x.replace(b"crate::go_setkey_types::",b"crate::go_memory_types::")),
        (advance_relocated,advance_alias,amap,advance_original,inverse),
    ):
        checked_inverse(data,alias,mapping,original,pin(data),pin(alias),invert)
        forged=dict(mapping);k=next(iter(forged));forged[k]="Record_999";bad_alias=aliases_bytes(forged)
        for changed,bad in ((data,bad_alias),(data+b"\n",alias)):
            try:checked_inverse(changed,bad,mapping,original,pin(changed),pin(bad),invert)
            except ValueError:pass
            else:raise ValueError("accepted copied relocated source or alias with recomputed pin")
    print("RG_DURABLE_RELOCATION_PROVENANCE "+json.dumps({"supplement_sha256":sha(read(a.supplement,32768)),
        "setkey_original_to_linked":True,"advance_original_root_trait_to_linked":True,"shared_nominal_records":NAMES,
        "exact_alias_mappings":supplement["source_pins"],"compiler_native_rust_executed":False},sort_keys=True),flush=True)
if __name__=="__main__":main()
